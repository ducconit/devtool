package repository

import (
	"context"
	"database/sql"
	"errors"

	"devtool/internal/db"
	"devtool/internal/domain"
)

func toDomainAgent(row db.Agent) domain.Agent {
	return domain.Agent{
		ID:        row.ID,
		Name:      row.Name,
		Type:      row.Type,
		Command:   row.Command,
		WorkDir:   row.WorkDir,
		Status:    row.Status,
		EnvVars:   row.EnvVars,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *SQLiteRepository) ListAgents(ctx context.Context) ([]domain.Agent, error) {
	rows, err := r.q.ListAgents(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Agent, len(rows))
	for i, row := range rows {
		result[i] = toDomainAgent(row)
	}
	return result, nil
}

func (r *SQLiteRepository) GetAgentByID(ctx context.Context, id string) (*domain.Agent, error) {
	row, err := r.q.GetAgentByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	ag := toDomainAgent(row)
	return &ag, nil
}

func (r *SQLiteRepository) CreateAgent(ctx context.Context, a domain.Agent) (*domain.Agent, error) {
	row, err := r.q.CreateAgent(ctx, db.CreateAgentParams{
		ID:      a.ID,
		Name:    a.Name,
		Type:    a.Type,
		Command: a.Command,
		WorkDir: a.WorkDir,
		Status:  a.Status,
		EnvVars: a.EnvVars,
	})
	if err != nil {
		return nil, err
	}
	ag := toDomainAgent(row)
	return &ag, nil
}

func (r *SQLiteRepository) UpdateAgentStatus(ctx context.Context, id string, status string) error {
	return r.q.UpdateAgentStatus(ctx, db.UpdateAgentStatusParams{
		ID:     id,
		Status: status,
	})
}

func (r *SQLiteRepository) DeleteAgent(ctx context.Context, id string) error {
	return r.q.DeleteAgent(ctx, id)
}
