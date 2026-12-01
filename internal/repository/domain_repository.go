package repository

import (
	"context"
	"database/sql"
	"errors"

	"devtool/internal/db"
	"devtool/internal/domain"
)

func toDomainDomain(row db.Domain) domain.DomainItem {
	return domain.DomainItem{
		ID:         row.ID,
		DomainName: row.DomainName,
		TargetIP:   row.TargetIp,
		Provider:   row.Provider,
		Status:     row.Status,
		SSLEnabled: row.SslEnabled != 0,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
}

func (r *SQLiteRepository) ListDomains(ctx context.Context) ([]domain.DomainItem, error) {
	rows, err := r.q.ListDomains(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]domain.DomainItem, len(rows))
	for i, row := range rows {
		result[i] = toDomainDomain(row)
	}
	return result, nil
}

func (r *SQLiteRepository) GetDomainByID(ctx context.Context, id string) (*domain.DomainItem, error) {
	row, err := r.q.GetDomainByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	dom := toDomainDomain(row)
	return &dom, nil
}

func (r *SQLiteRepository) CreateDomain(ctx context.Context, d domain.DomainItem) (*domain.DomainItem, error) {
	var sslInt int64
	if d.SSLEnabled {
		sslInt = 1
	}
	row, err := r.q.CreateDomain(ctx, db.CreateDomainParams{
		ID:         d.ID,
		DomainName: d.DomainName,
		TargetIp:   d.TargetIP,
		Provider:   d.Provider,
		Status:     d.Status,
		SslEnabled: sslInt,
	})
	if err != nil {
		return nil, err
	}
	dom := toDomainDomain(row)
	return &dom, nil
}

func (r *SQLiteRepository) UpdateDomainStatus(ctx context.Context, id string, status string) error {
	return r.q.UpdateDomainStatus(ctx, db.UpdateDomainStatusParams{
		ID:     id,
		Status: status,
	})
}

func (r *SQLiteRepository) DeleteDomain(ctx context.Context, id string) error {
	return r.q.DeleteDomain(ctx, id)
}
