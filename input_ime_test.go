//go:build !js

package ggui

import (
	"image"
	"slices"
	"testing"

	"github.com/ironpark/ggui/internal/platform/ime"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggwd"
)

type fakeIMETarget struct {
	enabled  bool
	resets   []uint64
	contexts []struct {
		before, after string
		seq           uint64
	}
}

func (f *fakeIMETarget) DeviceScaleFactor() float64          { return 1 }
func (f *fakeIMETarget) SetTextInputEnabled(enabled bool)    { f.enabled = enabled }
func (f *fakeIMETarget) SetTextInputRect(x, y, w, h float64) {}
func (f *fakeIMETarget) ResetTextInput(upToSeq uint64)       { f.resets = append(f.resets, upToSeq) }
func (f *fakeIMETarget) SetTextInputContextAt(b, a string, s uint64) {
	f.contexts = append(f.contexts, struct {
		before, after string
		seq           uint64
	}{b, a, s})
}

// testNativeEditor is a minimal custom NewIME+TickHandler+KeyHandler widget
// used to test ordered input stream routing through nativeIME in package ggui.
type testNativeEditor struct {
	name        string
	text        string
	caret       int
	selAnchor   int
	comp        string
	imeReplaced bool
	focused     bool
	ime         IME
	changes     []string
	submitted   []string
	events      []string
	keyMods     []Mods
	curMods     []Mods
	onSubmit    func(string)
	onKey       func(KeyEvent) bool
	binding     *StateValue[string]
}

func newTestNativeEditor(name, initial string) *testNativeEditor {
	e := &testNativeEditor{name: name, text: initial, caret: len(initial), selAnchor: len(initial)}
	e.ime = NewIME(IMEHandler{
		Session: func() (image.Rectangle, string, string) {
			e.syncBinding()
			lo, hi := min(e.selAnchor, e.caret), max(e.selAnchor, e.caret)
			return image.Rect(0, 0, 1, 16), e.text[:lo], e.text[hi:]
		},
		Composition: func(text string, caret int) {
			if text != "" {
				e.syncBinding()
			}
			if text == "" && e.imeReplaced {
				e.imeReplaced = false
				lo, hi := min(e.selAnchor, e.caret), max(e.selAnchor, e.caret)
				e.text = e.text[:lo] + e.text[hi:]
				e.selAnchor, e.caret = lo, lo
				e.changes = append(e.changes, e.text)
			}
			e.comp = text
		},
		ReplaceComposition: func(before, text, after string, caret int) {
			e.syncBinding()
			if text == "" {
				e.imeReplaced = false
				e.text = before + after
				e.selAnchor, e.caret = len(before), len(before)
				e.changes = append(e.changes, e.text)
				e.comp = ""
				return
			}
			e.selAnchor, e.caret = len(before), len(e.text)-len(after)
			e.imeReplaced = e.selAnchor < e.caret
			e.comp = text
		},
		Commit: func(text string) {
			e.syncBinding()
			e.imeReplaced = false
			lo, hi := min(e.selAnchor, e.caret), max(e.selAnchor, e.caret)
			e.text = e.text[:lo] + text + e.text[hi:]
			e.selAnchor, e.caret = lo+len(text), lo+len(text)
			e.changes = append(e.changes, e.text)
			e.events = append(e.events, "commit:"+text)
			if e.binding != nil {
				reactive.Set(e.binding, e.text)
			}
		},
		Replace: func(before, text, after string) {
			e.syncBinding()
			e.imeReplaced = false
			e.text = before + text + after
			e.selAnchor, e.caret = len(before)+len(text), len(before)+len(text)
			e.changes = append(e.changes, e.text)
			e.events = append(e.events, "replace:"+text)
			if e.binding != nil {
				reactive.Set(e.binding, e.text)
			}
		},
		CancelComposition: func() {
			if e.imeReplaced {
				e.imeReplaced = false
				e.selAnchor = e.caret
			}
			e.comp = ""
		},
	})
	return e
}

func (e *testNativeEditor) syncBinding() {
	if e.binding == nil || e.comp != "" {
		return
	}
	if v := reactive.Peek(e.binding); v != e.text {
		e.text = v
		e.selAnchor, e.caret = len(v), len(v)
	}
}

func (e *testNativeEditor) HandleTick() bool {
	if !e.focused {
		e.ime.Confirm()
		return false
	}
	handled, _ := e.ime.Update(image.Rect(0, 0, 1, 16))
	return handled
}

func (e *testNativeEditor) HandlePointer(ev PointerEvent) bool { return ev.Kind == PointerDown }

func (e *testNativeEditor) HandleKey(ev KeyEvent) {
	switch ev.Kind {
	case KeyFocus:
		e.focused = true
	case KeyBlur:
		e.ime.Confirm()
		e.focused = false
	case KeyText:
		e.ime.Typed(ev.Text)
	case KeyPress:
		e.keyMods = append(e.keyMods, ev.Mods)
		e.curMods = append(e.curMods, CurrentMods())
		if e.onKey != nil && e.onKey(ev) {
			return
		}
		switch ev.Key {
		case KeyBackspace:
			e.events = append(e.events, "key:backspace")
			if e.comp != "" {
				e.ime.Confirm()
			}
			if e.caret > 0 {
				// Delete last UTF-8 rune.
				i := e.caret - 1
				for i > 0 && (e.text[i]&0xc0) == 0x80 {
					i--
				}
				e.text = e.text[:i] + e.text[e.caret:]
				e.selAnchor, e.caret = i, i
				e.ime.Rebase(e.text[:i], e.text[i:])
			}
		case KeyEnter:
			e.events = append(e.events, "key:enter")
			e.ime.Confirm()
			e.submitted = append(e.submitted, e.text)
			if e.onSubmit != nil {
				e.onSubmit(e.text)
			}
		case KeyEscape:
			if e.comp != "" {
				e.ime.Cancel()
			}
		default:
			e.events = append(e.events, "key:"+ev.Key.String())
		}
	}
}

func (e *testNativeEditor) ConsumesKey(ev KeyEvent) bool {
	return ev.Key != KeyEscape
}

func newTestWindowLoop(target *fakeIMETarget) *Window {
	w := newWindow(nil, nil, Config{}, func() Widget { return nil })
	w.input.ime.win = ime.NewWindow(target)
	return w
}

// §7.1 Test 1: Enter passthrough & preceding key combo (ordered + legacy v7 fallback).
func TestOrderedStreamBackspaceReplaceCommitThenEnter(t *testing.T) {
	target := &fakeIMETarget{}
	w := newTestWindowLoop(target)
	draft := State("전송되고 글자가 남는케이X")
	ed := newTestNativeEditor("a", reactive.Get(draft))
	ed.binding = draft
	ed.onSubmit = func(string) { reactive.Set(draft, "") }

	r := Rct(Pt(0, 0), Sz(200, 40))
	w.input.setRegions([]hitRegion{{rect: r, full: r, key: ed, pointer: ed}}, nil, regionIndex{scopeAt: -1})
	w.input.setFocus(&w.input.regions[0])

	nw := new(ggwd.Window)
	// Ordered stream: Backspace deletes 'X', then Text replaces "케이" (-6..0) with "케이스", then Enter submits.
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyBackspace, Pressed: true})
	_ = w.handle(ggwd.TextEvent{
		Window:      nw,
		Text:        "케이스",
		Replacement: &ggwd.TextRange{Start: -len("케이"), End: 0},
		Seq:         1,
	})
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyEnter, Pressed: true})

	w.deliver(w.takeInput())
	w.syncTextInput()

	wantSubmit := []string{"전송되고 글자가 남는케이스"}
	if !slices.Equal(ed.submitted, wantSubmit) {
		t.Fatalf("submitted = %v, want %v", ed.submitted, wantSubmit)
	}
	if got := reactive.Get(draft); got != "" {
		t.Fatalf("after submit draft = %q, want empty", got)
	}
	if !slices.Equal(ed.events, []string{"key:backspace", "replace:케이스", "key:enter"}) {
		t.Fatalf("events = %v", ed.events)
	}
	if !slices.Equal(target.resets, []uint64{1}) {
		t.Fatalf("resets = %v, want [1]", target.resets)
	}
}

func TestLegacyV7PassthroughOrderFallback(t *testing.T) {
	target := &fakeIMETarget{}
	w := newTestWindowLoop(target)
	ed := newTestNativeEditor("a", "케이X")
	ed.onSubmit = func(string) { ed.text, ed.caret, ed.selAnchor = "", 0, 0 }

	r := Rct(Pt(0, 0), Sz(200, 40))
	w.input.setRegions([]hitRegion{{rect: r, full: r, key: ed, pointer: ed}}, nil, regionIndex{scopeAt: -1})
	w.input.setFocus(&w.input.regions[0])

	nw := new(ggwd.Window)
	// Legacy v7 remote viewer sends Seq=0 with KeyEnter BEFORE TextEvent(Passthrough: true).
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyBackspace, Pressed: true})
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyEnter, Pressed: true})
	_ = w.handle(ggwd.TextEvent{
		Window:      nw,
		Text:        "케이스",
		Replacement: &ggwd.TextRange{Start: -len("케이"), End: 0},
		Passthrough: true,
		Seq:         0,
	})

	w.deliver(w.takeInput())
	if !slices.Equal(ed.submitted, []string{"케이스"}) {
		t.Fatalf("submitted = %v, want [케이스]", ed.submitted)
	}
	if !slices.Equal(ed.events, []string{"key:backspace", "replace:케이스", "key:enter"}) {
		t.Fatalf("events = %v", ed.events)
	}
}

// §7.1 Test 2: Same-frame multi-field click switch + per-event pointer positions.
func TestOrderedStreamSameFrameMultiFieldClickSwitch(t *testing.T) {
	target := &fakeIMETarget{}
	w := newTestWindowLoop(target)
	edA := newTestNativeEditor("A", "")
	edB := newTestNativeEditor("B", "")

	rA := Rct(Pt(0, 0), Sz(100, 40))
	rB := Rct(Pt(0, 60), Sz(100, 40))
	w.input.setRegions([]hitRegion{
		{rect: rA, full: rA, key: edA, pointer: edA},
		{rect: rB, full: rB, key: edB, pointer: edB},
	}, nil, regionIndex{scopeAt: -1})
	w.input.setFocus(&w.input.regions[0])

	nw := new(ggwd.Window)
	// Same frame: Text("가") into A, click B at (10, 70), Text("나") into B.
	_ = w.handle(ggwd.TextEvent{Window: nw, Text: "가", Seq: 1})
	_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: true, X: 10, Y: 70})
	_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: false, X: 10, Y: 70})
	_ = w.handle(ggwd.TextEvent{Window: nw, Text: "나", Seq: 2})

	w.deliver(w.takeInput())
	if edA.text != "가" {
		t.Fatalf("edA.text = %q, want 가", edA.text)
	}
	if edB.text != "나" {
		t.Fatalf("edB.text = %q, want 나", edB.text)
	}
	if !edB.focused || edA.focused {
		t.Fatalf("focus: A=%v B=%v, want A=false B=true", edA.focused, edB.focused)
	}
}

func TestOrderedStreamSameFrameTwoPositionClicks(t *testing.T) {
	w := newTestWindowLoop(&fakeIMETarget{})
	var clicks []string
	btnA := &testButton{onTap: func() { clicks = append(clicks, "A") }}
	btnB := &testButton{onTap: func() { clicks = append(clicks, "B") }}

	rA := Rct(Pt(0, 0), Sz(50, 40))
	rB := Rct(Pt(100, 0), Sz(50, 40))
	w.input.setRegions([]hitRegion{
		{rect: rA, full: rA, pointer: btnA, key: btnA},
		{rect: rB, full: rB, pointer: btnB, key: btnB},
	}, nil, regionIndex{scopeAt: -1})

	nw := new(ggwd.Window)
	_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: true, X: 10, Y: 10})
	_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: false, X: 10, Y: 10})
	_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: true, X: 110, Y: 10})
	_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: false, X: 110, Y: 10})

	w.deliver(w.takeInput())
	if !slices.Equal(clicks, []string{"A", "B"}) {
		t.Fatalf("clicks = %v, want [A B]", clicks)
	}
	if w.input.focused == nil || w.input.focused.key != btnB {
		t.Fatalf("final focus = %v, want btnB", w.input.focused)
	}
}

type testButton struct {
	onTap    func()
	pressed  []KeyEvent
	released []KeyEvent
}

func (b *testButton) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerTap && b.onTap != nil {
		b.onTap()
	}
	return ev.Kind == PointerDown || ev.Kind == PointerUp || ev.Kind == PointerTap
}

func (b *testButton) HandleKey(ev KeyEvent) {
	if ev.Kind == KeyPress {
		b.pressed = append(b.pressed, ev)
		if ev.Key == KeySpace && b.onTap != nil {
			b.onTap()
		}
	}
}

func (b *testButton) HandleKeyRelease(ev KeyEvent) {
	b.released = append(b.released, ev)
}

// §7.1 Test 6: Same-frame submit clear + immediate text, Mods isolation, Tab->Space re-route.
func TestOrderedStreamSubmitClearFollowedByTextAndModsIsolation(t *testing.T) {
	t.Run("submit clear then immediate Text in same frame", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		draft := State("가")
		ed := newTestNativeEditor("a", reactive.Get(draft))
		ed.binding = draft
		ed.onSubmit = func(string) { reactive.Set(draft, "") }

		r := Rct(Pt(0, 0), Sz(200, 40))
		w.input.setRegions([]hitRegion{{rect: r, full: r, key: ed, pointer: ed}}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyEnter, Pressed: true})
		_ = w.handle(ggwd.TextEvent{Window: nw, Text: "나", Seq: 2})

		w.deliver(w.takeInput())
		if got := ed.text; got != "나" {
			t.Fatalf("ed.text = %q, want 나", got)
		}
		if got := reactive.Get(draft); got != "나" {
			t.Fatalf("draft = %q, want 나", got)
		}
	})

	t.Run("per-event Mods and CurrentMods isolation", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		ed := newTestNativeEditor("a", "")
		r := Rct(Pt(0, 0), Sz(200, 40))
		w.input.setRegions([]hitRegion{{rect: r, full: r, key: ed, pointer: ed}}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		// [Key(V, Meta), KeyRelease(Meta), Key(Enter)]
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyMetaLeft, Pressed: true, Modifiers: Mods{Meta: true}})
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyV, Pressed: true, Modifiers: Mods{Meta: true}})
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyMetaLeft, Pressed: false, Modifiers: Mods{}})
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyEnter, Pressed: true, Modifiers: Mods{}})

		w.deliver(w.takeInput())
		if len(ed.keyMods) < 3 {
			t.Fatalf("keyMods = %+v", ed.keyMods)
		}
		last := len(ed.keyMods) - 1
		if ed.keyMods[last].Meta || ed.curMods[last].Meta {
			t.Fatalf("Enter saw Meta=true: ev.Mods=%+v CurrentMods=%+v", ed.keyMods[last], ed.curMods[last])
		}
		// KeyV (index 1) did see Meta=true.
		if !ed.keyMods[1].Meta || !ed.curMods[1].Meta {
			t.Fatalf("KeyV did not see Meta=true: ev.Mods=%+v CurrentMods=%+v", ed.keyMods[1], ed.curMods[1])
		}
	})

	t.Run("Tab then ConsumedByIME Space re-routes to newly focused button", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		ed := newTestNativeEditor("a", "")
		tapped := 0
		btn := &testButton{onTap: func() { tapped++ }}

		rA := Rct(Pt(0, 0), Sz(100, 40))
		rB := Rct(Pt(0, 50), Sz(100, 40))
		w.input.setRegions([]hitRegion{
			{rect: rA, full: rA, key: ed, pointer: ed},
			{rect: rB, full: rB, key: btn, pointer: btn},
		}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		// Tab moves focus from editor to button; trailing Space marked ConsumedByIME
		// by main thread (before it saw the focus move) must still activate the button!
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyTab, Pressed: true})
		_ = w.handle(ggwd.TextEvent{Window: nw, Text: " ", Seq: 1})
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeySpace, Pressed: true, ConsumedByIME: true})

		w.deliver(w.takeInput())
		if tapped != 1 {
			t.Fatalf("button tapped = %d, want 1", tapped)
		}
		if ed.text != "" {
			t.Fatalf("editor text = %q, want empty", ed.text)
		}
	})
}

// §7.1 Test 7: ConsumedByIME suppresses Window.OnKey, Within.OnKey, Exclusive shortcuts & HandleKey.
func TestOrderedStreamConsumedByIMEIsolatesShortcuts(t *testing.T) {
	target := &fakeIMETarget{}
	w := newTestWindowLoop(target)
	var fired []string
	ed := newTestNativeEditor("a", "")
	ed.onKey = func(ev KeyEvent) bool {
		fired = append(fired, "ed.onKey:"+ev.Key.String())
		return false
	}
	w.OnKey(func(ev KeyEvent) bool {
		fired = append(fired, "win.OnKey:"+ev.Key.String())
		return true
	})
	w.Shortcut("a", func() { fired = append(fired, "exclusive:a") }).Exclusive()

	r := Rct(Pt(0, 0), Sz(200, 40))
	w.input.setRegions([]hitRegion{{rect: r, full: r, key: ed, pointer: ed}}, nil, regionIndex{scopeAt: -1})
	w.input.setFocus(&w.input.regions[0])

	nw := new(ggwd.Window)
	// Both [Key(A, ConsumedByIME), Text("a")] (Windows) and [Text("a"), Key(A, ConsumedByIME)] (macOS/X11/Wayland).
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyA, Pressed: true, ConsumedByIME: true})
	_ = w.handle(ggwd.TextEvent{Window: nw, Text: "a", Seq: 1})
	_ = w.handle(ggwd.TextEvent{Window: nw, Text: "b", Seq: 2})
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyB, Pressed: true, ConsumedByIME: true})

	w.deliver(w.takeInput())
	if ed.text != "ab" {
		t.Fatalf("ed.text = %q, want ab", ed.text)
	}
	if len(fired) != 0 {
		t.Fatalf("ConsumedByIME leaked to shortcuts/OnKey: %v", fired)
	}
}

// Mid-stream RequestFocus: immediate when in tree, deferred when unmounted.
func TestOrderedStreamMidStreamRequestFocus(t *testing.T) {
	t.Run("target already in tree receives remaining events in same frame", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		edA := newTestNativeEditor("A", "")
		edB := newTestNativeEditor("B", "")
		edA.onKey = func(ev KeyEvent) bool {
			if ev.Key == KeyEnter {
				RequestFocus(edB)
				return true
			}
			return false
		}

		rA := Rct(Pt(0, 0), Sz(100, 40))
		rB := Rct(Pt(0, 50), Sz(100, 40))
		w.input.setRegions([]hitRegion{
			{rect: rA, full: rA, key: edA, pointer: edA},
			{rect: rB, full: rB, key: edB, pointer: edB},
		}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyEnter, Pressed: true})
		_ = w.handle(ggwd.TextEvent{Window: nw, Text: "hi", Seq: 1})

		w.deliver(w.takeInput())
		if edA.text != "" || edB.text != "hi" {
			t.Fatalf("A=%q B=%q, want A='' B='hi'", edA.text, edB.text)
		}
	})

	t.Run("unmounted target defers remaining events to next frame", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		edA := newTestNativeEditor("A", "")
		edB := newTestNativeEditor("B", "")
		edA.onKey = func(ev KeyEvent) bool {
			if ev.Key == KeyEnter {
				RequestFocus(edB)
				return true
			}
			return false
		}

		rA := Rct(Pt(0, 0), Sz(100, 40))
		rB := Rct(Pt(0, 50), Sz(100, 40))
		// Frame 1: only edA is painted.
		w.input.setRegions([]hitRegion{{rect: rA, full: rA, key: edA, pointer: edA}}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyEnter, Pressed: true})
		_ = w.handle(ggwd.TextEvent{Window: nw, Text: "hi", Seq: 1})
		w.deliver(w.takeInput())
		if edA.text != "" {
			t.Fatalf("deferred text leaked into edA: %q", edA.text)
		}

		// Frame 2: edB mounts and receives focus from focusRequest; deferred text lands in edB.
		w.input.setRegions([]hitRegion{
			{rect: rA, full: rA, key: edA, pointer: edA},
			{rect: rB, full: rB, key: edB, pointer: edB},
		}, nil, regionIndex{scopeAt: -1})
		w.input.applyFocusRequest(w.canvas.fs())
		w.deliver(frameInput{})
		if edB.text != "hi" {
			t.Fatalf("edB.text = %q, want hi", edB.text)
		}
	})
}

// §7.1 Test 8: Inspector chord suppresses key + repeat; OverlayInput keeps summary view.
func TestWindowInspectorChordAndOverlaySummary(t *testing.T) {
	w := newWindow(nil, nil, Config{Inspector: "f12"}, func() Widget { return nil })
	nw := new(ggwd.Window)
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyF12, Pressed: true})
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyF12, Pressed: true, Repeat: true})
	_ = w.handle(ggwd.TextEvent{Window: nw, Text: "x", Seq: 1})
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyX, Pressed: true, ConsumedByIME: true})

	f := w.takeInput()
	oi := overlayInput(f)
	if slices.Contains(oi.Keys, KeyF12) {
		t.Fatalf("Inspector chord leaked into OverlayInput.Keys: %v", oi.Keys)
	}
	if oi.Text != "x" || !slices.Equal(oi.Keys, []KeyboardKey{KeyX}) {
		t.Fatalf("OverlayInput summary = %+v", oi)
	}
}

// H1: syncTextInput disables native IME when focus leaves an editor for a button,
// and immediately enables native IME when focus moves during draw() to a newly mounted editor.
func TestSyncTextInputEditorToButtonAndNewMountedEditor(t *testing.T) {
	t.Run("editor to button disables native IME", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		ed := newTestNativeEditor("a", "")
		btn := &testButton{}

		rA := Rct(Pt(0, 0), Sz(100, 40))
		rB := Rct(Pt(0, 50), Sz(100, 40))
		w.input.setRegions([]hitRegion{
			{rect: rA, full: rA, key: ed, pointer: ed},
			{rect: rB, full: rB, key: btn, pointer: btn},
		}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		// Frame 1: editor holds focus -> IME enabled.
		w.deliver(frameInput{})
		w.syncTextInput()
		if !target.enabled {
			t.Fatal("expected native IME enabled while editor is focused")
		}

		// Frame 2: Tab moves focus from editor to button -> syncTextInput disables IME immediately.
		nw := new(ggwd.Window)
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyTab, Pressed: true})
		w.deliver(w.takeInput())
		w.syncTextInput()
		if target.enabled {
			t.Fatal("native IME remained enabled after Tab moved focus to Button")
		}
	})

	t.Run("newly mounted editor focused via applyFocusRequest enables native IME immediately", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		btn := &testButton{}
		ed := newTestNativeEditor("modal-input", "")

		rBtn := Rct(Pt(0, 0), Sz(100, 40))
		rEd := Rct(Pt(0, 50), Sz(100, 40))

		// Frame 1: button focused, editor not mounted yet; click requests focus on editor.
		btn.onTap = func() { RequestFocus(ed) }
		w.input.setRegions([]hitRegion{{rect: rBtn, full: rBtn, key: btn, pointer: btn}}, nil, regionIndex{scopeAt: -1})
		nw := new(ggwd.Window)
		_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: true, X: 10, Y: 10})
		_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: false, X: 10, Y: 10})
		w.deliver(w.takeInput())

		// Simulate draw() mounting ed and applying focusRequest before syncTextInput().
		w.input.setRegions([]hitRegion{
			{rect: rBtn, full: rBtn, key: btn, pointer: btn},
			{rect: rEd, full: rEd, key: ed, pointer: ed},
		}, nil, regionIndex{scopeAt: -1})
		w.input.applyFocusRequest(w.canvas.fs())
		w.syncTextInput()

		if !target.enabled {
			t.Fatal("native IME was not enabled immediately for newly mounted editor focused during draw")
		}
		if !w.input.ime.ownedBy(ed) {
			t.Fatal("newly mounted editor did not claim IME ownership in syncTextInput")
		}
	})
}

// H2: Deferred keyboard/IME events after unmounted RequestFocus schedule next frame via wantsFrame,
// while PointerUp finishes in the current frame without spurious PointerDrag next frame.
func TestDeferredKeyboardAfterPointerDownRequestFocusFinishesPointerUp(t *testing.T) {
	target := &fakeIMETarget{}
	w := newTestWindowLoop(target)
	ed := newTestNativeEditor("modal-input", "")

	var drags, ups, taps int
	opener := &pointerRecorder{
		onDown: func() { RequestFocus(ed) },
		onDrag: func() { drags++ },
		onUp:   func() { ups++ },
		onTap:  func() { taps++ },
	}
	rOpen := Rct(Pt(0, 0), Sz(100, 40))
	rEd := Rct(Pt(0, 50), Sz(100, 40))
	w.input.setRegions([]hitRegion{{rect: rOpen, full: rOpen, pointer: opener, key: opener}}, nil, regionIndex{scopeAt: -1})

	nw := new(ggwd.Window)
	// Same frame: PointerDown(requests focus on unmounted ed), PointerUp, Text("a").
	_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: true, X: 10, Y: 10})
	_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: false, X: 10, Y: 10})
	_ = w.handle(ggwd.TextEvent{Window: nw, Text: "a", Seq: 1})

	f1 := w.takeInput()
	w.deliver(f1)
	if ups != 1 || taps != 1 || w.input.pressed != nil {
		t.Fatalf("PointerUp did not complete in frame 1: ups=%d taps=%d pressed=%v", ups, taps, w.input.pressed)
	}
	if !w.wantsFrame(f1.drag) {
		t.Fatal("wantsFrame returned false with deferred keyboard events pending")
	}

	// Frame 2: ed mounts and receives focus; deferred "a" arrives with zero spurious PointerDrag.
	w.input.setRegions([]hitRegion{
		{rect: rOpen, full: rOpen, pointer: opener, key: opener},
		{rect: rEd, full: rEd, pointer: ed, key: ed},
	}, nil, regionIndex{scopeAt: -1})
	w.input.applyFocusRequest(w.canvas.fs())
	w.deliver(frameInput{pos: Pt(10, 10)})
	if drags != 0 {
		t.Fatalf("spurious PointerDrag count = %d, want 0", drags)
	}
	if ed.text != "a" {
		t.Fatalf("ed.text = %q, want a", ed.text)
	}
}

type pointerRecorder struct {
	onDown, onDrag, onUp, onTap func()
}

func (p *pointerRecorder) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerDown:
		if p.onDown != nil {
			p.onDown()
		}
		return true
	case PointerDrag:
		if p.onDrag != nil {
			p.onDrag()
		}
		return true
	case PointerUp:
		if p.onUp != nil {
			p.onUp()
		}
		return true
	case PointerTap:
		if p.onTap != nil {
			p.onTap()
		}
		return true
	}
	return false
}

func (p *pointerRecorder) HandleKey(KeyEvent) {}

// M1: When textEnabled == false (non-editor focused), unstamped SetCharCallback TextEvent(Seq:0)
// keeps KeyPress -> Text order and consumedByIME == false so shortcuts run before KeyText.
func TestDisabledTextInputPreservesKeyBeforeTextOrder(t *testing.T) {
	target := &fakeIMETarget{} // target.enabled == false
	w := newTestWindowLoop(target)

	var order []string
	w.Shortcut("a", func() { order = append(order, "exclusive:a") }).Exclusive()
	nonEd := &nonEditorKeyRecorder{onEvent: func(s string) { order = append(order, s) }}

	r := Rct(Pt(0, 0), Sz(100, 40))
	w.input.setRegions([]hitRegion{{rect: r, full: r, key: nonEd}}, nil, regionIndex{scopeAt: -1})
	w.input.setFocus(&w.input.regions[0])

	nw := new(ggwd.Window)
	_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyA, Pressed: true})
	_ = w.handle(ggwd.TextEvent{Window: nw, Text: "a", Seq: 0})

	w.deliver(w.takeInput())
	if !slices.Equal(order, []string{"exclusive:a", "text:a"}) {
		t.Fatalf("order = %v, want [exclusive:a text:a]", order)
	}
}

type nonEditorKeyRecorder struct {
	onEvent func(string)
}

func (r *nonEditorKeyRecorder) HandleKey(ev KeyEvent) {
	switch ev.Kind {
	case KeyPress:
		r.onEvent("key:" + ev.Key.String())
	case KeyText:
		r.onEvent("text:" + ev.Text)
	}
}

// M3: End-to-end Window.handle -> dispatch -> nativeIME coverage for mergedIntoText,
// deletedByKey vs cancel Done, and mid-composition multi-field click + stale Done.
func TestEndToEndMergedDoneDeletedByKeyAndComposingFieldSwitch(t *testing.T) {
	t.Run("mergedIntoText applies ReplaceComposition + Done + Text in one change", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		ed := newTestNativeEditor("a", "가ㅁ다")
		ed.selAnchor, ed.caret = len("가ㅁ"), len("가ㅁ")

		r := Rct(Pt(0, 0), Sz(200, 40))
		w.input.setRegions([]hitRegion{{rect: r, full: r, key: ed, pointer: ed}}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		// Frame 1: ReplaceComposition selects "ㅁ" with marked "매".
		_ = w.handle(ggwd.CompositionEvent{
			Window:      nw,
			Text:        "매",
			Start:       len("매"),
			End:         len("매"),
			Replacement: &ggwd.TextRange{Start: -len("ㅁ"), End: 0},
			Seq:         1,
		})
		w.deliver(w.takeInput())
		if len(ed.changes) != 0 {
			t.Fatalf("premature change during ReplaceComposition: %v", ed.changes)
		}

		// Frame 2: Done followed immediately by Text("맥") -> mergedIntoText skips Done, 1 atomic change.
		_ = w.handle(ggwd.CompositionEvent{Window: nw, Text: "", Done: true, Seq: 2})
		_ = w.handle(ggwd.TextEvent{Window: nw, Text: "맥", Seq: 3})
		w.deliver(w.takeInput())
		if ed.text != "가맥다" || !slices.Equal(ed.changes, []string{"가맥다"}) {
			t.Fatalf("text=%q changes=%v, want 가맥다 / [가맥다]", ed.text, ed.changes)
		}
	})

	t.Run("deletedByKey deletes replaced span while standalone Done preserves original", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		ed := newTestNativeEditor("a", "한글다")
		ed.selAnchor, ed.caret = len("한글"), len("한글")

		r := Rct(Pt(0, 0), Sz(200, 40))
		w.input.setRegions([]hitRegion{{rect: r, full: r, key: ed, pointer: ed}}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		// Backspace emptying replaced composition: [Composition("", Done:true), KeyPress(Backspace, ConsumedByIME:true)]
		_ = w.handle(ggwd.CompositionEvent{
			Window:      nw,
			Text:        "그",
			Start:       len("그"),
			End:         len("그"),
			Replacement: &ggwd.TextRange{Start: -len("글"), End: 0},
			Seq:         1,
		})
		_ = w.handle(ggwd.CompositionEvent{Window: nw, Text: "", Done: true, Seq: 2})
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyBackspace, Pressed: true, ConsumedByIME: true})
		w.deliver(w.takeInput())
		if ed.text != "한다" {
			t.Fatalf("after deletedByKey Backspace text = %q, want 한다", ed.text)
		}

		// Standalone Done (no deleting key) preserves original text.
		ed.text, ed.selAnchor, ed.caret = "가나다", len("가나"), len("가나")
		ed.ime.Rebase("가나", "다")
		_ = w.handle(ggwd.CompositionEvent{
			Window:      nw,
			Text:        "너",
			Start:       len("너"),
			End:         len("너"),
			Replacement: &ggwd.TextRange{Start: -len("나"), End: 0},
			Seq:         3,
		})
		_ = w.handle(ggwd.CompositionEvent{Window: nw, Text: "", Done: true, Seq: 4})
		w.deliver(w.takeInput())
		if ed.text != "가나다" || ed.selAnchor != ed.caret {
			t.Fatalf("standalone Done mutated original text: text=%q sel=%d..%d", ed.text, ed.selAnchor, ed.caret)
		}
	})

	t.Run("composing in Field A then click Field B + stale Done + Text into B", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		edA := newTestNativeEditor("A", "")
		edB := newTestNativeEditor("B", "")

		rA := Rct(Pt(0, 0), Sz(100, 40))
		rB := Rct(Pt(0, 60), Sz(100, 40))
		w.input.setRegions([]hitRegion{
			{rect: rA, full: rA, key: edA, pointer: edA},
			{rect: rB, full: rB, key: edB, pointer: edB},
		}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		// Composing "가" in A -> click B (blurs & confirms A -> "가") -> stale Done from A's reset -> Text("나") into B.
		_ = w.handle(ggwd.CompositionEvent{Window: nw, Text: "가", Start: len("가"), End: len("가"), Seq: 1})
		_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: true, X: 10, Y: 70})
		_ = w.handle(ggwd.MouseButtonEvent{Window: nw, Button: MouseButtonLeft, Pressed: false, X: 10, Y: 70})
		_ = w.handle(ggwd.CompositionEvent{Window: nw, Text: "", Done: true, Seq: 2})
		_ = w.handle(ggwd.TextEvent{Window: nw, Text: "나", Seq: 3})

		w.deliver(w.takeInput())
		if edA.text != "가" || edA.comp != "" {
			t.Fatalf("edA text=%q comp=%q, want 가 / ''", edA.text, edA.comp)
		}
		if edB.text != "나" || edB.comp != "" {
			t.Fatalf("edB text=%q comp=%q, want 나 / ''", edB.text, edB.comp)
		}
	})
}

// Step 3b: ReplacedText mismatch guard in same-frame [Backspace, Text(Repl, ReplacedText)]
// and KeyEvent.IMEInputSource propagation to OnKey, HandleKey, and HandleKeyRelease.
func TestOrderedStreamReplacedTextMismatchAndIMEInputSource(t *testing.T) {
	t.Run("same-frame Backspace then stale-Replacement Text preserves earlier rune", func(t *testing.T) {
		target := &fakeIMETarget{}
		w := newTestWindowLoop(target)
		ed := newTestNativeEditor("a", "가다")

		r := Rct(Pt(0, 0), Sz(200, 40))
		w.input.setRegions([]hitRegion{{rect: r, full: r, key: ed, pointer: ed}}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyBackspace, Pressed: true})
		_ = w.handle(ggwd.TextEvent{
			Window:       nw,
			Text:         "담",
			Replacement:  &ggwd.TextRange{Start: -len("다"), End: 0},
			ReplacedText: "다",
			Seq:          1,
		})
		w.deliver(w.takeInput())
		if ed.text != "가담" {
			t.Fatalf("ed.text = %q, want 가담", ed.text)
		}
	})

	t.Run("IMEInputSource propagates to OnKey, HandleKey, and HandleKeyRelease", func(t *testing.T) {
		w := newTestWindowLoop(&fakeIMETarget{})
		var onKeySources []bool
		w.OnKey(func(ev KeyEvent) bool {
			onKeySources = append(onKeySources, ev.IMEInputSource)
			return false
		})
		btn := &testButton{}
		r := Rct(Pt(0, 0), Sz(100, 40))
		w.input.setRegions([]hitRegion{{rect: r, full: r, key: btn, pointer: btn}}, nil, regionIndex{scopeAt: -1})
		w.input.setFocus(&w.input.regions[0])

		nw := new(ggwd.Window)
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyJ, Pressed: true, IMEInputSource: true})
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyJ, Pressed: false, IMEInputSource: true})
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyK, Pressed: true, IMEInputSource: false})
		_ = w.handle(ggwd.KeyEvent{Window: nw, Key: KeyK, Pressed: false, IMEInputSource: false})

		w.deliver(w.takeInput())
		if !slices.Equal(onKeySources, []bool{true, false}) {
			t.Fatalf("OnKey IMEInputSource = %v, want [true false]", onKeySources)
		}
		if len(btn.pressed) != 2 || !btn.pressed[0].IMEInputSource || btn.pressed[1].IMEInputSource {
			t.Fatalf("HandleKey pressed = %+v", btn.pressed)
		}
		if len(btn.released) != 2 || !btn.released[0].IMEInputSource || btn.released[1].IMEInputSource {
			t.Fatalf("HandleKeyRelease released = %+v", btn.released)
		}
	})
}
