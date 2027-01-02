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
	"MenuSliderEntry":     fluentEntry,
	"CommandEntry":        fluentEntry,
	"SidebarEntry":        fluentEntry,
	"AccordionEntry":      fluentEntry,
	"ColumnEntry":         fluentEntry,
	"TableColumn":         fluentEntry,
	"BreadcrumbEntry":     fluentEntry,
	"ToastEntry":          fluentToastEntry,
	"ToastMessage":        fluentToastEntry,
	"DialogOverlay":       fluentEntry,
	"AlertDialogOverlay":  fluentEntry,
	"SheetOverlay":        fluentEntry,
	"DrawerOverlay":       fluentEntry,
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
	"MenuSlider":       fluentEntry,
	"Crumb":            fluentEntry,
	"Toast":            fluentToastEntry,
	"Dialog":           fluentEntry,
	"CommandDialog":    fluentEntry,
	"AlertDialog":      fluentEntry,
	"Sheet":            fluentEntry,
	"Drawer":           fluentEntry,
}

var themeConstructors = map[string]bool{
	"Default": true,
	"Dark":    true,
	"New":     true,
	"Of":      true,
	"From":    true,
}

var themeFluentMethods = map[string]bool{
	"Derive":   true,
	"Set":      true,
	"SetColor": true,
	"WithMenu": true,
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
	walker     scopedWalker[fluentKind]
	localFuncs map[string]fluentKind
}

// checkDiscardedFluent flags expression statements that discard the immutable
// return value of value-fluent calls on:
//   - UI Entry/Overlay types/constructors (TabEntry, TabPage, MenuEntry,
//     CommandEntry, SidebarEntry, AccordionEntry, ColumnEntry, TableColumn,
//     ToastEntry, ToastMessage, DialogOverlay, AlertDialogOverlay, SheetOverlay,
//     DrawerOverlay; excluding terminal imperative .Show(u) on Toast),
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

	// Pass 2: walk package-level declarations and function bodies with lexical scoping.
	w.walker = scopedWalker[fluentKind]{
		bindType:   w.typeExprToFluent,
		inferExpr:  w.inferExpr,
		isZero:     func(k fluentKind) bool { return k == fluentNone },
		onExprStmt: w.checkExprStmt,
		updateAssign: func(name string, rhs ast.Expr) {
			if inferred := w.inferExpr(rhs); inferred != fluentNone {
				w.walker.scopes.update(name, inferred)
			}
		},
	}
	w.walker.walkFile(fc.file)
}

func (w *discardedFluentWalker) report(pos token.Pos, msg string) {
	*w.diags = append(*w.diags, diagnostic{
		pos:   w.fset.Position(pos),
		check: "discardedfluent",
		msg:   msg,
	})
}

func (w *discardedFluentWalker) isPkgIdent(name string) bool {
	return isKnownPackageIdent(w.imports, func(n string) bool {
		_, ok := w.walker.scopes.lookup(n)
		return ok
	}, name)
}

func matchUIEntryTypeName(name string) fluentKind {
	if kind, ok := uiEntryTypes[name]; ok {
		return kind
	}
	if strings.HasSuffix(name, "Entry") || strings.HasSuffix(name, "Overlay") {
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
	switch {
	case pkgPath == pkgPathUI || (strings.HasPrefix(pkgPath, pkgPathUI+"/") && pkgPath != pkgPathTheme):
		if kind := matchUIEntryTypeName(name); kind != fluentNone {
			return kind
		}
		if isGGUIOverlayType(t) || hasValueFluentMethod(t) {
			return fluentEntry
		}
	case pkgPath == pkgPathTheme:
		switch name {
		case "Tokens":
			return fluentThemeTokens
		case "Theme":
			return fluentTheme
		case "Preset", "Config":
			return fluentThemeBuilder
		}
	case pkgPath == pkgPathI18n:
		if name == "Message" {
			return fluentI18nMessage
		}
	case pkgPath == pkgPathGGUI:
		switch name {
		case "Env":
			return fluentEnv
		case "Constraints":
			return fluentConstraints
		case "Read":
			return fluentRead
		}
	case pkgPath == pkgPathLayout:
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

	baseExpr := stripIndexExpr(expr)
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
		if pkgPath, fnName, fnObj, resolved := resolveCallFunc(w.info, call); resolved {
			disp := formatCallDisplayName(call, fnName)
			sig, _ := fnObj.Type().(*types.Signature)
			if sig == nil || sig.Recv() == nil {
				if retT := w.info.TypeOf(call); isValidType(retT) {
					if k := fluentKindFromTypesType(retT); k != fluentNone {
						isUI := pkgPath == pkgPathUI || (strings.HasPrefix(pkgPath, pkgPathUI+"/") && pkgPath != pkgPathTheme)
						return disp, k, isUI && (k == fluentEntry || k == fluentToastEntry)
					}
				}
			}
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
			case pkgPathGGUI, pkgPathLayout:
				if constraintsConstructors[fnName] {
					return disp, fluentConstraints, false
				}
			}
			return "", fluentNone, false
		}
	}

	fun := stripIndexExpr(call.Fun)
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
		if (w.imports.inGGUI || w.imports.gguiDotImport || w.imports.inLayout || w.imports.layoutDotImport) && constraintsConstructors[name] {
			return name, fluentConstraints, false
		}

	case *ast.SelectorExpr:
		pkgID, isID := unwrapParens(f.X).(*ast.Ident)
		if !isID || !w.isPkgIdent(pkgID.Name) {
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
		if (w.imports.gguiAliases[pkg] || w.imports.layoutAliases[pkg]) && constraintsConstructors[name] {
			return pkg + "." + name, fluentConstraints, false
		}
	}

	return "", fluentNone, false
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
		case "Derive", "Set", "SetColor", "WithMenu", "Clone", "Resolve", "Menu":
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

// isDiscardedFluentTypedCall classifies a resolved method call on a fluent type
// from its go/types signature so new fluent methods on UI entries/overlays,
// theme.Theme, theme.Tokens, i18n.Message, ggui.Env, and layout.Constraints are
// caught without needing hardcoded method allowlists.
func isDiscardedFluentTypedCall(recvKind fluentKind, recvT types.Type, sig *types.Signature, method string) (bool, string) {
	if sig == nil || sig.Results().Len() == 0 {
		return false, ""
	}
	ret0 := sig.Results().At(0).Type()
	switch recvKind {
	case fluentToastEntry:
		if sig.Results().Len() == 1 && sameNamedValueType(recvT, ret0) {
			return true, fmt.Sprintf("result of immutable value-fluent Toast call .%s(...) is discarded; assign the returned value or terminate with .Show(u)", method)
		}
		return false, ""
	case fluentEntry:
		if sig.Results().Len() == 1 && sameNamedValueType(recvT, ret0) {
			return true, fmt.Sprintf("result of immutable value-fluent entry call .%s(...) is discarded; assign or return the returned value", method)
		}
		return false, ""
	case fluentThemeTokens:
		if sig.Results().Len() == 1 && sameNamedValueType(recvT, ret0) {
			return true, fmt.Sprintf("result of immutable theme.Tokens call .%s(...) is discarded; assign the returned value", method)
		}
		return false, ""
	case fluentTheme:
		switch fluentKindFromTypesType(ret0) {
		case fluentTheme, fluentThemeTokens, fluentEnv:
			return true, fmt.Sprintf("result of immutable theme call .%s(...) is discarded; assign or return the returned value", method)
		}
		return false, ""
	case fluentI18nMessage:
		if sig.Results().Len() == 1 && sameNamedValueType(recvT, ret0) {
			return true, fmt.Sprintf("result of immutable i18n.Message.%s(...) is discarded; assign or return the returned Message (e.g. m = m.%s(...))", method, method)
		}
		return false, ""
	case fluentEnv:
		if sig.Results().Len() == 1 && sameNamedValueType(recvT, ret0) {
			return true, fmt.Sprintf("result of immutable Env.%s(...) is discarded; assign or return the returned Env (e.g. env = env.%s(...))", method, method)
		}
		return false, ""
	case fluentConstraints:
		if sig.Results().Len() == 1 && sameNamedValueType(recvT, ret0) {
			return true, fmt.Sprintf("result of immutable Constraints.%s(...) is discarded; assign or return the returned Constraints (e.g. c = c.%s(...))", method, method)
		}
		return false, ""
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
		if kind, ok := w.walker.scopes.lookup(e.Name); ok {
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
		root, methods := unwindCallChain(e, w.isPkgIdent)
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
	root, methods := unwindCallChain(call, w.isPkgIdent)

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
					if sel := w.info.Selections[lastSel]; sel != nil {
						if fnObj, isFn := sel.Obj().(*types.Func); isFn {
							if sig, isSig := fnObj.Type().(*types.Signature); isSig {
								if flagged, msg := isDiscardedFluentTypedCall(recvKind, recvT, sig, lastMethod); flagged {
									w.report(call.Pos(), msg)
								}
								return
							}
						}
					}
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
