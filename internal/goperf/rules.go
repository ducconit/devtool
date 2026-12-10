package goperf

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"runtime"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/ducconit/devtool/internal/diagnostic"
)

func packageTypeSizes(pkg *packages.Package) types.Sizes {
	if pkg != nil && pkg.TypesSizes != nil {
		return pkg.TypesSizes
	}
	if s := types.SizesFor("gc", runtime.GOARCH); s != nil {
		return s
	}
	return types.SizesFor("gc", "amd64")
}

func isStructType(t types.Type) (*types.Struct, bool) {
	if t == nil {
		return nil, false
	}
	t = types.Unalias(t)
	st, ok := t.Underlying().(*types.Struct)
	return st, ok
}

func hasTypeParam(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if seen[t] {
		return false
	}
	seen[t] = true

	switch u := t.(type) {
	case *types.TypeParam:
		return true
	case *types.Pointer:
		return hasTypeParam(u.Elem(), seen)
	case *types.Slice:
		return hasTypeParam(u.Elem(), seen)
	case *types.Array:
		return hasTypeParam(u.Elem(), seen)
	case *types.Chan:
		return hasTypeParam(u.Elem(), seen)
	case *types.Map:
		return hasTypeParam(u.Key(), seen) || hasTypeParam(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if hasTypeParam(field.Type(), seen) {
				return true
			}
		}
	case *types.Named:
		for targ := range u.TypeArgs().Types() {
			if hasTypeParam(targ, seen) {
				return true
			}
		}
		return hasTypeParam(u.Underlying(), seen)
	}
	return false
}

func safeSizeof(sizes types.Sizes, t types.Type) (int64, bool) {
	if sizes == nil || t == nil {
		return 0, false
	}
	if hasTypeParam(t, make(map[types.Type]bool)) {
		return 0, false
	}
	return sizes.Sizeof(t), true
}

func safeAlignof(sizes types.Sizes, t types.Type) (int64, bool) {
	if sizes == nil || t == nil {
		return 0, false
	}
	if hasTypeParam(t, make(map[types.Type]bool)) {
		return 0, false
	}
	return sizes.Alignof(t), true
}

func containsSyncLocker(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if seen[t] {
		return false
	}
	seen[t] = true

	if named, ok := t.(*types.Named); ok {
		obj := named.Obj()
		if obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == "sync" {
			switch obj.Name() {
			case "Mutex", "RWMutex", "WaitGroup", "Once":
				return true
			}
		}
	}

	switch u := t.Underlying().(type) {
	case *types.Struct:
		for field := range u.Fields() {
			if containsSyncLocker(field.Type(), seen) {
				return true
			}
		}
	case *types.Array:
		return containsSyncLocker(u.Elem(), seen)
	}
	return false
}

func typeDisplayName(t types.Type) string {
	if named, ok := t.(*types.Named); ok && named.Obj() != nil {
		return named.Obj().Name()
	}
	return t.String()
}

func checkFieldList(
	pkg *packages.Package,
	sizes types.Sizes,
	cfg *Config,
	fl *ast.FieldList,
	kind string,
	checkLarge bool,
	add func(rule string, sev diagnostic.Severity, pos token.Pos, msg, suggestion string),
) {
	if fl == nil || pkg.TypesInfo == nil {
		return
	}
	for _, field := range fl.List {
		t := pkg.TypesInfo.TypeOf(field.Type)
		if t == nil {
			continue
		}
		if containsSyncLocker(t, make(map[types.Type]bool)) {
			add(
				RuleSyncCopy,
				diagnostic.SeverityWarn,
				field.Type.Pos(),
				fmt.Sprintf("%s of type %s copies a sync primitive by value", kind, typeDisplayName(t)),
				fmt.Sprintf("Use *%s instead of %s to avoid copying sync state", typeDisplayName(t), typeDisplayName(t)),
			)
		}
		if checkLarge {
			if _, ok := isStructType(t); ok {
				if size, ok := safeSizeof(sizes, t); ok && size > cfg.MaxStructBytes {
					name := typeDisplayName(t)
					add(
						RuleLargeStructCopy,
						diagnostic.SeverityWarn,
						field.Type.Pos(),
						fmt.Sprintf("%s of struct %s (%d bytes) copies value > %d bytes", kind, name, size, cfg.MaxStructBytes),
						fmt.Sprintf("Use *%s to avoid copying %d bytes", name, size),
					)
				}
			}
		}
	}
}

func checkRangeValueCopy(
	pkg *packages.Package,
	sizes types.Sizes,
	cfg *Config,
	stmt *ast.RangeStmt,
	add func(rule string, sev diagnostic.Severity, pos token.Pos, msg, suggestion string),
) {
	if stmt.Value == nil || pkg.TypesInfo == nil {
		return
	}
	if ident, ok := stmt.Value.(*ast.Ident); ok && ident.Name == "_" {
		return
	}
	t := pkg.TypesInfo.TypeOf(stmt.Value)
	if t == nil {
		return
	}
	if containsSyncLocker(t, make(map[types.Type]bool)) {
		name := typeDisplayName(t)
		add(
			RuleSyncCopy,
			diagnostic.SeverityWarn,
			stmt.Value.Pos(),
			fmt.Sprintf("range value of type %s copies a sync primitive", name),
			"Iterate by index (for i := range items) or store pointers in the slice",
		)
	}
	if _, ok := isStructType(t); ok {
		if size, ok := safeSizeof(sizes, t); ok && size > cfg.MaxStructBytes {
			name := typeDisplayName(t)
			add(
				RuleLargeStructCopy,
				diagnostic.SeverityWarn,
				stmt.Value.Pos(),
				fmt.Sprintf("range copies struct %s (%d bytes) on each iteration", name, size),
				"Iterate by index (for i := range items) and read &items[i]",
			)
		}
	}
}

type receiverStats struct {
	hasValue bool
	hasPtr   bool
	pos      token.Pos
}

func checkMixedReceivers(
	pkg *packages.Package,
	files []*ast.File,
	add func(rule string, sev diagnostic.Severity, pos token.Pos, msg, suggestion string),
) {
	if pkg.TypesInfo == nil {
		return
	}
	stats := make(map[*types.Named]*receiverStats)
	typePositions := make(map[*types.Named]token.Pos)

	for _, file := range files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if obj := pkg.TypesInfo.Defs[ts.Name]; obj != nil {
						if named, ok := types.Unalias(obj.Type()).(*types.Named); ok {
							typePositions[named.Origin()] = ts.Name.Pos()
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil || len(d.Recv.List) == 0 {
					continue
				}
				recvType := pkg.TypesInfo.TypeOf(d.Recv.List[0].Type)
				if recvType == nil {
					continue
				}
				recvType = types.Unalias(recvType)
				isPtr := false
				if ptr, ok := recvType.(*types.Pointer); ok {
					isPtr = true
					recvType = types.Unalias(ptr.Elem())
				}
				named, ok := recvType.(*types.Named)
				if !ok {
					continue
				}
				origin := named.Origin()
				if _, isSt := isStructType(origin); !isSt {
					continue
				}
				st := stats[origin]
				if st == nil {
					st = &receiverStats{pos: d.Recv.List[0].Type.Pos()}
					stats[origin] = st
				}
				if isPtr {
					st.hasPtr = true
				} else {
					st.hasValue = true
				}
			}
		}
	}

	for named, st := range stats {
		if !st.hasValue || !st.hasPtr {
			continue
		}
		pos := st.pos
		if declPos, ok := typePositions[named]; ok {
			pos = declPos
		}
		name := named.Obj().Name()
		add(
			RuleMixedReceiver,
			diagnostic.SeverityWarn,
			pos,
			fmt.Sprintf("type %s mixes value and pointer receivers", name),
			fmt.Sprintf("Standardize all methods on %s to use either pointer (*%s) or value (%s) receivers", name, name, name),
		)
	}
}

func checkSlicePreallocInBlock(
	pkg *packages.Package,
	block *ast.BlockStmt,
	add func(rule string, sev diagnostic.Severity, pos token.Pos, msg, suggestion string),
) {
	if block == nil || pkg.TypesInfo == nil {
		return
	}
	unprealloc := make(map[*types.Var]token.Pos)

	for _, stmt := range block.List {
		switch s := stmt.(type) {
		case *ast.DeclStmt:
			gen, ok := s.Decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || len(vs.Values) > 0 {
					continue
				}
				for _, name := range vs.Names {
					if obj, ok := pkg.TypesInfo.Defs[name].(*types.Var); ok {
						if _, isSlice := obj.Type().Underlying().(*types.Slice); isSlice {
							unprealloc[obj] = name.Pos()
						}
					}
				}
			}
		case *ast.AssignStmt:
			if len(s.Lhs) != len(s.Rhs) {
				continue
			}
			for i, lhs := range s.Lhs {
				ident, ok := lhs.(*ast.Ident)
				if !ok {
					continue
				}
				obj := resolveVar(pkg.TypesInfo, ident)
				if obj == nil {
					continue
				}
				if isZeroCapMakeSlice(pkg.TypesInfo, s.Rhs[i]) {
					unprealloc[obj] = ident.Pos()
				} else {
					delete(unprealloc, obj)
				}
			}
		case *ast.RangeStmt:
			if len(unprealloc) > 0 && hasKnownRangeLen(pkg.TypesInfo, s.X) {
				checkLoopAppends(pkg.TypesInfo, s.Body, unprealloc, add)
			}
			checkSlicePreallocInBlock(pkg, s.Body, add)
		case *ast.ForStmt:
			if len(unprealloc) > 0 && hasKnownForLen(pkg.TypesInfo, s.Cond) {
				checkLoopAppends(pkg.TypesInfo, s.Body, unprealloc, add)
			}
			checkSlicePreallocInBlock(pkg, s.Body, add)
		case *ast.IfStmt:
			checkSlicePreallocInBlock(pkg, s.Body, add)
			if els, ok := s.Else.(*ast.BlockStmt); ok {
				checkSlicePreallocInBlock(pkg, els, add)
			}
		case *ast.BlockStmt:
			checkSlicePreallocInBlock(pkg, s, add)
		}
	}
}

func resolveVar(info *types.Info, ident *ast.Ident) *types.Var {
	if obj, ok := info.Defs[ident].(*types.Var); ok {
		return obj
	}
	if obj, ok := info.Uses[ident].(*types.Var); ok {
		return obj
	}
	return nil
}

func isZeroCapMakeSlice(info *types.Info, expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 2 {
		return false
	}
	funIdent, ok := call.Fun.(*ast.Ident)
	if !ok || funIdent.Name != "make" {
		return false
	}
	if _, isBuiltin := info.Uses[funIdent].(*types.Builtin); !isBuiltin {
		return false
	}
	t := info.TypeOf(call.Args[0])
	if t == nil {
		return false
	}
	if _, isSlice := t.Underlying().(*types.Slice); !isSlice {
		return false
	}
	tv, ok := info.Types[call.Args[1]]
	if !ok || tv.Value == nil {
		return false
	}
	v, exact := constant.Int64Val(tv.Value)
	return exact && v == 0
}

func hasKnownRangeLen(info *types.Info, expr ast.Expr) bool {
	t := info.TypeOf(expr)
	if t == nil {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Slice, *types.Array, *types.Map:
		return true
	default:
		return false
	}
}

func hasKnownForLen(info *types.Info, cond ast.Expr) bool {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if bin.Op != token.LSS && bin.Op != token.LEQ {
		return false
	}
	call, ok := bin.Y.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	ident, ok := call.Fun.(*ast.Ident)
	if !ok || ident.Name != "len" {
		return false
	}
	_, isBuiltin := info.Uses[ident].(*types.Builtin)
	return isBuiltin
}

func checkLoopAppends(
	info *types.Info,
	body *ast.BlockStmt,
	unprealloc map[*types.Var]token.Pos,
	add func(rule string, sev diagnostic.Severity, pos token.Pos, msg, suggestion string),
) {
	if body == nil {
		return
	}
	reported := make(map[*types.Var]bool)
	inspectWithoutClosures(body, func(n ast.Node) bool {
		if n != body {
			switch n.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				return false
			}
		}
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return true
		}
		lhsIdent, ok := assign.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		lhsVar := resolveVar(info, lhsIdent)
		if lhsVar == nil || reported[lhsVar] {
			return true
		}
		declPos, tracked := unprealloc[lhsVar]
		if !tracked {
			return true
		}
		if isAppendToVar(info, assign.Rhs[0], lhsVar) {
			reported[lhsVar] = true
			delete(unprealloc, lhsVar)
			add(
				RuleSlicePrealloc,
				diagnostic.SeverityWarn,
				declPos,
				fmt.Sprintf("slice %s appended inside loop without initial capacity", lhsVar.Name()),
				"Pre-allocate with make([]T, 0, len(...)) before the loop to avoid repeated reallocations",
			)
		}
		return true
	})
}

func isAppendToVar(info *types.Info, expr ast.Expr, target *types.Var) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) < 2 {
		return false
	}
	fnIdent, ok := call.Fun.(*ast.Ident)
	if !ok || fnIdent.Name != "append" {
		return false
	}
	if _, isBuiltin := info.Uses[fnIdent].(*types.Builtin); !isBuiltin {
		return false
	}
	arg0, ok := call.Args[0].(*ast.Ident)
	if !ok {
		return false
	}
	return resolveVar(info, arg0) == target
}

func checkLoopBodyRules(
	pkg *packages.Package,
	body *ast.BlockStmt,
	add func(rule string, sev diagnostic.Severity, pos token.Pos, msg, suggestion string),
) {
	if body == nil || pkg.TypesInfo == nil {
		return
	}
	inspectWithoutClosures(body, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.DeferStmt:
			add(
				RuleDeferInLoop,
				diagnostic.SeverityWarn,
				stmt.Defer,
				"defer inside loop delays cleanup until enclosing function returns",
				"Extract the loop body into a helper function so deferred cleanup runs per iteration",
			)
		case *ast.AssignStmt:
			if stmt.Tok != token.ADD_ASSIGN || len(stmt.Lhs) != 1 {
				return true
			}
			t := pkg.TypesInfo.TypeOf(stmt.Lhs[0])
			if t == nil {
				return true
			}
			if basic, ok := t.Underlying().(*types.Basic); ok && basic.Kind() == types.String {
				add(
					RuleStringConcatLoop,
					diagnostic.SeverityWarn,
					stmt.TokPos,
					"string += inside loop allocates a new string on each iteration",
					"Use strings.Builder (WriteString) instead of += inside loops",
				)
			}
		}
		return true
	})
}

// inspectWithoutClosures walks n without descending into nested FuncLit bodies.
func inspectWithoutClosures(n ast.Node, fn func(ast.Node) bool) {
	if n == nil {
		return
	}
	ast.Inspect(n, func(cur ast.Node) bool {
		if cur == nil {
			return false
		}
		if cur != n {
			if _, isLit := cur.(*ast.FuncLit); isLit {
				return false
			}
		}
		return fn(cur)
	})
}

type structFieldLayout struct {
	name    string
	size    int64
	align   int64
	origIdx int
}

func checkStructAlignment(
	pkg *packages.Package,
	sizes types.Sizes,
	cfg *Config,
	stNode *ast.StructType,
	add func(rule string, sev diagnostic.Severity, pos token.Pos, msg, suggestion string),
) {
	if pkg == nil || pkg.TypesInfo == nil || stNode == nil {
		return
	}
	minSavings := cfg.MinAlignSavings
	if minSavings <= 0 {
		minSavings = 8
	}

	t := pkg.TypesInfo.TypeOf(stNode)
	st, ok := isStructType(t)
	if !ok || st.NumFields() < 2 {
		return
	}

	curSize, ok := safeSizeof(sizes, st)
	if !ok || curSize <= 0 {
		return
	}

	fields := make([]structFieldLayout, 0, st.NumFields())
	var maxAlign int64 = 1
	var hasNonZero bool

	for i := range st.NumFields() {
		f := st.Field(i)
		fSize, okS := safeSizeof(sizes, f.Type())
		fAlign, okA := safeAlignof(sizes, f.Type())
		if !okS || !okA {
			return
		}
		if fAlign > maxAlign {
			maxAlign = fAlign
		}
		if fSize > 0 {
			hasNonZero = true
		}
		name := f.Name()
		if f.Embedded() {
			name = types.TypeString(f.Type(), func(p *types.Package) string {
				if p == nil {
					return ""
				}
				return p.Name()
			})
		}
		fields = append(fields, structFieldLayout{
			name:    name,
			size:    fSize,
			align:   fAlign,
			origIdx: i,
		})
	}

	if !hasNonZero {
		return
	}

	// Place zero-sized fields first so they never force trailing padding,
	// then sort non-zero fields by descending alignment and size.
	slices.SortStableFunc(fields, func(a, b structFieldLayout) int {
		aZero := a.size == 0
		bZero := b.size == 0
		if aZero != bZero {
			if aZero {
				return -1
			}
			return 1
		}
		if a.align != b.align {
			if a.align > b.align {
				return -1
			}
			return 1
		}
		if a.size != b.size {
			if a.size > b.size {
				return -1
			}
			return 1
		}
		if a.origIdx < b.origIdx {
			return -1
		}
		if a.origIdx > b.origIdx {
			return 1
		}
		return 0
	})

	var offset int64
	order := make([]string, 0, len(fields))
	for _, f := range fields {
		order = append(order, f.name)
		if f.size == 0 {
			continue
		}
		offset = alignUp(offset, f.align) + f.size
	}
	optSize := alignUp(offset, maxAlign)
	savings := curSize - optSize
	if savings < minSavings {
		return
	}

	add(
		RuleStructAlignment,
		diagnostic.SeverityInfo,
		stNode.Struct,
		fmt.Sprintf("struct uses %d bytes; reordering fields saves %d bytes (%d bytes optimal)", curSize, savings, optSize),
		fmt.Sprintf("Reorder struct fields by alignment: %s", strings.Join(order, ", ")),
	)
}

func alignUp(v, align int64) int64 {
	if align <= 1 {
		return v
	}
	rem := v % align
	if rem == 0 {
		return v
	}
	return v + (align - rem)
}
