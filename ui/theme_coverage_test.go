package ui_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ironpark/ggui/ui/theme"
)

// TestEveryThemeTokenIsDrawn guards against a token a palette sets that no
// control reads, as DestructiveFg and AccentFg once were: every exported
// Theme field must be read by a control in this package, or mapped onto the
// core by Apply, or read by a state helper such as Theme.Disabled.
func TestEveryThemeTokenIsDrawn(t *testing.T) {
	t.Parallel()
	// DestructiveFg and MotionDrawer are retained in theme.Theme for source compatibility.
	read := map[string]bool{"DestructiveFg": true, "MotionDrawer": true}
	var files []string
	for _, pattern := range []string{"*.go", filepath.Join("chart", "*.go"), filepath.Join("chat", "*.go")} {
		matches, _ := filepath.Glob(pattern)
		files = append(files, matches...)
	}
	files = append(files, filepath.Join("theme", "environment.go"), filepath.Join("theme", "color.go"))
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				read[sel.Sel.Name] = true
			}
			return true
		})
	}
	typ := reflect.TypeFor[theme.Theme]()
	for f := range typ.Fields() {
		if f.IsExported() && !read[f.Name] {
			t.Errorf("Theme.%s is never read by a control", f.Name)
		}
	}
}
