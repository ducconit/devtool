package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
)

func TestServerService_PreviewAndImport_SSHConfig(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()
	svc := service.NewServerService(repo)

	// Pre-create one host to test duplicate detection
	_, err := svc.CreateServer(ctx, domain.ServerItem{
		Name: "existing-bastion",
		Host: "203.0.113.10",
		Port: 2222,
		User: "ubuntu",
	})
	if err != nil {
		t.Fatalf("CreateServer failed: %v", err)
	}

	sshConfig := `
# Termius exported hosts
Host *
  ServerAliveInterval 60

# Group: Production
# Tags: web, critical
Host prod-web
  HostName 203.0.113.20
  User deploy
  Port 2200
  IdentityFile ~/.ssh/id_ed25519

Host existing-bastion
  HostName 203.0.113.10
  User ubuntu
  Port 2222

Host agent-box
  HostName 10.0.0.5
  ForwardAgent yes
`

	preview, err := svc.PreviewImportServers(ctx, domain.ServerImportPreviewRequest{
		Format:  domain.ServerImportFormatAuto,
		Content: sshConfig,
	})
	if err != nil {
		t.Fatalf("PreviewImportServers failed: %v", err)
	}
	if preview.DetectedFormat != domain.ServerImportFormatSSHConfig {
		t.Fatalf("DetectedFormat = %q, want %q", preview.DetectedFormat, domain.ServerImportFormatSSHConfig)
	}
	if preview.SkippedCount != 1 {
		t.Fatalf("SkippedCount = %d, want 1 (Host *)", preview.SkippedCount)
	}
	if len(preview.Candidates) != 3 {
		t.Fatalf("expected 3 candidates, got %d: %+v", len(preview.Candidates), preview.Candidates)
	}

	c0 := preview.Candidates[0]
	if c0.Name != "prod-web" || c0.Host != "203.0.113.20" || c0.Port != 2200 || c0.User != "deploy" || c0.KeyPath != "~/.ssh/id_ed25519" || c0.AlreadyExists {
		t.Fatalf("unexpected first candidate: %+v", c0)
	}
	if !strings.Contains(c0.Tags, "Production") || !strings.Contains(c0.Tags, "web") {
		t.Fatalf("expected merged tags, got %q", c0.Tags)
	}
	if !preview.Candidates[1].AlreadyExists {
		t.Fatalf("expected existing-bastion to be marked AlreadyExists=true")
	}
	if preview.Candidates[2].AuthType != string(domain.ServerAuthAgent) || preview.Candidates[2].User != "root" {
		t.Fatalf("unexpected agent-box defaults: %+v", preview.Candidates[2])
	}

	// Import all 3 with SkipDuplicates=true -> 2 imported, 1 skipped
	var toImport []domain.ServerItem
	for _, c := range preview.Candidates {
		toImport = append(toImport, domain.ServerItem{
			Name:     c.Name,
			Host:     c.Host,
			Port:     c.Port,
			User:     c.User,
			AuthType: c.AuthType,
			KeyPath:  c.KeyPath,
			Tags:     c.Tags,
		})
	}
	res, err := svc.ImportServers(ctx, domain.ServerImportRequest{
		Items:          toImport,
		SkipDuplicates: true,
	})
	if err != nil {
		t.Fatalf("ImportServers failed: %v", err)
	}
	if res.ImportedCount != 2 || res.SkippedCount != 1 {
		t.Fatalf("expected 2 imported & 1 skipped, got %+v", res)
	}

	all, _ := svc.ListServers(ctx)
	if len(all) != 3 {
		t.Fatalf("expected 3 total servers in DB, got %d", len(all))
	}
}

func TestServerService_PreviewImport_CSV_JSON_And_Guards(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()
	svc := service.NewServerService(repo)

	t.Run("csv_skips_non_ssh_and_strips_plaintext_password", func(t *testing.T) {
		csvData := `Groups,Label,Tags,Hostname/IP,Protocol,Port,Username,Password,SSH Key
Cloud,api-edge,"api,nginx",198.51.100.5,ssh,22,ubuntu,,~/.ssh/api_key
DB,pg-tunnel,,198.51.100.6,ssh,2222,ops,super-secret-pass,
Legacy,telnet-switch,,192.168.1.2,telnet,23,admin,,`

		preview, err := svc.PreviewImportServers(ctx, domain.ServerImportPreviewRequest{
			Format:  domain.ServerImportFormatAuto,
			Content: csvData,
		})
		if err != nil {
			t.Fatalf("CSV Preview failed: %v", err)
		}
		if preview.DetectedFormat != domain.ServerImportFormatCSV {
			t.Fatalf("DetectedFormat = %q, want csv", preview.DetectedFormat)
		}
		if preview.SkippedCount != 1 || len(preview.Candidates) != 2 {
			t.Fatalf("expected 2 SSH hosts and 1 skipped telnet row, got %+v", preview)
		}
		if preview.Candidates[0].AuthType != string(domain.ServerAuthSSHKey) || preview.Candidates[0].KeyPath != "~/.ssh/api_key" {
			t.Fatalf("unexpected row 1 auth/key: %+v", preview.Candidates[0])
		}
		if preview.Candidates[1].AuthType != string(domain.ServerAuthPassword) {
			t.Fatalf("expected row 2 auth_type=password, got %q", preview.Candidates[1].AuthType)
		}
	})

	t.Run("json_wrapped_groups_and_identities", func(t *testing.T) {
		jsonData := `{
  "groups": [{"id": "g1", "name": "Staging"}],
  "identities": [{"id": "id1", "username": "ec2-user", "key_path": "~/.ssh/aws.pem"}],
  "hosts": [
    {
      "label": "staging-worker",
      "address": "198.51.100.50",
      "group_id": "g1",
      "tags": ["worker", "queue"],
      "ssh_config": {"port": 2202, "identity_id": "id1"}
    },
    {
      "label": "sftp-drop",
      "address": "198.51.100.51",
      "protocol": "telnet"
    }
  ]
}`
		preview, err := svc.PreviewImportServers(ctx, domain.ServerImportPreviewRequest{
			Format:  domain.ServerImportFormatAuto,
			Content: jsonData,
		})
		if err != nil {
			t.Fatalf("JSON Preview failed: %v", err)
		}
		if preview.DetectedFormat != domain.ServerImportFormatJSON {
			t.Fatalf("DetectedFormat = %q, want json", preview.DetectedFormat)
		}
		if len(preview.Candidates) != 1 || preview.SkippedCount != 1 {
			t.Fatalf("unexpected JSON preview result: %+v", preview)
		}
		c := preview.Candidates[0]
		if c.Name != "staging-worker" || c.User != "ec2-user" || c.KeyPath != "~/.ssh/aws.pem" || c.Port != 2202 || c.Group != "Staging" {
			t.Fatalf("unexpected parsed JSON candidate: %+v", c)
		}
	})

	t.Run("validation_guards", func(t *testing.T) {
		if _, err := svc.PreviewImportServers(ctx, domain.ServerImportPreviewRequest{Format: "auto", Content: "   "}); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("expected ErrInvalidState for empty import content, got %v", err)
		}
		if _, err := svc.PreviewImportServers(ctx, domain.ServerImportPreviewRequest{Format: "unknown", Content: "Host a"}); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("expected ErrInvalidState for unsupported format, got %v", err)
		}
		if _, err := svc.ImportServers(ctx, domain.ServerImportRequest{Items: nil}); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("expected ErrInvalidState for empty items import, got %v", err)
		}
	})
}

func TestServerService_ExportServers_And_RoundTrip(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()
	svc := service.NewServerService(repo)

	// Guard: empty inventory returns ErrInvalidState
	if _, err := svc.ExportServers(ctx, domain.ServerExportRequest{Format: domain.ServerImportFormatSSHConfig}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState on empty DB export, got %v", err)
	}
	if _, err := svc.ExportServers(ctx, domain.ServerExportRequest{Format: "xml"}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState on unsupported export format, got %v", err)
	}

	s1, err := svc.CreateServer(ctx, domain.ServerItem{
		Name:     "prod web",
		Host:     "203.0.113.10",
		Port:     2200,
		User:     "deploy",
		AuthType: string(domain.ServerAuthSSHKey),
		KeyPath:  "~/.ssh/prod_ed25519",
		Tags:     "production, edge",
	})
	if err != nil {
		t.Fatalf("CreateServer s1: %v", err)
	}
	s2, err := svc.CreateServer(ctx, domain.ServerItem{
		Name:     "bastion-agent",
		Host:     "10.0.2.5",
		Port:     2222,
		User:     "ops",
		AuthType: string(domain.ServerAuthAgent),
	})
	if err != nil {
		t.Fatalf("CreateServer s2: %v", err)
	}

	// 1. Export all formats & round-trip parse check
	for _, tc := range []struct {
		format   string
		filename string
	}{
		{format: domain.ServerImportFormatSSHConfig, filename: "devtool-ssh-config.conf"},
		{format: domain.ServerImportFormatCSV, filename: "devtool-ssh-hosts.csv"},
		{format: domain.ServerImportFormatJSON, filename: "devtool-ssh-hosts.json"},
	} {
		exp, err := svc.ExportServers(ctx, domain.ServerExportRequest{Format: tc.format})
		if err != nil {
			t.Fatalf("ExportServers(%s) failed: %v", tc.format, err)
		}
		if exp.Format != tc.format || exp.Filename != tc.filename || exp.ServerCount != 2 {
			t.Fatalf("unexpected export metadata for %s: %+v", tc.format, exp)
		}

		preview, err := svc.PreviewImportServers(ctx, domain.ServerImportPreviewRequest{
			Format:  domain.ServerImportFormatAuto,
			Content: exp.Content,
		})
		if err != nil {
			t.Fatalf("round-trip PreviewImportServers(%s) failed: %v", tc.format, err)
		}
		if preview.DetectedFormat != tc.format || len(preview.Candidates) != 2 {
			t.Fatalf("round-trip mismatch for %s: got %+v", tc.format, preview)
		}
	}

	// 2. Subset filtering by ServerIDs
	subset, err := svc.ExportServers(ctx, domain.ServerExportRequest{
		Format:    domain.ServerImportFormatJSON,
		ServerIDs: []string{s1.ID},
	})
	if err != nil {
		t.Fatalf("ExportServers subset failed: %v", err)
	}
	if subset.ServerCount != 1 || !strings.Contains(subset.Content, s1.Host) || strings.Contains(subset.Content, s2.Host) {
		t.Fatalf("expected only s1 in subset export, got: %s", subset.Content)
	}
}
