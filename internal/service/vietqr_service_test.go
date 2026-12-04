package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"devtool/internal/domain"
)

type inMemoryVietQRRepo struct {
	mu       sync.Mutex
	projects map[string]domain.VietQRProject
	txs      map[string]domain.VietQRTransaction
}

func newInMemoryVietQRRepo() *inMemoryVietQRRepo {
	return &inMemoryVietQRRepo{
		projects: make(map[string]domain.VietQRProject),
		txs:      make(map[string]domain.VietQRTransaction),
	}
}

func (r *inMemoryVietQRRepo) ListVietQRProjects(_ context.Context) ([]domain.VietQRProject, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.VietQRProject, 0, len(r.projects))
	for _, p := range r.projects {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *inMemoryVietQRRepo) GetVietQRProjectByID(_ context.Context, id string) (*domain.VietQRProject, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.projects[id]
	if !ok {
		return nil, nil
	}
	cp := p
	return &cp, nil
}

func (r *inMemoryVietQRRepo) GetVietQRProjectByUsername(_ context.Context, username string) (*domain.VietQRProject, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.projects {
		if p.VietQRUsername == username {
			cp := p
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *inMemoryVietQRRepo) CreateVietQRProject(_ context.Context, p domain.VietQRProject) (*domain.VietQRProject, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	p.CreatedAt = now
	p.UpdatedAt = now
	r.projects[p.ID] = p
	cp := p
	return &cp, nil
}

func (r *inMemoryVietQRRepo) UpdateVietQRProject(_ context.Context, p domain.VietQRProject) (*domain.VietQRProject, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.projects[p.ID]
	if !ok {
		return nil, nil
	}
	p.CreatedAt = cur.CreatedAt
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	r.projects[p.ID] = p
	cp := p
	return &cp, nil
}

func (r *inMemoryVietQRRepo) UpdateVietQRProjectCredentials(_ context.Context, id, username, password, jwtSecret string) (*domain.VietQRProject, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.projects[id]
	if !ok {
		return nil, nil
	}
	cur.VietQRUsername = username
	cur.VietQRPassword = password
	cur.JWTSecret = jwtSecret
	cur.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	r.projects[id] = cur
	cp := cur
	return &cp, nil
}

func (r *inMemoryVietQRRepo) DeleteVietQRProject(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.projects, id)
	for txID, tx := range r.txs {
		if tx.ProjectID == id {
			delete(r.txs, txID)
		}
	}
	return nil
}

func (r *inMemoryVietQRRepo) CreateVietQRTransaction(_ context.Context, tx domain.VietQRTransaction) (*domain.VietQRTransaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	tx.CreatedAt = now
	tx.UpdatedAt = now
	r.txs[tx.ID] = tx
	cp := tx
	return &cp, nil
}

func (r *inMemoryVietQRRepo) GetVietQRTransactionByID(_ context.Context, id string) (*domain.VietQRTransaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, ok := r.txs[id]
	if !ok {
		return nil, nil
	}
	cp := tx
	return &cp, nil
}

func (r *inMemoryVietQRRepo) GetVietQRTransactionByRefID(_ context.Context, refID string) (*domain.VietQRTransaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, tx := range r.txs {
		if tx.TransactionRefID == refID {
			cp := tx
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *inMemoryVietQRRepo) FindLatestPendingVietQRTransaction(_ context.Context, projectID, bankAccount, content string) (*domain.VietQRTransaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var match *domain.VietQRTransaction
	for _, tx := range r.txs {
		if tx.ProjectID == projectID && tx.BankAccount == bankAccount && strings.EqualFold(tx.Content, content) && tx.Status == domain.VietQRTxStatusPending {
			cp := tx
			if match == nil || cp.ID > match.ID {
				match = &cp
			}
		}
	}
	return match, nil
}

func (r *inMemoryVietQRRepo) UpdateVietQRTransactionPayment(_ context.Context, id, status, paidAtRFC3339, referenceNumber string) (*domain.VietQRTransaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, ok := r.txs[id]
	if !ok {
		return nil, nil
	}
	tx.Status = status
	tx.PaidAt = paidAtRFC3339
	tx.ReferenceNumber = referenceNumber
	tx.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	r.txs[id] = tx
	cp := tx
	return &cp, nil
}

func (r *inMemoryVietQRRepo) UpdateVietQRTransactionCallback(
	_ context.Context,
	id, callbackStatus string,
	attempts int64,
	httpStatus int64,
	callbackError, requestJSON, responseJSON, partnerRefID, lastCallbackRFC3339 string,
) (*domain.VietQRTransaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, ok := r.txs[id]
	if !ok {
		return nil, nil
	}
	tx.CallbackStatus = callbackStatus
	tx.CallbackAttempts = attempts
	tx.LastCallbackHTTPStatus = httpStatus
	tx.LastCallbackError = callbackError
	tx.LastCallbackRequest = requestJSON
	tx.LastCallbackResponse = responseJSON
	tx.PartnerRefTransactionID = partnerRefID
	tx.LastCallbackAt = lastCallbackRFC3339
	tx.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	r.txs[id] = tx
	cp := tx
	return &cp, nil
}

func (r *inMemoryVietQRRepo) UpdateVietQRTransactionStatus(_ context.Context, id, status string) (*domain.VietQRTransaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, ok := r.txs[id]
	if !ok {
		return nil, nil
	}
	tx.Status = status
	tx.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	r.txs[id] = tx
	cp := tx
	return &cp, nil
}

func (r *inMemoryVietQRRepo) DeleteVietQRTransaction(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.txs, id)
	return nil
}

func (r *inMemoryVietQRRepo) filterTxsLocked(f domain.VietQRTransactionFilter) []domain.VietQRTransaction {
	q := strings.ToLower(strings.TrimSpace(f.Search))
	var out []domain.VietQRTransaction
	for _, tx := range r.txs {
		if f.ProjectID != "" && tx.ProjectID != f.ProjectID {
			continue
		}
		if f.Status != "" && tx.Status != f.Status {
			continue
		}
		if f.CallbackStatus != "" && tx.CallbackStatus != f.CallbackStatus {
			continue
		}
		if q != "" {
			hay := strings.ToLower(strings.Join([]string{tx.ID, tx.OrderID, tx.Content, tx.BankAccount, tx.ReferenceNumber, tx.UserBankName}, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, tx)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out
}

func (r *inMemoryVietQRRepo) ListVietQRTransactions(_ context.Context, filter domain.VietQRTransactionFilter) ([]domain.VietQRTransaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	filtered := r.filterTxsLocked(filter)
	start := (filter.Page - 1) * filter.PageSize
	if start >= len(filtered) {
		return []domain.VietQRTransaction{}, nil
	}
	end := start + filter.PageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], nil
}

func (r *inMemoryVietQRRepo) CountVietQRTransactions(_ context.Context, filter domain.VietQRTransactionFilter) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return int64(len(r.filterTxsLocked(filter))), nil
}

func (r *inMemoryVietQRRepo) GetVietQRTransactionStats(_ context.Context, projectID string) (domain.VietQRTransactionStats, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var stats domain.VietQRTransactionStats
	for _, tx := range r.txs {
		if projectID != "" && tx.ProjectID != projectID {
			continue
		}
		stats.TotalCount++
		if tx.Status == domain.VietQRTxStatusPending {
			stats.PendingCount++
		}
		if tx.Status == domain.VietQRTxStatusPaid {
			stats.PaidCount++
			stats.TotalPaidAmount += tx.Amount
		}
		if tx.CallbackStatus == domain.VietQRCallbackFailed {
			stats.FailedCallbackCount++
		}
	}
	return stats, nil
}

type inMemorySettingsRepo struct {
	mu   sync.Mutex
	data map[string]string
}

func (s *inMemorySettingsRepo) GetAllSettings(_ context.Context) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]string, len(s.data))
	for k, v := range s.data {
		out[k] = v
	}
	return out, nil
}

func (s *inMemorySettingsRepo) GetSetting(_ context.Context, key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data[key], nil
}

func (s *inMemorySettingsRepo) SetSetting(_ context.Context, key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.data = make(map[string]string)
	}
	s.data[key] = value
	return nil
}

func freeLoopbackPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find free port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func TestVietQRService_EndToEndProtocol_And_CallbackRetry(t *testing.T) {
	ctx := context.Background()
	repo := newInMemoryVietQRRepo()
	settings := &inMemorySettingsRepo{}

	// Partner Merchant Callback Server simulating user's local app
	var partnerShouldFail atomic.Bool
	var callbackMu sync.Mutex
	var receivedSyncs []map[string]any

	partnerMux := http.NewServeMux()
	partnerMux.HandleFunc("/api/token_generate", func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "merchant_cb" || p != "cb_secret" {
			http.Error(w, `{"status":"FAILED","message":"bad partner auth"}`, http.StatusUnauthorized)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"access_token": "partner_bearer_123",
			"token_type":   "Bearer",
			"expires_in":   300,
		})
	})
	partnerMux.HandleFunc("/bank/api/transaction-sync", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer partner_bearer_123" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if partnerShouldFail.Load() {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error":        true,
				"errorReason":  "DB_DOWN",
				"toastMessage": "Simulated temporary outage",
				"object":       nil,
			})
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		callbackMu.Lock()
		receivedSyncs = append(receivedSyncs, body)
		callbackMu.Unlock()

		writeJSON(w, http.StatusOK, map[string]any{
			"error":        false,
			"errorReason":  "",
			"toastMessage": "Transaction synced",
			"object": map[string]string{
				"reftransactionid": "PARTNER-TX-999",
			},
		})
	})
	partnerSrv := httptest.NewServer(partnerMux)
	defer partnerSrv.Close()

	svc := NewVietQRServiceWithHTTPClient(repo, settings, nil, partnerSrv.Client())
	defer func() { _ = svc.Shutdown(context.Background()) }()

	port := freeLoopbackPort(t)
	st, err := svc.UpdateServerConfig(ctx, domain.VietQRServerConfig{
		BindHost:  "127.0.0.1",
		Port:      port,
		AutoStart: false,
	})
	if err != nil {
		t.Fatalf("UpdateServerConfig failed: %v", err)
	}
	st, err = svc.StartServer(ctx)
	if err != nil || !st.Running {
		t.Fatalf("StartServer failed: %+v err=%v", st, err)
	}
	baseURL := fmt.Sprintf("http://127.0.0.1:%d", port)

	// 1. Create Project & rotate credentials
	proj, err := svc.CreateProject(ctx, domain.VietQRProjectInput{
		Name:              "Local Store",
		CallbackBaseURL:   partnerSrv.URL,
		CallbackTokenPath: "/api/token_generate",
		CallbackSyncPath:  "/bank/api/transaction-sync",
		CallbackUsername:  "merchant_cb",
		CallbackPassword:  "cb_secret",
		DefaultBankCode:   "MB",
		Enabled:           true,
	})
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	oldUser, oldPass := proj.VietQRUsername, proj.VietQRPassword

	proj, err = svc.RotateProjectCredentials(ctx, proj.ID)
	if err != nil {
		t.Fatalf("RotateProjectCredentials failed: %v", err)
	}
	if proj.VietQRUsername == oldUser || proj.VietQRPassword == oldPass {
		t.Fatalf("expected credentials to rotate")
	}

	// Old credentials must be rejected
	tokenReqOld, _ := http.NewRequest(http.MethodPost, baseURL+"/vqr/api/token_generate", nil)
	tokenReqOld.SetBasicAuth(oldUser, oldPass)
	oldResp, err := http.DefaultClient.Do(tokenReqOld)
	if err != nil {
		t.Fatalf("token old request error: %v", err)
	}
	_ = oldResp.Body.Close()
	if oldResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for rotated credentials, got %d", oldResp.StatusCode)
	}

	// 2. Call POST /vqr/api/token_generate with current credentials
	tokenReq, _ := http.NewRequest(http.MethodPost, baseURL+"/vqr/api/token_generate", nil)
	tokenReq.SetBasicAuth(proj.VietQRUsername, proj.VietQRPassword)
	tokenResp, err := http.DefaultClient.Do(tokenReq)
	if err != nil {
		t.Fatalf("token request error: %v", err)
	}
	defer tokenResp.Body.Close()
	if tokenResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 token response, got %d", tokenResp.StatusCode)
	}
	var tokenBody struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(tokenResp.Body).Decode(&tokenBody); err != nil {
		t.Fatalf("decode token body: %v", err)
	}
	if tokenBody.AccessToken == "" || tokenBody.TokenType != "Bearer" || tokenBody.ExpiresIn != 300 {
		t.Fatalf("unexpected token response: %+v", tokenBody)
	}

	// 3. Call POST /vqr/api/qr/generate-customer (with string amount matching some PHP/JS clients)
	qrPayload := []byte(`{
		"bankCode": "MB",
		"bankAccount": "0852240768",
		"userBankName": "HA TRUNG HIEU",
		"content": "DH00123",
		"qrType": 0,
		"amount": "125000",
		"orderId": "ORD00123",
		"transType": "C"
	}`)
	qrReq, _ := http.NewRequest(http.MethodPost, baseURL+"/vqr/api/qr/generate-customer", bytes.NewReader(qrPayload))
	qrReq.Header.Set("Content-Type", "application/json")
	qrReq.Header.Set("Authorization", "Bearer "+tokenBody.AccessToken)
	qrResp, err := http.DefaultClient.Do(qrReq)
	if err != nil {
		t.Fatalf("qr generate request error: %v", err)
	}
	defer qrResp.Body.Close()
	if qrResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 qr generate response, got %d", qrResp.StatusCode)
	}
	var qrOut struct {
		QRCode           string `json:"qrCode"`
		Amount           string `json:"amount"`
		TransactionID    string `json:"transactionId"`
		TransactionRefID string `json:"transactionRefId"`
		Existing         int    `json:"existing"`
	}
	if err := json.NewDecoder(qrResp.Body).Decode(&qrOut); err != nil {
		t.Fatalf("decode qr output: %v", err)
	}
	if qrOut.TransactionID == "" || qrOut.Amount != "125000" || qrOut.Existing != 1 || !strings.HasPrefix(qrOut.QRCode, "000201") {
		t.Fatalf("unexpected QR response: %+v", qrOut)
	}
	// Verify EMVCo CRC16 checksum (last 4 hex chars match computed CRC of prefix[:-4])
	prefix := qrOut.QRCode[:len(qrOut.QRCode)-4]
	gotCRC := qrOut.QRCode[len(qrOut.QRCode)-4:]
	if wantCRC := crc16CCITTFalse(prefix); gotCRC != wantCRC {
		t.Fatalf("EMVCo CRC mismatch: got %s want %s", gotCRC, wantCRC)
	}

	// 4. Call POST /vqr/bank/api/test/transaction-callback -> Partner receives /bank/api/transaction-sync
	cbReqBytes := []byte(`{
		"bankAccount": "0852240768",
		"content": "DH00123",
		"amount": 125000,
		"bankCode": "MB",
		"transType": "C"
	}`)
	cbReq, _ := http.NewRequest(http.MethodPost, baseURL+"/vqr/bank/api/test/transaction-callback", bytes.NewReader(cbReqBytes))
	cbReq.Header.Set("Content-Type", "application/json")
	cbReq.Header.Set("Authorization", "Bearer "+tokenBody.AccessToken)
	cbResp, err := http.DefaultClient.Do(cbReq)
	if err != nil {
		t.Fatalf("test callback request error: %v", err)
	}
	defer cbResp.Body.Close()
	if cbResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 test callback response, got %d", cbResp.StatusCode)
	}

	callbackMu.Lock()
	if len(receivedSyncs) != 1 {
		callbackMu.Unlock()
		t.Fatalf("expected partner to receive 1 transaction-sync call, got %d", len(receivedSyncs))
	}
	syncBody := receivedSyncs[0]
	callbackMu.Unlock()
	if syncBody["orderId"] != "ORD00123" || syncBody["content"] != "DH00123" || syncBody["transactionid"] != qrOut.TransactionID {
		t.Fatalf("unexpected partner transaction-sync payload: %+v", syncBody)
	}

	// 5. UI Manual Create -> MarkTransactionPaid during Partner outage -> Retry Callback succeeds
	manualTx, err := svc.CreateManualTransaction(ctx, domain.VietQRCreateTxInput{
		ProjectID:    proj.ID,
		BankCode:     "VCB",
		BankAccount:  "9988776655",
		UserBankName: "LOCAL USER",
		Amount:       50000,
		Content:      "PAY50K",
		OrderID:      "ORD50K",
	})
	if err != nil {
		t.Fatalf("CreateManualTransaction failed: %v", err)
	}

	partnerShouldFail.Store(true)
	paidFailedCB, err := svc.MarkTransactionPaid(ctx, manualTx.ID, true)
	if err != nil {
		t.Fatalf("MarkTransactionPaid should still mark PAID even if partner fails: %v", err)
	}
	if paidFailedCB.Status != domain.VietQRTxStatusPaid || paidFailedCB.CallbackStatus != domain.VietQRCallbackFailed {
		t.Fatalf("expected PAID + callback FAILED, got %+v", paidFailedCB)
	}

	partnerShouldFail.Store(false)
	retried, err := svc.RetryTransactionCallback(ctx, manualTx.ID)
	if err != nil {
		t.Fatalf("RetryTransactionCallback failed: %v", err)
	}
	if retried.CallbackStatus != domain.VietQRCallbackSuccess || retried.CallbackAttempts != 2 || retried.PartnerRefTransactionID != "PARTNER-TX-999" {
		t.Fatalf("unexpected retried tx state: %+v", retried)
	}

	// 6. Pagination & search via service
	pageRes, err := svc.ListTransactions(ctx, domain.VietQRTransactionFilter{
		ProjectID: proj.ID,
		Search:    "ORD50K",
		Page:      1,
		PageSize:  10,
	})
	if err != nil || pageRes.Total != 1 || len(pageRes.Items) != 1 || pageRes.Stats.PaidCount != 2 {
		t.Fatalf("unexpected ListTransactions result: %+v err=%v", pageRes, err)
	}
}
