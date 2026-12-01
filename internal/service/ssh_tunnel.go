package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"devtool/internal/domain"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

const (
	sshConnectTimeout     = 20 * time.Second
	sshForwardDialTimeout = 15 * time.Second
)

type sshTunnel struct {
	listener  net.Listener
	client    *ssh.Client
	agentConn io.Closer
	remote    string

	ctx    context.Context
	cancel context.CancelFunc
	logFn  func(string)

	mu             sync.Mutex
	lastForwardErr error
	conns          map[net.Conn]struct{}

	closeOnce sync.Once
	closed    chan struct{}
	wg        sync.WaitGroup
}

func emitSSHLog(logFn func(string), format string, args ...any) {
	if logFn == nil {
		return
	}
	logFn(fmt.Sprintf(format, args...))
}

func (t *sshTunnel) logf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if t.logFn != nil {
		t.logFn(msg)
	}
	slog.Info("ssh tunnel", "detail", msg)
}

func (t *sshTunnel) setLastForwardError(err error) {
	if err == nil {
		return
	}
	t.mu.Lock()
	t.lastForwardErr = err
	t.mu.Unlock()
}

func (t *sshTunnel) LastForwardError() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lastForwardErr
}

func (t *sshTunnel) trackConn(c net.Conn, add bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.conns == nil {
		t.conns = make(map[net.Conn]struct{})
	}
	if add {
		t.conns[c] = struct{}{}
	} else {
		delete(t.conns, c)
	}
}

type sshHostKeyVerificationError struct {
	Prompt domain.SSHHostKeyPrompt
	Err    error
}

func (e *sshHostKeyVerificationError) Error() string { return e.Err.Error() }
func (e *sshHostKeyVerificationError) Unwrap() error { return e.Err }

func resolveSSHHostKeyCallbackFromFile(strict bool, khPath string) (ssh.HostKeyCallback, error) {
	if !strict {
		return ssh.InsecureIgnoreHostKey(), nil //nolint:gosec // explicit user toggle in local dev UI
	}
	baseCB, err := knownhosts.New(khPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("load %s: %w", khPath, err)
		}
		// File does not exist yet: treat first connection as unknown host key so user can approve & create it.
		baseCB = func(_ string, _ net.Addr, _ ssh.PublicKey) error {
			return &knownhosts.KeyError{}
		}
	}
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		cbErr := baseCB(hostname, remote, key)
		if cbErr == nil {
			return nil
		}
		var keyErr *knownhosts.KeyError
		if errors.As(cbErr, &keyErr) && key != nil {
			return &sshHostKeyVerificationError{
				Prompt: domain.SSHHostKeyPrompt{
					Host:           knownhosts.Normalize(hostname),
					KeyType:        key.Type(),
					Fingerprint:    ssh.FingerprintSHA256(key),
					PublicKey:      strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))),
					KnownHostsPath: khPath,
					Mismatch:       len(keyErr.Want) > 0,
				},
				Err: cbErr,
			}
		}
		return cbErr
	}, nil
}

func resolveSSHHostKeyCallback(strict bool) (ssh.HostKeyCallback, error) {
	if !strict {
		return ssh.InsecureIgnoreHostKey(), nil //nolint:gosec // explicit user toggle in local dev UI
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory for known_hosts: %w", err)
	}
	khPath := filepath.Join(home, ".ssh", "known_hosts")
	return resolveSSHHostKeyCallbackFromFile(strict, khPath)
}

func trustSSHHostKeyToFile(khPath, host, publicKey string) error {
	trimmedHost := strings.TrimSpace(host)
	if trimmedHost == "" || strings.ContainsAny(trimmedHost, " \t\r\n,\x00") {
		return fmt.Errorf("%w: ssh host %q is invalid for known_hosts", domain.ErrInvalidState, host)
	}
	pubKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(strings.TrimSpace(publicKey)))
	if err != nil {
		return fmt.Errorf("%w: invalid ssh public key: %v", domain.ErrInvalidState, err)
	}

	normalized := knownhosts.Normalize(trimmedHost)
	entry := knownhosts.Line([]string{normalized}, pubKey)

	if err := os.MkdirAll(filepath.Dir(khPath), 0o700); err != nil {
		return fmt.Errorf("create .ssh directory: %w", err)
	}

	var existing []byte
	if data, readErr := os.ReadFile(khPath); readErr == nil {
		existing = data
		for _, line := range strings.Split(string(data), "\n") {
			if strings.TrimSpace(line) == entry {
				return nil
			}
		}
	} else if !errors.Is(readErr, os.ErrNotExist) {
		return fmt.Errorf("read %s: %w", khPath, readErr)
	}

	f, err := os.OpenFile(khPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open %s: %w", khPath, err)
	}
	defer f.Close()

	var prefix string
	if len(existing) > 0 && existing[len(existing)-1] != '\n' {
		prefix = "\n"
	}
	if _, err := f.WriteString(prefix + entry + "\n"); err != nil {
		return fmt.Errorf("write %s: %w", khPath, err)
	}

	slog.Info("added ssh host key to known_hosts", "host", normalized, "fingerprint", ssh.FingerprintSHA256(pubKey))
	return nil
}

func trustSSHHostKey(host, publicKey string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve home directory for known_hosts: %w", err)
	}
	return trustSSHHostKeyToFile(filepath.Join(home, ".ssh", "known_hosts"), host, publicKey)
}

func buildSSHAuthMethods(conn domain.DatabaseConnection, logFn func(string)) ([]ssh.AuthMethod, io.Closer, error) {
	switch conn.SSHAuthType {
	case domain.SSHAuthPassword:
		emitSSHLog(logFn, "[ssh] Auth method: password + keyboard-interactive (user=%q)", strings.TrimSpace(conn.SSHUser))
		pw := conn.SSHPassword
		return []ssh.AuthMethod{
			ssh.Password(pw),
			ssh.KeyboardInteractive(func(_, _ string, questions []string, _ []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = pw
				}
				return answers, nil
			}),
		}, nil, nil

	case domain.SSHAuthPrivateKey:
		expandedPath, err := expandHostVolumePath(conn.SSHPrivateKeyPath)
		if err != nil {
			return nil, nil, err
		}
		emitSSHLog(logFn, "[ssh] Auth method: private_key (%s, passphrase=%t)", expandedPath, conn.SSHPassphrase != "")
		keyBytes, err := os.ReadFile(expandedPath)
		if err != nil {
			return nil, nil, fmt.Errorf("read ssh private key %q: %w", expandedPath, err)
		}
		var signer ssh.Signer
		if conn.SSHPassphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(conn.SSHPassphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(keyBytes)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("parse ssh private key: %w", err)
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil, nil

	case domain.SSHAuthAgent:
		sock := strings.TrimSpace(os.Getenv("SSH_AUTH_SOCK"))
		if sock == "" {
			return nil, nil, fmt.Errorf("SSH_AUTH_SOCK is not set for ssh agent authentication")
		}
		emitSSHLog(logFn, "[ssh] Auth method: ssh-agent (%s)", sock)
		agentConn, err := net.DialTimeout("unix", sock, sshConnectTimeout)
		if err != nil {
			return nil, nil, fmt.Errorf("connect ssh agent: %w", err)
		}
		agClient := agent.NewClient(agentConn)
		return []ssh.AuthMethod{ssh.PublicKeysCallback(agClient.Signers)}, agentConn, nil

	default:
		return nil, nil, fmt.Errorf("%w: unsupported ssh_auth_type %q", domain.ErrInvalidState, conn.SSHAuthType)
	}
}

func openSSHTunnelWithOptions(
	ctx context.Context,
	conn domain.DatabaseConnection,
	hostKeyCB ssh.HostKeyCallback,
	logFn func(string),
) (*sshTunnel, error) {
	if err := conn.Validate(); err != nil {
		return nil, err
	}
	if !conn.SSHEnabled {
		return nil, fmt.Errorf("%w: ssh tunnel is not enabled on connection %q", domain.ErrInvalidState, conn.Name)
	}

	handshakeTimeout := sshConnectTimeout
	if deadline, ok := ctx.Deadline(); ok {
		rem := time.Until(deadline)
		if rem <= 0 {
			return nil, fmt.Errorf("ssh tunnel aborted before dial: %w", context.DeadlineExceeded)
		}
		if rem < handshakeTimeout {
			handshakeTimeout = rem
		}
	}

	sshAddr := net.JoinHostPort(strings.TrimSpace(conn.SSHHost), fmt.Sprintf("%d", conn.SSHPort))
	remoteTarget := net.JoinHostPort(strings.TrimSpace(conn.Host), fmt.Sprintf("%d", conn.Port))
	emitSSHLog(
		logFn,
		"[ssh] Opening tunnel via %s@%s -> %s (strict_host_key=%t, timeout=%s)",
		strings.TrimSpace(conn.SSHUser),
		sshAddr,
		remoteTarget,
		conn.SSHStrictHostKey,
		handshakeTimeout.Round(time.Millisecond),
	)

	authMethods, agentConn, err := buildSSHAuthMethods(conn, logFn)
	if err != nil {
		return nil, err
	}

	if hostKeyCB == nil {
		hostKeyCB, err = resolveSSHHostKeyCallback(conn.SSHStrictHostKey)
		if err != nil {
			if agentConn != nil {
				_ = agentConn.Close()
			}
			return nil, err
		}
	}

	sshCfg := &ssh.ClientConfig{
		User:            strings.TrimSpace(conn.SSHUser),
		Auth:            authMethods,
		HostKeyCallback: hostKeyCB,
		Timeout:         handshakeTimeout,
	}

	dialStart := time.Now()
	emitSSHLog(logFn, "[ssh] Dialing TCP %s (timeout=%s)...", sshAddr, handshakeTimeout.Round(time.Millisecond))
	dialCtx, dialCancel := context.WithTimeout(ctx, handshakeTimeout)
	defer dialCancel()

	dialer := &net.Dialer{Timeout: handshakeTimeout}
	rawConn, err := dialer.DialContext(dialCtx, "tcp", sshAddr)
	if err != nil {
		if agentConn != nil {
			_ = agentConn.Close()
		}
		emitSSHLog(logFn, "[ssh] TCP dial to %s failed after %dms: %v", sshAddr, time.Since(dialStart).Milliseconds(), err)
		return nil, fmt.Errorf("dial ssh server %s: %w", sshAddr, err)
	}
	emitSSHLog(logFn, "[ssh] TCP connected to %s in %dms; starting SSH handshake...", sshAddr, time.Since(dialStart).Milliseconds())

	hsStart := time.Now()
	hsDeadline := time.Now().Add(handshakeTimeout)
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(hsDeadline) {
		hsDeadline = deadline
	}
	_ = rawConn.SetDeadline(hsDeadline)

	handshakeDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = rawConn.Close()
		case <-handshakeDone:
		}
	}()

	c, chans, reqs, err := ssh.NewClientConn(rawConn, sshAddr, sshCfg)
	close(handshakeDone)
	if err != nil {
		_ = rawConn.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		var netErr net.Error
		isTimeout := ctx.Err() != nil || errors.Is(err, os.ErrDeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout())
		if isTimeout {
			emitSSHLog(logFn, "[ssh] Handshake with %s timed out after %dms: %v", sshAddr, time.Since(hsStart).Milliseconds(), err)
			return nil, fmt.Errorf("ssh handshake with %s timed out after %s: %w", sshAddr, handshakeTimeout.Round(time.Millisecond), err)
		}
		var hkErr *sshHostKeyVerificationError
		if errors.As(err, &hkErr) {
			if hkErr.Prompt.Mismatch {
				emitSSHLog(logFn, "[ssh] SECURITY WARNING: host key MISMATCH for %s (%s %s)", hkErr.Prompt.Host, hkErr.Prompt.KeyType, hkErr.Prompt.Fingerprint)
			} else {
				emitSSHLog(logFn, "[ssh] Unknown host key for %s (%s %s) — not found in %s", hkErr.Prompt.Host, hkErr.Prompt.KeyType, hkErr.Prompt.Fingerprint, hkErr.Prompt.KnownHostsPath)
			}
		}
		emitSSHLog(logFn, "[ssh] Handshake with %s failed after %dms: %v", sshAddr, time.Since(hsStart).Milliseconds(), err)
		return nil, fmt.Errorf("ssh handshake with %s: %w", sshAddr, err)
	}
	_ = rawConn.SetDeadline(time.Time{})
	emitSSHLog(logFn, "[ssh] Handshake & authentication succeeded with %s in %dms", sshAddr, time.Since(hsStart).Milliseconds())

	sshClient := ssh.NewClient(c, chans, reqs)

	localLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = sshClient.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return nil, fmt.Errorf("bind local ssh tunnel listener: %w", err)
	}

	tunnelCtx, tunnelCancel := context.WithCancel(context.Background())
	t := &sshTunnel{
		listener:  localLn,
		client:    sshClient,
		agentConn: agentConn,
		remote:    remoteTarget,
		ctx:       tunnelCtx,
		cancel:    tunnelCancel,
		logFn:     logFn,
		conns:     make(map[net.Conn]struct{}),
		closed:    make(chan struct{}),
	}

	emitSSHLog(logFn, "[ssh] Tunnel ready: %s -> %s (via %s)", localLn.Addr().String(), remoteTarget, sshAddr)

	t.wg.Add(1)
	go t.acceptLoop()

	return t, nil
}

func openSSHTunnelWithCallback(
	ctx context.Context,
	conn domain.DatabaseConnection,
	hostKeyCB ssh.HostKeyCallback,
) (*sshTunnel, error) {
	return openSSHTunnelWithOptions(ctx, conn, hostKeyCB, nil)
}

func openSSHTunnel(ctx context.Context, conn domain.DatabaseConnection) (*sshTunnel, error) {
	return openSSHTunnelWithOptions(ctx, conn, nil, nil)
}

func (t *sshTunnel) acceptLoop() {
	defer t.wg.Done()
	for {
		localConn, err := t.listener.Accept()
		if err != nil {
			select {
			case <-t.closed:
				return
			default:
				return
			}
		}
		t.wg.Add(1)
		go t.forwardConn(localConn)
	}
}

func (t *sshTunnel) forwardConn(localConn net.Conn) {
	defer t.wg.Done()
	t.trackConn(localConn, true)
	defer func() {
		t.trackConn(localConn, false)
		_ = localConn.Close()
	}()

	dialStart := time.Now()
	fwdCtx, cancel := context.WithTimeout(t.ctx, sshForwardDialTimeout)
	remoteConn, err := t.client.DialContext(fwdCtx, "tcp", t.remote)
	cancel()
	if err != nil {
		t.setLastForwardError(err)
		t.logf("[ssh] Tunnel forward to %s failed after %dms: %v", t.remote, time.Since(dialStart).Milliseconds(), err)
		slog.Warn("ssh tunnel remote forward failed", "remote", t.remote, "duration_ms", time.Since(dialStart).Milliseconds(), "error", err)
		return
	}
	defer remoteConn.Close()
	t.logf("[ssh] Tunnel forward to %s established in %dms", t.remote, time.Since(dialStart).Milliseconds())

	var cpWg sync.WaitGroup
	cpWg.Add(2)
	go func() {
		defer cpWg.Done()
		_, _ = io.Copy(remoteConn, localConn)
		if cw, ok := remoteConn.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
	}()
	go func() {
		defer cpWg.Done()
		_, _ = io.Copy(localConn, remoteConn)
		if cw, ok := localConn.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
	}()
	cpWg.Wait()
}

func (t *sshTunnel) ServerVersion() string {
	if t == nil || t.client == nil {
		return ""
	}
	return strings.TrimSpace(string(t.client.ServerVersion()))
}

func (t *sshTunnel) LocalHostPort() (string, int) {
	addr, ok := t.listener.Addr().(*net.TCPAddr)
	if !ok {
		return "127.0.0.1", 0
	}
	return addr.IP.String(), addr.Port
}

func (t *sshTunnel) Close() error {
	var closeErr error
	t.closeOnce.Do(func() {
		if t.cancel != nil {
			t.cancel()
		}
		close(t.closed)
		if t.listener != nil {
			if err := t.listener.Close(); err != nil {
				closeErr = err
			}
		}
		t.mu.Lock()
		for c := range t.conns {
			_ = c.Close()
		}
		t.mu.Unlock()
		if t.client != nil {
			_ = t.client.Close()
		}
		if t.agentConn != nil {
			_ = t.agentConn.Close()
		}
		t.wg.Wait()
	})
	return closeErr
}
