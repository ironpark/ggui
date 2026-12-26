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

// Reads at other bounds with every step that no painted region holds do not
// pile up either: a whole frame now and then starts over. One is not due more
// often for a window that reads much.
func TestReadsNoRegionHoldsDoNotPileUp(t *testing.T) {
	still := State(1.0)
	for name, tc := range map[string]struct {
		read  func(dst *Canvas, x float64)
		whole int // the most whole frames of 500
	}{
		"clipped": {func(dst *Canvas, x float64) {
			paintOnly(dst.Clip(Rct(Pt(0, 0), Sz(200, 40))), Rct(Pt(-x, 0), Sz(350, 20)), still)
		}, 8},
		"larger than what moves": {func(dst *Canvas, x float64) { paintOnly(dst, Rct(Pt(150+x, 0), Sz(20, 100)), still) }, 8},
		"with no size":           {func(dst *Canvas, x float64) { paintOnly(dst, Rct(Pt(x, 0), Sz(0, 20)), still) }, 8},
		"many, and still": {func(dst *Canvas, _ float64) {
			for i := range 300 {
				paintOnly(dst, Rct(Pt(float64(i), 0), Sz(20, 100)), still)
			}
		}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			_, ps := probesOf(t, Sz(600, 400), func() Widget {
				return Component(func(Build) Widget {
					tl := Timeline(time.Second).Repeat(-1)
					tl.Play()
					return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(c.Max()) }, func(dst *Canvas, _ Rect) {
						tc.read(dst, 100*paintOnly(dst, Rct(Point{}, Sz(200, 40)), tl))
					})
				})
			})
			p := ps[0]
			first, whole := len(p.w.paintDeps), 0
			for i := range 500 {
				if p.Step(16700*time.Microsecond).Painted != FramePartial {
					whole++
				}
				if n := len(p.w.paintDeps); n > 2*first+70 {
					t.Fatalf("after %d frames %d reads are kept, the first made %d", i+1, n, first)
				}
			}
			if whole > tc.whole {
				t.Errorf("%d of 500 frames were not painted in part, want at most %d", whole, tc.whole)
			}
		})
	}
}
