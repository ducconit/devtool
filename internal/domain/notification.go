package domain

import (
	"errors"
	"strings"
	"time"
)

// Notification levels
const (
	NotificationLevelInfo    = "info"
	NotificationLevelSuccess = "success"
	NotificationLevelWarning = "warning"
	NotificationLevelError   = "error"
)

// Notification categories
const (
	NotificationCategoryAgent  = "agent"
	NotificationCategoryDevOps = "devops"
	NotificationCategoryServer = "server"
	NotificationCategorySystem = "system"
)

// Notification min level filters
const (
	NotificationFilterAll     = "all"
	NotificationFilterWarning = "warning"
	NotificationFilterError   = "error"
)

// Notification represents a system or domain alert stored persistently and delivered locally.
type Notification struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Message       string    `json:"message"`
	Level         string    `json:"level"`          // "info", "success", "warning", "error"
	Category      string    `json:"category"`       // "agent", "devops", "server", "system"
	ActionType    string    `json:"action_type"`    // "navigate", "url", or empty
	ActionPayload string    `json:"action_payload"` // target tab or url
	IsRead        bool      `json:"is_read"`
	CreatedAt     time.Time `json:"created_at"`
}

// Validate ensures all required notification fields are provided and well-formed.
func (n Notification) Validate() error {
	if strings.TrimSpace(n.ID) == "" {
		return errors.New("notification id cannot be empty")
	}
	if strings.TrimSpace(n.Title) == "" {
		return errors.New("notification title cannot be empty")
	}
	if strings.TrimSpace(n.Message) == "" {
		return errors.New("notification message cannot be empty")
	}
	return nil
}

// NotificationSettings holds user preferences for notifications.
type NotificationSettings struct {
	DesktopEnabled bool   `json:"desktop_enabled"` // Native OS banner alerts
	SoundEnabled   bool   `json:"sound_enabled"`   // Audio alert on notification
	MinLevel       string `json:"min_level"`       // "all", "warning", "error"
	WebhookURL     string `json:"webhook_url"`     // Optional Discord, Telegram, or custom webhook
}
