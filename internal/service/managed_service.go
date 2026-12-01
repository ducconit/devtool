package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"devtool/internal/domain"
)

const managedServicesConfigKey = "managed_services_config_v1"

type managedServiceManager struct {
	mu           sync.Mutex
	settingsRepo SettingsRepository
	settingsSvc  SettingsService
	runner       ContainerRunner
	proxyMgr     *serviceUIProxyManager
}

// NewManagedServiceService creates a ManagedServiceService backed by OS docker/podman CLI and loopback UI proxies.
func NewManagedServiceService(settingsRepo SettingsRepository, settingsSvc SettingsService) ManagedServiceService {
	return NewManagedServiceServiceWithRunner(settingsRepo, settingsSvc, NewOSContainerRunner())
}

// NewManagedServiceServiceWithRunner allows injecting a custom ContainerRunner (used in tests).
func NewManagedServiceServiceWithRunner(
	settingsRepo SettingsRepository,
	settingsSvc SettingsService,
	runner ContainerRunner,
) ManagedServiceService {
	return &managedServiceManager{
		settingsRepo: settingsRepo,
		settingsSvc:  settingsSvc,
		runner:       runner,
		proxyMgr:     newServiceUIProxyManager(),
	}
}

func defaultManagedServiceConfigs() []domain.ManagedServiceConfig {
	return []domain.ManagedServiceConfig{
		{
			ID:               "global-postgres",
			Name:             "PostgreSQL",
			Category:         "database",
			Version:          "18",
			Description:      "Relational SQL database",
			ContainerName:    "devtool-postgres",
			Image:            "postgres:18-alpine",
			Network:          "devtool-net",
			HasWebUI:         false,
			CompanionUILabel: "Adminer UI",
			DSNTemplate:      "postgres://devtool:devtool_local@127.0.0.1:5432/devtool?sslmode=disable",
			CLICommand:       "psql postgres://devtool:devtool_local@127.0.0.1:5432/devtool",
			Ports: []domain.ManagedServicePort{
				{ID: "pg-main", Label: "SQL Port", HostIP: "127.0.0.1", HostPort: 5432, ContainerPort: 5432, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "pg-e1", Key: "POSTGRES_USER", Value: "devtool"},
				{ID: "pg-e2", Key: "POSTGRES_PASSWORD", Value: "devtool_local", Secret: true},
				{ID: "pg-e3", Key: "POSTGRES_DB", Value: "devtool"},
			},
			VolumeHostPath:      "~/.devtool/volumes/postgres",
			VolumeContainerPath: "/var/lib/postgresql",
			MemoryLimitMB:       512,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:               "global-mysql",
			Name:             "MySQL",
			Category:         "database",
			Version:          "8.4",
			Description:      "Relational SQL database",
			ContainerName:    "devtool-mysql",
			Image:            "mysql:8.4",
			Network:          "devtool-net",
			HasWebUI:         false,
			CompanionUILabel: "Adminer UI",
			DSNTemplate:      "mysql://devtool:devtool_local@127.0.0.1:3306/devtool",
			CLICommand:       "mysql -h 127.0.0.1 -P 3306 -u devtool -pdevtool_local devtool",
			Ports: []domain.ManagedServicePort{
				{ID: "my-main", Label: "MySQL Port", HostIP: "127.0.0.1", HostPort: 3306, ContainerPort: 3306, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "my-e1", Key: "MYSQL_ROOT_PASSWORD", Value: "root_local", Secret: true},
				{ID: "my-e2", Key: "MYSQL_DATABASE", Value: "devtool"},
				{ID: "my-e3", Key: "MYSQL_USER", Value: "devtool"},
				{ID: "my-e4", Key: "MYSQL_PASSWORD", Value: "devtool_local", Secret: true},
			},
			VolumeHostPath:      "~/.devtool/volumes/mysql",
			VolumeContainerPath: "/var/lib/mysql",
			MemoryLimitMB:       768,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-redis",
			Name:          "Redis",
			Category:      "database",
			Version:       "7.4",
			Description:   "In-memory cache & queue",
			ContainerName: "devtool-redis",
			Image:         "redis:7.4-alpine",
			Network:       "devtool-net",
			HasWebUI:      false,
			DSNTemplate:   "redis://:devtool_cache@127.0.0.1:6379/0",
			CLICommand:    "redis-cli -h 127.0.0.1 -p 6379 -a devtool_cache",
			Ports: []domain.ManagedServicePort{
				{ID: "rd-main", Label: "Redis Port", HostIP: "127.0.0.1", HostPort: 6379, ContainerPort: 6379, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "rd-e1", Key: "REDIS_PASSWORD", Value: "devtool_cache", Secret: true},
			},
			VolumeHostPath:      "~/.devtool/volumes/redis",
			VolumeContainerPath: "/data",
			MemoryLimitMB:       256,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-valkey",
			Name:          "Valkey",
			Category:      "database",
			Version:       "9",
			Description:   "High-performance in-memory key-value store",
			ContainerName: "devtool-valkey",
			Image:         "valkey/valkey:9-alpine",
			Network:       "devtool-net",
			HasWebUI:      false,
			DSNTemplate:   "redis://:devtool_valkey@127.0.0.1:6380/0",
			CLICommand:    "valkey-cli -h 127.0.0.1 -p 6380 -a devtool_valkey",
			Ports: []domain.ManagedServicePort{
				{ID: "vk-main", Label: "Valkey Port", HostIP: "127.0.0.1", HostPort: 6380, ContainerPort: 6379, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "vk-e1", Key: "VALKEY_PASSWORD", Value: "devtool_valkey", Secret: true},
			},
			VolumeHostPath:      "~/.devtool/volumes/valkey",
			VolumeContainerPath: "/data",
			MemoryLimitMB:       256,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-rustfs",
			Name:          "RustFS",
			Category:      "storage",
			Version:       "1.0",
			Description:   "Local S3-compatible object storage",
			ContainerName: "devtool-rustfs",
			Image:         "rustfs/rustfs:latest",
			Network:       "devtool-net",
			HasWebUI:      true,
			WebUIPath:     "/rustfs/console/",
			WebUILabel:    "RustFS S3 Console",
			Ports: []domain.ManagedServicePort{
				{ID: "rfs-api", Label: "S3 API", HostIP: "127.0.0.1", HostPort: 9000, ContainerPort: 9000, Protocol: "tcp"},
				{ID: "rfs-ui", Label: "Web Console", HostIP: "127.0.0.1", HostPort: 9001, ContainerPort: 9001, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "rfs-e1", Key: "RUSTFS_ACCESS_KEY", Value: "rustfsadmin"},
				{ID: "rfs-e2", Key: "RUSTFS_SECRET_KEY", Value: "rustfssecret", Secret: true},
			},
			VolumeHostPath:      "~/.devtool/volumes/rustfs",
			VolumeContainerPath: "/data",
			MemoryLimitMB:       512,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-meilisearch",
			Name:          "Meilisearch",
			Category:      "search",
			Version:       "1.12",
			Description:   "Full-text local search engine",
			ContainerName: "devtool-meilisearch",
			Image:         "getmeili/meilisearch:v1.12",
			Network:       "devtool-net",
			HasWebUI:      true,
			WebUILabel:    "Meilisearch Dashboard",
			Ports: []domain.ManagedServicePort{
				{ID: "meili-http", Label: "HTTP / Web UI", HostIP: "127.0.0.1", HostPort: 7700, ContainerPort: 7700, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "meili-e1", Key: "MEILI_MASTER_KEY", Value: "devtool_meili_master_key", Secret: true},
				{ID: "meili-e2", Key: "MEILI_ENV", Value: "development"},
			},
			VolumeHostPath:      "~/.devtool/volumes/meilisearch",
			VolumeContainerPath: "/meili_data",
			MemoryLimitMB:       512,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-otel",
			Name:          "OTEL",
			Category:      "observability",
			Version:       "0.118",
			Description:   "OpenTelemetry Collector & Jaeger",
			ContainerName: "devtool-otel",
			Image:         "jaegertracing/jaeger:latest",
			Network:       "devtool-net",
			HasWebUI:      true,
			WebUILabel:    "Jaeger / OTEL UI",
			Ports: []domain.ManagedServicePort{
				{ID: "otel-grpc", Label: "OTLP gRPC", HostIP: "127.0.0.1", HostPort: 4317, ContainerPort: 4317, Protocol: "tcp"},
				{ID: "otel-http", Label: "OTLP HTTP", HostIP: "127.0.0.1", HostPort: 4318, ContainerPort: 4318, Protocol: "tcp"},
				{ID: "otel-ui", Label: "Jaeger UI", HostIP: "127.0.0.1", HostPort: 16686, ContainerPort: 16686, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "otel-e1", Key: "COLLECTOR_OTLP_ENABLED", Value: "true"},
			},
			VolumeHostPath:      "~/.devtool/volumes/otel",
			VolumeContainerPath: "/badger",
			MemoryLimitMB:       512,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-sockudo",
			Name:          "Sockudo",
			Category:      "realtime",
			Version:       "latest",
			Description:   "Pusher-compatible real-time WebSocket server",
			ContainerName: "devtool-sockudo",
			Image:         "sockudo/sockudo:latest",
			Network:       "devtool-net",
			HasWebUI:      false,
			DSNTemplate:   "ws://127.0.0.1:6001/app/app-key?protocol=7&client=js&version=8.4.0",
			CLICommand:    "curl -i http://127.0.0.1:6001/up",
			Ports: []domain.ManagedServicePort{
				{ID: "sk-ws", Label: "WebSocket / API", HostIP: "127.0.0.1", HostPort: 6001, ContainerPort: 6001, Protocol: "tcp"},
				{ID: "sk-metrics", Label: "Metrics / Health", HostIP: "127.0.0.1", HostPort: 9601, ContainerPort: 9601, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "sk-e1", Key: "PORT", Value: "6001"},
				{ID: "sk-e2", Key: "METRICS_PORT", Value: "9601"},
				{ID: "sk-e3", Key: "SOCKUDO_DEFAULT_APP_ID", Value: "app-id"},
				{ID: "sk-e4", Key: "SOCKUDO_DEFAULT_APP_KEY", Value: "app-key"},
				{ID: "sk-e5", Key: "SOCKUDO_DEFAULT_APP_SECRET", Value: "app-secret", Secret: true},
			},
			VolumeHostPath:      "~/.devtool/volumes/sockudo/config",
			VolumeContainerPath: "/app/config",
			MemoryLimitMB:       256,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-grafana",
			Name:          "Grafana",
			Category:      "observability",
			Version:       "11.6",
			Description:   "Metrics, logs & traces dashboards",
			ContainerName: "devtool-grafana",
			Image:         "grafana/grafana:latest",
			Network:       "devtool-net",
			HasWebUI:      true,
			WebUIPath:     "/",
			WebUILabel:    "Grafana UI",
			Ports: []domain.ManagedServicePort{
				{ID: "grf-ui", Label: "Grafana HTTP", HostIP: "127.0.0.1", HostPort: 3000, ContainerPort: 3000, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "grf-e1", Key: "GF_SECURITY_ADMIN_USER", Value: "admin"},
				{ID: "grf-e2", Key: "GF_SECURITY_ADMIN_PASSWORD", Value: "admin", Secret: true},
				{ID: "grf-e3", Key: "GF_USERS_ALLOW_SIGN_UP", Value: "false"},
				{ID: "grf-e4", Key: "GF_SECURITY_ALLOW_EMBEDDING", Value: "true"},
				{ID: "grf-e5", Key: "GF_SECURITY_COOKIE_SAMESITE", Value: "disabled"},
				{ID: "grf-e6", Key: "GF_PATHS_PROVISIONING", Value: "/var/lib/grafana/provisioning"},
				{ID: "grf-e7", Key: "GF_INSTALL_PLUGINS", Value: "victoriametrics-logs-datasource"},
			},
			VolumeHostPath:      "~/.devtool/volumes/grafana",
			VolumeContainerPath: "/var/lib/grafana",
			MemoryLimitMB:       512,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-victoriametrics",
			Name:          "VictoriaMetrics",
			Category:      "observability",
			Version:       "1.113",
			Description:   "Fast time-series database & PromQL engine",
			ContainerName: "devtool-victoriametrics",
			Image:         "victoriametrics/victoria-metrics:latest",
			Network:       "devtool-net",
			HasWebUI:      true,
			WebUIPath:     "/vmui",
			WebUILabel:    "VictoriaMetrics VMUI",
			Ports: []domain.ManagedServicePort{
				{ID: "vm-http", Label: "HTTP / VMUI", HostIP: "127.0.0.1", HostPort: 8428, ContainerPort: 8428, Protocol: "tcp"},
			},
			VolumeHostPath:      "~/.devtool/volumes/victoriametrics",
			VolumeContainerPath: "/victoria-metrics-data",
			MemoryLimitMB:       512,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-victorialogs",
			Name:          "VictoriaLogs",
			Category:      "observability",
			Version:       "1.15",
			Description:   "High-performance LogsQL log storage & query engine",
			ContainerName: "devtool-victorialogs",
			Image:         "victoriametrics/victoria-logs:latest",
			Network:       "devtool-net",
			HasWebUI:      true,
			WebUIPath:     "/select/vmui/",
			WebUILabel:    "VictoriaLogs VMUI",
			Ports: []domain.ManagedServicePort{
				{ID: "vl-http", Label: "HTTP / LogsQL", HostIP: "127.0.0.1", HostPort: 9428, ContainerPort: 9428, Protocol: "tcp"},
			},
			VolumeHostPath:      "~/.devtool/volumes/victorialogs",
			VolumeContainerPath: "/victoria-logs-data",
			MemoryLimitMB:       512,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-vector",
			Name:          "Vector",
			Category:      "observability",
			Version:       "0.45",
			Description:   "High-speed observability data pipeline & log router",
			ContainerName: "devtool-vector",
			Image:         "timberio/vector:latest-alpine",
			Network:       "devtool-net",
			HasWebUI:      false,
			CLICommand:    "curl -s http://127.0.0.1:8686/health",
			Ports: []domain.ManagedServicePort{
				{ID: "vec-api", Label: "Vector API", HostIP: "127.0.0.1", HostPort: 8686, ContainerPort: 8686, Protocol: "tcp"},
			},
			VolumeHostPath:      "~/.devtool/volumes/vector",
			VolumeContainerPath: "/etc/vector",
			MemoryLimitMB:       256,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
		{
			ID:            "global-vmagent",
			Name:          "vmagent",
			Category:      "observability",
			Version:       "1.113",
			Description:   "Lightweight Prometheus-compatible metrics scraper & forwarder",
			ContainerName: "devtool-vmagent",
			Image:         "victoriametrics/vmagent:latest",
			Network:       "devtool-net",
			HasWebUI:      true,
			WebUIPath:     "/targets",
			WebUILabel:    "vmagent Targets",
			Ports: []domain.ManagedServicePort{
				{ID: "vma-http", Label: "HTTP / Targets", HostIP: "127.0.0.1", HostPort: 8429, ContainerPort: 8429, Protocol: "tcp"},
			},
			EnvVars: []domain.ManagedServiceEnv{
				{ID: "vma-e1", Key: "VMAGENT_REMOTE_WRITE_URL", Value: "http://devtool-victoriametrics:8428/api/v1/write"},
			},
			VolumeHostPath:      "~/.devtool/volumes/vmagent",
			VolumeContainerPath: "/etc/vmagent",
			MemoryLimitMB:       256,
			RestartPolicy:       "unless-stopped",
			AutoStart:           false,
		},
	}
}

func (m *managedServiceManager) loadConfigsLocked(ctx context.Context) ([]domain.ManagedServiceConfig, error) {
	defaults := defaultManagedServiceConfigs()
	raw, err := m.settingsRepo.GetSetting(ctx, managedServicesConfigKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows") {
			return defaults, nil
		}
		return nil, fmt.Errorf("load managed service configs: %w", err)
	}
	if strings.TrimSpace(raw) == "" {
		return defaults, nil
	}

	var stored []domain.ManagedServiceConfig
	if unmarshalErr := json.Unmarshal([]byte(raw), &stored); unmarshalErr != nil {
		return defaults, nil
	}

	storedByID := make(map[string]domain.ManagedServiceConfig, len(stored))
	for _, item := range stored {
		storedByID[item.ID] = item
	}

	merged := make([]domain.ManagedServiceConfig, 0, len(defaults))
	for _, def := range defaults {
		if override, ok := storedByID[def.ID]; ok {
			mergedItem := mergeServiceConfig(def, override)
			merged = append(merged, mergedItem)
			delete(storedByID, def.ID)
		} else {
			merged = append(merged, def)
		}
	}
	return merged, nil
}

func isPostgres18Image(image string) bool {
	return strings.Contains(image, ":18")
}

func hasEnvKey(envs []domain.ManagedServiceEnv, key string) bool {
	for _, env := range envs {
		if strings.EqualFold(strings.TrimSpace(env.Key), key) {
			return true
		}
	}
	return false
}

func mergeServiceConfig(def, override domain.ManagedServiceConfig) domain.ManagedServiceConfig {
	out := def
	if trimmedImg := strings.TrimSpace(override.Image); trimmedImg != "" {
		// Auto-heal legacy defaults (broken OTEL tag & PostgreSQL 17 -> 18 upgrade).
		isLegacyOTEL := def.ID == "global-otel" && trimmedImg == "jaegertracing/all-in-one:2.3"
		isLegacyPG17 := def.ID == "global-postgres" && trimmedImg == "postgres:17.2-alpine"
		if !isLegacyOTEL && !isLegacyPG17 {
			out.Image = trimmedImg
		}
	}
	out.Network = strings.TrimSpace(override.Network)
	if len(override.Ports) > 0 {
		out.Ports = make([]domain.ManagedServicePort, len(override.Ports))
		copy(out.Ports, override.Ports)
	}
	if override.EnvVars != nil {
		out.EnvVars = make([]domain.ManagedServiceEnv, len(override.EnvVars))
		copy(out.EnvVars, override.EnvVars)
	}
	// Backfill Grafana provisioning/embedding defaults for configs saved before datasource auto-provisioning.
	if def.ID == "global-grafana" && !hasEnvKey(out.EnvVars, "GF_PATHS_PROVISIONING") {
		for _, defEnv := range def.EnvVars {
			if !hasEnvKey(out.EnvVars, defEnv.Key) {
				out.EnvVars = append(out.EnvVars, defEnv)
			}
		}
	}
	out.VolumeHostPath = strings.TrimSpace(override.VolumeHostPath)
	out.VolumeContainerPath = strings.TrimSpace(override.VolumeContainerPath)
	if def.ID == "global-postgres" && isPostgres18Image(out.Image) &&
		(out.VolumeContainerPath == "" || out.VolumeContainerPath == "/var/lib/postgresql/data") {
		out.VolumeContainerPath = "/var/lib/postgresql"
	}
	if def.ID == "global-sockudo" && out.VolumeHostPath == "" && out.VolumeContainerPath == "" {
		out.VolumeHostPath = def.VolumeHostPath
		out.VolumeContainerPath = def.VolumeContainerPath
	}
	if override.MemoryLimitMB >= 0 {
		out.MemoryLimitMB = override.MemoryLimitMB
	}
	if override.RestartPolicy != "" {
		out.RestartPolicy = override.RestartPolicy
	}
	out.AutoStart = override.AutoStart
	if override.DSNTemplate != "" {
		out.DSNTemplate = override.DSNTemplate
	}
	if override.CLICommand != "" {
		out.CLICommand = override.CLICommand
	}
	return out
}

func (m *managedServiceManager) saveConfigsLocked(ctx context.Context, configs []domain.ManagedServiceConfig) error {
	data, err := json.Marshal(configs)
	if err != nil {
		return fmt.Errorf("marshal managed service configs: %w", err)
	}
	return m.settingsRepo.SetSetting(ctx, managedServicesConfigKey, string(data))
}

func (m *managedServiceManager) resolveActiveEngine(ctx context.Context) (string, error) {
	info, err := m.settingsSvc.GetContainerEngineInfo(ctx)
	if err != nil {
		return string(domain.ContainerEngineNone), err
	}
	if info.ActiveEngine == "" {
		return string(domain.ContainerEngineNone), nil
	}
	return info.ActiveEngine, nil
}

func requireActiveEngine(engine string) error {
	if engine != string(domain.ContainerEnginePodman) && engine != string(domain.ContainerEngineDocker) {
		return fmt.Errorf("%w: no container engine available (install podman or docker, or select engine in Settings)", domain.ErrInvalidState)
	}
	return nil
}

func (m *managedServiceManager) findConfigByIDLocked(ctx context.Context, id string) ([]domain.ManagedServiceConfig, int, domain.ManagedServiceConfig, error) {
	configs, err := m.loadConfigsLocked(ctx)
	if err != nil {
		return nil, -1, domain.ManagedServiceConfig{}, err
	}
	for i, cfg := range configs {
		if cfg.ID == id {
			return configs, i, cfg, nil
		}
	}
	return nil, -1, domain.ManagedServiceConfig{}, fmt.Errorf("%w: unknown managed service %q", domain.ErrInvalidState, id)
}

func (m *managedServiceManager) buildState(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) domain.ManagedServiceState {
	state := domain.ManagedServiceState{
		Config:   cfg,
		Engine:   engine,
		Running:  false,
		Status:   "engine_unavailable",
		Uptime:   "stopped",
		Endpoint: cfg.PrimaryEndpoint(),
		WebUIURL: cfg.ResolveWebUIURL(),
	}

	if cfg.HasWebUI {
		if _, uiPort, ok := cfg.ResolveWebUIHostPort(); ok {
			opts := serviceUIProxyOptions{
				DefaultPath: strings.TrimSpace(cfg.WebUIPath),
			}
			switch cfg.ID {
			case "global-rustfs":
				for _, env := range cfg.EnvVars {
					switch env.Key {
					case "RUSTFS_ACCESS_KEY":
						opts.RustFSAccessKey = env.Value
					case "RUSTFS_SECRET_KEY":
						opts.RustFSSecretKey = env.Value
					}
				}
			case "global-grafana":
				for _, env := range cfg.EnvVars {
					switch env.Key {
					case "GF_SECURITY_ADMIN_USER":
						opts.GrafanaUsername = env.Value
					case "GF_SECURITY_ADMIN_PASSWORD":
						opts.GrafanaPassword = env.Value
					}
				}
			}
			if proxyURL, err := m.proxyMgr.EnsureProxy(cfg.ID, uiPort, opts); err == nil {
				state.ProxyWebUIURL = proxyURL
			}
		}
	}

	if engine == string(domain.ContainerEnginePodman) || engine == string(domain.ContainerEngineDocker) {
		inspectInfo, err := m.runner.Inspect(ctx, engine, cfg.ContainerName)
		if err != nil {
			state.Status = "inspect_error"
		} else {
			state.Running = inspectInfo.Running
			state.Status = inspectInfo.Status
			state.Uptime = inspectInfo.Uptime
			state.ContainerID = inspectInfo.ContainerID
		}
	}

	return state
}

func (m *managedServiceManager) ListManagedServices(ctx context.Context) ([]domain.ManagedServiceState, error) {
	m.mu.Lock()
	configs, err := m.loadConfigsLocked(ctx)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}

	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return nil, err
	}

	states := make([]domain.ManagedServiceState, 0, len(configs))
	for _, cfg := range configs {
		states = append(states, m.buildState(ctx, engine, cfg))
	}
	return states, nil
}

func (m *managedServiceManager) StartManagedService(ctx context.Context, id string) (*domain.ManagedServiceState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, _, cfg, err := m.findConfigByIDLocked(ctx, id)
	if err != nil {
		return nil, err
	}
	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireActiveEngine(engine); err != nil {
		return nil, err
	}

	if cfg.ID == "global-sockudo" {
		if err := m.syncSockudoConfigFileLocked(ctx, cfg); err != nil {
			return nil, err
		}
		if err := m.runner.Recreate(ctx, engine, cfg); err != nil {
			return nil, err
		}
	} else if err := m.runner.Start(ctx, engine, cfg); err != nil {
		return nil, err
	}
	state := m.buildState(ctx, engine, cfg)
	return &state, nil
}

func (m *managedServiceManager) StopManagedService(ctx context.Context, id string) (*domain.ManagedServiceState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, _, cfg, err := m.findConfigByIDLocked(ctx, id)
	if err != nil {
		return nil, err
	}
	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireActiveEngine(engine); err != nil {
		return nil, err
	}

	if err := m.runner.Stop(ctx, engine, cfg.ContainerName); err != nil {
		return nil, err
	}
	state := m.buildState(ctx, engine, cfg)
	return &state, nil
}

func (m *managedServiceManager) RestartManagedService(ctx context.Context, id string) (*domain.ManagedServiceState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, _, cfg, err := m.findConfigByIDLocked(ctx, id)
	if err != nil {
		return nil, err
	}
	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireActiveEngine(engine); err != nil {
		return nil, err
	}

	if cfg.ID == "global-sockudo" {
		if err := m.syncSockudoConfigFileLocked(ctx, cfg); err != nil {
			return nil, err
		}
		if err := m.runner.Recreate(ctx, engine, cfg); err != nil {
			return nil, err
		}
	} else if err := m.runner.Restart(ctx, engine, cfg); err != nil {
		return nil, err
	}
	state := m.buildState(ctx, engine, cfg)
	return &state, nil
}

// ResetManagedService performs a factory-fresh reset (removes container, wipes managed volume, re-seeds defaults, starts fresh).
func (m *managedServiceManager) ResetManagedService(ctx context.Context, id string) (*domain.ManagedServiceState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, _, cfg, err := m.findConfigByIDLocked(ctx, id)
	if err != nil {
		return nil, err
	}
	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireActiveEngine(engine); err != nil {
		return nil, err
	}

	if err := m.runner.Reset(ctx, engine, cfg); err != nil {
		return nil, err
	}
	if cfg.ID == "global-sockudo" {
		if err := m.syncSockudoConfigFileLocked(ctx, cfg); err != nil {
			return nil, err
		}
		if err := m.runner.Recreate(ctx, engine, cfg); err != nil {
			return nil, err
		}
	}
	state := m.buildState(ctx, engine, cfg)
	return &state, nil
}

func (m *managedServiceManager) UpdateManagedServiceConfig(ctx context.Context, input domain.ManagedServiceConfig) (*domain.ManagedServiceState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	configs, idx, existing, err := m.findConfigByIDLocked(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	// Preserve immutable service metadata & container naming scope.
	if cn := strings.TrimSpace(input.ContainerName); cn != "" && cn != existing.ContainerName {
		return nil, fmt.Errorf("%w: container_name %q cannot be changed from %q", domain.ErrInvalidState, input.ContainerName, existing.ContainerName)
	}
	updated := existing
	if strings.TrimSpace(input.Image) != "" {
		updated.Image = strings.TrimSpace(input.Image)
	}
	updated.Network = strings.TrimSpace(input.Network)
	updated.Ports = make([]domain.ManagedServicePort, len(input.Ports))
	copy(updated.Ports, input.Ports)
	for i := range updated.Ports {
		if strings.TrimSpace(updated.Ports[i].HostIP) == "" {
			updated.Ports[i].HostIP = "127.0.0.1"
		}
		if strings.TrimSpace(updated.Ports[i].Protocol) == "" {
			updated.Ports[i].Protocol = "tcp"
		}
	}

	updated.EnvVars = make([]domain.ManagedServiceEnv, 0, len(input.EnvVars))
	for _, e := range input.EnvVars {
		if strings.TrimSpace(e.Key) != "" {
			e.Key = strings.TrimSpace(e.Key)
			updated.EnvVars = append(updated.EnvVars, e)
		}
	}

	updated.VolumeHostPath = strings.TrimSpace(input.VolumeHostPath)
	updated.VolumeContainerPath = strings.TrimSpace(input.VolumeContainerPath)
	if updated.ID == "global-postgres" && isPostgres18Image(updated.Image) &&
		updated.VolumeContainerPath == "/var/lib/postgresql/data" {
		updated.VolumeContainerPath = "/var/lib/postgresql"
	}
	updated.MemoryLimitMB = input.MemoryLimitMB
	if input.RestartPolicy != "" {
		updated.RestartPolicy = input.RestartPolicy
	}
	updated.AutoStart = input.AutoStart

	if err := updated.Validate(); err != nil {
		return nil, err
	}

	configs[idx] = updated
	if err := m.saveConfigsLocked(ctx, configs); err != nil {
		return nil, err
	}

	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireActiveEngine(engine); err != nil {
		return nil, err
	}

	if updated.ID == "global-sockudo" {
		if err := m.syncSockudoConfigFileLocked(ctx, updated); err != nil {
			return nil, err
		}
	}

	if err := m.runner.Recreate(ctx, engine, updated); err != nil {
		return nil, err
	}

	state := m.buildState(ctx, engine, updated)
	return &state, nil
}

func (m *managedServiceManager) GetManagedServiceLogs(ctx context.Context, id string, tail int) ([]domain.ManagedServiceLogLine, error) {
	m.mu.Lock()
	_, _, cfg, err := m.findConfigByIDLocked(ctx, id)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}

	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return nil, err
	}
	if engine != string(domain.ContainerEnginePodman) && engine != string(domain.ContainerEngineDocker) {
		return []domain.ManagedServiceLogLine{}, nil
	}

	return m.runner.Logs(ctx, engine, cfg.ContainerName, tail)
}

func (m *managedServiceManager) ExecManagedServiceCommand(ctx context.Context, id string, command string) (domain.ManagedServiceExecResult, error) {
	m.mu.Lock()
	_, _, cfg, err := m.findConfigByIDLocked(ctx, id)
	m.mu.Unlock()
	if err != nil {
		return domain.ManagedServiceExecResult{}, err
	}

	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return domain.ManagedServiceExecResult{}, err
	}
	if err := requireActiveEngine(engine); err != nil {
		return domain.ManagedServiceExecResult{}, err
	}

	return m.runner.Exec(ctx, engine, cfg.ContainerName, command)
}

func (m *managedServiceManager) ShutdownProxies(ctx context.Context) error {
	return m.proxyMgr.Shutdown(ctx)
}
