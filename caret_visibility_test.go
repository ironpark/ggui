package ggui

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui/internal/reactive"
)

func TestReportCaretVisibilityAndOcclusion(t *testing.T) {
	t.Parallel()

	t.Run("visible caret not covered by disjoint or transparent fills", func(t *testing.T) {
		var c Canvas
		c.fs().logical = Sz(200, 100)
		c.fs().beginPass(nil)
		c.ReportCaret(Rct(Pt(20, 30), Sz(1, 16)))
		c.FillRect(Rct(Pt(100, 0), Sz(100, 100)), color.NRGBA{R: 255, A: 255})
		c.FillRect(Rct(Pt(0, 0), Sz(200, 100)), color.NRGBA{R: 0, A: 0})
		c.Invisible().FillRect(Rct(Pt(0, 0), Sz(200, 100)), color.NRGBA{R: 255, A: 255})
		c.Layer(LayerOptions{Fade: 1}, func(layer *Canvas) {
			layer.FillRect(Rct(Pt(0, 0), Sz(200, 100)), color.NRGBA{R: 255, A: 255})
		})
		f := c.fs()
		if !f.caretReported || f.caretOccluded || f.caretRect != Rct(Pt(20, 30), Sz(1, 16)) {
			t.Fatalf("got reported=%v occluded=%v rect=%+v", f.caretReported, f.caretOccluded, f.caretRect)
		}
	})

	t.Run("clipped out of view marks caret occluded", func(t *testing.T) {
		var c Canvas
		c.fs().logical = Sz(200, 100)
		c.fs().beginPass(nil)
		c.Clip(Rct(Pt(0, 50), Sz(200, 50))).ReportCaret(Rct(Pt(20, 10), Sz(1, 16)))
		f := c.fs()
		if !f.caretReported || !f.caretOccluded || !f.caretRect.Empty() {
			t.Fatalf("expected clipped caret occluded, got reported=%v occluded=%v rect=%+v", f.caretReported, f.caretOccluded, f.caretRect)
		}
	})

	t.Run("covered by later fill marks caret occluded", func(t *testing.T) {
		var c Canvas
		c.fs().logical = Sz(200, 100)
		c.fs().beginPass(nil)
		c.ReportCaret(Rct(Pt(20, 30), Sz(1, 16)))
		c.FillRoundRect(Rct(Pt(10, 20), Sz(80, 40)), 6, color.NRGBA{R: 30, G: 30, B: 30, A: 255})
		f := c.fs()
		if !f.caretReported || !f.caretOccluded {
			t.Fatalf("expected covered caret occluded, got reported=%v occluded=%v", f.caretReported, f.caretOccluded)
		}
	})

	t.Run("covered by later backdrop blur marks caret occluded", func(t *testing.T) {
		var c Canvas
		c.fs().logical = Sz(200, 100)
		c.fs().beginPass(nil)
		c.ReportCaret(Rct(Pt(20, 30), Sz(1, 16)))
		c.BackdropBlur(Rct(Pt(0, 0), Sz(200, 100)), 0, 8)
		f := c.fs()
		if !f.caretReported || !f.caretOccluded {
			t.Fatalf("expected blurred caret occluded, got reported=%v occluded=%v", f.caretReported, f.caretOccluded)
		}
	})

	t.Run("caret inside invisible canvas is occluded", func(t *testing.T) {
		var c Canvas
		c.fs().logical = Sz(200, 100)
		c.fs().beginPass(nil)
		c.Invisible().ReportCaret(Rct(Pt(20, 30), Sz(1, 16)))
		f := c.fs()
		if !f.caretReported || !f.caretOccluded {
			t.Fatalf("expected invisible caret occluded, got reported=%v occluded=%v", f.caretReported, f.caretOccluded)
		}
		if _, ok := c.CaretRect(); ok {
			t.Fatal("CaretRect() reported visible for invisible canvas")
		}
	})

	t.Run("Canvas.CaretRect reads back reported caret and hides when occluded", func(t *testing.T) {
		var c Canvas
		c.fs().logical = Sz(200, 100)
		c.fs().beginPass(nil)
		if _, ok := c.CaretRect(); ok {
			t.Fatal("CaretRect() reported visible before ReportCaret")
		}
		want := Rct(Pt(20, 30), Sz(1, 16))
		c.ReportCaret(want)
		if got, ok := c.CaretRect(); !ok || got != want {
			t.Fatalf("CaretRect() = (%+v, %v), want (%+v, true)", got, ok, want)
		}
		c.FillRect(Rct(Pt(10, 20), Sz(50, 40)), color.NRGBA{A: 255})
		if _, ok := c.CaretRect(); ok {
			t.Fatal("CaretRect() reported visible after covering fill")
		}
	})
}

func TestEmptyFocusTrapBlursPreviousFocus(t *testing.T) {
	t.Parallel()
	blurred := 0
	bg := &spyKey{onEvent: func(ev KeyEvent) {
		if ev.Kind == KeyBlur {
			blurred++
		}
	}}
	open := State(false)
	tree := FromFuncs(
		func(c Constraints, _ Env) Size { return c.Constrain(Sz(200, 100)) },
		func(dst *Canvas, r Rect) {
			dst.HitKey(Rct(Pt(10, 10), Sz(80, 24)), bg)
			if reactive.Peek(open) {
				dst.Overlay(func(dst *Canvas) {
					dst.FocusTrap("empty-modal", func() { reactive.Set(open, false) }, func(dst *Canvas) {
						dst.HitPointer(r, spyPointer{})
						dst.FillRect(r, color.NRGBA{A: 128})
					})
				})
			}
		},
	)
	p := NewProbe(tree, Sz(200, 100))
	defer p.Close()

	p.Click(Pt(20, 20))
	p.Frame()
	if p.input.focused == nil {
		t.Fatal("background key handler did not receive focus")
	}

	reactive.Set(open, true)
	p.Frame()        // paints the empty FocusTrap
	p.Move(Pt(0, 0)) // triggers dispatch -> updateTrap
	if blurred != 1 {
		t.Fatalf("blurred = %d, want 1 when empty FocusTrap opened", blurred)
	}
	if p.input.focused != nil {
		t.Fatal("focus remained on background widget behind empty FocusTrap")
	}
}

type spyPointer struct{}

func (spyPointer) HandlePointer(PointerEvent) bool { return true }

type spyKey struct {
	onEvent func(KeyEvent)
}

func (s *spyKey) HandleKey(ev KeyEvent) {
	if s.onEvent != nil {
		s.onEvent(ev)
	}
}
