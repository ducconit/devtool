package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"

	"devtool/migrations"
)

// InitDB initializes SQLite database, creates required folders, and applies migrations.
func InitDB(customPath string) (*sql.DB, error) {
	dbPath := customPath
	if dbPath == "" {
		dbPath = os.Getenv("DEVTOOL_DB_PATH")
	}
	if dbPath == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			dbPath = filepath.Join(".", "data", "devtool.db")
		} else {
			dbPath = filepath.Join(homeDir, ".devtool", "devtool.db")
		}
	}

	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	// Restrict database file permissions to user-only (0600)
	if fi, err := os.Stat(dbPath); err == nil && !fi.IsDir() {
		_ = os.Chmod(dbPath, 0600)
	}

	// SQLite single-writer safety
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Execute migrations automatically
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("sqlite3"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to set goose dialect: %w", err)
	}

	if err := goose.Up(db, "."); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run goose migrations: %w", err)
	}

	return db, nil
}
