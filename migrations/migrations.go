package migrations

import "embed"

// FS embeds all migration files for Goose migrations.
//
//go:embed *.sql
var FS embed.FS
