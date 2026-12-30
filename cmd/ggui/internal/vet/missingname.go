package vet

import (
	"fmt"
	"go/ast"
	"go/types"
)

// unnamedUIConstructors maps ui.*With constructors that do not derive an
// accessible name from their child content to the concrete widget type they
// return. Returning one directly as that concrete type lets callers chain
// .Name(...), whereas returning it as ggui.Widget or placing it in a layout
// without .Name/.BindName leaves it unnamed to accessibility and Probe.Find.
var unnamedUIConstructors = map[string]string{
	"ButtonWith":             "ButtonWidget",
	"ToggleWith":             "ToggleWidget",
	"MenuWith":               "MenuWidget",
	"NavigationMenuLinkWith": "NavigationMenuItemWidget",
}

// checkMissingName flags calls to ui.ButtonWith, ui.ToggleWith, ui.MenuWith,
// and ui.NavigationMenuLinkWith that neither call .Name/.BindName/.SetName
// (directly or via a local variable) nor sit inside a naming wrapper such as
// ui.Field, ui.FieldCard, ui.Label(...).For(...), or widget.Semantics(...).
func checkMissingName(fc *fileContext, diags *[]diagnostic) {
	if fc.imports.inUI {
		return
	}

	var stack []ast.Node
	ast.Inspect(fc.file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		stack = append(stack, n)

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		ctorName, concreteType := matchUnnamedUIConstructor(fc, call)
		if ctorName == "" {
			return true
		}
		if isNamedControlChain(fc, stack, concreteType) {
			return true
		}

		*diags = append(*diags, diagnostic{
			pos:   fc.fset.Position(call.Pos()),
			check: "missingname",
			msg:   fmt.Sprintf("ui.%s has no automatic accessible name; call .Name(...) or .BindName(...) (or wrap in ui.Field)", ctorName),
		})
		return true
	})
}

func matchUnnamedUIConstructor(fc *fileContext, call *ast.CallExpr) (ctorName, concreteType string) {
	fun := stripIndexExpr(call.Fun)
	switch f := fun.(type) {
	case *ast.SelectorExpr:
		if fc.info != nil {
			if obj := fc.info.Uses[f.Sel]; obj != nil && obj.Pkg() != nil {
				if obj.Pkg().Path() != pkgPathUI {
					return "", ""
				}
				if ct, ok := unnamedUIConstructors[f.Sel.Name]; ok {
					return f.Sel.Name, ct
				}
				return "", ""
			}
		}
		if id, ok := f.X.(*ast.Ident); ok && fc.imports.uiAliases[id.Name] {
			if ct, ok := unnamedUIConstructors[f.Sel.Name]; ok {
				return f.Sel.Name, ct
			}
		}
	case *ast.Ident:
		if fc.info != nil {
			if obj := fc.info.Uses[f]; obj != nil && obj.Pkg() != nil {
				if obj.Pkg().Path() != pkgPathUI {
					return "", ""
				}
				if ct, ok := unnamedUIConstructors[f.Name]; ok {
					return f.Name, ct
				}
				return "", ""
			}
		}
		if fc.imports.uiDotImport {
			if ct, ok := unnamedUIConstructors[f.Name]; ok {
				return f.Name, ct
			}
		}
	}
	return "", ""
}

// isNamedControlChain inspects ancestors above the matched constructor call
// (at stack[len(stack)-1]) to see whether the control receives an accessible
// name through a fluent call, naming wrapper, concrete-type factory return,
// or local variable.
func isNamedControlChain(fc *fileContext, stack []ast.Node, concreteType string) bool {
	idx := len(stack) - 1
	root := stack[idx]

	// 1. Climb through fluent method calls (root.Foo(...).Bar(...)) and parens.
	for idx > 0 {
		parent := stack[idx-1]
		switch p := parent.(type) {
		case *ast.ParenExpr:
			root = p
			idx--
			continue
		case *ast.SelectorExpr:
			if p.X == root && idx >= 2 {
				if outerCall, ok := stack[idx-2].(*ast.CallExpr); ok && outerCall.Fun == p {
					if isNamingMethod(p.Sel.Name) {
						return true
					}
					root = outerCall
					idx -= 2
					continue
				}
			}
		}
		break
	}

	if idx == 0 {
		return false
	}
	parent := stack[idx-1]

	// 2. Direct naming wrapper: ui.Field(label, root), ui.FieldCard(title, root),
	//    label.For(root), widget.Semantics(root).
	if isWrappedByNamer(fc, parent, root) {
		return true
	}

	// 3. Directly returned from a factory function whose return type is the
	//    concrete widget pointer (*ui.ButtonWidget, etc.), letting callers chain .Name.
	if ret, ok := parent.(*ast.ReturnStmt); ok {
		if returnSlotIsConcrete(fc, stack[:idx], ret, root, concreteType) {
			return true
		}
	}

	// 4. Assigned to a local variable (b := ... / var b = ... / b = ...) that is
	//    named, wrapped, or returned as a concrete widget in the enclosing block.
	if varIdent, varObj := assignedLocalVar(fc, parent, root); varIdent != nil {
		if body := enclosingFuncBody(stack[:idx]); body != nil {
			if localVarIsNamed(fc, body, varIdent, varObj, concreteType, enclosingFuncType(stack[:idx])) {
				return true
			}
		}
	}

	// 5. Assigned to a struct field (s.btn = ui.ButtonWith(...)) whose Name /
	//    BindName / SetName is set in another method in the same file (e.g.,
	//    localized from Env in Layout).
	if fieldSel, fieldObj := assignedStructField(fc, parent, root); fieldSel != nil {
		if fileNamesStructField(fc, fieldSel, fieldObj) {
			return true
		}
	}

	return false
}

func isNamingMethod(name string) bool {
	return name == "Name" || name == "BindName" || name == "SetName"
}

func isWrappedByNamer(fc *fileContext, parent ast.Node, child ast.Node) bool {
	call, ok := parent.(*ast.CallExpr)
	if !ok {
		return false
	}
	fun := stripIndexExpr(call.Fun)
	switch f := fun.(type) {
	case *ast.SelectorExpr:
		switch f.Sel.Name {
		case "Field", "FieldCard":
			if len(call.Args) >= 2 && call.Args[1] == child && isCallInPkg(fc, f, pkgPathUI, fc.imports.uiAliases) {
				return true
			}
		case "Semantics":
			if len(call.Args) >= 1 && call.Args[0] == child && isCallInPkg(fc, f, pkgPathWidget, fc.imports.widgetAliases) {
				return true
			}
		case "For":
			if len(call.Args) >= 1 && call.Args[0] == child {
				return true
			}
		}
	case *ast.Ident:
		switch f.Name {
		case "Field", "FieldCard":
			if len(call.Args) >= 2 && call.Args[1] == child && fc.imports.uiDotImport {
				return true
			}
		case "Semantics":
			if len(call.Args) >= 1 && call.Args[0] == child && fc.imports.widgetDotImport {
				return true
			}
		}
	}
	return false
}

func isCallInPkg(fc *fileContext, sel *ast.SelectorExpr, wantPkg string, aliases map[string]bool) bool {
	if fc.info != nil {
		if obj := fc.info.Uses[sel.Sel]; obj != nil && obj.Pkg() != nil {
			return obj.Pkg().Path() == wantPkg
		}
	}
	if id, ok := sel.X.(*ast.Ident); ok && aliases[id.Name] {
		return true
	}
	return false
}

func enclosingFuncType(ancestors []ast.Node) *ast.FuncType {
	for i := len(ancestors) - 1; i >= 0; i-- {
		switch fn := ancestors[i].(type) {
		case *ast.FuncLit:
			return fn.Type
		case *ast.FuncDecl:
			return fn.Type
		}
	}
	return nil
}

func enclosingFuncBody(ancestors []ast.Node) *ast.BlockStmt {
	for i := len(ancestors) - 1; i >= 0; i-- {
		switch fn := ancestors[i].(type) {
		case *ast.FuncLit:
			return fn.Body
		case *ast.FuncDecl:
			return fn.Body
		}
	}
	return nil
}

func returnSlotIsConcrete(fc *fileContext, ancestors []ast.Node, ret *ast.ReturnStmt, expr ast.Node, concreteType string) bool {
	ft := enclosingFuncType(ancestors)
	if ft == nil || ft.Results == nil {
		return false
	}
	slot := -1
	for i, r := range ret.Results {
		if r == expr {
			slot = i
			break
		}
	}
	if slot < 0 {
		return false
	}
	return funcResultSlotIsConcrete(fc, ft, slot, concreteType)
}

func funcResultSlotIsConcrete(fc *fileContext, ft *ast.FuncType, slot int, concreteType string) bool {
	if ft == nil || ft.Results == nil {
		return false
	}
	cur := 0
	for _, field := range ft.Results.List {
		count := len(field.Names)
		if count == 0 {
			count = 1
		}
		if slot >= cur && slot < cur+count {
			return typeExprIsConcreteUI(fc, field.Type, concreteType)
		}
		cur += count
	}
	return false
}

func typeExprIsConcreteUI(fc *fileContext, expr ast.Expr, concreteType string) bool {
	if fc.info != nil {
		if tv, ok := fc.info.Types[expr]; ok && tv.Type != nil {
			t := tv.Type
			if ptr, ok := t.(*types.Pointer); ok {
				t = ptr.Elem()
			}
			if named, ok := t.(*types.Named); ok && named.Obj() != nil {
				if named.Obj().Name() == concreteType && (named.Obj().Pkg() == nil || named.Obj().Pkg().Path() == pkgPathUI) {
					return true
				}
			}
		}
	}
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	switch t := expr.(type) {
	case *ast.SelectorExpr:
		if t.Sel.Name == concreteType {
			if id, ok := t.X.(*ast.Ident); ok && fc.imports.uiAliases[id.Name] {
				return true
			}
		}
	case *ast.Ident:
		if t.Name == concreteType && fc.imports.uiDotImport {
			return true
		}
	}
	return false
}

func assignedLocalVar(fc *fileContext, parent ast.Node, rhs ast.Node) (*ast.Ident, types.Object) {
	switch p := parent.(type) {
	case *ast.AssignStmt:
		for i, r := range p.Rhs {
			if r == rhs && i < len(p.Lhs) {
				if id, ok := p.Lhs[i].(*ast.Ident); ok && id.Name != "_" {
					return id, identObject(fc, id)
				}
			}
		}
	case *ast.ValueSpec:
		for i, r := range p.Values {
			if r == rhs && i < len(p.Names) {
				id := p.Names[i]
				if id.Name != "_" {
					return id, identObject(fc, id)
				}
			}
		}
	}
	return nil, nil
}

func identObject(fc *fileContext, id *ast.Ident) types.Object {
	if fc.info == nil || id == nil {
		return nil
	}
	if obj := fc.info.Defs[id]; obj != nil {
		return obj
	}
	return fc.info.Uses[id]
}

func sameVar(fc *fileContext, id *ast.Ident, target *ast.Ident, targetObj types.Object) bool {
	if id == nil || id.Name != target.Name {
		return false
	}
	if targetObj != nil && fc.info != nil {
		if obj := identObject(fc, id); obj != nil {
			return obj == targetObj
		}
	}
	return true
}

func localVarIsNamed(
	fc *fileContext,
	body *ast.BlockStmt,
	varIdent *ast.Ident,
	varObj types.Object,
	concreteType string,
	ft *ast.FuncType,
) bool {
	named := false
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if named {
			return false
		}
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		stack = append(stack, n)

		id, ok := n.(*ast.Ident)
		if !ok || id == varIdent || !sameVar(fc, id, varIdent, varObj) {
			return true
		}

		// Climb fluent chains starting from `b` (e.g. b.Outline().Name("Save")).
		idx := len(stack) - 1
		cur := stack[idx]
		for idx > 0 {
			parent := stack[idx-1]
			switch p := parent.(type) {
			case *ast.ParenExpr:
				cur = p
				idx--
				continue
			case *ast.SelectorExpr:
				if p.X == cur && idx >= 2 {
					if outerCall, ok := stack[idx-2].(*ast.CallExpr); ok && outerCall.Fun == p {
						if isNamingMethod(p.Sel.Name) {
							named = true
							return false
						}
						cur = outerCall
						idx -= 2
						continue
					}
				}
			}
			break
		}

		if idx > 0 {
			parent := stack[idx-1]
			if isWrappedByNamer(fc, parent, cur) {
				named = true
				return false
			}
			if ret, ok := parent.(*ast.ReturnStmt); ok {
				for i, r := range ret.Results {
					if r == cur && funcResultSlotIsConcrete(fc, ft, i, concreteType) {
						named = true
						return false
					}
				}
			}
		}
		return true
	})
	return named
}

func assignedStructField(fc *fileContext, parent ast.Node, rhs ast.Node) (*ast.Ident, types.Object) {
	as, ok := parent.(*ast.AssignStmt)
	if !ok {
		return nil, nil
	}
	for i, r := range as.Rhs {
		if r == rhs && i < len(as.Lhs) {
			if sel, ok := as.Lhs[i].(*ast.SelectorExpr); ok {
				return sel.Sel, identObject(fc, sel.Sel)
			}
		}
	}
	return nil, nil
}

func fileNamesStructField(fc *fileContext, fieldSel *ast.Ident, fieldObj types.Object) bool {
	named := false
	ast.Inspect(fc.file, func(n ast.Node) bool {
		if named {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		outerSel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !isNamingMethod(outerSel.Sel.Name) {
			return true
		}
		innerSel, ok := outerSel.X.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if sameVar(fc, innerSel.Sel, fieldSel, fieldObj) {
			named = true
			return false
		}
		return true
	})
	return named
}
