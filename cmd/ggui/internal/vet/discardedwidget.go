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

// Known widget/entry fluent setter method names for untyped AST fallback.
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

// widgetConstructors lists exported widget constructors in github.com/ironpark/ggui/widget
// used for untyped AST fallback when go/types cannot resolve imports.
var widgetConstructors = map[string]bool{
	"Align": true, "AnimatedBox": true, "AnimatedImage": true, "AspectRatio": true,
	"AsyncImage": true, "AutoFocus": true, "AutoHideScrollControls": true,
	"BackdropBlur": true, "Blur": true, "Box": true, "Center": true,
	"ClipOval": true, "ClipPath": true, "ClipRoundRect": true,
	"Column": true, "Contain": true, "DragSource": true, "DropZone": true,
	"Each": true, "EachKeyed": true, "EmptyBox": true, "Expanded": true,
	"FadeEdges": true, "Fill": true, "FillX": true, "FillY": true,
	"Flex": true, "Flexible": true, "Focus": true, "Grid": true,
	"Hug": true, "HugX": true, "HugY": true, "Image": true,
	"Lines": true, "LinesKeyed": true, "List": true, "Mask": true,
	"Measured": true, "Opacity": true, "Padding": true, "Pointer": true,
	"PopIn": true, "Popup": true, "Presence": true, "ReorderHandle": true,
	"Reorderable": true, "Responsive": true, "Reveal": true, "RichText": true,
	"Row": true, "SVG": true, "Scroll": true, "SelectionArea": true,
	"Semantics": true, "Shortcut": true, "Shrinkable": true, "Spacer": true,
	"Stack": true, "Sticky": true, "Styled": true, "Switcher": true,
	"Tap": true, "Text": true, "TextInput": true, "TextOf": true,
	"Textf": true, "Transform": true, "Transition": true, "VirtualList": true,
	"Within": true, "Wrap": true,
}

// uiConstructors lists exported widget, overlay, and entry constructors in
// github.com/ironpark/ggui/ui used for untyped AST fallback.
var uiConstructors = map[string]bool{
	"Accordion": true, "AccordionItem": true, "Alert": true, "AlertDialog": true,
	"AppMenubar": true, "Avatar": true, "AvatarGroup": true, "Badge": true,
	"BareTextInput": true, "BindStrings": true, "Breadcrumb": true,
	"Button": true, "ButtonGroup": true, "ButtonGroupSeparator": true,
	"ButtonGroupText": true, "ButtonGroupTextWith": true, "ButtonWith": true,
	"Calendar": true, "CalendarMultiple": true, "CalendarRange": true,
	"Caption": true, "CaptionOf": true, "Captionf": true,
	"Card": true, "CardContent": true, "CardFooter": true, "CardHeader": true, "CardMedia": true,
	"Carousel": true, "CarouselContent": true, "CarouselItem": true,
	"CarouselNext": true, "CarouselPrevious": true,
	"Checkbox": true, "Chip": true, "CodeBlock": true, "CodeBlockOf": true,
	"Col": true, "Collapsible": true, "CollapsibleWith": true, "Column": true,
	"Combobox": true, "ComboboxMultiple": true,
	"Command": true, "CommandDialog": true, "CommandItem": true, "CommandSeparator": true,
	"ContextMenu": true, "ContextMenuAt": true, "ContextMenuFunc": true,
	"Crumb": true, "DataTable": true, "DatePicker": true, "DateRangePicker": true,
	"Dialog": true, "Divider": true, "Drawer": true, "EditorTab": true, "EmptyState": true,
	"Field": true, "FieldCard": true, "FieldContent": true, "FieldDescription": true,
	"FieldGroup": true, "FieldSeparator": true, "FieldSet": true, "FieldTitle": true,
	"FormLabel": true, "GroupTextInput": true,
	"Heading": true, "HeadingOf": true, "Headingf": true, "HoverCard": true,
	"Icon": true, "IconFromSpec": true, "InputGroup": true, "InputOTP": true,
	"Item": true, "ItemGroup": true, "ItemSeparator": true,
	"Kbd": true, "KbdGroup": true, "ListBox": true, "Markdown": true, "MarkdownPage": true,
	"Menu": true, "MenuCheck": true, "MenuItem": true, "MenuLabel": true,
	"MenuRadio": true, "MenuRadioGroup": true, "MenuSeparator": true, "MenuSlider": true, "MenuWith": true,
	"Menubar": true, "Mono": true, "MonoOf": true, "Monof": true,
	"NativeContextMenu": true, "NativeContextMenuAt": true, "NativeContextMenuFunc": true,
	"NativeSelect": true, "NavigationMenu": true, "NavigationMenuItem": true,
	"NavigationMenuLink": true, "NavigationMenuLinkWith": true,
	"NumberInput": true, "OverflowTooltip": true, "Pagination": true, "Pill": true,
	"Popover": true, "PopoverWith": true, "Progress": true, "ProgressRing": true,
	"ProvideStrings": true, "Radio": true, "RadioGroup": true, "Radios": true,
	"RangeSlider": true, "Resizable": true, "Select": true, "Sheet": true,
	"ShortcutInput": true, "Sidebar": true, "SidebarCustom": true, "SidebarInset": true,
	"SidebarItem": true, "SidebarSection": true, "SidebarSeparator": true,
	"SidebarSkeleton": true, "SidebarTrigger": true, "Skeleton": true,
	"Slider": true, "Spinner": true, "Submenu": true, "Switch": true,
	"Tab": true, "TabGroup": true, "Table": true, "Tabs": true,
	"TextArea": true, "TextCol": true, "TextField": true,
	"ThemeMode": true, "ThemeSwitch": true,
	"Title": true, "TitleOf": true, "Titlef": true, "Toast": true,
	"Toggle": true, "ToggleGroup": true, "ToggleGroupMultiple": true, "ToggleWith": true,
	"Tooltip": true, "TooltipText": true, "Tree": true,
	"Washed": true, "WithLinkMenu": true,
}

// gguiWidgetConstructors lists exported widget constructors in github.com/ironpark/ggui
// used for untyped AST fallback.
var gguiWidgetConstructors = map[string]bool{
	"Await":          true,
	"Cached":         true,
	"Component":      true,
	"Custom":         true,
	"Directionality": true,
	"Empty":          true,
	"FromFuncs":      true,
	"If":             true,
	"Inert":          true,
	"Leaf":           true,
	"Native":         true,
	"Provide":        true,
	"Reactive":       true,
	"Remount":        true,
	"Stable":         true,
	"TextureView":    true,
	"View":           true,
	"ViewOf":         true,
	"WebView":        true,
	"WithEnv":        true,
	"WithRole":       true,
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

func isWidgetPackagePath(pkgPath string) bool {
	if pkgPath == pkgPathGGUI || pkgPath == pkgPathWidget || pkgPath == pkgPathUI {
		return true
	}
	return strings.HasPrefix(pkgPath, pkgPathUI+"/") && pkgPath != pkgPathTheme
}

type discardedWidgetWalker struct {
	fset             *token.FileSet
	info             *types.Info
	imports          fileImports
	diags            *[]diagnostic
	walker           scopedWalker[builderInfo]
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

	// Pass 3: walk package-level declarations and function bodies with lexical scoping.
	w.walker = scopedWalker[builderInfo]{
		bindType:   w.typeExprToBuilderInfo,
		inferExpr:  w.inferExpr,
		isZero:     func(v builderInfo) bool { return v.kind == builderNone },
		onExprStmt: w.checkExprStmt,
		updateAssign: func(name string, rhs ast.Expr) {
			inferred := w.inferExpr(rhs)
			if inferred.kind != builderNone {
				w.walker.scopes.update(name, inferred)
			}
		},
	}
	w.walker.walkFile(fc.file)
}

func (w *discardedWidgetWalker) report(pos token.Pos, msg string) {
	*w.diags = append(*w.diags, diagnostic{
		pos:   w.fset.Position(pos),
		check: "discardedwidget",
		msg:   msg,
	})
}

func (w *discardedWidgetWalker) isPkgIdent(name string) bool {
	return isKnownPackageIdent(w.imports, func(n string) bool {
		_, ok := w.walker.scopes.lookup(n)
		return ok
	}, name)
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
	baseExpr := stripIndexExpr(expr)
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
		if (w.imports.inWidget || w.imports.inUI || w.imports.inGGUI) && (strings.HasSuffix(name, "Widget") || strings.HasSuffix(name, "Entry") || strings.HasSuffix(name, "Overlay")) {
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
	switch {
	case pkgPath == pkgPathWidget:
		if isGGUIWidgetType(t) || hasValueFluentMethod(t) || isWidgetBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
	case pkgPath == pkgPathUI || (strings.HasPrefix(pkgPath, pkgPathUI+"/") && pkgPath != pkgPathTheme):
		if isGGUIWidgetType(t) || isGGUIOverlayType(t) || hasValueFluentMethod(t) || isUIBuilderTypeName(name) {
			return builderInfo{kind: builderValue, typeName: name}
		}
	case pkgPath == pkgPathGGUI:
		if isGGUIWidgetType(t) || isGGUIOverlayType(t) || isWidgetBuilderTypeName(name) {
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
	if strings.HasSuffix(name, "Widget") || strings.HasSuffix(name, "Entry") || strings.HasSuffix(name, "Overlay") || strings.HasSuffix(name, "Builder") {
		return true
	}
	return uiConstructors[name]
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

// matchConstructor reports whether call is a ggui/widget/ui builder constructor
// call, returning its display name and whether it returns a value or pointer
// builder. When go/types resolves the call, classification is derived directly
// from the resolved return type/interfaces rather than gating on allowlists.
func (w *discardedWidgetWalker) matchConstructor(call *ast.CallExpr) (displayName string, info builderInfo, ok bool) {
	if w.info != nil {
		if pkgPath, fnName, fnObj, resolved := resolveCallFunc(w.info, call); resolved {
			if !isWidgetPackagePath(pkgPath) || !fnObj.Exported() {
				return "", builderInfo{}, false
			}
			sig, _ := fnObj.Type().(*types.Signature)
			if sig != nil && (sig.Recv() != nil || sig.Results().Len() != 1) {
				return "", builderInfo{}, false
			}
			retT := w.info.TypeOf(call)
			// Skip in-place pointer mutator helpers like func style(b *BoxWidget) *BoxWidget.
			if sig != nil && isValidType(retT) && isPointerType(retT) && sig.Params().Len() > 0 && types.Identical(sig.Params().At(0).Type(), retT) {
				return "", builderInfo{}, false
			}
			matched := false
			if isValidType(retT) {
				if isGGUIWidgetType(retT) || isGGUIOverlayType(retT) {
					matched = true
				} else if (pkgPath == pkgPathUI || strings.HasPrefix(pkgPath, pkgPathUI+"/")) && hasValueFluentMethod(retT) {
					matched = true
				}
			}
			if !matched && isKnownGGUIConstructor(pkgPath, fnName) {
				matched = true
			}
			if !matched {
				return "", builderInfo{}, false
			}
			disp := formatCallDisplayName(call, fnName)
			retInfo := builderInfo{kind: builderValue, typeName: fnName}
			if isValidType(retT) {
				if isPointerType(retT) {
					retInfo.kind = builderPointer
				}
				if _, tn, _, _, namedOK := namedTypeInfo(retT); namedOK && tn != "" {
					retInfo.typeName = tn
				}
			}
			return disp, retInfo, true
		}
	}

	fun := stripIndexExpr(call.Fun)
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
		if !isID || !w.isPkgIdent(pkgID.Name) {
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
	if sel, ok := stripIndexExpr(call.Fun).(*ast.SelectorExpr); ok {
		if id, ok := unwrapParens(sel.X).(*ast.Ident); ok {
			return id.Name + "." + sel.Sel.Name
		}
	}
	return fnName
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
		if info, ok := w.walker.scopes.lookup(e.Name); ok {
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
		root, methods := unwindCallChain(e, w.isPkgIdent)
		var base builderInfo
		if rootCall, ok := unwrapParens(root).(*ast.CallExpr); ok {
			if _, info, matched := w.matchConstructor(rootCall); matched {
				base = info
			} else if id, ok := stripIndexExpr(rootCall.Fun).(*ast.Ident); ok {
				if local, found := w.localFuncs[id.Name]; found {
					base = local
				}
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

	root, methods := unwindCallChain(call, w.isPkgIdent)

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
				// Inspect the resolved method signature: value-receiver methods
				// returning the same value type on widget/ui/ggui-widget types
				// are always immutable fluent setters.
				sameValueFluent := false
				if sel := w.info.Selections[lastSel]; sel != nil {
					if fnObj, isFn := sel.Obj().(*types.Func); isFn {
						if sig, isSig := fnObj.Type().(*types.Signature); isSig {
							if sig.Recv() != nil && isPointerType(sig.Recv().Type()) {
								return
							}
							if sig.Results().Len() != 1 || isPointerType(sig.Results().At(0).Type()) {
								return
							}
							sameValueFluent = sameNamedValueType(recvT, sig.Results().At(0).Type())
						}
					}
				}
				info := builderInfoFromTypesType(recvT, w.localValueFluent)
				if info.kind == builderValue && (sameValueFluent || isFluentMethodName(lastMethod) || w.isLocalFluentMethod(info.typeName, lastMethod)) {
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
