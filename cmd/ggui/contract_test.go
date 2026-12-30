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
	"github.com/ironpark/ggui/cmd/ggui/internal/vet"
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
			{
				name:      "webview2_marker",
				rootFile:  filepath.Join(root, "webview.go"),
				rootConst: "webViewMarker",
				cliFile:   filepath.Join("internal", "webview2", "webview2.go"),
				cliConst:  "Marker",
			},
			{
				name:      "remote_socket_env",
				rootFile:  filepath.Join(root, "internal", "platform", "remotedisplay", "on.go"),
				rootConst: "envSocket",
				cliFile:   filepath.Join("internal", "dev", "native.go"),
				cliConst:  "remoteSocketEnv",
			},
			{
				name:      "viewer_cmd_building",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "cmdBuilding",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "Building",
			},
			{
				name:      "viewer_cmd_build_failed",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "cmdBuildFailed",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "BuildFailed",
			},
			{
				name:      "viewer_cmd_app_exited",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "cmdAppExited",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "AppExited",
			},
			{
				name:      "viewer_cmd_clear",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "cmdClear",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "Clear",
			},
			{
				name:      "viewer_cmd_quit",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "cmdQuit",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "Quit",
			},
			{
				name:      "viewer_ev_ready",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "evReady",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "Ready",
			},
			{
				name:      "viewer_ev_app_attached",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "evAppAttached",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "AppAttached",
			},
			{
				name:      "viewer_ev_first_frame",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "evFirstFrame",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "FirstFrame",
			},
			{
				name:      "viewer_ev_app_detached",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "evAppDetached",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "AppDetached",
			},
			{
				name:      "viewer_ev_window_closed",
				rootFile:  filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootConst: "evWindowClosed",
				cliFile:   filepath.Join("internal", "viewer", "process.go"),
				cliConst:  "WindowClosed",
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

		t.Run("buildIDVar_matches_appid_buildID", func(t *testing.T) {
			cliVar := parseConstLiteral(t, filepath.Join("internal", "build", "build.go"), "buildIDVar")
			wantVar := scaffold.GGUI + ".buildID"
			if cliVar != wantVar {
				t.Errorf("internal/build/build.go const buildIDVar = %q, want %q", cliVar, wantVar)
			}
			assertStringVar(t, filepath.Join(root, "appid.go"), "buildID")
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

		// Viewer protocol structs in cmd/ggviewer/control.go carry extra -debug
		// fields beyond the subset sent/received by cmd/ggui/internal/viewer.
		subsetCases := []struct {
			name     string
			rootFile string
			rootType string
			cliFile  string
			cliType  string
		}{
			{
				name:     "viewer.Command",
				rootFile: filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootType: "command",
				cliFile:  filepath.Join("internal", "viewer", "process.go"),
				cliType:  "Command",
			},
			{
				name:     "viewer.Event",
				rootFile: filepath.Join(root, "cmd", "ggviewer", "control.go"),
				rootType: "event",
				cliFile:  filepath.Join("internal", "viewer", "process.go"),
				cliType:  "Event",
			},
		}
		for _, tc := range subsetCases {
			t.Run(tc.name, func(t *testing.T) {
				rootTags := parseStructJSONTags(t, tc.rootFile, tc.rootType)
				cliTags := parseStructJSONTags(t, tc.cliFile, tc.cliType)
				for field, cliTag := range cliTags {
					rootTag, ok := rootTags[field]
					if !ok || rootTag != cliTag {
						t.Errorf("JSON struct tag mismatch for %s.%s: root=%q (present=%v), cli=%q",
							tc.cliType, field, rootTag, ok, cliTag)
					}
				}
			})
		}
	})

	t.Run("vet_fallback_symbols", func(t *testing.T) {
		pkgCache := make(map[string]*parsedPackageDecls)
		loadPkg := func(importPath string) *parsedPackageDecls {
			if p, ok := pkgCache[importPath]; ok {
				return p
			}
			rel := strings.TrimPrefix(importPath, scaffold.GGUI)
			rel = strings.TrimPrefix(rel, "/")
			dir := root
			if rel != "" {
				dir = filepath.Join(root, filepath.FromSlash(rel))
			}
			p := parsePackageDecls(t, dir)
			pkgCache[importPath] = p
			return p
		}

		for pkgPath, syms := range vet.FallbackSymbols() {
			p := loadPkg(pkgPath)
			for _, sym := range syms {
				if !p.decls[sym] {
					t.Errorf("vet.FallbackSymbols[%q] contains non-existent symbol %q", pkgPath, sym)
				}
			}
		}

		for pkgPath, byRecv := range vet.FallbackMethods() {
			p := loadPkg(pkgPath)
			for recv, methods := range byRecv {
				if !p.decls[recv] {
					t.Errorf("vet.FallbackMethods[%q] references non-existent type %q", pkgPath, recv)
					continue
				}
				for _, m := range methods {
					if !p.hasMethod(recv, m) {
						t.Errorf("vet.FallbackMethods[%q][%q] contains non-existent method %q", pkgPath, recv, m)
					}
				}
			}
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

// assertStringVar verifies that path declares a package-level `var name string`
// (required for Go linker `-ldflags -X` string injection).
func assertStringVar(t *testing.T, path, name string) {
	t.Helper()
	f := parseGoFile(t, path)
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, ident := range vs.Names {
				if ident.Name != name {
					continue
				}
				if id, ok := vs.Type.(*ast.Ident); ok && id.Name == "string" {
					return
				}
				t.Fatalf("var %s in %s has type %T, want string", name, path, vs.Type)
			}
		}
	}
	t.Fatalf("var %s string not found in %s", name, path)
}

type parsedPackageDecls struct {
	decls   map[string]bool
	methods map[string]map[string]bool
	embeds  map[string][]string
}

func (p *parsedPackageDecls) hasMethod(typeName, method string) bool {
	visited := make(map[string]bool)
	queue := []string{typeName}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if visited[cur] {
			continue
		}
		visited[cur] = true
		if p.methods[cur][method] {
			return true
		}
		queue = append(queue, p.embeds[cur]...)
	}
	return false
}

func parsePackageDecls(t *testing.T, dir string) *parsedPackageDecls {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading package dir %s: %v", dir, err)
	}
	res := &parsedPackageDecls{
		decls:   make(map[string]bool),
		methods: make(map[string]map[string]bool),
		embeds:  make(map[string][]string),
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", filepath.Join(dir, name), err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					res.decls[d.Name.Name] = true
					continue
				}
				if len(d.Recv.List) == 1 {
					if recvName := baseTypeIdent(d.Recv.List[0].Type); recvName != "" {
						if res.methods[recvName] == nil {
							res.methods[recvName] = make(map[string]bool)
						}
						res.methods[recvName][d.Name.Name] = true
					}
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						res.decls[s.Name.Name] = true
						switch ty := s.Type.(type) {
						case *ast.StructType:
							for _, field := range ty.Fields.List {
								if len(field.Names) == 0 {
									if emb := baseTypeIdent(field.Type); emb != "" {
										res.embeds[s.Name.Name] = append(res.embeds[s.Name.Name], emb)
									}
								}
							}
						case *ast.InterfaceType:
							for _, field := range ty.Methods.List {
								if len(field.Names) == 0 {
									if emb := baseTypeIdent(field.Type); emb != "" {
										res.embeds[s.Name.Name] = append(res.embeds[s.Name.Name], emb)
									}
									continue
								}
								for _, ident := range field.Names {
									if res.methods[s.Name.Name] == nil {
										res.methods[s.Name.Name] = make(map[string]bool)
									}
									res.methods[s.Name.Name][ident.Name] = true
								}
							}
						}
					case *ast.ValueSpec:
						for _, ident := range s.Names {
							res.decls[ident.Name] = true
						}
					}
				}
			}
		}
	}
	return res
}

func baseTypeIdent(expr ast.Expr) string {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}
