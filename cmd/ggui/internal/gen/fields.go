package gen

import (
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"strconv"
	"strings"
)

func parseFieldsOpts(fset *token.FileSet, pos token.Pos, args string) (fieldGenModes, error) {
	if strings.TrimSpace(args) == "" {
		return fieldGenModes{Get: true, Lens: true, Read: true}, nil
	}
	var modes fieldGenModes
	for _, rawTok := range splitBalanced(args) {
		for _, tok := range strings.Split(rawTok, ",") {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			switch tok {
			case "get":
				modes.Get = true
			case "lens":
				modes.Lens = true
			case "read":
				modes.Read = true
			case "store":
				modes.Store = true
			default:
				p := fset.Position(pos)
				return fieldGenModes{}, fmt.Errorf("%s:%d: unknown gguigen:fields option %q (want get, lens, read, or store)", p.Filename, p.Line, tok)
			}
		}
	}
	if !modes.Get && !modes.Lens && !modes.Read && !modes.Store {
		return fieldGenModes{Get: true, Lens: true, Read: true}, nil
	}
	return modes, nil
}

func parseStructFieldsForGen(fset *token.FileSet, st *ast.StructType) ([]structFieldSpec, error) {
	if st.Fields == nil {
		return nil, nil
	}
	var out []structFieldSpec
	for _, field := range st.Fields.List {
		// Skip embedded (anonymous) fields.
		if len(field.Names) == 0 {
			continue
		}
		var skip, readOnly, shallow bool
		if field.Tag != nil {
			if rawTag, err := strconv.Unquote(field.Tag.Value); err == nil {
				if tagVal, ok := reflect.StructTag(rawTag).Lookup("gguigen"); ok {
					tagVal = strings.TrimSpace(tagVal)
					if tagVal == "-" {
						skip = true
					} else if tagVal != "" {
						for _, rawOpt := range strings.Split(tagVal, ",") {
							opt := strings.TrimSpace(rawOpt)
							if opt == "" {
								continue
							}
							switch opt {
							case "-":
								skip = true
							case "readonly":
								readOnly = true
							case "shallow":
								shallow = true
							default:
								p := fset.Position(field.Pos())
								return nil, fmt.Errorf("%s:%d: unknown gguigen field tag option %q (want -, readonly, or shallow)", p.Filename, p.Line, opt)
							}
						}
					}
				}
			}
		}
		if skip {
			continue
		}
		typeStr := exprToString(fset, field.Type)
		isRef := isRefTypeExpr(field.Type)
		for _, name := range field.Names {
			if name.Name == "_" {
				continue
			}
			out = append(out, structFieldSpec{
				Name:      name.Name,
				TypeExpr:  typeStr,
				ReadOnly:  readOnly,
				Shallow:   shallow,
				IsRefType: isRef,
				Pos:       name.Pos(),
			})
		}
	}
	return out, nil
}

func isRefTypeExpr(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.StarExpr, *ast.MapType, *ast.ChanType, *ast.FuncType:
		return true
	case *ast.ArrayType:
		return t.Len == nil // slice is reference/shallow; fixed array [N]T is value
	case *ast.ParenExpr:
		return isRefTypeExpr(t.X)
	default:
		return false
	}
}
