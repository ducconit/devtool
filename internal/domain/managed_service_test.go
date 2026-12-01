package domain

import (
	"strings"
	"testing"
)

func validTestManagedServiceConfig() ManagedServiceConfig {
	return ManagedServiceConfig{
		ID:            "global-rustfs",
		Name:          "RustFS",
		Category:      "storage",
		Version:       "1.0",
		Description:   "Local S3-compatible object storage",
		ContainerName: "devtool-rustfs",
		Image:         "rustfs/rustfs:latest",
		Network:       "devtool-net",
		HasWebUI:      true,
		WebUILabel:    "RustFS S3 Console",
		Ports: []ManagedServicePort{
			{ID: "rfs-api", Label: "S3 API", HostIP: "127.0.0.1", HostPort: 9000, ContainerPort: 9000, Protocol: "tcp"},
			{ID: "rfs-ui", Label: "Web Console", HostIP: "0.0.0.0", HostPort: 9001, ContainerPort: 9001, Protocol: "tcp"},
		},
		EnvVars: []ManagedServiceEnv{
			{ID: "e1", Key: "RUSTFS_ACCESS_KEY", Value: "rustfsadmin"},
			{ID: "e2", Key: "RUSTFS_SECRET_KEY", Value: "rustfssecret", Secret: true},
		},
		VolumeHostPath:      "~/.devtool/volumes/rustfs",
		VolumeContainerPath: "/data",
		MemoryLimitMB:       512,
		RestartPolicy:       "unless-stopped",
		AutoStart:           true,
	}
}

func TestManagedServiceConfig_ValidateAndHelpers(t *testing.T) {
	cfg := validTestManagedServiceConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}

	if got := cfg.PrimaryEndpoint(); got != ":9000" {
		t.Fatalf("expected PrimaryEndpoint :9000, got %q", got)
	}
	if got := cfg.ResolveWebUIURL(); got != "http://127.0.0.1:9001" {
		t.Fatalf("expected normalized WebUIURL http://127.0.0.1:9001, got %q", got)
	}

	withPath := cfg
	withPath.WebUIPath = "/rustfs/console/"
	if got := withPath.ResolveWebUIURL(); got != "http://127.0.0.1:9001/rustfs/console/" {
		t.Fatalf("expected WebUIURL with path http://127.0.0.1:9001/rustfs/console/, got %q", got)
	}

	nonWeb := cfg
	nonWeb.HasWebUI = false
	if got := nonWeb.ResolveWebUIURL(); got != "" {
		t.Fatalf("expected empty WebUIURL when HasWebUI=false, got %q", got)
	}
}

func TestManagedServiceConfig_ValidateRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ManagedServiceConfig)
		errSub string
	}{
		{
			name:   "invalid id",
			mutate: func(c *ManagedServiceConfig) { c.ID = "INVALID_ID" },
			errSub: "invalid service id",
		},
		{
			name:   "empty name",
			mutate: func(c *ManagedServiceConfig) { c.Name = "   " },
			errSub: "name cannot be empty",
		},
		{
			name:   "non-devtool container name",
			mutate: func(c *ManagedServiceConfig) { c.ContainerName = "postgres-prod" },
			errSub: "container_name",
		},
		{
			name:   "image starting with dash",
			mutate: func(c *ManagedServiceConfig) { c.Image = "--privileged" },
			errSub: "invalid container image",
		},
		{
			name:   "image with whitespace",
			mutate: func(c *ManagedServiceConfig) { c.Image = "postgres:17 rm -rf" },
			errSub: "invalid container image",
		},
		{
			name:   "disallowed host ip",
			mutate: func(c *ManagedServiceConfig) { c.Ports[0].HostIP = "192.168.1.5" },
			errSub: "allowlist",
		},
		{
			name:   "port out of range",
			mutate: func(c *ManagedServiceConfig) { c.Ports[0].HostPort = 70000 },
			errSub: "host_port",
		},
		{
			name:   "container port zero",
			mutate: func(c *ManagedServiceConfig) { c.Ports[0].ContainerPort = 0 },
			errSub: "container_port",
		},
		{
			name:   "invalid protocol",
			mutate: func(c *ManagedServiceConfig) { c.Ports[0].Protocol = "sctp" },
			errSub: "invalid protocol",
		},
		{
			name: "duplicate host port",
			mutate: func(c *ManagedServiceConfig) {
				c.Ports = append(c.Ports, ManagedServicePort{
					ID: "dup", Label: "Dup", HostIP: "127.0.0.1", HostPort: 9000, ContainerPort: 9002, Protocol: "tcp",
				})
			},
			errSub: "duplicate host port",
		},
		{
			name:   "invalid env key",
			mutate: func(c *ManagedServiceConfig) { c.EnvVars[0].Key = "1BAD=KEY" },
			errSub: "invalid env key",
		},
		{
			name:   "container volume traversal",
			mutate: func(c *ManagedServiceConfig) { c.VolumeContainerPath = "/data/../etc" },
			errSub: "volume_container_path",
		},
		{
			name:   "host volume traversal",
			mutate: func(c *ManagedServiceConfig) { c.VolumeHostPath = "~/../../etc" },
			errSub: "volume_host_path",
		},
		{
			name:   "relative container volume",
			mutate: func(c *ManagedServiceConfig) { c.VolumeContainerPath = "var/lib/data" },
			errSub: "volume_container_path",
		},
		{
			name:   "memory too low",
			mutate: func(c *ManagedServiceConfig) { c.MemoryLimitMB = 32 },
			errSub: "memory_limit_mb",
		},
		{
			name:   "unsupported restart policy",
			mutate: func(c *ManagedServiceConfig) { c.RestartPolicy = "on-failure" },
			errSub: "restart_policy",
		},
		{
			name:   "invalid web_ui_path without leading slash",
			mutate: func(c *ManagedServiceConfig) { c.WebUIPath = "rustfs/console" },
			errSub: "invalid web_ui_path",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validTestManagedServiceConfig()
			tc.mutate(&cfg)
			err := cfg.Validate()
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if !strings.Contains(err.Error(), tc.errSub) {
				t.Fatalf("expected error containing %q, got %v", tc.errSub, err)
			}
		})
	}
}
