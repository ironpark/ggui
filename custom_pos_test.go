package ggui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// posNode records where it was painted and where its handlers saw events.
type posNode struct {
	size   ggui.Size
	rect   ggui.Rect
	scroll ggui.Point
	down   ggui.Point
}

func (n *posNode) Layout(_ *ggui.Layout, c ggui.Constraints) ggui.Size { return c.Constrain(n.size) }
func (n *posNode) Paint(pc *ggui.Paint)                                { n.rect = pc.Rect() }

func posProbe(size ggui.Size) (ggui.CustomWidget, **posNode) {
	var node *posNode
	w := ggui.Custom(func(m *ggui.Mount) *posNode {
		n := &posNode{size: size}
		node = n
		m.Handle(ggui.Handlers{
			Pointer: func(_ ggui.UI, ev ggui.PointerEvent) bool {
				if ev.Kind == ggui.PointerDown {
					n.down = ev.Pos
				}
				return true
			},
			Scroll: func(ev ggui.ScrollEvent) bool {
				n.scroll = ev.Pos
				return true
			},
		})
		return n
	})
	return w, &node
}

// A custom node's handlers get the pointer in window coordinates, not
// relative to the node: the node-local point is Pos minus the origin of
// the Rect it painted in.
func TestCustomHandlersPosIsWindowCoordinates(t *testing.T) {
	t.Parallel()

	t.Run("below another widget", func(t *testing.T) {
		t.Parallel()
		w, node := posProbe(ggui.Sz(100, 100))
		p := ggui.NewProbe(widget.Column(widget.EmptyBox().Size(100, 50), w), ggui.Sz(100, 150)).Loose()
		defer p.Close()
		p.Frame()

		at := ggui.Pt(10, 60)
		p.Scroll(at, ggui.Pt(0, -1))
		p.Press(at)
		n := *node
		if n.rect.Origin != ggui.Pt(0, 50) {
			t.Fatalf("painted at %+v, want origin (0,50)", n.rect)
		}
		if n.scroll != at || n.down != at {
			t.Fatalf("ScrollEvent.Pos = %+v, PointerEvent.Pos = %+v, want %+v", n.scroll, n.down, at)
		}
		if local := n.scroll.Sub(n.rect.Origin); local != ggui.Pt(10, 10) {
			t.Fatalf("Pos - Rect().Origin = %+v, want (10,10)", local)
		}
	})

	t.Run("inside a scrolled Scroll", func(t *testing.T) {
		t.Parallel()
		w, node := posProbe(ggui.Sz(100, 400))
		offset := ggui.State(30.0)
		sc := widget.Scroll(w).BindOffset(offset)
		p := ggui.NewProbe(widget.Column(widget.EmptyBox().Size(100, 50), widget.Expanded(sc)), ggui.Sz(100, 150))
		defer p.Close()
		p.Frame()

		at := ggui.Pt(10, 60)
		p.Scroll(at, ggui.Pt(0, -1))
		p.Press(at)
		n := *node
		if n.rect.Origin != ggui.Pt(0, 20) {
			t.Fatalf("painted at %+v, want origin (0,20)", n.rect)
		}
		if n.scroll != at || n.down != at {
			t.Fatalf("ScrollEvent.Pos = %+v, PointerEvent.Pos = %+v, want %+v", n.scroll, n.down, at)
		}
		if local := n.scroll.Sub(n.rect.Origin); local != ggui.Pt(10, 40) {
			t.Fatalf("Pos - Rect().Origin = %+v, want (10,40)", local)
		}
	})

	// Under a Transform, Pos is in the coordinates the node paints in there,
	// as its Rect is: scaled 2 about its corner at (0,50), the window point
	// (20,70) is (10,60) where the node paints, 10 into it each way.
	t.Run("under a Transform", func(t *testing.T) {
		t.Parallel()
		w, node := posProbe(ggui.Sz(100, 100))
		scaled := widget.Transform(w).Scale(2).Origin(0, 0)
		p := ggui.NewProbe(widget.Column(widget.EmptyBox().Size(100, 50), scaled), ggui.Sz(300, 300)).Loose()
		defer p.Close()
		p.Frame()

		at := ggui.Pt(20, 70)
		p.Scroll(at, ggui.Pt(0, -1))
		p.Press(at)
		n := *node
		if n.rect.Origin != ggui.Pt(0, 50) {
			t.Fatalf("painted at %+v, want origin (0,50)", n.rect)
		}
		if want := ggui.Pt(10, 60); n.scroll != want || n.down != want {
			t.Fatalf("ScrollEvent.Pos = %+v, PointerEvent.Pos = %+v, want %+v", n.scroll, n.down, want)
		}
		if local := n.scroll.Sub(n.rect.Origin); local != ggui.Pt(10, 10) {
			t.Fatalf("Pos - Rect().Origin = %+v, want (10,10)", local)
		}
	})
}
