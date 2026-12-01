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

	b := NewDevToolService(
		mockAgentSvc,
		mockDevOpsSvc,
		mockDomainSvc,
		mockDSNSvc,
		mockServerSvc,
		mockSystemSvc,
		mockSettingsSvc,
		nil,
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
