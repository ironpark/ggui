package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type uiScopeCustomNode struct {
	c ggui.ChildSlot
}

func (n *uiScopeCustomNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	s := lc.Measure(n.c, c)
	lc.Place(n.c, ggui.Point{})
	return s
}

func (n *uiScopeCustomNode) Paint(pc *ggui.Paint) { pc.Child(n.c) }

// ui.Tree rows mounted via Scope.MountBuildAs must dispose Custom nodes when
// nodes are removed.
func TestTreeDisposesCustomNodesOnRowRemoval(t *testing.T) {
	t.Parallel()
	type item struct {
		id   string
		kids []item
	}
	roots := ggui.State([]item{
		{id: "a", kids: []item{{id: "a1"}, {id: "a2"}}},
		{id: "b"},
	})
	made, gone := 0, 0
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		return ui.Tree(
			roots,
			func(it item) string { return it.id },
			func(it item) []item { return it.kids },
			func(it ggui.Readable[item]) ggui.Widget {
				return widget.Box(ggui.Custom(func(m *ggui.Mount) *uiScopeCustomNode {
					made++
					m.OnCleanup(func() { gone++ })
					return &uiScopeCustomNode{m.Slot(widget.Text(reactive.Peek(it).id))}
				}))
			},
		).Expanded(map[string]bool{"a": true}).Height(200)
	}), ggui.Sz(240, 240))
	defer p.Close()
	p.Frame()

	if made != 4 || gone != 0 {
		t.Fatalf("initial tree: made=%d gone=%d, want 4/0", made, gone)
	}

	p.Do(ggui.SetTo(roots, []item{{id: "b"}}))
	p.Frame()

	if made != 4 || gone != 3 {
		t.Fatalf("after removing branch a: made=%d gone=%d, want 4/3", made, gone)
	}
}

// Closing an EditorTab disposes any Custom node mounted inside its icon slot.
func TestEditorTabDisposesCustomNodesWhenClosed(t *testing.T) {
	t.Parallel()
	tabs := ggui.State([]string{"one.go", "two.go"})
	made, gone := 0, 0
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		return widget.EachKeyed(tabs, func(s string) string { return s }, func(_ ggui.Build, k string, _ ggui.Source[string]) ggui.Widget {
			return ui.EditorTab(k, func() {}).Icon(ggui.Custom(func(m *ggui.Mount) *uiScopeCustomNode {
				made++
				m.OnCleanup(func() { gone++ })
				return &uiScopeCustomNode{m.Slot(widget.Text("*"))}
			}))
		}).Horizontal()
	}), ggui.Sz(400, 48))
	defer p.Close()
	p.Frame()

	if made != 2 || gone != 0 {
		t.Fatalf("initial tabs: made=%d gone=%d, want 2/0", made, gone)
	}

	p.Do(ggui.SetTo(tabs, []string{"two.go"}))
	p.Frame()

	if made != 2 || gone != 1 {
		t.Fatalf("after closing tab one.go: made=%d gone=%d, want 2/1", made, gone)
	}
}
