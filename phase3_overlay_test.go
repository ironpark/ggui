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

func TestPhase3OverlayDoesNotImplementWidget(t *testing.T) {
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

func TestPhase3OverlayFiveLayerZOrderRegardlessOfInsertionOrder(t *testing.T) {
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

func TestPhase3LayerInspectorIsolatedAboveUserOverlays(t *testing.T) {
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

func TestPhase3BuildPresentLifecycleLiveEnvEscScrimAndUnmount(t *testing.T) {
	t.Parallel()

	envKey := NewEnvKey[string]("phase3-test-env")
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

func TestPhase3UIPresentOneShotCleanupAndFrameClockExpiration(t *testing.T) {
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
		}))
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

func TestPhase3ModalPointerOcclusionAndSameFrameFocusTrapConvergence(t *testing.T) {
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

func TestPhase3HigherLayerNonTrapEscDismissesBeforeLowerModal(t *testing.T) {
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

func TestPhase3FocusTrapClearsStaleFocusWithNilReturnAndMidTrapUnmount(t *testing.T) {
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

func TestPhase3OverlayValidationPanics(t *testing.T) {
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
