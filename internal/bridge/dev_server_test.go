package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"devtool/internal/domain"
	mocksvc "devtool/mocks/service"
	"github.com/stretchr/testify/mock"
)

func TestDevBridgeServer_ServeHTTP(t *testing.T) {
	// Setup mocks
	mockAgentSvc := mocksvc.NewMockAgentService(t)
	mockDevOpsSvc := mocksvc.NewMockDevOpsService(t)
	mockDomainSvc := mocksvc.NewMockDomainService(t)
	mockDSNSvc := mocksvc.NewMockDSNService(t)
	mockServerSvc := mocksvc.NewMockServerService(t)
	mockSystemSvc := mocksvc.NewMockSystemService(t)
	mockSettingsSvc := mocksvc.NewMockSettingsService(t)
	mockManagedSvc := mocksvc.NewMockManagedServiceService(t)
	mockDBClientSvc := mocksvc.NewMockDatabaseClientService(t)
	mockUpdateSvc := mocksvc.NewMockUpdateService(t)
	mockSSHTermSvc := mocksvc.NewMockSSHTerminalService(t)

	// Mock expectations
	expectedEngine := domain.ContainerEngineInfo{
		SelectedEngine: "podman",
		ActiveEngine:   "podman",
		PodmanFound:    true,
		DockerFound:    true,
		PodmanVersion:  "podman version 5.7.0",
		DockerVersion:  "Docker version 29.7.2",
	}
	mockSettingsSvc.On("GetContainerEngineInfo", mock.Anything).Return(expectedEngine, nil).Once()

	expectedGeneral := domain.GeneralSettings{
		AutostartEnabled: false,
		RunInBackground:  true,
		StartMinimized:   false,
	}
	mockSettingsSvc.On("GetGeneralSettings", mock.Anything).Return(expectedGeneral, nil).Once()

	mockManagedSvc.On("ListManagedServices", mock.Anything).Return([]domain.ManagedServiceState{
		{
			Config: domain.ManagedServiceConfig{
				ID:            "global-meilisearch",
				Name:          "Meilisearch",
				ContainerName: "devtool-meilisearch",
			},
			Engine:        "podman",
			Running:       true,
			Status:        "running",
			Endpoint:      ":7700",
			ProxyWebUIURL: "http://127.0.0.1:45123",
		},
	}, nil).Once()

	mockManagedSvc.On("StartManagedService", mock.Anything, "global-meilisearch").Return(&domain.ManagedServiceState{
		Config: domain.ManagedServiceConfig{
			ID:            "global-meilisearch",
			Name:          "Meilisearch",
			ContainerName: "devtool-meilisearch",
		},
		Engine:   "podman",
		Running:  true,
		Status:   "running",
		Endpoint: ":7700",
	}, nil).Once()

	mockManagedSvc.On("GetSockudoSnapshot", mock.Anything, "").Return(domain.SockudoSnapshot{
		Healthy:           true,
		HealthMessage:     "OK",
		AppID:             "app-id",
		AppKey:            "app-key",
		ActiveConnections: 3,
	}, nil).Once()

	mockManagedSvc.On("ListSockudoApps", mock.Anything).Return([]domain.SockudoApp{
		{
			ID:      "app-id",
			Name:    "Default App",
			Key:     "app-key",
			Secret:  "app-secret",
			Enabled: true,
		},
	}, nil).Once()

	mockManagedSvc.On("CreateSockudoApp", mock.Anything, mock.MatchedBy(func(a domain.SockudoApp) bool {
		return a.ID == "shop-rt" && a.Key == "shop-key-01"
	})).Return(&domain.SockudoApp{
		ID:      "shop-rt",
		Name:    "Shop RT",
		Key:     "shop-key-01",
		Secret:  "shop-secret-01",
		Enabled: true,
	}, nil).Once()

	mockManagedSvc.On("UpdateSockudoApp", mock.Anything, mock.MatchedBy(func(a domain.SockudoApp) bool {
		return a.ID == "shop-rt" && a.Name == "Shop Edited"
	})).Return(&domain.SockudoApp{
		ID:      "shop-rt",
		Name:    "Shop Edited",
		Key:     "shop-key-01",
		Secret:  "shop-secret-01",
		Enabled: true,
	}, nil).Once()

	mockManagedSvc.On("DeleteSockudoApp", mock.Anything, "shop-rt").Return(nil).Once()

	mockManagedSvc.On("TriggerSockudoEvent", mock.Anything, domain.SockudoTriggerRequest{
		Channel: "orders.live",
		Event:   "order.created",
		Data:    `{"id":1}`,
	}).Return(domain.SockudoTriggerResult{
		StatusCode:   http.StatusOK,
		ResponseBody: "{}",
		DurationMs:   4,
	}, nil).Once()

	mockSystemSvc.On("InspectProjectDirectory", mock.Anything, "/tmp/demo").Return(domain.ProjectDirectoryInspection{
		Path:          "/tmp/demo",
		FolderName:    "demo",
		Name:          "demo",
		Code:          "DE",
		Domain:        "demo.devtool.test",
		UseHTTPS:      false,
		Branch:        "main",
		Runtime:       "Go 1.27",
		HasConfigFile: true,
	}, nil).Once()
	mockSystemSvc.On("CreateProjectDirectory", mock.Anything, "~/workspace/demo").Return("/home/dev/workspace/demo", nil).Once()
	mockManagedSvc.On("ResetManagedService", mock.Anything, "global-grafana").Return(&domain.ManagedServiceState{
		Config:   domain.ManagedServiceConfig{ID: "global-grafana", Name: "Grafana", ContainerName: "devtool-grafana"},
		Running:  true,
		Status:   "running",
		Endpoint: ":3000",
	}, nil).Once()

	mockDBClientSvc.On("ListDatabaseConnections", mock.Anything).Return([]domain.DatabaseConnection{
		{ID: "db-1", Name: "Prod PG", Driver: domain.DBDriverPostgres, Host: "10.0.0.5", Port: 5432, SSHEnabled: true},
	}, nil).Once()

	mockDBClientSvc.On("SaveDatabaseConnection", mock.Anything, mock.MatchedBy(func(c domain.DatabaseConnection) bool {
		return c.Name == "Local SQLite" && c.Driver == domain.DBDriverSQLite
	})).Return(&domain.DatabaseConnection{
		ID:       "db-2",
		Name:     "Local SQLite",
		Driver:   domain.DBDriverSQLite,
		FilePath: "/tmp/local.db",
	}, nil).Once()

	mockDBClientSvc.On("ExecuteQuery", mock.Anything, mock.MatchedBy(func(r domain.DatabaseQueryRequest) bool {
		return r.ConnectionID == "db-1" && r.SQL == "SELECT 1"
	})).Return(domain.DatabaseQueryResult{
		Columns:     []string{"?column?"},
		Rows:        [][]any{{int64(1)}},
		TotalRows:   1,
		IsResultSet: true,
	}, nil).Once()

	mockDBClientSvc.On("TestDatabaseSSHTunnel", mock.Anything, mock.MatchedBy(func(c domain.DatabaseConnection) bool {
		return c.SSHHost == "bastion.prod.io" && c.SSHEnabled
	})).Return(domain.DatabaseConnectionTestResult{
		Connected:     true,
		ServerVersion: "SSH-2.0-OpenSSH_9.6p1",
		LatencyMs:     8,
		TunnelActive:  true,
		Message:       "SSH authenticated & target 10.0.0.5:5432 reachable via tunnel",
		Logs:          []string{"[+0ms] [ssh] Dialing TCP bastion.prod.io:22..."},
	}, nil).Once()

	mockDBClientSvc.On("TrustSSHHostKey", mock.Anything, "[bastion.prod.io]:22", "ssh-ed25519 AAAA").Return(nil).Once()

	mockUpdateSvc.On("GetUpdateSettings", mock.Anything).Return(domain.UpdateSettings{
		AutoCheck:          true,
		AutoUpdate:         false,
		CheckIntervalHours: 6,
		IncludePrerelease:  false,
	}, nil).Once()
	mockUpdateSvc.On("UpdateUpdateSettings", mock.Anything, mock.MatchedBy(func(c domain.UpdateSettings) bool {
		return c.AutoCheck && c.AutoUpdate && c.CheckIntervalHours == 12
	})).Return(domain.UpdateSettings{
		AutoCheck:          true,
		AutoUpdate:         true,
		CheckIntervalHours: 12,
		IncludePrerelease:  false,
	}, nil).Once()
	mockUpdateSvc.On("CheckForUpdates", mock.Anything, true).Return(domain.UpdateCheckResult{
		CurrentVersion:  "0.1.0",
		LatestVersion:   "0.2.0",
		UpdateAvailable: true,
	}, nil).Once()

	mockServerSvc.On("PreviewImportServers", mock.Anything, mock.MatchedBy(func(r domain.ServerImportPreviewRequest) bool {
		return r.Format == "auto" && r.Content != ""
	})).Return(domain.ServerImportPreviewResult{
		DetectedFormat: "ssh_config",
		Candidates: []domain.ImportedServerCandidate{
			{Name: "edge-1", Host: "203.0.113.10", Port: 22, User: "ubuntu", AuthType: "ssh_key", SourceFormat: "ssh_config"},
		},
	}, nil).Once()
	mockServerSvc.On("ImportServers", mock.Anything, mock.MatchedBy(func(r domain.ServerImportRequest) bool {
		return len(r.Items) == 1 && r.SkipDuplicates
	})).Return(domain.ServerImportResult{
		ImportedCount: 1,
		Imported: []domain.ServerItem{
			{ID: "srv_1", Name: "edge-1", Host: "203.0.113.10", Port: 22, User: "ubuntu"},
		},
	}, nil).Once()
	mockServerSvc.On("CreateServer", mock.Anything, mock.MatchedBy(func(s domain.ServerItem) bool {
		return s.Name == "pw-vps" && s.AuthType == string(domain.ServerAuthPassword) && s.CreatedAt.IsZero()
	})).Return(&domain.ServerItem{
		ID:          "srv_pw_1",
		Name:        "pw-vps",
		Host:        "203.0.113.50",
		Port:        22,
		User:        "root",
		AuthType:    string(domain.ServerAuthPassword),
		HasPassword: true,
	}, nil).Once()
	mockServerSvc.On("RevealServerPassword", mock.Anything, "srv_pw_1").Return("s3cr3t-pw", nil).Once()

	mockSSHTermSvc.On("OpenSession", mock.Anything, mock.MatchedBy(func(r domain.SSHTerminalOpenRequest) bool {
		return r.ServerID == "srv_pw_1" && r.Cols == 120 && r.Rows == 32
	})).Return(domain.SSHTerminalOpenResult{
		SessionID:  "term_1",
		ServerID:   "srv_pw_1",
		ServerName: "pw-vps",
		Host:       "203.0.113.50",
		Port:       22,
		User:       "root",
		Status:     domain.SSHTerminalStatusConnected,
	}, nil).Once()
	mockSSHTermSvc.On("WriteSession", mock.Anything, "term_1", "bHMK").Return(nil).Once()
	mockSSHTermSvc.On("ResizeSession", mock.Anything, "term_1", 140, 40).Return(nil).Once()
	mockSSHTermSvc.On("PollSessionOutput", mock.Anything, "term_1", uint64(0)).Return(domain.SSHTerminalPollResult{
		SessionID: "term_1",
		Status:    domain.SSHTerminalStatusConnected,
		Chunks:    []domain.SSHTerminalOutputChunk{{SessionID: "term_1", Seq: 1, DataBase64: "b2sK"}},
		NextSeq:   1,
	}, nil).Once()
	mockSSHTermSvc.On("ListSessions", mock.Anything).Return([]domain.SSHTerminalSessionInfo{
		{SessionID: "term_1", ServerID: "srv_pw_1", ServerName: "pw-vps", Status: domain.SSHTerminalStatusConnected},
	}, nil).Once()
	mockSSHTermSvc.On("CloseSession", mock.Anything, "term_1").Return(nil).Once()
	mockServerSvc.On("ExportServers", mock.Anything, mock.MatchedBy(func(r domain.ServerExportRequest) bool {
		return r.Format == domain.ServerImportFormatSSHConfig
	})).Return(domain.ServerExportResult{
		Format:      domain.ServerImportFormatSSHConfig,
		Filename:    "devtool-ssh-config.conf",
		ContentType: "text/plain;charset=utf-8",
		Content:     "Host edge-1\n  HostName 203.0.113.10\n",
		ServerCount: 1,
	}, nil).Once()

	mockVietQRSvc := mocksvc.NewMockVietQRService(t)

	b := NewDevToolService(
		mockAgentSvc,
		mockDevOpsSvc,
		mockDomainSvc,
		mockDSNSvc,
		mockServerSvc,
		mockSystemSvc,
		mockSettingsSvc,
		nil,
		mockManagedSvc,
		mockDBClientSvc,
		mockUpdateSvc,
		mockSSHTermSvc,
		mockVietQRSvc,
	)

	server := NewDevBridgeServer(b)

	// 1. Test CORS preflight (OPTIONS) with allowed origin
	reqOptions := httptest.NewRequest(http.MethodOptions, "/wails/runtime", nil)
	reqOptions.Host = "127.0.0.1:9246"
	reqOptions.Header.Set("Origin", "http://localhost:9245")
	recOptions := httptest.NewRecorder()
	server.ServeHTTP(recOptions, reqOptions)
	if recOptions.Code != http.StatusOK {
		t.Fatalf("expected status 200 for OPTIONS, got %d", recOptions.Code)
	}
	if recOptions.Header().Get("Access-Control-Allow-Origin") != "http://localhost:9245" {
		t.Fatalf("expected Access-Control-Allow-Origin to be http://localhost:9245, got %s", recOptions.Header().Get("Access-Control-Allow-Origin"))
	}

	// 1b. Test CORS rejection with forbidden origin
	reqBadOrigin := httptest.NewRequest(http.MethodOptions, "/wails/runtime", nil)
	reqBadOrigin.Host = "127.0.0.1:9246"
	reqBadOrigin.Header.Set("Origin", "http://malicious-website.com")
	recBadOrigin := httptest.NewRecorder()
	server.ServeHTTP(recBadOrigin, reqBadOrigin)
	if recBadOrigin.Code != http.StatusForbidden {
		t.Fatalf("expected status 403 for forbidden origin, got %d", recBadOrigin.Code)
	}

	// 1c. Test DNS Rebinding rejection with forbidden host
	reqBadHost := httptest.NewRequest(http.MethodGet, "/wails/custom.js", nil)
	reqBadHost.Host = "evil-domain.com:9246"
	recBadHost := httptest.NewRecorder()
	server.ServeHTTP(recBadHost, reqBadHost)
	if recBadHost.Code != http.StatusForbidden {
		t.Fatalf("expected status 403 for forbidden host, got %d", recBadHost.Code)
	}

	// 2. Test /wails/custom.js
	reqCustom := httptest.NewRequest(http.MethodGet, "/wails/custom.js", nil)
	reqCustom.Host = "127.0.0.1:9246"
	recCustom := httptest.NewRecorder()
	server.ServeHTTP(recCustom, reqCustom)
	if recCustom.Code != http.StatusOK {
		t.Fatalf("expected status 200 for /wails/custom.js, got %d", recCustom.Code)
	}

	// 3. Test /wails/runtime with MethodGetContainerEngineInfo
	rpcBody := wailsRPCRequest{
		Object: 0,
		Method: 0,
	}
	rpcBody.Args.CallID = "test-1"
	rpcBody.Args.MethodID = MethodGetContainerEngineInfo
	rpcBody.Args.Args = json.RawMessage("[]")

	bodyBytes, _ := json.Marshal(rpcBody)
	reqRuntime := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqRuntime.Host = "127.0.0.1:9246"
	reqRuntime.Header.Set("Content-Type", "application/json")
	recRuntime := httptest.NewRecorder()

	server.ServeHTTP(recRuntime, reqRuntime)
	if recRuntime.Code != http.StatusOK {
		t.Fatalf("expected status 200 for runtime call, got %d: %s", recRuntime.Code, recRuntime.Body.String())
	}

	var resEngine domain.ContainerEngineInfo
	if err := json.Unmarshal(recRuntime.Body.Bytes(), &resEngine); err != nil {
		t.Fatalf("failed to unmarshal engine response: %v", err)
	}
	if resEngine.ActiveEngine != "podman" || !resEngine.PodmanFound {
		t.Fatalf("unexpected engine response: %+v", resEngine)
	}

	// 4. Test /wails/runtime with MethodGetGeneralSettings
	rpcBody.Args.CallID = "test-2"
	rpcBody.Args.MethodID = MethodGetGeneralSettings
	bodyBytes, _ = json.Marshal(rpcBody)

	reqGen := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqGen.Host = "127.0.0.1:9246"
	reqGen.Header.Set("Content-Type", "application/json")
	recGen := httptest.NewRecorder()

	server.ServeHTTP(recGen, reqGen)
	if recGen.Code != http.StatusOK {
		t.Fatalf("expected status 200 for general settings, got %d", recGen.Code)
	}

	var resGen domain.GeneralSettings
	if err := json.Unmarshal(recGen.Body.Bytes(), &resGen); err != nil {
		t.Fatalf("failed to unmarshal general settings: %v", err)
	}
	if !resGen.RunInBackground {
		t.Fatalf("unexpected general settings response: %+v", resGen)
	}

	// 5. Test /wails/runtime with MethodListManagedServices
	rpcBody.Args.CallID = "test-3"
	rpcBody.Args.MethodID = MethodListManagedServices
	rpcBody.Args.Args = json.RawMessage("[]")
	bodyBytes, _ = json.Marshal(rpcBody)
	reqListManaged := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqListManaged.Host = "127.0.0.1:9246"
	reqListManaged.Header.Set("Content-Type", "application/json")
	recListManaged := httptest.NewRecorder()
	server.ServeHTTP(recListManaged, reqListManaged)
	if recListManaged.Code != http.StatusOK {
		t.Fatalf("expected status 200 for ListManagedServices, got %d: %s", recListManaged.Code, recListManaged.Body.String())
	}
	var resManaged []domain.ManagedServiceState
	if err := json.Unmarshal(recListManaged.Body.Bytes(), &resManaged); err != nil || len(resManaged) != 1 || resManaged[0].ProxyWebUIURL != "http://127.0.0.1:45123" {
		t.Fatalf("unexpected ListManagedServices response: %+v err=%v", resManaged, err)
	}

	// 6. Test /wails/runtime with MethodStartManagedService
	rpcBody.Args.CallID = "test-4"
	rpcBody.Args.MethodID = MethodStartManagedService
	rpcBody.Args.Args = json.RawMessage(`["global-meilisearch"]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqStartManaged := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqStartManaged.Host = "127.0.0.1:9246"
	reqStartManaged.Header.Set("Content-Type", "application/json")
	recStartManaged := httptest.NewRecorder()
	server.ServeHTTP(recStartManaged, reqStartManaged)
	if recStartManaged.Code != http.StatusOK {
		t.Fatalf("expected status 200 for StartManagedService, got %d: %s", recStartManaged.Code, recStartManaged.Body.String())
	}

	// 7. Test /wails/runtime with MethodGetSockudoSnapshot
	rpcBody.Args.CallID = "test-5"
	rpcBody.Args.MethodID = MethodGetSockudoSnapshot
	rpcBody.Args.Args = json.RawMessage("[]")
	bodyBytes, _ = json.Marshal(rpcBody)
	reqSockudoSnap := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqSockudoSnap.Host = "127.0.0.1:9246"
	reqSockudoSnap.Header.Set("Content-Type", "application/json")
	recSockudoSnap := httptest.NewRecorder()
	server.ServeHTTP(recSockudoSnap, reqSockudoSnap)
	if recSockudoSnap.Code != http.StatusOK {
		t.Fatalf("expected status 200 for GetSockudoSnapshot, got %d: %s", recSockudoSnap.Code, recSockudoSnap.Body.String())
	}
	var resSnap domain.SockudoSnapshot
	if err := json.Unmarshal(recSockudoSnap.Body.Bytes(), &resSnap); err != nil || !resSnap.Healthy || resSnap.ActiveConnections != 3 {
		t.Fatalf("unexpected GetSockudoSnapshot response: %+v err=%v", resSnap, err)
	}

	// 8. Test /wails/runtime with MethodTriggerSockudoEvent
	rpcBody.Args.CallID = "test-6"
	rpcBody.Args.MethodID = MethodTriggerSockudoEvent
	rpcBody.Args.Args = json.RawMessage(`[{"channel":"orders.live","event":"order.created","data":"{\"id\":1}"}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqTrigger := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqTrigger.Host = "127.0.0.1:9246"
	reqTrigger.Header.Set("Content-Type", "application/json")
	recTrigger := httptest.NewRecorder()
	server.ServeHTTP(recTrigger, reqTrigger)
	if recTrigger.Code != http.StatusOK {
		t.Fatalf("expected status 200 for TriggerSockudoEvent, got %d: %s", recTrigger.Code, recTrigger.Body.String())
	}

	// 9. Test /wails/runtime with Sockudo App CRUD methods
	rpcBody.Args.CallID = "test-7"
	rpcBody.Args.MethodID = MethodListSockudoApps
	rpcBody.Args.Args = json.RawMessage("[]")
	bodyBytes, _ = json.Marshal(rpcBody)
	reqListApps := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqListApps.Host = "127.0.0.1:9246"
	reqListApps.Header.Set("Content-Type", "application/json")
	recListApps := httptest.NewRecorder()
	server.ServeHTTP(recListApps, reqListApps)
	if recListApps.Code != http.StatusOK {
		t.Fatalf("expected status 200 for ListSockudoApps, got %d: %s", recListApps.Code, recListApps.Body.String())
	}

	rpcBody.Args.CallID = "test-8"
	rpcBody.Args.MethodID = MethodCreateSockudoApp
	rpcBody.Args.Args = json.RawMessage(`[{"id":"shop-rt","name":"Shop RT","key":"shop-key-01","secret":"shop-secret-01","enabled":true}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqCreateApp := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqCreateApp.Host = "127.0.0.1:9246"
	reqCreateApp.Header.Set("Content-Type", "application/json")
	recCreateApp := httptest.NewRecorder()
	server.ServeHTTP(recCreateApp, reqCreateApp)
	if recCreateApp.Code != http.StatusOK {
		t.Fatalf("expected status 200 for CreateSockudoApp, got %d: %s", recCreateApp.Code, recCreateApp.Body.String())
	}

	rpcBody.Args.CallID = "test-9"
	rpcBody.Args.MethodID = MethodUpdateSockudoApp
	rpcBody.Args.Args = json.RawMessage(`[{"id":"shop-rt","name":"Shop Edited","key":"shop-key-01","secret":"shop-secret-01","enabled":true}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqUpdateApp := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqUpdateApp.Host = "127.0.0.1:9246"
	reqUpdateApp.Header.Set("Content-Type", "application/json")
	recUpdateApp := httptest.NewRecorder()
	server.ServeHTTP(recUpdateApp, reqUpdateApp)
	if recUpdateApp.Code != http.StatusOK {
		t.Fatalf("expected status 200 for UpdateSockudoApp, got %d: %s", recUpdateApp.Code, recUpdateApp.Body.String())
	}

	rpcBody.Args.CallID = "test-10"
	rpcBody.Args.MethodID = MethodDeleteSockudoApp
	rpcBody.Args.Args = json.RawMessage(`["shop-rt"]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqDeleteApp := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqDeleteApp.Host = "127.0.0.1:9246"
	reqDeleteApp.Header.Set("Content-Type", "application/json")
	recDeleteApp := httptest.NewRecorder()
	server.ServeHTTP(recDeleteApp, reqDeleteApp)
	if recDeleteApp.Code != http.StatusOK {
		t.Fatalf("expected status 200 for DeleteSockudoApp, got %d: %s", recDeleteApp.Code, recDeleteApp.Body.String())
	}

	// 10. Test /wails/runtime with Database Client methods
	rpcBody.Args.CallID = "test-11"
	rpcBody.Args.MethodID = MethodListDatabaseConnections
	rpcBody.Args.Args = json.RawMessage("[]")
	bodyBytes, _ = json.Marshal(rpcBody)
	reqListDB := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqListDB.Host = "127.0.0.1:9246"
	reqListDB.Header.Set("Content-Type", "application/json")
	recListDB := httptest.NewRecorder()
	server.ServeHTTP(recListDB, reqListDB)
	if recListDB.Code != http.StatusOK {
		t.Fatalf("expected status 200 for ListDatabaseConnections, got %d: %s", recListDB.Code, recListDB.Body.String())
	}

	rpcBody.Args.CallID = "test-12"
	rpcBody.Args.MethodID = MethodSaveDatabaseConnection
	rpcBody.Args.Args = json.RawMessage(`[{"name":"Local SQLite","driver":"sqlite","file_path":"/tmp/local.db"}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqSaveDB := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqSaveDB.Host = "127.0.0.1:9246"
	reqSaveDB.Header.Set("Content-Type", "application/json")
	recSaveDB := httptest.NewRecorder()
	server.ServeHTTP(recSaveDB, reqSaveDB)
	if recSaveDB.Code != http.StatusOK {
		t.Fatalf("expected status 200 for SaveDatabaseConnection, got %d: %s", recSaveDB.Code, recSaveDB.Body.String())
	}

	rpcBody.Args.CallID = "test-13"
	rpcBody.Args.MethodID = MethodExecuteQuery
	rpcBody.Args.Args = json.RawMessage(`[{"connection_id":"db-1","database":"postgres","sql":"SELECT 1"}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqExecQ := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqExecQ.Host = "127.0.0.1:9246"
	reqExecQ.Header.Set("Content-Type", "application/json")
	recExecQ := httptest.NewRecorder()
	server.ServeHTTP(recExecQ, reqExecQ)
	if recExecQ.Code != http.StatusOK {
		t.Fatalf("expected status 200 for ExecuteQuery, got %d: %s", recExecQ.Code, recExecQ.Body.String())
	}

	// 11. Test /wails/runtime with MethodInspectProjectDirectory
	rpcBody.Args.CallID = "test-14"
	rpcBody.Args.MethodID = MethodInspectProjectDirectory
	rpcBody.Args.Args = json.RawMessage(`["/tmp/demo"]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqInspect := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqInspect.Host = "127.0.0.1:9246"
	reqInspect.Header.Set("Content-Type", "application/json")
	recInspect := httptest.NewRecorder()
	server.ServeHTTP(recInspect, reqInspect)
	if recInspect.Code != http.StatusOK {
		t.Fatalf("expected status 200 for InspectProjectDirectory, got %d: %s", recInspect.Code, recInspect.Body.String())
	}

	// 12. Test /wails/runtime with MethodTestDatabaseSSHTunnel
	rpcBody.Args.CallID = "test-15"
	rpcBody.Args.MethodID = MethodTestDatabaseSSHTunnel
	rpcBody.Args.Args = json.RawMessage(`[{"name":"SSH Check","driver":"postgres","host":"10.0.0.5","port":5432,"ssh_enabled":true,"ssh_host":"bastion.prod.io","ssh_port":22,"ssh_user":"ubuntu","ssh_auth_type":"password","ssh_password":"pw"}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqTestSSH := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqTestSSH.Host = "127.0.0.1:9246"
	reqTestSSH.Header.Set("Content-Type", "application/json")
	recTestSSH := httptest.NewRecorder()
	server.ServeHTTP(recTestSSH, reqTestSSH)
	if recTestSSH.Code != http.StatusOK {
		t.Fatalf("expected status 200 for TestDatabaseSSHTunnel, got %d: %s", recTestSSH.Code, recTestSSH.Body.String())
	}

	rpcBody.Args.CallID = "test-16"
	rpcBody.Args.MethodID = MethodTrustSSHHostKey
	rpcBody.Args.Args = json.RawMessage(`["[bastion.prod.io]:22","ssh-ed25519 AAAA"]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqTrustSSH := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqTrustSSH.Host = "127.0.0.1:9246"
	reqTrustSSH.Header.Set("Content-Type", "application/json")
	recTrustSSH := httptest.NewRecorder()
	server.ServeHTTP(recTrustSSH, reqTrustSSH)
	if recTrustSSH.Code != http.StatusOK {
		t.Fatalf("expected status 200 for TrustSSHHostKey, got %d: %s", recTrustSSH.Code, recTrustSSH.Body.String())
	}

	rpcBody.Args.CallID = "test-17"
	rpcBody.Args.MethodID = MethodCreateProjectDirectory
	rpcBody.Args.Args = json.RawMessage(`["~/workspace/demo"]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqCreateDir := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqCreateDir.Host = "127.0.0.1:9246"
	reqCreateDir.Header.Set("Content-Type", "application/json")
	recCreateDir := httptest.NewRecorder()
	server.ServeHTTP(recCreateDir, reqCreateDir)
	if recCreateDir.Code != http.StatusOK || !bytes.Contains(recCreateDir.Body.Bytes(), []byte("/home/dev/workspace/demo")) {
		t.Fatalf("expected status 200 and created path for CreateProjectDirectory, got %d: %s", recCreateDir.Code, recCreateDir.Body.String())
	}

	rpcBody.Args.CallID = "test-18"
	rpcBody.Args.MethodID = MethodResetManagedService
	rpcBody.Args.Args = json.RawMessage(`["global-grafana"]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqResetSvc := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqResetSvc.Host = "127.0.0.1:9246"
	reqResetSvc.Header.Set("Content-Type", "application/json")
	recResetSvc := httptest.NewRecorder()
	server.ServeHTTP(recResetSvc, reqResetSvc)
	if recResetSvc.Code != http.StatusOK || !bytes.Contains(recResetSvc.Body.Bytes(), []byte("devtool-grafana")) {
		t.Fatalf("expected status 200 and devtool-grafana for ResetManagedService, got %d: %s", recResetSvc.Code, recResetSvc.Body.String())
	}

	// Test Update RPC methods via DevBridgeServer
	rpcBody.Args.CallID = "test-19"
	rpcBody.Args.MethodID = MethodGetUpdateSettings
	rpcBody.Args.Args = json.RawMessage("[]")
	bodyBytes, _ = json.Marshal(rpcBody)
	reqGetUpd := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqGetUpd.Host = "127.0.0.1:9246"
	reqGetUpd.Header.Set("Content-Type", "application/json")
	recGetUpd := httptest.NewRecorder()
	server.ServeHTTP(recGetUpd, reqGetUpd)
	if recGetUpd.Code != http.StatusOK || !bytes.Contains(recGetUpd.Body.Bytes(), []byte(`"check_interval_hours":6`)) {
		t.Fatalf("expected status 200 for GetUpdateSettings, got %d: %s", recGetUpd.Code, recGetUpd.Body.String())
	}

	rpcBody.Args.CallID = "test-20"
	rpcBody.Args.MethodID = MethodUpdateUpdateSettings
	rpcBody.Args.Args = json.RawMessage(`[{"auto_check":true,"auto_update":true,"check_interval_hours":12,"include_prerelease":false}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqSaveUpd := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqSaveUpd.Host = "127.0.0.1:9246"
	reqSaveUpd.Header.Set("Content-Type", "application/json")
	recSaveUpd := httptest.NewRecorder()
	server.ServeHTTP(recSaveUpd, reqSaveUpd)
	if recSaveUpd.Code != http.StatusOK || !bytes.Contains(recSaveUpd.Body.Bytes(), []byte(`"auto_update":true`)) {
		t.Fatalf("expected status 200 for UpdateUpdateSettings, got %d: %s", recSaveUpd.Code, recSaveUpd.Body.String())
	}

	rpcBody.Args.CallID = "test-21"
	rpcBody.Args.MethodID = MethodCheckForUpdates
	rpcBody.Args.Args = json.RawMessage("[]")
	bodyBytes, _ = json.Marshal(rpcBody)
	reqCheckUpd := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqCheckUpd.Host = "127.0.0.1:9246"
	reqCheckUpd.Header.Set("Content-Type", "application/json")
	recCheckUpd := httptest.NewRecorder()
	server.ServeHTTP(recCheckUpd, reqCheckUpd)
	if recCheckUpd.Code != http.StatusOK || !bytes.Contains(recCheckUpd.Body.Bytes(), []byte(`"latest_version":"0.2.0"`)) {
		t.Fatalf("expected status 200 for CheckForUpdates, got %d: %s", recCheckUpd.Code, recCheckUpd.Body.String())
	}

	// Test Server Import RPC methods via DevBridgeServer
	rpcBody.Args.CallID = "test-22"
	rpcBody.Args.MethodID = MethodPreviewImportServers
	rpcBody.Args.Args = json.RawMessage(`[{"format":"auto","content":"Host edge-1\n  HostName 203.0.113.10\n  User ubuntu"}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqPrevImp := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqPrevImp.Host = "127.0.0.1:9246"
	reqPrevImp.Header.Set("Content-Type", "application/json")
	recPrevImp := httptest.NewRecorder()
	server.ServeHTTP(recPrevImp, reqPrevImp)
	if recPrevImp.Code != http.StatusOK || !bytes.Contains(recPrevImp.Body.Bytes(), []byte(`"detected_format":"ssh_config"`)) {
		t.Fatalf("expected status 200 for PreviewImportServers, got %d: %s", recPrevImp.Code, recPrevImp.Body.String())
	}

	rpcBody.Args.CallID = "test-23"
	rpcBody.Args.MethodID = MethodImportServers
	rpcBody.Args.Args = json.RawMessage(`[{"items":[{"name":"edge-1","host":"203.0.113.10","port":22,"user":"ubuntu","auth_type":"ssh_key"}],"skip_duplicates":true}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqImp := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqImp.Host = "127.0.0.1:9246"
	reqImp.Header.Set("Content-Type", "application/json")
	recImp := httptest.NewRecorder()
	server.ServeHTTP(recImp, reqImp)
	if recImp.Code != http.StatusOK || !bytes.Contains(recImp.Body.Bytes(), []byte(`"imported_count":1`)) {
		t.Fatalf("expected status 200 for ImportServers, got %d: %s", recImp.Code, recImp.Body.String())
	}

	rpcBody.Args.CallID = "test-24"
	rpcBody.Args.MethodID = MethodExportServers
	rpcBody.Args.Args = json.RawMessage(`[{"format":"ssh_config"}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqExp := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqExp.Host = "127.0.0.1:9246"
	reqExp.Header.Set("Content-Type", "application/json")
	recExp := httptest.NewRecorder()
	server.ServeHTTP(recExp, reqExp)
	if recExp.Code != http.StatusOK || !bytes.Contains(recExp.Body.Bytes(), []byte(`"filename":"devtool-ssh-config.conf"`)) {
		t.Fatalf("expected status 200 for ExportServers, got %d: %s", recExp.Code, recExp.Body.String())
	}

	rpcBody.Args.CallID = "test-25"
	rpcBody.Args.MethodID = MethodCreateServer
	rpcBody.Args.Args = json.RawMessage(`[{"id":"","name":"pw-vps","host":"203.0.113.50","port":22,"user":"root","auth_type":"password","key_path":"","status":"unknown","tags":"","created_at":"","updated_at":""}]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqCreateSrv := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqCreateSrv.Host = "127.0.0.1:9246"
	reqCreateSrv.Header.Set("Content-Type", "application/json")
	recCreateSrv := httptest.NewRecorder()
	server.ServeHTTP(recCreateSrv, reqCreateSrv)
	if recCreateSrv.Code != http.StatusOK || !bytes.Contains(recCreateSrv.Body.Bytes(), []byte(`"id":"srv_pw_1"`)) {
		t.Fatalf("expected status 200 for CreateServer with empty timestamps, got %d: %s", recCreateSrv.Code, recCreateSrv.Body.String())
	}

	rpcBody.Args.CallID = "test-26"
	rpcBody.Args.MethodID = MethodRevealServerPassword
	rpcBody.Args.Args = json.RawMessage(`["srv_pw_1"]`)
	bodyBytes, _ = json.Marshal(rpcBody)
	reqReveal := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
	reqReveal.Host = "127.0.0.1:9246"
	reqReveal.Header.Set("Content-Type", "application/json")
	recReveal := httptest.NewRecorder()
	server.ServeHTTP(recReveal, reqReveal)
	if recReveal.Code != http.StatusOK || !bytes.Contains(recReveal.Body.Bytes(), []byte(`"s3cr3t-pw"`)) {
		t.Fatalf("expected status 200 for RevealServerPassword, got %d: %s", recReveal.Code, recReveal.Body.String())
	}

	// Test Interactive SSH Terminal RPCs via DevBridgeServer
	for _, tc := range []struct {
		callID   string
		methodID uint32
		args     string
		wantSub  string
	}{
		{"test-27", MethodOpenSSHTerminalSession, `[{"server_id":"srv_pw_1","cols":120,"rows":32}]`, `"session_id":"term_1"`},
		{"test-28", MethodWriteSSHTerminalSession, `["term_1","bHMK"]`, "null"},
		{"test-29", MethodResizeSSHTerminalSession, `["term_1",140,40]`, "null"},
		{"test-30", MethodPollSSHTerminalOutput, `["term_1",0]`, `"seq":1`},
		{"test-31", MethodListSSHTerminalSessions, `[]`, `"term_1"`},
		{"test-32", MethodCloseSSHTerminalSession, `["term_1"]`, "null"},
	} {
		rpcBody.Args.CallID = tc.callID
		rpcBody.Args.MethodID = tc.methodID
		rpcBody.Args.Args = json.RawMessage(tc.args)
		bodyBytes, _ = json.Marshal(rpcBody)
		reqTerm := httptest.NewRequest(http.MethodPost, "/wails/runtime", bytes.NewReader(bodyBytes))
		reqTerm.Host = "127.0.0.1:9246"
		reqTerm.Header.Set("Content-Type", "application/json")
		recTerm := httptest.NewRecorder()
		server.ServeHTTP(recTerm, reqTerm)
		if recTerm.Code != http.StatusOK || !bytes.Contains(recTerm.Body.Bytes(), []byte(tc.wantSub)) {
			t.Fatalf("expected 200 containing %s for %s, got %d: %s", tc.wantSub, tc.callID, recTerm.Code, recTerm.Body.String())
		}
	}
}

func TestDevBridgeServer_Lifecycle(t *testing.T) {
	b := &DevToolService{}
	server := NewDevBridgeServer(b)

	// Start on random ephemeral port
	if err := server.Start("127.0.0.1:0"); err != nil {
		t.Fatalf("failed to start dev server: %v", err)
	}

	time.Sleep(10 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		t.Fatalf("failed to shutdown dev server: %v", err)
	}
}
