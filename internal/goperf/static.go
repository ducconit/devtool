package goperf

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/packages"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/goload"
	"github.com/ducconit/devtool/internal/reporter"
)

// LoadedTarget holds loaded Go packages and their base working directory.
type LoadedTarget = goload.Target

// Load resolves and type-checks Go packages for the given directory and patterns.
func Load(ctx context.Context, dir string, patterns []string, includeTests bool) (*LoadedTarget, error) {
	return goload.Load(ctx, dir, patterns, includeTests, goload.DefaultMode)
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
				case *ast.StructType:
					checkStructAlignment(pkg, sizes, cfg, node, add)
				}
				return true
			})
		}
	}

	return findings, nil
}

func filterPackageFiles(workDir string, pkg *packages.Package, excludes []string, includeTests bool) []*ast.File {
	return goload.FilterPackageFiles(workDir, pkg, excludes, includeTests)
}
