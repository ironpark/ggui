package ggui

import (
	"reflect"

	"github.com/ironpark/ggui/internal/xutil"
)

// sameScope reports whether a and b belong to the same focus trap owner.
func sameScope(a, b *focusScope) bool {
	if a == b {
		return true
	}
	return a != nil && b != nil && xutil.Same(a.owner, b.owner)
}

// activeScope returns the topmost focus scope painted this frame.
func (in *inputState) activeScope() *focusScope {
	if i := in.index().scopeAt; i >= 0 {
		return in.regions[i].scope
	}
	return nil
}

// hasScope reports whether owner still has at least one painted region this frame.
func (in *inputState) hasScope(owner any) bool {
	x := in.index()
	if !x.scopeOverflow {
		for i := uint8(0); i < x.scopeCount; i++ {
			if xutil.Same(x.scopes[i], owner) {
				return true
			}
		}
		return false
	}
	for i := range in.regions {
		if s := in.regions[i].scope; s != nil && xutil.Same(s.owner, owner) {
			return true
		}
	}
	return false
}

// pruneTraps drops entries below the top of trapStack whose scope is no longer
// painted, carrying each dropped entry's return target upward to the next
// surviving entry so closing an outer modal while an inner stays open neither
// leaks dead entries nor loses the outer return target.
func (in *inputState) pruneTraps() {
	if len(in.trapStack) <= 1 {
		return
	}
	w := 0
	var carry *hitRegion
	for i := 0; i < len(in.trapStack)-1; i++ {
		e := in.trapStack[i]
		if !in.hasScope(e.owner) {
			if carry == nil {
				carry = e.ret
			}
			continue
		}
		if carry != nil {
			e.ret = carry
			carry = nil
		}
		in.trapStack[w] = e
		w++
	}
	top := in.trapStack[len(in.trapStack)-1]
	if carry != nil {
		top.ret = carry
	}
	in.trapStack[w] = top
	w++
	clear(in.trapStack[w:])
	in.trapStack = in.trapStack[:w]
}

// updateTrap notices a focus scope appearing, persisting, or going and
// converges focus in the same frame right after paint. When a scope appears,
// focus outside it moves to its first key region and where focus was is
// remembered on trapStack; while a scope remains active, stale or escaped
// focus converges back inside it; when it goes, focus returns to where it was
// before that scope appeared (including inside an outer modal) or clears stale
// focus if the return target is gone.
func (in *inputState) updateTrap() {
	in.pruneTraps()
	var owner any
	if s := in.activeScope(); s != nil {
		owner = s.owner
	}
	if xutil.Same(owner, in.trap) {
		if owner != nil && in.focused != nil {
			inside := func(r *hitRegion) bool { return r.scope != nil && xutil.Same(r.scope.owner, owner) }
			if cur := in.findKeyRegion(in.focused); cur == nil || !inside(cur) {
				for i := range in.regions {
					if r := &in.regions[i]; r.key != nil && inside(r) {
						in.focus(r, in.focusVisible)
						return
					}
				}
				in.focus(nil, false)
			}
		}
		return
	}
	if owner == nil {
		var ret *hitRegion
		if len(in.trapStack) > 0 {
			ret = in.trapStack[0].ret
			clear(in.trapStack)
			in.trapStack = in.trapStack[:0]
		}
		in.trap = nil
		if in.focused == nil || in.findKeyRegion(in.focused) == nil {
			var target *hitRegion
			if ret != nil {
				target = in.findKeyRegion(ret)
			}
			in.focus(target, false)
		}
		return
	}

	var restore *hitRegion
	found := -1
	for i := len(in.trapStack) - 1; i >= 0; i-- {
		if xutil.Same(in.trapStack[i].owner, owner) {
			found = i
			break
		}
	}
	if found >= 0 {
		if found+1 < len(in.trapStack) {
			restore = in.trapStack[found+1].ret
		}
		clear(in.trapStack[found+1:])
		in.trapStack = in.trapStack[:found+1]
	} else {
		ret := keep(in.focused)
		// If a prior top scope vanished in the same frame that this scope
		// replaced it, inherit its return target instead of leaking dead entries.
		for len(in.trapStack) > 0 && !in.hasScope(in.trapStack[len(in.trapStack)-1].owner) {
			ret = in.trapStack[len(in.trapStack)-1].ret
			in.trapStack[len(in.trapStack)-1] = trapEntry{}
			in.trapStack = in.trapStack[:len(in.trapStack)-1]
		}
		in.trapStack = append(in.trapStack, trapEntry{owner: owner, ret: ret})
	}

	in.trap = owner
	inside := func(r *hitRegion) bool { return r.scope != nil && xutil.Same(r.scope.owner, owner) }
	if in.focused != nil {
		if cur := in.findKeyRegion(in.focused); cur != nil && inside(cur) {
			return
		}
	}
	if restore != nil {
		if r := in.findKeyRegion(restore); r != nil && inside(r) {
			in.focus(r, in.focusVisible)
			return
		}
	}
	for i := range in.regions {
		if r := &in.regions[i]; r.key != nil && inside(r) {
			in.focus(r, in.focusVisible)
			return
		}
	}
	// A trap with no focusable widget still covers what lies behind it:
	// blur whatever was focused outside so input and IME do not leak there.
	in.focus(nil, false)
}

// refreshFocused moves the focused region to where its widget painted this
// frame, so the next paint's FocusWithin sees it there: a region focused
// while scrolled out of view was kept with no area. Only the same handler
// counts; one rebuilt in its place is left for dispatchKeys to tell it has
// focus.
func (in *inputState) refreshFocused() {
	in.regionsGen++
	if in.focused == nil {
		return
	}
	if r := in.regionOf(in.focused.key, true); r != nil {
		in.focused = in.focusSlot.keep(r)
	}
}

func (in *inputState) setFocus(r *hitRegion) { in.focus(r, false) }

// focus moves keyboard focus to r. A move made with the keyboard is
// reported with Key set to KeyTab, so a control can show a focus ring only
// then, as browsers do with :focus-visible.
func (in *inputState) focus(r *hitRegion, keyboard bool) {
	if r == nil && in.focused == nil {
		in.focusGen++
		in.updateFocusWithin(nil)
		return
	}
	if r != nil && in.focused != nil && (xutil.Same(r.key, in.focused.key) || in.continues(r, in.focused)) {
		// The same widget, perhaps in another region, such as a dropdown's
		// list under its field: focus stays, without a blur, and becomes
		// visible if the keyboard moved it there.
		in.focused = in.focusSlot.keep(r)
		in.focusVisible = in.focusVisible || keyboard
		in.updateFocusWithin(r)
		return
	}
	var prevKey KeyHandler
	if in.focused != nil {
		prevKey = in.focused.key
	}
	var nextKey KeyHandler
	var nextFull Rect
	var holders []Revealer
	if r != nil {
		nextKey = r.key
		nextFull = r.full
		if keyboard {
			holders = in.holders(r)
		}
	}

	// Update focus generation and state before firing callbacks so re-entrant
	// focus transitions inside KeyBlur, Reveal, or KeyFocus cannot double-blur,
	// recurse infinitely, or be overwritten when the outer call unwinds.
	in.focusGen++
	gen := in.focusGen
	in.focused = in.focusSlot.keep(nil)
	in.focusVisible = false

	if prevKey != nil {
		RepaintAll()
		prevKey.HandleKey(KeyEvent{Kind: KeyBlur})
		if in.focusGen != gen {
			return
		}
	}

	in.focused = in.focusSlot.keep(r)
	in.focusVisible = keyboard

	if nextKey != nil {
		RepaintAll()
		ev := KeyEvent{Kind: KeyFocus}
		if keyboard {
			ev.Key = KeyTab
			for _, v := range holders {
				v.Reveal(nextFull)
			}
			if in.focusGen != gen {
				return
			}
		}
		nextKey.HandleKey(ev)
		if in.focusGen != gen {
			return
		}
	}
	in.updateFocusWithin(r)
}

func (in *inputState) keyRegions() []int32 {
	x := in.index()
	if !x.keyRegionsReady {
		in.keyRegionIdx = in.keyRegionIdx[:0]
		for i := range in.regions {
			if in.regions[i].key != nil {
				in.keyRegionIdx = append(in.keyRegionIdx, int32(i))
			}
		}
		x.keyRegionsReady = true
	}
	return in.keyRegionIdx
}

// holders are the Revealers r is inside, the nearest first. Where r is
// beside one, as a field under a transcript is, its place alone does not
// tell: it is as far down as a row that is scrolled out of view.
func (in *inputState) holders(r *hitRegion) []Revealer {
	var out []Revealer
	for p := r.parent; p > 0 && int(p) <= len(in.regions); p = in.regions[p-1].parent {
		if v, ok := in.regions[p-1].pointer.(Revealer); ok {
			out = append(out, v)
		}
	}
	return out
}

// reveal asks every Revealer painted to scroll target into view; each
// decides whether target is inside its content.
func (in *inputState) reveal(target Rect) {
	x := in.index()
	if !x.revealersReady {
		in.revealerIdx = in.revealerIdx[:0]
		for i := range in.regions {
			if in.regions[i].pointer != nil {
				if _, ok := in.regions[i].pointer.(Revealer); ok {
					in.revealerIdx = append(in.revealerIdx, int32(i))
				}
			}
		}
		x.revealersReady = true
	}
	for _, idx := range in.revealerIdx {
		if v, ok := in.regions[idx].pointer.(Revealer); ok {
			v.Reveal(target)
		}
	}
}

// tabStops reports which region indices in in.regions are Tab stops in scope.
// It returns nil when no in-scope key region implements TabStopAround, so the
// common case allocates nothing; otherwise one pass down and one back up
// resolve arbitrarily nested TabStopAround wrappers in O(len(in.regions))
// time.
//
// A wrapper is a stop where nothing of its own is one. What is inside a
// wrapper within it is that one's, unless that one covers it whole: the keys
// pressed there are the inner wrapper's, and the outer would be out of their
// reach. A TabStopper that is not the stop now, while another of its type is,
// counts too, as the arrows reach it: the options of a radio group.
func (in *inputState) tabStops(keys []int32, scope *focusScope) []bool {
	hasAround := false
	for _, idx := range keys {
		r := &in.regions[idx]
		if !r.inScope(scope) {
			continue
		}
		if t, ok := r.key.(TabStopAround); ok && t.TabStopAround() {
			hasAround = true
			break
		}
	}
	if !hasAround {
		return nil
	}
	n := len(in.regions)
	stops, wraps, inner := make([]bool, n), make([]bool, n), make([]bool, n)
	// around is the nearest wrapper each region is inside, and roving the
	// types of the TabStoppers that have a stop.
	around := make([]int32, n)
	roving := map[reflect.Type]bool{}
	for i := range in.regions {
		r := &in.regions[i]
		around[i] = -1
		if p := int(r.parent) - 1; p >= 0 && p < i {
			around[i] = around[p]
			if wraps[p] {
				around[i] = int32(p)
			}
		}
		if r.key == nil || !r.inScope(scope) {
			continue
		}
		stops[i] = true
		if t, ok := r.key.(TabStopper); ok {
			stops[i] = t.TabStop()
			if stops[i] {
				roving[reflect.TypeOf(r.key)] = true
			}
		}
		if t, ok := r.key.(TabStopAround); ok && stops[i] {
			wraps[i] = t.TabStopAround()
		}
	}
	for i := n - 1; i >= 0; i-- {
		r, out := &in.regions[i], around[i]
		own := stops[i] || r.key != nil && r.inScope(scope) && roving[reflect.TypeOf(r.key)]
		if wraps[i] {
			stops[i] = !inner[i]
			own = out >= 0 && covers(r.full, in.regions[out].full)
		}
		if own && out >= 0 {
			inner[out] = true
		}
	}
	return stops
}

// moveFocus steps focus through the key regions in paint order, wrapping
// at the ends: Tab is dir 1, Shift+Tab is -1. While a focus scope is
// showing, only its regions take part.
func (in *inputState) moveFocus(dir int) {
	scope := in.activeScope()
	// The focused region may have moved since it was recorded, as after a
	// Reveal, so find it the way a frame does, handler before Rect.
	var focused *hitRegion
	if in.focused != nil {
		focused = in.findKeyRegion(in.focused)
	}
	keys := in.keyRegions()
	stops := in.tabStops(keys, scope)
	var first, last, prev, next, cur *hitRegion
	for _, idx := range keys {
		r := &in.regions[idx]
		if !r.inScope(scope) {
			continue
		}
		if r == focused || focused != nil && xutil.Same(r.key, focused.key) {
			// The focused widget is one stop, at its first region, however
			// many it painted: a combobox's input also takes the keyboard
			// over its list.
			if cur == nil {
				cur = r
				prev = last
				if first == nil {
					first = r
				}
				last = r
			}
			continue
		}
		if stops != nil {
			if !stops[idx] {
				continue
			}
		} else if t, ok := r.key.(TabStopper); ok && !t.TabStop() {
			continue
		}
		if first == nil {
			first = r
		}
		if cur != nil && next == nil {
			next = r
		}
		last = r
	}
	if first == nil {
		return
	}
	var target *hitRegion
	switch {
	case cur == nil:
		if dir < 0 {
			target = last
		} else {
			target = first
		}
	case dir < 0:
		if prev != nil {
			target = prev
		} else {
			target = last
		}
	default:
		if next != nil {
			target = next
		} else {
			target = first
		}
	}
	in.focus(target, true)
}

// endPress relinquishes capture before calling a handler that may reenter.
func (in *inputState) endPress() {
	if in.hoverIsolated || in.isIsolatingHover() {
		in.hoverCacheValid, in.cursorCacheValid = false, false
	}
	in.pressed, in.openingPress = nil, false
	clear(in.pressParents)
	in.pressParents = in.pressParents[:0]
	clear(in.pressAllowedScrims)
	in.pressAllowedScrims = in.pressAllowedScrims[:0]
}

// releasePress preserves the PointerUp (without tap) promised to app drag
// sources and to OS menu and file drag handoffs. Blur, pan takeover and
// disappearing or blocked controls instead use cancelPress.
func (in *inputState) releasePress(pos Point, mods Mods) {
	in.pressStolen = true
	if in.pressed == nil {
		return
	}
	p := in.pressed
	in.endPress()
	in.deliver(p, PointerEvent{Kind: PointerUp, Pos: pos, Button: in.pressedBtn, Mods: mods})
}

// cancelPress ends the capture before calling out. The retained handler
// can still clean up after unmount, when a hit test might find a different
// widget at the very same rectangle.
func (in *inputState) cancelPress(pos Point, mods Mods) {
	p := in.pressed
	if p == nil {
		return
	}
	in.endPress()
	in.canceledBtns |= 1 << uint(in.pressedBtn)
	if in.drag != nil && in.drag.source == nil {
		in.drag = nil // the canceled down cannot start an app drag later
	}
	in.deliver(p, PointerEvent{Kind: PointerCancel, Pos: pos, Button: in.pressedBtn, Mods: mods})
}

// applyRevealRequests runs the Canvas.RequestReveal calls this paint made.
func (in *inputState) applyRevealRequests(f *frameState) {
	for _, r := range f.revealRequests {
		in.reveal(r)
	}
	f.revealRequests = f.revealRequests[:0]
}

// applyPendingFocus moves focus to the target of a RequestFocus made during
// dispatch, when it is painted.
func (in *inputState) applyPendingFocus() { in.applyPendingFocusNow() }

func (in *inputState) findKeyInScope(h KeyHandler, scope *focusScope) *hitRegion {
	if r := in.regionOf(h, true); r != nil && r.inScope(scope) {
		return r
	}
	if scope == nil {
		return nil
	}
	for _, idx := range in.keyRegions() {
		r := &in.regions[idx]
		if xutil.Same(r.key, h) && r.inScope(scope) {
			return r
		}
	}
	return nil
}

// applyPendingFocusNow moves focus to the target of a RequestFocus made
// during dispatch, when it is painted in the active focus scope, and
// reports whether the target is still to be painted: the request then waits
// for the paint (see applyFocusRequest).
func (in *inputState) applyPendingFocusNow() (awaiting bool) {
	h := in.pendingFocus
	in.pendingFocus = nil
	if h == nil {
		return false
	}
	if r := in.findKeyInScope(h, in.activeScope()); r != nil {
		in.focus(r, !in.pointerLast)
		if l := runningLoop(); l != nil {
			l.canvas.fs().focusRequest = nil
		}
		return false
	}
	return true
}

func (in *inputState) applyFocusRequest(f *frameState) {
	h := f.focusRequest
	fallback := f.fallbackFocusRequest
	f.focusRequest = nil
	f.fallbackFocusRequest = nil
	if h != nil {
		if r := in.findKeyInScope(h, in.activeScope()); r != nil {
			in.focus(r, !in.pointerLast)
			return
		}
	}
	if fallback != nil {
		if r := in.findKeyInScope(fallback, in.activeScope()); r != nil {
			in.focus(r, !in.pointerLast)
		}
	}
}
