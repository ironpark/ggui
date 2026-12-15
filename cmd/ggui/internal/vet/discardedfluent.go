package vet

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type fluentKind uint8

const (
	fluentNone fluentKind = iota
	fluentEntry
	fluentToastEntry
	fluentThemeTokens
	fluentTheme
	fluentThemeBuilder // theme.Preset / theme.Config -> Light()/Dark()/For() returns *theme.Theme
	fluentI18nMessage
	fluentEnv
	fluentConstraints
	fluentRead // ggui.Read -> Env() returns ggui.Env
)

var uiEntryTypes = map[string]fluentKind{
	"TabEntry":            fluentEntry,
	"TabPage":             fluentEntry,
	"MenuEntry":           fluentEntry,
	"MenuItemEntry":       fluentEntry,
	"MenuLabelEntry":      fluentEntry,
	"SubmenuEntry":        fluentEntry,
	"MenuCheckEntry":      fluentEntry,
	"MenuRadioEntry":      fluentEntry,
	"MenuRadioGroupEntry": fluentEntry,
	"CommandEntry":        fluentEntry,
	"SidebarEntry":        fluentEntry,
	"AccordionEntry":      fluentEntry,
	"ColumnEntry":         fluentEntry,
	"TableColumn":         fluentEntry,
	"BreadcrumbEntry":     fluentEntry,
	"ToastEntry":          fluentToastEntry,
	"ToastMessage":        fluentToastEntry,
}

var uiEntryConstructors = map[string]fluentKind{
	"Tab":              fluentEntry,
	"CommandItem":      fluentEntry,
	"CommandSeparator": fluentEntry,
	"SidebarItem":      fluentEntry,
	"SidebarSection":   fluentEntry,
	"SidebarSeparator": fluentEntry,
	"SidebarSkeleton":  fluentEntry,
	"SidebarCustom":    fluentEntry,
	"AccordionItem":    fluentEntry,
	"Col":              fluentEntry,
	"TextCol":          fluentEntry,
	"Column":           fluentEntry,
	"MenuItem":         fluentEntry,
	"MenuSeparator":    fluentEntry,
	"MenuLabel":        fluentEntry,
	"Submenu":          fluentEntry,
	"MenuCheck":        fluentEntry,
	"MenuRadio":        fluentEntry,
	"MenuRadioGroup":   fluentEntry,
	"Crumb":            fluentEntry,
	"Toast":            fluentToastEntry,
}

var themeConstructors = map[string]bool{
	"Default": true,
	"Dark":    true,
	"New":     true,
	"Of":      true,
	"From":    true,
	"Use":     true,
}

var themeFluentMethods = map[string]bool{
	"Derive":   true,
	"Set":      true,
	"SetColor": true,
	"Clone":    true,
	"Resolve":  true,
	"Apply":    true,
	"ApplyCSS": true,
	"Tokens":   true,
	"Menu":     true,
}

var i18nMessageConstructors = map[string]bool{
	"T":        true,
	"N":        true,
	"NOf":      true,
	"Since":    true,
	"SinceOf":  true,
	"Bytes":    true,
	"BytesOf":  true,
	"Number":   true,
	"NumberOf": true,
	"Date":     true,
	"DateOf":   true,
}

var gguiEnvConstructors = map[string]bool{
	"UseEnv":     true,
	"CurrentEnv": true,
}

var constraintsConstructors = map[string]bool{
	"Tight": true,
	"Loose": true,
}

var envFluentMethods = map[string]bool{
	"With":             true,
	"WithText":         true,
	"WithTextReplaced": true,
}

var constraintsFluentMethods = map[string]bool{
	"Hugging":   true,
	"Expanding": true,
	"Loosen":    true,
}

type discardedFluentWalker struct {
	fset       *token.FileSet
	info       *types.Info
	imports    fileImports
	diags      *[]diagnostic
	scopes     []map[string]fluentKind
	localFuncs map[string]fluentKind
}

// checkDiscardedFluent flags expression statements that discard the immutable
// return value of value-fluent calls on:
//   - UI Entry types/constructors (TabEntry, TabPage, MenuEntry, CommandEntry,
//     SidebarEntry, AccordionEntry, ColumnEntry, TableColumn, ToastEntry,
//     ToastMessage; excluding terminal imperative .Show(u) on Toast),
//   - theme.Tokens value-fluent methods and immutable *theme.Theme methods
//     such as theme.Default().Derive(...),
//   - i18n.Message (.Context(...)),
//   - ggui.Env (.With(...), .WithText(...), .WithTextReplaced(...)),
//   - ggui.Constraints / layout.Constraints (.Hugging(...), .Expanding(...), .Loosen()).
func checkDiscardedFluent(fc *fileContext, diags *[]diagnostic) {
	w := &discardedFluentWalker{
		fset:       fc.fset,
		info:       fc.info,
		imports:    fc.imports,
		diags:      diags,
		localFuncs: make(map[string]fluentKind),
	}

	// Pass 1: discover same-file top-level functions returning tracked fluent types.
	for _, decl := range fc.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil {
			continue
		}
		if fn.Type == nil || fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
			continue
		}
		if kind := w.typeExprToFluent(fn.Type.Results.List[0].Type); kind != fluentNone {
			w.localFuncs[fn.Name.Name] = kind
		}
	}

	// Pass 2: collect package-scope vars and walk all function bodies.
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
			explicit := w.typeExprToFluent(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				kind := explicit
				if kind == fluentNone && i < len(vs.Values) {
					kind = w.inferExpr(vs.Values[i])
				}
				w.define(name.Name, kind)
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

func (w *discardedFluentWalker) pushScope() {
	w.scopes = append(w.scopes, make(map[string]fluentKind))
}

func (w *discardedFluentWalker) popScope() {
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *discardedFluentWalker) define(name string, kind fluentKind) {
	if name == "" || name == "_" {
		return
	}
	w.scopes[len(w.scopes)-1][name] = kind
}

func (w *discardedFluentWalker) lookup(name string) (fluentKind, bool) {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if kind, ok := w.scopes[i][name]; ok {
			return kind, true
		}
	}
	return fluentNone, false
}

func (w *discardedFluentWalker) updateVar(name string, kind fluentKind) {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if _, ok := w.scopes[i][name]; ok {
			w.scopes[i][name] = kind
			return
		}
	}
}

func (w *discardedFluentWalker) report(pos token.Pos, msg string) {
	*w.diags = append(*w.diags, diagnostic{
		pos:   w.fset.Position(pos),
		check: "discardedfluent",
		msg:   msg,
	})
}

func (w *discardedFluentWalker) isKnownPackageIdent(name string) bool {
	if _, isVar := w.lookup(name); isVar {
		return false
	}
	if _, ok := w.imports.importPaths[name]; ok {
		return true
	}
	return w.imports.uiAliases[name] ||
		w.imports.themeAliases[name] ||
		w.imports.i18nAliases[name] ||
		w.imports.gguiAliases[name] ||
		w.imports.layoutAliases[name]
}

func matchUIEntryTypeName(name string) fluentKind {
	if kind, ok := uiEntryTypes[name]; ok {
		return kind
	}
	if strings.HasSuffix(name, "Entry") {
		return fluentEntry
	}
	return fluentNone
}

func fluentKindFromTypesType(t types.Type) fluentKind {
	pkgPath, name, isPtr, _, ok := namedTypeInfo(t)
	if !ok {
		return fluentNone
	}
	// Pointer types are mutable in place, except *theme.Theme which is immutable.
	if isPtr {
		if pkgPath == pkgPathTheme && name == "Theme" {
			return fluentTheme
		}
		return fluentNone
	}
	switch pkgPath {
	case pkgPathUI:
		return matchUIEntryTypeName(name)
	case pkgPathTheme:
		switch name {
		case "Tokens":
			return fluentThemeTokens
		case "Theme":
			return fluentTheme
		case "Preset", "Config":
			return fluentThemeBuilder
		}
	case pkgPathI18n:
		if name == "Message" {
			return fluentI18nMessage
		}
	case pkgPathGGUI:
		switch name {
		case "Env":
			return fluentEnv
		case "Constraints":
			return fluentConstraints
		case "Read":
			return fluentRead
		}
	case pkgPathLayout:
		if name == "Constraints" {
			return fluentConstraints
		}
	}
	return fluentNone
}

func (w *discardedFluentWalker) typeExprToFluent(expr ast.Expr) fluentKind {
	if expr == nil {
		return fluentNone
	}
	if w.info != nil {
		if tv, ok := w.info.Types[expr]; ok && isValidType(tv.Type) {
			return fluentKindFromTypesType(tv.Type)
		}
	}
	expr = unwrapParens(expr)

	// Pointer types are mutable in place, except *theme.Theme which is immutable.
	if star, ok := expr.(*ast.StarExpr); ok {
		inner := unwrapParens(star.X)
		switch t := inner.(type) {
		case *ast.SelectorExpr:
			if pkg, ok := unwrapParens(t.X).(*ast.Ident); ok && w.imports.themeAliases[pkg.Name] && t.Sel.Name == "Theme" {
				return fluentTheme
			}
		case *ast.Ident:
			if (w.imports.inTheme || w.imports.themeDotImport) && t.Name == "Theme" {
				return fluentTheme
			}
		}
		return fluentNone
	}

	// Strip generic type arguments (e.g. ui.TableColumn[Row], ui.ColumnEntry[Row]).
	baseExpr := expr
	switch e := expr.(type) {
	case *ast.IndexExpr:
		baseExpr = unwrapParens(e.X)
	case *ast.IndexListExpr:
		baseExpr = unwrapParens(e.X)
	}

	switch t := baseExpr.(type) {
	case *ast.SelectorExpr:
		pkgID, ok := unwrapParens(t.X).(*ast.Ident)
		if !ok {
			return fluentNone
		}
		pkg := pkgID.Name
		name := t.Sel.Name
		if w.imports.uiAliases[pkg] {
			if kind := matchUIEntryTypeName(name); kind != fluentNone {
				return kind
			}
		}
		if w.imports.themeAliases[pkg] {
			switch name {
			case "Tokens":
				return fluentThemeTokens
			case "Theme":
				return fluentTheme
			case "Preset", "Config":
				return fluentThemeBuilder
			}
		}
		if w.imports.i18nAliases[pkg] && name == "Message" {
			return fluentI18nMessage
		}
		if w.imports.gguiAliases[pkg] {
			switch name {
			case "Env":
				return fluentEnv
			case "Constraints":
				return fluentConstraints
			case "Read":
				return fluentRead
			}
		}
		if w.imports.layoutAliases[pkg] && name == "Constraints" {
			return fluentConstraints
		}

	case *ast.Ident:
		name := t.Name
		if w.imports.inUI || w.imports.uiDotImport {
			if kind := matchUIEntryTypeName(name); kind != fluentNone {
				return kind
			}
		}
		if w.imports.inTheme || w.imports.themeDotImport {
			switch name {
			case "Tokens":
				return fluentThemeTokens
			case "Theme":
				return fluentTheme
			case "Preset", "Config":
				return fluentThemeBuilder
			}
		}
		if (w.imports.inI18n || w.imports.i18nDotImport) && name == "Message" {
			return fluentI18nMessage
		}
		if w.imports.inGGUI || w.imports.gguiDotImport {
			switch name {
			case "Env":
				return fluentEnv
			case "Constraints":
				return fluentConstraints
			case "Read":
				return fluentRead
			}
		}
		if (w.imports.inLayout || w.imports.layoutDotImport) && name == "Constraints" {
			return fluentConstraints
		}
	}

	return fluentNone
}

func (w *discardedFluentWalker) matchConstructor(call *ast.CallExpr) (displayName string, kind fluentKind, isEntryCtor bool) {
	if w.info != nil {
		if pkgPath, fnName, _, resolved := resolveCallFunc(w.info, call); resolved {
			disp := formatCallDisplayName(call, fnName)
			switch pkgPath {
			case pkgPathUI:
				if k, ok := uiEntryConstructors[fnName]; ok {
					return disp, k, true
				}
			case pkgPathTheme:
				if themeConstructors[fnName] {
					return disp, fluentTheme, false
				}
			case pkgPathI18n:
				if i18nMessageConstructors[fnName] {
					return disp, fluentI18nMessage, false
				}
			case pkgPathGGUI:
				if gguiEnvConstructors[fnName] {
					return disp, fluentEnv, false
				}
				if constraintsConstructors[fnName] {
					return disp, fluentConstraints, false
				}
			case pkgPathLayout:
				if constraintsConstructors[fnName] {
					return disp, fluentConstraints, false
				}
			}
			if retT := w.info.TypeOf(call); isValidType(retT) {
				if k := fluentKindFromTypesType(retT); k != fluentNone {
					return disp, k, false
				}
			}
			return "", fluentNone, false
		}
	}

	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = unwrapParens(f.X)
	case *ast.IndexListExpr:
		fun = unwrapParens(f.X)
	}

	switch f := fun.(type) {
	case *ast.Ident:
		name := f.Name
		if local, ok := w.localFuncs[name]; ok {
			return name, local, false
		}
		if w.imports.inUI || w.imports.uiDotImport {
			if k, ok := uiEntryConstructors[name]; ok {
				return name, k, true
			}
		}
		if (w.imports.inTheme || w.imports.themeDotImport) && themeConstructors[name] {
			return name, fluentTheme, false
		}
		if (w.imports.inI18n || w.imports.i18nDotImport) && i18nMessageConstructors[name] {
			return name, fluentI18nMessage, false
		}
		if w.imports.inGGUI || w.imports.gguiDotImport {
			if gguiEnvConstructors[name] {
				return name, fluentEnv, false
			}
			if constraintsConstructors[name] {
				return name, fluentConstraints, false
			}
		}
		if (w.imports.inLayout || w.imports.layoutDotImport) && constraintsConstructors[name] {
			return name, fluentConstraints, false
		}

	case *ast.SelectorExpr:
		pkgID, isID := unwrapParens(f.X).(*ast.Ident)
		if !isID || !w.isKnownPackageIdent(pkgID.Name) {
			return "", fluentNone, false
		}
		pkg := pkgID.Name
		name := f.Sel.Name
		if w.imports.uiAliases[pkg] {
			if k, ok := uiEntryConstructors[name]; ok {
				return pkg + "." + name, k, true
			}
		}
		if w.imports.themeAliases[pkg] && themeConstructors[name] {
			return pkg + "." + name, fluentTheme, false
		}
		if w.imports.i18nAliases[pkg] && i18nMessageConstructors[name] {
			return pkg + "." + name, fluentI18nMessage, false
		}
		if w.imports.gguiAliases[pkg] {
			if gguiEnvConstructors[name] {
				return pkg + "." + name, fluentEnv, false
			}
			if constraintsConstructors[name] {
				return pkg + "." + name, fluentConstraints, false
			}
		}
		if w.imports.layoutAliases[pkg] && constraintsConstructors[name] {
			return pkg + "." + name, fluentConstraints, false
		}
	}

	return "", fluentNone, false
}

// unwindCallChain splits `root.M1(...).M2(...)` into `root` and `["M1", "M2"]`.
// Package-qualified calls like `ui.Tab(...)` stay intact as `root` with no methods.
func (w *discardedFluentWalker) unwindCallChain(call *ast.CallExpr) (root ast.Expr, methods []string) {
	var rev []string
	cur := ast.Expr(call)
	for {
		c, ok := unwrapParens(cur).(*ast.CallExpr)
		if !ok {
			root = cur
			break
		}
		fun := unwrapParens(c.Fun)
		switch f := fun.(type) {
		case *ast.IndexExpr:
			fun = unwrapParens(f.X)
		case *ast.IndexListExpr:
			fun = unwrapParens(f.X)
		}
		sel, ok := fun.(*ast.SelectorExpr)
		if !ok {
			root = c
			break
		}
		if id, isID := unwrapParens(sel.X).(*ast.Ident); isID && w.isKnownPackageIdent(id.Name) {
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

func stepFluentMethod(recv fluentKind, method string) fluentKind {
	switch recv {
	case fluentEntry:
		if ast.IsExported(method) {
			return fluentEntry
		}
		return fluentNone
	case fluentToastEntry:
		if method == "Show" || method == "Overlay" {
			return fluentNone
		}
		if ast.IsExported(method) {
			return fluentToastEntry
		}
		return fluentNone
	case fluentThemeTokens:
		if ast.IsExported(method) {
			return fluentThemeTokens
		}
		return fluentNone
	case fluentTheme:
		switch method {
		case "Tokens":
			return fluentThemeTokens
		case "Apply":
			return fluentEnv
		case "Derive", "Set", "SetColor", "Clone", "Resolve", "Menu":
			return fluentTheme
		default:
			return fluentNone
		}
	case fluentThemeBuilder:
		switch method {
		case "Light", "Dark", "For":
			return fluentTheme
		default:
			return fluentNone
		}
	case fluentI18nMessage:
		if method == "Context" {
			return fluentI18nMessage
		}
		return fluentNone
	case fluentEnv:
		if envFluentMethods[method] {
			return fluentEnv
		}
		return fluentNone
	case fluentConstraints:
		if constraintsFluentMethods[method] {
			return fluentConstraints
		}
		return fluentNone
	case fluentRead:
		if method == "Env" {
			return fluentEnv
		}
		return fluentNone
	default:
		return fluentNone
	}
}

func isDiscardedFluentCall(recv fluentKind, method string) (bool, string) {
	switch recv {
	case fluentToastEntry:
		// .Show(u) is the terminal imperative action that displays the toast.
		if method == "Show" {
			return false, ""
		}
		if ast.IsExported(method) {
			return true, fmt.Sprintf("result of immutable value-fluent Toast call .%s(...) is discarded; assign the returned value or terminate with .Show(u)", method)
		}
	case fluentEntry:
		if ast.IsExported(method) {
			return true, fmt.Sprintf("result of immutable value-fluent entry call .%s(...) is discarded; assign or return the returned value", method)
		}
	case fluentThemeTokens:
		if ast.IsExported(method) {
			return true, fmt.Sprintf("result of immutable theme.Tokens call .%s(...) is discarded; assign the returned value", method)
		}
	case fluentTheme:
		if themeFluentMethods[method] {
			return true, fmt.Sprintf("result of immutable theme call .%s(...) is discarded; assign or return the returned value", method)
		}
	case fluentI18nMessage:
		if method == "Context" {
			return true, "result of immutable i18n.Message.Context(...) is discarded; assign or return the returned Message (e.g. m = m.Context(...))"
		}
	case fluentEnv:
		if envFluentMethods[method] {
			return true, fmt.Sprintf("result of immutable Env.%s(...) is discarded; assign or return the returned Env (e.g. env = env.%s(...))", method, method)
		}
	case fluentConstraints:
		if constraintsFluentMethods[method] {
			return true, fmt.Sprintf("result of immutable Constraints.%s(...) is discarded; assign or return the returned Constraints (e.g. c = c.%s(...))", method, method)
		}
	}
	return false, ""
}

func (w *discardedFluentWalker) inferExpr(expr ast.Expr) fluentKind {
	if expr == nil {
		return fluentNone
	}
	if w.info != nil {
		if t := w.info.TypeOf(expr); isValidType(t) {
			return fluentKindFromTypesType(t)
		}
	}
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.Ident:
		if kind, ok := w.lookup(e.Name); ok {
			return kind
		}
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			if cl, ok := unwrapParens(e.X).(*ast.CompositeLit); ok && cl.Type != nil {
				if w.typeExprToFluent(cl.Type) == fluentTheme {
					return fluentTheme
				}
			}
			return fluentNone
		}
	case *ast.CompositeLit:
		if e.Type != nil {
			return w.typeExprToFluent(e.Type)
		}
	case *ast.CallExpr:
		root, methods := w.unwindCallChain(e)
		var kind fluentKind
		if rootCall, ok := unwrapParens(root).(*ast.CallExpr); ok {
			_, kind, _ = w.matchConstructor(rootCall)
		} else {
			kind = w.inferExpr(root)
		}
		for _, m := range methods {
			if kind == fluentNone {
				break
			}
			kind = stepFluentMethod(kind, m)
		}
		return kind
	}
	return fluentNone
}

func (w *discardedFluentWalker) checkExprStmt(s *ast.ExprStmt) {
	call, ok := unwrapParens(s.X).(*ast.CallExpr)
	if !ok {
		return
	}
	if w.info != nil {
		if tv, exists := w.info.Types[call]; exists && tv.IsVoid() {
			return
		}
	}
	root, methods := w.unwindCallChain(call)

	// Bare entry constructor with no chained methods (e.g. ui.Tab(...), ui.Toast(...)).
	if len(methods) == 0 {
		if rootCall, ok := unwrapParens(root).(*ast.CallExpr); ok {
			if ctorName, kind, isEntryCtor := w.matchConstructor(rootCall); isEntryCtor {
				if kind == fluentToastEntry {
					w.report(call.Pos(), fmt.Sprintf("result of immutable entry constructor %s(...) is discarded; assign it or call .Show(u)", ctorName))
				} else {
					w.report(call.Pos(), fmt.Sprintf("result of immutable entry constructor %s(...) is discarded", ctorName))
				}
			}
		}
		return
	}

	lastMethod := methods[len(methods)-1]

	// Authoritative go/types path when receiver type is resolved.
	if w.info != nil {
		if lastSel := outerCallSelector(call); lastSel != nil {
			if recvT := w.info.TypeOf(lastSel.X); isValidType(recvT) {
				recvKind := fluentKindFromTypesType(recvT)
				if recvKind != fluentNone {
					if flagged, msg := isDiscardedFluentCall(recvKind, lastMethod); flagged {
						w.report(call.Pos(), msg)
					}
				}
				return
			}
		}
	}

	// AST fallback when go/types did not resolve the receiver type.
	var recvKind fluentKind
	if rootCall, ok := unwrapParens(root).(*ast.CallExpr); ok {
		_, recvKind, _ = w.matchConstructor(rootCall)
	} else {
		recvKind = w.inferExpr(root)
	}
	for _, m := range methods[:len(methods)-1] {
		if recvKind == fluentNone {
			return
		}
		recvKind = stepFluentMethod(recvKind, m)
	}
	if recvKind == fluentNone {
		return
	}

	if flagged, msg := isDiscardedFluentCall(recvKind, lastMethod); flagged {
		w.report(call.Pos(), msg)
	}
}

func (w *discardedFluentWalker) walkFunc(recv *ast.FieldList, ft *ast.FuncType, body *ast.BlockStmt) {
	w.pushScope()
	bindFields := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			kind := w.typeExprToFluent(field.Type)
			for _, name := range field.Names {
				w.define(name.Name, kind)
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

func (w *discardedFluentWalker) walkStmt(stmt ast.Stmt) {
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
			explicit := w.typeExprToFluent(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				kind := explicit
				if kind == fluentNone && i < len(vs.Values) {
					kind = w.inferExpr(vs.Values[i])
				}
				w.define(name.Name, kind)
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
				var kind fluentKind
				if len(s.Lhs) == len(s.Rhs) {
					kind = w.inferExpr(s.Rhs[i])
				}
				w.define(id.Name, kind)
			}
		} else {
			for i, lhs := range s.Lhs {
				w.walkExpr(lhs)
				if len(s.Lhs) == len(s.Rhs) {
					if id, ok := unwrapParens(lhs).(*ast.Ident); ok && id.Name != "_" {
						inferred := w.inferExpr(s.Rhs[i])
						if inferred != fluentNone {
							w.updateVar(id.Name, inferred)
						}
					}
				}
			}
		}

	case *ast.ExprStmt:
		w.checkExprStmt(s)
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
				w.define(id.Name, fluentNone)
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				w.define(id.Name, fluentNone)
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
					w.define(id.Name, fluentNone)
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

func (w *discardedFluentWalker) walkExpr(expr ast.Expr) {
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
		w.walkExpr(e.Fun)
		for _, arg := range e.Args {
			w.walkExpr(arg)
		}
	}
}
