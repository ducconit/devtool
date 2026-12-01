package service_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
)

func TestDatabaseClientService_SQLiteWorkflowAndImportExport(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()

	svc := service.NewDatabaseClientService(repo)
	defer func() { _ = svc.CloseAll(ctx) }()

	sqlitePath := filepath.Join(t.TempDir(), "app_test.db")

	// 1. Test connection & Save SQLite connection
	connInput := domain.DatabaseConnection{
		Name:     "Local App SQLite",
		Driver:   domain.DBDriverSQLite,
		FilePath: sqlitePath,
		Color:    "#38BDF8",
	}
	testRes, err := svc.TestDatabaseConnection(ctx, connInput)
	if err != nil || !testRes.Connected || testRes.ServerVersion == "" {
		t.Fatalf("TestDatabaseConnection failed: res=%+v err=%v", testRes, err)
	}

	saved, err := svc.SaveDatabaseConnection(ctx, connInput)
	if err != nil || saved.ID == "" {
		t.Fatalf("SaveDatabaseConnection failed: saved=%+v err=%v", saved, err)
	}

	// Reload from fresh service instance to verify persistence
	svc2 := service.NewDatabaseClientService(repo)
	defer func() { _ = svc2.CloseAll(ctx) }()
	listed, err := svc2.ListDatabaseConnections(ctx)
	if err != nil || len(listed) != 1 || listed[0].ID != saved.ID {
		t.Fatalf("ListDatabaseConnections mismatch: listed=%+v err=%v", listed, err)
	}

	// 2. Create table via ExecuteQuery
	createRes, err := svc2.ExecuteQuery(ctx, domain.DatabaseQueryRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		SQL:          `CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, email TEXT NOT NULL, role TEXT DEFAULT 'member');`,
	})
	if err != nil || createRes.IsResultSet {
		t.Fatalf("ExecuteQuery CREATE TABLE failed: res=%+v err=%v", createRes, err)
	}

	// 3. ListDatabases & ListTables & GetTableSchema
	dbs, err := svc2.ListDatabases(ctx, saved.ID)
	if err != nil || len(dbs) != 1 || dbs[0] != "main" {
		t.Fatalf("ListDatabases unexpected: %+v err=%v", dbs, err)
	}
	tables, err := svc2.ListTables(ctx, saved.ID, "main")
	if err != nil || len(tables) != 1 || tables[0].Name != "users" {
		t.Fatalf("ListTables unexpected: %+v err=%v", tables, err)
	}
	schema, err := svc2.GetTableSchema(ctx, saved.ID, "main", "main", "users")
	if err != nil || len(schema.Columns) != 3 || !schema.Columns[0].IsPrimaryKey || !strings.Contains(schema.DDL, "CREATE TABLE users") {
		t.Fatalf("GetTableSchema unexpected: %+v err=%v", schema, err)
	}

	// 4. Insert / Fetch / Update / Delete rows
	aff, err := svc2.InsertTableRow(ctx, domain.DatabaseRowMutationRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		Table:        "users",
		Values:       map[string]any{"email": "alice@example.com", "role": "admin"},
	})
	if err != nil || aff != 1 {
		t.Fatalf("InsertTableRow failed: aff=%d err=%v", aff, err)
	}
	_, _ = svc2.InsertTableRow(ctx, domain.DatabaseRowMutationRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		Table:        "users",
		Values:       map[string]any{"email": "bob@example.com", "role": "member"},
	})

	recs, err := svc2.FetchTableRecords(ctx, domain.DatabaseRecordsRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		Table:        "users",
		Page:         1,
		PageSize:     10,
		OrderBy:      "id",
		OrderDir:     "DESC",
		FilterColumn: "email",
		FilterValue:  "alice",
	})
	if err != nil || recs.TotalRows != 1 || len(recs.Rows) != 1 {
		t.Fatalf("FetchTableRecords filtered failed: %+v err=%v", recs, err)
	}

	// Reject unknown sort/filter column (SQL injection defense)
	if _, err := svc2.FetchTableRecords(ctx, domain.DatabaseRecordsRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		Table:        "users",
		OrderBy:      "id; DROP TABLE users;--",
	}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for unsafe OrderBy, got %v", err)
	}

	// Update row
	uAff, err := svc2.UpdateTableRow(ctx, domain.DatabaseRowMutationRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		Table:        "users",
		Values:       map[string]any{"role": "owner"},
		PrimaryKey:   map[string]any{"id": 1},
	})
	if err != nil || uAff != 1 {
		t.Fatalf("UpdateTableRow failed: aff=%d err=%v", uAff, err)
	}

	// Export SQL, CSV, JSON
	sqlOutPath := filepath.Join(t.TempDir(), "users_export.sql")
	sqlExp, err := svc2.ExportDatabase(ctx, domain.DatabaseExportRequest{
		ConnectionID:  saved.ID,
		Database:      "main",
		Tables:        []string{"users"},
		Format:        "sql",
		IncludeSchema: true,
		IncludeData:   true,
		OutputPath:    sqlOutPath,
	})
	if err != nil || sqlExp.RowsCount != 2 || !strings.Contains(sqlExp.Content, "INSERT INTO") {
		t.Fatalf("ExportDatabase SQL failed: %+v err=%v", sqlExp, err)
	}
	if _, statErr := os.Stat(sqlOutPath); statErr != nil {
		t.Fatalf("expected SQL export file on disk: %v", statErr)
	}

	csvExp, err := svc2.ExportDatabase(ctx, domain.DatabaseExportRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		Tables:       []string{"users"},
		Format:       "csv",
		IncludeData:  true,
	})
	if err != nil || !strings.Contains(csvExp.Content, "alice@example.com") {
		t.Fatalf("ExportDatabase CSV failed: %+v err=%v", csvExp, err)
	}

	jsonExp, err := svc2.ExportDatabase(ctx, domain.DatabaseExportRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		Tables:       []string{"users"},
		Format:       "json",
		IncludeData:  true,
	})
	if err != nil || !strings.Contains(jsonExp.Content, "owner") {
		t.Fatalf("ExportDatabase JSON failed: %+v err=%v", jsonExp, err)
	}

	// Delete row
	dAff, err := svc2.DeleteTableRow(ctx, domain.DatabaseRowMutationRequest{
		ConnectionID: saved.ID,
		Database:     "main",
		Table:        "users",
		PrimaryKey:   map[string]any{"id": 2},
	})
	if err != nil || dAff != 1 {
		t.Fatalf("DeleteTableRow failed: aff=%d err=%v", dAff, err)
	}

	// Import SQL (rollback on failure vs commit on valid) & CSV
	impRes, err := svc2.ImportDatabase(ctx, domain.DatabaseImportRequest{
		ConnectionID:   saved.ID,
		Database:       "main",
		Format:         "sql",
		Content:        `INSERT INTO users (email, role) VALUES ('carol@example.com', 'viewer');`,
		UseTransaction: true,
	})
	if err != nil || impRes.StatementsExecuted != 1 || impRes.RowsAffected != 1 {
		t.Fatalf("ImportDatabase SQL failed: %+v err=%v", impRes, err)
	}

	impCSV, err := svc2.ImportDatabase(ctx, domain.DatabaseImportRequest{
		ConnectionID:   saved.ID,
		Database:       "main",
		Table:          "users",
		Format:         "csv",
		Content:        "email,role\ndave@example.com,editor\n",
		UseTransaction: true,
	})
	if err != nil || impCSV.RowsAffected != 1 {
		t.Fatalf("ImportDatabase CSV failed: %+v err=%v", impCSV, err)
	}

	// Verify ReadOnly blocks ExecuteQuery write
	saved.ReadOnly = true
	_, err = svc2.SaveDatabaseConnection(ctx, *saved)
	if err != nil {
		t.Fatalf("enable ReadOnly failed: %v", err)
	}
	if _, err := svc2.ExecuteQuery(ctx, domain.DatabaseQueryRequest{
		ConnectionID: saved.ID,
		SQL:          "DELETE FROM users",
	}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ReadOnly rejection, got %v", err)
	}
	// Select still works in ReadOnly mode
	qSel, err := svc2.ExecuteQuery(ctx, domain.DatabaseQueryRequest{
		ConnectionID: saved.ID,
		SQL:          "SELECT COUNT(*) AS cnt FROM users",
	})
	if err != nil || len(qSel.Rows) != 1 || qSel.Rows[0][0] != int64(3) {
		t.Fatalf("ReadOnly SELECT failed: res=%+v err=%v", qSel, err)
	}

	// Delete connection
	if err := svc2.DeleteDatabaseConnection(ctx, saved.ID); err != nil {
		t.Fatalf("DeleteDatabaseConnection failed: %v", err)
	}
	afterDel, err := svc2.ListDatabaseConnections(ctx)
	if err != nil || len(afterDel) != 0 {
		t.Fatalf("expected empty list after delete, got %+v err=%v", afterDel, err)
	}
}
