package ggui

import (
	"github.com/ironpark/ggui/bvh"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
)

// paintedInput is what a paint registers for input to take when it ends:
// the hit regions, with the last frame's for Adopter handoff, and the
// requests, observers and shortcuts widgets made as they painted.
type paintedInput struct {
	hits []hitRegion
	prev []hitRegion // last frame's regions, for Adopter handoff
	// keys records every KeyHandler registered during this paint, in order,
	// even when its region merged into an earlier hitRegion, so HitMark and
	// KeysSince never miss a key handler that shares a Rect with its container.
	keys []KeyHandler
	// withins are the handlers of the hits registered with HitWithin, and
	// prevWithins last frame's, which input routes to until this paint
	// ends.
	withins, prevWithins  []withinEntry
	focusRequest          KeyHandler
	fallbackFocusRequest  KeyHandler // RestoreFocus target used when focusRequest is absent from the frame
	savedFocusRequest     KeyHandler // pre-paint focusRequest saved before paint overwrites it
	focusRequestFromPaint bool
	focusClaim            *FocusRef   // a Focus waiting for the next key region painted
	consumedFocusRefs     []*FocusRef // FocusRefs whose pending flag was consumed in this pass
	revealRequests        []Rect
	inputObservers        []inputObserver
	shortcuts             []paintedShortcut
	escapes               []paintedEscape
}

// regionSwap records the spare buffers rotated out by swapBuffers so a frame
// that ends before painting can restore hits/prev without allocating a closure.
type regionSwap struct {
	spare        []hitRegion
	spareWithins []withinEntry
}

// swapBuffers rotates hits/withins into prev/prevWithins and clears the spare
// buffers for the new paint, keeping last frame's regions readable for Adopter
// handoff and input routing until the paint finishes.
func (p *paintedInput) swapBuffers() regionSwap {
	spare, spareWithins := p.prev, p.prevWithins
	clear(spare)
	clear(spareWithins)
	spare, spareWithins = spare[:0], spareWithins[:0]
	p.prev, p.hits = p.hits, spare
	p.prevWithins, p.withins = p.withins, spareWithins
	return regionSwap{spare: spare, spareWithins: spareWithins}
}

// unswapBuffers restores the double-buffer state after an aborted paint before
// anything painted into the spare buffers.
func (p *paintedInput) unswapBuffers(s regionSwap) {
	p.hits, p.prev = p.prev, s.spare
	p.withins, p.prevWithins = p.prevWithins, s.spareWithins
}

// regionCursor is where in the region tree the paint is, as indices plus
// one into the paint's regions, 0 for none. Canvas.Paint saves it as it
// opens a widget's scope and makes at the widget's outer, and restores it
// as the scope closes, so it needs nothing of a scope to be correct where a
// widget is painted with none open, as the root is in a test.
type regionCursor struct {
	at    int32 // the last region the widget painting registered, else outer
	outer int32 // the region the widget painting is inside
}

// inputView is where input stood as the paint began, which the Canvas's
// focus and pointer queries answer from: the paint cannot see input move.
type inputView struct {
	pointer    Point
	hasPointer bool
	// pointerRead records that a widget read the pointer in the last
	// whole paint, or in a part painted since: what such a widget draws
	// follows the pointer with no event reaching it, so a mouse move paints
	// it again. pointerAt are the bounds those widgets drew in, in the
	// window, with what of the pointer they read, which a move that changes
	// it paints in part, as it would a widget that read the time;
	// pointerLost, that one read it where that cannot be told, drawing
	// nothing with no Rect, or outside any widget's Paint, and the move
	// repaints the whole window.
	pointerRead     bool
	pointerLost     bool
	pointerAt       []pointerReader
	pointerBVH      bvh.OrderedIndex
	pointerAnyIdx   []int32
	pointerBVHValid bool
	// pointerWas is where the pointer was as the frame before began, and
	// wasKnown whether it was known: what a move from there changed is
	// what a frame painted in part for it must show.
	pointerWas      Point
	wasKnown        bool
	focusBounds     Rect       // focused input region at the start of this paint
	focusKey        KeyHandler // its handler
	focusPainted    bool       // the focused handler registered since PaintFocus began
	focusVisible    bool       // focus came there by keyboard
	pressed         bool       // a pointer button is held
	pressRegion     *hitRegion
	groupLinks      []groupLink
	pressParents    []any
	pressAt         int // index in hits, -1 while fully clipped
	pressPainted    bool
	pressMatch      PointerHandler // current receiver, including an Adopter
	pressExact      bool
	scrims          []any // modal owners in paint order
	pressScrimStart int   // only scrims painted above the receiver can block it

	// found is what the paint learns of its regions as it registers them,
	// for input to start from: see regionIndex.
	found regionIndex
}

// take records where in stands, for a paint about to begin.
func (v *inputView) take(in *inputState) {
	v.focusBounds, v.focusKey, v.focusPainted = Rect{}, nil, false
	if in.focused != nil {
		v.focusBounds, v.focusKey = in.focused.rect, in.focused.key
	}
	v.focusVisible = in.focused != nil && in.focusVisible
	v.pressed, v.pressRegion = in.pressed != nil, in.pressed
	clear(v.groupLinks)
	v.groupLinks = v.groupLinks[:0]
	v.pressParents = in.pressParents
	v.pressAt, v.pressMatch = -1, nil
	v.pressPainted, v.pressExact = false, false
	clear(v.scrims)
	v.scrims = v.scrims[:0]
	v.pressScrimStart = 0
	clear(v.pointerAt)
	v.pointerRead, v.pointerLost, v.pointerAt = false, false, v.pointerAt[:0]
	v.pointerBVHValid = false
	v.pointerAnyIdx = v.pointerAnyIdx[:0]
	v.found = regionIndex{scopeAt: -1}
	if v.focusKey != nil {
		v.found.key = handlerHint{h: v.focusKey, at: -1}
	}
	if v.pressRegion != nil {
		v.found.pointer = handlerHint{h: v.pressRegion.pointer, at: -1}
	}
}

// note records that the region at i of the paint's regions is r, which
// was just registered there or merged into: the last registered of a
// handler or a scope is the topmost.
func (v *inputView) note(r *hitRegion, i int) {
	x := &v.found
	if r.scope != nil {
		x.scopeAt = i
		x.noteScope(r.scope.owner)
	}
	if r.shaped {
		x.cursors = true
	}
	if r.within {
		x.within = true
	}
	if r.key != nil && x.key.h != nil && xutil.Same(r.key, x.key.h) {
		x.key.at = i
	}
	if r.pointer != nil && x.pointer.h != nil && xutil.Same(r.pointer, x.pointer.h) {
		x.pointer.at = i
	}
}

// HitMark is a place in the frame's hit regions, which KeysSince reads
// from: what Canvas.HitMark returned was where the regions registered next
// begin. The zero HitMark is the start of the frame. A mark is good for
// the frame it was taken in.
type HitMark struct{ n int }

// focusScope is a focus trap for one frame: while regions carrying it
// exist, Tab cycles within them and an unconsumed Escape calls escape.
// Frames compare scopes by owner.
type focusScope struct {
	owner  any
	escape func()
}

// paintedShortcut is a chord a widget listens for while it is painted.
type paintedShortcut struct {
	chord Chord
	fn    func()
	scope *focusScope
}

// paintedEscape is a dismissal callback a non-modal surface registers while painted.
type paintedEscape struct {
	fn    func()
	scope *focusScope
	hitAt int // hit index at registration for OverlayHost layers; -1 otherwise
}

type inputObserver struct {
	rect   Rect
	scope  *focusScope
	notify func()
}

// HitMark marks where the key handlers registered from now on begin, for
// KeysSince to read what they hold.
func (c *Canvas) HitMark() HitMark {
	if c == nil {
		return HitMark{}
	}
	return HitMark{n: len(c.fs().keys)}
}

// KeysSince appends to keys the key handler of every region registered
// since m, in the order registered, and returns the slice. A focus trap
// marks before painting its content and learns from it what it holds:
// whether focus is inside, by HasFocus on each, and what to focus first.
// Pass the slice it returned last frame, emptied, so painting allocates
// nothing once it is large enough. A handler registered in several regions
// is there as often, including when a region merged into an earlier one
// sharing the same Rect.
func (c *Canvas) KeysSince(m HitMark, keys []KeyHandler) []KeyHandler {
	if c == nil {
		return keys
	}
	all := c.fs().keys
	return append(keys, all[min(m.n, len(all)):]...)
}

// InternalModalScrim marks a pointer barrier at this paint position. A
// keyboard-only focus trap does not block captures. Conversely a modal
// without a trap does, and submenus above its scrim can own a press even
// when painted outside the focus scope.
func (c *Canvas) InternalModalScrim(_ widgetseal.Token, owner any) {
	if c.TakesInput() {
		f := c.fs()
		f.scrims = append(f.scrims, owner)
	}
}

// FocusTrap paints through fn as a focus scope, which is what a dialog or
// popup is: while any region fn registered exists, Tab and Shift+Tab move
// only among those regions, focus is moved inside when the scope appears
// and returned to where it was when the scope goes, and an Escape the
// focused widget did not consume calls onEscape. owner identifies the
// scope from frame to frame.
func (c *Canvas) FocusTrap(owner any, onEscape func(), fn func(dst *Canvas)) {
	if c == nil {
		fn(nil)
		return
	}
	prev := c.scope
	s := &focusScope{owner: owner, escape: onEscape}
	if owner == nil || !isHashable(owner) {
		s.owner = s
	}
	c.scope = s
	defer func() { c.scope = prev }()
	fn(c)
}

// Shortcut runs fn on chord for as long as the caller is painted: a
// widget registers it from Paint every frame, as it does its hit regions,
// so the shortcut goes when the widget does, when it is inert, and while a
// focus trap it is not inside, such as a dialog over it, is open. It runs
// where Window.Shortcut's would: a chord with a modifier before the
// focused widget, a bare key only if the focused widget left it.
func (c *Canvas) Shortcut(chord Chord, fn func()) {
	if c == nil || c.inert || fn == nil {
		return
	}
	f := c.fs()
	f.shortcuts = append(f.shortcuts, paintedShortcut{chord, fn, c.scope})
}

// OnEscape registers fn to run on an unconsumed bare Escape press while the
// caller is painted, LIFO (topmost painted first) within the active focus
// scope, before the scope's own FocusTrap escape and before bare-key window
// shortcuts. Non-modal popups and flyouts register their dismissal here so
// Escape closes the topmost open overlay before any outer dialog or window
// fallback.
func (c *Canvas) OnEscape(fn func()) {
	if c == nil || c.inert || fn == nil {
		return
	}
	f := c.fs()
	f.escapes = append(f.escapes, paintedEscape{fn: fn, scope: c.scope, hitAt: -1})
}

func (c *Canvas) onOverlayEscape(fn func()) {
	if c == nil || c.inert || fn == nil {
		return
	}
	f := c.fs()
	f.escapes = append(f.escapes, paintedEscape{fn: fn, scope: c.scope, hitAt: len(f.hits)})
}

// ObserveInput is notified before a pointer press, wheel or keyboard input in
// r, including input handled by descendants. It does not consume the event.
// This lets a streaming viewport pause before a reader interacts with content.
func (c *Canvas) ObserveInput(r Rect, notify func()) {
	if c == nil || c.inert || notify == nil {
		return
	}
	if c.clipped {
		r = r.Intersect(c.clip)
	}
	if c.space != nil {
		r = c.space.window(r, false)
	}
	if !r.Empty() {
		f := c.fs()
		f.inputObservers = append(f.inputObservers, inputObserver{r, c.scope, notify})
	}
}
