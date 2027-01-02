package transition_test

import (
	"math"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/transition"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestPresetsSampleEndpointsAndMidpoints(t *testing.T) {
	t.Parallel()
	sz := ggui.Sz(200, 100)
	d := 200 * time.Millisecond

	fade := transition.Fade(d).WithEasing(ggui.EaseLinear)
	if f0 := fade.Sample(0, sz); !near(f0.Fade, 1) || !near(f0.Scale, 1) {
		t.Fatalf("Fade(0) = %+v", f0)
	}
	if f1 := fade.Sample(1, sz); !f1.IsIdentity() {
		t.Fatalf("Fade(1) = %+v, want identity", f1)
	}

	fly := transition.Fly(40, -20, d).WithEasing(ggui.EaseLinear)
	if f := fly.Sample(0.5, sz); !near(f.Fade, 0.5) || !near(f.Offset.X, 20) || !near(f.Offset.Y, -10) {
		t.Fatalf("Fly(0.5) = %+v", f)
	}

	flyPct := transition.FlyPercent(1, -0.5, d).WithEasing(ggui.EaseLinear)
	if f := flyPct.Sample(0, sz); !near(f.Fade, 1) || !near(f.Offset.X, 200) || !near(f.Offset.Y, -50) {
		t.Fatalf("FlyPercent(0) = %+v", f)
	}

	slide := transition.Slide(30, 0, d).WithEasing(ggui.EaseLinear)
	if f := slide.Sample(0, sz); f.Fade != 0 || !near(f.Offset.X, 30) {
		t.Fatalf("Slide(0) = %+v, want no fade", f)
	}

	slidePct := transition.SlidePercent(1, 0, d).WithEasing(ggui.EaseLinear)
	if f := slidePct.Sample(0.25, sz); f.Fade != 0 || !near(f.Offset.X, 150) {
		t.Fatalf("SlidePercent(0.25) = %+v", f)
	}

	sc := transition.Scale(0.8, d).WithEasing(ggui.EaseLinear)
	if f := sc.Sample(0.5, sz); !near(f.Fade, 0.5) || !near(f.Scale, 0.9) || f.Origin != ggui.Pt(0.5, 0.5) {
		t.Fatalf("Scale(0.5) = %+v", f)
	}

	scAt := transition.ScaleAt(0.5, 0.5, 0, d).WithEasing(ggui.EaseLinear)
	if f := scAt.Sample(0, sz); !near(f.Scale, 0.5) || f.Origin != ggui.Pt(0.5, 0) {
		t.Fatalf("ScaleAt(0) = %+v", f)
	}

	bl := transition.Blur(8, d).WithEasing(ggui.EaseLinear)
	if f := bl.Sample(0.5, sz); !near(f.Fade, 0.5) || !near(f.Blur, 4) {
		t.Fatalf("Blur(0.5) = %+v", f)
	}
	if !bl.Sample(1, sz).IsIdentity() {
		t.Fatal("Blur(1) should be identity")
	}

	withDelay := fade.WithDelay(50 * time.Millisecond).WithDuration(150 * time.Millisecond)
	if got := withDelay.TotalDuration(); got != 200*time.Millisecond {
		t.Fatalf("TotalDuration = %v, want 200ms", got)
	}
	if !(ggui.Transition{}).IsZero() || fade.IsZero() {
		t.Fatal("IsZero mismatch")
	}

	// PaintBounds includes slide reach and blur expansion.
	r := ggui.Rct(ggui.Pt(10, 10), sz)
	slideReach := slidePct.PaintBounds(r)
	if slideReach.Origin.X != 10 || slideReach.Size.W < 400 {
		t.Fatalf("SlidePercent PaintBounds = %v, want width >= 400", slideReach)
	}
	blurReach := bl.PaintBounds(r)
	if blurReach.Origin.X > 10-20 || blurReach.Size.W < 200+40 {
		t.Fatalf("Blur PaintBounds = %v, want 3*sigma expansion", blurReach)
	}

	// Frame Lerp interpolates smoothly for asymmetric interruptions.
	mid := ggui.TransitionFrame{Fade: 0.2, Offset: ggui.Pt(10, 0), Scale: 0.8, Origin: ggui.Pt(0.5, 0.5)}.
		Lerp(ggui.TransitionFrame{Fade: 1.0, Offset: ggui.Pt(0, 20), Scale: 1.0, Origin: ggui.Pt(0.5, 0.5)}, 0.5)
	if !near(mid.Fade, 0.6) || !near(mid.Offset.X, 5) || !near(mid.Offset.Y, 10) || !near(mid.Scale, 0.9) {
		t.Fatalf("Lerp(0.5) = %+v", mid)
	}
}
