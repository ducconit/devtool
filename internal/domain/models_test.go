package domain_test

import (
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
