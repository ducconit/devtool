package repository

import (
	"context"
	"database/sql"
	"errors"

	"devtool/internal/db"
	"devtool/internal/domain"
)

func toDomainDSNRecord(row db.DsnRecord) domain.DSNRecord {
	return domain.DSNRecord{
		ID:          row.ID,
		Name:        row.Name,
		ServiceType: row.ServiceType,
		RawDSN:      row.RawDsn,
		Environment: row.Environment,
		Notes:       row.Notes,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func (r *SQLiteRepository) ListDSNRecords(ctx context.Context) ([]domain.DSNRecord, error) {
	rows, err := r.q.ListDSNRecords(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]domain.DSNRecord, len(rows))
	for i, row := range rows {
		result[i] = toDomainDSNRecord(row)
	}
	return result, nil
}

func (r *SQLiteRepository) GetDSNByID(ctx context.Context, id string) (*domain.DSNRecord, error) {
	row, err := r.q.GetDSNByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	rec := toDomainDSNRecord(row)
	return &rec, nil
}

func (r *SQLiteRepository) CreateDSNRecord(ctx context.Context, rec domain.DSNRecord) (*domain.DSNRecord, error) {
	row, err := r.q.CreateDSNRecord(ctx, db.CreateDSNRecordParams{
		ID:          rec.ID,
		Name:        rec.Name,
		ServiceType: rec.ServiceType,
		RawDsn:      rec.RawDSN,
		Environment: rec.Environment,
		Notes:       rec.Notes,
	})
	if err != nil {
		return nil, err
	}
	res := toDomainDSNRecord(row)
	return &res, nil
}

func (r *SQLiteRepository) UpdateDSNRecord(ctx context.Context, rec domain.DSNRecord) error {
	return r.q.UpdateDSNRecord(ctx, db.UpdateDSNRecordParams{
		ID:          rec.ID,
		Name:        rec.Name,
		ServiceType: rec.ServiceType,
		RawDsn:      rec.RawDSN,
		Environment: rec.Environment,
		Notes:       rec.Notes,
	})
}

func (r *SQLiteRepository) DeleteDSNRecord(ctx context.Context, id string) error {
	return r.q.DeleteDSNRecord(ctx, id)
}
