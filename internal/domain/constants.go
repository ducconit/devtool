package domain

// Agent Types & Statuses
type AgentType string

const (
	AgentTypeAntigravity AgentType = "antigravity"
	AgentTypeClaudeCode  AgentType = "claude-code"
	AgentTypeAider       AgentType = "aider"
	AgentTypeCodex       AgentType = "codex"
	AgentTypeCustom      AgentType = "custom"
)

type AgentStatus string

const (
	AgentStatusRunning AgentStatus = "running"
	AgentStatusStopped AgentStatus = "stopped"
	AgentStatusError   AgentStatus = "error"
)

// Service Types & Statuses
type ServiceType string

const (
	ServiceTypeDocker  ServiceType = "docker"
	ServiceTypeTunnel  ServiceType = "tunnel"
	ServiceTypeProcess ServiceType = "process"
	ServiceTypeProxy   ServiceType = "proxy"
)

type ServiceStatus string

const (
	ServiceStatusActive   ServiceStatus = "active"
	ServiceStatusStopped  ServiceStatus = "stopped"
	ServiceStatusDegraded ServiceStatus = "degraded"
)

// Domain Providers & Statuses
type DomainProvider string

const (
	DomainProviderLocal      DomainProvider = "local"
	DomainProviderCloudflare DomainProvider = "cloudflare"
	DomainProviderDuckDNS    DomainProvider = "duckdns"
	DomainProviderCustom     DomainProvider = "custom"
)

type DomainStatus string

const (
	DomainStatusActive   DomainStatus = "active"
	DomainStatusInactive DomainStatus = "inactive"
)

// Environments
type Environment string

const (
	EnvLocal      Environment = "local"
	EnvStaging    Environment = "staging"
	EnvProduction Environment = "production"
)

// Server Auth Types & Statuses
type ServerAuthType string

const (
	ServerAuthSSHKey   ServerAuthType = "ssh_key"
	ServerAuthPassword ServerAuthType = "password"
	ServerAuthAgent    ServerAuthType = "agent"
)

type ServerStatus string

const (
	ServerStatusOnline  ServerStatus = "online"
	ServerStatusOffline ServerStatus = "offline"
	ServerStatusUnknown ServerStatus = "unknown"
)

// Container Engine Choices
type ContainerEngine string

const (
	ContainerEngineAuto   ContainerEngine = "auto"
	ContainerEnginePodman ContainerEngine = "podman"
	ContainerEngineDocker ContainerEngine = "docker"
	ContainerEngineNone   ContainerEngine = "none"
)

// Settings Keys
type SettingKey string

const (
	SettingKeyTheme           SettingKey = "app_theme"
	SettingKeyFontSize        SettingKey = "app_font_size"
	SettingKeyFontFamily      SettingKey = "app_font_family"
	SettingKeyContainerEngine SettingKey = "container_engine"
	SettingKeyAutostart       SettingKey = "autostart_enabled"
	SettingKeyRunInBackground SettingKey = "run_in_background"
	SettingKeyStartMinimized  SettingKey = "start_minimized"
)

// Appearance & Operational Constants
const (
	DefaultTheme           = "dracula"
	DefaultFontSize        = "system"
	MinFontSize            = 10
	MaxFontSize            = 24
	DefaultFontFamily      = "JetBrains Mono"
	DefaultSSHPort         = 22
	DefaultRunInBackground = true
	DefaultAutostart       = false
	DefaultStartMinimized  = false
)
