package ggui_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestExamplesUsePublicWidgetAPI(t *testing.T) {
	err := filepath.WalkDir("examples", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			name, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if name == "github.com/ironpark/ggui/internal/widgetseal" {
				t.Errorf("%s imports %s", path, name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestExternalWidgetSeal(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	mod := fmt.Sprintf("module example.com/consumer\n\ngo 1.27.0\nrequire github.com/ironpark/ggui v0.0.0\nreplace github.com/ironpark/ggui => %q\n", filepath.ToSlash(root))
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0600); err != nil {
		t.Fatal(err)
	}
	const src = `package consumer
import "github.com/ironpark/ggui"
type direct struct{}
func (direct) Layout(ggui.Constraints,ggui.Env) ggui.Size{return ggui.Size{}}
func (direct) Paint(*ggui.Canvas,ggui.Rect){}
var _ ggui.Widget=direct{}
func bypass(w ggui.Widget){
 w.Layout(ggui.Constraints{},ggui.Env{})
 w.Paint(nil,ggui.Rect{})
}
`
	if err := os.WriteFile(filepath.Join(dir, "consumer.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-mod=mod", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("external implementation and direct calls compiled")
	}
	for _, want := range []string{"missing method GGUIWidget", "w.Layout undefined", "w.Paint undefined"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("expected %q in compiler output, got %s", want, out)
		}
	}
}
