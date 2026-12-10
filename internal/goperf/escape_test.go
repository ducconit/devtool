package goperf

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
)

func TestParseEscapeOutput(t *testing.T) {
	raw := `
# example.com/mod
./foo.go:10:6: can inline Foo
./foo.go:12:6: x escapes to heap:
./foo.go:12:6:   from sink (assigned) at ./foo.go:13:9
./foo.go:12:6: x escapes to heap:
./foo.go:12:6:   from other (assigned) at ./foo.go:14:9
./foo.go:20:2: moved to heap: y
./foo.go:25:10: z does not escape
`
	got := ParseEscapeOutput(raw)
	if len(got) != 2 {
		t.Fatalf("ParseEscapeOutput() len = %d, want 2: %+v", len(got), got)
	}
	if got[0].File != "foo.go" || got[0].Line != 12 || got[0].Col != 6 {
		t.Fatalf("got[0] = %+v, want foo.go:12:6", got[0])
	}
	if !strings.Contains(got[0].Reason, "from sink") {
		t.Fatalf("got[0].Reason = %q, want 'from sink ...'", got[0].Reason)
	}
	if got[1].File != "foo.go" || got[1].Line != 20 || got[1].Col != 2 {
		t.Fatalf("got[1] = %+v, want foo.go:20:2", got[1])
	}
}

func TestAnalyzeEscapeNoiseFiltering(t *testing.T) {
	dir := fixtureDir(t)
	target, err := Load(context.Background(), dir, []string{"./escapesample/..."}, false)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	t.Run("filtered mode keeps high-impact escapes only", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Escape = true

		findings, err := AnalyzeEscape(context.Background(), target, config.DefaultGlobal(), cfg, []string{"./escapesample/..."})
		if err != nil {
			t.Fatalf("AnalyzeEscape() error = %v", err)
		}
		if len(findings) == 0 {
			t.Fatal("expected high-impact GP101 findings, got 0")
		}
		for _, f := range findings {
			if f.Rule != RuleHeapEscape || f.Severity != diagnostic.SeverityInfo {
				t.Errorf("unexpected rule/severity: %+v", f)
			}
			// OrdinarySmallReturn (16-19) and OrdinaryErrorf (22-24) must be suppressed in filtered mode.
			if strings.HasSuffix(f.File, "escape.go") && ((f.Line >= 16 && f.Line <= 19) || (f.Line >= 22 && f.Line <= 24)) {
				t.Errorf("ordinary escape should be filtered out: %+v", f)
			}
		}

		// Verify LoopEscape (27-33), InterfaceBoxingEscape (36-40), LargeStructEscape (43-46) are represented.
		var sawLoop, sawInterface, sawLarge bool
		for _, f := range findings {
			if f.Line >= 27 && f.Line <= 33 {
				sawLoop = true
			}
			if f.Line >= 36 && f.Line <= 40 {
				sawInterface = true
			}
			if f.Line >= 43 && f.Line <= 46 {
				sawLarge = true
			}
		}
		if !sawLoop || !sawInterface || !sawLarge {
			t.Errorf("missing expected high-impact escape categories (loop=%v iface=%v large=%v); findings=%+v",
				sawLoop, sawInterface, sawLarge, findings)
		}
	})

	t.Run("escape_all emits ordinary escapes too", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Escape = true
		cfg.EscapeAll = true

		findings, err := AnalyzeEscape(context.Background(), target, config.DefaultGlobal(), cfg, []string{"./escapesample/..."})
		if err != nil {
			t.Fatalf("AnalyzeEscape() error = %v", err)
		}
		var sawOrdinary bool
		for _, f := range findings {
			if f.Line >= 16 && f.Line <= 19 {
				sawOrdinary = true
			}
		}
		if !sawOrdinary {
			t.Fatalf("expected OrdinarySmallReturn escape under EscapeAll=true; findings=%+v", findings)
		}
	})

	t.Run("respects disable_rules GP101", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Escape = true
		cfg.DisableRules = []string{RuleHeapEscape}

		findings, err := AnalyzeEscape(context.Background(), target, config.DefaultGlobal(), cfg, []string{"./escapesample/..."})
		if err != nil {
			t.Fatalf("AnalyzeEscape() error = %v", err)
		}
		if len(findings) != 0 {
			t.Fatalf("expected 0 findings when GP101 disabled, got %d", len(findings))
		}
	})
}

func TestAnalyzeEscapeBuildError(t *testing.T) {
	brokenDir, err := filepath.Abs(filepath.Join("testdata", "brokenmod"))
	if err != nil {
		t.Fatal(err)
	}
	target := &LoadedTarget{WorkDir: brokenDir}
	cfg := DefaultConfig()
	cfg.Escape = true

	if _, err := AnalyzeEscape(context.Background(), target, config.DefaultGlobal(), cfg, []string{"./..."}); err == nil {
		t.Fatal("expected error from uncompilable package, got nil")
	}
}

func TestAnalyzeEscapeSubdirectoryAndMultiTestPackages(t *testing.T) {
	t.Run("resolves paths when run from module subdirectory", func(t *testing.T) {
		subDir := filepath.Join(fixtureDir(t), "escapesample")
		target, err := Load(context.Background(), subDir, []string{"."}, false)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		cfg := DefaultConfig()
		cfg.Escape = true

		findings, err := AnalyzeEscape(context.Background(), target, config.DefaultGlobal(), cfg, []string{"."})
		if err != nil {
			t.Fatalf("AnalyzeEscape() error = %v", err)
		}
		if len(findings) == 0 {
			t.Fatal("expected GP101 findings from subdirectory, got 0")
		}
		for _, f := range findings {
			if f.File != "escape.go" {
				t.Errorf("f.File = %q, want %q", f.File, "escape.go")
			}
		}
	})

	t.Run("escape with tests=true succeeds across single library and multi-package targets", func(t *testing.T) {
		dir := fixtureDir(t)
		for _, pats := range [][]string{{"./sample/..."}, {"./..."}} {
			target, err := Load(context.Background(), dir, pats, true)
			if err != nil {
				t.Fatalf("Load(%v) error = %v", pats, err)
			}
			cfg := DefaultConfig()
			cfg.Escape = true
			cfg.Tests = true

			if _, err := AnalyzeEscape(context.Background(), target, config.DefaultGlobal(), cfg, pats); err != nil {
				t.Fatalf("AnalyzeEscape(%v, Tests=true) error = %v", pats, err)
			}
		}
	})

	t.Run("escape does not panic on generic struct with type param", func(t *testing.T) {
		dir := fixtureDir(t)
		target, err := Load(context.Background(), dir, []string{"./genericsample/..."}, false)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		cfg := DefaultConfig()
		cfg.Escape = true

		if _, err := AnalyzeEscape(context.Background(), target, config.DefaultGlobal(), cfg, []string{"./genericsample/..."}); err != nil {
			t.Fatalf("AnalyzeEscape() error = %v", err)
		}
	})
}
