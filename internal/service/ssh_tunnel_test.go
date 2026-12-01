package service

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"devtool/internal/domain"
	"golang.org/x/crypto/ssh"
)

func TestSSHTunnel_ForwardsTrafficAndClosesCleanly(t *testing.T) {
	// 1. Start local TCP echo server pretending to be remote PostgreSQL/MySQL
	echoLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen echo failed: %v", err)
	}
	defer echoLn.Close()

	go func() {
		for {
			c, err := echoLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_, _ = io.Copy(conn, conn)
			}(c)
		}
	}()

	echoHost, echoPortStr, _ := net.SplitHostPort(echoLn.Addr().String())
	echoPort, _ := strconv.Atoi(echoPortStr)

	// 2. Generate ephemeral Ed25519 host key + client key
	_, hostPriv, _ := ed25519.GenerateKey(rand.Reader)
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("host signer failed: %v", err)
	}

	clientPub, clientPriv, _ := ed25519.GenerateKey(rand.Reader)
	sshClientPub, _ := ssh.NewPublicKey(clientPub)
	privPEM, err := ssh.MarshalPrivateKey(clientPriv, "")
	if err != nil {
		t.Fatalf("marshal client key failed: %v", err)
	}
	keyPath := filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(privPEM), 0o600); err != nil {
		t.Fatalf("write temp key failed: %v", err)
	}

	// 3. Start embedded SSH server supporting direct-tcpip forwarding
	srvCfg := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if string(key.Marshal()) == string(sshClientPub.Marshal()) {
				return &ssh.Permissions{}, nil
			}
			return nil, fmt.Errorf("unauthorized key")
		},
	}
	srvCfg.AddHostKey(hostSigner)

	sshLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh failed: %v", err)
	}
	defer sshLn.Close()

	go func() {
		for {
			raw, err := sshLn.Accept()
			if err != nil {
				return
			}
			go func(nc net.Conn) {
				_, chans, reqs, err := ssh.NewServerConn(nc, srvCfg)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for newChan := range chans {
					if newChan.ChannelType() != "direct-tcpip" {
						_ = newChan.Reject(ssh.UnknownChannelType, "unsupported")
						continue
					}
					var payload struct {
						DestAddr string
						DestPort uint32
						OrigAddr string
						OrigPort uint32
					}
					if err := ssh.Unmarshal(newChan.ExtraData(), &payload); err != nil {
						_ = newChan.Reject(ssh.ConnectionFailed, "bad payload")
						continue
					}
					dest := net.JoinHostPort(payload.DestAddr, fmt.Sprintf("%d", payload.DestPort))
					targetConn, err := net.Dial("tcp", dest)
					if err != nil {
						_ = newChan.Reject(ssh.ConnectionFailed, err.Error())
						continue
					}
					ch, reqs2, err := newChan.Accept()
					if err != nil {
						_ = targetConn.Close()
						continue
					}
					go ssh.DiscardRequests(reqs2)
					go func() {
						_, _ = io.Copy(targetConn, ch)
						if tc, ok := targetConn.(*net.TCPConn); ok {
							_ = tc.CloseWrite()
						}
					}()
					go func() {
						_, _ = io.Copy(ch, targetConn)
						_ = ch.CloseWrite()
						_ = ch.Close()
					}()
				}
			}(raw)
		}
	}()

	sshHost, sshPortStr, _ := net.SplitHostPort(sshLn.Addr().String())
	sshPort, _ := strconv.Atoi(sshPortStr)

	// 4. Open tunnel and round-trip payload through it
	connCfg := domain.DatabaseConnection{
		Name:              "Test Tunnel",
		Driver:            domain.DBDriverPostgres,
		Host:              echoHost,
		Port:              echoPort,
		Username:          "pg",
		SSHEnabled:        true,
		SSHHost:           sshHost,
		SSHPort:           sshPort,
		SSHUser:           "tester",
		SSHAuthType:       domain.SSHAuthPrivateKey,
		SSHPrivateKeyPath: keyPath,
	}

	tunnel, err := openSSHTunnelWithCallback(context.Background(), connCfg, ssh.FixedHostKey(hostSigner.PublicKey()))
	if err != nil {
		t.Fatalf("openSSHTunnel failed: %v", err)
	}

	localHost, localPort := tunnel.LocalHostPort()
	if localPort == 0 {
		t.Fatal("expected non-zero local tunnel port")
	}

	clientConn, err := net.Dial("tcp", net.JoinHostPort(localHost, strconv.Itoa(localPort)))
	if err != nil {
		t.Fatalf("dial local tunnel port failed: %v", err)
	}

	msg := "ping-through-ssh-tunnel"
	if _, err := io.WriteString(clientConn, msg); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if tcpConn, ok := clientConn.(*net.TCPConn); ok {
		_ = tcpConn.CloseWrite()
	}
	resp, err := io.ReadAll(clientConn)
	_ = clientConn.Close()
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if strings.TrimSpace(string(resp)) != msg {
		t.Fatalf("expected echoed %q, got %q", msg, string(resp))
	}

	if err := tunnel.Close(); err != nil {
		t.Fatalf("close tunnel failed: %v", err)
	}
	// Idempotent close
	if err := tunnel.Close(); err != nil {
		t.Fatalf("second close failed: %v", err)
	}
}

func TestSSHTunnel_HandshakeTimeoutOnStalledServer(t *testing.T) {
	stalledLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen stalled server failed: %v", err)
	}
	defer stalledLn.Close()

	accepted := make(chan net.Conn, 1)
	go func() {
		c, acceptErr := stalledLn.Accept()
		if acceptErr == nil {
			accepted <- c
		}
	}()
	defer func() {
		select {
		case c := <-accepted:
			_ = c.Close()
		default:
		}
	}()

	host, portStr, _ := net.SplitHostPort(stalledLn.Addr().String())
	port, _ := strconv.Atoi(portStr)

	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

	var logMu sync.Mutex
	var logs []string
	start := time.Now()
	_, err = openSSHTunnelWithOptions(
		ctx,
		domain.DatabaseConnection{
			Name:        "Stalled Bastion",
			Driver:      domain.DBDriverPostgres,
			Host:        "127.0.0.1",
			Port:        5432,
			Username:    "pg",
			SSHEnabled:  true,
			SSHHost:     host,
			SSHPort:     port,
			SSHUser:     "ubuntu",
			SSHAuthType: domain.SSHAuthPassword,
			SSHPassword: "secret",
		},
		ssh.InsecureIgnoreHostKey(),
		func(msg string) {
			logMu.Lock()
			logs = append(logs, msg)
			logMu.Unlock()
		},
	)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected stalled SSH handshake to return timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !strings.Contains(strings.ToLower(err.Error()), "timed out") {
		t.Fatalf("expected timeout error, got: %v", err)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("handshake timeout took too long: %s", elapsed)
	}
	if len(logs) == 0 {
		t.Fatal("expected diagnostic logs from SSH handshake attempt")
	}
}

func TestSSHTunnel_RemoteForwardErrorIsCapturedAndLogged(t *testing.T) {
	_, hostPriv, _ := ed25519.GenerateKey(rand.Reader)
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("host signer failed: %v", err)
	}

	srvCfg := &ssh.ServerConfig{NoClientAuth: true}
	srvCfg.AddHostKey(hostSigner)

	sshLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh failed: %v", err)
	}
	defer sshLn.Close()

	go func() {
		for {
			raw, acceptErr := sshLn.Accept()
			if acceptErr != nil {
				return
			}
			go func(nc net.Conn) {
				_, chans, reqs, sErr := ssh.NewServerConn(nc, srvCfg)
				if sErr != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for newChan := range chans {
					_ = newChan.Reject(ssh.ConnectionFailed, "target refused")
				}
			}(raw)
		}
	}()

	sshHost, sshPortStr, _ := net.SplitHostPort(sshLn.Addr().String())
	sshPort, _ := strconv.Atoi(sshPortStr)

	var logMu sync.Mutex
	var logs []string
	tunnel, err := openSSHTunnelWithOptions(
		context.Background(),
		domain.DatabaseConnection{
			Name:        "Forward Error Tunnel",
			Driver:      domain.DBDriverPostgres,
			Host:        "10.10.0.50",
			Port:        5432,
			Username:    "pg",
			SSHEnabled:  true,
			SSHHost:     sshHost,
			SSHPort:     sshPort,
			SSHUser:     "tester",
			SSHAuthType: domain.SSHAuthPassword,
			SSHPassword: "pw",
		},
		ssh.FixedHostKey(hostSigner.PublicKey()),
		func(msg string) {
			logMu.Lock()
			logs = append(logs, msg)
			logMu.Unlock()
		},
	)
	if err != nil {
		t.Fatalf("openSSHTunnel failed: %v", err)
	}
	defer func() { _ = tunnel.Close() }()

	localHost, localPort := tunnel.LocalHostPort()
	clientConn, err := net.Dial("tcp", net.JoinHostPort(localHost, strconv.Itoa(localPort)))
	if err != nil {
		t.Fatalf("dial local tunnel port failed: %v", err)
	}
	_, _ = io.ReadAll(clientConn)
	_ = clientConn.Close()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if tunnel.LastForwardError() != nil {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	fwdErr := tunnel.LastForwardError()
	if fwdErr == nil || !strings.Contains(fwdErr.Error(), "target refused") {
		t.Fatalf("expected LastForwardError containing 'target refused', got: %v", fwdErr)
	}

	logMu.Lock()
	joinedLogs := strings.Join(logs, "\n")
	logMu.Unlock()
	if !strings.Contains(joinedLogs, "target refused") {
		t.Fatalf("expected captured logs to contain forward error, got:\n%s", joinedLogs)
	}
}

func TestSSHTunnel_StrictHostKeyPromptAndTrustFlow(t *testing.T) {
	_, hostPriv, _ := ed25519.GenerateKey(rand.Reader)
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("host signer failed: %v", err)
	}

	srvCfg := &ssh.ServerConfig{NoClientAuth: true}
	srvCfg.AddHostKey(hostSigner)

	sshLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh failed: %v", err)
	}
	defer sshLn.Close()

	go func() {
		for {
			raw, aErr := sshLn.Accept()
			if aErr != nil {
				return
			}
			go func(nc net.Conn) {
				_, chans, reqs, sErr := ssh.NewServerConn(nc, srvCfg)
				if sErr != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				go func() {
					for ch := range chans {
						_ = ch.Reject(ssh.UnknownChannelType, "unused")
					}
				}()
			}(raw)
		}
	}()

	sshHost, sshPortStr, _ := net.SplitHostPort(sshLn.Addr().String())
	sshPort, _ := strconv.Atoi(sshPortStr)
	khPath := filepath.Join(t.TempDir(), "known_hosts")

	connCfg := domain.DatabaseConnection{
		Name:             "Strict TOFU SSH",
		Driver:           domain.DBDriverPostgres,
		Host:             "127.0.0.1",
		Port:             5432,
		SSHEnabled:       true,
		SSHHost:          sshHost,
		SSHPort:          sshPort,
		SSHUser:          "ubuntu",
		SSHAuthType:      domain.SSHAuthPassword,
		SSHPassword:      "pw",
		SSHStrictHostKey: true,
	}

	// 1. Unknown host key in non-existent known_hosts triggers interactive Prompt (Mismatch=false)
	cb1, err := resolveSSHHostKeyCallbackFromFile(true, khPath)
	if err != nil {
		t.Fatalf("resolveSSHHostKeyCallbackFromFile failed: %v", err)
	}
	_, err = openSSHTunnelWithOptions(context.Background(), connCfg, cb1, nil)
	if err == nil {
		t.Fatal("expected strict known_hosts error on unknown key")
	}
	var hkErr *sshHostKeyVerificationError
	if !errors.As(err, &hkErr) {
		t.Fatalf("expected *sshHostKeyVerificationError, got %T (%v)", err, err)
	}
	if hkErr.Prompt.Mismatch {
		t.Fatalf("expected Mismatch=false for unknown host key, got true")
	}
	expectedFP := ssh.FingerprintSHA256(hostSigner.PublicKey())
	if hkErr.Prompt.Fingerprint != expectedFP {
		t.Fatalf("expected fingerprint %q, got %q", expectedFP, hkErr.Prompt.Fingerprint)
	}

	// 2. Trusting adds entry with 0600 mode and is idempotent on repeat
	if err := trustSSHHostKeyToFile(khPath, hkErr.Prompt.Host, hkErr.Prompt.PublicKey); err != nil {
		t.Fatalf("trustSSHHostKeyToFile failed: %v", err)
	}
	if err := trustSSHHostKeyToFile(khPath, hkErr.Prompt.Host, hkErr.Prompt.PublicKey); err != nil {
		t.Fatalf("second trustSSHHostKeyToFile failed: %v", err)
	}
	rawKH, err := os.ReadFile(khPath)
	if err != nil {
		t.Fatalf("read known_hosts failed: %v", err)
	}
	if strings.Count(strings.TrimSpace(string(rawKH)), "\n") != 0 {
		t.Fatalf("expected exactly 1 deduplicated entry in known_hosts, got:\n%s", string(rawKH))
	}
	st, err := os.Stat(khPath)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("expected known_hosts mode 0600, got %v (err=%v)", st.Mode().Perm(), err)
	}

	// 3. Reconnecting with strict known_hosts now succeeds cleanly
	cb2, err := resolveSSHHostKeyCallbackFromFile(true, khPath)
	if err != nil {
		t.Fatalf("second resolveSSHHostKeyCallbackFromFile failed: %v", err)
	}
	tunnel, err := openSSHTunnelWithOptions(context.Background(), connCfg, cb2, nil)
	if err != nil {
		t.Fatalf("expected strict connection to succeed after trusting host key, got: %v", err)
	}
	_ = tunnel.Close()

	// 4. Different server key for same host sets Mismatch=true
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	otherSigner, _ := ssh.NewSignerFromKey(otherPriv)
	cb3, err := resolveSSHHostKeyCallbackFromFile(true, khPath)
	if err != nil {
		t.Fatalf("third resolveSSHHostKeyCallbackFromFile failed: %v", err)
	}
	mismatchErr := cb3(net.JoinHostPort(sshHost, strconv.Itoa(sshPort)), sshLn.Addr(), otherSigner.PublicKey())
	var hkMismatch *sshHostKeyVerificationError
	if !errors.As(mismatchErr, &hkMismatch) || !hkMismatch.Prompt.Mismatch {
		t.Fatalf("expected Mismatch=true for changed key, got %v", mismatchErr)
	}

	// 5. Reject malformed host or key input
	if err := trustSSHHostKeyToFile(khPath, "bad host\n", hkErr.Prompt.PublicKey); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for invalid host, got %v", err)
	}
	if err := trustSSHHostKeyToFile(khPath, hkErr.Prompt.Host, "not-a-valid-key"); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for invalid public key, got %v", err)
	}
}
