-- name: ListAgents :many
SELECT * FROM agents ORDER BY created_at DESC;

-- name: GetAgentByID :one
SELECT * FROM agents WHERE id = ? LIMIT 1;

-- name: CreateAgent :one
INSERT INTO agents (id, name, type, command, work_dir, status, env_vars, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: UpdateAgentStatus :exec
UPDATE agents
SET status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteAgent :exec
DELETE FROM agents WHERE id = ?;

-- name: ListServices :many
SELECT * FROM services ORDER BY created_at DESC;

-- name: GetServiceByID :one
SELECT * FROM services WHERE id = ? LIMIT 1;

-- name: CreateService :one
INSERT INTO services (id, name, type, port, target_url, status, metadata, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: UpdateServiceStatus :exec
UPDATE services
SET status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteService :exec
DELETE FROM services WHERE id = ?;

-- name: ListDomains :many
SELECT * FROM domains ORDER BY created_at DESC;

-- name: GetDomainByID :one
SELECT * FROM domains WHERE id = ? LIMIT 1;

-- name: CreateDomain :one
INSERT INTO domains (id, domain_name, target_ip, provider, status, ssl_enabled, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: UpdateDomainStatus :exec
UPDATE domains
SET status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteDomain :exec
DELETE FROM domains WHERE id = ?;

-- name: ListDSNRecords :many
SELECT * FROM dsn_records ORDER BY created_at DESC;

-- name: GetDSNByID :one
SELECT * FROM dsn_records WHERE id = ? LIMIT 1;

-- name: CreateDSNRecord :one
INSERT INTO dsn_records (id, name, service_type, raw_dsn, environment, notes, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: UpdateDSNRecord :exec
UPDATE dsn_records
SET name = ?, service_type = ?, raw_dsn = ?, environment = ?, notes = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteDSNRecord :exec
DELETE FROM dsn_records WHERE id = ?;

-- name: ListServers :many
SELECT * FROM servers ORDER BY created_at DESC;

-- name: GetServerByID :one
SELECT * FROM servers WHERE id = ? LIMIT 1;

-- name: CreateServer :one
INSERT INTO servers (id, name, host, port, user, auth_type, key_path, password_enc, status, tags, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: UpdateServerStatus :exec
UPDATE servers
SET status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: UpdateServerPassword :exec
UPDATE servers
SET password_enc = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteServer :exec
DELETE FROM servers WHERE id = ?;

-- name: GetSetting :one
SELECT value FROM settings WHERE key = ? LIMIT 1;

-- name: GetAllSettings :many
SELECT key, value FROM settings ORDER BY key ASC;

-- name: UpsertSetting :exec
INSERT INTO settings (key, value, updated_at)
VALUES (?, ?, CURRENT_TIMESTAMP)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP;

-- name: ListNotifications :many
SELECT * FROM notifications ORDER BY created_at DESC LIMIT ?;

-- name: ListUnreadNotifications :many
SELECT * FROM notifications WHERE is_read = 0 ORDER BY created_at DESC LIMIT ?;

-- name: GetNotificationByID :one
SELECT * FROM notifications WHERE id = ? LIMIT 1;

-- name: CreateNotification :one
INSERT INTO notifications (id, title, message, level, category, action_type, action_payload, is_read, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
RETURNING *;

-- name: MarkNotificationAsRead :exec
UPDATE notifications SET is_read = 1 WHERE id = ?;

-- name: MarkAllNotificationsAsRead :exec
UPDATE notifications SET is_read = 1 WHERE is_read = 0;

-- name: DeleteNotification :exec
DELETE FROM notifications WHERE id = ?;

-- name: ClearAllNotifications :exec
DELETE FROM notifications;

-- name: GetUnreadNotificationCount :one
SELECT COUNT(*) FROM notifications WHERE is_read = 0;
