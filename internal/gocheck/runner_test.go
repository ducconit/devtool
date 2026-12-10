package gocheck

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/goperf"
)

func TestConfigValidate(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("DefaultConfig().Validate() error = %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{
			name:   "unknown tool",
			mutate: func(c *Config) { c.Tools = []string{"clippy"} },
		},
		{
			name:   "invalid missing_tool policy",
			mutate: func(c *Config) { c.MissingTool = "panic" },
		},
		{
			name:   "non-positive timeout",
			mutate: func(c *Config) { c.TimeoutSec = 0 },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := DefaultConfig()
			tc.mutate(c)
			if err := c.Validate(); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}

func TestParseGofmtOutput(t *testing.T) {
	workDir := filepath.Join(string(filepath.Separator), "repo")
	raw := "internal/a.go\n" +
		filepath.Join(workDir, "cmd", "app", "main.go") + "\n" +
		"vendor/dep/x.go\n" +
		"api/model_gen.go\n"

	excludes := []string{"**/vendor/**", "**/*_gen.go"}
	findings := ParseGofmtOutput(workDir, excludes, raw)
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	if findings[0].Rule != "gofmt" || findings[0].Severity != diagnostic.SeverityWarn || findings[0].File != "internal/a.go" {
		t.Fatalf("unexpected finding[0]: %+v", findings[0])
	}
	if findings[1].File != "cmd/app/main.go" {
		t.Fatalf("unexpected finding[1].File = %q, want cmd/app/main.go", findings[1].File)
	}
}

func TestParseGoVetJSON(t *testing.T) {
	workDir := filepath.Join(string(filepath.Separator), "repo")
	stderr := `{}` + "\n" + `{
  "example.com/app/internal/svc": {
    "printf": [
      {
        "posn": "` + filepath.Join(workDir, "internal", "svc", "log.go") + `:42:12",
        "message": "fmt.Sprintf format %d has arg of wrong type string"
      }
    ]
  }
}` + "\n" + `{
  "example.com/app/gen": {
    "assign": [
      {
        "posn": "` + filepath.Join(workDir, "gen", "out_gen.go") + `:9:2",
        "message": "self-assignment"
      }
    ]
  }
}`

	findings, err := ParseGoVetJSON(workDir, []string{"**/*_gen.go"}, stderr)
	if err != nil {
		t.Fatalf("ParseGoVetJSON() error = %v", err)
	}
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(findings), findings)
	}
	f := findings[0]
	if f.Rule != "govet/printf" || f.Severity != diagnostic.SeverityWarn || f.File != "internal/svc/log.go" || f.Line != 42 || f.Col != 12 {
		t.Fatalf("unexpected finding: %+v", f)
	}
}

func TestParseGoFixJSON(t *testing.T) {
	workDir := filepath.Join(string(filepath.Separator), "repo")
	stderr := `{}` + "\n" + `{
  "example.com/app/internal/svc": {
    "stringsseq": [
      {
        "posn": "` + filepath.Join(workDir, "internal", "svc", "split.go") + `:10:5",
        "message": "Ranging over SplitSeq is more efficient",
        "suggested_fixes": [{"message": "Replace Split with SplitSeq"}]
      }
    ]
  }
}` + "\n" + `{
  "example.com/app/gen": {
    "any": [
      {
        "posn": "` + filepath.Join(workDir, "gen", "out_gen.go") + `:4:1",
        "message": "interface{} can be replaced by any"
      }
    ]
  }
}`

	findings, err := ParseGoFixJSON(workDir, []string{"**/*_gen.go"}, stderr)
	if err != nil {
		t.Fatalf("ParseGoFixJSON() error = %v", err)
	}
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(findings), findings)
	}
	f := findings[0]
	if f.Rule != "gofix/stringsseq" || f.Severity != diagnostic.SeverityInfo || f.File != "internal/svc/split.go" || f.Line != 10 || f.Col != 5 {
		t.Fatalf("unexpected finding: %+v", f)
	}
	if !strings.Contains(f.Suggestion, "Replace Split with SplitSeq") {
		t.Errorf("expected suggested fix in Suggestion, got %q", f.Suggestion)
	}
}

func TestParseGolangciJSON(t *testing.T) {
	workDir := filepath.Join(string(filepath.Separator), "repo")
	raw := `{
  "Issues": [
    {
      "FromLinter": "errcheck",
      "Text": "Error return value is not checked",
      "Severity": "",
      "Pos": {"Filename": "internal/a.go", "Line": 12, "Column": 5}
    },
    {
      "FromLinter": "gosec",
      "Text": "G401: weak crypto",
      "Severity": "error",
      "Pos": {"Filename": "` + filepath.Join(workDir, "pkg", "hash.go") + `", "Line": 30, "Column": 9}
    },
    {
      "FromLinter": "revive",
      "Text": "exported comment",
      "Severity": "info",
      "Pos": {"Filename": "vendor/foo/a.go", "Line": 1, "Column": 1}
    }
  ]
}`

	findings, err := ParseGolangciJSON(workDir, []string{"**/vendor/**"}, raw)
	if err != nil {
		t.Fatalf("ParseGolangciJSON() error = %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	if findings[0].Rule != "golangci/errcheck" || findings[0].Severity != diagnostic.SeverityWarn {
		t.Fatalf("unexpected finding[0]: %+v", findings[0])
	}
	if findings[1].Rule != "golangci/gosec" || findings[1].Severity != diagnostic.SeverityError || findings[1].File != "pkg/hash.go" {
		t.Fatalf("unexpected finding[1]: %+v", findings[1])
	}
}

func TestParseGovulncheckJSON(t *testing.T) {
	workDir := filepath.Join(string(filepath.Separator), "repo")
	ndjson := `{"config":{"protocol_version":"v1.0.0"}}` + "\n" +
		`{"osv":{"id":"GO-2025-1234","summary":"HTTP smuggling in net/http","aliases":["CVE-2025-0001"]}}` + "\n" +
		`{"osv":{"id":"GO-2025-9999","summary":"Unused module vulnerability"}}` + "\n" +
		`{"finding":{"osv":"GO-2025-1234","fixed_version":"v1.2.3","trace":[{"module":"example.com/app","package":"example.com/app/api","function":"Serve","position":{"filename":"` + filepath.Join(workDir, "api", "server.go") + `","line":25,"column":4}},{"module":"stdlib","package":"net/http","function":"ListenAndServe"}]}}` + "\n" +
		`{"finding":{"osv":"GO-2025-9999","trace":[{"module":"golang.org/x/text","version":"v0.1.0"}]}}` + "\n"

	findings, err := ParseGovulncheckJSON(workDir, ndjson)
	if err != nil {
		t.Fatalf("ParseGovulncheckJSON() error = %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	if findings[0].Rule != "govulncheck/GO-2025-1234" || findings[0].Severity != diagnostic.SeverityError || findings[0].File != "api/server.go" || findings[0].Line != 25 {
		t.Fatalf("unexpected finding[0]: %+v", findings[0])
	}
	if findings[1].Rule != "govulncheck/GO-2025-9999" || findings[1].Severity != diagnostic.SeverityWarn || findings[1].File != "go.mod" {
		t.Fatalf("unexpected finding[1]: %+v", findings[1])
	}
}

type fakeCall struct {
	name string
	args []string
}

type fakeRunner struct {
	mu        sync.Mutex
	available map[string]bool
	results   map[string]CmdResult
	errs      map[string]error
	calls     []fakeCall
}

func (f *fakeRunner) LookPath(file string) (string, error) {
	if f.available[file] {
		return "/usr/bin/" + file, nil
	}
	return "", exec.ErrNotFound
}

func (f *fakeRunner) Run(_ context.Context, _ string, name string, args ...string) (CmdResult, error) {
	f.mu.Lock()
	f.calls = append(f.calls, fakeCall{name: name, args: args})
	f.mu.Unlock()
	key := name
	if len(args) > 0 {
		key = name + " " + args[0]
	}
	if res, ok := f.results[key]; ok {
		return res, f.errs[key]
	}
	if res, ok := f.results[name]; ok {
		return res, f.errs[name]
	}
	return CmdResult{}, f.errs[name]
}

func TestRun_MissingOptionalTools(t *testing.T) {
	dir := t.TempDir()
	runner := &fakeRunner{
		available: map[string]bool{
			"gofmt": true,
			"go":    true,
		},
	}

	t.Run("info policy emits info diagnostic", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Tools = []string{ToolGolangci, ToolGovulncheck}
		cfg.MissingTool = PolicyInfo

		findings, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), goperf.DefaultConfig(), cfg, runner)
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}
		if len(findings) != 2 {
			t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
		}
		for _, f := range findings {
			if f.Rule != "gocheck/missing-tool" || f.Severity != diagnostic.SeverityInfo {
				t.Errorf("unexpected missing-tool finding: %+v", f)
			}
		}
	})

	t.Run("skip policy emits nothing", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Tools = []string{ToolGolangci, ToolGovulncheck}
		cfg.MissingTool = PolicySkip

		findings, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), goperf.DefaultConfig(), cfg, runner)
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}
		if len(findings) != 0 {
			t.Fatalf("got %d findings, want 0", len(findings))
		}
	})

	t.Run("error policy returns error", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Tools = []string{ToolGovulncheck}
		cfg.MissingTool = PolicyError

		_, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), goperf.DefaultConfig(), cfg, runner)
		if err == nil {
			t.Fatal("expected error under PolicyError")
		}
	})
}

func TestRun_GolangciExitCodesAndV1Fallback(t *testing.T) {
	dir := t.TempDir()

	t.Run("v2 exit code 1 with valid issues succeeds", func(t *testing.T) {
		runner := &fakeRunner{
			available: map[string]bool{"golangci-lint": true},
			results: map[string]CmdResult{
				"golangci-lint --version": {Stdout: []byte("golangci-lint has version 2.15.0\n")},
				"golangci-lint run": {
					Stdout:   []byte(`{"Issues":[{"FromLinter":"errcheck","Text":"unchecked","Severity":"","Pos":{"Filename":"a.go","Line":3,"Column":2}}]}`),
					ExitCode: 1,
				},
			},
		}
		cfg := DefaultConfig()
		cfg.Tools = []string{ToolGolangci}

		findings, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), nil, cfg, runner)
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}
		if len(findings) != 1 || findings[0].Rule != "golangci/errcheck" {
			t.Fatalf("unexpected findings: %+v", findings)
		}
		var sawV2Flag bool
		for _, c := range runner.calls {
			if c.name == "golangci-lint" && len(c.args) > 0 && c.args[0] == "run" {
				if strings.Contains(strings.Join(c.args, " "), "--output.json.path") {
					sawV2Flag = true
				}
			}
		}
		if !sawV2Flag {
			t.Fatalf("expected v2 --output.json.path flag, calls=%+v", runner.calls)
		}
	})

	t.Run("v1 fallback uses --out-format json", func(t *testing.T) {
		runner := &fakeRunner{
			available: map[string]bool{"golangci-lint": true},
			results: map[string]CmdResult{
				"golangci-lint --version": {Stdout: []byte("golangci-lint has version 1.64.5\n")},
				"golangci-lint run":       {Stdout: []byte(`{"Issues":[]}`), ExitCode: 0},
			},
		}
		cfg := DefaultConfig()
		cfg.Tools = []string{ToolGolangci}

		if _, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), nil, cfg, runner); err != nil {
			t.Fatalf("Run() error = %v", err)
		}
		var sawV1Flag bool
		for _, c := range runner.calls {
			if c.name == "golangci-lint" && len(c.args) > 0 && c.args[0] == "run" {
				if strings.Contains(strings.Join(c.args, " "), "--out-format") {
					sawV1Flag = true
				}
			}
		}
		if !sawV1Flag {
			t.Fatalf("expected v1 --out-format flag, calls=%+v", runner.calls)
		}
	})

	t.Run("exit code 2 fails", func(t *testing.T) {
		runner := &fakeRunner{
			available: map[string]bool{"golangci-lint": true},
			results: map[string]CmdResult{
				"golangci-lint --version": {Stdout: []byte("golangci-lint has version 2.15.0\n")},
				"golangci-lint run":       {Stderr: []byte("broken config"), ExitCode: 2},
			},
		}
		cfg := DefaultConfig()
		cfg.Tools = []string{ToolGolangci}

		if _, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), nil, cfg, runner); err == nil {
			t.Fatal("expected error when golangci-lint exits 2")
		}
	})
}

func TestRun_AllToolsCombinedAndInProcessGoperf(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/all\n\ngo 1.27.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	src := `package all

type Big struct {
	Data [128]byte
}

func Take(b Big) byte {
	return b.Data[0]
}
`
	if err := os.WriteFile(filepath.Join(dir, "big.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	fixBin := filepath.Join("/usr/lib/go/pkg/tool", "fix")
	runner := &fakeRunner{
		available: map[string]bool{
			"gofmt":         true,
			"go":            true,
			fixBin:          true,
			"golangci-lint": true,
			"govulncheck":   true,
		},
		results: map[string]CmdResult{
			"gofmt":                   {Stdout: []byte("big.go\n")},
			"go env":                  {Stdout: []byte("/usr/lib/go/pkg/tool\n")},
			"go vet":                  {Stderr: []byte(`{"example.com/all":{"printf":[{"posn":"big.go:1:1","message":"bad format"}]}}`), ExitCode: 1},
			"golangci-lint --version": {Stdout: []byte("golangci-lint has version 2.15.0\n")},
			"golangci-lint run":       {Stdout: []byte(`{"Issues":[]}`)},
			"govulncheck":             {Stdout: []byte(`{"config":{"protocol_version":"v1.0.0"}}` + "\n")},
		},
	}

	cfg := DefaultConfig()
	findings, err := Run(context.Background(), dir, []string{"./..."}, config.DefaultGlobal(), goperf.DefaultConfig(), cfg, runner)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	var sawGofmt, sawGoVet, sawGoperf bool
	for _, f := range findings {
		switch f.Rule {
		case "gofmt":
			sawGofmt = true
		case "govet/printf":
			sawGoVet = true
		case "goperf/GP001":
			sawGoperf = true
		}
	}
	if !sawGofmt || !sawGoVet || !sawGoperf {
		t.Fatalf("missing expected combined findings (gofmt=%v govet=%v goperf=%v): %+v", sawGofmt, sawGoVet, sawGoperf, findings)
	}
}

func TestRun_GoFixReadOnly(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/fix\n\ngo 1.27.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	orig := "package fix\n\nimport \"strings\"\n\nfunc F(s string) {\n\tfor _, x := range strings.Split(s, \",\") {\n\t\t_ = x\n\t}\n}\n"
	srcPath := filepath.Join(dir, "fix.go")
	if err := os.WriteFile(srcPath, []byte(orig), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	cfg.Tools = []string{ToolGofix}
	findings, err := Run(t.Context(), dir, []string{"./..."}, config.DefaultGlobal(), nil, cfg, OSCmdRunner{})
	if err != nil {
		t.Fatalf("Run(gofix) error = %v", err)
	}
	if len(findings) != 1 || findings[0].Rule != "gofix/stringsseq" || findings[0].Severity != diagnostic.SeverityInfo {
		t.Fatalf("unexpected gofix findings: %+v", findings)
	}

	// Ensure gofix check never modifies source files.
	after, readErr := os.ReadFile(srcPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(after) != orig {
		t.Fatal("gofix mutated source file; expected strictly read-only diagnostics")
	}
}

func TestRun_GoVetRealStdout(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/vetreal\n\ngo 1.27.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "v.go"), []byte("package vetreal\n\nimport \"fmt\"\n\nfunc F() { _ = fmt.Sprintf(\"%d\", \"s\") }\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	cfg.Tools = []string{ToolGoVet}
	findings, err := Run(t.Context(), dir, []string{"./..."}, config.DefaultGlobal(), nil, cfg, OSCmdRunner{})
	if err != nil {
		t.Fatalf("Run(govet) error = %v", err)
	}
	if len(findings) != 1 || findings[0].Rule != "govet/printf" {
		t.Fatalf("unexpected govet findings: %+v", findings)
	}
}
