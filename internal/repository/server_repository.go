package repository

import (
	"context"
	"database/sql"
	"errors"

	"devtool/internal/db"
	"devtool/internal/domain"
)

func toDomainServer(row db.Server) domain.ServerItem {
	return domain.ServerItem{
		ID:          row.ID,
		Name:        row.Name,
		Host:        row.Host,
		Port:        row.Port,
		User:        row.User,
		AuthType:    row.AuthType,
		KeyPath:     row.KeyPath,
		PasswordEnc: row.PasswordEnc,
		HasPassword: row.PasswordEnc != "",
		Status:      row.Status,
		Tags:        row.Tags,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func (r *SQLiteRepository) ListServers(ctx context.Context) ([]domain.ServerItem, error) {
	rows, err := r.q.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]domain.ServerItem, len(rows))
	for i, row := range rows {
		result[i] = toDomainServer(row)
	}
	return result, nil
}

func (r *SQLiteRepository) GetServerByID(ctx context.Context, id string) (*domain.ServerItem, error) {
	row, err := r.q.GetServerByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	srv := toDomainServer(row)
	return &srv, nil
}

func (r *SQLiteRepository) CreateServer(ctx context.Context, s domain.ServerItem) (*domain.ServerItem, error) {
	row, err := r.q.CreateServer(ctx, db.CreateServerParams{
		ID:          s.ID,
		Name:        s.Name,
		Host:        s.Host,
		Port:        s.Port,
		User:        s.User,
		AuthType:    s.AuthType,
		KeyPath:     s.KeyPath,
		PasswordEnc: s.PasswordEnc,
		Status:      s.Status,
		Tags:        s.Tags,
	})
	if err != nil {
		return nil, err
	}
	srv := toDomainServer(row)
	return &srv, nil
}

func (r *SQLiteRepository) UpdateServerStatus(ctx context.Context, id string, status string) error {
	return r.q.UpdateServerStatus(ctx, db.UpdateServerStatusParams{
		ID:     id,
		Status: status,
	})
}

func (r *SQLiteRepository) UpdateServerPassword(ctx context.Context, id string, passwordEnc string) error {
	return r.q.UpdateServerPassword(ctx, db.UpdateServerPasswordParams{
		PasswordEnc: passwordEnc,
		ID:          id,
	})
}

func (r *SQLiteRepository) DeleteServer(ctx context.Context, id string) error {
	return r.q.DeleteServer(ctx, id)
}
