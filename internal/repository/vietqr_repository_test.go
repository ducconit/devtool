package repository_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"devtool/internal/domain"
	"devtool/internal/testutil"
)

func TestSQLiteRepository_VietQR_ProjectsAndTransactionsPagination(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)

	// 1. Project CRUD & Credential Rotation
	p1, err := repo.CreateVietQRProject(ctx, domain.VietQRProject{
		ID:                 "vqprj_1",
		Name:               "Ecommerce Shop",
		Description:        "Local checkout test",
		VietQRUsername:     "vqr_user_1",
		VietQRPassword:     "vqr_pass_1",
		JWTSecret:          "jwt_secret_1",
		TokenTTLSeconds:    300,
		CallbackBaseURL:    "http://127.0.0.1:8080",
		CallbackTokenPath:  "/api/token_generate",
		CallbackSyncPath:   "/bank/api/transaction-sync",
		CallbackUsername:   "merchant",
		CallbackPassword:   "merchant_pass",
		DefaultBankCode:    "MB",
		DefaultBankAccount: "0852240768",
		DefaultAccountName: "DEV SHOP",
		Enabled:            true,
	})
	if err != nil {
		t.Fatalf("CreateVietQRProject failed: %v", err)
	}
	if p1.Name != "Ecommerce Shop" || !p1.Enabled {
		t.Fatalf("unexpected created project: %+v", p1)
	}

	byUser, err := repo.GetVietQRProjectByUsername(ctx, "vqr_user_1")
	if err != nil || byUser == nil || byUser.ID != p1.ID {
		t.Fatalf("GetVietQRProjectByUsername failed: %+v err=%v", byUser, err)
	}

	rotated, err := repo.UpdateVietQRProjectCredentials(ctx, p1.ID, "vqr_user_2", "vqr_pass_2", "jwt_secret_2")
	if err != nil || rotated == nil || rotated.VietQRUsername != "vqr_user_2" || rotated.JWTSecret != "jwt_secret_2" {
		t.Fatalf("UpdateVietQRProjectCredentials failed: %+v err=%v", rotated, err)
	}

	// 2. Insert 7 transactions for pagination & search testing
	for i := 1; i <= 7; i++ {
		status := domain.VietQRTxStatusPending
		cbStatus := domain.VietQRCallbackNone
		var paidAt string
		var amount int64 = int64(i * 10000)
		if i <= 3 {
			status = domain.VietQRTxStatusPaid
			cbStatus = domain.VietQRCallbackSuccess
			paidAt = time.Now().UTC().Format(time.RFC3339)
		}
		if i == 3 {
			cbStatus = domain.VietQRCallbackFailed
		}
		orderID := fmt.Sprintf("ORD-%03d", i)
		content := fmt.Sprintf("Thanh toan don %03d", i)
		if i == 6 {
			content = "SPECIAL VIP PAYMENT"
		}

		_, err := repo.CreateVietQRTransaction(ctx, domain.VietQRTransaction{
			ID:               fmt.Sprintf("vqtx_%03d", i),
			ProjectID:        p1.ID,
			TransactionRefID: fmt.Sprintf("ref_%03d", i),
			ReferenceNumber:  fmt.Sprintf("FT%03d", i),
			OrderID:          orderID,
			BankCode:         "MB",
			BankName:         "MBBank",
			BankAccount:      "0852240768",
			UserBankName:     "DEV SHOP",
			Amount:           amount,
			Content:          content,
			QRType:           0,
			TransType:        "C",
			QRCode:           "000201...",
			QRLink:           "http://127.0.0.1:18765/vqr/qr/ref",
			Status:           status,
			PaidAt:           paidAt,
			CallbackStatus:   cbStatus,
		})
		if err != nil {
			t.Fatalf("CreateVietQRTransaction #%d failed: %v", i, err)
		}
	}

	// 3. Pagination check: page 1 & page 2 (pageSize=3)
	page1, err := repo.ListVietQRTransactions(ctx, domain.VietQRTransactionFilter{
		ProjectID: p1.ID,
		Page:      1,
		PageSize:  3,
	})
	if err != nil || len(page1) != 3 {
		t.Fatalf("expected 3 items on page 1, got %d err=%v", len(page1), err)
	}
	page3, err := repo.ListVietQRTransactions(ctx, domain.VietQRTransactionFilter{
		ProjectID: p1.ID,
		Page:      3,
		PageSize:  3,
	})
	if err != nil || len(page3) != 1 {
		t.Fatalf("expected 1 item on page 3, got %d err=%v", len(page3), err)
	}

	// 4. Search & status filter check
	vipMatches, err := repo.ListVietQRTransactions(ctx, domain.VietQRTransactionFilter{
		Search:   "special vip",
		Page:     1,
		PageSize: 10,
	})
	if err != nil || len(vipMatches) != 1 || vipMatches[0].ID != "vqtx_006" {
		t.Fatalf("expected 1 search match vqtx_006, got %+v err=%v", vipMatches, err)
	}

	failedCount, err := repo.CountVietQRTransactions(ctx, domain.VietQRTransactionFilter{
		CallbackStatus: domain.VietQRCallbackFailed,
	})
	if err != nil || failedCount != 1 {
		t.Fatalf("expected 1 failed callback count, got %d err=%v", failedCount, err)
	}

	// 5. Stats check
	stats, err := repo.GetVietQRTransactionStats(ctx, p1.ID)
	if err != nil {
		t.Fatalf("GetVietQRTransactionStats failed: %v", err)
	}
	if stats.TotalCount != 7 || stats.PaidCount != 3 || stats.PendingCount != 4 || stats.FailedCallbackCount != 1 || stats.TotalPaidAmount != 60000 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// 6. Pending lookup + Payment update + Delete cascade
	pending, err := repo.FindLatestPendingVietQRTransaction(ctx, p1.ID, "0852240768", "special vip payment")
	if err != nil || pending == nil || pending.ID != "vqtx_006" {
		t.Fatalf("expected case-insensitive pending match vqtx_006, got %+v err=%v", pending, err)
	}

	if err := repo.DeleteVietQRProject(ctx, p1.ID); err != nil {
		t.Fatalf("DeleteVietQRProject failed: %v", err)
	}
	afterCascade, err := repo.CountVietQRTransactions(ctx, domain.VietQRTransactionFilter{ProjectID: p1.ID})
	if err != nil || afterCascade != 0 {
		t.Fatalf("expected 0 transactions after cascade delete, got %d err=%v", afterCascade, err)
	}
}
