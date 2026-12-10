package goload

import (
	"context"
	"fmt"
	"go/ast"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/ducconit/devtool/internal/glob"
	"github.com/ducconit/devtool/internal/reporter"
)

// DefaultMode is the standard go/packages load mode used by AST/type analyzers.
const DefaultMode = packages.NeedName |
	packages.NeedFiles |
	packages.NeedCompiledGoFiles |
	packages.NeedImports |
	packages.NeedTypes |
	packages.NeedTypesSizes |
	packages.NeedSyntax |
	packages.NeedTypesInfo |
	packages.NeedModule

// Target holds loaded Go packages and their base working directory.
type Target struct {
	WorkDir  string
	Packages []*packages.Package
}

// Load resolves and type-checks Go packages for the given directory and patterns.
func Load(ctx context.Context, dir string, patterns []string, includeTests bool, mode packages.LoadMode) (*Target, error) {
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	if mode == 0 {
		mode = DefaultMode
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve target directory %q: %w", dir, err)
	}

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

	return &Target{
		WorkDir:  absDir,
		Packages: pkgs,
	}, nil
}

// FilterPackageFiles returns non-excluded AST files in pkg.
func FilterPackageFiles(workDir string, pkg *packages.Package, excludes []string, includeTests bool) []*ast.File {
	if pkg == nil {
		return nil
	}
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
		if glob.MatchAny(excludes, rel) {
			continue
		}
		files = append(files, f)
	}
	return files
}
