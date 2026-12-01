package service_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
	"golang.org/x/crypto/ssh"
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

func TestDatabaseClientService_TestConnectionDiagnosticsAndFailure(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()

	svc := service.NewDatabaseClientService(repo)
	defer func() { _ = svc.CloseAll(ctx) }()

	// 1. Valid SQLite connection populates diagnostic Logs and returns nil error
	sqlitePath := filepath.Join(t.TempDir(), "diag.db")
	okRes, err := svc.TestDatabaseConnection(ctx, domain.DatabaseConnection{
		Name:     "Diag SQLite",
		Driver:   domain.DBDriverSQLite,
		FilePath: sqlitePath,
	})
	if err != nil {
		t.Fatalf("expected nil RPC error on valid TestDatabaseConnection, got: %v", err)
	}
	if !okRes.Connected || len(okRes.Logs) == 0 {
		t.Fatalf("expected Connected=true and diagnostic logs, got: %+v", okRes)
	}

	// 2. Unreachable TCP port returns Connected=false, populated Message & Logs, and nil error for UI rendering
	ln, listenErr := net.Listen("tcp", "127.0.0.1:0")
	if listenErr != nil {
		t.Fatalf("reserve ephemeral port: %v", listenErr)
	}
	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	_ = ln.Close()

	failRes, err := svc.TestDatabaseConnection(ctx, domain.DatabaseConnection{
		Name:     "Unreachable PG",
		Driver:   domain.DBDriverPostgres,
		Host:     host,
		Port:     port,
		Username: "postgres",
		Database: "postgres",
	})
	if err != nil {
		t.Fatalf("expected nil RPC error so frontend receives diagnostic logs, got: %v", err)
	}
	if failRes.Connected {
		t.Fatalf("expected Connected=false on closed port, got: %+v", failRes)
	}
	if strings.TrimSpace(failRes.Message) == "" {
		t.Fatalf("expected diagnostic failure Message, got empty in %+v", failRes)
	}
	if len(failRes.Logs) < 2 {
		t.Fatalf("expected diagnostic step Logs on failure, got: %+v", failRes.Logs)
	}
}

func TestDatabaseClientService_TestDatabaseSSHTunnel(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()

	svc := service.NewDatabaseClientService(repo)
	defer func() { _ = svc.CloseAll(ctx) }()

	// Closed DB port (SSH test should STILL succeed because TestDatabaseSSHTunnel checks SSH only)
	closedLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen closed probe failed: %v", err)
	}
	host, closedPortStr, _ := net.SplitHostPort(closedLn.Addr().String())
	closedPort, _ := strconv.Atoi(closedPortStr)
	_ = closedLn.Close()

	// Ephemeral embedded SSH bastion supporting password auth
	_, hostPriv, _ := ed25519.GenerateKey(rand.Reader)
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("host signer failed: %v", err)
	}
	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == "deploy" && string(pass) == "secret-pw" {
				return &ssh.Permissions{}, nil
			}
			return nil, fmt.Errorf("bad credentials")
		},
	}
	srvCfg.AddHostKey(hostSigner)

	sshLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh failed: %v", err)
	}
	defer sshLn.Close()
	go func() {
		for {
			raw, aErr := sshLn.Accept()
			if aErr != nil {
				return
			}
			go func(nc net.Conn) {
				_, chans, reqs, sErr := ssh.NewServerConn(nc, srvCfg)
				if sErr != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for ch := range chans {
					_ = ch.Reject(ssh.UnknownChannelType, "unused")
				}
			}(raw)
		}
	}()
	sshHost, sshPortStr, _ := net.SplitHostPort(sshLn.Addr().String())
	sshPort, _ := strconv.Atoi(sshPortStr)

	// 1. Valid SSH (even with unreachable DB target port) -> Connected=true, TunnelActive=true
	okRes, err := svc.TestDatabaseSSHTunnel(ctx, domain.DatabaseConnection{
		Name:        "Valid SSH",
		Driver:      domain.DBDriverPostgres,
		Host:        host,
		Port:        closedPort,
		SSHEnabled:  true,
		SSHHost:     sshHost,
		SSHPort:     sshPort,
		SSHUser:     "deploy",
		SSHAuthType: domain.SSHAuthPassword,
		SSHPassword: "secret-pw",
	})
	if err != nil {
		t.Fatalf("expected nil RPC error, got %v", err)
	}
	if !okRes.Connected || !okRes.TunnelActive || okRes.ServerVersion == "" || len(okRes.Logs) == 0 {
		t.Fatalf("expected SSH Connected=true even when DB port closed, got %+v", okRes)
	}

	// 2. Bad SSH password -> Connected=false, TunnelActive=false
	badAuthRes, err := svc.TestDatabaseSSHTunnel(ctx, domain.DatabaseConnection{
		Name:        "Bad Auth SSH",
		Driver:      domain.DBDriverPostgres,
		Host:        host,
		Port:        closedPort,
		SSHEnabled:  true,
		SSHHost:     sshHost,
		SSHPort:     sshPort,
		SSHUser:     "deploy",
		SSHAuthType: domain.SSHAuthPassword,
		SSHPassword: "wrong-pw",
	})
	if err != nil {
		t.Fatalf("expected nil RPC error, got %v", err)
	}
	if badAuthRes.Connected || badAuthRes.TunnelActive || len(badAuthRes.Logs) == 0 {
		t.Fatalf("expected SSH Connected=false for wrong SSH password, got %+v", badAuthRes)
	}

	// 3. Unreachable bastion -> Connected=false, TunnelActive=false
	sshFailRes, err := svc.TestDatabaseSSHTunnel(ctx, domain.DatabaseConnection{
		Name:        "Bad SSH",
		Driver:      domain.DBDriverPostgres,
		Host:        host,
		Port:        closedPort,
		SSHEnabled:  true,
		SSHHost:     sshHost,
		SSHPort:     closedPort,
		SSHUser:     "deploy",
		SSHAuthType: domain.SSHAuthPassword,
		SSHPassword: "secret-pw",
	})
	if err != nil {
		t.Fatalf("expected nil RPC error, got %v", err)
	}
	if sshFailRes.Connected || sshFailRes.TunnelActive || len(sshFailRes.Logs) == 0 {
		t.Fatalf("expected Connected=false, TunnelActive=false for closed bastion, got %+v", sshFailRes)
	}
}
