package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/scaffold"
)

// TestContract statically verifies via go/parser that constants and wire-format
// structs manually mirrored in cmd/ggui stay in sync with the root ggui module.
// When cmd/ggui is tested outside a monorepo checkout, the test skips cleanly.
func TestContract(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "go.mod")); err != nil || !strings.HasPrefix(string(data), "module "+scaffold.GGUI+"\n") {
		t.Skipf("not inside a ggui checkout: %s", root)
	}

	t.Run("constants", func(t *testing.T) {
		cases := []struct {
			name      string
			rootFile  string
			rootConst string
			cliFile   string
			cliConst  string
		}{
			{
				name:      "GGUI_RECORD",
				rootFile:  filepath.Join(root, "internal", "bridge", "bridge.go"),
				rootConst: "RecordEnv",
				cliFile:   "cmd_record.go",
				cliConst:  "recordEnv",
			},
			{
				name:      "record_protocol",
				rootFile:  filepath.Join(root, "dev", "record", "request.go"),
				rootConst: "protocol",
				cliFile:   "cmd_record.go",
				cliConst:  "recordProtocol",
			},
			{
				name:      "GGUI_FRAMELOG",
				rootFile:  filepath.Join(root, "internal", "framestats", "framelog.go"),
				rootConst: "LogEnv",
				cliFile:   "cmd_frames.go",
				cliConst:  "framesEnv",
			},
			{
				name:      "GGUI_DEV_STATE",
				rootFile:  filepath.Join(root, "internal", "devstate", "devstate.go"),
				rootConst: "EnvVar",
				cliFile:   filepath.Join("internal", "dev", "keep.go"),
				cliConst:  "keepEnv",
			},
			{
				name:      "GGUI_INSTALLER_DESCRIBE",
				rootFile:  filepath.Join(root, "ship", "installer", "app.go"),
				rootConst: "DescribeEnvVar",
				cliFile:   filepath.Join("internal", "installer", "describe.go"),
				cliConst:  "DescribeEnvVar",
			},
			{
				name:      "installer_describe_protocol",
				rootFile:  filepath.Join(root, "ship", "installer", "app.go"),
				rootConst: "describeProtocol",
				cliFile:   filepath.Join("internal", "installer", "describe.go"),
				cliConst:  "describeProtocol",
			},
			{
				name:      "installer_scope_user",
				rootFile:  filepath.Join(root, "ship", "installer", "payload.go"),
				rootConst: "ScopeUser",
				cliFile:   filepath.Join("internal", "installer", "installer.go"),
				cliConst:  "ScopeUser",
			},
			{
				name:      "installer_scope_machine",
				rootFile:  filepath.Join(root, "ship", "installer", "payload.go"),
				rootConst: "ScopeMachine",
				cliFile:   filepath.Join("internal", "installer", "installer.go"),
				cliConst:  "ScopeMachine",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				rootVal := parseConstLiteral(t, tc.rootFile, tc.rootConst)
				cliVal := parseConstLiteral(t, tc.cliFile, tc.cliConst)
				if rootVal != cliVal {
					t.Errorf("%s (%s) = %q, but %s (%s) = %q",
						tc.rootConst, tc.rootFile, rootVal,
						tc.cliConst, tc.cliFile, cliVal)
				}
			})
		}

		t.Run("record_EnvVar_uses_bridge_RecordEnv", func(t *testing.T) {
			got := parseConstExpr(t, filepath.Join(root, "dev", "record", "request.go"), "EnvVar")
			if got != "bridge.RecordEnv" {
				t.Errorf("dev/record/request.go const EnvVar = %q, want %q", got, "bridge.RecordEnv")
			}
		})
	})

	t.Run("struct_json_tags", func(t *testing.T) {
		cases := []struct {
			name     string
			rootFile string
			rootType string
			cliFile  string
			cliType  string
		}{
			{
				name:     "installer.Description",
				rootFile: filepath.Join(root, "ship", "installer", "app.go"),
				rootType: "Description",
				cliFile:  filepath.Join("internal", "installer", "describe.go"),
				cliType:  "Description",
			},
			{
				name:     "installer.WindowsDescription",
				rootFile: filepath.Join(root, "ship", "installer", "app.go"),
				rootType: "WindowsDescription",
				cliFile:  filepath.Join("internal", "installer", "describe.go"),
				cliType:  "WindowsDescription",
			},
			{
				name:     "installer.MacOSDescription",
				rootFile: filepath.Join(root, "ship", "installer", "app.go"),
				rootType: "MacOSDescription",
				cliFile:  filepath.Join("internal", "installer", "describe.go"),
				cliType:  "MacOSDescription",
			},
			{
				name:     "installer.Metadata",
				rootFile: filepath.Join(root, "ship", "installer", "payload.go"),
				rootType: "Metadata",
				cliFile:  filepath.Join("internal", "windows", "installer.go"),
				cliType:  "payloadMetadata",
			},
			{
				name:     "devstate.message",
				rootFile: filepath.Join(root, "internal", "devstate", "devstate.go"),
				rootType: "message",
				cliFile:  filepath.Join("internal", "dev", "keep.go"),
				cliType:  "keepMsg",
			},
			{
				name:     "record.request",
				rootFile: filepath.Join(root, "dev", "record", "request.go"),
				rootType: "request",
				cliFile:  "cmd_record.go",
				cliType:  "recordRequest",
			},
			{
				name:     "framestats.Record",
				rootFile: filepath.Join(root, "internal", "framestats", "framelog.go"),
				rootType: "Record",
				cliFile:  "cmd_frames.go",
				cliType:  "frameRecord",
			},
			{
				name:     "record.report",
				rootFile: filepath.Join(root, "dev", "record", "request.go"),
				rootType: "report",
				cliFile:  "cmd_record.go",
				cliType:  "recordReport",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				rootTags := parseStructJSONTags(t, tc.rootFile, tc.rootType)
				cliTags := parseStructJSONTags(t, tc.cliFile, tc.cliType)
				if !maps.Equal(rootTags, cliTags) {
					t.Errorf("JSON struct tags mismatch between %s (%s) and %s (%s)\nroot: %s\ncli:  %s",
						tc.rootType, tc.rootFile, tc.cliType, tc.cliFile,
						formatTagMap(rootTags), formatTagMap(cliTags))
				}
			})
		}
	})
}

func parseGoFile(t *testing.T, path string) *ast.File {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parsing %s: %v", path, err)
	}
	return f
}

func findConstValueExpr(t *testing.T, path, name string) ast.Expr {
	t.Helper()
	f := parseGoFile(t, path)
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, ident := range vs.Names {
				if ident.Name == name {
					if i >= len(vs.Values) {
						t.Fatalf("const %s in %s has no explicit value", name, path)
					}
					return vs.Values[i]
				}
			}
		}
	}
	t.Fatalf("const %s not found in %s", name, path)
	return nil
}

func parseConstLiteral(t *testing.T, path, name string) string {
	t.Helper()
	expr := findConstValueExpr(t, path, name)
	lit, ok := expr.(*ast.BasicLit)
	if !ok {
		t.Fatalf("const %s in %s is %T, want basic literal", name, path, expr)
	}
	switch lit.Kind {
	case token.STRING:
		val, err := strconv.Unquote(lit.Value)
		if err != nil {
			t.Fatalf("unquoting const %s in %s: %v", name, path, err)
		}
		return val
	case token.INT:
		return lit.Value
	default:
		t.Fatalf("const %s in %s has unsupported literal kind %s", name, path, lit.Kind)
		return ""
	}
}

func parseConstExpr(t *testing.T, path, name string) string {
	t.Helper()
	expr := findConstValueExpr(t, path, name)
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		if id, ok := e.X.(*ast.Ident); ok {
			return id.Name + "." + e.Sel.Name
		}
	case *ast.Ident:
		return e.Name
	}
	t.Fatalf("const %s in %s has unexpected expression %T", name, path, expr)
	return ""
}

func parseStructJSONTags(t *testing.T, path, typeName string) map[string]string {
	t.Helper()
	f := parseGoFile(t, path)
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != typeName {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				t.Fatalf("type %s in %s is %T, want struct", typeName, path, ts.Type)
			}
			tags := make(map[string]string)
			for _, field := range st.Fields.List {
				if field.Tag == nil {
					continue
				}
				rawTag, err := strconv.Unquote(field.Tag.Value)
				if err != nil {
					t.Fatalf("unquoting tag on %s in %s: %v", typeName, path, err)
				}
				jsonTag := reflect.StructTag(rawTag).Get("json")
				if jsonTag == "" {
					continue
				}
				for _, ident := range field.Names {
					tags[ident.Name] = jsonTag
				}
			}
			if len(tags) == 0 {
				t.Fatalf("struct %s in %s has no json-tagged fields", typeName, path)
			}
			return tags
		}
	}
	t.Fatalf("struct %s not found in %s", typeName, path)
	return nil
}

func formatTagMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s:%q", k, m[k])
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
