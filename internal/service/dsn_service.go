package service

import (
	"context"
	"fmt"

	"devtool/internal/domain"
)

type dsnService struct {
	repo DSNRepository
}

// NewDSNService creates a new DSNService instance.
func NewDSNService(repo DSNRepository) DSNService {
	return &dsnService{repo: repo}
}

func (s *dsnService) ListDSN(ctx context.Context) ([]domain.DSNRecord, error) {
	return s.repo.ListDSNRecords(ctx)
}

func (s *dsnService) CreateDSN(ctx context.Context, rec domain.DSNRecord) (*domain.DSNRecord, error) {
	if rec.ID == "" {
		rec.ID = "dsn_" + generateID()
	}
	if rec.Environment == "" {
		rec.Environment = string(domain.EnvLocal)
	}
	if err := rec.Validate(); err != nil {
		return nil, fmt.Errorf("invalid dsn: %w", err)
	}
	return s.repo.CreateDSNRecord(ctx, rec)
}

func (s *dsnService) DeleteDSN(ctx context.Context, id string) error {
	return s.repo.DeleteDSNRecord(ctx, id)
}
