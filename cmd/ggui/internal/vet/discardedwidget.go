package vet

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"
)

type builderKind uint8

const (
	builderNone builderKind = iota
	builderValue
	builderPointer
)

type builderInfo struct {
	kind     builderKind
	typeName string
}

// Known widget/entry fluent setter method names.
var fluentWidgetMethods = map[string]bool{
	// Box / layout / sizing / spacing / styling
	"Pad": true, "Padding": true, "Fill": true,
	"Border": true, "BorderColor": true, "BorderWidth": true,
	"Radius": true, "Corners": true,
	"Width": true, "Height": true, "Size": true,
	"MaxWidth": true, "MaxHeight": true, "MinWidth": true, "MinHeight": true,
	"Gap": true, "RunGap": true, "RowGap": true, "ColGap": true, "Space": true,
	"Align": true, "Justify": true, "Stretch": true,
	"Clip": true, "Shadow": true, "Gradient": true, "Outline": true,
	"Opacity": true, "Sigma": true, "Ratio": true,
	"Horizontal": true, "Vertical": true,
	"Shrink": true, "ShrinkWidth": true, "ShrinkHeight": true,
	"FollowEnd": true, "Gutter": true, "Basis": true, "Grow": true,
	"Over": true, "Under": true, "W": true, "H": true,

	// Text / typography / alignment
	"Color": true, "Bold": true, "Italic": true, "Weight": true,
	"Font": true, "FontSize": true, "LineHeight": true, "LetterSpacing": true,
	"Underline": true, "Strikethrough": true, "NoWrap": true, "Ellipsis": true,
	"MaxLines": true, "Selectable": true, "Mono": true,
	"Right": true, "Left": true, "Center": true, "Top": true, "Bottom": true,

	// Controls / entries / interaction
	"Key": true, "Name": true, "Role": true,
	"Disabled": true, "Invalid": true, "ReadOnly": true,
	"Placeholder": true, "Hint": true, "Description": true,
	"Badge": true, "Shortcut": true, "Icon": true,
	"Leading": true, "Trailing": true,
	"Variant": true, "Primary": true, "Secondary": true,
	"Ghost": true, "Destructive": true, "Link": true,
	"Active": true, "Selected": true, "Checked": true, "Loading": true,
	"Step": true, "Min": true, "Max": true, "Range": true,
	"Cursor": true, "OnTap": true, "OnHover": true, "OnChange": true,
	"OnSubmit": true, "OnClick": true, "OnSelect": true,
	"Title": true, "Confirm": true, "Cancel": true,
	"Footer": true, "Header": true, "Toolbar": true,
	"Columns": true, "Rows": true, "Empty": true,
	"Tooltip": true, "Help": true, "Error": true,
	"Side": true, "Offset": true, "RowHeight": true,
}

// Terminal imperative methods that legitimately appear as expression statements
// even at the end of a fluent builder chain (e.g. ui.Toast(...).Show(u)).
var terminalImperativeMethods = map[string]bool{
	"Show": true, "Hide": true, "Dismiss": true, "Close": true, "Open": true,
	"Focus": true, "Blur": true, "Run": true, "Start": true, "Stop": true,
	"Play": true, "Pause": true, "Reset": true, "Clear": true, "Toggle": true,
	"Set": true, "Update": true, "Post": true, "Layout": true, "Paint": true,
	"ScrollTo": true, "Advance": true, "Present": true, "Deallocate": true,
}

var widgetConstructors = map[string]bool{
	"Box": true, "EmptyBox": true,
	"Text": true, "TextOf": true, "Textf": true, "RichText": true,
	"Row": true, "Column": true, "Stack": true, "Wrap": true, "Grid": true,
	"Scroll": true, "Align": true, "Center": true, "Padding": true,
	"Clip": true, "ClipPath": true, "ClipOval": true, "ClipRoundRect": true,
	"Contain": true, "AspectRatio": true, "Blur": true, "BackdropBlur": true,
	"Transform": true, "Mask": true, "Opacity": true,
	"Pointer": true, "Tap": true, "AutoFocus": true, "Shortcut": true,
	"Reveal": true, "Within": true, "SelectionArea": true, "Responsive": true,
	"Expanded": true, "Flexible": true, "Flex": true, "Shrinkable": true, "Spacer": true,
	"Image": true, "SVG": true, "Lines": true, "TextInput": true,
	"Each": true, "EachKeyed": true, "VirtualList": true,
	"Hug": true, "HugX": true, "HugY": true, "Fill": true, "FillX": true, "FillY": true, "If": true, "Measured": true,
}

var uiConstructors = map[string]bool{
	"Button": true, "ButtonWith": true, "Toggle": true,
	"Checkbox": true, "Switch": true, "Slider": true, "RadioGroup": true,
	"TextField": true, "TextArea": true, "NumberInput": true,
	"Select": true, "Combobox": true, "DatePicker": true, "DateRangePicker": true,
	"InputOTP": true, "Card": true, "Badge": true,
	"Caption": true, "CaptionOf": true, "Captionf": true, "Title": true, "Titlef": true,
	"Heading": true, "Headingf": true, "Mono": true, "Monof": true,
	"FormLabel": true, "Label": true, "Divider": true, "Progress": true,
	"Skeleton": true, "EmptyState": true, "Field": true, "FieldCard": true,
	"Popover": true, "PopoverWith": true, "Tooltip": true, "HoverCard": true,
	"Tabs": true, "Tab": true,
	"Menu": true, "MenuWith": true, "MenuItem": true, "MenuSeparator": true, "Submenu": true, "Menubar": true,
	"CommandPalette": true, "CommandItem": true,
	"Sidebar": true, "SidebarItem": true, "SidebarInset": true,
	"Accordion": true, "AccordionItem": true,
	"Table": true, "Col": true, "TextCol": true, "Column": true,
	"Dialog": true, "AlertDialog": true, "Sheet": true, "Drawer": true,
	"Toast": true, "Carousel": true, "CarouselContent": true, "CarouselItem": true,
	"ThemeSwitch": true, "Icon": true, "Avatar": true, "Alert": true,
	"Breadcrumb": true, "Pagination": true, "ScrollArea": true,
}

var gguiWidgetConstructors = map[string]bool{
	"Component": true,
	"Remount":   true,
	"Stable":    true, "Cached": true,
	"Provide": true, "WithEnv": true,
	"If": true, "View": true, "Custom": true, "Leaf": true,
}

func isFluentMethodName(name string) bool {
	if fluentWidgetMethods[name] {
		return true
	}
	if strings.HasPrefix(name, "Bind") && len(name) > 4 {
		r := rune(name[4])
		return unicode.IsUpper(r)
	}
	return false
}

type discardedWidgetWalker struct {
	fset             *token.FileSet
	info             *types.Info
	imports          fileImports
	diags            *[]diagnostic
	scopes           []map[string]builderInfo
	localFuncs       map[string]builderInfo
	localValueFluent map[string]map[string]bool // typeName -> methodName -> true
}

// checkDiscardedWidget flags expression statements whose fluent widget/entry
// builder result is discarded:
//   - Bare constructor call chains (e.g. widget.Box(x).Pad(16), widget.Text("hi").Bold()),
//   - Fluent setter calls on value-type widget/entry variables (e.g. b.Pad(16), item.Disabled(true)).
//
// In-place pointer-receiver fluent setters on already-stored variables (such as
// `*widget.BoxWidget` `.Width(...)`/`.Height(...)`) are NOT flagged.
func checkDiscardedWidget(fc *fileContext, diags *[]diagnostic) {
	w := &discardedWidgetWalker{
		fset:             fc.fset,
		info:             fc.info,
		imports:          fc.imports,
		diags:            diags,
		localFuncs:       make(map[string]builderInfo),
		localValueFluent: make(map[string]map[string]bool),
	}

	// Pass 1: discover same-file value-receiver fluent methods func (r T) M(...) T.
	for _, decl := range fc.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 || !fn.Name.IsExported() {
			continue
		}
		recvType := unwrapParens(fn.Recv.List[0].Type)
		if _, isPtr := recvType.(*ast.StarExpr); isPtr {
			continue
		}
		if fn.Type == nil || fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
			continue
		}
		retType := unwrapParens(fn.Type.Results.List[0].Type)
		if _, isPtr := retType.(*ast.StarExpr); isPtr {
			continue
		}
		recvBase := genericBaseName(recvType)
		retBase := genericBaseName(retType)
		if recvBase != "" && recvBase == retBase {
			if w.localValueFluent[recvBase] == nil {
				w.localValueFluent[recvBase] = make(map[string]bool)
			}
			w.localValueFluent[recvBase][fn.Name.Name] = true
		}
	}

	// Pass 2: discover same-file top-level functions returning builders.
	for _, decl := range fc.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil {
			continue
		}
		if fn.Type == nil || fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
			continue
		}
		info := w.typeExprToBuilderInfo(fn.Type.Results.List[0].Type)
		if info.kind != builderNone {
			w.localFuncs[fn.Name.Name] = info
		}
	}

	// Pass 3: collect package-scope vars and walk all function bodies.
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
			explicit := w.typeExprToBuilderInfo(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				info := explicit
				if info.kind == builderNone && i < len(vs.Values) {
					info = w.inferExpr(vs.Values[i])
				}
				w.define(name.Name, info)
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

func genericBaseName(expr ast.Expr) string {
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.IndexExpr:
		return genericBaseName(e.X)
	case *ast.IndexListExpr:
		return genericBaseName(e.X)
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	default:
		return ""
	}
}

func (w *discardedWidgetWalker) pushScope() {
	w.scopes = append(w.scopes, make(map[string]builderInfo))
}

func (w *discardedWidgetWalker) popScope() {
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *discardedWidgetWalker) define(name string, info builderInfo) {
	if name == "" || name == "_" {
		return
	}
	w.scopes[len(w.scopes)-1][name] = info
}

func (w *discardedWidgetWalker) lookup(name string) (builderInfo, bool) {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if info, ok := w.scopes[i][name]; ok {
			return info, true
		}
	}
	return builderInfo{}, false
}

func (w *discardedWidgetWalker) report(pos token.Pos, msg string) {
	*w.diags = append(*w.diags, diagnostic{
		pos:   w.fset.Position(pos),
		check: "discardedwidget",
		msg:   msg,
	})
}

func (w *discardedWidgetWalker) typeExprToBuilderInfo(expr ast.Expr) builderInfo {
	if expr == nil {
		return builderInfo{}
	}
	if w.info != nil {
		if tv, ok := w.info.Types[expr]; ok && isValidType(tv.Type) {
			return builderInfoFromTypesType(tv.Type, w.localValueFluent)
		}
	}
	expr = unwrapParens(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		base := genericBaseName(star.X)
		return builderInfo{kind: builderPointer, typeName: base}
	}
	// Strip generic indices on value types like ui.ColumnEntry[Row].
	baseExpr := expr
	switch e := expr.(type) {
	case *ast.IndexExpr:
		baseExpr = unwrapParens(e.X)
	case *ast.IndexListExpr:
		baseExpr = unwrapParens(e.X)
	}
	switch t := baseExpr.(type) {
	case *ast.SelectorExpr:
		pkg, ok := unwrapParens(t.X).(*ast.Ident)
		if !ok {
			return builderInfo{}
		}
		name := t.Sel.Name
		if w.imports.widgetAliases[pkg.Name] && isWidgetBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
		if w.imports.uiAliases[pkg.Name] && isUIBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
	case *ast.Ident:
		name := t.Name
		if len(w.localValueFluent[name]) > 0 {
			return builderInfo{kind: builderValue, typeName: name}
		}
		if (w.imports.inWidget || w.imports.widgetDotImport) && isWidgetBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
		if (w.imports.inUI || w.imports.uiDotImport) && isUIBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
		if (w.imports.inWidget || w.imports.inUI || w.imports.inGGUI) && (strings.HasSuffix(name, "Widget") || strings.HasSuffix(name, "Entry")) {
			return builderInfo{kind: builderValue, typeName: name}
		}
	}
	return builderInfo{}
}

func builderInfoFromTypesType(t types.Type, localFluent map[string]map[string]bool) builderInfo {
	pkgPath, name, isPtr, _, ok := namedTypeInfo(t)
	if !ok {
		if isPointerType(t) {
			return builderInfo{kind: builderPointer}
		}
		return builderInfo{}
	}
	if isPtr {
		return builderInfo{kind: builderPointer, typeName: name}
	}
	switch pkgPath {
	case pkgPathWidget:
		if isWidgetBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
	case pkgPathUI:
		if isUIBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
	case pkgPathGGUI:
		if isWidgetBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
	}
	if len(localFluent[name]) > 0 {
		return builderInfo{kind: builderValue, typeName: name}
	}
	return builderInfo{}
}

func isWidgetBuilderTypeName(name string) bool {
	if strings.HasSuffix(name, "Widget") || strings.HasSuffix(name, "Spec") || strings.HasSuffix(name, "Builder") {
		return true
	}
	return widgetConstructors[name]
}

func isUIBuilderTypeName(name string) bool {
	if strings.HasSuffix(name, "Widget") || strings.HasSuffix(name, "Entry") || strings.HasSuffix(name, "Builder") {
		return true
	}
	return uiConstructors[name]
}

func (w *discardedWidgetWalker) isKnownPackageIdent(name string) bool {
	if _, isVar := w.lookup(name); isVar {
		return false
	}
	if _, ok := w.imports.importPaths[name]; ok {
		return true
	}
	return w.imports.widgetAliases[name] || w.imports.uiAliases[name] || w.imports.gguiAliases[name]
}

func isKnownGGUIConstructor(pkgPath, name string) bool {
	switch pkgPath {
	case pkgPathWidget:
		return widgetConstructors[name]
	case pkgPathUI:
		return uiConstructors[name]
	case pkgPathGGUI:
		return gguiWidgetConstructors[name]
	default:
		return false
	}
}

// matchConstructor reports whether call is a known ggui/widget/ui builder
// constructor call, returning its display name and whether it returns a value
// or pointer builder.
func (w *discardedWidgetWalker) matchConstructor(call *ast.CallExpr) (displayName string, info builderInfo, ok bool) {
	if w.info != nil {
		if pkgPath, fnName, _, resolved := resolveCallFunc(w.info, call); resolved {
			if !isKnownGGUIConstructor(pkgPath, fnName) {
				// Resolved by go/types to a function outside ggui/widget/ui (or
				// not a known widget constructor): do not fall back to AST.
				return "", builderInfo{}, false
			}
			disp := formatCallDisplayName(call, fnName)
			retInfo := builderInfo{kind: builderValue, typeName: fnName}
			if retT := w.info.TypeOf(call); isValidType(retT) {
				if isPointerType(retT) {
					retInfo.kind = builderPointer
				}
				if _, tn, _, _, ok := namedTypeInfo(retT); ok && tn != "" {
					retInfo.typeName = tn
				}
			}
			return disp, retInfo, true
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
		isKnown := (w.imports.inWidget || w.imports.widgetDotImport) && widgetConstructors[name] ||
			(w.imports.inUI || w.imports.uiDotImport) && uiConstructors[name] ||
			(w.imports.inGGUI || w.imports.gguiDotImport) && gguiWidgetConstructors[name]

		if local, found := w.localFuncs[name]; found {
			return name, local, isKnown
		}
		if isKnown {
			return name, builderInfo{kind: builderValue, typeName: name}, true
		}
		return "", builderInfo{}, false

	case *ast.SelectorExpr:
		pkgID, isID := unwrapParens(f.X).(*ast.Ident)
		if !isID || !w.isKnownPackageIdent(pkgID.Name) {
			return "", builderInfo{}, false
		}
		pkg := pkgID.Name
		name := f.Sel.Name
		isKnown := (w.imports.widgetAliases[pkg] && widgetConstructors[name]) ||
			(w.imports.uiAliases[pkg] && uiConstructors[name]) ||
			(w.imports.gguiAliases[pkg] && gguiWidgetConstructors[name])
		if isKnown {
			return pkg + "." + name, builderInfo{kind: builderValue, typeName: name}, true
		}
	}
	return "", builderInfo{}, false
}

func formatCallDisplayName(call *ast.CallExpr, fnName string) string {
	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = unwrapParens(f.X)
	case *ast.IndexListExpr:
		fun = unwrapParens(f.X)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if id, ok := unwrapParens(sel.X).(*ast.Ident); ok {
			return id.Name + "." + sel.Sel.Name
		}
	}
	return fnName
}

// unwindCallChain splits `root.M1(...).M2(...)` into `root` and `["M1", "M2"]`.
// Package-qualified calls like `widget.Box(x)` stay intact as `root` with no methods.
func (w *discardedWidgetWalker) unwindCallChain(call *ast.CallExpr) (root ast.Expr, methods []string) {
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

func (w *discardedWidgetWalker) inferExpr(expr ast.Expr) builderInfo {
	if expr == nil {
		return builderInfo{}
	}
	if w.info != nil {
		if t := w.info.TypeOf(expr); isValidType(t) {
			return builderInfoFromTypesType(t, w.localValueFluent)
		}
	}
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.Ident:
		if info, ok := w.lookup(e.Name); ok {
			return info
		}
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return builderInfo{kind: builderPointer}
		}
	case *ast.CompositeLit:
		if e.Type != nil {
			return w.typeExprToBuilderInfo(e.Type)
		}
	case *ast.CallExpr:
		root, methods := w.unwindCallChain(e)
		var base builderInfo
		if rootCall, ok := unwrapParens(root).(*ast.CallExpr); ok {
			if _, info, matched := w.matchConstructor(rootCall); matched {
				base = info
			} else if id, ok := unwrapParens(rootCall.Fun).(*ast.Ident); ok {
				if local, found := w.localFuncs[id.Name]; found {
					base = local
				}
			} else if _, info, _ := w.matchConstructor(rootCall); info.kind != builderNone {
				base = info
			}
		} else {
			base = w.inferExpr(root)
		}
		if base.kind == builderNone {
			return builderInfo{}
		}
		if len(methods) > 0 && terminalImperativeMethods[methods[len(methods)-1]] {
			return builderInfo{}
		}
		return base
	}
	return builderInfo{}
}

func (w *discardedWidgetWalker) isLocalFluentMethod(typeName, method string) bool {
	if typeName == "" {
		return false
	}
	return w.localValueFluent[typeName][method]
}

func outerCallSelector(call *ast.CallExpr) *ast.SelectorExpr {
	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = unwrapParens(f.X)
	case *ast.IndexListExpr:
		fun = unwrapParens(f.X)
	}
	sel, _ := fun.(*ast.SelectorExpr)
	return sel
}

func (w *discardedWidgetWalker) checkExprStmt(s *ast.ExprStmt) {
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

	// Allow imperative terminal methods such as ui.Toast(...).Show(u).
	if len(methods) > 0 && terminalImperativeMethods[methods[len(methods)-1]] {
		return
	}

	// Case 1: Bare widget/entry constructor call or fluent chain whose result is completely discarded.
	if rootCall, ok := unwrapParens(root).(*ast.CallExpr); ok {
		if ctorName, _, isCtor := w.matchConstructor(rootCall); isCtor {
			if len(methods) == 0 {
				w.report(call.Pos(), fmt.Sprintf("result of widget builder %s(...) is discarded", ctorName))
			} else {
				last := methods[len(methods)-1]
				w.report(call.Pos(), fmt.Sprintf("result of fluent widget call %s(...).%s(...) is discarded; assign, return, or pass it to a container", ctorName, last))
			}
			return
		}
	}

	// Case 2: Fluent method call on a value-type widget/entry variable or composite literal.
	if len(methods) == 0 {
		return
	}
	lastMethod := methods[len(methods)-1]

	// Authoritative go/types path when receiver type is resolved.
	if w.info != nil {
		if lastSel := outerCallSelector(call); lastSel != nil {
			if recvT := w.info.TypeOf(lastSel.X); isValidType(recvT) {
				// Pointer receivers mutate in place (e.g. *widget.BoxWidget).
				if isPointerType(recvT) {
					return
				}
				// If the method itself has a pointer receiver (Go auto-took &x)
				// or does not return a single non-pointer value, do not flag.
				if sel := w.info.Selections[lastSel]; sel != nil {
					if fnObj, isFn := sel.Obj().(*types.Func); isFn {
						if sig, isSig := fnObj.Type().(*types.Signature); isSig {
							if sig.Recv() != nil && isPointerType(sig.Recv().Type()) {
								return
							}
							if sig.Results().Len() != 1 || isPointerType(sig.Results().At(0).Type()) {
								return
							}
						}
					}
				}
				info := builderInfoFromTypesType(recvT, w.localValueFluent)
				if info.kind == builderValue && (isFluentMethodName(lastMethod) || w.isLocalFluentMethod(info.typeName, lastMethod)) {
					w.report(call.Pos(), fmt.Sprintf("result of fluent widget call .%s(...) is discarded; assign the returned value (e.g. w = w.%s(...))", lastMethod, lastMethod))
				}
				return
			}
		}
	}

	// AST fallback when go/types could not resolve the receiver type.
	info := w.inferExpr(root)
	if info.kind != builderValue {
		return
	}
	if isFluentMethodName(lastMethod) || w.isLocalFluentMethod(info.typeName, lastMethod) {
		w.report(call.Pos(), fmt.Sprintf("result of fluent widget call .%s(...) is discarded; assign the returned value (e.g. w = w.%s(...))", lastMethod, lastMethod))
	}
}

func (w *discardedWidgetWalker) walkFunc(recv *ast.FieldList, ft *ast.FuncType, body *ast.BlockStmt) {
	w.pushScope()
	bindFields := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			info := w.typeExprToBuilderInfo(field.Type)
			for _, name := range field.Names {
				w.define(name.Name, info)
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

func (w *discardedWidgetWalker) walkStmt(stmt ast.Stmt) {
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
			explicit := w.typeExprToBuilderInfo(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				info := explicit
				if info.kind == builderNone && i < len(vs.Values) {
					info = w.inferExpr(vs.Values[i])
				}
				w.define(name.Name, info)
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
				var info builderInfo
				if len(s.Lhs) == len(s.Rhs) {
					info = w.inferExpr(s.Rhs[i])
				}
				w.define(id.Name, info)
			}
		} else {
			for i, lhs := range s.Lhs {
				w.walkExpr(lhs)
				if len(s.Lhs) == len(s.Rhs) {
					if id, ok := unwrapParens(lhs).(*ast.Ident); ok && id.Name != "_" {
						inferred := w.inferExpr(s.Rhs[i])
						if inferred.kind != builderNone {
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
				w.define(id.Name, builderInfo{})
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				w.define(id.Name, builderInfo{})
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
					w.define(id.Name, builderInfo{})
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

func (w *discardedWidgetWalker) updateVar(name string, info builderInfo) {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if _, ok := w.scopes[i][name]; ok {
			w.scopes[i][name] = info
			return
		}
	}
}

func (w *discardedWidgetWalker) walkExpr(expr ast.Expr) {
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
