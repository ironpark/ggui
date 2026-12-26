package ggui

import (
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
)

// The report names the animation behind frames painted whole, and not one
// whose frames are painted in part.
func TestTheReportNamesTheAnimationThatMadeFramesWhole(t *testing.T) {
	named := func() (n int64) {
		for name, count := range framestats.ReadReport().Dirtiers {
			if strings.HasPrefix(name, "dirty(anim)") && strings.Contains(name, "@anim_report_test.go:") {
				n += count
			}
		}
		return n
	}
	for _, inLayout := range []bool{false, true} {
		var tw *TweenValue[float64]
		target := State(10.0)
		p := NewWindowProbe(func() Widget {
			tw = TweenOf(target, 100*time.Millisecond)
			return around(100, 100, FromFuncs(func(c Constraints, _ Env) Size {
				if inLayout {
					return c.Constrain(Sz(reactive.Get(tw), 10))
				}
				return c.Constrain(Sz(10, 10))
			}, func(dst *Canvas, r Rect) {
				if !inLayout {
					reactive.Measure(func(dep reactive.LayoutSource, _ uint64) { dst.RecordPaintRead(r, dep) }, func() { reactive.Get(tw) })
				}
			}))
		}, Sz(100, 100))
		p.Step(0)
		p.Step(16 * time.Millisecond)
		before := named()
		reactive.Set(target, 40)
		p.Step(16 * time.Millisecond) // whole, for the target, which nothing on screen reads
		whole := 0
		for _, fr := range p.Run(16*time.Millisecond, 60) {
			if fr.Painted == FrameWhole {
				whole++
			}
		}
		if got := named() - before; (got > 0) != inLayout || (whole > 0) != inLayout {
			t.Errorf("read in layout %v: %d frames whole, the animation named %d times", inLayout, whole, got)
		}
		p.Close()
	}
}
