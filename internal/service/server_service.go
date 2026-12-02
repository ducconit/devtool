package service

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"devtool/internal/domain"
)

type serverService struct {
	repo   ServerRepository
	cipher SecretCipher
}

// NewServerService creates a new ServerService instance.
func NewServerService(repo ServerRepository) ServerService {
	return &serverService{
		repo:   repo,
		cipher: newLocalSecretCipher(""),
	}
}

// NewServerServiceWithCipher creates a ServerService with an explicit SecretCipher implementation.
func NewServerServiceWithCipher(repo ServerRepository, cipher SecretCipher) ServerService {
	return &serverService{
		repo:   repo,
		cipher: cipher,
	}
}

func (s *serverService) ListServers(ctx context.Context) ([]domain.ServerItem, error) {
	items, err := s.repo.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Password = ""
		items[i].HasPassword = items[i].PasswordEnc != ""
	}
	return items, nil
}

func (s *serverService) CreateServer(ctx context.Context, srv domain.ServerItem) (*domain.ServerItem, error) {
	if srv.ID == "" {
		srv.ID = "srv_" + generateID()
	}
	if srv.Port == 0 {
		srv.Port = domain.DefaultSSHPort
	}
	if srv.AuthType == "" {
		srv.AuthType = string(domain.ServerAuthSSHKey)
	}
	if srv.AuthType != string(domain.ServerAuthSSHKey) {
		srv.KeyPath = ""
	}
	if srv.AuthType == string(domain.ServerAuthPassword) && srv.Password != "" {
		cipher := s.cipher
		if cipher == nil {
			cipher = newLocalSecretCipher("")
		}
		enc, err := cipher.Encrypt(srv.Password)
		if err != nil {
			return nil, fmt.Errorf("encrypt server password: %w", err)
		}
		srv.PasswordEnc = enc
	} else {
		srv.PasswordEnc = ""
	}
	srv.Password = ""
	if srv.User == "" {
		srv.User = "root"
	}
	if srv.Status == "" {
		srv.Status = string(domain.ServerStatusUnknown)
	}
	if err := srv.Validate(); err != nil {
		return nil, fmt.Errorf("invalid server: %w", err)
	}
	created, err := s.repo.CreateServer(ctx, srv)
	if err != nil {
		return nil, err
	}
	if created != nil {
		created.Password = ""
		created.HasPassword = created.PasswordEnc != ""
	}
	return created, nil
}

func (s *serverService) RevealServerPassword(ctx context.Context, id string) (string, error) {
	srv, err := s.repo.GetServerByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("server not found: %w", err)
	}
	if srv == nil {
		return "", fmt.Errorf("server %q not found", id)
	}
	if srv.PasswordEnc == "" {
		return "", fmt.Errorf("%w: server has no saved password", domain.ErrInvalidState)
	}
	cipher := s.cipher
	if cipher == nil {
		cipher = newLocalSecretCipher("")
	}
	return cipher.Decrypt(srv.PasswordEnc)
}

func (s *serverService) PingServer(ctx context.Context, id string) (string, error) {
	srv, err := s.repo.GetServerByID(ctx, id)
	if err != nil {
		return string(domain.ServerStatusOffline), fmt.Errorf("server not found: %w", err)
	}
	if srv == nil {
		return string(domain.ServerStatusOffline), fmt.Errorf("server %q not found", id)
	}

	target := net.JoinHostPort(srv.Host, strconv.FormatInt(srv.Port, 10))
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", target)
	if err != nil {
		_ = s.repo.UpdateServerStatus(ctx, id, string(domain.ServerStatusOffline))
		return string(domain.ServerStatusOffline), nil
	}
	_ = conn.Close()

	_ = s.repo.UpdateServerStatus(ctx, id, string(domain.ServerStatusOnline))
	return string(domain.ServerStatusOnline), nil
}

func (s *serverService) DeleteServer(ctx context.Context, id string) error {
	return s.repo.DeleteServer(ctx, id)
}
