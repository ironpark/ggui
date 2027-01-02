package ggui

import (
	"image/color"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

func TestOverlayDoesNotImplementWidget(t *testing.T) {
	t.Parallel()
	overlayType := reflect.TypeFor[Overlay]()
	widgetType := reflect.TypeFor[Widget]()
	if overlayType.Implements(widgetType) {
		t.Fatal("Overlay must not implement Widget")
	}
	ov := NewOverlay(OverlaySpec{
		Layer: LayerModal,
		Build: func(close func()) Widget { return Empty() },
	})
	if _, ok := any(ov).(Widget); ok {
		t.Fatalf("NewOverlay returned %T which unexpectedly implements Widget", ov)
	}
}

func TestOverlayFiveLayerZOrderRegardlessOfInsertionOrder(t *testing.T) {
	t.Parallel()

	var painted []OverlayLayer
	makeLayer := func(layer OverlayLayer) Overlay {
		return NewOverlay(OverlaySpec{
			Layer: layer,
			Build: func(close func()) Widget {
				return FromFuncs(
					func(c Constraints, _ Env) Size { return c.Constrain(Sz(40, 20)) },
					func(_ *Canvas, _ Rect) { painted = append(painted, layer) },
				)
			},
		})
	}

	// Insert intentionally out of order: Inspector, Modal, Popover, Notice, Sheet.
	p := ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			open := State(true)
			b.Present(open, makeLayer(LayerInspector))
			b.Present(open, makeLayer(LayerModal))
			b.Present(open, makeLayer(LayerPopover))
			b.Present(open, makeLayer(LayerNotice))
			b.Present(open, makeLayer(LayerSheet))
			return sized(200, 200)
		})
	}, Sz(300, 200))
	defer p.Close()

	p.Frame()
	want := []OverlayLayer{LayerPopover, LayerSheet, LayerModal, LayerNotice, LayerInspector}
	if !slices.Equal(painted, want) {
		t.Fatalf("overlay paint order = %v, want strict layer order %v", painted, want)
	}
}

func TestLayerInspectorIsolatedAboveUserOverlays(t *testing.T) {
	panel := withPanel(t)
	var paintOrder []string

	w := &Window{}
	w.init(w, nil, func() Widget {
		return Component(func(b Build) Widget {
			open := State(true)
			b.Present(open, NewOverlay(OverlaySpec{
				Layer: LayerModal,
				Modal: true,
				Build: func(close func()) Widget {
					return FromFuncs(
						func(c Constraints, _ Env) Size { return c.Constrain(Sz(80, 40)) },
						func(_ *Canvas, _ Rect) { paintOrder = append(paintOrder, "modal") },
					)
				},
			}))
			b.Present(open, NewOverlay(OverlaySpec{
				Layer: LayerNotice,
				Build: func(close func()) Widget {
					return FromFuncs(
						func(c Constraints, _ Env) Size { return c.Constrain(Sz(80, 40)) },
						func(_ *Canvas, _ Rect) { paintOrder = append(paintOrder, "notice") },
					)
				},
			}))
			return sized(200, 200)
		})
	})
	w.headless()
	defer w.close()
	w.start()

	userOv := &orderedCanvasOverlay{
		onPaint: func() { paintOrder = append(paintOrder, "user-canvas-overlay") },
		rect:    Rct(Pt(0, 0), Sz(50, 50)),
	}
	w.SetOverlay(userOv)
	w.Inspector(true)

	// Verify inspector did not clobber user CanvasOverlay.
	if w.overlay != userOv {
		t.Fatal("Window.Inspector(true) overwrote user SetOverlay")
	}

	ok, err := w.paint(paintPass{size: Sz(300, 200)})
	if err != nil || !ok {
		t.Fatalf("paint failed: ok=%v err=%v", ok, err)
	}
	if !panel.painted {
		t.Fatal("inspector panel was not painted")
	}
	// Modal and notice painted inside paintTree, then user CanvasOverlay, then inspector on LayerInspector.
	wantPrefix := []string{"modal", "notice", "user-canvas-overlay"}
	if !slices.Equal(paintOrder, wantPrefix) {
		t.Fatalf("paintOrder = %v, want %v (before inspector)", paintOrder, wantPrefix)
	}
}

type orderedCanvasOverlay struct {
	onPaint func()
	rect    Rect
}

func (o *orderedCanvasOverlay) Paint(*Canvas) {
	if o.onPaint != nil {
		o.onPaint()
	}
}
func (o *orderedCanvasOverlay) Input(in OverlayInput) bool { return o.rect.Contains(in.Pos) }
func (o *orderedCanvasOverlay) Cursor(Point) (CursorShape, bool) {
	return CursorShapeDefault, false
}

func TestBuildPresentLifecycleLiveEnvEscScrimAndUnmount(t *testing.T) {
	t.Parallel()

	envKey := NewEnvKey[string]("overlay-env")
	envSig := State("initial")
	mounted := State(true)
	open := State(false)
	var seenEnv string
	var dismissCount int
	var triggerClose func()

	p := ProbeBuilder(func() Widget {
		return WithEnv(func(env Env) Env {
			return env.With(envKey, reactive.Get(envSig))
		}, If(mounted, func() Widget {
			return Component(func(b Build) Widget {
				b.Present(open, NewOverlay(OverlaySpec{
					Layer:          LayerModal,
					Modal:          true,
					TrapFocus:      true,
					Scrim:          color.NRGBA{A: 120},
					DismissOnEsc:   true,
					DismissOnScrim: true,
					OnDismiss:      func() { dismissCount++ },
					Build: func(close func()) Widget {
						triggerClose = close
						return FromFuncs(
							func(c Constraints, env Env) Size {
								seenEnv, _ = env.Get(envKey)
								return c.Constrain(Sz(100, 60))
							},
							func(dst *Canvas, r Rect) {
								dst.Node(r, SemanticsNode{Role: RoleDialog, Name: "LiveModal"}, func(*Canvas) {})
							},
						)
					},
				}))
				return sized(200, 200)
			})
		}))
	}, Sz(400, 300))
	defer p.Close()

	// Closed initially.
	p.Frame()
	if _, ok := p.FindSemantics(RoleDialog, "LiveModal"); ok {
		t.Fatal("overlay should not be present when open=false")
	}

	// Open -> mounts and inherits Env.
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.FindSemantics(RoleDialog, "LiveModal"); !ok {
		t.Fatal("overlay should be present when open=true")
	}
	if seenEnv != "initial" {
		t.Fatalf("overlay env = %q, want %q", seenEnv, "initial")
	}

	// Live Env update propagates into already-open overlay!
	reactive.Set(envSig, "updated")
	p.Frame()
	if seenEnv != "updated" {
		t.Fatalf("overlay live env = %q, want %q after update", seenEnv, "updated")
	}

	// Esc dismisses and sets open=false.
	p.Key("escape")
	p.Frame()
	if reactive.Peek(open) {
		t.Fatal("Escape should have set open=false")
	}
	if dismissCount != 1 {
		t.Fatalf("dismissCount = %d, want 1", dismissCount)
	}
	if _, ok := p.FindSemantics(RoleDialog, "LiveModal"); ok {
		t.Fatal("overlay should be gone after Escape")
	}

	// Re-open and dismiss via scrim click (top-left corner is outside centered 100x60 panel).
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.FindSemantics(RoleDialog, "LiveModal"); !ok {
		t.Fatal("overlay should re-open when open=true")
	}
	p.Click(Pt(10, 10))
	p.Frame()
	if reactive.Peek(open) {
		t.Fatal("scrim click should have set open=false")
	}
	if dismissCount != 2 {
		t.Fatalf("dismissCount = %d, want 2", dismissCount)
	}

	// Re-open and dismiss via Build's close() callback.
	reactive.Set(open, true)
	p.Frame()
	triggerClose()
	p.Frame()
	if reactive.Peek(open) {
		t.Fatal("close() should have set open=false")
	}
	if dismissCount != 3 {
		t.Fatalf("dismissCount = %d, want 3", dismissCount)
	}

	// Re-open, then unmount owner component -> closes immediately!
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.FindSemantics(RoleDialog, "LiveModal"); !ok {
		t.Fatal("overlay should be open before unmount")
	}
	reactive.Set(mounted, false)
	p.Frame()
	if _, ok := p.FindSemantics(RoleDialog, "LiveModal"); ok {
		t.Fatal("overlay should close immediately when owner unmounts")
	}
}

func TestUIPresentOneShotCleanupAndFrameClockExpiration(t *testing.T) {
	t.Parallel()

	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0) // pin clock deterministically

	// 1. One-shot overlay with Cleanup dismissal.
	var cleanup Cleanup
	var dismissed int
	p.Port().Post(func(u UI) {
		cleanup = u.Present(NewOverlay(OverlaySpec{
			Layer:     LayerModal,
			Modal:     true,
			OnDismiss: func() { dismissed++ },
			Build: func(close func()) Widget {
				return FromFuncs(
					func(c Constraints, _ Env) Size { return c.Constrain(Sz(80, 40)) },
					func(dst *Canvas, r Rect) {
						dst.Node(r, SemanticsNode{Role: RoleDialog, Name: "OneShot"}, func(*Canvas) {})
					},
				)
			},
		})).Dismiss
	})
	p.Frame()
	if _, ok := p.FindSemantics(RoleDialog, "OneShot"); !ok {
		t.Fatal("one-shot overlay not mounted after UI.Present")
	}
	cleanup()
	cleanup() // idempotent
	p.Frame()
	if _, ok := p.FindSemantics(RoleDialog, "OneShot"); ok {
		t.Fatal("one-shot overlay still visible after Cleanup")
	}
	if dismissed != 1 {
		t.Fatalf("OnDismiss count = %d, want 1", dismissed)
	}

	// 2. FrameClock-driven Duration expiration without intermediate repaints.
	var expired int
	p.Port().Post(func(u UI) {
		u.Present(NewOverlay(OverlaySpec{
			Layer:     LayerNotice,
			Duration:  3 * time.Second,
			OnDismiss: func() { expired++ },
			Build: func(close func()) Widget {
				return FromFuncs(
					func(c Constraints, _ Env) Size { return c.Constrain(Sz(120, 40)) },
					func(dst *Canvas, r Rect) {
						dst.Node(r, SemanticsNode{Role: RoleStatus, Name: "AutoExpire"}, func(*Canvas) {})
					},
				)
			},
		}))
	})
	p.Frame()
	if _, ok := p.FindSemantics(RoleStatus, "AutoExpire"); !ok {
		t.Fatal("timed overlay not shown")
	}
	// Advance directly past duration in one step (no intermediate repaints!).
	p.Advance(3 * time.Second)
	if _, ok := p.FindSemantics(RoleStatus, "AutoExpire"); ok {
		t.Fatal("timed overlay did not expire via FrameClock Advance")
	}
	if expired != 1 {
		t.Fatalf("expired OnDismiss = %d, want 1", expired)
	}
}

type testFocusableControl struct {
	widgetseal.Impl
	name    string
	size    Size
	focused bool
	taps    int
}

func (c *testFocusableControl) Layout(cs Constraints, _ Env) Size { return cs.Constrain(c.size) }
func (c *testFocusableControl) Paint(dst *Canvas, r Rect) {
	dst.HitPointer(r, c)
	dst.HitKey(r, c)
	dst.Node(r, SemanticsNode{Role: RoleButton, Name: c.name}, func(*Canvas) {})
}
func (c *testFocusableControl) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerTap {
		c.taps++
	}
	return ev.Kind == PointerDown || ev.Kind == PointerUp || ev.Kind == PointerTap
}
func (c *testFocusableControl) HandleKey(ev KeyEvent) {
	switch ev.Kind {
	case KeyFocus:
		c.focused = true
	case KeyBlur:
		c.focused = false
	}
}

func TestModalPointerOcclusionAndSameFrameFocusTrapConvergence(t *testing.T) {
	t.Parallel()

	outside := &testFocusableControl{name: "Outside", size: Sz(100, 40)}
	inside1 := &testFocusableControl{name: "Inside1", size: Sz(100, 40)}
	inside2 := &testFocusableControl{name: "Inside2", size: Sz(100, 40)}
	open := State(false)
	showOutside := State(true)

	p := ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			b.Present(open, NewOverlay(OverlaySpec{
				Layer:          LayerModal,
				Modal:          true,
				TrapFocus:      true,
				Scrim:          color.NRGBA{A: 100},
				DismissOnEsc:   true,
				DismissOnScrim: false,
				Build: func(close func()) Widget {
					return column(inside1, inside2)
				},
			}))
			return If(showOutside, func() Widget { return outside })
		})
	}, Sz(400, 300))
	defer p.Close()

	// Click outside button so it has focus.
	p.Click(Pt(20, 20))
	p.Frame()
	if !outside.focused || outside.taps != 1 {
		t.Fatalf("before modal: outside.focused=%v taps=%d, want true/1", outside.focused, outside.taps)
	}

	// Open modal and run ONE single Frame -> FocusTrap MUST converge in the SAME frame!
	reactive.Set(open, true)
	p.Frame()
	if outside.focused {
		t.Fatal("same-frame convergence failed: outside control is still focused after modal opened")
	}
	if !inside1.focused {
		t.Fatal("same-frame convergence failed: inside1 did not receive focus on the opening frame")
	}
	if p.input.focused == nil || p.input.focused.key != inside1 {
		t.Fatalf("same-frame input.focused = %v, want inside1", p.input.focused)
	}
	if idx := p.semantics().FocusIndex(); idx < 0 || p.semantics().Ref(idx).Node.Name != "Inside1" {
		t.Fatalf("same-frame semantics focus = %d, want Inside1", idx)
	}

	// Clicking directly over outside's rect (20, 20) hits the modal scrim (DismissOnScrim=false)
	// and must NEVER click or focus outside!
	p.Click(Pt(20, 20))
	p.Frame()
	if outside.taps != 1 {
		t.Fatalf("PointerDown leaked through Modal scrim: outside.taps = %d, want 1", outside.taps)
	}
	if outside.focused {
		t.Fatal("PointerDown focus leaked through Modal scrim to outside control")
	}

	// Tab cycles strictly within the modal (inside1 <-> inside2).
	p.Key("tab")
	p.Frame()
	if !inside1.focused && !inside2.focused {
		t.Fatal("Tab inside modal lost focus instead of cycling")
	}

	// Close modal via Escape and run ONE single Frame -> focus MUST restore to outside in the SAME frame!
	p.Key("escape")
	p.Frame()
	if reactive.Peek(open) {
		t.Fatal("Escape did not close modal")
	}
	if inside1.focused || inside2.focused {
		t.Fatal("same-frame exit failed: modal control still focused after closing frame")
	}
	if !outside.focused {
		t.Fatal("same-frame exit failed: outside control did not regain focus on the closing frame")
	}

	// Test stale focus clearing when return target unmounts before modal closes.
	reactive.Set(open, true)
	p.Frame()
	if !inside1.focused {
		t.Fatal("expected inside1 focused after re-open")
	}
	reactive.Set(showOutside, false)
	reactive.Set(open, false)
	p.Frame()
	if p.Focused() || inside1.focused || outside.focused {
		t.Fatalf("stale focus not cleared on same frame: p.Focused=%v inside1=%v outside=%v", p.Focused(), inside1.focused, outside.focused)
	}
}

func TestHigherLayerNonTrapEscDismissesBeforeLowerModal(t *testing.T) {
	t.Parallel()

	modalOpen := State(true)
	noticeOpen := State(true)

	p := ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			b.Present(modalOpen, NewOverlay(OverlaySpec{
				Layer:        LayerModal,
				Modal:        true,
				TrapFocus:    true,
				DismissOnEsc: true,
				Build: func(close func()) Widget {
					return sized(100, 60)
				},
			}))
			b.Present(noticeOpen, NewOverlay(OverlaySpec{
				Layer:        LayerNotice,
				Modal:        false,
				TrapFocus:    false,
				DismissOnEsc: true,
				Build: func(close func()) Widget {
					return sized(100, 40)
				},
			}))
			return sized(200, 200)
		})
	}, Sz(300, 200))
	defer p.Close()

	p.Frame()
	// First Esc closes topmost LayerNotice, leaving LayerModal open.
	p.Key("escape")
	p.Frame()
	if reactive.Peek(noticeOpen) {
		t.Fatal("first Escape should close LayerNotice")
	}
	if !reactive.Peek(modalOpen) {
		t.Fatal("first Escape should leave LayerModal open")
	}

	// Second Esc closes LayerModal.
	p.Key("escape")
	p.Frame()
	if reactive.Peek(modalOpen) {
		t.Fatal("second Escape should close LayerModal")
	}
}

func TestFocusTrapClearsStaleFocusWithNilReturnAndMidTrapUnmount(t *testing.T) {
	t.Parallel()

	showFirst := State(true)
	inside1 := &testFocusableControl{name: "First", size: Sz(80, 30)}
	inside2 := &testFocusableControl{name: "Second", size: Sz(80, 30)}
	open := State(false)

	p := ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			b.Present(open, NewOverlay(OverlaySpec{
				Layer:     LayerModal,
				Modal:     true,
				TrapFocus: true,
				Build: func(close func()) Widget {
					return column(
						If(showFirst, func() Widget { return inside1 }),
						inside2,
					)
				},
			}))
			return sized(200, 200)
		})
	}, Sz(300, 200))
	defer p.Close()

	// Nothing focused before modal opens (ret == nil).
	p.Frame()
	if p.Focused() {
		t.Fatal("expected no focus initially")
	}

	// Open modal -> First gets focus in same frame.
	reactive.Set(open, true)
	p.Frame()
	if !inside1.focused {
		t.Fatal("expected inside1 focused on opening frame")
	}

	// Unmount inside1 while trap stays open -> Second converges in same frame!
	reactive.Set(showFirst, false)
	p.Frame()
	if inside1.focused || !inside2.focused {
		t.Fatalf("mid-trap unmount did not converge in same frame: inside1=%v inside2=%v", inside1.focused, inside2.focused)
	}

	// Close modal when ret == nil -> stale focus cleared to nil in same frame!
	reactive.Set(open, false)
	p.Frame()
	if p.Focused() || inside2.focused {
		t.Fatalf("closing trap with nil return target left stale focus: p.Focused=%v inside2=%v", p.Focused(), inside2.focused)
	}
}

func TestOverlayValidationPanics(t *testing.T) {
	t.Parallel()

	mustPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		fn()
	}

	mustPanic("NewOverlay(nil Build)", func() { NewOverlay(OverlaySpec{}) })

	validOv := NewOverlay(OverlaySpec{Build: func(close func()) Widget { return Empty() }})
	var expiredB Build
	var expiredU UI
	p := ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			expiredB = b
			mustPanic("Build.Present(nil open)", func() { b.Present(nil, validOv) })
			mustPanic("Build.Present(nil overlay)", func() { b.Present(State(false), nil) })
			return sized(100, 100)
		})
	}, Sz(100, 100))
	defer p.Close()
	p.Port().Post(func(u UI) {
		expiredU = u
		mustPanic("UI.Present(nil overlay)", func() { u.Present(nil) })
	})
	p.Frame()

	mustPanic("expired Build.Present", func() { expiredB.Present(State(true), validOv) })
	mustPanic("expired UI.Present", func() { expiredU.Present(validOv) })
}

type handleTestNode struct{}

func (handleTestNode) Layout(_ *Layout, c Constraints) Size { return c.Constrain(Sz(10, 10)) }
func (handleTestNode) Paint(*Paint)                         {}

// statusOverlay is a notice-like overlay that paints a RoleStatus node named
// name; build, when set, runs inside its Build.
func statusOverlay(name string, layer OverlayLayer, onDismiss func(), build func() Widget) Overlay {
	return NewOverlay(OverlaySpec{
		Layer:     layer,
		OnDismiss: onDismiss,
		Build: func(func()) Widget {
			var inner Widget
			if build != nil {
				inner = build()
			}
			return FromFuncs(
				func(c Constraints, env Env) Size {
					if inner != nil {
						MeasureWidget(inner, c, env)
					}
					return c.Constrain(Sz(80, 40))
				},
				func(dst *Canvas, r Rect) {
					dst.Node(r, SemanticsNode{Role: RoleStatus, Name: name}, func(dst *Canvas) {
						if inner != nil {
							dst.Paint(inner, r)
						}
					})
				},
			)
		},
	})
}

func TestOverlayHandleUpdateReplacesInPlace(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0)

	var aCleanups, aMountCleanups, aCustomCleanups, aDismissed, bDismissed int
	a := statusOverlay("A", LayerNotice, func() { aDismissed++ }, func() Widget {
		reactive.OnCleanup(func() { aCleanups++ })
		return column(
			Component(func(b Build) Widget {
				b.Effect(func(Read) Cleanup { return func() { aMountCleanups++ } })
				return sized(10, 10)
			}),
			Custom(func(m *Mount) handleTestNode {
				m.OnCleanup(func() { aCustomCleanups++ })
				return handleTestNode{}
			}),
		)
	})
	b := statusOverlay("B", LayerNotice, func() { bDismissed++ }, nil)

	var before, h, after OverlayHandle
	p.Do(func(u UI) {
		before = u.Present(statusOverlay("Before", LayerNotice, nil, nil))
		h = u.Present(a)
		after = u.Present(statusOverlay("After", LayerNotice, nil, nil))
	})
	p.Frame()
	if _, ok := p.FindSemantics(RoleStatus, "A"); !ok {
		t.Fatal("A not shown")
	}
	host := h.entry.host
	id, slot := h.entry.id, slices.Index(host.entries, h.entry)

	var ok bool
	p.Do(func(u UI) { ok = h.Update(u, b) })
	if !ok || !h.Active() {
		t.Fatalf("Update = %v, Active = %v; want both true", ok, h.Active())
	}
	if aCleanups != 1 {
		t.Fatalf("A's build scope cleanups = %d, want 1 (disposed by Update)", aCleanups)
	}
	if aDismissed != 0 {
		t.Fatalf("A's OnDismiss ran %d times on Update, want 0", aDismissed)
	}
	// What A's content mounted goes with it, at the Update, not a frame later.
	if aMountCleanups != 1 || aCustomCleanups != 1 {
		t.Fatalf("component / custom node mounted in A cleaned up %d / %d times on Update, want 1 / 1", aMountCleanups, aCustomCleanups)
	}
	p.Frame()
	if aMountCleanups != 1 || aCustomCleanups != 1 {
		t.Fatalf("component / custom node mounted in A cleaned up %d / %d times, want 1 / 1", aMountCleanups, aCustomCleanups)
	}
	if _, ok := p.FindSemantics(RoleStatus, "A"); ok {
		t.Fatal("A still shown after Update")
	}
	if _, ok := p.FindSemantics(RoleStatus, "B"); !ok {
		t.Fatal("B not shown after Update")
	}
	if h.entry.id != id || slices.Index(host.entries, h.entry) != slot {
		t.Fatalf("Update moved the entry: id %d -> %d, slot %d -> %d", id, h.entry.id, slot, slices.Index(host.entries, h.entry))
	}
	if got := len(host.entries); got != 3 {
		t.Fatalf("entries after Update = %d, want 3", got)
	}

	// A new layer re-sorts the stack.
	p.Do(func(u UI) { ok = h.Update(u, statusOverlay("B popover", LayerPopover, func() { bDismissed++ }, nil)) })
	if !ok || host.entries[0] != h.entry {
		t.Fatalf("Update to LayerPopover: ok = %v, first entry is ours = %v", ok, host.entries[0] == h.entry)
	}
	if bDismissed != 0 {
		t.Fatalf("B's OnDismiss ran %d times on Update, want 0", bDismissed)
	}

	h.Dismiss()
	h.Dismiss()
	if bDismissed != 1 || aDismissed != 0 {
		t.Fatalf("after Dismiss: B OnDismiss = %d, A OnDismiss = %d; want 1, 0", bDismissed, aDismissed)
	}
	if h.Active() {
		t.Fatal("dismissed handle still active")
	}
	p.Do(func(u UI) { ok = h.Update(u, a) })
	p.Frame()
	if ok {
		t.Fatal("Update after Dismiss reported true")
	}
	if _, found := p.FindSemantics(RoleStatus, "A"); found {
		t.Fatal("Update after Dismiss re-showed the overlay")
	}
	if !before.Active() || !after.Active() {
		t.Fatal("the other overlays went down")
	}
}

func TestOverlayHandleUpdateRestartsExpiry(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	p.Advance(0)

	timed := func(name string, d time.Duration) Overlay {
		return NewOverlay(OverlaySpec{Layer: LayerNotice, Duration: d, Build: statusOverlay(name, LayerNotice, nil, nil).OverlaySpec().Build})
	}
	var h OverlayHandle
	p.Do(func(u UI) { h = u.Present(timed("T", 2*time.Second)) })
	p.Frame()
	p.Advance(1500 * time.Millisecond)
	p.Do(func(u UI) { h.Update(u, timed("T2", 2*time.Second)) })
	p.Advance(time.Second)
	if !h.Active() {
		t.Fatal("updated overlay expired on its old lifetime")
	}
	p.Advance(time.Second)
	if h.Active() {
		t.Fatal("updated overlay outlived its new lifetime")
	}

	p.Do(func(u UI) { h = u.Present(timed("U", time.Second)) })
	p.Frame()
	p.Do(func(u UI) { h.Update(u, timed("U2", 0)) })
	p.Advance(5 * time.Second)
	if !h.Active() || !h.entry.expiresAt.IsZero() {
		t.Fatal("an update to Duration 0 kept the old lifetime")
	}
}

func TestOverlayHandleUpdateKeepsRootProvide(t *testing.T) {
	t.Parallel()
	present := func(p *Probe, fn func(UI)) { p.Do(fn) }
	post := func(p *Probe, fn func(UI)) { p.Port().Post(fn) }
	run := func(p *Probe, fn func(UI)) { p.Do(func(UI) { RunAction(fn) }) }
	for _, tc := range []struct {
		name string
		via  func(*Probe, func(UI))
	}{{"Probe.Do", present}, {"Port.Post", post}, {"RunAction", run}} {
		var first, second string
		p := NewProbe(Provide(probeDoEnvKey, "root", sized(100, 100)), Sz(300, 200))
		p.Frame()
		var h OverlayHandle
		tc.via(p, func(u UI) { h = u.Present(envRecorder(&first)) })
		p.Frame()
		ok := false
		tc.via(p, func(u UI) { ok = h.Update(u, envRecorder(&second)) })
		p.Frame()
		p.Frame()
		if !ok {
			t.Errorf("%s: Update reported false", tc.name)
		}
		if first != "root" || second != "root" {
			t.Errorf("%s: overlay Env before/after Update = %q/%q, want root/root", tc.name, first, second)
		}
		p.Close()
	}
}

func TestOverlayHandleUpdateRefusals(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(300, 200), Sz(300, 200))
	defer p.Close()
	other := NewProbe(sized(300, 200), Sz(300, 200))
	defer other.Close()
	p.Frame()
	other.Frame()

	var h OverlayHandle
	var inBuild bool
	self := NewOverlay(OverlaySpec{Layer: LayerNotice, Build: func(func()) Widget {
		RunAction(func(u UI) { inBuild = h.Update(u, statusOverlay("X", LayerNotice, nil, nil)) })
		return sized(10, 10)
	}})
	p.Do(func(u UI) { h = u.Present(statusOverlay("Mine", LayerNotice, nil, nil)) })
	var ok bool
	other.Do(func(u UI) { ok = h.Update(u, statusOverlay("Theirs", LayerNotice, nil, nil)) })
	if ok {
		t.Fatal("Update from another probe's UI reported true")
	}
	p.Do(func(u UI) { ok = h.Update(u, self) })
	if !ok || inBuild {
		t.Fatalf("Update = %v, Update from inside the new Build = %v; want true, false", ok, inBuild)
	}

	mustPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatalf("%s did not panic", name)
			}
		}()
		fn()
	}
	p.Do(func(u UI) {
		mustPanic("Update(nil)", func() { h.Update(u, nil) })
		mustPanic("Update(no Build)", func() { h.Update(u, overlayValue{spec: OverlaySpec{}}) })
	})
	var expired UI
	p.Do(func(u UI) { expired = u })
	mustPanic("Update with an expired UI", func() { h.Update(expired, self) })
}

// scrimToken is an EnvColor that resolves from key and records the seen value.
type scrimToken struct {
	key    EnvKey[string]
	colors map[string]color.Color
	seen   *string
}

func (s scrimToken) RGBA() (r, g, b, a uint32) { return color.NRGBA{A: 1}.RGBA() }

func (s scrimToken) Resolve(env Env) color.Color {
	v, _ := env.Get(s.key)
	*s.seen = v
	return s.colors[v]
}

func TestScrimResolvesInPresenterEnv(t *testing.T) {
	t.Parallel()

	key, seen := NewEnvKey[string]("scrim test"), ""
	mode := State("inner")
	open := State(true)
	innerCol := color.NRGBA{R: 10, G: 20, B: 30, A: 120}
	altCol := color.NRGBA{R: 40, G: 50, B: 60, A: 180}
	tok := scrimToken{
		key:  key,
		seen: &seen,
		colors: map[string]color.Color{
			"inner":       innerCol,
			"alt":         altCol,
			"transparent": color.NRGBA{R: 99, G: 99, B: 99, A: 0},
		},
	}

	p := ProbeBuilder(func() Widget {
		return WithEnv(func(env Env) Env { return env.With(key, reactive.Get(mode)) }, Component(func(b Build) Widget {
			b.Present(open, NewOverlay(OverlaySpec{
				Layer: LayerModal, Modal: true, Scrim: tok,
				Build: func(func()) Widget { return Empty() },
			}))
			return Empty()
		}))
	}, Sz(100, 100)).Strict()
	defer p.Close()

	findScrimFill := func() (uint64, bool) {
		for _, op := range p.canvas.fs().strict.draws {
			if op.kind == strictDrawFillRect && op.rect == Rct(Pt(0, 0), Sz(100, 100)) {
				return op.rgba, true
			}
		}
		return 0, false
	}

	p.Frame()
	if seen != "inner" {
		t.Fatalf("the scrim was resolved with %q, want %q", seen, "inner")
	}
	if got, ok := findScrimFill(); !ok || got != packColorRGBA(innerCol) {
		t.Fatalf("scrim FillRect = (%#x, %v), want resolved color %#x", got, ok, packColorRGBA(innerCol))
	}

	// Updating the presenter's environment live re-resolves and repaints the scrim.
	p.Set(mode, "alt")
	p.Frame()
	if seen != "alt" {
		t.Fatalf("after env update, scrim resolved with %q, want %q", seen, "alt")
	}
	if got, ok := findScrimFill(); !ok || got != packColorRGBA(altCol) {
		t.Fatalf("updated scrim FillRect = (%#x, %v), want %#x", got, ok, packColorRGBA(altCol))
	}

	// A scrim that resolves to alpha == 0 skips emitting a viewport FillRect.
	p.Set(mode, "transparent")
	p.Frame()
	if seen != "transparent" {
		t.Fatalf("transparent scrim resolved with %q, want %q", seen, "transparent")
	}
	if got, ok := findScrimFill(); ok {
		t.Fatalf("alpha=0 scrim unexpectedly emitted FillRect with rgba=%#x", got)
	}
}

// A dismissed overlay with a Leave is seen for a while, and has gone for
// everything else at once.
func TestOverlayLeave(t *testing.T) {
	t.Parallel()
	for _, reduced := range []bool{false, true} {
		p := NewProbe(sized(300, 200), Sz(300, 200))
		defer p.Close()
		p.SetReducedMotion(reduced)
		p.Advance(0)
		var gone, disposed int
		var shown OverlayHandle
		p.Do(func(u UI) {
			shown = u.Present(NewOverlay(OverlaySpec{
				Layer: LayerModal, Modal: true, TrapFocus: true, DismissOnEsc: true,
				Scrim:     color.NRGBA{A: 0x80},
				Leave:     OverlayLeave{Duration: 200 * time.Millisecond, Scale: .9, Scrim: 100 * time.Millisecond},
				OnDismiss: func() { gone++ },
				Build: func(func()) Widget {
					return Component(func(Build) Widget {
						reactive.OnCleanup(func() { disposed++ })
						return sized(100, 50)
					})
				},
			}))
		})
		p.Frame()
		p.Key("escape")
		if gone != 1 || shown.Active() {
			t.Fatalf("reduced %v: dismissed %d times, active %v", reduced, gone, shown.Active())
		}
		if len(p.overlays.entries) != 0 {
			t.Errorf("reduced %v: %d overlays are up", reduced, len(p.overlays.entries))
		}
		want := 1
		if reduced {
			want = 0
		}
		p.Advance(0) // the fade starts with the first frame that shows it
		p.Advance(100 * time.Millisecond)
		if got := len(p.overlays.leaving); got != want || disposed != 1-want {
			t.Errorf("reduced %v: %d leave, disposed %d times", reduced, got, disposed)
		}
		p.Advance(150 * time.Millisecond)
		p.Frame()
		if len(p.overlays.leaving) != 0 || disposed != 1 {
			t.Errorf("reduced %v: in the end %d leave, disposed %d times", reduced, len(p.overlays.leaving), disposed)
		}
	}
}
