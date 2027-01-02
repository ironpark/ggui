package ggui_test

import (
	"context"
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/transition"
	"github.com/ironpark/ggui/widget"
)

// Hardened Halt: once an overlay starts leaving, its effects, watches, OnFrame,
// OnKey, Port.Post, UI.Post, UI.Async completion, and Debounced timers all stop
// immediately while OnCleanup runs only after the exit transition finishes.
func TestOverlayLeaveHaltsEffectsPostsTimersAndListeners(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	sig := ggui.State(0)
	effectRuns, watchRuns, postRuns, portRuns, frameRuns, keyRuns, asyncDone, cleanups := 0, 0, 0, 0, 0, 0, 0, 0
	var overlayPort ggui.Port
	var debounced *ggui.DebouncedValue[int]
	asyncRelease := make(chan struct{})

	var p *ggui.Probe
	p = ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
			Layer: ggui.LayerModal, Modal: true, DismissOnEsc: true,
			Scrim: color.NRGBA{A: 120},
			Build: func(func()) ggui.Widget {
				return widget.Transition(ggui.Component(func(ob ggui.Build) ggui.Widget {
					overlayPort = ob.Port()
					debounced = ggui.Debounced(sig, 50*time.Millisecond)
					ob.Effect(func(r ggui.Read) ggui.Cleanup {
						_ = r.Get(sig)
						effectRuns++
						return nil
					})
					ob.Watch(sig, func(u ggui.UI, v int) ggui.Cleanup {
						watchRuns++
						if v == 0 {
							u.Async(1, func(_ context.Context, v int) (int, error) {
								<-asyncRelease
								return v, nil
							}, func(_ ggui.UI, _ int, _ error) {
								asyncDone++
							})
						}
						return nil
					})
					p.OnFrame(func() { frameRuns++ })
					p.OnKey(func(ggui.KeyEvent) bool { keyRuns++; return false })
					ob.OnCleanup(func() { cleanups++ })
					return widget.EmptyBox().Size(100, 60).Fill(color.White)
				})).Out(transition.Fade(200 * time.Millisecond))
			},
		}))
		return widget.EmptyBox().Size(200, 200)
	}), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	if effectRuns != 1 || watchRuns != 1 || cleanups != 0 {
		t.Fatalf("open: effect=%d watch=%d cleanups=%d", effectRuns, watchRuns, cleanups)
	}

	// Dismiss via declarative open=false and trigger Debounced before halt finishes.
	p.Do(ggui.SetTo(open, false))
	p.Frame()
	if cleanups != 0 {
		t.Fatalf("cleanups ran before outro finished: %d", cleanups)
	}

	framesAtLeave := frameRuns
	keysAtLeave := keyRuns

	// Release background async work and post via Port while halted.
	close(asyncRelease)
	time.Sleep(15 * time.Millisecond)
	if overlayPort.Post(func(ggui.UI) { postRuns++ }) {
		portRuns++
	}
	p.Do(ggui.SetTo(sig, 42))
	p.Key("a")
	p.Advance(100 * time.Millisecond)
	p.Frame()

	if effectRuns != 1 || watchRuns != 1 || postRuns != 0 || portRuns != 0 || asyncDone != 0 {
		t.Fatalf("halted overlay ran callbacks: effect=%d watch=%d post=%d port=%d async=%d",
			effectRuns, watchRuns, postRuns, portRuns, asyncDone)
	}
	if frameRuns != framesAtLeave || keyRuns != keysAtLeave {
		t.Fatalf("halted overlay ran listeners: frames %d->%d keys %d->%d",
			framesAtLeave, frameRuns, keysAtLeave, keyRuns)
	}
	if got := reactive.Peek(debounced); got != 0 {
		t.Fatalf("halted Debounced updated to %d, want 0", got)
	}
	if cleanups != 0 {
		t.Fatalf("still mid-leave (100/200ms): cleanups=%d, want 0", cleanups)
	}

	// Finish exit transition headless via Advance + Frame (without painting).
	p.Advance(150 * time.Millisecond)
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("after exit finished: cleanups=%d, want 1", cleanups)
	}
}

// Setting open=false and clearing selected=nil in the same action (in either
// order) must never panic a View inside the leaving overlay.
func TestOverlayLeaveSameBatchClearStateDoesNotPanic(t *testing.T) {
	t.Parallel()
	type item struct{ name string }
	for _, clearFirst := range []bool{false, true} {
		name := "close-then-clear"
		if clearFirst {
			name = "clear-then-close"
		}
		t.Run(name, func(t *testing.T) {
			open := ggui.State(true)
			selected := ggui.State(&item{name: "alpha"})
			cleanups := 0
			p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
				b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
					Layer: ggui.LayerModal, Modal: true,
					Scrim: color.NRGBA{A: 100},
					Build: func(func()) ggui.Widget {
						return widget.Transition(ggui.Component(func(ob ggui.Build) ggui.Widget {
							ob.OnCleanup(func() { cleanups++ })
							return ggui.View(selected, func(it *item) ggui.Widget {
								// Dereferencing it would panic if View re-ran after selected=nil.
								return widget.Text(it.name)
							})
						})).Out(transition.Fade(200 * time.Millisecond))
					},
				}))
				return widget.EmptyBox().Size(200, 200)
			}), ggui.Sz(200, 200))
			defer p.Close()
			p.Frame()

			p.Do(func(u ggui.UI) {
				if clearFirst {
					u.Set(selected, nil)
					u.Set(open, false)
				} else {
					u.Set(open, false)
					u.Set(selected, nil)
				}
			})
			p.Frame()
			p.Advance(100 * time.Millisecond)
			p.Frame()
			if cleanups != 0 {
				t.Fatalf("mid-leave cleanups=%d, want 0", cleanups)
			}
			p.Advance(150 * time.Millisecond)
			p.Frame()
			if cleanups != 1 {
				t.Fatalf("post-leave cleanups=%d, want 1", cleanups)
			}
		})
	}
}

// A Canvas.Overlay portal scheduled from inside a leaving overlay (or any
// Canvas.Inert subtree) must stay inert and never register live hit regions.
func TestCanvasOverlayPropagatesExplicitInertDuringLeave(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	portalTaps := 0
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
			Layer: ggui.LayerModal, Modal: true,
			Build: func(func()) ggui.Widget {
				portalBtn := widget.Tap(widget.EmptyBox().Size(80, 40), func(ggui.UI) { portalTaps++ })
				return widget.Transition(ggui.FromFuncs(
					func(c ggui.Constraints, env ggui.Env) ggui.Size {
						ggui.MeasureWidget(portalBtn, c, env)
						return c.Constrain(ggui.Sz(80, 40))
					},
					func(dst *ggui.Canvas, r ggui.Rect) {
						dst.Overlay(func(ov *ggui.Canvas) {
							ov.Paint(portalBtn, ggui.Rct(ggui.Pt(10, 10), ggui.Sz(80, 40)))
						})
					},
				)).Out(transition.Fade(200 * time.Millisecond))
			},
		}))
		return widget.EmptyBox().Size(200, 200)
	}), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	// While live, clicking the queued Canvas.Overlay portal works.
	p.Click(ggui.Pt(30, 25))
	if portalTaps != 1 {
		t.Fatalf("live portal taps = %d, want 1", portalTaps)
	}

	// Dismiss into leaving state; clicking the portal must be ignored (inert).
	p.Do(ggui.SetTo(open, false))
	p.Frame()
	p.Click(ggui.Pt(30, 25))
	if portalTaps != 1 {
		t.Fatalf("leaving portal received tap: %d, want 1", portalTaps)
	}
}

// Reopening Build.Present mid-leave finishes the leaving overlay cleanly before
// mounting the fresh instance, and unmounting the presenter finishes it too.
func TestOverlayLeaveReopenAndPresenterUnmount(t *testing.T) {
	t.Parallel()
	showHost := ggui.State(true)
	open := ggui.State(true)
	builds, cleanups := 0, 0
	p := ggui.NewProbe(ggui.If(showHost, func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
				Layer: ggui.LayerModal, Modal: true,
				Build: func(func()) ggui.Widget {
					return widget.Transition(ggui.Component(func(ob ggui.Build) ggui.Widget {
						builds++
						ob.OnCleanup(func() { cleanups++ })
						return widget.EmptyBox().Size(60, 40)
					})).Out(transition.Fade(200 * time.Millisecond))
				},
			}))
			return widget.EmptyBox().Size(200, 200)
		})
	}), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()
	if builds != 1 || cleanups != 0 {
		t.Fatalf("initial: builds=%d cleanups=%d", builds, cleanups)
	}

	// Start leaving, then reopen at 50ms: old leaving entry must dispose immediately.
	p.Do(ggui.SetTo(open, false))
	p.Frame()
	p.Advance(50 * time.Millisecond)
	p.Frame()
	if cleanups != 0 {
		t.Fatalf("mid-leave cleanups=%d, want 0", cleanups)
	}

	p.Do(ggui.SetTo(open, true))
	p.Frame()
	if builds != 2 || cleanups != 1 {
		t.Fatalf("reopened mid-leave: builds=%d cleanups=%d, want 2/1", builds, cleanups)
	}

	// Start leaving again, then unmount presenter mid-leave: must dispose immediately.
	p.Do(ggui.SetTo(open, false))
	p.Frame()
	p.Do(ggui.SetTo(showHost, false))
	p.Frame()
	if cleanups != 2 {
		t.Fatalf("presenter unmount mid-leave: cleanups=%d, want 2", cleanups)
	}
}

// Multiple nested Out transitions in one overlay coordinate to the longest
// participant duration, and ReducedMotion disposes synchronously.
func TestOverlayNestedOutrosAndReducedMotion(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	cleanups := 0
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
			Layer: ggui.LayerModal, Modal: true,
			Build: func(func()) ggui.Widget {
				return ggui.Component(func(ob ggui.Build) ggui.Widget {
					ob.OnCleanup(func() { cleanups++ })
					return widget.Stack(
						widget.Transition(widget.EmptyBox().Size(200, 200)).Out(transition.Fade(100*time.Millisecond)),
						widget.Transition(widget.EmptyBox().Size(80, 60)).Out(transition.Scale(0.9, 250*time.Millisecond)),
					)
				})
			},
		}))
		return widget.EmptyBox().Size(200, 200)
	}), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	p.Do(ggui.SetTo(open, false))
	p.Frame()
	p.Advance(150 * time.Millisecond)
	p.Frame()
	if cleanups != 0 {
		t.Fatalf("at 150ms (100ms done, 250ms still active): cleanups=%d, want 0", cleanups)
	}
	p.Advance(120 * time.Millisecond)
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("at 270ms (all done): cleanups=%d, want 1", cleanups)
	}

	// Under ReducedMotion, dismissing disposes immediately with zero leaving frames.
	openRM := ggui.State(true)
	rmCleanups := 0
	pRM := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(openRM, ggui.NewOverlay(ggui.OverlaySpec{
			Layer: ggui.LayerModal, Modal: true,
			Build: func(func()) ggui.Widget {
				return widget.Transition(ggui.Component(func(ob ggui.Build) ggui.Widget {
					ob.OnCleanup(func() { rmCleanups++ })
					return widget.EmptyBox().Size(80, 60)
				})).Out(transition.Fade(250 * time.Millisecond))
			},
		}))
		return widget.EmptyBox().Size(200, 200)
	}), ggui.Sz(200, 200)).SetReducedMotion(true)
	defer pRM.Close()
	pRM.Frame()
	pRM.Do(ggui.SetTo(openRM, false))
	pRM.Frame()
	if rmCleanups != 1 {
		t.Fatalf("ReducedMotion should dispose immediately: cleanups=%d, want 1", rmCleanups)
	}
}

// Nested Build.Present overlays opened from inside a parent overlay are dropped
// immediately when the parent begins leaving.
func TestNestedOverlayDroppedWhenParentLeaves(t *testing.T) {
	t.Parallel()
	parentOpen := ggui.State(true)
	childOpen := ggui.State(true)
	parentClean, childBuilt, childClean := 0, 0, 0
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(parentOpen, ggui.NewOverlay(ggui.OverlaySpec{
			Layer: ggui.LayerModal, Modal: true,
			Build: func(func()) ggui.Widget {
				return widget.Transition(ggui.Component(func(pb ggui.Build) ggui.Widget {
					pb.OnCleanup(func() { parentClean++ })
					pb.Present(childOpen, ggui.NewOverlay(ggui.OverlaySpec{
						Layer: ggui.LayerPopover,
						Build: func(func()) ggui.Widget {
							return widget.Transition(ggui.Component(func(cb ggui.Build) ggui.Widget {
								childBuilt++
								cb.OnCleanup(func() { childClean++ })
								return widget.EmptyBox().Size(40, 20)
							})).Out(transition.Fade(300 * time.Millisecond))
						},
					}))
					return widget.EmptyBox().Size(100, 80)
				})).Out(transition.Fade(200 * time.Millisecond))
			},
		}))
		return widget.EmptyBox().Size(200, 200)
	}), ggui.Sz(200, 200))
	defer p.Close()
	// Frame 1 mounts parent overlay (which pushes child); Frame 2 mounts child.
	p.Frame()
	p.Frame()
	if childBuilt != 1 {
		t.Fatalf("child overlay did not mount before dismiss: childBuilt=%d", childBuilt)
	}

	p.Do(ggui.SetTo(parentOpen, false))
	p.Frame()
	if childClean != 1 || parentClean != 0 {
		t.Fatalf("parent started leaving: childClean=%d parentClean=%d, want 1/0", childClean, parentClean)
	}
	p.Advance(250 * time.Millisecond)
	p.Frame()
	if parentClean != 1 {
		t.Fatalf("parent finished leaving: parentClean=%d, want 1", parentClean)
	}
}

// A LayerNotice fading out reserves its vertical stack slot so neither older
// live notices nor a newly pushed notice overlap it.
func TestOverlayLeaveNoticeReservesStackSlot(t *testing.T) {
	t.Parallel()
	var offsets [2]float64
	var h1 ggui.OverlayHandle
	makeNotice := func(slot int) ggui.Overlay {
		return ggui.NewOverlay(ggui.OverlaySpec{
			Layer: ggui.LayerNotice,
			Build: func(func()) ggui.Widget {
				return widget.Transition(ggui.FromFuncs(
					func(c ggui.Constraints, env ggui.Env) ggui.Size {
						return c.Constrain(ggui.Sz(120, 40))
					},
					func(dst *ggui.Canvas, _ ggui.Rect) {
						offsets[slot] = ggui.OverlayNoticeOffset(dst.Env())
					},
				)).Out(transition.Fade(200 * time.Millisecond))
			},
		})
	}

	p := ggui.NewProbe(widget.EmptyBox().Size(300, 300), ggui.Sz(300, 300))
	defer p.Close()
	p.Do(func(u ggui.UI) { h1 = u.Present(makeNotice(0)) })
	p.Frame()
	if offsets[0] != 0 {
		t.Fatalf("first notice offset = %v, want 0", offsets[0])
	}

	// Dismiss first notice into leaving state and push a new notice in the same frame.
	p.Do(func(u ggui.UI) {
		h1.Dismiss()
		u.Present(makeNotice(1))
	})
	p.Frame()
	// First notice occupies [0, 40+12=52); new notice must sit at offset 52, not 0.
	if offsets[1] < 50 {
		t.Fatalf("new notice overlapped leaving notice: offset = %v, want >= 52", offsets[1])
	}

	// Once the leaving notice finishes, the live notice moves into slot 0.
	p.Advance(250 * time.Millisecond)
	p.Frame()
	if offsets[1] != 0 {
		t.Fatalf("after leaving notice finished: live offset = %v, want 0", offsets[1])
	}
}

// Interrupting a symmetric InOut entrance mid-way reverses over the remaining
// progress (fromT * Duration) rather than playing a full exit duration, and
// resizing the viewport drops leaving overlays cleanly.
func TestOverlayLeaveMidEnterSymmetricReversalAndResizeDrop(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()

	open := ggui.State(true)
	cleanups := 0
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{
			Layer: ggui.LayerModal, Modal: true,
			Build: func(func()) ggui.Widget {
				return widget.Transition(ggui.Component(func(ob ggui.Build) ggui.Widget {
					ob.OnCleanup(func() { cleanups++ })
					return widget.EmptyBox().Size(100, 60).Fill(color.White)
				})).InOut(transition.Fade(200 * time.Millisecond).WithEasing(ggui.EaseLinear))
			},
		}))
		return widget.EmptyBox().Size(200, 200)
	}), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame() // enter starts at t=0
	now = now.Add(50 * time.Millisecond)
	p.Frame() // enter at rawT=0.25

	// Dismiss mid-enter: symmetric reverse should take 50ms (0.25 * 200ms).
	p.Do(ggui.SetTo(open, false))
	p.Frame() // leave starts at t=50ms
	if cleanups != 0 {
		t.Fatalf("cleanups at start of mid-enter reverse = %d, want 0", cleanups)
	}
	now = now.Add(30 * time.Millisecond)
	p.Frame()
	if cleanups != 0 {
		t.Fatalf("symmetric mid-enter reverse finished too early at 30ms: cleanups=%d", cleanups)
	}
	now = now.Add(25 * time.Millisecond) // total 55ms > 50ms
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("symmetric mid-enter reverse should finish by 55ms (not 200ms): cleanups=%d", cleanups)
	}

	// Reopen, let it settle, start leaving, then resize viewport -> drops immediately.
	p.Do(ggui.SetTo(open, true))
	p.Frame()
	for range 3 {
		now = now.Add(90 * time.Millisecond)
		p.Frame()
	}
	p.Do(ggui.SetTo(open, false))
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("started second leave: cleanups=%d, want 1", cleanups)
	}
	p.Resize(ggui.Sz(260, 220))
	p.Frame()
	if cleanups != 2 {
		t.Fatalf("resize during leave must drop leaving overlay: cleanups=%d, want 2", cleanups)
	}
}
