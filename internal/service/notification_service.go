package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"devtool/internal/domain"
	"devtool/internal/util"
)

const (
	SettingKeyNotifDesktopEnabled = "notification.desktop_enabled"
	SettingKeyNotifSoundEnabled   = "notification.sound_enabled"
	SettingKeyNotifMinLevel       = "notification.min_level"
	SettingKeyNotifWebhookURL     = "notification.webhook_url"
)

type notificationService struct {
	repo        NotificationRepository
	settings    SettingsRepository
	notifier    DesktopNotifier
	broadcaster NotificationEventBroadcaster
	httpClient  *http.Client
}

// NewNotificationService creates a new NotificationService instance.
func NewNotificationService(
	repo NotificationRepository,
	settings SettingsRepository,
	notifier DesktopNotifier,
	broadcaster NotificationEventBroadcaster,
) NotificationService {
	if notifier == nil {
		notifier = NewOSDesktopNotifier("")
	}
	return &notificationService{
		repo:        repo,
		settings:    settings,
		notifier:    notifier,
		broadcaster: broadcaster,
		httpClient:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (s *notificationService) Notify(ctx context.Context, n domain.Notification) (*domain.Notification, error) {
	if strings.TrimSpace(n.ID) == "" {
		n.ID = "notif_" + generateID()
	}
	if strings.TrimSpace(n.Level) == "" {
		n.Level = domain.NotificationLevelInfo
	}
	if strings.TrimSpace(n.Category) == "" {
		n.Category = domain.NotificationCategorySystem
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now()
	}

	if err := n.Validate(); err != nil {
		return nil, err
	}

	// 1. Persist in database
	created, err := s.repo.CreateNotification(ctx, n)
	if err != nil {
		return nil, err
	}

	// 2. Read notification preferences
	cfg, _ := s.GetSettings(ctx)

	// 3. Check level filter
	shouldDeliver := s.shouldDeliverLevel(created.Level, cfg.MinLevel)

	// 4. Native Desktop Notification
	if shouldDeliver && cfg.DesktopEnabled && s.notifier != nil {
		if cfg.SoundEnabled {
			if err := s.notifier.Alert(created.Title, created.Message, ""); err != nil {
				_ = s.notifier.Notify(created.Title, created.Message, "")
			}
		} else {
			_ = s.notifier.Notify(created.Title, created.Message, "")
		}
	}

	// 5. Broadcast to active frontend windows
	if s.broadcaster != nil {
		s.broadcaster.BroadcastNotification(*created)
	}

	// 6. Optional Custom Webhook (Discord / Slack / Telegram) - strictly NOT ntfy.sh
	if shouldDeliver && strings.TrimSpace(cfg.WebhookURL) != "" {
		go s.dispatchWebhook(cfg.WebhookURL, *created)
	}

	return created, nil
}

func (s *notificationService) shouldDeliverLevel(level, minLevel string) bool {
	switch strings.ToLower(minLevel) {
	case domain.NotificationFilterError:
		return level == domain.NotificationLevelError
	case domain.NotificationFilterWarning:
		return level == domain.NotificationLevelWarning || level == domain.NotificationLevelError
	default:
		return true
	}
}

func (s *notificationService) dispatchWebhook(url string, n domain.Notification) {
	// Strictly refuse any ntfy.sh endpoints
	if strings.Contains(strings.ToLower(url), "ntfy.sh") {
		return
	}

	payload, err := json.Marshal(map[string]any{
		"id":         n.ID,
		"title":      n.Title,
		"message":    n.Message,
		"level":      n.Level,
		"category":   n.Category,
		"created_at": n.CreatedAt.Format(time.RFC3339),
	})
	if err != nil {
		return
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DevTool-Desktop/1.0")

	resp, err := s.httpClient.Do(req)
	if err == nil && resp != nil {
		_ = resp.Body.Close()
	}
}

func (s *notificationService) ListNotifications(ctx context.Context, limit int, unreadOnly bool) ([]domain.Notification, error) {
	return s.repo.ListNotifications(ctx, limit, unreadOnly)
}

func (s *notificationService) GetUnreadCount(ctx context.Context) (int, error) {
	return s.repo.GetUnreadCount(ctx)
}

func (s *notificationService) MarkAsRead(ctx context.Context, id string) error {
	return s.repo.MarkAsRead(ctx, id)
}

func (s *notificationService) MarkAllAsRead(ctx context.Context) error {
	return s.repo.MarkAllAsRead(ctx)
}

func (s *notificationService) DeleteNotification(ctx context.Context, id string) error {
	return s.repo.DeleteNotification(ctx, id)
}

func (s *notificationService) ClearAll(ctx context.Context) error {
	return s.repo.ClearAll(ctx)
}

func (s *notificationService) GetSettings(ctx context.Context) (domain.NotificationSettings, error) {
	cfg := domain.NotificationSettings{
		DesktopEnabled: true,
		SoundEnabled:   true,
		MinLevel:       domain.NotificationFilterAll,
		WebhookURL:     "",
	}

	if s.settings == nil {
		return cfg, nil
	}

	if val, err := s.settings.GetSetting(ctx, SettingKeyNotifDesktopEnabled); err == nil && val != "" {
		cfg.DesktopEnabled = util.ParseBool(val, true)
	}
	if val, err := s.settings.GetSetting(ctx, SettingKeyNotifSoundEnabled); err == nil && val != "" {
		cfg.SoundEnabled = util.ParseBool(val, true)
	}
	if val, err := s.settings.GetSetting(ctx, SettingKeyNotifMinLevel); err == nil && val != "" {
		cfg.MinLevel = val
	}
	if val, err := s.settings.GetSetting(ctx, SettingKeyNotifWebhookURL); err == nil {
		cfg.WebhookURL = val
	}

	return cfg, nil
}

func (s *notificationService) UpdateSettings(ctx context.Context, settings domain.NotificationSettings) error {
	if s.settings == nil {
		return nil
	}

	desktopStr := "0"
	if settings.DesktopEnabled {
		desktopStr = "1"
	}
	if err := s.settings.SetSetting(ctx, SettingKeyNotifDesktopEnabled, desktopStr); err != nil {
		return err
	}

	soundStr := "0"
	if settings.SoundEnabled {
		soundStr = "1"
	}
	if err := s.settings.SetSetting(ctx, SettingKeyNotifSoundEnabled, soundStr); err != nil {
		return err
	}

	minLevel := strings.ToLower(settings.MinLevel)
	if minLevel != domain.NotificationFilterWarning && minLevel != domain.NotificationFilterError {
		minLevel = domain.NotificationFilterAll
	}
	if err := s.settings.SetSetting(ctx, SettingKeyNotifMinLevel, minLevel); err != nil {
		return err
	}

	// Strictly strip ntfy.sh if user accidentally supplies it
	webhook := strings.TrimSpace(settings.WebhookURL)
	if strings.Contains(strings.ToLower(webhook), "ntfy.sh") {
		webhook = ""
	}
	return s.settings.SetSetting(ctx, SettingKeyNotifWebhookURL, webhook)
}
