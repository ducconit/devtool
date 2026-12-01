package service

import (
	"context"
	"fmt"

	"devtool/internal/domain"
)

type agentService struct {
	repo AgentRepository
}

// NewAgentService creates a new AgentService instance.
func NewAgentService(repo AgentRepository) AgentService {
	return &agentService{repo: repo}
}

func (s *agentService) ListAgents(ctx context.Context) ([]domain.Agent, error) {
	return s.repo.ListAgents(ctx)
}

func (s *agentService) GetAgent(ctx context.Context, id string) (*domain.Agent, error) {
	return s.repo.GetAgentByID(ctx, id)
}

func (s *agentService) CreateAgent(ctx context.Context, a domain.Agent) (*domain.Agent, error) {
	if a.ID == "" {
		a.ID = "ag_" + generateID()
	}
	if a.Name == "" {
		a.Name = "Unnamed Agent"
	}
	if a.Status == "" {
		a.Status = string(domain.AgentStatusStopped)
	}
	if a.EnvVars == "" {
		a.EnvVars = "{}"
	}
	if err := a.Validate(); err != nil {
		return nil, fmt.Errorf("invalid agent: %w", err)
	}
	return s.repo.CreateAgent(ctx, a)
}

func (s *agentService) StartAgent(ctx context.Context, id string) error {
	return s.repo.UpdateAgentStatus(ctx, id, string(domain.AgentStatusRunning))
}

func (s *agentService) StopAgent(ctx context.Context, id string) error {
	return s.repo.UpdateAgentStatus(ctx, id, string(domain.AgentStatusStopped))
}

func (s *agentService) DeleteAgent(ctx context.Context, id string) error {
	return s.repo.DeleteAgent(ctx, id)
}
