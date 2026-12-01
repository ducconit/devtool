package service

//go:generate go run github.com/vektra/mockery/v3@v3.9.0 --config ../../.mockery.yaml

import (
	"context"
	"devtool/internal/domain"
)

// AgentRepository defines consumer-side database operations for terminal agents.
type AgentRepository interface {
	ListAgents(ctx context.Context) ([]domain.Agent, error)
	GetAgentByID(ctx context.Context, id string) (*domain.Agent, error)
	CreateAgent(ctx context.Context, agent domain.Agent) (*domain.Agent, error)
	UpdateAgentStatus(ctx context.Context, id string, status string) error
	DeleteAgent(ctx context.Context, id string) error
}

// DevOpsRepository defines consumer-side database operations for devops services.
type DevOpsRepository interface {
	ListServices(ctx context.Context) ([]domain.ServiceItem, error)
	GetServiceByID(ctx context.Context, id string) (*domain.ServiceItem, error)
	CreateService(ctx context.Context, svc domain.ServiceItem) (*domain.ServiceItem, error)
	UpdateServiceStatus(ctx context.Context, id string, status string) error
	DeleteService(ctx context.Context, id string) error
}

// DomainRepository defines consumer-side database operations for domains and DNS.
type DomainRepository interface {
	ListDomains(ctx context.Context) ([]domain.DomainItem, error)
	GetDomainByID(ctx context.Context, id string) (*domain.DomainItem, error)
	CreateDomain(ctx context.Context, item domain.DomainItem) (*domain.DomainItem, error)
	UpdateDomainStatus(ctx context.Context, id string, status string) error
	DeleteDomain(ctx context.Context, id string) error
}

// DSNRepository defines consumer-side database operations for DSN records.
type DSNRepository interface {
	ListDSNRecords(ctx context.Context) ([]domain.DSNRecord, error)
	GetDSNByID(ctx context.Context, id string) (*domain.DSNRecord, error)
	CreateDSNRecord(ctx context.Context, rec domain.DSNRecord) (*domain.DSNRecord, error)
	UpdateDSNRecord(ctx context.Context, rec domain.DSNRecord) error
	DeleteDSNRecord(ctx context.Context, id string) error
}

// ServerRepository defines consumer-side database operations for remote servers/VPS.
type ServerRepository interface {
	ListServers(ctx context.Context) ([]domain.ServerItem, error)
	GetServerByID(ctx context.Context, id string) (*domain.ServerItem, error)
	CreateServer(ctx context.Context, srv domain.ServerItem) (*domain.ServerItem, error)
	UpdateServerStatus(ctx context.Context, id string, status string) error
	DeleteServer(ctx context.Context, id string) error
}

// SettingsRepository defines database operations for persistent user settings.
type SettingsRepository interface {
	GetAllSettings(ctx context.Context) (map[string]string, error)
	GetSetting(ctx context.Context, key string) (string, error)
	SetSetting(ctx context.Context, key string, value string) error
}

// NotificationRepository defines database operations for persistent notifications.
type NotificationRepository interface {
	ListNotifications(ctx context.Context, limit int, unreadOnly bool) ([]domain.Notification, error)
	GetNotificationByID(ctx context.Context, id string) (*domain.Notification, error)
	CreateNotification(ctx context.Context, n domain.Notification) (*domain.Notification, error)
	MarkAsRead(ctx context.Context, id string) error
	MarkAllAsRead(ctx context.Context) error
	DeleteNotification(ctx context.Context, id string) error
	ClearAll(ctx context.Context) error
	GetUnreadCount(ctx context.Context) (int, error)
}

// AgentService defines high-level agent business operations.
type AgentService interface {
	ListAgents(ctx context.Context) ([]domain.Agent, error)
	GetAgent(ctx context.Context, id string) (*domain.Agent, error)
	CreateAgent(ctx context.Context, agent domain.Agent) (*domain.Agent, error)
	StartAgent(ctx context.Context, id string) error
	StopAgent(ctx context.Context, id string) error
	DeleteAgent(ctx context.Context, id string) error
}

// DevOpsService defines high-level devops service operations.
type DevOpsService interface {
	ListServices(ctx context.Context) ([]domain.ServiceItem, error)
	CreateService(ctx context.Context, svc domain.ServiceItem) (*domain.ServiceItem, error)
	ToggleService(ctx context.Context, id string) error
	DeleteService(ctx context.Context, id string) error
}

// DomainService defines high-level domain and DNS operations.
type DomainService interface {
	ListDomains(ctx context.Context) ([]domain.DomainItem, error)
	CreateDomain(ctx context.Context, item domain.DomainItem) (*domain.DomainItem, error)
	DeleteDomain(ctx context.Context, id string) error
}

// DSNService defines connection string and DSN manager operations.
type DSNService interface {
	ListDSN(ctx context.Context) ([]domain.DSNRecord, error)
	CreateDSN(ctx context.Context, rec domain.DSNRecord) (*domain.DSNRecord, error)
	DeleteDSN(ctx context.Context, id string) error
}

// ServerService defines VPS/server hosting management operations.
type ServerService interface {
	ListServers(ctx context.Context) ([]domain.ServerItem, error)
	CreateServer(ctx context.Context, srv domain.ServerItem) (*domain.ServerItem, error)
	PingServer(ctx context.Context, id string) (string, error)
	DeleteServer(ctx context.Context, id string) error
}

// SystemService defines system-level resource and metrics operations.
type SystemService interface {
	GetStats(ctx context.Context) (domain.SystemStats, error)
}

// SettingsService defines operations for settings, container engine detection, and telemetry status.
type SettingsService interface {
	GetAllSettings(ctx context.Context) (map[string]string, error)
	GetSetting(ctx context.Context, key string) (string, error)
	SetSetting(ctx context.Context, key string, value string) error
	GetContainerEngineInfo(ctx context.Context) (domain.ContainerEngineInfo, error)
	GetTelemetryInfo(ctx context.Context) (domain.TelemetryInfo, error)
	GetSystemFonts(ctx context.Context) ([]string, error)
	GetGeneralSettings(ctx context.Context) (domain.GeneralSettings, error)
	SetAutostart(ctx context.Context, enabled bool) error
	SetRunInBackground(ctx context.Context, enabled bool) error
	SetStartMinimized(ctx context.Context, enabled bool) error
}

// DesktopNotifier abstracts cross-platform native operating system notification delivery.
type DesktopNotifier interface {
	Alert(title, message, iconPath string) error
	Notify(title, message, iconPath string) error
}

// NotificationEventBroadcaster abstracts emitting real-time notification events to the frontend.
type NotificationEventBroadcaster interface {
	BroadcastNotification(n domain.Notification)
}

// NotificationService defines high-level notification business operations.
type NotificationService interface {
	Notify(ctx context.Context, n domain.Notification) (*domain.Notification, error)
	ListNotifications(ctx context.Context, limit int, unreadOnly bool) ([]domain.Notification, error)
	GetUnreadCount(ctx context.Context) (int, error)
	MarkAsRead(ctx context.Context, id string) error
	MarkAllAsRead(ctx context.Context) error
	DeleteNotification(ctx context.Context, id string) error
	ClearAll(ctx context.Context) error
	GetSettings(ctx context.Context) (domain.NotificationSettings, error)
	UpdateSettings(ctx context.Context, settings domain.NotificationSettings) error
}
