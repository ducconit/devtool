package service_test

import (
	"context"
	"strings"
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

	// Password auth clears stale key_path, encrypts password at rest, never leaks plaintext
	sqlDB, repo, _ := testutil.SetupTestDB(t)
	pwServerSvc := service.NewServerService(repo)
	const secretPass = "my-vps-secret-99"

	pwSrv, err := pwServerSvc.CreateServer(ctx, domain.ServerItem{
		Name:     "Password VPS",
		Host:     "203.0.113.55",
		Port:     22,
		User:     "root",
		AuthType: string(domain.ServerAuthPassword),
		KeyPath:  "~/.ssh/id_ed25519",
		Password: secretPass,
	})
	if err != nil {
		t.Fatalf("failed to create password server: %v", err)
	}
	if pwSrv.AuthType != string(domain.ServerAuthPassword) || pwSrv.KeyPath != "" {
		t.Fatalf("expected password auth server with cleared key_path, got %+v", pwSrv)
	}
	if pwSrv.Password != "" || !pwSrv.HasPassword {
		t.Fatalf("expected Password=\"\" and HasPassword=true, got Password=%q HasPassword=%v", pwSrv.Password, pwSrv.HasPassword)
	}

	var storedEnc string
	if err := sqlDB.QueryRowContext(ctx, `SELECT password_enc FROM servers WHERE id = ?`, pwSrv.ID).Scan(&storedEnc); err != nil {
		t.Fatalf("query raw password_enc: %v", err)
	}
	if !strings.HasPrefix(storedEnc, "enc:v1:") || strings.Contains(storedEnc, secretPass) {
		t.Fatalf("expected encrypted AES-256-GCM ciphertext in DB without plaintext, got %q", storedEnc)
	}

	listed, err := pwServerSvc.ListServers(ctx)
	if err != nil || len(listed) != 1 || listed[0].Password != "" || !listed[0].HasPassword {
		t.Fatalf("expected ListServers to hide plaintext password and set HasPassword=true, got %+v err=%v", listed, err)
	}

	revealed, err := pwServerSvc.RevealServerPassword(ctx, pwSrv.ID)
	if err != nil || revealed != secretPass {
		t.Fatalf("RevealServerPassword = (%q, %v), want (%q, nil)", revealed, err, secretPass)
	}

	exportedJSON, err := pwServerSvc.ExportServers(ctx, domain.ServerExportRequest{Format: domain.ServerImportFormatJSON})
	if err != nil {
		t.Fatalf("ExportServers(json): %v", err)
	}
	if strings.Contains(exportedJSON.Content, secretPass) || strings.Contains(exportedJSON.Content, "enc:v1:") {
		t.Fatalf("ExportServers must never leak secrets, got: %s", exportedJSON.Content)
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
