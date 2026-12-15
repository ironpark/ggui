package main

import (
	"fmt"
	"go/ast"
	"go/token"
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
	childArgFirst                   // arg 0 is child (Padding, Scroll, Align, Center, Clip, ...)
	childArgSecond                  // arg 1 is child (AspectRatio, Reveal, ...)
	childArgFromSecond              // args[1:] are children (Grid)
	childArgFirstTwo                // args[0..1] are children (Popover, HoverCard, Mask)
	childArgLast                    // last arg is child (Provide, WithEnv)
)

// nonFlowWidgetContainers maps widget package non-Flow container constructors
// to which argument positions accept child widgets.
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
	"ClipPath":      childArgFirst,
	"ClipOval":      childArgFirst,
	"ClipRoundRect": childArgFirst,
	"Contain":       childArgFirst,
	"AspectRatio":   childArgSecond,
	"Blur":          childArgFirst,
	"BackdropBlur":  childArgFirst,
	"Transform":     childArgFirst,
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

// nonFlowStackMethods are methods on Stack (e.g. Stack(base).Over(x).Under(y))
// that place a child into a non-Flow container.
var nonFlowStackMethods = map[string]childArgSpec{
	"Over":  childArgFirst,
	"Under": childArgFirst,
}

// transparentProxyFuncs maps transparent proxy constructors to which arguments
// hold child widgets or child-returning closures whose Flow role propagates to
// the enclosing container.
var transparentProxyFuncs = map[string]childArgSpec{
	"If":         childArgFromSecond,
	"Opacity":    childArgFirst,
	"Tap":        childArgFirst,
	"Component":  childArgFirst,
	"ComponentB": childArgFirst,
	"Remount":    childArgSecond,
	"RemountB":   childArgSecond,
	"Stable":     childArgAll,
	"Hug":        childArgFirst,
	"HugX":       childArgFirst,
	"HugY":       childArgFirst,
	"Cached":     childArgFirst,
	"Provide":    childArgLast,
	"WithEnv":    childArgLast,
}

// transparentProxyMethods are chained methods on transparent proxies
// (e.g. If(cond, a).ElseIf(cond2, b).Else(c)).
var transparentProxyMethods = map[string]childArgSpec{
	"ElseIf": childArgSecond,
	"Else":   childArgFirst,
}

type misplacedRoleChecker struct {
	fset    *token.FileSet
	imports fileImports
	diags   *[]diagnostic
}

// checkMisplacedRole flags Expanded, Flexible, Flex, Shrinkable, and Spacer
// placed as direct or transparent-proxy-wrapped children of non-Flow containers
// (Box, Stack, Stack.Over, Stack.Under, Wrap, Grid, Scroll, Align, Center,
// Padding, Clip, Card, Popover, Tooltip, etc.) instead of Row or Column.
func checkMisplacedRole(fset *token.FileSet, file *ast.File, diags *[]diagnostic) {
	c := &misplacedRoleChecker{
		fset:    fset,
		imports: parseFileImports(file),
		diags:   diags,
	}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		containerName, childArgs := c.matchNonFlowContainer(call)
		if containerName == "" {
			return true
		}
		for _, arg := range childArgs {
			c.inspectProxyChild(arg, containerName)
		}
		return true
	})
}

func (c *misplacedRoleChecker) matchNonFlowContainer(call *ast.CallExpr) (string, []ast.Expr) {
	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = unwrapParens(f.X)
	case *ast.IndexListExpr:
		fun = unwrapParens(f.X)
	}

	switch f := fun.(type) {
	case *ast.Ident:
		if c.imports.pkgName == "widget" || c.imports.widgetDotImport {
			if spec, ok := nonFlowWidgetContainers[f.Name]; ok {
				return f.Name, selectChildArgs(call.Args, spec)
			}
		}
		if c.imports.pkgName == "ui" || c.imports.uiDotImport {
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
		// Method calls on Stack: Stack(base).Over(child, ...) / .Under(child, ...).
		if spec, ok := nonFlowStackMethods[name]; ok {
			return "Stack." + name, selectChildArgs(call.Args, spec)
		}
	}
	return "", nil
}

func (c *misplacedRoleChecker) matchFlowRole(call *ast.CallExpr) string {
	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.Ident:
		if (c.imports.pkgName == "widget" || c.imports.widgetDotImport) && flowRoleConstructors[f.Name] {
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
	fun := unwrapParens(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = unwrapParens(f.X)
	case *ast.IndexListExpr:
		fun = unwrapParens(f.X)
	}
	switch f := fun.(type) {
	case *ast.Ident:
		if c.imports.pkgName == "widget" || c.imports.widgetDotImport ||
			c.imports.pkgName == "ggui" || c.imports.gguiDotImport ||
			c.imports.pkgName == "theme" || c.imports.themeDotImport ||
			c.imports.pkgName == "i18n" || c.imports.i18nDotImport {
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

// inspectProxyChild walks expr only through transparent proxy wrappers and
// builder closures, stopping at any concrete container (such as Row/Column/Box).
func (c *misplacedRoleChecker) inspectProxyChild(expr ast.Expr, containerName string) {
	if expr == nil {
		return
	}
	expr = unwrapParens(expr)
	switch e := expr.(type) {
	case *ast.FuncLit:
		// Inspect top-level return expressions of a proxy builder closure
		// (e.g. If(cond, func() Widget { return Expanded(x) })), without
		// descending into nested function literals.
		if e.Body == nil {
			return
		}
		c.inspectFuncBodyReturns(e.Body, containerName)

	case *ast.CallExpr:
		if role := c.matchFlowRole(e); role != "" {
			*c.diags = append(*c.diags, diagnostic{
				pos:   c.fset.Position(e.Pos()),
				check: "misplacedrole",
				msg:   fmt.Sprintf("%s cannot be placed inside %s; it must be a direct or proxy-wrapped child of Row or Column", role, containerName),
			})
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
			// Other fluent modifiers (e.g. .Key("k"), .Cursor(...)) on a proxy:
			// only continue if the chain root is a transparent proxy or flow role.
			if c.isProxyOrRoleChain(sel.X) {
				c.inspectProxyChild(sel.X, containerName)
			}
		}
	}
}

func (c *misplacedRoleChecker) isProxyOrRoleChain(expr ast.Expr) bool {
	expr = unwrapParens(expr)
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	if c.matchFlowRole(call) != "" {
		return true
	}
	if _, ok := c.matchTransparentProxyFunc(call); ok {
		return true
	}
	if sel, ok := unwrapParens(call.Fun).(*ast.SelectorExpr); ok {
		if _, ok := transparentProxyMethods[sel.Sel.Name]; ok {
			return true
		}
		return c.isProxyOrRoleChain(sel.X)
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
