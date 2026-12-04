package domain

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	DefaultVietQRBindHost    = "127.0.0.1"
	DefaultVietQRPort        = 18765
	DefaultVietQRTokenTTL    = 300
	DefaultVietQRTokenPath   = "/api/token_generate"
	DefaultVietQRSyncPath    = "/bank/api/transaction-sync"
	DefaultVietQRBankCode    = "MB"
	DefaultVietQRBankAccount = "0852240768"
	DefaultVietQRAccountName = "DEVTOOL LOCAL MERCHANT"

	SettingKeyVietQRConfig SettingKey = "payment_vietqr_config_v1"
)

// Transaction lifecycle status values for local VietQR emulation.
const (
	VietQRTxStatusPending   = "PENDING"
	VietQRTxStatusPaid      = "PAID"
	VietQRTxStatusCancelled = "CANCELLED"
	VietQRTxStatusExpired   = "EXPIRED"
)

// Outgoing merchant callback delivery status values.
const (
	VietQRCallbackNone    = "NONE"
	VietQRCallbackSuccess = "SUCCESS"
	VietQRCallbackFailed  = "FAILED"
	VietQRCallbackSkipped = "SKIPPED"
)

// VietQRServerConfig configures the local VietQR HTTP emulator bind address and lifecycle.
type VietQRServerConfig struct {
	BindHost  string `json:"bind_host"`
	Port      int    `json:"port"`
	AutoStart bool   `json:"auto_start"`
}

// Validate checks host allowlist and unprivileged local port range.
func (c VietQRServerConfig) Validate() error {
	host := strings.TrimSpace(c.BindHost)
	if host == "" {
		host = DefaultVietQRBindHost
	}
	switch host {
	case "127.0.0.1", "0.0.0.0", "::1":
	default:
		return fmt.Errorf("%w: bind_host %q not in allowlist (127.0.0.1, 0.0.0.0, ::1)", ErrInvalidState, c.BindHost)
	}
	if c.Port < 1024 || c.Port > 65535 {
		return fmt.Errorf("%w: port %d must be between 1024 and 65535", ErrInvalidPort, c.Port)
	}
	return nil
}

// VietQRServerStatus reports runtime state of the embedded local VietQR HTTP server.
type VietQRServerStatus struct {
	Running   bool   `json:"running"`
	BindHost  string `json:"bind_host"`
	Port      int    `json:"port"`
	BaseURL   string `json:"base_url"`
	AutoStart bool   `json:"auto_start"`
	StartedAt string `json:"started_at,omitempty"`
	LastError string `json:"last_error,omitempty"`
}

// VietQRProject represents an isolated local VietQR merchant/sandbox project and its credentials.
type VietQRProject struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	VietQRUsername     string `json:"vietqr_username"`
	VietQRPassword     string `json:"vietqr_password"`
	JWTSecret          string `json:"jwt_secret"`
	TokenTTLSeconds    int64  `json:"token_ttl_seconds"`
	CallbackBaseURL    string `json:"callback_base_url"`
	CallbackTokenPath  string `json:"callback_token_path"`
	CallbackSyncPath   string `json:"callback_sync_path"`
	CallbackUsername   string `json:"callback_username"`
	CallbackPassword   string `json:"callback_password"`
	DefaultBankCode    string `json:"default_bank_code"`
	DefaultBankAccount string `json:"default_bank_account"`
	DefaultAccountName string `json:"default_account_name"`
	Enabled            bool   `json:"enabled"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

// VietQRProjectInput carries create/update fields for a VietQR project.
type VietQRProjectInput struct {
	ID                 string `json:"id,omitempty"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	VietQRUsername     string `json:"vietqr_username,omitempty"`
	VietQRPassword     string `json:"vietqr_password,omitempty"`
	TokenTTLSeconds    int64  `json:"token_ttl_seconds"`
	CallbackBaseURL    string `json:"callback_base_url"`
	CallbackTokenPath  string `json:"callback_token_path"`
	CallbackSyncPath   string `json:"callback_sync_path"`
	CallbackUsername   string `json:"callback_username"`
	CallbackPassword   string `json:"callback_password"`
	DefaultBankCode    string `json:"default_bank_code"`
	DefaultBankAccount string `json:"default_bank_account"`
	DefaultAccountName string `json:"default_account_name"`
	Enabled            bool   `json:"enabled"`
}

// Validate verifies required fields, TTL bounds, and callback URL/path hygiene.
func (p VietQRProject) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("%w: project name is required", ErrEmptyName)
	}
	if strings.TrimSpace(p.VietQRUsername) == "" {
		return fmt.Errorf("%w: vietqr_username is required", ErrInvalidState)
	}
	if strings.TrimSpace(p.VietQRPassword) == "" {
		return fmt.Errorf("%w: vietqr_password is required", ErrInvalidState)
	}
	if strings.TrimSpace(p.JWTSecret) == "" {
		return fmt.Errorf("%w: jwt_secret is required", ErrInvalidState)
	}
	if p.TokenTTLSeconds < 30 || p.TokenTTLSeconds > 86400 {
		return fmt.Errorf("%w: token_ttl_seconds must be between 30 and 86400", ErrInvalidState)
	}
	if base := strings.TrimSpace(p.CallbackBaseURL); base != "" {
		parsed, err := url.ParseRequestURI(base)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("%w: invalid callback_base_url %q (must start with http:// or https://)", ErrInvalidState, p.CallbackBaseURL)
		}
	}
	if tp := strings.TrimSpace(p.CallbackTokenPath); tp != "" && !strings.HasPrefix(tp, "/") {
		return fmt.Errorf("%w: callback_token_path must start with '/'", ErrInvalidState)
	}
	if sp := strings.TrimSpace(p.CallbackSyncPath); sp != "" && !strings.HasPrefix(sp, "/") {
		return fmt.Errorf("%w: callback_sync_path must start with '/'", ErrInvalidState)
	}
	return nil
}

// VietQRTransaction stores a QR generation request and its payment/callback execution trace.
type VietQRTransaction struct {
	ID                      string `json:"id"`
	ProjectID               string `json:"project_id"`
	TransactionRefID        string `json:"transaction_ref_id"`
	ReferenceNumber         string `json:"reference_number"`
	OrderID                 string `json:"order_id"`
	BankCode                string `json:"bank_code"`
	BankName                string `json:"bank_name"`
	BankAccount             string `json:"bank_account"`
	UserBankName            string `json:"user_bank_name"`
	Amount                  int64  `json:"amount"`
	Content                 string `json:"content"`
	QRType                  int64  `json:"qr_type"`
	TransType               string `json:"trans_type"`
	TerminalCode            string `json:"terminal_code"`
	SubTerminalCode         string `json:"sub_terminal_code"`
	ServiceCode             string `json:"service_code"`
	URLLink                 string `json:"url_link"`
	Note                    string `json:"note"`
	Sign                    string `json:"sign"`
	VAAccount               string `json:"va_account"`
	QRCode                  string `json:"qr_code"`
	QRLink                  string `json:"qr_link"`
	Status                  string `json:"status"`
	PaidAt                  string `json:"paid_at,omitempty"`
	CallbackStatus          string `json:"callback_status"`
	CallbackAttempts        int64  `json:"callback_attempts"`
	LastCallbackHTTPStatus  int64  `json:"last_callback_http_status"`
	LastCallbackError       string `json:"last_callback_error,omitempty"`
	LastCallbackRequest     string `json:"last_callback_request,omitempty"`
	LastCallbackResponse    string `json:"last_callback_response,omitempty"`
	PartnerRefTransactionID string `json:"partner_ref_transaction_id,omitempty"`
	LastCallbackAt          string `json:"last_callback_at,omitempty"`
	CreatedAt               string `json:"created_at"`
	UpdatedAt               string `json:"updated_at"`
}

// VietQRTransactionFilter defines pagination and search criteria for listing VietQR transactions.
type VietQRTransactionFilter struct {
	ProjectID      string `json:"project_id"`
	Status         string `json:"status"`
	CallbackStatus string `json:"callback_status"`
	Search         string `json:"search"`
	Page           int    `json:"page"`
	PageSize       int    `json:"page_size"`
}

// VietQRTransactionStats summarizes aggregate transaction counts and paid volume.
type VietQRTransactionStats struct {
	TotalCount          int64 `json:"total_count"`
	PendingCount        int64 `json:"pending_count"`
	PaidCount           int64 `json:"paid_count"`
	FailedCallbackCount int64 `json:"failed_callback_count"`
	TotalPaidAmount     int64 `json:"total_paid_amount"`
}

// VietQRTransactionPage contains a paginated slice of transactions and matching totals.
type VietQRTransactionPage struct {
	Items      []VietQRTransaction    `json:"items"`
	Total      int64                  `json:"total"`
	Page       int                    `json:"page"`
	PageSize   int                    `json:"page_size"`
	TotalPages int                    `json:"total_pages"`
	Stats      VietQRTransactionStats `json:"stats"`
}

// VietQRCreateTxInput creates a local QR/transaction entry directly from the DevTool UI.
type VietQRCreateTxInput struct {
	ProjectID       string `json:"project_id"`
	BankCode        string `json:"bank_code"`
	BankAccount     string `json:"bank_account"`
	UserBankName    string `json:"user_bank_name"`
	Amount          int64  `json:"amount"`
	Content         string `json:"content"`
	OrderID         string `json:"order_id"`
	QRType          int64  `json:"qr_type"`
	TransType       string `json:"trans_type"`
	TerminalCode    string `json:"terminal_code,omitempty"`
	SubTerminalCode string `json:"sub_terminal_code,omitempty"`
	ServiceCode     string `json:"service_code,omitempty"`
	Note            string `json:"note,omitempty"`
}

// VietQRBankInfo describes a supported VietQR bank code and its NAPAS BIN.
type VietQRBankInfo struct {
	Code      string `json:"code"`
	BIN       string `json:"bin"`
	ShortName string `json:"short_name"`
	FullName  string `json:"full_name"`
}
