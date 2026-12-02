package domain_test

import (
	"encoding/json"
	"testing"

	"devtool/internal/domain"
)

func TestAgent_Validate(t *testing.T) {
	tests := []struct {
		name    string
		agent   domain.Agent
		wantErr bool
	}{
		{
			name:    "valid agent",
			agent:   domain.Agent{ID: "agent-1", Name: "Claude Code"},
			wantErr: false,
		},
		{
			name:    "empty id",
			agent:   domain.Agent{ID: "  ", Name: "Claude Code"},
			wantErr: true,
		},
		{
			name:    "empty name",
			agent:   domain.Agent{ID: "agent-1", Name: " "},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.agent.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Agent.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestServiceItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		service domain.ServiceItem
		wantErr bool
	}{
		{
			name:    "valid service",
			service: domain.ServiceItem{ID: "srv-1", Name: "Postgres", Port: 5432},
			wantErr: false,
		},
		{
			name:    "empty id",
			service: domain.ServiceItem{ID: "", Name: "Postgres", Port: 5432},
			wantErr: true,
		},
		{
			name:    "empty name",
			service: domain.ServiceItem{ID: "srv-1", Name: "", Port: 5432},
			wantErr: true,
		},
		{
			name:    "invalid port negative",
			service: domain.ServiceItem{ID: "srv-1", Name: "Postgres", Port: -1},
			wantErr: true,
		},
		{
			name:    "invalid port too high",
			service: domain.ServiceItem{ID: "srv-1", Name: "Postgres", Port: 70000},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.service.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("ServiceItem.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDomainItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		item    domain.DomainItem
		wantErr bool
	}{
		{
			name:    "valid domain",
			item:    domain.DomainItem{ID: "dom-1", DomainName: "api.local.test"},
			wantErr: false,
		},
		{
			name:    "empty id",
			item:    domain.DomainItem{ID: "", DomainName: "api.local.test"},
			wantErr: true,
		},
		{
			name:    "empty domain name",
			item:    domain.DomainItem{ID: "dom-1", DomainName: " "},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.item.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("DomainItem.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDSNRecord_Validate(t *testing.T) {
	tests := []struct {
		name    string
		dsn     domain.DSNRecord
		wantErr bool
	}{
		{
			name:    "valid dsn",
			dsn:     domain.DSNRecord{ID: "dsn-1", Name: "Main DB", RawDSN: "postgres://user:pass@localhost:5432/db"},
			wantErr: false,
		},
		{
			name:    "empty id",
			dsn:     domain.DSNRecord{ID: "", Name: "Main DB", RawDSN: "postgres://..."},
			wantErr: true,
		},
		{
			name:    "empty name",
			dsn:     domain.DSNRecord{ID: "dsn-1", Name: "", RawDSN: "postgres://..."},
			wantErr: true,
		},
		{
			name:    "empty raw dsn",
			dsn:     domain.DSNRecord{ID: "dsn-1", Name: "Main DB", RawDSN: " "},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.dsn.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("DSNRecord.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestServerItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		server  domain.ServerItem
		wantErr bool
	}{
		{
			name:    "valid server",
			server:  domain.ServerItem{ID: "srv-1", Name: "Production VPS", Host: "192.168.1.100", Port: 22},
			wantErr: false,
		},
		{
			name:    "empty id",
			server:  domain.ServerItem{ID: "", Name: "Production VPS", Host: "192.168.1.100", Port: 22},
			wantErr: true,
		},
		{
			name:    "empty name",
			server:  domain.ServerItem{ID: "srv-1", Name: "", Host: "192.168.1.100", Port: 22},
			wantErr: true,
		},
		{
			name:    "empty host",
			server:  domain.ServerItem{ID: "srv-1", Name: "Production VPS", Host: "", Port: 22},
			wantErr: true,
		},
		{
			name:    "invalid port 0",
			server:  domain.ServerItem{ID: "srv-1", Name: "Production VPS", Host: "192.168.1.100", Port: 0},
			wantErr: true,
		},
		{
			name:    "invalid port 70000",
			server:  domain.ServerItem{ID: "srv-1", Name: "Production VPS", Host: "192.168.1.100", Port: 70000},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.server.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("ServerItem.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDomainModels_UnmarshalJSON_OptionalTimestamps(t *testing.T) {
	t.Run("server_empty_and_null_timestamps", func(t *testing.T) {
		var srv domain.ServerItem
		payload := `{"name":"pw-vps","host":"203.0.113.50","port":22,"user":"root","auth_type":"password","created_at":"","updated_at":null}`
		if err := json.Unmarshal([]byte(payload), &srv); err != nil {
			t.Fatalf("expected empty/null timestamps to unmarshal cleanly, got: %v", err)
		}
		if srv.Name != "pw-vps" || srv.AuthType != "password" || !srv.CreatedAt.IsZero() || !srv.UpdatedAt.IsZero() {
			t.Fatalf("unexpected decoded server: %+v", srv)
		}
	})

	t.Run("server_valid_rfc3339_timestamps", func(t *testing.T) {
		var srv domain.ServerItem
		payload := `{"name":"prod","host":"10.0.0.2","port":22,"created_at":"2026-12-02T06:00:00Z","updated_at":"2026-12-02T06:01:00Z"}`
		if err := json.Unmarshal([]byte(payload), &srv); err != nil {
			t.Fatalf("expected valid RFC3339 timestamps to unmarshal, got: %v", err)
		}
		if srv.CreatedAt.IsZero() || srv.UpdatedAt.IsZero() {
			t.Fatalf("expected non-zero parsed timestamps, got %+v", srv)
		}
	})

	t.Run("server_invalid_nonempty_timestamp_rejected", func(t *testing.T) {
		var srv domain.ServerItem
		if err := json.Unmarshal([]byte(`{"name":"bad","host":"10.0.0.2","created_at":"not-a-date"}`), &srv); err == nil {
			t.Fatalf("expected invalid non-empty created_at to return error")
		}
	})

	t.Run("dsn_empty_timestamps", func(t *testing.T) {
		var rec domain.DSNRecord
		if err := json.Unmarshal([]byte(`{"name":"db","service_type":"postgres","raw_dsn":"postgres://u:p@localhost/d","created_at":"","updated_at":""}`), &rec); err != nil {
			t.Fatalf("expected empty timestamps on DSNRecord to unmarshal cleanly, got: %v", err)
		}
	})
}
