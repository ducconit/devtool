package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"devtool/internal/domain"
	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

const (
	dbConnectionsConfigKey = "db_connections_v1"
	dbConnectTimeout       = 25 * time.Second
	dbPingTimeout          = 20 * time.Second
	dbQueryTimeout         = 30 * time.Second
	dbVersionQueryTimeout  = 10 * time.Second
	dbDefaultQueryLimit    = 1000
	dbMaxQueryLimit        = 5000
	dbDefaultPageSize      = 50
	dbMaxPageSize          = 500
	dbMaxInlineExportBytes = 4 * 1024 * 1024
	dbMaxImportFileBytes   = 50 * 1024 * 1024
)

type connTraceLogger struct {
	mu    sync.Mutex
	start time.Time
	lines []string
}

func newConnTraceLogger() *connTraceLogger {
	return &connTraceLogger{start: time.Now()}
}

func (l *connTraceLogger) Add(msg string) {
	if l == nil || strings.TrimSpace(msg) == "" {
		return
	}
	elapsed := time.Since(l.start).Milliseconds()
	l.mu.Lock()
	l.lines = append(l.lines, fmt.Sprintf("[+%dms] %s", elapsed, msg))
	l.mu.Unlock()
}

func (l *connTraceLogger) Addf(format string, args ...any) {
	l.Add(fmt.Sprintf(format, args...))
}

func (l *connTraceLogger) Lines() []string {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]string, len(l.lines))
	copy(out, l.lines)
	return out
}

type cachedDBSession struct {
	db        *sql.DB
	tunnel    *sshTunnel
	signature string
}

type databaseClientManager struct {
	mu           sync.Mutex
	settingsRepo SettingsRepository
	sessions     map[string]*cachedDBSession
}

// NewDatabaseClientService creates a multi-driver DatabaseClientService with persistent connections and SSH tunnels.
func NewDatabaseClientService(settingsRepo SettingsRepository) DatabaseClientService {
	return &databaseClientManager{
		settingsRepo: settingsRepo,
		sessions:     make(map[string]*cachedDBSession),
	}
}

func generateDBConnID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "db-" + hex.EncodeToString(b)
}

func normalizeDatabaseConnection(conn domain.DatabaseConnection) domain.DatabaseConnection {
	conn.ID = strings.TrimSpace(conn.ID)
	conn.Name = strings.TrimSpace(conn.Name)
	conn.Driver = strings.ToLower(strings.TrimSpace(conn.Driver))
	conn.Host = strings.TrimSpace(conn.Host)
	conn.Username = strings.TrimSpace(conn.Username)
	conn.Database = strings.TrimSpace(conn.Database)
	conn.FilePath = strings.TrimSpace(conn.FilePath)
	conn.SSLMode = strings.TrimSpace(conn.SSLMode)
	conn.Color = strings.TrimSpace(conn.Color)
	conn.SSHHost = strings.TrimSpace(conn.SSHHost)
	conn.SSHUser = strings.TrimSpace(conn.SSHUser)
	conn.SSHAuthType = strings.TrimSpace(conn.SSHAuthType)
	conn.SSHPrivateKeyPath = strings.TrimSpace(conn.SSHPrivateKeyPath)

	if conn.Driver != domain.DBDriverSQLite {
		if conn.Host == "" {
			conn.Host = "127.0.0.1"
		}
		if conn.Port == 0 {
			switch conn.Driver {
			case domain.DBDriverPostgres:
				conn.Port = 5432
			case domain.DBDriverMySQL, domain.DBDriverMariaDB:
				conn.Port = 3306
			}
		}
	}
	if conn.SSHEnabled {
		if conn.SSHPort == 0 {
			conn.SSHPort = 22
		}
		if conn.SSHAuthType == "" {
			conn.SSHAuthType = domain.SSHAuthPrivateKey
		}
	}
	return conn
}

func (m *databaseClientManager) loadConnectionsLocked(ctx context.Context) ([]domain.DatabaseConnection, error) {
	raw, err := m.settingsRepo.GetSetting(ctx, dbConnectionsConfigKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows") {
			return []domain.DatabaseConnection{}, nil
		}
		return nil, fmt.Errorf("load database connections: %w", err)
	}
	if strings.TrimSpace(raw) == "" {
		return []domain.DatabaseConnection{}, nil
	}

	var list []domain.DatabaseConnection
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return []domain.DatabaseConnection{}, nil
	}
	return list, nil
}

func (m *databaseClientManager) saveConnectionsLocked(ctx context.Context, list []domain.DatabaseConnection) error {
	data, err := json.Marshal(list)
	if err != nil {
		return fmt.Errorf("marshal database connections: %w", err)
	}
	return m.settingsRepo.SetSetting(ctx, dbConnectionsConfigKey, string(data))
}

func (m *databaseClientManager) findConnectionLocked(ctx context.Context, id string) (domain.DatabaseConnection, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return domain.DatabaseConnection{}, fmt.Errorf("%w: connection_id is required", domain.ErrInvalidState)
	}
	list, err := m.loadConnectionsLocked(ctx)
	if err != nil {
		return domain.DatabaseConnection{}, err
	}
	for _, c := range list {
		if c.ID == trimmed {
			return c, nil
		}
	}
	return domain.DatabaseConnection{}, fmt.Errorf("%w: unknown database connection %q", domain.ErrInvalidState, id)
}

func connectionSignature(c domain.DatabaseConnection, targetDB string) string {
	raw := fmt.Sprintf("%s|%s|%d|%s|%s|%s|%s|%s|%v|%s|%d|%s|%s|%s|%s|%s|%v",
		c.Driver, c.Host, c.Port, c.Username, c.Password, targetDB, c.FilePath, c.SSLMode,
		c.SSHEnabled, c.SSHHost, c.SSHPort, c.SSHUser, c.SSHAuthType, c.SSHPassword, c.SSHPrivateKeyPath, c.SSHPassphrase, c.SSHStrictHostKey)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func buildSQLDriverAndDSN(conn domain.DatabaseConnection, host string, port int, targetDB string) (string, string, error) {
	dbName := strings.TrimSpace(targetDB)
	if dbName == "" {
		dbName = strings.TrimSpace(conn.Database)
	}

	switch conn.Driver {
	case domain.DBDriverPostgres:
		if dbName == "" {
			dbName = "postgres"
		}
		sslMode := strings.TrimSpace(conn.SSLMode)
		if sslMode == "" {
			sslMode = "disable"
		}
		u := &url.URL{
			Scheme: "postgres",
			Host:   fmt.Sprintf("%s:%d", host, port),
			Path:   "/" + dbName,
		}
		if conn.Username != "" || conn.Password != "" {
			if conn.Password != "" {
				u.User = url.UserPassword(conn.Username, conn.Password)
			} else {
				u.User = url.User(conn.Username)
			}
		}
		q := url.Values{}
		q.Set("sslmode", sslMode)
		q.Set("connect_timeout", "20")
		u.RawQuery = q.Encode()
		return "pgx", u.String(), nil

	case domain.DBDriverMySQL, domain.DBDriverMariaDB:
		cfg := mysql.NewConfig()
		cfg.User = conn.Username
		cfg.Passwd = conn.Password
		cfg.Net = "tcp"
		cfg.Addr = fmt.Sprintf("%s:%d", host, port)
		cfg.DBName = dbName
		cfg.ParseTime = true
		cfg.Timeout = dbPingTimeout
		cfg.ReadTimeout = dbQueryTimeout
		cfg.WriteTimeout = dbQueryTimeout
		cfg.MultiStatements = false
		if strings.EqualFold(conn.SSLMode, "require") || strings.EqualFold(conn.SSLMode, "true") {
			cfg.TLSConfig = "true"
		} else if strings.EqualFold(conn.SSLMode, "skip-verify") {
			cfg.TLSConfig = "skip-verify"
		}
		return "mysql", cfg.FormatDSN(), nil

	case domain.DBDriverSQLite:
		fp, err := expandHostVolumePath(conn.FilePath)
		if err != nil {
			return "", "", err
		}
		return "sqlite", fp, nil

	default:
		return "", "", fmt.Errorf("%w: unsupported driver %q", domain.ErrInvalidState, conn.Driver)
	}
}

func openRawDBSessionWithLogs(ctx context.Context, conn domain.DatabaseConnection, targetDB string) (*sql.DB, *sshTunnel, []string, error) {
	trace := newConnTraceLogger()
	conn = normalizeDatabaseConnection(conn)
	if err := conn.Validate(); err != nil {
		trace.Addf("[error] Validation failed: %v", err)
		return nil, nil, trace.Lines(), err
	}

	connectCtx, cancel := context.WithTimeout(ctx, dbConnectTimeout)
	defer cancel()

	effectiveDB := strings.TrimSpace(targetDB)
	if effectiveDB == "" {
		effectiveDB = conn.Database
	}
	if conn.Driver == domain.DBDriverSQLite {
		trace.Addf("[db] Opening sqlite file %q (timeout=%s)", conn.FilePath, dbConnectTimeout)
	} else {
		trace.Addf("[db] Connecting driver=%s target=%s:%d db=%q ssl=%q ssh=%t (timeout=%s)",
			conn.Driver, conn.Host, conn.Port, effectiveDB, conn.SSLMode, conn.SSHEnabled, dbConnectTimeout)
	}

	dialHost := conn.Host
	dialPort := conn.Port
	var tunnel *sshTunnel
	if conn.SSHEnabled && conn.Driver != domain.DBDriverSQLite {
		var err error
		tunnel, err = openSSHTunnelWithOptions(connectCtx, conn, nil, trace.Add)
		if err != nil {
			trace.Addf("[error] %v", err)
			slog.Warn("database ssh tunnel failed", "connection", conn.Name, "ssh_host", conn.SSHHost, "ssh_port", conn.SSHPort, "error", err)
			return nil, nil, trace.Lines(), err
		}
		dialHost, dialPort = tunnel.LocalHostPort()
	}

	driverName, dsn, err := buildSQLDriverAndDSN(conn, dialHost, dialPort, targetDB)
	if err != nil {
		if tunnel != nil {
			_ = tunnel.Close()
		}
		trace.Addf("[error] Build DSN failed: %v", err)
		return nil, nil, trace.Lines(), err
	}

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		if tunnel != nil {
			_ = tunnel.Close()
		}
		wrapped := fmt.Errorf("open %s connection: %w", conn.Driver, err)
		trace.Addf("[error] %v", wrapped)
		slog.Warn("sql.Open failed", "driver", conn.Driver, "error", err)
		return nil, nil, trace.Lines(), wrapped
	}

	if conn.Driver == domain.DBDriverSQLite {
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
	} else {
		db.SetMaxOpenConns(4)
		db.SetMaxIdleConns(2)
		db.SetConnMaxLifetime(10 * time.Minute)
	}

	if conn.Driver == domain.DBDriverSQLite {
		trace.Add("[db] Verifying sqlite connection...")
	} else {
		trace.Addf("[db] Pinging %s via %s:%d (timeout=%s)...", conn.Driver, dialHost, dialPort, dbPingTimeout)
	}

	pingCtx, pingCancel := context.WithTimeout(connectCtx, dbPingTimeout)
	defer pingCancel()
	if err := db.PingContext(pingCtx); err != nil {
		var fwdErr error
		if tunnel != nil {
			fwdErr = tunnel.LastForwardError()
		}
		_ = db.Close()
		if tunnel != nil {
			_ = tunnel.Close()
		}

		var wrapped error
		switch {
		case fwdErr != nil:
			wrapped = fmt.Errorf("ssh tunnel forward to %s:%d failed: %w (db ping: %v)", conn.Host, conn.Port, fwdErr, err)
		case errors.Is(connectCtx.Err(), context.DeadlineExceeded) || errors.Is(pingCtx.Err(), context.DeadlineExceeded):
			if conn.Driver == domain.DBDriverSQLite {
				wrapped = fmt.Errorf("connection timed out after %s opening sqlite %q: %w", dbConnectTimeout, conn.FilePath, err)
			} else {
				wrapped = fmt.Errorf("connection timed out after %s while pinging %s (%s:%d): %w", dbConnectTimeout, conn.Driver, conn.Host, conn.Port, err)
			}
		default:
			if conn.Driver == domain.DBDriverSQLite {
				wrapped = fmt.Errorf("open sqlite %q: %w", conn.FilePath, err)
			} else {
				wrapped = fmt.Errorf("ping %s server (%s:%d): %w", conn.Driver, conn.Host, conn.Port, err)
			}
		}
		trace.Addf("[error] %v", wrapped)
		slog.Warn("database ping failed", "connection", conn.Name, "driver", conn.Driver, "host", conn.Host, "port", conn.Port, "ssh", conn.SSHEnabled, "error", wrapped)
		return nil, nil, trace.Lines(), wrapped
	}

	trace.Add("[db] Ping succeeded")

	if conn.Driver == domain.DBDriverSQLite {
		_, _ = db.ExecContext(connectCtx, "PRAGMA busy_timeout = 5000;")
		_, _ = db.ExecContext(connectCtx, "PRAGMA foreign_keys = ON;")
	}

	return db, tunnel, trace.Lines(), nil
}

func openRawDBSession(ctx context.Context, conn domain.DatabaseConnection, targetDB string) (*sql.DB, *sshTunnel, error) {
	db, tunnel, _, err := openRawDBSessionWithLogs(ctx, conn, targetDB)
	return db, tunnel, err
}

func (m *databaseClientManager) closeSessionsForConnLocked(connID string) {
	prefix := connID + "|"
	for key, sess := range m.sessions {
		if key == connID || strings.HasPrefix(key, prefix) {
			if sess.db != nil {
				_ = sess.db.Close()
			}
			if sess.tunnel != nil {
				_ = sess.tunnel.Close()
			}
			delete(m.sessions, key)
		}
	}
}

func (m *databaseClientManager) getSessionDB(ctx context.Context, connID, targetDB string) (domain.DatabaseConnection, *sql.DB, error) {
	m.mu.Lock()
	conn, err := m.findConnectionLocked(ctx, connID)
	if err != nil {
		m.mu.Unlock()
		return domain.DatabaseConnection{}, nil, err
	}
	conn = normalizeDatabaseConnection(conn)

	effectiveDB := strings.TrimSpace(targetDB)
	if effectiveDB == "" {
		effectiveDB = conn.Database
	}
	if conn.Driver == domain.DBDriverSQLite {
		effectiveDB = "main"
	}

	sessKey := conn.ID + "|" + effectiveDB
	sig := connectionSignature(conn, effectiveDB)
	if existing, ok := m.sessions[sessKey]; ok && existing.signature == sig && existing.db != nil {
		db := existing.db
		m.mu.Unlock()
		pingCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		pingErr := db.PingContext(pingCtx)
		cancel()
		if pingErr == nil {
			return conn, db, nil
		}
		m.mu.Lock()
		if current, ok2 := m.sessions[sessKey]; ok2 && current == existing {
			if current.db != nil {
				_ = current.db.Close()
			}
			if current.tunnel != nil {
				_ = current.tunnel.Close()
			}
			delete(m.sessions, sessKey)
		}
		m.mu.Unlock()
	} else {
		m.mu.Unlock()
	}

	db, tunnel, _, err := openRawDBSessionWithLogs(ctx, conn, effectiveDB)
	if err != nil {
		slog.Warn("database session open failed", "connection_id", connID, "database", effectiveDB, "driver", conn.Driver, "ssh", conn.SSHEnabled, "error", err)
		return domain.DatabaseConnection{}, nil, err
	}

	m.mu.Lock()
	if old, exists := m.sessions[sessKey]; exists {
		if old.db != nil {
			_ = old.db.Close()
		}
		if old.tunnel != nil {
			_ = old.tunnel.Close()
		}
	}
	m.sessions[sessKey] = &cachedDBSession{
		db:        db,
		tunnel:    tunnel,
		signature: sig,
	}
	m.mu.Unlock()

	return conn, db, nil
}

func (m *databaseClientManager) ListDatabaseConnections(ctx context.Context) ([]domain.DatabaseConnection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loadConnectionsLocked(ctx)
}

func (m *databaseClientManager) SaveDatabaseConnection(ctx context.Context, input domain.DatabaseConnection) (*domain.DatabaseConnection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	conn := normalizeDatabaseConnection(input)
	if err := conn.Validate(); err != nil {
		return nil, err
	}

	list, err := m.loadConnectionsLocked(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().Format(time.RFC3339)
	if conn.ID == "" {
		conn.ID = generateDBConnID()
		conn.CreatedAt = now
		conn.UpdatedAt = now
		list = append(list, conn)
	} else {
		foundIdx := -1
		for i, existing := range list {
			if existing.ID == conn.ID {
				foundIdx = i
				if conn.CreatedAt == "" {
					conn.CreatedAt = existing.CreatedAt
				}
				break
			}
		}
		if conn.CreatedAt == "" {
			conn.CreatedAt = now
		}
		conn.UpdatedAt = now
		if foundIdx >= 0 {
			list[foundIdx] = conn
		} else {
			list = append(list, conn)
		}
		m.closeSessionsForConnLocked(conn.ID)
	}

	if err := m.saveConnectionsLocked(ctx, list); err != nil {
		return nil, err
	}
	out := conn
	return &out, nil
}

func (m *databaseClientManager) DeleteDatabaseConnection(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return fmt.Errorf("%w: connection id is required", domain.ErrInvalidState)
	}
	list, err := m.loadConnectionsLocked(ctx)
	if err != nil {
		return err
	}

	next := make([]domain.DatabaseConnection, 0, len(list))
	found := false
	for _, c := range list {
		if c.ID == trimmed {
			found = true
			continue
		}
		next = append(next, c)
	}
	if !found {
		return fmt.Errorf("%w: database connection %q not found", domain.ErrInvalidState, trimmed)
	}

	m.closeSessionsForConnLocked(trimmed)
	return m.saveConnectionsLocked(ctx, next)
}

func extractHostKeyPrompt(err error) *domain.SSHHostKeyPrompt {
	var hkErr *sshHostKeyVerificationError
	if errors.As(err, &hkErr) {
		p := hkErr.Prompt
		return &p
	}
	return nil
}

func (m *databaseClientManager) TestDatabaseConnection(ctx context.Context, conn domain.DatabaseConnection) (domain.DatabaseConnectionTestResult, error) {
	start := time.Now()
	db, tunnel, logs, err := openRawDBSessionWithLogs(ctx, conn, "")
	if err != nil {
		return domain.DatabaseConnectionTestResult{
			Connected:     false,
			LatencyMs:     time.Since(start).Milliseconds(),
			TunnelActive:  conn.SSHEnabled,
			Message:       err.Error(),
			Logs:          logs,
			HostKeyPrompt: extractHostKeyPrompt(err),
		}, nil
	}
	defer db.Close()
	if tunnel != nil {
		defer tunnel.Close()
	}

	var version string
	query := "SELECT version()"
	if conn.Driver == domain.DBDriverSQLite {
		query = "SELECT sqlite_version()"
	}
	verCtx, verCancel := context.WithTimeout(ctx, dbVersionQueryTimeout)
	defer verCancel()
	if qErr := db.QueryRowContext(verCtx, query).Scan(&version); qErr != nil {
		logs = append(logs, fmt.Sprintf("[+%dms] [warn] Version query failed: %v", time.Since(start).Milliseconds(), qErr))
	}
	if version == "" {
		version = conn.Driver
	}

	latencyMs := time.Since(start).Milliseconds()
	logs = append(logs, fmt.Sprintf("[+%dms] [db] Ready: %s", latencyMs, version))
	slog.Info("database connection verified", "driver", conn.Driver, "ssh", tunnel != nil, "latency_ms", latencyMs)

	return domain.DatabaseConnectionTestResult{
		Connected:     true,
		ServerVersion: version,
		LatencyMs:     latencyMs,
		TunnelActive:  tunnel != nil,
		Message:       "Connection verified",
		Logs:          logs,
	}, nil
}

func (m *databaseClientManager) TestDatabaseSSHTunnel(ctx context.Context, conn domain.DatabaseConnection) (domain.DatabaseConnectionTestResult, error) {
	start := time.Now()
	trace := newConnTraceLogger()

	conn.SSHEnabled = true
	if strings.TrimSpace(conn.Name) == "" {
		conn.Name = "SSH Tunnel Test"
	}
	if strings.TrimSpace(conn.Driver) == "" || strings.EqualFold(strings.TrimSpace(conn.Driver), domain.DBDriverSQLite) {
		conn.Driver = domain.DBDriverPostgres
	}
	conn = normalizeDatabaseConnection(conn)
	if err := conn.Validate(); err != nil {
		trace.Addf("[error] Validation failed: %v", err)
		return domain.DatabaseConnectionTestResult{
			Connected:    false,
			LatencyMs:    time.Since(start).Milliseconds(),
			TunnelActive: false,
			Message:      err.Error(),
			Logs:         trace.Lines(),
		}, nil
	}

	connectCtx, cancel := context.WithTimeout(ctx, dbConnectTimeout)
	defer cancel()

	// Stage 1: Bastion SSH dial + handshake + authentication
	tunnel, err := openSSHTunnelWithOptions(connectCtx, conn, nil, trace.Add)
	if err != nil {
		trace.Addf("[error] SSH config/bastion failed: %v", err)
		slog.Warn("database ssh tunnel test failed", "ssh_host", conn.SSHHost, "ssh_port", conn.SSHPort, "error", err)
		return domain.DatabaseConnectionTestResult{
			Connected:     false,
			LatencyMs:     time.Since(start).Milliseconds(),
			TunnelActive:  false,
			Message:       fmt.Sprintf("SSH tunnel failed: %v", err),
			Logs:          trace.Lines(),
			HostKeyPrompt: extractHostKeyPrompt(err),
		}, nil
	}
	defer tunnel.Close()

	banner := tunnel.ServerVersion()
	if banner != "" {
		trace.Addf("[ssh] Server banner: %s", banner)
	}

	latencyMs := time.Since(start).Milliseconds()
	trace.Add("[ssh] SSH authentication succeeded (DB target not tested — use Test Connection to verify DB)")
	slog.Info("database ssh bastion verified", "ssh_host", conn.SSHHost, "ssh_port", conn.SSHPort, "latency_ms", latencyMs)

	return domain.DatabaseConnectionTestResult{
		Connected:     true,
		ServerVersion: banner,
		LatencyMs:     latencyMs,
		TunnelActive:  true,
		Message:       fmt.Sprintf("SSH connected to %s@%s:%d", conn.SSHUser, conn.SSHHost, conn.SSHPort),
		Logs:          trace.Lines(),
	}, nil
}

func (m *databaseClientManager) TrustSSHHostKey(_ context.Context, host string, publicKey string) error {
	return trustSSHHostKey(host, publicKey)
}

func (m *databaseClientManager) CloseAll(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, sess := range m.sessions {
		if sess.db != nil {
			_ = sess.db.Close()
		}
		if sess.tunnel != nil {
			_ = sess.tunnel.Close()
		}
		delete(m.sessions, id)
	}
	return nil
}

func quoteIdent(driver, ident string) string {
	if driver == domain.DBDriverMySQL || driver == domain.DBDriverMariaDB {
		return "`" + strings.ReplaceAll(ident, "`", "``") + "`"
	}
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

func qualifyTable(driver, schema, table string) string {
	t := quoteIdent(driver, table)
	if driver == domain.DBDriverPostgres && strings.TrimSpace(schema) != "" {
		return quoteIdent(driver, schema) + "." + t
	}
	return t
}

func placeholder(driver string, oneBasedIdx int) string {
	if driver == domain.DBDriverPostgres {
		return fmt.Sprintf("$%d", oneBasedIdx)
	}
	return "?"
}

func normalizeCellValue(v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case []byte:
		if utf8.Valid(val) && len(val) <= 65536 {
			return string(val)
		}
		return fmt.Sprintf("<%d bytes>", len(val))
	case time.Time:
		return val.Format(time.RFC3339)
	default:
		return val
	}
}

func (m *databaseClientManager) ListDatabases(ctx context.Context, connID string) ([]string, error) {
	conn, db, err := m.getSessionDB(ctx, connID, "")
	if err != nil {
		return nil, err
	}

	if conn.Driver == domain.DBDriverSQLite {
		return []string{"main"}, nil
	}

	var q string
	switch conn.Driver {
	case domain.DBDriverPostgres:
		q = "SELECT datname FROM pg_database WHERE datistemplate = false ORDER BY datname"
	case domain.DBDriverMySQL, domain.DBDriverMariaDB:
		q = "SHOW DATABASES"
	}

	qCtx, cancel := context.WithTimeout(ctx, dbPingTimeout)
	defer cancel()
	rows, err := db.QueryContext(qCtx, q)
	if err != nil {
		return nil, fmt.Errorf("list databases: %w", err)
	}
	defer rows.Close()

	var dbs []string
	for rows.Next() {
		var name string
		if scanErr := rows.Scan(&name); scanErr == nil && name != "" {
			dbs = append(dbs, name)
		}
	}
	return dbs, rows.Err()
}

func (m *databaseClientManager) ListTables(ctx context.Context, connID string, database string) ([]domain.DatabaseTableSummary, error) {
	conn, db, err := m.getSessionDB(ctx, connID, database)
	if err != nil {
		return nil, err
	}

	qCtx, cancel := context.WithTimeout(ctx, dbQueryTimeout)
	defer cancel()

	var out []domain.DatabaseTableSummary
	switch conn.Driver {
	case domain.DBDriverPostgres:
		q := `
SELECT t.table_schema, t.table_name, t.table_type, COALESCE(s.n_live_tup, 0)
FROM information_schema.tables t
LEFT JOIN pg_stat_user_tables s ON s.schemaname = t.table_schema AND s.relname = t.table_name
WHERE t.table_schema NOT IN ('pg_catalog', 'information_schema')
ORDER BY t.table_schema, t.table_name`
		rows, err := db.QueryContext(qCtx, q)
		if err != nil {
			return nil, fmt.Errorf("list postgres tables: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var item domain.DatabaseTableSummary
			var tblType string
			if err := rows.Scan(&item.Schema, &item.Name, &tblType, &item.RowEstimate); err != nil {
				return nil, err
			}
			item.Type = normalizeTableType(tblType)
			out = append(out, item)
		}
		return out, rows.Err()

	case domain.DBDriverMySQL, domain.DBDriverMariaDB:
		targetDB := strings.TrimSpace(database)
		if targetDB == "" {
			targetDB = conn.Database
		}
		var rows *sql.Rows
		if targetDB != "" {
			rows, err = db.QueryContext(qCtx, `
SELECT table_schema, table_name, table_type, COALESCE(table_rows, 0)
FROM information_schema.tables
WHERE table_schema = ?
ORDER BY table_name`, targetDB)
		} else {
			rows, err = db.QueryContext(qCtx, `
SELECT table_schema, table_name, table_type, COALESCE(table_rows, 0)
FROM information_schema.tables
WHERE table_schema NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys')
ORDER BY table_schema, table_name`)
		}
		if err != nil {
			return nil, fmt.Errorf("list mysql tables: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var item domain.DatabaseTableSummary
			var tblType string
			if err := rows.Scan(&item.Schema, &item.Name, &tblType, &item.RowEstimate); err != nil {
				return nil, err
			}
			item.Type = normalizeTableType(tblType)
			out = append(out, item)
		}
		return out, rows.Err()

	case domain.DBDriverSQLite:
		rows, err := db.QueryContext(qCtx, `
SELECT name, UPPER(type)
FROM sqlite_master
WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite_%'
ORDER BY name`)
		if err != nil {
			return nil, fmt.Errorf("list sqlite tables: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var name, typ string
			if err := rows.Scan(&name, &typ); err != nil {
				return nil, err
			}
			out = append(out, domain.DatabaseTableSummary{
				Schema: "main",
				Name:   name,
				Type:   typ,
			})
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return out, nil

	default:
		return nil, fmt.Errorf("%w: unsupported driver %q", domain.ErrInvalidState, conn.Driver)
	}
}

func normalizeTableType(raw string) string {
	upper := strings.ToUpper(strings.TrimSpace(raw))
	if strings.Contains(upper, "VIEW") {
		return "VIEW"
	}
	return "TABLE"
}

func resolveValidatedTable(tables []domain.DatabaseTableSummary, schema, table string) (domain.DatabaseTableSummary, error) {
	reqTable := strings.TrimSpace(table)
	reqSchema := strings.TrimSpace(schema)
	if reqTable == "" {
		return domain.DatabaseTableSummary{}, fmt.Errorf("%w: table name is required", domain.ErrInvalidState)
	}
	for _, t := range tables {
		if t.Name == reqTable && (reqSchema == "" || t.Schema == reqSchema) {
			return t, nil
		}
	}
	return domain.DatabaseTableSummary{}, fmt.Errorf("%w: table %q not found in database", domain.ErrInvalidState, reqTable)
}

func (m *databaseClientManager) GetTableSchema(ctx context.Context, connID, database, schema, table string) (domain.DatabaseTableSchema, error) {
	conn, db, err := m.getSessionDB(ctx, connID, database)
	if err != nil {
		return domain.DatabaseTableSchema{}, err
	}

	tables, err := m.ListTables(ctx, connID, database)
	if err != nil {
		return domain.DatabaseTableSchema{}, err
	}
	tblInfo, err := resolveValidatedTable(tables, schema, table)
	if err != nil {
		return domain.DatabaseTableSchema{}, err
	}

	res := domain.DatabaseTableSchema{
		Database: database,
		Schema:   tblInfo.Schema,
		Table:    tblInfo.Name,
		Columns:  []domain.DatabaseColumnInfo{},
		Indexes:  []domain.DatabaseIndexInfo{},
	}

	qCtx, cancel := context.WithTimeout(ctx, dbQueryTimeout)
	defer cancel()

	switch conn.Driver {
	case domain.DBDriverSQLite:
		pragmaSQL := fmt.Sprintf("PRAGMA table_info(%s)", quoteIdent(conn.Driver, tblInfo.Name))
		rows, err := db.QueryContext(qCtx, pragmaSQL)
		if err != nil {
			return res, fmt.Errorf("inspect sqlite columns: %w", err)
		}
		for rows.Next() {
			var cid, notNull, pk int
			var name, ctype string
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &ctype, &notNull, &dflt, &pk); err != nil {
				_ = rows.Close()
				return res, err
			}
			res.Columns = append(res.Columns, domain.DatabaseColumnInfo{
				Name:         name,
				DataType:     ctype,
				Nullable:     notNull == 0,
				DefaultValue: dflt.String,
				IsPrimaryKey: pk > 0,
			})
		}
		_ = rows.Close()

		idxListSQL := fmt.Sprintf("PRAGMA index_list(%s)", quoteIdent(conn.Driver, tblInfo.Name))
		if idxRows, err := db.QueryContext(qCtx, idxListSQL); err == nil {
			type rawIdx struct {
				name   string
				unique bool
				origin string
			}
			var rawIdxs []rawIdx
			for idxRows.Next() {
				var seq, unique, partial int
				var name, origin string
				if scanErr := idxRows.Scan(&seq, &name, &unique, &origin, &partial); scanErr == nil {
					rawIdxs = append(rawIdxs, rawIdx{name: name, unique: unique == 1, origin: origin})
				}
			}
			_ = idxRows.Close()
			for _, ri := range rawIdxs {
				var cols []string
				infoSQL := fmt.Sprintf("PRAGMA index_info(%s)", quoteIdent(conn.Driver, ri.name))
				if colRows, cErr := db.QueryContext(qCtx, infoSQL); cErr == nil {
					for colRows.Next() {
						var seqno, cid int
						var cname sql.NullString
						if colRows.Scan(&seqno, &cid, &cname) == nil && cname.Valid {
							cols = append(cols, cname.String)
						}
					}
					_ = colRows.Close()
				}
				res.Indexes = append(res.Indexes, domain.DatabaseIndexInfo{
					Name:    ri.name,
					Columns: cols,
					Unique:  ri.unique,
					Primary: ri.origin == "pk",
				})
			}
		}

		var ddl sql.NullString
		_ = db.QueryRowContext(qCtx, "SELECT sql FROM sqlite_master WHERE name = ? AND type IN ('table','view')", tblInfo.Name).Scan(&ddl)
		res.DDL = ddl.String

	case domain.DBDriverPostgres:
		pkCols := make(map[string]bool)
		pkRows, pkErr := db.QueryContext(qCtx, `
SELECT kcu.column_name
FROM information_schema.table_constraints tc
JOIN information_schema.key_column_usage kcu
  ON tc.constraint_name = kcu.constraint_name AND tc.table_schema = kcu.table_schema
WHERE tc.constraint_type = 'PRIMARY KEY'
  AND tc.table_schema = $1 AND tc.table_name = $2`, tblInfo.Schema, tblInfo.Name)
		if pkErr == nil {
			for pkRows.Next() {
				var c string
				if pkRows.Scan(&c) == nil {
					pkCols[c] = true
				}
			}
			_ = pkRows.Close()
		}

		colRows, err := db.QueryContext(qCtx, `
SELECT column_name, data_type, is_nullable, COALESCE(column_default, '')
FROM information_schema.columns
WHERE table_schema = $1 AND table_name = $2
ORDER BY ordinal_position`, tblInfo.Schema, tblInfo.Name)
		if err != nil {
			return res, fmt.Errorf("inspect postgres columns: %w", err)
		}
		for colRows.Next() {
			var name, dtype, nullable, dflt string
			if err := colRows.Scan(&name, &dtype, &nullable, &dflt); err != nil {
				_ = colRows.Close()
				return res, err
			}
			res.Columns = append(res.Columns, domain.DatabaseColumnInfo{
				Name:         name,
				DataType:     dtype,
				Nullable:     strings.EqualFold(nullable, "YES"),
				DefaultValue: dflt,
				IsPrimaryKey: pkCols[name],
			})
		}
		_ = colRows.Close()

		idxRows, idxErr := db.QueryContext(qCtx, `
SELECT indexname, indexdef
FROM pg_indexes
WHERE schemaname = $1 AND tablename = $2
ORDER BY indexname`, tblInfo.Schema, tblInfo.Name)
		if idxErr == nil {
			for idxRows.Next() {
				var name, def string
				if idxRows.Scan(&name, &def) == nil {
					upper := strings.ToUpper(def)
					res.Indexes = append(res.Indexes, domain.DatabaseIndexInfo{
						Name:    name,
						Columns: extractParenthesizedList(def),
						Unique:  strings.Contains(upper, "UNIQUE INDEX"),
						Primary: strings.HasSuffix(name, "_pkey"),
					})
				}
			}
			_ = idxRows.Close()
		}

		res.DDL = synthesizePostgresDDL(tblInfo.Schema, tblInfo.Name, res.Columns)

	case domain.DBDriverMySQL, domain.DBDriverMariaDB:
		dbSchema := tblInfo.Schema
		if dbSchema == "" {
			dbSchema = conn.Database
		}
		colRows, err := db.QueryContext(qCtx, `
SELECT column_name, column_type, is_nullable, COALESCE(column_default, ''), column_key, extra, column_comment
FROM information_schema.columns
WHERE table_schema = ? AND table_name = ?
ORDER BY ordinal_position`, dbSchema, tblInfo.Name)
		if err != nil {
			return res, fmt.Errorf("inspect mysql columns: %w", err)
		}
		for colRows.Next() {
			var name, ctype, nullable, dflt, ckey, extra, comment string
			if err := colRows.Scan(&name, &ctype, &nullable, &dflt, &ckey, &extra, &comment); err != nil {
				_ = colRows.Close()
				return res, err
			}
			res.Columns = append(res.Columns, domain.DatabaseColumnInfo{
				Name:         name,
				DataType:     ctype,
				Nullable:     strings.EqualFold(nullable, "YES"),
				DefaultValue: dflt,
				IsPrimaryKey: strings.EqualFold(ckey, "PRI"),
				Extra:        extra,
				Comment:      comment,
			})
		}
		_ = colRows.Close()

		idxRows, idxErr := db.QueryContext(qCtx, `
SELECT index_name, non_unique, column_name
FROM information_schema.statistics
WHERE table_schema = ? AND table_name = ?
ORDER BY index_name, seq_in_index`, dbSchema, tblInfo.Name)
		if idxErr == nil {
			idxOrder := []string{}
			idxMap := map[string]*domain.DatabaseIndexInfo{}
			for idxRows.Next() {
				var idxName, colName string
				var nonUnique int
				if idxRows.Scan(&idxName, &nonUnique, &colName) == nil {
					item, exists := idxMap[idxName]
					if !exists {
						item = &domain.DatabaseIndexInfo{
							Name:    idxName,
							Unique:  nonUnique == 0,
							Primary: strings.EqualFold(idxName, "PRIMARY"),
						}
						idxMap[idxName] = item
						idxOrder = append(idxOrder, idxName)
					}
					item.Columns = append(item.Columns, colName)
				}
			}
			_ = idxRows.Close()
			for _, k := range idxOrder {
				res.Indexes = append(res.Indexes, *idxMap[k])
			}
		}

		showSQL := fmt.Sprintf("SHOW CREATE TABLE %s.%s", quoteIdent(conn.Driver, dbSchema), quoteIdent(conn.Driver, tblInfo.Name))
		var tName, ddl string
		if db.QueryRowContext(qCtx, showSQL).Scan(&tName, &ddl) == nil {
			res.DDL = ddl
		}
	}

	return res, nil
}

func extractParenthesizedList(def string) []string {
	openIdx := strings.LastIndexByte(def, '(')
	closeIdx := strings.LastIndexByte(def, ')')
	if openIdx == -1 || closeIdx <= openIdx {
		return nil
	}
	inner := def[openIdx+1 : closeIdx]
	parts := strings.Split(inner, ",")
	cols := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			cols = append(cols, trimmed)
		}
	}
	return cols
}

func synthesizePostgresDDL(schema, table string, cols []domain.DatabaseColumnInfo) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("CREATE TABLE %s (\n", qualifyTable(domain.DBDriverPostgres, schema, table)))
	var pks []string
	for i, c := range cols {
		b.WriteString("  ")
		b.WriteString(quoteIdent(domain.DBDriverPostgres, c.Name))
		b.WriteString(" ")
		b.WriteString(c.DataType)
		if !c.Nullable {
			b.WriteString(" NOT NULL")
		}
		if c.DefaultValue != "" {
			b.WriteString(" DEFAULT ")
			b.WriteString(c.DefaultValue)
		}
		if c.IsPrimaryKey {
			pks = append(pks, quoteIdent(domain.DBDriverPostgres, c.Name))
		}
		if i < len(cols)-1 || len(pks) > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	if len(pks) > 0 {
		b.WriteString(fmt.Sprintf("  PRIMARY KEY (%s)\n", strings.Join(pks, ", ")))
	}
	b.WriteString(");")
	return b.String()
}

func hasSchemaColumn(cols []domain.DatabaseColumnInfo, name string) bool {
	for _, c := range cols {
		if c.Name == name {
			return true
		}
	}
	return false
}

func (m *databaseClientManager) FetchTableRecords(ctx context.Context, req domain.DatabaseRecordsRequest) (domain.DatabaseQueryResult, error) {
	conn, db, err := m.getSessionDB(ctx, req.ConnectionID, req.Database)
	if err != nil {
		return domain.DatabaseQueryResult{}, err
	}
	tblSchema, err := m.GetTableSchema(ctx, req.ConnectionID, req.Database, req.Schema, req.Table)
	if err != nil {
		return domain.DatabaseQueryResult{}, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = dbDefaultPageSize
	}
	if pageSize > dbMaxPageSize {
		pageSize = dbMaxPageSize
	}

	tblRef := qualifyTable(conn.Driver, tblSchema.Schema, tblSchema.Table)
	if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tblSchema.Schema != "" {
		tblRef = quoteIdent(conn.Driver, tblSchema.Schema) + "." + quoteIdent(conn.Driver, tblSchema.Table)
	}

	var args []any
	whereClause := ""
	filterCol := strings.TrimSpace(req.FilterColumn)
	filterVal := req.FilterValue
	if filterCol != "" && strings.TrimSpace(filterVal) != "" {
		if !hasSchemaColumn(tblSchema.Columns, filterCol) {
			return domain.DatabaseQueryResult{}, fmt.Errorf("%w: unknown filter column %q", domain.ErrInvalidState, filterCol)
		}
		colExpr := quoteIdent(conn.Driver, filterCol)
		ph := placeholder(conn.Driver, 1)
		switch conn.Driver {
		case domain.DBDriverPostgres:
			whereClause = fmt.Sprintf(" WHERE CAST(%s AS TEXT) ILIKE %s", colExpr, ph)
		case domain.DBDriverMySQL, domain.DBDriverMariaDB:
			whereClause = fmt.Sprintf(" WHERE CAST(%s AS CHAR) LIKE %s", colExpr, ph)
		default:
			whereClause = fmt.Sprintf(" WHERE CAST(%s AS TEXT) LIKE %s", colExpr, ph)
		}
		args = append(args, "%"+filterVal+"%")
	}

	orderClause := ""
	orderBy := strings.TrimSpace(req.OrderBy)
	if orderBy != "" {
		if !hasSchemaColumn(tblSchema.Columns, orderBy) {
			return domain.DatabaseQueryResult{}, fmt.Errorf("%w: unknown sort column %q", domain.ErrInvalidState, orderBy)
		}
		dir := "ASC"
		if strings.EqualFold(strings.TrimSpace(req.OrderDir), "DESC") {
			dir = "DESC"
		}
		orderClause = fmt.Sprintf(" ORDER BY %s %s", quoteIdent(conn.Driver, orderBy), dir)
	}

	qCtx, cancel := context.WithTimeout(ctx, dbQueryTimeout)
	defer cancel()

	var totalRows int64
	countSQL := "SELECT COUNT(*) FROM " + tblRef + whereClause
	if err := db.QueryRowContext(qCtx, countSQL, args...).Scan(&totalRows); err != nil {
		return domain.DatabaseQueryResult{}, fmt.Errorf("count records: %w", err)
	}

	offset := (page - 1) * pageSize
	limitPH := placeholder(conn.Driver, len(args)+1)
	offsetPH := placeholder(conn.Driver, len(args)+2)
	selectSQL := fmt.Sprintf("SELECT * FROM %s%s%s LIMIT %s OFFSET %s", tblRef, whereClause, orderClause, limitPH, offsetPH)
	selectArgs := append(slices.Clone(args), pageSize, offset)

	start := time.Now()
	rows, err := db.QueryContext(qCtx, selectSQL, selectArgs...)
	if err != nil {
		return domain.DatabaseQueryResult{}, fmt.Errorf("fetch records: %w", err)
	}
	defer rows.Close()

	res, err := readSQLRows(rows, pageSize)
	if err != nil {
		return domain.DatabaseQueryResult{}, err
	}
	res.TotalRows = totalRows
	res.DurationMs = time.Since(start).Milliseconds()
	res.Truncated = int64(offset+len(res.Rows)) < totalRows
	res.Message = fmt.Sprintf("%d rows of %d", len(res.Rows), totalRows)
	return res, nil
}

func readSQLRows(rows *sql.Rows, limit int) (domain.DatabaseQueryResult, error) {
	cols, err := rows.Columns()
	if err != nil {
		return domain.DatabaseQueryResult{}, fmt.Errorf("read columns: %w", err)
	}
	resultRows := make([][]any, 0, min(limit, 128))
	truncated := false
	for rows.Next() {
		if limit > 0 && len(resultRows) >= limit {
			truncated = true
			break
		}
		rawVals := make([]any, len(cols))
		scanPtrs := make([]any, len(cols))
		for i := range rawVals {
			scanPtrs[i] = &rawVals[i]
		}
		if err := rows.Scan(scanPtrs...); err != nil {
			return domain.DatabaseQueryResult{}, fmt.Errorf("scan row: %w", err)
		}
		normRow := make([]any, len(cols))
		for i, rv := range rawVals {
			normRow[i] = normalizeCellValue(rv)
		}
		resultRows = append(resultRows, normRow)
	}
	if err := rows.Err(); err != nil {
		return domain.DatabaseQueryResult{}, err
	}
	if cols == nil {
		cols = []string{}
	}
	return domain.DatabaseQueryResult{
		Columns:     cols,
		Rows:        resultRows,
		TotalRows:   int64(len(resultRows)),
		Truncated:   truncated,
		IsResultSet: true,
	}, nil
}

func statementReturnsRows(stmt string) bool {
	kw := firstSQLKeyword(stmt)
	switch kw {
	case "SELECT", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "PRAGMA", "VALUES", "WITH":
		return true
	default:
		upper := strings.ToUpper(stmt)
		return strings.Contains(upper, " RETURNING ")
	}
}

func (m *databaseClientManager) ExecuteQuery(ctx context.Context, req domain.DatabaseQueryRequest) (domain.DatabaseQueryResult, error) {
	rawSQL := strings.TrimSpace(req.SQL)
	if rawSQL == "" {
		return domain.DatabaseQueryResult{}, fmt.Errorf("%w: SQL query cannot be empty", domain.ErrInvalidState)
	}

	conn, db, err := m.getSessionDB(ctx, req.ConnectionID, req.Database)
	if err != nil {
		return domain.DatabaseQueryResult{}, err
	}

	if conn.ReadOnly && !isReadOnlySQL(rawSQL) {
		return domain.DatabaseQueryResult{}, fmt.Errorf("%w: connection %q is in Read-Only mode; write statements are blocked", domain.ErrInvalidState, conn.Name)
	}

	limit := req.Limit
	if limit <= 0 {
		limit = dbDefaultQueryLimit
	}
	if limit > dbMaxQueryLimit {
		limit = dbMaxQueryLimit
	}

	stmts := splitSQLStatements(rawSQL)
	if len(stmts) == 0 {
		return domain.DatabaseQueryResult{}, fmt.Errorf("%w: no executable SQL statement found", domain.ErrInvalidState)
	}

	qCtx, cancel := context.WithTimeout(ctx, dbQueryTimeout)
	defer cancel()

	start := time.Now()
	var totalAffected int64
	var lastResult domain.DatabaseQueryResult
	hasResult := false

	for _, stmt := range stmts {
		if statementReturnsRows(stmt) {
			rows, qErr := db.QueryContext(qCtx, stmt)
			if qErr != nil {
				return domain.DatabaseQueryResult{}, fmt.Errorf("query error: %w", qErr)
			}
			parsed, rErr := readSQLRows(rows, limit)
			_ = rows.Close()
			if rErr != nil {
				return domain.DatabaseQueryResult{}, rErr
			}
			lastResult = parsed
			hasResult = true
		} else {
			execRes, eErr := db.ExecContext(qCtx, stmt)
			if eErr != nil {
				return domain.DatabaseQueryResult{}, fmt.Errorf("exec error: %w", eErr)
			}
			aff, _ := execRes.RowsAffected()
			totalAffected += aff
		}
	}

	durationMs := time.Since(start).Milliseconds()
	if hasResult {
		lastResult.RowsAffected = totalAffected
		lastResult.DurationMs = durationMs
		lastResult.Message = fmt.Sprintf("%d row(s) returned in %dms", len(lastResult.Rows), durationMs)
		return lastResult, nil
	}

	return domain.DatabaseQueryResult{
		Columns:      []string{},
		Rows:         [][]any{},
		RowsAffected: totalAffected,
		DurationMs:   durationMs,
		IsResultSet:  false,
		Message:      fmt.Sprintf("%d statement(s) executed, %d row(s) affected in %dms", len(stmts), totalAffected, durationMs),
	}, nil
}

func (m *databaseClientManager) InsertTableRow(ctx context.Context, req domain.DatabaseRowMutationRequest) (int64, error) {
	conn, db, err := m.getSessionDB(ctx, req.ConnectionID, req.Database)
	if err != nil {
		return 0, err
	}
	if conn.ReadOnly {
		return 0, fmt.Errorf("%w: connection %q is Read-Only", domain.ErrInvalidState, conn.Name)
	}
	if len(req.Values) == 0 {
		return 0, fmt.Errorf("%w: at least one column value is required for insert", domain.ErrInvalidState)
	}

	tblSchema, err := m.GetTableSchema(ctx, req.ConnectionID, req.Database, req.Schema, req.Table)
	if err != nil {
		return 0, err
	}

	cols := make([]string, 0, len(req.Values))
	for k := range req.Values {
		if !hasSchemaColumn(tblSchema.Columns, k) {
			return 0, fmt.Errorf("%w: unknown column %q", domain.ErrInvalidState, k)
		}
		cols = append(cols, k)
	}
	slices.Sort(cols)

	quotedCols := make([]string, len(cols))
	placeholders := make([]string, len(cols))
	args := make([]any, len(cols))
	for i, col := range cols {
		quotedCols[i] = quoteIdent(conn.Driver, col)
		placeholders[i] = placeholder(conn.Driver, i+1)
		args[i] = req.Values[col]
	}

	tblRef := qualifyTable(conn.Driver, tblSchema.Schema, tblSchema.Table)
	if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tblSchema.Schema != "" {
		tblRef = quoteIdent(conn.Driver, tblSchema.Schema) + "." + quoteIdent(conn.Driver, tblSchema.Table)
	}

	sqlStr := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tblRef, strings.Join(quotedCols, ", "), strings.Join(placeholders, ", "))
	qCtx, cancel := context.WithTimeout(ctx, dbQueryTimeout)
	defer cancel()
	res, err := db.ExecContext(qCtx, sqlStr, args...)
	if err != nil {
		return 0, fmt.Errorf("insert row: %w", err)
	}
	aff, _ := res.RowsAffected()
	return aff, nil
}

func buildPKWhereClause(driver string, tblSchema domain.DatabaseTableSchema, pk map[string]any, startParamIdx int) (string, []any, error) {
	if len(pk) == 0 {
		return "", nil, fmt.Errorf("%w: primary_key filter is required to mutate a single row", domain.ErrInvalidState)
	}
	keys := make([]string, 0, len(pk))
	for k := range pk {
		if !hasSchemaColumn(tblSchema.Columns, k) {
			return "", nil, fmt.Errorf("%w: unknown primary key column %q", domain.ErrInvalidState, k)
		}
		keys = append(keys, k)
	}
	slices.Sort(keys)

	parts := make([]string, len(keys))
	args := make([]any, 0, len(keys))
	paramIdx := startParamIdx
	for i, k := range keys {
		val := pk[k]
		if val == nil {
			parts[i] = fmt.Sprintf("%s IS NULL", quoteIdent(driver, k))
		} else {
			parts[i] = fmt.Sprintf("%s = %s", quoteIdent(driver, k), placeholder(driver, paramIdx))
			args = append(args, val)
			paramIdx++
		}
	}
	return " WHERE " + strings.Join(parts, " AND "), args, nil
}

func (m *databaseClientManager) UpdateTableRow(ctx context.Context, req domain.DatabaseRowMutationRequest) (int64, error) {
	conn, db, err := m.getSessionDB(ctx, req.ConnectionID, req.Database)
	if err != nil {
		return 0, err
	}
	if conn.ReadOnly {
		return 0, fmt.Errorf("%w: connection %q is Read-Only", domain.ErrInvalidState, conn.Name)
	}
	if len(req.Values) == 0 {
		return 0, fmt.Errorf("%w: values map is required for update", domain.ErrInvalidState)
	}

	tblSchema, err := m.GetTableSchema(ctx, req.ConnectionID, req.Database, req.Schema, req.Table)
	if err != nil {
		return 0, err
	}

	cols := make([]string, 0, len(req.Values))
	for k := range req.Values {
		if !hasSchemaColumn(tblSchema.Columns, k) {
			return 0, fmt.Errorf("%w: unknown column %q", domain.ErrInvalidState, k)
		}
		cols = append(cols, k)
	}
	slices.Sort(cols)

	setParts := make([]string, len(cols))
	args := make([]any, len(cols))
	for i, col := range cols {
		setParts[i] = fmt.Sprintf("%s = %s", quoteIdent(conn.Driver, col), placeholder(conn.Driver, i+1))
		args[i] = req.Values[col]
	}

	whereClause, pkArgs, err := buildPKWhereClause(conn.Driver, tblSchema, req.PrimaryKey, len(cols)+1)
	if err != nil {
		return 0, err
	}
	args = append(args, pkArgs...)

	tblRef := qualifyTable(conn.Driver, tblSchema.Schema, tblSchema.Table)
	if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tblSchema.Schema != "" {
		tblRef = quoteIdent(conn.Driver, tblSchema.Schema) + "." + quoteIdent(conn.Driver, tblSchema.Table)
	}

	sqlStr := fmt.Sprintf("UPDATE %s SET %s%s", tblRef, strings.Join(setParts, ", "), whereClause)
	qCtx, cancel := context.WithTimeout(ctx, dbQueryTimeout)
	defer cancel()
	res, err := db.ExecContext(qCtx, sqlStr, args...)
	if err != nil {
		return 0, fmt.Errorf("update row: %w", err)
	}
	aff, _ := res.RowsAffected()
	return aff, nil
}

func (m *databaseClientManager) DeleteTableRow(ctx context.Context, req domain.DatabaseRowMutationRequest) (int64, error) {
	conn, db, err := m.getSessionDB(ctx, req.ConnectionID, req.Database)
	if err != nil {
		return 0, err
	}
	if conn.ReadOnly {
		return 0, fmt.Errorf("%w: connection %q is Read-Only", domain.ErrInvalidState, conn.Name)
	}

	tblSchema, err := m.GetTableSchema(ctx, req.ConnectionID, req.Database, req.Schema, req.Table)
	if err != nil {
		return 0, err
	}

	whereClause, pkArgs, err := buildPKWhereClause(conn.Driver, tblSchema, req.PrimaryKey, 1)
	if err != nil {
		return 0, err
	}

	tblRef := qualifyTable(conn.Driver, tblSchema.Schema, tblSchema.Table)
	if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tblSchema.Schema != "" {
		tblRef = quoteIdent(conn.Driver, tblSchema.Schema) + "." + quoteIdent(conn.Driver, tblSchema.Table)
	}

	sqlStr := "DELETE FROM " + tblRef + whereClause
	qCtx, cancel := context.WithTimeout(ctx, dbQueryTimeout)
	defer cancel()
	res, err := db.ExecContext(qCtx, sqlStr, pkArgs...)
	if err != nil {
		return 0, fmt.Errorf("delete row: %w", err)
	}
	aff, _ := res.RowsAffected()
	return aff, nil
}

func formatSQLLiteral(v any) string {
	switch val := v.(type) {
	case nil:
		return "NULL"
	case bool:
		if val {
			return "TRUE"
		}
		return "FALSE"
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case string:
		return "'" + strings.ReplaceAll(val, "'", "''") + "'"
	default:
		return "'" + strings.ReplaceAll(fmt.Sprint(val), "'", "''") + "'"
	}
}

func (m *databaseClientManager) ExportDatabase(ctx context.Context, req domain.DatabaseExportRequest) (domain.DatabaseExportResult, error) {
	start := time.Now()
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "sql"
	}
	switch format {
	case "sql", "csv", "json":
	default:
		return domain.DatabaseExportResult{}, fmt.Errorf("%w: unsupported export format %q", domain.ErrInvalidState, req.Format)
	}

	conn, db, err := m.getSessionDB(ctx, req.ConnectionID, req.Database)
	if err != nil {
		return domain.DatabaseExportResult{}, err
	}

	allTables, err := m.ListTables(ctx, req.ConnectionID, req.Database)
	if err != nil {
		return domain.DatabaseExportResult{}, err
	}

	selectedTables := make([]domain.DatabaseTableSummary, 0)
	if len(req.Tables) == 0 {
		for _, t := range allTables {
			if t.Type == "TABLE" {
				selectedTables = append(selectedTables, t)
			}
		}
	} else {
		for _, name := range req.Tables {
			info, vErr := resolveValidatedTable(allTables, req.Schema, name)
			if vErr != nil {
				return domain.DatabaseExportResult{}, vErr
			}
			selectedTables = append(selectedTables, info)
		}
	}

	if format == "csv" && len(selectedTables) > 1 {
		selectedTables = selectedTables[:1]
	}

	var outBuf bytes.Buffer
	var totalRows int64
	qCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	switch format {
	case "sql":
		outBuf.WriteString(fmt.Sprintf("-- DevTool Export (%s)\n-- Connection: %s | Database: %s\n\n",
			time.Now().Format(time.RFC3339), conn.Name, req.Database))

		for _, tbl := range selectedTables {
			schemaInfo, sErr := m.GetTableSchema(ctx, req.ConnectionID, req.Database, tbl.Schema, tbl.Name)
			if sErr != nil {
				return domain.DatabaseExportResult{}, sErr
			}
			if req.IncludeSchema && strings.TrimSpace(schemaInfo.DDL) != "" {
				ddl := strings.TrimSpace(schemaInfo.DDL)
				if !strings.HasSuffix(ddl, ";") {
					ddl += ";"
				}
				outBuf.WriteString(ddl + "\n\n")
			}
			if req.IncludeData {
				tblRef := qualifyTable(conn.Driver, tbl.Schema, tbl.Name)
				if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tbl.Schema != "" {
					tblRef = quoteIdent(conn.Driver, tbl.Schema) + "." + quoteIdent(conn.Driver, tbl.Name)
				}
				rows, qErr := db.QueryContext(qCtx, "SELECT * FROM "+tblRef)
				if qErr != nil {
					return domain.DatabaseExportResult{}, fmt.Errorf("export table %s: %w", tbl.Name, qErr)
				}
				parsed, rErr := readSQLRows(rows, 50000)
				_ = rows.Close()
				if rErr != nil {
					return domain.DatabaseExportResult{}, rErr
				}
				if len(parsed.Rows) > 0 {
					qCols := make([]string, len(parsed.Columns))
					for i, c := range parsed.Columns {
						qCols[i] = quoteIdent(conn.Driver, c)
					}
					for _, row := range parsed.Rows {
						vals := make([]string, len(row))
						for i, cell := range row {
							vals[i] = formatSQLLiteral(cell)
						}
						outBuf.WriteString(fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s);\n",
							tblRef, strings.Join(qCols, ", "), strings.Join(vals, ", ")))
						totalRows++
					}
					outBuf.WriteString("\n")
				}
			}
		}

	case "csv":
		if len(selectedTables) == 0 {
			return domain.DatabaseExportResult{}, fmt.Errorf("%w: no table available for CSV export", domain.ErrInvalidState)
		}
		tbl := selectedTables[0]
		tblRef := qualifyTable(conn.Driver, tbl.Schema, tbl.Name)
		if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tbl.Schema != "" {
			tblRef = quoteIdent(conn.Driver, tbl.Schema) + "." + quoteIdent(conn.Driver, tbl.Name)
		}
		rows, qErr := db.QueryContext(qCtx, "SELECT * FROM "+tblRef)
		if qErr != nil {
			return domain.DatabaseExportResult{}, qErr
		}
		parsed, rErr := readSQLRows(rows, 50000)
		_ = rows.Close()
		if rErr != nil {
			return domain.DatabaseExportResult{}, rErr
		}
		cw := csv.NewWriter(&outBuf)
		_ = cw.Write(parsed.Columns)
		for _, row := range parsed.Rows {
			rec := make([]string, len(row))
			for i, cell := range row {
				if cell == nil {
					rec[i] = ""
				} else {
					rec[i] = fmt.Sprint(cell)
				}
			}
			_ = cw.Write(rec)
			totalRows++
		}
		cw.Flush()
		if cwErr := cw.Error(); cwErr != nil {
			return domain.DatabaseExportResult{}, cwErr
		}

	case "json":
		exportMap := make(map[string][]map[string]any, len(selectedTables))
		for _, tbl := range selectedTables {
			tblRef := qualifyTable(conn.Driver, tbl.Schema, tbl.Name)
			if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tbl.Schema != "" {
				tblRef = quoteIdent(conn.Driver, tbl.Schema) + "." + quoteIdent(conn.Driver, tbl.Name)
			}
			rows, qErr := db.QueryContext(qCtx, "SELECT * FROM "+tblRef)
			if qErr != nil {
				return domain.DatabaseExportResult{}, qErr
			}
			parsed, rErr := readSQLRows(rows, 50000)
			_ = rows.Close()
			if rErr != nil {
				return domain.DatabaseExportResult{}, rErr
			}
			items := make([]map[string]any, 0, len(parsed.Rows))
			for _, row := range parsed.Rows {
				obj := make(map[string]any, len(parsed.Columns))
				for i, col := range parsed.Columns {
					obj[col] = row[i]
				}
				items = append(items, obj)
				totalRows++
			}
			exportMap[tbl.Name] = items
		}

		var encoded []byte
		if len(selectedTables) == 1 {
			encoded, err = json.MarshalIndent(exportMap[selectedTables[0].Name], "", "  ")
		} else {
			encoded, err = json.MarshalIndent(exportMap, "", "  ")
		}
		if err != nil {
			return domain.DatabaseExportResult{}, err
		}
		outBuf.Write(encoded)
	}

	rawBytes := outBuf.Bytes()
	baseName := strings.TrimSpace(req.Database)
	if baseName == "" {
		baseName = conn.Name
	}
	safeBase := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, baseName)
	fileName := fmt.Sprintf("%s_%s.%s", safeBase, time.Now().Format("20060102_150405"), format)

	writtenPath := ""
	if trimmedOut := strings.TrimSpace(req.OutputPath); trimmedOut != "" {
		expanded, pathErr := expandHostVolumePath(trimmedOut)
		if pathErr != nil {
			return domain.DatabaseExportResult{}, pathErr
		}
		if mkErr := os.MkdirAll(filepath.Dir(expanded), 0o755); mkErr != nil {
			return domain.DatabaseExportResult{}, fmt.Errorf("create export directory: %w", mkErr)
		}
		if wErr := os.WriteFile(expanded, rawBytes, 0o644); wErr != nil {
			return domain.DatabaseExportResult{}, fmt.Errorf("write export file %q: %w", expanded, wErr)
		}
		writtenPath = expanded
	}

	inlineContent := ""
	if len(rawBytes) <= dbMaxInlineExportBytes {
		inlineContent = string(rawBytes)
	}

	return domain.DatabaseExportResult{
		Format:       format,
		FileName:     fileName,
		OutputPath:   writtenPath,
		Content:      inlineContent,
		BytesWritten: int64(len(rawBytes)),
		TablesCount:  len(selectedTables),
		RowsCount:    totalRows,
		DurationMs:   time.Since(start).Milliseconds(),
	}, nil
}

func (m *databaseClientManager) ImportDatabase(ctx context.Context, req domain.DatabaseImportRequest) (domain.DatabaseImportResult, error) {
	start := time.Now()
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "sql"
	}
	switch format {
	case "sql", "csv", "json":
	default:
		return domain.DatabaseImportResult{}, fmt.Errorf("%w: unsupported import format %q", domain.ErrInvalidState, req.Format)
	}

	conn, db, err := m.getSessionDB(ctx, req.ConnectionID, req.Database)
	if err != nil {
		return domain.DatabaseImportResult{}, err
	}
	if conn.ReadOnly {
		return domain.DatabaseImportResult{}, fmt.Errorf("%w: connection %q is Read-Only; import blocked", domain.ErrInvalidState, conn.Name)
	}

	rawContent := req.Content
	if strings.TrimSpace(rawContent) == "" && strings.TrimSpace(req.FilePath) != "" {
		expanded, pathErr := expandHostVolumePath(req.FilePath)
		if pathErr != nil {
			return domain.DatabaseImportResult{}, pathErr
		}
		f, oErr := os.Open(expanded)
		if oErr != nil {
			return domain.DatabaseImportResult{}, fmt.Errorf("open import file %q: %w", expanded, oErr)
		}
		data, rErr := io.ReadAll(io.LimitReader(f, dbMaxImportFileBytes+1))
		_ = f.Close()
		if rErr != nil {
			return domain.DatabaseImportResult{}, fmt.Errorf("read import file: %w", rErr)
		}
		if len(data) > dbMaxImportFileBytes {
			return domain.DatabaseImportResult{}, fmt.Errorf("%w: import file exceeds 50MB limit", domain.ErrInvalidState)
		}
		rawContent = string(data)
	}
	if strings.TrimSpace(rawContent) == "" {
		return domain.DatabaseImportResult{}, fmt.Errorf("%w: import content is empty", domain.ErrInvalidState)
	}

	qCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	var execTarget interface {
		ExecContext(context.Context, string, ...any) (sql.Result, error)
	} = db

	var tx *sql.Tx
	if req.UseTransaction {
		tx, err = db.BeginTx(qCtx, nil)
		if err != nil {
			return domain.DatabaseImportResult{}, fmt.Errorf("begin import transaction: %w", err)
		}
		execTarget = tx
		defer func() {
			if tx != nil {
				_ = tx.Rollback()
			}
		}()
	}

	stmtCount := 0
	var rowsAffected int64

	switch format {
	case "sql":
		stmts := splitSQLStatements(rawContent)
		if len(stmts) == 0 {
			return domain.DatabaseImportResult{}, fmt.Errorf("%w: no SQL statements found to import", domain.ErrInvalidState)
		}
		for _, stmt := range stmts {
			res, eErr := execTarget.ExecContext(qCtx, stmt)
			if eErr != nil {
				return domain.DatabaseImportResult{}, fmt.Errorf("import SQL statement %d failed: %w", stmtCount+1, eErr)
			}
			aff, _ := res.RowsAffected()
			rowsAffected += aff
			stmtCount++
		}

	case "csv":
		tblSchema, sErr := m.GetTableSchema(ctx, req.ConnectionID, req.Database, req.Schema, req.Table)
		if sErr != nil {
			return domain.DatabaseImportResult{}, sErr
		}
		cr := csv.NewReader(strings.NewReader(rawContent))
		records, cErr := cr.ReadAll()
		if cErr != nil || len(records) < 2 {
			return domain.DatabaseImportResult{}, fmt.Errorf("%w: CSV requires header row and at least one data row", domain.ErrInvalidState)
		}
		headers := records[0]
		for _, h := range headers {
			if !hasSchemaColumn(tblSchema.Columns, strings.TrimSpace(h)) {
				return domain.DatabaseImportResult{}, fmt.Errorf("%w: CSV column %q does not exist in table %q", domain.ErrInvalidState, h, tblSchema.Table)
			}
		}
		qCols := make([]string, len(headers))
		phs := make([]string, len(headers))
		for i, h := range headers {
			qCols[i] = quoteIdent(conn.Driver, strings.TrimSpace(h))
			phs[i] = placeholder(conn.Driver, i+1)
		}
		tblRef := qualifyTable(conn.Driver, tblSchema.Schema, tblSchema.Table)
		if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tblSchema.Schema != "" {
			tblRef = quoteIdent(conn.Driver, tblSchema.Schema) + "." + quoteIdent(conn.Driver, tblSchema.Table)
		}
		insertSQL := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tblRef, strings.Join(qCols, ", "), strings.Join(phs, ", "))
		for _, rec := range records[1:] {
			args := make([]any, len(headers))
			for i := range headers {
				if i < len(rec) && rec[i] != "" {
					args[i] = rec[i]
				} else {
					args[i] = nil
				}
			}
			res, eErr := execTarget.ExecContext(qCtx, insertSQL, args...)
			if eErr != nil {
				return domain.DatabaseImportResult{}, fmt.Errorf("import CSV row %d failed: %w", stmtCount+1, eErr)
			}
			aff, _ := res.RowsAffected()
			rowsAffected += aff
			stmtCount++
		}

	case "json":
		tblSchema, sErr := m.GetTableSchema(ctx, req.ConnectionID, req.Database, req.Schema, req.Table)
		if sErr != nil {
			return domain.DatabaseImportResult{}, sErr
		}
		var rowsList []map[string]any
		if uErr := json.Unmarshal([]byte(rawContent), &rowsList); uErr != nil {
			return domain.DatabaseImportResult{}, fmt.Errorf("%w: invalid JSON array for table import: %v", domain.ErrInvalidState, uErr)
		}
		if len(rowsList) == 0 {
			return domain.DatabaseImportResult{}, fmt.Errorf("%w: JSON array is empty", domain.ErrInvalidState)
		}
		tblRef := qualifyTable(conn.Driver, tblSchema.Schema, tblSchema.Table)
		if (conn.Driver == domain.DBDriverMySQL || conn.Driver == domain.DBDriverMariaDB) && tblSchema.Schema != "" {
			tblRef = quoteIdent(conn.Driver, tblSchema.Schema) + "." + quoteIdent(conn.Driver, tblSchema.Table)
		}
		for _, rowMap := range rowsList {
			cols := make([]string, 0, len(rowMap))
			for k := range rowMap {
				if !hasSchemaColumn(tblSchema.Columns, k) {
					return domain.DatabaseImportResult{}, fmt.Errorf("%w: JSON field %q does not exist in table %q", domain.ErrInvalidState, k, tblSchema.Table)
				}
				cols = append(cols, k)
			}
			slices.Sort(cols)
			qCols := make([]string, len(cols))
			phs := make([]string, len(cols))
			args := make([]any, len(cols))
			for i, col := range cols {
				qCols[i] = quoteIdent(conn.Driver, col)
				phs[i] = placeholder(conn.Driver, i+1)
				args[i] = rowMap[col]
			}
			insertSQL := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tblRef, strings.Join(qCols, ", "), strings.Join(phs, ", "))
			res, eErr := execTarget.ExecContext(qCtx, insertSQL, args...)
			if eErr != nil {
				return domain.DatabaseImportResult{}, fmt.Errorf("import JSON row %d failed: %w", stmtCount+1, eErr)
			}
			aff, _ := res.RowsAffected()
			rowsAffected += aff
			stmtCount++
		}
	}

	if tx != nil {
		if cErr := tx.Commit(); cErr != nil {
			return domain.DatabaseImportResult{}, fmt.Errorf("commit import transaction: %w", cErr)
		}
		tx = nil
	}

	durationMs := time.Since(start).Milliseconds()
	return domain.DatabaseImportResult{
		StatementsExecuted: stmtCount,
		RowsAffected:       rowsAffected,
		DurationMs:         durationMs,
		Message:            fmt.Sprintf("Imported %d statements (%d rows affected) in %dms", stmtCount, rowsAffected, durationMs),
	}, nil
}
