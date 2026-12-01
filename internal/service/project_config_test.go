package service_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"devtool/internal/domain"
	"devtool/internal/service"
)

func TestSystemService_InspectProjectDirectory(t *testing.T) {
	ctx := context.Background()
	sysSvc := service.NewSystemService()

	// 1. Directory without devtool.yml detects folder name, .git/HEAD branch, Go+Vite runtime, HTTPS=false
	dirPlain := filepath.Join(t.TempDir(), "billing-core")
	if err := os.MkdirAll(filepath.Join(dirPlain, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dirPlain, "frontend"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dirPlain, ".git", "HEAD"), []byte("ref: refs/heads/feat/v2\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dirPlain, "go.mod"), []byte("module billing\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dirPlain, "frontend", "package.json"), []byte("{}"), 0o644)

	infoPlain, err := sysSvc.InspectProjectDirectory(ctx, dirPlain)
	if err != nil {
		t.Fatalf("InspectProjectDirectory plain failed: %v", err)
	}
	if infoPlain.FolderName != "billing-core" || infoPlain.Name != "billing-core" || infoPlain.Code != "BI" {
		t.Fatalf("unexpected identity: %+v", infoPlain)
	}
	if infoPlain.UseHTTPS || infoPlain.Domain != "billing-core.devtool.test" || infoPlain.Branch != "feat/v2" || infoPlain.Runtime != "Go + Vite" || infoPlain.HasConfigFile {
		t.Fatalf("unexpected auto-detected metadata: %+v", infoPlain)
	}

	// 2. Directory with devtool.yml overrides defaults & extracts databases + services
	dirCfg := filepath.Join(t.TempDir(), "awesome-shop")
	if err := os.MkdirAll(dirCfg, 0o755); err != nil {
		t.Fatal(err)
	}
	yml := `
name: Awesome Shop API
code: AS
domain: http://shop.local.test
https: false
branch: develop
runtime: PHP 8.4
database: prod-mysql
databases:
  - analytics-pg
services:
  - mysql
  - redis
  - sockudo
`
	if err := os.WriteFile(filepath.Join(dirCfg, "devtool.yml"), []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}

	infoCfg, err := sysSvc.InspectProjectDirectory(ctx, dirCfg)
	if err != nil {
		t.Fatalf("InspectProjectDirectory config failed: %v", err)
	}
	if !infoCfg.HasConfigFile || infoCfg.Name != "Awesome Shop API" || infoCfg.Code != "AS" ||
		infoCfg.Domain != "shop.local.test" || infoCfg.UseHTTPS || infoCfg.Branch != "develop" || infoCfg.Runtime != "PHP 8.4" {
		t.Fatalf("unexpected YAML-parsed inspection: %+v", infoCfg)
	}
	if len(infoCfg.DatabaseRefs) != 2 || infoCfg.DatabaseRefs[0] != "prod-mysql" || infoCfg.DatabaseRefs[1] != "analytics-pg" {
		t.Fatalf("unexpected database_refs: %+v", infoCfg.DatabaseRefs)
	}
	if len(infoCfg.ServiceRefs) != 3 || infoCfg.ServiceRefs[0] != "mysql" || infoCfg.ServiceRefs[2] != "sockudo" {
		t.Fatalf("unexpected service_refs: %+v", infoCfg.ServiceRefs)
	}

	// 3. Reject traversal and missing directory
	if _, err := sysSvc.InspectProjectDirectory(ctx, "../outside"); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for traversal, got %v", err)
	}
	if _, err := sysSvc.InspectProjectDirectory(ctx, filepath.Join(t.TempDir(), "does-not-exist")); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for missing dir, got %v", err)
	}
}
