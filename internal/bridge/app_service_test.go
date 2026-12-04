package bridge_test

import (
	"context"
	"testing"

	"devtool/internal/bridge"
	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
	mocksvc "devtool/mocks/service"
	"github.com/stretchr/testify/mock"
)

func TestDevToolBridgeService_FullWorkflow(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)

	agentSvc := service.NewAgentService(repo)
	devopsSvc := service.NewDevOpsService(repo)
	domainSvc := service.NewDomainService(repo)
	dsnSvc := service.NewDSNService(repo)
	serverSvc := service.NewServerService(repo)
	systemSvc := service.NewSystemService()
	settingsSvc := service.NewSettingsServiceWithDetectors(
		repo,
		service.NewSystemFontDetector(),
		mockDetector(t),
	)
	stubRunner := mocksvc.NewMockContainerRunner(t)
	stubRunner.On("Inspect", mock.Anything, mock.Anything, mock.Anything).Maybe().Return(service.ContainerInspectInfo{
		Exists: false,
		Status: "not_created",
		Uptime: "stopped",
	}, nil)
	managedSvc := service.NewManagedServiceServiceWithRunner(repo, settingsSvc, stubRunner)
	defer func() { _ = managedSvc.ShutdownProxies(context.Background()) }()
	dbClientSvc := service.NewDatabaseClientService(repo)
	defer func() { _ = dbClientSvc.CloseAll(context.Background()) }()

	mockNotifier := service.NewMockDesktopNotifier()
	notifSvc := service.NewNotificationService(repo, repo, mockNotifier, nil)
	updateSvc := service.NewUpdateService(repo, notifSvc, nil)
	sshTermSvc := service.NewSSHTerminalService(repo, nil)
	defer func() { _ = sshTermSvc.CloseAll(context.Background()) }()
	vietqrSvc := service.NewVietQRService(repo, repo, nil)
	defer func() { _ = vietqrSvc.Shutdown(context.Background()) }()

	bridgeSvc := bridge.NewDevToolService(
		agentSvc,
		devopsSvc,
		domainSvc,
		dsnSvc,
		serverSvc,
		systemSvc,
		settingsSvc,
		notifSvc,
		managedSvc,
		dbClientSvc,
		updateSvc,
		sshTermSvc,
		vietqrSvc,
	)

	// 1. Agents RPC
	agent, err := bridgeSvc.CreateAgent(domain.Agent{
		Name:    "Bridge Test Agent",
		Type:    "antigravity",
		Command: "antigravity",
		WorkDir: "/tmp",
	})
	if err != nil || agent == nil {
		t.Fatalf("failed to create agent via bridge: %v", err)
	}

	agents, err := bridgeSvc.ListAgents()
	if err != nil || len(agents) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(agents))
	}

	err = bridgeSvc.StartAgent(agent.ID)
	if err != nil {
		t.Fatalf("failed to start agent: %v", err)
	}

	err = bridgeSvc.StopAgent(agent.ID)
	if err != nil {
		t.Fatalf("failed to stop agent: %v", err)
	}

	err = bridgeSvc.DeleteAgent(agent.ID)
	if err != nil {
		t.Fatalf("failed to delete agent: %v", err)
	}

	// 2. DevOps RPC
	svc, err := bridgeSvc.CreateService(domain.ServiceItem{
		Name:      "Test Redis",
		Type:      "docker",
		Port:      6379,
		TargetURL: "localhost:6379",
	})
	if err != nil || svc == nil {
		t.Fatalf("failed to create service: %v", err)
	}

	err = bridgeSvc.ToggleService(svc.ID)
	if err != nil {
		t.Fatalf("failed to toggle service: %v", err)
	}

	err = bridgeSvc.DeleteService(svc.ID)
	if err != nil {
		t.Fatalf("failed to delete service: %v", err)
	}

	// 3. Domains RPC
	dom, err := bridgeSvc.CreateDomain(domain.DomainItem{
		DomainName: "devtool.internal",
		TargetIP:   "127.0.0.1",
		Provider:   "local",
		SSLEnabled: false,
	})
	if err != nil || dom == nil {
		t.Fatalf("failed to create domain: %v", err)
	}

	err = bridgeSvc.DeleteDomain(dom.ID)
	if err != nil {
		t.Fatalf("failed to delete domain: %v", err)
	}

	// 4. DSN RPC
	dsn, err := bridgeSvc.CreateDSN(domain.DSNRecord{
		Name:        "Redis Test DSN",
		ServiceType: "redis",
		RawDSN:      "redis://127.0.0.1:6379/0",
		Environment: "local",
	})
	if err != nil || dsn == nil {
		t.Fatalf("failed to create dsn: %v", err)
	}

	err = bridgeSvc.DeleteDSN(dsn.ID)
	if err != nil {
		t.Fatalf("failed to delete dsn: %v", err)
	}

	// 5. Server RPC
	srv, err := bridgeSvc.CreateServer(domain.ServerItem{
		Name:     "Local Host",
		Host:     "127.0.0.1",
		Port:     22,
		User:     "root",
		AuthType: "ssh_key",
	})
	if err != nil || srv == nil {
		t.Fatalf("failed to create server: %v", err)
	}

	_, _ = bridgeSvc.PingServer(srv.ID)

	err = bridgeSvc.DeleteServer(srv.ID)
	if err != nil {
		t.Fatalf("failed to delete server: %v", err)
	}

	// 6. System Stats RPC
	stats, err := bridgeSvc.GetSystemStats()
	if err != nil || stats.OS == "" {
		t.Fatalf("failed to get system stats: %v", err)
	}

	// 7. Settings & Config RPC
	err = bridgeSvc.SetSetting("theme", "dracula")
	if err != nil {
		t.Fatalf("failed to set setting: %v", err)
	}
	err = bridgeSvc.SetSetting("font_size", "14px")
	if err != nil {
		t.Fatalf("failed to set setting: %v", err)
	}
	err = bridgeSvc.SetSetting("container_engine", "auto")
	if err != nil {
		t.Fatalf("failed to set setting: %v", err)
	}

	val, err := bridgeSvc.GetSetting("theme")
	if err != nil || val != "dracula" {
		t.Fatalf("expected 'dracula', got '%s', err: %v", val, err)
	}

	allSettings, err := bridgeSvc.GetAllSettings()
	if err != nil || len(allSettings) < 3 {
		t.Fatalf("expected at least 3 settings, got %d, err: %v", len(allSettings), err)
	}

	engineInfo, err := bridgeSvc.GetContainerEngineInfo()
	if err != nil || engineInfo.SelectedEngine != "auto" {
		t.Fatalf("failed to get container engine info: %+v, err: %v", engineInfo, err)
	}

	telInfo, err := bridgeSvc.GetTelemetryInfo()
	if err != nil {
		t.Fatalf("failed to get telemetry info: %v", err)
	}
	if telInfo.IsProductionBuild {
		t.Logf("Running in production build mode: telemetry permanently disabled")
	} else {
		t.Logf("Running in development mode: telemetry configurable")
	}

	fonts, err := bridgeSvc.GetSystemFonts()
	if err != nil || len(fonts) == 0 {
		t.Fatalf("expected non-empty system fonts list, got %d, err: %v", len(fonts), err)
	}

	// 8. General Settings (Autostart, Run in background, Start minimized)
	genSettings, err := bridgeSvc.GetGeneralSettings()
	if err != nil {
		t.Fatalf("failed to get general settings: %v", err)
	}
	if !genSettings.RunInBackground {
		t.Fatalf("expected default RunInBackground=true, got %v", genSettings.RunInBackground)
	}

	err = bridgeSvc.SetAutostart(true)
	if err != nil {
		t.Fatalf("failed to set autostart: %v", err)
	}
	err = bridgeSvc.SetRunInBackground(true)
	if err != nil {
		t.Fatalf("failed to set run in background: %v", err)
	}
	err = bridgeSvc.SetStartMinimized(true)
	if err != nil {
		t.Fatalf("failed to set start minimized: %v", err)
	}

	updatedGen, err := bridgeSvc.GetGeneralSettings()
	if err != nil {
		t.Fatalf("failed to get updated general settings: %v", err)
	}
	if !updatedGen.RunInBackground || !updatedGen.StartMinimized {
		t.Fatalf("expected RunInBackground=true, StartMinimized=true, got %+v", updatedGen)
	}

	// 9. Notification RPCs
	notif, err := bridgeSvc.SendTestNotification("Test Title", "Test Message", "info", "system")
	if err != nil || notif == nil {
		t.Fatalf("failed to send test notification: %v", err)
	}

	count, err := bridgeSvc.GetUnreadNotificationCount()
	if err != nil || count != 1 {
		t.Fatalf("expected 1 unread notification, got %d, err: %v", count, err)
	}

	list, err := bridgeSvc.ListNotifications(10, false)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 notification in list, got %d, err: %v", len(list), err)
	}

	err = bridgeSvc.MarkNotificationAsRead(notif.ID)
	if err != nil {
		t.Fatalf("failed to mark notification as read: %v", err)
	}

	notifCfg, err := bridgeSvc.GetNotificationSettings()
	if err != nil {
		t.Fatalf("failed to get notification settings: %v", err)
	}
	notifCfg.SoundEnabled = false
	err = bridgeSvc.UpdateNotificationSettings(notifCfg)
	if err != nil {
		t.Fatalf("failed to update notification settings: %v", err)
	}

	err = bridgeSvc.ClearAllNotifications()
	if err != nil {
		t.Fatalf("failed to clear all notifications: %v", err)
	}

	// 10. Managed Services RPC (with stub runner)
	managedList, err := bridgeSvc.ListManagedServices()
	if err != nil || len(managedList) != 13 {
		t.Fatalf("expected 13 managed services, got %d, err: %v", len(managedList), err)
	}
}

func mockDetector(t *testing.T) service.ContainerEngineDetector {
	t.Helper()
	det := mocksvc.NewMockContainerEngineDetector(t)
	det.On("Detect", mock.Anything).Maybe().Return(true, "Docker version 29.7.2", true, "podman version 5.7.0")
	return det
}
