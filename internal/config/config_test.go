package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ducconit/devtool/internal/diagnostic"
)

func TestLoadDefaultWhenMissing(t *testing.T) {
	dir := t.TempDir()

	f, err := Load("", dir)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if f.Path != "" {
		t.Fatalf("f.Path = %q, want empty", f.Path)
	}
	wantGlobal := DefaultGlobal()
	if !reflect.DeepEqual(f.Global, wantGlobal) {
		t.Fatalf("f.Global = %+v, want %+v", f.Global, wantGlobal)
	}

	type dummyCfg struct {
		Max int `yaml:"max"`
	}
	got := dummyCfg{Max: 42}
	if err := f.DecodeSection("goperf", &got); err != nil {
		t.Fatalf("DecodeSection() error = %v", err)
	}
	if got.Max != 42 {
		t.Fatalf("got.Max = %d, want 42 unchanged", got.Max)
	}
}

func TestLoadExplicitMissingFails(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.yml")

	if _, err := Load(missing, dir); err == nil {
		t.Fatal("Load() expected error for missing explicit config, got nil")
	}
}

func TestLoadInvalidYAMLFails(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "malformed yaml",
			content: "global:\n  fail_on: [unclosed\n",
		},
		{
			name:    "invalid fail_on severity",
			content: "global:\n  fail_on: fatal\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			cfgPath := filepath.Join(dir, ".devtool.yml")
			if err := os.WriteFile(cfgPath, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(cfgPath, dir); err == nil {
				t.Fatalf("Load() expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestLoadWalksUpwardToRepoRoot(t *testing.T) {
	t.Run("finds .devtool.yml in parent module root", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		cfgPath := filepath.Join(root, ".devtool.yml")
		if err := os.WriteFile(cfgPath, []byte("global:\n  fail_on: error\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		sub := filepath.Join(root, "internal", "svc")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}

		f, err := Load("", sub)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if f.Path != cfgPath {
			t.Fatalf("f.Path = %q, want %q", f.Path, cfgPath)
		}
		if f.Global.FailOn != diagnostic.SeverityError {
			t.Fatalf("f.Global.FailOn = %q, want error", f.Global.FailOn)
		}
	})

	t.Run("stops at module boundary without leaking parent config", func(t *testing.T) {
		outer := t.TempDir()
		if err := os.WriteFile(filepath.Join(outer, ".devtool.yml"), []byte("global:\n  fail_on: info\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		inner := filepath.Join(outer, "subrepo")
		if err := os.MkdirAll(inner, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(inner, "go.mod"), []byte("module example.com/sub\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		f, err := Load("", inner)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if f.Path != "" {
			t.Fatalf("expected no config discovered above go.mod boundary, got %q", f.Path)
		}
	})

	t.Run("falls back to .devtool.yaml", func(t *testing.T) {
		root := t.TempDir()
		cfgPath := filepath.Join(root, ".devtool.yaml")
		if err := os.WriteFile(cfgPath, []byte("global:\n  fail_on: info\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		f, err := Load("", root)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if f.Path != cfgPath {
			t.Fatalf("f.Path = %q, want %q", f.Path, cfgPath)
		}
	})
}

func TestDecodeSectionPerTool(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".devtool.yml")
	content := `
global:
  exclude:
    - "**/custom/**"
goperf:
  escape: true
  max_struct_bytes: 128
othertool:
  some_key: 999
`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	f, err := Load("", dir)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(f.Global.Exclude, []string{"**/custom/**"}) {
		t.Fatalf("Exclude = %v, want [**/custom/**]", f.Global.Exclude)
	}
	if f.Global.FailOn != diagnostic.SeverityWarn {
		t.Fatalf("FailOn = %q, want default warn", f.Global.FailOn)
	}

	type goperfCfg struct {
		Escape         bool  `yaml:"escape"`
		MaxStructBytes int64 `yaml:"max_struct_bytes"`
	}
	cfg := goperfCfg{MaxStructBytes: 64}
	if err := f.DecodeSection("goperf", &cfg); err != nil {
		t.Fatalf("DecodeSection(goperf) error = %v", err)
	}
	if !cfg.Escape || cfg.MaxStructBytes != 128 {
		t.Fatalf("decoded goperf = %+v, want Escape=true, MaxStructBytes=128", cfg)
	}

	var missing struct{ X int }
	if err := f.DecodeSection("nonexistent", &missing); err != nil {
		t.Fatalf("DecodeSection(nonexistent) error = %v", err)
	}
}
