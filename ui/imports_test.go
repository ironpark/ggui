package ui_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/ironpark/ggui/internal/gfxtest"
)

// The tests paint with no renderer: see gfxtest.MainHeadless.
func TestMain(m *testing.M) { gfxtest.MainHeadless(m) }

// showsImages are the widgets that take an image to show. An image is a
// *ggfx.Image, which ggui does not rename, but they draw it through the
// Canvas like everything else.
var showsImages = []string{"avatar.go", "chat/attachment.go"}

// TestOnlyImageWidgetsImportGgfx keeps the rest of the package on ggui's own
// surface: a widget author imports one package, and what renders is ggui's
// business rather than every widget's.
func TestOnlyImageWidgetsImportGgfx(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	for name, file := range parseControlSources(t, fset, parser.ImportsOnly, true) {
		for _, imp := range file.Imports {
			if !strings.Contains(imp.Path.Value, "ggstaxx/ggfx") {
				continue
			}
			if slices.Contains(showsImages, filepath.ToSlash(name)) {
				continue
			}
			t.Errorf("%s imports %s; name it through ggui instead", fset.Position(imp.Pos()), imp.Path.Value)
		}
	}
}

// Built-in controls may use the signal engine and the widget seal. Other internals stay private.
func TestUIUsesOnlyReactiveAndWidgetSealInternals(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			switch imp.Path.Value {
			case `"github.com/ironpark/ggui/internal/reactive"`, `"github.com/ironpark/ggui/internal/widgetseal"`:
				continue
			}
			if strings.Contains(imp.Path.Value, "ironpark/ggui/internal/") {
				t.Errorf("%s imports %s; ui may only import internal/reactive and internal/widgetseal", fset.Position(imp.Pos()), imp.Path.Value)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func isInternalAPIName(name string) bool {
	if strings.HasPrefix(name, "Internal") && len(name) > len("Internal") {
		return unicode.IsUpper(rune(name[len("Internal")]))
	}
	return strings.HasPrefix(name, "GGUI") && len(name) > len("GGUI") && unicode.IsUpper(rune(name[len("GGUI")]))
}

// TestUIUsesOnlyPublicCoreAndWidgetAPIs ensures built-in controls under ui/
// only consume public APIs from ggui, widget, and ui/theme: no Internal* or
// GGUI* backdoors, no widgetseal.Token / widgetseal.Borrow calls (only
// widgetseal.Impl embedding to satisfy the sealed ggui.Widget interface), and
// no widgetseal import in ui/theme.
func TestUIUsesOnlyPublicCoreAndWidgetAPIs(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(path)
		sealAliases := map[string]bool{}
		for _, imp := range f.Imports {
			if imp.Path.Value != `"github.com/ironpark/ggui/internal/widgetseal"` {
				continue
			}
			if strings.HasPrefix(slash, "theme/") {
				t.Errorf("%s imports internal/widgetseal; ui/theme must expose and use public APIs only", fset.Position(imp.Pos()))
			}
			alias := "widgetseal"
			if imp.Name != nil {
				alias = imp.Name.Name
			}
			sealAliases[alias] = true
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := node.X.(*ast.Ident); ok && sealAliases[id.Name] {
					if node.Sel.Name != "Impl" {
						t.Errorf("%s uses %s.%s; ui may only embed widgetseal.Impl", fset.Position(node.Pos()), id.Name, node.Sel.Name)
					}
					return true
				}
				if isInternalAPIName(node.Sel.Name) {
					t.Errorf("%s references internal API %s; use a public API instead", fset.Position(node.Pos()), node.Sel.Name)
				}
			case *ast.FuncDecl:
				if isInternalAPIName(node.Name.Name) {
					t.Errorf("%s declares internal hook %s; use a public interface/API instead", fset.Position(node.Pos()), node.Name.Name)
				}
			case *ast.TypeSpec:
				if isInternalAPIName(node.Name.Name) {
					t.Errorf("%s declares internal type %s; use a public API instead", fset.Position(node.Pos()), node.Name.Name)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
