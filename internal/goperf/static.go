package goperf

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/reporter"
)

// LoadedTarget holds loaded Go packages and their base working directory.
type LoadedTarget struct {
	WorkDir  string
	Packages []*packages.Package
}

// Load resolves and type-checks Go packages for the given directory and patterns.
func Load(ctx context.Context, dir string, patterns []string, includeTests bool) (*LoadedTarget, error) {
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve target directory %q: %w", dir, err)
	}

	mode := packages.NeedName |
		packages.NeedFiles |
		packages.NeedCompiledGoFiles |
		packages.NeedImports |
		packages.NeedTypes |
		packages.NeedTypesSizes |
		packages.NeedSyntax |
		packages.NeedTypesInfo |
		packages.NeedModule

	cfg := &packages.Config{
		Context: ctx,
		Dir:     absDir,
		Mode:    mode,
		Tests:   includeTests,
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, fmt.Errorf("load go packages: %w", err)
	}
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no go packages matched %v", patterns)
	}

	var loadErrs []string
	for _, pkg := range pkgs {
		for _, pkgErr := range pkg.Errors {
			loadErrs = append(loadErrs, pkgErr.Error())
		}
	}
	if len(loadErrs) > 0 {
		return nil, fmt.Errorf("go package errors:\n%s", strings.Join(loadErrs, "\n"))
	}

	return &LoadedTarget{
		WorkDir:  absDir,
		Packages: pkgs,
	}, nil
}

// AnalyzeStatic runs static rules GP001-GP006 across non-excluded Go files in target.
func AnalyzeStatic(target *LoadedTarget, global config.GlobalConfig, cfg *Config) ([]diagnostic.Finding, error) {
	if target == nil {
		return nil, fmt.Errorf("nil loaded target")
	}
	if cfg == nil {
		cfg = DefaultConfig()
	}

	type dedupKey struct {
		rule string
		file string
		line int
		col  int
	}
	seen := make(map[dedupKey]bool)
	var findings []diagnostic.Finding

	for _, pkg := range target.Packages {
		sizes := packageTypeSizes(pkg)
		activeFiles := filterPackageFiles(target.WorkDir, pkg, global.Exclude, cfg.Tests)
		if len(activeFiles) == 0 {
			continue
		}

		add := func(rule string, sev diagnostic.Severity, pos token.Pos, msg, suggestion string) {
			if !cfg.RuleEnabled(rule, sev) {
				return
			}
			position := pkg.Fset.Position(pos)
			if !position.IsValid() {
				return
			}
			rel := reporter.RelativePath(target.WorkDir, position.Filename)
			if MatchAnyGlob(global.Exclude, rel) {
				return
			}
			key := dedupKey{rule: rule, file: rel, line: position.Line, col: position.Column}
			if seen[key] {
				return
			}
			seen[key] = true
			findings = append(findings, diagnostic.Finding{
				Rule:       rule,
				Severity:   sev,
				File:       rel,
				Line:       position.Line,
				Col:        position.Column,
				Message:    msg,
				Suggestion: suggestion,
			})
		}

		checkMixedReceivers(pkg, activeFiles, add)

		for _, file := range activeFiles {
			ast.Inspect(file, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.FuncDecl:
					checkFieldList(pkg, sizes, cfg, node.Recv, "receiver", false, add)
					if node.Type != nil {
						checkFieldList(pkg, sizes, cfg, node.Type.Params, "parameter", true, add)
						checkFieldList(pkg, sizes, cfg, node.Type.Results, "return value", true, add)
					}
					checkSlicePreallocInBlock(pkg, node.Body, add)
				case *ast.FuncLit:
					if node.Type != nil {
						checkFieldList(pkg, sizes, cfg, node.Type.Params, "parameter", true, add)
						checkFieldList(pkg, sizes, cfg, node.Type.Results, "return value", true, add)
					}
					checkSlicePreallocInBlock(pkg, node.Body, add)
				case *ast.RangeStmt:
					checkRangeValueCopy(pkg, sizes, cfg, node, add)
					checkLoopBodyRules(pkg, node.Body, add)
				case *ast.ForStmt:
					checkLoopBodyRules(pkg, node.Body, add)
				}
				return true
			})
		}
	}

	return findings, nil
}

func filterPackageFiles(workDir string, pkg *packages.Package, excludes []string, includeTests bool) []*ast.File {
	files := make([]*ast.File, 0, len(pkg.Syntax))
	for _, f := range pkg.Syntax {
		pos := pkg.Fset.Position(f.Pos())
		if !pos.IsValid() {
			continue
		}
		if !includeTests && strings.HasSuffix(pos.Filename, "_test.go") {
			continue
		}
		rel := reporter.RelativePath(workDir, pos.Filename)
		if MatchAnyGlob(excludes, rel) {
			continue
		}
		files = append(files, f)
	}
	return files
}
