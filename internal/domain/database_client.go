package domain

import (
	"fmt"
	"strings"
)

const (
	DBDriverPostgres = "postgres"
	DBDriverMySQL    = "mysql"
	DBDriverMariaDB  = "mariadb"
	DBDriverSQLite   = "sqlite"

	SSHAuthPassword   = "password"
	SSHAuthPrivateKey = "private_key"
	SSHAuthAgent      = "agent"
)

// DatabaseConnection defines a saved multi-driver database connection with optional SSH tunneling.
type DatabaseConnection struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Driver            string `json:"driver"` // "postgres", "mysql", "mariadb", "sqlite"
	Host              string `json:"host"`
	Port              int    `json:"port"`
	Username          string `json:"username"`
	Password          string `json:"password"`
	Database          string `json:"database"`
	FilePath          string `json:"file_path,omitempty"`
	SSLMode           string `json:"ssl_mode,omitempty"`
	Color             string `json:"color,omitempty"`
	SSHEnabled        bool   `json:"ssh_enabled"`
	SSHHost           string `json:"ssh_host,omitempty"`
	SSHPort           int    `json:"ssh_port,omitempty"`
	SSHUser           string `json:"ssh_user,omitempty"`
	SSHAuthType       string `json:"ssh_auth_type,omitempty"` // "password", "private_key", "agent"
	SSHPassword       string `json:"ssh_password,omitempty"`
	SSHPrivateKeyPath string `json:"ssh_private_key_path,omitempty"`
	SSHPassphrase     string `json:"ssh_passphrase,omitempty"`
	SSHStrictHostKey  bool   `json:"ssh_strict_host_key"`
	ReadOnly          bool   `json:"read_only"`
	CreatedAt         string `json:"created_at,omitempty"`
	UpdatedAt         string `json:"updated_at,omitempty"`
}

func hasPathTraversal(raw string) bool {
	normalized := strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
	for _, seg := range strings.Split(normalized, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

// Validate enforces strict schema, port, driver, path, and SSH tunnel constraints.
func (c DatabaseConnection) Validate() error {
	name := strings.TrimSpace(c.Name)
	if name == "" || len(name) > 100 || strings.ContainsAny(name, "\r\n\x00") {
		return fmt.Errorf("%w: connection name %q is invalid", ErrInvalidState, c.Name)
	}

	switch c.Driver {
	case DBDriverPostgres, DBDriverMySQL, DBDriverMariaDB, DBDriverSQLite:
	default:
		return fmt.Errorf("%w: unsupported database driver %q", ErrInvalidState, c.Driver)
	}

	if c.Driver == DBDriverSQLite {
		fp := strings.TrimSpace(c.FilePath)
		if fp == "" {
			return fmt.Errorf("%w: sqlite file_path is required", ErrInvalidState)
		}
		if strings.ContainsRune(fp, '\x00') || hasPathTraversal(fp) {
			return fmt.Errorf("%w: invalid sqlite file_path %q", ErrInvalidState, c.FilePath)
		}
	} else {
		host := strings.TrimSpace(c.Host)
		if host == "" || strings.ContainsAny(host, " \t\r\n\x00") {
			return fmt.Errorf("%w: host %q is invalid", ErrInvalidState, c.Host)
		}
		if c.Port < 1 || c.Port > 65535 {
			return fmt.Errorf("%w: port %d must be between 1 and 65535", ErrInvalidState, c.Port)
		}
	}

	if c.SSHEnabled {
		sshHost := strings.TrimSpace(c.SSHHost)
		if sshHost == "" || strings.ContainsAny(sshHost, " \t\r\n\x00") {
			return fmt.Errorf("%w: ssh_host %q is invalid", ErrInvalidState, c.SSHHost)
		}
		if c.SSHPort < 1 || c.SSHPort > 65535 {
			return fmt.Errorf("%w: ssh_port %d must be between 1 and 65535", ErrInvalidState, c.SSHPort)
		}
		sshUser := strings.TrimSpace(c.SSHUser)
		if sshUser == "" || strings.ContainsAny(sshUser, " \t\r\n\x00") {
			return fmt.Errorf("%w: ssh_user %q is invalid", ErrInvalidState, c.SSHUser)
		}
		switch c.SSHAuthType {
		case SSHAuthPassword, SSHAuthAgent:
		case SSHAuthPrivateKey:
			kp := strings.TrimSpace(c.SSHPrivateKeyPath)
			if kp == "" || strings.ContainsRune(kp, '\x00') || hasPathTraversal(kp) {
				return fmt.Errorf("%w: ssh_private_key_path %q is invalid", ErrInvalidState, c.SSHPrivateKeyPath)
			}
		default:
			return fmt.Errorf("%w: unsupported ssh_auth_type %q", ErrInvalidState, c.SSHAuthType)
		}
	}

	return nil
}

// SSHHostKeyPrompt carries server host key metadata when strict known_hosts verification rejects an unknown or changed key.
type SSHHostKeyPrompt struct {
	Host           string `json:"host"`
	KeyType        string `json:"key_type"`
	Fingerprint    string `json:"fingerprint"`
	PublicKey      string `json:"public_key"`
	KnownHostsPath string `json:"known_hosts_path"`
	Mismatch       bool   `json:"mismatch"`
}

// DatabaseConnectionTestResult summarizes a live connectivity test against a database target.
type DatabaseConnectionTestResult struct {
	Connected     bool              `json:"connected"`
	ServerVersion string            `json:"server_version"`
	LatencyMs     int64             `json:"latency_ms"`
	TunnelActive  bool              `json:"tunnel_active"`
	Message       string            `json:"message"`
	Logs          []string          `json:"logs,omitempty"`
	HostKeyPrompt *SSHHostKeyPrompt `json:"host_key_prompt,omitempty"`
}

// DatabaseTableSummary describes a table or view inside a database/schema.
type DatabaseTableSummary struct {
	Schema      string `json:"schema"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "TABLE", "VIEW"
	RowEstimate int64  `json:"row_estimate"`
}

// DatabaseColumnInfo describes column metadata for a table.
type DatabaseColumnInfo struct {
	Name         string `json:"name"`
	DataType     string `json:"data_type"`
	Nullable     bool   `json:"nullable"`
	DefaultValue string `json:"default_value"`
	IsPrimaryKey bool   `json:"is_primary_key"`
	Extra        string `json:"extra,omitempty"`
	Comment      string `json:"comment,omitempty"`
}

// DatabaseIndexInfo describes an index on a table.
type DatabaseIndexInfo struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique"`
	Primary bool     `json:"primary"`
}

// DatabaseTableSchema holds full structural inspection metadata for a table.
type DatabaseTableSchema struct {
	Database string               `json:"database"`
	Schema   string               `json:"schema"`
	Table    string               `json:"table"`
	Columns  []DatabaseColumnInfo `json:"columns"`
	Indexes  []DatabaseIndexInfo  `json:"indexes"`
	DDL      string               `json:"ddl"`
}

// DatabaseRecordsRequest defines paginated, sorted, and filtered row browsing parameters.
type DatabaseRecordsRequest struct {
	ConnectionID string `json:"connection_id"`
	Database     string `json:"database"`
	Schema       string `json:"schema"`
	Table        string `json:"table"`
	Page         int    `json:"page"`
	PageSize     int    `json:"page_size"`
	OrderBy      string `json:"order_by,omitempty"`
	OrderDir     string `json:"order_dir,omitempty"` // "ASC" or "DESC"
	FilterColumn string `json:"filter_column,omitempty"`
	FilterValue  string `json:"filter_value,omitempty"`
}

// DatabaseQueryRequest executes an ad-hoc SQL statement or script against a connection.
type DatabaseQueryRequest struct {
	ConnectionID string `json:"connection_id"`
	Database     string `json:"database"`
	SQL          string `json:"sql"`
	Limit        int    `json:"limit"`
}

// DatabaseQueryResult returns tabular rows or mutation counts from a query or table browse.
type DatabaseQueryResult struct {
	Columns      []string `json:"columns"`
	Rows         [][]any  `json:"rows"`
	TotalRows    int64    `json:"total_rows"`
	RowsAffected int64    `json:"rows_affected"`
	DurationMs   int64    `json:"duration_ms"`
	Truncated    bool     `json:"truncated"`
	IsResultSet  bool     `json:"is_result_set"`
	Message      string   `json:"message"`
}

// DatabaseRowMutationRequest defines single-row insert, update, or delete inputs.
type DatabaseRowMutationRequest struct {
	ConnectionID string         `json:"connection_id"`
	Database     string         `json:"database"`
	Schema       string         `json:"schema"`
	Table        string         `json:"table"`
	Values       map[string]any `json:"values"`
	PrimaryKey   map[string]any `json:"primary_key"`
}

// DatabaseExportRequest specifies parameters for exporting tables or query data.
type DatabaseExportRequest struct {
	ConnectionID  string   `json:"connection_id"`
	Database      string   `json:"database"`
	Schema        string   `json:"schema"`
	Tables        []string `json:"tables"`
	Format        string   `json:"format"` // "sql", "csv", "json"
	IncludeSchema bool     `json:"include_schema"`
	IncludeData   bool     `json:"include_data"`
	OutputPath    string   `json:"output_path,omitempty"`
}

// DatabaseExportResult returns metadata and optional inline content from an export job.
type DatabaseExportResult struct {
	Format       string `json:"format"`
	FileName     string `json:"file_name"`
	OutputPath   string `json:"output_path,omitempty"`
	Content      string `json:"content,omitempty"`
	BytesWritten int64  `json:"bytes_written"`
	TablesCount  int    `json:"tables_count"`
	RowsCount    int64  `json:"rows_count"`
	DurationMs   int64  `json:"duration_ms"`
}

// DatabaseImportRequest specifies parameters for importing SQL, CSV, or JSON data.
type DatabaseImportRequest struct {
	ConnectionID   string `json:"connection_id"`
	Database       string `json:"database"`
	Schema         string `json:"schema"`
	Table          string `json:"table,omitempty"`
	Format         string `json:"format"` // "sql", "csv", "json"
	Content        string `json:"content,omitempty"`
	FilePath       string `json:"file_path,omitempty"`
	UseTransaction bool   `json:"use_transaction"`
}

// DatabaseImportResult summarizes execution stats from importing into a database.
type DatabaseImportResult struct {
	StatementsExecuted int    `json:"statements_executed"`
	RowsAffected       int64  `json:"rows_affected"`
	DurationMs         int64  `json:"duration_ms"`
	Message            string `json:"message"`
}
