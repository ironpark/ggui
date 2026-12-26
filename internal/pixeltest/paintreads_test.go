package pixeltest_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// writeBoth is a scene of w beside a tile whose fill is bound: each act
// writes the fill, which its paint alone reads, and level, which w reads as
// it paints, in one frame. before runs first.
func writeBoth(w func(level ggui.Source[float64]) ggui.Widget, before func(*ggui.WindowProbe)) walk {
	return func() (ggui.Builder, func(*ggui.WindowProbe, int) bool) {
		level, fill := ggui.State(0.0), ggui.State[color.Color](red)
		return func() ggui.Widget {
				return topLeft(widget.Row(w(level), widget.EmptyBox().Size(150, 1), widget.EmptyBox().Size(60, 30).BindFill(fill)))
			}, func(p *ggui.WindowProbe, i int) bool {
				if i == 0 {
					before(p)
					return true
				}
				reactive.Set[color.Color](fill, color.Gray{uint8(40 * i)})
				if i > 2 {
					reactive.Set(level, float64(8*i))
				}
				return i < 5
			}
	}
}

// A write that only a paint reads does not hide another, made in the same
// frame, that an open overlay reads: both show.
func TestAnOverlayShowsAWriteMadeBesideAPaintOnlyOne(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(320, 240), writeBoth(func(level ggui.Source[float64]) ggui.Widget {
		return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			return c.Constrain(ggui.Sz(40, 24))
		}, func(dst *ggui.Canvas, r ggui.Rect) {
			dst.FillRect(r, gray)
			dst.Overlay(func(dst *ggui.Canvas) {
				dst.FillRect(ggui.Rct(ggui.Pt(10, 180), ggui.Sz(20+reactive.Get(level), 20)), blue)
			})
		})
	}, func(*ggui.WindowProbe) {}))
	if c := counts(frames); c[ggui.FramePartial] < 2 || c[ggui.FrameWhole] < 3 {
		t.Errorf("frames %v, want the fill alone painted in part, and both whole", c)
	}
}

// Nor does it hide one that a widget reads only while the pointer is over
// it, which it first read in a frame painted in part.
func TestAHoveredWidgetShowsAWriteMadeBesideAPaintOnlyOne(t *testing.T) {
	frames := sameAsWholeAlong(t, ggui.Sz(320, 240), writeBoth(func(level ggui.Source[float64]) ggui.Widget {
		return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			return c.Constrain(ggui.Sz(90, 24))
		}, func(dst *ggui.Canvas, r ggui.Rect) {
			dst.FillRect(r, gray)
			if dst.PointerIn(r) {
				dst.FillRect(ggui.Rct(r.Origin, ggui.Sz(20+reactive.Get(level), 20)), blue)
			}
		})
	}, func(p *ggui.WindowProbe) { p.Move(ggui.Pt(10, 10)) }))
	if c := counts(frames); c[ggui.FramePartial] < 3 || c[ggui.FrameWhole] < 3 {
		t.Errorf("frames %v, want the hover and the fill alone painted in part, and both whole", c)
	}
}
