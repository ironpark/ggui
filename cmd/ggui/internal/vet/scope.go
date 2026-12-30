package vet

import (
	"go/ast"
	"go/token"
)

// scopeStack manages nested lexical scopes mapping identifier names to V.
type scopeStack[V any] struct {
	scopes []map[string]V
}

func (s *scopeStack[V]) push() {
	s.scopes = append(s.scopes, make(map[string]V))
}

func (s *scopeStack[V]) pop() {
	s.scopes = s.scopes[:len(s.scopes)-1]
}

func (s *scopeStack[V]) define(name string, val V) {
	if name == "" || name == "_" || len(s.scopes) == 0 {
		return
	}
	s.scopes[len(s.scopes)-1][name] = val
}

func (s *scopeStack[V]) lookup(name string) (V, bool) {
	for i := len(s.scopes) - 1; i >= 0; i-- {
		if v, ok := s.scopes[i][name]; ok {
			return v, true
		}
	}
	var zero V
	return zero, false
}

func (s *scopeStack[V]) update(name string, val V) bool {
	for i := len(s.scopes) - 1; i >= 0; i-- {
		if _, ok := s.scopes[i][name]; ok {
			s.scopes[i][name] = val
			return true
		}
	}
	return false
}

// scopedWalker traverses Go AST files, functions, statements, and expressions
// while maintaining lexical scopes in scopes. Analyzers plug in type/value
// inference and per-node hooks without duplicating Go statement/expression
// traversal boilerplate.
type scopedWalker[V any] struct {
	scopes scopeStack[V]

	// Configuration flags:
	includeConsts      bool // bind const ValueSpecs in addition to var
	skipMakeNewTypeArg bool // skip Args[0] when walking make/new builtin calls
	skipStructLitKeys  bool // only walk KeyValueExpr.Key for MapType/ArrayType literals
	defaultVal         V    // value bound when no type/initializer is available

	// Binding hooks (all optional):
	bindType     func(expr ast.Expr) V
	bindField    func(name *ast.Ident, fieldType ast.Expr, isReturn bool) V
	bindValue    func(vs *ast.ValueSpec, idx int, name *ast.Ident, explicit V) V
	inferExpr    func(expr ast.Expr) V
	isZero       func(v V) bool
	onAssign     func(s *ast.AssignStmt) bool // return true to skip default assignment handling
	updateAssign func(name string, rhs ast.Expr)
	onRangeDef   func(s *ast.RangeStmt) (keyVal, valVal V)

	// Traversal hooks (all optional):
	onEnterFunc    func(recv *ast.FieldList, ft *ast.FuncType)
	onExitFunc     func()
	onExprStmt     func(s *ast.ExprStmt)
	onGoStmt       func(s *ast.GoStmt) bool // return true to skip default walkExpr(s.Call)
	onSendStmt     func(s *ast.SendStmt)
	onReturnStmt   func(s *ast.ReturnStmt)
	onIdent        func(id *ast.Ident)
	onCallExpr     func(call *ast.CallExpr)
	onCompositeLit func(lit *ast.CompositeLit)
}

// walkFile populates the root package scope with package-level var (and
// optionally const) declarations, then walks all function bodies and package
// var initializers in file.
func (w *scopedWalker[V]) walkFile(file *ast.File) {
	w.scopes.push()
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || (gd.Tok != token.VAR && (!w.includeConsts || gd.Tok != token.CONST)) {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			w.bindValueSpec(vs)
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
	w.scopes.pop()
}

func (w *scopedWalker[V]) bindValueSpec(vs *ast.ValueSpec) {
	var explicit V
	if w.bindType != nil {
		explicit = w.bindType(vs.Type)
	} else {
		explicit = w.defaultVal
	}
	for i, name := range vs.Names {
		if name.Name == "_" {
			continue
		}
		var val V
		if w.bindValue != nil {
			val = w.bindValue(vs, i, name, explicit)
		} else {
			val = explicit
			needInfer := vs.Type == nil
			if w.isZero != nil {
				needInfer = w.isZero(val)
			}
			if needInfer && i < len(vs.Values) && w.inferExpr != nil {
				val = w.inferExpr(vs.Values[i])
			}
		}
		w.scopes.define(name.Name, val)
	}
}

func (w *scopedWalker[V]) bindFieldList(fl *ast.FieldList, isReturn bool) {
	if fl == nil {
		return
	}
	for _, field := range fl.List {
		if w.bindField != nil {
			for _, name := range field.Names {
				if name.Name == "_" {
					continue
				}
				w.scopes.define(name.Name, w.bindField(name, field.Type, isReturn))
			}
			continue
		}
		val := w.defaultVal
		if w.bindType != nil {
			val = w.bindType(field.Type)
		}
		for _, name := range field.Names {
			w.scopes.define(name.Name, val)
		}
	}
}

func (w *scopedWalker[V]) walkFunc(recv *ast.FieldList, ft *ast.FuncType, body *ast.BlockStmt) {
	w.scopes.push()
	if w.onEnterFunc != nil {
		w.onEnterFunc(recv, ft)
	}
	w.bindFieldList(recv, false)
	if ft != nil {
		w.bindFieldList(ft.Params, false)
		w.bindFieldList(ft.Results, true)
	}
	if body != nil {
		for _, stmt := range body.List {
			w.walkStmt(stmt)
		}
	}
	if w.onExitFunc != nil {
		w.onExitFunc()
	}
	w.scopes.pop()
}

func (w *scopedWalker[V]) walkStmt(stmt ast.Stmt) {
	if stmt == nil {
		return
	}
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		w.scopes.push()
		for _, inner := range s.List {
			w.walkStmt(inner)
		}
		w.scopes.pop()

	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok || (gd.Tok != token.VAR && (!w.includeConsts || gd.Tok != token.CONST)) {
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
			w.bindValueSpec(vs)
		}

	case *ast.AssignStmt:
		if w.onAssign != nil && w.onAssign(s) {
			return
		}
		for _, rhs := range s.Rhs {
			w.walkExpr(rhs)
		}
		if s.Tok == token.DEFINE {
			for i, lhs := range s.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || id.Name == "_" {
					continue
				}
				val := w.defaultVal
				if len(s.Lhs) == len(s.Rhs) && w.inferExpr != nil {
					val = w.inferExpr(s.Rhs[i])
				}
				w.scopes.define(id.Name, val)
			}
		} else {
			for i, lhs := range s.Lhs {
				w.walkExpr(lhs)
				if w.updateAssign != nil && len(s.Lhs) == len(s.Rhs) {
					if id, ok := unwrapParens(lhs).(*ast.Ident); ok && id.Name != "_" {
						w.updateAssign(id.Name, s.Rhs[i])
					}
				}
			}
		}

	case *ast.ExprStmt:
		if w.onExprStmt != nil {
			w.onExprStmt(s)
		}
		w.walkExpr(s.X)

	case *ast.GoStmt:
		if w.onGoStmt != nil && w.onGoStmt(s) {
			return
		}
		if s.Call != nil {
			w.walkExpr(s.Call)
		}

	case *ast.DeferStmt:
		if s.Call != nil {
			w.walkExpr(s.Call)
		}

	case *ast.SendStmt:
		if w.onSendStmt != nil {
			w.onSendStmt(s)
		}
		w.walkExpr(s.Chan)
		w.walkExpr(s.Value)

	case *ast.ReturnStmt:
		if w.onReturnStmt != nil {
			w.onReturnStmt(s)
		}
		for _, res := range s.Results {
			w.walkExpr(res)
		}

	case *ast.IncDecStmt:
		w.walkExpr(s.X)

	case *ast.IfStmt:
		w.scopes.push()
		w.walkStmt(s.Init)
		w.walkExpr(s.Cond)
		w.walkStmt(s.Body)
		w.walkStmt(s.Else)
		w.scopes.pop()

	case *ast.ForStmt:
		w.scopes.push()
		w.walkStmt(s.Init)
		w.walkExpr(s.Cond)
		w.walkStmt(s.Post)
		w.walkStmt(s.Body)
		w.scopes.pop()

	case *ast.RangeStmt:
		w.scopes.push()
		w.walkExpr(s.X)
		if s.Tok == token.DEFINE {
			keyVal, valVal := w.defaultVal, w.defaultVal
			if w.onRangeDef != nil {
				keyVal, valVal = w.onRangeDef(s)
			}
			if id, ok := s.Key.(*ast.Ident); ok {
				w.scopes.define(id.Name, keyVal)
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				w.scopes.define(id.Name, valVal)
			}
		} else {
			w.walkExpr(s.Key)
			w.walkExpr(s.Value)
		}
		w.walkStmt(s.Body)
		w.scopes.pop()

	case *ast.SwitchStmt:
		w.scopes.push()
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
				w.scopes.push()
				for _, inner := range cc.Body {
					w.walkStmt(inner)
				}
				w.scopes.pop()
			}
		}
		w.scopes.pop()

	case *ast.TypeSwitchStmt:
		w.scopes.push()
		w.walkStmt(s.Init)
		switch a := s.Assign.(type) {
		case *ast.AssignStmt:
			for _, rhs := range a.Rhs {
				w.walkExpr(rhs)
			}
			for _, lhs := range a.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					w.scopes.define(id.Name, w.defaultVal)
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
				w.scopes.push()
				for _, inner := range cc.Body {
					w.walkStmt(inner)
				}
				w.scopes.pop()
			}
		}
		w.scopes.pop()

	case *ast.SelectStmt:
		if s.Body != nil {
			for _, clause := range s.Body.List {
				cc, ok := clause.(*ast.CommClause)
				if !ok {
					continue
				}
				w.scopes.push()
				w.walkStmt(cc.Comm)
				for _, inner := range cc.Body {
					w.walkStmt(inner)
				}
				w.scopes.pop()
			}
		}

	case *ast.LabeledStmt:
		w.walkStmt(s.Stmt)
	}
}

func (w *scopedWalker[V]) walkExpr(expr ast.Expr) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.Ident:
		if w.onIdent != nil {
			w.onIdent(e)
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
	case *ast.CompositeLit:
		if w.onCompositeLit != nil {
			w.onCompositeLit(e)
		}
		walkKey := !w.skipStructLitKeys
		if w.skipStructLitKeys && e.Type != nil {
			switch unwrapParens(e.Type).(type) {
			case *ast.MapType, *ast.ArrayType:
				walkKey = true
			}
		}
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if walkKey {
					w.walkExpr(kv.Key)
				}
				w.walkExpr(kv.Value)
			} else {
				w.walkExpr(elt)
			}
		}
	case *ast.FuncLit:
		if e.Body != nil {
			w.walkFunc(nil, e.Type, e.Body)
		}
	case *ast.CallExpr:
		if w.onCallExpr != nil {
			w.onCallExpr(e)
		}
		if w.skipMakeNewTypeArg {
			if id, ok := unwrapParens(e.Fun).(*ast.Ident); ok && (id.Name == "make" || id.Name == "new") && len(e.Args) >= 1 {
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
	}
}

// isKnownPackageIdent reports whether name refers to an imported package alias
// rather than a lexically bound local or package-level variable.
func isKnownPackageIdent(imports fileImports, isLocalVar func(string) bool, name string) bool {
	if isLocalVar != nil && isLocalVar(name) {
		return false
	}
	if _, ok := imports.importPaths[name]; ok {
		return true
	}
	return imports.gguiAliases[name] ||
		imports.widgetAliases[name] ||
		imports.uiAliases[name] ||
		imports.themeAliases[name] ||
		imports.i18nAliases[name] ||
		imports.layoutAliases[name] ||
		imports.reactiveAliases[name]
}

// unwindCallChain splits `root.M1(...).M2(...)` into `root` and `["M1", "M2"]`.
// Package-qualified calls like `widget.Box(x)` stay intact as `root` with no methods.
func unwindCallChain(call *ast.CallExpr, isPkgIdent func(string) bool) (root ast.Expr, methods []string) {
	var rev []string
	cur := ast.Expr(call)
	for {
		c, ok := unwrapParens(cur).(*ast.CallExpr)
		if !ok {
			root = cur
			break
		}
		sel, ok := stripIndexExpr(c.Fun).(*ast.SelectorExpr)
		if !ok {
			root = c
			break
		}
		if id, isID := unwrapParens(sel.X).(*ast.Ident); isID && isPkgIdent != nil && isPkgIdent(id.Name) {
			root = c
			break
		}
		rev = append(rev, sel.Sel.Name)
		cur = sel.X
	}
	methods = make([]string, len(rev))
	for i := range rev {
		methods[i] = rev[len(rev)-1-i]
	}
	return root, methods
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

func stripIndexExpr(expr ast.Expr) ast.Expr {
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.IndexExpr:
		return unwrapParens(e.X)
	case *ast.IndexListExpr:
		return unwrapParens(e.X)
	}
	return expr
}

func outerCallSelector(call *ast.CallExpr) *ast.SelectorExpr {
	sel, _ := stripIndexExpr(call.Fun).(*ast.SelectorExpr)
	return sel
}

func genericBaseName(expr ast.Expr) string {
	expr = stripIndexExpr(expr)
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	default:
		return ""
	}
}
