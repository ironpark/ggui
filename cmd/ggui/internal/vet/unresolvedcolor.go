package vet

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// checkUnresolvedColor checks drawing calls only. Declarative builders and
// Env.WithText can take the same tokens and resolve them during layout.
func checkUnresolvedColor(fc *fileContext, diags *[]diagnostic) {
	if fc.info == nil {
		return
	}
	ast.Inspect(fc.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		pkg, name, fn, ok := resolveCallFunc(fc.info, call)
		if !ok || pkg != pkgPathGGUI || !(strings.HasPrefix(name, "Fill") ||
			strings.HasPrefix(name, "Stroke") || strings.HasPrefix(name, "DrawText")) {
			return true
		}
		recv := fn.Signature().Recv()
		if recv == nil || !isGGUICanvasType(recv.Type()) {
			return true
		}
		// Use the signature at the call site so (*Canvas).FillRect(dst, ...)
		// and dst.FillRect(...) both line up with their arguments.
		sig, ok := fc.info.TypeOf(call.Fun).(*types.Signature)
		if !ok || sig.Params().Len() != len(call.Args) {
			return true
		}
		obj := fn.Pkg().Scope().Lookup("EnvColor")
		if obj == nil {
			return true
		}
		envColor, ok := obj.Type().Underlying().(*types.Interface)
		if !ok || envColor.Empty() {
			return true
		}
		for i, arg := range call.Args {
			path, typ, _, _, _ := namedTypeInfo(sig.Params().At(i).Type())
			switch {
			case path == pkgPathGGUI && typ == "TextStyle":
				arg = textStyleColor(fc.info, arg)
			case path == "image/color" && typ == "Color":
			default:
				continue
			}
			if arg != nil && unresolvedColor(fc.info, arg, envColor) {
				*diags = append(*diags, diagnostic{
					pos:   fc.fset.Position(arg.Pos()),
					check: "unresolvedcolor",
					msg:   fmt.Sprintf("Canvas.%s receives an unresolved EnvColor. Use ggui.ResolveColor(c, env) during layout", name),
				})
			}
		}
		return true
	})
}

// An explicit interface conversion such as color.Color(theme.Primary)
// preserves the dynamic value. Stop at ordinary calls (including ResolveColor)
// and variables whose static type has already lost the token information.
func unresolvedColor(info *types.Info, expr ast.Expr, envColor *types.Interface) bool {
	for {
		t := info.TypeOf(expr)
		if !isValidType(t) {
			return false
		}
		if types.Implements(t, envColor) {
			return true
		}
		call, ok := unwrapParens(expr).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !info.Types[call.Fun].IsType() || !types.IsInterface(t) {
			return false
		}
		expr = call.Args[0]
	}
}

// textStyleColor extracts Color from a keyed or positional TextStyle literal.
func textStyleColor(info *types.Info, arg ast.Expr) ast.Expr {
	lit, ok := unwrapParens(arg).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	path, name, _, named, ok := namedTypeInfo(info.TypeOf(lit))
	if !ok || path != pkgPathGGUI || name != "TextStyle" {
		return nil
	}
	fields, ok := named.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	for i, elem := range lit.Elts {
		if kv, ok := elem.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Color" {
				return kv.Value
			}
		} else if i < fields.NumFields() && fields.Field(i).Name() == "Color" {
			return elem
		}
	}
	return nil
}
