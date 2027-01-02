package ggui

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

// leaver is a modal overlay that is seen for 250ms after it was dismissed.
func leaver(build func(func()) Widget) OverlaySpec {
	return OverlaySpec{
		Layer: LayerModal, Modal: true, DismissOnEsc: true, DismissOnScrim: true,
		Scrim: color.NRGBA{A: 200},
		Leave: OverlayLeave{Duration: 250 * time.Millisecond},
		Build: build,
	}
}

// scrimAlphas returns the alpha, of 255, of each fill of the whole window that
// the last frame made.
func scrimAlphas(l *frameLoop, size Size) (out []int) {
	for _, op := range l.canvas.fs().strict.draws {
		if op.kind == strictDrawFillRect && op.rect == Rct(Pt(0, 0), size) {
			out = append(out, int(op.rgba&0xffff)/0x101)
		}
	}
	return out
}

// The scrim fades by its own alpha, filled once over the window in each frame.
func TestOverlayLeaveFadesTheScrimsAlpha(t *testing.T) {
	t.Parallel()
	size := Sz(300, 200)
	p := ProbeBuilder(func() Widget { return sized(300, 200) }, size).Strict()
	defer p.Close()
	p.Advance(0)
	p.Do(func(u UI) { u.Present(NewOverlay(leaver(func(func()) Widget { return sized(100, 50) }))) })
	p.Frame()
	p.Key("escape")
	p.Advance(0)
	for i, want := range []int{200, 160, 120, 80, 40} {
		if a := scrimAlphas(&p.frameLoop, size); len(a) != 1 || a[0] < want-1 || a[0] > want+1 {
			t.Errorf("after %dms the scrim was filled with %v, want [%d]", 50*i, a, want)
		}
		p.Advance(50 * time.Millisecond)
	}
}

// A Build.Present whose open becomes false lets its overlay leave, without an
// OnDismiss, and one that is unmounted takes it off at once, also while it
// leaves.
func TestOverlayLeaveOfABindingSetToFalse(t *testing.T) {
	t.Parallel()
	page, open := State(true), State(true)
	dismissed, cleaned := 0, 0
	spec := leaver(func(func()) Widget {
		return Component(func(b Build) Widget {
			b.OnCleanup(func() { cleaned++ })
			return sized(100, 50)
		})
	})
	spec.OnDismiss = func() { dismissed++ }
	p := NewProbe(If(page, func() Widget {
		return Component(func(b Build) Widget {
			b.Present(open, NewOverlay(spec))
			return sized(300, 200)
		})
	}), Sz(300, 200))
	defer p.Close()
	p.Advance(0)
	p.Frame()

	p.Set(open, false)
	p.Frame()
	if up, leaving := len(p.overlays.entries), len(p.overlays.leaving); up != 0 || leaving != 1 || cleaned != 0 {
		t.Fatalf("open set to false: %d up, %d leaving, cleaned %d times", up, leaving, cleaned)
	}
	p.Advance(250 * time.Millisecond)
	p.Frame()
	if len(p.overlays.leaving) != 0 || cleaned != 1 || dismissed != 0 {
		t.Fatalf("faded: %d leaving, cleaned %d times, dismissed %d times", len(p.overlays.leaving), cleaned, dismissed)
	}

	p.Set(open, true)
	p.Frame()
	p.Set(page, false)
	p.Frame()
	if len(p.overlays.entries)+len(p.overlays.leaving) != 0 || cleaned != 2 {
		t.Fatalf("unmounted: %d up, %d leaving, cleaned %d times", len(p.overlays.entries), len(p.overlays.leaving), cleaned)
	}

	p.Set(page, true)
	p.Frame()
	p.Set(open, false)
	p.Frame()
	if len(p.overlays.leaving) != 1 {
		t.Fatalf("%d leaving, want 1", len(p.overlays.leaving))
	}
	p.Set(page, false)
	p.Frame()
	if len(p.overlays.leaving) != 0 || cleaned != 3 {
		t.Fatalf("unmounted while it left: %d leaving, cleaned %d times", len(p.overlays.leaving), cleaned)
	}
	p.AssertCleanClose(t)
}

// What an overlay that leaves shows is held as it is: what OnDismiss clears
// runs no effect, builds nothing and lays nothing out in it.
func TestOverlayLeaveHoldsWhatItShowed(t *testing.T) {
	t.Parallel()
	type user struct{ name string }
	who := State(&user{"june"})
	builds, effects, layouts, paints := 0, 0, 0, 0
	spec := leaver(func(func()) Widget {
		return Component(func(b Build) Widget {
			b.Effect(func(r Read) Cleanup {
				_ = r.Get(who).name
				effects++
				return nil
			})
			return View(who, func(u *user) Widget {
				_ = u.name
				builds++
				return FromFuncs(func(c Constraints, _ Env) Size {
					_ = reactive.Get(who).name
					layouts++
					return c.Constrain(Sz(100, 50))
				}, func(*Canvas, Rect) { paints++ })
			})
		})
	})
	spec.OnDismiss = func() { reactive.Set(who, nil) }
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0)
	p.Do(func(u UI) { u.Present(NewOverlay(spec)) })
	p.Frame()
	b, e, l, painted := builds, effects, layouts, paints
	if b == 0 || e == 0 || l == 0 {
		t.Fatalf("shown with %d builds, %d effects, %d layouts", b, e, l)
	}
	p.Key("escape")
	for range 5 {
		p.Advance(20 * time.Millisecond)
		p.Frame()
	}
	if builds != b || effects != e || layouts != l {
		t.Errorf("while it left: %d builds, %d effects, %d layouts more", builds-b, effects-e, layouts-l)
	}
	if paints == painted || len(p.overlays.leaving) != 1 {
		t.Errorf("painted %d times more, %d leaving", paints-painted, len(p.overlays.leaving))
	}
	p.Advance(250 * time.Millisecond)
	p.Frame()
	p.AssertCleanClose(t)
}

// What Build.Present put up from within an overlay goes when that one is
// dismissed, not when it has faded.
func TestOverlayLeaveTakesOffWhatItPresented(t *testing.T) {
	t.Parallel()
	inner := State(true)
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0)
	var outer OverlayHandle
	p.Do(func(u UI) {
		outer = u.Present(NewOverlay(leaver(func(func()) Widget {
			return Component(func(b Build) Widget {
				b.Present(inner, NewOverlay(leaver(func(func()) Widget { return sized(20, 20) })))
				return sized(100, 50)
			})
		})))
	})
	p.Frame()
	if len(p.overlays.entries) != 2 {
		t.Fatalf("%d overlays are up, want 2", len(p.overlays.entries))
	}
	p.Do(func(UI) { outer.Dismiss() })
	if up, leaving := len(p.overlays.entries), len(p.overlays.leaving); up != 0 || leaving != 1 {
		t.Fatalf("%d overlays are up and %d leave, want 0 and 1", up, leaving)
	}
	p.Advance(0)
	p.Advance(250 * time.Millisecond)
	p.AssertCleanClose(t)
}

// An overlay opened again while the last one leaves may show the same widgets,
// which are mounted afresh in the new one.
func TestOverlayLeaveThenOpenedAgain(t *testing.T) {
	t.Parallel()
	open, n := State(true), State(1)
	shown, mounts, cleaned := 0, 0, 0
	p := NewProbe(Component(func(b Build) Widget {
		body := Component(func(b Build) Widget {
			mounts++
			b.OnCleanup(func() { cleaned++ })
			return View(n, func(v int) Widget { shown = v; return sized(100, 50) })
		})
		b.Present(open, NewOverlay(leaver(func(func()) Widget { return body })))
		return sized(300, 200)
	}), Sz(300, 200))
	defer p.Close()
	p.Advance(0)
	p.Frame()
	p.Set(open, false)
	p.Advance(50 * time.Millisecond)
	p.Set(open, true)
	p.Frame()
	p.Set(n, 2)
	p.Frame()
	if shown != 2 || mounts != cleaned+1 {
		t.Errorf("shows %d, mounted %d times, cleaned %d times", shown, mounts, cleaned)
	}
	p.Advance(time.Second)
	p.Frame()
	p.Set(n, 3)
	p.Frame()
	if shown != 3 || mounts != cleaned+1 {
		t.Errorf("later it shows %d, mounted %d times, cleaned %d times", shown, mounts, cleaned)
	}
}

// A cleanup of an overlay that has faded, and a paint of one that fades, may
// dismiss others.
func TestOverlayLeaveDismissesOthers(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0)
	var up [4]OverlayHandle
	cleaned := 0
	p.Do(func(u UI) {
		for i := range up {
			up[i] = u.Present(NewOverlay(leaver(func(func()) Widget {
				return Component(func(b Build) Widget {
					b.OnCleanup(func() {
						cleaned++
						up[(i+2)%4].Dismiss()
					})
					return sized(100, 50)
				})
			})))
		}
	})
	p.Frame()
	p.Do(func(UI) { up[0].Dismiss(); up[1].Dismiss() })
	p.Advance(0)
	p.Advance(250 * time.Millisecond)
	if cleaned != 2 || len(p.overlays.leaving) != 2 || len(p.overlays.entries) != 0 {
		t.Fatalf("cleaned %d, %d leaving, %d up, want 2, 2 and 0", cleaned, len(p.overlays.leaving), len(p.overlays.entries))
	}
	p.Advance(0)
	p.Advance(250 * time.Millisecond)
	if cleaned != 4 || len(p.overlays.leaving) != 0 {
		t.Fatalf("in the end cleaned %d, %d leaving", cleaned, len(p.overlays.leaving))
	}
}

func TestOverlayLeaveDismissedByAPaint(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0)
	paints, cleaned := [3]int{}, 0
	p.Do(func(u UI) {
		for i := range paints {
			u.Present(NewOverlay(leaver(func(func()) Widget {
				return Component(func(b Build) Widget {
					b.OnCleanup(func() { cleaned++ })
					return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(100, 50)) },
						func(*Canvas, Rect) {
							if paints[i]++; i == 0 && len(p.overlays.leaving) == 3 {
								p.overlays.dropUnseen()
							}
						})
				})
			})))
		}
	})
	p.Frame()
	p.Do(func(UI) {
		for _, e := range slices.Clone(p.overlays.entries) {
			e.dismiss()
		}
	})
	before := paints
	p.Frame()
	if cleaned != 3 || paints[0]+paints[1]+paints[2] != before[0]+before[1]+before[2]+1 {
		t.Errorf("cleaned %d; painted %v, then %v", cleaned, before, paints)
	}
}

// The scrim's own time counts only where there is a scrim, and a Scale that
// is no size leaves the content at its size.
func TestOverlayLeaveTimes(t *testing.T) {
	t.Parallel()
	for _, scrim := range []color.Color{nil, color.Black} {
		spec := leaver(func(func()) Widget { return sized(100, 50) })
		spec.Scrim = scrim
		spec.Leave = OverlayLeave{Duration: 100 * time.Millisecond, Scrim: time.Second, Scale: math.Inf(1)}
		p := NewProbe(sized(300, 200), Sz(300, 200))
		defer p.Close()
		p.Advance(0)
		p.Do(func(u UI) { u.Present(NewOverlay(spec)) })
		p.Frame()
		p.Key("escape")
		p.Advance(0)
		p.Advance(100 * time.Millisecond)
		want := 0
		if scrim != nil {
			want = 1
		}
		if got := len(p.overlays.leaving); got != want {
			t.Errorf("scrim %v: %d leaving after its Duration, want %d", scrim, got, want)
		}
	}
}

// Content that an Update has just put in place was never laid out, and has
// nothing to fade.
func TestOverlayLeaveAfterAnUpdate(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0)
	paints := 0
	spec := leaver(func(func()) Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(100, 50)) },
			func(*Canvas, Rect) { paints++ })
	})
	var h OverlayHandle
	p.Do(func(u UI) { h = u.Present(NewOverlay(spec)) })
	p.Frame()
	paints = 0
	p.Do(func(u UI) {
		h.Update(u, NewOverlay(spec))
		h.Dismiss()
	})
	p.Frame()
	if paints != 0 || len(p.overlays.leaving) != 0 {
		t.Errorf("painted %d times, %d leaving", paints, len(p.overlays.leaving))
	}
}

// A notice that leaves stays where it stood among the others.
func TestOverlayLeaveKeepsANoticesPlace(t *testing.T) {
	t.Parallel()
	type place struct {
		idx    int
		offset float64
	}
	var at place
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0)
	var up [3]OverlayHandle
	p.Do(func(u UI) {
		for i := range up {
			up[i] = u.Present(NewOverlay(OverlaySpec{
				Layer: LayerNotice,
				Leave: OverlayLeave{Duration: 250 * time.Millisecond},
				Build: func(func()) Widget {
					return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(100, 30)) },
						func(*Canvas, Rect) {
							if env := currentEnv(); i == 1 {
								at = place{OverlayLayerIndex(env), OverlayNoticeOffset(env)}
							}
						})
				},
			}))
		}
	})
	p.Frame()
	p.Frame()
	stood := at
	if stood != (place{1, 42}) {
		t.Fatalf("the notice stands at %v", stood)
	}
	p.Do(func(UI) { up[1].Dismiss() })
	at = place{}
	p.Advance(20 * time.Millisecond)
	if at != stood {
		t.Errorf("it leaves at %v, and stood at %v", at, stood)
	}
}

// A window that is hidden runs no frames to fade anything in.
func TestOverlayLeaveInAHiddenWindow(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(300, 200) }, Sz(300, 200))
	defer p.Close()
	p.Step(0)
	cleaned := 0
	var up [2]OverlayHandle
	p.w.Port().Post(func(u UI) {
		for i := range up {
			up[i] = u.Present(NewOverlay(leaver(func(func()) Widget {
				return Component(func(b Build) Widget {
					b.OnCleanup(func() { cleaned++ })
					return sized(100, 50)
				})
			})))
		}
	})
	p.Run(16*time.Millisecond, 5)
	up[0].Dismiss()
	p.Step(16 * time.Millisecond)
	if cleaned != 0 || len(p.w.overlays.leaving) != 1 {
		t.Fatalf("cleaned %d, %d leaving", cleaned, len(p.w.overlays.leaving))
	}
	p.w.cfg.Hidden = true
	p.w.scheduleFrame(nil, false, time.Time{})
	if cleaned != 1 || len(p.w.overlays.leaving) != 0 {
		t.Errorf("hidden: cleaned %d, %d leaving", cleaned, len(p.w.overlays.leaving))
	}
	up[1].Dismiss()
	if cleaned != 2 {
		t.Errorf("dismissed while hidden: cleaned %d", cleaned)
	}
}
