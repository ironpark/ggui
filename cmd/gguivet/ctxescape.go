package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"strconv"
	"strings"
)

// fileImports tracks relevant import aliases for a single Go source file.
type fileImports struct {
	pkgName         string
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
	fmtAliases      map[string]bool
	importPaths     map[string]string
}

func parseFileImports(file *ast.File) fileImports {
	fi := fileImports{
		pkgName:       file.Name.Name,
		gguiAliases:   map[string]bool{"ggui": true},
		i18nAliases:   map[string]bool{"i18n": true},
		widgetAliases: map[string]bool{"widget": true},
		uiAliases:     map[string]bool{"ui": true},
		themeAliases:  map[string]bool{"theme": true},
		fmtAliases:    map[string]bool{"fmt": true},
		importPaths:   make(map[string]string),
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

		isGGUI := importPath == "github.com/ironpark/ggui" || strings.HasSuffix(importPath, "/ggui")
		isI18n := importPath == "github.com/ironpark/ggui/i18n" || strings.HasSuffix(importPath, "/i18n")
		isWidget := importPath == "github.com/ironpark/ggui/widget" || strings.HasSuffix(importPath, "/widget")
		isUI := importPath == "github.com/ironpark/ggui/ui" || strings.HasSuffix(importPath, "/ui")
		isTheme := importPath == "github.com/ironpark/ggui/ui/theme" || strings.HasSuffix(importPath, "/theme")
		isFmt := importPath == "fmt"

		if isGGUI {
			if alias == "." {
				fi.gguiDotImport = true
			} else {
				fi.gguiAliases[alias] = true
			}
			// If another package was explicitly aliased to "fmt" (unlikely), don't confuse it.
			if alias == "fmt" {
				delete(fi.fmtAliases, "fmt")
			}
		} else if alias == "ggui" {
			delete(fi.gguiAliases, "ggui")
		}

		if isI18n {
			if alias == "." {
				fi.i18nDotImport = true
			} else {
				fi.i18nAliases[alias] = true
			}
		} else if alias == "i18n" {
			delete(fi.i18nAliases, "i18n")
		}

		if isWidget {
			if alias == "." {
				fi.widgetDotImport = true
			} else {
				fi.widgetAliases[alias] = true
			}
		} else if alias == "widget" {
			delete(fi.widgetAliases, "widget")
		}

		if isUI {
			if alias == "." {
				fi.uiDotImport = true
			} else {
				fi.uiAliases[alias] = true
			}
		} else if alias == "ui" {
			delete(fi.uiAliases, "ui")
		}

		if isTheme {
			if alias == "." {
				fi.themeDotImport = true
			} else {
				fi.themeAliases[alias] = true
			}
		} else if alias == "theme" {
			delete(fi.themeAliases, "theme")
		}

		if isFmt {
			if alias != "." {
				fi.fmtAliases[alias] = true
			}
		} else if alias == "fmt" {
			delete(fi.fmtAliases, "fmt")
		}
	}
	return fi
}

// matchCapabilityType reports whether expr names one of the given ggui
// capability types (with optional pointer indirection), returning the base
// capability name (e.g. "UI", "Build", "Read", "Layout", "Paint", "Port").
func (fi fileImports) matchCapabilityType(expr ast.Expr, allowed map[string]bool) string {
	expr = unwrapParens(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = unwrapParens(star.X)
	}
	switch t := expr.(type) {
	case *ast.Ident:
		if (fi.pkgName == "ggui" || fi.gguiDotImport) && allowed[t.Name] {
			return t.Name
		}
	case *ast.SelectorExpr:
		if pkg, ok := t.X.(*ast.Ident); ok && fi.gguiAliases[pkg.Name] && allowed[t.Sel.Name] {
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
}

type capVar struct {
	name          string
	capType       string // empty if not a capability variable
	fnDepth       int    // 0 for package scope, >=1 for function/closure depth
	isReturnParam bool
}

type goCaptureCtx struct {
	outerMaxFnDepth int
	reported        map[*capVar]bool
}

type ctxEscapeWalker struct {
	fset    *token.FileSet
	imports fileImports
	diags   *[]diagnostic
	scopes  []map[string]*capVar
	fnDepth int
	// fnReturnCaps tracks whether the enclosing function has named return
	// parameters of capability type.
	fnReturnCaps []bool
	goStack      []*goCaptureCtx
}

// checkCtxEscape flags turn-bound ggui capability tokens (Build, Read, UI,
// Layout, Paint) that escape their synchronous turn via goroutines, field/outer
// variable/map/slice assignments, append, channels, returns, or composite literals.
func checkCtxEscape(fset *token.FileSet, file *ast.File, diags *[]diagnostic) {
	w := &ctxEscapeWalker{
		fset:    fset,
		imports: parseFileImports(file),
		diags:   diags,
	}
	// Root package scope (fnDepth == 0).
	w.pushScope()
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			capType := w.imports.matchCapabilityType(vs.Type, ctxEscapeCaps)
			for _, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				w.define(name.Name, capType, false)
			}
		}
	}

	for _, decl := range file.Decls {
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

func (w *ctxEscapeWalker) pushScope() {
	w.scopes = append(w.scopes, make(map[string]*capVar))
}

func (w *ctxEscapeWalker) popScope() {
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *ctxEscapeWalker) define(name, capType string, isReturn bool) *capVar {
	if name == "" || name == "_" {
		return nil
	}
	v := &capVar{
		name:          name,
		capType:       capType,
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
			capType := w.imports.matchCapabilityType(field.Type, ctxEscapeCaps)
			for _, name := range field.Names {
				if name.Name == "_" {
					continue
				}
				w.define(name.Name, capType, isReturn)
				if isReturn && capType != "" {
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
			explicitCap := w.imports.matchCapabilityType(vs.Type, ctxEscapeCaps)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				capType := explicitCap
				if capType == "" && i < len(vs.Values) {
					if _, cv := w.capExpr(vs.Values[i]); cv != nil {
						capType = cv.capType
					} else if lit, ok := unwrapParens(vs.Values[i]).(*ast.CompositeLit); ok {
						capType = w.imports.matchCapabilityType(lit.Type, ctxEscapeCaps)
					}
				}
				w.define(name.Name, capType, false)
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
				w.define(id.Name, "", false)
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				w.define(id.Name, "", false)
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
					w.define(id.Name, "", false)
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
			var capType string
			if len(s.Lhs) == len(s.Rhs) {
				if _, cv := w.capExpr(s.Rhs[i]); cv != nil {
					capType = cv.capType
				} else if lit, ok := unwrapParens(s.Rhs[i]).(*ast.CompositeLit); ok {
					capType = w.imports.matchCapabilityType(lit.Type, ctxEscapeCaps)
				}
			}
			w.define(id.Name, capType, false)
		}
		return
	}

	// Regular assignment (`=`, etc.): check whether any RHS capability escapes
	// into a field, index, pointer dereference, or outer/package variable.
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
							// Same-function local variable alias.
							dst.capType = cv.capType
						}
					}
				}
			}
		}

		// Walk sub-expressions of LHS (e.g. map index expressions, receiver of
		// selector), skipping bare identifiers so LHS target names don't look
		// like goroutine captures unless they are themselves outer caps being
		// overwritten.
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

	// Non-literal goroutine call, e.g. `go u.Set(s, 1)` or `go fn(args...)`.
	if sel, ok := unwrapParens(s.Call.Fun).(*ast.SelectorExpr); ok {
		if id, cv := w.capExpr(sel.X); cv != nil {
			w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be used in a goroutine call", id.Name, cv.capType))
		}
	} else if id, cv := w.capExpr(s.Call.Fun); cv != nil {
		w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be used in a goroutine call", id.Name, cv.capType))
	}
	w.walkExpr(s.Call.Fun)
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
		if v == nil || v.capType == "" {
			return
		}
		// Find the innermost enclosing go statement whose outer scope contains v.
		for i := len(w.goStack) - 1; i >= 0; i-- {
			ctx := w.goStack[i]
			if v.fnDepth <= ctx.outerMaxFnDepth {
				if !ctx.reported[v] {
					ctx.reported[v] = true
					w.report(e.Pos(), fmt.Sprintf("capability %s (%s) must not be captured by a goroutine", e.Name, v.capType))
				}
				break
			}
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
					}
					w.walkExpr(kv.Key)
				}
				if id, cv := w.capExpr(kv.Value); cv != nil {
					w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be stored in a composite literal", id.Name, cv.capType))
				}
				w.walkExpr(kv.Value)
			} else {
				if id, cv := w.capExpr(elt); cv != nil {
					w.report(id.Pos(), fmt.Sprintf("capability %s (%s) must not be stored in a composite literal", id.Name, cv.capType))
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
