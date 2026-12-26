package ggui

import "slices"

// ShortcutSnapshot is an immutable per-frame summary of the window's active
// keyboard shortcuts, focus-trap state, and overlay escape handlers, published
// for native child views (such as WebViews) to decide whether a key press
// belongs to ggui or to web page content.
//
// Following Canvas.Shortcut's contract (canvas_input.go), chords with modifiers
// and registered function keys (such as F12) are intercepted ahead of web
// content, while bare typing keys and bare Escape are NOT stolen from web pages
// unless ggui has an active FocusTrap or overlay Escape handler (hitAt >= 0).
type ShortcutSnapshot struct {
	ModifiedChords   []Chord
	ExclusiveChords  []Chord
	FunctionChords   []Chord
	HasFocusTrap     bool
	HasEscapeHandler bool
}

var emptyShortcutSnapshot = &ShortcutSnapshot{}

func isFunctionKey(k KeyboardKey) bool {
	return k >= KeyF1 && k <= KeyF12
}

func shortcutTrapAndEscape(in *inputState) (scope *focusScope, hasTrap, hasEscape bool) {
	if in == nil {
		return nil, false, false
	}
	scope = in.activeScope()
	hasTrap = scope != nil
	if scope != nil && scope.escape != nil {
		hasEscape = true
	}
	// Only count overlay escapes (hitAt >= 0, registered by popups/flyouts via
	// onOverlayEscape) so a background panel's non-overlay Canvas.OnEscape does
	// not steal bare Escape from a focused web page's own dropdowns or modals.
	if !hasEscape && len(in.escapes) > 0 {
		scopeAt := in.index().scopeAt
		for j := len(in.escapes) - 1; j >= 0; j-- {
			e := in.escapes[j]
			if e.hitAt >= 0 && (scope == nil || sameScope(e.scope, scope) || e.hitAt > scopeAt) {
				hasEscape = true
				break
			}
		}
	}
	return scope, hasTrap, hasEscape
}

func samePaintedChords(prev []Chord, painted []paintedShortcut, scope *focusScope) bool {
	idx := 0
	for _, p := range painted {
		if scope != nil && !sameScope(p.scope, scope) {
			continue
		}
		if idx >= len(prev) || prev[idx] != p.chord {
			return false
		}
		idx++
	}
	return idx == len(prev)
}

// buildShortcutSnapshot captures an immutable ShortcutSnapshot from inputState,
// with the window's inspector chord when it has one: Window.onKeyEvent takes
// that chord before any shortcut, so a WebView must hand it over as well.
func buildShortcutSnapshot(in *inputState, hasInspector bool, inspectChord Chord) *ShortcutSnapshot {
	if in == nil {
		return emptyShortcutSnapshot
	}
	scope, hasTrap, hasEscape := shortcutTrapAndEscape(in)
	var snap ShortcutSnapshot
	snap.HasFocusTrap = hasTrap
	snap.HasEscapeHandler = hasEscape

	addChord := func(ch Chord, exclusive bool) {
		// KeyA is zero, so every key from zero up is a real key (including
		// exclusive bare KeyA, Cmd+A, and Cmd+Shift+A). Only a negative key is none.
		if ch.Key < 0 {
			return
		}
		if exclusive {
			if !slices.Contains(snap.ExclusiveChords, ch) {
				snap.ExclusiveChords = append(snap.ExclusiveChords, ch)
			}
			return
		}
		if ch.Modified() {
			if !slices.Contains(snap.ModifiedChords, ch) {
				snap.ModifiedChords = append(snap.ModifiedChords, ch)
			}
			return
		}
		if isFunctionKey(ch.Key) {
			if !slices.Contains(snap.FunctionChords, ch) {
				snap.FunctionChords = append(snap.FunctionChords, ch)
			}
		}
	}

	for _, h := range in.chords {
		if !h.removed {
			addChord(h.chord, h.exclusive)
		}
	}
	if in.appChords != nil && !in.appChords.empty() {
		for _, e := range in.appChords.snapshot() {
			if !e.removed.Load() && !e.fn.removed {
				addChord(e.fn.chord, e.fn.exclusive)
			}
		}
	}
	for _, p := range in.painted {
		if scope != nil && !sameScope(p.scope, scope) {
			continue
		}
		addChord(p.chord, false)
	}
	if hasInspector {
		addChord(inspectChord, false)
	}
	if !snap.HasFocusTrap && !snap.HasEscapeHandler &&
		len(snap.ModifiedChords) == 0 && len(snap.ExclusiveChords) == 0 && len(snap.FunctionChords) == 0 {
		return emptyShortcutSnapshot
	}
	out := snap
	return &out
}

// ShouldIntercept reports whether a key press arriving in a focused native
// WebView should be intercepted and forwarded to ggui instead of consumed by
// the web page.
func (s *ShortcutSnapshot) ShouldIntercept(key KeyboardKey, mods Mods) bool {
	// Every key from zero up is a key: KeyA is zero. Only a negative one,
	// which a backend reports for a key it has no name for, is none.
	if s == nil || key < 0 {
		return false
	}
	// Bare Escape is ALWAYS protected for web pages (dropdowns/modals) unless
	// ggui has an active FocusTrap or overlay Escape handler—even if an
	// exclusive bare Escape chord was registered elsewhere.
	if key == KeyEscape && mods == (Mods{}) {
		return s.HasFocusTrap || s.HasEscapeHandler
	}
	ev := KeyEvent{Kind: KeyPress, Key: key, Mods: mods}
	for _, ch := range s.ExclusiveChords {
		if ev.Is(ch) {
			return true
		}
	}
	if modified(mods) {
		for _, ch := range s.ModifiedChords {
			if ev.Is(ch) {
				return true
			}
		}
		return false
	}
	if isFunctionKey(key) {
		for _, ch := range s.FunctionChords {
			if ev.Is(ch) {
				return true
			}
		}
	}
	return false
}
