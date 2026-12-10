package profcheck

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
)

func TestParsePprofTop(t *testing.T) {
	raw := `File: bench.test
Type: cpu
Time: 2026-12-11 00:11:44 +07
Showing nodes accounting for 900ms, 90% of 1000ms total
      flat  flat%   sum%        cum   cum%
     300ms 30.00% 30.00%      300ms 30.00%  runtime.mallocgc /usr/local/go/src/runtime/malloc.go:1133
     250ms 25.00% 55.00%      500ms 50.00%  example.com/app/internal/svc.Encode /repo/internal/svc/encode.go:42
         0     0% 55.00%      200ms 20.00%  example.com/app/internal/svc.helper /repo/internal/svc/encode.go:18 (inline)
     150ms 15.00% 70.00%      150ms 15.00%  testing.(*B).launch /usr/local/go/src/testing/testing.go:100
`
	entries, err := ParsePprofTop(raw)
	if err != nil {
		t.Fatalf("ParsePprofTop() error = %v", err)
	}
	if len(entries) != 4 {
		t.Fatalf("got %d entries, want 4: %+v", len(entries), entries)
	}
	if entries[1].FuncName != "example.com/app/internal/svc.Encode" || entries[1].FlatPct != 25.0 || entries[1].CumPct != 50.0 || entries[1].Line != 42 {
		t.Fatalf("unexpected entry[1]: %+v", entries[1])
	}
	if !entries[2].Inline || entries[2].Line != 18 {
		t.Fatalf("expected entry[2] Inline=true Line=18, got %+v", entries[2])
	}
}

type fakeCmdRunner struct {
	results map[string]CmdResult
	errs    map[string]error
	calls   [][]string
}

func (f *fakeCmdRunner) Run(_ context.Context, _ string, name string, args ...string) (CmdResult, error) {
	call := append([]string{name}, args...)
	f.calls = append(f.calls, call)
	joined := strings.Join(call, " ")
	for pattern, res := range f.results {
		if strings.Contains(joined, pattern) {
			return res, f.errs[pattern]
		}
	}
	return CmdResult{}, nil
}

func TestRun_MissingProfileOrNoBenchmarks(t *testing.T) {
	t.Run("missing explicit cpu profile returns error", func(t *testing.T) {
		dir := t.TempDir()
		cfg := DefaultConfig()
		cfg.CPUProfile = filepath.Join(dir, "missing.prof")
		_, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), cfg, &fakeCmdRunner{})
		if err == nil {
			t.Fatal("expected error for missing cpu profile")
		}
	})

	t.Run("no benchmarks in target module returns error", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/nobench\n\ngo 1.27.3\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "a_test.go"), []byte("package nobench\n\nimport \"testing\"\n\nfunc TestOnly(t *testing.T) {}\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		_, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), DefaultConfig(), &fakeCmdRunner{})
		if err == nil || !strings.Contains(err.Error(), "no Benchmark*") {
			t.Fatalf("expected 'no Benchmark*' error, got: %v", err)
		}
	})
}

type orderedFakeRunner struct {
	rules []struct {
		match string
		res   CmdResult
	}
}

func (o *orderedFakeRunner) Run(_ context.Context, _ string, name string, args ...string) (CmdResult, error) {
	joined := name + " " + strings.Join(args, " ")
	for _, r := range o.rules {
		if strings.Contains(joined, r.match) {
			return r.res, nil
		}
	}
	return CmdResult{}, nil
}

func TestRun_DeterministicHotspots(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.27.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "svc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "svc", "work_test.go"), []byte("package svc\n\nimport \"testing\"\n\nfunc BenchmarkWork(b *testing.B) {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	svcFile := filepath.Join(dir, "svc", "work.go")
	if err := os.WriteFile(svcFile, []byte("package svc\n\nfunc Hot() {}\nfunc Warm() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cpuOut := `      flat  flat%   sum%        cum   cum%
     400ms 40.00% 40.00%      400ms 40.00%  runtime.mallocgc /usr/local/go/src/runtime/malloc.go:100
     200ms 20.00% 60.00%      350ms 35.00%  example.com/app/svc.Hot ` + svcFile + `:3
     100ms 10.00% 70.00%      100ms 10.00%  example.com/app/svc.Warm ` + svcFile + `:4
`
	allocSpaceOut := `      flat  flat%   sum%        cum   cum%
     512kB 25.00% 25.00%      512kB 25.00%  example.com/app/svc.Hot ` + svcFile + `:3
`
	allocObjOut := `      flat  flat%   sum%        cum   cum%
     10000 12.00% 12.00%      10000 12.00%  example.com/app/svc.Warm ` + svcFile + `:4
`

	runner := &orderedFakeRunner{
		rules: []struct {
			match string
			res   CmdResult
		}{
			{match: "go test", res: CmdResult{Stdout: []byte("BenchmarkWork-8\t1000\t1000 ns/op\n")}},
			{match: "alloc_space", res: CmdResult{Stdout: []byte(allocSpaceOut)}},
			{match: "alloc_objects", res: CmdResult{Stdout: []byte(allocObjOut)}},
			{match: "go tool pprof", res: CmdResult{Stdout: []byte(cpuOut)}},
		},
	}

	cfg := DefaultConfig()
	cfg.WarnPercent = 15.0
	findings, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), cfg, runner)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if len(findings) != 4 {
		t.Fatalf("got %d findings (runtime.mallocgc must be filtered), want 4: %+v", len(findings), findings)
	}
	var sawCPUWarn, sawCPUInfo, sawSpaceWarn, sawObjInfo bool
	for _, f := range findings {
		if strings.Contains(f.Message, "mallocgc") {
			t.Fatalf("runtime frame leaked into findings: %+v", f)
		}
		if f.File != "svc/work.go" {
			t.Errorf("expected relative path svc/work.go, got %q", f.File)
		}
		switch f.Rule {
		case RuleCPUHotspot:
			if f.Severity == diagnostic.SeverityWarn && f.Line == 3 {
				sawCPUWarn = true
			}
			if f.Severity == diagnostic.SeverityInfo && f.Line == 4 {
				sawCPUInfo = true
			}
		case RuleAllocSpace:
			if f.Severity == diagnostic.SeverityWarn {
				sawSpaceWarn = true
			}
		case RuleAllocObjects:
			if f.Severity == diagnostic.SeverityInfo {
				sawObjInfo = true
			}
		}
	}
	if !sawCPUWarn || !sawCPUInfo || !sawSpaceWarn || !sawObjInfo {
		t.Fatalf("missing expected findings (cpuWarn=%v cpuInfo=%v spaceWarn=%v objInfo=%v): %+v",
			sawCPUWarn, sawCPUInfo, sawSpaceWarn, sawObjInfo, findings)
	}
}

var benchPprofSink int

func BenchmarkParsePprofTop(b *testing.B) {
	sample := `File: bench.test
Type: cpu
Showing nodes accounting for 900ms, 90% of 1000ms total
      flat  flat%   sum%        cum   cum%
     300ms 30.00% 30.00%      300ms 30.00%  runtime.mallocgc /usr/local/go/src/runtime/malloc.go:1133
     250ms 25.00% 55.00%      500ms 50.00%  example.com/app/internal/svc.Encode /repo/internal/svc/encode.go:42
         0     0% 55.00%      200ms 20.00%  example.com/app/internal/svc.helper /repo/internal/svc/encode.go:18 (inline)
     150ms 15.00% 70.00%      150ms 15.00%  testing.(*B).launch /usr/local/go/src/testing/testing.go:100
`
	b.ReportAllocs()
	for b.Loop() {
		entries, err := ParsePprofTop(sample)
		if err != nil {
			b.Fatal(err)
		}
		benchPprofSink = len(entries)
	}
}
