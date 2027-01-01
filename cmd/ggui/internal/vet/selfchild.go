package vet

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Builders that run when the widget they make mounts, and so read a captured
// variable after the statement that made the widget has assigned it. Children
// and List, which run theirs at once, are not among them.
var (
	mountedGGUIBuilders = map[string]bool{
		"Component": true,
		"If":        true,
		"Reactive":  true,
		"Remount":   true,
		"View":      true,
		"ViewOf":    true,
	}
	mountedGGUIMethods = map[string]bool{
		"Catch":   true,
		"Else":    true,
		"ElseIf":  true,
		"Pending": true,
		"Then":    true,
	}
	mountedWidgetBuilders = map[string]bool{
		"Each":        true,
		"EachKeyed":   true,
		"Reorderable": true,
		"Switcher":    true,
		"VirtualList": true,
	}
	mountedUIBuilders = map[string]bool{
		"Col":     true,
		"Column":  true,
		"ListBox": true,
		"Tree":    true,
	}
)

// checkSelfChild flags an assignment whose right side makes a widget with a
// builder that returns, or places in what it returns, the variable assigned:
//
//	list = ggui.View(over, func(bool) ggui.Widget { return list })
//
// The builder runs at mount, when list is the View, which then holds itself.
func checkSelfChild(fc *fileContext, diags *[]diagnostic) {
	if fc.info == nil {
		return
	}
	ast.Inspect(fc.file, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || (as.Tok != token.ASSIGN && as.Tok != token.DEFINE) || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, lhs := range as.Lhs {
			// A freshly declared := variable cannot be named by its own RHS,
			// but a mixed := can reassign an existing widget variable.
			if as.Tok == token.DEFINE && isNewDef(fc.info, lhs) {
				continue
			}
			lhs = unwrapParens(lhs)
			if !isGGUIWidgetType(fc.info.TypeOf(lhs)) {
				continue
			}
			c := selfChildCheck{fc: fc, target: lhs, diags: diags}
			c.placed(as.Rhs[i])
		}
		return true
	})
}

type selfChildCheck struct {
	fc      *fileContext
	target  ast.Expr // what is assigned: a variable, or a field of one
	builder string   // the builder being walked, or "" outside every one
	diags   *[]diagnostic
}

// placed walks e, an expression whose value is a widget or holds some, for
// target in a place where it becomes part of that value.
func (c selfChildCheck) placed(e ast.Expr) {
	e = unwrapParens(e)
	if c.builder != "" && c.isTarget(e) {
		*c.diags = append(*c.diags, diagnostic{
			pos:   c.fc.fset.Position(e.Pos()),
			check: "selfchild",
			msg: fmt.Sprintf("%s builder places %s, the variable its own widget is assigned to; it runs at mount, when %[2]s is that widget, which then contains itself: give the inner widget its own variable",
				c.builder, types.ExprString(c.target)),
		})
		return
	}
	switch e := e.(type) {
	case *ast.CallExpr:
		c.call(e)
	case *ast.CompositeLit:
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
			}
			c.placed(elt)
		}
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			c.placed(e.X)
		}
	}
}

// call walks a call for the children it is handed. What it is handed only
// counts when the call gives a value that can hold it, which len(x) or
// x.Visible() does not.
func (c selfChildCheck) call(call *ast.CallExpr) {
	if !holdsWidgets(c.fc.info.TypeOf(call)) {
		return
	}
	skipArgs := false
	if sel, ok := unwrapParens(stripIndexExpr(call.Fun)).(*ast.SelectorExpr); ok && c.fc.info.Selections[sel] != nil {
		recv := unwrapParens(sel.X)
		// A fluent setter gives its receiver back. Another method of the
		// variable, such as an accessor for a part of it, does not.
		if !c.isTarget(recv) || types.Identical(c.fc.info.TypeOf(call), c.fc.info.TypeOf(recv)) {
			c.placed(recv)
		}
		// Identity setters store a comparable key, not a child widget.
		if sel.Sel.Name == "Key" || sel.Sel.Name == "SetKey" {
			skipArgs = true
		}
	}
	if skipArgs {
		return
	}
	builder := mountedBuilder(c.fc.info, call)
	for _, arg := range call.Args {
		lit, ok := unwrapParens(arg).(*ast.FuncLit)
		if !ok {
			c.placed(arg)
			continue
		}
		if builder != "" && returnsWidget(c.fc, lit.Type) {
			inner := c
			inner.builder = builder
			inner.body(lit.Body)
		}
	}
}

// body walks a builder for what it returns, and for the widgets it puts the
// variable in on the way.
func (c selfChildCheck) body(body *ast.BlockStmt) {
	if c.assigns(body) {
		return // what the variable holds when it is read is the builder's own doing
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // a handler, or a builder met through the call it is passed to
		case *ast.ReturnStmt:
			for _, r := range n.Results {
				c.placed(r)
			}
		case *ast.AssignStmt:
			for _, r := range n.Rhs {
				if !c.isTarget(r) { // another name for it is no parent of it
					c.placed(r)
				}
			}
		case *ast.ValueSpec:
			for _, r := range n.Values {
				if !c.isTarget(r) {
					c.placed(r)
				}
			}
		}
		return true
	})
}

// assigns reports whether body itself (excluding nested closures) assigns the variable.
func (c selfChildCheck) assigns(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		as, ok := n.(*ast.AssignStmt)
		if !ok || (as.Tok != token.ASSIGN && as.Tok != token.DEFINE) {
			return true
		}
		for _, lhs := range as.Lhs {
			if as.Tok == token.DEFINE && isNewDef(c.fc.info, lhs) {
				continue
			}
			if c.isTarget(lhs) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// isNewDef reports whether e is an identifier newly declared by :=.
func isNewDef(info *types.Info, e ast.Expr) bool {
	id, ok := unwrapParens(e).(*ast.Ident)
	return ok && info.Defs[id] != nil
}

// isTarget reports whether e names the variable or field assigned.
func (c selfChildCheck) isTarget(e ast.Expr) bool { return sameVariable(c.fc.info, c.target, e) }

// sameVariable reports whether a and b name one variable, or one field of
// one variable, as b.body and b.body do.
func sameVariable(info *types.Info, a, b ast.Expr) bool {
	a, b = unwrapParens(a), unwrapParens(b)
	switch a := a.(type) {
	case *ast.Ident:
		b, ok := b.(*ast.Ident)
		if !ok {
			return false
		}
		v, ok := info.ObjectOf(a).(*types.Var)
		return ok && v == info.ObjectOf(b)
	case *ast.SelectorExpr:
		b, ok := b.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		v, ok := info.ObjectOf(a.Sel).(*types.Var)
		if !ok || v != info.ObjectOf(b.Sel) {
			return false
		}
		return !v.IsField() || sameVariable(info, a.X, b.X)
	}
	return false
}

// holdsWidgets reports whether a value of type t is a widget or can hold
// one: a slice of them, a struct with a field for one or for its builder
// (as a table's column has), or *ui.TableModel.
func holdsWidgets(t types.Type) bool {
	return holdsWidgetsSeen(t, nil)
}

func holdsWidgetsSeen(t types.Type, seen map[types.Type]bool) bool {
	if !isValidType(t) {
		return false
	}
	if isGGUIWidgetType(t) {
		return true
	}
	t = types.Unalias(t)
	if seen[t] {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Slice:
		if seen == nil {
			seen = map[types.Type]bool{t: true}
		} else {
			seen[t] = true
		}
		return holdsWidgetsSeen(u.Elem(), seen)
	case *types.Pointer:
		if named, ok := types.Unalias(u.Elem()).(*types.Named); ok && named.Obj() != nil &&
			named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == pkgPathUI && named.Obj().Name() == "TableModel" {
			return true
		}
	case *types.Struct:
		for f := range u.Fields() {
			if isGGUIWidgetType(f.Type()) || isWidgetCallbackType(f.Type()) {
				return true
			}
		}
	}
	return false
}

// mountedBuilder returns the name of the builder call runs at mount, or "".
func mountedBuilder(info *types.Info, call *ast.CallExpr) string {
	pkgPath, name, fn, ok := resolveCallFunc(info, call)
	if !ok {
		return ""
	}
	sig, _ := fn.Type().(*types.Signature)
	method := sig != nil && sig.Recv() != nil
	switch pkgPath {
	case pkgPathGGUI:
		if method && mountedGGUIMethods[name] || !method && mountedGGUIBuilders[name] {
			return name
		}
	case pkgPathWidget:
		if method && name == "Else" || !method && mountedWidgetBuilders[name] {
			return name
		}
	case pkgPathUI:
		if method && name == "Else" || !method && mountedUIBuilders[name] {
			return name
		}
	}
	return ""
}
