package gen

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"unicode"
)

func parseFluentOpts(fset *token.FileSet, pos token.Pos, args string, spec *typeSpec) error {
	tokens := splitBalanced(args)
	for _, tok := range tokens {
		k, v, hasEq := strings.Cut(tok, "=")
		if !hasEq {
			switch k {
			case "value":
				spec.Receiver = receiverValue
			case "pointer", "ptr":
				spec.Receiver = receiverPointer
			default:
				p := fset.Position(pos)
				return fmt.Errorf("%s:%d: unknown gguigen:fluent option %q", p.Filename, p.Line, tok)
			}
			continue
		}
		switch k {
		case "receiver":
			switch v {
			case "value":
				spec.Receiver = receiverValue
			case "pointer", "ptr":
				spec.Receiver = receiverPointer
			default:
				p := fset.Position(pos)
				return fmt.Errorf("%s:%d: invalid receiver %q (want value or pointer)", p.Filename, p.Line, v)
			}
		case "recv":
			if !token.IsIdentifier(v) || v == "_" {
				p := fset.Position(pos)
				return fmt.Errorf("%s:%d: invalid receiver variable name %q", p.Filename, p.Line, v)
			}
			spec.RecvName = v
		case "source":
			spec.SourceType = v
			spec.explicitSource = true
		case "const":
			spec.ConstFunc = v
			spec.explicitConst = true
		case "owner":
			spec.OwnerField = v
		default:
			p := fset.Position(pos)
			return fmt.Errorf("%s:%d: unknown gguigen:fluent option %q", p.Filename, p.Line, tok)
		}
	}
	return nil
}

func parsePropDirective(fset *token.FileSet, pos token.Pos, args string, fieldTypes map[string]ast.Expr) (propSpec, error) {
	tokens := splitBalanced(args)
	if len(tokens) < 2 {
		p := fset.Position(pos)
		return propSpec{}, fmt.Errorf("%s:%d: gguigen:prop requires <Name> <Type> [options...]", p.Filename, p.Line)
	}
	name := tokens[0]
	if !isExportedIdent(name) {
		p := fset.Position(pos)
		return propSpec{}, fmt.Errorf("%s:%d: gguigen:prop name %q must be an exported Go identifier", p.Filename, p.Line, name)
	}
	prop := propSpec{
		Name:     name,
		TypeExpr: tokens[1],
		Field:    lowerFirst(name),
		Storage:  storageAuto,
		Pos:      pos,
	}
	for _, tok := range tokens[2:] {
		if tok == "bind" {
			prop.Bind = true
			continue
		}
		k, v, hasEq := strings.Cut(tok, "=")
		if !hasEq {
			p := fset.Position(pos)
			return propSpec{}, fmt.Errorf("%s:%d: unknown gguigen:prop option %q", p.Filename, p.Line, tok)
		}
		switch k {
		case "field":
			prop.Field = v
		case "src":
			prop.SrcField = v
		case "storage":
			st, err := parseStorageKind(v)
			if err != nil {
				p := fset.Position(pos)
				return propSpec{}, fmt.Errorf("%s:%d: %v", p.Filename, p.Line, err)
			}
			prop.Storage = st
		default:
			p := fset.Position(pos)
			return propSpec{}, fmt.Errorf("%s:%d: unknown gguigen:prop option %q", p.Filename, p.Line, tok)
		}
	}
	_ = fieldTypes
	return prop, nil
}

func parseFieldTag(fset *token.FileSet, pos token.Pos, fieldName string, fieldType ast.Expr, tagVal string) (propSpec, error) {
	parts := strings.Split(tagVal, ",")
	name := strings.TrimSpace(parts[0])
	if !isExportedIdent(name) {
		p := fset.Position(pos)
		return propSpec{}, fmt.Errorf("%s:%d: gguigen tag property name %q must be an exported Go identifier", p.Filename, p.Line, name)
	}

	prop := propSpec{
		Name:    name,
		Field:   fieldName,
		Storage: storageAuto,
		Pos:     pos,
	}

	// Unwrap Source[T], Readable[T], or property.Value[T] to infer the literal type T.
	if inner, kind := unwrapFieldWrapper(fieldType); kind != storageAuto {
		prop.TypeExpr = exprToString(fset, inner)
		prop.Storage = kind
	} else {
		prop.TypeExpr = exprToString(fset, fieldType)
	}

	for _, rawOpt := range parts[1:] {
		opt := strings.TrimSpace(rawOpt)
		if opt == "" {
			continue
		}
		if opt == "bind" {
			prop.Bind = true
			continue
		}
		k, v, hasEq := strings.Cut(opt, "=")
		if !hasEq {
			p := fset.Position(pos)
			return propSpec{}, fmt.Errorf("%s:%d: unknown gguigen tag option %q", p.Filename, p.Line, opt)
		}
		switch k {
		case "src":
			prop.SrcField = v
		case "storage":
			st, err := parseStorageKind(v)
			if err != nil {
				p := fset.Position(pos)
				return propSpec{}, fmt.Errorf("%s:%d: %v", p.Filename, p.Line, err)
			}
			prop.Storage = st
		default:
			p := fset.Position(pos)
			return propSpec{}, fmt.Errorf("%s:%d: unknown gguigen tag option %q", p.Filename, p.Line, opt)
		}
	}
	return prop, nil
}

func parseAssertDirective(fset *token.FileSet, pos token.Pos, args string) (assertSpec, error) {
	args = strings.TrimSpace(args)
	if args == "" {
		p := fset.Position(pos)
		return assertSpec{}, fmt.Errorf("%s:%d: gguigen:assert requires <Method>(<ParamTypes...>)", p.Filename, p.Line)
	}
	// Accept either Method(T1, T2) or Method T1 T2.
	if openIdx := strings.IndexByte(args, '('); openIdx >= 0 && strings.HasSuffix(args, ")") {
		method := strings.TrimSpace(args[:openIdx])
		if !isExportedIdent(method) {
			p := fset.Position(pos)
			return assertSpec{}, fmt.Errorf("%s:%d: gguigen:assert method %q must be an exported Go identifier", p.Filename, p.Line, method)
		}
		inner := strings.TrimSpace(args[openIdx+1 : len(args)-1])
		var params []string
		if inner != "" {
			for _, part := range splitCommaBalanced(inner) {
				part = strings.TrimSpace(part)
				if part != "" {
					params = append(params, part)
				}
			}
		}
		return assertSpec{Method: method, ParamTypes: params, Pos: pos}, nil
	}

	tokens := splitBalanced(args)
	if len(tokens) == 0 || !isExportedIdent(tokens[0]) {
		p := fset.Position(pos)
		return assertSpec{}, fmt.Errorf("%s:%d: gguigen:assert method must be an exported Go identifier", p.Filename, p.Line)
	}
	return assertSpec{Method: tokens[0], ParamTypes: tokens[1:], Pos: pos}, nil
}

func finalizePropStorage(fset *token.FileSet, prop *propSpec, fieldTypes map[string]ast.Expr) {
	if prop.Storage == storageAuto {
		if ft, ok := fieldTypes[prop.Field]; ok {
			if _, kind := unwrapFieldWrapper(ft); kind != storageAuto {
				prop.Storage = kind
			}
		}
	}
	if prop.Storage == storageAuto {
		if prop.Bind {
			prop.Storage = storageDual
		} else {
			prop.Storage = storageValue
		}
	}
	if prop.Storage == storageDual && prop.SrcField == "" {
		prop.SrcField = prop.Field + "Src"
	}
	_ = fset
}

func unwrapFieldWrapper(expr ast.Expr) (ast.Expr, storageKind) {
	idx, ok := expr.(*ast.IndexExpr)
	if !ok {
		return nil, storageAuto
	}
	baseName := ""
	switch x := idx.X.(type) {
	case *ast.Ident:
		baseName = x.Name
	case *ast.SelectorExpr:
		baseName = x.Sel.Name
	}
	switch baseName {
	case "Source", "Readable":
		return idx.Index, storageSource
	case "Value":
		return idx.Index, storageProp
	default:
		return nil, storageAuto
	}
}

func parseStorageKind(s string) (storageKind, error) {
	switch s {
	case "auto":
		return storageAuto, nil
	case "value":
		return storageValue, nil
	case "dual":
		return storageDual, nil
	case "source":
		return storageSource, nil
	case "prop":
		return storageProp, nil
	default:
		return storageAuto, fmt.Errorf("invalid storage kind %q (want auto, value, dual, source, or prop)", s)
	}
}

func splitHead(s string) (string, string) {
	for i, r := range s {
		if unicode.IsSpace(r) {
			return s[:i], strings.TrimSpace(s[i:])
		}
	}
	return s, ""
}

// splitBalanced splits s on whitespace outside (), [], and {}.
func splitBalanced(s string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			depth++
			cur.WriteRune(r)
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
			cur.WriteRune(r)
		default:
			if depth == 0 && unicode.IsSpace(r) {
				if cur.Len() > 0 {
					out = append(out, cur.String())
					cur.Reset()
				}
			} else {
				cur.WriteRune(r)
			}
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// splitCommaBalanced splits s on commas outside (), [], and {}.
func splitCommaBalanced(s string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			depth++
			cur.WriteRune(r)
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
			cur.WriteRune(r)
		case ',':
			if depth == 0 {
				out = append(out, cur.String())
				cur.Reset()
			} else {
				cur.WriteRune(r)
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}
