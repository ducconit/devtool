package service_test

import (
	"context"
	"testing"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
)

func setupTestServices(t *testing.T) (service.AgentService, service.DevOpsService, service.DomainService, service.DSNService, service.ServerService, service.SystemService) {
	t.Helper()
	_, repo, _ := testutil.SetupTestDB(t)

	agentSvc := service.NewAgentService(repo)
	devopsSvc := service.NewDevOpsService(repo)
	domainSvc := service.NewDomainService(repo)
	dsnSvc := service.NewDSNService(repo)
	serverSvc := service.NewServerService(repo)
	systemSvc := service.NewSystemService()

	return agentSvc, devopsSvc, domainSvc, dsnSvc, serverSvc, systemSvc
}

func TestAgentService_Workflow(t *testing.T) {
	ctx := context.Background()
	agentSvc, _, _, _, _, _ := setupTestServices(t)

	// Create Agent
	created, err := agentSvc.CreateAgent(ctx, domain.Agent{
		Name:    "Claude Worker",
		Type:    "claude-code",
		Command: "claude",
		WorkDir: "/tmp",
	})
	if err != nil {
		t.Fatalf("failed to create agent: %v", err)
	}
	if created.ID == "" || created.Status != "stopped" {
		t.Errorf("unexpected agent: %+v", created)
	}

	// Start Agent
	err = agentSvc.StartAgent(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to start agent: %v", err)
	}

	// Verify started
	fetched, err := agentSvc.GetAgent(ctx, created.ID)
	if err != nil || fetched.Status != "running" {
		t.Errorf("expected status running, got %+v", fetched)
	}

	// Stop Agent
	err = agentSvc.StopAgent(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to stop agent: %v", err)
	}
	fetchedAfterStop, err := agentSvc.GetAgent(ctx, created.ID)
	if err != nil || fetchedAfterStop.Status != "stopped" {
		t.Errorf("expected status stopped, got %+v", fetchedAfterStop)
	}

	// List
	list, err := agentSvc.ListAgents(ctx)
	if err != nil || len(list) != 1 {
		t.Errorf("expected 1 agent, got %d", len(list))
	}

	// Delete
	err = agentSvc.DeleteAgent(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to delete agent: %v", err)
	}

	listAfter, err := agentSvc.ListAgents(ctx)
	if err != nil || len(listAfter) != 0 {
		t.Errorf("expected 0 agents after delete, got %d", len(listAfter))
	}
}

func TestDevOpsAndDomainServices_Workflow(t *testing.T) {
	ctx := context.Background()
	_, devopsSvc, domainSvc, dsnSvc, serverSvc, systemSvc := setupTestServices(t)

	// DevOps Service
	svc, err := devopsSvc.CreateService(ctx, domain.ServiceItem{
		Name:      "Local PostgreSQL",
		Type:      "docker",
		Port:      5432,
		TargetURL: "localhost:5432",
	})
	if err != nil || svc.Status != "active" {
		t.Fatalf("failed to create service: %v", err)
	}

	err = devopsSvc.ToggleService(ctx, svc.ID)
	if err != nil {
		t.Fatalf("failed to toggle service: %v", err)
	}

	// Domain Service
	dom, err := domainSvc.CreateDomain(ctx, domain.DomainItem{
		DomainName: "api.devtool.test",
		TargetIP:   "127.0.0.1",
		Provider:   "local",
		SSLEnabled: true,
	})
	if err != nil || dom.DomainName != "api.devtool.test" {
		t.Fatalf("failed to create domain: %v", err)
	}

	// DSN Service
	dsn, err := dsnSvc.CreateDSN(ctx, domain.DSNRecord{
		Name:        "App DB",
		ServiceType: "postgres",
		RawDSN:      "postgres://postgres:secret@localhost:5432/app",
		Environment: "local",
	})
	if err != nil || dsn.Name != "App DB" {
		t.Fatalf("failed to create dsn: %v", err)
	}

	// Server Service
	srv, err := serverSvc.CreateServer(ctx, domain.ServerItem{
		Name:     "Staging VPS",
		Host:     "127.0.0.1",
		Port:     22,
		User:     "ubuntu",
		AuthType: "ssh_key",
	})
	if err != nil || srv.Name != "Staging VPS" {
		t.Fatalf("failed to create server: %v", err)
	}

	// Ping Server (dial local port 22 or offline)
	status, err := serverSvc.PingServer(ctx, srv.ID)
	if err != nil || (status != "online" && status != "offline") {
		t.Fatalf("unexpected ping status: %s, err: %v", status, err)
	}

	// System Service
	stats, err := systemSvc.GetStats(ctx)
	if err != nil || stats.OS == "" || stats.NumCPU <= 0 {
		t.Fatalf("failed to get system stats: %v", err)
	}
}
