package gomap

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/goload"
	"github.com/ducconit/devtool/internal/reporter"
)

// Entrypoint describes a package entrypoint (main, init).
type Entrypoint struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// InterfaceInfo describes a Go interface declaration.
type InterfaceInfo struct {
	Name    string   `json:"name"`
	File    string   `json:"file"`
	Line    int      `json:"line"`
	Methods []string `json:"methods"`
}

// StructInfo describes a Go struct, its fields, methods, and satisfied interfaces.
type StructInfo struct {
	Name          string   `json:"name"`
	File          string   `json:"file"`
	Line          int      `json:"line"`
	Fields        []string `json:"fields"`
	OmittedFields int      `json:"omitted_fields,omitempty"`
	Methods       []string `json:"methods,omitempty"`
	Implements    []string `json:"implements,omitempty"`
}

// FuncInfo describes a package-level function signature.
type FuncInfo struct {
	Signature string `json:"signature"`
	File      string `json:"file"`
	Line      int    `json:"line"`
}

// PackageMap summarizes one loaded Go package.
type PackageMap struct {
	ImportPath   string          `json:"import_path"`
	Dir          string          `json:"dir"`
	IsMain       bool            `json:"is_main,omitempty"`
	InternalDeps []string        `json:"internal_deps,omitempty"`
	Entrypoints  []Entrypoint    `json:"entrypoints,omitempty"`
	Interfaces   []InterfaceInfo `json:"interfaces,omitempty"`
	Structs      []StructInfo    `json:"structs,omitempty"`
	Funcs        []FuncInfo      `json:"funcs,omitempty"`
}

// MapStats summarizes entity counts across the mapped packages.
type MapStats struct {
	Packages   int `json:"packages"`
	Interfaces int `json:"interfaces"`
	Structs    int `json:"structs"`
	Funcs      int `json:"funcs"`
}

// MapReport is the top-level architectural skeleton returned by gomap.
type MapReport struct {
	Tool     string       `json:"tool"`
	Version  string       `json:"version"`
	Module   string       `json:"module"`
	Packages []PackageMap `json:"packages"`
	Stats    MapStats     `json:"stats"`
}

type namedInterface struct {
	label string
	iface *types.Interface
}

// Build extracts a compact architectural skeleton from target.
func Build(target *goload.Target, global config.GlobalConfig, cfg *Config) (*MapReport, error) {
	if target == nil {
		return nil, fmt.Errorf("nil loaded target")
	}
	if cfg == nil {
		cfg = DefaultConfig()
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	modulePath := detectModulePath(target.Packages)
	loadedPaths := make(map[string]bool, len(target.Packages))
	for _, pkg := range target.Packages {
		loadedPaths[pkg.PkgPath] = true
	}

	activeByPkg := make(map[*packages.Package][]*ast.File, len(target.Packages))
	ifaces := make([]namedInterface, 0, len(target.Packages))

	for _, pkg := range target.Packages {
		active := goload.FilterPackageFiles(target.WorkDir, pkg, global.Exclude, cfg.Tests)
		if len(active) == 0 {
			continue
		}
		activeByPkg[pkg] = active
		ifaces = append(ifaces, collectPackageInterfaces(pkg, active, cfg.Unexported)...)
	}

	pkgMaps := make([]PackageMap, 0, len(activeByPkg))
	var stats MapStats

	for _, pkg := range target.Packages {
		active := activeByPkg[pkg]
		if len(active) == 0 {
			continue
		}
		var pm PackageMap
		extractPackageMap(target.WorkDir, pkg, active, modulePath, loadedPaths, ifaces, cfg, &pm)
		pkgMaps = append(pkgMaps, pm)
		stats.Packages++
		stats.Interfaces += len(pm.Interfaces)
		stats.Structs += len(pm.Structs)
		stats.Funcs += len(pm.Funcs)
	}

	slices.SortFunc(pkgMaps, func(a, b PackageMap) int {
		return cmp.Compare(a.ImportPath, b.ImportPath)
	})

	return &MapReport{
		Tool:     "gomap",
		Module:   modulePath,
		Packages: pkgMaps,
		Stats:    stats,
	}, nil
}

func detectModulePath(pkgs []*packages.Package) string {
	for _, pkg := range pkgs {
		if pkg != nil && pkg.Module != nil && pkg.Module.Path != "" {
			return pkg.Module.Path
		}
	}
	if len(pkgs) > 0 && pkgs[0] != nil {
		return pkgs[0].PkgPath
	}
	return ""
}

func collectPackageInterfaces(pkg *packages.Package, active []*ast.File, includeUnexported bool) []namedInterface {
	if pkg.TypesInfo == nil {
		return nil
	}
	var out []namedInterface
	for _, file := range active {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}
			for _, spec := range genDecl.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if !includeUnexported && !ts.Name.IsExported() {
					continue
				}
				obj := pkg.TypesInfo.Defs[ts.Name]
				if obj == nil {
					continue
				}
				named, ok := obj.Type().(*types.Named)
				if !ok || named.TypeParams().Len() > 0 {
					continue
				}
				iface, ok := named.Underlying().(*types.Interface)
				if !ok || iface.NumMethods() == 0 {
					continue
				}
				out = append(out, namedInterface{
					label: pkg.Name + "." + ts.Name.Name,
					iface: iface,
				})
			}
		}
	}
	return out
}

func extractPackageMap(
	workDir string,
	pkg *packages.Package,
	active []*ast.File,
	modulePath string,
	loadedPaths map[string]bool,
	allIfaces []namedInterface,
	cfg *Config,
	pm *PackageMap,
) {
	*pm = PackageMap{
		ImportPath: pkg.PkgPath,
		Dir:        packageDir(workDir, pkg, active),
		IsMain:     pkg.Name == "main",
	}

	if cfg.Deps {
		for impPath := range pkg.Imports {
			if loadedPaths[impPath] || (modulePath != "" && strings.HasPrefix(impPath, modulePath+"/")) {
				pm.InternalDeps = append(pm.InternalDeps, impPath)
			}
		}
		slices.Sort(pm.InternalDeps)
	}

	methodsByType := make(map[string][]string)
	for _, file := range active {
		rel := relFile(workDir, pkg, file.Pos())
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				pos := pkg.Fset.Position(d.Pos())
				if d.Recv != nil {
					recvName := receiverTypeName(d.Recv)
					if recvName != "" && (cfg.Unexported || d.Name.IsExported()) {
						methodsByType[recvName] = append(methodsByType[recvName], formatFuncSignature(pkg, d))
					}
					continue
				}
				if cfg.Entrypoints && (d.Name.Name == "main" || d.Name.Name == "init") {
					pm.Entrypoints = append(pm.Entrypoints, Entrypoint{
						Kind: d.Name.Name,
						Name: d.Name.Name,
						File: rel,
						Line: pos.Line,
					})
				}
				if cfg.Unexported || d.Name.IsExported() || (pm.IsMain && d.Name.Name == "main") {
					pm.Funcs = append(pm.Funcs, FuncInfo{
						Signature: formatFuncSignature(pkg, d),
						File:      rel,
						Line:      pos.Line,
					})
				}
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if !cfg.Unexported && !ts.Name.IsExported() {
						continue
					}
					pos := pkg.Fset.Position(ts.Pos())
					switch tExpr := ts.Type.(type) {
					case *ast.InterfaceType:
						pm.Interfaces = append(pm.Interfaces, extractInterface(pkg, ts, rel, pos.Line, cfg))
					case *ast.StructType:
						var si StructInfo
						extractStruct(pkg, ts, tExpr, rel, pos.Line, allIfaces, cfg, &si)
						pm.Structs = append(pm.Structs, si)
					}
				}
			}
		}
	}

	for i := range pm.Structs {
		m := methodsByType[pm.Structs[i].Name]
		slices.Sort(m)
		if cfg.MaxMethods > 0 && len(m) > cfg.MaxMethods {
			m = m[:cfg.MaxMethods]
		}
		pm.Structs[i].Methods = m
	}

	slices.SortFunc(pm.Entrypoints, func(a, b Entrypoint) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Name, b.Name))
	})
	slices.SortFunc(pm.Interfaces, func(a, b InterfaceInfo) int {
		return cmp.Compare(a.Name, b.Name)
	})
	slices.SortFunc(pm.Structs, func(a, b StructInfo) int {
		return cmp.Compare(a.Name, b.Name)
	})
	slices.SortFunc(pm.Funcs, func(a, b FuncInfo) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Signature, b.Signature))
	})
}

func extractInterface(pkg *packages.Package, ts *ast.TypeSpec, file string, line int, cfg *Config) InterfaceInfo {
	info := InterfaceInfo{
		Name: ts.Name.Name,
		File: file,
		Line: line,
	}
	if pkg.TypesInfo == nil {
		return info
	}
	if obj := pkg.TypesInfo.Defs[ts.Name]; obj != nil {
		if iface, ok := obj.Type().Underlying().(*types.Interface); ok {
			for m := range iface.ExplicitMethods() {
				info.Methods = append(info.Methods, m.Name()+shortTypeString(m.Type())[len("func"):])
			}
		}
	}
	slices.Sort(info.Methods)
	if cfg.MaxMethods > 0 && len(info.Methods) > cfg.MaxMethods {
		info.Methods = info.Methods[:cfg.MaxMethods]
	}
	return info
}

func extractStruct(
	pkg *packages.Package,
	ts *ast.TypeSpec,
	st *ast.StructType,
	file string,
	line int,
	allIfaces []namedInterface,
	cfg *Config,
	info *StructInfo,
) {
	*info = StructInfo{
		Name: ts.Name.Name,
		File: file,
		Line: line,
	}

	var allFields []string
	if st.Fields != nil {
		for _, field := range st.Fields.List {
			typeStr := exprTypeString(pkg, field.Type)
			if len(field.Names) == 0 {
				if cfg.Unexported || ast.IsExported(baseTypeName(field.Type)) {
					allFields = append(allFields, typeStr)
				}
				continue
			}
			for _, ident := range field.Names {
				if !cfg.Unexported && !ident.IsExported() {
					continue
				}
				allFields = append(allFields, ident.Name+" "+typeStr)
			}
		}
	}

	if cfg.MaxFields > 0 && len(allFields) > cfg.MaxFields {
		info.Fields = allFields[:cfg.MaxFields]
		info.OmittedFields = len(allFields) - cfg.MaxFields
	} else {
		info.Fields = allFields
	}

	if pkg.TypesInfo != nil {
		if obj := pkg.TypesInfo.Defs[ts.Name]; obj != nil {
			if named, ok := obj.Type().(*types.Named); ok && named.TypeParams().Len() == 0 {
				ptr := types.NewPointer(named)
				for _, cand := range allIfaces {
					if types.Implements(named, cand.iface) || types.Implements(ptr, cand.iface) {
						info.Implements = append(info.Implements, cand.label)
					}
				}
				slices.Sort(info.Implements)
			}
		}
	}
}

func formatFuncSignature(pkg *packages.Package, fn *ast.FuncDecl) string {
	if pkg.TypesInfo != nil {
		if obj := pkg.TypesInfo.Defs[fn.Name]; obj != nil {
			if sig, ok := obj.Type().(*types.Signature); ok {
				raw := shortTypeString(sig)
				return "func " + fn.Name.Name + strings.TrimPrefix(raw, "func")
			}
		}
	}
	return "func " + fn.Name.Name + "()"
}

func exprTypeString(pkg *packages.Package, expr ast.Expr) string {
	if pkg.TypesInfo != nil {
		if tv, ok := pkg.TypesInfo.Types[expr]; ok && tv.Type != nil {
			return shortTypeString(tv.Type)
		}
	}
	return baseTypeName(expr)
}

func shortTypeString(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string {
		if p == nil {
			return ""
		}
		return p.Name()
	})
}

func receiverTypeName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}
	return baseTypeName(recv.List[0].Type)
}

func baseTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return baseTypeName(e.X)
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.IndexExpr:
		return baseTypeName(e.X)
	case *ast.IndexListExpr:
		return baseTypeName(e.X)
	default:
		return ""
	}
}

func packageDir(workDir string, pkg *packages.Package, active []*ast.File) string {
	if len(active) > 0 {
		pos := pkg.Fset.Position(active[0].Pos())
		if pos.IsValid() {
			relDir := reporter.RelativePath(workDir, filepath.Dir(pos.Filename))
			if relDir == "." {
				return "./"
			}
			return relDir
		}
	}
	return pkg.PkgPath
}

func relFile(workDir string, pkg *packages.Package, pos token.Pos) string {
	p := pkg.Fset.Position(pos)
	if !p.IsValid() {
		return ""
	}
	return reporter.RelativePath(workDir, p.Filename)
}
