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
	_ = os.WriteFile(filepath.Join(dirPlain, "main.go"), []byte("package main\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dirPlain, "frontend", "package.json"), []byte("{}"), 0o644)
	_ = os.WriteFile(filepath.Join(dirPlain, "frontend", "App.vue"), []byte("<template></template>\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dirPlain, "frontend", "main.ts"), []byte("export {};\n"), 0o644)

	infoPlain, err := sysSvc.InspectProjectDirectory(ctx, dirPlain)
	if err != nil {
		t.Fatalf("InspectProjectDirectory plain failed: %v", err)
	}
	if infoPlain.FolderName != "billing-core" || infoPlain.Name != "billing-core" || infoPlain.Code != "BI" {
		t.Fatalf("unexpected identity: %+v", infoPlain)
	}
	if infoPlain.UseHTTPS || !infoPlain.HasGit || infoPlain.Domain != "billing-core.test" || infoPlain.Branch != "feat/v2" || infoPlain.Runtime != "Go + Vite" || infoPlain.HasConfigFile {
		t.Fatalf("unexpected auto-detected metadata: %+v", infoPlain)
	}
	langSet := make(map[string]bool, len(infoPlain.Languages))
	for _, lang := range infoPlain.Languages {
		langSet[lang] = true
	}
	for _, wantLang := range []string{"Go", "TypeScript", "Vue"} {
		if !langSet[wantLang] {
			t.Fatalf("expected detected languages to include %q, got %+v", wantLang, infoPlain.Languages)
		}
	}

	// Non-git directory with Python & SQL returns HasGit=false, Branch="", and Python/SQL languages
	dirNoGit := filepath.Join(t.TempDir(), "data-scripts")
	if err := os.MkdirAll(dirNoGit, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dirNoGit, "app.py"), []byte("print('ok')\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dirNoGit, "schema.sql"), []byte("SELECT 1;\n"), 0o644)
	infoNoGit, err := sysSvc.InspectProjectDirectory(ctx, dirNoGit)
	if err != nil {
		t.Fatalf("InspectProjectDirectory non-git failed: %v", err)
	}
	if infoNoGit.HasGit || infoNoGit.Branch != "" {
		t.Fatalf("expected no git info for non-git folder, got HasGit=%v Branch=%q", infoNoGit.HasGit, infoNoGit.Branch)
	}
	if len(infoNoGit.Languages) < 2 || infoNoGit.Languages[0] != "Python" || infoNoGit.Languages[1] != "SQL" {
		t.Fatalf("expected [Python SQL] languages, got %+v", infoNoGit.Languages)
	}

	// Empty directory without git returns HasGit=false, Branch="", Languages=[]
	dirEmpty := filepath.Join(t.TempDir(), "empty-proj")
	if err := os.MkdirAll(dirEmpty, 0o755); err != nil {
		t.Fatal(err)
	}
	infoEmpty, err := sysSvc.InspectProjectDirectory(ctx, dirEmpty)
	if err != nil {
		t.Fatalf("InspectProjectDirectory empty failed: %v", err)
	}
	if infoEmpty.HasGit || infoEmpty.Branch != "" || len(infoEmpty.Languages) != 0 {
		t.Fatalf("expected empty non-git folder metadata, got %+v", infoEmpty)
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

func TestSystemService_CreateProjectDirectory(t *testing.T) {
	ctx := context.Background()
	sysSvc := service.NewSystemService()

	target := filepath.Join(t.TempDir(), "workspace", "demo")
	created, err := sysSvc.CreateProjectDirectory(ctx, target)
	if err != nil {
		t.Fatalf("CreateProjectDirectory failed: %v", err)
	}
	if created != target {
		t.Fatalf("created path = %q, want %q", created, target)
	}
	info, statErr := os.Stat(target)
	if statErr != nil || !info.IsDir() {
		t.Fatalf("expected directory %q to exist on disk, err=%v", target, statErr)
	}

	// Idempotent when directory already exists
	again, err := sysSvc.CreateProjectDirectory(ctx, target)
	if err != nil || again != target {
		t.Fatalf("expected idempotent CreateProjectDirectory, got %q, err=%v", again, err)
	}

	// Reject invalid inputs (empty, traversal, relative path, filesystem root, $HOME, existing regular file)
	if _, err := sysSvc.CreateProjectDirectory(ctx, "   "); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for empty path, got %v", err)
	}
	if _, err := sysSvc.CreateProjectDirectory(ctx, "../evil"); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for traversal, got %v", err)
	}
	if _, err := sysSvc.CreateProjectDirectory(ctx, "workspace/demo"); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for relative path, got %v", err)
	}
	if _, err := sysSvc.CreateProjectDirectory(ctx, string(filepath.Separator)); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for filesystem root, got %v", err)
	}
	if home, hErr := os.UserHomeDir(); hErr == nil {
		if _, err := sysSvc.CreateProjectDirectory(ctx, home); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("expected ErrInvalidState for home directory, got %v", err)
		}
	}

	filePath := filepath.Join(t.TempDir(), "regular-file")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := sysSvc.CreateProjectDirectory(ctx, filePath); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for regular file path, got %v", err)
	}
}
