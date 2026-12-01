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
	repo ServerRepository
}

// NewServerService creates a new ServerService instance.
func NewServerService(repo ServerRepository) ServerService {
	return &serverService{repo: repo}
}

func (s *serverService) ListServers(ctx context.Context) ([]domain.ServerItem, error) {
	return s.repo.ListServers(ctx)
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
	if srv.User == "" {
		srv.User = "root"
	}
	if srv.Status == "" {
		srv.Status = string(domain.ServerStatusUnknown)
	}
	if err := srv.Validate(); err != nil {
		return nil, fmt.Errorf("invalid server: %w", err)
	}
	return s.repo.CreateServer(ctx, srv)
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
