package service

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"devtool/internal/domain"
)

type sockudoMemorySettingsRepo struct {
	data map[string]string
}

func (r *sockudoMemorySettingsRepo) GetAllSettings(_ context.Context) (map[string]string, error) {
	return r.data, nil
}

func (r *sockudoMemorySettingsRepo) GetSetting(_ context.Context, key string) (string, error) {
	return r.data[key], nil
}

func (r *sockudoMemorySettingsRepo) SetSetting(_ context.Context, key string, value string) error {
	r.data[key] = value
	return nil
}

type sockudoStaticSettingsSvc struct {
	SettingsService
}

func (s *sockudoStaticSettingsSvc) GetContainerEngineInfo(_ context.Context) (domain.ContainerEngineInfo, error) {
	return domain.ContainerEngineInfo{ActiveEngine: "podman", PodmanFound: true}, nil
}

type sockudoNoopRunner struct {
	ContainerRunner
	running       bool
	recreateCalls int
}

func (r *sockudoNoopRunner) Inspect(_ context.Context, _, _ string) (ContainerInspectInfo, error) {
	if r.running {
		return ContainerInspectInfo{Exists: true, Running: true, Status: "running", Uptime: "1m"}, nil
	}
	return ContainerInspectInfo{Exists: false, Status: "not_created", Uptime: "stopped"}, nil
}

func (r *sockudoNoopRunner) Recreate(_ context.Context, _ string, _ domain.ManagedServiceConfig) error {
	r.recreateCalls++
	return nil
}

func verifyPusherSignature(r *http.Request, body []byte, secret string) bool {
	q := r.URL.Query()
	gotSig := q.Get("auth_signature")
	if gotSig == "" {
		return false
	}
	if len(body) > 0 {
		sum := md5.Sum(body)
		if q.Get("body_md5") != hex.EncodeToString(sum[:]) {
			return false
		}
	}

	keys := make([]string, 0, len(q))
	for k := range q {
		if k == "auth_signature" {
			continue
		}
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+q.Get(k))
	}

	stringToSign := strings.ToUpper(r.Method) + "\n" + r.URL.Path + "\n" + strings.Join(pairs, "&")
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(stringToSign))
	expectedSig := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(gotSig), []byte(expectedSig))
}

func TestSockudoClient_SnapshotTriggerAndTerminate(t *testing.T) {
	const testSecret = "app-secret"
	var triggeredBody string
	var terminatedPath string

	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/up":
			_, _ = io.WriteString(w, "OK")
		case "/usage":
			_, _ = io.WriteString(w, `{"memory_bytes": 12582912}`)
		case "/apps/app-id/channels":
			if !verifyPusherSignature(r, nil, testSecret) {
				http.Error(w, "bad signature", http.StatusUnauthorized)
				return
			}
			_, _ = io.WriteString(w, `{"channels":{"orders.live":{"occupied":true,"subscription_count":4},"presence-lobby":{"occupied":true,"subscription_count":2,"user_count":2}}}`)
		case "/apps/app-id/events":
			if !verifyPusherSignature(r, bodyBytes, testSecret) {
				http.Error(w, "bad signature", http.StatusUnauthorized)
				return
			}
			triggeredBody = string(bodyBytes)
			_, _ = io.WriteString(w, `{}`)
		case "/apps/app-id/users/user-42/terminate_connections":
			if !verifyPusherSignature(r, bodyBytes, testSecret) {
				http.Error(w, "bad signature", http.StatusUnauthorized)
				return
			}
			terminatedPath = r.URL.Path
			_, _ = io.WriteString(w, `{}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer httpSrv.Close()

	metricsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metrics" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, strings.Join([]string{
			"# HELP sockudo_connected Active websocket connections",
			"# TYPE sockudo_connected gauge",
			`sockudo_connected{app="app-id"} 6`,
			`sockudo_ws_messages_sent_total{app="app-id"} 142`,
			`sockudo_http_requests_total 19`,
			`process_resident_memory_bytes 25165824`,
		}, "\n"))
	}))
	defer metricsSrv.Close()

	httpURL, _ := url.Parse(httpSrv.URL)
	httpPort, _ := strconv.Atoi(httpURL.Port())
	metricsURL, _ := url.Parse(metricsSrv.URL)
	metricsPort, _ := strconv.Atoi(metricsURL.Port())

	configs := defaultManagedServiceConfigs()
	for i := range configs {
		if configs[i].ID == "global-sockudo" {
			configs[i].Ports[0].HostPort = httpPort
			configs[i].Ports[1].HostPort = metricsPort
		}
	}
	rawCfg, _ := json.Marshal(configs)

	repo := &sockudoMemorySettingsRepo{
		data: map[string]string{managedServicesConfigKey: string(rawCfg)},
	}
	mgr := NewManagedServiceServiceWithRunner(repo, &sockudoStaticSettingsSvc{}, &sockudoNoopRunner{})

	ctx := context.Background()
	snap, err := mgr.GetSockudoSnapshot(ctx, "")
	if err != nil {
		t.Fatalf("GetSockudoSnapshot failed: %v", err)
	}
	if !snap.Healthy || snap.HealthMessage != "OK" {
		t.Fatalf("expected healthy snapshot, got %+v", snap)
	}
	if snap.ActiveConnections != 6 || snap.TotalMessages != 142 || snap.TotalHTTPRequests != 19 {
		t.Fatalf("unexpected metrics summary: %+v", snap)
	}
	if snap.MemoryMB < 23.9 || snap.MemoryMB > 24.1 {
		t.Fatalf("expected ~24MB RSS, got %.2f", snap.MemoryMB)
	}
	if len(snap.Channels) != 2 || snap.Channels[0].Name != "orders.live" || snap.Channels[1].UserCount != 2 {
		t.Fatalf("unexpected channels: %+v", snap.Channels)
	}
	if len(snap.Apps) != 1 || snap.Apps[0].ID != "app-id" {
		t.Fatalf("expected seeded default app on snapshot, got %+v", snap.Apps)
	}

	res, err := mgr.TriggerSockudoEvent(ctx, domain.SockudoTriggerRequest{
		Channel: "orders.live",
		Event:   "order.created",
		Data:    `{"id":99}`,
	})
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("TriggerSockudoEvent failed: res=%+v err=%v", res, err)
	}
	if !strings.Contains(triggeredBody, `"order.created"`) || !strings.Contains(triggeredBody, `"orders.live"`) {
		t.Fatalf("unexpected triggered JSON body: %s", triggeredBody)
	}

	if err := mgr.TerminateSockudoUser(ctx, "", "user-42"); err != nil {
		t.Fatalf("TerminateSockudoUser failed: %v", err)
	}
	if terminatedPath != "/apps/app-id/users/user-42/terminate_connections" {
		t.Fatalf("unexpected terminate path: %s", terminatedPath)
	}

	// Reject malformed channel & user IDs
	if _, err := mgr.TriggerSockudoEvent(ctx, domain.SockudoTriggerRequest{
		Channel: "bad channel/../../etc",
		Event:   "test",
	}); err == nil {
		t.Fatal("expected invalid channel rejection")
	}
	if err := mgr.TerminateSockudoUser(ctx, "", "../evil"); err == nil {
		t.Fatal("expected invalid user_id rejection")
	}
}

func TestSockudoApps_CRUDAndConfigSync(t *testing.T) {
	tempConfigDir := t.TempDir()
	var triggeredShop bool

	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/up":
			_, _ = io.WriteString(w, "OK")
		case "/apps/shop-realtime/events":
			if r.URL.Query().Get("auth_key") != "shop-key-01" || !verifyPusherSignature(r, bodyBytes, "shop-secret-01") {
				http.Error(w, "bad shop signature", http.StatusUnauthorized)
				return
			}
			triggeredShop = true
			_, _ = io.WriteString(w, `{}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer httpSrv.Close()

	httpURL, _ := url.Parse(httpSrv.URL)
	httpPort, _ := strconv.Atoi(httpURL.Port())

	configs := defaultManagedServiceConfigs()
	for i := range configs {
		if configs[i].ID == "global-sockudo" {
			configs[i].Ports[0].HostPort = httpPort
			configs[i].VolumeHostPath = tempConfigDir
			configs[i].VolumeContainerPath = "/app/config"
		}
	}
	rawCfg, _ := json.Marshal(configs)

	repo := &sockudoMemorySettingsRepo{
		data: map[string]string{managedServicesConfigKey: string(rawCfg)},
	}
	runner := &sockudoNoopRunner{running: true}
	mgr := NewManagedServiceServiceWithRunner(repo, &sockudoStaticSettingsSvc{}, runner)
	ctx := context.Background()

	// 1. Default seeded app returned
	apps, err := mgr.ListSockudoApps(ctx)
	if err != nil || len(apps) != 1 || apps[0].ID != "app-id" {
		t.Fatalf("expected 1 seeded app, got %+v err=%v", apps, err)
	}

	// 2. Create second app -> persists, writes config.json with both apps, reloads running container
	created, err := mgr.CreateSockudoApp(ctx, domain.SockudoApp{
		ID:                       "shop-realtime",
		Name:                     "Shop Realtime",
		Key:                      "shop-key-01",
		Secret:                   "shop-secret-01",
		Enabled:                  true,
		MaxConnections:           5000,
		MaxClientEventsPerSecond: 200,
		EnableClientMessages:     false,
		EnableUserAuthentication: true,
		AllowedOrigins:           []string{"http://localhost:5173"},
	})
	if err != nil {
		t.Fatalf("CreateSockudoApp failed: %v", err)
	}
	if created.ID != "shop-realtime" || runner.recreateCalls != 1 {
		t.Fatalf("unexpected create result=%+v recreateCalls=%d", created, runner.recreateCalls)
	}

	configPath := filepath.Join(tempConfigDir, "config.json")
	rawConfigBytes, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("expected config.json at %s: %v", configPath, err)
	}
	var parsedConfig struct {
		Port       int `json:"port"`
		AppManager struct {
			Array struct {
				Apps []struct {
					ID      string `json:"id"`
					Key     string `json:"key"`
					Secret  string `json:"secret"`
					Enabled bool   `json:"enabled"`
				} `json:"apps"`
			} `json:"array"`
		} `json:"app_manager"`
	}
	if err := json.Unmarshal(rawConfigBytes, &parsedConfig); err != nil {
		t.Fatalf("invalid config.json JSON: %v", err)
	}
	if parsedConfig.Port != 6001 || len(parsedConfig.AppManager.Array.Apps) != 2 {
		t.Fatalf("unexpected parsed config.json: %+v", parsedConfig)
	}

	// 3. Reject duplicate ID & duplicate Key
	if _, err := mgr.CreateSockudoApp(ctx, domain.SockudoApp{
		ID: "shop-realtime", Key: "another-key-01", Secret: "secret-01", Enabled: true, MaxConnections: 10, MaxClientEventsPerSecond: 10,
	}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for duplicate app id, got %v", err)
	}
	if _, err := mgr.CreateSockudoApp(ctx, domain.SockudoApp{
		ID: "other-app", Key: "shop-key-01", Secret: "secret-01", Enabled: true, MaxConnections: 10, MaxClientEventsPerSecond: 10,
	}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for duplicate app key, got %v", err)
	}

	// 4. Trigger event scoped to shop-realtime uses shop-secret-01
	res, err := mgr.TriggerSockudoEvent(ctx, domain.SockudoTriggerRequest{
		AppID:   "shop-realtime",
		Channel: "orders.live",
		Event:   "order.paid",
		Data:    `{"ok":true}`,
	})
	if err != nil || res.StatusCode != http.StatusOK || !triggeredShop {
		t.Fatalf("expected app-scoped TriggerSockudoEvent success, res=%+v err=%v triggered=%v", res, err, triggeredShop)
	}

	// 5. Update shop-realtime & verify config.json sync
	created.Name = "Shop Realtime Updated"
	created.MaxConnections = 25000
	updated, err := mgr.UpdateSockudoApp(ctx, *created)
	if err != nil || updated.Name != "Shop Realtime Updated" || runner.recreateCalls != 2 {
		t.Fatalf("UpdateSockudoApp failed: updated=%+v recreateCalls=%d err=%v", updated, runner.recreateCalls, err)
	}

	// 6. Delete shop-realtime -> back to 1 app & cannot delete the last app
	if err := mgr.DeleteSockudoApp(ctx, "shop-realtime"); err != nil {
		t.Fatalf("DeleteSockudoApp failed: %v", err)
	}
	appsAfterDelete, err := mgr.ListSockudoApps(ctx)
	if err != nil || len(appsAfterDelete) != 1 || runner.recreateCalls != 3 {
		t.Fatalf("unexpected apps after delete: %+v recreateCalls=%d err=%v", appsAfterDelete, runner.recreateCalls, err)
	}

	rawAfterDelete, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config.json after delete failed: %v", err)
	}
	if err := json.Unmarshal(rawAfterDelete, &parsedConfig); err != nil {
		t.Fatalf("unmarshal config.json after delete failed: %v", err)
	}
	if len(parsedConfig.AppManager.Array.Apps) != 1 || parsedConfig.AppManager.Array.Apps[0].ID != "app-id" {
		t.Fatalf("expected only default app in config.json after delete, got %+v", parsedConfig.AppManager.Array.Apps)
	}

	if err := mgr.DeleteSockudoApp(ctx, "app-id"); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState when deleting last remaining app, got %v", err)
	}
}
