package ggui_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/transition"
	"github.com/ironpark/ggui/widget"
)

// If / Remount with a child Transition.Out halts immediately, keeps the branch
// inert and non-vacant (preserving Row/Column gap) while exiting, then disposes
// and collapses once finished. Same-batch state clearing must not panic.
func TestIfOutroHaltsPreservesGapAndDisposesOnFinish(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	type item struct{ label string }
	show := ggui.State(true)
	selected := ggui.State(&item{label: "ok"})
	sig := ggui.State(0)
	taps, effectRuns, cleanups := 0, 0, 0
	var siblingRect ggui.Rect

	sibling := ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(40, 20)) },
		func(_ *ggui.Canvas, r ggui.Rect) { siblingRect = r },
	)

	root := widget.Column(
		ggui.If(show, func() ggui.Widget {
			return widget.Transition(ggui.Component(func(b ggui.Build) ggui.Widget {
				b.Effect(func(r ggui.Read) ggui.Cleanup {
					_ = r.Get(sig)
					effectRuns++
					return nil
				})
				b.OnCleanup(func() { cleanups++ })
				return widget.Tap(ggui.View(selected, func(it *item) ggui.Widget {
					// Dereferencing it panics if View re-runs after selected=nil.
					return widget.Box(widget.Text(it.label)).Size(60, 30)
				}), func(ggui.UI) { taps++ })
			})).Out(transition.Fade(200 * time.Millisecond).WithEasing(ggui.EaseLinear))
		}),
		sibling,
	).Gap(10)

	p := ggui.NewProbe(root, ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	if siblingRect.Origin.Y != 40 { // 30 height + 10 gap
		t.Fatalf("while shown: sibling Y = %v, want 40", siblingRect.Origin.Y)
	}
	p.Click(ggui.Pt(20, 15))
	if taps != 1 || effectRuns != 1 || cleanups != 0 {
		t.Fatalf("while shown: taps=%d effects=%d cleanups=%d", taps, effectRuns, cleanups)
	}

	// Hide and clear selected in the same batch; mutate sig while leaving.
	p.Do(func(u ggui.UI) {
		u.Set(show, false)
		u.Set(selected, nil)
	})
	p.Frame() // leave starts at t=0
	p.Do(ggui.SetTo(sig, 1))
	now = now.Add(100 * time.Millisecond)
	p.Click(ggui.Pt(20, 15)) // mid-leave: inert and gap preserved

	if taps != 1 || effectRuns != 1 || cleanups != 0 {
		t.Fatalf("mid-leave: taps=%d effects=%d cleanups=%d, want 1/1/0", taps, effectRuns, cleanups)
	}
	if siblingRect.Origin.Y != 40 {
		t.Fatalf("mid-leave gap collapsed early: sibling Y = %v, want 40", siblingRect.Origin.Y)
	}

	// Finish exit: disposes and collapses gap (Vacant becomes true).
	now = now.Add(120 * time.Millisecond)
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("after exit: cleanups=%d, want 1", cleanups)
	}
	if siblingRect.Origin.Y != 0 {
		t.Fatalf("after exit: sibling Y = %v, want 0 (vacant collapsed)", siblingRect.Origin.Y)
	}
}

// If/Else paints leaving branch inert underneath and new branch live on top,
// sizes to their max, and rapid toggle mounts a fresh branch cleanly.
func TestIfElseCrossOutroAndRapidToggle(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	branch := ggui.State(true)
	aTaps, bTaps, aClean, bClean := 0, 0, 0, 0
	var painted []string

	root := ggui.If(branch, func() ggui.Widget {
		return widget.Transition(ggui.Component(func(b ggui.Build) ggui.Widget {
			b.OnCleanup(func() { aClean++ })
			return widget.Tap(ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(80, 40)) },
				func(_ *ggui.Canvas, _ ggui.Rect) { painted = append(painted, "A") },
			), func(ggui.UI) { aTaps++ })
		})).Out(transition.Fade(200 * time.Millisecond).WithEasing(ggui.EaseLinear))
	}).Else(func() ggui.Widget {
		return widget.Transition(ggui.Component(func(b ggui.Build) ggui.Widget {
			b.OnCleanup(func() { bClean++ })
			return widget.Tap(ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(50, 60)) },
				func(_ *ggui.Canvas, _ ggui.Rect) { painted = append(painted, "B") },
			), func(ggui.UI) { bTaps++ })
		})).Out(transition.Fade(200 * time.Millisecond).WithEasing(ggui.EaseLinear))
	})

	p := ggui.NewProbe(widget.Align(root).At(0, 0), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	p.Do(ggui.SetTo(branch, false))
	p.Frame() // A starts leaving, B mounts
	now = now.Add(50 * time.Millisecond)
	painted = nil
	p.Frame()
	if len(painted) != 2 || painted[0] != "A" || painted[1] != "B" {
		t.Fatalf("paint order during switch = %v, want [A B]", painted)
	}
	p.Click(ggui.Pt(25, 20))
	if aTaps != 0 || bTaps != 1 || aClean != 0 {
		t.Fatalf("mid-switch: aTaps=%d bTaps=%d aClean=%d, want 0/1/0", aTaps, bTaps, aClean)
	}

	// Rapid toggle back to A while original A is still leaving.
	p.Do(ggui.SetTo(branch, true))
	p.Frame()
	now = now.Add(160 * time.Millisecond) // original A (210ms) done, B (160ms) still leaving
	p.Frame()
	if aClean != 1 || bClean != 0 {
		t.Fatalf("at 210ms/160ms: aClean=%d bClean=%d, want 1/0", aClean, bClean)
	}
	now = now.Add(60 * time.Millisecond) // B (220ms) done
	p.Frame()
	if aClean != 1 || bClean != 1 {
		t.Fatalf("at end: aClean=%d bClean=%d, want 1/1", aClean, bClean)
	}
}

// Local-by-default: an Out inside an If inside an Overlay belongs to the If,
// not to the enclosing Overlay, and ReducedMotion disposes If immediately.
func TestIfOutroIsLocalToIfAndHonorsReducedMotion(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	open := ggui.State(true)
	inner := ggui.State(true)
	cleanups := 0
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
			Layer: ggui.LayerModal, Modal: true,
			Build: func(func()) ggui.Widget {
				return ggui.If(inner, func() ggui.Widget {
					return widget.Transition(ggui.Component(func(cb ggui.Build) ggui.Widget {
						cb.OnCleanup(func() { cleanups++ })
						return widget.EmptyBox().Size(60, 40)
					})).Out(transition.Fade(200 * time.Millisecond))
				})
			},
		}))
		return widget.EmptyBox().Size(200, 200)
	}), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	// Closing outer overlay disposes immediately because the Out is local to If.
	p.Do(ggui.SetTo(open, false))
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("outer overlay should not wait for inner If Out: cleanups=%d, want 1", cleanups)
	}

	// Under ReducedMotion, toggling If off disposes immediately.
	showRM := ggui.State(true)
	rmClean := 0
	pRM := ggui.NewProbe(ggui.If(showRM, func() ggui.Widget {
		return widget.Transition(ggui.Component(func(cb ggui.Build) ggui.Widget {
			cb.OnCleanup(func() { rmClean++ })
			return widget.EmptyBox().Size(50, 30)
		})).Out(transition.Fade(200 * time.Millisecond))
	}), ggui.Sz(100, 100)).SetReducedMotion(true)
	defer pRM.Close()
	pRM.Frame()
	pRM.Do(ggui.SetTo(showRM, false))
	pRM.Frame()
	if rmClean != 1 {
		t.Fatalf("If under ReducedMotion should dispose immediately: rmClean=%d, want 1", rmClean)
	}
}

// Presence and Switcher both support declarative ggui.Transition specs via
// .In/.Out/.InOut while keeping Presence's zero-relayout guarantee.
func TestPresenceAndSwitcherDeclarativeTransitions(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	// Presence with asymmetric In/Out and zero relayouts.
	show := ggui.State(true)
	layouts := 0
	var gotRect ggui.Rect
	child := ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			layouts++
			return c.Constrain(ggui.Sz(60, 20))
		},
		func(_ *ggui.Canvas, r ggui.Rect) { gotRect = r },
	)
	pres := widget.Presence(show, widget.Transition(child).
		In(transition.Slide(0, -20, 100*time.Millisecond).WithEasing(ggui.EaseLinear)).
		Out(transition.Slide(40, 0, 200*time.Millisecond).WithEasing(ggui.EaseLinear)))
	p := ggui.NewProbe(widget.Column(pres), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	if layouts != 1 {
		t.Fatalf("initial Presence layouts = %d, want 1", layouts)
	}

	p.Do(ggui.SetTo(show, false))
	p.Frame() // starts 200ms slide out along +X
	now = now.Add(100 * time.Millisecond)
	p.Frame() // halfway out -> x = 20
	if gotRect.Origin.X < 18 || gotRect.Origin.X > 22 {
		t.Fatalf("Presence Out halfway X = %v, want ~20", gotRect.Origin.X)
	}
	now = now.Add(120 * time.Millisecond)
	p.Frame() // finishes exit and schedules unmount
	p.Frame()
	gotRect = ggui.Rect{}
	p.Frame()
	if gotRect != (ggui.Rect{}) {
		t.Fatalf("Presence still painted after Out completed: %+v", gotRect)
	}

	// Switcher with declarative In / Out (including SlidePercent).
	tab := ggui.State(0)
	var swRects [2]ggui.Rect
	swDisposed := [2]bool{}
	sw := widget.Switcher(tab, func(k int) ggui.Widget {
		reactive.OnCleanup(func() { swDisposed[k] = true })
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(80, 30)) },
			func(_ *ggui.Canvas, r ggui.Rect) { swRects[k] = r },
		)
	}).In(transition.SlidePercent(1, 0, 100*time.Millisecond).WithEasing(ggui.EaseLinear)).
		Out(transition.SlidePercent(-1, 0, 200*time.Millisecond).WithEasing(ggui.EaseLinear))

	pSW := ggui.NewProbe(widget.Column(sw), ggui.Sz(200, 100))
	defer pSW.Close()
	pSW.Frame()
	pSW.Do(ggui.SetTo(tab, 1))
	pSW.Frame()
	now = now.Add(50 * time.Millisecond)
	pSW.Frame()
	// At 50ms: old (200ms) is at 0.75 -> offset -20px; new (100ms) is at 0.5 -> offset +40px.
	if swRects[0].Origin.X < -22 || swRects[0].Origin.X > -18 {
		t.Fatalf("Switcher leaving SlidePercent X = %v, want ~-20", swRects[0].Origin.X)
	}
	if swRects[1].Origin.X < 38 || swRects[1].Origin.X > 42 {
		t.Fatalf("Switcher entering SlidePercent X = %v, want ~40", swRects[1].Origin.X)
	}
	now = now.Add(200 * time.Millisecond)
	pSW.Frame()
	if !swDisposed[0] {
		t.Fatal("Switcher leaving subtree was not disposed after Out completed")
	}
}

// EachKeyed and positional Each support child-declared Transition.Out without
// a list-level .Transition wrapper, while VirtualList still disposes rows
// immediately without lingering.
func TestEachKeyedAndPositionalChildOutroAndVirtualImmediate(t *testing.T) {
	t.Parallel()

	t.Run("EachKeyed child Out", func(t *testing.T) {
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		items := ggui.State([]string{"a", "b"})
		taps := map[string]int{}
		cleanups := map[string]int{}
		builds := map[string]int{}
		rects := map[string]ggui.Rect{}

		list := widget.EachKeyed(items, func(s string) string { return s }, func(b ggui.Build, key string, _ ggui.Source[string]) ggui.Widget {
			builds[key]++
			b.OnCleanup(func() { cleanups[key]++ })
			return widget.Transition(widget.Tap(ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 30)) },
				func(_ *ggui.Canvas, r ggui.Rect) { rects[key] = r },
			), func(ggui.UI) { taps[key]++ })).
				Out(transition.Slide(-40, 0, 200*time.Millisecond).WithEasing(ggui.EaseLinear))
		})

		p := ggui.NewProbe(list, ggui.Sz(200, 200))
		defer p.Close()
		p.Frame()

		// Remove "a": it must stay frozen in place, slide inertly, and keep "b" at y=30.
		p.Do(ggui.SetTo(items, []string{"b"}))
		p.Frame()
		now = now.Add(100 * time.Millisecond)
		clear(rects)
		p.Click(ggui.Pt(20, 15)) // click on leaving row "a"
		if taps["a"] != 0 || cleanups["a"] != 0 {
			t.Fatalf("leaving row a: taps=%d cleanups=%d, want 0/0", taps["a"], cleanups["a"])
		}
		if rects["a"].Origin.X < -22 || rects["a"].Origin.X > -18 {
			t.Fatalf("leaving row a halfway X = %v, want ~-20", rects["a"].Origin.X)
		}
		if rects["b"].Origin.Y != 30 {
			t.Fatalf("row b Y while a leaves = %v, want 30", rects["b"].Origin.Y)
		}

		// Finish exit: "a" disposes and "b" shifts to y=0.
		now = now.Add(120 * time.Millisecond)
		clear(rects)
		p.Frame()
		if cleanups["a"] != 1 {
			t.Fatalf("after exit: cleanups[a] = %d, want 1", cleanups["a"])
		}
		if rects["b"].Origin.Y != 0 {
			t.Fatalf("after exit: row b Y = %v, want 0", rects["b"].Origin.Y)
		}

		// Re-adding a key while its previous row is outro-leaving disposes the
		// halted row immediately and mounts a fresh live instance.
		p.Do(ggui.SetTo(items, []string{"b", "c"}))
		p.Frame()
		p.Do(ggui.SetTo(items, []string{"b"}))
		p.Frame() // "c" starts leaving
		if cleanups["c"] != 0 {
			t.Fatalf("c should still be leaving: cleanups=%d", cleanups["c"])
		}
		p.Do(ggui.SetTo(items, []string{"b", "c"}))
		p.Frame() // "c" returns -> old halted "c" disposed, fresh "c" mounted
		if cleanups["c"] != 1 || builds["c"] != 2 {
			t.Fatalf("returned outro row c: cleanups=%d builds=%d, want 1/2", cleanups["c"], builds["c"])
		}
	})

	t.Run("Each positional child Out", func(t *testing.T) {
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		items := ggui.State([]string{"x", "y"})
		cleanups := 0
		list := widget.Each(items, func(_ int, _ widget.EachItem[string]) ggui.Widget {
			return widget.Transition(ggui.Component(func(b ggui.Build) ggui.Widget {
				b.OnCleanup(func() { cleanups++ })
				return widget.EmptyBox().Size(80, 20).Fill(color.White)
			})).Out(transition.Fade(150 * time.Millisecond))
		})
		p := ggui.NewProbe(list, ggui.Sz(200, 200))
		defer p.Close()
		p.Frame()

		p.Do(ggui.SetTo(items, []string{"x"}))
		p.Frame()
		now = now.Add(50 * time.Millisecond)
		p.Frame()
		if cleanups != 0 {
			t.Fatalf("positional row disposed early: cleanups=%d", cleanups)
		}
		now = now.Add(120 * time.Millisecond)
		p.Frame()
		if cleanups != 1 {
			t.Fatalf("positional row did not dispose after exit: cleanups=%d", cleanups)
		}
	})

	t.Run("VirtualList ignores Out and disposes immediately", func(t *testing.T) {
		items := ggui.State([]string{"v1", "v2"})
		cleanups := 0
		list := widget.VirtualList(items, func(s string) string { return s }, func(b ggui.Build, _ string, _ ggui.Source[string]) ggui.Widget {
			b.OnCleanup(func() { cleanups++ })
			return widget.Transition(widget.EmptyBox().Size(100, 30)).
				Out(transition.Fade(200 * time.Millisecond))
		}).ItemExtent(30)
		p := ggui.NewProbe(widget.Scroll(list), ggui.Sz(200, 200))
		defer p.Close()
		p.Frame()

		p.Do(ggui.SetTo(items, []string{"v2"}))
		p.Frame()
		if cleanups != 1 {
			t.Fatalf("VirtualList row should dispose immediately: cleanups=%d, want 1", cleanups)
		}
	})
}
