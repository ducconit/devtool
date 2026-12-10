package goload

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndFilterPackageFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":            "module example.com/sample\n\ngo 1.27\n",
		"pkg/live.go":       "package pkg\n\nfunc Live() int { return 1 }\n",
		"pkg/live_test.go":  "package pkg\n\nimport \"testing\"\n\nfunc TestLive(t *testing.T) {}\n",
		"pkg/skip_gen.go":   "package pkg\n\nfunc Generated() int { return 2 }\n",
		"vendor/dep/dep.go": "package dep\n\nfunc Dep() {}\n",
	}
	for rel, content := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	excludes := []string{"**/vendor/**", "**/*_gen.go"}

	target, err := Load(context.Background(), dir, []string{"./pkg/..."}, false, DefaultMode)
	if err != nil {
		t.Fatalf("Load(tests=false) error = %v", err)
	}
	if len(target.Packages) != 1 {
		t.Fatalf("got %d packages, want 1", len(target.Packages))
	}
	active := FilterPackageFiles(target.WorkDir, target.Packages[0], excludes, false)
	if len(active) != 1 {
		t.Fatalf("FilterPackageFiles(tests=false) got %d files, want 1", len(active))
	}

	targetTests, err := Load(context.Background(), dir, []string{"./pkg/..."}, true, DefaultMode)
	if err != nil {
		t.Fatalf("Load(tests=true) error = %v", err)
	}
	var totalWithTests int
	for _, pkg := range targetTests.Packages {
		totalWithTests += len(FilterPackageFiles(targetTests.WorkDir, pkg, excludes, true))
	}
	if totalWithTests < 2 {
		t.Fatalf("FilterPackageFiles(tests=true) got %d files, want >= 2", totalWithTests)
	}
}
