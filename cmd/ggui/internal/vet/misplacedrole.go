package vet

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// flowRoleConstructors are widget constructors that attach a Flow layout role
// (FlexData) and are only valid inside Row or Column (directly or via
// transparent proxies).
var flowRoleConstructors = map[string]bool{
	"Expanded":   true,
	"Flexible":   true,
	"Flex":       true,
	"Shrinkable": true,
	"Spacer":     true,
}

type childArgSpec uint8

const (
	childArgNone       childArgSpec = iota
	childArgAll                     // all args are children (Box, Stack, Wrap, Card)
	childArgFirst                   // arg 0 is child (Padding, Scroll, Align, Center, ...)
	childArgSecond                  // arg 1 is child (AspectRatio, Reveal, ...)
	childArgFromSecond              // args[1:] are children (Grid, If, Responsive)
	childArgFirstTwo                // args[0..1] are children (Popover, HoverCard, Mask, Sticky, Popup)
	childArgLast                    // last arg is child (Provide, WithEnv, With, Override)
)

// nonFlowWidgetContainers maps widget package non-Flow container constructors
// to which argument positions accept child widgets (for untyped AST fallback).
// Transparent ProxyWidget wrappers (ClipRoundRect, ClipPath, ClipOval, Blur,
// BackdropBlur, Transform, Styled, Shortcut, Focus, AutoFocus, FadeEdges,
// Semantics, Pointer, Tap, Opacity, Transition, PopIn, Hug*, Fill*, Measured)
// are NOT listed here.
var nonFlowWidgetContainers = map[string]childArgSpec{
	"Align":         childArgFirst,
	"AnimatedBox":   childArgAll,
	"AspectRatio":   childArgSecond,
	"Box":           childArgAll,
	"Center":        childArgFirst,
	"Contain":       childArgFirst,
	"DragSource":    childArgFirst,
	"DropZone":      childArgFirst,
	"Grid":          childArgFromSecond,
	"Mask":          childArgFirstTwo,
	"Padding":       childArgFirst,
	"Popup":         childArgFirstTwo,
	"ReorderHandle": childArgFirst,
	"Responsive":    childArgFromSecond,
	"Reveal":        childArgSecond,
	"Scroll":        childArgFirst,
	"SelectionArea": childArgFirst,
	"Stack":         childArgAll,
	"Sticky":        childArgFirstTwo,
	"Within":        childArgFirst,
	"Wrap":          childArgAll,
}

// nonFlowUIContainers maps ui package non-Flow container constructors to which
// argument positions accept child widgets.
var nonFlowUIContainers = map[string]childArgSpec{
	"Card":        childArgAll,
	"CardContent": childArgFirst,
	"CardMedia":   childArgFirst,
	"HoverCard":   childArgFirstTwo,
	"Popover":     childArgFirstTwo,
	"PopoverWith": childArgFirstTwo,
	"Tooltip":     childArgFirst,
	"TooltipText": childArgFirst,
	"Washed":      childArgFirst,
}

// nonFlowStackMethods are methods on widget.StackWidget (e.g.
// Stack(base).Over(x).Under(y)) that place a child into a non-Flow container.
var nonFlowStackMethods = map[string]childArgSpec{
	"Over":  childArgFirst,
	"Under": childArgFirst,
}

// Per-package transparent ProxyWidget constructor fallback maps (used when
// go/types cannot resolve the return type to check ggui.ProxyWidget).
var transparentGGUIProxies = map[string]childArgSpec{
	"Await":          childArgNone,
	"Cached":         childArgFirst,
	"Component":      childArgFirst,
	"Directionality": childArgLast,
	"If":             childArgFromSecond,
	"Inert":          childArgFirst,
	"Provide":        childArgLast,
	"Reactive":       childArgFirst,
	"Remount":        childArgSecond,
	"Stable":         childArgAll,
	"WithEnv":        childArgLast,
	"WithRole":       childArgLast,
}

var transparentWidgetProxies = map[string]childArgSpec{
	"AutoFocus":     childArgFirst,
	"BackdropBlur":  childArgFirst,
	"Blur":          childArgFirst,
	"ClipOval":      childArgFirst,
	"ClipPath":      childArgFirst,
	"ClipRoundRect": childArgFirst,
	"FadeEdges":     childArgFirst,
	"Fill":          childArgFirst,
	"FillX":         childArgFirst,
	"FillY":         childArgFirst,
	"Focus":         childArgFirst,
	"Hug":           childArgFirst,
	"HugX":          childArgFirst,
	"HugY":          childArgFirst,
	"Measured":      childArgFirst,
	"Opacity":       childArgFirst,
	"Pointer":       childArgFirst,
	"PopIn":         childArgFirst,
	"Presence":      childArgSecond,
	"Semantics":     childArgFirst,
	"Shortcut":      childArgFirst,
	"Styled":        childArgFirst,
	"Tap":           childArgFirst,
	"Transform":     childArgFirst,
	"Transition":    childArgFirst,
}

var transparentThemeProxies = map[string]childArgSpec{
	"Override":      childArgLast,
	"Provide":       childArgLast,
	"ProvideStatic": childArgLast,
	"With":          childArgLast,
}

var transparentI18nProxies = map[string]childArgSpec{
	"Provide": childArgLast,
}

var transparentUIProxies = map[string]childArgSpec{
	"BindStrings":    childArgLast,
	"ProvideStrings": childArgLast,
}

// transparentProxyMethods are chained methods on transparent proxies
// (e.g. If(cond, a).ElseIf(cond2, b).Else(c), Await(r).Pending(a).Then(b).Catch(c)).
var transparentProxyMethods = map[string]childArgSpec{
	"ElseIf":  childArgSecond,
	"Else":    childArgFirst,
	"Pending": childArgFirst,
	"Then":    childArgFirst,
	"Catch":   childArgFirst,
}

type roleVarInfo struct {
	flowRole string // e.g. "Expanded", "FlexItem", or "" if not a flow role / proxy-wrapped role
	isStack  bool   // true if variable holds *widget.StackWidget / widget.StackWidget
}

type misplacedRoleChecker struct {
	fset    *token.FileSet
	info    *types.Info
	imports fileImports
	diags   *[]diagnostic
	walker  scopedWalker[roleVarInfo]
}

// checkMisplacedRole flags Expanded, Flexible, Flex, Shrinkable, and Spacer
// (directly, via transparent ProxyWidget wrappers, or via local FlexItem
// variable bindings) placed inside non-Flow containers (Box, Stack, Stack.Over,
// Stack.Under, Wrap, Grid, Scroll, Align, Center, Padding, Card, Popover,
// Tooltip, etc.) instead of Row or Column.
func checkMisplacedRole(fc *fileContext, diags *[]diagnostic) {
	c := &misplacedRoleChecker{
		fset:    fc.fset,
		info:    fc.info,
		imports: fc.imports,
		diags:   diags,
	}
	c.walker = scopedWalker[roleVarInfo]{
		bindType:  c.typeExprRoleInfo,
		inferExpr: c.inferRoleInfo,
		isZero:    func(ri roleVarInfo) bool { return ri.flowRole == "" && !ri.isStack },
		updateAssign: func(name string, rhs ast.Expr) {
			c.walker.scopes.update(name, c.inferRoleInfo(rhs))
		},
		onCallExpr: func(call *ast.CallExpr) {
			if containerName, childArgs := c.matchNonFlowContainer(call); containerName != "" {
				for _, arg := range childArgs {
					c.inspectProxyChild(arg, containerName)
				}
			}
		},
	}
	c.walker.walkFile(fc.file)
}

func (c *misplacedRoleChecker) typeExprRoleInfo(expr ast.Expr) roleVarInfo {
	if expr == nil {
		return roleVarInfo{}
	}
	if c.info != nil {
		if tv, ok := c.info.Types[expr]; ok && isValidType(tv.Type) {
			return roleInfoFromTypesType(tv.Type)
		}
	}
	expr = unwrapParens(expr)
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = unwrapParens(star.X)
	}
	switch t := expr.(type) {
	case *ast.Ident:
		if c.imports.inWidget || c.imports.widgetDotImport {
			switch t.Name {
			case "FlexItem":
				return roleVarInfo{flowRole: "FlexItem"}
			case "StackWidget":
				return roleVarInfo{isStack: true}
			}
		}
	case *ast.SelectorExpr:
		if pkg, ok := unwrapParens(t.X).(*ast.Ident); ok && c.imports.widgetAliases[pkg.Name] {
			switch t.Sel.Name {
			case "FlexItem":
				return roleVarInfo{flowRole: "FlexItem"}
			case "StackWidget":
				return roleVarInfo{isStack: true}
			}
		}
	}
	return roleVarInfo{}
}

func roleInfoFromTypesType(t types.Type) roleVarInfo {
	pkgPath, name, _, _, ok := namedTypeInfo(t)
	if !ok || pkgPath != pkgPathWidget {
		return roleVarInfo{}
	}
	switch name {
	case "FlexItem":
		return roleVarInfo{flowRole: "FlexItem"}
	case "StackWidget":
		return roleVarInfo{isStack: true}
	}
	return roleVarInfo{}
}

// inferRoleInfo determines whether expr directly constructs/holds a FlexItem
// (or a transparent-proxy chain wrapping one) or a StackWidget.
func (c *misplacedRoleChecker) inferRoleInfo(expr ast.Expr) roleVarInfo {
	if expr == nil {
		return roleVarInfo{}
	}
	expr = unwrapParens(expr)
	var ri roleVarInfo
	if c.info != nil {
		if t := c.info.TypeOf(expr); isValidType(t) {
			ri = roleInfoFromTypesType(t)
		}
	}

	switch e := expr.(type) {
	case *ast.Ident:
		if local, ok := c.walker.scopes.lookup(e.Name); ok {
			if ri.flowRole == "" {
				ri.flowRole = local.flowRole
			}
			if !ri.isStack {
				ri.isStack = local.isStack
			}
		}
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return c.inferRoleInfo(e.X)
		}
	case *ast.CompositeLit:
		if e.Type != nil {
			ti := c.typeExprRoleInfo(e.Type)
			if ri.flowRole == "" {
				ri.flowRole = ti.flowRole
			}
			if !ri.isStack {
				ri.isStack = ti.isStack
			}
		}
	case *ast.CallExpr:
		if role := c.matchFlowRole(e); role != "" {
			ri.flowRole = role
			return ri
		}
		if c.isStackExpr(e) {
			ri.isStack = true
			return ri
		}
		if ri.flowRole == "" {
			if role := c.findFlowRoleInProxyExpr(e); role != "" {
				ri.flowRole = role
			}
		}
	}
	return ri
}

// findFlowRoleInProxyExpr returns the first flow role name found inside expr
// through transparent proxy wrappers or local variable bindings, or "".
func (c *misplacedRoleChecker) findFlowRoleInProxyExpr(expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.Ident:
		if local, ok := c.walker.scopes.lookup(e.Name); ok && local.flowRole != "" {
			return local.flowRole
		}
		if c.info != nil {
			if t := c.info.TypeOf(e); isValidType(t) {
				if ri := roleInfoFromTypesType(t); ri.flowRole != "" {
					return ri.flowRole
				}
			}
		}
	case *ast.FuncLit:
		if e.Body == nil {
			return ""
		}
		var role string
		ast.Inspect(e.Body, func(n ast.Node) bool {
			if role != "" {
				return false
			}
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}
			ret, ok := n.(*ast.ReturnStmt)
			if !ok {
				return true
			}
			for _, res := range ret.Results {
				if r := c.findFlowRoleInProxyExpr(res); r != "" {
					role = r
					return false
				}
			}
			return false
		})
		return role
	case *ast.CallExpr:
		if role := c.matchFlowRole(e); role != "" {
			return role
		}
		if childArgs, recvExpr, ok := c.matchTransparentProxyCall(e); ok {
			if recvExpr != nil {
				if role := c.findFlowRoleInProxyExpr(recvExpr); role != "" {
					return role
				}
			}
			for _, childArg := range childArgs {
				if role := c.findFlowRoleInProxyExpr(childArg); role != "" {
					return role
				}
			}
			return ""
		}
		if sel := outerCallSelector(e); sel != nil {
			if spec, isProxyMethod := transparentProxyMethods[sel.Sel.Name]; isProxyMethod {
				if role := c.findFlowRoleInProxyExpr(sel.X); role != "" {
					return role
				}
				for _, childArg := range selectChildArgs(e.Args, spec) {
					if role := c.findFlowRoleInProxyExpr(childArg); role != "" {
						return role
					}
				}
				return ""
			}
			if c.isProxyOrRoleChain(sel.X) {
				return c.findFlowRoleInProxyExpr(sel.X)
			}
		}
	}
	return ""
}

func (c *misplacedRoleChecker) isStackExpr(expr ast.Expr) bool {
	if expr == nil {
		return false
	}
	if c.info != nil {
		if t := c.info.TypeOf(expr); isValidType(t) {
			pkgPath, name, _, _, ok := namedTypeInfo(t)
			return ok && pkgPath == pkgPathWidget && name == "StackWidget"
		}
	}
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.Ident:
		ri, ok := c.walker.scopes.lookup(e.Name)
		return ok && ri.isStack
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return c.isStackExpr(e.X)
		}
	case *ast.CompositeLit:
		return c.typeExprRoleInfo(e.Type).isStack
	case *ast.CallExpr:
		fun := unwrapParens(e.Fun)
		switch f := fun.(type) {
		case *ast.Ident:
			return (c.imports.inWidget || c.imports.widgetDotImport) && f.Name == "Stack"
		case *ast.SelectorExpr:
			if pkg, ok := unwrapParens(f.X).(*ast.Ident); ok && c.imports.widgetAliases[pkg.Name] && f.Sel.Name == "Stack" {
				return true
			}
			// Chained fluent call on StackWidget (e.g. widget.Stack(base).Over(a).Under(b)).
			return c.isStackExpr(f.X)
		}
	}
	return false
}

func isFlowContainerType(t types.Type) bool {
	pkgPath, name, _, _, ok := namedTypeInfo(t)
	return ok && pkgPath == pkgPathWidget && (name == "RowWidget" || name == "ColumnWidget")
}

func (c *misplacedRoleChecker) matchNonFlowContainer(call *ast.CallExpr) (string, []ast.Expr) {
	if c.info != nil {
		if pkgPath, fnName, fnObj, resolved := resolveCallFunc(c.info, call); resolved {
			sig, _ := fnObj.Type().(*types.Signature)
			switch pkgPath {
			case pkgPathWidget:
				if sig != nil && sig.Recv() != nil {
					if spec, ok := nonFlowStackMethods[fnName]; ok {
						if sel := outerCallSelector(call); sel != nil && c.isStackExpr(sel.X) {
							return "Stack." + fnName, selectChildArgs(call.Args, spec)
						}
					}
					return "", nil
				}
				// Type-driven detection for any concrete non-Flow, non-Proxy widget container.
				if retT := c.info.TypeOf(call); isValidType(retT) {
					_, isIface := types.Unalias(retT).Underlying().(*types.Interface)
					if !isIface && hasMethod(retT, "Layout") && hasMethod(retT, "Paint") &&
						!isGGUIProxyWidgetType(retT) && !isFlowContainerType(retT) &&
						roleInfoFromTypesType(retT).flowRole == "" {
						if args := widgetArgExprsFromSignature(sig, call, false); len(args) > 0 {
							return fnName, args
						}
					}
				}
				// Fallback for minimal test stubs where BoxWidget lacks Layout/Paint.
				if spec, ok := nonFlowWidgetContainers[fnName]; ok {
					return fnName, selectChildArgs(call.Args, spec)
				}
			case pkgPathUI:
				if spec, ok := nonFlowUIContainers[fnName]; ok {
					if sig != nil {
						if args := widgetArgExprsFromSignature(sig, call, false); len(args) > 0 {
							return fnName, args
						}
					}
					return fnName, selectChildArgs(call.Args, spec)
				}
			}
			return "", nil
		}
	}

	fun := stripIndexExpr(call.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		if c.imports.inWidget || c.imports.widgetDotImport {
			if spec, ok := nonFlowWidgetContainers[f.Name]; ok {
				return f.Name, selectChildArgs(call.Args, spec)
			}
		}
		if c.imports.inUI || c.imports.uiDotImport {
			if spec, ok := nonFlowUIContainers[f.Name]; ok {
				return f.Name, selectChildArgs(call.Args, spec)
			}
		}

	case *ast.SelectorExpr:
		name := f.Sel.Name
		if pkg, ok := unwrapParens(f.X).(*ast.Ident); ok {
			if c.imports.widgetAliases[pkg.Name] {
				if spec, ok := nonFlowWidgetContainers[name]; ok {
					return name, selectChildArgs(call.Args, spec)
				}
			}
			if c.imports.uiAliases[pkg.Name] {
				if spec, ok := nonFlowUIContainers[name]; ok {
					return name, selectChildArgs(call.Args, spec)
				}
			}
		}
		// Method calls on widget.StackWidget: Stack(base).Over(child) / .Under(child).
		if spec, ok := nonFlowStackMethods[name]; ok && c.isStackExpr(f.X) {
			return "Stack." + name, selectChildArgs(call.Args, spec)
		}
	}
	return "", nil
}

func (c *misplacedRoleChecker) matchFlowRole(call *ast.CallExpr) string {
	if c.info != nil {
		if retT := c.info.TypeOf(call); isValidType(retT) {
			if ri := roleInfoFromTypesType(retT); ri.flowRole != "" {
				if pkgPath, fnName, _, resolved := resolveCallFunc(c.info, call); resolved && pkgPath == pkgPathWidget {
					return fnName
				}
				return ri.flowRole
			}
		}
		if pkgPath, fnName, _, resolved := resolveCallFunc(c.info, call); resolved {
			if pkgPath == pkgPathWidget && flowRoleConstructors[fnName] {
				return fnName
			}
			return ""
		}
	}

	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		if (c.imports.inWidget || c.imports.widgetDotImport) && flowRoleConstructors[f.Name] {
			return f.Name
		}
	case *ast.SelectorExpr:
		if pkg, ok := unwrapParens(f.X).(*ast.Ident); ok && c.imports.widgetAliases[pkg.Name] && flowRoleConstructors[f.Sel.Name] {
			return f.Sel.Name
		}
	}
	return ""
}

func matchTransparentProxyByPkg(pkgPath, name string) (childArgSpec, bool) {
	switch pkgPath {
	case pkgPathGGUI:
		spec, ok := transparentGGUIProxies[name]
		return spec, ok
	case pkgPathWidget:
		spec, ok := transparentWidgetProxies[name]
		return spec, ok
	case pkgPathTheme:
		spec, ok := transparentThemeProxies[name]
		return spec, ok
	case pkgPathI18n:
		spec, ok := transparentI18nProxies[name]
		return spec, ok
	case pkgPathUI:
		spec, ok := transparentUIProxies[name]
		return spec, ok
	default:
		return childArgNone, false
	}
}

// matchTransparentProxyCall reports whether call constructs or chains on a
// transparent ProxyWidget wrapper. In typed mode it checks ggui.ProxyWidget /
// ggui.EnvProxyWidget directly and derives child/builder arguments from the
// function signature; in untyped mode it uses the per-package fallback maps.
func (c *misplacedRoleChecker) matchTransparentProxyCall(call *ast.CallExpr) (childArgs []ast.Expr, recvExpr ast.Expr, ok bool) {
	if c.info != nil {
		if pkgPath, fnName, fnObj, resolved := resolveCallFunc(c.info, call); resolved {
			sig, _ := fnObj.Type().(*types.Signature)
			if retT := c.info.TypeOf(call); isValidType(retT) && isGGUIProxyWidgetType(retT) && roleInfoFromTypesType(retT).flowRole == "" {
				var recv ast.Expr
				if sig != nil && sig.Recv() != nil {
					if sel := outerCallSelector(call); sel != nil {
						recv = sel.X
					}
				}
				return widgetArgExprsFromSignature(sig, call, true), recv, true
			}
			// Fallback for proxies returning the ggui.Widget interface (e.g.
			// ggui.Stable, ggui.Inert, widget.Presence) or minimal test stubs.
			if spec, found := matchTransparentProxyByPkg(pkgPath, fnName); found {
				if sig != nil {
					if args := widgetArgExprsFromSignature(sig, call, true); len(args) > 0 {
						return args, nil, true
					}
				}
				return selectChildArgs(call.Args, spec), nil, true
			}
			return nil, nil, false
		}
	}

	fun := stripIndexExpr(call.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		if c.imports.inGGUI || c.imports.gguiDotImport {
			if spec, found := transparentGGUIProxies[f.Name]; found {
				return selectChildArgs(call.Args, spec), nil, true
			}
		}
		if c.imports.inWidget || c.imports.widgetDotImport {
			if spec, found := transparentWidgetProxies[f.Name]; found {
				return selectChildArgs(call.Args, spec), nil, true
			}
		}
		if c.imports.inTheme || c.imports.themeDotImport {
			if spec, found := transparentThemeProxies[f.Name]; found {
				return selectChildArgs(call.Args, spec), nil, true
			}
		}
		if c.imports.inI18n || c.imports.i18nDotImport {
			if spec, found := transparentI18nProxies[f.Name]; found {
				return selectChildArgs(call.Args, spec), nil, true
			}
		}
		if c.imports.inUI || c.imports.uiDotImport {
			if spec, found := transparentUIProxies[f.Name]; found {
				return selectChildArgs(call.Args, spec), nil, true
			}
		}
	case *ast.SelectorExpr:
		if pkg, isID := unwrapParens(f.X).(*ast.Ident); isID {
			if c.imports.gguiAliases[pkg.Name] {
				if spec, found := transparentGGUIProxies[f.Sel.Name]; found {
					return selectChildArgs(call.Args, spec), nil, true
				}
			}
			if c.imports.widgetAliases[pkg.Name] {
				if spec, found := transparentWidgetProxies[f.Sel.Name]; found {
					return selectChildArgs(call.Args, spec), nil, true
				}
			}
			if c.imports.themeAliases[pkg.Name] {
				if spec, found := transparentThemeProxies[f.Sel.Name]; found {
					return selectChildArgs(call.Args, spec), nil, true
				}
			}
			if c.imports.i18nAliases[pkg.Name] {
				if spec, found := transparentI18nProxies[f.Sel.Name]; found {
					return selectChildArgs(call.Args, spec), nil, true
				}
			}
			if c.imports.uiAliases[pkg.Name] {
				if spec, found := transparentUIProxies[f.Sel.Name]; found {
					return selectChildArgs(call.Args, spec), nil, true
				}
			}
		}
	}
	return nil, nil, false
}

func (c *misplacedRoleChecker) reportRole(pos token.Pos, role, containerName string) {
	*c.diags = append(*c.diags, diagnostic{
		pos:   c.fset.Position(pos),
		check: "misplacedrole",
		msg:   fmt.Sprintf("%s cannot be placed inside %s; it must be a direct or proxy-wrapped child of Row or Column", role, containerName),
	})
}

// inspectProxyChild walks expr only through transparent proxy wrappers,
// builder closures, and local FlexItem variable bindings, stopping at any
// concrete container (such as Row/Column/Box).
func (c *misplacedRoleChecker) inspectProxyChild(expr ast.Expr, containerName string) {
	if expr == nil {
		return
	}
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.Ident:
		if ri, ok := c.walker.scopes.lookup(e.Name); ok && ri.flowRole != "" {
			c.reportRole(e.Pos(), ri.flowRole, containerName)
			return
		}
		if c.info != nil {
			if t := c.info.TypeOf(e); isValidType(t) {
				if ri := roleInfoFromTypesType(t); ri.flowRole != "" {
					c.reportRole(e.Pos(), ri.flowRole, containerName)
					return
				}
			}
		}

	case *ast.CompositeLit:
		if ri := c.typeExprRoleInfo(e.Type); ri.flowRole != "" {
			c.reportRole(e.Pos(), ri.flowRole, containerName)
			return
		}

	case *ast.FuncLit:
		if e.Body == nil {
			return
		}
		c.inspectFuncBodyReturns(e.Body, containerName)

	case *ast.CallExpr:
		if role := c.matchFlowRole(e); role != "" {
			c.reportRole(e.Pos(), role, containerName)
			return
		}

		if childArgs, recvExpr, ok := c.matchTransparentProxyCall(e); ok {
			if recvExpr != nil {
				c.inspectProxyChild(recvExpr, containerName)
			}
			for _, childArg := range childArgs {
				c.inspectProxyChild(childArg, containerName)
			}
			return
		}

		// Chained methods on a transparent proxy, such as:
		//   If(cond, a).ElseIf(cond2, b).Else(c)
		//   Opacity(Expanded(x), 0.5).Key("fade")
		if sel := outerCallSelector(e); sel != nil {
			if spec, isProxyMethod := transparentProxyMethods[sel.Sel.Name]; isProxyMethod {
				c.inspectProxyChild(sel.X, containerName)
				for _, childArg := range selectChildArgs(e.Args, spec) {
					c.inspectProxyChild(childArg, containerName)
				}
				return
			}
			if c.isProxyOrRoleChain(sel.X) {
				c.inspectProxyChild(sel.X, containerName)
				return
			}
		}

		// Any call whose resolved return type is widget.FlexItem (e.g. a helper
		// returning widget.FlexItem directly).
		if c.info != nil {
			if t := c.info.TypeOf(e); isValidType(t) {
				if ri := roleInfoFromTypesType(t); ri.flowRole != "" {
					c.reportRole(e.Pos(), ri.flowRole, containerName)
					return
				}
			}
		}
	}
}

func (c *misplacedRoleChecker) isProxyOrRoleChain(expr ast.Expr) bool {
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.Ident:
		if ri, ok := c.walker.scopes.lookup(e.Name); ok && ri.flowRole != "" {
			return true
		}
		if c.info != nil {
			if t := c.info.TypeOf(e); isValidType(t) {
				return roleInfoFromTypesType(t).flowRole != "" || isGGUIProxyWidgetType(t)
			}
		}
		return false
	case *ast.CallExpr:
		if c.matchFlowRole(e) != "" {
			return true
		}
		if _, _, ok := c.matchTransparentProxyCall(e); ok {
			return true
		}
		if sel := outerCallSelector(e); sel != nil {
			if _, ok := transparentProxyMethods[sel.Sel.Name]; ok {
				return true
			}
			return c.isProxyOrRoleChain(sel.X)
		}
	}
	return false
}

func (c *misplacedRoleChecker) inspectFuncBodyReturns(body *ast.BlockStmt, containerName string) {
	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		for _, res := range ret.Results {
			c.inspectProxyChild(res, containerName)
		}
		return false
	})
}

func selectChildArgs(args []ast.Expr, spec childArgSpec) []ast.Expr {
	switch spec {
	case childArgAll:
		return args
	case childArgFirst:
		if len(args) >= 1 {
			return args[:1]
		}
	case childArgSecond:
		if len(args) >= 2 {
			return args[1:2]
		}
	case childArgFromSecond:
		if len(args) >= 2 {
			return args[1:]
		}
	case childArgFirstTwo:
		if len(args) >= 2 {
			return args[:2]
		}
		return args
	case childArgLast:
		if len(args) >= 1 {
			return args[len(args)-1:]
		}
	}
	return nil
}
