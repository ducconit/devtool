package domain

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	reSockudoAppID  = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	reSockudoAppKey = regexp.MustCompile(`^[A-Za-z0-9._-]{4,128}$`)
)

// SockudoApp defines a Pusher-compatible application credential & policy entry in Sockudo's config.json.
type SockudoApp struct {
	ID                       string   `json:"id"`
	Name                     string   `json:"name"`
	Key                      string   `json:"key"`
	Secret                   string   `json:"secret"`
	Enabled                  bool     `json:"enabled"`
	MaxConnections           int      `json:"max_connections"`
	MaxClientEventsPerSecond int      `json:"max_client_events_per_second"`
	EnableClientMessages     bool     `json:"enable_client_messages"`
	EnableUserAuthentication bool     `json:"enable_user_authentication"`
	AllowedOrigins           []string `json:"allowed_origins"`
}

// Validate enforces strict schema and safety constraints on a SockudoApp configuration.
func (a SockudoApp) Validate() error {
	id := strings.TrimSpace(a.ID)
	if !reSockudoAppID.MatchString(id) {
		return fmt.Errorf("%w: app id %q must match ^[A-Za-z0-9._-]{1,64}$", ErrInvalidState, a.ID)
	}
	name := strings.TrimSpace(a.Name)
	if len(name) > 100 || strings.ContainsAny(name, "\r\n\x00") {
		return fmt.Errorf("%w: app name %q is invalid", ErrInvalidState, a.Name)
	}
	key := strings.TrimSpace(a.Key)
	if !reSockudoAppKey.MatchString(key) {
		return fmt.Errorf("%w: app key %q must match ^[A-Za-z0-9._-]{4,128}$", ErrInvalidState, a.Key)
	}
	secret := strings.TrimSpace(a.Secret)
	if len(secret) < 4 || len(secret) > 128 || strings.ContainsAny(secret, " \t\r\n\x00") {
		return fmt.Errorf("%w: app secret must be 4..128 non-whitespace characters", ErrInvalidState)
	}
	if a.MaxConnections < 1 || a.MaxConnections > 1000000 {
		return fmt.Errorf("%w: max_connections %d must be between 1 and 1000000", ErrInvalidState, a.MaxConnections)
	}
	if a.MaxClientEventsPerSecond < 1 || a.MaxClientEventsPerSecond > 100000 {
		return fmt.Errorf("%w: max_client_events_per_second %d must be between 1 and 100000", ErrInvalidState, a.MaxClientEventsPerSecond)
	}
	for _, origin := range a.AllowedOrigins {
		trimmed := strings.TrimSpace(origin)
		if trimmed == "" {
			continue
		}
		if len(trimmed) > 256 || strings.ContainsAny(trimmed, "\r\n\x00") {
			return fmt.Errorf("%w: allowed origin %q is invalid", ErrInvalidState, origin)
		}
	}
	return nil
}

// SockudoChannelInfo describes an active channel returned by Sockudo's HTTP REST API.
type SockudoChannelInfo struct {
	Name              string `json:"name"`
	Occupied          bool   `json:"occupied"`
	SubscriptionCount int    `json:"subscription_count,omitempty"`
	UserCount         int    `json:"user_count,omitempty"`
}

// SockudoMetricPoint captures a parsed Prometheus metric sample from Sockudo's metrics endpoint.
type SockudoMetricPoint struct {
	Name   string  `json:"name"`
	Value  float64 `json:"value"`
	Labels string  `json:"labels,omitempty"`
}

// SockudoSnapshot aggregates health, usage, channels, and Prometheus metrics from a local Sockudo node.
type SockudoSnapshot struct {
	Healthy           bool                 `json:"healthy"`
	HealthMessage     string               `json:"health_message"`
	AppID             string               `json:"app_id"`
	AppKey            string               `json:"app_key"`
	Apps              []SockudoApp         `json:"apps"`
	HTTPURL           string               `json:"http_url"`
	WSURL             string               `json:"ws_url"`
	MetricsURL        string               `json:"metrics_url"`
	ActiveConnections float64              `json:"active_connections"`
	TotalMessages     float64              `json:"total_messages"`
	TotalHTTPRequests float64              `json:"total_http_requests"`
	MemoryMB          float64              `json:"memory_mb"`
	UsageRaw          string               `json:"usage_raw,omitempty"`
	Channels          []SockudoChannelInfo `json:"channels"`
	Metrics           []SockudoMetricPoint `json:"metrics"`
	FetchedAt         string               `json:"fetched_at"`
}

// SockudoTriggerRequest defines parameters for dispatching a Pusher-compatible event via Sockudo HTTP API.
type SockudoTriggerRequest struct {
	AppID    string `json:"app_id,omitempty"`
	Channel  string `json:"channel"`
	Event    string `json:"event"`
	Data     string `json:"data"`
	SocketID string `json:"socket_id,omitempty"`
}

// SockudoTriggerResult holds HTTP response metadata from triggering a Sockudo event.
type SockudoTriggerResult struct {
	StatusCode   int    `json:"status_code"`
	ResponseBody string `json:"response_body"`
	DurationMs   int64  `json:"duration_ms"`
}
