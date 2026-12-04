package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"devtool/internal/db"
	"devtool/internal/domain"
)

func formatNullTimeRFC3339(nt sql.NullTime) string {
	if !nt.Valid || nt.Time.IsZero() {
		return ""
	}
	return nt.Time.UTC().Format(time.RFC3339)
}

func parseNullTimeRFC3339(raw string) sql.NullTime {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return sql.NullTime{}
	}
	t, err := time.Parse(time.RFC3339, trimmed)
	if err != nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

func toDomainVietQRProject(row db.PaymentVietqrProject) domain.VietQRProject {
	return domain.VietQRProject{
		ID:                 row.ID,
		Name:               row.Name,
		Description:        row.Description,
		VietQRUsername:     row.VietqrUsername,
		VietQRPassword:     row.VietqrPassword,
		JWTSecret:          row.JwtSecret,
		TokenTTLSeconds:    row.TokenTtlSeconds,
		CallbackBaseURL:    row.CallbackBaseUrl,
		CallbackTokenPath:  row.CallbackTokenPath,
		CallbackSyncPath:   row.CallbackSyncPath,
		CallbackUsername:   row.CallbackUsername,
		CallbackPassword:   row.CallbackPassword,
		DefaultBankCode:    row.DefaultBankCode,
		DefaultBankAccount: row.DefaultBankAccount,
		DefaultAccountName: row.DefaultAccountName,
		Enabled:            row.Enabled != 0,
		CreatedAt:          row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:          row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toDomainVietQRTransaction(row db.PaymentVietqrTransaction) domain.VietQRTransaction {
	return domain.VietQRTransaction{
		ID:                      row.ID,
		ProjectID:               row.ProjectID,
		TransactionRefID:        row.TransactionRefID,
		ReferenceNumber:         row.ReferenceNumber,
		OrderID:                 row.OrderID,
		BankCode:                row.BankCode,
		BankName:                row.BankName,
		BankAccount:             row.BankAccount,
		UserBankName:            row.UserBankName,
		Amount:                  row.Amount,
		Content:                 row.Content,
		QRType:                  row.QrType,
		TransType:               row.TransType,
		TerminalCode:            row.TerminalCode,
		SubTerminalCode:         row.SubTerminalCode,
		ServiceCode:             row.ServiceCode,
		URLLink:                 row.UrlLink,
		Note:                    row.Note,
		Sign:                    row.Sign,
		VAAccount:               row.VaAccount,
		QRCode:                  row.QrCode,
		QRLink:                  row.QrLink,
		Status:                  row.Status,
		PaidAt:                  formatNullTimeRFC3339(row.PaidAt),
		CallbackStatus:          row.CallbackStatus,
		CallbackAttempts:        row.CallbackAttempts,
		LastCallbackHTTPStatus:  row.LastCallbackHttpStatus,
		LastCallbackError:       row.LastCallbackError,
		LastCallbackRequest:     row.LastCallbackRequest,
		LastCallbackResponse:    row.LastCallbackResponse,
		PartnerRefTransactionID: row.PartnerRefTransactionID,
		LastCallbackAt:          formatNullTimeRFC3339(row.LastCallbackAt),
		CreatedAt:               row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:               row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func boolToInt64(v bool) int64 {
	if v {
		return 1
	}
	return 0
}

func (r *SQLiteRepository) ListVietQRProjects(ctx context.Context) ([]domain.VietQRProject, error) {
	rows, err := r.q.ListVietQRProjects(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]domain.VietQRProject, len(rows))
	for i, row := range rows {
		items[i] = toDomainVietQRProject(row)
	}
	return items, nil
}

func (r *SQLiteRepository) GetVietQRProjectByID(ctx context.Context, id string) (*domain.VietQRProject, error) {
	row, err := r.q.GetVietQRProjectByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRProject(row)
	return &out, nil
}

func (r *SQLiteRepository) GetVietQRProjectByUsername(ctx context.Context, username string) (*domain.VietQRProject, error) {
	row, err := r.q.GetVietQRProjectByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRProject(row)
	return &out, nil
}

func (r *SQLiteRepository) CreateVietQRProject(ctx context.Context, p domain.VietQRProject) (*domain.VietQRProject, error) {
	row, err := r.q.CreateVietQRProject(ctx, db.CreateVietQRProjectParams{
		ID:                 p.ID,
		Name:               p.Name,
		Description:        p.Description,
		VietqrUsername:     p.VietQRUsername,
		VietqrPassword:     p.VietQRPassword,
		JwtSecret:          p.JWTSecret,
		TokenTtlSeconds:    p.TokenTTLSeconds,
		CallbackBaseUrl:    p.CallbackBaseURL,
		CallbackTokenPath:  p.CallbackTokenPath,
		CallbackSyncPath:   p.CallbackSyncPath,
		CallbackUsername:   p.CallbackUsername,
		CallbackPassword:   p.CallbackPassword,
		DefaultBankCode:    p.DefaultBankCode,
		DefaultBankAccount: p.DefaultBankAccount,
		DefaultAccountName: p.DefaultAccountName,
		Enabled:            boolToInt64(p.Enabled),
	})
	if err != nil {
		return nil, err
	}
	out := toDomainVietQRProject(row)
	return &out, nil
}

func (r *SQLiteRepository) UpdateVietQRProject(ctx context.Context, p domain.VietQRProject) (*domain.VietQRProject, error) {
	row, err := r.q.UpdateVietQRProject(ctx, db.UpdateVietQRProjectParams{
		Name:               p.Name,
		Description:        p.Description,
		TokenTtlSeconds:    p.TokenTTLSeconds,
		CallbackBaseUrl:    p.CallbackBaseURL,
		CallbackTokenPath:  p.CallbackTokenPath,
		CallbackSyncPath:   p.CallbackSyncPath,
		CallbackUsername:   p.CallbackUsername,
		CallbackPassword:   p.CallbackPassword,
		DefaultBankCode:    p.DefaultBankCode,
		DefaultBankAccount: p.DefaultBankAccount,
		DefaultAccountName: p.DefaultAccountName,
		Enabled:            boolToInt64(p.Enabled),
		ID:                 p.ID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRProject(row)
	return &out, nil
}

func (r *SQLiteRepository) UpdateVietQRProjectCredentials(ctx context.Context, id, username, password, jwtSecret string) (*domain.VietQRProject, error) {
	row, err := r.q.UpdateVietQRProjectCredentials(ctx, db.UpdateVietQRProjectCredentialsParams{
		VietqrUsername: username,
		VietqrPassword: password,
		JwtSecret:      jwtSecret,
		ID:             id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRProject(row)
	return &out, nil
}

func (r *SQLiteRepository) DeleteVietQRProject(ctx context.Context, id string) error {
	return r.q.DeleteVietQRProject(ctx, id)
}

func (r *SQLiteRepository) CreateVietQRTransaction(ctx context.Context, tx domain.VietQRTransaction) (*domain.VietQRTransaction, error) {
	row, err := r.q.CreateVietQRTransaction(ctx, db.CreateVietQRTransactionParams{
		ID:                      tx.ID,
		ProjectID:               tx.ProjectID,
		TransactionRefID:        tx.TransactionRefID,
		ReferenceNumber:         tx.ReferenceNumber,
		OrderID:                 tx.OrderID,
		BankCode:                tx.BankCode,
		BankName:                tx.BankName,
		BankAccount:             tx.BankAccount,
		UserBankName:            tx.UserBankName,
		Amount:                  tx.Amount,
		Content:                 tx.Content,
		QrType:                  tx.QRType,
		TransType:               tx.TransType,
		TerminalCode:            tx.TerminalCode,
		SubTerminalCode:         tx.SubTerminalCode,
		ServiceCode:             tx.ServiceCode,
		UrlLink:                 tx.URLLink,
		Note:                    tx.Note,
		Sign:                    tx.Sign,
		VaAccount:               tx.VAAccount,
		QrCode:                  tx.QRCode,
		QrLink:                  tx.QRLink,
		Status:                  tx.Status,
		PaidAt:                  parseNullTimeRFC3339(tx.PaidAt),
		CallbackStatus:          tx.CallbackStatus,
		CallbackAttempts:        tx.CallbackAttempts,
		LastCallbackHttpStatus:  tx.LastCallbackHTTPStatus,
		LastCallbackError:       tx.LastCallbackError,
		LastCallbackRequest:     tx.LastCallbackRequest,
		LastCallbackResponse:    tx.LastCallbackResponse,
		PartnerRefTransactionID: tx.PartnerRefTransactionID,
		LastCallbackAt:          parseNullTimeRFC3339(tx.LastCallbackAt),
	})
	if err != nil {
		return nil, err
	}
	out := toDomainVietQRTransaction(row)
	return &out, nil
}

func (r *SQLiteRepository) GetVietQRTransactionByID(ctx context.Context, id string) (*domain.VietQRTransaction, error) {
	row, err := r.q.GetVietQRTransactionByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRTransaction(row)
	return &out, nil
}

func (r *SQLiteRepository) GetVietQRTransactionByRefID(ctx context.Context, refID string) (*domain.VietQRTransaction, error) {
	row, err := r.q.GetVietQRTransactionByRefID(ctx, refID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRTransaction(row)
	return &out, nil
}

func (r *SQLiteRepository) FindLatestPendingVietQRTransaction(ctx context.Context, projectID, bankAccount, content string) (*domain.VietQRTransaction, error) {
	row, err := r.q.FindLatestPendingVietQRTransaction(ctx, db.FindLatestPendingVietQRTransactionParams{
		ProjectID:   projectID,
		BankAccount: bankAccount,
		LOWER:       content,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRTransaction(row)
	return &out, nil
}

func (r *SQLiteRepository) UpdateVietQRTransactionPayment(ctx context.Context, id, status, paidAtRFC3339, referenceNumber string) (*domain.VietQRTransaction, error) {
	row, err := r.q.UpdateVietQRTransactionPayment(ctx, db.UpdateVietQRTransactionPaymentParams{
		Status:          status,
		PaidAt:          parseNullTimeRFC3339(paidAtRFC3339),
		ReferenceNumber: referenceNumber,
		ID:              id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRTransaction(row)
	return &out, nil
}

func (r *SQLiteRepository) UpdateVietQRTransactionCallback(
	ctx context.Context,
	id, callbackStatus string,
	attempts int64,
	httpStatus int64,
	callbackError, requestJSON, responseJSON, partnerRefID, lastCallbackRFC3339 string,
) (*domain.VietQRTransaction, error) {
	row, err := r.q.UpdateVietQRTransactionCallback(ctx, db.UpdateVietQRTransactionCallbackParams{
		CallbackStatus:          callbackStatus,
		CallbackAttempts:        attempts,
		LastCallbackHttpStatus:  httpStatus,
		LastCallbackError:       callbackError,
		LastCallbackRequest:     requestJSON,
		LastCallbackResponse:    responseJSON,
		PartnerRefTransactionID: partnerRefID,
		LastCallbackAt:          parseNullTimeRFC3339(lastCallbackRFC3339),
		ID:                      id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRTransaction(row)
	return &out, nil
}

func (r *SQLiteRepository) UpdateVietQRTransactionStatus(ctx context.Context, id, status string) (*domain.VietQRTransaction, error) {
	row, err := r.q.UpdateVietQRTransactionStatus(ctx, db.UpdateVietQRTransactionStatusParams{
		Status: status,
		ID:     id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out := toDomainVietQRTransaction(row)
	return &out, nil
}

func (r *SQLiteRepository) DeleteVietQRTransaction(ctx context.Context, id string) error {
	return r.q.DeleteVietQRTransaction(ctx, id)
}

func (r *SQLiteRepository) ListVietQRTransactions(ctx context.Context, filter domain.VietQRTransactionFilter) ([]domain.VietQRTransaction, error) {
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
	offset := int64((page - 1) * pageSize)

	rows, err := r.q.ListVietQRTransactions(ctx, db.ListVietQRTransactionsParams{
		ProjectID:      strings.TrimSpace(filter.ProjectID),
		Status:         strings.TrimSpace(filter.Status),
		CallbackStatus: strings.TrimSpace(filter.CallbackStatus),
		Search:         strings.TrimSpace(filter.Search),
		LimitVal:       int64(pageSize),
		OffsetVal:      offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]domain.VietQRTransaction, len(rows))
	for i, row := range rows {
		items[i] = toDomainVietQRTransaction(row)
	}
	return items, nil
}

func (r *SQLiteRepository) CountVietQRTransactions(ctx context.Context, filter domain.VietQRTransactionFilter) (int64, error) {
	return r.q.CountVietQRTransactions(ctx, db.CountVietQRTransactionsParams{
		ProjectID:      strings.TrimSpace(filter.ProjectID),
		Status:         strings.TrimSpace(filter.Status),
		CallbackStatus: strings.TrimSpace(filter.CallbackStatus),
		Search:         strings.TrimSpace(filter.Search),
	})
}

func (r *SQLiteRepository) GetVietQRTransactionStats(ctx context.Context, projectID string) (domain.VietQRTransactionStats, error) {
	row, err := r.q.GetVietQRTransactionStats(ctx, strings.TrimSpace(projectID))
	if err != nil {
		return domain.VietQRTransactionStats{}, err
	}
	return domain.VietQRTransactionStats{
		TotalCount:          row.TotalCount,
		PendingCount:        row.PendingCount,
		PaidCount:           row.PaidCount,
		FailedCallbackCount: row.FailedCallbackCount,
		TotalPaidAmount:     row.TotalPaidAmount,
	}, nil
}
