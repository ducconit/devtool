package service

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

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
