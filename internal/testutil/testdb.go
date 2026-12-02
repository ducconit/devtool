package testutil

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"devtool/internal/database"
	"devtool/internal/db"
	"devtool/internal/repository"
)

// SetupTestDB creates a completely isolated SQLite database with a randomized file name
// inside a temporary directory. It applies all Goose migrations and registers a cleanup
// callback that closes connections and deletes the database files (*.db, *.db-shm, *.db-wal)
// when the test concludes, guaranteeing zero interaction with the developer's real database.
func SetupTestDB(t *testing.T) (*sql.DB, *repository.SQLiteRepository, string) {
	t.Helper()

	// Generate random 8-byte hex suffix for unique DB file name
	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		t.Fatalf("failed to generate random suffix: %v", err)
	}
	dbName := fmt.Sprintf("test_devtool_%s.db", hex.EncodeToString(randomBytes))
	tempDir := t.TempDir()
	t.Setenv("DEVTOOL_VAULT_KEY_PATH", filepath.Join(tempDir, "vault.key"))
	dbPath := filepath.Join(tempDir, dbName)

	sqlDB, err := database.InitDB(dbPath)
	if err != nil {
		t.Fatalf("failed to initialize test database %s: %v", dbPath, err)
	}

	// Register automated cleanup after test execution
	t.Cleanup(func() {
		_ = sqlDB.Close()
		_ = os.Remove(dbPath)
		_ = os.Remove(dbPath + "-shm")
		_ = os.Remove(dbPath + "-wal")
	})

	querier := db.New(sqlDB)
	repo := repository.NewSQLiteRepository(querier)

	return sqlDB, repo, dbPath
}
