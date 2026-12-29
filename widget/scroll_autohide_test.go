package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestScrollAutoHideFadesAndRests(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		always := ggui.State(false)
		var ctrl ScrollController
		p := ggui.NewWindowProbe(func() ggui.Widget {
			s := Scroll(EmptyBox().Size(800, 800)).
				Bar(color.NRGBA{R: 120, G: 120, B: 120, A: 255}).
				AutoHide().
				Gutter().
				Controller(&ctrl)
			if horizontal {
				s.Horizontal()
			}
			return ggui.Reactive(func() ggui.Widget {
				return ggui.Provide(AlwaysShowScrollbars, reactive.Get(always), s)
			})
		}, ggui.Sz(100, 100))
		t.Cleanup(p.Close)

		p.Step(0)
		ctrl.JumpTo(40)
		f := p.Step(time.Millisecond)
		if f.Wake.IsZero() {
			t.Fatalf("horizontal=%v: expected hold wake after scroll", horizontal)
		}
		for range 8 {
			p.Step(100 * time.Millisecond)
		}
		for range 4 {
			p.Step(100 * time.Millisecond)
		}
		if f = p.Step(time.Millisecond); f.Next || !f.Wake.IsZero() {
			t.Fatalf("horizontal=%v: idle scroll should rest, got frame=%+v", horizontal, f)
		}
		reactive.Set(always, true)
		p.Step(time.Millisecond)
		if ctrl.Offset() != 40 {
			t.Fatalf("horizontal=%v: offset = %v, want 40", horizontal, ctrl.Offset())
		}
	}
}
