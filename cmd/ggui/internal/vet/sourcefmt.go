package vet

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"unicode/utf8"
)

type valKind int

const (
	kindUnknown valKind = iota
	kindInt
	kindFloat
	kindString
	kindBool
	kindCap
)

type valType struct {
	kind       valKind
	capName    string
	isStringer bool
}

func (v valType) kindLabel() string {
	switch v.kind {
	case kindInt:
		return "int"
	case kindFloat:
		return "float64"
	case kindString:
		return "string"
	case kindBool:
		return "bool"
	case kindCap:
		if v.capName != "" {
			return v.capName
		}
		return "capability"
	default:
		return "unknown"
	}
}

var sourceFmtCaps = map[string]bool{
	"Build":  true,
	"Read":   true,
	"UI":     true,
	"Port":   true,
	"Layout": true,
	"Paint":  true,
	"Mount":  true,
}

var reactiveWrappers = map[string]bool{
	"StateValue":    true,
	"DerivedValue":  true,
	"Source":        true,
	"Readable":      true,
	"Binding":       true,
	"Lens":          true,
	"Lifted":        true,
	"TweenValue":    true,
	"SpringValue":   true,
	"DraftValue":    true,
	"ResourceValue": true,
}

var uiFmtFuncs = map[string]bool{
	"Captionf": true,
	"Titlef":   true,
	"Headingf": true,
	"Monof":    true,
}

var i18nStringFuncs = map[string]bool{
	"T":      true,
	"N":      true,
	"Since":  true,
	"Bytes":  true,
	"Number": true,
	"Date":   true,
}

var intTypeNames = map[string]bool{
	"int":     true,
	"int8":    true,
	"int16":   true,
	"int32":   true,
	"int64":   true,
	"uint":    true,
	"uint8":   true,
	"uint16":  true,
	"uint32":  true,
	"uint64":  true,
	"uintptr": true,
	"byte":    true,
	"rune":    true,
}

type sourceFmtWalker struct {
	fset    *token.FileSet
	info    *types.Info
	imports fileImports
	diags   *[]diagnostic
	scopes  []map[string]valType
}

// checkSourceFmt inspects calls to widget.Textf, ui.Captionf, ui.Titlef,
// ui.Headingf, ui.Monof, and ggui.Sprintf (excluding stdlib fmt.Sprintf),
// flagging capability token arguments, format argument count mismatches, and
// verb vs unwrapped Source[T] / expression type mismatches.
func checkSourceFmt(fc *fileContext, diags *[]diagnostic) {
	w := &sourceFmtWalker{
		fset:    fc.fset,
		info:    fc.info,
		imports: fc.imports,
		diags:   diags,
	}
	// Root package scope: collect package-level vars and consts first so
	// forward references inside functions resolve cleanly.
	w.pushScope()
	for _, decl := range fc.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || (gd.Tok != token.VAR && gd.Tok != token.CONST) {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			explicit := w.typeExprToValType(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				vt := explicit
				if vt.kind == kindUnknown && i < len(vs.Values) {
					vt = w.inferExpr(vs.Values[i])
				}
				w.define(name.Name, vt)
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

func (w *sourceFmtWalker) pushScope() {
	w.scopes = append(w.scopes, make(map[string]valType))
}

func (w *sourceFmtWalker) popScope() {
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *sourceFmtWalker) define(name string, vt valType) {
	if name == "" || name == "_" {
		return
	}
	w.scopes[len(w.scopes)-1][name] = vt
}

func (w *sourceFmtWalker) lookup(name string) (valType, bool) {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if vt, ok := w.scopes[i][name]; ok {
			return vt, true
		}
	}
	return valType{}, false
}

func (w *sourceFmtWalker) report(pos token.Pos, msg string) {
	*w.diags = append(*w.diags, diagnostic{
		pos:   w.fset.Position(pos),
		check: "sourcefmt",
		msg:   msg,
	})
}

func (w *sourceFmtWalker) walkFunc(recv *ast.FieldList, ft *ast.FuncType, body *ast.BlockStmt) {
	w.pushScope()
	bindFields := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			vt := w.typeExprToValType(field.Type)
			for _, name := range field.Names {
				w.define(name.Name, vt)
			}
		}
	}
	bindFields(recv)
	if ft != nil {
		bindFields(ft.Params)
		bindFields(ft.Results)
	}
	for _, stmt := range body.List {
		w.walkStmt(stmt)
	}
	w.popScope()
}

func (w *sourceFmtWalker) walkStmt(stmt ast.Stmt) {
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
		if !ok || (gd.Tok != token.VAR && gd.Tok != token.CONST) {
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
			explicit := w.typeExprToValType(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				vt := explicit
				if vt.kind == kindUnknown && i < len(vs.Values) {
					vt = w.inferExpr(vs.Values[i])
				}
				w.define(name.Name, vt)
			}
		}

	case *ast.AssignStmt:
		for _, rhs := range s.Rhs {
			w.walkExpr(rhs)
		}
		if s.Tok == token.DEFINE {
			for i, lhs := range s.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || id.Name == "_" {
					continue
				}
				var vt valType
				if len(s.Lhs) == len(s.Rhs) {
					vt = w.inferExpr(s.Rhs[i])
				}
				w.define(id.Name, vt)
			}
		} else {
			for _, lhs := range s.Lhs {
				w.walkExpr(lhs)
			}
		}

	case *ast.ExprStmt:
		w.walkExpr(s.X)

	case *ast.GoStmt:
		if s.Call != nil {
			w.walkExpr(s.Call)
		}

	case *ast.DeferStmt:
		if s.Call != nil {
			w.walkExpr(s.Call)
		}

	case *ast.SendStmt:
		w.walkExpr(s.Chan)
		w.walkExpr(s.Value)

	case *ast.ReturnStmt:
		for _, res := range s.Results {
			w.walkExpr(res)
		}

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
				var kt valType
				if w.inferExpr(s.X).kind == kindInt {
					kt = valType{kind: kindInt}
				}
				w.define(id.Name, kt)
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				w.define(id.Name, valType{})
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
					w.define(id.Name, valType{})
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

func (w *sourceFmtWalker) walkExpr(expr ast.Expr) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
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
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				w.walkExpr(kv.Key)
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
		if w.isSourceFmtCall(e) {
			w.checkCall(e)
		}
		w.walkExpr(e.Fun)
		for _, arg := range e.Args {
			w.walkExpr(arg)
		}
	}
}

func (w *sourceFmtWalker) isSourceFmtCall(call *ast.CallExpr) bool {
	if w.info != nil {
		if pkgPath, fnName, _, resolved := resolveCallFunc(w.info, call); resolved {
			switch pkgPath {
			case pkgPathWidget:
				return fnName == "Textf"
			case pkgPathUI:
				return uiFmtFuncs[fnName]
			case pkgPathGGUI:
				return fnName == "Sprintf"
			default:
				return false
			}
		}
	}

	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name == "Textf" || uiFmtFuncs[f.Name] || f.Name == "Sprintf"
	case *ast.SelectorExpr:
		pkg, ok := unwrapParens(f.X).(*ast.Ident)
		if !ok {
			return false
		}
		switch {
		case f.Sel.Name == "Textf":
			return w.imports.widgetAliases[pkg.Name]
		case uiFmtFuncs[f.Sel.Name]:
			return w.imports.uiAliases[pkg.Name]
		case f.Sel.Name == "Sprintf":
			if w.imports.fmtAliases[pkg.Name] {
				return false
			}
			return w.imports.gguiAliases[pkg.Name]
		}
	}
	return false
}

func (w *sourceFmtWalker) checkCall(call *ast.CallExpr) {
	if len(call.Args) == 0 {
		return
	}
	valArgs := call.Args[1:]
	argTypes := make([]valType, len(valArgs))
	for i, arg := range valArgs {
		vt := w.inferExpr(arg)
		argTypes[i] = vt
		if vt.kind == kindCap {
			w.report(arg.Pos(), fmt.Sprintf("capability token %s must not be passed as a format argument", vt.kindLabel()))
		}
	}

	// Cannot statically verify argument count/verb binding for variadic calls (`args...`).
	if call.Ellipsis.IsValid() {
		return
	}

	fmtStr, ok := evalStringLiteral(call.Args[0])
	if !ok {
		return
	}

	verbs, hasExplicitIndex, parseErr := parseFormatVerbs(fmtStr)
	if parseErr != "" {
		w.report(call.Args[0].Pos(), fmt.Sprintf("invalid format string %q: %s", fmtStr, parseErr))
		return
	}

	used := make(map[int]bool, len(verbs))
	maxIdx := 0
	for _, v := range verbs {
		used[v.argIdx] = true
		if v.argIdx > maxIdx {
			maxIdx = v.argIdx
		}
	}

	numArgs := len(valArgs)
	if !hasExplicitIndex {
		if numArgs != maxIdx {
			w.report(call.Pos(), fmt.Sprintf("format %q expects %d %s, got %d", fmtStr, maxIdx, pluralArg(maxIdx), numArgs))
		}
	} else {
		if maxIdx > numArgs {
			w.report(call.Pos(), fmt.Sprintf("format %q references argument %d, but only %d %s provided", fmtStr, maxIdx, numArgs, pluralArg(numArgs)))
		} else {
			for idx := 1; idx <= numArgs; idx++ {
				if !used[idx] {
					w.report(call.Pos(), fmt.Sprintf("format %q does not use argument %d", fmtStr, idx))
					break
				}
			}
		}
	}

	for _, v := range verbs {
		idx := v.argIdx - 1
		if idx < 0 || idx >= numArgs {
			continue
		}
		vt := argTypes[idx]
		if vt.kind == kindCap {
			// Already flagged as a capability token above.
			continue
		}
		if v.isStar {
			if vt.kind != kindUnknown && vt.kind != kindInt {
				w.report(valArgs[idx].Pos(), fmt.Sprintf("format width/precision '*' expects int, got %s", vt.kindLabel()))
			}
			continue
		}
		if !verbCompatible(v.verb, vt) {
			w.report(valArgs[idx].Pos(), fmt.Sprintf("format verb %s does not match argument %d of type %s", v.raw, v.argIdx, vt.kindLabel()))
		}
	}
}

func pluralArg(n int) string {
	if n == 1 {
		return "argument"
	}
	return "arguments"
}

func verbCompatible(verb rune, vt valType) bool {
	if vt.kind == kindUnknown {
		return true
	}
	switch verb {
	case 'v', 'T':
		return true
	case 'd', 'b', 'o', 'O', 'c', 'U':
		return vt.kind == kindInt
	case 'x', 'X':
		// In Go fmt, %x/%X format integers, floats (hex exponent), strings, and byte slices.
		return vt.kind == kindInt || vt.kind == kindString || vt.kind == kindFloat
	case 'f', 'F', 'e', 'E', 'g', 'G':
		return vt.kind == kindFloat
	case 's', 'q':
		return vt.kind == kindString || vt.isStringer
	case 't':
		return vt.kind == kindBool
	case 'p':
		return false
	default:
		return true
	}
}

func hasStringerOrError(t types.Type) bool {
	if !isValidType(t) {
		return false
	}
	for _, method := range []string{"String", "Error"} {
		obj, _, _ := types.LookupFieldOrMethod(t, true, nil, method)
		fn, ok := obj.(*types.Func)
		if !ok {
			continue
		}
		sig, ok := fn.Type().(*types.Signature)
		if !ok || sig.Params().Len() != 0 || sig.Results().Len() != 1 {
			continue
		}
		if basic, ok := types.Unalias(sig.Results().At(0).Type()).Underlying().(*types.Basic); ok && basic.Info()&types.IsString != 0 {
			return true
		}
	}
	return false
}

func valTypeFromTypesType(t types.Type) valType {
	if !isValidType(t) {
		return valType{}
	}
	t = types.Unalias(t)

	if capName := matchCapabilityTypesType(t, sourceFmtCaps); capName != "" {
		return valType{kind: kindCap, capName: capName}
	}

	// Unwrap reactive wrappers (both pointer and interface/value forms).
	if pkgPath, name, isPtr, named, ok := namedTypeInfo(t); ok {
		if (pkgPath == pkgPathGGUI || pkgPath == pkgPathReactive) && reactiveWrappers[name] && named.TypeArgs().Len() >= 1 {
			return valTypeFromTypesType(named.TypeArgs().At(0))
		}
		if pkgPath == pkgPathI18n && name == "Message" {
			return valType{kind: kindString}
		}
		if isPtr {
			return valType{}
		}
	}

	if isPointerType(t) {
		return valType{}
	}

	isStr := hasStringerOrError(t)
	if basic, ok := t.Underlying().(*types.Basic); ok {
		info := basic.Info()
		switch {
		case info&types.IsInteger != 0:
			return valType{kind: kindInt, isStringer: isStr}
		case info&types.IsFloat != 0:
			return valType{kind: kindFloat, isStringer: isStr}
		case info&types.IsString != 0:
			return valType{kind: kindString, isStringer: isStr}
		case info&types.IsBoolean != 0:
			return valType{kind: kindBool, isStringer: isStr}
		}
	}
	return valType{isStringer: isStr}
}

func (w *sourceFmtWalker) typeExprToValType(expr ast.Expr) valType {
	if expr == nil {
		return valType{}
	}
	if w.info != nil {
		if tv, ok := w.info.Types[expr]; ok && isValidType(tv.Type) {
			return valTypeFromTypesType(tv.Type)
		}
	}
	expr = unwrapParens(expr)
	if capName := w.imports.matchCapabilityType(expr, sourceFmtCaps); capName != "" {
		return valType{kind: kindCap, capName: capName}
	}
	if star, ok := expr.(*ast.StarExpr); ok {
		inner := unwrapParens(star.X)
		if unwrapped, ok := w.unwrapReactiveType(inner); ok {
			return w.typeExprToValType(unwrapped)
		}
		return valType{}
	}
	if unwrapped, ok := w.unwrapReactiveType(expr); ok {
		return w.typeExprToValType(unwrapped)
	}
	switch t := expr.(type) {
	case *ast.Ident:
		if intTypeNames[t.Name] {
			return valType{kind: kindInt}
		}
		switch t.Name {
		case "float32", "float64":
			return valType{kind: kindFloat}
		case "string":
			return valType{kind: kindString}
		case "bool":
			return valType{kind: kindBool}
		case "Message":
			if w.imports.inI18n || w.imports.i18nDotImport {
				return valType{kind: kindString}
			}
		}
	case *ast.SelectorExpr:
		if pkg, ok := unwrapParens(t.X).(*ast.Ident); ok && w.imports.i18nAliases[pkg.Name] && t.Sel.Name == "Message" {
			return valType{kind: kindString}
		}
	}
	return valType{}
}

func (w *sourceFmtWalker) unwrapReactiveType(expr ast.Expr) (ast.Expr, bool) {
	var base ast.Expr
	var firstArg ast.Expr
	switch e := expr.(type) {
	case *ast.IndexExpr:
		base = unwrapParens(e.X)
		firstArg = e.Index
	case *ast.IndexListExpr:
		base = unwrapParens(e.X)
		if len(e.Indices) > 0 {
			firstArg = e.Indices[0]
		}
	default:
		return nil, false
	}
	if firstArg == nil {
		return nil, false
	}
	switch b := base.(type) {
	case *ast.Ident:
		if reactiveWrappers[b.Name] {
			return firstArg, true
		}
	case *ast.SelectorExpr:
		if pkg, ok := unwrapParens(b.X).(*ast.Ident); ok && (w.imports.gguiAliases[pkg.Name] || w.imports.reactiveAliases[pkg.Name]) && reactiveWrappers[b.Sel.Name] {
			return firstArg, true
		}
	}
	return nil, false
}

func (w *sourceFmtWalker) funcLitReturnValType(fl *ast.FuncLit) valType {
	if fl == nil || fl.Type == nil || fl.Type.Results == nil || len(fl.Type.Results.List) != 1 {
		return valType{}
	}
	return w.typeExprToValType(fl.Type.Results.List[0].Type)
}

func (w *sourceFmtWalker) inferExpr(expr ast.Expr) valType {
	if expr == nil {
		return valType{}
	}
	if w.info != nil {
		if t := w.info.TypeOf(expr); isValidType(t) {
			return valTypeFromTypesType(t)
		}
	}
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.BasicLit:
		switch e.Kind {
		case token.INT, token.CHAR:
			return valType{kind: kindInt}
		case token.FLOAT:
			return valType{kind: kindFloat}
		case token.STRING:
			return valType{kind: kindString}
		}

	case *ast.Ident:
		if e.Name == "true" || e.Name == "false" {
			return valType{kind: kindBool}
		}
		if vt, ok := w.lookup(e.Name); ok {
			return vt
		}

	case *ast.UnaryExpr:
		switch e.Op {
		case token.NOT:
			return valType{kind: kindBool}
		case token.ADD, token.SUB, token.XOR:
			return w.inferExpr(e.X)
		case token.AND:
			vt := w.inferExpr(e.X)
			if vt.kind == kindCap {
				return vt
			}
		}

	case *ast.BinaryExpr:
		switch e.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return valType{kind: kindBool}
		case token.ADD:
			lx, ly := w.inferExpr(e.X), w.inferExpr(e.Y)
			if lx.kind == kindString || ly.kind == kindString {
				return valType{kind: kindString}
			}
			if lx.kind == kindFloat || ly.kind == kindFloat {
				return valType{kind: kindFloat}
			}
			if lx.kind == kindInt && ly.kind == kindInt {
				return valType{kind: kindInt}
			}
		case token.SUB, token.MUL, token.QUO:
			lx, ly := w.inferExpr(e.X), w.inferExpr(e.Y)
			if lx.kind == kindFloat || ly.kind == kindFloat {
				return valType{kind: kindFloat}
			}
			if lx.kind == kindInt && ly.kind == kindInt {
				return valType{kind: kindInt}
			}
		case token.REM, token.AND, token.OR, token.XOR, token.SHL, token.SHR, token.AND_NOT:
			return valType{kind: kindInt}
		}

	case *ast.CompositeLit:
		if e.Type != nil {
			if capName := w.imports.matchCapabilityType(e.Type, sourceFmtCaps); capName != "" {
				return valType{kind: kindCap, capName: capName}
			}
			if vt := w.typeExprToValType(e.Type); vt.kind != kindUnknown {
				return vt
			}
		}

	case *ast.CallExpr:
		return w.inferCall(e)
	}
	return valType{}
}

func (w *sourceFmtWalker) inferCall(call *ast.CallExpr) valType {
	fun := unwrapParens(call.Fun)
	var typeArgs []ast.Expr
	switch f := fun.(type) {
	case *ast.IndexExpr:
		typeArgs = []ast.Expr{f.Index}
		fun = unwrapParens(f.X)
	case *ast.IndexListExpr:
		typeArgs = f.Indices
		fun = unwrapParens(f.X)
	}

	var recvExpr ast.Expr
	var name string
	switch f := fun.(type) {
	case *ast.Ident:
		name = f.Name
	case *ast.SelectorExpr:
		recvExpr = unwrapParens(f.X)
		name = f.Sel.Name
	default:
		return valType{}
	}

	isGGUICall := recvExpr == nil
	isI18nCall := recvExpr == nil && (w.imports.inI18n || w.imports.i18nDotImport)
	if id, ok := recvExpr.(*ast.Ident); ok {
		if w.imports.gguiAliases[id.Name] {
			isGGUICall = true
		}
		if w.imports.i18nAliases[id.Name] {
			isI18nCall = true
		}
	}

	// Built-in conversions and builtins (unqualified).
	if recvExpr == nil && len(typeArgs) == 0 {
		if len(call.Args) == 1 {
			if intTypeNames[name] {
				return valType{kind: kindInt}
			}
			switch name {
			case "float32", "float64":
				return valType{kind: kindFloat}
			case "string":
				return valType{kind: kindString}
			case "bool":
				return valType{kind: kindBool}
			case "len", "cap":
				return valType{kind: kindInt}
			}
		}
		if (name == "min" || name == "max") && len(call.Args) >= 1 {
			var res valType
			for _, a := range call.Args {
				vt := w.inferExpr(a)
				if vt.kind == kindFloat {
					return valType{kind: kindFloat}
				}
				if vt.kind == kindString {
					return valType{kind: kindString}
				}
				if vt.kind == kindInt {
					res = vt
				}
			}
			return res
		}
	}

	// i18n string-producing helpers.
	if isI18nCall && i18nStringFuncs[name] {
		return valType{kind: kindString}
	}

	// Sprintf returns string (or Source[string]).
	if name == "Sprintf" {
		return valType{kind: kindString}
	}

	// b.Port() produces a Port capability token.
	if name == "Port" && recvExpr != nil && len(call.Args) == 0 {
		if rv := w.inferExpr(recvExpr); rv.kind == kindCap && rv.capName == "Build" {
			return valType{kind: kindCap, capName: "Port"}
		}
	}

	// ggui constructors and combinators.
	if isGGUICall {
		switch name {
		case "State", "Const":
			if len(typeArgs) >= 1 {
				return w.typeExprToValType(typeArgs[0])
			}
			if len(call.Args) >= 1 {
				return w.inferExpr(call.Args[0])
			}
		case "Tween", "TweenOf", "Spring", "SpringOf":
			if len(typeArgs) >= 1 {
				return w.typeExprToValType(typeArgs[0])
			}
			return valType{kind: kindFloat}
		case "Derived", "Lift", "NewLift":
			if len(typeArgs) >= 1 {
				return w.typeExprToValType(typeArgs[0])
			}
			if len(call.Args) >= 1 {
				if fl, ok := unwrapParens(call.Args[0]).(*ast.FuncLit); ok {
					return w.funcLitReturnValType(fl)
				}
			}
		case "Bind":
			if len(typeArgs) >= 1 {
				return w.typeExprToValType(typeArgs[0])
			}
			if len(call.Args) >= 1 {
				if fl, ok := unwrapParens(call.Args[0]).(*ast.FuncLit); ok {
					return w.funcLitReturnValType(fl)
				}
				return w.inferExpr(call.Args[0])
			}
		case "Peek":
			if len(typeArgs) >= 1 {
				return w.typeExprToValType(typeArgs[0])
			}
			if len(call.Args) == 1 {
				if vt := w.inferExpr(call.Args[0]); vt.kind != kindCap {
					return vt
				}
			}
		}
	}

	// Map / Map2 / Map3 work both as free functions (`ggui.Map(s, fn)`) and
	// methods (`s.Map(fn)`).
	if name == "Map" || name == "Map2" || name == "Map3" {
		if len(typeArgs) >= 1 {
			return w.typeExprToValType(typeArgs[len(typeArgs)-1])
		}
		if len(call.Args) >= 1 {
			if fl, ok := unwrapParens(call.Args[len(call.Args)-1]).(*ast.FuncLit); ok {
				return w.funcLitReturnValType(fl)
			}
		}
	}

	// Fluent animation setters preserve the animated value type.
	if recvExpr != nil && (name == "Easing" || name == "Duration" || name == "Delay" || name == "Stiffness" || name == "Damping") {
		if rv := w.inferExpr(recvExpr); rv.kind == kindFloat || rv.kind == kindInt {
			return rv
		}
	}

	// Tracked/untracked reads: `s.Get()`, `r.Get(s)`, `u.Peek(s)`.
	if recvExpr != nil {
		if name == "Get" && len(call.Args) == 0 {
			if rv := w.inferExpr(recvExpr); rv.kind != kindCap {
				return rv
			}
		}
		if (name == "Get" || name == "Peek") && len(call.Args) == 1 {
			if len(typeArgs) >= 1 {
				return w.typeExprToValType(typeArgs[0])
			}
			if vt := w.inferExpr(call.Args[0]); vt.kind != kindCap {
				return vt
			}
		}
	}

	return valType{}
}

func evalStringLiteral(expr ast.Expr) (string, bool) {
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		if err != nil {
			return "", false
		}
		return s, true
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		left, ok1 := evalStringLiteral(e.X)
		right, ok2 := evalStringLiteral(e.Y)
		if !ok1 || !ok2 {
			return "", false
		}
		return left + right, true
	}
	return "", false
}

type fmtVerb struct {
	verb   rune
	raw    string
	argIdx int
	isStar bool
}

// parseFormatVerbs parses Go fmt-style format verbs from format, handling
// escaped `%%`, flags, numeric or `*` width/precision, and explicit `[n]`
// argument indexing.
func parseFormatVerbs(format string) (verbs []fmtVerb, hasExplicitIndex bool, errMsg string) {
	nextArg := 1
	for i := 0; i < len(format); {
		if format[i] != '%' {
			i++
			continue
		}
		start := i
		i++
		if i >= len(format) {
			return nil, hasExplicitIndex, "trailing '%' at end of format string"
		}
		if format[i] == '%' {
			i++
			continue
		}

		// Flags: +, -, #, ' ', 0
		for i < len(format) {
			switch format[i] {
			case '+', '-', '#', ' ', '0':
				i++
				continue
			}
			break
		}

		// Optional [n] before width/verb.
		hasIdx, idx, nextI, err := parseArgIndex(format, i)
		if err != "" {
			return nil, hasExplicitIndex, err
		}
		if hasIdx {
			hasExplicitIndex = true
			i = nextI
		}

		// Optional width: '*' or digits.
		if i < len(format) && format[i] == '*' {
			i++
			starIdx := nextArg
			if hasIdx {
				starIdx = idx
				nextArg = idx + 1
				hasIdx = false
			} else {
				nextArg++
			}
			verbs = append(verbs, fmtVerb{verb: '*', raw: "*", argIdx: starIdx, isStar: true})
		} else {
			wStart := i
			for i < len(format) && format[i] >= '0' && format[i] <= '9' {
				i++
			}
			if hasIdx && i > wStart {
				return nil, hasExplicitIndex, "argument index before width requires '*'"
			}
		}

		// Optional precision: '.' followed by optional [n]* or digits.
		if i < len(format) && format[i] == '.' {
			if hasIdx {
				return nil, hasExplicitIndex, "argument index before precision requires '*'"
			}
			i++
			hasPrecIdx, precIdx, nextI, err := parseArgIndex(format, i)
			if err != "" {
				return nil, hasExplicitIndex, err
			}
			if hasPrecIdx {
				hasExplicitIndex = true
				i = nextI
			}
			if i < len(format) && format[i] == '*' {
				i++
				starIdx := nextArg
				if hasPrecIdx {
					starIdx = precIdx
					nextArg = precIdx + 1
				} else {
					nextArg++
				}
				verbs = append(verbs, fmtVerb{verb: '*', raw: "*", argIdx: starIdx, isStar: true})
			} else {
				if hasPrecIdx {
					return nil, hasExplicitIndex, "argument index in precision requires '*'"
				}
				for i < len(format) && format[i] >= '0' && format[i] <= '9' {
					i++
				}
			}
		}

		// Optional [n] directly before verb (e.g. %10.2[1]f or %*[2]d).
		hasVerbIdx, verbIdx, nextI, err := parseArgIndex(format, i)
		if err != "" {
			return nil, hasExplicitIndex, err
		}
		if hasVerbIdx {
			if hasIdx {
				return nil, hasExplicitIndex, "duplicate argument index before verb"
			}
			hasExplicitIndex = true
			hasIdx = true
			idx = verbIdx
			i = nextI
		}

		if i >= len(format) {
			return nil, hasExplicitIndex, fmt.Sprintf("incomplete format verb %q", format[start:])
		}
		r, size := utf8.DecodeRuneInString(format[i:])
		i += size

		argIdx := nextArg
		if hasIdx {
			argIdx = idx
			nextArg = idx + 1
		} else {
			nextArg++
		}
		verbs = append(verbs, fmtVerb{
			verb:   r,
			raw:    format[start:i],
			argIdx: argIdx,
		})
	}
	return verbs, hasExplicitIndex, ""
}

func parseArgIndex(s string, i int) (ok bool, idx int, next int, errMsg string) {
	if i >= len(s) || s[i] != '[' {
		return false, 0, i, ""
	}
	j := i + 1
	for j < len(s) && s[j] != ']' {
		j++
	}
	if j >= len(s) {
		return false, 0, i, "unclosed argument index '['"
	}
	numStr := s[i+1 : j]
	if numStr == "" {
		return false, 0, i, "empty argument index '[]'"
	}
	for k := 0; k < len(numStr); k++ {
		if numStr[k] < '0' || numStr[k] > '9' {
			return false, 0, i, fmt.Sprintf("invalid argument index [%s]", numStr)
		}
	}
	n, err := strconv.Atoi(numStr)
	if err != nil || n < 1 {
		return false, 0, i, fmt.Sprintf("invalid argument index [%s]", numStr)
	}
	return true, n, j + 1, ""
}
