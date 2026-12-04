package repository

import (
	"devtool/internal/db"
	"devtool/internal/service"
)

// SQLiteRepository provides database access implementing all consumer-side repository interfaces.
type SQLiteRepository struct {
	q db.Querier
}

// Ensure interface implementations
var _ service.AgentRepository = (*SQLiteRepository)(nil)
var _ service.DevOpsRepository = (*SQLiteRepository)(nil)
var _ service.DomainRepository = (*SQLiteRepository)(nil)
var _ service.DSNRepository = (*SQLiteRepository)(nil)
var _ service.ServerRepository = (*SQLiteRepository)(nil)
var _ service.SettingsRepository = (*SQLiteRepository)(nil)
var _ service.VietQRRepository = (*SQLiteRepository)(nil)

// NewSQLiteRepository creates a new SQLiteRepository using sqlc Querier.
func NewSQLiteRepository(q db.Querier) *SQLiteRepository {
	return &SQLiteRepository{q: q}
}
