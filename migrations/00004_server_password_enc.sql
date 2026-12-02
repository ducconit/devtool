-- +goose Up
ALTER TABLE servers ADD COLUMN password_enc TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE servers DROP COLUMN password_enc;
