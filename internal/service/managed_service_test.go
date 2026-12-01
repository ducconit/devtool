package service_test

import (
	"context"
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

	// 1. ListManagedServices seeds all 8 services and reflects live inspect + UI proxy URLs
	list, err := svc.ListManagedServices(ctx)
	if err != nil {
		t.Fatalf("ListManagedServices failed: %v", err)
	}
	if len(list) != 8 {
		t.Fatalf("expected 8 managed services, got %d", len(list))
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

	// 2. Start / Restart / Stop Meilisearch
	started, err := svc.StartManagedService(ctx, "global-meilisearch")
	if err != nil || !started.Running {
		t.Fatalf("StartManagedService failed: state=%+v err=%v", started, err)
	}
	restarted, err := svc.RestartManagedService(ctx, "global-meilisearch")
	if err != nil || !restarted.Running {
		t.Fatalf("RestartManagedService failed: state=%+v err=%v", restarted, err)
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
	if err := repo.SetSetting(ctx, "managed_services_config_v1", `[{"id":"global-otel","image":"jaegertracing/all-in-one:2.3"},{"id":"global-postgres","image":"postgres:17.2-alpine","volume_container_path":"/var/lib/postgresql/data"}]`); err != nil {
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
	}
}
