package repository_test

import (
	"context"
	"testing"

	"devtool/internal/domain"
	"devtool/internal/testutil"
)

func TestSQLiteRepository_NotificationsCRUD(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)

	// 1. Initial count must be 0
	count, err := repo.GetUnreadCount(ctx)
	if err != nil {
		t.Fatalf("failed to get unread count: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 unread notifications, got %d", count)
	}

	// 2. Create notification 1 (unread)
	n1 := domain.Notification{
		ID:            "notif_01",
		Title:         "Build Passed",
		Message:       "Go backend build succeeded cleanly",
		Level:         domain.NotificationLevelSuccess,
		Category:      domain.NotificationCategorySystem,
		ActionType:    "navigate",
		ActionPayload: "dashboard",
		IsRead:        false,
	}
	created1, err := repo.CreateNotification(ctx, n1)
	if err != nil {
		t.Fatalf("failed to create notification: %v", err)
	}
	if created1.ID != n1.ID || created1.Title != n1.Title || created1.IsRead != false {
		t.Errorf("mismatch in created notification: %+v", created1)
	}

	// 3. Create notification 2 (already read)
	n2 := domain.Notification{
		ID:       "notif_02",
		Title:    "Agent Warning",
		Message:  "Claude Code rate limit at 80%",
		Level:    domain.NotificationLevelWarning,
		Category: domain.NotificationCategoryAgent,
		IsRead:   true,
	}
	_, err = repo.CreateNotification(ctx, n2)
	if err != nil {
		t.Fatalf("failed to create notification 2: %v", err)
	}

	// 4. Verify unread count is 1
	count, err = repo.GetUnreadCount(ctx)
	if err != nil {
		t.Fatalf("failed to get unread count: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 unread notification, got %d", count)
	}

	// 5. List all (expect 2) vs List unread (expect 1)
	all, err := repo.ListNotifications(ctx, 10, false)
	if err != nil {
		t.Fatalf("failed to list all notifications: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("expected 2 notifications, got %d", len(all))
	}

	unread, err := repo.ListNotifications(ctx, 10, true)
	if err != nil {
		t.Fatalf("failed to list unread notifications: %v", err)
	}
	if len(unread) != 1 || unread[0].ID != "notif_01" {
		t.Errorf("expected 1 unread notification (notif_01), got: %+v", unread)
	}

	// 6. Get by ID
	fetched, err := repo.GetNotificationByID(ctx, "notif_01")
	if err != nil || fetched == nil {
		t.Fatalf("failed to fetch notification by ID: %v", err)
	}
	if fetched.Title != n1.Title {
		t.Errorf("expected title '%s', got '%s'", n1.Title, fetched.Title)
	}

	// 7. Mark as read
	err = repo.MarkAsRead(ctx, "notif_01")
	if err != nil {
		t.Fatalf("failed to mark notification as read: %v", err)
	}
	count, err = repo.GetUnreadCount(ctx)
	if err != nil {
		t.Fatalf("failed to get unread count: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 unread notifications after mark as read, got %d", count)
	}

	// 8. Delete notification
	err = repo.DeleteNotification(ctx, "notif_02")
	if err != nil {
		t.Fatalf("failed to delete notification: %v", err)
	}
	allAfterDelete, err := repo.ListNotifications(ctx, 10, false)
	if err != nil {
		t.Fatalf("failed to list notifications after delete: %v", err)
	}
	if len(allAfterDelete) != 1 {
		t.Errorf("expected 1 notification after delete, got %d", len(allAfterDelete))
	}

	// 9. Clear all
	err = repo.ClearAll(ctx)
	if err != nil {
		t.Fatalf("failed to clear all notifications: %v", err)
	}
	allAfterClear, err := repo.ListNotifications(ctx, 10, false)
	if err != nil {
		t.Fatalf("failed to list notifications after clear: %v", err)
	}
	if len(allAfterClear) != 0 {
		t.Errorf("expected 0 notifications after clear, got %d", len(allAfterClear))
	}
}
