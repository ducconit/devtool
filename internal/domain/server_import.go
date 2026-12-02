package domain

// Supported import/export formats for SSH & VPS configurations.
const (
	ServerImportFormatAuto      = "auto"
	ServerImportFormatSSHConfig = "ssh_config"
	ServerImportFormatCSV       = "csv"
	ServerImportFormatJSON      = "json"
)

// ServerImportPreviewRequest holds raw uploaded/pasted SSH config/CSV/JSON content to parse.
type ServerImportPreviewRequest struct {
	Format  string `json:"format"`
	Content string `json:"content"`
}

// ImportedServerCandidate represents a single normalized SSH/VPS entry extracted for user review.
type ImportedServerCandidate struct {
	Name          string `json:"name"`
	Host          string `json:"host"`
	Port          int64  `json:"port"`
	User          string `json:"user"`
	AuthType      string `json:"auth_type"`
	KeyPath       string `json:"key_path"`
	Tags          string `json:"tags"`
	Group         string `json:"group,omitempty"`
	SourceFormat  string `json:"source_format"`
	AlreadyExists bool   `json:"already_exists"`
}

// ServerImportPreviewResult summarizes parsed candidates, skipped entries, and parser warnings.
type ServerImportPreviewResult struct {
	DetectedFormat string                    `json:"detected_format"`
	Candidates     []ImportedServerCandidate `json:"candidates"`
	Warnings       []string                  `json:"warnings,omitempty"`
	SkippedCount   int                       `json:"skipped_count"`
}

// ServerImportRequest contains confirmed server entries to persist.
type ServerImportRequest struct {
	Items          []ServerItem `json:"items"`
	SkipDuplicates bool         `json:"skip_duplicates"`
}

// ServerImportResult reports how many SSH servers were imported or skipped.
type ServerImportResult struct {
	ImportedCount int          `json:"imported_count"`
	SkippedCount  int          `json:"skipped_count"`
	Imported      []ServerItem `json:"imported"`
	Warnings      []string     `json:"warnings,omitempty"`
}

// ServerExportRequest specifies the export format and optional subset of server IDs.
type ServerExportRequest struct {
	Format    string   `json:"format"`
	ServerIDs []string `json:"server_ids,omitempty"`
}

// ServerExportResult contains the serialized SSH/VPS export payload and download metadata.
type ServerExportResult struct {
	Format      string `json:"format"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"`
	ServerCount int    `json:"server_count"`
}
