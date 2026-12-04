-- +goose Up
CREATE TABLE IF NOT EXISTS payment_vietqr_projects (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    vietqr_username TEXT NOT NULL UNIQUE,
    vietqr_password TEXT NOT NULL,
    jwt_secret TEXT NOT NULL,
    token_ttl_seconds INTEGER NOT NULL DEFAULT 300,
    callback_base_url TEXT NOT NULL DEFAULT '',
    callback_token_path TEXT NOT NULL DEFAULT '/api/token_generate',
    callback_sync_path TEXT NOT NULL DEFAULT '/bank/api/transaction-sync',
    callback_username TEXT NOT NULL DEFAULT '',
    callback_password TEXT NOT NULL DEFAULT '',
    default_bank_code TEXT NOT NULL DEFAULT 'MB',
    default_bank_account TEXT NOT NULL DEFAULT '0852240768',
    default_account_name TEXT NOT NULL DEFAULT 'DEVTOOL LOCAL MERCHANT',
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS payment_vietqr_transactions (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    transaction_ref_id TEXT NOT NULL UNIQUE,
    reference_number TEXT NOT NULL DEFAULT '',
    order_id TEXT NOT NULL DEFAULT '',
    bank_code TEXT NOT NULL,
    bank_name TEXT NOT NULL DEFAULT '',
    bank_account TEXT NOT NULL,
    user_bank_name TEXT NOT NULL DEFAULT '',
    amount INTEGER NOT NULL DEFAULT 0,
    content TEXT NOT NULL,
    qr_type INTEGER NOT NULL DEFAULT 0,
    trans_type TEXT NOT NULL DEFAULT 'C',
    terminal_code TEXT NOT NULL DEFAULT '',
    sub_terminal_code TEXT NOT NULL DEFAULT '',
    service_code TEXT NOT NULL DEFAULT '',
    url_link TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    sign TEXT NOT NULL DEFAULT '',
    va_account TEXT NOT NULL DEFAULT '',
    qr_code TEXT NOT NULL DEFAULT '',
    qr_link TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'PENDING',
    paid_at DATETIME,
    callback_status TEXT NOT NULL DEFAULT 'NONE',
    callback_attempts INTEGER NOT NULL DEFAULT 0,
    last_callback_http_status INTEGER NOT NULL DEFAULT 0,
    last_callback_error TEXT NOT NULL DEFAULT '',
    last_callback_request TEXT NOT NULL DEFAULT '',
    last_callback_response TEXT NOT NULL DEFAULT '',
    partner_ref_transaction_id TEXT NOT NULL DEFAULT '',
    last_callback_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (project_id) REFERENCES payment_vietqr_projects(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_payment_vietqr_tx_project_created
    ON payment_vietqr_transactions(project_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_payment_vietqr_tx_status
    ON payment_vietqr_transactions(status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_payment_vietqr_tx_lookup
    ON payment_vietqr_transactions(project_id, bank_account, content);

-- +goose Down
DROP INDEX IF EXISTS idx_payment_vietqr_tx_lookup;
DROP INDEX IF EXISTS idx_payment_vietqr_tx_status;
DROP INDEX IF EXISTS idx_payment_vietqr_tx_project_created;
DROP TABLE IF EXISTS payment_vietqr_transactions;
DROP TABLE IF EXISTS payment_vietqr_projects;
