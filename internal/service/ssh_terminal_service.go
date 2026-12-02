package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"devtool/internal/domain"
	"golang.org/x/crypto/ssh"
)

const (
	maxSSHTerminalSessions     = 32
	maxSSHTerminalWriteBytes   = 64 * 1024
	maxSSHTerminalBufferChunks = 256
	maxSSHTerminalBufferBytes  = 512 * 1024
	defaultSSHTerminalCols     = 120
	defaultSSHTerminalRows     = 32
	sshTerminalKeepAlivePeriod = 30 * time.Second
)

type sshTerminalSession struct {
	info      domain.SSHTerminalSessionInfo
	client    *ssh.Client
	session   *ssh.Session
	stdin     io.WriteCloser
	agentConn io.Closer

	cancel    context.CancelFunc
	closeOnce sync.Once

	writeMu sync.Mutex

	bufMu     sync.Mutex
	chunks    []domain.SSHTerminalOutputChunk
	bufBytes  int
	nextSeq   uint64
	status    string
	closed    bool
	exitError string
}

type sshTerminalService struct {
	repo           ServerRepository
	cipher         SecretCipher
	broadcaster    SSHTerminalBroadcaster
	knownHostsPath string

	mu       sync.Mutex
	sessions map[string]*sshTerminalSession
}

// NewSSHTerminalService creates an interactive SSH terminal session manager.
func NewSSHTerminalService(repo ServerRepository, broadcaster SSHTerminalBroadcaster) SSHTerminalService {
	return &sshTerminalService{
		repo:        repo,
		cipher:      newLocalSecretCipher(""),
		broadcaster: broadcaster,
		sessions:    make(map[string]*sshTerminalSession),
	}
}

// NewSSHTerminalServiceWithOptions creates an SSHTerminalService with injectable dependencies for deterministic tests.
func NewSSHTerminalServiceWithOptions(
	repo ServerRepository,
	cipher SecretCipher,
	broadcaster SSHTerminalBroadcaster,
	knownHostsPath string,
) SSHTerminalService {
	return &sshTerminalService{
		repo:           repo,
		cipher:         cipher,
		broadcaster:    broadcaster,
		knownHostsPath: strings.TrimSpace(knownHostsPath),
		sessions:       make(map[string]*sshTerminalSession),
	}
}

func clampTerminalDimensions(cols, rows int) (int, int) {
	if cols <= 0 {
		cols = defaultSSHTerminalCols
	} else if cols < 20 {
		cols = 20
	} else if cols > 500 {
		cols = 500
	}
	if rows <= 0 {
		rows = defaultSSHTerminalRows
	} else if rows < 5 {
		rows = 5
	} else if rows > 200 {
		rows = 200
	}
	return cols, rows
}

func (s *sshTerminalService) buildAuthConnection(srv domain.ServerItem, req domain.SSHTerminalOpenRequest) (domain.DatabaseConnection, error) {
	user := strings.TrimSpace(srv.User)
	if user == "" {
		user = "root"
	}

	conn := domain.DatabaseConnection{
		SSHUser: user,
	}

	switch strings.TrimSpace(srv.AuthType) {
	case string(domain.ServerAuthPassword):
		pw := req.Password
		if pw == "" && srv.PasswordEnc != "" {
			cipher := s.cipher
			if cipher == nil {
				cipher = newLocalSecretCipher("")
			}
			decrypted, err := cipher.Decrypt(srv.PasswordEnc)
			if err != nil {
				return domain.DatabaseConnection{}, fmt.Errorf("decrypt server password: %w", err)
			}
			pw = decrypted
		}
		if pw == "" {
			return domain.DatabaseConnection{}, fmt.Errorf("%w: SSH password is required", domain.ErrInvalidState)
		}
		conn.SSHAuthType = domain.SSHAuthPassword
		conn.SSHPassword = pw

	case string(domain.ServerAuthAgent):
		conn.SSHAuthType = domain.SSHAuthAgent

	default: // ssh_key
		keyPath := strings.TrimSpace(srv.KeyPath)
		if keyPath == "" {
			return domain.DatabaseConnection{}, fmt.Errorf("%w: SSH private key path is required", domain.ErrInvalidState)
		}
		conn.SSHAuthType = domain.SSHAuthPrivateKey
		conn.SSHPrivateKeyPath = keyPath
		conn.SSHPassphrase = req.Passphrase
	}

	return conn, nil
}

func (s *sshTerminalService) OpenSession(ctx context.Context, req domain.SSHTerminalOpenRequest) (domain.SSHTerminalOpenResult, error) {
	serverID := strings.TrimSpace(req.ServerID)
	if serverID == "" {
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("%w: server_id is required", domain.ErrInvalidState)
	}

	srv, err := s.repo.GetServerByID(ctx, serverID)
	if err != nil {
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("lookup server %q: %w", serverID, err)
	}
	if srv == nil {
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("%w: server %q not found", domain.ErrInvalidState, serverID)
	}

	s.mu.Lock()
	activeCount := 0
	for _, existing := range s.sessions {
		existing.bufMu.Lock()
		isClosed := existing.closed
		existing.bufMu.Unlock()
		if !isClosed {
			activeCount++
		}
	}
	s.mu.Unlock()
	if activeCount >= maxSSHTerminalSessions {
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("%w: maximum active SSH terminal sessions (%d) reached", domain.ErrInvalidState, maxSSHTerminalSessions)
	}

	authConnCfg, err := s.buildAuthConnection(*srv, req)
	if err != nil {
		return domain.SSHTerminalOpenResult{}, err
	}

	authMethods, agentConn, err := buildSSHAuthMethods(authConnCfg, nil)
	if err != nil {
		return domain.SSHTerminalOpenResult{}, err
	}

	strict := true
	if req.StrictHostKey != nil {
		strict = *req.StrictHostKey
	}

	var hostKeyCB ssh.HostKeyCallback
	if s.knownHostsPath != "" {
		hostKeyCB, err = resolveSSHHostKeyCallbackFromFile(strict, s.knownHostsPath)
	} else {
		hostKeyCB, err = resolveSSHHostKeyCallback(strict)
	}
	if err != nil {
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return domain.SSHTerminalOpenResult{}, err
	}

	port := srv.Port
	if port <= 0 || port > 65535 {
		port = domain.DefaultSSHPort
	}
	host := strings.TrimSpace(srv.Host)
	sshAddr := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	handshakeTimeout := sshConnectTimeout
	if deadline, ok := ctx.Deadline(); ok {
		rem := time.Until(deadline)
		if rem <= 0 {
			if agentConn != nil {
				_ = agentConn.Close()
			}
			return domain.SSHTerminalOpenResult{}, fmt.Errorf("ssh terminal dial aborted: %w", context.DeadlineExceeded)
		}
		if rem < handshakeTimeout {
			handshakeTimeout = rem
		}
	}

	dialCtx, dialCancel := context.WithTimeout(ctx, handshakeTimeout)
	defer dialCancel()

	rawConn, err := (&net.Dialer{Timeout: handshakeTimeout}).DialContext(dialCtx, "tcp", sshAddr)
	if err != nil {
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("dial ssh server %s: %w", sshAddr, err)
	}

	_ = rawConn.SetDeadline(time.Now().Add(handshakeTimeout))
	hsDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = rawConn.Close()
		case <-hsDone:
		}
	}()

	sshCfg := &ssh.ClientConfig{
		User:            authConnCfg.SSHUser,
		Auth:            authMethods,
		HostKeyCallback: hostKeyCB,
		Timeout:         handshakeTimeout,
	}

	c, chans, reqs, err := ssh.NewClientConn(rawConn, sshAddr, sshCfg)
	close(hsDone)
	if err != nil {
		_ = rawConn.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		var hkErr *sshHostKeyVerificationError
		if errors.As(err, &hkErr) {
			promptCopy := hkErr.Prompt
			return domain.SSHTerminalOpenResult{
				ServerID:      srv.ID,
				ServerName:    srv.Name,
				Host:          host,
				Port:          port,
				User:          authConnCfg.SSHUser,
				Status:        domain.SSHTerminalStatusHostKeyRequired,
				HostKeyPrompt: &promptCopy,
				Error:         err.Error(),
			}, nil
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return domain.SSHTerminalOpenResult{}, fmt.Errorf("ssh handshake with %s timed out: %w", sshAddr, err)
		}
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("ssh handshake with %s: %w", sshAddr, err)
	}
	_ = rawConn.SetDeadline(time.Time{})

	client := ssh.NewClient(c, chans, reqs)

	passwordSaved := false
	if req.SavePassword && req.Password != "" && strings.TrimSpace(srv.AuthType) == string(domain.ServerAuthPassword) {
		cipher := s.cipher
		if cipher == nil {
			cipher = newLocalSecretCipher("")
		}
		enc, err := cipher.Encrypt(req.Password)
		if err != nil {
			_ = client.Close()
			if agentConn != nil {
				_ = agentConn.Close()
			}
			return domain.SSHTerminalOpenResult{}, fmt.Errorf("encrypt server password: %w", err)
		}
		if err := s.repo.UpdateServerPassword(ctx, srv.ID, enc); err != nil {
			_ = client.Close()
			if agentConn != nil {
				_ = agentConn.Close()
			}
			return domain.SSHTerminalOpenResult{}, fmt.Errorf("save server password: %w", err)
		}
		passwordSaved = true
	}

	sshSess, err := client.NewSession()
	if err != nil {
		_ = client.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("open ssh session: %w", err)
	}

	stdin, err := sshSess.StdinPipe()
	if err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("open ssh stdin pipe: %w", err)
	}
	stdout, err := sshSess.StdoutPipe()
	if err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("open ssh stdout pipe: %w", err)
	}
	stderr, err := sshSess.StderrPipe()
	if err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("open ssh stderr pipe: %w", err)
	}

	cols, rows := clampTerminalDimensions(req.Cols, req.Rows)
	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := sshSess.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("request ssh pty: %w", err)
	}
	if err := sshSess.Shell(); err != nil {
		_ = sshSess.Close()
		_ = client.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return domain.SSHTerminalOpenResult{}, fmt.Errorf("start remote ssh shell: %w", err)
	}

	sessionID := "term_" + generateID()
	sessCtx, sessCancel := context.WithCancel(context.Background())

	sess := &sshTerminalSession{
		info: domain.SSHTerminalSessionInfo{
			SessionID:  sessionID,
			ServerID:   srv.ID,
			ServerName: srv.Name,
			Host:       host,
			Port:       port,
			User:       authConnCfg.SSHUser,
			Status:     domain.SSHTerminalStatusConnected,
			Cols:       cols,
			Rows:       rows,
			CreatedAt:  time.Now().UTC(),
		},
		client:    client,
		session:   sshSess,
		stdin:     stdin,
		agentConn: agentConn,
		cancel:    sessCancel,
		status:    domain.SSHTerminalStatusConnected,
	}

	s.mu.Lock()
	s.sessions[sessionID] = sess
	s.mu.Unlock()

	var readersWG sync.WaitGroup
	readersWG.Add(2)
	go s.streamReader(sess, stdout, &readersWG)
	go s.streamReader(sess, stderr, &readersWG)

	go s.waitSession(sess, &readersWG)
	go s.keepaliveLoop(sessCtx, sess)

	return domain.SSHTerminalOpenResult{
		SessionID:     sessionID,
		ServerID:      srv.ID,
		ServerName:    srv.Name,
		Host:          host,
		Port:          port,
		User:          authConnCfg.SSHUser,
		Status:        domain.SSHTerminalStatusConnected,
		PasswordSaved: passwordSaved,
	}, nil
}

func (s *sshTerminalService) appendChunk(sess *sshTerminalSession, raw []byte, closed bool, exitErr string) {
	sess.bufMu.Lock()
	sess.nextSeq++
	chunk := domain.SSHTerminalOutputChunk{
		SessionID:  sess.info.SessionID,
		Seq:        sess.nextSeq,
		DataBase64: base64.StdEncoding.EncodeToString(raw),
		Closed:     closed,
		ExitError:  exitErr,
	}
	sess.chunks = append(sess.chunks, chunk)
	sess.bufBytes += len(chunk.DataBase64)

	for len(sess.chunks) > maxSSHTerminalBufferChunks || (sess.bufBytes > maxSSHTerminalBufferBytes && len(sess.chunks) > 1) {
		sess.bufBytes -= len(sess.chunks[0].DataBase64)
		sess.chunks = sess.chunks[1:]
	}

	if closed {
		sess.closed = true
		sess.status = domain.SSHTerminalStatusDisconnected
		if exitErr != "" {
			sess.status = domain.SSHTerminalStatusError
			sess.exitError = exitErr
		}
	}
	sess.bufMu.Unlock()

	if s.broadcaster != nil {
		s.broadcaster.BroadcastSSHOutput(chunk)
	}
}

func (s *sshTerminalService) streamReader(sess *sshTerminalSession, r io.Reader, wg *sync.WaitGroup) {
	defer wg.Done()
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			dataCopy := make([]byte, n)
			copy(dataCopy, buf[:n])
			s.appendChunk(sess, dataCopy, false, "")
		}
		if err != nil {
			return
		}
	}
}

func (s *sshTerminalService) waitSession(sess *sshTerminalSession, readersWG *sync.WaitGroup) {
	waitErr := sess.session.Wait()
	readersWG.Wait()

	var exitErrStr string
	if waitErr != nil && !errors.Is(waitErr, io.EOF) {
		exitErrStr = waitErr.Error()
	}

	s.shutdownSessionIO(sess)
	s.appendChunk(sess, nil, true, exitErrStr)
}

func (s *sshTerminalService) keepaliveLoop(ctx context.Context, sess *sshTerminalSession) {
	ticker := time.NewTicker(sshTerminalKeepAlivePeriod)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _, err := sess.client.SendRequest("keepalive@openssh.com", true, nil)
			if err != nil {
				return
			}
		}
	}
}

func (s *sshTerminalService) shutdownSessionIO(sess *sshTerminalSession) {
	sess.closeOnce.Do(func() {
		if sess.cancel != nil {
			sess.cancel()
		}
		if sess.stdin != nil {
			_ = sess.stdin.Close()
		}
		if sess.session != nil {
			_ = sess.session.Close()
		}
		if sess.client != nil {
			_ = sess.client.Close()
		}
		if sess.agentConn != nil {
			_ = sess.agentConn.Close()
		}
	})
}

func (s *sshTerminalService) getSession(sessionID string) (*sshTerminalSession, error) {
	id := strings.TrimSpace(sessionID)
	if id == "" {
		return nil, fmt.Errorf("%w: session_id is required", domain.ErrInvalidState)
	}
	s.mu.Lock()
	sess, ok := s.sessions[id]
	s.mu.Unlock()
	if !ok || sess == nil {
		return nil, fmt.Errorf("%w: SSH terminal session %q not found", domain.ErrInvalidState, id)
	}
	return sess, nil
}

func (s *sshTerminalService) WriteSession(ctx context.Context, sessionID string, dataBase64 string) error {
	_ = ctx
	sess, err := s.getSession(sessionID)
	if err != nil {
		return err
	}

	raw, err := base64.StdEncoding.DecodeString(dataBase64)
	if err != nil {
		return fmt.Errorf("%w: invalid base64 terminal input: %v", domain.ErrInvalidState, err)
	}
	if len(raw) == 0 {
		return nil
	}
	if len(raw) > maxSSHTerminalWriteBytes {
		return fmt.Errorf("%w: terminal write exceeds %d byte limit", domain.ErrInvalidState, maxSSHTerminalWriteBytes)
	}

	sess.bufMu.Lock()
	isClosed := sess.closed
	sess.bufMu.Unlock()
	if isClosed {
		return fmt.Errorf("%w: SSH terminal session %q is closed", domain.ErrInvalidState, sessionID)
	}

	sess.writeMu.Lock()
	_, writeErr := sess.stdin.Write(raw)
	sess.writeMu.Unlock()
	if writeErr != nil {
		return fmt.Errorf("write to SSH session stdin: %w", writeErr)
	}
	return nil
}

func (s *sshTerminalService) ResizeSession(ctx context.Context, sessionID string, cols int, rows int) error {
	_ = ctx
	sess, err := s.getSession(sessionID)
	if err != nil {
		return err
	}
	sess.bufMu.Lock()
	isClosed := sess.closed
	sess.bufMu.Unlock()
	if isClosed {
		return nil
	}

	clampedCols, clampedRows := clampTerminalDimensions(cols, rows)
	if err := sess.session.WindowChange(clampedRows, clampedCols); err != nil {
		return fmt.Errorf("resize SSH PTY: %w", err)
	}
	sess.bufMu.Lock()
	sess.info.Cols = clampedCols
	sess.info.Rows = clampedRows
	sess.bufMu.Unlock()
	return nil
}

func (s *sshTerminalService) PollSessionOutput(ctx context.Context, sessionID string, afterSeq uint64) (domain.SSHTerminalPollResult, error) {
	_ = ctx
	sess, err := s.getSession(sessionID)
	if err != nil {
		return domain.SSHTerminalPollResult{}, err
	}

	sess.bufMu.Lock()
	out := make([]domain.SSHTerminalOutputChunk, 0)
	for _, ch := range sess.chunks {
		if ch.Seq > afterSeq {
			out = append(out, ch)
		}
	}
	res := domain.SSHTerminalPollResult{
		SessionID: sess.info.SessionID,
		Status:    sess.status,
		Chunks:    out,
		NextSeq:   sess.nextSeq,
		Closed:    sess.closed,
		ExitError: sess.exitError,
	}
	sess.bufMu.Unlock()
	return res, nil
}

func (s *sshTerminalService) CloseSession(ctx context.Context, sessionID string) error {
	_ = ctx
	id := strings.TrimSpace(sessionID)
	if id == "" {
		return nil
	}
	s.mu.Lock()
	sess := s.sessions[id]
	delete(s.sessions, id)
	s.mu.Unlock()
	if sess == nil {
		return nil
	}
	s.appendChunk(sess, nil, true, "")
	s.shutdownSessionIO(sess)
	return nil
}

func (s *sshTerminalService) ListSessions(ctx context.Context) ([]domain.SSHTerminalSessionInfo, error) {
	_ = ctx
	s.mu.Lock()
	list := make([]domain.SSHTerminalSessionInfo, 0, len(s.sessions))
	for _, sess := range s.sessions {
		sess.bufMu.Lock()
		info := sess.info
		info.Status = sess.status
		isClosed := sess.closed
		sess.bufMu.Unlock()
		if !isClosed {
			list = append(list, info)
		}
	}
	s.mu.Unlock()
	return list, nil
}

func (s *sshTerminalService) CloseAll(ctx context.Context) error {
	_ = ctx
	s.mu.Lock()
	sessions := make([]*sshTerminalSession, 0, len(s.sessions))
	for id, sess := range s.sessions {
		sessions = append(sessions, sess)
		delete(s.sessions, id)
	}
	s.mu.Unlock()

	for _, sess := range sessions {
		s.shutdownSessionIO(sess)
	}
	return nil
}
