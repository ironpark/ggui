package ggui_test

import (
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestCurrentModsDuringTapAndShortcut(t *testing.T) {
	var seen ggui.Mods
	btn := ui.Button("Close", func(ggui.UI) {
		seen = ggui.CurrentMods()
	})
	p := ggui.NewProbe(btn, ggui.Sz(200, 80))
	defer p.Close()

	if got := ggui.CurrentMods(); got != (ggui.Mods{}) {
		t.Fatalf("outside dispatch CurrentMods = %+v, want zero", got)
	}
	found, ok := p.Find("Close")
	if !ok {
		t.Fatal("missing Close button")
	}
	p.ClickWith(found.Rect.Center(), ggui.Mods{Ctrl: true, Shift: true})
	if !seen.Ctrl || !seen.Shift || seen.Alt {
		t.Fatalf("seen mods = %+v, want Ctrl+Shift", seen)
	}
	if got := ggui.CurrentMods(); got != (ggui.Mods{}) {
		t.Fatalf("after dispatch CurrentMods = %+v, want zero", got)
	}
}

type pointerRequestFocus struct {
	widgetseal.Impl
	target ggui.KeyHandler
}

func (w *pointerRequestFocus) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(ggui.Sz(100, 40))
}

func (w *pointerRequestFocus) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.HitPointer(r, w)
}

func (w *pointerRequestFocus) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerDown {
		ggui.RequestFocus(w.target)
		return true
	}
	return false
}

type dummyKeyTarget struct {
	widgetseal.Impl
	focused      bool
	focusVisible bool
}

func (k *dummyKeyTarget) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(ggui.Sz(100, 40))
}

func (k *dummyKeyTarget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.HitKey(r, k)
	k.focusVisible = dst.HasFocus(k) && dst.FocusVisible()
}

func (k *dummyKeyTarget) HandleKey(ev ggui.KeyEvent) {
	switch ev.Kind {
	case ggui.KeyFocus:
		k.focused = true
	case ggui.KeyBlur:
		k.focused = false
	}
}

func TestRequestFocusInPointerHandlerAndMoveFocus(t *testing.T) {
	k1 := &dummyKeyTarget{}
	k2 := &dummyKeyTarget{}
	trigger := &pointerRequestFocus{target: k1}
	root := widget.Column(trigger, k1, k2)

	p := ggui.NewProbe(root, ggui.Sz(200, 200))
	defer p.Close()

	// Clicking trigger (which itself has no HitKey) calls RequestFocus(k1)
	// and must not be clobbered by dispatchPresses' post-press setFocus.
	p.Click(ggui.Pt(20, 20))
	if !k1.focused || k2.focused {
		t.Fatalf("after RequestFocus: k1=%v k2=%v, want true/false", k1.focused, k2.focused)
	}

	// Focus that code moves after a click shows no ring, as in browsers;
	// after a key it does.
	if k1.focusVisible {
		t.Fatal("focus moved by a click is visible")
	}
	p.Key("a")
	p.Post(func() { ggui.RequestFocus(k2) })
	p.Frame()
	p.Frame()
	if !k2.focused || !k2.focusVisible {
		t.Fatalf("after a key and RequestFocus: k2=%v vis=%v, want true/true", k2.focused, k2.focusVisible)
	}
	p.Post(func() { ggui.RequestFocus(k1) })
	p.Frame()
	p.Frame()

	// MoveFocus steps forward and backward across painted key targets.
	p.Post(func() { ggui.MoveFocus(1) })
	p.Frame()
	if k1.focused || !k2.focused || !k2.focusVisible {
		t.Fatalf("after MoveFocus(1): k1=%v k2=%v vis=%v, want false/true/true", k1.focused, k2.focused, k2.focusVisible)
	}
	p.Post(func() { ggui.MoveFocus(-1) })
	p.Frame()
	if !k1.focused || k2.focused {
		t.Fatalf("after MoveFocus(-1): k1=%v k2=%v, want true/false", k1.focused, k2.focused)
	}
}

type escapeLayer struct {
	widgetseal.Impl
	trapOwner any
	onTrap    func()
	onEscape1 func()
	onEscape2 func()
	key       ggui.Widget
}

func (e *escapeLayer) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(e.key, c, env)
}

func (e *escapeLayer) Paint(dst *ggui.Canvas, r ggui.Rect) {
	paint := func(dst *ggui.Canvas) {
		dst.Paint(e.key, r)
		if e.onEscape1 != nil {
			dst.OnEscape(e.onEscape1)
		}
		if e.onEscape2 != nil {
			dst.OnEscape(e.onEscape2)
		}
	}
	if e.trapOwner != nil {
		dst.FocusTrap(e.trapOwner, e.onTrap, paint)
		return
	}
	paint(dst)
}

func TestCanvasOnEscapeLIFOAndPrecedenceBeforeTrapAndShortcut(t *testing.T) {
	var order []string
	open1, open2, trapOpen := ggui.State(true), ggui.State(true), ggui.State(true)
	k := &dummyKeyTarget{}

	type state3 struct{ A, B, C bool }
	sig := ggui.Derived(func(ggui.Read) state3 {
		return state3{reactive.Get(open1), reactive.Get(open2), reactive.Get(trapOpen)}
	})
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.View(sig, func(s state3) ggui.Widget {
			l := &escapeLayer{key: k}
			if s.C {
				l.trapOwner = "modal"
				l.onTrap = func() {
					order = append(order, "trap")
					reactive.Set(trapOpen, false)
				}
			}
			if s.A {
				l.onEscape1 = func() {
					order = append(order, "esc1")
					reactive.Set(open1, false)
				}
			}
			if s.B {
				l.onEscape2 = func() {
					order = append(order, "esc2")
					reactive.Set(open2, false)
				}
			}
			return l
		})
	}, ggui.Sz(200, 100))
	defer p.Close()

	p.Shortcut("escape", func() {
		order = append(order, "window")
	})

	p.Key("escape") // closes topmost esc2
	p.Key("escape") // closes esc1
	p.Key("escape") // closes trap
	p.Key("escape") // finally reaches window shortcut

	want := []string{"esc2", "esc1", "trap", "window"}
	if !slices.Equal(order, want) {
		t.Fatalf("escape order = %v, want %v", order, want)
	}
}

func TestFocusTrapPreservesKeyboardFocusVisible(t *testing.T) {
	open := ggui.State(false)
	opener := &dummyKeyTarget{}
	inner := &dummyKeyTarget{}

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.View(open, func(isOpen bool) ggui.Widget {
			if !isOpen {
				return opener
			}
			return widget.Column(opener, &escapeLayer{trapOwner: "dlg", key: inner})
		})
	}, ggui.Sz(200, 120))
	defer p.Close()

	// Keyboard Tab focuses opener with focusVisible = true.
	p.Key("tab")
	p.Frame()
	if !opener.focusVisible {
		t.Fatal("expected opener focusVisible after Tab")
	}

	// Opening the trap while focusVisible is true preserves focusVisible on inner.
	reactive.Set(open, true)
	p.Frame()
	p.Frame()
	if !inner.focused || !inner.focusVisible {
		t.Fatalf("keyboard-opened trap: focused=%v focusVisible=%v, want true/true", inner.focused, inner.focusVisible)
	}
}

func TestCanvasWindowNilUnderProbe(t *testing.T) {
	var got *ggui.Window
	called := false
	w := ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(20, 20)) },
		func(dst *ggui.Canvas, _ ggui.Rect) {
			called = true
			got = dst.Window()
		},
	)
	p := ggui.NewProbe(w, ggui.Sz(50, 50))
	defer p.Close()
	p.Frame()
	if !called || got != nil {
		t.Fatalf("Canvas.Window under Probe = %v (called=%v), want nil", got, called)
	}
}
