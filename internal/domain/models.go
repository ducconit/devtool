package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyID      = errors.New("id cannot be empty")
	ErrEmptyName    = errors.New("name cannot be empty")
	ErrInvalidPort  = errors.New("port must be between 1 and 65535")
	ErrEmptyHost    = errors.New("host cannot be empty")
	ErrEmptyDSN     = errors.New("dsn string cannot be empty")
	ErrEmptyDomain  = errors.New("domain name cannot be empty")
	ErrInvalidState = errors.New("invalid state or configuration")
)

// Agent represents an autonomous or CLI terminal agent configuration and state.
type Agent struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // e.g. antigravity, claude-code, aider, codex, custom
	Command   string    `json:"command"`
	WorkDir   string    `json:"work_dir"`
	Status    string    `json:"status"` // running, stopped, error
	EnvVars   string    `json:"env_vars"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ServiceItem represents a local/remote DevOps service (Docker container, local proxy, tunnel).
type ServiceItem struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // docker, tunnel, process, proxy
	Port      int64     `json:"port"`
	TargetURL string    `json:"target_url"`
	Status    string    `json:"status"` // active, stopped, degraded
	Metadata  string    `json:"metadata"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DomainItem represents a managed local or external domain and DNS route.
type DomainItem struct {
	ID         string    `json:"id"`
	DomainName string    `json:"domain_name"`
	TargetIP   string    `json:"target_ip"`
	Provider   string    `json:"provider"` // local, cloudflare, duckdns, custom
	Status     string    `json:"status"`   // active, inactive
	SSLEnabled bool      `json:"ssl_enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// DSNRecord represents a managed connection string or credentials profile.
type DSNRecord struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ServiceType string    `json:"service_type"` // postgres, mysql, sqlite, redis, s3, etc.
	RawDSN      string    `json:"raw_dsn"`
	Environment string    `json:"environment"` // local, staging, production
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ServerItem represents a managed remote VPS, hosting, or SSH target.
type ServerItem struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Host      string    `json:"host"`
	Port      int64     `json:"port"`
	User      string    `json:"user"`
	AuthType  string    `json:"auth_type"` // ssh_key, password, agent
	KeyPath   string    `json:"key_path"`
	Status    string    `json:"status"` // online, offline, unknown
	Tags      string    `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SystemStats represents the host machine's local operational metrics.
type SystemStats struct {
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Hostname    string `json:"hostname"`
	NumCPU      int    `json:"num_cpu"`
	GoVersion   string `json:"go_version"`
	MemoryAlloc uint64 `json:"memory_alloc_mb"`
	MemoryTotal uint64 `json:"memory_total_mb"`
}

// ContainerEngineInfo describes local virtualization engine detection and preference.
type ContainerEngineInfo struct {
	SelectedEngine string `json:"selected_engine"` // "auto", "podman", "docker"
	ActiveEngine   string `json:"active_engine"`   // resolved actual engine: "podman", "docker", "none"
	DockerFound    bool   `json:"docker_found"`
	DockerVersion  string `json:"docker_version"`
	PodmanFound    bool   `json:"podman_found"`
	PodmanVersion  string `json:"podman_version"`
}

// TelemetryInfo represents developer telemetry status, reflecting release build constraints.
type TelemetryInfo struct {
	IsProductionBuild bool   `json:"is_production_build"`
	MasterEnabled     bool   `json:"master_enabled"`
	TracingEnabled    bool   `json:"tracing_enabled"`
	ProfilingEnabled  bool   `json:"profiling_enabled"`
	PprofEnabled      bool   `json:"pprof_enabled"`
	OtlpEndpoint      string `json:"otlp_endpoint"`
	PyroscopeServer   string `json:"pyroscope_server"`
	PprofAddr         string `json:"pprof_addr"`
}

// GeneralSettings represents OS-level workstation integration options.
type GeneralSettings struct {
	AutostartEnabled bool `json:"autostart_enabled"`
	RunInBackground  bool `json:"run_in_background"`
	StartMinimized   bool `json:"start_minimized"`
}

// Validate checks business invariants for an Agent.
func (a *Agent) Validate() error {
	if strings.TrimSpace(a.ID) == "" {
		return ErrEmptyID
	}
	if strings.TrimSpace(a.Name) == "" {
		return ErrEmptyName
	}
	return nil
}

// Validate checks business invariants for a ServiceItem.
func (s *ServiceItem) Validate() error {
	if strings.TrimSpace(s.ID) == "" {
		return ErrEmptyID
	}
	if strings.TrimSpace(s.Name) == "" {
		return ErrEmptyName
	}
	if s.Port < 0 || s.Port > 65535 {
		return ErrInvalidPort
	}
	return nil
}

// Validate checks business invariants for a DomainItem.
func (d *DomainItem) Validate() error {
	if strings.TrimSpace(d.ID) == "" {
		return ErrEmptyID
	}
	if strings.TrimSpace(d.DomainName) == "" {
		return ErrEmptyDomain
	}
	return nil
}

// Validate checks business invariants for a DSNRecord.
func (r *DSNRecord) Validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return ErrEmptyID
	}
	if strings.TrimSpace(r.Name) == "" {
		return ErrEmptyName
	}
	if strings.TrimSpace(r.RawDSN) == "" {
		return ErrEmptyDSN
	}
	return nil
}

// Validate checks business invariants for a ServerItem.
func (s *ServerItem) Validate() error {
	if strings.TrimSpace(s.ID) == "" {
		return ErrEmptyID
	}
	if strings.TrimSpace(s.Name) == "" {
		return ErrEmptyName
	}
	if strings.TrimSpace(s.Host) == "" {
		return ErrEmptyHost
	}
	if s.Port <= 0 || s.Port > 65535 {
		return ErrInvalidPort
	}
	return nil
}
