package gocheck

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/goperf"
)

// CmdResult captures process output and exit code from an executed command.
type CmdResult struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// CmdRunner abstracts binary lookup and command execution for testability.
type CmdRunner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, dir, name string, args ...string) (CmdResult, error)
}

// OSCmdRunner executes commands via the host OS using os/exec.
type OSCmdRunner struct{}

// LookPath checks whether file exists on PATH.
func (OSCmdRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

// Run executes name with args inside dir, returning ExitCode for normal exits.
func (OSCmdRunner) Run(ctx context.Context, dir, name string, args ...string) (CmdResult, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	res := CmdResult{
		Stdout: stdout.Bytes(),
		Stderr: stderr.Bytes(),
	}
	if err == nil {
		return res, nil
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, err
}

// Run executes configured checks concurrently and aggregates findings.
func Run(
	ctx context.Context,
	workDir string,
	patterns []string,
	global config.GlobalConfig,
	goperfCfg *goperf.Config,
	cfg *Config,
	runner CmdRunner,
) ([]diagnostic.Finding, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if runner == nil {
		runner = OSCmdRunner{}
	}
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	if goperfCfg == nil {
		goperfCfg = goperf.DefaultConfig()
	}

	tools := dedupeStrings(cfg.Tools)
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.TimeoutSec)*time.Second)
	defer cancel()

	type toolResult struct {
		findings []diagnostic.Finding
		err      error
	}
	results := make([]toolResult, len(tools))

	var wg sync.WaitGroup
	for i, tool := range tools {
		wg.Go(func() {
			f, err := runSingleTool(runCtx, workDir, patterns, global, goperfCfg, cfg, runner, tool)
			results[i] = toolResult{findings: f, err: err}
		})
	}
	wg.Wait()

	all := make([]diagnostic.Finding, 0, len(results))
	for i, res := range results {
		if res.err != nil {
			return nil, fmt.Errorf("%s: %w", tools[i], res.err)
		}
		all = append(all, res.findings...)
	}
	return all, nil
}

func runSingleTool(
	ctx context.Context,
	workDir string,
	patterns []string,
	global config.GlobalConfig,
	goperfCfg *goperf.Config,
	cfg *Config,
	runner CmdRunner,
	tool string,
) ([]diagnostic.Finding, error) {
	switch tool {
	case ToolGofmt:
		return runGofmt(ctx, workDir, patterns, global.Exclude, runner)
	case ToolGoVet:
		return runGoVet(ctx, workDir, patterns, global.Exclude, runner)
	case ToolGofix:
		return runGoFix(ctx, workDir, patterns, global.Exclude, cfg, runner)
	case ToolGolangci:
		return runGolangci(ctx, workDir, patterns, global.Exclude, cfg, runner)
	case ToolGovulncheck:
		return runGovulncheck(ctx, workDir, patterns, cfg, runner)
	case ToolGoperf:
		return runGoperf(ctx, workDir, patterns, global, goperfCfg, cfg)
	default:
		return nil, fmt.Errorf("unsupported tool %q", tool)
	}
}

func runGofmt(ctx context.Context, workDir string, patterns, exclude []string, runner CmdRunner) ([]diagnostic.Finding, error) {
	if _, err := runner.LookPath("gofmt"); err != nil {
		return nil, fmt.Errorf("gofmt not found in PATH: %w", err)
	}
	targets := gofmtTargets(workDir, patterns)
	args := append([]string{"-l"}, targets...)
	res, err := runner.Run(ctx, workDir, "gofmt", args...)
	if err != nil {
		return nil, fmt.Errorf("execute gofmt: %w", err)
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("gofmt exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	return ParseGofmtOutput(workDir, exclude, string(res.Stdout)), nil
}

func gofmtTargets(workDir string, patterns []string) []string {
	targets := make([]string, 0, len(patterns))
	seen := make(map[string]bool, len(patterns))
	for _, p := range patterns {
		trimmed := strings.TrimSuffix(strings.TrimSuffix(p, "/..."), "...")
		if trimmed == "" || trimmed == "." {
			trimmed = "."
		}
		full := trimmed
		if !filepath.IsAbs(full) && workDir != "" {
			full = filepath.Join(workDir, trimmed)
		}
		if _, err := os.Stat(full); err == nil && !seen[trimmed] {
			seen[trimmed] = true
			targets = append(targets, trimmed)
		}
	}
	if len(targets) == 0 {
		return []string{"."}
	}
	return targets
}

func runGoVet(ctx context.Context, workDir string, patterns, exclude []string, runner CmdRunner) ([]diagnostic.Finding, error) {
	if _, err := runner.LookPath("go"); err != nil {
		return nil, fmt.Errorf("go toolchain not found in PATH: %w", err)
	}
	args := append([]string{"vet", "-json"}, patterns...)
	res, err := runner.Run(ctx, workDir, "go", args...)
	if err != nil {
		return nil, fmt.Errorf("execute go vet: %w", err)
	}
	raw := strings.TrimSpace(string(res.Stdout))
	if raw == "" {
		raw = strings.TrimSpace(string(res.Stderr))
	}
	findings, parseErr := ParseGoVetJSON(workDir, exclude, raw)
	if parseErr != nil {
		if res.ExitCode != 0 {
			return nil, fmt.Errorf("go vet exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
		}
		return nil, parseErr
	}
	return findings, nil
}

func runGoFix(ctx context.Context, workDir string, patterns, exclude []string, cfg *Config, runner CmdRunner) ([]diagnostic.Finding, error) {
	if _, err := runner.LookPath("go"); err != nil {
		return nil, fmt.Errorf("go toolchain not found in PATH: %w", err)
	}
	envRes, err := runner.Run(ctx, workDir, "go", "env", "GOTOOLDIR")
	if err != nil || envRes.ExitCode != 0 {
		return nil, fmt.Errorf("resolve GOTOOLDIR: %w", err)
	}
	toolDir := strings.TrimSpace(string(envRes.Stdout))
	fixName := "fix"
	if runtime.GOOS == "windows" {
		fixName = "fix.exe"
	}
	fixBin := filepath.Join(toolDir, fixName)
	if _, err := runner.LookPath(fixBin); err != nil {
		return handleMissingTool(cfg.MissingTool, "go tool fix", "Upgrade to Go 1.26+ for modernized go fix")
	}

	args := append([]string{"vet", "-vettool=" + fixBin, "-json"}, patterns...)
	res, err := runner.Run(ctx, workDir, "go", args...)
	if err != nil {
		return nil, fmt.Errorf("execute go fix check: %w", err)
	}
	raw := strings.TrimSpace(string(res.Stdout))
	if raw == "" {
		raw = strings.TrimSpace(string(res.Stderr))
	}
	findings, parseErr := ParseGoFixJSON(workDir, exclude, raw)
	if parseErr != nil {
		if res.ExitCode != 0 {
			return nil, fmt.Errorf("go fix check exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
		}
		return nil, parseErr
	}
	return findings, nil
}

func runGolangci(
	ctx context.Context,
	workDir string,
	patterns, exclude []string,
	cfg *Config,
	runner CmdRunner,
) ([]diagnostic.Finding, error) {
	if _, err := runner.LookPath("golangci-lint"); err != nil {
		return handleMissingTool(cfg.MissingTool, "golangci-lint", "go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest")
	}

	verRes, _ := runner.Run(ctx, workDir, "golangci-lint", "--version")
	isV2 := isGolangciV2(string(verRes.Stdout) + string(verRes.Stderr))

	var args []string
	if isV2 {
		args = []string{"run", "--output.json.path", "stdout", "--show-stats=false"}
	} else {
		args = []string{"run", "--out-format", "json"}
	}
	if cfg.Tests {
		args = append(args, "--tests=true")
	} else {
		args = append(args, "--tests=false")
	}
	args = append(args, patterns...)

	res, err := runner.Run(ctx, workDir, "golangci-lint", args...)
	if err != nil {
		return nil, fmt.Errorf("execute golangci-lint: %w", err)
	}
	if res.ExitCode > 1 {
		return nil, fmt.Errorf("golangci-lint exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	return ParseGolangciJSON(workDir, exclude, string(res.Stdout))
}

func isGolangciV2(versionOutput string) bool {
	return strings.Contains(versionOutput, "version 2.") || strings.Contains(versionOutput, "version v2.")
}

func runGovulncheck(
	ctx context.Context,
	workDir string,
	patterns []string,
	cfg *Config,
	runner CmdRunner,
) ([]diagnostic.Finding, error) {
	if _, err := runner.LookPath("govulncheck"); err != nil {
		return handleMissingTool(cfg.MissingTool, "govulncheck", "go install golang.org/x/vuln/cmd/govulncheck@latest")
	}
	args := append([]string{"-json"}, patterns...)
	res, err := runner.Run(ctx, workDir, "govulncheck", args...)
	if err != nil {
		return nil, fmt.Errorf("execute govulncheck: %w", err)
	}
	if res.ExitCode != 0 && res.ExitCode != 3 {
		return nil, fmt.Errorf("govulncheck exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	findings, parseErr := ParseGovulncheckJSON(workDir, string(res.Stdout))
	if parseErr != nil {
		if res.ExitCode != 0 {
			return nil, fmt.Errorf("govulncheck exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
		}
		return nil, parseErr
	}
	return findings, nil
}

func runGoperf(
	ctx context.Context,
	workDir string,
	patterns []string,
	global config.GlobalConfig,
	baseCfg *goperf.Config,
	cfg *Config,
) ([]diagnostic.Finding, error) {
	gpCfg := *baseCfg
	if cfg.Tests {
		gpCfg.Tests = true
	}
	if cfg.Escape {
		gpCfg.Escape = true
	}

	target, err := goperf.Load(ctx, workDir, patterns, gpCfg.Tests)
	if err != nil {
		return nil, err
	}
	findings, err := goperf.AnalyzeStatic(target, global, &gpCfg)
	if err != nil {
		return nil, err
	}
	if gpCfg.Escape {
		escFindings, escErr := goperf.AnalyzeEscape(ctx, target, global, &gpCfg, patterns)
		if escErr != nil {
			return nil, escErr
		}
		findings = append(findings, escFindings...)
	}
	for i := range findings {
		findings[i].Rule = ToolGoperf + "/" + findings[i].Rule
	}
	return findings, nil
}

func handleMissingTool(policy MissingToolPolicy, binary, installCmd string) ([]diagnostic.Finding, error) {
	switch policy {
	case PolicySkip:
		return nil, nil
	case PolicyError:
		return nil, fmt.Errorf("%s not found in PATH (install with: %s)", binary, installCmd)
	default:
		return []diagnostic.Finding{
			{
				Rule:       "gocheck/missing-tool",
				Severity:   diagnostic.SeverityInfo,
				File:       "go.mod",
				Line:       1,
				Col:        1,
				Message:    fmt.Sprintf("optional tool %s is not installed", binary),
				Suggestion: fmt.Sprintf("Install with: %s", installCmd),
			},
		}, nil
	}
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	return out
}
