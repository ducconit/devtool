package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"devtool/internal/domain"
)

const (
	sockudoHTTPTimeout    = 4 * time.Second
	sockudoMaxRespBytes   = 256 * 1024
	sockudoMaxMetricsRows = 80
	sockudoAppsStorageKey = "sockudo_apps_v1"
)

var (
	reSockudoChannel = regexp.MustCompile(`^[A-Za-z0-9_\-=@,.;:]{1,200}$`)
	reSockudoUserID  = regexp.MustCompile(`^[A-Za-z0-9_\-.:@]{1,128}$`)
)

type sockudoTargetConfig struct {
	httpPort    int
	metricsPort int
	appID       string
	appKey      string
	appSecret   string
}

func resolveSockudoTarget(cfg domain.ManagedServiceConfig) sockudoTargetConfig {
	target := sockudoTargetConfig{
		httpPort:    6001,
		metricsPort: 9601,
		appID:       "app-id",
		appKey:      "app-key",
		appSecret:   "app-secret",
	}

	if len(cfg.Ports) > 0 {
		target.httpPort = cfg.Ports[0].HostPort
	}
	for _, p := range cfg.Ports {
		lower := strings.ToLower(p.Label)
		switch {
		case strings.Contains(lower, "websocket") || strings.Contains(lower, "api") || p.ContainerPort == 6001:
			target.httpPort = p.HostPort
		case strings.Contains(lower, "metric") || strings.Contains(lower, "health") || p.ContainerPort == 9601:
			target.metricsPort = p.HostPort
		}
	}

	for _, e := range cfg.EnvVars {
		val := strings.TrimSpace(e.Value)
		if val == "" {
			continue
		}
		switch e.Key {
		case "PORT":
			if parsed, err := strconv.Atoi(val); err == nil && parsed > 0 && parsed <= 65535 && len(cfg.Ports) == 0 {
				target.httpPort = parsed
			}
		case "SOCKUDO_DEFAULT_APP_ID":
			target.appID = val
		case "SOCKUDO_DEFAULT_APP_KEY":
			target.appKey = val
		case "SOCKUDO_DEFAULT_APP_SECRET":
			target.appSecret = val
		}
	}

	return target
}

func resolveSockudoContainerPorts(cfg domain.ManagedServiceConfig) (wsPort int, metricsPort int) {
	wsPort = 6001
	metricsPort = 9601
	for _, p := range cfg.Ports {
		if p.ContainerPort <= 0 || p.ContainerPort > 65535 {
			continue
		}
		lower := strings.ToLower(p.Label)
		switch {
		case strings.Contains(lower, "metric") || strings.Contains(lower, "health") || p.ContainerPort == 9601:
			metricsPort = p.ContainerPort
		case strings.Contains(lower, "websocket") || strings.Contains(lower, "api") || p.ContainerPort == 6001:
			wsPort = p.ContainerPort
		}
	}
	return wsPort, metricsPort
}

func normalizeSockudoApp(app domain.SockudoApp) domain.SockudoApp {
	app.ID = strings.TrimSpace(app.ID)
	app.Name = strings.TrimSpace(app.Name)
	if app.Name == "" {
		app.Name = app.ID
	}
	app.Key = strings.TrimSpace(app.Key)
	app.Secret = strings.TrimSpace(app.Secret)
	if app.MaxConnections <= 0 {
		app.MaxConnections = 100000
	}
	if app.MaxClientEventsPerSecond <= 0 {
		app.MaxClientEventsPerSecond = 1000
	}

	origins := make([]string, 0, len(app.AllowedOrigins))
	for _, o := range app.AllowedOrigins {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	if len(origins) == 0 {
		origins = []string{"*"}
	}
	app.AllowedOrigins = origins
	return app
}

func defaultSockudoSeedApp(cfg domain.ManagedServiceConfig) domain.SockudoApp {
	target := resolveSockudoTarget(cfg)
	return normalizeSockudoApp(domain.SockudoApp{
		ID:                       target.appID,
		Name:                     "Default App",
		Key:                      target.appKey,
		Secret:                   target.appSecret,
		Enabled:                  true,
		MaxConnections:           100000,
		MaxClientEventsPerSecond: 1000,
		EnableClientMessages:     true,
		EnableUserAuthentication: true,
		AllowedOrigins:           []string{"*"},
	})
}

func (m *managedServiceManager) loadSockudoAppsLocked(ctx context.Context, cfg domain.ManagedServiceConfig) ([]domain.SockudoApp, error) {
	seed := []domain.SockudoApp{defaultSockudoSeedApp(cfg)}
	raw, err := m.settingsRepo.GetSetting(ctx, sockudoAppsStorageKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "no rows") {
			return seed, nil
		}
		return nil, fmt.Errorf("load sockudo apps: %w", err)
	}
	if strings.TrimSpace(raw) == "" {
		return seed, nil
	}

	var stored []domain.SockudoApp
	if unmarshalErr := json.Unmarshal([]byte(raw), &stored); unmarshalErr != nil || len(stored) == 0 {
		return seed, nil
	}

	out := make([]domain.SockudoApp, 0, len(stored))
	for _, item := range stored {
		norm := normalizeSockudoApp(item)
		if norm.ID == "" {
			continue
		}
		out = append(out, norm)
	}
	if len(out) == 0 {
		return seed, nil
	}
	return out, nil
}

func (m *managedServiceManager) saveSockudoAppsLocked(ctx context.Context, apps []domain.SockudoApp) error {
	data, err := json.Marshal(apps)
	if err != nil {
		return fmt.Errorf("marshal sockudo apps: %w", err)
	}
	return m.settingsRepo.SetSetting(ctx, sockudoAppsStorageKey, string(data))
}

func buildSockudoConfigJSON(cfg domain.ManagedServiceConfig, apps []domain.SockudoApp) ([]byte, error) {
	wsPort, metricsPort := resolveSockudoContainerPorts(cfg)
	if len(apps) == 0 {
		apps = []domain.SockudoApp{defaultSockudoSeedApp(cfg)}
	}

	type sockudoPolicyLimits struct {
		MaxConnections           int `json:"max_connections"`
		MaxClientEventsPerSecond int `json:"max_client_events_per_second"`
	}
	type sockudoPolicyFeatures struct {
		EnableClientMessages     bool `json:"enable_client_messages"`
		EnableUserAuthentication bool `json:"enable_user_authentication"`
	}
	type sockudoPolicyChannels struct {
		AllowedOrigins []string `json:"allowed_origins"`
	}
	type sockudoPolicyIdempotency struct {
		Enabled    bool `json:"enabled"`
		TTLSeconds int  `json:"ttl_seconds"`
	}
	type sockudoPolicyRecovery struct {
		Enabled bool `json:"enabled"`
	}
	type sockudoAppPolicy struct {
		Limits             sockudoPolicyLimits      `json:"limits"`
		Features           sockudoPolicyFeatures    `json:"features"`
		Channels           sockudoPolicyChannels    `json:"channels"`
		Idempotency        sockudoPolicyIdempotency `json:"idempotency"`
		ConnectionRecovery sockudoPolicyRecovery    `json:"connection_recovery"`
	}
	type sockudoConfigApp struct {
		ID      string           `json:"id"`
		Key     string           `json:"key"`
		Secret  string           `json:"secret"`
		Enabled bool             `json:"enabled"`
		Policy  sockudoAppPolicy `json:"policy"`
	}

	configApps := make([]sockudoConfigApp, 0, len(apps))
	for _, a := range apps {
		norm := normalizeSockudoApp(a)
		configApps = append(configApps, sockudoConfigApp{
			ID:      norm.ID,
			Key:     norm.Key,
			Secret:  norm.Secret,
			Enabled: norm.Enabled,
			Policy: sockudoAppPolicy{
				Limits: sockudoPolicyLimits{
					MaxConnections:           norm.MaxConnections,
					MaxClientEventsPerSecond: norm.MaxClientEventsPerSecond,
				},
				Features: sockudoPolicyFeatures{
					EnableClientMessages:     norm.EnableClientMessages,
					EnableUserAuthentication: norm.EnableUserAuthentication,
				},
				Channels: sockudoPolicyChannels{
					AllowedOrigins: norm.AllowedOrigins,
				},
				Idempotency: sockudoPolicyIdempotency{
					Enabled:    true,
					TTLSeconds: 300,
				},
				ConnectionRecovery: sockudoPolicyRecovery{
					Enabled: false,
				},
			},
		})
	}

	doc := map[string]any{
		"debug":                       false,
		"host":                        "0.0.0.0",
		"port":                        wsPort,
		"mode":                        "development",
		"path_prefix":                 "/",
		"shutdown_grace_period":       2,
		"websocket_max_payload_kb":    64,
		"user_authentication_timeout": 3600,
		"activity_timeout":            120,
		"adapter": map[string]any{
			"driver":                 "local",
			"enable_socket_counting": true,
		},
		"app_manager": map[string]any{
			"driver": "memory",
			"array": map[string]any{
				"apps": configApps,
			},
			"cache": map[string]any{
				"enabled": false,
				"ttl":     300,
			},
		},
		"cache": map[string]any{
			"driver": "memory",
			"memory": map[string]any{
				"ttl":              300,
				"cleanup_interval": 60,
				"max_capacity":     10000,
			},
		},
		"queue": map[string]any{
			"driver": "memory",
		},
		"rate_limiter": map[string]any{
			"enabled": false,
			"driver":  "memory",
		},
		"metrics": map[string]any{
			"enabled": true,
			"driver":  "prometheus",
			"host":    "0.0.0.0",
			"port":    metricsPort,
			"prometheus": map[string]any{
				"prefix": "sockudo_",
			},
		},
		"ssl": map[string]any{
			"enabled": false,
		},
		"cors": map[string]any{
			"credentials":     true,
			"origin":          []string{"*"},
			"methods":         []string{"GET", "POST", "OPTIONS"},
			"allowed_headers": []string{"Authorization", "Content-Type", "X-Requested-With", "Accept"},
		},
		"channel_limits": map[string]any{
			"max_name_length": 200,
			"cache_ttl":       3600,
		},
		"event_limits": map[string]any{
			"max_channels_at_once": 100,
			"max_name_length":      200,
			"max_payload_in_kb":    100,
			"max_batch_size":       10,
		},
		"presence": map[string]any{
			"max_members_per_channel": 100,
			"max_member_size_in_kb":   2,
		},
		"http_api": map[string]any{
			"request_limit_in_mb": 10,
		},
		"logging": map[string]any{
			"colors_enabled": false,
			"include_target": true,
		},
		"websocket": map[string]any{
			"max_messages":               1000,
			"max_bytes":                  4194304,
			"disconnect_on_buffer_full":  false,
			"max_message_size":           67108864,
			"max_frame_size":             16777216,
			"write_buffer_size":          16384,
			"max_backpressure":           1048576,
			"auto_ping":                  true,
			"ping_interval":              30,
			"idle_timeout":               120,
			"compression":                "disabled",
		},
	}

	return json.MarshalIndent(doc, "", "  ")
}

func writeSockudoConfigFile(hostDir string, content []byte) error {
	trimmed := strings.TrimSpace(hostDir)
	if trimmed == "" || isNamedVolume(trimmed) {
		return nil
	}
	expanded, err := expandHostVolumePath(trimmed)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(expanded, 0o755); err != nil {
		return fmt.Errorf("create sockudo config directory %q: %w", expanded, err)
	}

	targetPath := filepath.Join(expanded, "config.json")
	tmpPath := targetPath + ".tmp"
	if err := os.WriteFile(tmpPath, content, 0o644); err != nil {
		return fmt.Errorf("write temp sockudo config %q: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("activate sockudo config %q: %w", targetPath, err)
	}
	return nil
}

func (m *managedServiceManager) syncSockudoConfigFileLocked(ctx context.Context, cfg domain.ManagedServiceConfig) error {
	apps, err := m.loadSockudoAppsLocked(ctx, cfg)
	if err != nil {
		return err
	}
	rawJSON, err := buildSockudoConfigJSON(cfg, apps)
	if err != nil {
		return fmt.Errorf("render sockudo config.json: %w", err)
	}
	return writeSockudoConfigFile(cfg.VolumeHostPath, rawJSON)
}

func (m *managedServiceManager) reloadRunningSockudoLocked(ctx context.Context, cfg domain.ManagedServiceConfig) error {
	engine, err := m.resolveActiveEngine(ctx)
	if err != nil {
		return nil
	}
	if engine != string(domain.ContainerEnginePodman) && engine != string(domain.ContainerEngineDocker) {
		return nil
	}
	info, err := m.runner.Inspect(ctx, engine, cfg.ContainerName)
	if err != nil || !info.Running {
		return nil
	}
	return m.runner.Recreate(ctx, engine, cfg)
}

func resolveSockudoAppTarget(cfg domain.ManagedServiceConfig, apps []domain.SockudoApp, requestedAppID string) (sockudoTargetConfig, domain.SockudoApp, error) {
	base := resolveSockudoTarget(cfg)
	if len(apps) == 0 {
		seed := defaultSockudoSeedApp(cfg)
		return base, seed, nil
	}

	reqID := strings.TrimSpace(requestedAppID)
	var selected domain.SockudoApp
	found := false

	if reqID != "" {
		for _, a := range apps {
			if a.ID == reqID {
				selected = a
				found = true
				break
			}
		}
		if !found {
			return sockudoTargetConfig{}, domain.SockudoApp{}, fmt.Errorf("%w: sockudo app %q not found", domain.ErrInvalidState, reqID)
		}
	} else {
		for _, a := range apps {
			if a.Enabled {
				selected = a
				found = true
				break
			}
		}
		if !found {
			selected = apps[0]
		}
	}

	base.appID = selected.ID
	base.appKey = selected.Key
	base.appSecret = selected.Secret
	return base, selected, nil
}

func (m *managedServiceManager) ListSockudoApps(ctx context.Context) ([]domain.SockudoApp, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, _, cfg, err := m.findConfigByIDLocked(ctx, "global-sockudo")
	if err != nil {
		return nil, err
	}
	return m.loadSockudoAppsLocked(ctx, cfg)
}

func (m *managedServiceManager) CreateSockudoApp(ctx context.Context, input domain.SockudoApp) (*domain.SockudoApp, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, _, cfg, err := m.findConfigByIDLocked(ctx, "global-sockudo")
	if err != nil {
		return nil, err
	}
	apps, err := m.loadSockudoAppsLocked(ctx, cfg)
	if err != nil {
		return nil, err
	}

	app := normalizeSockudoApp(input)
	if err := app.Validate(); err != nil {
		return nil, err
	}

	for _, existing := range apps {
		if strings.EqualFold(existing.ID, app.ID) {
			return nil, fmt.Errorf("%w: sockudo app id %q already exists", domain.ErrInvalidState, app.ID)
		}
		if strings.EqualFold(existing.Key, app.Key) {
			return nil, fmt.Errorf("%w: sockudo app key %q already exists", domain.ErrInvalidState, app.Key)
		}
	}

	apps = append(apps, app)
	if err := m.saveSockudoAppsLocked(ctx, apps); err != nil {
		return nil, err
	}
	if err := m.syncSockudoConfigFileLocked(ctx, cfg); err != nil {
		return nil, err
	}
	if err := m.reloadRunningSockudoLocked(ctx, cfg); err != nil {
		return nil, err
	}
	created := app
	return &created, nil
}

func (m *managedServiceManager) UpdateSockudoApp(ctx context.Context, input domain.SockudoApp) (*domain.SockudoApp, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, _, cfg, err := m.findConfigByIDLocked(ctx, "global-sockudo")
	if err != nil {
		return nil, err
	}
	apps, err := m.loadSockudoAppsLocked(ctx, cfg)
	if err != nil {
		return nil, err
	}

	app := normalizeSockudoApp(input)
	if err := app.Validate(); err != nil {
		return nil, err
	}

	foundIdx := -1
	for i, existing := range apps {
		if existing.ID == app.ID {
			foundIdx = i
			continue
		}
		if strings.EqualFold(existing.Key, app.Key) {
			return nil, fmt.Errorf("%w: sockudo app key %q is already used by %q", domain.ErrInvalidState, app.Key, existing.ID)
		}
	}
	if foundIdx == -1 {
		return nil, fmt.Errorf("%w: sockudo app %q not found", domain.ErrInvalidState, app.ID)
	}

	apps[foundIdx] = app
	if err := m.saveSockudoAppsLocked(ctx, apps); err != nil {
		return nil, err
	}
	if err := m.syncSockudoConfigFileLocked(ctx, cfg); err != nil {
		return nil, err
	}
	if err := m.reloadRunningSockudoLocked(ctx, cfg); err != nil {
		return nil, err
	}
	updated := app
	return &updated, nil
}

func (m *managedServiceManager) DeleteSockudoApp(ctx context.Context, appID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	trimmedID := strings.TrimSpace(appID)
	if trimmedID == "" {
		return fmt.Errorf("%w: app id is required", domain.ErrInvalidState)
	}

	_, _, cfg, err := m.findConfigByIDLocked(ctx, "global-sockudo")
	if err != nil {
		return err
	}
	apps, err := m.loadSockudoAppsLocked(ctx, cfg)
	if err != nil {
		return err
	}

	foundIdx := -1
	for i, existing := range apps {
		if existing.ID == trimmedID {
			foundIdx = i
			break
		}
	}
	if foundIdx == -1 {
		return fmt.Errorf("%w: sockudo app %q not found", domain.ErrInvalidState, trimmedID)
	}
	if len(apps) <= 1 {
		return fmt.Errorf("%w: cannot delete the last Sockudo app", domain.ErrInvalidState)
	}

	apps = append(apps[:foundIdx], apps[foundIdx+1:]...)
	if err := m.saveSockudoAppsLocked(ctx, apps); err != nil {
		return err
	}
	if err := m.syncSockudoConfigFileLocked(ctx, cfg); err != nil {
		return err
	}
	return m.reloadRunningSockudoLocked(ctx, cfg)
}

// signPusherQuery builds and signs a Pusher-compatible query string using HMAC-SHA256.
func signPusherQuery(
	method string,
	reqPath string,
	extraParams map[string]string,
	body []byte,
	appKey string,
	appSecret string,
	now time.Time,
) string {
	params := make(map[string]string, len(extraParams)+4)
	for k, v := range extraParams {
		params[k] = v
	}
	params["auth_key"] = appKey
	params["auth_timestamp"] = strconv.FormatInt(now.Unix(), 10)
	params["auth_version"] = "1.0"
	if len(body) > 0 {
		sum := md5.Sum(body)
		params["body_md5"] = hex.EncodeToString(sum[:])
	}

	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})

	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+params[k])
	}
	canonicalQuery := strings.Join(pairs, "&")

	stringToSign := strings.ToUpper(method) + "\n" + reqPath + "\n" + canonicalQuery
	mac := hmac.New(sha256.New, []byte(appSecret))
	_, _ = mac.Write([]byte(stringToSign))
	sig := hex.EncodeToString(mac.Sum(nil))

	return canonicalQuery + "&auth_signature=" + sig
}

// parsePrometheusMetrics parses text exposition lines into structured metric points and summary counters.
func parsePrometheusMetrics(raw string) ([]domain.SockudoMetricPoint, float64, float64, float64, float64) {
	points := make([]domain.SockudoMetricPoint, 0, 32)
	var activeConns, totalMsgs, totalHTTP, memoryMB float64
	var memRSSBytes float64

	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		var name, labels, valPart string
		if braceIdx := strings.IndexByte(trimmed, '{'); braceIdx != -1 {
			endBrace := strings.IndexByte(trimmed[braceIdx:], '}')
			if endBrace == -1 {
				continue
			}
			endBrace += braceIdx
			name = strings.TrimSpace(trimmed[:braceIdx])
			labels = strings.TrimSpace(trimmed[braceIdx+1 : endBrace])
			valPart = strings.TrimSpace(trimmed[endBrace+1:])
		} else {
			fields := strings.Fields(trimmed)
			if len(fields) < 2 {
				continue
			}
			name = fields[0]
			valPart = fields[1]
		}

		valFields := strings.Fields(valPart)
		if len(valFields) == 0 {
			continue
		}
		val, err := strconv.ParseFloat(valFields[0], 64)
		if err != nil {
			continue
		}

		lower := strings.ToLower(name)
		switch {
		case strings.Contains(lower, "connected") || strings.Contains(lower, "active_connections") || strings.HasSuffix(lower, "_connections"):
			activeConns += val
		case strings.Contains(lower, "ws_message") || strings.Contains(lower, "messages_sent") || strings.Contains(lower, "events_triggered"):
			totalMsgs += val
		case strings.Contains(lower, "http_requests") || strings.Contains(lower, "http_calls"):
			totalHTTP += val
		case lower == "process_resident_memory_bytes":
			memRSSBytes = val
		}

		if (strings.HasPrefix(lower, "sockudo_") || strings.HasPrefix(lower, "process_resident_memory_bytes")) && len(points) < sockudoMaxMetricsRows {
			points = append(points, domain.SockudoMetricPoint{
				Name:   name,
				Value:  val,
				Labels: labels,
			})
		}
	}

	if memRSSBytes > 0 {
		memoryMB = memRSSBytes / (1024 * 1024)
	}
	return points, activeConns, totalMsgs, totalHTTP, memoryMB
}

func (m *managedServiceManager) loadSockudoConfigAndApps(ctx context.Context) (domain.ManagedServiceConfig, []domain.SockudoApp, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, _, cfg, err := m.findConfigByIDLocked(ctx, "global-sockudo")
	if err != nil {
		return domain.ManagedServiceConfig{}, nil, err
	}
	apps, err := m.loadSockudoAppsLocked(ctx, cfg)
	if err != nil {
		return domain.ManagedServiceConfig{}, nil, err
	}
	return cfg, apps, nil
}

func (m *managedServiceManager) GetSockudoSnapshot(ctx context.Context, appID string) (domain.SockudoSnapshot, error) {
	cfg, apps, err := m.loadSockudoConfigAndApps(ctx)
	if err != nil {
		return domain.SockudoSnapshot{}, err
	}

	target, selectedApp, targetErr := resolveSockudoAppTarget(cfg, apps, appID)
	if targetErr != nil {
		// Fall back cleanly if a deleted appID was still cached in client state.
		target, selectedApp, _ = resolveSockudoAppTarget(cfg, apps, "")
	}

	httpBase := fmt.Sprintf("http://127.0.0.1:%d", target.httpPort)
	wsURL := fmt.Sprintf("ws://127.0.0.1:%d/app/%s?protocol=7&client=devtool&version=1.0.0", target.httpPort, url.QueryEscape(target.appKey))
	metricsURL := fmt.Sprintf("http://127.0.0.1:%d/metrics", target.metricsPort)

	snap := domain.SockudoSnapshot{
		Healthy:       false,
		HealthMessage: "unreachable",
		AppID:         selectedApp.ID,
		AppKey:        selectedApp.Key,
		Apps:          apps,
		HTTPURL:       httpBase,
		WSURL:         wsURL,
		MetricsURL:    metricsURL,
		Channels:      []domain.SockudoChannelInfo{},
		Metrics:       []domain.SockudoMetricPoint{},
		FetchedAt:     time.Now().Format("15:04:05"),
	}

	client := &http.Client{Timeout: sockudoHTTPTimeout}

	// 1. Probe /up health endpoint
	upStatus, upBody, upErr := fetchLoopbackText(ctx, client, httpBase+"/up")
	if upErr != nil {
		snap.HealthMessage = "Sockudo offline"
		return snap, nil
	}
	snap.Healthy = upStatus >= 200 && upStatus < 300
	if trimmedUp := strings.TrimSpace(upBody); trimmedUp != "" {
		snap.HealthMessage = trimmedUp
	} else {
		snap.HealthMessage = http.StatusText(upStatus)
	}

	// 2. Fetch optional /usage endpoint
	if uStatus, uBody, uErr := fetchLoopbackText(ctx, client, httpBase+"/usage"); uErr == nil && uStatus >= 200 && uStatus < 300 {
		snap.UsageRaw = strings.TrimSpace(uBody)
	}

	// 3. Scrape Prometheus metrics on metricsPort
	if mStatus, mBody, mErr := fetchLoopbackText(ctx, client, metricsURL); mErr == nil && mStatus >= 200 && mStatus < 300 {
		pts, conns, msgs, httpReqs, memMB := parsePrometheusMetrics(mBody)
		snap.Metrics = pts
		snap.ActiveConnections = conns
		snap.TotalMessages = msgs
		snap.TotalHTTPRequests = httpReqs
		snap.MemoryMB = memMB
	}

	// 4. Query signed Pusher-compatible channels endpoint for selected app
	if selectedApp.Enabled {
		if channels, chErr := fetchSockudoChannels(ctx, client, httpBase, target); chErr == nil {
			snap.Channels = channels
		}
	}

	return snap, nil
}

func fetchSockudoChannels(ctx context.Context, client *http.Client, httpBase string, target sockudoTargetConfig) ([]domain.SockudoChannelInfo, error) {
	apiPath := fmt.Sprintf("/apps/%s/channels", url.PathEscape(target.appID))
	extra := map[string]string{"info": "user_count,subscription_count"}
	query := signPusherQuery(http.MethodGet, apiPath, extra, nil, target.appKey, target.appSecret, time.Now())

	status, body, err := fetchLoopbackText(ctx, client, httpBase+apiPath+"?"+query)
	if err == nil && status == http.StatusBadRequest {
		query = signPusherQuery(http.MethodGet, apiPath, nil, nil, target.appKey, target.appSecret, time.Now())
		status, body, err = fetchLoopbackText(ctx, client, httpBase+apiPath+"?"+query)
	}
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("channels endpoint HTTP %d: %s", status, strings.TrimSpace(body))
	}

	var parsed struct {
		Channels map[string]struct {
			Occupied          *bool `json:"occupied"`
			SubscriptionCount int   `json:"subscription_count"`
			UserCount         int   `json:"user_count"`
		} `json:"channels"`
	}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		return nil, fmt.Errorf("decode channels JSON: %w", err)
	}

	names := make([]string, 0, len(parsed.Channels))
	for name := range parsed.Channels {
		names = append(names, name)
	}
	slices.Sort(names)

	out := make([]domain.SockudoChannelInfo, 0, len(names))
	for _, name := range names {
		meta := parsed.Channels[name]
		occupied := true
		if meta.Occupied != nil {
			occupied = *meta.Occupied
		}
		out = append(out, domain.SockudoChannelInfo{
			Name:              name,
			Occupied:          occupied,
			SubscriptionCount: meta.SubscriptionCount,
			UserCount:         meta.UserCount,
		})
	}
	return out, nil
}

func (m *managedServiceManager) TriggerSockudoEvent(ctx context.Context, req domain.SockudoTriggerRequest) (domain.SockudoTriggerResult, error) {
	ch := strings.TrimSpace(req.Channel)
	ev := strings.TrimSpace(req.Event)
	if !reSockudoChannel.MatchString(ch) {
		return domain.SockudoTriggerResult{}, fmt.Errorf("%w: invalid channel name %q", domain.ErrInvalidState, req.Channel)
	}
	if ev == "" || len(ev) > 200 || strings.ContainsAny(ev, "\r\n\x00") {
		return domain.SockudoTriggerResult{}, fmt.Errorf("%w: invalid event name %q", domain.ErrInvalidState, req.Event)
	}

	dataPayload := strings.TrimSpace(req.Data)
	if dataPayload == "" {
		dataPayload = "{}"
	}

	cfg, apps, err := m.loadSockudoConfigAndApps(ctx)
	if err != nil {
		return domain.SockudoTriggerResult{}, err
	}
	target, selectedApp, err := resolveSockudoAppTarget(cfg, apps, req.AppID)
	if err != nil {
		return domain.SockudoTriggerResult{}, err
	}
	if !selectedApp.Enabled {
		return domain.SockudoTriggerResult{}, fmt.Errorf("%w: sockudo app %q is disabled", domain.ErrInvalidState, selectedApp.ID)
	}

	httpBase := fmt.Sprintf("http://127.0.0.1:%d", target.httpPort)
	apiPath := fmt.Sprintf("/apps/%s/events", url.PathEscape(target.appID))

	bodyStruct := struct {
		Name     string   `json:"name"`
		Channels []string `json:"channels"`
		Data     string   `json:"data"`
		SocketID string   `json:"socket_id,omitempty"`
	}{
		Name:     ev,
		Channels: []string{ch},
		Data:     dataPayload,
		SocketID: strings.TrimSpace(req.SocketID),
	}
	bodyBytes, err := json.Marshal(bodyStruct)
	if err != nil {
		return domain.SockudoTriggerResult{}, err
	}

	query := signPusherQuery(http.MethodPost, apiPath, nil, bodyBytes, target.appKey, target.appSecret, time.Now())
	start := time.Now()
	client := &http.Client{Timeout: sockudoHTTPTimeout}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, httpBase+apiPath+"?"+query, bytes.NewReader(bodyBytes))
	if err != nil {
		return domain.SockudoTriggerResult{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(httpReq)
	if err != nil {
		return domain.SockudoTriggerResult{}, fmt.Errorf("sockudo trigger failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, sockudoMaxRespBytes))
	durationMs := time.Since(start).Milliseconds()

	result := domain.SockudoTriggerResult{
		StatusCode:   resp.StatusCode,
		ResponseBody: strings.TrimSpace(string(respBytes)),
		DurationMs:   durationMs,
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("sockudo returned HTTP %d: %s", resp.StatusCode, result.ResponseBody)
	}
	return result, nil
}

func (m *managedServiceManager) TerminateSockudoUser(ctx context.Context, appID string, userID string) error {
	trimmed := strings.TrimSpace(userID)
	if !reSockudoUserID.MatchString(trimmed) {
		return fmt.Errorf("%w: invalid user_id %q", domain.ErrInvalidState, userID)
	}

	cfg, apps, err := m.loadSockudoConfigAndApps(ctx)
	if err != nil {
		return err
	}
	target, selectedApp, err := resolveSockudoAppTarget(cfg, apps, appID)
	if err != nil {
		return err
	}
	if !selectedApp.Enabled {
		return fmt.Errorf("%w: sockudo app %q is disabled", domain.ErrInvalidState, selectedApp.ID)
	}

	httpBase := fmt.Sprintf("http://127.0.0.1:%d", target.httpPort)
	apiPath := fmt.Sprintf("/apps/%s/users/%s/terminate_connections", url.PathEscape(target.appID), url.PathEscape(trimmed))

	bodyBytes := []byte("{}")
	query := signPusherQuery(http.MethodPost, apiPath, nil, bodyBytes, target.appKey, target.appSecret, time.Now())
	client := &http.Client{Timeout: sockudoHTTPTimeout}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, httpBase+apiPath+"?"+query, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("sockudo terminate user failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, sockudoMaxRespBytes))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("sockudo terminate returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	return nil
}

func fetchLoopbackText(ctx context.Context, client *http.Client, targetURL string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, sockudoMaxRespBytes))
	if err != nil {
		return resp.StatusCode, "", err
	}
	return resp.StatusCode, string(bodyBytes), nil
}
