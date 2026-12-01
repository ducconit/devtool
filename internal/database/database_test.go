package database_test

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"devtool/internal/database"
)

func TestInitDB_IsolatedRandomDB(t *testing.T) {
	// Generate random name for ephemeral test DB
	randomBytes := make([]byte, 8)
	_, _ = rand.Read(randomBytes)
	dbName := fmt.Sprintf("random_test_%s.db", hex.EncodeToString(randomBytes))

	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, dbName)

	db, err := database.InitDB(dbPath)
	if err != nil {
		t.Fatalf("expected no error initializing db, got %v", err)
	}

	// Verify all Goose migration tables were created
	var agentTableCount int
	err = db.QueryRow("SELECT COUNT(*) FROM agents").Scan(&agentTableCount)
	if err != nil {
		t.Fatalf("failed to query agents table: %v", err)
	}

	var dsnTableCount int
	err = db.QueryRow("SELECT COUNT(*) FROM dsn_records").Scan(&dsnTableCount)
	if err != nil {
		t.Fatalf("failed to query dsn_records table: %v", err)
	}

	// Explicit cleanup and deletion
	db.Close()
	_ = os.Remove(dbPath)
	_ = os.Remove(dbPath + "-shm")
	_ = os.Remove(dbPath + "-wal")

	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Errorf("expected test database %s to be deleted after test", dbPath)
	}
}
