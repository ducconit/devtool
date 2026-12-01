package service_test

import (
	"context"
	"testing"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
)

type testBroadcaster struct {
	broadcasts []domain.Notification
}

func (b *testBroadcaster) BroadcastNotification(n domain.Notification) {
	b.broadcasts = append(b.broadcasts, n)
}

func TestNotificationService_NotifyAndDelivery(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)
	mockNotifier := service.NewMockDesktopNotifier()
	broadcaster := &testBroadcaster{}

	svc := service.NewNotificationService(repo, repo, mockNotifier, broadcaster)

	// 1. Initial settings check
	cfg, err := svc.GetSettings(ctx)
	if err != nil {
		t.Fatalf("failed to get default settings: %v", err)
	}
	if !cfg.DesktopEnabled || !cfg.SoundEnabled || cfg.MinLevel != domain.NotificationFilterAll {
		t.Errorf("unexpected default settings: %+v", cfg)
	}

	// 2. Deliver an Info notification with sound
	n1 := domain.Notification{
		Title:    "Agent Ready",
		Message:  "Antigravity agent initialized",
		Level:    domain.NotificationLevelInfo,
		Category: domain.NotificationCategoryAgent,
	}
	created1, err := svc.Notify(ctx, n1)
	if err != nil {
		t.Fatalf("failed to deliver notification: %v", err)
	}
	if created1.ID == "" {
		t.Errorf("expected auto-generated ID for notification")
	}

	// Verify notifier received Alert (with sound)
	if len(mockNotifier.AlertCalls) != 1 {
		t.Errorf("expected 1 Alert call, got %d", len(mockNotifier.AlertCalls))
	}
	if mockNotifier.AlertCalls[0].Title != "Agent Ready" {
		t.Errorf("expected title 'Agent Ready', got '%s'", mockNotifier.AlertCalls[0].Title)
	}

	// Verify broadcaster received the event
	if len(broadcaster.broadcasts) != 1 {
		t.Errorf("expected 1 broadcast, got %d", len(broadcaster.broadcasts))
	}

	// 3. Change setting: SoundEnabled = false
	cfg.SoundEnabled = false
	if err := svc.UpdateSettings(ctx, cfg); err != nil {
		t.Fatalf("failed to update settings: %v", err)
	}

	n2 := domain.Notification{
		Title:    "Service Started",
		Message:  "PostgreSQL 18 is up on port 5432",
		Level:    domain.NotificationLevelSuccess,
		Category: domain.NotificationCategoryDevOps,
	}
	_, err = svc.Notify(ctx, n2)
	if err != nil {
		t.Fatalf("failed to deliver notification 2: %v", err)
	}

	// Now notifier should receive Notify (silent banner), not Alert
	if len(mockNotifier.NotifyCalls) != 1 {
		t.Errorf("expected 1 Notify call, got %d", len(mockNotifier.NotifyCalls))
	}

	// 4. Change setting: MinLevel = "error", DesktopEnabled = true
	cfg.MinLevel = domain.NotificationFilterError
	if err := svc.UpdateSettings(ctx, cfg); err != nil {
		t.Fatalf("failed to update settings: %v", err)
	}

	n3 := domain.Notification{
		Title:   "Warning Only",
		Message: "Low disk warning",
		Level:   domain.NotificationLevelWarning,
	}
	_, err = svc.Notify(ctx, n3)
	if err != nil {
		t.Fatalf("failed to send warning notification: %v", err)
	}

	// Alert and Notify count should NOT increase for warning when MinLevel = error
	if len(mockNotifier.AlertCalls) != 1 || len(mockNotifier.NotifyCalls) != 1 {
		t.Errorf("notification should have been filtered by MinLevel=error")
	}

	// But DB count should be 3 (all saved)
	all, err := svc.ListNotifications(ctx, 10, false)
	if err != nil || len(all) != 3 {
		t.Errorf("expected 3 saved notifications in DB, got %d", len(all))
	}

	// 5. Test unread count and mark as read
	unreadCount, err := svc.GetUnreadCount(ctx)
	if err != nil || unreadCount != 3 {
		t.Errorf("expected 3 unread, got %d", unreadCount)
	}

	if err := svc.MarkAsRead(ctx, created1.ID); err != nil {
		t.Fatalf("failed to mark as read: %v", err)
	}
	unreadCount, _ = svc.GetUnreadCount(ctx)
	if unreadCount != 2 {
		t.Errorf("expected 2 unread after mark single as read, got %d", unreadCount)
	}

	if err := svc.MarkAllAsRead(ctx); err != nil {
		t.Fatalf("failed to mark all as read: %v", err)
	}
	unreadCount, _ = svc.GetUnreadCount(ctx)
	if unreadCount != 0 {
		t.Errorf("expected 0 unread after mark all as read, got %d", unreadCount)
	}

	// 6. Test ntfy.sh rejection in settings
	cfg.WebhookURL = "https://ntfy.sh/my-secret-topic"
	if err := svc.UpdateSettings(ctx, cfg); err != nil {
		t.Fatalf("failed to update webhook setting: %v", err)
	}
	reloadedCfg, _ := svc.GetSettings(ctx)
	if reloadedCfg.WebhookURL != "" {
		t.Errorf("expected ntfy.sh URL to be rejected/cleared, got: '%s'", reloadedCfg.WebhookURL)
	}
}
