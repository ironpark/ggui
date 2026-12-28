package ggui_test

import (
	"image/color"
	"sync"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/widget"
)

type recordedScroll struct {
	ev          ggui.PointerEvent
	scrollBy    ggui.Point
	currentMods ggui.Mods
}

type scrollCaptureWidget struct {
	widgetseal.Impl
	events []recordedScroll
}

func (w *scrollCaptureWidget) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(ggui.Sz(200, 200))
}

func (w *scrollCaptureWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.HitPointer(r, w)
}

func (w *scrollCaptureWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerScroll {
		return false
	}
	w.events = append(w.events, recordedScroll{
		ev:          ev,
		scrollBy:    ev.ScrollBy(),
		currentMods: ggui.CurrentMods(),
	})
	return true
}

func TestProbeScrollWithDeliversModsAndCurrentMods(t *testing.T) {
	t.Parallel()

	target := &scrollCaptureWidget{}
	p := ggui.NewProbe(target, ggui.Sz(200, 200))
	defer p.Close()

	// Plain Scroll delivers zero modifiers and wheel units.
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -2))
	if len(target.events) != 1 {
		t.Fatalf("plain Scroll delivered %d events, want 1", len(target.events))
	}
	got := target.events[0]
	if got.ev.Mods != (ggui.Mods{}) || got.currentMods != (ggui.Mods{}) {
		t.Fatalf("plain Scroll mods = (ev=%+v, cur=%+v), want zero", got.ev.Mods, got.currentMods)
	}
	if got.ev.ScrollPixels {
		t.Fatal("plain Scroll set ScrollPixels = true, want false")
	}
	if got.ev.Scroll != ggui.Pt(0, -2) || got.scrollBy != ggui.Pt(0, -2*ggui.WheelLine) {
		t.Fatalf("plain Scroll delta = %+v (scrollBy=%+v), want (0,-2) / (0,%d)",
			got.ev.Scroll, got.scrollBy, -2*ggui.WheelLine)
	}

	// ScrollWith delivers modifiers on both PointerEvent.Mods and CurrentMods(),
	// including across diagonal X/Y split scroll dispatches.
	target.events = nil
	zoomMods := ggui.Mods{Ctrl: true, Shift: true, Alt: true, Meta: true}
	p.ScrollWith(ggui.Pt(80, 90), ggui.Pt(1, -3), zoomMods)
	if len(target.events) != 2 {
		t.Fatalf("diagonal ScrollWith delivered %d events, want 2 (X and Y)", len(target.events))
	}
	if target.events[0].ev.Scroll != ggui.Pt(1, 0) || target.events[1].ev.Scroll != ggui.Pt(0, -3) {
		t.Fatalf("diagonal split deltas = (%+v, %+v), want (1,0) and (0,-3)",
			target.events[0].ev.Scroll, target.events[1].ev.Scroll)
	}
	for i, rec := range target.events {
		if rec.ev.ScrollPixels {
			t.Fatalf("event[%d] ScrollPixels = true, want false", i)
		}
		if rec.ev.Mods != zoomMods || rec.currentMods != zoomMods {
			t.Fatalf("event[%d] mods = (ev=%+v, cur=%+v), want %+v",
				i, rec.ev.Mods, rec.currentMods, zoomMods)
		}
	}
	if after := ggui.CurrentMods(); after != (ggui.Mods{}) {
		t.Fatalf("CurrentMods after ScrollWith = %+v, want zero", after)
	}

	// Verify widget.Pointer.OnScroll also observes CurrentMods() during ScrollWith.
	var callbackDelta ggui.Point
	var callbackMods ggui.Mods
	pw := widget.Pointer(widget.EmptyBox().Size(100, 100)).OnScroll(func(d ggui.Point) {
		callbackDelta = d
		callbackMods = ggui.CurrentMods()
	})
	p2 := ggui.NewProbe(pw, ggui.Sz(100, 100))
	defer p2.Close()

	wantMods := ggui.Mods{Ctrl: true}
	p2.ScrollWith(ggui.Pt(20, 20), ggui.Pt(0, 1), wantMods)
	if callbackDelta != ggui.Pt(0, 1) || callbackMods != wantMods {
		t.Fatalf("OnScroll saw delta=%+v mods=%+v, want (0,1) and %+v", callbackDelta, callbackMods, wantMods)
	}
}

func TestProbeScrollPixelsDeliversExactPixelDeltaAndMods(t *testing.T) {
	t.Parallel()

	target := &scrollCaptureWidget{}
	p := ggui.NewProbe(target, ggui.Sz(200, 200))
	defer p.Close()

	mods := ggui.Mods{Shift: true, Alt: true}
	p.ScrollPixels(ggui.Pt(40, 60), ggui.Pt(-12.5, -37.25), mods)
	if len(target.events) != 2 {
		t.Fatalf("diagonal ScrollPixels delivered %d events, want 2", len(target.events))
	}
	if target.events[0].scrollBy != ggui.Pt(-12.5, 0) || target.events[1].scrollBy != ggui.Pt(0, -37.25) {
		t.Fatalf("ScrollPixels ScrollBy = (%+v, %+v), want (-12.5,0) and (0,-37.25)",
			target.events[0].scrollBy, target.events[1].scrollBy)
	}
	for i, rec := range target.events {
		if !rec.ev.ScrollPixels {
			t.Fatalf("event[%d] ScrollPixels = false, want true", i)
		}
		if rec.ev.Mods != mods || rec.currentMods != mods {
			t.Fatalf("event[%d] mods = (ev=%+v, cur=%+v), want %+v",
				i, rec.ev.Mods, rec.currentMods, mods)
		}
	}

	// End-to-end check on widget.Scroll: ScrollPixels moves by exact logical
	// pixels rather than multiplying by WheelLine.
	offset := ggui.State(0.0)
	sc := widget.Scroll(widget.EmptyBox().Size(100, 500)).BindOffset(offset)
	ps := ggui.NewProbe(sc, ggui.Sz(100, 100))
	defer ps.Close()

	ps.ScrollPixels(ggui.Pt(50, 50), ggui.Pt(0, -17.5), ggui.Mods{})
	if got := reactive.Peek(offset); got != 17.5 {
		t.Fatalf("widget.Scroll offset after ScrollPixels(0, -17.5) = %v, want 17.5", got)
	}
}

func TestProbeSystemPreferencesReactiveAndFluentSetup(t *testing.T) {
	t.Parallel()

	coral := color.NRGBA{R: 255, G: 90, B: 60, A: 255}
	teal := color.NRGBA{R: 0, G: 180, B: 170, A: 255}

	// Fluent setters before the first frame take effect immediately in Setup and frame 1.
	var envReducedMotion bool
	var rmWatches, hcWatches, acWatches int
	var summary *ggui.DerivedValue[bool]

	p := ggui.ProbeBuilder(func() ggui.Widget {
		rm := ggui.SystemReducedMotion()
		hc := ggui.SystemHighContrast()
		ac := ggui.SystemAccentColor()
		summary = ggui.Derived(func(ggui.Read) bool {
			return reactive.Get(rm) && reactive.Get(hc) && reactive.Get(ac).A > 0
		})
		reactive.Watch(rm, func(bool) { rmWatches++ })
		reactive.Watch(hc, func(bool) { hcWatches++ })
		reactive.Watch(ac, func(color.NRGBA) { acWatches++ })

		// Cached subtree reading SystemHighContrast during layout must invalidate
		// and re-measure when SetHighContrast toggles.
		return ggui.Cached(ggui.FromFuncs(
			func(c ggui.Constraints, env ggui.Env) ggui.Size {
				envReducedMotion = env.ReducedMotion()
				h := 24.0
				if reactive.Get(ggui.SystemHighContrast()) {
					h = 48.0
				}
				return c.Constrain(ggui.Sz(120, h))
			},
			func(*ggui.Canvas, ggui.Rect) {},
		))
	}, ggui.Sz(200, 100)).
		Loose().
		SetReducedMotion(true).
		SetAccentColor(coral)
	defer p.Close()

	if sz := p.Frame(); sz != ggui.Sz(120, 24) {
		t.Fatalf("frame 1 size = %+v, want 120x24", sz)
	}
	if !envReducedMotion {
		t.Fatal("frame 1 Env.ReducedMotion() = false, want true from pre-frame SetReducedMotion(true)")
	}
	if reactive.Peek(summary) {
		t.Fatal("frame 1 summary = true, want false while HighContrast is false")
	}

	// Reset watch counters after initial mount pass; duplicate writes must not notify.
	rmWatches, hcWatches, acWatches = 0, 0, 0
	p.SetReducedMotion(true).SetHighContrast(false).SetAccentColor(coral)
	p.Frame()
	if rmWatches != 0 || hcWatches != 0 || acWatches != 0 {
		t.Fatalf("duplicate setters notified watchers: rm=%d hc=%d ac=%d, want 0/0/0",
			rmWatches, hcWatches, acWatches)
	}

	// Toggle HighContrast on and switch AccentColor -> layout cache invalidates and Derived updates.
	p.SetHighContrast(true).SetAccentColor(teal)
	if sz := p.Frame(); sz != ggui.Sz(120, 48) {
		t.Fatalf("after SetHighContrast(true) size = %+v, want 120x48", sz)
	}
	if !reactive.Peek(summary) {
		t.Fatal("after SetHighContrast(true) summary = false, want true")
	}
	if rmWatches != 0 || hcWatches != 1 || acWatches != 1 {
		t.Fatalf("watcher counts = (rm=%d, hc=%d, ac=%d), want (0, 1, 1)",
			rmWatches, hcWatches, acWatches)
	}

	// Turn ReducedMotion off and clear AccentColor (A == 0).
	p.SetReducedMotion(false).SetAccentColor(color.NRGBA{})
	p.Frame()
	if envReducedMotion {
		t.Fatal("after SetReducedMotion(false) Env.ReducedMotion() = true, want false")
	}
	if reactive.Peek(summary) {
		t.Fatal("after clearing accent summary = true, want false")
	}
}

func TestProbeSystemPreferencesParallelIsolation(t *testing.T) {
	t.Parallel()

	type snap struct {
		dark bool
		rm   bool
		hc   bool
		ac   color.NRGBA
	}

	const workers = 4
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := range workers {
		go func(id int) {
			defer wg.Done()
			<-start

			var seen snap
			p := ggui.ProbeBuilder(func() ggui.Widget {
				return ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size {
						seen = snap{
							dark: reactive.Get(ggui.SystemDark()),
							rm:   reactive.Get(ggui.SystemReducedMotion()),
							hc:   reactive.Get(ggui.SystemHighContrast()),
							ac:   reactive.Get(ggui.SystemAccentColor()),
						}
						return c.Constrain(ggui.Sz(20, 20))
					},
					func(*ggui.Canvas, ggui.Rect) {},
				)
			}, ggui.Sz(20, 20))
			defer p.Close()

			// Default values under every fresh Probe are zero.
			p.Frame()
			if seen != (snap{}) {
				t.Errorf("worker %d initial snap = %+v, want zero", id, seen)
				return
			}

			want := snap{
				dark: id%2 == 0,
				rm:   id%2 == 1,
				hc:   id >= 2,
				ac:   color.NRGBA{R: uint8(20 * (id + 1)), G: uint8(40 * (id + 1)), B: 99, A: 255},
			}
			p.SetSystemDark(want.dark).SetReducedMotion(want.rm).SetHighContrast(want.hc).SetAccentColor(want.ac)
			p.Frame()
			if seen != want {
				t.Errorf("worker %d updated snap = %+v, want %+v", id, seen, want)
			}
		}(i)
	}

	close(start)
	wg.Wait()

	// Outside any Probe (before App.Run), global system preferences remain at zero defaults.
	if reactive.Peek(ggui.SystemDark()) || reactive.Peek(ggui.SystemReducedMotion()) || reactive.Peek(ggui.SystemHighContrast()) || reactive.Peek(ggui.SystemAccentColor()) != (color.NRGBA{}) {
		t.Fatalf("Probe mutations leaked into global syspref signals: dark=%v rm=%v hc=%v ac=%+v",
			reactive.Peek(ggui.SystemDark()),
			reactive.Peek(ggui.SystemReducedMotion()),
			reactive.Peek(ggui.SystemHighContrast()),
			reactive.Peek(ggui.SystemAccentColor()))
	}
}

func TestProbeLooseNaturalSizingClampingAndHitTesting(t *testing.T) {
	t.Parallel()

	// Without Loose(), Probe lays out root under Tight(viewport), stretching a
	// child that has no fixed size or forcing a smaller Box up to MinW/MinH.
	tightProbe := ggui.NewProbe(widget.EmptyBox().Size(90, 36), ggui.Sz(400, 300))
	defer tightProbe.Close()
	if got := tightProbe.Frame(); got != ggui.Sz(400, 300) {
		t.Fatalf("tight Probe Frame() = %+v, want 400x300", got)
	}

	// With Loose(), Frame() returns natural size and paints hit regions at that size.
	taps := 0
	btn := widget.Tap(widget.EmptyBox().Size(90, 36), func(ggui.UI) { taps++ })
	looseProbe := ggui.NewProbe(btn, ggui.Sz(400, 300)).Loose()
	defer looseProbe.Close()

	if got := looseProbe.Frame(); got != ggui.Sz(90, 36) {
		t.Fatalf("loose Probe Frame() = %+v, want 90x36", got)
	}
	looseProbe.Click(ggui.Pt(200, 150)) // outside natural 90x36 bounds
	if taps != 0 {
		t.Fatalf("click outside natural bounds fired tap: taps=%d, want 0", taps)
	}
	looseProbe.Click(ggui.Pt(45, 18)) // inside natural 90x36 bounds
	if taps != 1 {
		t.Fatalf("click inside natural bounds: taps=%d, want 1", taps)
	}

	// MaxWidth and MaxHeight clamp overflowing content cleanly under Loose(),
	// and Resize updates the loose upper bound on the next frame.
	offset := ggui.State(0.0)
	clamped := widget.Box(
		widget.Scroll(widget.EmptyBox().Size(240, 600)).BindOffset(offset),
	).MaxWidth(180).MaxHeight(120)

	clampProbe := ggui.NewProbe(clamped, ggui.Sz(400, 300)).Loose()
	defer clampProbe.Close()

	if got := clampProbe.Frame(); got != ggui.Sz(180, 120) {
		t.Fatalf("MaxWidth/MaxHeight under Loose() = %+v, want 180x120", got)
	}
	clampProbe.ScrollPixels(ggui.Pt(60, 60), ggui.Pt(0, -45), ggui.Mods{})
	if got := reactive.Peek(offset); got != 45 {
		t.Fatalf("clamped Scroll offset = %v, want 45", got)
	}

	clampProbe.Resize(ggui.Sz(150, 100))
	if got := clampProbe.Frame(); got != ggui.Sz(150, 100) {
		t.Fatalf("after Resize(150, 100) under Loose() = %+v, want 150x100", got)
	}
}
