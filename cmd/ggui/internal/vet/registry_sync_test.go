package vet

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

// A CLI-only change may not run ui's API tests. Check the compiled fallback
// maps against the public declarations without importing the UI module.
func TestUIRegistrySync(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "ui", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("cannot locate ui sources: %v", err)
	}
	constructors := maps.Clone(uiConstructors)
	entries := maps.Clone(uiEntryTypes)
	builders := maps.Clone(uiEntryConstructors)
	results := map[string]string{}
	kinds := map[string]fluentKind{}
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || !ts.Name.IsExported() {
						continue
					}
					name := ts.Name.Name
					switch {
					case name == "ToastEntry", name == "ToastMessage":
						kinds[name] = fluentToastEntry
					case name == "TabPage", name == "TableColumn",
						strings.HasSuffix(name, "Entry"), strings.HasSuffix(name, "Overlay"):
						kinds[name] = fluentEntry
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() && d.Type.Results.NumFields() == 1 {
					result := ast.Unparen(d.Type.Results.List[0].Type)
					if ptr, ok := result.(*ast.StarExpr); ok {
						result = ptr.X
					}
					// Keep the package qualifier so e.g. other.MenuEntry is distinct.
					results[d.Name.Name] = types.ExprString(stripIndexExpr(result))
				}
			}
		}
	}
	// The same type may be declared under different build tags.
	for name, kind := range kinds {
		if entries[name] != kind {
			t.Errorf("missing or wrong kind for uiEntryTypes[%q]", name)
		}
		delete(entries, name)
	}
	for name, result := range results {
		kind := kinds[result]
		if kind != fluentNone {
			if builders[name] != kind {
				t.Errorf("uiEntryConstructors[%q] must match uiEntryTypes[%q]", name, result)
			}
			delete(builders, name)
		}
		if kind != fluentNone || strings.HasSuffix(result, "Widget") {
			if !constructors[name] {
				t.Errorf("missing uiConstructors[%q]", name)
			}
			delete(constructors, name)
		}
	}
	for name := range entries {
		t.Errorf("stale uiEntryTypes[%q]", name)
	}
	for name := range builders {
		t.Errorf("stale uiEntryConstructors[%q]", name)
	}
	for name := range constructors {
		t.Errorf("stale uiConstructors[%q]", name)
	}
}
