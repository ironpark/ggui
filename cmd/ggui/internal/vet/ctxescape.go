package vet

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strconv"
)

// fileImports tracks exact relevant import aliases and package identity for a
// single Go source file. It matches exact github.com/ironpark/ggui/... module
// paths instead of fragile import-path suffixes.
type fileImports struct {
	pkgName string
	pkgPath string

	inGGUI     bool
	inWidget   bool
	inUI       bool
	inTheme    bool
	inI18n     bool
	inLayout   bool
	inReactive bool

	gguiAliases     map[string]bool
	gguiDotImport   bool
	i18nAliases     map[string]bool
	i18nDotImport   bool
	widgetAliases   map[string]bool
	widgetDotImport bool
	uiAliases       map[string]bool
	uiDotImport     bool
	themeAliases    map[string]bool
	themeDotImport  bool
	layoutAliases   map[string]bool
	layoutDotImport bool
	reactiveAliases map[string]bool
	fmtAliases      map[string]bool
	timeAliases     map[string]bool
	contextAliases  map[string]bool
	runtimeAliases  map[string]bool
	importPaths     map[string]string
}

func parseFileImports(file *ast.File, pkgPath string) fileImports {
	pkgName := ""
	if file != nil && file.Name != nil {
		pkgName = file.Name.Name
	}
	fi := fileImports{
		pkgName:         pkgName,
		pkgPath:         pkgPath,
		gguiAliases:     make(map[string]bool),
		i18nAliases:     make(map[string]bool),
		widgetAliases:   make(map[string]bool),
		uiAliases:       make(map[string]bool),
		themeAliases:    make(map[string]bool),
		layoutAliases:   make(map[string]bool),
		reactiveAliases: make(map[string]bool),
		fmtAliases:      make(map[string]bool),
		timeAliases:     make(map[string]bool),
		contextAliases:  make(map[string]bool),
		runtimeAliases:  make(map[string]bool),
		importPaths:     make(map[string]string),
	}

	if pkgPath != "" {
		fi.inGGUI = pkgPath == pkgPathGGUI
		fi.inWidget = pkgPath == pkgPathWidget
		fi.inUI = pkgPath == pkgPathUI
		fi.inTheme = pkgPath == pkgPathTheme
		fi.inI18n = pkgPath == pkgPathI18n
		fi.inLayout = pkgPath == pkgPathLayout
		fi.inReactive = pkgPath == pkgPathReactive
	} else {
		// Fallback for synthetic single-file analysis outside any go.mod.
		fi.inGGUI = pkgName == "ggui"
		fi.inWidget = pkgName == "widget"
		fi.inUI = pkgName == "ui"
		fi.inTheme = pkgName == "theme"
		fi.inI18n = pkgName == "i18n"
		fi.inLayout = pkgName == "layout"
		fi.inReactive = pkgName == "reactive"
	}

	if file == nil {
		return fi
	}

	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		var alias string
		if imp.Name != nil {
			alias = imp.Name.Name
		} else {
			alias = path.Base(importPath)
		}
		if alias == "_" {
			continue
		}
		if alias != "." {
			fi.importPaths[alias] = importPath
		}

		switch importPath {
		case pkgPathGGUI:
			if alias == "." {
				fi.gguiDotImport = true
			} else {
				fi.gguiAliases[alias] = true
			}
		case pkgPathI18n:
			if alias == "." {
				fi.i18nDotImport = true
			} else {
				fi.i18nAliases[alias] = true
			}
		case pkgPathWidget:
			if alias == "." {
				fi.widgetDotImport = true
			} else {
				fi.widgetAliases[alias] = true
			}
		case pkgPathUI:
			if alias == "." {
				fi.uiDotImport = true
			} else {
				fi.uiAliases[alias] = true
			}
		case pkgPathTheme:
			if alias == "." {
				fi.themeDotImport = true
			} else {
				fi.themeAliases[alias] = true
			}
		case pkgPathLayout:
			if alias == "." {
				fi.layoutDotImport = true
			} else {
				fi.layoutAliases[alias] = true
			}
		case pkgPathReactive:
			if alias != "." {
				fi.reactiveAliases[alias] = true
			}
		case "fmt":
			if alias != "." {
				fi.fmtAliases[alias] = true
			}
		case "time":
			if alias != "." {
				fi.timeAliases[alias] = true
			}
		case "context":
			if alias != "." {
				fi.contextAliases[alias] = true
			}
		case "runtime":
			if alias != "." {
				fi.runtimeAliases[alias] = true
			}
		}
	}
	return fi
}

// matchCapabilityTypesType reports whether t is one of the allowed ggui
// capability types (with optional pointer indirection), returning its name.
func matchCapabilityTypesType(t types.Type, allowed map[string]bool) string {
	pkgPath, name, _, _, ok := namedTypeInfo(t)
	if !ok {
		return ""
	}
	if pkgPath == pkgPathGGUI && allowed[name] {
		return name
	}
	return ""
}

// matchCapabilityType reports whether expr names one of the given ggui
// capability types (with optional pointer indirection), returning the base
// capability name (e.g. "UI", "Build", "Read", "Layout", "Paint", "Mount", "Port").
func (fi fileImports) matchCapabilityType(expr ast.Expr, allowed map[string]bool) string {
	if expr == nil {
		return ""
	}
	expr = unwrapParens(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = unwrapParens(star.X)
	}
	switch t := expr.(type) {
	case *ast.Ident:
		if (fi.inGGUI || fi.gguiDotImport) && allowed[t.Name] {
			return t.Name
		}
	case *ast.SelectorExpr:
		if pkg, ok := unwrapParens(t.X).(*ast.Ident); ok && fi.gguiAliases[pkg.Name] && allowed[t.Sel.Name] {
			return t.Sel.Name
		}
	}
	return ""
}

func unwrapParens(expr ast.Expr) ast.Expr {
	for {
		p, ok := expr.(*ast.ParenExpr)
		if !ok {
			return expr
		}
		expr = p.X
	}
}

var ctxEscapeCaps = map[string]bool{
	"Build":  true,
	"Read":   true,
	"UI":     true,
	"Layout": true,
	"Paint":  true,
	"Mount":  true,
}

type capVar struct {
	name          string
	capType       string    // non-empty if this variable directly holds a capability token
	capturedCaps  []*capVar // non-empty if this variable holds a closure capturing outer capabilities
	fnDepth       int       // 0 for package scope, >=1 for function/closure depth
	isReturnParam bool
}

type goCaptureCtx struct {
	outerMaxFnDepth int
	reported        map[*capVar]bool
}

type ctxEscapeWalker struct {
	fc           *fileContext
	fset         *token.FileSet
	info         *types.Info
	imports      fileImports
	diags        *[]diagnostic
	scopes       []map[string]*capVar
	fnDepth      int
	fnReturnCaps []bool
	goStack      []*goCaptureCtx
}

// checkCtxEscape flags turn-bound ggui capability tokens (Build, Read, UI,
// Layout, Paint, Mount) that escape their synchronous turn via goroutines,
// escaping closures (async sinks, returns, fields/vars/slices/maps/channels),
// field/outer variable/map/slice assignments, append, channels, returns, or
// composite literals.
func checkCtxEscape(fc *fileContext, diags *[]diagnostic) {
	w := &ctxEscapeWalker{
		fc:      fc,
		fset:    fc.fset,
		info:    fc.info,
		imports: fc.imports,
		diags:   diags,
	}
	// Root package scope (fnDepth == 0).
	w.pushScope()
	for _, decl := range fc.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			capType := w.typeExprCap(vs.Type)
			for _, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				ct := capType
				if ct == "" {
					ct = w.identDefCap(name)
				}
				w.define(name.Name, ct, nil, false)
			}
		}
	}

	for _, decl := range fc.file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body == nil {
				continue
			}
			w.walkFunc(d.Recv, d.Type, d.Body)
		case *ast.GenDecl:
			if d.Tok != token.VAR {
				continue
			}
			for _, spec := range d.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, val := range vs.Values {
					w.walkExpr(val)
				}
			}
		}
	}
	w.popScope()
}

func (w *ctxEscapeWalker) typeExprCap(expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	if w.info != nil {
		if tv, ok := w.info.Types[expr]; ok && isValidType(tv.Type) {
			return matchCapabilityTypesType(tv.Type, ctxEscapeCaps)
		}
	}
	return w.imports.matchCapabilityType(expr, ctxEscapeCaps)
}

func (w *ctxEscapeWalker) identDefCap(id *ast.Ident) string {
	if w.info == nil || id == nil {
		return ""
	}
	if obj := w.info.Defs[id]; obj != nil && isValidType(obj.Type()) {
		return matchCapabilityTypesType(obj.Type(), ctxEscapeCaps)
	}
	return ""
}

func (w *ctxEscapeWalker) pushScope() {
	w.scopes = append(w.scopes, make(map[string]*capVar))
}

func (w *ctxEscapeWalker) popScope() {
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *ctxEscapeWalker) define(name, capType string, captured []*capVar, isReturn bool) *capVar {
	if name == "" || name == "_" {
		return nil
	}
	v := &capVar{
		name:          name,
		capType:       capType,
		capturedCaps:  captured,
		fnDepth:       w.fnDepth,
		isReturnParam: isReturn,
	}
	w.scopes[len(w.scopes)-1][name] = v
	return v
}

func (w *ctxEscapeWalker) lookup(name string) *capVar {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if v, ok := w.scopes[i][name]; ok {
			return v
		}
	}
	return nil
}

func (w *ctxEscapeWalker) report(pos token.Pos, msg string) {
	*w.diags = append(*w.diags, diagnostic{
		pos:   w.fset.Position(pos),
		check: "ctxescape",
		msg:   msg,
	})
}

func (w *ctxEscapeWalker) walkFunc(recv *ast.FieldList, ft *ast.FuncType, body *ast.BlockStmt) {
	w.fnDepth++
	w.pushScope()
	hasReturnCap := false

	bindFields := func(fl *ast.FieldList, isReturn bool) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			capType := w.typeExprCap(field.Type)
			for _, name := range field.Names {
				if name.Name == "_" {
					continue
				}
				ct := capType
				if ct == "" {
					ct = w.identDefCap(name)
				}
				w.define(name.Name, ct, nil, isReturn)
				if isReturn && ct != "" {
					hasReturnCap = true
				}
			}
		}
	}

	bindFields(recv, false)
	if ft != nil {
		bindFields(ft.Params, false)
		bindFields(ft.Results, true)
	}
	w.fnReturnCaps = append(w.fnReturnCaps, hasReturnCap)

	for _, stmt := range body.List {
		w.walkStmt(stmt)
	}

	w.fnReturnCaps = w.fnReturnCaps[:len(w.fnReturnCaps)-1]
	w.popScope()
	w.fnDepth--
}

// capExpr resolves expr to a capability variable if expr is directly a
// capability identifier (including parenthesized, &u, or any(u)).
func (w *ctxEscapeWalker) capExpr(expr ast.Expr) (*ast.Ident, *capVar) {
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.Ident:
		v := w.lookup(e.Name)
		if v != nil && v.capType != "" {
			return e, v
		}
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return w.capExpr(e.X)
		}
	case *ast.CallExpr:
		if id, ok := e.Fun.(*ast.Ident); ok && id.Name == "any" && len(e.Args) == 1 {
			return w.capExpr(e.Args[0])
		}
	}
	return nil, nil
}

// closureCapturedCaps returns the deduplicated list of outer capability
// variables captured by expr if expr is a FuncLit or a variable bound to a
// capturing closure (including parenthesized / any(...) expressions).
func (w *ctxEscapeWalker) closureCapturedCaps(expr ast.Expr) []*capVar {
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.FuncLit:
		return w.findFuncLitCaptures(e)
	case *ast.Ident:
		v := w.lookup(e.Name)
		if v != nil && len(v.capturedCaps) > 0 {
			return v.capturedCaps
		}
	case *ast.CallExpr:
		if id, ok := unwrapParens(e.Fun).(*ast.Ident); ok && id.Name == "any" && len(e.Args) == 1 {
			return w.closureCapturedCaps(e.Args[0])
		}
	}
	return nil
}

// reportEscapingClosure checks whether expr is a closure (literal or local
// closure variable) capturing any capability token, and reports diagnostics
// using sinkPhrase (e.g. "be returned from a function", "be passed to time.AfterFunc").
func (w *ctxEscapeWalker) reportEscapingClosure(expr ast.Expr, sinkPhrase string) {
	caps := w.closureCapturedCaps(expr)
	if len(caps) == 0 {
		return
	}
	pos := expr.Pos()
	for _, cv := range caps {
		w.report(pos, fmt.Sprintf("closure capturing capability %s (%s) must not %s", cv.name, cv.capType, sinkPhrase))
	}
}

// findFuncLitCaptures collects all outer capability variables (from the current
// walker scopes at depth <= w.fnDepth) referenced within fl.Body, respecting
// local variable and parameter shadowing inside fl.
func (w *ctxEscapeWalker) findFuncLitCaptures(fl *ast.FuncLit) []*capVar {
	if fl == nil || fl.Body == nil {
		return nil
	}
	var found []*capVar
	seen := make(map[*capVar]bool)
	addCap := func(cv *capVar) {
		if cv == nil || cv.capType == "" || cv.fnDepth > w.fnDepth || seen[cv] {
			return
		}
		seen[cv] = true
		found = append(found, cv)
	}

	var shadowed []map[string]bool
	pushShadow := func() { shadowed = append(shadowed, make(map[string]bool)) }
	popShadow := func() { shadowed = shadowed[:len(shadowed)-1] }
	markShadow := func(name string) {
		if name != "" && name != "_" {
			shadowed[len(shadowed)-1][name] = true
		}
	}
	isShadowed := func(name string) bool {
		for i := len(shadowed) - 1; i >= 0; i-- {
			if shadowed[i][name] {
				return true
			}
		}
		return false
	}

	var walkNode func(n ast.Node)
	walkNode = func(n ast.Node) {
		if n == nil {
			return
		}
		switch node := n.(type) {
		case *ast.Ident:
			if isShadowed(node.Name) {
				return
			}
			v := w.lookup(node.Name)
			if v == nil {
				return
			}
			if v.capType != "" {
				addCap(v)
			}
			for _, cc := range v.capturedCaps {
				addCap(cc)
			}
		case *ast.BlockStmt:
			pushShadow()
			for _, s := range node.List {
				walkNode(s)
			}
			popShadow()
		case *ast.FuncLit:
			pushShadow()
			if node.Type != nil {
				bindFieldShadows(node.Type.Params, markShadow)
				bindFieldShadows(node.Type.Results, markShadow)
			}
			if node.Body != nil {
				for _, s := range node.Body.List {
					walkNode(s)
				}
			}
			popShadow()
		case *ast.DeclStmt:
			gd, ok := node.Decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				return
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, val := range vs.Values {
					walkNode(val)
				}
				for _, name := range vs.Names {
					markShadow(name.Name)
				}
			}
		case *ast.AssignStmt:
			for _, rhs := range node.Rhs {
				walkNode(rhs)
			}
			if node.Tok == token.DEFINE {
				for _, lhs := range node.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						markShadow(id.Name)
					}
				}
			} else {
				for _, lhs := range node.Lhs {
					walkNode(lhs)
				}
			}
		case *ast.IfStmt:
			pushShadow()
			walkNode(node.Init)
			walkNode(node.Cond)
			walkNode(node.Body)
			walkNode(node.Else)
			popShadow()
		case *ast.ForStmt:
			pushShadow()
			walkNode(node.Init)
			walkNode(node.Cond)
			walkNode(node.Post)
			walkNode(node.Body)
			popShadow()
		case *ast.RangeStmt:
			pushShadow()
			walkNode(node.X)
			if node.Tok == token.DEFINE {
				if id, ok := node.Key.(*ast.Ident); ok {
					markShadow(id.Name)
				}
				if id, ok := node.Value.(*ast.Ident); ok {
					markShadow(id.Name)
				}
			} else {
				walkNode(node.Key)
				walkNode(node.Value)
			}
			walkNode(node.Body)
			popShadow()
		case *ast.SwitchStmt:
			pushShadow()
			walkNode(node.Init)
			walkNode(node.Tag)
			if node.Body != nil {
				for _, cl := range node.Body.List {
					cc, ok := cl.(*ast.CaseClause)
					if !ok {
						continue
					}
					for _, e := range cc.List {
						walkNode(e)
					}
					pushShadow()
					for _, s := range cc.Body {
						walkNode(s)
					}
					popShadow()
				}
			}
			popShadow()
		case *ast.TypeSwitchStmt:
			pushShadow()
			walkNode(node.Init)
			switch a := node.Assign.(type) {
			case *ast.AssignStmt:
				for _, rhs := range a.Rhs {
					walkNode(rhs)
				}
				for _, lhs := range a.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						markShadow(id.Name)
					}
				}
			case *ast.ExprStmt:
				walkNode(a.X)
			}
			if node.Body != nil {
				for _, cl := range node.Body.List {
					cc, ok := cl.(*ast.CaseClause)
					if !ok {
						continue
					}
					pushShadow()
					for _, s := range cc.Body {
						walkNode(s)
					}
					popShadow()
				}
			}
			popShadow()
		case *ast.SelectStmt:
			if node.Body != nil {
				for _, cl := range node.Body.List {
					cc, ok := cl.(*ast.CommClause)
					if !ok {
						continue
					}
					pushShadow()
					walkNode(cc.Comm)
					for _, s := range cc.Body {
						walkNode(s)
					}
					popShadow()
				}
			}
		case *ast.SelectorExpr:
			walkNode(node.X)
		case *ast.CompositeLit:
			isKeyExpr := false
			if node.Type != nil {
				switch unwrapParens(node.Type).(type) {
				case *ast.MapType, *ast.ArrayType:
					isKeyExpr = true
				}
			}
			for _, elt := range node.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					if isKeyExpr {
						walkNode(kv.Key)
					}
					walkNode(kv.Value)
				} else {
					walkNode(elt)
				}
			}
		case *ast.CallExpr:
			if id, ok := unwrapParens(node.Fun).(*ast.Ident); ok && (id.Name == "make" || id.Name == "new") && len(node.Args) >= 1 {
				for _, arg := range node.Args[1:] {
					walkNode(arg)
				}
				return
			}
			walkNode(node.Fun)
			for _, arg := range node.Args {
				walkNode(arg)
			}
		case *ast.GoStmt:
			walkNode(node.Call)
		case *ast.DeferStmt:
			walkNode(node.Call)
		case *ast.SendStmt:
			walkNode(node.Chan)
			walkNode(node.Value)
		case *ast.ReturnStmt:
			for _, r := range node.Results {
				walkNode(r)
			}
		case *ast.ExprStmt:
			walkNode(node.X)
		case *ast.IncDecStmt:
			walkNode(node.X)
		case *ast.LabeledStmt:
			walkNode(node.Stmt)
		case *ast.ParenExpr:
			walkNode(node.X)
		case *ast.UnaryExpr:
			walkNode(node.X)
		case *ast.BinaryExpr:
			walkNode(node.X)
			walkNode(node.Y)
		case *ast.StarExpr:
			walkNode(node.X)
		case *ast.IndexExpr:
			walkNode(node.X)
			walkNode(node.Index)
		case *ast.IndexListExpr:
			walkNode(node.X)
			for _, idx := range node.Indices {
				walkNode(idx)
			}
		case *ast.SliceExpr:
			walkNode(node.X)
			walkNode(node.Low)
			walkNode(node.High)
			walkNode(node.Max)
		case *ast.TypeAssertExpr:
			walkNode(node.X)
		}
	}

	pushShadow()
	if fl.Type != nil {
		bindFieldShadows(fl.Type.Params, markShadow)
		bindFieldShadows(fl.Type.Results, markShadow)
	}
	for _, stmt := range fl.Body.List {
		walkNode(stmt)
	}
	popShadow()
	return found
}

func bindFieldShadows(fl *ast.FieldList, mark func(string)) {
	if fl == nil {
		return
	}
	for _, field := range fl.List {
		for _, name := range field.Names {
			mark(name.Name)
		}
	}
}

func (w *ctxEscapeWalker) walkStmt(stmt ast.Stmt) {
	if stmt == nil {
		return
	}
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		w.pushScope()
		for _, inner := range s.List {
			w.walkStmt(inner)
		}
		w.popScope()

	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			return
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, val := range vs.Values {
				w.walkExpr(val)
			}
			explicitCap := w.typeExprCap(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				capType := explicitCap
				if capType == "" {
					capType = w.identDefCap(name)
				}
				var captured []*capVar
				if i < len(vs.Values) {
					if capType == "" {
						if _, cv := w.capExpr(vs.Values[i]); cv != nil {
							capType = cv.capType
						} else if lit, ok := unwrapParens(vs.Values[i]).(*ast.CompositeLit); ok {
							capType = w.typeExprCap(lit.Type)
						}
					}
					if capType == "" {
						captured = w.closureCapturedCaps(vs.Values[i])
					}
				}
				w.define(name.Name, capType, captured, false)
			}
		}

	case *ast.AssignStmt:
		w.walkAssign(s)

	case *ast.GoStmt:
		w.walkGoStmt(s)

	case *ast.DeferStmt:
		if s.Call != nil {
			w.walkExpr(s.Call)
		}

	case *ast.SendStmt:
		if id, cv := w.capExpr(s.Value); cv != nil {
			w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be sent on a channel", id.Name, cv.capType))
		} else {
			w.reportEscapingClosure(s.Value, "be sent on a channel")
		}
		w.walkExpr(s.Chan)
		w.walkExpr(s.Value)

	case *ast.ReturnStmt:
		if len(s.Results) == 0 {
			if len(w.fnReturnCaps) > 0 && w.fnReturnCaps[len(w.fnReturnCaps)-1] {
				w.report(s.Pos(), "capability must not be returned from a function")
			}
			return
		}
		for _, res := range s.Results {
			if id, cv := w.capExpr(res); cv != nil {
				w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be returned from a function", id.Name, cv.capType))
			} else {
				w.reportEscapingClosure(res, "be returned from a function")
			}
			w.walkExpr(res)
		}

	case *ast.ExprStmt:
		w.walkExpr(s.X)

	case *ast.IncDecStmt:
		w.walkExpr(s.X)

	case *ast.IfStmt:
		w.pushScope()
		w.walkStmt(s.Init)
		w.walkExpr(s.Cond)
		w.walkStmt(s.Body)
		w.walkStmt(s.Else)
		w.popScope()

	case *ast.ForStmt:
		w.pushScope()
		w.walkStmt(s.Init)
		w.walkExpr(s.Cond)
		w.walkStmt(s.Post)
		w.walkStmt(s.Body)
		w.popScope()

	case *ast.RangeStmt:
		w.pushScope()
		w.walkExpr(s.X)
		if s.Tok == token.DEFINE {
			if id, ok := s.Key.(*ast.Ident); ok {
				w.define(id.Name, "", nil, false)
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				w.define(id.Name, "", nil, false)
			}
		} else {
			w.walkExpr(s.Key)
			w.walkExpr(s.Value)
		}
		w.walkStmt(s.Body)
		w.popScope()

	case *ast.SwitchStmt:
		w.pushScope()
		w.walkStmt(s.Init)
		w.walkExpr(s.Tag)
		if s.Body != nil {
			for _, clause := range s.Body.List {
				cc, ok := clause.(*ast.CaseClause)
				if !ok {
					continue
				}
				for _, expr := range cc.List {
					w.walkExpr(expr)
				}
				w.pushScope()
				for _, inner := range cc.Body {
					w.walkStmt(inner)
				}
				w.popScope()
			}
		}
		w.popScope()

	case *ast.TypeSwitchStmt:
		w.pushScope()
		w.walkStmt(s.Init)
		switch a := s.Assign.(type) {
		case *ast.AssignStmt:
			for _, rhs := range a.Rhs {
				w.walkExpr(rhs)
			}
			for _, lhs := range a.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					w.define(id.Name, "", nil, false)
				}
			}
		case *ast.ExprStmt:
			w.walkExpr(a.X)
		}
		if s.Body != nil {
			for _, clause := range s.Body.List {
				cc, ok := clause.(*ast.CaseClause)
				if !ok {
					continue
				}
				w.pushScope()
				for _, inner := range cc.Body {
					w.walkStmt(inner)
				}
				w.popScope()
			}
		}
		w.popScope()

	case *ast.SelectStmt:
		if s.Body != nil {
			for _, clause := range s.Body.List {
				cc, ok := clause.(*ast.CommClause)
				if !ok {
					continue
				}
				w.pushScope()
				w.walkStmt(cc.Comm)
				for _, inner := range cc.Body {
					w.walkStmt(inner)
				}
				w.popScope()
			}
		}

	case *ast.LabeledStmt:
		w.walkStmt(s.Stmt)
	}
}

func (w *ctxEscapeWalker) walkAssign(s *ast.AssignStmt) {
	// Walk RHS expressions first (in Go, RHS is evaluated in the scope before
	// any newly defined LHS names take effect).
	for _, rhs := range s.Rhs {
		w.walkExpr(rhs)
	}

	if s.Tok == token.DEFINE {
		for i, lhs := range s.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok || id.Name == "_" {
				continue
			}
			capType := w.identDefCap(id)
			var captured []*capVar
			if len(s.Lhs) == len(s.Rhs) {
				if capType == "" {
					if _, cv := w.capExpr(s.Rhs[i]); cv != nil {
						capType = cv.capType
					} else if lit, ok := unwrapParens(s.Rhs[i]).(*ast.CompositeLit); ok {
						capType = w.typeExprCap(lit.Type)
					}
				}
				if capType == "" {
					captured = w.closureCapturedCaps(s.Rhs[i])
				}
			}
			w.define(id.Name, capType, captured, false)
		}
		return
	}

	// Regular assignment (`=`, etc.): check whether any RHS capability or
	// capturing closure escapes into a field, index, pointer dereference, or
	// outer/package variable.
	for i, lhs := range s.Lhs {
		target := unwrapParens(lhs)
		if len(s.Lhs) == len(s.Rhs) {
			if id, cv := w.capExpr(s.Rhs[i]); cv != nil {
				switch t := target.(type) {
				case *ast.SelectorExpr:
					w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be assigned to struct field %s", id.Name, cv.capType, t.Sel.Name))
				case *ast.IndexExpr:
					w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be assigned to map or slice element", id.Name, cv.capType))
				case *ast.StarExpr:
					w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be assigned through pointer", id.Name, cv.capType))
				case *ast.Ident:
					if t.Name != "_" {
						dst := w.lookup(t.Name)
						if dst == nil || dst.fnDepth == 0 {
							w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be assigned to package/outer variable %s", id.Name, cv.capType, t.Name))
						} else if dst.fnDepth < cv.fnDepth {
							w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be assigned to outer variable %s", id.Name, cv.capType, t.Name))
						} else {
							dst.capType = cv.capType
						}
					}
				}
			} else if caps := w.closureCapturedCaps(s.Rhs[i]); len(caps) > 0 {
				switch t := target.(type) {
				case *ast.SelectorExpr:
					w.reportEscapingClosure(s.Rhs[i], fmt.Sprintf("be assigned to struct field %s", t.Sel.Name))
				case *ast.IndexExpr:
					w.reportEscapingClosure(s.Rhs[i], "be assigned to map or slice element")
				case *ast.StarExpr:
					w.reportEscapingClosure(s.Rhs[i], "be assigned through pointer")
				case *ast.Ident:
					if t.Name != "_" {
						dst := w.lookup(t.Name)
						if dst == nil || dst.fnDepth == 0 {
							w.reportEscapingClosure(s.Rhs[i], fmt.Sprintf("be assigned to package/outer variable %s", t.Name))
						} else {
							var escaped bool
							for _, cv := range caps {
								if dst.fnDepth < cv.fnDepth {
									escaped = true
									w.report(s.Rhs[i].Pos(), fmt.Sprintf("closure capturing capability %s (%s) must not be assigned to outer variable %s", cv.name, cv.capType, t.Name))
								}
							}
							if !escaped {
								dst.capturedCaps = caps
							}
						}
					}
				}
			}
		}

		// Walk sub-expressions of LHS (e.g. map index expressions, receiver of
		// selector), skipping bare identifiers so LHS target names don't look
		// like goroutine captures.
		switch t := target.(type) {
		case *ast.SelectorExpr:
			w.walkExpr(t.X)
		case *ast.IndexExpr:
			w.walkExpr(t.X)
			w.walkExpr(t.Index)
		case *ast.StarExpr:
			w.walkExpr(t.X)
		}
	}
}

func (w *ctxEscapeWalker) walkGoStmt(s *ast.GoStmt) {
	if s.Call == nil {
		return
	}
	// Check arguments passed directly into `go fn(u)` or `go func(x UI){...}(u)`.
	for _, arg := range s.Call.Args {
		if id, cv := w.capExpr(arg); cv != nil {
			w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be passed to a goroutine", id.Name, cv.capType))
		} else {
			w.reportEscapingClosure(arg, "be passed to a goroutine")
		}
		w.walkExpr(arg)
	}

	if fl, ok := unwrapParens(s.Call.Fun).(*ast.FuncLit); ok && fl.Body != nil {
		ctx := &goCaptureCtx{
			outerMaxFnDepth: w.fnDepth,
			reported:        make(map[*capVar]bool),
		}
		w.goStack = append(w.goStack, ctx)
		w.walkFunc(nil, fl.Type, fl.Body)
		w.goStack = w.goStack[:len(w.goStack)-1]
		return
	}

	// Non-literal goroutine call, e.g. `go u.Set(s, 1)` or `go cb()` where cb captures u.
	if sel, ok := unwrapParens(s.Call.Fun).(*ast.SelectorExpr); ok {
		if id, cv := w.capExpr(sel.X); cv != nil {
			w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be used in a goroutine call", id.Name, cv.capType))
		}
	} else if id, cv := w.capExpr(s.Call.Fun); cv != nil {
		w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be used in a goroutine call", id.Name, cv.capType))
	} else {
		w.reportEscapingClosure(s.Call.Fun, "be run in a goroutine")
	}
	w.walkExpr(s.Call.Fun)
}

// asyncClosureSink checks if call is a known asynchronous/escaping sink that
// executes a callback argument after the current turn, returning the callback
// argument index and a human-readable sink description.
func (w *ctxEscapeWalker) asyncClosureSink(call *ast.CallExpr) (argIdx int, desc string, ok bool) {
	if call == nil || len(call.Args) == 0 {
		return 0, "", false
	}
	if pkgPath, fnName, _, resolved := resolveCallFunc(w.info, call); resolved {
		switch {
		case pkgPath == "time" && fnName == "AfterFunc" && len(call.Args) >= 2:
			return 1, "time.AfterFunc", true
		case pkgPath == "context" && fnName == "AfterFunc" && len(call.Args) >= 2:
			return 1, "context.AfterFunc", true
		case pkgPath == "runtime" && fnName == "SetFinalizer" && len(call.Args) >= 2:
			return 1, "runtime.SetFinalizer", true
		case pkgPath == "runtime" && fnName == "AddCleanup" && len(call.Args) >= 2:
			return 1, "runtime.AddCleanup", true
		}
		if isGGUIPostMethodCall(w.fc, call) && len(call.Args) >= 1 {
			return 0, "Post", true
		}
		return 0, "", false
	}

	// AST fallback when go/types did not resolve the callee.
	if sel, isSel := unwrapParens(call.Fun).(*ast.SelectorExpr); isSel {
		if pkg, isID := unwrapParens(sel.X).(*ast.Ident); isID {
			if w.imports.timeAliases[pkg.Name] && sel.Sel.Name == "AfterFunc" && len(call.Args) >= 2 {
				return 1, "time.AfterFunc", true
			}
			if w.imports.contextAliases[pkg.Name] && sel.Sel.Name == "AfterFunc" && len(call.Args) >= 2 {
				return 1, "context.AfterFunc", true
			}
			if w.imports.runtimeAliases[pkg.Name] && sel.Sel.Name == "SetFinalizer" && len(call.Args) >= 2 {
				return 1, "runtime.SetFinalizer", true
			}
			if w.imports.runtimeAliases[pkg.Name] && sel.Sel.Name == "AddCleanup" && len(call.Args) >= 2 {
				return 1, "runtime.AddCleanup", true
			}
		}
		if isGGUIPostMethodCall(w.fc, call) && len(call.Args) >= 1 {
			return 0, "Post", true
		}
	}
	return 0, "", false
}

func (w *ctxEscapeWalker) walkExpr(expr ast.Expr) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.Ident:
		if len(w.goStack) == 0 {
			return
		}
		v := w.lookup(e.Name)
		if v == nil {
			return
		}
		reportGoCap := func(cv *capVar) {
			if cv == nil || cv.capType == "" {
				return
			}
			for i := len(w.goStack) - 1; i >= 0; i-- {
				ctx := w.goStack[i]
				if cv.fnDepth <= ctx.outerMaxFnDepth {
					if !ctx.reported[cv] {
						ctx.reported[cv] = true
						w.report(e.Pos(), fmt.Sprintf("capability %s (%s) must not be captured by a goroutine", cv.name, cv.capType))
					}
					break
				}
			}
		}
		if v.capType != "" {
			reportGoCap(v)
		}
		for _, cc := range v.capturedCaps {
			reportGoCap(cc)
		}

	case *ast.ParenExpr:
		w.walkExpr(e.X)

	case *ast.UnaryExpr:
		w.walkExpr(e.X)

	case *ast.BinaryExpr:
		w.walkExpr(e.X)
		w.walkExpr(e.Y)

	case *ast.StarExpr:
		w.walkExpr(e.X)

	case *ast.SelectorExpr:
		// Only walk receiver X; Sel is a field/method name, not a local variable.
		w.walkExpr(e.X)

	case *ast.IndexExpr:
		w.walkExpr(e.X)
		w.walkExpr(e.Index)

	case *ast.IndexListExpr:
		w.walkExpr(e.X)
		for _, idx := range e.Indices {
			w.walkExpr(idx)
		}

	case *ast.SliceExpr:
		w.walkExpr(e.X)
		w.walkExpr(e.Low)
		w.walkExpr(e.High)
		w.walkExpr(e.Max)

	case *ast.TypeAssertExpr:
		w.walkExpr(e.X)

	case *ast.CallExpr:
		if id, ok := unwrapParens(e.Fun).(*ast.Ident); ok {
			if id.Name == "append" && len(e.Args) >= 2 {
				for _, arg := range e.Args[1:] {
					if cid, cv := w.capExpr(arg); cv != nil {
						w.report(cid.Pos(), fmt.Sprintf("capability %s (%s) must not be appended to a slice", cid.Name, cv.capType))
					} else {
						w.reportEscapingClosure(arg, "be appended to a slice")
					}
				}
			}
			// Skip type argument for make/new builtins.
			if (id.Name == "make" || id.Name == "new") && len(e.Args) >= 1 {
				for _, arg := range e.Args[1:] {
					w.walkExpr(arg)
				}
				return
			}
		}
		if argIdx, desc, isAsync := w.asyncClosureSink(e); isAsync && argIdx < len(e.Args) {
			w.reportEscapingClosure(e.Args[argIdx], "be passed to "+desc)
		}
		w.walkExpr(e.Fun)
		for _, arg := range e.Args {
			w.walkExpr(arg)
		}

	case *ast.CompositeLit:
		isKeyExpr := false
		if e.Type != nil {
			switch unwrapParens(e.Type).(type) {
			case *ast.MapType, *ast.ArrayType:
				isKeyExpr = true
			}
		}
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if isKeyExpr {
					if id, cv := w.capExpr(kv.Key); cv != nil {
						w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be stored in a composite literal", id.Name, cv.capType))
					} else {
						w.reportEscapingClosure(kv.Key, "be stored in a composite literal")
					}
					w.walkExpr(kv.Key)
				}
				if id, cv := w.capExpr(kv.Value); cv != nil {
					w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be stored in a composite literal", id.Name, cv.capType))
				} else {
					w.reportEscapingClosure(kv.Value, "be stored in a composite literal")
				}
				w.walkExpr(kv.Value)
			} else {
				if id, cv := w.capExpr(elt); cv != nil {
					w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be stored in a composite literal", id.Name, cv.capType))
				} else {
					w.reportEscapingClosure(elt, "be stored in a composite literal")
				}
				w.walkExpr(elt)
			}
		}

	case *ast.FuncLit:
		if e.Body != nil {
			w.walkFunc(nil, e.Type, e.Body)
		}
	}
}
