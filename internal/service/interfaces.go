package service

//go:generate go run github.com/vektra/mockery/v3@v3.9.0 --config ../../.mockery.yaml

import (
	"context"
	"time"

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
	UpdateServerPassword(ctx context.Context, id string, passwordEnc string) error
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

// SecretCipher encrypts and decrypts sensitive local credentials at rest.
type SecretCipher interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}

// ServerService defines VPS/server hosting management operations.
type ServerService interface {
	ListServers(ctx context.Context) ([]domain.ServerItem, error)
	CreateServer(ctx context.Context, srv domain.ServerItem) (*domain.ServerItem, error)
	PingServer(ctx context.Context, id string) (string, error)
	DeleteServer(ctx context.Context, id string) error
	RevealServerPassword(ctx context.Context, id string) (string, error)
	PreviewImportServers(ctx context.Context, req domain.ServerImportPreviewRequest) (domain.ServerImportPreviewResult, error)
	ImportServers(ctx context.Context, req domain.ServerImportRequest) (domain.ServerImportResult, error)
	ExportServers(ctx context.Context, req domain.ServerExportRequest) (domain.ServerExportResult, error)
}

// SystemService defines system-level resource, metrics, and project directory inspection operations.
type SystemService interface {
	GetStats(ctx context.Context) (domain.SystemStats, error)
	InspectProjectDirectory(ctx context.Context, dirPath string) (domain.ProjectDirectoryInspection, error)
	CreateProjectDirectory(ctx context.Context, dirPath string) (string, error)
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

// ContainerInspectInfo captures live state returned by inspecting a local container.
type ContainerInspectInfo struct {
	Exists      bool
	Running     bool
	Status      string
	ContainerID string
	StartedAt   time.Time
	Uptime      string
}

// ContainerRunner executes lifecycle, log, and shell operations against a container runtime ("docker" or "podman").
type ContainerRunner interface {
	EnsureNetwork(ctx context.Context, engine, network string) error
	Inspect(ctx context.Context, engine, containerName string) (ContainerInspectInfo, error)
	Start(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error
	Stop(ctx context.Context, engine, containerName string) error
	Restart(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error
	Recreate(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error
	Reset(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error
	Logs(ctx context.Context, engine, containerName string, tail int) ([]domain.ManagedServiceLogLine, error)
	Exec(ctx context.Context, engine, containerName, command string) (domain.ManagedServiceExecResult, error)
}

// ManagedServiceService manages DevTool's global containerized infrastructure services and UI proxies.
type ManagedServiceService interface {
	ListManagedServices(ctx context.Context) ([]domain.ManagedServiceState, error)
	StartManagedService(ctx context.Context, id string) (*domain.ManagedServiceState, error)
	StopManagedService(ctx context.Context, id string) (*domain.ManagedServiceState, error)
	RestartManagedService(ctx context.Context, id string) (*domain.ManagedServiceState, error)
	ResetManagedService(ctx context.Context, id string) (*domain.ManagedServiceState, error)
	UpdateManagedServiceConfig(ctx context.Context, cfg domain.ManagedServiceConfig) (*domain.ManagedServiceState, error)
	GetManagedServiceLogs(ctx context.Context, id string, tail int) ([]domain.ManagedServiceLogLine, error)
	ExecManagedServiceCommand(ctx context.Context, id string, command string) (domain.ManagedServiceExecResult, error)
	ListSockudoApps(ctx context.Context) ([]domain.SockudoApp, error)
	CreateSockudoApp(ctx context.Context, app domain.SockudoApp) (*domain.SockudoApp, error)
	UpdateSockudoApp(ctx context.Context, app domain.SockudoApp) (*domain.SockudoApp, error)
	DeleteSockudoApp(ctx context.Context, appID string) error
	GetSockudoSnapshot(ctx context.Context, appID string) (domain.SockudoSnapshot, error)
	TriggerSockudoEvent(ctx context.Context, req domain.SockudoTriggerRequest) (domain.SockudoTriggerResult, error)
	TerminateSockudoUser(ctx context.Context, appID string, userID string) error
	ShutdownProxies(ctx context.Context) error
}

// DatabaseClientService manages multi-driver database connections, SSH tunnels, schema exploration, queries, and import/export.
type DatabaseClientService interface {
	ListDatabaseConnections(ctx context.Context) ([]domain.DatabaseConnection, error)
	SaveDatabaseConnection(ctx context.Context, conn domain.DatabaseConnection) (*domain.DatabaseConnection, error)
	DeleteDatabaseConnection(ctx context.Context, id string) error
	TestDatabaseConnection(ctx context.Context, conn domain.DatabaseConnection) (domain.DatabaseConnectionTestResult, error)
	TestDatabaseSSHTunnel(ctx context.Context, conn domain.DatabaseConnection) (domain.DatabaseConnectionTestResult, error)
	TrustSSHHostKey(ctx context.Context, host string, publicKey string) error
	ListDatabases(ctx context.Context, connID string) ([]string, error)
	ListTables(ctx context.Context, connID string, database string) ([]domain.DatabaseTableSummary, error)
	GetTableSchema(ctx context.Context, connID string, database string, schema string, table string) (domain.DatabaseTableSchema, error)
	FetchTableRecords(ctx context.Context, req domain.DatabaseRecordsRequest) (domain.DatabaseQueryResult, error)
	ExecuteQuery(ctx context.Context, req domain.DatabaseQueryRequest) (domain.DatabaseQueryResult, error)
	InsertTableRow(ctx context.Context, req domain.DatabaseRowMutationRequest) (int64, error)
	UpdateTableRow(ctx context.Context, req domain.DatabaseRowMutationRequest) (int64, error)
	DeleteTableRow(ctx context.Context, req domain.DatabaseRowMutationRequest) (int64, error)
	ExportDatabase(ctx context.Context, req domain.DatabaseExportRequest) (domain.DatabaseExportResult, error)
	ImportDatabase(ctx context.Context, req domain.DatabaseImportRequest) (domain.DatabaseImportResult, error)
	CloseAll(ctx context.Context) error
}

// UpdateEventBroadcaster abstracts emitting real-time updater state changes to the frontend.
type UpdateEventBroadcaster interface {
	BroadcastUpdateStatus(status domain.UpdateStatus)
}

// UpdateService manages automatic update checks, update notifications, and self-update installation.
type UpdateService interface {
	GetUpdateSettings(ctx context.Context) (domain.UpdateSettings, error)
	UpdateUpdateSettings(ctx context.Context, cfg domain.UpdateSettings) (domain.UpdateSettings, error)
	GetUpdateStatus(ctx context.Context) (domain.UpdateStatus, error)
	CheckForUpdates(ctx context.Context, notifyOnAvailable bool) (domain.UpdateCheckResult, error)
	ApplyUpdate(ctx context.Context) (domain.UpdateApplyResult, error)
	StartBackgroundChecker(ctx context.Context)
	StopBackgroundChecker()
}

// SSHTerminalBroadcaster abstracts pushing real-time interactive SSH output chunks to the frontend.
type SSHTerminalBroadcaster interface {
	BroadcastSSHOutput(chunk domain.SSHTerminalOutputChunk)
}

// SSHTerminalService manages interactive SSH PTY shell sessions for saved servers.
type SSHTerminalService interface {
	OpenSession(ctx context.Context, req domain.SSHTerminalOpenRequest) (domain.SSHTerminalOpenResult, error)
	WriteSession(ctx context.Context, sessionID string, dataBase64 string) error
	ResizeSession(ctx context.Context, sessionID string, cols int, rows int) error
	PollSessionOutput(ctx context.Context, sessionID string, afterSeq uint64) (domain.SSHTerminalPollResult, error)
	CloseSession(ctx context.Context, sessionID string) error
	ListSessions(ctx context.Context) ([]domain.SSHTerminalSessionInfo, error)
	CloseAll(ctx context.Context) error
}
