package repository_test

import (
	"context"
	"os"
	"testing"

	"devtool/internal/domain"
	"devtool/internal/testutil"
)

func TestSQLiteRepository_AgentsCRUD(t *testing.T) {
	ctx := context.Background()
	_, repo, dbPath := testutil.SetupTestDB(t)

	// Ensure file exists during test
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("expected test DB file to exist: %v", err)
	}

	// 1. Create Agent
	agent := domain.Agent{
		ID:      "ag_test_01",
		Name:    "Antigravity CLI Runner",
		Type:    "antigravity",
		Command: "antigravity",
		WorkDir: "/tmp/workspace",
		Status:  "stopped",
		EnvVars: "{\"ENV\":\"test\"}",
	}
	created, err := repo.CreateAgent(ctx, agent)
	if err != nil {
		t.Fatalf("failed to create agent: %v", err)
	}
	if created.ID != agent.ID || created.Name != agent.Name {
		t.Errorf("mismatch in created agent: %+v", created)
	}

	// 2. Get Agent By ID
	fetched, err := repo.GetAgentByID(ctx, agent.ID)
	if err != nil || fetched == nil {
		t.Fatalf("failed to fetch agent: %v", err)
	}
	if fetched.Status != "stopped" {
		t.Errorf("expected status 'stopped', got '%s'", fetched.Status)
	}

	// 3. Update Agent Status
	err = repo.UpdateAgentStatus(ctx, agent.ID, "running")
	if err != nil {
		t.Fatalf("failed to update agent status: %v", err)
	}
	updated, err := repo.GetAgentByID(ctx, agent.ID)
	if err != nil || updated.Status != "running" {
		t.Errorf("expected status 'running', got '%s'", updated.Status)
	}

	// 4. List Agents
	list, err := repo.ListAgents(ctx)
	if err != nil || len(list) != 1 {
		t.Errorf("expected 1 agent, got %d", len(list))
	}

	// 5. Delete Agent
	err = repo.DeleteAgent(ctx, agent.ID)
	if err != nil {
		t.Fatalf("failed to delete agent: %v", err)
	}
	afterDelete, err := repo.GetAgentByID(ctx, agent.ID)
	if err != nil || afterDelete != nil {
		t.Errorf("expected nil after delete, got %+v", afterDelete)
	}
}

func TestSQLiteRepository_ServicesCRUD(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)

	svc := domain.ServiceItem{
		ID:        "svc_pg_01",
		Name:      "Local PostgreSQL",
		Type:      "docker",
		Port:      5432,
		TargetURL: "http://localhost:5432",
		Status:    "active",
		Metadata:  "{}",
	}

	created, err := repo.CreateService(ctx, svc)
	if err != nil || created.ID != svc.ID {
		t.Fatalf("failed to create service: %v", err)
	}

	fetched, err := repo.GetServiceByID(ctx, svc.ID)
	if err != nil || fetched == nil || fetched.Port != 5432 {
		t.Fatalf("failed to fetch service: %v", err)
	}

	err = repo.UpdateServiceStatus(ctx, svc.ID, "stopped")
	if err != nil {
		t.Fatalf("failed to update service status: %v", err)
	}

	list, err := repo.ListServices(ctx)
	if err != nil || len(list) != 1 || list[0].Status != "stopped" {
		t.Fatalf("unexpected services list: %+v", list)
	}

	err = repo.DeleteService(ctx, svc.ID)
	if err != nil {
		t.Fatalf("failed to delete service: %v", err)
	}
}

func TestSQLiteRepository_DomainsAndDSN(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)

	// Domains
	dom, err := repo.CreateDomain(ctx, domain.DomainItem{
		ID:         "dom_01",
		DomainName: "api.devtool.test",
		TargetIP:   "127.0.0.1",
		Provider:   "local",
		Status:     "active",
		SSLEnabled: true,
	})
	if err != nil || dom.DomainName != "api.devtool.test" {
		t.Fatalf("failed to create domain: %v", err)
	}

	doms, err := repo.ListDomains(ctx)
	if err != nil || len(doms) != 1 {
		t.Fatalf("expected 1 domain, got %d", len(doms))
	}

	// DSN
	dsn, err := repo.CreateDSNRecord(ctx, domain.DSNRecord{
		ID:          "dsn_01",
		Name:        "Primary Postgres",
		ServiceType: "postgres",
		RawDSN:      "postgres://postgres:secret@localhost:5432/app",
		Environment: "local",
		Notes:       "Local developer credentials",
	})
	if err != nil || dsn.Name != "Primary Postgres" {
		t.Fatalf("failed to create dsn: %v", err)
	}

	dsns, err := repo.ListDSNRecords(ctx)
	if err != nil || len(dsns) != 1 {
		t.Fatalf("expected 1 dsn record, got %d", len(dsns))
	}

	// Update DSN
	err = repo.UpdateDSNRecord(ctx, domain.DSNRecord{
		ID:          "dsn_01",
		Name:        "Primary Postgres Updated",
		ServiceType: "postgres",
		RawDSN:      "postgres://postgres:newsecret@localhost:5432/app",
		Environment: "staging",
		Notes:       "Updated notes",
	})
	if err != nil {
		t.Fatalf("failed to update DSN: %v", err)
	}
}

func TestSQLiteRepository_ServersCRUD(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)

	srv, err := repo.CreateServer(ctx, domain.ServerItem{
		ID:       "srv_01",
		Name:     "Hetzner Staging Node",
		Host:     "192.168.1.50",
		Port:     22,
		User:     "ubuntu",
		AuthType: "ssh_key",
		KeyPath:  "~/.ssh/id_rsa",
		Status:   "unknown",
		Tags:     "staging,vps",
	})
	if err != nil || srv.Name != "Hetzner Staging Node" {
		t.Fatalf("failed to create server: %v", err)
	}

	err = repo.UpdateServerStatus(ctx, srv.ID, "online")
	if err != nil {
		t.Fatalf("failed to update server status: %v", err)
	}

	err = repo.UpdateServerPassword(ctx, srv.ID, "enc_val")
	if err != nil {
		t.Fatalf("failed to update server password: %v", err)
	}

	gotSrv, err := repo.GetServerByID(ctx, srv.ID)
	if err != nil || gotSrv == nil || gotSrv.PasswordEnc != "enc_val" || !gotSrv.HasPassword {
		t.Fatalf("expected updated PasswordEnc and HasPassword=true, got %+v err=%v", gotSrv, err)
	}

	list, err := repo.ListServers(ctx)
	if err != nil || len(list) != 1 || list[0].Status != "online" || !list[0].HasPassword {
		t.Fatalf("unexpected servers: %+v", list)
	}

	err = repo.DeleteServer(ctx, srv.ID)
	if err != nil {
		t.Fatalf("failed to delete server: %v", err)
	}
}
