package bridge

import (
	"context"
	"fmt"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/telemetry"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// DevToolService is the main Wails service bridging the frontend to backend domain services.
// It adheres to strict DIP: only depends on Service Interfaces.
type DevToolService struct {
	agentSvc    service.AgentService
	devopsSvc   service.DevOpsService
	domainSvc   service.DomainService
	dsnSvc      service.DSNService
	serverSvc   service.ServerService
	systemSvc   service.SystemService
	settingsSvc service.SettingsService
	notifSvc    service.NotificationService
	managedSvc  service.ManagedServiceService
	dbClientSvc service.DatabaseClientService
	updateSvc   service.UpdateService
	sshTermSvc  service.SSHTerminalService
	vietqrSvc   service.VietQRService
}

// NewDevToolService creates a new instance of DevToolService with injected service interfaces.
func NewDevToolService(
	agentSvc service.AgentService,
	devopsSvc service.DevOpsService,
	domainSvc service.DomainService,
	dsnSvc service.DSNService,
	serverSvc service.ServerService,
	systemSvc service.SystemService,
	settingsSvc service.SettingsService,
	notifSvc service.NotificationService,
	managedSvc service.ManagedServiceService,
	dbClientSvc service.DatabaseClientService,
	updateSvc service.UpdateService,
	sshTermSvc service.SSHTerminalService,
	vietqrSvc service.VietQRService,
) *DevToolService {
	return &DevToolService{
		agentSvc:    agentSvc,
		devopsSvc:   devopsSvc,
		domainSvc:   domainSvc,
		dsnSvc:      dsnSvc,
		serverSvc:   serverSvc,
		systemSvc:   systemSvc,
		settingsSvc: settingsSvc,
		notifSvc:    notifSvc,
		managedSvc:  managedSvc,
		dbClientSvc: dbClientSvc,
		updateSvc:   updateSvc,
		sshTermSvc:  sshTermSvc,
		vietqrSvc:   vietqrSvc,
	}
}

// --- Terminal Agents ---

func (s *DevToolService) ListAgents() ([]domain.Agent, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListAgents")
	defer span.End()
	return s.agentSvc.ListAgents(ctx)
}

func (s *DevToolService) CreateAgent(agent domain.Agent) (*domain.Agent, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateAgent")
	defer span.End()
	return s.agentSvc.CreateAgent(ctx, agent)
}

func (s *DevToolService) StartAgent(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "StartAgent")
	defer span.End()
	return s.agentSvc.StartAgent(ctx, id)
}

func (s *DevToolService) StopAgent(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "StopAgent")
	defer span.End()
	return s.agentSvc.StopAgent(ctx, id)
}

func (s *DevToolService) DeleteAgent(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteAgent")
	defer span.End()
	return s.agentSvc.DeleteAgent(ctx, id)
}

// --- DevOps Services ---

func (s *DevToolService) ListServices() ([]domain.ServiceItem, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListServices")
	defer span.End()
	return s.devopsSvc.ListServices(ctx)
}

func (s *DevToolService) CreateService(item domain.ServiceItem) (*domain.ServiceItem, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateService")
	defer span.End()
	return s.devopsSvc.CreateService(ctx, item)
}

func (s *DevToolService) ToggleService(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ToggleService")
	defer span.End()
	return s.devopsSvc.ToggleService(ctx, id)
}

func (s *DevToolService) DeleteService(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteService")
	defer span.End()
	return s.devopsSvc.DeleteService(ctx, id)
}

// --- Domains & DNS ---

func (s *DevToolService) ListDomains() ([]domain.DomainItem, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListDomains")
	defer span.End()
	return s.domainSvc.ListDomains(ctx)
}

func (s *DevToolService) CreateDomain(item domain.DomainItem) (*domain.DomainItem, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateDomain")
	defer span.End()
	return s.domainSvc.CreateDomain(ctx, item)
}

func (s *DevToolService) DeleteDomain(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteDomain")
	defer span.End()
	return s.domainSvc.DeleteDomain(ctx, id)
}

// --- DSN Manager ---

func (s *DevToolService) ListDSN() ([]domain.DSNRecord, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListDSN")
	defer span.End()
	return s.dsnSvc.ListDSN(ctx)
}

func (s *DevToolService) CreateDSN(rec domain.DSNRecord) (*domain.DSNRecord, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateDSN")
	defer span.End()
	return s.dsnSvc.CreateDSN(ctx, rec)
}

func (s *DevToolService) DeleteDSN(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteDSN")
	defer span.End()
	return s.dsnSvc.DeleteDSN(ctx, id)
}

// --- VPS & Servers ---

func (s *DevToolService) ListServers() ([]domain.ServerItem, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListServers")
	defer span.End()
	return s.serverSvc.ListServers(ctx)
}

func (s *DevToolService) CreateServer(srv domain.ServerItem) (*domain.ServerItem, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateServer")
	defer span.End()
	return s.serverSvc.CreateServer(ctx, srv)
}

func (s *DevToolService) PingServer(id string) (string, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "PingServer")
	defer span.End()
	return s.serverSvc.PingServer(ctx, id)
}

func (s *DevToolService) DeleteServer(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteServer")
	defer span.End()
	return s.serverSvc.DeleteServer(ctx, id)
}

func (s *DevToolService) PreviewImportServers(req domain.ServerImportPreviewRequest) (domain.ServerImportPreviewResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "PreviewImportServers")
	defer span.End()
	return s.serverSvc.PreviewImportServers(ctx, req)
}

func (s *DevToolService) ImportServers(req domain.ServerImportRequest) (domain.ServerImportResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ImportServers")
	defer span.End()
	return s.serverSvc.ImportServers(ctx, req)
}

func (s *DevToolService) ExportServers(req domain.ServerExportRequest) (domain.ServerExportResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ExportServers")
	defer span.End()
	return s.serverSvc.ExportServers(ctx, req)
}

func (s *DevToolService) RevealServerPassword(id string) (string, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "RevealServerPassword")
	defer span.End()
	return s.serverSvc.RevealServerPassword(ctx, id)
}

// --- System Metrics ---

func (s *DevToolService) GetSystemStats() (domain.SystemStats, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetSystemStats")
	defer span.End()
	return s.systemSvc.GetStats(ctx)
}

func (s *DevToolService) InspectProjectDirectory(dirPath string) (domain.ProjectDirectoryInspection, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "InspectProjectDirectory")
	defer span.End()
	return s.systemSvc.InspectProjectDirectory(ctx, dirPath)
}

func (s *DevToolService) CreateProjectDirectory(dirPath string) (string, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateProjectDirectory")
	defer span.End()
	return s.systemSvc.CreateProjectDirectory(ctx, dirPath)
}

func (s *DevToolService) PickProjectDirectory() (string, error) {
	_, span := telemetry.StartSpan(context.Background(), "bridge", "PickProjectDirectory")
	defer span.End()

	app := application.Get()
	if app == nil || app.Dialog == nil {
		return "", fmt.Errorf("native directory picker is unavailable in headless mode; enter path manually")
	}
	return app.Dialog.OpenFile().
		SetTitle("Select Project Directory").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

// --- Persistent Settings & Configurations ---

func (s *DevToolService) GetAllSettings() (map[string]string, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetAllSettings")
	defer span.End()
	return s.settingsSvc.GetAllSettings(ctx)
}

func (s *DevToolService) GetSetting(key string) (string, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetSetting")
	defer span.End()
	return s.settingsSvc.GetSetting(ctx, key)
}

func (s *DevToolService) SetSetting(key string, value string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "SetSetting")
	defer span.End()
	return s.settingsSvc.SetSetting(ctx, key, value)
}

func (s *DevToolService) GetContainerEngineInfo() (domain.ContainerEngineInfo, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetContainerEngineInfo")
	defer span.End()
	return s.settingsSvc.GetContainerEngineInfo(ctx)
}

func (s *DevToolService) GetTelemetryInfo() (domain.TelemetryInfo, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetTelemetryInfo")
	defer span.End()
	return s.settingsSvc.GetTelemetryInfo(ctx)
}

func (s *DevToolService) GetSystemFonts() ([]string, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetSystemFonts")
	defer span.End()
	return s.settingsSvc.GetSystemFonts(ctx)
}

func (s *DevToolService) GetGeneralSettings() (domain.GeneralSettings, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetGeneralSettings")
	defer span.End()
	return s.settingsSvc.GetGeneralSettings(ctx)
}

func (s *DevToolService) SetAutostart(enabled bool) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "SetAutostart")
	defer span.End()
	return s.settingsSvc.SetAutostart(ctx, enabled)
}

func (s *DevToolService) SetRunInBackground(enabled bool) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "SetRunInBackground")
	defer span.End()
	return s.settingsSvc.SetRunInBackground(ctx, enabled)
}

func (s *DevToolService) SetStartMinimized(enabled bool) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "SetStartMinimized")
	defer span.End()
	return s.settingsSvc.SetStartMinimized(ctx, enabled)
}

// --- Notifications & Alerts ---

func (s *DevToolService) ListNotifications(limit int, unreadOnly bool) ([]domain.Notification, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListNotifications")
	defer span.End()
	return s.notifSvc.ListNotifications(ctx, limit, unreadOnly)
}

func (s *DevToolService) GetUnreadNotificationCount() (int, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetUnreadNotificationCount")
	defer span.End()
	return s.notifSvc.GetUnreadCount(ctx)
}

func (s *DevToolService) MarkNotificationAsRead(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "MarkNotificationAsRead")
	defer span.End()
	return s.notifSvc.MarkAsRead(ctx, id)
}

func (s *DevToolService) MarkAllNotificationsAsRead() error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "MarkAllNotificationsAsRead")
	defer span.End()
	return s.notifSvc.MarkAllAsRead(ctx)
}

func (s *DevToolService) DeleteNotification(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteNotification")
	defer span.End()
	return s.notifSvc.DeleteNotification(ctx, id)
}

func (s *DevToolService) ClearAllNotifications() error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ClearAllNotifications")
	defer span.End()
	return s.notifSvc.ClearAll(ctx)
}

func (s *DevToolService) SendTestNotification(title, message, level, category string) (*domain.Notification, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "SendTestNotification")
	defer span.End()
	return s.notifSvc.Notify(ctx, domain.Notification{
		Title:    title,
		Message:  message,
		Level:    level,
		Category: category,
	})
}

func (s *DevToolService) GetNotificationSettings() (domain.NotificationSettings, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetNotificationSettings")
	defer span.End()
	return s.notifSvc.GetSettings(ctx)
}

func (s *DevToolService) UpdateNotificationSettings(settings domain.NotificationSettings) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "UpdateNotificationSettings")
	defer span.End()
	return s.notifSvc.UpdateSettings(ctx, settings)
}

// --- Managed Global Services (Docker / Podman Containers & UI Proxies) ---

func (s *DevToolService) ListManagedServices() ([]domain.ManagedServiceState, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListManagedServices")
	defer span.End()
	return s.managedSvc.ListManagedServices(ctx)
}

func (s *DevToolService) StartManagedService(id string) (*domain.ManagedServiceState, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "StartManagedService")
	defer span.End()
	return s.managedSvc.StartManagedService(ctx, id)
}

func (s *DevToolService) StopManagedService(id string) (*domain.ManagedServiceState, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "StopManagedService")
	defer span.End()
	return s.managedSvc.StopManagedService(ctx, id)
}

func (s *DevToolService) RestartManagedService(id string) (*domain.ManagedServiceState, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "RestartManagedService")
	defer span.End()
	return s.managedSvc.RestartManagedService(ctx, id)
}

func (s *DevToolService) ResetManagedService(id string) (*domain.ManagedServiceState, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ResetManagedService")
	defer span.End()
	return s.managedSvc.ResetManagedService(ctx, id)
}

func (s *DevToolService) UpdateManagedServiceConfig(cfg domain.ManagedServiceConfig) (*domain.ManagedServiceState, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "UpdateManagedServiceConfig")
	defer span.End()
	return s.managedSvc.UpdateManagedServiceConfig(ctx, cfg)
}

func (s *DevToolService) GetManagedServiceLogs(id string, tail int) ([]domain.ManagedServiceLogLine, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetManagedServiceLogs")
	defer span.End()
	return s.managedSvc.GetManagedServiceLogs(ctx, id, tail)
}

func (s *DevToolService) ExecManagedServiceCommand(id string, command string) (domain.ManagedServiceExecResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ExecManagedServiceCommand")
	defer span.End()
	return s.managedSvc.ExecManagedServiceCommand(ctx, id, command)
}

// --- Sockudo Realtime Control Deck ---

func (s *DevToolService) ListSockudoApps() ([]domain.SockudoApp, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListSockudoApps")
	defer span.End()
	return s.managedSvc.ListSockudoApps(ctx)
}

func (s *DevToolService) CreateSockudoApp(app domain.SockudoApp) (*domain.SockudoApp, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateSockudoApp")
	defer span.End()
	return s.managedSvc.CreateSockudoApp(ctx, app)
}

func (s *DevToolService) UpdateSockudoApp(app domain.SockudoApp) (*domain.SockudoApp, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "UpdateSockudoApp")
	defer span.End()
	return s.managedSvc.UpdateSockudoApp(ctx, app)
}

func (s *DevToolService) DeleteSockudoApp(appID string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteSockudoApp")
	defer span.End()
	return s.managedSvc.DeleteSockudoApp(ctx, appID)
}

func (s *DevToolService) GetSockudoSnapshot(appID string) (domain.SockudoSnapshot, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetSockudoSnapshot")
	defer span.End()
	return s.managedSvc.GetSockudoSnapshot(ctx, appID)
}

func (s *DevToolService) TriggerSockudoEvent(req domain.SockudoTriggerRequest) (domain.SockudoTriggerResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "TriggerSockudoEvent")
	defer span.End()
	return s.managedSvc.TriggerSockudoEvent(ctx, req)
}

func (s *DevToolService) TerminateSockudoUser(appID string, userID string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "TerminateSockudoUser")
	defer span.End()
	return s.managedSvc.TerminateSockudoUser(ctx, appID, userID)
}

// --- Multi-Driver Database Client & Schema Studio ---

func (s *DevToolService) ListDatabaseConnections() ([]domain.DatabaseConnection, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListDatabaseConnections")
	defer span.End()
	return s.dbClientSvc.ListDatabaseConnections(ctx)
}

func (s *DevToolService) SaveDatabaseConnection(conn domain.DatabaseConnection) (*domain.DatabaseConnection, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "SaveDatabaseConnection")
	defer span.End()
	return s.dbClientSvc.SaveDatabaseConnection(ctx, conn)
}

func (s *DevToolService) DeleteDatabaseConnection(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteDatabaseConnection")
	defer span.End()
	return s.dbClientSvc.DeleteDatabaseConnection(ctx, id)
}

func (s *DevToolService) TestDatabaseConnection(conn domain.DatabaseConnection) (domain.DatabaseConnectionTestResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "TestDatabaseConnection")
	defer span.End()
	return s.dbClientSvc.TestDatabaseConnection(ctx, conn)
}

func (s *DevToolService) TestDatabaseSSHTunnel(conn domain.DatabaseConnection) (domain.DatabaseConnectionTestResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "TestDatabaseSSHTunnel")
	defer span.End()
	return s.dbClientSvc.TestDatabaseSSHTunnel(ctx, conn)
}

func (s *DevToolService) TrustSSHHostKey(host string, publicKey string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "TrustSSHHostKey")
	defer span.End()
	return s.dbClientSvc.TrustSSHHostKey(ctx, host, publicKey)
}

func (s *DevToolService) ListDatabases(connID string) ([]string, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListDatabases")
	defer span.End()
	return s.dbClientSvc.ListDatabases(ctx, connID)
}

func (s *DevToolService) ListTables(connID string, database string) ([]domain.DatabaseTableSummary, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListTables")
	defer span.End()
	return s.dbClientSvc.ListTables(ctx, connID, database)
}

func (s *DevToolService) GetTableSchema(connID string, database string, schema string, table string) (domain.DatabaseTableSchema, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetTableSchema")
	defer span.End()
	return s.dbClientSvc.GetTableSchema(ctx, connID, database, schema, table)
}

func (s *DevToolService) FetchTableRecords(req domain.DatabaseRecordsRequest) (domain.DatabaseQueryResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "FetchTableRecords")
	defer span.End()
	return s.dbClientSvc.FetchTableRecords(ctx, req)
}

func (s *DevToolService) ExecuteQuery(req domain.DatabaseQueryRequest) (domain.DatabaseQueryResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ExecuteQuery")
	defer span.End()
	return s.dbClientSvc.ExecuteQuery(ctx, req)
}

func (s *DevToolService) InsertTableRow(req domain.DatabaseRowMutationRequest) (int64, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "InsertTableRow")
	defer span.End()
	return s.dbClientSvc.InsertTableRow(ctx, req)
}

func (s *DevToolService) UpdateTableRow(req domain.DatabaseRowMutationRequest) (int64, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "UpdateTableRow")
	defer span.End()
	return s.dbClientSvc.UpdateTableRow(ctx, req)
}

func (s *DevToolService) DeleteTableRow(req domain.DatabaseRowMutationRequest) (int64, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteTableRow")
	defer span.End()
	return s.dbClientSvc.DeleteTableRow(ctx, req)
}

func (s *DevToolService) ExportDatabase(req domain.DatabaseExportRequest) (domain.DatabaseExportResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ExportDatabase")
	defer span.End()
	return s.dbClientSvc.ExportDatabase(ctx, req)
}

func (s *DevToolService) ImportDatabase(req domain.DatabaseImportRequest) (domain.DatabaseImportResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ImportDatabase")
	defer span.End()
	return s.dbClientSvc.ImportDatabase(ctx, req)
}

// --- Application Updates ---

func (s *DevToolService) GetUpdateSettings() (domain.UpdateSettings, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetUpdateSettings")
	defer span.End()
	return s.updateSvc.GetUpdateSettings(ctx)
}

func (s *DevToolService) UpdateUpdateSettings(cfg domain.UpdateSettings) (domain.UpdateSettings, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "UpdateUpdateSettings")
	defer span.End()
	return s.updateSvc.UpdateUpdateSettings(ctx, cfg)
}

func (s *DevToolService) GetUpdateStatus() (domain.UpdateStatus, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetUpdateStatus")
	defer span.End()
	return s.updateSvc.GetUpdateStatus(ctx)
}

func (s *DevToolService) CheckForUpdates() (domain.UpdateCheckResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CheckForUpdates")
	defer span.End()
	return s.updateSvc.CheckForUpdates(ctx, true)
}

func (s *DevToolService) ApplyUpdate() (domain.UpdateApplyResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ApplyUpdate")
	defer span.End()
	return s.updateSvc.ApplyUpdate(ctx)
}

// --- Interactive SSH Terminal ---

func (s *DevToolService) OpenSSHTerminalSession(req domain.SSHTerminalOpenRequest) (domain.SSHTerminalOpenResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "OpenSSHTerminalSession")
	defer span.End()
	return s.sshTermSvc.OpenSession(ctx, req)
}

func (s *DevToolService) WriteSSHTerminalSession(sessionID string, dataBase64 string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "WriteSSHTerminalSession")
	defer span.End()
	return s.sshTermSvc.WriteSession(ctx, sessionID, dataBase64)
}

func (s *DevToolService) ResizeSSHTerminalSession(sessionID string, cols int, rows int) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ResizeSSHTerminalSession")
	defer span.End()
	return s.sshTermSvc.ResizeSession(ctx, sessionID, cols, rows)
}

func (s *DevToolService) PollSSHTerminalOutput(sessionID string, afterSeq uint64) (domain.SSHTerminalPollResult, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "PollSSHTerminalOutput")
	defer span.End()
	return s.sshTermSvc.PollSessionOutput(ctx, sessionID, afterSeq)
}

func (s *DevToolService) CloseSSHTerminalSession(sessionID string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CloseSSHTerminalSession")
	defer span.End()
	return s.sshTermSvc.CloseSession(ctx, sessionID)
}

func (s *DevToolService) ListSSHTerminalSessions() ([]domain.SSHTerminalSessionInfo, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListSSHTerminalSessions")
	defer span.End()
	return s.sshTermSvc.ListSessions(ctx)
}

// --- Payment: VietQR Local Emulator ---

func (s *DevToolService) GetVietQRServerStatus() (domain.VietQRServerStatus, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "GetVietQRServerStatus")
	defer span.End()
	return s.vietqrSvc.GetServerStatus(ctx)
}

func (s *DevToolService) StartVietQRServer() (domain.VietQRServerStatus, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "StartVietQRServer")
	defer span.End()
	return s.vietqrSvc.StartServer(ctx)
}

func (s *DevToolService) StopVietQRServer() (domain.VietQRServerStatus, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "StopVietQRServer")
	defer span.End()
	return s.vietqrSvc.StopServer(ctx)
}

func (s *DevToolService) UpdateVietQRServerConfig(cfg domain.VietQRServerConfig) (domain.VietQRServerStatus, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "UpdateVietQRServerConfig")
	defer span.End()
	return s.vietqrSvc.UpdateServerConfig(ctx, cfg)
}

func (s *DevToolService) ListVietQRProjects() ([]domain.VietQRProject, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListVietQRProjects")
	defer span.End()
	return s.vietqrSvc.ListProjects(ctx)
}

func (s *DevToolService) CreateVietQRProject(input domain.VietQRProjectInput) (*domain.VietQRProject, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateVietQRProject")
	defer span.End()
	return s.vietqrSvc.CreateProject(ctx, input)
}

func (s *DevToolService) UpdateVietQRProject(input domain.VietQRProjectInput) (*domain.VietQRProject, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "UpdateVietQRProject")
	defer span.End()
	return s.vietqrSvc.UpdateProject(ctx, input)
}

func (s *DevToolService) DeleteVietQRProject(id string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteVietQRProject")
	defer span.End()
	return s.vietqrSvc.DeleteProject(ctx, id)
}

func (s *DevToolService) RotateVietQRProjectCredentials(id string) (*domain.VietQRProject, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "RotateVietQRProjectCredentials")
	defer span.End()
	return s.vietqrSvc.RotateProjectCredentials(ctx, id)
}

func (s *DevToolService) ListVietQRTransactions(filter domain.VietQRTransactionFilter) (domain.VietQRTransactionPage, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListVietQRTransactions")
	defer span.End()
	return s.vietqrSvc.ListTransactions(ctx, filter)
}

func (s *DevToolService) CreateVietQRManualTransaction(input domain.VietQRCreateTxInput) (*domain.VietQRTransaction, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CreateVietQRManualTransaction")
	defer span.End()
	return s.vietqrSvc.CreateManualTransaction(ctx, input)
}

func (s *DevToolService) MarkVietQRTransactionPaid(txID string, triggerCallback bool) (*domain.VietQRTransaction, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "MarkVietQRTransactionPaid")
	defer span.End()
	return s.vietqrSvc.MarkTransactionPaid(ctx, txID, triggerCallback)
}

func (s *DevToolService) RetryVietQRTransactionCallback(txID string) (*domain.VietQRTransaction, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "RetryVietQRTransactionCallback")
	defer span.End()
	return s.vietqrSvc.RetryTransactionCallback(ctx, txID)
}

func (s *DevToolService) CancelVietQRTransaction(txID string) (*domain.VietQRTransaction, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "CancelVietQRTransaction")
	defer span.End()
	return s.vietqrSvc.CancelTransaction(ctx, txID)
}

func (s *DevToolService) DeleteVietQRTransaction(txID string) error {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "DeleteVietQRTransaction")
	defer span.End()
	return s.vietqrSvc.DeleteTransaction(ctx, txID)
}

func (s *DevToolService) ListSupportedVietQRBanks() ([]domain.VietQRBankInfo, error) {
	ctx, span := telemetry.StartSpan(context.Background(), "bridge", "ListSupportedVietQRBanks")
	defer span.End()
	return s.vietqrSvc.ListSupportedBanks(ctx)
}
