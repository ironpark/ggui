package ggui

import (
	"slices"
	"sync/atomic"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/xutil"
)

// The types ggui hands a widget that come from ggwd, under ggui's own names,
// so that a widget package imports ggui alone. They are aliases, not
// definitions: ggui.KeyEnter and ggwd.KeyEnter are the same value of the same
// type, so code written either way keeps working and the two mix freely. The
// input vocabulary is ggwd's, and its events carry it as they are. What the
// aliases do not do is hide ggfx; ggui renders with it, and Canvas.Image is
// still a *ggfx.Image.

//go:generate go run ./internal/tools/keygen/cmd -o keys_gen.go

// KeyboardKey is a physical key on the keyboard, named for what it is on a US
// layout. The constants are in keys_gen.go; Chord and KeyEvent carry them,
// and ParseChord reads them from a string.
type KeyboardKey = ggwd.Key

// KeyMax is the largest KeyboardKey, for ranging over all of them.
const KeyMax = ggwd.KeyMax

// CursorShape is what the pointer looks like over a region; a widget picks
// one when it registers the region with Hit or HitCursor.
type CursorShape = ggwd.CursorShape

// The cursor shapes a platform offers. CursorShapeDefault is the arrow, and
// the zero value: what shows where no region asks for a shape, and what a
// region asks for to show the arrow over one beneath it that asks for
// another.
const (
	CursorShapeDefault    = ggwd.CursorShapeDefault
	CursorShapeText       = ggwd.CursorShapeText
	CursorShapeCrosshair  = ggwd.CursorShapeCrosshair
	CursorShapePointer    = ggwd.CursorShapePointer
	CursorShapeEWResize   = ggwd.CursorShapeEWResize
	CursorShapeNSResize   = ggwd.CursorShapeNSResize
	CursorShapeNESWResize = ggwd.CursorShapeNESWResize
	CursorShapeNWSEResize = ggwd.CursorShapeNWSEResize
	CursorShapeMove       = ggwd.CursorShapeMove
	CursorShapeNotAllowed = ggwd.CursorShapeNotAllowed
)

// MouseButton is which button a PointerEvent came from.
type MouseButton = ggwd.MouseButton

// The buttons ggui routes. A press of anything else is ignored.
const (
	MouseButtonLeft   = ggwd.MouseButtonLeft
	MouseButtonMiddle = ggwd.MouseButtonMiddle
	MouseButtonRight  = ggwd.MouseButtonRight
)

// ScrollPhase is where a trackpad's scroll is in the gesture making it.
type ScrollPhase = ggwd.ScrollPhase

const (
	ScrollPhaseNone          = ggwd.ScrollPhaseNone          // a wheel, or no gesture reported
	ScrollPhaseBegan         = ggwd.ScrollPhaseBegan         // the fingers start to move
	ScrollPhaseChanged       = ggwd.ScrollPhaseChanged       // the fingers move on
	ScrollPhaseEnded         = ggwd.ScrollPhaseEnded         // the fingers lift
	ScrollPhaseMomentum      = ggwd.ScrollPhaseMomentum      // momentum after they lift
	ScrollPhaseMomentumEnded = ggwd.ScrollPhaseMomentumEnded // the momentum stops
)

// laterPhase is the phase a frame's scrolls report, of what it had and
// the next: the fingers lifting stays reported over all after it in the
// frame, momentum too, so a gesture is not seen still on; the momentum
// stopping, over more momentum; and the fingers starting to move over
// their moving on, so a new gesture is seen to begin.
func laterPhase(had, next ScrollPhase) ScrollPhase {
	switch {
	case had == ScrollPhaseEnded:
		return had
	case had == ScrollPhaseBegan && next == ScrollPhaseChanged:
		// The fingers starting to move, which ends the last gesture's
		// latch, is kept over their moving on.
		return had
	case had == ScrollPhaseMomentumEnded && (next == ScrollPhaseMomentum || next == ScrollPhaseNone):
		return had
	}
	return next
}

// Chord is a key with modifiers, as a shortcut names it: "cmd+s",
// "ctrl+shift+z", "escape". Parse one with ParseChord. It is a ggwd.Chord;
// ggwd parses, matches and labels it.
type Chord ggwd.Chord

// Modified reports whether the chord holds a modifier other than Shift,
// which is what makes it run before the focused widget.
func (c Chord) Modified() bool { return ggwd.Chord(c).Modified() }

// String writes the chord back the way ParseChord reads it.
func (c Chord) String() string { return ggwd.Chord(c).String() }

// Label writes the chord the way the platform shows it to a user, in a
// menu or a tooltip: "⇧⌘S" on macOS, "Ctrl+Shift+S" elsewhere.
func (c Chord) Label() string { return ggwd.Chord(c).Label() }

// Is reports whether ev is a press of c: the same key with the same
// modifiers, no more and no fewer.
func (ev KeyEvent) Is(c Chord) bool {
	return ev.Kind == KeyPress && ggwd.Chord(c).Matches(ev.Key, ev.Mods)
}

// held is the modifiers a press of c holds on this platform, cmd turned
// into Meta on macOS and Ctrl elsewhere.
func (c Chord) held() Mods { return ggwd.Chord(c).Held() }

// ParseChord reads a chord such as "cmd+s", "ctrl+shift+z", "alt+enter"
// or "f1". See ggwd.ParseChord for the names it reads.
func ParseChord(s string) (Chord, error) {
	c, err := ggwd.ParseChord(s)
	return Chord(c), err
}

// MustChord is ParseChord for a chord written in the source; it panics on
// an error.
func MustChord(s string) Chord { return Chord(ggwd.MustChord(s)) }

// ShortcutHandle is a registered shortcut, for making it exclusive or
// removing it.
type ShortcutHandle struct {
	chord     Chord
	fn        func()
	owner     *inputState
	exclusive bool
	removed   bool
}

// shortcutMutGen bumps whenever any ShortcutHandle is added, removed, or made
// exclusive so ShortcutSnapshot publishing can skip rebuilding unchanged sets.
var shortcutMutGen atomic.Uint64

// Exclusive makes a bare-key shortcut run before the focused widget and
// take the key from it, as a chord with a modifier always does. Without
// it, the widget sees the key first and the shortcut runs only when the
// widget did not consume it.
func (h *ShortcutHandle) Exclusive() *ShortcutHandle {
	h.exclusive = true
	shortcutMutGen.Add(1)
	return h
}

// Remove unregisters the shortcut.
func (h *ShortcutHandle) Remove() {
	if h == nil || h.removed {
		return
	}
	h.removed = true
	h.fn = nil
	shortcutMutGen.Add(1)
	if in := h.owner; in != nil {
		h.owner = nil
		if !in.dispatchingChords {
			in.compactChords()
		}
	}
}

func (in *inputState) compactChords() {
	oldLen := len(in.chords)
	in.chords = slices.DeleteFunc(in.chords, func(h *ShortcutHandle) bool { return h.removed })
	if len(in.chords) < oldLen {
		clear(in.chords[len(in.chords):oldLen])
	}
}

// Chord returns what the shortcut listens for.
func (h *ShortcutHandle) Chord() Chord { return h.chord }

// The keys that are the runtime's before they are the focused widget's:
// Tab, App.OnKey hooks, App.Shortcut and Canvas.Shortcut chords, and,
// after the widget, the bare-key shortcuts and a focus trap's Escape. A
// ChordClaimer keeps its chords from all of them.

// keyPress routes a key press, in the order the runtime's bindings and the
// focused widget take it:
//
//   - an Escape ends an in-app drag;
//   - a key the platform's input method consumed for the editor holding it
//     goes no further: it made the composition or text the editor was just
//     handed. Once focus has moved off that editor, as a Tab or a click
//     earlier in the frame moves it, the key is a key again;
//   - a chord the focused widget claims (ChordClaimer, asked before the
//     widget sees the key) skips the bindings, the rest go to Tab's focus
//     traversal, the within handlers of a press with a modifier, App.OnKey
//     hooks, and the modified or exclusive shortcuts and painted chords;
//   - the focused widget's HandleKey;
//   - a key it neither claimed nor consumes (KeyConsumer, asked after it saw
//     the key) goes to the within handlers of a bare press, then a bare
//     Escape dismisses or leaves a focus trap, then the bare shortcuts.
func (in *inputState) keyPress(ev *frameEvent) {
	in.pointerLast = false
	kev := KeyEvent{Kind: KeyPress, Key: ev.key, Mods: ev.mods, IMEInputSource: ev.imeInputSource}
	if ev.key == KeyEscape && in.cancelAppDrag() {
		return
	}
	var h KeyHandler
	if cur := in.focusedRegion(); cur != nil {
		h = cur.key
	}
	if ev.consumedByIME && in.ime.ownedBy(h) {
		return
	}
	claimed := false
	if c, ok := h.(ChordClaimer); ok {
		claimed = c.ClaimsChord(kev)
	}
	if !claimed && in.beforeFocused(kev) {
		return
	}
	if h == nil {
		in.afterFocused(kev)
		return
	}
	if in.withheld(h) {
		return
	}
	h.HandleKey(kev)
	if claimed || consumes(h, kev) {
		return
	}
	in.afterFocused(kev)
}

// beforeFocused offers a key press no focused widget claims to what goes
// before the widget, and reports whether one took it: Tab, which moves
// focus, the within handlers of a press with a modifier, App.OnKey hooks,
// and the modified or exclusive shortcuts and painted chords.
func (in *inputState) beforeFocused(ev KeyEvent) bool {
	if ev.Key == KeyTab && !modified(ev.Mods) {
		in.moveFocus(xutil.Pick(ev.Mods.Shift, -1, 1))
		return true
	}
	if modified(ev.Mods) && in.keysWithin() && in.offerKeyWithin(ev) {
		return true
	}
	if !in.shortcuts.empty() && in.shortcut(ev) {
		return true
	}
	return (len(in.chords) > 0 || len(in.painted) > 0 || in.hasAppChords()) && in.runChords(ev.Key, ev.Mods, true)
}

// afterFocused runs what comes after the focused widget saw a key press it
// neither claimed (via ChordClaimer) nor consumed (via KeyConsumer): the
// within handlers around it, the trap's Escape and the bare-key shortcuts.
func (in *inputState) afterFocused(ev KeyEvent) {
	if !modified(ev.Mods) && in.keysWithin() && ev.Key != KeyTab && in.offerKeyWithin(ev) {
		return
	}
	if ev.Key == KeyEscape && ev.Mods == (Mods{}) {
		scope := in.activeScope()
		scopeAt := in.index().scopeAt
		for j := len(in.escapes) - 1; j >= 0; j-- {
			if e := in.escapes[j]; scope == nil || sameScope(e.scope, scope) || (e.hitAt >= 0 && e.hitAt > scopeAt) {
				e.fn()
				return
			}
		}
		if scope != nil && scope.escape != nil {
			scope.escape()
			return
		}
	}
	in.runChords(ev.Key, ev.Mods, false)
}

// claimedBy returns the focused handler when it claims ev, else nil.
func (in *inputState) claimedBy(ev KeyEvent) KeyHandler {
	if in.focused == nil {
		return nil
	}
	cur := in.findKeyRegion(in.focused)
	if cur == nil {
		return nil
	}
	if c, ok := cur.key.(ChordClaimer); ok && c.ClaimsChord(ev) {
		return cur.key
	}
	return nil
}

// sendClaimed delivers ev to the focused handler if it claims it, and
// reports whether it did: how a menu action's chord reaches a focused
// field rather than the action.
func (in *inputState) sendClaimed(ev KeyEvent) bool {
	h := in.claimedBy(ev)
	if h == nil {
		return false
	}
	h.HandleKey(ev)
	return true
}

// consumes reports whether h claims ev through KeyConsumer.
func consumes(h KeyHandler, ev KeyEvent) bool {
	if c, ok := h.(KeyConsumer); ok {
		return c.ConsumesKey(ev)
	}
	return false
}

// addShortcut registers a chord.
func (in *inputState) addShortcut(chord string, fn func()) *ShortcutHandle {
	c := MustChord(chord)
	if fn == nil {
		return &ShortcutHandle{chord: c, removed: true}
	}
	h := &ShortcutHandle{chord: c, fn: fn, owner: in}
	in.chords = append(in.chords, h)
	shortcutMutGen.Add(1)
	return h
}

func (in *inputState) hasAppChords() bool {
	return in.appChords != nil && !in.appChords.empty()
}

// runChords runs the shortcuts that match k, either the ones that go
// before the focused widget (modified or exclusive) or the rest, and
// reports whether one ran.
func (in *inputState) runChords(k KeyboardKey, mods Mods, before bool) bool {
	ran := false
	ev := KeyEvent{Kind: KeyPress, Key: k, Mods: mods}
	prevDispatch := in.dispatchingChords
	in.dispatchingChords = true
	defer func() {
		in.dispatchingChords = prevDispatch
		if !prevDispatch {
			in.compactChords()
		}
	}()
	for _, h := range in.chords {
		if h.removed || h.fn == nil || (h.chord.Modified() || h.exclusive) != before || !ev.Is(h.chord) {
			continue
		}
		h.fn()
		ran = true
	}
	if in.appChords != nil {
		for _, e := range in.appChords.snapshot() {
			if e.removed.Load() {
				continue
			}
			h := e.fn
			if h.removed || (h.chord.Modified() || h.exclusive) != before || !ev.Is(h.chord) {
				continue
			}
			h.fn()
			ran = true
		}
	}
	scope := in.activeScope()
	for _, p := range in.painted {
		if p.chord.Modified() != before || !ev.Is(p.chord) || (scope != nil && !sameScope(p.scope, scope)) {
			continue
		}
		p.fn()
		ran = true
	}
	return ran
}

// shortcut offers a key press to the OnKey handlers and reports whether
// one consumed it.
func (in *inputState) shortcut(ev KeyEvent) bool {
	for _, e := range in.shortcuts.snapshot() {
		if e.removed.Load() {
			continue
		}
		if e.fn(ev) {
			return true
		}
	}
	return false
}

// modified reports whether mods hold a modifier other than Shift: a chord
// that goes before the focused widget.
func modified(mods Mods) bool { return mods.Ctrl || mods.Alt || mods.Meta }

// keysWithin reports whether a key press may be offered to within
// handlers: a region was registered with HitWithin and one has focus.
func (in *inputState) keysWithin() bool { return in.focused != nil && in.index().within }

// offerKeyWithin offers ev to the KeyWithinHandlers on the chain of the
// focused region, the nearest first, and reports whether one took it.
func (in *inputState) offerKeyWithin(ev KeyEvent) bool {
	cur := in.findKeyRegion(in.focused)
	if cur == nil {
		return false
	}
	for i := in.indexOf(cur); i >= 0; i = in.regions[i].parent - 1 {
		if h, ok := in.withinOf(i).(KeyWithinHandler); ok && h.HandleKeyWithin(ev) {
			return true
		}
	}
	return false
}
