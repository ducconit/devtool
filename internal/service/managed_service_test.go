package service_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
)

type fakeContainerRunner struct {
	states         map[string]service.ContainerInspectInfo
	started        []string
	stopped        []string
	restarted      []string
	recreated      []domain.ManagedServiceConfig
	reset          []domain.ManagedServiceConfig
	logsByName     map[string][]domain.ManagedServiceLogLine
	execResult     domain.ManagedServiceExecResult
	execLastCmd    string
	execLastTarget string
}

func newFakeContainerRunner() *fakeContainerRunner {
	return &fakeContainerRunner{
		states:     make(map[string]service.ContainerInspectInfo),
		logsByName: make(map[string][]domain.ManagedServiceLogLine),
	}
}

func (f *fakeContainerRunner) EnsureNetwork(_ context.Context, _, _ string) error {
	return nil
}

func (f *fakeContainerRunner) Inspect(_ context.Context, _, containerName string) (service.ContainerInspectInfo, error) {
	if st, ok := f.states[containerName]; ok {
		return st, nil
	}
	return service.ContainerInspectInfo{Exists: false, Status: "not_created", Uptime: "stopped"}, nil
}

func (f *fakeContainerRunner) Start(_ context.Context, _ string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	f.started = append(f.started, cfg.ContainerName)
	f.states[cfg.ContainerName] = service.ContainerInspectInfo{
		Exists:      true,
		Running:     true,
		Status:      "running",
		ContainerID: "abc123def456",
		StartedAt:   time.Now(),
		Uptime:      "just now",
	}
	return nil
}

func (f *fakeContainerRunner) Stop(_ context.Context, _, containerName string) error {
	f.stopped = append(f.stopped, containerName)
	f.states[containerName] = service.ContainerInspectInfo{
		Exists:      true,
		Running:     false,
		Status:      "exited",
		ContainerID: "abc123def456",
		Uptime:      "stopped",
	}
	return nil
}

func (f *fakeContainerRunner) Restart(_ context.Context, _ string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	f.restarted = append(f.restarted, cfg.ContainerName)
	f.states[cfg.ContainerName] = service.ContainerInspectInfo{
		Exists:      true,
		Running:     true,
		Status:      "running",
		ContainerID: "abc123def456",
		StartedAt:   time.Now(),
		Uptime:      "just now",
	}
	return nil
}

func (f *fakeContainerRunner) Recreate(_ context.Context, _ string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	f.recreated = append(f.recreated, cfg)
	f.states[cfg.ContainerName] = service.ContainerInspectInfo{
		Exists:      true,
		Running:     true,
		Status:      "running",
		ContainerID: "new999888777",
		StartedAt:   time.Now(),
		Uptime:      "just now",
	}
	return nil
}

func (f *fakeContainerRunner) Reset(_ context.Context, _ string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	f.reset = append(f.reset, cfg)
	f.states[cfg.ContainerName] = service.ContainerInspectInfo{
		Exists:      true,
		Running:     true,
		Status:      "running",
		ContainerID: "reset111222",
		StartedAt:   time.Now(),
		Uptime:      "just now",
	}
	return nil
}

func (f *fakeContainerRunner) Logs(_ context.Context, _, containerName string, _ int) ([]domain.ManagedServiceLogLine, error) {
	return f.logsByName[containerName], nil
}

func (f *fakeContainerRunner) Exec(_ context.Context, _, containerName, command string) (domain.ManagedServiceExecResult, error) {
	f.execLastTarget = containerName
	f.execLastCmd = command
	return f.execResult, nil
}

type fakeEngineDetector struct {
	podmanFound bool
	dockerFound bool
}

func (d *fakeEngineDetector) Detect(_ context.Context) (bool, string, bool, string) {
	dockerVer := ""
	if d.dockerFound {
		dockerVer = "Docker version 29.7.2"
	}
	podmanVer := ""
	if d.podmanFound {
		podmanVer = "podman version 5.7.0"
	}
	return d.dockerFound, dockerVer, d.podmanFound, podmanVer
}

func TestManagedServiceService_LifecycleAndPersistence(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()

	settingsSvc := service.NewSettingsServiceWithDetectors(
		repo,
		service.NewSystemFontDetector(),
		&fakeEngineDetector{podmanFound: true, dockerFound: true},
	)
	runner := newFakeContainerRunner()
	runner.states["devtool-postgres"] = service.ContainerInspectInfo{
		Exists:      true,
		Running:     true,
		Status:      "running",
		ContainerID: "pg1122334455",
		Uptime:      "1h 12m",
	}
	runner.logsByName["devtool-meilisearch"] = []domain.ManagedServiceLogLine{
		{Timestamp: "20:01:00", Level: "INFO", Message: "Meilisearch HTTP server listening on :7700"},
	}
	runner.execResult = domain.ManagedServiceExecResult{
		Stdout:     "meilisearch 1.12.0",
		ExitCode:   0,
		DurationMs: 12,
	}

	svc := service.NewManagedServiceServiceWithRunner(repo, settingsSvc, runner)
	defer func() { _ = svc.ShutdownProxies(ctx) }()

	// 1. ListManagedServices seeds all 13 services and reflects live inspect + UI proxy URLs
	list, err := svc.ListManagedServices(ctx)
	if err != nil {
		t.Fatalf("ListManagedServices failed: %v", err)
	}
	if len(list) != 13 {
		t.Fatalf("expected 13 managed services, got %d", len(list))
	}

	byID := make(map[string]domain.ManagedServiceState, len(list))
	for _, item := range list {
		byID[item.Config.ID] = item
	}

	pg := byID["global-postgres"]
	if !pg.Running || pg.Uptime != "1h 12m" || pg.ProxyWebUIURL != "" || pg.Engine != "podman" ||
		pg.Config.Image != "postgres:18-alpine" || pg.Config.Version != "18" || pg.Config.VolumeContainerPath != "/var/lib/postgresql" {
		t.Fatalf("unexpected postgres state: %+v", pg)
	}
	meili := byID["global-meilisearch"]
	if meili.WebUIURL != "http://127.0.0.1:7700" || !strings.HasPrefix(meili.ProxyWebUIURL, "http://127.0.0.1:") {
		t.Fatalf("expected meilisearch WebUIURL + ProxyWebUIURL, got %+v", meili)
	}
	valkey := byID["global-valkey"]
	if valkey.Config.Image != "valkey/valkey:9-alpine" || valkey.Endpoint != ":6380" || valkey.Config.Category != "database" {
		t.Fatalf("unexpected valkey state: %+v", valkey)
	}
	sockudo := byID["global-sockudo"]
	if sockudo.Config.Image != "sockudo/sockudo:latest" || sockudo.Endpoint != ":6001" || sockudo.Config.Category != "realtime" {
		t.Fatalf("unexpected sockudo state: %+v", sockudo)
	}

	expectedObs := []struct {
		id        string
		image     string
		endpoint  string
		webUIPath string
		webUIURL  string
	}{
		{
			id:        "global-grafana",
			image:     "grafana/grafana:latest",
			endpoint:  ":3000",
			webUIPath: "/",
			webUIURL:  "http://127.0.0.1:3000/",
		},
		{
			id:        "global-victoriametrics",
			image:     "victoriametrics/victoria-metrics:latest",
			endpoint:  ":8428",
			webUIPath: "/vmui",
			webUIURL:  "http://127.0.0.1:8428/vmui",
		},
		{
			id:        "global-victorialogs",
			image:     "victoriametrics/victoria-logs:latest",
			endpoint:  ":9428",
			webUIPath: "/select/vmui/",
			webUIURL:  "http://127.0.0.1:9428/select/vmui/",
		},
		{
			id:        "global-vector",
			image:     "timberio/vector:latest-alpine",
			endpoint:  ":8686",
			webUIPath: "",
			webUIURL:  "",
		},
		{
			id:        "global-vmagent",
			image:     "victoriametrics/vmagent:latest",
			endpoint:  ":8429",
			webUIPath: "/targets",
			webUIURL:  "http://127.0.0.1:8429/targets",
		},
	}
	for _, exp := range expectedObs {
		st, ok := byID[exp.id]
		if !ok {
			t.Fatalf("missing observability service %s", exp.id)
		}
		if st.Config.Image != exp.image || st.Endpoint != exp.endpoint || st.Config.Category != "observability" || st.Config.WebUIPath != exp.webUIPath {
			t.Fatalf("unexpected %s state: %+v", exp.id, st)
		}
		if err := st.Config.Validate(); err != nil {
			t.Fatalf("%s config validation failed: %v", exp.id, err)
		}
		started, err := svc.StartManagedService(ctx, exp.id)
		if err != nil {
			t.Fatalf("StartManagedService(%s) failed: %v", exp.id, err)
		}
		if exp.webUIURL != "" && started.WebUIURL != exp.webUIURL {
			t.Fatalf("%s WebUIURL = %q, want %q", exp.id, started.WebUIURL, exp.webUIURL)
		}
	}

	// 2. Start / Restart / Stop Meilisearch
	started, err := svc.StartManagedService(ctx, "global-meilisearch")
	if err != nil || !started.Running {
		t.Fatalf("StartManagedService failed: state=%+v err=%v", started, err)
	}
	restarted, err := svc.RestartManagedService(ctx, "global-meilisearch")
	if err != nil || !restarted.Running {
		t.Fatalf("RestartManagedService failed: state=%+v err=%v", restarted, err)
	}

	resetState, err := svc.ResetManagedService(ctx, "global-grafana")
	if err != nil || !resetState.Running || len(runner.reset) != 1 || runner.reset[0].ID != "global-grafana" {
		t.Fatalf("ResetManagedService failed: state=%+v reset=%+v err=%v", resetState, runner.reset, err)
	}
	stopped, err := svc.StopManagedService(ctx, "global-meilisearch")
	if err != nil || stopped.Running {
		t.Fatalf("StopManagedService failed: state=%+v err=%v", stopped, err)
	}

	// 3. Update config: change Meilisearch port 7700 -> 7701 & persist across new service instance
	cfg := meili.Config
	cfg.Ports[0].HostPort = 7701
	cfg.EnvVars = append(cfg.EnvVars, domain.ManagedServiceEnv{
		ID: "env-new", Key: "MEILI_NO_ANALYTICS", Value: "true",
	})
	updated, err := svc.UpdateManagedServiceConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("UpdateManagedServiceConfig failed: %v", err)
	}
	if updated.Endpoint != ":7701" || updated.WebUIURL != "http://127.0.0.1:7701" || !updated.Running {
		t.Fatalf("unexpected updated state: %+v", updated)
	}
	if len(runner.recreated) != 1 || runner.recreated[0].Ports[0].HostPort != 7701 {
		t.Fatalf("expected Recreate with port 7701, got %+v", runner.recreated)
	}

	// Re-create service instance to verify SQLite persistence
	svc2 := service.NewManagedServiceServiceWithRunner(repo, settingsSvc, runner)
	defer func() { _ = svc2.ShutdownProxies(ctx) }()
	list2, err := svc2.ListManagedServices(ctx)
	if err != nil {
		t.Fatalf("second ListManagedServices failed: %v", err)
	}
	foundUpdated := false
	for _, s := range list2 {
		if s.Config.ID == "global-meilisearch" {
			foundUpdated = true
			if s.Endpoint != ":7701" {
				t.Fatalf("expected persisted endpoint :7701, got %q", s.Endpoint)
			}
		}
	}
	if !foundUpdated {
		t.Fatal("global-meilisearch missing after reload")
	}

	// 4. Reject invalid config updates
	badCfg := cfg
	badCfg.ContainerName = "evil-container"
	if _, err := svc.UpdateManagedServiceConfig(ctx, badCfg); err == nil {
		t.Fatal("expected error for non-devtool container name")
	}

	// 5. Logs & Exec
	logs, err := svc.GetManagedServiceLogs(ctx, "global-meilisearch", 50)
	if err != nil || len(logs) != 1 {
		t.Fatalf("GetManagedServiceLogs failed: logs=%+v err=%v", logs, err)
	}
	execRes, err := svc.ExecManagedServiceCommand(ctx, "global-meilisearch", "meilisearch --version")
	if err != nil || execRes.Stdout != "meilisearch 1.12.0" || runner.execLastTarget != "devtool-meilisearch" {
		t.Fatalf("ExecManagedServiceCommand failed: res=%+v err=%v", execRes, err)
	}

	// 6. Verify OTEL defaults to valid jaegertracing/jaeger:latest and heals legacy all-in-one:2.3 & PG17 -> PG18
	otel := byID["global-otel"]
	if otel.Config.Image != "jaegertracing/jaeger:latest" {
		t.Fatalf("expected global-otel image jaegertracing/jaeger:latest, got %q", otel.Config.Image)
	}
	if err := repo.SetSetting(ctx, "managed_services_config_v1", `[{"id":"global-otel","image":"jaegertracing/all-in-one:2.3"},{"id":"global-postgres","image":"postgres:17.2-alpine","volume_container_path":"/var/lib/postgresql/data"},{"id":"global-grafana","env_vars":[{"id":"grf-e1","key":"GF_SECURITY_ADMIN_USER","value":"admin"},{"id":"grf-e2","key":"GF_SECURITY_ADMIN_PASSWORD","value":"custom_pw","secret":true},{"id":"grf-e3","key":"GF_USERS_ALLOW_SIGN_UP","value":"false"}]}]`); err != nil {
		t.Fatalf("seed legacy config failed: %v", err)
	}
	svc3 := service.NewManagedServiceServiceWithRunner(repo, settingsSvc, runner)
	defer func() { _ = svc3.ShutdownProxies(ctx) }()
	list3, err := svc3.ListManagedServices(ctx)
	if err != nil {
		t.Fatalf("third ListManagedServices failed: %v", err)
	}
	for _, s := range list3 {
		if s.Config.ID == "global-otel" && s.Config.Image != "jaegertracing/jaeger:latest" {
			t.Fatalf("expected legacy all-in-one:2.3 to auto-heal to jaegertracing/jaeger:latest, got %q", s.Config.Image)
		}
		if s.Config.ID == "global-postgres" && (s.Config.Image != "postgres:18-alpine" || s.Config.VolumeContainerPath != "/var/lib/postgresql") {
			t.Fatalf("expected legacy postgres 17 to auto-upgrade to PG18 + /var/lib/postgresql, got %+v", s.Config)
		}
		if s.Config.ID == "global-grafana" {
			envMap := make(map[string]string, len(s.Config.EnvVars))
			for _, e := range s.Config.EnvVars {
				envMap[e.Key] = e.Value
			}
			if envMap["GF_SECURITY_ADMIN_PASSWORD"] != "custom_pw" ||
				envMap["GF_PATHS_PROVISIONING"] != "/var/lib/grafana/provisioning" ||
				envMap["GF_INSTALL_PLUGINS"] != "victoriametrics-logs-datasource" {
				t.Fatalf("expected grafana env backfill preserving custom password, got %+v", envMap)
			}
		}
	}
}

func TestEnsureServiceBootstrapFiles(t *testing.T) {
	t.Run("seeds vector.yaml without overwriting custom edits", func(t *testing.T) {
		dir := t.TempDir()
		if err := service.EnsureServiceBootstrapFiles("global-vector", dir); err != nil {
			t.Fatalf("first EnsureServiceBootstrapFiles failed: %v", err)
		}
		vectorCfgPath := filepath.Join(dir, "vector.yaml")
		raw, err := os.ReadFile(vectorCfgPath)
		if err != nil {
			t.Fatalf("read vector.yaml failed: %v", err)
		}
		if !strings.Contains(string(raw), "0.0.0.0:8686") || !strings.Contains(string(raw), "internal_metrics") {
			t.Fatalf("unexpected default vector.yaml contents:\n%s", string(raw))
		}

		custom := "api:\n  enabled: false\n"
		if err := os.WriteFile(vectorCfgPath, []byte(custom), 0o644); err != nil {
			t.Fatalf("write custom vector.yaml failed: %v", err)
		}
		if err := service.EnsureServiceBootstrapFiles("global-vector", dir); err != nil {
			t.Fatalf("second EnsureServiceBootstrapFiles failed: %v", err)
		}
		after, err := os.ReadFile(vectorCfgPath)
		if err != nil {
			t.Fatalf("re-read vector.yaml failed: %v", err)
		}
		if string(after) != custom {
			t.Fatalf("expected custom vector.yaml to remain intact, got %q", string(after))
		}
	})

	t.Run("seeds vmagent prometheus.yml and tmp dir without overwriting custom edits", func(t *testing.T) {
		dir := t.TempDir()
		if err := service.EnsureServiceBootstrapFiles("global-vmagent", dir); err != nil {
			t.Fatalf("first EnsureServiceBootstrapFiles failed: %v", err)
		}
		promPath := filepath.Join(dir, "prometheus.yml")
		raw, err := os.ReadFile(promPath)
		if err != nil {
			t.Fatalf("read prometheus.yml failed: %v", err)
		}
		if !strings.Contains(string(raw), "scrape_configs:") || !strings.Contains(string(raw), "127.0.0.1:8429") {
			t.Fatalf("unexpected default prometheus.yml contents:\n%s", string(raw))
		}
		if info, statErr := os.Stat(filepath.Join(dir, "tmp")); statErr != nil || !info.IsDir() {
			t.Fatalf("expected vmagent tmp directory to be created, err=%v", statErr)
		}

		custom := "global:\n  scrape_interval: 5s\n"
		if err := os.WriteFile(promPath, []byte(custom), 0o644); err != nil {
			t.Fatalf("write custom prometheus.yml failed: %v", err)
		}
		if err := service.EnsureServiceBootstrapFiles("global-vmagent", dir); err != nil {
			t.Fatalf("second EnsureServiceBootstrapFiles failed: %v", err)
		}
		after, err := os.ReadFile(promPath)
		if err != nil {
			t.Fatalf("re-read prometheus.yml failed: %v", err)
		}
		if string(after) != custom {
			t.Fatalf("expected custom prometheus.yml to remain intact, got %q", string(after))
		}
	})

	t.Run("seeds grafana provisioning datasources without overwriting custom edits", func(t *testing.T) {
		dir := t.TempDir()
		if err := service.EnsureServiceBootstrapFiles("global-grafana", dir); err != nil {
			t.Fatalf("first EnsureServiceBootstrapFiles failed: %v", err)
		}
		dsPath := filepath.Join(dir, "provisioning", "datasources", "devtool-datasources.yaml")
		raw, err := os.ReadFile(dsPath)
		if err != nil {
			t.Fatalf("read devtool-datasources.yaml failed: %v", err)
		}
		body := string(raw)
		if !strings.Contains(body, "http://devtool-victoriametrics:8428") ||
			!strings.Contains(body, "http://devtool-victorialogs:9428") ||
			!strings.Contains(body, "victoriametrics-logs-datasource") {
			t.Fatalf("unexpected grafana datasources yaml:\n%s", body)
		}
		for _, sub := range []string{"dashboards", "plugins", "alerting"} {
			if info, statErr := os.Stat(filepath.Join(dir, "provisioning", sub)); statErr != nil || !info.IsDir() {
				t.Fatalf("expected grafana provisioning %s directory to exist, err=%v", sub, statErr)
			}
		}

		custom := "apiVersion: 1\ndatasources: []\n"
		if err := os.WriteFile(dsPath, []byte(custom), 0o644); err != nil {
			t.Fatalf("write custom devtool-datasources.yaml failed: %v", err)
		}
		if err := service.EnsureServiceBootstrapFiles("global-grafana", dir); err != nil {
			t.Fatalf("second EnsureServiceBootstrapFiles failed: %v", err)
		}
		after, err := os.ReadFile(dsPath)
		if err != nil {
			t.Fatalf("re-read devtool-datasources.yaml failed: %v", err)
		}
		if string(after) != custom {
			t.Fatalf("expected custom devtool-datasources.yaml to remain intact, got %q", string(after))
		}
	})
}
