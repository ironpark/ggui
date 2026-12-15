package widget_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// The pointer moving over selectable text, alone or in a SelectionArea,
// paints nothing: the text takes the move so that nothing beneath answers,
// and looks the same for it.
func TestAMoveOverSelectableTextPaintsNothing(t *testing.T) {
	for name, build := range map[string]func() ggui.Widget{
		"lone": func() ggui.Widget { return widget.Text("Some selectable words").Selectable() },
		"area": func() ggui.Widget {
			return widget.SelectionArea(widget.Column(
				widget.Text("First selectable line").Selectable(),
				widget.Text("Second selectable line").Selectable(),
			))
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := ggui.NewWindowProbe(build, ggui.Sz(400, 200))
			defer p.Close()
			p.Step(0)
			p.Idle(16*time.Millisecond, time.Second)
			p.Move(ggui.Pt(4, 6))
			p.Step(16 * time.Millisecond)
			p.Idle(16*time.Millisecond, time.Second)
			for i, at := range []ggui.Point{ggui.Pt(10, 8), ggui.Pt(30, 10), ggui.Pt(60, 30), ggui.Pt(300, 150)} {
				p.Move(at)
				if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
					t.Fatalf("move %d to %v painted %v within %v", i, at, fr.Painted, fr.Damage)
				}
			}
		})
	}
}

// The pointer moving over a Pointer that keeps a hover, with nothing to
// run for the move, paints nothing past the move that entered it.
func TestAMoveOverAHoverKeptPaintsNothing(t *testing.T) {
	hovered := ggui.State(false)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return widget.Pointer(widget.EmptyBox().Size(200, 100)).OnHover(func(v bool) { reactive.Set(hovered, v) })
	}, ggui.Sz(400, 200))
	defer p.Close()
	p.Step(0)
	p.Idle(16*time.Millisecond, time.Second)
	p.Move(ggui.Pt(10, 10))
	p.Step(16 * time.Millisecond)
	p.Idle(16*time.Millisecond, time.Second)
	if !reactive.Peek(hovered) {
		t.Fatal("the move in did not hover")
	}
	for i, at := range []ggui.Point{ggui.Pt(20, 14), ggui.Pt(60, 40), ggui.Pt(150, 80)} {
		p.Move(at)
		if fr := p.Step(16 * time.Millisecond); fr.Painted != ggui.FrameSkipped {
			t.Fatalf("move %d to %v painted %v within %v", i, at, fr.Painted, fr.Damage)
		}
	}
}
