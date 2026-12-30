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
	"StateValue":     true,
	"DerivedValue":   true,
	"Source":         true,
	"Readable":       true,
	"Binding":        true,
	"Writable":       true,
	"Lens":           true,
	"Lifted":         true,
	"TweenValue":     true,
	"SpringValue":    true,
	"DraftValue":     true,
	"ResourceValue":  true,
	"DebouncedValue": true,
}

var uiFmtFuncs = map[string]bool{
	"Captionf": true,
	"Titlef":   true,
	"Headingf": true,
	"Monof":    true,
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
	walker  scopedWalker[valType]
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
	w.walker = scopedWalker[valType]{
		includeConsts: true,
		bindType:      w.typeExprToValType,
		inferExpr:     w.inferExpr,
		isZero:        func(v valType) bool { return v.kind == kindUnknown },
		onRangeDef: func(s *ast.RangeStmt) (valType, valType) {
			if w.inferExpr(s.X).kind == kindInt {
				return valType{kind: kindInt}, valType{}
			}
			return valType{}, valType{}
		},
		onCallExpr: func(call *ast.CallExpr) {
			if w.isSourceFmtCall(call) {
				w.checkCall(call)
			}
		},
	}
	w.walker.walkFile(fc.file)
}

func (w *sourceFmtWalker) report(pos token.Pos, msg string) {
	*w.diags = append(*w.diags, diagnostic{
		pos:   w.fset.Position(pos),
		check: "sourcefmt",
		msg:   msg,
	})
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

	// Type-driven unwrapping of any reactive Source[T] implementation
	// (StateValue, DerivedValue, DebouncedValue, TweenValue, SpringValue,
	// DraftValue, Lens, Lifted, i18n.Message, or custom/future wrappers).
	if elemT, ok := unwrapReactiveSourceType(t); ok {
		return valTypeFromTypesType(elemT)
	}

	// Fallback for minimal stub types without internal/reactive methods.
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
		if vt, ok := w.walker.scopes.lookup(e.Name); ok {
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

	// i18n string-producing helpers (T, N, NOf, Since, SinceOf, Bytes, BytesOf, Number, NumberOf, Date, DateOf).
	if isI18nCall && i18nMessageConstructors[name] {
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
		case "State", "Const", "Debounced", "Draft", "Distinct":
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
		case "TweenWith", "TweenOfWith", "SpringWith", "SpringOfWith":
			if len(typeArgs) >= 1 {
				return w.typeExprToValType(typeArgs[0])
			}
			if len(call.Args) >= 1 {
				return w.inferExpr(call.Args[0])
			}
		case "Derived", "NewLift":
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
		case "Combine", "Combine3", "Combine4", "Select":
			if len(typeArgs) >= 1 {
				return w.typeExprToValType(typeArgs[len(typeArgs)-1])
			}
			if len(call.Args) >= 1 {
				if fl, ok := unwrapParens(call.Args[len(call.Args)-1]).(*ast.FuncLit); ok {
					return w.funcLitReturnValType(fl)
				}
			}
		case "And", "Or", "Not", "Equal", "NotEqual", "HasKey", "IsEmpty", "NonEmpty":
			return valType{kind: kindBool}
		case "Len":
			return valType{kind: kindInt}
		}
	}

	// Map works both as a free function (`ggui.Map(s, fn)`) and a method (`s.Map(fn)`).
	if name == "Map" {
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
