package goperf

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
)

func fixtureDir(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("testdata", "fixturemod"))
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func countByRule(findings []diagnostic.Finding) map[string]int {
	counts := make(map[string]int)
	for _, f := range findings {
		counts[f.Rule]++
	}
	return counts
}

func TestAnalyzeStaticRules(t *testing.T) {
	dir := fixtureDir(t)
	target, err := Load(context.Background(), dir, []string{"./sample/..."}, false)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	findings, err := AnalyzeStatic(target, config.DefaultGlobal(), DefaultConfig())
	if err != nil {
		t.Fatalf("AnalyzeStatic() error = %v", err)
	}

	counts := countByRule(findings)
	// sample.go triggers:
	// GP001: CopyLargeParam (1), ReturnLargeValue (1), RangeLargeSlice (1) => 3 (zz_gen.go excluded!)
	// GP002: Mixed (1)
	// GP003: UnpreallocatedSlice (1), ZeroCapMakeSlice (1) => 2
	// GP004: ConcatLoop (1)
	// GP005: DeferLoop (1)
	// GP006: CopySyncParam (1)
	want := map[string]int{
		"GP001": 3,
		"GP002": 1,
		"GP003": 2,
		"GP004": 1,
		"GP005": 1,
		"GP006": 1,
	}
	for rule, wantCount := range want {
		if counts[rule] != wantCount {
			t.Errorf("rule %s count = %d, want %d (findings: %+v)", rule, counts[rule], wantCount, findings)
		}
	}

	for _, f := range findings {
		if filepath.Base(f.File) == "zz_gen.go" || filepath.Base(f.File) == "sample_test.go" {
			t.Errorf("unexpected finding from excluded/test file: %+v", f)
		}
	}
}

func TestAnalyzeStaticTestsAndRuleFilters(t *testing.T) {
	dir := fixtureDir(t)

	t.Run("includes _test.go when Tests=true", func(t *testing.T) {
		target, err := Load(context.Background(), dir, []string{"./sample/..."}, true)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		cfg := DefaultConfig()
		cfg.Tests = true
		cfg.OnlyRules = []string{"GP001"}

		findings, err := AnalyzeStatic(target, config.DefaultGlobal(), cfg)
		if err != nil {
			t.Fatalf("AnalyzeStatic() error = %v", err)
		}
		// 3 in sample.go + 1 in sample_test.go
		if len(findings) != 4 {
			t.Fatalf("got %d findings, want 4: %+v", len(findings), findings)
		}
	})

	t.Run("disable_rules and severity filter", func(t *testing.T) {
		target, err := Load(context.Background(), dir, []string{"./sample/..."}, false)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		cfg := DefaultConfig()
		cfg.DisableRules = []string{"GP001", "GP003"}

		findings, err := AnalyzeStatic(target, config.DefaultGlobal(), cfg)
		if err != nil {
			t.Fatalf("AnalyzeStatic() error = %v", err)
		}
		counts := countByRule(findings)
		if counts["GP001"] != 0 || counts["GP003"] != 0 {
			t.Fatalf("disabled rules still reported: %+v", counts)
		}
		if counts["GP002"] != 1 || counts["GP004"] != 1 {
			t.Fatalf("unexpected remaining counts: %+v", counts)
		}

		cfg.Severity = diagnostic.SeverityError
		highOnly, err := AnalyzeStatic(target, config.DefaultGlobal(), cfg)
		if err != nil {
			t.Fatalf("AnalyzeStatic() error = %v", err)
		}
		if len(highOnly) != 0 {
			t.Fatalf("expected 0 findings at error severity, got %d", len(highOnly))
		}
	})

	t.Run("excludes nested vendor path", func(t *testing.T) {
		if !MatchAnyGlob([]string{"**/vendor/**"}, "vendor/lib/lib.go") {
			t.Fatal("expected **/vendor/** to match vendor/lib/lib.go")
		}
		if !MatchAnyGlob([]string{"**/*_gen.go"}, "sample/zz_gen.go") {
			t.Fatal("expected **/*_gen.go to match sample/zz_gen.go")
		}
	})
}

func TestAnalyzeStaticGenericsAliasesAndSyncReceiver(t *testing.T) {
	dir := fixtureDir(t)
	target, err := Load(context.Background(), dir, []string{"./genericsample/..."}, false)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	findings, err := AnalyzeStatic(target, config.DefaultGlobal(), DefaultConfig())
	if err != nil {
		t.Fatalf("AnalyzeStatic() error = %v", err)
	}

	counts := countByRule(findings)
	if counts[RuleMixedReceiver] != 1 {
		t.Errorf("GP002 count = %d, want 1 for generic Box[T]; findings=%+v", counts[RuleMixedReceiver], findings)
	}
	if counts[RuleSyncCopy] != 2 {
		t.Errorf("GP006 count = %d, want 2 (AliasHolder param + RecvSync receiver); findings=%+v", counts[RuleSyncCopy], findings)
	}
}
