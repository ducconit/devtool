package service

import (
	"context"
	"fmt"
	"io"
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

const sshConnectTimeout = 10 * time.Second

type sshTunnel struct {
	listener  net.Listener
	client    *ssh.Client
	agentConn io.Closer
	remote    string

	closeOnce sync.Once
	closed    chan struct{}
	wg        sync.WaitGroup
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
	cb, err := knownhosts.New(khPath)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", khPath, err)
	}
	return cb, nil
}

func buildSSHAuthMethods(conn domain.DatabaseConnection) ([]ssh.AuthMethod, io.Closer, error) {
	switch conn.SSHAuthType {
	case domain.SSHAuthPassword:
		return []ssh.AuthMethod{ssh.Password(conn.SSHPassword)}, nil, nil

	case domain.SSHAuthPrivateKey:
		expandedPath, err := expandHostVolumePath(conn.SSHPrivateKeyPath)
		if err != nil {
			return nil, nil, err
		}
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

func openSSHTunnelWithCallback(
	ctx context.Context,
	conn domain.DatabaseConnection,
	hostKeyCB ssh.HostKeyCallback,
) (*sshTunnel, error) {
	if err := conn.Validate(); err != nil {
		return nil, err
	}
	if !conn.SSHEnabled {
		return nil, fmt.Errorf("%w: ssh tunnel is not enabled on connection %q", domain.ErrInvalidState, conn.Name)
	}

	authMethods, agentConn, err := buildSSHAuthMethods(conn)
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
		Timeout:         sshConnectTimeout,
	}

	sshAddr := net.JoinHostPort(strings.TrimSpace(conn.SSHHost), fmt.Sprintf("%d", conn.SSHPort))
	dialer := &net.Dialer{Timeout: sshConnectTimeout}
	rawConn, err := dialer.DialContext(ctx, "tcp", sshAddr)
	if err != nil {
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return nil, fmt.Errorf("dial ssh server %s: %w", sshAddr, err)
	}

	c, chans, reqs, err := ssh.NewClientConn(rawConn, sshAddr, sshCfg)
	if err != nil {
		_ = rawConn.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return nil, fmt.Errorf("ssh handshake with %s: %w", sshAddr, err)
	}
	sshClient := ssh.NewClient(c, chans, reqs)

	localLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = sshClient.Close()
		if agentConn != nil {
			_ = agentConn.Close()
		}
		return nil, fmt.Errorf("bind local ssh tunnel listener: %w", err)
	}

	t := &sshTunnel{
		listener:  localLn,
		client:    sshClient,
		agentConn: agentConn,
		remote:    net.JoinHostPort(strings.TrimSpace(conn.Host), fmt.Sprintf("%d", conn.Port)),
		closed:    make(chan struct{}),
	}

	t.wg.Add(1)
	go t.acceptLoop()

	return t, nil
}

func openSSHTunnel(ctx context.Context, conn domain.DatabaseConnection) (*sshTunnel, error) {
	return openSSHTunnelWithCallback(ctx, conn, nil)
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
	defer localConn.Close()

	remoteConn, err := t.client.Dial("tcp", t.remote)
	if err != nil {
		return
	}
	defer remoteConn.Close()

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
		close(t.closed)
		if t.listener != nil {
			if err := t.listener.Close(); err != nil {
				closeErr = err
			}
		}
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
