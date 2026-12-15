package widget_test

import (
	"image/color"
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/widget"
)

func checkPlacements(t *testing.T, root, leaf ggui.Widget, size ggui.Size, want ...ggui.Rect) {
	t.Helper()
	p := ggui.NewProbe(root, size).Strict()
	defer p.Close()
	var got []ggui.Rect
	p.OnInspect(func(f *inspect.Frame) {
		got = got[:0]
		for _, node := range f.Nodes {
			if node.Instance == leaf {
				got = append(got, node.Rect)
			}
		}
	})
	p.Frame()
	if !slices.Equal(got, want) {
		t.Fatalf("painted rectangles %v, want %v", got, want)
	}
}

func TestSharedCenterPlacements(t *testing.T) {
	leaf := widget.EmptyBox().Size(20, 20)
	shared := widget.Center(leaf)
	root := widget.Row(widget.Box(shared).Width(100).Height(40), widget.Box(shared).Width(200).Height(40))
	checkPlacements(t, root, leaf, ggui.Sz(300, 40), ggui.Rct(ggui.Pt(40, 10), ggui.Sz(20, 20)), ggui.Rct(ggui.Pt(190, 10), ggui.Sz(20, 20)))
}

func TestSharedSeparatorPlacements(t *testing.T) {
	sep := widget.EmptyBox().Size(1, 16).Fill(color.RGBA{R: 255, A: 255})
	a, b := widget.EmptyBox().Size(30, 16), widget.EmptyBox().Size(40, 16)
	checkPlacements(t, widget.Row(a, sep, b, sep), sep, ggui.Sz(72, 16), ggui.Rct(ggui.Pt(30, 0), ggui.Sz(1, 16)), ggui.Rct(ggui.Pt(71, 0), ggui.Sz(1, 16)))
}

// A second measurement rewrites the scratch rectangles of each engine.
// The first placement must retain its own copy, including every stack layer.
func TestSharedContainerPlacements(t *testing.T) {
	for _, tc := range []struct {
		name string
		wrap func(ggui.Widget) ggui.Widget
	}{
		{"box", func(w ggui.Widget) ggui.Widget { return widget.Box(w).Clip() }},
		{"row", func(w ggui.Widget) ggui.Widget { return widget.Row(widget.Expanded(w)) }},
		{"column", func(w ggui.Widget) ggui.Widget { return widget.Column(w).Stretch() }},
		{"grid", func(w ggui.Widget) ggui.Widget { return widget.Grid(1, w) }},
		{"wrap", func(w ggui.Widget) ggui.Widget { return widget.Wrap(w) }},
		{"stack", func(w ggui.Widget) ggui.Widget { return widget.Stack(w) }},
		{"under", func(w ggui.Widget) ggui.Widget { return widget.Stack(widget.EmptyBox()).Expand().Under(w) }},
		{"over", func(w ggui.Widget) ggui.Widget { return widget.Stack(widget.EmptyBox()).Expand().Over(w) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			leaf := widget.EmptyBox().Size(500, 40)
			shared := tc.wrap(leaf)
			root := widget.Row(widget.Box(shared).Size(100, 40), widget.Box(shared).Size(200, 40))
			checkPlacements(t, root, leaf, ggui.Sz(300, 40),
				ggui.Rct(ggui.Pt(0, 0), ggui.Sz(100, 40)),
				ggui.Rct(ggui.Pt(100, 0), ggui.Sz(200, 40)))
		})
	}
}

// Both children have the same immediate (box, 0) slot. Only the outer
// path distinguishes them. Exercise standalone layout without a Probe cache.
func TestSharedNestedPlacementWithoutCache(t *testing.T) {
	var xs []float64
	leaf := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(ggui.Sz(20, 20))
	}, func(_ *ggui.Canvas, r ggui.Rect) { xs = append(xs, r.Origin.X) })
	shared := widget.Box(widget.Center(leaf))
	root := widget.Box(widget.Row(widget.Box(shared).Size(100, 40), widget.Box(shared).Size(200, 40)))
	size := ggui.MeasureWidget(root, ggui.Tight(ggui.Sz(300, 40)), ggui.Env{})
	var dst *ggui.Canvas
	dst.Paint(root, ggui.Rect{Size: size})
	if !slices.Equal(xs, []float64{40, 190}) {
		t.Fatalf("painted x coordinates %v, want [40 190]", xs)
	}
}
