package goperf

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/tools/go/packages"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/reporter"
)

const escapeCmdTimeout = 60 * time.Second

// EscapeDiagnostic represents a parsed Go compiler heap-escape message.
type EscapeDiagnostic struct {
	File   string
	Line   int
	Col    int
	Raw    string
	Reason string
}

var escapeLinePattern = regexp.MustCompile(`^(.+?):(\d+):(\d+): (.*)$`)

// ParseEscapeOutput parses Go compiler -gcflags="-m=2" diagnostics into
// deduplicated heap-escape entries.
func ParseEscapeOutput(stderr string) []EscapeDiagnostic {
	type key struct {
		file string
		line int
		col  int
	}
	indexByKey := make(map[key]int)
	fileLines := strings.Split(stderr, "\n")
	out := make([]EscapeDiagnostic, 0, len(fileLines))
	var lastIdx = -1

	for _, rawLine := range fileLines {
		line := strings.TrimRight(rawLine, "\r")
		m := escapeLinePattern.FindStringSubmatch(line)
		if m == nil {
			lastIdx = -1
			continue
		}
		file := filepath.ToSlash(filepath.Clean(m[1]))
		lineNum, err1 := strconv.Atoi(m[2])
		colNum, err2 := strconv.Atoi(m[3])
		msg := m[4]
		if err1 != nil || err2 != nil {
			lastIdx = -1
			continue
		}

		if strings.HasPrefix(msg, "  from ") || strings.HasPrefix(msg, "\tfrom ") {
			if lastIdx >= 0 && out[lastIdx].Reason == "" {
				out[lastIdx].Reason = strings.TrimSpace(msg)
			}
			continue
		}

		if !strings.Contains(msg, "escapes to heap") && !strings.HasPrefix(msg, "moved to heap:") {
			lastIdx = -1
			continue
		}

		k := key{file: file, line: lineNum, col: colNum}
		if idx, exists := indexByKey[k]; exists {
			lastIdx = idx
			continue
		}

		out = append(out, EscapeDiagnostic{
			File: file,
			Line: lineNum,
			Col:  colNum,
			Raw:  strings.TrimSuffix(strings.TrimSpace(msg), ":"),
		})
		idx := len(out) - 1
		indexByKey[k] = idx
		lastIdx = idx
	}

	return out
}

// AnalyzeEscape runs Go compiler escape analysis (-gcflags="-m=2") and emits GP101 findings.
func AnalyzeEscape(
	ctx context.Context,
	target *LoadedTarget,
	global config.GlobalConfig,
	cfg *Config,
	patterns []string,
) ([]diagnostic.Finding, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	if !cfg.Escape || !cfg.RuleEnabled(RuleHeapEscape, diagnostic.SeverityInfo) {
		return nil, nil
	}
	if target == nil {
		return nil, fmt.Errorf("nil loaded target")
	}
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}

	tmpDir, err := os.MkdirTemp("", "goperf-escape-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir for escape analysis: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	var combinedStderr strings.Builder
	buildArgs := []string{"build", "-gcflags=-m=2"}
	if hasMainPackage(target.Packages) {
		buildArgs = append(buildArgs, "-o", tmpDir+string(filepath.Separator))
	}
	buildArgs = append(buildArgs, patterns...)
	stderr, err := runGoCommand(ctx, target.WorkDir, buildArgs)
	if err != nil {
		return nil, err
	}
	combinedStderr.WriteString(stderr)

	if cfg.Tests {
		testOutDir := filepath.Join(tmpDir, "tests")
		if mkErr := os.MkdirAll(testOutDir, 0o755); mkErr != nil {
			return nil, fmt.Errorf("create temp test dir: %w", mkErr)
		}
		for i, testPkg := range collectTestPackagePaths(target.Packages) {
			testBin := filepath.Join(testOutDir, fmt.Sprintf("pkg_%d.test", i))
			testArgs := []string{"test", "-c", "-gcflags=-m=2", "-o", testBin, testPkg}
			testStderr, testErr := runGoCommand(ctx, target.WorkDir, testArgs)
			if testErr != nil {
				return nil, testErr
			}
			combinedStderr.WriteByte('\n')
			combinedStderr.WriteString(testStderr)
		}
	}

	parsed := ParseEscapeOutput(combinedStderr.String())
	if len(parsed) == 0 {
		return nil, nil
	}

	fileCtx := buildFileEscapeContext(target, cfg.MaxStructBytes)
	baseDirs := collectBaseDirs(target)

	type dedupKey struct {
		file string
		line int
		col  int
	}
	seen := make(map[dedupKey]bool, len(parsed))
	findings := make([]diagnostic.Finding, 0, len(parsed))

	for _, esc := range parsed {
		absPath := resolveEscapeFilePath(esc.File, baseDirs)
		rel := reporter.RelativePath(target.WorkDir, absPath)
		if !cfg.Tests && strings.HasSuffix(rel, "_test.go") {
			continue
		}
		if MatchAnyGlob(global.Exclude, rel) {
			continue
		}

		reasonLabel := "heap escape"
		if !cfg.EscapeAll {
			var matched bool
			reasonLabel, matched = fileCtx.classify(rel, esc)
			if !matched {
				continue
			}
		}

		k := dedupKey{file: rel, line: esc.Line, col: esc.Col}
		if seen[k] {
			continue
		}
		seen[k] = true

		msg := fmt.Sprintf("%s (%s)", esc.Raw, reasonLabel)
		if esc.Reason != "" {
			msg = fmt.Sprintf("%s (%s: %s)", esc.Raw, reasonLabel, esc.Reason)
		}

		findings = append(findings, diagnostic.Finding{
			Rule:       RuleHeapEscape,
			Severity:   diagnostic.SeverityInfo,
			File:       rel,
			Line:       esc.Line,
			Col:        esc.Col,
			Message:    msg,
			Suggestion: "Avoid heap allocation on hot paths (keep value on stack, avoid interface boxing, or reuse buffers)",
		})
	}

	return findings, nil
}

func runGoCommand(ctx context.Context, dir string, args []string) (string, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, escapeCmdTimeout)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, "go", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return "", fmt.Errorf("go %s failed: %w: %s", strings.Join(args[:2], " "), err, msg)
	}
	return stderr.String(), nil
}

func hasMainPackage(pkgs []*packages.Package) bool {
	for _, pkg := range pkgs {
		if pkg == nil || pkg.ForTest != "" || strings.HasSuffix(pkg.ID, ".test") {
			continue
		}
		if pkg.Name == "main" {
			return true
		}
	}
	return false
}

func collectTestPackagePaths(pkgs []*packages.Package) []string {
	seen := make(map[string]bool, len(pkgs))
	out := make([]string, 0, len(pkgs))
	for _, pkg := range pkgs {
		if pkg == nil || pkg.ForTest == "" {
			continue
		}
		if !seen[pkg.ForTest] {
			seen[pkg.ForTest] = true
			out = append(out, pkg.ForTest)
		}
	}
	return out
}

func collectBaseDirs(target *LoadedTarget) []string {
	seen := make(map[string]bool)
	var dirs []string
	addDir := func(d string) {
		if d == "" {
			return
		}
		clean := filepath.Clean(d)
		if !seen[clean] {
			seen[clean] = true
			dirs = append(dirs, clean)
		}
	}
	addDir(target.WorkDir)
	for _, pkg := range target.Packages {
		if pkg != nil && pkg.Module != nil {
			addDir(pkg.Module.Dir)
		}
	}
	return dirs
}

func resolveEscapeFilePath(escFile string, baseDirs []string) string {
	if filepath.IsAbs(escFile) {
		return filepath.Clean(escFile)
	}
	relNative := filepath.FromSlash(escFile)
	for _, base := range baseDirs {
		candidate := filepath.Join(base, relNative)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	if len(baseDirs) > 0 {
		return filepath.Join(baseDirs[0], relNative)
	}
	return filepath.Clean(relNative)
}

type lineRange struct {
	start int
	end   int
}

type fileEscapeMeta struct {
	loopRanges     []lineRange
	interfaceLines map[int]bool
	largeLines     map[int]bool
}

type escapeContextIndex struct {
	byFile map[string]*fileEscapeMeta
}

func buildFileEscapeContext(target *LoadedTarget, maxStructBytes int64) escapeContextIndex {
	idx := escapeContextIndex{byFile: make(map[string]*fileEscapeMeta)}
	if target == nil {
		return idx
	}

	for _, pkg := range target.Packages {
		if pkg.TypesInfo == nil {
			continue
		}
		sizes := packageTypeSizes(pkg)
		for _, file := range pkg.Syntax {
			pos := pkg.Fset.Position(file.Pos())
			if !pos.IsValid() {
				continue
			}
			rel := reporter.RelativePath(target.WorkDir, pos.Filename)
			meta := idx.byFile[rel]
			if meta == nil {
				meta = &fileEscapeMeta{
					interfaceLines: make(map[int]bool),
					largeLines:     make(map[int]bool),
				}
				idx.byFile[rel] = meta
			}

			ast.Inspect(file, func(n ast.Node) bool {
				if n == nil {
					return false
				}
				switch node := n.(type) {
				case *ast.ForStmt:
					if node.Body != nil {
						s := pkg.Fset.Position(node.Body.Pos()).Line
						e := pkg.Fset.Position(node.Body.End()).Line
						meta.loopRanges = append(meta.loopRanges, lineRange{start: s, end: e})
					}
				case *ast.RangeStmt:
					if node.Body != nil {
						s := pkg.Fset.Position(node.Body.Pos()).Line
						e := pkg.Fset.Position(node.Body.End()).Line
						meta.loopRanges = append(meta.loopRanges, lineRange{start: s, end: e})
					}
				case *ast.AssignStmt:
					if len(node.Lhs) == len(node.Rhs) {
						for i, lhs := range node.Lhs {
							lhsT := pkg.TypesInfo.TypeOf(lhs)
							rhsT := pkg.TypesInfo.TypeOf(node.Rhs[i])
							if isInterfaceBoxing(lhsT, rhsT) {
								meta.interfaceLines[pkg.Fset.Position(node.Rhs[i].Pos()).Line] = true
								meta.interfaceLines[pkg.Fset.Position(lhs.Pos()).Line] = true
							}
						}
					}
				case *ast.ValueSpec:
					if node.Type != nil {
						lhsT := pkg.TypesInfo.TypeOf(node.Type)
						for _, v := range node.Values {
							if isInterfaceBoxing(lhsT, pkg.TypesInfo.TypeOf(v)) {
								meta.interfaceLines[pkg.Fset.Position(v.Pos()).Line] = true
							}
						}
					}
				case *ast.CallExpr:
					if isErrorFactoryCall(pkg.TypesInfo, node) {
						return true
					}
					if fnT, ok := pkg.TypesInfo.TypeOf(node.Fun).(*types.Signature); ok {
						params := fnT.Params()
						for i, arg := range node.Args {
							if i < params.Len() {
								if isInterfaceBoxing(params.At(i).Type(), pkg.TypesInfo.TypeOf(arg)) {
									meta.interfaceLines[pkg.Fset.Position(arg.Pos()).Line] = true
								}
							}
						}
					}
				case *ast.ReturnStmt:
					line := pkg.Fset.Position(node.Pos()).Line
					for _, res := range node.Results {
						markLargeExpr(pkg.Fset, pkg.TypesInfo, sizes, res, maxStructBytes, meta.largeLines)
						if t := pkg.TypesInfo.TypeOf(res); t != nil && !isErrorType(t) {
							if _, ok := t.Underlying().(*types.Interface); ok {
								meta.interfaceLines[line] = true
							}
						}
					}
				case *ast.CompositeLit:
					markLargeExpr(pkg.Fset, pkg.TypesInfo, sizes, node, maxStructBytes, meta.largeLines)
				case *ast.UnaryExpr:
					if node.Op == token.AND {
						markLargeExpr(pkg.Fset, pkg.TypesInfo, sizes, node, maxStructBytes, meta.largeLines)
					}
				}
				return true
			})
		}
	}

	return idx
}

func markLargeExpr(
	fset *token.FileSet,
	info *types.Info,
	sizes types.Sizes,
	expr ast.Expr,
	maxStructBytes int64,
	largeLines map[int]bool,
) {
	t := info.TypeOf(expr)
	if t == nil {
		return
	}
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if _, ok := isStructType(t); ok {
		if size, ok := safeSizeof(sizes, t); ok && size >= maxStructBytes {
			largeLines[fset.Position(expr.Pos()).Line] = true
		}
	}
}

func isInterfaceBoxing(dst, src types.Type) bool {
	if dst == nil || src == nil || isErrorType(dst) {
		return false
	}
	if _, ok := dst.Underlying().(*types.Interface); !ok {
		return false
	}
	_, srcIsIface := src.Underlying().(*types.Interface)
	return !srcIsIface
}

func isErrorType(t types.Type) bool {
	errType := types.Universe.Lookup("error").Type()
	return types.Identical(t, errType)
}

func isErrorFactoryCall(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	pkgName, ok := info.Uses[ident].(*types.PkgName)
	if !ok || pkgName.Imported() == nil {
		return false
	}
	switch pkgName.Imported().Path() {
	case "fmt":
		return sel.Sel.Name == "Errorf"
	case "errors":
		return sel.Sel.Name == "New"
	default:
		return false
	}
}

func (idx escapeContextIndex) classify(relFile string, esc EscapeDiagnostic) (string, bool) {
	meta := idx.byFile[relFile]
	if meta != nil {
		for _, r := range meta.loopRanges {
			if esc.Line >= r.start && esc.Line <= r.end {
				return "inside loop", true
			}
		}
		if meta.interfaceLines[esc.Line] {
			return "interface boxing", true
		}
		if meta.largeLines[esc.Line] {
			return "large struct", true
		}
	}
	if strings.Contains(esc.Reason, "interface") || strings.Contains(esc.Raw, "interface") {
		return "interface boxing", true
	}
	return "", false
}
