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

-- --- Payment: VietQR Projects ---

-- name: ListVietQRProjects :many
SELECT * FROM payment_vietqr_projects ORDER BY created_at DESC, id DESC;

-- name: GetVietQRProjectByID :one
SELECT * FROM payment_vietqr_projects WHERE id = ? LIMIT 1;

-- name: GetVietQRProjectByUsername :one
SELECT * FROM payment_vietqr_projects WHERE vietqr_username = ? LIMIT 1;

-- name: CreateVietQRProject :one
INSERT INTO payment_vietqr_projects (
    id, name, description,
    vietqr_username, vietqr_password, jwt_secret, token_ttl_seconds,
    callback_base_url, callback_token_path, callback_sync_path,
    callback_username, callback_password,
    default_bank_code, default_bank_account, default_account_name, enabled,
    created_at, updated_at
) VALUES (
    ?, ?, ?,
    ?, ?, ?, ?,
    ?, ?, ?,
    ?, ?,
    ?, ?, ?, ?,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
RETURNING *;

-- name: UpdateVietQRProject :one
UPDATE payment_vietqr_projects
SET name = ?,
    description = ?,
    token_ttl_seconds = ?,
    callback_base_url = ?,
    callback_token_path = ?,
    callback_sync_path = ?,
    callback_username = ?,
    callback_password = ?,
    default_bank_code = ?,
    default_bank_account = ?,
    default_account_name = ?,
    enabled = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: UpdateVietQRProjectCredentials :one
UPDATE payment_vietqr_projects
SET vietqr_username = ?,
    vietqr_password = ?,
    jwt_secret = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteVietQRProject :exec
DELETE FROM payment_vietqr_projects WHERE id = ?;

-- --- Payment: VietQR Transactions ---

-- name: CreateVietQRTransaction :one
INSERT INTO payment_vietqr_transactions (
    id, project_id, transaction_ref_id, reference_number, order_id,
    bank_code, bank_name, bank_account, user_bank_name, amount, content,
    qr_type, trans_type, terminal_code, sub_terminal_code, service_code,
    url_link, note, sign, va_account, qr_code, qr_link,
    status, paid_at, callback_status, callback_attempts,
    last_callback_http_status, last_callback_error, last_callback_request,
    last_callback_response, partner_ref_transaction_id, last_callback_at,
    created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?,
    ?, ?, ?,
    ?, ?, ?,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
RETURNING *;

-- name: GetVietQRTransactionByID :one
SELECT * FROM payment_vietqr_transactions WHERE id = ? LIMIT 1;

-- name: GetVietQRTransactionByRefID :one
SELECT * FROM payment_vietqr_transactions WHERE transaction_ref_id = ? LIMIT 1;

-- name: FindLatestPendingVietQRTransaction :one
SELECT * FROM payment_vietqr_transactions
WHERE project_id = ?
  AND bank_account = ?
  AND LOWER(content) = LOWER(?)
  AND status = 'PENDING'
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: UpdateVietQRTransactionPayment :one
UPDATE payment_vietqr_transactions
SET status = ?,
    paid_at = ?,
    reference_number = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: UpdateVietQRTransactionCallback :one
UPDATE payment_vietqr_transactions
SET callback_status = ?,
    callback_attempts = ?,
    last_callback_http_status = ?,
    last_callback_error = ?,
    last_callback_request = ?,
    last_callback_response = ?,
    partner_ref_transaction_id = ?,
    last_callback_at = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: UpdateVietQRTransactionStatus :one
UPDATE payment_vietqr_transactions
SET status = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteVietQRTransaction :exec
DELETE FROM payment_vietqr_transactions WHERE id = ?;

-- name: ListVietQRTransactions :many
SELECT * FROM payment_vietqr_transactions
WHERE (CAST(sqlc.arg(project_id) AS TEXT) = '' OR project_id = CAST(sqlc.arg(project_id) AS TEXT))
  AND (CAST(sqlc.arg(status) AS TEXT) = '' OR status = CAST(sqlc.arg(status) AS TEXT))
  AND (CAST(sqlc.arg(callback_status) AS TEXT) = '' OR callback_status = CAST(sqlc.arg(callback_status) AS TEXT))
  AND (
    CAST(sqlc.arg(search) AS TEXT) = ''
    OR LOWER(id) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(order_id) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(content) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(bank_account) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(reference_number) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(user_bank_name) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
  )
ORDER BY created_at DESC, id DESC
LIMIT CAST(sqlc.arg(limit_val) AS INTEGER) OFFSET CAST(sqlc.arg(offset_val) AS INTEGER);

-- name: CountVietQRTransactions :one
SELECT COUNT(*) AS total_count FROM payment_vietqr_transactions
WHERE (CAST(sqlc.arg(project_id) AS TEXT) = '' OR project_id = CAST(sqlc.arg(project_id) AS TEXT))
  AND (CAST(sqlc.arg(status) AS TEXT) = '' OR status = CAST(sqlc.arg(status) AS TEXT))
  AND (CAST(sqlc.arg(callback_status) AS TEXT) = '' OR callback_status = CAST(sqlc.arg(callback_status) AS TEXT))
  AND (
    CAST(sqlc.arg(search) AS TEXT) = ''
    OR LOWER(id) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(order_id) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(content) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(bank_account) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(reference_number) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
    OR LOWER(user_bank_name) LIKE '%' || LOWER(CAST(sqlc.arg(search) AS TEXT)) || '%'
  );

-- name: GetVietQRTransactionStats :one
SELECT
    COUNT(*) AS total_count,
    CAST(COALESCE(SUM(CASE WHEN status = 'PENDING' THEN 1 ELSE 0 END), 0) AS INTEGER) AS pending_count,
    CAST(COALESCE(SUM(CASE WHEN status = 'PAID' THEN 1 ELSE 0 END), 0) AS INTEGER) AS paid_count,
    CAST(COALESCE(SUM(CASE WHEN callback_status = 'FAILED' THEN 1 ELSE 0 END), 0) AS INTEGER) AS failed_callback_count,
    CAST(COALESCE(SUM(CASE WHEN status = 'PAID' THEN amount ELSE 0 END), 0) AS INTEGER) AS total_paid_amount
FROM payment_vietqr_transactions
WHERE (CAST(sqlc.arg(project_id) AS TEXT) = '' OR project_id = CAST(sqlc.arg(project_id) AS TEXT));
