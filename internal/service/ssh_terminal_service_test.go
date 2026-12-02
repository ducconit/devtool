package service

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"devtool/internal/domain"
	"golang.org/x/crypto/ssh"
)

type inMemoryServerRepo struct {
	mu    sync.Mutex
	items map[string]domain.ServerItem
}

func (r *inMemoryServerRepo) ListServers(_ context.Context) ([]domain.ServerItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.ServerItem, 0, len(r.items))
	for _, v := range r.items {
		out = append(out, v)
	}
	return out, nil
}

func (r *inMemoryServerRepo) GetServerByID(_ context.Context, id string) (*domain.ServerItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	copyVal := v
	return &copyVal, nil
}

func (r *inMemoryServerRepo) CreateServer(_ context.Context, srv domain.ServerItem) (*domain.ServerItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.items == nil {
		r.items = make(map[string]domain.ServerItem)
	}
	srv.HasPassword = srv.PasswordEnc != ""
	r.items[srv.ID] = srv
	copyVal := srv
	return &copyVal, nil
}

func (r *inMemoryServerRepo) UpdateServerStatus(_ context.Context, id string, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v, ok := r.items[id]; ok {
		v.Status = status
		r.items[id] = v
	}
	return nil
}

func (r *inMemoryServerRepo) UpdateServerPassword(_ context.Context, id string, passwordEnc string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v, ok := r.items[id]; ok {
		v.PasswordEnc = passwordEnc
		v.HasPassword = passwordEnc != ""
		r.items[id] = v
	}
	return nil
}

func (r *inMemoryServerRepo) DeleteServer(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

type recordingSSHBroadcaster struct {
	mu     sync.Mutex
	chunks []domain.SSHTerminalOutputChunk
}

func (b *recordingSSHBroadcaster) BroadcastSSHOutput(chunk domain.SSHTerminalOutputChunk) {
	b.mu.Lock()
	b.chunks = append(b.chunks, chunk)
	b.mu.Unlock()
}

func (b *recordingSSHBroadcaster) snapshot() []domain.SSHTerminalOutputChunk {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]domain.SSHTerminalOutputChunk, len(b.chunks))
	copy(out, b.chunks)
	return out
}

func startInProcessSSHServer(t *testing.T, expectedUser, expectedPass string) (host string, port int64, getSize func() (uint32, uint32)) {
	t.Helper()

	_, hostPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate host key: %v", err)
	}
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("host signer: %v", err)
	}

	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == expectedUser && string(pass) == expectedPass {
				return &ssh.Permissions{}, nil
			}
			return nil, fmt.Errorf("invalid credentials")
		},
	}
	cfg.AddHostKey(hostSigner)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	var (
		sizeMu   sync.Mutex
		lastCols uint32
		lastRows uint32
	)
	getSize = func() (uint32, uint32) {
		sizeMu.Lock()
		defer sizeMu.Unlock()
		return lastCols, lastRows
	}

	go func() {
		for {
			rawConn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(nc net.Conn) {
				defer nc.Close()
				_, chans, reqs, err := ssh.NewServerConn(nc, cfg)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)

				for newCh := range chans {
					if newCh.ChannelType() != "session" {
						_ = newCh.Reject(ssh.UnknownChannelType, "unsupported")
						continue
					}
					ch, chReqs, err := newCh.Accept()
					if err != nil {
						continue
					}

					go func(channel ssh.Channel, requests <-chan *ssh.Request) {
						defer channel.Close()
						for req := range requests {
							switch req.Type {
							case "pty-req":
								if len(req.Payload) >= 4 {
									tLen := binary.BigEndian.Uint32(req.Payload[:4])
									off := 4 + int(tLen)
									if len(req.Payload) >= off+8 {
										cols := binary.BigEndian.Uint32(req.Payload[off : off+4])
										rows := binary.BigEndian.Uint32(req.Payload[off+4 : off+8])
										sizeMu.Lock()
										lastCols, lastRows = cols, rows
										sizeMu.Unlock()
									}
								}
								if req.WantReply {
									_ = req.Reply(true, nil)
								}
							case "window-change":
								if len(req.Payload) >= 8 {
									cols := binary.BigEndian.Uint32(req.Payload[:4])
									rows := binary.BigEndian.Uint32(req.Payload[4:8])
									sizeMu.Lock()
									lastCols, lastRows = cols, rows
									sizeMu.Unlock()
									_, _ = fmt.Fprintf(channel, "[resized %dx%d]", cols, rows)
								}
								if req.WantReply {
									_ = req.Reply(true, nil)
								}
							case "shell":
								if req.WantReply {
									_ = req.Reply(true, nil)
								}
								_, _ = channel.Write([]byte("welcome> "))
								go func() {
									buf := make([]byte, 1024)
									for {
										n, rErr := channel.Read(buf)
										if n > 0 {
											_, _ = channel.Write(buf[:n])
										}
										if rErr != nil {
											return
										}
									}
								}()
							default:
								if req.WantReply {
									_ = req.Reply(false, nil)
								}
							}
						}
					}(ch, chReqs)
				}
			}(rawConn)
		}
	}()

	h, pStr, _ := net.SplitHostPort(ln.Addr().String())
	p, _ := strconv.ParseInt(pStr, 10, 64)
	return h, p, getSize
}

func TestSSHTerminalService_HostKeyTrust_EncryptedPassword_IO_Resize_And_Close(t *testing.T) {
	repo := &inMemoryServerRepo{}
	ctx := context.Background()

	const (
		sshUser = "deploy"
		sshPass = "term-secret-2026"
	)
	host, port, getSize := startInProcessSSHServer(t, sshUser, sshPass)

	// Save server with encrypted password using isolated temp vault key
	cipher := newLocalSecretCipher(filepath.Join(t.TempDir(), "vault.key"))
	srvSvc := NewServerServiceWithCipher(repo, cipher)
	savedSrv, err := srvSvc.CreateServer(ctx, domain.ServerItem{
		Name:     "inproc-ssh",
		Host:     host,
		Port:     port,
		User:     sshUser,
		AuthType: string(domain.ServerAuthPassword),
		Password: sshPass,
	})
	if err != nil {
		t.Fatalf("CreateServer failed: %v", err)
	}

	knownHostsPath := filepath.Join(t.TempDir(), "known_hosts")
	broadcaster := &recordingSSHBroadcaster{}
	termSvc := NewSSHTerminalServiceWithOptions(repo, cipher, broadcaster, knownHostsPath)
	defer func() { _ = termSvc.CloseAll(context.Background()) }()

	// 1. First connection with strict host_key fails cleanly with host_key_required prompt
	promptRes, err := termSvc.OpenSession(ctx, domain.SSHTerminalOpenRequest{
		ServerID: savedSrv.ID,
		Cols:     100,
		Rows:     30,
	})
	if err != nil {
		t.Fatalf("expected nil err with host_key_required result, got %v", err)
	}
	if promptRes.Status != domain.SSHTerminalStatusHostKeyRequired || promptRes.HostKeyPrompt == nil || promptRes.HostKeyPrompt.Fingerprint == "" {
		t.Fatalf("expected host_key_required with fingerprint prompt, got %+v", promptRes)
	}

	// 2. Trust host key -> reconnect using stored AES-256-GCM password
	if err := trustSSHHostKeyToFile(knownHostsPath, promptRes.HostKeyPrompt.Host, promptRes.HostKeyPrompt.PublicKey); err != nil {
		t.Fatalf("trustSSHHostKeyToFile failed: %v", err)
	}

	openRes, err := termSvc.OpenSession(ctx, domain.SSHTerminalOpenRequest{
		ServerID: savedSrv.ID,
		Cols:     100,
		Rows:     30,
	})
	if err != nil {
		t.Fatalf("OpenSession after trusting host key failed: %v", err)
	}
	if openRes.Status != domain.SSHTerminalStatusConnected || openRes.SessionID == "" {
		t.Fatalf("expected connected SSH session, got %+v", openRes)
	}

	// Verify active session appears in ListSessions
	activeList, err := termSvc.ListSessions(ctx)
	if err != nil || len(activeList) != 1 || activeList[0].SessionID != openRes.SessionID {
		t.Fatalf("expected 1 active session in ListSessions, got %+v err=%v", activeList, err)
	}

	// 3. Write interactive command & poll echoed output + resize
	if err := termSvc.WriteSession(ctx, openRes.SessionID, base64.StdEncoding.EncodeToString([]byte("uname -a\n"))); err != nil {
		t.Fatalf("WriteSession failed: %v", err)
	}
	if err := termSvc.ResizeSession(ctx, openRes.SessionID, 140, 42); err != nil {
		t.Fatalf("ResizeSession failed: %v", err)
	}

	var combined strings.Builder
	var nextSeq uint64
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		poll, pErr := termSvc.PollSessionOutput(ctx, openRes.SessionID, nextSeq)
		if pErr != nil {
			t.Fatalf("PollSessionOutput failed: %v", pErr)
		}
		for _, ch := range poll.Chunks {
			if ch.Seq <= nextSeq {
				t.Fatalf("non-monotonic chunk seq %d <= %d", ch.Seq, nextSeq)
			}
			nextSeq = ch.Seq
			if ch.DataBase64 != "" {
				raw, _ := base64.StdEncoding.DecodeString(ch.DataBase64)
				combined.Write(raw)
			}
		}
		txt := combined.String()
		if strings.Contains(txt, "welcome>") && strings.Contains(txt, "uname -a") && strings.Contains(txt, "[resized 140x42]") {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	gotText := combined.String()
	if !strings.Contains(gotText, "welcome>") || !strings.Contains(gotText, "uname -a") || !strings.Contains(gotText, "[resized 140x42]") {
		t.Fatalf("expected welcome, echoed command, and resize marker; got %q", gotText)
	}
	cols, rows := getSize()
	if cols != 140 || rows != 42 {
		t.Fatalf("expected server PTY size 140x42, got %dx%d", cols, rows)
	}
	if len(broadcaster.snapshot()) == 0 {
		t.Fatalf("expected broadcaster to receive streamed output chunks")
	}

	// 4. Close session cleanly
	if err := termSvc.CloseSession(ctx, openRes.SessionID); err != nil {
		t.Fatalf("CloseSession failed: %v", err)
	}
	afterList, err := termSvc.ListSessions(ctx)
	if err != nil || len(afterList) != 0 {
		t.Fatalf("expected 0 sessions after CloseSession, got %+v err=%v", afterList, err)
	}
}

func TestSSHTerminalService_SavePasswordOnConnect(t *testing.T) {
	repo := &inMemoryServerRepo{}
	ctx := context.Background()

	const (
		sshUser = "ops"
		sshPass = "s3cr3t!"
	)
	host, port, _ := startInProcessSSHServer(t, sshUser, sshPass)

	cipher := newLocalSecretCipher(filepath.Join(t.TempDir(), "vault.key"))
	srvSvc := NewServerServiceWithCipher(repo, cipher)
	savedSrv, err := srvSvc.CreateServer(ctx, domain.ServerItem{
		Name:     "save-pw-ssh",
		Host:     host,
		Port:     port,
		User:     sshUser,
		AuthType: string(domain.ServerAuthPassword),
	})
	if err != nil {
		t.Fatalf("CreateServer failed: %v", err)
	}
	if savedSrv.HasPassword {
		t.Fatalf("expected server initially without saved password")
	}

	knownHostsPath := filepath.Join(t.TempDir(), "known_hosts")
	termSvc := NewSSHTerminalServiceWithOptions(repo, cipher, &recordingSSHBroadcaster{}, knownHostsPath)
	defer func() { _ = termSvc.CloseAll(context.Background()) }()

	strictFalse := false

	// 1. Wrong password with SavePassword: true must fail auth and MUST NOT persist password
	if _, err := termSvc.OpenSession(ctx, domain.SSHTerminalOpenRequest{
		ServerID:      savedSrv.ID,
		Password:      "wrong-pass",
		SavePassword:  true,
		StrictHostKey: &strictFalse,
	}); err == nil {
		t.Fatalf("expected authentication error for wrong password")
	}
	storedAfterFail, err := repo.GetServerByID(ctx, savedSrv.ID)
	if err != nil || storedAfterFail == nil {
		t.Fatalf("GetServerByID failed: %v", err)
	}
	if storedAfterFail.PasswordEnc != "" || storedAfterFail.HasPassword {
		t.Fatalf("wrong password must not be persisted: %+v", storedAfterFail)
	}

	// 2. Correct password with SavePassword: true persists encrypted password and reports PasswordSaved=true
	openRes, err := termSvc.OpenSession(ctx, domain.SSHTerminalOpenRequest{
		ServerID:      savedSrv.ID,
		Password:      sshPass,
		SavePassword:  true,
		StrictHostKey: &strictFalse,
	})
	if err != nil {
		t.Fatalf("OpenSession with SavePassword failed: %v", err)
	}
	if !openRes.PasswordSaved || openRes.Status != domain.SSHTerminalStatusConnected {
		t.Fatalf("expected connected with PasswordSaved=true, got %+v", openRes)
	}
	storedAfterSave, err := repo.GetServerByID(ctx, savedSrv.ID)
	if err != nil || storedAfterSave == nil {
		t.Fatalf("GetServerByID failed: %v", err)
	}
	if storedAfterSave.PasswordEnc == "" || storedAfterSave.PasswordEnc == sshPass || !storedAfterSave.HasPassword {
		t.Fatalf("expected encrypted non-plaintext PasswordEnc and HasPassword=true, got %+v", storedAfterSave)
	}
	if err := termSvc.CloseSession(ctx, openRes.SessionID); err != nil {
		t.Fatalf("CloseSession failed: %v", err)
	}

	// 3. Subsequent connect with empty Password reuses stored decrypted password
	openRes2, err := termSvc.OpenSession(ctx, domain.SSHTerminalOpenRequest{
		ServerID:      savedSrv.ID,
		StrictHostKey: &strictFalse,
	})
	if err != nil {
		t.Fatalf("second OpenSession using saved password failed: %v", err)
	}
	if openRes2.PasswordSaved || openRes2.Status != domain.SSHTerminalStatusConnected {
		t.Fatalf("expected connected with PasswordSaved=false, got %+v", openRes2)
	}
}
