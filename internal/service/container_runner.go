package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"devtool/internal/domain"
)

const (
	containerRunTimeout  = 120 * time.Second
	containerCmdTimeout  = 20 * time.Second
	containerExecTimeout = 15 * time.Second
	maxExecOutputBytes   = 64 * 1024
	maxExecCommandBytes  = 4096
)

type osContainerRunner struct{}

// NewOSContainerRunner returns a ContainerRunner backed by local docker/podman CLI binaries.
func NewOSContainerRunner() ContainerRunner {
	return &osContainerRunner{}
}

func validateEngineBinary(engine string) (string, error) {
	switch engine {
	case string(domain.ContainerEngineDocker), string(domain.ContainerEnginePodman):
		binPath, err := exec.LookPath(engine)
		if err != nil {
			return "", fmt.Errorf("container engine %q not found on PATH: %w", engine, err)
		}
		return binPath, nil
	default:
		return "", fmt.Errorf("%w: unsupported container engine %q", domain.ErrInvalidState, engine)
	}
}

func expandHostVolumePath(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if strings.ContainsRune(trimmed, '\x00') {
		return "", fmt.Errorf("%w: volume host path contains NUL byte", domain.ErrInvalidState)
	}
	normalized := strings.ReplaceAll(trimmed, "\\", "/")
	for _, seg := range strings.Split(normalized, "/") {
		if seg == ".." {
			return "", fmt.Errorf("%w: volume host path cannot contain '..' traversal", domain.ErrInvalidState)
		}
	}

	if trimmed == "~" || strings.HasPrefix(trimmed, "~/") || strings.HasPrefix(trimmed, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory for volume path: %w", err)
		}
		rel := strings.TrimPrefix(trimmed, "~")
		rel = strings.TrimLeft(rel, `/\`)
		if rel == "" {
			return filepath.Clean(home), nil
		}
		return filepath.Clean(filepath.Join(home, rel)), nil
	}

	return filepath.Clean(trimmed), nil
}

func isNamedVolume(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	if strings.HasPrefix(trimmed, "~") || strings.HasPrefix(trimmed, ".") {
		return false
	}
	return !strings.ContainsAny(trimmed, `/\`)
}

func formatVolumeMountSpec(engine, hostVol, containerPath string, named bool) string {
	cp := strings.TrimSpace(containerPath)
	if !named && engine == string(domain.ContainerEnginePodman) {
		// Rootless Podman maps container UID:GID automatically with :U so non-root images (e.g. rustfs UID 10001) can write to ~/.devtool/volumes.
		return fmt.Sprintf("%s:%s:U", hostVol, cp)
	}
	return fmt.Sprintf("%s:%s", hostVol, cp)
}

func qualifyImageName(engine, image string) string {
	trimmed := strings.TrimSpace(image)
	if trimmed == "" || engine != string(domain.ContainerEnginePodman) {
		return trimmed
	}
	slashIdx := strings.IndexByte(trimmed, '/')
	if slashIdx == -1 {
		return "docker.io/library/" + trimmed
	}
	firstSeg := trimmed[:slashIdx]
	if firstSeg == "localhost" || strings.ContainsAny(firstSeg, ".:") {
		return trimmed
	}
	return "docker.io/" + trimmed
}

func isContainerNotFoundErr(output string) bool {
	lower := strings.ToLower(output)
	return strings.Contains(lower, "no such container") ||
		strings.Contains(lower, "no such object") ||
		strings.Contains(lower, "not found") ||
		strings.Contains(lower, "unable to find") ||
		strings.Contains(lower, "error inspecting object")
}

func formatContainerUptime(startedAt time.Time, running bool) string {
	if !running {
		return "stopped"
	}
	if startedAt.IsZero() || startedAt.Year() <= 1 {
		return "running"
	}
	d := time.Since(startedAt)
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		hours := int(d.Hours())
		mins := int(d.Minutes()) % 60
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	return fmt.Sprintf("%dd %dh", days, hours)
}

func (r *osContainerRunner) runCLI(ctx context.Context, timeout time.Duration, engine string, args ...string) (string, error) {
	binPath, err := validateEngineBinary(engine)
	if err != nil {
		return "", err
	}

	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, binPath, args...)
	out, err := cmd.CombinedOutput()
	outStr := strings.TrimSpace(string(out))
	if err != nil {
		if outStr != "" {
			return outStr, fmt.Errorf("%s %s failed: %s (%w)", engine, strings.Join(args[:minInt(len(args), 2)], " "), outStr, err)
		}
		return outStr, fmt.Errorf("%s failed: %w", engine, err)
	}
	return outStr, nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (r *osContainerRunner) EnsureNetwork(ctx context.Context, engine, network string) error {
	netName := strings.TrimSpace(network)
	if netName == "" {
		return nil
	}
	if _, err := r.runCLI(ctx, containerCmdTimeout, engine, "network", "inspect", netName); err == nil {
		return nil
	}
	_, err := r.runCLI(ctx, containerCmdTimeout, engine, "network", "create", netName)
	return err
}

func (r *osContainerRunner) Inspect(ctx context.Context, engine, containerName string) (ContainerInspectInfo, error) {
	if strings.TrimSpace(containerName) == "" {
		return ContainerInspectInfo{}, fmt.Errorf("%w: empty container name", domain.ErrInvalidState)
	}

	out, err := r.runCLI(
		ctx,
		containerCmdTimeout,
		engine,
		"inspect",
		"--format",
		"{{.Id}}|{{.State.Running}}|{{.State.Status}}|{{.State.StartedAt}}",
		containerName,
	)
	if err != nil {
		if isContainerNotFoundErr(out) || isContainerNotFoundErr(err.Error()) {
			return ContainerInspectInfo{
				Exists: false,
				Status: "not_created",
				Uptime: "stopped",
			}, nil
		}
		return ContainerInspectInfo{}, err
	}

	parts := strings.SplitN(strings.TrimSpace(out), "|", 4)
	if len(parts) < 4 {
		return ContainerInspectInfo{}, fmt.Errorf("unexpected inspect output for %s: %q", containerName, out)
	}

	running := strings.EqualFold(strings.TrimSpace(parts[1]), "true")
	status := strings.TrimSpace(parts[2])
	if status == "" {
		if running {
			status = "running"
		} else {
			status = "stopped"
		}
	}

	var startedAt time.Time
	rawTS := strings.TrimSpace(parts[3])
	if rawTS != "" {
		if parsed, parseErr := time.Parse(time.RFC3339Nano, rawTS); parseErr == nil {
			startedAt = parsed
		}
	}

	cid := strings.TrimSpace(parts[0])
	if len(cid) > 12 {
		cid = cid[:12]
	}

	return ContainerInspectInfo{
		Exists:      true,
		Running:     running,
		Status:      status,
		ContainerID: cid,
		StartedAt:   startedAt,
		Uptime:      formatContainerUptime(startedAt, running),
	}, nil
}

func (r *osContainerRunner) runContainer(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	if cfg.Network != "" {
		if err := r.EnsureNetwork(ctx, engine, cfg.Network); err != nil {
			return err
		}
	}

	args := []string{
		"run", "-d",
		"--name", cfg.ContainerName,
		"--label", "devtool.managed=true",
		"--label", "devtool.service_id=" + cfg.ID,
	}

	if cfg.Network != "" {
		args = append(args, "--network", cfg.Network)
	}
	if cfg.RestartPolicy != "" && cfg.RestartPolicy != "no" {
		args = append(args, "--restart", cfg.RestartPolicy)
	}
	if cfg.MemoryLimitMB > 0 {
		args = append(args, "-m", fmt.Sprintf("%dm", cfg.MemoryLimitMB))
	}

	for _, p := range cfg.Ports {
		hostIP := strings.TrimSpace(p.HostIP)
		if hostIP == "" {
			hostIP = "127.0.0.1"
		}
		proto := strings.ToLower(strings.TrimSpace(p.Protocol))
		mapping := fmt.Sprintf("%s:%d:%d", hostIP, p.HostPort, p.ContainerPort)
		if proto == "udp" {
			mapping += "/udp"
		}
		args = append(args, "-p", mapping)
	}

	var redisPassword string
	var valkeyPassword string
	var vmagentRemoteWriteURL string
	for _, e := range cfg.EnvVars {
		args = append(args, "-e", fmt.Sprintf("%s=%s", e.Key, e.Value))
		switch e.Key {
		case "REDIS_PASSWORD":
			redisPassword = e.Value
		case "VALKEY_PASSWORD":
			valkeyPassword = e.Value
		case "VMAGENT_REMOTE_WRITE_URL":
			vmagentRemoteWriteURL = strings.TrimSpace(e.Value)
		}
	}

	if strings.TrimSpace(cfg.VolumeHostPath) != "" && strings.TrimSpace(cfg.VolumeContainerPath) != "" {
		named := isNamedVolume(cfg.VolumeHostPath)
		hostVol := strings.TrimSpace(cfg.VolumeHostPath)
		if !named {
			var volErr error
			hostVol, volErr = expandHostVolumePath(cfg.VolumeHostPath)
			if volErr != nil {
				return volErr
			}
			if mkErr := os.MkdirAll(hostVol, 0o755); mkErr != nil {
				return fmt.Errorf("create volume directory %q: %w", hostVol, mkErr)
			}
			// Docker lacks :U ownership mapping; ensure non-root images without root entrypoint can write.
			if engine == string(domain.ContainerEngineDocker) && isDockerWritableVolumeService(cfg.ID) {
				_ = os.Chmod(hostVol, 0o777)
			}
			if seedErr := EnsureServiceBootstrapFiles(cfg.ID, hostVol); seedErr != nil {
				return seedErr
			}
		}
		args = append(args, "-v", formatVolumeMountSpec(engine, hostVol, cfg.VolumeContainerPath, named))
	}

	args = append(args, qualifyImageName(engine, cfg.Image))

	// Service-specific runtime flags appended after the image name.
	switch cfg.ID {
	case "global-redis":
		if redisPassword != "" {
			args = append(args, "redis-server", "--appendonly", "yes", "--requirepass", redisPassword)
		}
	case "global-valkey":
		if valkeyPassword != "" {
			args = append(args, "valkey-server", "--appendonly", "yes", "--requirepass", valkeyPassword)
		}
	case "global-victoriametrics":
		dataPath := strings.TrimSpace(cfg.VolumeContainerPath)
		if dataPath == "" {
			dataPath = "/victoria-metrics-data"
		}
		args = append(args, "-storageDataPath="+dataPath)
	case "global-victorialogs":
		dataPath := strings.TrimSpace(cfg.VolumeContainerPath)
		if dataPath == "" {
			dataPath = "/victoria-logs-data"
		}
		args = append(args, "-storageDataPath="+dataPath)
	case "global-vector":
		args = append(args, "-c", "/etc/vector/vector.yaml")
	case "global-vmagent":
		if vmagentRemoteWriteURL == "" {
			vmagentRemoteWriteURL = "http://devtool-victoriametrics:8428/api/v1/write"
		}
		args = append(
			args,
			"-promscrape.config=/etc/vmagent/prometheus.yml",
			"-remoteWrite.url="+vmagentRemoteWriteURL,
			"-remoteWrite.tmpDataPath=/etc/vmagent/tmp",
			"-httpListenAddr=:8429",
		)
	}

	_, err := r.runCLI(ctx, containerRunTimeout, engine, args...)
	return err
}

func (r *osContainerRunner) Start(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	info, err := r.Inspect(ctx, engine, cfg.ContainerName)
	if err != nil {
		return err
	}
	if info.Exists {
		if info.Running {
			return nil
		}
		_, err := r.runCLI(ctx, containerCmdTimeout, engine, "start", cfg.ContainerName)
		return err
	}
	return r.runContainer(ctx, engine, cfg)
}

func (r *osContainerRunner) Stop(ctx context.Context, engine, containerName string) error {
	info, err := r.Inspect(ctx, engine, containerName)
	if err != nil {
		return err
	}
	if !info.Exists || !info.Running {
		return nil
	}
	_, err = r.runCLI(ctx, containerCmdTimeout, engine, "stop", "-t", "10", containerName)
	return err
}

func (r *osContainerRunner) Restart(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	info, err := r.Inspect(ctx, engine, cfg.ContainerName)
	if err != nil {
		return err
	}
	if info.Exists {
		_, err := r.runCLI(ctx, containerCmdTimeout, engine, "restart", "-t", "10", cfg.ContainerName)
		return err
	}
	return r.runContainer(ctx, engine, cfg)
}

func (r *osContainerRunner) Recreate(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	info, err := r.Inspect(ctx, engine, cfg.ContainerName)
	if err != nil {
		return err
	}
	if info.Exists {
		if _, rmErr := r.runCLI(ctx, containerCmdTimeout, engine, "rm", "-f", cfg.ContainerName); rmErr != nil {
			if !isContainerNotFoundErr(rmErr.Error()) {
				return rmErr
			}
		}
	}
	return r.runContainer(ctx, engine, cfg)
}

// ResolveResettableHostVolumePath validates that rawHostPath resolves strictly inside ~/.devtool/volumes and is not a symlink.
func ResolveResettableHostVolumePath(rawHostPath string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory for volume reset: %w", err)
	}
	volumesRoot := filepath.Clean(filepath.Join(home, ".devtool", "volumes"))
	return resolveResettableHostVolumePathWithRoot(rawHostPath, volumesRoot)
}

func resolveResettableHostVolumePathWithRoot(rawHostPath, volumesRoot string) (string, error) {
	if strings.TrimSpace(rawHostPath) == "" {
		return "", fmt.Errorf("%w: volume host path is required for reset", domain.ErrInvalidState)
	}
	expanded, err := expandHostVolumePath(rawHostPath)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(expanded) {
		return "", fmt.Errorf("%w: refusing to wipe non-absolute volume path %q", domain.ErrInvalidState, rawHostPath)
	}

	cleanRoot := filepath.Clean(volumesRoot)
	rel, relErr := filepath.Rel(cleanRoot, expanded)
	if relErr != nil || rel == "" || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: refusing to wipe volume %q outside %q", domain.ErrInvalidState, expanded, cleanRoot)
	}

	if info, lstatErr := os.Lstat(expanded); lstatErr == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("%w: refusing to wipe symlinked volume %q", domain.ErrInvalidState, expanded)
		}
	} else if !errors.Is(lstatErr, os.ErrNotExist) {
		return "", fmt.Errorf("inspect volume %q: %w", expanded, lstatErr)
	}
	return expanded, nil
}

func isVolumeNotFoundErr(text string) bool {
	lower := strings.ToLower(text)
	return strings.Contains(lower, "no such volume") || strings.Contains(lower, "not found")
}

func (r *osContainerRunner) wipeServiceVolume(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error {
	rawHost := strings.TrimSpace(cfg.VolumeHostPath)
	if rawHost == "" {
		return nil
	}

	if isNamedVolume(rawHost) {
		if !strings.HasPrefix(rawHost, "devtool-") {
			return fmt.Errorf("%w: refusing to wipe non-devtool named volume %q", domain.ErrInvalidState, rawHost)
		}
		if _, rmErr := r.runCLI(ctx, containerCmdTimeout, engine, "volume", "rm", "-f", rawHost); rmErr != nil {
			if !isVolumeNotFoundErr(rmErr.Error()) {
				return rmErr
			}
		}
		return nil
	}

	expanded, err := ResolveResettableHostVolumePath(rawHost)
	if err != nil {
		return err
	}
	if _, statErr := os.Stat(expanded); errors.Is(statErr, os.ErrNotExist) {
		return nil
	}

	rmErr := os.RemoveAll(expanded)
	if rmErr != nil && engine == string(domain.ContainerEnginePodman) {
		// Rootless Podman :U volumes may contain subuid-owned files that require podman unshare to remove.
		_, unshareErr := r.runCLI(ctx, containerCmdTimeout, engine, "unshare", "rm", "-rf", "--", expanded)
		if unshareErr == nil {
			rmErr = nil
		}
	}
	if _, afterErr := os.Stat(expanded); !errors.Is(afterErr, os.ErrNotExist) {
		if rmErr != nil {
			return fmt.Errorf("wipe service volume %q: %w", expanded, rmErr)
		}
		return fmt.Errorf("wipe service volume %q: directory still exists", expanded)
	}
	return nil
}

// Reset stops/removes the existing container, wipes its DevTool-managed volume cleanly, and starts a fresh container.
func (r *osContainerRunner) Reset(ctx context.Context, engine string, cfg domain.ManagedServiceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	info, err := r.Inspect(ctx, engine, cfg.ContainerName)
	if err != nil {
		return err
	}
	if info.Exists {
		if _, rmErr := r.runCLI(ctx, containerCmdTimeout, engine, "rm", "-f", cfg.ContainerName); rmErr != nil {
			if !isContainerNotFoundErr(rmErr.Error()) {
				return rmErr
			}
		}
	}
	if err := r.wipeServiceVolume(ctx, engine, cfg); err != nil {
		return err
	}
	return r.runContainer(ctx, engine, cfg)
}

func (r *osContainerRunner) Logs(ctx context.Context, engine, containerName string, tail int) ([]domain.ManagedServiceLogLine, error) {
	if tail <= 0 {
		tail = 120
	} else if tail < 10 {
		tail = 10
	} else if tail > 500 {
		tail = 500
	}

	out, err := r.runCLI(ctx, containerCmdTimeout, engine, "logs", "--timestamps", "--tail", strconv.Itoa(tail), containerName)
	if err != nil {
		if isContainerNotFoundErr(out) || isContainerNotFoundErr(err.Error()) {
			return []domain.ManagedServiceLogLine{}, nil
		}
		return nil, err
	}
	if out == "" {
		return []domain.ManagedServiceLogLine{}, nil
	}

	rawLines := strings.Split(out, "\n")
	parsed := make([]domain.ManagedServiceLogLine, 0, len(rawLines))
	for _, raw := range rawLines {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parsed = append(parsed, parseContainerLogLine(line))
	}
	return parsed, nil
}

func parseContainerLogLine(line string) domain.ManagedServiceLogLine {
	ts := "--:--:--"
	msg := line

	if idx := strings.IndexByte(line, ' '); idx > 0 {
		candidateTS := line[:idx]
		if parsedTime, err := time.Parse(time.RFC3339Nano, candidateTS); err == nil {
			ts = parsedTime.Local().Format("15:04:05")
			msg = strings.TrimSpace(line[idx+1:])
		}
	}

	level := "INFO"
	upper := strings.ToUpper(msg)
	switch {
	case strings.Contains(upper, "ERROR") || strings.Contains(upper, "FATAL") || strings.Contains(upper, "PANIC") || strings.Contains(upper, "ERR "):
		level = "ERROR"
	case strings.Contains(upper, "WARN") || strings.Contains(upper, "WARNING"):
		level = "WARN"
	}

	return domain.ManagedServiceLogLine{
		Timestamp: ts,
		Level:     level,
		Message:   msg,
	}
}

func (r *osContainerRunner) Exec(ctx context.Context, engine, containerName, command string) (domain.ManagedServiceExecResult, error) {
	trimmed := strings.TrimSpace(command)
	if trimmed == "" {
		return domain.ManagedServiceExecResult{}, fmt.Errorf("%w: exec command cannot be empty", domain.ErrInvalidState)
	}
	if len(trimmed) > maxExecCommandBytes || strings.ContainsRune(trimmed, '\x00') {
		return domain.ManagedServiceExecResult{}, fmt.Errorf("%w: invalid exec command length or NUL byte", domain.ErrInvalidState)
	}

	binPath, err := validateEngineBinary(engine)
	if err != nil {
		return domain.ManagedServiceExecResult{}, err
	}

	start := time.Now()
	cmdCtx, cancel := context.WithTimeout(ctx, containerExecTimeout)
	defer cancel()

	// Invoking sh -c inside an already isolated devtool-* container (never on the host).
	cmd := exec.CommandContext(cmdCtx, binPath, "exec", containerName, "sh", "-c", trimmed)

	stdoutBuf := &cappedBuffer{max: maxExecOutputBytes}
	stderrBuf := &cappedBuffer{max: maxExecOutputBytes}
	cmd.Stdout = stdoutBuf
	cmd.Stderr = stderrBuf

	runErr := cmd.Run()
	durationMs := time.Since(start).Milliseconds()

	exitCode := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			return domain.ManagedServiceExecResult{}, fmt.Errorf("%s exec failed: %w", engine, runErr)
		}
	}

	return domain.ManagedServiceExecResult{
		Stdout:     strings.TrimRight(stdoutBuf.String(), "\r\n"),
		Stderr:     strings.TrimRight(stderrBuf.String(), "\r\n"),
		ExitCode:   exitCode,
		DurationMs: durationMs,
	}, nil
}

type cappedBuffer struct {
	buf       bytes.Buffer
	max       int
	truncated bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	remaining := c.max - c.buf.Len()
	if remaining <= 0 {
		c.truncated = true
		return len(p), nil
	}
	if len(p) > remaining {
		_, _ = c.buf.Write(p[:remaining])
		c.truncated = true
		return len(p), nil
	}
	_, _ = c.buf.Write(p)
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	s := c.buf.String()
	if c.truncated {
		return s + "\n...[output truncated at 64KB]"
	}
	return s
}

var _ io.Writer = (*cappedBuffer)(nil)

func isDockerWritableVolumeService(serviceID string) bool {
	switch serviceID {
	case "global-rustfs",
		"global-otel",
		"global-grafana",
		"global-victoriametrics",
		"global-victorialogs",
		"global-vector",
		"global-vmagent":
		return true
	default:
		return false
	}
}

const defaultVectorYAML = `api:
  enabled: true
  address: 0.0.0.0:8686

sources:
  internal_metrics:
    type: internal_metrics

sinks:
  console:
    type: console
    inputs:
      - internal_metrics
    encoding:
      codec: json
`

const defaultVmagentPrometheusYAML = `global:
  scrape_interval: 15s

scrape_configs:
  - job_name: "vmagent"
    static_configs:
      - targets: ["127.0.0.1:8429"]
`

const defaultGrafanaDatasourcesYAML = `apiVersion: 1

datasources:
  - name: VictoriaMetrics
    uid: devtool-victoriametrics
    type: prometheus
    access: proxy
    url: http://devtool-victoriametrics:8428
    isDefault: true
    editable: true
    jsonData:
      httpMethod: POST
      timeInterval: 15s

  - name: VictoriaLogs
    uid: devtool-victorialogs
    type: victoriametrics-logs-datasource
    access: proxy
    url: http://devtool-victorialogs:9428
    isDefault: false
    editable: true
`

// EnsureServiceBootstrapFiles seeds default service config files inside hostVol without overwriting existing edits.
func EnsureServiceBootstrapFiles(serviceID, hostVol string) error {
	if strings.TrimSpace(hostVol) == "" {
		return nil
	}

	var targetPath, content string
	switch serviceID {
	case "global-grafana":
		provDir := filepath.Join(hostVol, "provisioning")
		for _, sub := range []string{"datasources", "dashboards", "plugins", "alerting"} {
			if err := os.MkdirAll(filepath.Join(provDir, sub), 0o755); err != nil {
				return fmt.Errorf("create grafana provisioning %s directory: %w", sub, err)
			}
		}
		targetPath = filepath.Join(provDir, "datasources", "devtool-datasources.yaml")
		content = defaultGrafanaDatasourcesYAML
	case "global-vector":
		targetPath = filepath.Join(hostVol, "vector.yaml")
		content = defaultVectorYAML
	case "global-vmagent":
		targetPath = filepath.Join(hostVol, "prometheus.yml")
		content = defaultVmagentPrometheusYAML
		tmpDir := filepath.Join(hostVol, "tmp")
		if err := os.MkdirAll(tmpDir, 0o777); err != nil {
			return fmt.Errorf("create vmagent tmp directory %q: %w", tmpDir, err)
		}
		_ = os.Chmod(tmpDir, 0o777)
	default:
		return nil
	}

	if _, err := os.Stat(targetPath); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat bootstrap config %q: %w", targetPath, err)
	}

	if err := os.WriteFile(targetPath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write bootstrap config %q: %w", targetPath, err)
	}
	return nil
}
