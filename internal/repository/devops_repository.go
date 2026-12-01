package repository

import (
	"context"
	"database/sql"
	"errors"

	"devtool/internal/db"
	"devtool/internal/domain"
)

func toDomainService(row db.Service) domain.ServiceItem {
	return domain.ServiceItem{
		ID:        row.ID,
		Name:      row.Name,
		Type:      row.Type,
		Port:      row.Port,
		TargetURL: row.TargetUrl,
		Status:    row.Status,
		Metadata:  row.Metadata,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *SQLiteRepository) ListServices(ctx context.Context) ([]domain.ServiceItem, error) {
	rows, err := r.q.ListServices(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]domain.ServiceItem, len(rows))
	for i, row := range rows {
		result[i] = toDomainService(row)
	}
	return result, nil
}

func (r *SQLiteRepository) GetServiceByID(ctx context.Context, id string) (*domain.ServiceItem, error) {
	row, err := r.q.GetServiceByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	svc := toDomainService(row)
	return &svc, nil
}

func (r *SQLiteRepository) CreateService(ctx context.Context, s domain.ServiceItem) (*domain.ServiceItem, error) {
	row, err := r.q.CreateService(ctx, db.CreateServiceParams{
		ID:        s.ID,
		Name:      s.Name,
		Type:      s.Type,
		Port:      s.Port,
		TargetUrl: s.TargetURL,
		Status:    s.Status,
		Metadata:  s.Metadata,
	})
	if err != nil {
		return nil, err
	}
	svc := toDomainService(row)
	return &svc, nil
}

func (r *SQLiteRepository) UpdateServiceStatus(ctx context.Context, id string, status string) error {
	return r.q.UpdateServiceStatus(ctx, db.UpdateServiceStatusParams{
		ID:     id,
		Status: status,
	})
}

func (r *SQLiteRepository) DeleteService(ctx context.Context, id string) error {
	return r.q.DeleteService(ctx, id)
}
