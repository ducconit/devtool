package service

import (
	"context"
	"fmt"

	"devtool/internal/domain"
)

type devOpsService struct {
	repo DevOpsRepository
}

// NewDevOpsService creates a new DevOpsService instance.
func NewDevOpsService(repo DevOpsRepository) DevOpsService {
	return &devOpsService{repo: repo}
}

func (s *devOpsService) ListServices(ctx context.Context) ([]domain.ServiceItem, error) {
	return s.repo.ListServices(ctx)
}

func (s *devOpsService) CreateService(ctx context.Context, svc domain.ServiceItem) (*domain.ServiceItem, error) {
	if svc.ID == "" {
		svc.ID = "svc_" + generateID()
	}
	if svc.Status == "" {
		svc.Status = string(domain.ServiceStatusActive)
	}
	if svc.Metadata == "" {
		svc.Metadata = "{}"
	}
	if err := svc.Validate(); err != nil {
		return nil, fmt.Errorf("invalid service: %w", err)
	}
	return s.repo.CreateService(ctx, svc)
}

func (s *devOpsService) ToggleService(ctx context.Context, id string) error {
	svc, err := s.repo.GetServiceByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get service: %w", err)
	}
	if svc == nil {
		return fmt.Errorf("service %q not found", id)
	}
	nextStatus := string(domain.ServiceStatusActive)
	if svc.Status == string(domain.ServiceStatusActive) {
		nextStatus = string(domain.ServiceStatusStopped)
	}
	return s.repo.UpdateServiceStatus(ctx, id, nextStatus)
}

func (s *devOpsService) DeleteService(ctx context.Context, id string) error {
	return s.repo.DeleteService(ctx, id)
}
