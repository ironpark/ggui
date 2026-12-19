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
	childArgFromSecond              // args[1:] are children (Grid, If)
	childArgFirstTwo                // args[0..1] are children (Popover, HoverCard, Mask)
	childArgLast                    // last arg is child (Provide, WithEnv)
)

// nonFlowWidgetContainers maps widget package non-Flow container constructors
// to which argument positions accept child widgets.
// Transparent ProxyWidget wrappers (ClipRoundRect, ClipPath, ClipOval, Blur,
// BackdropBlur, Transform, Styled, Shortcut, Focus, AutoFocus, FadeEdges,
// Semantics, Pointer, Tap, Opacity, Transition, Hug*) are NOT listed here.
var nonFlowWidgetContainers = map[string]childArgSpec{
	"Box":           childArgAll,
	"Stack":         childArgAll,
	"Wrap":          childArgAll,
	"Grid":          childArgFromSecond,
	"Scroll":        childArgFirst,
	"Align":         childArgFirst,
	"Center":        childArgFirst,
	"Padding":       childArgFirst,
	"Clip":          childArgFirst,
	"Contain":       childArgFirst,
	"AspectRatio":   childArgSecond,
	"Mask":          childArgFirstTwo,
	"Positioned":    childArgFirst,
	"Reveal":        childArgSecond,
	"Within":        childArgFirst,
	"SelectionArea": childArgFirst,
}

// nonFlowUIContainers maps ui package non-Flow container constructors to which
// argument positions accept child widgets.
var nonFlowUIContainers = map[string]childArgSpec{
	"Card":        childArgAll,
	"Popover":     childArgFirstTwo,
	"PopoverWith": childArgFirstTwo,
	"Tooltip":     childArgFirst,
	"HoverCard":   childArgFirstTwo,
}

// nonFlowStackMethods are methods on widget.StackWidget (e.g.
// Stack(base).Over(x).Under(y)) that place a child into a non-Flow container.
var nonFlowStackMethods = map[string]childArgSpec{
	"Over":  childArgFirst,
	"Under": childArgFirst,
}

// transparentProxyFuncs maps transparent ProxyWidget constructors to which
// arguments hold child widgets or child-returning closures whose Flow role
// propagates to the enclosing container.
var transparentProxyFuncs = map[string]childArgSpec{
	"If":            childArgFromSecond,
	"Opacity":       childArgFirst,
	"Tap":           childArgFirst,
	"Pointer":       childArgFirst,
	"Component":     childArgFirst,
	"Remount":       childArgSecond,
	"Stable":        childArgAll,
	"Hug":           childArgFirst,
	"HugX":          childArgFirst,
	"HugY":          childArgFirst,
	"Fill":          childArgFirst,
	"FillX":         childArgFirst,
	"FillY":         childArgFirst,
	"Measured":      childArgFirst,
	"Cached":        childArgFirst,
	"Provide":       childArgLast,
	"WithEnv":       childArgLast,
	"ClipPath":      childArgFirst,
	"ClipOval":      childArgFirst,
	"ClipRoundRect": childArgFirst,
	"Blur":          childArgFirst,
	"BackdropBlur":  childArgFirst,
	"Transform":     childArgFirst,
	"Shortcut":      childArgFirst,
	"Styled":        childArgFirst,
	"Focus":         childArgFirst,
	"AutoFocus":     childArgFirst,
	"FadeEdges":     childArgFirst,
	"Semantics":     childArgFirst,
	"Transition":    childArgFirst,
}

// transparentProxyMethods are chained methods on transparent proxies
// (e.g. If(cond, a).ElseIf(cond2, b).Else(c)).
var transparentProxyMethods = map[string]childArgSpec{
	"ElseIf": childArgSecond,
	"Else":   childArgFirst,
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
	scopes  []map[string]roleVarInfo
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

	c.pushScope()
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
			explicit := c.typeExprRoleInfo(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				ri := explicit
				if ri.flowRole == "" && !ri.isStack && i < len(vs.Values) {
					ri = c.inferRoleInfo(vs.Values[i])
				}
				c.define(name.Name, ri)
			}
		}
	}

	for _, decl := range fc.file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body == nil {
				continue
			}
			c.walkFunc(d.Recv, d.Type, d.Body)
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
					c.walkExpr(val)
				}
			}
		}
	}
	c.popScope()
}

func (c *misplacedRoleChecker) pushScope() {
	c.scopes = append(c.scopes, make(map[string]roleVarInfo))
}

func (c *misplacedRoleChecker) popScope() {
	c.scopes = c.scopes[:len(c.scopes)-1]
}

func (c *misplacedRoleChecker) define(name string, ri roleVarInfo) {
	if name == "" || name == "_" {
		return
	}
	c.scopes[len(c.scopes)-1][name] = ri
}

func (c *misplacedRoleChecker) lookup(name string) (roleVarInfo, bool) {
	for i := len(c.scopes) - 1; i >= 0; i-- {
		if ri, ok := c.scopes[i][name]; ok {
			return ri, true
		}
	}
	return roleVarInfo{}, false
}

func (c *misplacedRoleChecker) updateVar(name string, ri roleVarInfo) {
	for i := len(c.scopes) - 1; i >= 0; i-- {
		if _, ok := c.scopes[i][name]; ok {
			c.scopes[i][name] = ri
			return
		}
	}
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
		if local, ok := c.lookup(e.Name); ok {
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
		if local, ok := c.lookup(e.Name); ok && local.flowRole != "" {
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
		if spec, ok := c.matchTransparentProxyFunc(e); ok {
			for _, childArg := range selectChildArgs(e.Args, spec) {
				if role := c.findFlowRoleInProxyExpr(childArg); role != "" {
					return role
				}
			}
			return ""
		}
		if sel, ok := unwrapParens(e.Fun).(*ast.SelectorExpr); ok {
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
		ri, ok := c.lookup(e.Name)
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

func (c *misplacedRoleChecker) matchNonFlowContainer(call *ast.CallExpr) (string, []ast.Expr) {
	if c.info != nil {
		if pkgPath, fnName, _, resolved := resolveCallFunc(c.info, call); resolved {
			switch pkgPath {
			case pkgPathWidget:
				if spec, ok := nonFlowWidgetContainers[fnName]; ok {
					return fnName, selectChildArgs(call.Args, spec)
				}
				if spec, ok := nonFlowStackMethods[fnName]; ok {
					if sel := outerCallSelector(call); sel != nil && c.isStackExpr(sel.X) {
						return "Stack." + fnName, selectChildArgs(call.Args, spec)
					}
				}
			case pkgPathUI:
				if spec, ok := nonFlowUIContainers[fnName]; ok {
					return fnName, selectChildArgs(call.Args, spec)
				}
			}
			return "", nil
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

func (c *misplacedRoleChecker) matchTransparentProxyFunc(call *ast.CallExpr) (childArgSpec, bool) {
	if c.info != nil {
		if pkgPath, fnName, _, resolved := resolveCallFunc(c.info, call); resolved {
			switch pkgPath {
			case pkgPathWidget, pkgPathGGUI, pkgPathTheme, pkgPathI18n:
				spec, ok := transparentProxyFuncs[fnName]
				return spec, ok
			default:
				return childArgNone, false
			}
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
		if c.imports.inWidget || c.imports.widgetDotImport ||
			c.imports.inGGUI || c.imports.gguiDotImport ||
			c.imports.inTheme || c.imports.themeDotImport ||
			c.imports.inI18n || c.imports.i18nDotImport {
			spec, ok := transparentProxyFuncs[f.Name]
			return spec, ok
		}
	case *ast.SelectorExpr:
		if pkg, ok := unwrapParens(f.X).(*ast.Ident); ok {
			if c.imports.widgetAliases[pkg.Name] || c.imports.gguiAliases[pkg.Name] ||
				c.imports.themeAliases[pkg.Name] || c.imports.i18nAliases[pkg.Name] {
				spec, ok := transparentProxyFuncs[f.Sel.Name]
				return spec, ok
			}
		}
	}
	return childArgNone, false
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
		if ri, ok := c.lookup(e.Name); ok && ri.flowRole != "" {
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

		if spec, ok := c.matchTransparentProxyFunc(e); ok {
			for _, childArg := range selectChildArgs(e.Args, spec) {
				c.inspectProxyChild(childArg, containerName)
			}
			return
		}

		// Chained methods on a transparent proxy, such as:
		//   If(cond, a).ElseIf(cond2, b).Else(c)
		//   Opacity(Expanded(x), 0.5).Key("fade")
		if sel, ok := unwrapParens(e.Fun).(*ast.SelectorExpr); ok {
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
		if ri, ok := c.lookup(e.Name); ok && ri.flowRole != "" {
			return true
		}
		if c.info != nil {
			if t := c.info.TypeOf(e); isValidType(t) {
				return roleInfoFromTypesType(t).flowRole != ""
			}
		}
		return false
	case *ast.CallExpr:
		if c.matchFlowRole(e) != "" {
			return true
		}
		if _, ok := c.matchTransparentProxyFunc(e); ok {
			return true
		}
		if sel, ok := unwrapParens(e.Fun).(*ast.SelectorExpr); ok {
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

func (c *misplacedRoleChecker) walkFunc(recv *ast.FieldList, ft *ast.FuncType, body *ast.BlockStmt) {
	c.pushScope()
	bindFields := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			ri := c.typeExprRoleInfo(field.Type)
			for _, name := range field.Names {
				c.define(name.Name, ri)
			}
		}
	}
	bindFields(recv)
	if ft != nil {
		bindFields(ft.Params)
		bindFields(ft.Results)
	}
	for _, stmt := range body.List {
		c.walkStmt(stmt)
	}
	c.popScope()
}

func (c *misplacedRoleChecker) walkStmt(stmt ast.Stmt) {
	if stmt == nil {
		return
	}
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		c.pushScope()
		for _, inner := range s.List {
			c.walkStmt(inner)
		}
		c.popScope()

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
				c.walkExpr(val)
			}
			explicit := c.typeExprRoleInfo(vs.Type)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				ri := explicit
				if ri.flowRole == "" && !ri.isStack && i < len(vs.Values) {
					ri = c.inferRoleInfo(vs.Values[i])
				}
				c.define(name.Name, ri)
			}
		}

	case *ast.AssignStmt:
		for _, rhs := range s.Rhs {
			c.walkExpr(rhs)
		}
		if s.Tok == token.DEFINE {
			for i, lhs := range s.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || id.Name == "_" {
					continue
				}
				var ri roleVarInfo
				if len(s.Lhs) == len(s.Rhs) {
					ri = c.inferRoleInfo(s.Rhs[i])
				}
				c.define(id.Name, ri)
			}
		} else {
			for i, lhs := range s.Lhs {
				c.walkExpr(lhs)
				if len(s.Lhs) == len(s.Rhs) {
					if id, ok := unwrapParens(lhs).(*ast.Ident); ok && id.Name != "_" {
						c.updateVar(id.Name, c.inferRoleInfo(s.Rhs[i]))
					}
				}
			}
		}

	case *ast.ExprStmt:
		c.walkExpr(s.X)
	case *ast.GoStmt:
		if s.Call != nil {
			c.walkExpr(s.Call)
		}
	case *ast.DeferStmt:
		if s.Call != nil {
			c.walkExpr(s.Call)
		}
	case *ast.SendStmt:
		c.walkExpr(s.Chan)
		c.walkExpr(s.Value)
	case *ast.ReturnStmt:
		for _, res := range s.Results {
			c.walkExpr(res)
		}
	case *ast.IncDecStmt:
		c.walkExpr(s.X)
	case *ast.IfStmt:
		c.pushScope()
		c.walkStmt(s.Init)
		c.walkExpr(s.Cond)
		c.walkStmt(s.Body)
		c.walkStmt(s.Else)
		c.popScope()
	case *ast.ForStmt:
		c.pushScope()
		c.walkStmt(s.Init)
		c.walkExpr(s.Cond)
		c.walkStmt(s.Post)
		c.walkStmt(s.Body)
		c.popScope()
	case *ast.RangeStmt:
		c.pushScope()
		c.walkExpr(s.X)
		if s.Tok == token.DEFINE {
			if id, ok := s.Key.(*ast.Ident); ok {
				c.define(id.Name, roleVarInfo{})
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				c.define(id.Name, roleVarInfo{})
			}
		} else {
			c.walkExpr(s.Key)
			c.walkExpr(s.Value)
		}
		c.walkStmt(s.Body)
		c.popScope()
	case *ast.SwitchStmt:
		c.pushScope()
		c.walkStmt(s.Init)
		c.walkExpr(s.Tag)
		if s.Body != nil {
			for _, clause := range s.Body.List {
				cc, ok := clause.(*ast.CaseClause)
				if !ok {
					continue
				}
				for _, expr := range cc.List {
					c.walkExpr(expr)
				}
				c.pushScope()
				for _, inner := range cc.Body {
					c.walkStmt(inner)
				}
				c.popScope()
			}
		}
		c.popScope()
	case *ast.TypeSwitchStmt:
		c.pushScope()
		c.walkStmt(s.Init)
		switch a := s.Assign.(type) {
		case *ast.AssignStmt:
			for _, rhs := range a.Rhs {
				c.walkExpr(rhs)
			}
			for _, lhs := range a.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					c.define(id.Name, roleVarInfo{})
				}
			}
		case *ast.ExprStmt:
			c.walkExpr(a.X)
		}
		if s.Body != nil {
			for _, clause := range s.Body.List {
				cc, ok := clause.(*ast.CaseClause)
				if !ok {
					continue
				}
				c.pushScope()
				for _, inner := range cc.Body {
					c.walkStmt(inner)
				}
				c.popScope()
			}
		}
		c.popScope()
	case *ast.SelectStmt:
		if s.Body != nil {
			for _, clause := range s.Body.List {
				cc, ok := clause.(*ast.CommClause)
				if !ok {
					continue
				}
				c.pushScope()
				c.walkStmt(cc.Comm)
				for _, inner := range cc.Body {
					c.walkStmt(inner)
				}
				c.popScope()
			}
		}
	case *ast.LabeledStmt:
		c.walkStmt(s.Stmt)
	}
}

func (c *misplacedRoleChecker) walkExpr(expr ast.Expr) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.ParenExpr:
		c.walkExpr(e.X)
	case *ast.UnaryExpr:
		c.walkExpr(e.X)
	case *ast.BinaryExpr:
		c.walkExpr(e.X)
		c.walkExpr(e.Y)
	case *ast.StarExpr:
		c.walkExpr(e.X)
	case *ast.SelectorExpr:
		c.walkExpr(e.X)
	case *ast.IndexExpr:
		c.walkExpr(e.X)
		c.walkExpr(e.Index)
	case *ast.IndexListExpr:
		c.walkExpr(e.X)
		for _, idx := range e.Indices {
			c.walkExpr(idx)
		}
	case *ast.SliceExpr:
		c.walkExpr(e.X)
		c.walkExpr(e.Low)
		c.walkExpr(e.High)
		c.walkExpr(e.Max)
	case *ast.TypeAssertExpr:
		c.walkExpr(e.X)
	case *ast.CompositeLit:
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				c.walkExpr(kv.Key)
				c.walkExpr(kv.Value)
			} else {
				c.walkExpr(elt)
			}
		}
	case *ast.FuncLit:
		if e.Body != nil {
			c.walkFunc(nil, e.Type, e.Body)
		}
	case *ast.CallExpr:
		if containerName, childArgs := c.matchNonFlowContainer(e); containerName != "" {
			for _, arg := range childArgs {
				c.inspectProxyChild(arg, containerName)
			}
		}
		c.walkExpr(e.Fun)
		for _, arg := range e.Args {
			c.walkExpr(arg)
		}
	}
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
