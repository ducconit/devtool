-- +goose Up
-- Add created_at DESC indexes to optimize sorting and listing operations
CREATE INDEX IF NOT EXISTS idx_agents_created_at ON agents(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_services_created_at ON services(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_domains_created_at ON domains(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_dsn_records_created_at ON dsn_records(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_servers_created_at ON servers(created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_servers_created_at;
DROP INDEX IF EXISTS idx_dsn_records_created_at;
DROP INDEX IF EXISTS idx_domains_created_at;
DROP INDEX IF EXISTS idx_services_created_at;
DROP INDEX IF EXISTS idx_agents_created_at;
