package ggui

import (
	"reflect"
	"slices"

	"github.com/ironpark/ggui/bvh"
	"github.com/ironpark/ggui/internal/xutil"
)

// A hitRegion is a part of the window a widget registered with the Canvas
// for input in the frame painted last: its handlers, what it is called,
// and the space it was painted in. Input reads the regions of the last
// paint, top down, and keeps copies of the ones it follows across frames.
type hitRegion struct {
	scope   *focusScope // the focus trap the region was painted in, if any
	space   *paintSpace // the space it was painted in, nil for the window's
	id      any         // from an Identified handler, else nil
	pointer PointerHandler
	key     KeyHandler
	group   any       // set by Group: the EachKeyed entry that painted it
	drag    Draggable // a DragSource beneath its child; see drag.go
	role    Role      // from a Semantic handler
	label   string

	rect   Rect
	reach  Rect // set by HitReach: where the pointer lands on it besides rect
	cursor CursorShape
	// parent is the index, plus one, in the same list of the region this
	// one is inside, 0 for none: see parentFor. It is always below the
	// region's own index plus one, so a scan from the end of the list
	// reaches a region before any it is inside. A copy kept past its frame
	// has it cleared, as the list it indexes is gone. It sits beside shaped
	// and within in the trailing 8-byte word.
	parent int32
	shaped bool // the region asks for cursor, the default arrow included
	// within marks a region registered with HitWithin, whose handler is
	// kept beside the list, in inputState.withins: see withinOf.
	within bool

	// Cold geometry used only on Transform hits, scrolling into view, or drag offset.
	full   Rect  // rect before clipping, for scrolling it into view
	local  Rect  // rect in that space, clipped there; see contains
	near   Rect  // reach in that space
	origin Point // full's corner in that space, before placeRegion moved it
}

// merge folds o into r when they share a Rect and o only adds what r lacks.
func (r *hitRegion) merge(o hitRegion) bool {
	return r.mergePtr(&o)
}

// mergePtr is merge taking o by pointer to avoid copying hitRegion on the
// common non-merging path. It checks clashes first so incompatible regions
// (such as adjacent Interactive.Hit controls) reject in two pointer checks
// instead of comparing all geometry fields in samePlace.
func (r *hitRegion) mergePtr(o *hitRegion) bool {
	if r.clashes(o) || !r.samePlace(o) {
		return false
	}
	if o.pointer != nil {
		r.pointer = o.pointer
	}
	if o.key != nil {
		r.key = o.key
	}
	if o.shaped {
		r.cursor, r.shaped = o.cursor, true
	}
	r.within = r.within || o.within
	if o.id != nil {
		r.id = o.id
	}
	if o.role != "" {
		r.role, r.label = o.role, o.label
	}
	return true
}

// samePlace reports whether o was registered for r's Rect, full, reach,
// local, near, origin, space, group and focus scope, and for r's identity
// when both have one.
func (r *hitRegion) samePlace(o *hitRegion) bool {
	return r.rect == o.rect && r.full == o.full && r.reach == o.reach &&
		r.local == o.local && r.near == o.near && r.origin == o.origin &&
		r.space == o.space && r.scope == o.scope &&
		(r.group == nil && o.group == nil || xutil.Same(r.group, o.group)) &&
		(o.id == nil || r.id == nil || xutil.Same(o.id, r.id))
}

// clashes reports whether r and o both hold what a region holds one of,
// or either holds a drag source.
func (r *hitRegion) clashes(o *hitRegion) bool {
	return (o.pointer != nil && r.pointer != nil) ||
		(o.key != nil && r.key != nil) ||
		(o.shaped && r.shaped) ||
		(o.within && r.within) ||
		o.drag != nil || r.drag != nil
}

// inScope reports whether r takes part while scope, the focus trap
// showing or nil, is: always without one, else when painted inside it.
func (r *hitRegion) inScope(scope *focusScope) bool {
	return scope == nil || r.scope != nil && xutil.Same(r.scope.owner, scope.owner)
}

// contains reports whether the window point p lands on r: in its Rect, or
// in the reach a control gave it around that.
func (r *hitRegion) contains(p Point) bool {
	if r.space == nil {
		if r.rect.Contains(p) {
			return true
		}
		return !r.reach.Empty() && r.reach.Contains(p)
	}
	if !r.rect.Contains(p) && (r.reach.Empty() || !r.reach.Contains(p)) {
		return false
	}
	q, ok := r.space.reach(p)
	return ok && (r.local.Contains(q) || (!r.near.Empty() && r.near.Contains(q)))
}

// offset returns the window point p from the corner of the Rect r was
// registered for, in the coordinates it was painted in: where on a drag
// source the pointer took hold, or where in a drop zone it let go.
func (r *hitRegion) offset(p Point) Point {
	if r.space == nil {
		return p.Sub(r.full.Origin)
	}
	return r.at(p).Sub(r.origin)
}

// pointerAt is ev as r's handler sees it.
func (r *hitRegion) pointerAt(ev PointerEvent) PointerEvent {
	if r.space == nil {
		return ev
	}
	if ev.Scroll != (Point{}) {
		// A delta is a direction, so it turns and scales but does not move:
		// a scroll view turned on its side scrolls along its own axis, and
		// a pan under a zoom follows the finger.
		ev.Scroll = r.at(ev.Scroll).Sub(r.at(Point{}))
	}
	ev.Pos = r.at(ev.Pos)
	return ev
}

// keep returns a copy of r that outlives the regions buffer. The copy
// knows no parent: the list its link indexes is rebuilt by the next paint.
func keep(r *hitRegion) *hitRegion {
	if r == nil {
		return nil
	}
	c := *r
	c.unlink()
	return &c
}

// unlink clears what r knows of the list it was registered in, for a copy
// that outlives it: following a kept copy's link then finds nothing rather
// than a region of another frame.
func (r *hitRegion) unlink() {
	r.parent = 0
	r.group = groupValue(r.group)
}

// parentOf returns the region r is inside, or nil. r must point into
// in.regions: a kept copy has no parent, the list it indexed being gone.
func (in *inputState) parentOf(r *hitRegion) *hitRegion {
	if r == nil || r.parent == 0 || int(r.parent) > len(in.regions) {
		return nil
	}
	return &in.regions[r.parent-1]
}

// regionSlot keeps a region the input follows every frame, as keep does,
// in one of two buffers it alternates between: keeping one allocates
// nothing, and the copy kept before stays valid while the next is made,
// as a hover's exit needs the region it leaves. A pointer it returned is
// good until the second keep after it, so only the field it fills may hold
// one past the call.
type regionSlot struct {
	buf [2]hitRegion
	cur uint8
}

func (s *regionSlot) keep(r *hitRegion) *hitRegion {
	s.cur ^= 1
	if r == nil {
		// Let go of the handlers kept here, all but the copy just
		// replaced, which its caller may still read.
		s.buf[s.cur] = hitRegion{}
		return nil
	}
	s.buf[s.cur] = *r
	s.buf[s.cur].unlink()
	return &s.buf[s.cur]
}

// handle delivers the window-space ev to r's PointerHandler in the
// coordinates r was painted in and reports whether it consumed it.
func (r *hitRegion) handle(ev PointerEvent) bool {
	return r.pointer.HandlePointer(r.pointerAt(ev))
}

// handles reports whether r has a key handler, when key is set, or else a
// pointer handler.
func (r *hitRegion) handles(key bool) bool {
	if key {
		return r.key != nil
	}
	return r.pointer != nil
}

// topmost returns the last region painted that match accepts, or nil. Later
// regions sit on top of earlier ones, so the scan runs backwards.
func (in *inputState) topmost(match func(*hitRegion) bool) *hitRegion {
	for i := len(in.regions) - 1; i >= 0; i-- {
		if r := &in.regions[i]; match(r) {
			return r
		}
	}
	return nil
}

// regionIndex is what input knows of a list of regions without scanning
// it: the topmost region in a focus scope, whether any asks for a cursor,
// and where the handlers input follows were found. A paint fills it as it
// registers the regions; for regions set otherwise, as a test sets them,
// one scan fills it the first time it is asked. It holds for the buffer
// and length it was made for alone, so a later paint into the same buffer
// must hand input a new one with the regions.
type regionIndex struct {
	made    bool
	base    *hitRegion // regions[0] of the list it describes, nil if empty
	n       int
	scopeAt int  // the topmost region with a focus scope, or -1
	cursors bool // a region asks for a cursor
	within  bool // a region was registered with HitWithin
	// The last key and pointer handlers looked up, and where.
	key, pointer handlerHint
	// Lazy handler->topmost index maps built on demand in regionOf when
	// len(regions) > regionMapThreshold and a lookup misses the 1-entry hint.
	keyMapReady, ptrMapReady bool
	// Lazy order-preserving BVH built on demand for spatial point queries when
	// len(regions) >= regionBVHThreshold and at least regionBVHMinQueries
	// spatial lookups occur in this region generation.
	bvhReady       bool
	spatialQueries uint8
	// Distinct focus-scope owners observed in regions (up to 4 inline;
	// scopeOverflow falls back to scanning regions).
	scopes        [4]any
	scopeCount    uint8
	scopeOverflow bool
	// Lazy secondary slice indexes built on demand per region generation.
	revealersReady  bool
	keyRegionsReady bool
}

func (x *regionIndex) noteScope(owner any) {
	if x.scopeOverflow {
		return
	}
	for i := uint8(0); i < x.scopeCount; i++ {
		if xutil.Same(x.scopes[i], owner) {
			return
		}
	}
	if int(x.scopeCount) < len(x.scopes) {
		x.scopes[x.scopeCount] = owner
		x.scopeCount++
	} else {
		x.scopeOverflow = true
	}
}

const regionMapThreshold = 32
const regionBVHThreshold = 64

// regionBVHMinQueries is the spatial query number in a region generation on
// which ensureRegionBVH builds the 2D BVH (queries 1..regionBVHMinQueries-1
// run a reverse linear scan). Empirically across N=128/512/2048 and 0/1/2/4/8
// queries (worst/mid/top/miss and frame-end updateCursor + next-frame hover),
// K=3 avoids building the BVH on 1-query repaint frames (-43%..99%) and on
// 2-query animating frames (-17%..49% realistic cursor+hover) where K=2
// regresses by building right before repaint, while still building by the 3rd
// query for active pointer/click/drag interaction without K=4's extra scan.
const regionBVHMinQueries = 3

const (
	regionMaskPointer uint32 = 1 << iota
	regionMaskKey
	regionMaskShaped
	regionMaskDrag
	regionMaskWithin
)

// handlerHint is where the topmost region with handler h is, or -1 when
// none has it; a zero hint knows of no handler.
type handlerHint struct {
	h  any
	at int
}

// describes reports whether x is the index of rs.
func (x *regionIndex) describes(rs []hitRegion) bool {
	if !x.made || x.n != len(rs) {
		return false
	}
	return len(rs) == 0 || x.base == &rs[0]
}

// setRegions hands input the regions a paint registered, the handlers of
// those it registered with HitWithin, and what the paint learned of them as
// it did.
func (in *inputState) setRegions(rs []hitRegion, withins []withinEntry, found regionIndex) {
	in.regions, in.withins, in.ix = rs, withins, found
	in.ix.made, in.ix.n, in.ix.base = true, len(rs), nil
	in.ix.keyMapReady, in.ix.ptrMapReady, in.ix.bvhReady = false, false, false
	in.ix.spatialQueries = 0
	in.ix.revealersReady, in.ix.keyRegionsReady = false, false
	if len(in.regionKeyMap) > 0 {
		clear(in.regionKeyMap)
	}
	if len(in.regionPtrMap) > 0 {
		clear(in.regionPtrMap)
	}
	if len(rs) > 0 {
		in.ix.base = &rs[0]
	}
}

// matchPress runs before clipping. An exact receiver always wins, even
// when another control with the same ID paints later. A fallback may be
// superseded until the entire tree (including overlays) has painted.
func (f *frameState) matchPress(h *hitRegion, space *paintSpace) bool {
	p := f.pressRegion
	exact := xutil.Same(p.pointer, h.pointer)
	if !exact {
		if f.pressExact {
			return false
		}
		if p.id != nil {
			if !xutil.Same(p.id, h.id) {
				return false
			}
		} else if !f.rebuiltPress(h, space) {
			return false
		}
	}
	f.recordPress(h.pointer, exact)
	return true
}

// rebuiltPress recognizes a fresh unkeyed receiver, including a handler
// with no Adopt method. A control already under the old one must never
// inherit its press. Non-comparable values have only type and placement.
func (f *frameState) rebuiltPress(h *hitRegion, space *paintSpace) bool {
	p := f.pressRegion
	t := reflect.TypeOf(h.pointer)
	if h.id != nil || t != reflect.TypeOf(p.pointer) || space.window(h.rect, true) != p.full || !f.samePressGroups(h.group) {
		return false
	}
	if t.Comparable() {
		if t.Kind() == reflect.Pointer && f.prevIndexed {
			return !f.heldLastFrame(h.pointer)
		}
		for i := range f.prev {
			if xutil.Same(f.prev[i].pointer, h.pointer) {
				return false
			}
		}
	}
	return true
}

func (v *inputView) recordPress(h PointerHandler, exact bool) {
	// A multi-line link registers one hit per line. A later clipped line
	// must not erase an earlier visible hit of the same receiver.
	if exact && !v.pressExact {
		v.pressAt = -1
	}
	v.pressPainted, v.pressExact = true, exact
	v.pressMatch = h
	v.pressScrimStart = len(v.scrims)
}

func hasScrim(owners []any, owner any) bool {
	for _, candidate := range owners {
		if xutil.Same(candidate, owner) {
			return true
		}
	}
	return false
}

// refreshPress runs only after a whole paint, including its overlays and
// adoption. Keep a copy independent of both rotating hit buffers. A partial
// paint reuses the last complete result. Dispatch owns cancellation.
func (in *inputState) refreshPress(v *inputView) {
	in.groupLinks, v.groupLinks = v.groupLinks, in.groupLinks
	previous := in.scrims
	in.scrims, v.scrims = v.scrims, previous
	p := in.pressed
	if p == nil {
		return
	}
	// Observe what actually appeared, including bound and nested modals.
	// An existing scrim must not acquire permission when its opener moves.
	if in.openingPress {
		for _, owner := range in.scrims {
			if !hasScrim(previous, owner) {
				in.pressAllowedScrims = append(in.pressAllowedScrims, owner)
			}
		}
		in.openingPress = false
	} else {
		in.pressAllowedScrims = slices.DeleteFunc(in.pressAllowedScrims, func(owner any) bool {
			return !hasScrim(in.scrims, owner)
		})
	}
	in.pressPainted, in.pressBlocked = v.pressPainted, false
	for _, owner := range in.scrims[v.pressScrimStart:] {
		if !hasScrim(in.pressAllowedScrims, owner) {
			in.pressBlocked = true
			break
		}
	}
	if !v.pressPainted {
		return
	}
	in.pressClipped = v.pressAt < 0
	if in.pressClipped {
		p.pointer = v.pressMatch
		return
	}
	*p = in.regions[v.pressAt]
	in.rememberPressParents(p)
	p.unlink()
}

// index returns the index of the regions, scanning them once for one
// made where they were not painted.
func (in *inputState) index() *regionIndex {
	x := &in.ix
	if x.describes(in.regions) {
		return x
	}
	*x = regionIndex{made: true, n: len(in.regions), scopeAt: -1}
	if len(in.regions) > 0 {
		x.base = &in.regions[0]
	}
	for i := range in.regions {
		r := &in.regions[i]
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
	}
	return x
}

// regionOf returns the topmost region whose key handler, or pointer
// handler when key is false, is h, or nil. The answer is remembered for
// the next lookup of h over the same regions: a focused or pressed widget
// is looked up every frame, and the regions change only when painted.
func (in *inputState) regionOf(h any, key bool) *hitRegion {
	if h == nil {
		return nil
	}
	x := in.index()
	hint := &x.pointer
	if key {
		hint = &x.key
	}
	if hint.h != nil && xutil.Same(hint.h, h) {
		if hint.at < 0 {
			return nil
		}
		if r := &in.regions[hint.at]; xutil.Same(handlerOf(r, key), h) {
			return r
		}
	}
	at := -1
	if len(in.regions) > regionMapThreshold && isHashable(h) {
		var m map[any]int
		if key {
			if !x.keyMapReady {
				if in.regionKeyMap == nil {
					in.regionKeyMap = make(map[any]int, len(in.regions))
				} else {
					clear(in.regionKeyMap)
				}
				for i := range in.regions {
					if rh := in.regions[i].key; rh != nil && isHashable(rh) {
						in.regionKeyMap[rh] = i
					}
				}
				x.keyMapReady = true
			}
			m = in.regionKeyMap
		} else {
			if !x.ptrMapReady {
				if in.regionPtrMap == nil {
					in.regionPtrMap = make(map[any]int, len(in.regions))
				} else {
					clear(in.regionPtrMap)
				}
				for i := range in.regions {
					if rh := in.regions[i].pointer; rh != nil && isHashable(rh) {
						in.regionPtrMap[rh] = i
					}
				}
				x.ptrMapReady = true
			}
			m = in.regionPtrMap
		}
		if idx, ok := m[h]; ok {
			at = idx
		}
	} else {
		for i := len(in.regions) - 1; i >= 0; i-- {
			if r := handlerOf(&in.regions[i], key); r != nil && xutil.Same(r, h) {
				at = i
				break
			}
		}
	}
	*hint = handlerHint{h: h, at: at}
	if at < 0 {
		return nil
	}
	return &in.regions[at]
}

// handlerOf is r's key handler when key is set, else its pointer handler.
func handlerOf(r *hitRegion, key bool) any {
	if key {
		if r.key == nil {
			return nil
		}
		return r.key
	}
	if r.pointer == nil {
		return nil
	}
	return r.pointer
}

// isAncestorOf reports whether region index ancestor encloses descendant
// through hitRegion.parent links.
func (in *inputState) isAncestorOf(ancestor, descendant int32) bool {
	if ancestor < 0 || descendant < 0 || int(descendant) >= len(in.regions) {
		return false
	}
	for cur := descendant; cur >= 0; {
		p := in.regions[cur].parent
		if p == 0 {
			return false
		}
		pIdx := p - 1
		if pIdx == ancestor {
			return true
		}
		cur = pIdx
	}
	return false
}

// hitRegionBounds returns the conservative window-space AABB enclosing both
// r.rect and r.reach (the union checked by r.contains).
func hitRegionBounds(r *hitRegion) bvh.Box {
	if r.reach.Size.W <= 0 || r.reach.Size.H <= 0 {
		if r.rect.Empty() {
			return bvh.EmptyBox()
		}
		return bvh.Box{
			MinX: r.rect.Origin.X,
			MinY: r.rect.Origin.Y,
			MaxX: r.rect.Origin.X + r.rect.Size.W,
			MaxY: r.rect.Origin.Y + r.rect.Size.H,
		}
	}
	b := r.rect.Cover(r.reach)
	if b.Empty() {
		return bvh.EmptyBox()
	}
	return bvh.Box{
		MinX: b.Origin.X,
		MinY: b.Origin.Y,
		MaxX: b.Origin.X + b.Size.W,
		MaxY: b.Origin.Y + b.Size.H,
	}
}

func regionMask(r *hitRegion) uint32 {
	var m uint32
	if r.pointer != nil {
		m |= regionMaskPointer
	}
	if r.key != nil {
		m |= regionMaskKey
	}
	if r.shaped {
		m |= regionMaskShaped
	}
	if r.drag != nil {
		m |= regionMaskDrag
	}
	if r.within {
		m |= regionMaskWithin
	}
	return m
}

// ensureRegionBVH lazily builds an order-preserving 2D BVH over in.regions
// when the list is large enough to benefit from spatial pruning and has seen
// at least regionBVHMinQueries spatial queries in this region generation,
// returning nil below regionBVHThreshold or during the initial linear scans.
func (in *inputState) ensureRegionBVH() *bvh.OrderedIndex {
	n := len(in.regions)
	if n < regionBVHThreshold {
		return nil
	}
	x := in.index()
	if !x.bvhReady {
		x.spatialQueries++
		if x.spatialQueries < regionBVHMinQueries {
			return nil
		}
		boxes, masks := in.regionBVH.PrepareMasked(n)
		regions := in.regions
		for i := range regions {
			r := &regions[i]
			boxes[i] = hitRegionBounds(r)
			masks[i] = regionMask(r)
		}
		in.regionBVH.Finish()
		x.bvhReady = true
	}
	return &in.regionBVH
}

// topmostAt returns the topmost region containing p whose flag mask matches
// mask (when non-zero) and that match accepts, or nil.
func (in *inputState) topmostAt(p Point, mask uint32, match func(*hitRegion) bool) *hitRegion {
	if tree := in.ensureRegionBVH(); tree != nil {
		var found *hitRegion
		tree.QueryPointReverse(p.X, p.Y, mask, func(i int) bool {
			r := &in.regions[i]
			if r.contains(p) && match(r) {
				found = r
				return false
			}
			return true
		})
		return found
	}
	switch mask {
	case 0:
		for i := len(in.regions) - 1; i >= 0; i-- {
			if r := &in.regions[i]; r.contains(p) && match(r) {
				return r
			}
		}
	case regionMaskShaped:
		for i := len(in.regions) - 1; i >= 0; i-- {
			if r := &in.regions[i]; r.shaped && r.contains(p) && match(r) {
				return r
			}
		}
	case regionMaskPointer:
		for i := len(in.regions) - 1; i >= 0; i-- {
			if r := &in.regions[i]; r.pointer != nil && r.contains(p) && match(r) {
				return r
			}
		}
	case regionMaskDrag:
		for i := len(in.regions) - 1; i >= 0; i-- {
			if r := &in.regions[i]; r.drag != nil && r.contains(p) && match(r) {
				return r
			}
		}
	default:
		for i := len(in.regions) - 1; i >= 0; i-- {
			if r := &in.regions[i]; regionMask(r)&mask != 0 && r.contains(p) && match(r) {
				return r
			}
		}
	}
	return nil
}

// focusTargetAt returns the topmost focusable region under p that is inside
// the active focus trap (if any) and not occluded by blockerIdx, the region
// that consumed PointerDown (except when the focusable region is an ancestor
// enclosing the blocker, such as a Focus wrapper around a clickable label).
func (in *inputState) focusTargetAt(p Point, blockerIdx int32) *hitRegion {
	scope := in.activeScope()
	if tree := in.ensureRegionBVH(); tree != nil {
		var found *hitRegion
		tree.QueryPointReverse(p.X, p.Y, regionMaskKey, func(i int) bool {
			r := &in.regions[i]
			if r.key == nil || !r.contains(p) || !r.inScope(scope) {
				return true
			}
			if blockerIdx >= 0 && int32(i) < blockerIdx && !in.isAncestorOf(int32(i), blockerIdx) {
				return true
			}
			found = r
			return false
		})
		return found
	}
	for i := len(in.regions) - 1; i >= 0; i-- {
		r := &in.regions[i]
		if r.key == nil || !r.contains(p) || !r.inScope(scope) {
			continue
		}
		if blockerIdx >= 0 && int32(i) < blockerIdx && !in.isAncestorOf(int32(i), blockerIdx) {
			continue
		}
		return r
	}
	return nil
}

// findPointer returns the region that continues p this frame by its
// pointer handler; see continuing.
func (in *inputState) findPointer(p *hitRegion) *hitRegion { return in.continuing(p, false) }

// findKeyRegion is findPointer for a key region.
func (in *inputState) findKeyRegion(p *hitRegion) *hitRegion { return in.continuing(p, true) }

// continuing returns the region that continues p this frame, matched by
// its key handler when key is set and by its pointer handler otherwise:
// the one with the same handler, wherever it moved to, or else the topmost
// region with such a handler and p's ID, or with none and painted exactly
// where p was, which is a rebuilt widget.
func (in *inputState) continuing(p *hitRegion, key bool) *hitRegion {
	if r := in.regionOf(handlerOf(p, key), key); r != nil {
		return r
	}
	return in.continuingByIdentity(p, key)
}

func (in *inputState) continuingByIdentity(p *hitRegion, key bool) *hitRegion {
	if p.id != nil {
		return in.topmost(func(r *hitRegion) bool { return r.handles(key) && xutil.Same(r.id, p.id) })
	}
	return in.topmost(func(r *hitRegion) bool { return r.handles(key) && r.id == nil && r.rect == p.rect })
}

// continues reports whether now, a region painted this frame, is the one
// prev was recorded from, matched as findPointer and findKeyRegion match: by
// handler, then id, and by Rect only for a rebuilt widget. Two regions
// sharing a Rect, as in a Stack, stay two.
func (in *inputState) continues(now, prev *hitRegion) bool {
	if now == nil || prev == nil {
		return now == prev
	}
	if (prev.pointer != nil && xutil.Same(now.pointer, prev.pointer)) || (prev.key != nil && xutil.Same(now.key, prev.key)) {
		return true
	}
	if prev.pointer != nil && in.findPointer(prev) == now {
		return true
	}
	return prev.key != nil && in.findKeyRegion(prev) == now
}
