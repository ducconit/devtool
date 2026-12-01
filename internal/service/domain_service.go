package service

import (
	"context"
	"fmt"

	"devtool/internal/domain"
)

type domainService struct {
	repo DomainRepository
}

// NewDomainService creates a new DomainService instance.
func NewDomainService(repo DomainRepository) DomainService {
	return &domainService{repo: repo}
}

func (s *domainService) ListDomains(ctx context.Context) ([]domain.DomainItem, error) {
	return s.repo.ListDomains(ctx)
}

func (s *domainService) CreateDomain(ctx context.Context, item domain.DomainItem) (*domain.DomainItem, error) {
	if item.ID == "" {
		item.ID = "dom_" + generateID()
	}
	if item.Status == "" {
		item.Status = string(domain.DomainStatusActive)
	}
	if item.TargetIP == "" {
		item.TargetIP = "127.0.0.1"
	}
	if item.Provider == "" {
		item.Provider = string(domain.DomainProviderLocal)
	}
	if err := item.Validate(); err != nil {
		return nil, fmt.Errorf("invalid domain: %w", err)
	}
	return s.repo.CreateDomain(ctx, item)
}

func (s *domainService) DeleteDomain(ctx context.Context, id string) error {
	return s.repo.DeleteDomain(ctx, id)
}
