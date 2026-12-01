package domain

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reServiceID      = regexp.MustCompile(`^[a-z0-9-]{2,64}$`)
	reContainerName  = regexp.MustCompile(`^devtool-[a-z0-9][a-z0-9_-]{1,55}$`)
	reContainerImage = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._/:@-]{1,199}$`)
	reNetworkName    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)
	reEnvKey         = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// ManagedServicePort defines a host-to-container port binding for a managed container service.
type ManagedServicePort struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	HostIP        string `json:"host_ip"`
	HostPort      int    `json:"host_port"`
	ContainerPort int    `json:"container_port"`
	Protocol      string `json:"protocol"` // "tcp" or "udp"
}

// ManagedServiceEnv defines a container environment variable entry.
type ManagedServiceEnv struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Value  string `json:"value"`
	Secret bool   `json:"secret,omitempty"`
}

// ManagedServiceConfig holds persistent container configuration for a global DevTool service.
type ManagedServiceConfig struct {
	ID                  string               `json:"id"`
	Name                string               `json:"name"`
	Category            string               `json:"category"` // "database", "storage", "search", "observability", "realtime"
	Version             string               `json:"version"`
	Description         string               `json:"description"`
	ContainerName       string               `json:"container_name"`
	Image               string               `json:"image"`
	Network             string               `json:"network"`
	HasWebUI            bool                 `json:"has_web_ui"`
	WebUIPath           string               `json:"web_ui_path,omitempty"`
	WebUILabel          string               `json:"web_ui_label,omitempty"`
	CompanionUILabel    string               `json:"companion_ui_label,omitempty"`
	DSNTemplate         string               `json:"dsn_template,omitempty"`
	CLICommand          string               `json:"cli_command,omitempty"`
	Ports               []ManagedServicePort `json:"ports"`
	EnvVars             []ManagedServiceEnv  `json:"env_vars"`
	VolumeHostPath      string               `json:"volume_host_path"`
	VolumeContainerPath string               `json:"volume_container_path"`
	MemoryLimitMB       int                  `json:"memory_limit_mb"`
	RestartPolicy       string               `json:"restart_policy"` // "unless-stopped", "always", "no"
	AutoStart           bool                 `json:"auto_start"`
}

// ManagedServiceState combines a service's persistent config with live container runtime inspection state.
type ManagedServiceState struct {
	Config        ManagedServiceConfig `json:"config"`
	Engine        string               `json:"engine"` // "podman", "docker", "none"
	Running       bool                 `json:"running"`
	Status        string               `json:"status"` // "running", "stopped", "exited", "not_created", "engine_unavailable"
	Uptime        string               `json:"uptime"`
	Endpoint      string               `json:"endpoint"`
	WebUIURL      string               `json:"web_ui_url,omitempty"`
	ProxyWebUIURL string               `json:"proxy_web_ui_url,omitempty"`
	ContainerID   string               `json:"container_id,omitempty"`
}

// ManagedServiceLogLine represents a parsed log entry emitted by a managed container.
type ManagedServiceLogLine struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"` // "INFO", "WARN", "ERROR"
	Message   string `json:"message"`
}

// ManagedServiceExecResult contains output from executing a command inside a managed container.
type ManagedServiceExecResult struct {
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	ExitCode   int    `json:"exit_code"`
	DurationMs int64  `json:"duration_ms"`
}

// Validate enforces strict security and operational invariants on a ManagedServiceConfig.
func (c ManagedServiceConfig) Validate() error {
	if !reServiceID.MatchString(c.ID) {
		return fmt.Errorf("%w: invalid service id %q", ErrInvalidState, c.ID)
	}
	if strings.TrimSpace(c.Name) == "" {
		return ErrEmptyName
	}
	if !reContainerName.MatchString(c.ContainerName) {
		return fmt.Errorf("%w: container_name %q must match ^devtool-[a-z0-9][a-z0-9_-]{1,55}$", ErrInvalidState, c.ContainerName)
	}
	if !reContainerImage.MatchString(c.Image) || strings.ContainsAny(c.Image, " \t\r\n\x00") {
		return fmt.Errorf("%w: invalid container image %q", ErrInvalidState, c.Image)
	}
	if c.Network != "" && !reNetworkName.MatchString(c.Network) {
		return fmt.Errorf("%w: invalid network name %q", ErrInvalidState, c.Network)
	}

	if err := validatePorts(c.Ports); err != nil {
		return err
	}
	if err := validateEnvVars(c.EnvVars); err != nil {
		return err
	}
	if err := validateVolumes(c.VolumeHostPath, c.VolumeContainerPath); err != nil {
		return err
	}
	if wp := strings.TrimSpace(c.WebUIPath); wp != "" {
		if !strings.HasPrefix(wp, "/") || strings.ContainsAny(wp, " \t\r\n\x00\\") || hasParentTraversal(wp) {
			return fmt.Errorf("%w: invalid web_ui_path %q", ErrInvalidState, c.WebUIPath)
		}
	}

	if c.MemoryLimitMB != 0 && (c.MemoryLimitMB < 64 || c.MemoryLimitMB > 65536) {
		return fmt.Errorf("%w: memory_limit_mb %d must be 0 or between 64 and 65536", ErrInvalidState, c.MemoryLimitMB)
	}

	switch c.RestartPolicy {
	case "unless-stopped", "always", "no":
	default:
		return fmt.Errorf("%w: unsupported restart_policy %q", ErrInvalidState, c.RestartPolicy)
	}

	return nil
}

func validatePorts(ports []ManagedServicePort) error {
	seenHostPorts := make(map[string]struct{}, len(ports))
	for _, p := range ports {
		hostIP := strings.TrimSpace(p.HostIP)
		if hostIP == "" {
			hostIP = "127.0.0.1"
		}
		switch hostIP {
		case "127.0.0.1", "0.0.0.0", "::1":
		default:
			return fmt.Errorf("%w: host_ip %q not in allowlist (127.0.0.1, 0.0.0.0, ::1)", ErrInvalidState, p.HostIP)
		}
		if p.HostPort < 1 || p.HostPort > 65535 {
			return fmt.Errorf("%w: host_port %d", ErrInvalidPort, p.HostPort)
		}
		if p.ContainerPort < 1 || p.ContainerPort > 65535 {
			return fmt.Errorf("%w: container_port %d", ErrInvalidPort, p.ContainerPort)
		}
		proto := strings.ToLower(strings.TrimSpace(p.Protocol))
		if proto == "" {
			proto = "tcp"
		}
		if proto != "tcp" && proto != "udp" {
			return fmt.Errorf("%w: invalid protocol %q", ErrInvalidState, p.Protocol)
		}
		key := fmt.Sprintf("%s:%d/%s", hostIP, p.HostPort, proto)
		if _, dup := seenHostPorts[key]; dup {
			return fmt.Errorf("%w: duplicate host port binding %s", ErrInvalidState, key)
		}
		seenHostPorts[key] = struct{}{}
	}
	return nil
}

func validateEnvVars(envs []ManagedServiceEnv) error {
	for _, e := range envs {
		if !reEnvKey.MatchString(e.Key) {
			return fmt.Errorf("%w: invalid env key %q", ErrInvalidState, e.Key)
		}
		if strings.ContainsRune(e.Value, '\x00') {
			return fmt.Errorf("%w: env value for %s contains NUL byte", ErrInvalidState, e.Key)
		}
	}
	return nil
}

func validateVolumes(hostPath, containerPath string) error {
	if strings.ContainsRune(hostPath, '\x00') || strings.ContainsRune(containerPath, '\x00') {
		return fmt.Errorf("%w: volume path contains NUL byte", ErrInvalidState)
	}
	if strings.TrimSpace(hostPath) != "" && hasParentTraversal(hostPath) {
		return fmt.Errorf("%w: volume_host_path cannot contain '..' traversal", ErrInvalidState)
	}
	if cp := strings.TrimSpace(containerPath); cp != "" {
		if !strings.HasPrefix(cp, "/") || hasParentTraversal(cp) {
			return fmt.Errorf("%w: volume_container_path %q must start with '/' and contain no '..'", ErrInvalidState, containerPath)
		}
	}
	return nil
}

func hasParentTraversal(raw string) bool {
	normalized := strings.ReplaceAll(raw, "\\", "/")
	for _, seg := range strings.Split(normalized, "/") {
		if seg == ".." {
			return true
		}
	}
	return filepath.Clean(normalized) == ".."
}

// PrimaryEndpoint returns ":<firstHostPort>" or "" when no ports are defined.
func (c ManagedServiceConfig) PrimaryEndpoint() string {
	if len(c.Ports) == 0 {
		return ""
	}
	return fmt.Sprintf(":%d", c.Ports[0].HostPort)
}

// ResolveWebUIHostPort selects the Web UI port mapping and normalizes loopback host access.
func (c ManagedServiceConfig) ResolveWebUIHostPort() (string, int, bool) {
	if !c.HasWebUI || len(c.Ports) == 0 {
		return "", 0, false
	}

	chosen := c.Ports[0]
	for _, p := range c.Ports {
		lower := strings.ToLower(p.Label)
		if strings.Contains(lower, "ui") || strings.Contains(lower, "console") || strings.Contains(lower, "dashboard") {
			chosen = p
			break
		}
	}

	host := strings.TrimSpace(chosen.HostIP)
	if host == "" || host == "0.0.0.0" {
		host = "127.0.0.1"
	} else if host == "::1" {
		host = "[::1]"
	}
	return host, chosen.HostPort, true
}

// ResolveWebUIURL builds the direct HTTP Web UI URL for this service if HasWebUI is enabled.
func (c ManagedServiceConfig) ResolveWebUIURL() string {
	host, port, ok := c.ResolveWebUIHostPort()
	if !ok {
		return ""
	}
	base := fmt.Sprintf("http://%s:%d", host, port)
	if wp := strings.TrimSpace(c.WebUIPath); wp != "" {
		return base + wp
	}
	return base
}
