package profcheck

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/glob"
	"github.com/ducconit/devtool/internal/reporter"
)

// CmdResult holds output and exit code from running an external command.
type CmdResult struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// CmdRunner abstracts command execution for deterministic testing.
type CmdRunner interface {
	Run(ctx context.Context, dir, name string, args ...string) (CmdResult, error)
}

// OSCmdRunner executes commands via os/exec.
type OSCmdRunner struct{}

// Run executes name with args inside dir.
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

// Run either analyzes existing CPU/memory profiles or runs benchmarks to capture
// and filter top repository hotspots into diagnostic findings.
func Run(
	ctx context.Context,
	workDir string,
	patterns []string,
	global config.GlobalConfig,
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

	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return nil, fmt.Errorf("resolve working directory %q: %w", workDir, err)
	}
	modulePath := readModulePath(ctx, absWorkDir)

	if cfg.CPUProfile != "" || cfg.MemProfile != "" {
		return analyzeExistingProfiles(ctx, absWorkDir, modulePath, global, cfg, runner)
	}

	benchPkgs, err := listBenchPackages(ctx, absWorkDir, patterns, global.Exclude)
	if err != nil {
		return nil, err
	}
	if len(benchPkgs) == 0 {
		return nil, fmt.Errorf("no Benchmark* functions found in %v", patterns)
	}

	all := make([]diagnostic.Finding, 0, len(benchPkgs)*cfg.Top)
	for _, pkgPath := range benchPkgs {
		findings, pkgErr := runPkgProfile(ctx, absWorkDir, modulePath, pkgPath, global, cfg, runner)
		if pkgErr != nil {
			return nil, pkgErr
		}
		all = append(all, findings...)
	}
	return all, nil
}

func analyzeExistingProfiles(
	ctx context.Context,
	workDir string,
	modulePath string,
	global config.GlobalConfig,
	cfg *Config,
	runner CmdRunner,
) ([]diagnostic.Finding, error) {
	var all []diagnostic.Finding
	if cfg.CPUProfile != "" {
		cpuPath := resolveProfilePath(workDir, cfg.CPUProfile)
		if _, err := os.Stat(cpuPath); err != nil {
			return nil, fmt.Errorf("cpu profile %q: %w", cfg.CPUProfile, err)
		}
		f, err := inspectProfile(ctx, workDir, modulePath, cpuPath, "", RuleCPUHotspot, "CPU", global, cfg, runner)
		if err != nil {
			return nil, err
		}
		all = append(all, f...)
	}
	if cfg.MemProfile != "" {
		memPath := resolveProfilePath(workDir, cfg.MemProfile)
		if _, err := os.Stat(memPath); err != nil {
			return nil, fmt.Errorf("mem profile %q: %w", cfg.MemProfile, err)
		}
		fSpace, err := inspectProfile(ctx, workDir, modulePath, memPath, "alloc_space", RuleAllocSpace, "alloc_space", global, cfg, runner)
		if err != nil {
			return nil, err
		}
		all = append(all, fSpace...)

		fObjs, err := inspectProfile(ctx, workDir, modulePath, memPath, "alloc_objects", RuleAllocObjects, "alloc_objects", global, cfg, runner)
		if err != nil {
			return nil, err
		}
		all = append(all, fObjs...)
	}
	return all, nil
}

func resolveProfilePath(workDir, p string) string {
	if filepath.IsAbs(p) || workDir == "" {
		return p
	}
	return filepath.Join(workDir, p)
}

func runPkgProfile(
	ctx context.Context,
	workDir string,
	modulePath string,
	pkgPath string,
	global config.GlobalConfig,
	cfg *Config,
	runner CmdRunner,
) ([]diagnostic.Finding, error) {
	tmpDir, err := os.MkdirTemp("", "profcheck-*")
	if err != nil {
		return nil, fmt.Errorf("create temp profile dir: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	cpuFile := filepath.Join(tmpDir, "cpu.out")
	memFile := filepath.Join(tmpDir, "mem.out")
	testBin := filepath.Join(tmpDir, "bench.test")
	benchTime := cfg.BenchTime
	if strings.TrimSpace(benchTime) == "" {
		benchTime = "1s"
	}

	args := []string{
		"test",
		"-o=" + testBin,
		"-run=^$",
		"-bench=" + cfg.Bench,
		"-benchmem",
		"-benchtime=" + benchTime,
		"-cpuprofile=" + cpuFile,
		"-memprofile=" + memFile,
		pkgPath,
	}
	res, err := runner.Run(ctx, workDir, "go", args...)
	if err != nil {
		return nil, fmt.Errorf("run benchmarks for %s: %w", pkgPath, err)
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("go test benchmark failed for %s (exit %d): %s",
			pkgPath, res.ExitCode, strings.TrimSpace(string(res.Stderr)+string(res.Stdout)))
	}

	var all []diagnostic.Finding
	cpuFindings, err := inspectProfile(ctx, workDir, modulePath, cpuFile, "", RuleCPUHotspot, "CPU", global, cfg, runner)
	if err != nil {
		return nil, err
	}
	all = append(all, cpuFindings...)

	spaceFindings, err := inspectProfile(ctx, workDir, modulePath, memFile, "alloc_space", RuleAllocSpace, "alloc_space", global, cfg, runner)
	if err != nil {
		return nil, err
	}
	all = append(all, spaceFindings...)

	objFindings, err := inspectProfile(ctx, workDir, modulePath, memFile, "alloc_objects", RuleAllocObjects, "alloc_objects", global, cfg, runner)
	if err != nil {
		return nil, err
	}
	all = append(all, objFindings...)

	return all, nil
}

func inspectProfile(
	ctx context.Context,
	workDir string,
	modulePath string,
	profilePath string,
	sampleIndex string,
	ruleID string,
	kindLabel string,
	global config.GlobalConfig,
	cfg *Config,
	runner CmdRunner,
) ([]diagnostic.Finding, error) {
	args := []string{"tool", "pprof", "-top", "-lines", "-trim=false", "-nodecount=0"}
	if sampleIndex != "" {
		args = append(args, "-sample_index="+sampleIndex)
	}
	args = append(args, profilePath)

	res, err := runner.Run(ctx, workDir, "go", args...)
	if err != nil {
		return nil, fmt.Errorf("run go tool pprof (%s): %w", kindLabel, err)
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("go tool pprof (%s) exited %d: %s", kindLabel, res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}

	entries, err := ParsePprofTop(string(res.Stdout))
	if err != nil {
		return nil, err
	}

	findings := make([]diagnostic.Finding, 0, min(cfg.Top, len(entries)))
	for i := range entries {
		entry := &entries[i]
		if len(findings) >= cfg.Top {
			break
		}
		if entry.FlatPct == 0 && entry.CumPct == 0 {
			continue
		}

		relFile := normalizeProfileFile(workDir, entry.File)
		if !cfg.AllFrames && !isRepoFrame(workDir, modulePath, entry, relFile) {
			continue
		}
		if relFile != "" && glob.MatchAny(global.Exclude, relFile) {
			continue
		}

		fileOut := relFile
		if fileOut == "" {
			fileOut = "go.mod"
		}
		lineOut := entry.Line
		if lineOut <= 0 {
			lineOut = 1
		}

		sev := diagnostic.SeverityInfo
		if entry.FlatPct >= cfg.WarnPercent {
			sev = diagnostic.SeverityWarn
		}

		findings = append(findings, diagnostic.Finding{
			Rule:       ruleID,
			Severity:   sev,
			File:       fileOut,
			Line:       lineOut,
			Col:        1,
			Message:    fmt.Sprintf("%s hotspot in %s: flat=%s (%s), cum=%s (%s)", kindLabel, entry.FuncName, entry.FlatStr, entry.FlatPctStr, entry.CumStr, entry.CumPctStr),
			Suggestion: hotspotSuggestion(ruleID, fileOut, lineOut),
		})
	}
	return findings, nil
}

func hotspotSuggestion(ruleID, file string, line int) string {
	switch ruleID {
	case RuleCPUHotspot:
		return fmt.Sprintf("Inspect hot loop or algorithm at %s:%d", file, line)
	default:
		return fmt.Sprintf("Inspect allocations at %s:%d or run goperf --escape ./...", file, line)
	}
}

func normalizeProfileFile(workDir, file string) string {
	if file == "" {
		return ""
	}
	rel := reporter.RelativePath(workDir, file)
	if strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return filepath.ToSlash(filepath.Clean(file))
	}
	return rel
}

func isRepoFrame(workDir, modulePath string, entry *PprofEntry, relFile string) bool {
	if strings.HasPrefix(entry.FuncName, "runtime.") || strings.HasPrefix(entry.FuncName, "testing.") {
		return false
	}
	if modulePath != "" && (entry.FuncName == modulePath || strings.HasPrefix(entry.FuncName, modulePath+"/") || strings.HasPrefix(entry.FuncName, modulePath+".")) {
		return true
	}
	if entry.File != "" {
		rel := reporter.RelativePath(workDir, entry.File)
		if !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel) && relFile != "" {
			return true
		}
	}
	return false
}

func readModulePath(ctx context.Context, workDir string) string {
	cmd := exec.CommandContext(ctx, "go", "list", "-m", "-f", "{{.Path}}")
	cmd.Dir = workDir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func listBenchPackages(ctx context.Context, workDir string, patterns, exclude []string) ([]string, error) {
	args := append([]string{"list", "-f", `{{.ImportPath}}||{{.Dir}}||{{join .TestGoFiles ","}}||{{join .XTestGoFiles ","}}`}, patterns...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = workDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("list target packages: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}

	rawLines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	benchPkgs := make([]string, 0, len(rawLines))
	fset := token.NewFileSet()
	for _, rawLine := range rawLines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "||")
		if len(parts) != 4 {
			continue
		}
		importPath, pkgDir := parts[0], parts[1]
		var testFiles []string
		for _, rawFiles := range []string{parts[2], parts[3]} {
			for f := range strings.SplitSeq(rawFiles, ",") {
				if trimmed := strings.TrimSpace(f); trimmed != "" {
					full := filepath.Join(pkgDir, trimmed)
					rel := reporter.RelativePath(workDir, full)
					if glob.MatchAny(exclude, rel) {
						continue
					}
					testFiles = append(testFiles, full)
				}
			}
		}
		if len(testFiles) == 0 {
			continue
		}
		if hasBenchmarkInFiles(fset, testFiles) {
			benchPkgs = append(benchPkgs, importPath)
		}
	}
	return benchPkgs, nil
}

func hasBenchmarkInFiles(fset *token.FileSet, files []string) bool {
	for _, path := range files {
		af, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			continue
		}
		for _, decl := range af.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue
			}
			if strings.HasPrefix(fn.Name.Name, "Benchmark") {
				return true
			}
		}
	}
	return false
}
