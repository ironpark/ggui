package ggui

import (
	"fmt"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

func TestStage24OverlaySynchronousCloseDuringBuild(t *testing.T) {
	t.Parallel()

	// 1. UI.Present with synchronous close() inside spec.Build(close).
	p := NewProbe(Empty(), Sz(400, 300))
	defer p.Close()
	p.Frame()
	baseline := p.LiveComputations()

	cleaned := 0
	dismissed := 0
	sig := State(0)
	p.Port().Post(func(u UI) {
		u.Present(NewOverlay(OverlaySpec{
			Layer: LayerModal,
			OnDismiss: func() {
				dismissed++
			},
			Build: func(close func()) Widget {
				_ = Derived(func(r Read) int { return r.Get(sig) + 1 })
				reactive.OnCleanup(func() { cleaned++ })
				close()
				return Empty()
			},
		}))
	})
	p.Frame()

	if cleaned != 1 {
		t.Fatalf("OnCleanup ran %d times, want 1", cleaned)
	}
	if dismissed != 1 {
		t.Fatalf("OnDismiss ran %d times, want 1", dismissed)
	}
	if len(p.overlays.entries) != 0 {
		t.Fatalf("overlayHost retained %d entries after synchronous close during Build", len(p.overlays.entries))
	}
	if got := p.LiveComputations(); got != baseline {
		t.Fatalf("LiveComputations = %d, want baseline %d (leaked computations)", got, baseline)
	}
	p.AssertCleanClose(t)

	// 2. Build.Present with synchronous close() inside spec.Build(close).
	open := State(false)
	cleaned2 := 0
	dismissed2 := 0
	p2 := NewProbe(Component(func(b Build) Widget {
		b.Present(open, NewOverlay(OverlaySpec{
			Layer: LayerModal,
			OnDismiss: func() {
				dismissed2++
			},
			Build: func(close func()) Widget {
				_ = Derived(func(r Read) int { return r.Get(sig) * 2 })
				reactive.OnCleanup(func() { cleaned2++ })
				close()
				return Empty()
			},
		}))
		return Empty()
	}), Sz(400, 300))
	defer p2.Close()
	p2.Frame()
	base2 := p2.LiveComputations()

	reactive.Set(open, true)
	p2.Frame()
	if cleaned2 != 1 || dismissed2 != 1 {
		t.Fatalf("Build.Present sync close: cleaned=%d dismissed=%d, want 1/1", cleaned2, dismissed2)
	}
	if reactive.Peek(open) {
		t.Fatal("open binding stayed true after synchronous close during Build")
	}
	if len(p2.overlays.entries) != 0 {
		t.Fatalf("overlayHost retained %d entries after Build.Present sync close", len(p2.overlays.entries))
	}
	if got := p2.LiveComputations(); got != base2 {
		t.Fatalf("Build.Present LiveComputations = %d, want %d", got, base2)
	}
	p2.AssertCleanClose(t)
}

func TestStage24PresentReopenWithReactiveViewBody(t *testing.T) {
	t.Parallel()

	open := State(false)
	count := State(0)
	viewBuilds := 0

	labelWidget := func(s string) Widget {
		return FromFuncs(
			func(c Constraints, _ Env) Size { return c.Constrain(Sz(80, 20)) },
			func(dst *Canvas, r Rect) { dst.Leaf(r, SemanticsNode{Role: RoleText, Name: s}) },
		)
	}

	root := Component(func(b Build) Widget {
		body := View(count, func(n int) Widget {
			viewBuilds++
			return labelWidget(fmt.Sprintf("Count=%d", n))
		})
		b.Present(open, NewOverlay(OverlaySpec{
			Layer: LayerModal,
			Modal: true,
			Build: func(func()) Widget { return body },
		}))
		return labelWidget("Page")
	})

	p := NewProbe(root, Sz(400, 300))
	defer p.Close()
	p.Frame()
	baseLive := p.LiveComputations()

	// 1. Open -> Count=0 visible.
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.Semantics().Find(RoleText, "Count=0"); !ok {
		t.Fatalf("Count=0 not visible on first open:\n%s", p.Semantics())
	}

	// 2. Close -> View subscription disposed (no leaked computations).
	reactive.Set(open, false)
	p.Frame()
	if _, ok := p.Semantics().Find(RoleText, "Count=0"); ok {
		t.Fatal("Count=0 still visible after close")
	}
	if got := p.LiveComputations(); got != baseLive {
		t.Fatalf("LiveComputations after close = %d, want %d (View subscription leaked)", got, baseLive)
	}

	// 3. Mutate count while closed: View must NOT rebuild while closed.
	buildsWhileClosed := viewBuilds
	reactive.Set(count, 1)
	p.Frame()
	if viewBuilds != buildsWhileClosed {
		t.Fatalf("View rebuilt while overlay was closed (%d -> %d)", buildsWhileClosed, viewBuilds)
	}

	// 4. Reopen -> Count=1 visible!
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.Semantics().Find(RoleText, "Count=1"); !ok {
		t.Fatalf("Count=1 not visible after reopen:\n%s", p.Semantics())
	}

	// 5. Mutate count while reopened -> Count=2 visible live!
	reactive.Set(count, 2)
	p.Frame()
	if _, ok := p.Semantics().Find(RoleText, "Count=2"); !ok {
		t.Fatalf("Count=2 not visible after live update on reopened overlay:\n%s", p.Semantics())
	}

	// 6. Close again -> 0 leaked computations!
	reactive.Set(open, false)
	p.Frame()
	if got := p.LiveComputations(); got != baseLive {
		t.Fatalf("LiveComputations after second close = %d, want %d", got, baseLive)
	}
	p.AssertCleanClose(t)
}

func TestStage24MinimizedAndHiddenWindowExpiresTimedOverlay(t *testing.T) {
	for _, mode := range []string{"minimized", "hidden"} {
		t.Run(mode, func(t *testing.T) {
			p := NewWindowProbe(func() Widget { return sized(100, 100) }, Sz(200, 200))
			defer p.Close()
			p.Step(0)
			w := p.w
			// Unpin the probe clock so FrameClock tracks real wall time while
			// the window is minimized/hidden, matching a real OS window.
			w.world().frame.pinned = time.Time{}

			dismissed := 0
			w.Port().Post(func(u UI) {
				u.Present(NewOverlay(OverlaySpec{
					Layer:    LayerNotice,
					Duration: 30 * time.Millisecond,
					OnDismiss: func() {
						dismissed++
					},
					Build: func(func()) Widget { return sized(80, 30) },
				}))
			})
			w.runPosted()
			if len(w.overlays.entries) != 1 {
				t.Fatalf("expected 1 active overlay, got %d", len(w.overlays.entries))
			}

			switch mode {
			case "minimized":
				reactive.Set(w.state, WindowMinimized)
			case "hidden":
				w.cfg.Hidden = true
			}

			w.scheduleFrame(nil, false, time.Time{})
			if w.wakeTimer == nil {
				t.Fatalf("%s window with timed overlay did not arm expiry wakeTimer", mode)
			}

			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				w.runPosted()
				if len(w.overlays.entries) == 0 && dismissed == 1 {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if len(w.overlays.entries) != 0 || dismissed != 1 {
				t.Fatalf("%s window failed to expire timed overlay: entries=%d dismissed=%d",
					mode, len(w.overlays.entries), dismissed)
			}
			if w.wakeTimer != nil {
				t.Fatalf("%s window kept wakeTimer armed after all overlays expired", mode)
			}
		})
	}
}
