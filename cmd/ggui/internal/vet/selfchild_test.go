package vet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// selfChildFixture is a module using a ggui of a few widgets and builders.
var selfChildFixture = map[string]string{
	"ggui/go.mod": "module github.com/ironpark/ggui\n\ngo 1.24\n",
	"ggui/ggui.go": `package ggui
type Widget interface{ Layout(); Paint() }
type Build struct{}
type Size struct{ W, H float64 }
type Readable[T any] interface{ get() T }
type ComponentWidget struct{}
func (*ComponentWidget) Layout() {}
func (*ComponentWidget) Paint() {}
func (*ComponentWidget) Invalidate() {}
type IfWidget struct{ ComponentWidget }
func (w *IfWidget) Else(f func() Widget) *IfWidget { return w }
func If(c Readable[bool], f func() Widget) *IfWidget { return nil }
func View[T any, W Widget](r Readable[T], f func(T) W) Widget { return nil }
func Reactive[W Widget](f func() W) *ComponentWidget { return nil }
func Component(f func(Build) Widget) *ComponentWidget { return nil }
func Children[T any](items []T, f func(T) Widget) []Widget { return nil }
func MeasureWidget(w Widget) Size { return Size{} }
`,
	"ggui/widget/widget.go": `package widget
import "github.com/ironpark/ggui"
type BoxWidget struct{}
func (*BoxWidget) Layout() {}
func (*BoxWidget) Paint() {}
func (b *BoxWidget) Pad(float64) *BoxWidget { return b }
func (b *BoxWidget) Title() *TextWidget { return nil }
func Box(w ggui.Widget) *BoxWidget { return nil }
type TextWidget struct{}
func (*TextWidget) Layout() {}
func (*TextWidget) Paint() {}
func Text(s string) *TextWidget { return nil }
type ColumnWidget struct{}
func (*ColumnWidget) Layout() {}
func (*ColumnWidget) Paint() {}
func Column(w ...ggui.Widget) *ColumnWidget { return nil }
func List[T any](items []T, f func(T) ggui.Widget) *ColumnWidget { return nil }
type EachWidget struct{}
func (*EachWidget) Layout() {}
func (*EachWidget) Paint() {}
func (e *EachWidget) Else(f func() ggui.Widget) *EachWidget { return e }
func Each[T any](items []T, f func(int, T) ggui.Widget) *EachWidget { return nil }
type ScrollWidget struct{}
func (*ScrollWidget) Layout() {}
func (*ScrollWidget) Paint() {}
func (s *ScrollWidget) Key(any) *ScrollWidget { return s }
func Scroll(w ggui.Widget) *ScrollWidget { return nil }
`,
	"ggui/ui/ui.go": `package ui
import "github.com/ironpark/ggui"
type TableColumn struct{ Title string; Cell func(int) ggui.Widget }
func Col(title string, cell func(int) ggui.Widget) TableColumn { return TableColumn{} }
type TableWidget struct{}
func (*TableWidget) Layout() {}
func (*TableWidget) Paint() {}
func Table(cols ...TableColumn) *TableWidget { return nil }
type TableModel[T any] struct{}
func NewTableModel[T any](items []T, cols ...TableColumn) *TableModel[T] { return nil }
type DataTableWidget struct{}
func (*DataTableWidget) Layout() {}
func (*DataTableWidget) Paint() {}
func DataTable[T any](m *TableModel[T]) *DataTableWidget { return nil }
type ButtonWidget struct{}
func (*ButtonWidget) Layout() {}
func (*ButtonWidget) Paint() {}
func Button(label string, f func()) *ButtonWidget { return nil }
`,
	"app/go.mod": "module example.com/app\n\ngo 1.24\n\nreplace github.com/ironpark/ggui => ../ggui\n",
}

func vetSelfChild(t *testing.T, body string) []Diagnostic {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{"app/main.go": `package main
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
var _ = ui.Button
type page struct{ body, head ggui.Widget }
type recNodes []recNodes
type recA []recB
type recB []recA
func mkRecNodes() recNodes { return nil }
func mkRecA() recA { return nil }
func use(...any) {}
func build(on ggui.Readable[bool], p, q *page, names []string) ggui.Widget {
	var list ggui.Widget = widget.Text("files")
` + body + `
	return list
}
`}
	for _, m := range []map[string]string{selfChildFixture, files} {
		for rel, content := range m {
			full := filepath.Join(root, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	diags, err := AnalyzePaths([]string{filepath.Join(root, "app")}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return diags
}

func TestSelfChild(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"returned":              `list = ggui.View(on, func(bool) ggui.Widget { return list })`,
		"returned on a branch":  `list = ggui.View(on, func(v bool) ggui.Widget { if v { return widget.Text("") }; return list })`,
		"in a parent":           `list = ggui.Reactive(func() ggui.Widget { return widget.Box(widget.Column(widget.Text(""), list)).Pad(1) })`,
		"wrapped outside too":   `list = widget.Box(ggui.Component(func(ggui.Build) ggui.Widget { return list })).Pad(1)`,
		"by a local":            `list = ggui.View(on, func(bool) ggui.Widget { b := widget.Box(list); return b })`,
		"in a slice":            `list = ggui.View(on, func(bool) ggui.Widget { rows := []ggui.Widget{list}; return widget.Column(rows...) })`,
		"else":                  `list = ggui.If(on, func() ggui.Widget { return widget.Text("") }).Else(func() ggui.Widget { return list })`,
		"builder in a builder":  `list = ggui.If(on, func() ggui.Widget { return ggui.View(on, func(bool) ggui.Widget { return list }) })`,
		"concrete builder type": `box := widget.Box(nil); box = widget.Box(ggui.View(on, func(bool) *widget.BoxWidget { return box.Pad(2) })); use(box)`,
		"a field":               `p.body = ggui.View(on, func(bool) ggui.Widget { return widget.Box(p.body) })`,
		"a table's cell":        `list = ui.Table(ui.Col("", func(int) ggui.Widget { return list }))`,
		"datatable model cell":  `list = ui.DataTable(ui.NewTableModel(names, ui.Col("", func(int) ggui.Widget { return list })))`,
		"each else":             `list = widget.Each(names, func(int, string) ggui.Widget { return widget.Text("") }).Else(func() ggui.Widget { return list })`,
		"mixed short decl":      `list, n := ggui.View(on, func(bool) ggui.Widget { return list }), 1; use(n)`,
		"handler assigns later": `list = ggui.Reactive(func() ggui.Widget { return widget.Column(list, ui.Button("reset", func() { list = nil })) })`,
	} {
		t.Run(name, func(t *testing.T) {
			diags := vetSelfChild(t, body)
			if len(diags) != 1 || diags[0].Check != "selfchild" {
				t.Fatalf("want 1 selfchild diagnostic, got %+v", diags)
			}
			if name == "a field" && !strings.Contains(diags[0].Msg, "places p.body,") {
				t.Errorf("the message does not name the field: %s", diags[0].Msg)
			}
		})
	}
}

func TestSelfChildAllows(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"another variable":        `view := ggui.View(on, func(bool) ggui.Widget { return list }); list = view`,
		"no builder":              `list = widget.Box(list)`,
		"a builder run at once":   `list = widget.List(names, func(string) ggui.Widget { return widget.Box(list) })`,
		"children built at once":  `list = widget.Column(ggui.Children(names, func(string) ggui.Widget { return list })...)`,
		"a handler":               `list = ggui.Reactive(func() ggui.Widget { return ui.Button("", func() { use(list) }) })`,
		"a method for effect":     `c := ggui.Component(nil); c = ggui.Component(func(ggui.Build) ggui.Widget { c.Invalidate(); return widget.Text("") }); use(c)`,
		"a part of it":            `box := widget.Box(nil); box = widget.Box(ggui.View(on, func(bool) ggui.Widget { return widget.Box(box.Title()) })); use(box)`,
		"measured":                `list = ggui.View(on, func(bool) ggui.Widget { s := ggui.MeasureWidget(list); use(s); return widget.Text("") })`,
		"a key":                   `shown := map[ggui.Widget]*widget.TextWidget{}; list = ggui.Reactive(func() ggui.Widget { return shown[list] })`,
		"assigned in the builder": `list = ggui.View(on, func(bool) ggui.Widget { list = widget.Text(""); return list })`,
		"shadowed":                `list = ggui.View(on, func(bool) ggui.Widget { list := widget.Text(""); return list })`,
		"another value's field":   `p.body = ggui.View(on, func(bool) ggui.Widget { return q.body })`,
		"another field":           `p.body = ggui.View(on, func(bool) ggui.Widget { return p.head })`,
		"recursive slice types":   `list = ggui.View(on, func(bool) ggui.Widget { _ = mkRecNodes(); _ = mkRecA(); return widget.Text("") })`,
		"scroll key":              `list = ggui.Reactive(func() ggui.Widget { return widget.Scroll(widget.Text("x")).Key(list) })`,
	} {
		t.Run(name, func(t *testing.T) {
			if diags := vetSelfChild(t, body); len(diags) != 0 {
				t.Fatalf("want none, got %+v", diags)
			}
		})
	}
}
