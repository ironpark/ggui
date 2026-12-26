package ggui

import (
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

// An animation painted in part, its widget reading at other bounds with every
// step, keeps the reads of the last frame alone, and paints where it was and
// is rather than everywhere it has been.
func TestAnEndlessAnimationKeepsNoReadsOfStepsPast(t *testing.T) {
	still := State(1.0)
	_, ps := probesOf(t, Sz(400, 200), func() Widget {
		return Component(func(Build) Widget {
			tl := Timeline(time.Second).Repeat(-1)
			tl.Play()
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(c.Max()) }, func(dst *Canvas, _ Rect) {
				x := paintOnly(dst, Rect{}, tl)
				// It enters from past the window's edge.
				at := Rct(Pt(x*300-10, 10), Sz(20, 20))
				paintOnly(dst, at, tl)
				paintOnly(dst, at, still)
				paintOnly(dst, Rct(Pt(x*300, 500), Sz(20, 20)), still) // below the window
			})
		})
	})
	p := ps[0]
	most := len(p.w.paintDeps)
	for i := range 200 {
		fr := p.Step(16700 * time.Microsecond)
		if fr.Painted != FramePartial {
			t.Fatalf("frame %d was painted %v, want in part", i, fr.Painted)
		}
		if n := len(p.w.paintDeps); n > most+2 {
			t.Fatalf("after %d frames %d reads are kept, want about the %d of one", i+1, n, most)
		}
		if a := areaOf(fr.Damage); a > 60*60 {
			t.Fatalf("frame %d painted %v", i, fr.Damage)
		}
	}
	// What it read last still has the window painted.
	reactive.Set(still, 2)
	if fr := p.Step(0); fr.Painted == FrameSkipped {
		t.Error("a write to what it reads painted nothing")
	}
}
