package ggui

import (
	"fmt"
	"image/color"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

func TestTweenMovesOverItsDuration(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	tw := Tween(0.0, time.Second).Easing(EaseLinear)
	reactive.Set(tw, 100)
	t0 := time.Unix(0, 0)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(250 * time.Millisecond))
	if got := reactive.Peek(tw); got != 25 {
		t.Fatalf("value at 250ms = %v, want 25", got)
	}
	activeWorld().anims.step(t0.Add(2 * time.Second))
	if got := reactive.Peek(tw); got != 100 || len(activeWorld().anims.list) != 0 {
		t.Fatalf("value at the end = %v with %d animations still registered", got, len(activeWorld().anims.list))
	}
}

func TestTweenRetargetsFromCurrentValue(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	tw := Tween(0.0, time.Second).Easing(EaseLinear)
	reactive.Set(tw, 100)
	t0 := time.Unix(0, 0)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(500 * time.Millisecond))
	reactive.Set(tw, 0)
	activeWorld().anims.step(t0.Add(500 * time.Millisecond))
	activeWorld().anims.step(t0.Add(1000 * time.Millisecond))
	if got := reactive.Peek(tw); got != 25 {
		t.Fatalf("value = %v, want 25 (halfway back from 50)", got)
	}
	tw.Jump(7)
	activeWorld().anims.step(t0.Add(5 * time.Second))
	if reactive.Peek(tw) != 7 {
		t.Fatalf("Jump did not stick: %v", reactive.Peek(tw))
	}
}

func TestTweenDrivesEffects(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	activeWorld().anims.list = nil
	tw := Tween(0, 100*time.Millisecond)
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.Get(tw); runs++ })
	})
	defer dispose()
	reactive.Set(tw, 10)
	t0 := time.Unix(0, 0)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(50 * time.Millisecond))
	rt.Flush()
	if runs != 2 {
		t.Fatalf("effect ran %d times, want 2 after the value moved", runs)
	}
}

func TestSpringSettlesAtTarget(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	sp := Spring(0.0)
	reactive.Set(sp, 1)
	now := time.Unix(0, 0)
	overshot := false
	for i := 0; i < 600 && len(activeWorld().anims.list) > 0; i++ {
		now = now.Add(time.Second / 60)
		activeWorld().anims.step(now)
		if reactive.Peek(sp) > 1 {
			overshot = true
		}
	}
	if len(activeWorld().anims.list) != 0 || reactive.Peek(sp) != 1 {
		t.Fatalf("spring did not settle: value %v, %d running", reactive.Peek(sp), len(activeWorld().anims.list))
	}
	if !overshot {
		t.Fatal("default spring should overshoot a little")
	}
}

func TestEasingEndpoints(t *testing.T) {
	t.Parallel()
	for _, e := range []Easing{EaseLinear, EaseIn, EaseOut, EaseInOut} {
		if e(0) != 0 || e(1) != 1 {
			t.Fatalf("easing does not map 0->0 and 1->1: %v %v", e(0), e(1))
		}
	}
	if EaseInOut(0.5) != 0.5 {
		t.Fatalf("EaseInOut(0.5) = %v", EaseInOut(0.5))
	}
}

func TestMotionRetargetsMidway(t *testing.T) {
	t.Parallel()
	var m Motion
	t0 := time.Unix(0, 0)
	m.MoveTo(0, t0, 100*time.Millisecond) // first target: no animation
	if m.Value(t0) != 0 {
		t.Fatal("initial value")
	}
	m.MoveTo(1, t0, 100*time.Millisecond)
	mid := m.Value(t0.Add(50 * time.Millisecond))
	if mid <= 0 || mid >= 1 {
		t.Fatalf("mid = %v", mid)
	}
	m.MoveTo(0, t0.Add(50*time.Millisecond), 100*time.Millisecond)
	if got := m.Value(t0.Add(50 * time.Millisecond)); got != mid {
		t.Fatalf("retarget jumped from %v to %v", mid, got)
	}
	if m.Value(t0.Add(time.Second)) != 0 {
		t.Fatal("did not arrive")
	}
}

func TestAnimationCleanupOnlyStopsOwnedValues(t *testing.T) {
	t.Parallel()
	outside := Tween(0.0, time.Second).Easing(EaseLinear)
	defer outside.Jump(0)
	var tw *TweenValue[float64]
	var sp *SpringValue[float64]
	p := NewProbe(sized(0, 0), Sz(10, 10)).Setup(func() {
		tw = Tween(0.0, time.Second).Easing(EaseLinear)
		sp = Spring(0.0)
	})
	defer p.Close()
	p.Frame()
	reactive.Set(tw, 100)
	reactive.Set(sp, 100)
	reactive.Set(outside, 100)
	p.Advance(0)
	p.Advance(100 * time.Millisecond)
	tv, sv := reactive.Peek(tw), reactive.Peek(sp)
	p.Close()
	for _, a := range activeWorld().anims.list {
		if a == tw || a == sp {
			t.Fatal("closed probe retains its animation")
		}
	}
	// Stale handles cannot restart animations after the owner's cleanup.
	reactive.Set(tw, 200)
	reactive.Set(sp, 200)
	tw.Jump(300)
	sp.Jump(300)
	outside.w.anims.step(outside.start.Add(500 * time.Millisecond))
	if reactive.Peek(tw) != tv || reactive.Peek(sp) != sv {
		t.Fatal("a disposed owner's animation changed value")
	}
	if reactive.Peek(outside) != 50 {
		t.Fatalf("unowned animation was stopped: %v", reactive.Peek(outside))
	}
}

func TestAnimationCreatedDuringStepIsNotDropped(t *testing.T) {
	t.Parallel()
	second := Tween(0.0, time.Second).Easing(EaseLinear)
	defer second.Jump(0)
	first := Tween(0.0, time.Second).Easing(func(p float64) float64 {
		if !second.running {
			reactive.Set(second, 10)
		}
		return p
	})
	defer first.Jump(0)
	t0 := time.Unix(100, 0)
	reactive.Set(first, 10)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(100 * time.Millisecond))
	activeWorld().anims.step(t0.Add(200 * time.Millisecond))
	if reactive.Peek(second) <= 0 {
		t.Fatal("animation registered by an easing callback was lost")
	}
}

// TweenOf and SpringOf start at the source's value and retarget as it
// changes, through a Watch that their owner disposes.
func TestTweenOfAndSpringOfFollowTheirSource(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	activeWorld().anims.list = nil
	src := State(10.0)
	var tw *TweenValue[float64]
	var sp *SpringValue[float64]
	dispose := rt.Root(func() {
		tw = TweenOf(src, time.Second).Easing(EaseLinear)
		sp = SpringOf(src)
	})
	if reactive.Peek(tw) != 10 || reactive.Peek(sp) != 10 {
		t.Fatalf("start = %v, %v; want the source's 10", reactive.Peek(tw), reactive.Peek(sp))
	}
	rt.FlushUsers(nil) // the first Watch run sets the target it already has
	reactive.Set(src, 110)
	rt.Flush()
	rt.FlushUsers(nil)
	t0 := time.Unix(0, 0)
	worldOf(rt).anims.step(t0)
	worldOf(rt).anims.step(t0.Add(500 * time.Millisecond))
	if got := reactive.Peek(tw); got != 60 {
		t.Fatalf("tween halfway = %v, want 60", got)
	}
	if sp.Target() != 110 {
		t.Fatalf("spring target = %v, want 110", sp.Target())
	}
	dispose()
	reactive.Set(src, 0)
	rt.Flush()
	rt.FlushUsers(nil)
	if tw.Target() != 110 {
		t.Fatal("a disposed TweenOf still followed its source")
	}
}

func TestAnimationCanLoseOwnerDuringStep(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	var tw *TweenValue[float64]
	var dispose func()
	dispose = rt.Root(func() {
		tw = Tween(0.0, time.Second).Easing(func(p float64) float64 {
			if p > 0 {
				dispose()
			}
			return p
		})
	})
	defer dispose()
	reactive.Set(tw, 100)
	t0 := time.Unix(100, 0)
	worldOf(rt).anims.step(t0)
	worldOf(rt).anims.step(t0.Add(500 * time.Millisecond))
	if reactive.Peek(tw) != 0 || tw.running {
		t.Fatal("step updated an animation after its owner was disposed")
	}
	for _, s := range worldOf(rt).anims.list {
		if s == tw {
			t.Fatal("step restored the disposed animation's registration")
		}
	}
}

func TestMotionReducedWhileMoving(t *testing.T) {
	t.Parallel()
	now := time.Unix(100, 0)
	var m Motion
	m.MoveTo(0, now, time.Second)
	m.MoveTo(1, now, time.Second)
	m.MoveTo(1, now.Add(100*time.Millisecond), 0)
	if m.Value(now.Add(100*time.Millisecond)) != 1 {
		t.Fatal("zero duration must settle an existing target immediately")
	}
}

func TestLerpColorBlendsPremultiplied(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{255, 0, 0, 255}
	clear := color.NRGBA{0, 0, 255, 0} // transparent blue: no hue to blend in
	got := color.NRGBAModel.Convert(LerpColor(red, clear, 0.5)).(color.NRGBA)
	if got.R != 255 || got.B != 0 || got.A < 127 || got.A > 128 {
		t.Fatalf("half way from red to transparent = %+v, want red at half alpha", got)
	}
	if LerpColor(red, nil, 1) != nil || LerpColor(red, clear, 0) != color.Color(red) {
		t.Fatal("LerpColor must return its endpoints themselves")
	}
	white, black := color.White, color.Black
	g := color.GrayModel.Convert(LerpColor(black, white, 0.25)).(color.Gray)
	if g.Y < 63 || g.Y > 64 {
		t.Fatalf("a quarter from black to white = %v", g.Y)
	}
	over := color.NRGBAModel.Convert(LerpColor(black, white, 1.5))
	if _, _, _, a := over.RGBA(); a != 0xffff {
		t.Fatal("overshoot must clamp to a valid color")
	}
}

func TestLerpGeometry(t *testing.T) {
	t.Parallel()
	if got := LerpPoint(Pt(0, 10), Pt(10, 30), 0.5); got != Pt(5, 20) {
		t.Fatalf("LerpPoint = %v", got)
	}
	if got := LerpSize(Sz(0, 0), Sz(40, 20), 0.25); got != Sz(10, 5) {
		t.Fatalf("LerpSize = %v", got)
	}
	if got := LerpRect(Rct(Pt(0, 0), Sz(10, 10)), Rct(Pt(10, 20), Sz(30, 10)), 0.5); got != Rct(Pt(5, 10), Sz(20, 10)) {
		t.Fatalf("LerpRect = %v", got)
	}
	if got := LerpInsets(Insets(0), Insets(8, 4), 0.5); got != Insets(4, 2) {
		t.Fatalf("LerpInsets = %v", got)
	}
	if LerpFloat(2, 4, 0.5) != 3 {
		t.Fatal("LerpFloat")
	}
	if got := RectVector.Lerp(Rct(Pt(0, 0), Sz(0, 0)), Rct(Pt(4, 4), Sz(8, 8)), 0.5); got != Rct(Pt(2, 2), Sz(4, 4)) {
		t.Fatalf("Vector.Lerp = %v", got)
	}
	for _, c := range []color.Color{color.Black, color.NRGBA{10, 20, 30, 128}} {
		r1, g1, b1, a1 := c.RGBA()
		r2, g2, b2, a2 := ColorVector.Join(ColorVector.Split(c)).RGBA()
		if r1>>8 != r2>>8 || g1>>8 != g2>>8 || b1>>8 != b2>>8 || a1>>8 != a2>>8 {
			t.Fatalf("ColorVector does not round-trip %v", c)
		}
	}
}

func TestTweenWithMovesAnyType(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	tw := TweenWith(Pt(0, 0), time.Second, LerpPoint).Easing(EaseLinear)
	reactive.Set(tw, Pt(100, 40))
	t0 := time.Unix(0, 0)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(500 * time.Millisecond))
	if got := reactive.Peek(tw); got != Pt(50, 20) {
		t.Fatalf("point at 500ms = %v", got)
	}
	activeWorld().anims.step(t0.Add(time.Second))
	if got := reactive.Peek(tw); got != Pt(100, 40) || tw.Target() != Pt(100, 40) {
		t.Fatalf("point at the end = %v", got)
	}

	c := TweenColor(color.Black, time.Second).Easing(EaseLinear)
	reactive.Set[color.Color](c, color.White)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(500 * time.Millisecond))
	if g := color.GrayModel.Convert(reactive.Peek(c)).(color.Gray); g.Y < 127 || g.Y > 128 {
		t.Fatalf("color at 500ms = %v", g)
	}
	activeWorld().anims.step(t0.Add(time.Second))
	if reactive.Peek(c) != color.Color(color.White) {
		t.Fatal("a color tween must land on its target itself")
	}

	n := Tween(0, time.Second).Easing(EaseLinear) // untyped 0 infers float64
	reactive.Set(n, 10)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(500 * time.Millisecond))
	if reactive.Peek(n) != 5.0 {
		t.Fatalf("float at 500ms = %v", reactive.Peek(n))
	}
	n.Jump(0)
}

func TestTweenDelayHoldsTheStart(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	tw := Tween(0.0, 100*time.Millisecond).Easing(EaseLinear).Delay(200 * time.Millisecond)
	reactive.Set(tw, 10)
	t0 := time.Unix(0, 0)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(150 * time.Millisecond))
	if reactive.Peek(tw) != 0 {
		t.Fatalf("moved during its delay: %v", reactive.Peek(tw))
	}
	activeWorld().anims.step(t0.Add(250 * time.Millisecond))
	if reactive.Peek(tw) != 5 {
		t.Fatalf("value 50ms after the delay = %v, want 5", reactive.Peek(tw))
	}
	activeWorld().anims.step(t0.Add(time.Second))
	if reactive.Peek(tw) != 10 || len(activeWorld().anims.list) != 0 {
		t.Fatal("did not finish after its delay")
	}

	// A delay alone still waits.
	j := Tween(0.0, 0).Delay(100 * time.Millisecond)
	reactive.Set(j, 1)
	activeWorld().anims.step(t0)
	activeWorld().anims.step(t0.Add(50 * time.Millisecond))
	if reactive.Peek(j) != 0 {
		t.Fatal("a zero-duration tween with a delay jumped early")
	}
	activeWorld().anims.step(t0.Add(100 * time.Millisecond))
	if reactive.Peek(j) != 1 {
		t.Fatal("a zero-duration tween with a delay did not jump after it")
	}
}

func TestSpringWithSettlesEveryComponent(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	sp := SpringWith(Pt(0, 0), PointVector)
	target := Pt(100, -50)
	reactive.Set(sp, target)
	if sp.Target() != target {
		t.Fatal("Target")
	}
	now := time.Unix(0, 0)
	mid := false
	for i := 0; i < 600 && len(activeWorld().anims.list) > 0; i++ {
		now = now.Add(time.Second / 60)
		activeWorld().anims.step(now)
		if p := reactive.Peek(sp); p.X > 10 && p.X < 90 && p.Y < -5 && p.Y > -45 {
			mid = true
		}
	}
	if reactive.Peek(sp) != target || !mid {
		t.Fatalf("spring ended at %v (moved through the middle: %v)", reactive.Peek(sp), mid)
	}

	c := SpringWith[color.Color](color.Black, ColorVector)
	reactive.Set[color.Color](c, color.White)
	for i := 0; i < 600 && len(activeWorld().anims.list) > 0; i++ {
		now = now.Add(time.Second / 60)
		activeWorld().anims.step(now)
		if _, _, _, a := reactive.Peek(c).RGBA(); a != 0xffff {
			t.Fatal("a springing opaque color lost its alpha")
		}
	}
	if reactive.Peek(c) != color.Color(color.White) {
		t.Fatal("color spring must land on its target itself")
	}
}

func TestTweenAndSpringOfWithFollowASource(t *testing.T) {
	t.Parallel()
	src := State(Sz(0, 0))
	var tw *TweenValue[Size]
	var sp *SpringValue[Size]
	p := NewProbe(sized(0, 0), Sz(10, 10)).Setup(func() {
		tw = TweenOfWith(src, 100*time.Millisecond, LerpSize)
		sp = SpringOfWith(src, SizeVector)
	})
	defer p.Close()
	p.Frame()
	reactive.Set(src, Sz(20, 20))
	for range 60 {
		p.Advance(50 * time.Millisecond)
	}
	if reactive.Peek(tw) != Sz(20, 20) || reactive.Peek(sp) != Sz(20, 20) {
		t.Fatalf("followers ended at %v and %v", reactive.Peek(tw), reactive.Peek(sp))
	}
}

// A missing lerp or Vector fails where it is given, not frames later in
// the animation step.
func TestTweenWithAndSpringWithRejectMissingFuncs(t *testing.T) {
	t.Parallel()
	mustPanic(t, "TweenWith(nil lerp)", func() { TweenWith(Pt(0, 0), time.Second, nil) })
	mustPanic(t, "SpringWith(zero Vector)", func() { SpringWith(Pt(0, 0), Vector[Point]{}) })
	if r := Reverse(nil); r(0.25) != 0.25 {
		t.Fatalf("Reverse(nil)(0.25) = %v, want linear", r(0.25))
	}
}

// stepAt steps the goroutine's animations at t0 plus each offset.
func stepAt(t0 time.Time, offsets ...time.Duration) {
	for _, d := range offsets {
		activeWorld().anims.step(t0.Add(d))
	}
}

func TestTimelinePlaysAndReverses(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	tl := Timeline(time.Second)
	done := 0
	tl.OnDone(func() { done++ })
	tl.Play()
	t0 := time.Unix(0, 0)
	stepAt(t0, 0, 250*time.Millisecond)
	if got := reactive.Peek(tl); got != 0.25 || !tl.Running() {
		t.Fatalf("progress at 250ms = %v", got)
	}
	stepAt(t0, 2*time.Second)
	if reactive.Peek(tl) != 1 || tl.Running() || done != 1 {
		t.Fatalf("after the end: %v running %v done %d", reactive.Peek(tl), tl.Running(), done)
	}
	tl.Reverse()
	t1 := t0.Add(5 * time.Second)
	stepAt(t1, 0, 500*time.Millisecond)
	if reactive.Peek(tl) != 0.5 {
		t.Fatalf("reversing halfway = %v", reactive.Peek(tl))
	}
	tl.Stop()
	stepAt(t1, time.Second)
	if reactive.Peek(tl) != 0.5 || done != 1 {
		t.Fatal("Stop did not freeze the timeline, or called OnDone")
	}
	tl.Seek(2)
	if reactive.Peek(tl) != 1 {
		t.Fatal("Seek did not clamp")
	}
	tl.Play() // from the end: starts over
	t2 := t1.Add(5 * time.Second)
	stepAt(t2, 0, 100*time.Millisecond)
	if math.Abs(reactive.Peek(tl)-0.1) > 1e-9 {
		t.Fatalf("replay from the end = %v", reactive.Peek(tl))
	}
	tl.Stop()
}

func TestTimelineRepeatsAndAlternates(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	done := 0
	tl := Timeline(100 * time.Millisecond).Repeat(1).Alternate().OnDone(func() { done++ })
	tl.Play()
	t0 := time.Unix(0, 0)
	stepAt(t0, 0, 150*time.Millisecond)
	if math.Abs(reactive.Peek(tl)-0.5) > 1e-9 || done != 1 {
		t.Fatalf("half way back = %v, done %d", reactive.Peek(tl), done)
	}
	stepAt(t0, 300*time.Millisecond)
	if reactive.Peek(tl) != 0 || tl.Running() || done != 2 {
		t.Fatalf("after one repeat: %v running %v done %d", reactive.Peek(tl), tl.Running(), done)
	}

	loop := Timeline(100 * time.Millisecond).Repeat(-1)
	loop.Play()
	stepAt(t0, 0, 1030*time.Millisecond)
	if math.Abs(reactive.Peek(loop)-0.3) > 1e-9 || !loop.Running() {
		t.Fatalf("looping timeline at 1030ms = %v", reactive.Peek(loop))
	}
	loop.Stop()
}

func TestTimelineDerivedValues(t *testing.T) {
	t.Parallel()
	tl := Timeline(time.Second)
	tl.Seek(0.5)
	if got := reactive.Peek(tl.Interval(0.5, 1, nil)); got != 0 {
		t.Fatalf("Interval before its start = %v", got)
	}
	if got := reactive.Peek(tl.Interval(0, 1, EaseIn)); got != 0.125 {
		t.Fatalf("eased progress = %v", got)
	}
	// Three items each taking half the timeline start at 0, 0.25 and 0.5.
	want := []float64{1, 0.5, 0}
	for i := range 3 {
		if got := reactive.Peek(tl.Stagger(i, 3, 0.5, nil)); math.Abs(got-want[i]) > 1e-9 {
			t.Fatalf("Stagger item %d = %v, want %v", i, got, want[i])
		}
	}
	if got := reactive.Peek(Interpolate(tl, Pt(0, 0), Pt(10, 20), LerpPoint)); got != Pt(5, 10) {
		t.Fatalf("Interpolate = %v", got)
	}
}

func TestTimelineStopsWithItsOwner(t *testing.T) {
	t.Parallel()
	var tl *TimelineValue
	p := NewProbe(sized(0, 0), Sz(10, 10)).Setup(func() { tl = Timeline(time.Second) })
	p.Frame()
	tl.Play()
	p.Advance(0)
	p.Advance(100 * time.Millisecond)
	v := reactive.Peek(tl)
	p.Close()
	tl.Play()
	tl.Seek(1)
	if reactive.Peek(tl) != v || tl.Running() {
		t.Fatal("a disposed timeline moved")
	}
}

// A done callback that plays a repeating timeline again starts a fresh run
// from the next step instead of looping over the time before it.
func TestTimelineReplayedFromOnDoneStartsFresh(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	tl := Timeline(100 * time.Millisecond).Repeat(-1)
	replayed := false
	tl.OnDone(func() {
		if !replayed {
			replayed = true
			tl.Reverse()
		}
	})
	tl.Play()
	t0 := time.Unix(0, 0)
	stepAt(t0, 0, 150*time.Millisecond)
	if !replayed || !tl.Running() {
		t.Fatalf("replayed %v running %v", replayed, tl.Running())
	}
	stepAt(t0, 160*time.Millisecond, 185*time.Millisecond)
	if got := reactive.Peek(tl); math.Abs(got-0.75) > 1e-9 {
		t.Fatalf("25ms into the reversed run the progress is %v, want 0.75", got)
	}
	tl.Stop()
}

// A duration cut to zero mid-run lands the timeline on its end; an endless
// repeat must not spin forever on cycles that take no time.
func TestTimelineDurationCutToZeroMidRunLands(t *testing.T) {
	t.Parallel()
	activeWorld().anims.list = nil
	done := 0
	tl := Timeline(100 * time.Millisecond).Repeat(-1).OnDone(func() { done++ })
	tl.Play()
	t0 := time.Unix(0, 0)
	stepAt(t0, 0, 10*time.Millisecond)
	tl.Duration(0)
	stepAt(t0, 20*time.Millisecond)
	if reactive.Peek(tl) != 1 || tl.Running() || done != 1 {
		t.Fatalf("after Duration(0): progress %v running %v done %d", reactive.Peek(tl), tl.Running(), done)
	}
}

// A tween set again while it runs, as one retargeted every frame is, stays
// registered once, and one stopped and started again takes a place of its
// own beside the others without disturbing theirs.
func TestTweenSetTwiceRegistersOnce(t *testing.T) {
	t.Parallel()
	a := &activeWorld().anims
	a.list, a.origins = nil, nil
	tw, other := Tween(0.0, time.Second), Tween(0.0, time.Second)
	reactive.Set(tw, 10)
	reactive.Set(tw, 20)
	reactive.Set(other, 5)
	reactive.Set(tw, 30)
	count := func(s stepper) (n int) {
		for _, x := range a.list {
			if x == s {
				n++
			}
		}
		return n
	}
	if count(tw) != 1 || count(other) != 1 || len(a.origins) != len(a.list) {
		t.Fatalf("registered %d and %d times, %d origins for %d animations", count(tw), count(other), len(a.origins), len(a.list))
	}
	tw.Jump(0)
	if count(tw) != 0 || count(other) != 1 {
		t.Fatal("Jump did not take the tween out, or took the other with it")
	}
	reactive.Set(tw, 40)
	reactive.Set(other, 6)
	if count(tw) != 1 || count(other) != 1 {
		t.Fatalf("after a restart registered %d and %d times", count(tw), count(other))
	}
	if a.origins[0].outside() == 0 {
		t.Fatal("the place an animation was started is not known")
	}
}

// layoutEased is a widget whose height a Motion eases toward target, read
// as it is laid out, over 100ms along a straight line. It counts its
// layouts and keeps the heights they gave.
type layoutEased struct {
	widgetseal.Impl
	m       Motion
	target  *StateValue[float64]
	heights []float64
}

func newLayoutEased(from float64) *layoutEased {
	e := &layoutEased{target: State(from)}
	e.m.Easing(EaseLinear)
	return e
}

func (e *layoutEased) Layout(c Constraints, env Env) Size {
	h := e.m.LayoutTo(env, reactive.Get(e.target), 100*time.Millisecond)
	e.heights = append(e.heights, h)
	return c.Constrain(Sz(10, h))
}

func (e *layoutEased) Paint(*Canvas, Rect) {}

// last is the height the last layout gave.
func (e *layoutEased) last() float64 { return e.heights[len(e.heights)-1] }

// A Motion moved in Layout lays its widget out again for each step, one
// frame and one layout at a time, with no input and nothing else asking,
// and the window rests once it has arrived: the frame it arrives in asks
// for no other. The layout cache above it, which the request is made
// within the measurement of, takes it up for the next frame.
func TestAMotionMovedInLayoutLaysOutEachStepAndComesToRest(t *testing.T) {
	e := newLayoutEased(0)
	p := NewWindowProbe(func() Widget { return stack(Cached(column(e, sized(10, 10)))) }, Sz(50, 200))
	defer p.Close()
	p.Run(10*time.Millisecond, 10)
	reactive.Set(e.target, 100)
	e.heights = nil
	frames := p.Run(10*time.Millisecond, 30)
	if n := len(frames); n != 11 || frames[n-1].Next {
		t.Fatalf("eased over %d frames, want 11, the last at rest: %v", n, frames)
	}
	if len(e.heights) != len(frames) {
		t.Fatalf("laid out %d times in %d frames, want once in each", len(e.heights), len(frames))
	}
	for i, h := range e.heights {
		if want := float64(10 * i); math.Abs(h-want) > 1e-9 {
			t.Fatalf("frame %d is %v tall, want %v: %v", i, h, want, e.heights)
		}
	}
	if e.last() != 100 {
		t.Fatalf("came to rest %v tall, want exactly 100", e.last())
	}
	if rest := p.Idle(10*time.Millisecond, time.Second); len(rest) != 0 {
		t.Fatalf("at rest the window ran %d more frames", len(rest))
	}
}

// Retargeted on its way, a Motion moved in Layout turns round from where
// it has got to, not from either end.
func TestAMotionMovedInLayoutRetargetsFromWhereItIs(t *testing.T) {
	e := newLayoutEased(0)
	p := NewWindowProbe(func() Widget { return stack(e) }, Sz(50, 200))
	defer p.Close()
	p.Run(10*time.Millisecond, 10)
	reactive.Set(e.target, 100)
	for range 4 {
		p.Step(10 * time.Millisecond) // 0, 10, 20, 30
	}
	reactive.Set(e.target, 0)
	e.heights = nil
	frames := p.Run(10*time.Millisecond, 30)
	// It turns at 40, the instant of the frame that read the new target,
	// and takes the whole 100ms to come back from there.
	if math.Abs(e.heights[0]-40) > 1e-9 || math.Abs(e.heights[1]-36) > 1e-9 {
		t.Fatalf("turned round at %v, then %v; want 40, then 36", e.heights[0], e.heights[1])
	}
	if n := len(frames); n != 11 || frames[n-1].Next || e.last() != 0 {
		t.Fatalf("came back over %d frames to %v: %v", n, e.last(), e.heights)
	}
}

// Under reduced motion a Motion moved in Layout lands at once, and asks
// for no frame to get there.
func TestAMotionMovedInLayoutJumpsUnderReducedMotion(t *testing.T) {
	e := newLayoutEased(0)
	p := NewWindowProbe(func() Widget { return Provide(ReducedMotionKey, true, stack(e)) }, Sz(50, 200))
	defer p.Close()
	p.Run(10*time.Millisecond, 10)
	reactive.Set(e.target, 100)
	frames := p.Run(10*time.Millisecond, 30)
	if len(frames) != 1 || frames[0].Next || e.last() != 100 {
		t.Fatalf("under reduced motion it took %d frames to reach %v", len(frames), e.last())
	}
}

// Moving a Motion in Layout allocates nothing, frame after frame.
func TestAMotionMovedInLayoutAllocatesNothing(t *testing.T) {
	var m Motion
	env := Env{}
	m.LayoutTo(env, 0, time.Hour)
	m.LayoutTo(env, 1, time.Hour) // under way for the rest of the test
	if n := testing.AllocsPerRun(100, func() { m.LayoutTo(env, 1, time.Hour) }); n != 0 {
		t.Fatalf("%v allocations a step", n)
	}
}

func TestAnimEdgeCases(t *testing.T) {
	t.Parallel()
	// Nil easing defaults to EaseOut and repeated Set to same target keeps progress.
	tw := Tween(0.0, 100*time.Millisecond).Easing(nil)
	reactive.Set(tw, 100)
	t0 := time.Unix(1000, 0)
	tw.step(t0)
	tw.step(t0.Add(50 * time.Millisecond))
	mid := reactive.Peek(tw)
	if mid <= 0 || mid >= 100 {
		t.Fatalf("mid = %v, want (0, 100)", mid)
	}
	reactive.Set(tw, 100) // same target while running: must not reset start
	tw.step(t0.Add(100 * time.Millisecond))
	if reactive.Peek(tw) != 100 || tw.active() {
		t.Fatalf("after same-target Set: val=%v active=%v, want 100 false", reactive.Peek(tw), tw.active())
	}

	// Motion.MoveTo from rest starts motion without spuriously calling frame.animate()
	// (so contained callers using At(now) keep damage inside their viewport); Value reports moving.
	var m Motion
	m.MoveTo(0, t0, 100*time.Millisecond)
	m.MoveTo(1, t0, 100*time.Millisecond)
	if _, moving := m.At(t0); !moving {
		t.Fatal("Motion.At should report moving after MoveTo to new target")
	}

	// SpringValue.Set when already at rest at target does not activate.
	sp := Spring(5.0)
	reactive.Set(sp, 5.0)
	if sp.active() {
		t.Fatal("SpringValue.Set at rest activated animation")
	}

	// TimelineValue.step clamps negative elapsed and fast-forwards huge jumps.
	tl := Timeline(10 * time.Millisecond).Repeat(-1).Alternate()
	tl.Play()
	tl.step(t0)
	tl.step(t0.Add(-5 * time.Millisecond))
	if got := reactive.Peek(tl); got < 0 || got > 1 {
		t.Fatalf("negative elapsed gave out-of-range progress %v", got)
	}
	// 10 hours = 3,600,000 cycles: must complete instantaneously via modulo fast-forward.
	tl.step(t0.Add(10*time.Hour + 25*time.Millisecond))
	if got := reactive.Peek(tl); math.Abs(got-0.5) > 1e-6 {
		t.Fatalf("after 10h+25ms alternating 10ms timeline: got %v, want 0.5", got)
	}
	tl.Stop()
}

// makeFollower makes a tween follow src from a site of its own.
func makeFollower(src Readable[float64]) *TweenValue[float64] { return TweenOf(src, time.Second) }

// A TweenOf started by its source changing is counted where it was made to
// follow the source, not at the Watch that runs it.
func TestAFollowingTweenIsStartedWhereItWasMade(t *testing.T) {
	rt := reactive.NewRuntime()
	a := &worldOf(rt).anims
	a.list, a.origins = nil, nil
	src := State(0.0)
	var tw *TweenValue[float64]
	dispose := rt.Root(func() { tw = makeFollower(src) })
	defer dispose()
	rt.FlushUsers(nil)
	reactive.Set(src, 1)
	rt.Flush()
	rt.FlushUsers(nil)
	if !tw.running || len(a.origins) != 1 {
		t.Fatalf("running %v with %d origins", tw.running, len(a.origins))
	}
	fr, _ := runtime.CallersFrames([]uintptr{a.origins[0].outside()}).Next()
	if !strings.HasSuffix(fr.Function, ".makeFollower") {
		t.Fatalf("started at %s, want makeFollower", fr.Function)
	}
}

type callbackAnimStepper struct {
	s       animSlot
	running bool
	onStep  func(time.Time)
}

func (c *callbackAnimStepper) step(now time.Time) bool {
	if c.onStep != nil {
		c.onStep(now)
	}
	return c.running
}
func (c *callbackAnimStepper) active() bool    { return c.running }
func (c *callbackAnimStepper) slot() *animSlot { return &c.s }

//go:noinline
func addAnimFromSiteA(a *animator, s stepper) { a.add(s) }

//go:noinline
func addAnimFromSiteB(a *animator, s stepper) { a.add(s) }

//go:noinline
func addAnimFromSiteC(a *animator, s stepper) { a.add(s) }

func originFuncName(cs callStack) string {
	pc := cs.outside()
	if pc == 0 {
		return ""
	}
	fr, _ := runtime.CallersFrames([]uintptr{pc}).Next()
	return fr.Function
}

func TestAnimatorStepInPlaceAndPartialCompletion(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)

	for _, n := range []int{64, 1024} {
		t.Run(fmt.Sprintf("all_active_%d", n), func(t *testing.T) {
			var a animator
			steppers := make([]*benchAnimStepper, n)
			wantOrigins := make([]callStack, n)
			for i := range n {
				steppers[i] = &benchAnimStepper{running: true}
				a.add(steppers[i])
				a.origins[i].pc = uintptr(i + 1)
				wantOrigins[i] = a.origins[i]
			}
			for range 5 {
				a.step(now)
				if len(a.list) != n || len(a.origins) != n {
					t.Fatalf("len(list)=%d len(origins)=%d, want %d", len(a.list), len(a.origins), n)
				}
				for i, st := range steppers {
					if a.list[i] != st || st.slot().index != i || a.origins[i] != wantOrigins[i] {
						t.Fatalf("at %d: listMatch=%v slotIdx=%d origin=%v wantOrigin=%v",
							i, a.list[i] == st, st.slot().index, a.origins[i], wantOrigins[i])
					}
				}
			}
			// Removing a middle element still works using the preserved slot.index.
			mid := n / 2
			a.remove(steppers[mid])
			if a.registered(steppers[mid]) || len(a.list) != n-1 {
				t.Fatalf("remove(%d) failed: registered=%v len=%d", mid, a.registered(steppers[mid]), len(a.list))
			}
			for i, s := range a.list {
				if s.slot().index != i {
					t.Fatalf("after remove, list[%d].slot().index = %d", i, s.slot().index)
				}
			}
		})

		t.Run(fmt.Sprintf("partial_complete_%d", n), func(t *testing.T) {
			var a animator
			steppers := make([]*benchAnimStepper, n)
			var wantList []stepper
			var wantOrigins []callStack
			for i := range n {
				// Finish first, last, and every third entry to exercise prefix,
				// interior, and suffix compaction.
				finish := i == 0 || i == n-1 || i%3 == 0
				steppers[i] = &benchAnimStepper{running: true, finish: finish}
				a.add(steppers[i])
				a.origins[i].pc = uintptr(1000 + i)
				if !finish {
					wantList = append(wantList, steppers[i])
					wantOrigins = append(wantOrigins, a.origins[i])
				}
			}
			a.step(now)
			if len(a.list) != len(wantList) || len(a.origins) != len(wantOrigins) {
				t.Fatalf("len(list)=%d len(origins)=%d, want %d", len(a.list), len(a.origins), len(wantList))
			}
			for i, want := range wantList {
				if a.list[i] != want || want.slot().index != i || a.origins[i] != wantOrigins[i] {
					t.Fatalf("survivor %d mismatch: got %v (idx=%d, pc=%v), want %v (pc=%v)",
						i, a.list[i], a.list[i].slot().index, a.origins[i].pc, want, wantOrigins[i].pc)
				}
			}
			// Dropped entries must no longer be registered and tail slots must be nil.
			for _, st := range steppers {
				if st.finish && a.registered(st) {
					t.Fatalf("finished stepper still registered at %d", st.slot().index)
				}
			}
			full := a.list[:cap(a.list)]
			for i := len(a.list); i < len(full); i++ {
				if full[i] != nil {
					t.Fatalf("tail slot %d retained non-nil stepper", i)
				}
			}
		})
	}
}

func TestAnimatorStepCallbacksAddStopNestedAndOrigins(t *testing.T) {
	t.Parallel()
	now := time.Unix(2000, 0)

	t.Run("add_and_stop_in_callback_preserves_origins", func(t *testing.T) {
		var a animator
		var added *callbackAnimStepper
		stopVictim := &callbackAnimStepper{running: true}
		keeper := &callbackAnimStepper{running: true}
		finisher := &callbackAnimStepper{running: true}
		finisher.onStep = func(time.Time) {
			finisher.running = false
			// Stop another still-running animation and add a new one during step.
			stopVictim.running = false
			a.remove(stopVictim)
			added = &callbackAnimStepper{running: true}
			addAnimFromSiteC(&a, added)
		}

		addAnimFromSiteA(&a, finisher)
		addAnimFromSiteB(&a, stopVictim)
		addAnimFromSiteB(&a, keeper)

		a.step(now)

		if len(a.list) != 2 || len(a.origins) != 2 {
			t.Fatalf("len(list)=%d len(origins)=%d, want 2", len(a.list), len(a.origins))
		}
		if a.list[0] != keeper || a.list[1] != added {
			t.Fatalf("list = [%p %p], want [keeper=%p added=%p]", a.list[0], a.list[1], keeper, added)
		}
		if keeper.slot().index != 0 || added.slot().index != 1 {
			t.Fatalf("slot indices = [%d %d], want [0 1]", keeper.slot().index, added.slot().index)
		}
		if a.registered(finisher) || a.registered(stopVictim) {
			t.Fatal("finished or removed stepper still registered")
		}
		if got := originFuncName(a.origins[0]); !strings.HasSuffix(got, ".addAnimFromSiteB") {
			t.Fatalf("keeper origin = %q, want addAnimFromSiteB", got)
		}
		if got := originFuncName(a.origins[1]); !strings.HasSuffix(got, ".addAnimFromSiteC") {
			t.Fatalf("added origin = %q, want addAnimFromSiteC", got)
		}
	})

	t.Run("nested_step", func(t *testing.T) {
		var a animator
		nestedRan := false
		innerFinisher := &callbackAnimStepper{running: true}
		innerFinisher.onStep = func(ts time.Time) {
			if ts.After(now) {
				innerFinisher.running = false
			}
		}
		stayActive := &callbackAnimStepper{running: true}
		trigger := &callbackAnimStepper{running: true}
		trigger.onStep = func(ts time.Time) {
			if !nestedRan {
				nestedRan = true
				a.step(ts.Add(time.Millisecond))
			}
		}

		addAnimFromSiteA(&a, trigger)
		addAnimFromSiteB(&a, innerFinisher)
		addAnimFromSiteC(&a, stayActive)

		a.step(now)

		if !nestedRan {
			t.Fatal("nested step did not run")
		}
		if len(a.list) != 2 || len(a.origins) != 2 {
			t.Fatalf("len(list)=%d len(origins)=%d, want 2", len(a.list), len(a.origins))
		}
		if a.list[0] != trigger || a.list[1] != stayActive {
			t.Fatalf("unexpected survivors: %v", a.list)
		}
		if trigger.slot().index != 0 || stayActive.slot().index != 1 {
			t.Fatalf("slot indices = [%d %d], want [0 1]", trigger.slot().index, stayActive.slot().index)
		}
		if got := originFuncName(a.origins[0]); !strings.HasSuffix(got, ".addAnimFromSiteA") {
			t.Fatalf("trigger origin = %q, want addAnimFromSiteA", got)
		}
		if got := originFuncName(a.origins[1]); !strings.HasSuffix(got, ".addAnimFromSiteC") {
			t.Fatalf("stayActive origin = %q, want addAnimFromSiteC", got)
		}
	})
}

type benchAnimStepper struct {
	s       animSlot
	running bool
	finish  bool
}

func (b *benchAnimStepper) step(time.Time) bool {
	if b.finish {
		b.running = false
	}
	return b.running
}
func (b *benchAnimStepper) active() bool    { return b.running }
func (b *benchAnimStepper) slot() *animSlot { return &b.s }

func BenchmarkAnimatorStep(b *testing.B) {
	now := time.Unix(1000, 0)
	for _, n := range []int{64, 1024} {
		b.Run(fmt.Sprintf("all_active_%d", n), func(b *testing.B) {
			var a animator
			a.list = make([]stepper, n)
			a.origins = make([]callStack, n)
			for i := range n {
				st := &benchAnimStepper{s: animSlot{index: i}, running: true}
				a.list[i] = st
			}
			a.step(now) // warm stepping buffer
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				a.step(now)
			}
		})

		b.Run(fmt.Sprintf("half_complete_%d", n), func(b *testing.B) {
			var a animator
			steppers := make([]*benchAnimStepper, n)
			tmplList := make([]stepper, n)
			for i := range n {
				steppers[i] = &benchAnimStepper{s: animSlot{index: i}, running: true, finish: i%2 == 0}
				tmplList[i] = steppers[i]
			}
			a.list = make([]stepper, n)
			a.origins = make([]callStack, n)
			a.stepping = make([]stepper, 0, n)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				a.list = a.list[:n]
				copy(a.list, tmplList)
				a.origins = a.origins[:n]
				for j, st := range steppers {
					st.s.index = j
					st.running = true
				}
				a.step(now)
			}
		})
	}
}
