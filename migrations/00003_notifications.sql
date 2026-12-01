-- +goose Up
-- Create notifications table for local persistent alerts and notification center
CREATE TABLE IF NOT EXISTS notifications (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    message TEXT NOT NULL,
    level TEXT NOT NULL DEFAULT 'info',       -- 'info', 'success', 'warning', 'error'
    category TEXT NOT NULL DEFAULT 'system',  -- 'agent', 'devops', 'server', 'system'
    action_type TEXT NOT NULL DEFAULT '',     -- 'navigate', 'url'
    action_payload TEXT NOT NULL DEFAULT '',  -- json or target identifier
    is_read INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notifications_is_read ON notifications(is_read);

-- +goose Down
DROP INDEX IF EXISTS idx_notifications_is_read;
DROP INDEX IF EXISTS idx_notifications_created_at;
DROP TABLE IF EXISTS notifications;
