package ggui

import "slices"

// ShortcutSnapshot is an immutable per-frame summary of the window's active
// keyboard shortcuts, focus-trap state, and escape handlers, published for
// native child views (such as WebViews) to decide whether a key press belongs
// to ggui or to web page content.
//
// Following Canvas.Shortcut's contract (canvas_input.go), chords with modifiers
// (and explicitly exclusive chords) are intercepted ahead of web content, while
// bare keys—especially Escape—are NOT stolen from web pages unless ggui has an
// active FocusTrap or overlay Escape handler.
type ShortcutSnapshot struct {
	ModifiedChords   []Chord
	ExclusiveChords  []Chord
	HasFocusTrap     bool
	HasEscapeHandler bool
}

// buildShortcutSnapshot captures an immutable ShortcutSnapshot from inputState.
func buildShortcutSnapshot(in *inputState) *ShortcutSnapshot {
	snap := &ShortcutSnapshot{}
	if in == nil {
		return snap
	}
	scope := in.activeScope()
	snap.HasFocusTrap = scope != nil
	if scope != nil && scope.escape != nil {
		snap.HasEscapeHandler = true
	}
	if len(in.escapes) > 0 {
		scopeAt := in.index().scopeAt
		for j := len(in.escapes) - 1; j >= 0; j-- {
			e := in.escapes[j]
			if scope == nil || e.scope == scope || (e.hitAt >= 0 && e.hitAt > scopeAt) {
				snap.HasEscapeHandler = true
				break
			}
		}
	}

	addChord := func(ch Chord, exclusive bool) {
		if ch.Key == 0 {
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
		}
	}

	for _, h := range in.chords {
		if !h.removed {
			addChord(h.chord, h.exclusive)
		}
	}
	if in.appChords != nil {
		for _, e := range in.appChords.snapshot() {
			if !e.removed.Load() && !e.fn.removed {
				addChord(e.fn.chord, e.fn.exclusive)
			}
		}
	}
	for _, p := range in.painted {
		if scope != nil && p.scope != scope {
			continue
		}
		addChord(p.chord, false)
	}
	return snap
}

// ShouldIntercept reports whether a key press arriving in a focused native
// WebView should be intercepted and forwarded to ggui instead of consumed by
// the web page.
func (s *ShortcutSnapshot) ShouldIntercept(key KeyboardKey, mods Mods) bool {
	if s == nil || key == 0 {
		return false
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
	// Bare key (no modifiers): protect web page shortcuts and dropdown/modal Escape!
	// Only intercept bare Escape when ggui has an active FocusTrap or overlay escape handler.
	if key == KeyEscape && mods == (Mods{}) {
		return s.HasFocusTrap || s.HasEscapeHandler
	}
	return false
}
