package repository

import (
	"context"
	"database/sql"
	"errors"

	"devtool/internal/db"
)

func (r *SQLiteRepository) GetAllSettings(ctx context.Context) (map[string]string, error) {
	rows, err := r.q.GetAllSettings(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[string]string, len(rows))
	for _, row := range rows {
		result[row.Key] = row.Value
	}
	return result, nil
}

func (r *SQLiteRepository) GetSetting(ctx context.Context, key string) (string, error) {
	val, err := r.q.GetSetting(ctx, key)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return val, nil
}

func (r *SQLiteRepository) SetSetting(ctx context.Context, key string, value string) error {
	return r.q.UpsertSetting(ctx, db.UpsertSettingParams{
		Key:   key,
		Value: value,
	})
}
