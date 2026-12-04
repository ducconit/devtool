package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"devtool/internal/domain"
)

const (
	vietqrRouteTokenGenerate = "/vqr/api/token_generate"
	vietqrRouteQRGenerate    = "/vqr/api/qr/generate-customer"
	vietqrRouteTestCallback  = "/vqr/bank/api/test/transaction-callback"
	vietqrRouteQRViewPrefix  = "/vqr/qr/"
	vietqrMaxResponseBytes   = 64 * 1024
)

var vietqrReceiptTmpl = template.Must(template.New("vietqrReceipt").Parse(`<!DOCTYPE html>
<html lang="vi">
<head>
<meta charset="utf-8" />
<title>VietQR Local Emulator — {{.OrderID}}</title>
<style>
  body { font-family: ui-monospace, monospace; background: #060A14; color: #E2E8F0; margin: 0; padding: 32px; }
  .card { max-width: 560px; margin: 0 auto; background: #0B1120; border: 1px solid #1E293B; border-radius: 12px; padding: 24px; }
  .badge { display: inline-block; padding: 4px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; background: #0EA5E922; color: #38BDF8; border: 1px solid #38BDF855; }
  .row { display: flex; justify-content: space-between; padding: 8px 0; border-bottom: 1px solid #1E293B; font-size: 13px; gap: 16px; }
  .label { color: #94A3B8; }
  .val { color: #F8FAFC; text-align: right; word-break: break-all; }
  pre { background: #020617; border: 1px solid #1E293B; border-radius: 8px; padding: 12px; overflow-x: auto; font-size: 11px; color: #7DD3FC; }
</style>
</head>
<body>
  <div class="card">
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px;">
      <strong style="font-size:16px;">VietQR Local Emulator</strong>
      <span class="badge">{{.Status}}</span>
    </div>
    <div class="row"><span class="label">Order ID</span><span class="val">{{.OrderID}}</span></div>
    <div class="row"><span class="label">Transaction Ref</span><span class="val">{{.TransactionRefID}}</span></div>
    <div class="row"><span class="label">Bank</span><span class="val">{{.BankCode}} — {{.BankName}}</span></div>
    <div class="row"><span class="label">Account</span><span class="val">{{.BankAccount}} ({{.UserBankName}})</span></div>
    <div class="row"><span class="label">Amount</span><span class="val">{{.Amount}} VND</span></div>
    <div class="row"><span class="label">Content</span><span class="val">{{.Content}}</span></div>
    <div style="margin-top:16px;">
      <div class="label" style="font-size:12px;margin-bottom:6px;">EMVCo QR Payload</div>
      <pre>{{.QRCode}}</pre>
    </div>
  </div>
</body>
</html>`))

type flexInt64 int64

func (f *flexInt64) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*f = 0
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*f = 0
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return err
		}
		*f = flexInt64(n)
		return nil
	}
	var n int64
	if err := json.Unmarshal(trimmed, &n); err != nil {
		return err
	}
	*f = flexInt64(n)
	return nil
}

type vietqrService struct {
	repo         VietQRRepository
	settingsRepo SettingsRepository
	broadcaster  VietQREventBroadcaster
	httpClient   *http.Client

	mu        sync.Mutex
	config    domain.VietQRServerConfig
	server    *http.Server
	listener  net.Listener
	running   bool
	actualURL string
	startedAt time.Time
	lastError string
}

// NewVietQRService creates an embedded local VietQR emulator service backed by SQLite.
func NewVietQRService(
	repo VietQRRepository,
	settingsRepo SettingsRepository,
	broadcaster VietQREventBroadcaster,
) VietQRService {
	client := &http.Client{Timeout: 10 * time.Second}
	return NewVietQRServiceWithHTTPClient(repo, settingsRepo, broadcaster, client)
}

// NewVietQRServiceWithHTTPClient allows injecting a custom HTTP client for deterministic tests.
func NewVietQRServiceWithHTTPClient(
	repo VietQRRepository,
	settingsRepo SettingsRepository,
	broadcaster VietQREventBroadcaster,
	httpClient *http.Client,
) VietQRService {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	svc := &vietqrService{
		repo:         repo,
		settingsRepo: settingsRepo,
		broadcaster:  broadcaster,
		httpClient:   httpClient,
		config: domain.VietQRServerConfig{
			BindHost:  domain.DefaultVietQRBindHost,
			Port:      domain.DefaultVietQRPort,
			AutoStart: false,
		},
	}

	cfg := svc.loadConfigLocked(context.Background())
	svc.config = cfg
	if cfg.AutoStart {
		if _, err := svc.StartServer(context.Background()); err != nil {
			svc.mu.Lock()
			svc.lastError = err.Error()
			svc.mu.Unlock()
		}
	}
	return svc
}

func (s *vietqrService) loadConfigLocked(ctx context.Context) domain.VietQRServerConfig {
	cfg := domain.VietQRServerConfig{
		BindHost:  domain.DefaultVietQRBindHost,
		Port:      domain.DefaultVietQRPort,
		AutoStart: false,
	}
	if s.settingsRepo == nil {
		return cfg
	}
	raw, err := s.settingsRepo.GetSetting(ctx, string(domain.SettingKeyVietQRConfig))
	if err != nil || strings.TrimSpace(raw) == "" {
		return cfg
	}
	var parsed domain.VietQRServerConfig
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return cfg
	}
	if strings.TrimSpace(parsed.BindHost) == "" {
		parsed.BindHost = domain.DefaultVietQRBindHost
	}
	if parsed.Port == 0 {
		parsed.Port = domain.DefaultVietQRPort
	}
	if err := parsed.Validate(); err != nil {
		return cfg
	}
	return parsed
}

func (s *vietqrService) saveConfig(ctx context.Context, cfg domain.VietQRServerConfig) error {
	if s.settingsRepo == nil {
		return nil
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.settingsRepo.SetSetting(ctx, string(domain.SettingKeyVietQRConfig), string(raw))
}

func (s *vietqrService) statusSnapshotLocked() domain.VietQRServerStatus {
	baseURL := s.actualURL
	if baseURL == "" {
		host := s.config.BindHost
		if host == "" || host == "0.0.0.0" {
			host = "127.0.0.1"
		}
		baseURL = fmt.Sprintf("http://%s", net.JoinHostPort(host, strconv.Itoa(s.config.Port)))
	}
	started := ""
	if !s.startedAt.IsZero() {
		started = s.startedAt.UTC().Format(time.RFC3339)
	}
	return domain.VietQRServerStatus{
		Running:   s.running,
		BindHost:  s.config.BindHost,
		Port:      s.config.Port,
		BaseURL:   baseURL,
		AutoStart: s.config.AutoStart,
		StartedAt: started,
		LastError: s.lastError,
	}
}

func (s *vietqrService) GetServerStatus(_ context.Context) (domain.VietQRServerStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.statusSnapshotLocked(), nil
}

func (s *vietqrService) StartServer(_ context.Context) (domain.VietQRServerStatus, error) {
	s.mu.Lock()
	if s.running && s.server != nil {
		snap := s.statusSnapshotLocked()
		s.mu.Unlock()
		return snap, nil
	}

	cfg := s.config
	if err := cfg.Validate(); err != nil {
		s.lastError = err.Error()
		s.mu.Unlock()
		return domain.VietQRServerStatus{}, err
	}

	addr := net.JoinHostPort(cfg.BindHost, strconv.Itoa(cfg.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		s.lastError = err.Error()
		s.mu.Unlock()
		return domain.VietQRServerStatus{}, fmt.Errorf("listen local vietqr server on %s: %w", addr, err)
	}

	tcpAddr, ok := ln.Addr().(*net.TCPAddr)
	actualPort := cfg.Port
	if ok && tcpAddr.Port > 0 {
		actualPort = tcpAddr.Port
	}
	publicHost := cfg.BindHost
	if publicHost == "" || publicHost == "0.0.0.0" {
		publicHost = "127.0.0.1"
	}

	httpSrv := &http.Server{
		Handler:           s.buildHTTPMux(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	s.listener = ln
	s.server = httpSrv
	s.running = true
	s.startedAt = time.Now().UTC()
	s.lastError = ""
	s.actualURL = fmt.Sprintf("http://%s", net.JoinHostPort(publicHost, strconv.Itoa(actualPort)))
	snap := s.statusSnapshotLocked()
	s.mu.Unlock()

	go func(srv *http.Server, l net.Listener) {
		err := srv.Serve(l)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.mu.Lock()
			if s.server == srv {
				s.running = false
				s.lastError = err.Error()
				s.server = nil
				s.listener = nil
			}
			s.mu.Unlock()
		}
	}(httpSrv, ln)

	return snap, nil
}

func (s *vietqrService) StopServer(ctx context.Context) (domain.VietQRServerStatus, error) {
	s.mu.Lock()
	srv := s.server
	s.server = nil
	s.listener = nil
	s.running = false
	s.startedAt = time.Time{}
	s.actualURL = ""
	snap := s.statusSnapshotLocked()
	s.mu.Unlock()

	if srv != nil {
		shutCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}
	return snap, nil
}

func (s *vietqrService) UpdateServerConfig(ctx context.Context, cfg domain.VietQRServerConfig) (domain.VietQRServerStatus, error) {
	if strings.TrimSpace(cfg.BindHost) == "" {
		cfg.BindHost = domain.DefaultVietQRBindHost
	}
	if cfg.Port == 0 {
		cfg.Port = domain.DefaultVietQRPort
	}
	if err := cfg.Validate(); err != nil {
		return domain.VietQRServerStatus{}, err
	}

	s.mu.Lock()
	wasRunning := s.running
	changedEndpoint := s.config.BindHost != cfg.BindHost || s.config.Port != cfg.Port
	s.config = cfg
	s.mu.Unlock()

	if err := s.saveConfig(ctx, cfg); err != nil {
		return domain.VietQRServerStatus{}, fmt.Errorf("save vietqr config: %w", err)
	}

	if wasRunning && changedEndpoint {
		if _, err := s.StopServer(ctx); err != nil {
			return domain.VietQRServerStatus{}, err
		}
		return s.StartServer(ctx)
	}
	return s.GetServerStatus(ctx)
}

func (s *vietqrService) Shutdown(ctx context.Context) error {
	_, err := s.StopServer(ctx)
	return err
}

func randomHexToken(byteLen int) string {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return generateID()
	}
	return hex.EncodeToString(buf)
}

func normalizeProjectInput(input domain.VietQRProjectInput) domain.VietQRProjectInput {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.VietQRUsername = strings.TrimSpace(input.VietQRUsername)
	input.VietQRPassword = strings.TrimSpace(input.VietQRPassword)
	if input.TokenTTLSeconds == 0 {
		input.TokenTTLSeconds = domain.DefaultVietQRTokenTTL
	}
	input.CallbackBaseURL = strings.TrimRight(strings.TrimSpace(input.CallbackBaseURL), "/")
	input.CallbackTokenPath = strings.TrimSpace(input.CallbackTokenPath)
	if input.CallbackTokenPath == "" {
		input.CallbackTokenPath = domain.DefaultVietQRTokenPath
	}
	input.CallbackSyncPath = strings.TrimSpace(input.CallbackSyncPath)
	if input.CallbackSyncPath == "" {
		input.CallbackSyncPath = domain.DefaultVietQRSyncPath
	}
	input.CallbackUsername = strings.TrimSpace(input.CallbackUsername)
	input.DefaultBankCode = strings.ToUpper(strings.TrimSpace(input.DefaultBankCode))
	if input.DefaultBankCode == "" {
		input.DefaultBankCode = domain.DefaultVietQRBankCode
	}
	input.DefaultBankAccount = strings.TrimSpace(input.DefaultBankAccount)
	if input.DefaultBankAccount == "" {
		input.DefaultBankAccount = domain.DefaultVietQRBankAccount
	}
	input.DefaultAccountName = strings.ToUpper(strings.TrimSpace(input.DefaultAccountName))
	if input.DefaultAccountName == "" {
		input.DefaultAccountName = domain.DefaultVietQRAccountName
	}
	return input
}

func (s *vietqrService) ListProjects(ctx context.Context) ([]domain.VietQRProject, error) {
	return s.repo.ListVietQRProjects(ctx)
}

func (s *vietqrService) CreateProject(ctx context.Context, input domain.VietQRProjectInput) (*domain.VietQRProject, error) {
	norm := normalizeProjectInput(input)
	id := strings.TrimSpace(norm.ID)
	if id == "" {
		id = "vqprj_" + generateID()
	}
	username := norm.VietQRUsername
	if username == "" {
		username = "vqr_" + randomHexToken(6)
	}
	password := norm.VietQRPassword
	if password == "" {
		password = "vqsec_" + randomHexToken(12)
	}
	jwtSecret := "vqj_" + randomHexToken(24)

	project := domain.VietQRProject{
		ID:                 id,
		Name:               norm.Name,
		Description:        norm.Description,
		VietQRUsername:     username,
		VietQRPassword:     password,
		JWTSecret:          jwtSecret,
		TokenTTLSeconds:    norm.TokenTTLSeconds,
		CallbackBaseURL:    norm.CallbackBaseURL,
		CallbackTokenPath:  norm.CallbackTokenPath,
		CallbackSyncPath:   norm.CallbackSyncPath,
		CallbackUsername:   norm.CallbackUsername,
		CallbackPassword:   norm.CallbackPassword,
		DefaultBankCode:    norm.DefaultBankCode,
		DefaultBankAccount: norm.DefaultBankAccount,
		DefaultAccountName: norm.DefaultAccountName,
		Enabled:            norm.Enabled,
	}
	if err := project.Validate(); err != nil {
		return nil, err
	}
	return s.repo.CreateVietQRProject(ctx, project)
}

func (s *vietqrService) UpdateProject(ctx context.Context, input domain.VietQRProjectInput) (*domain.VietQRProject, error) {
	id := strings.TrimSpace(input.ID)
	if id == "" {
		return nil, fmt.Errorf("%w: project id is required", domain.ErrInvalidState)
	}
	existing, err := s.repo.GetVietQRProjectByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, fmt.Errorf("%w: vietqr project %q not found", domain.ErrInvalidState, id)
	}

	norm := normalizeProjectInput(input)
	updated := domain.VietQRProject{
		ID:                 existing.ID,
		Name:               norm.Name,
		Description:        norm.Description,
		VietQRUsername:     existing.VietQRUsername,
		VietQRPassword:     existing.VietQRPassword,
		JWTSecret:          existing.JWTSecret,
		TokenTTLSeconds:    norm.TokenTTLSeconds,
		CallbackBaseURL:    norm.CallbackBaseURL,
		CallbackTokenPath:  norm.CallbackTokenPath,
		CallbackSyncPath:   norm.CallbackSyncPath,
		CallbackUsername:   norm.CallbackUsername,
		CallbackPassword:   norm.CallbackPassword,
		DefaultBankCode:    norm.DefaultBankCode,
		DefaultBankAccount: norm.DefaultBankAccount,
		DefaultAccountName: norm.DefaultAccountName,
		Enabled:            norm.Enabled,
	}
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	return s.repo.UpdateVietQRProject(ctx, updated)
}

func (s *vietqrService) DeleteProject(ctx context.Context, id string) error {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return fmt.Errorf("%w: project id is required", domain.ErrInvalidState)
	}
	return s.repo.DeleteVietQRProject(ctx, trimmed)
}

func (s *vietqrService) RotateProjectCredentials(ctx context.Context, id string) (*domain.VietQRProject, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: project id is required", domain.ErrInvalidState)
	}
	existing, err := s.repo.GetVietQRProjectByID(ctx, trimmed)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, fmt.Errorf("%w: vietqr project %q not found", domain.ErrInvalidState, trimmed)
	}
	newUser := "vqr_" + randomHexToken(6)
	newPass := "vqsec_" + randomHexToken(12)
	newSecret := "vqj_" + randomHexToken(24)
	return s.repo.UpdateVietQRProjectCredentials(ctx, existing.ID, newUser, newPass, newSecret)
}

func (s *vietqrService) ListTransactions(ctx context.Context, filter domain.VietQRTransactionFilter) (domain.VietQRTransactionPage, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	filter.Page = page
	filter.PageSize = pageSize

	items, err := s.repo.ListVietQRTransactions(ctx, filter)
	if err != nil {
		return domain.VietQRTransactionPage{}, err
	}
	total, err := s.repo.CountVietQRTransactions(ctx, filter)
	if err != nil {
		return domain.VietQRTransactionPage{}, err
	}
	stats, err := s.repo.GetVietQRTransactionStats(ctx, filter.ProjectID)
	if err != nil {
		return domain.VietQRTransactionPage{}, err
	}
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if totalPages < 1 {
		totalPages = 1
	}

	return domain.VietQRTransactionPage{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		Stats:      stats,
	}, nil
}

func (s *vietqrService) CreateManualTransaction(ctx context.Context, input domain.VietQRCreateTxInput) (*domain.VietQRTransaction, error) {
	projectID := strings.TrimSpace(input.ProjectID)
	if projectID == "" {
		return nil, fmt.Errorf("%w: project_id is required", domain.ErrInvalidState)
	}
	project, err := s.repo.GetVietQRProjectByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, fmt.Errorf("%w: vietqr project %q not found", domain.ErrInvalidState, projectID)
	}

	bankCode := strings.ToUpper(strings.TrimSpace(input.BankCode))
	if bankCode == "" {
		bankCode = project.DefaultBankCode
	}
	bankAccount := strings.TrimSpace(input.BankAccount)
	if bankAccount == "" {
		bankAccount = project.DefaultBankAccount
	}
	userBankName := strings.ToUpper(strings.TrimSpace(input.UserBankName))
	if userBankName == "" {
		userBankName = project.DefaultAccountName
	}
	content := strings.TrimSpace(input.Content)
	if content == "" {
		return nil, fmt.Errorf("%w: content is required", domain.ErrInvalidState)
	}
	transType := strings.ToUpper(strings.TrimSpace(input.TransType))
	if transType != "D" {
		transType = "C"
	}
	orderID := strings.TrimSpace(input.OrderID)
	if orderID == "" && input.QRType == 0 {
		orderID = "ORD" + strings.ToUpper(randomHexToken(4))
	}

	return s.createTransactionRecord(ctx, *project, qrGeneratePayload{
		BankCode:        bankCode,
		BankAccount:     bankAccount,
		UserBankName:    userBankName,
		Content:         content,
		QRType:          flexInt64(input.QRType),
		Amount:          flexInt64(input.Amount),
		OrderID:         orderID,
		TransType:       transType,
		TerminalCode:    strings.TrimSpace(input.TerminalCode),
		SubTerminalCode: strings.TrimSpace(input.SubTerminalCode),
		ServiceCode:     strings.TrimSpace(input.ServiceCode),
		Note:            strings.TrimSpace(input.Note),
	})
}

func (s *vietqrService) MarkTransactionPaid(ctx context.Context, txID string, triggerCallback bool) (*domain.VietQRTransaction, error) {
	tx, err := s.repo.GetVietQRTransactionByID(ctx, strings.TrimSpace(txID))
	if err != nil {
		return nil, err
	}
	if tx == nil {
		return nil, fmt.Errorf("%w: transaction %q not found", domain.ErrInvalidState, txID)
	}
	if tx.Status == domain.VietQRTxStatusCancelled {
		return nil, fmt.Errorf("%w: cannot pay a cancelled transaction", domain.ErrInvalidState)
	}

	refNum := tx.ReferenceNumber
	if strings.TrimSpace(refNum) == "" {
		refNum = "FT" + strings.ToUpper(randomHexToken(6))
	}
	paidAt := tx.PaidAt
	if paidAt == "" {
		paidAt = time.Now().UTC().Format(time.RFC3339)
	}

	updated, err := s.repo.UpdateVietQRTransactionPayment(ctx, tx.ID, domain.VietQRTxStatusPaid, paidAt, refNum)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, fmt.Errorf("%w: failed to update transaction payment", domain.ErrInvalidState)
	}
	s.emitTx(*updated)

	if !triggerCallback {
		return updated, nil
	}

	project, err := s.repo.GetVietQRProjectByID(ctx, updated.ProjectID)
	if err != nil {
		return updated, err
	}
	if project == nil {
		return updated, nil
	}

	afterCB, _ := s.deliverMerchantCallback(ctx, *project, *updated)
	if afterCB != nil {
		return afterCB, nil
	}
	return updated, nil
}

func (s *vietqrService) RetryTransactionCallback(ctx context.Context, txID string) (*domain.VietQRTransaction, error) {
	tx, err := s.repo.GetVietQRTransactionByID(ctx, strings.TrimSpace(txID))
	if err != nil {
		return nil, err
	}
	if tx == nil {
		return nil, fmt.Errorf("%w: transaction %q not found", domain.ErrInvalidState, txID)
	}
	if tx.Status != domain.VietQRTxStatusPaid {
		return nil, fmt.Errorf("%w: only PAID transactions can trigger callback retry", domain.ErrInvalidState)
	}
	project, err := s.repo.GetVietQRProjectByID(ctx, tx.ProjectID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, fmt.Errorf("%w: project %q not found", domain.ErrInvalidState, tx.ProjectID)
	}
	updated, cbErr := s.deliverMerchantCallback(ctx, *project, *tx)
	if updated != nil {
		return updated, cbErr
	}
	return nil, cbErr
}

func (s *vietqrService) CancelTransaction(ctx context.Context, txID string) (*domain.VietQRTransaction, error) {
	tx, err := s.repo.GetVietQRTransactionByID(ctx, strings.TrimSpace(txID))
	if err != nil {
		return nil, err
	}
	if tx == nil {
		return nil, fmt.Errorf("%w: transaction %q not found", domain.ErrInvalidState, txID)
	}
	if tx.Status == domain.VietQRTxStatusPaid {
		return nil, fmt.Errorf("%w: cannot cancel a paid transaction", domain.ErrInvalidState)
	}
	updated, err := s.repo.UpdateVietQRTransactionStatus(ctx, tx.ID, domain.VietQRTxStatusCancelled)
	if err != nil {
		return nil, err
	}
	if updated != nil {
		s.emitTx(*updated)
	}
	return updated, nil
}

func (s *vietqrService) DeleteTransaction(ctx context.Context, txID string) error {
	trimmed := strings.TrimSpace(txID)
	if trimmed == "" {
		return fmt.Errorf("%w: transaction id is required", domain.ErrInvalidState)
	}
	return s.repo.DeleteVietQRTransaction(ctx, trimmed)
}

func (s *vietqrService) ListSupportedBanks(_ context.Context) ([]domain.VietQRBankInfo, error) {
	return ListSupportedVietQRBanks(), nil
}

func (s *vietqrService) emitTx(tx domain.VietQRTransaction) {
	if s.broadcaster != nil {
		s.broadcaster.BroadcastVietQRTransaction(tx)
	}
}

func (s *vietqrService) currentBaseURL() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.statusSnapshotLocked().BaseURL
}

// --- Pure stdlib HS256 JWT helpers compatible with VietQR's token format ---

type vietqrJWTClaims struct {
	Authorities []string `json:"authorities"`
	User        string   `json:"user"`
	PID         string   `json:"pid"`
	IAT         int64    `json:"iat"`
	EXP         int64    `json:"exp"`
}

func signVietQRJWT(project domain.VietQRProject, now time.Time) (string, error) {
	ttl := project.TokenTTLSeconds
	if ttl <= 0 {
		ttl = domain.DefaultVietQRTokenTTL
	}
	headerJSON := `{"alg":"HS256","typ":"JWT"}`
	claims := vietqrJWTClaims{
		Authorities: []string{"ROLE_USER"},
		User:        project.VietQRUsername,
		PID:         project.ID,
		IAT:         now.Unix(),
		EXP:         now.Add(time.Duration(ttl) * time.Second).Unix(),
	}
	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	unsigned := base64.RawURLEncoding.EncodeToString([]byte(headerJSON)) + "." + base64.RawURLEncoding.EncodeToString(claimsBytes)
	mac := hmac.New(sha256.New, []byte(project.JWTSecret))
	_, _ = mac.Write([]byte(unsigned))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return unsigned + "." + sig, nil
}

func (s *vietqrService) verifyVietQRJWT(ctx context.Context, token string, now time.Time) (*domain.VietQRProject, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 {
		return nil, errors.New("INVALID_TOKEN")
	}
	claimsRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("INVALID_TOKEN")
	}
	var claims vietqrJWTClaims
	if err := json.Unmarshal(claimsRaw, &claims); err != nil {
		return nil, errors.New("INVALID_TOKEN")
	}
	if claims.EXP <= now.Unix() {
		return nil, errors.New("TOKEN_EXPIRED")
	}

	var project *domain.VietQRProject
	if claims.PID != "" {
		project, err = s.repo.GetVietQRProjectByID(ctx, claims.PID)
	} else if claims.User != "" {
		project, err = s.repo.GetVietQRProjectByUsername(ctx, claims.User)
	}
	if err != nil || project == nil || !project.Enabled {
		return nil, errors.New("PROJECT_NOT_FOUND_OR_DISABLED")
	}

	unsigned := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(project.JWTSecret))
	_, _ = mac.Write([]byte(unsigned))
	expectedSig := mac.Sum(nil)

	gotSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(expectedSig, gotSig) {
		return nil, errors.New("INVALID_TOKEN_SIGNATURE")
	}
	return project, nil
}

// --- Embedded Local VietQR HTTP Server ---

type qrGeneratePayload struct {
	BankCode        string    `json:"bankCode"`
	BankAccount     string    `json:"bankAccount"`
	UserBankName    string    `json:"userBankName"`
	Content         string    `json:"content"`
	QRType          flexInt64 `json:"qrType"`
	Amount          flexInt64 `json:"amount"`
	OrderID         string    `json:"orderId"`
	TransType       string    `json:"transType"`
	TerminalCode    string    `json:"terminalCode"`
	SubTerminalCode string    `json:"subTerminalCode"`
	ServiceCode     string    `json:"serviceCode"`
	URLLink         string    `json:"urlLink"`
	Note            string    `json:"note"`
	Sign            string    `json:"sign"`
}

type testCallbackPayload struct {
	BankAccount string    `json:"bankAccount"`
	Content     string    `json:"content"`
	Amount      flexInt64 `json:"amount"`
	TransType   string    `json:"transType"`
	BankCode    string    `json:"bankCode"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *vietqrService) buildHTTPMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHTTPHealth)
	mux.HandleFunc(vietqrRouteTokenGenerate, s.handleHTTPTokenGenerate)
	mux.HandleFunc(vietqrRouteQRGenerate, s.handleHTTPQRGenerate)
	mux.HandleFunc(vietqrRouteTestCallback, s.handleHTTPTestCallback)
	mux.HandleFunc(vietqrRouteQRViewPrefix, s.handleHTTPQRPreview)
	return mux
}

func (s *vietqrService) handleHTTPHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "vietqr-local-emulator",
	})
}

func (s *vietqrService) handleHTTPTokenGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"status": "FAILED", "message": "METHOD_NOT_ALLOWED"})
		return
	}
	user, pass, ok := r.BasicAuth()
	if !ok || strings.TrimSpace(user) == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"status": "FAILED", "message": "INVALID_AUTHORIZATION_HEADER"})
		return
	}
	project, err := s.repo.GetVietQRProjectByUsername(r.Context(), strings.TrimSpace(user))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "FAILED", "message": "INTERNAL_ERROR"})
		return
	}
	if project == nil || !project.Enabled ||
		subtle.ConstantTimeCompare([]byte(project.VietQRPassword), []byte(pass)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"status": "FAILED", "message": "INVALID_CREDENTIALS"})
		return
	}

	token, err := signVietQRJWT(*project, time.Now().UTC())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "FAILED", "message": "TOKEN_SIGN_ERROR"})
		return
	}
	ttl := project.TokenTTLSeconds
	if ttl <= 0 {
		ttl = domain.DefaultVietQRTokenTTL
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   ttl,
	})
}

func extractBearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func (s *vietqrService) handleHTTPQRGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"status": "FAILED", "message": "METHOD_NOT_ALLOWED"})
		return
	}
	token := extractBearerToken(r)
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"status": "FAILED", "message": "MISSING_BEARER_TOKEN"})
		return
	}
	project, err := s.verifyVietQRJWT(r.Context(), token, time.Now().UTC())
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"status": "FAILED", "message": err.Error()})
		return
	}

	var req qrGeneratePayload
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "FAILED", "message": "INVALID_JSON_BODY"})
		return
	}

	if errMsg := validateVietQRGeneratePayload(&req); errMsg != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "FAILED", "message": errMsg})
		return
	}

	tx, err := s.createTransactionRecord(r.Context(), *project, req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "FAILED", "message": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"bankCode":         tx.BankCode,
		"bankName":         tx.BankName,
		"bankAccount":      tx.BankAccount,
		"userBankName":     tx.UserBankName,
		"amount":           strconv.FormatInt(tx.Amount, 10),
		"content":          tx.Content,
		"qrCode":           tx.QRCode,
		"imgId":            tx.ID,
		"existing":         1,
		"transactionId":    tx.ID,
		"transactionRefId": tx.TransactionRefID,
		"qrLink":           tx.QRLink,
		"terminalCode":     emptyToNil(tx.TerminalCode),
		"subTerminalCode":  tx.SubTerminalCode,
		"serviceCode":      tx.ServiceCode,
		"orderId":          tx.OrderID,
		"additionalData":   []any{},
		"vaAccount":        tx.VAAccount,
	})
}

func validateVietQRGeneratePayload(req *qrGeneratePayload) string {
	req.BankCode = strings.ToUpper(strings.TrimSpace(req.BankCode))
	req.BankAccount = strings.TrimSpace(req.BankAccount)
	req.UserBankName = strings.TrimSpace(req.UserBankName)
	req.Content = strings.TrimSpace(req.Content)
	req.OrderID = strings.TrimSpace(req.OrderID)
	req.TransType = strings.ToUpper(strings.TrimSpace(req.TransType))
	req.TerminalCode = strings.TrimSpace(req.TerminalCode)
	req.ServiceCode = strings.TrimSpace(req.ServiceCode)

	if req.BankCode == "" || req.BankAccount == "" || req.UserBankName == "" || req.Content == "" {
		return "MISSING_REQUIRED_FIELDS"
	}
	if len([]rune(req.Content)) > 23 {
		return "CONTENT_EXCEEDS_23_CHARS"
	}
	switch int64(req.QRType) {
	case 0:
		if int64(req.Amount) <= 0 {
			return "AMOUNT_REQUIRED_FOR_DYNAMIC_QR"
		}
		if req.OrderID == "" {
			return "ORDER_ID_REQUIRED_FOR_DYNAMIC_QR"
		}
		if len([]rune(req.OrderID)) > 13 {
			return "ORDER_ID_EXCEEDS_13_CHARS"
		}
		if req.TransType == "" {
			req.TransType = "C"
		}
	case 1:
		if req.TerminalCode == "" {
			return "TERMINAL_CODE_REQUIRED_FOR_STATIC_QR"
		}
	case 3:
		if int64(req.Amount) <= 0 {
			return "AMOUNT_REQUIRED_FOR_SEMI_DYNAMIC_QR"
		}
		if req.TerminalCode == "" {
			return "TERMINAL_CODE_REQUIRED_FOR_SEMI_DYNAMIC_QR"
		}
		if req.ServiceCode == "" {
			return "SERVICE_CODE_REQUIRED_FOR_SEMI_DYNAMIC_QR"
		}
	default:
		return "INVALID_QR_TYPE"
	}
	if req.TransType != "D" {
		req.TransType = "C"
	}
	return ""
}

func (s *vietqrService) createTransactionRecord(
	ctx context.Context,
	project domain.VietQRProject,
	req qrGeneratePayload,
) (*domain.VietQRTransaction, error) {
	bankName := req.BankCode
	if info, ok := LookupVietQRBank(req.BankCode); ok {
		bankName = info.FullName
	}
	refID := base64.StdEncoding.EncodeToString([]byte(randomHexToken(12)))
	txID := "vqtx_" + generateID()
	vaAccount := "VQR" + strings.ToUpper(randomHexToken(5))
	qrCode := BuildVietQREMVCoPayload(req.BankCode, req.BankAccount, int64(req.Amount), req.Content, int64(req.QRType))
	qrLink := strings.TrimRight(s.currentBaseURL(), "/") + vietqrRouteQRViewPrefix + refID

	tx := domain.VietQRTransaction{
		ID:               txID,
		ProjectID:        project.ID,
		TransactionRefID: refID,
		OrderID:          req.OrderID,
		BankCode:         req.BankCode,
		BankName:         bankName,
		BankAccount:      req.BankAccount,
		UserBankName:     req.UserBankName,
		Amount:           int64(req.Amount),
		Content:          req.Content,
		QRType:           int64(req.QRType),
		TransType:        req.TransType,
		TerminalCode:     req.TerminalCode,
		SubTerminalCode:  req.SubTerminalCode,
		ServiceCode:      req.ServiceCode,
		URLLink:          strings.TrimSpace(req.URLLink),
		Note:             strings.TrimSpace(req.Note),
		Sign:             strings.TrimSpace(req.Sign),
		VAAccount:        vaAccount,
		QRCode:           qrCode,
		QRLink:           qrLink,
		Status:           domain.VietQRTxStatusPending,
		CallbackStatus:   domain.VietQRCallbackNone,
	}

	created, err := s.repo.CreateVietQRTransaction(ctx, tx)
	if err != nil {
		return nil, err
	}
	if created != nil {
		s.emitTx(*created)
	}
	return created, nil
}

func emptyToNil(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func (s *vietqrService) handleHTTPTestCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"status": "FAILED", "message": "METHOD_NOT_ALLOWED"})
		return
	}
	token := extractBearerToken(r)
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"status": "FAILED", "message": "MISSING_BEARER_TOKEN"})
		return
	}
	project, err := s.verifyVietQRJWT(r.Context(), token, time.Now().UTC())
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"status": "FAILED", "message": err.Error()})
		return
	}

	var req testCallbackPayload
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "FAILED", "message": "INVALID_JSON_BODY"})
		return
	}
	req.BankAccount = strings.TrimSpace(req.BankAccount)
	req.Content = strings.TrimSpace(req.Content)
	req.BankCode = strings.ToUpper(strings.TrimSpace(req.BankCode))
	req.TransType = strings.ToUpper(strings.TrimSpace(req.TransType))
	if req.TransType != "D" {
		req.TransType = "C"
	}

	if req.BankAccount == "" || req.Content == "" || req.BankCode == "" || int64(req.Amount) <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "FAILED", "message": "MISSING_REQUIRED_FIELDS"})
		return
	}

	tx, err := s.repo.FindLatestPendingVietQRTransaction(r.Context(), project.ID, req.BankAccount, req.Content)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "FAILED", "message": err.Error()})
		return
	}

	if tx == nil {
		tx, err = s.createTransactionRecord(r.Context(), *project, qrGeneratePayload{
			BankCode:     req.BankCode,
			BankAccount:  req.BankAccount,
			UserBankName: project.DefaultAccountName,
			Content:      req.Content,
			QRType:       0,
			Amount:       req.Amount,
			OrderID:      "CB" + strings.ToUpper(randomHexToken(4)),
			TransType:    req.TransType,
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "FAILED", "message": err.Error()})
			return
		}
	} else if tx.QRType == 0 && tx.Amount != int64(req.Amount) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "FAILED", "message": "AMOUNT_MISMATCH"})
		return
	}

	paidTx, err := s.MarkTransactionPaid(r.Context(), tx.ID, true)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "FAILED", "message": err.Error()})
		return
	}
	if paidTx != nil && paidTx.CallbackStatus == domain.VietQRCallbackFailed {
		msg := paidTx.LastCallbackError
		if msg == "" {
			msg = "PARTNER_CALLBACK_FAILED"
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "FAILED", "message": msg})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "SUCCESS",
		"message": "",
	})
}

func (s *vietqrService) handleHTTPQRPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	refID := strings.TrimPrefix(r.URL.Path, vietqrRouteQRViewPrefix)
	if refID == "" {
		http.NotFound(w, r)
		return
	}
	tx, err := s.repo.GetVietQRTransactionByRefID(r.Context(), refID)
	if err != nil || tx == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = vietqrReceiptTmpl.Execute(w, tx)
}

// --- Outgoing Partner Callback (Step 1: Get Token -> Step 2: Transaction Sync) ---

type partnerTokenResponse struct {
	AccessToken string `json:"access_token"`
}

type partnerSyncPayload struct {
	BankAccount     string `json:"bankaccount"`
	Amount          int64  `json:"amount"`
	TransType       string `json:"transType"`
	Content         string `json:"content"`
	TransactionID   string `json:"transactionid"`
	TransactionTime int64  `json:"transactiontime"`
	ReferenceNumber string `json:"referencenumber"`
	OrderID         string `json:"orderId"`
	TerminalCode    string `json:"terminalCode,omitempty"`
	SubTerminalCode string `json:"subTerminalCode,omitempty"`
	ServiceCode     string `json:"serviceCode,omitempty"`
	URLLink         string `json:"urlLink,omitempty"`
	Sign            string `json:"sign,omitempty"`
}

type partnerSyncResponse struct {
	Error        bool   `json:"error"`
	ErrorReason  string `json:"errorReason"`
	ToastMessage string `json:"toastMessage"`
	Object       *struct {
		RefTransactionID string `json:"reftransactionid"`
	} `json:"object"`
}

func normalizeCallbackPath(p, fallback string) string {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return fallback
	}
	if !strings.HasPrefix(trimmed, "/") {
		return "/" + trimmed
	}
	return trimmed
}

func (s *vietqrService) deliverMerchantCallback(
	ctx context.Context,
	project domain.VietQRProject,
	tx domain.VietQRTransaction,
) (*domain.VietQRTransaction, error) {
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)

	syncPayload := partnerSyncPayload{
		BankAccount:     tx.BankAccount,
		Amount:          tx.Amount,
		TransType:       tx.TransType,
		Content:         tx.Content,
		TransactionID:   tx.ID,
		TransactionTime: now.UnixMilli(),
		ReferenceNumber: tx.ReferenceNumber,
		OrderID:         tx.OrderID,
		TerminalCode:    tx.TerminalCode,
		SubTerminalCode: tx.SubTerminalCode,
		ServiceCode:     tx.ServiceCode,
		URLLink:         tx.URLLink,
		Sign:            tx.Sign,
	}
	reqBytes, _ := json.MarshalIndent(syncPayload, "", "  ")
	reqJSON := string(reqBytes)

	base := strings.TrimRight(strings.TrimSpace(project.CallbackBaseURL), "/")
	if base == "" {
		updated, err := s.repo.UpdateVietQRTransactionCallback(
			ctx,
			tx.ID,
			domain.VietQRCallbackSkipped,
			tx.CallbackAttempts,
			0,
			"callback_base_url is not configured",
			reqJSON,
			"",
			"",
			nowStr,
		)
		if updated != nil {
			s.emitTx(*updated)
		}
		return updated, err
	}

	attempt := tx.CallbackAttempts + 1
	recordFailure := func(httpStatus int64, errMsg, respBody string) (*domain.VietQRTransaction, error) {
		updated, uErr := s.repo.UpdateVietQRTransactionCallback(
			ctx,
			tx.ID,
			domain.VietQRCallbackFailed,
			attempt,
			httpStatus,
			errMsg,
			reqJSON,
			respBody,
			"",
			time.Now().UTC().Format(time.RFC3339),
		)
		if updated != nil {
			s.emitTx(*updated)
		}
		if uErr != nil {
			return updated, uErr
		}
		return updated, errors.New(errMsg)
	}

	// Step 1: Request partner access token
	tokenURL := base + normalizeCallbackPath(project.CallbackTokenPath, domain.DefaultVietQRTokenPath)
	tokenReq, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, nil)
	if err != nil {
		return recordFailure(0, fmt.Sprintf("build partner token request: %v", err), "")
	}
	tokenReq.Header.Set("Content-Type", "application/json")
	if project.CallbackUsername != "" || project.CallbackPassword != "" {
		tokenReq.SetBasicAuth(project.CallbackUsername, project.CallbackPassword)
	}

	tokenResp, err := s.httpClient.Do(tokenReq)
	if err != nil {
		return recordFailure(0, fmt.Sprintf("partner token request failed: %v", err), "")
	}
	tokenRaw, _ := io.ReadAll(io.LimitReader(tokenResp.Body, vietqrMaxResponseBytes))
	_ = tokenResp.Body.Close()

	if tokenResp.StatusCode < 200 || tokenResp.StatusCode >= 300 {
		return recordFailure(
			int64(tokenResp.StatusCode),
			fmt.Sprintf("partner token endpoint returned HTTP %d", tokenResp.StatusCode),
			string(tokenRaw),
		)
	}

	var parsedToken partnerTokenResponse
	if err := json.Unmarshal(tokenRaw, &parsedToken); err != nil || strings.TrimSpace(parsedToken.AccessToken) == "" {
		return recordFailure(
			int64(tokenResp.StatusCode),
			"partner token response missing access_token",
			string(tokenRaw),
		)
	}

	// Step 2: Deliver transaction-sync callback with Bearer token
	syncURL := base + normalizeCallbackPath(project.CallbackSyncPath, domain.DefaultVietQRSyncPath)
	syncReq, err := http.NewRequestWithContext(ctx, http.MethodPost, syncURL, bytes.NewReader(reqBytes))
	if err != nil {
		return recordFailure(0, fmt.Sprintf("build transaction-sync request: %v", err), "")
	}
	syncReq.Header.Set("Content-Type", "application/json")
	syncReq.Header.Set("Authorization", "Bearer "+strings.TrimSpace(parsedToken.AccessToken))

	syncResp, err := s.httpClient.Do(syncReq)
	if err != nil {
		return recordFailure(0, fmt.Sprintf("transaction-sync request failed: %v", err), "")
	}
	syncRaw, _ := io.ReadAll(io.LimitReader(syncResp.Body, vietqrMaxResponseBytes))
	_ = syncResp.Body.Close()

	respText := string(syncRaw)
	var parsedSync partnerSyncResponse
	_ = json.Unmarshal(syncRaw, &parsedSync)

	if syncResp.StatusCode < 200 || syncResp.StatusCode >= 300 || parsedSync.Error {
		reason := parsedSync.ToastMessage
		if reason == "" {
			reason = parsedSync.ErrorReason
		}
		if reason == "" {
			reason = fmt.Sprintf("transaction-sync returned HTTP %d", syncResp.StatusCode)
		}
		return recordFailure(int64(syncResp.StatusCode), reason, respText)
	}

	partnerRefID := ""
	if parsedSync.Object != nil {
		partnerRefID = strings.TrimSpace(parsedSync.Object.RefTransactionID)
	}

	updated, err := s.repo.UpdateVietQRTransactionCallback(
		ctx,
		tx.ID,
		domain.VietQRCallbackSuccess,
		attempt,
		int64(syncResp.StatusCode),
		"",
		reqJSON,
		respText,
		partnerRefID,
		time.Now().UTC().Format(time.RFC3339),
	)
	if updated != nil {
		s.emitTx(*updated)
	}
	return updated, err
}
