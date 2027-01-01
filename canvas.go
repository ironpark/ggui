package ggui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"runtime"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
)

// Canvas is what a Widget paints into: the target image plus the frame's list
// of interactive regions. Widgets that react to input register the Rect they
// painted with HitPointer or HitKey; the runtime dispatches the next frame's
// events to those regions, topmost (last painted) first. A nil Canvas paints
// nothing and collects nothing, which is what layout tests want.
type Canvas struct {
	Image *ggfx.Image
	// frameState is the state there is one of per frame rather than one
	// per Canvas, the regions registered among it. The root makes it on
	// first use and every Canvas derived from the root points to the same
	// one, so a field added there is shared by construction, and reaching
	// it, which every Paint does, takes no walk up the chain. Reach it with
	// fs, which makes it.
	*frameState
	parent *Canvas     // set on a Clip
	scope  *focusScope // the focus trap regions are registered under, if any
	space  *paintSpace // inside a Transform or a shape clip; see paint_effects.go
	// fade is how the FadeEdges layer this Canvas draws into fades what
	// lies past clear, where that layer goes straight onto the window: a
	// compositor that fades a motion layer's clip fades motion there as the
	// layer fades what the frames paint. nil otherwise; into clears it.
	fade  *fadeClip
	group any // what regions painted now belong to, for EachKeyed's eviction
	// enclosing is what the widget painting now set for those inside it to
	// find; see Enclose.
	enclosing any

	scale      float64
	corner     CornerShape // the shape corners are rounded in, when cornerSet
	clip       Rect
	layoutClip Rect // intersection of real layout clips (excludes paintDamage's transient clip)
	// clear is where a layer's Canvas reaches the window unchanged, in the
	// window's pixels: a layer that only fades its ends, say, shows its
	// middle as drawn. A looping motion wholly in it can be handed to the
	// compositor as one on the window's own image can. into clears it.
	clear image.Rectangle

	clipped       bool
	hasLayoutClip bool
	inert         bool // registers no hit regions: a widget on its way out
	explicitInert bool // true only when Canvas.Inert() was called explicitly (not paintDamage)
	cornerSet     bool // WithCornerShape set corner; otherwise the Env's
	invisible     bool // draws nothing visible: Opacity(0) or Fade >= 1
	// window is set on a Canvas that draws into the window's own image,
	// its screen or its backbuffer. derive and Clip keep it; a layer's
	// Canvas draws into an image of its own and clears it.
	window bool
}

// frameState is everything a frame accumulates once: per-pass transient state
// (reset on every paint pass, whole or partial) and cross-frame retained and
// pooled buffers (advanced only on whole frames). Every Canvas in a Clip chain
// reaches the same one through root, so a field added here is shared by
// construction and needs no clearing when a child Canvas is made.
type frameState struct {
	passState    // per-pass transient state; reset by beginPass / endPass
	frameBuffers // cross-frame double buffers, retained slots, and pools
}

// passState holds the transient state scoped to a single paint pass (whole or
// partial). beginPass initializes it before painting and endPass clears
// transient references when the pass finishes.
type passState struct {
	// clock is the frame clock of the world painting, for the length of a
	// paint, so that Paint finds it without asking which goroutine runs.
	// Outside a paint it is nil, and Paint asks.
	clock *frameClock
	// hiddenDepth counts nested Canvas.Paint calls wholly outside c.clip so
	// clock.hide()/clock.unhide() only lock on 0<->1 transitions.
	hiddenDepth int

	overlays []overlay

	// backdrop records that a BackdropBlur read the window's own image
	// this frame, or wanted to: the window keeps a backbuffer for it where
	// its screen cannot be read.
	backdrop bool

	// cur is where in the tree of regions the paint is: see parentFor.
	cur regionCursor

	// Focused text caret visibility for the current paint pass: set by
	// ReportCaret when the focused editor paints and marked occluded when a
	// visible fill, image or backdrop blur draws over it later in the pass.
	caretReported bool
	caretOccluded bool
	caretRect     Rect

	// Motion handed to the OS compositor during this paint pass, watched
	// against later overlapping draws (popups, menus, toasts) via noteCover.
	offloadEnabled     bool
	offloadCaps        MotionCaps // what of motion the compositor runs
	offloadHasSprite   func(id, version uint64) bool
	offloadForceUpload bool // true on a recovery pass after a rejected resident ref
	coveredLoops       map[uint64]bool
	offloads           []offloadGroup
	loopWatches        []loopWatch
	loopWatchIdx       map[uint64]int // reusable dedup map for mergeLoopWatches when len > 16
	loopWatchBase      int            // start index in loopWatches active for noteCover in the current damage region
	unarmedLoops       int            // count of loopWatches[loopWatchBase:] with !armed
	activeLoops        int            // count of loopWatches[loopWatchBase:] with armed && !covered
	loopTileMask       uint64         // 8x8 viewport tile bitmask of armed uncovered loopWatches
	nativeTileMask     uint64         // 8x8 viewport tile bitmask of nativeSlots clips

	// Native view slots painted in this pass, reconciled after paint.
	nativeWindow *Window
	nativeSlots  []paintedNativeSlot
	scaledLayers int // how many scaled Layers what is painting now is in

	motionState // what a frame painted in part repaints; see damage.go
	strict      strictState
	world       *world // active world for this paint pass (avoids RunningLoop lookups)
}

type transformSpan struct {
	anchor Rect
	reach  Rect
}

type strictWidgetRect struct {
	typ  reflect.Type
	rect Rect
}

type strictDrawOp struct {
	kind  uint8
	rect  Rect
	vis   Rect // layout-clipped visible window rect (ignored by same)
	rgba  uint64
	extra string
}

func (a strictDrawOp) same(b strictDrawOp) bool {
	return a.kind == b.kind && a.rect == b.rect && a.rgba == b.rgba && a.extra == b.extra
}

type strictState struct {
	capture bool
	widgets []strictWidgetRect
	draws   []strictDrawOp
}

func (s *strictState) reset(capture bool) {
	s.capture = capture
	s.widgets = s.widgets[:0]
	s.draws = s.draws[:0]
}

const (
	strictDrawFillRect uint8 = iota + 1
	strictDrawFillCircle
	strictDrawStrokeCircle
	strictDrawStrokeLine
	strictDrawFillRounded
	strictDrawStrokeRounded
	strictDrawText
)

func packColorRGBA(col color.Color) uint64 {
	if col == nil {
		return 0
	}
	r, g, b, a := col.RGBA()
	return uint64(r)<<48 | uint64(g)<<32 | uint64(b)<<16 | uint64(a)
}

func (c *Canvas) noteStrictDraw(kind uint8, r Rect, col color.Color, extra string) {
	if c == nil || c.invisible {
		return
	}
	f := c.fs()
	if !f.strict.capture {
		return
	}
	win := c.toWindow(r)
	if f.strictUnseen(r, win) {
		return
	}
	vis := win
	layoutVis := win
	if r.Empty() {
		if c.clipped && !c.clip.Contains(r.Origin) {
			return
		}
		if c.space != nil {
			if _, ok := c.space.reach(win.Origin); !ok {
				return
			}
		}
	} else {
		vis = c.Visible(r)
		if c.space != nil {
			vis = c.space.window(vis, false)
			layoutVis = c.layoutVisibleWindow(r)
		} else if lc, ok := c.enclosingLayoutClip(); ok {
			layoutVis = win.Intersect(lc)
		}
		if vis.Empty() {
			return
		}
	}
	op := strictDrawOp{kind: kind, rect: win, vis: layoutVis, rgba: packColorRGBA(col), extra: extra}
	f.strict.draws = append(f.strict.draws, op)
}

// strictUnseen reports whether a draw of r, which is win in the window, can
// show nothing, so that Strict does not compare it. A frame does not paint a
// Layer that lies outside the image it draws into, where the reference, which
// has no image, paints it all the same. And a Rect so thin that its far edge
// rounds to its near one has a size but no area: a repaint of the region it is
// in passes it over.
func (f *frameState) strictUnseen(r, win Rect) bool {
	if !r.Empty() && win.Intersect(win).Empty() {
		return true
	}
	if f.logical.W <= 0 || f.logical.H <= 0 {
		return false
	}
	if r.Empty() {
		// A text's Rect has its height alone: it may start left of the
		// window and reach into it.
		return win.Origin.X >= f.logical.W || win.Origin.Y >= f.logical.H || win.Origin.Y+win.Size.H < 0
	}
	return !win.Overlaps(Rect{Size: f.logical})
}

// RecordStrictText records a headless text draw operation for Probe.Strict
// verification before GPU image checks, so strict differential tests catch
// widget.Text color, position, clip, or missing-paint mismatches.
func (c *Canvas) RecordStrictText(r Rect, col color.Color, text string) {
	c.noteStrictDraw(strictDrawText, r, col, text)
}

// paintDepBounds maps local paint-channel bounds to the visible window rect
// that changing a Paint-channel dependency can affect: cut to enclosing real
// layout clips (ignoring paintDamage's transient damage clip) and the logical
// viewport, normalized to Rect{} when nothing is visible.
func (c *Canvas) paintDepBounds(bounds Rect) Rect {
	if c == nil {
		if bounds.Empty() {
			return Rect{}
		}
		return bounds
	}
	bounds = c.layoutVisibleWindow(bounds)
	if sz := c.fs().logical; sz.W > 0 && sz.H > 0 {
		bounds = bounds.Intersect(Rect{Size: sz})
	}
	if bounds.Empty() {
		return Rect{}
	}
	return bounds
}

// RecordPaintRead records that painting within bounds (in c's local coordinate
// space) read src on the Paint channel, converting bounds to visible window
// logical coordinates (clipped to enclosing layout clips and the viewport)
// before registering the partial-repaint dependency.
func (c *Canvas) RecordPaintRead(bounds Rect, src reactive.LayoutSource) {
	if src == nil {
		return
	}
	if c != nil {
		bounds = c.paintDepBounds(bounds)
		if !bounds.Empty() {
			if f := c.fs(); !f.partial {
				for i := len(f.scopes) - 1; i >= 0; i-- {
					s := &f.scopes[i]
					if !s.skippable || s.rect.Empty() {
						continue
					}
					if holds(s.rect, bounds) {
						break
					}
					if !holds(s.rect.Grow(damageReach), bounds) {
						f.recordTransformSpan(s.rect, bounds)
					}
				}
			}
		}
	}
	RecordPaintRead(bounds, src)
}

// InternalSpill aborts an active partial paint pass so the frame falls back to
// a whole repaint (for example when a Paint-channel effect crosses a layer
// clipping/visibility boundary or widens its halo beyond the partial damage).
func (c *Canvas) InternalSpill(_ widgetseal.Token) {
	if c == nil {
		return
	}
	if f := c.fs(); f.partial {
		f.spilled = true
	}
}

// frameBuffers holds the state that persists across frames: the logical
// viewport, double-buffered hit regions, retained slots, Canvas and layer
// pools, inspector trace, and accessibility staging buffer.
type frameBuffers struct {
	logical Size // the window in logical pixels, for Size

	// The images Layer lends, by depth: as large as the areas the layers
	// at that depth took this frame, kept for the next frame's, and freed
	// at the end of one that took them no more.
	layers render.LayerPool[*ggfx.Image]
	// layerBy is where each image layers keeps was made, for the report.
	layerBy map[*ggfx.Image]uintptr

	inputView                             // where the pointer and focus were as the paint began
	paintedInput                          // what the paint registers for input
	retained                              // what Retain kept, this frame and last
	adoptIndex                            // where last frame's regions are, for adopt
	prevHasDupID          bool            // prev contains duplicate hashable IDs (set by indexPrev)
	prevHasDupRect        bool            // prev contains duplicate unkeyed Rects (set by indexPrev)
	canvasPool                            // the Canvases Clip hands out
	traceState                            // every widget painted, for the inspector; see inspector.go
	semState                              // the accessibility tree; see semantics.go
	transforms            []transformSpan // layout anchor -> transformed window reach, from last whole paint
	activeTransforms      []Rect          // anchors of transforms whose reach overlaps activeTransformDamage
	activeTransformDamage Rect
	activeTransformsValid bool

	reads []image.Rectangle // what each blur on the screen reads; see damage_reads.go
}

// tileRowMask[r0][r1] has bit 8*r set for every row r in [r0, r1].
// Multiplying an 8-bit column mask by tileRowMask[r0][r1] replicates that
// column mask across rows [r0, r1] in a single integer multiplication.
var tileRowMask = func() [8][8]uint64 {
	var t [8][8]uint64
	for r0 := range 8 {
		var m uint64
		for r1 := r0; r1 < 8; r1++ {
			m |= uint64(1) << (r1 * 8)
			t[r0][r1] = m
		}
	}
	return t
}()

// tileMask maps a window-space logical rect to its conservative 8x8 viewport
// occupancy bitmask. Returns ^uint64(0) when logical size is unset or coords
// are non-finite so the mask never produces a false negative.
func (f *frameState) tileMask(r Rect) uint64 {
	w, h := f.logical.W, f.logical.H
	if !(w > 0 && h > 0) {
		return ^uint64(0)
	}
	x0, y0 := r.Origin.X, r.Origin.Y
	x1, y1 := x0+r.Size.W, y0+r.Size.H
	if !(x0 <= x1 && y0 <= y1) {
		return ^uint64(0)
	}
	if x1 <= 0 || y1 <= 0 || x0 >= w || y0 >= h {
		return 0
	}
	invW := 8.0 / w
	invH := 8.0 / h
	c0 := 0
	if x0 > 0 {
		c0 = min(int(x0*invW), 7)
	}
	c1 := 7
	if x1 < w {
		c1 = min(max(int(x1*invW), c0), 7)
	}
	r0 := 0
	if y0 > 0 {
		r0 = min(int(y0*invH), 7)
	}
	r1 := 7
	if y1 < h {
		r1 = min(max(int(y1*invH), r0), 7)
	}
	colBits := ((uint64(1) << (c1 - c0 + 1)) - 1) << c0
	return colBits * tileRowMask[r0][r1]
}

func (f *frameState) addLoopWatch(lw loopWatch) {
	if lw.armed && !lw.covered {
		lw.tileMask = f.tileMask(lw.rect)
		f.loopTileMask |= lw.tileMask
		f.activeLoops++
	} else if !lw.armed {
		f.unarmedLoops++
	}
	f.loopWatches = append(f.loopWatches, lw)
}

// mergeLoopWatches deduplicates watches accumulated across multiple damage
// regions (preserving covered/accepted if any region observed them) and
// restores loopWatchBase and activeLoops so subsequent overlay painting checks
// every region's watches.
func (f *frameState) mergeLoopWatches() {
	f.loopWatchBase = 0
	f.unarmedLoops = 0
	f.activeLoops = 0
	f.loopTileMask = 0
	if len(f.loopWatches) == 0 {
		return
	}
	out := 0
	if len(f.loopWatches) > 16 {
		if f.loopWatchIdx == nil {
			f.loopWatchIdx = make(map[uint64]int, len(f.loopWatches))
		} else {
			clear(f.loopWatchIdx)
		}
		for i := range f.loopWatches {
			lw := f.loopWatches[i]
			if lw.id != 0 {
				if j, ok := f.loopWatchIdx[lw.id]; ok {
					f.loopWatches[j].covered = f.loopWatches[j].covered || lw.covered
					f.loopWatches[j].accepted = f.loopWatches[j].accepted || lw.accepted
					f.loopWatches[j].rect = f.loopWatches[j].rect.Union(lw.rect)
					continue
				}
				f.loopWatchIdx[lw.id] = out
			}
			f.loopWatches[out] = lw
			out++
		}
	} else {
		for i := range f.loopWatches {
			lw := f.loopWatches[i]
			merged := false
			if lw.id != 0 {
				for j := range out {
					if f.loopWatches[j].id == lw.id {
						f.loopWatches[j].covered = f.loopWatches[j].covered || lw.covered
						f.loopWatches[j].accepted = f.loopWatches[j].accepted || lw.accepted
						f.loopWatches[j].rect = f.loopWatches[j].rect.Union(lw.rect)
						merged = true
						break
					}
				}
			}
			if !merged {
				f.loopWatches[out] = lw
				out++
			}
		}
	}
	f.loopWatches = f.loopWatches[:out]
	for i := range f.loopWatches {
		lw := &f.loopWatches[i]
		if !lw.armed {
			f.unarmedLoops++
		} else if !lw.covered {
			f.activeLoops++
			lw.tileMask = f.tileMask(lw.rect)
			f.loopTileMask |= lw.tileMask
		}
	}
}

func (f *frameState) recordTransformSpan(anchor, reach Rect) {
	if anchor.Empty() || reach.Empty() {
		return
	}
	f.activeTransformsValid = false
	for i := range f.transforms {
		if f.transforms[i].anchor == anchor {
			f.transforms[i].reach = f.transforms[i].reach.Union(reach)
			return
		}
	}
	f.transforms = append(f.transforms, transformSpan{anchor: anchor, reach: reach})
}

func (f *frameState) setDamage(d Rect) {
	f.damage = d
	f.activeTransformDamage = d
	f.activeTransformsValid = true
	f.activeTransforms = f.activeTransforms[:0]
	if len(f.transforms) == 0 || d.Empty() {
		return
	}
	for _, ts := range f.transforms {
		if ts.reach.Overlaps(d) {
			f.activeTransforms = append(f.activeTransforms, ts.anchor)
		}
	}
}

func (f *frameState) overlapsTransform(r, damage Rect) bool {
	if len(f.transforms) == 0 || r.Empty() || damage.Empty() {
		return false
	}
	if !f.activeTransformsValid || f.activeTransformDamage != damage {
		f.setDamage(damage)
	}
	for _, anchor := range f.activeTransforms {
		if r.Overlaps(anchor) {
			return true
		}
	}
	return false
}

// beginPass initializes per-pass state for a paint (whole or partial).
func (f *frameState) beginPass(clock *frameClock) {
	f.resetCanvases()
	f.clock = clock
	f.hiddenDepth = 0
	f.startMotion()
	f.backdrop = false
	f.cur = regionCursor{}
	f.caretReported = false
	f.caretOccluded = false
	f.caretRect = Rect{}
	clear(f.offloads)
	f.offloads = f.offloads[:0]
	f.loopWatches = f.loopWatches[:0]
	f.loopWatchBase = 0
	f.unarmedLoops = 0
	f.activeLoops = 0
	f.loopTileMask = 0
	clear(f.nativeSlots)
	f.nativeSlots = f.nativeSlots[:0]
	f.nativeTileMask = 0
	f.focusRequestFromPaint = false
	f.savedFocusRequest = nil
	clear(f.consumedFocusRefs)
	f.consumedFocusRefs = f.consumedFocusRefs[:0]
}

// resetTreePass clears transient per-tree-paint buffers before an occlusion
// retry pass inside frameLoop.paint, keeping retained.prevKeeps, inputView,
// and settled layout intact so settle, painted hooks, and overlays run once.
func (f *frameState) resetTreePass(c *Canvas, tracing bool) {
	f.resetCanvases()
	f.hiddenDepth = 0
	clear(f.hits)
	f.hits = f.hits[:0]
	clear(f.withins)
	f.withins = f.withins[:0]
	clear(f.keys)
	f.keys = f.keys[:0]
	clear(f.inputObservers)
	f.inputObservers = f.inputObservers[:0]
	clear(f.shortcuts)
	f.shortcuts = f.shortcuts[:0]
	clear(f.escapes)
	f.escapes = f.escapes[:0]
	if f.focusRequestFromPaint {
		f.focusRequest = f.savedFocusRequest
	}
	f.focusRequestFromPaint = false
	f.savedFocusRequest = nil
	f.focusClaim = nil
	for _, ref := range f.consumedFocusRefs {
		ref.pending = true
	}
	clear(f.consumedFocusRefs)
	f.consumedFocusRefs = f.consumedFocusRefs[:0]
	f.revealRequests = f.revealRequests[:0]
	f.retained.resetCurrent()
	clear(f.overlays)
	f.overlays = f.overlays[:0]
	clear(f.offloads)
	f.offloads = f.offloads[:0]
	f.loopWatches = f.loopWatches[:0]
	f.loopWatchBase = 0
	f.unarmedLoops = 0
	f.activeLoops = 0
	f.loopTileMask = 0
	clear(f.nativeSlots)
	f.nativeSlots = f.nativeSlots[:0]
	f.nativeTileMask = 0
	f.caretReported = false
	f.caretOccluded = false
	f.caretRect = Rect{}
	f.backdrop = false
	f.cur = regionCursor{}
	f.transforms = f.transforms[:0]
	f.activeTransformsValid = false
	f.startMotion()
	f.traceState.reset(tracing)
	c.resetSemantics()
}

// endPass clears transient per-pass references once a paint pass finishes.
func (f *frameState) endPass() {
	f.resetCanvases()
	f.clock = nil
	f.world = nil
	f.offloadHasSprite = nil
	f.offloadForceUpload = false
	f.focusRequestFromPaint = false
	f.savedFocusRequest = nil
	clear(f.consumedFocusRefs)
	f.consumedFocusRefs = f.consumedFocusRefs[:0]
}

func canvasWorld(c *Canvas) *world {
	if c != nil {
		if f := c.fs(); f.world != nil {
			return f.world
		}
	}
	return activeWorld()
}

// InternalMeasureSlot measures a child that will be painted with PaintSlot.
// Enter its slot on the path InternalMeasureChild uses for this pass.
func (c *Canvas) InternalMeasureSlot(token widgetseal.Token, parent any, slot int, child Widget, cs Constraints, env Env) Size {
	if c == nil {
		defer EnterLayoutSlotIn(env, parent, slot).Leave()
	} else {
		w := canvasWorld(c)
		if w.inLayoutPass {
			if env.world() != w {
				env = c.Env()
				env.w = w
			}
			defer EnterLayoutSlotIn(env, parent, slot).Leave()
		} else {
			w.paintSlots = append(w.paintSlots, activeSlot{parent: parent, slot: slot})
			defer w.popPaintSlot()
		}
	}
	return c.InternalMeasureChild(token, child, cs, env)
}

// InternalMeasureChild measures a child that becomes visible during Paint.
// A nil canvas is the ordinary Layout path for a shared measurement helper.
func (c *Canvas) InternalMeasureChild(_ widgetseal.Token, child Widget, cs Constraints, env Env) Size {
	if c == nil {
		return MeasureWidget(child, cs, env)
	}
	w := canvasWorld(c)
	if env.world() != w {
		env = c.Env()
		env.w = w
	}
	if w.inLayoutPass {
		return MeasureWidget(child, cs, env)
	}

	prev := w.layoutCache
	w.layoutCache, _ = w.paintPass.paintCache.(*CachedWidget)
	w.inLayoutPass = true
	defer func() {
		w.inLayoutPass = false
		w.layoutCache = prev
	}()

	// The environment names the cache that should remeasure on a write.
	// In an overlay this can differ from the cache holding the geometry.
	// Nested caches install their own recorders and still tell their outer.
	outer, _ := env.Get(cacheOwner)
	if outer == nil && w.layoutCache != nil {
		outer = w.layoutCache
		env = env.With(cacheOwner, outer)
	}
	defer w.mirrorPaintSlots(env, outer).leave()
	var record func(reactive.LayoutSource, uint64)
	if outer != nil {
		if outer.recordFn == nil {
			outer.recordFn = outer.record
		}
		record = outer.recordFn
	}
	defer reactive.BeginMeasure(record, true).End()
	return MeasureWidget(child, cs, env)
}

// parentFor returns, as an index plus one, the region h is inside: the
// nearest region the widget painting registered itself whose unclipped
// Rect covers h's in the same space, else the region the widget is inside.
// A scroll's thumb is inside the scroll's region; three cells of a
// calendar are beside each other.
func (f *frameState) parentFor(h *hitRegion) int32 {
	if n := int32(len(f.hits)); f.cur.at > n || f.cur.outer > n {
		// The list was emptied under a cursor into it, as a test that
		// reuses a Canvas without beginning a paint does: start again.
		f.cur = regionCursor{}
	}
	for p := f.cur.at; p != f.cur.outer && p != 0; p = f.hits[p-1].parent {
		if q := &f.hits[p-1]; q.space == h.space && covers(q.full, h.full) {
			return p
		}
	}
	return f.cur.outer
}

// scopeOuter returns, as an index plus one, the region a child painted at r
// on c is inside: the nearest region the widget painting it registered
// itself that covers the child's clipped window Rect (or covers the
// painting widget's own Rect, so a container whose region wraps it still
// owns an overflowing child), else the region the painting widget is
// inside. A sibling painted after an unrelated region of the same widget —
// a custom row after a sidebar item, or a tab's page after its strip —
// stays beside that region rather than inside it.
func (f *frameState) scopeOuter(c *Canvas, r Rect) int32 {
	if n := int32(len(f.hits)); f.cur.at > n || f.cur.outer > n {
		// The list was emptied under a cursor into it, as a test that
		// reuses a Canvas without beginning a paint does: start again.
		f.cur = regionCursor{}
	}
	if f.cur.at == f.cur.outer {
		return f.cur.outer
	}
	box := r
	if c.clipped && !box.Empty() {
		if clipped := box.Intersect(c.clip); !clipped.Empty() {
			box = clipped
		}
	}
	win := c.toWindow(box)
	var parentRect Rect
	if n := len(f.scopes); n > 0 {
		parentRect = f.scopes[n-1].rect
	}
	for p := f.cur.at; p != f.cur.outer && p != 0; p = f.hits[p-1].parent {
		q := &f.hits[p-1]
		if q.space == c.space {
			if covers(q.full, win) {
				return p
			}
		} else if covers(q.full.Grow(1e-6), win) {
			return p
		}
		if !parentRect.Empty() && covers(q.full, parentRect) {
			return p
		}
	}
	return f.cur.outer
}

// canvasPool holds the Canvases Clip hands out, made once and handed out
// again from the next paint on: canvasIdx are those taken this one.
type canvasPool struct {
	canvases  []*Canvas
	canvasIdx int
	subImages []*ggfx.Image
}

// resetCanvases takes back the Canvases Clip handed out, at the start and
// the end of a paint: nothing a widget painted keeps one past its frame,
// as with ClipReusing. Zeroed, they hold no image or parent until taken.
func (f *canvasPool) resetCanvases() {
	for i := 0; i < f.canvasIdx; i++ {
		*f.canvases[i] = Canvas{}
	}
	f.canvasIdx = 0
	if len(f.subImages) > 0 {
		for _, img := range f.subImages {
			img.Recycle()
		}
		clear(f.subImages)
		f.subImages = f.subImages[:0]
	}
}

// fs returns the frame state, creating it on the root's first use. A Canvas
// with no parent is a root even before a frame has started, which is what a
// Probe and the zero Canvas in App rely on. One made by hand with a parent
// finds its root's the first time and keeps it.
func (c *Canvas) fs() *frameState {
	if c.frameState != nil {
		return c.frameState
	}
	return c.initFS()
}

//go:noinline
func (c *Canvas) initFS() *frameState {
	r := c.root()
	if r.frameState == nil {
		f := &frameState{}
		f.layers.Gauge = f.gaugeLayer
		r.frameState = f
	}
	c.frameState = r.frameState
	return c.frameState
}

// overlay is one deferred paint and the semantics node it belongs under.
type overlay struct {
	fn    func(*Canvas)
	owner SemRef
	env   envScope    // what CurrentEnv returned where the overlay was scheduled
	scope *focusScope // the focus trap scope active where the overlay was scheduled
	// anchor is the Rect of the widget whose paint queues it, as a frame
	// painted in part skips it (see skips), and by the call to Overlay.
	anchor Rect
	by     uintptr
}

// nextFrame moves this frame's retained values to last frame's place and
// clears the current slots, ready for a paint.
func (c *Canvas) nextFrame() {
	f := c.fs()
	clear(f.keys)
	f.keys = f.keys[:0]
	clear(f.inputObservers)
	f.inputObservers = f.inputObservers[:0]
	clear(f.shortcuts)
	f.shortcuts = f.shortcuts[:0]
	clear(f.escapes)
	f.escapes = f.escapes[:0]
	f.retained.next()
	// prev is a different slice now, so what adopt knew about it is stale.
	f.adoptIndex.reset()
}

// Inert returns a Canvas that draws where c does but registers no hit
// regions, for a widget that is leaving and must not take input. Like a
// Clip's, it is the frame's: a widget keeps none past its frame.
func (c *Canvas) Inert() *Canvas {
	if c == nil {
		return nil
	}
	child := c.derive()
	child.inert = true
	child.explicitInert = true
	return child
}

// Invisible returns a Canvas that draws nothing but registers hit regions
// and semantics as c does, the other half of Inert: for a subtree that does
// not show but can still be pointed at and read by a screen reader, as an
// Opacity at zero paints its child. An Overlay scheduled through it paints
// on the root Canvas as any does. Like a Clip's, it is the frame's: a
// widget keeps none past its frame.
func (c *Canvas) Invisible() *Canvas {
	if c == nil {
		return nil
	}
	child := c.into(nil)
	child.invisible = true
	return child
}

// derive returns a copy of c that paints through it. The copy shares the
// root's frameState, so the frame's overlays, trace, retained slots and
// semantics stay where they are: there is nothing here to clear. It is
// the frame's, as a Clip is, so no widget keeps it past its frame.
func (c *Canvas) derive() *Canvas {
	f := c.fs()
	child := f.takeCanvas()
	*child = *c
	child.parent, child.frameState = c, f
	return child
}

// into returns a Canvas like c that draws into img, an image of its own
// such as a layer's.
func (c *Canvas) into(img *ggfx.Image) *Canvas {
	child := c.derive()
	child.Image, child.window, child.clear, child.fade = img, false, image.Rectangle{}, nil
	return child
}

// readable reports whether what c has drawn can be read back, which a
// window's screen cannot be where its driver cannot sample it (Metal's it
// can).
func (c *Canvas) readable() bool { return c.Image != nil && c.Image.CanBeSource() }

// root returns the Canvas a Clip chain started from.
func (c *Canvas) root() *Canvas {
	for c.parent != nil {
		c = c.parent
	}
	return c
}

// Paint paints w into r. Containers paint their children through it rather
// than calling w.Paint directly, so the inspector can show every widget's
// Rect. A nil Canvas paints w with a nil Canvas.
func (c *Canvas) Paint(w Widget, r Rect) {
	if reactive.Debug {
		if math.IsNaN(r.Origin.X) || math.IsNaN(r.Origin.Y) || math.IsNaN(r.Size.W) || math.IsNaN(r.Size.H) {
			reactive.ReportOnce(fmt.Sprintf("nan-paint:%T", w),
				"ggui: Canvas.Paint received NaN rect %+v for %T", r, w)
		}
	}
	if c == nil {
		w.(rawWidget).Paint(nil, r)
		return
	}
	fs := c.fs()
	if inspectorEnabled.Load() && fs.tracing {
		defer fs.traceLeave(fs.traceEnter(c, w, r))
	}
	if fs.skips(c, r) && !fs.overlapsTransform(r, fs.damage) {
		return
	}
	winRect := c.toWindow(r)
	if fs.strict.capture {
		fs.strict.widgets = append(fs.strict.widgets, strictWidgetRect{
			typ:  reflect.TypeOf(w),
			rect: winRect,
		})
	}
	clock := fs.clock
	if clock == nil {
		clock = &activeWorld().frame
	}
	// A widget wholly outside the clip still paints, for its semantics, but
	// an animation inside it must not keep the app painting. A zero-size
	// host, such as a toaster that paints through overlays, is never hidden.
	// The region a frame painted in part paints is no such clip: a widget
	// outside it shows, and what it paints past its Rect may be moving there.
	if c.hiddenByLayoutClip(r) {
		fs.hiddenDepth++
		if fs.hiddenDepth == 1 {
			clock.hide()
		}
		defer fs.unhidePaint(clock)
	}
	defer fs.unwindPaint(len(fs.scopes))
	fs.openScopeAt(c, r, winRect, clock.marks.Load())
	w.(rawWidget).Paint(c, r)
	fs.closeScope(w, clock.marks.Load())
}

// unhidePaint balances a hidden Canvas.Paint entry, unlocking clock.unhide()
// only on the 1 -> 0 transition.
func (fs *frameState) unhidePaint(clock *frameClock) {
	fs.hiddenDepth--
	if fs.hiddenDepth == 0 {
		clock.unhide()
	}
}

// unwindPaint restores the parent's scope if a child panics and the parent
// recovers. A normal closeScope has already popped the entry.
func (fs *frameState) unwindPaint(depth int) {
	if len(fs.scopes) > depth {
		// What was drawn before the panic is on the screen, and in the
		// bounds of what is around it.
		for i := len(fs.scopes) - 1; i > 0 && i >= depth; i-- {
			fs.scopes[i-1].bounds = fs.scopes[i-1].bounds.Cover(fs.scopes[i].bounds)
		}
		fs.cur = fs.scopes[depth].cur
		fs.scopes = fs.scopes[:depth]
	}
}

// PaintSlot paints w into r within parent's slot so stateful Custom mounts
// match their Layout slot identity even when Paint order differs from Layout order.
func (c *Canvas) PaintSlot(parent any, slot int, w Widget, r Rect) {
	wr := canvasWorld(c)
	wr.paintSlots = append(wr.paintSlots, activeSlot{parent: parent, slot: slot})
	defer wr.popPaintSlot()
	c.Paint(w, r)
}

// PaintFocusSlot reports focus as PaintFocus does, within parent's child slot.
func (c *Canvas) PaintFocusSlot(parent any, slot int, w Widget, r Rect) bool {
	wr := canvasWorld(c)
	wr.paintSlots = append(wr.paintSlots, activeSlot{parent: parent, slot: slot})
	defer wr.popPaintSlot()
	return c.PaintFocus(w, r)
}

// Pointer returns where the mouse cursor was when this frame began, in
// logical pixels, and whether it is known. Widgets that react to hovering
// without a hit region, such as ui.Tooltip, read it in Paint. A mouse move
// paints such a widget again where it drew last, and what lies around it
// only when it draws beyond that or opens an Overlay: what it draws as the
// pointer moves belongs in what it drew before, its own Rect say.
//
// A widget that only asks whether the pointer is over something reads
// PointerIn instead, which a move repaints it for only as it crosses.
func (c *Canvas) Pointer() (Point, bool) {
	if c == nil {
		return Point{}, false
	}
	f := c.fs()
	if s := f.readPointer(); s != nil {
		s.pointer.any = true
	}
	return c.space.local(f.pointer), f.hasPointer
}

// PointerIn reports whether the mouse cursor was in r, in c's coordinates,
// when this frame began. A widget that shows hovering a part of it, a
// scrollbar thickening say, reads it in Paint, and a mouse move paints it
// again, as Pointer's readers are, but only a move into or out of r: one
// across the rest of the window leaves it, and the frame, alone.
func (c *Canvas) PointerIn(r Rect) bool {
	if c == nil {
		return false
	}
	f := c.fs()
	if s := f.readPointer(); s != nil {
		s.pointer.within(c.space, r)
	}
	return pointerTest{c.space, r}.holds(f.pointer, f.hasPointer)
}

// readPointer notes that the widget painting read the pointer, and returns
// its scope, for its bounds to be painted again as a move changes what it
// read. Read outside any widget's Paint, where nothing can be painted again
// in part, the pointer is lost, and a move paints the window whole.
func (f *frameState) readPointer() *paintScope {
	f.pointerRead = true
	if n := len(f.scopes); n > 0 {
		return &f.scopes[n-1]
	}
	f.pointerLost = true
	return nil
}

// FocusWithin reports whether the focused input region overlaps r. Containers
// use it to pause motion while a descendant (including a custom control) has
// the keyboard. Like Pointer, it reads the state at the start of the paint.
// Overlap is all it knows: a widget floating over a focused one finds focus
// within it too. PaintFocus tells the focused widget by who painted it.
func (c *Canvas) FocusWithin(r Rect) bool {
	return c != nil && !c.fs().focusBounds.Intersect(c.toWindow(r)).Empty()
}

// FocusBounds returns where the focused key region shows, in the canvas's
// coordinates, as of the start of the paint, as Pointer does the pointer;
// false when nothing has focus, or what has it is clipped or scrolled out
// of view and shows nowhere. Under a Transform it is the bounds of where
// the region lands. A list that moves the focused row with the keyboard
// finds that row by it.
func (c *Canvas) FocusBounds() (Rect, bool) {
	if c == nil {
		return Rect{}, false
	}
	fb := c.fs().focusBounds
	if fb.Empty() {
		return Rect{}, false
	}
	return c.space.localBounds(fb), true
}

// Focused returns the key handler that held focus as the paint began, or
// nil. A popup that hands focus back when it closes keeps it as it opens;
// RestoreFocus gives it back. Focus can be left on a widget that has gone,
// which FocusStale tells.
func (c *Canvas) Focused() KeyHandler {
	if c == nil {
		return nil
	}
	return c.fs().focusKey
}

// FocusStale reports whether focus, as the paint began, was held by a key
// handler that registered no region in the last frame: a widget that went
// away with nothing to move focus elsewhere, as a closed submenu's item. A
// focus trap that closes when focus leaves it for another widget asks it
// first, and takes focus back instead. It looks through the last frame's
// regions, so it is for a decision about to be made, not a question asked
// every frame.
func (c *Canvas) FocusStale() bool {
	if c == nil {
		return false
	}
	f := c.fs()
	if f.focusKey == nil {
		return false
	}
	for i := range f.prev {
		if xutil.Same(f.prev[i].key, f.focusKey) {
			return false
		}
	}
	return true
}

// RestoreFocus asks the frame to focus h, as RequestFocus does, or, when h
// has been rebuilt since it was kept, the key handler painted with the same
// HitID: the opener of a popup, focused again as the popup closes. It
// looks among the key regions painted so far this frame, so a container
// asks it after painting where h would be, and reports whether it found
// one.
func (c *Canvas) RestoreFocus(h KeyHandler) bool {
	if c == nil || h == nil {
		return false
	}
	id := idOf(h)
	for _, hit := range c.fs().hits {
		if hit.key != nil && (xutil.Same(hit.key, h) || id != nil && xutil.Same(hit.id, id)) {
			c.RequestFocus(hit.key)
			return true
		}
	}
	return false
}

// HasFocus reports whether h is the focused key handler, as of the start of
// the paint.
func (c *Canvas) HasFocus(h KeyHandler) bool {
	return c != nil && h != nil && c.fs().focusKey != nil && xutil.Same(c.fs().focusKey, h)
}

// FocusVisible reports whether focus, wherever it is, came there by the
// keyboard, as the focus ring shows.
func (c *Canvas) FocusVisible() bool { return c != nil && c.fs().focusVisible }

// PaintFocus paints w into r, as Paint does, and reports whether the focused
// key handler is one w registered. A wrapper that reacts to its child's
// focus, as a Tooltip does, asks this rather than FocusWithin, which a
// focused widget under the wrapper, or around it, satisfies as well.
func (c *Canvas) PaintFocus(w Widget, r Rect) bool {
	if c == nil {
		c.Paint(w, r)
		return false
	}
	f := c.fs()
	outer := f.focusPainted
	f.focusPainted = false
	c.Paint(w, r)
	held := f.focusPainted
	f.focusPainted = outer || held
	return held
}

// FocusVisibleWithin is FocusWithin for focus moved there with the
// keyboard, as the focus ring shows: what a tooltip opens on, since a click
// that focuses a button is no request for its tip.
func (c *Canvas) FocusVisibleWithin(r Rect) bool {
	return c.FocusWithin(r) && c.fs().focusVisible
}

// PointerPressed reports whether a pointer button is held down, as of the
// start of the paint: a tooltip closes on a press.
func (c *Canvas) PointerPressed() bool { return c != nil && c.fs().pressed }

// Overlay schedules fn to paint after the whole tree has, on the root
// Canvas, unclipped and above everything: tooltips, popups and menus go
// there. Hit regions fn registers sit on top of the tree's.
//
// An overlay paints long after its widget did, so what it describes would
// otherwise stand beside the whole tree rather than inside it. Pass the
// owner a SemanticRef gave to attach it where it belongs: a dropdown's
// option list under the combobox that opened it.
//
// An animation of the overlay's is read in a widget the overlay paints, not
// only in the one scheduling it: once a Scroll has taken that one out of view
// what it reads asks for no frame, and the overlay would stop where it was.
func (c *Canvas) Overlay(fn func(dst *Canvas), owner ...SemRef) {
	if c == nil {
		return
	}
	var under SemRef
	if len(owner) > 0 {
		under = owner[0]
	}
	// An overlay is placed in the coordinates of the widget scheduling it,
	// so under a Transform it paints through the same transform: a popup
	// opens beside its moved anchor, not where the anchor was laid out.
	if m := c.space.affine(); !m.IsIdentity() {
		inner := fn
		fn = func(dst *Canvas) { dst.Transform(m, inner) }
	}
	var pc [1]uintptr
	runtime.Callers(2, pc[:])
	f := c.fs()
	w := f.world
	if w == nil {
		w = activeWorld()
	}
	f.overlays = append(f.overlays, overlay{fn: fn, owner: under, env: envScope{w, w.envAt, w.envSet}, scope: c.scope, anchor: f.overlayAnchor(), by: pc[0]})
}

// Size returns the logical size of the window being painted, or zero for
// a Canvas that was given none.
func (c *Canvas) Size() Size {
	if c == nil {
		return Size{}
	}
	root := c.root()
	if f := c.fs(); f.logical != (Size{}) || root.Image == nil {
		return f.logical
	}
	b := root.Image.Bounds()
	return Sz(c.dp(float64(b.Dx())), c.dp(float64(b.Dy())))
}

// paintOverlays runs the overlays queued this frame, including ones they
// queue themselves, and clears the queue.
//
// The regions an overlay registers start a tree of their own: a popup is
// inside no region, whatever widget scheduled it.
func (c *Canvas) paintOverlays() {
	f := c.fs()
	f.overlaid = f.overlaid || len(f.overlays) > 0
	clock := f.clock
	if clock == nil {
		clock = &activeWorld().frame
	}
	saved := f.cur
	for i := 0; i < len(f.overlays); i++ {
		o := f.overlays[i]
		f.cur = regionCursor{}
		blurred := f.blurred
		f.blurred = Rect{}
		drawn := f.paintOverlay(c, o, clock)
		f.shown = append(f.shown, shownOverlay{anchor: o.anchor, drawn: drawn, blurred: f.blurred, by: o.by})
		f.blurred = blurred
	}
	f.cur = saved
	clear(f.overlays)
	f.overlays = f.overlays[:0]
}

// same reports whether o and q were queued by the same call for the same
// widget, as each region a frame paints in part queues them again.
func (o overlay) same(q overlay) bool { return o.anchor == q.anchor && o.by == q.by }

// shown reports whether o is s queued again.
func (o overlay) shown(s shownOverlay) bool { return s.queued(o) }

// paintOverlay paints o in the Env it was scheduled in, so that a popup's
// content reads with CurrentEnv the Env of the subtree that opened it, and
// returns where in the window it drew. An overlay o queues is anchored as
// o is.
func (f *frameState) paintOverlay(c *Canvas, o overlay, clock *frameClock) Rect {
	defer o.env.enter().leave()
	prevScope := c.scope
	c.scope = o.scope
	defer func() { c.scope = prevScope }()
	f.openOverlay(clock)
	was := f.anchoring
	f.anchoring = o.anchor
	c.scoped(o.owner, o.fn)
	f.anchoring = was
	return f.closeOverlay(clock)
}

// Adopter is a handler that can take over from the handler that held the
// same region in the previous frame: the one with the same ID, or else the
// one at the same Rect. When a rebuild replaces a widget, the new one is
// handed the old one as it registers its region, so hover, press, caret or
// an animation in flight carry across the rebuild instead of resetting.
// prev is the previous PointerHandler or KeyHandler; check its type and
// copy what applies.
type Adopter interface {
	Adopt(prev any)
}

// Identified is a handler with an identity of its own. A region it
// registers is matched to last frame's by that ID before its Rect, so a
// widget that is rebuilt and moved in the same frame keeps its state, and
// an unrelated widget painted where it was does not take it.
type Identified interface {
	HitID() any
}

func idOf(h any) any {
	if i, ok := h.(Identified); ok {
		return i.HitID()
	}
	return nil
}

// Env returns the active paint-time Env for the subtree or overlay currently
// painting onto c, without subscribing any reactive computation.
func (c *Canvas) Env() Env {
	if c != nil {
		if w := c.fs().world; w != nil {
			if w.envSet {
				return w.envAt
			}
			return reactive.Peek(w.environment())
		}
	}
	return reactive.Untrack(currentEnv)
}

// Scale is the number of Image pixels per logical pixel: the monitor's device
// scale factor on a HiDPI screen, 1 elsewhere, and 1 for a canvas that was
// never given one. Layout and Rects are in logical pixels; anything drawn on
// Image must be scaled by it. FillRect, Geo and Px do that; text scales its
// face size instead.
func (c *Canvas) Scale() float64 {
	if c == nil || c.scale == 0 {
		return 1
	}
	return c.scale
}

// px and dp convert a length between logical and Image pixels. Every
// conversion in the framework goes through this pair.
func (c *Canvas) px(v float64) float64 { return v * c.Scale() }
func (c *Canvas) dp(v float64) float64 { return v / c.Scale() }

// Px converts a logical length or coordinate to Image pixels.
func (c *Canvas) Px(v float64) float32 { return float32(c.px(v)) }

// Geo returns the transform that maps a widget's own logical coordinates,
// with its origin at, onto Image pixels, for drawing on Image with ggfx
// directly. DrawImage does this itself.
func (c *Canvas) Geo(at Point) ggfx.GeoM {
	var g ggfx.GeoM
	s := c.Scale()
	g.Scale(s, s)
	g.Translate(c.px(at.X), c.px(at.Y))
	return g
}

// physical returns the Image pixels r covers, rounded outwards.
func (c *Canvas) physical(r Rect) image.Rectangle {
	if !(r.Size.W > 0) || !(r.Size.H > 0) {
		return image.Rectangle{}
	}
	x0, y0 := c.px(r.Origin.X), c.px(r.Origin.Y)
	x1, y1 := c.px(r.Origin.X+r.Size.W), c.px(r.Origin.Y+r.Size.H)
	if !isFinite(x0) || !isFinite(y0) || !isFinite(x1) || !isFinite(y1) {
		return image.Rectangle{}
	}
	return image.Rect(
		int(math.Floor(x0)), int(math.Floor(y0)),
		int(math.Ceil(x1)), int(math.Ceil(y1)),
	)
}

// Clip returns a Canvas that draws only inside r and registers hit regions
// only where they overlap r. Coordinates are unchanged, and clips nest.
// The Canvas is the frame's: it is handed out again in a later frame, so
// a widget keeps none past its Paint or the overlays the frame paints.
func (c *Canvas) Clip(r Rect) *Canvas {
	if c == nil {
		return nil
	}
	return c.clipInto(c.fs().takeCanvas(), r)
}

// takeCanvas hands out a Canvas of the frame's, made once and handed out
// again from the next paint on.
func (f *canvasPool) takeCanvas() *Canvas {
	var child *Canvas
	if f.canvasIdx < len(f.canvases) {
		child = f.canvases[f.canvasIdx]
	} else {
		child = new(Canvas)
		f.canvases = append(f.canvases, child)
	}
	f.canvasIdx++
	return child
}

// Enclose paints fn with v as what encloses what fn paints: a widget
// painted inside finds v with Enclosing, as a context menu inside another
// finds the other.
func (c *Canvas) Enclose(v any, fn func()) {
	if c == nil {
		fn()
		return
	}
	prev := c.enclosing
	c.enclosing = v
	defer func() { c.enclosing = prev }()
	fn()
}

// TakesInput reports whether the hit regions registered through c take
// input: not on an Inert Canvas, nor in a frame painted over the last one
// in part, whose regions stay the last whole frame's.
func (c *Canvas) TakesInput() bool { return c != nil && !c.inert }

// Enclosing is what the nearest Enclose around this paint set, or nil.
func (c *Canvas) Enclosing() any {
	if c == nil {
		return nil
	}
	return c.enclosing
}

// Visible is the part of r this Canvas draws in: r within its clip.
func (c *Canvas) Visible(r Rect) Rect {
	if c != nil && c.clipped {
		return r.Intersect(c.clip)
	}
	return r
}

// ClipBounds returns the Rect this Canvas draws within, in its
// coordinates, and false when nothing clips it. Visible cuts a Rect to it;
// a widget asks it of a point, as whether the focus or the pointer is over
// the part of it that shows rather than a part scrolled out of view.
func (c *Canvas) ClipBounds() (Rect, bool) {
	if c == nil || !c.clipped {
		return Rect{}, false
	}
	return c.clip, true
}

// ClipReusing is Clip made in reuse, a Canvas the caller keeps from frame
// to frame, for a widget that clips each time it paints: a row of a long
// list clipping its content would otherwise make a Canvas a row a frame.
// What was painted through reuse before is let go, so nothing a widget
// painted may keep reuse past its frame.
func (c *Canvas) ClipReusing(reuse *Canvas, r Rect) *Canvas {
	if c == nil {
		return nil
	}
	return c.clipInto(reuse, r)
}

// clipInto makes child the Clip of c to r.
func (c *Canvas) clipInto(child *Canvas, r Rect) *Canvas {
	*child = Canvas{
		parent: c, frameState: c.fs(),
		clip: r, clipped: true,
		layoutClip: r, hasLayoutClip: true,
		scale: c.scale, inert: c.inert, explicitInert: c.explicitInert,
		invisible: c.invisible, corner: c.corner, cornerSet: c.cornerSet,
		scope: c.scope, group: c.group, space: c.space, enclosing: c.enclosing, window: c.window,
		clear: c.clear, fade: c.fade,
	}
	if c.clipped {
		child.clip = c.clip.Intersect(r)
	}
	if c.hasLayoutClip {
		child.layoutClip = c.layoutClip.Intersect(r)
	}
	if c.Image != nil {
		b := c.Image.Bounds()
		px := c.physical(child.clip).Intersect(b)
		if px == b || (px.Empty() && b.Empty()) {
			child.Image = c.Image
		} else {
			sub := c.Image.RecyclableSubImage(px)
			f := c.fs()
			f.subImages = append(f.subImages, sub)
			child.Image = sub
		}
	}
	return child
}

// clipDamage returns a synthetic clipped, inert Canvas for paintDamage without
// polluting layoutClip or explicitInert. It draws in every pixel r reaches,
// all of which the background is filled in: cut to r itself, a clip within
// it that starts further into the last pixel would draw nothing there.
func (c *Canvas) clipDamage(r Rect) *Canvas {
	child := c.Clip(r)
	if child == nil {
		return nil
	}
	child.clip = c.logicalOf(c.physical(child.clip))
	child.layoutClip, child.hasLayoutClip = c.layoutClip, c.hasLayoutClip
	child.inert = true
	return child
}

// enclosingLayoutClip returns the intersection of real layout clips enclosing c
// (ignoring paintDamage's transient damage clip canvas), in c's current
// coordinate space, and false when no layout clip encloses c in this space.
func (c *Canvas) enclosingLayoutClip() (Rect, bool) {
	if c == nil || !c.hasLayoutClip {
		return Rect{}, false
	}
	return c.layoutClip, true
}

// hiddenByLayoutClip reports whether r (in c's local coordinate space) is
// wholly excluded by any enclosing real layout clip across c and any outer
// transformed spaces. A zero-size Rect (e.g. an overlay host) is never hidden.
func (c *Canvas) hiddenByLayoutClip(r Rect) bool {
	if r.Empty() {
		return false
	}
	if c.space == nil {
		return c.hasLayoutClip && r.Intersect(c.layoutClip).Empty()
	}
	cur := r
	if c.hasLayoutClip {
		cur = cur.Intersect(c.layoutClip)
		if cur.Empty() {
			return true
		}
	}
	for s := c.space; s != nil; s = s.parent {
		cur = s.toParent.Bounds(cur)
		if s.hasOuterLayout {
			cur = cur.Intersect(s.outerLayout)
			if cur.Empty() {
				return true
			}
		}
	}
	return false
}

// layoutVisibleWindow returns r transformed to window coordinates and cut to
// all enclosing real layout clips (ignoring paintDamage's transient clip).
func (c *Canvas) layoutVisibleWindow(r Rect) Rect {
	if c.hasLayoutClip {
		r = r.Intersect(c.layoutClip)
	}
	if c.space != nil {
		return c.space.layoutWindow(r)
	}
	return r
}

// add records a hit region, trimmed to the clip, on the root Canvas. A
// region registered at the same Rect as the previous one is merged into it,
// so Pointer(Focus(w)) or a widget that calls HitPointer and HitKey for the
// same Rect is one region with both handlers.
func (c *Canvas) add(h hitRegion) { c.addRegion(&h, nil) }

// addWithin is add for a region that may have a within handler: one
// registered with HitWithin, whose handler is kept beside the list.
func (c *Canvas) addWithin(h hitRegion, within any) { c.addRegion(&h, within) }

// addRegion is the pointer-passing core of add and addWithin. It returns the
// region's index in hits (or -1 if dropped/inert) and whether it merged into
// the previous region.
func (c *Canvas) addRegion(h *hitRegion, within any) (idx int, merged bool) {
	if c == nil || c.explicitInert {
		return -1, false
	}
	// A damage pass reuses the last whole frame's hit regions. PaintFocus
	// must still see its focused child without registering it again.
	if c.inert {
		if c.HasFocus(h.key) {
			c.fs().focusPainted = true
		}
		return -1, false
	}
	h.within = within != nil
	h.full = h.rect
	if !c.trimToClip(h) {
		return -1, false
	}
	if c.space != nil && !c.space.placeRegion(h) {
		return -1, false
	}
	f := c.fs()
	f.adopt(h)
	f.claimKeyFocus(h)
	if h.key != nil {
		f.keys = append(f.keys, h.key)
	}
	nBefore := len(f.hits)
	i := f.mergeOrAppend(h)
	merged = len(f.hits) == nBefore
	f.cur.at = int32(i + 1)
	if within != nil {
		// In the order of the regions: one merged into is the last.
		f.withins = append(f.withins, withinEntry{at: int32(i), h: within})
	}
	f.note(&f.hits[i], i)
	return i, merged
}

// trimToClip cuts a region's rect and reach to the Canvas's clip. It
// reports whether the region stays registered: one clipped away entirely
// is dropped, unless it carries a key, which keeps its origin with no
// area, so Tab can reach it and Reveal can scroll it into view.
func (c *Canvas) trimToClip(h *hitRegion) bool {
	if !c.clipped {
		return true
	}
	h.rect = h.rect.Intersect(c.clip)
	if h.rect.Empty() {
		if h.key == nil {
			return false
		}
		h.rect = Rect{Origin: h.full.Origin}
	}
	// A reach is cut as the Rect is, and goes with it: a control
	// scrolled out of a list is not hit through the list's edge.
	if h.reach = h.reach.Intersect(c.clip); h.reach.Empty() || h.rect.Empty() {
		h.reach = Rect{}
	}
	return true
}

// claimKeyFocus settles what a key region means for the frame's focus: a
// region carrying the focused handler marks the focus as painted, and one
// registered while a Focus waits to claim it turns the wait into the
// focus request, which moves focus to the region's handler.
func (f *frameState) claimKeyFocus(h *hitRegion) {
	if h.key == nil {
		return
	}
	if f.focusKey != nil && xutil.Same(h.key, f.focusKey) {
		f.focusPainted = true
	}
	if f.focusClaim != nil {
		if !f.focusRequestFromPaint {
			f.savedFocusRequest = f.focusRequest
			f.focusRequestFromPaint = true
		}
		f.focusRequest, f.focusClaim = h.key, nil
	}
}

// mergeOrAppend registers h on the frame's hit list: a region at the same
// Rect as the previous one is merged into it, so a widget that calls
// HitPointer and HitKey for the same Rect is one region with both
// handlers; otherwise h becomes a new node parented under what encloses
// it. It returns the index of the region h landed in.
func (f *frameState) mergeOrAppend(h *hitRegion) int {
	i := len(f.hits)
	if i > 0 && f.hits[i-1].mergePtr(h) {
		// One node: what the widget paints next is inside the merged
		// region, which stays where it was in the tree.
		return i - 1
	}
	h.parent = f.parentFor(h)
	f.hits = append(f.hits, *h)
	return i
}

// isPointerHandler reports whether h has reflect.Pointer kind.
func isPointerHandler(h any) bool {
	return h != nil && reflect.TypeOf(h).Kind() == reflect.Pointer
}

// fastHashableID is an inlineable fast path over isHashable for common ID types.
func fastHashableID(id any) bool {
	switch id.(type) {
	case int, string, uint, int64, uint64, int32, uint32, uintptr, bool:
		return true
	}
	return isHashable(id)
}

// heldNearbyPointer reports whether p, a known pointer-kind PointerHandler,
// already held last frame's region at idx or idx-1 (the expected slot before
// append or merge on an unchanged frame). If true, indexPrev would record p in
// prevHandler, so adopt would never hand off to p.
func (f *frameState) heldNearbyPointer(p PointerHandler, idx int) bool {
	if idx < len(f.prev) {
		q := &f.prev[idx]
		if q.pointer == p || (q.key != nil && any(q.key) == any(p)) {
			return true
		}
	}
	if idx > 0 && idx-1 < len(f.prev) {
		q := &f.prev[idx-1]
		if q.pointer == p || (q.key != nil && any(q.key) == any(p)) {
			return true
		}
	}
	return false
}

// heldNearbyKey is heldNearby specialized for a known pointer-kind KeyHandler.
func (f *frameState) heldNearbyKey(k KeyHandler, idx int) bool {
	if idx < len(f.prev) {
		q := &f.prev[idx]
		if q.key == k || (q.pointer != nil && any(q.pointer) == any(k)) {
			return true
		}
	}
	if idx > 0 && idx-1 < len(f.prev) {
		q := &f.prev[idx-1]
		if q.key == k || (q.pointer != nil && any(q.pointer) == any(k)) {
			return true
		}
	}
	return false
}

// adopt hands h's new handlers the ones that held the same region last
// frame: by ID when h has one, else by Rect.
func (f *frameState) adopt(h *hitRegion) {
	if len(f.prev) == 0 {
		return
	}
	var pointer Adopter
	var adoptsPointer bool
	if h.pointer != nil {
		pointer, adoptsPointer = h.pointer.(Adopter)
	}
	idx := len(f.hits)
	if adoptsPointer {
		ptrAny := any(h.pointer)
		if reflect.TypeOf(ptrAny).Kind() == reflect.Pointer {
			// Hot fast path (valid both before and after indexPrev): a
			// pointer-kind handler still at f.prev[idx] definitely held a
			// region last frame, so heldLastFrame is guaranteed true and adopt
			// must not hand off to it.
			if idx < len(f.prev) {
				if f.prev[idx].pointer == h.pointer && (h.key == nil || any(h.key) == ptrAny) {
					return
				}
			}
			f.adoptPointer(h, pointer, ptrAny, idx)
			return
		}
	}
	f.adoptSlow(h, pointer, adoptsPointer, idx)
}

func (f *frameState) adoptPointer(h *hitRegion, pointer Adopter, ptrAny any, idx int) {
	sameKeyAsPtr := h.key != nil && any(h.key) == ptrAny
	var key Adopter
	var adoptsKey bool
	if !sameKeyAsPtr && h.key != nil {
		key, adoptsKey = h.key.(Adopter)
	}
	keyIsPtr := adoptsKey && isPointerHandler(h.key)

	ptrHeld := idx < len(f.prev) && f.prev[idx].pointer == h.pointer
	if !ptrHeld && !f.prevIndexed {
		ptrHeld = f.heldNearbyPointer(h.pointer, idx)
	}
	needPtr := !ptrHeld
	needKey := adoptsKey
	if needKey && keyIsPtr {
		if idx < len(f.prev) && f.prev[idx].key == h.key {
			needKey = false
		} else if !f.prevIndexed && f.heldNearbyKey(h.key, idx) {
			needKey = false
		}
	}
	if !needPtr && !needKey {
		return
	}
	old := f.lastFrame(h)
	if old == nil {
		return
	}
	// A handler that held a region last frame is the widget it was, not one
	// rebuilt in another's place, wherever it is now and whatever else held
	// this Rect: a scroll and the scroll inside it are clipped to one
	// viewport, and the outer must not take the inner's offset for its own.
	if needPtr && old.pointer != nil && old.pointer != h.pointer && !f.heldLastFrame(ptrAny) {
		pointer.Adopt(old.pointer)
	}
	if needKey && old.key != nil {
		if keyIsPtr {
			if old.key != h.key && !f.heldLastFrame(h.key) {
				key.Adopt(old.key)
			}
		} else if !xutil.Same(old.key, h.key) {
			// h.pointer is reflect.Pointer while h.key is not, so h.key != h.pointer.
			key.Adopt(old.key)
		}
	}
}

func (f *frameState) adoptSlow(h *hitRegion, pointer Adopter, adoptsPointer bool, idx int) {
	var key Adopter
	var adoptsKey bool
	if h.key != nil {
		key, adoptsKey = h.key.(Adopter)
	}
	if !adoptsPointer && !adoptsKey {
		return
	}
	keyIsPtr := adoptsKey && isPointerHandler(h.key)
	sameKeyAsPtr := false
	needKey := adoptsKey
	if adoptsKey {
		if h.pointer != nil {
			if keyIsPtr {
				sameKeyAsPtr = any(h.key) == any(h.pointer)
			} else {
				sameKeyAsPtr = xutil.Same(h.key, h.pointer)
			}
		}
		if sameKeyAsPtr {
			needKey = false
		} else if keyIsPtr {
			if (idx < len(f.prev) && f.prev[idx].key == h.key) ||
				(idx > 0 && idx-1 < len(f.prev) && f.prev[idx-1].key == h.key) ||
				(!f.prevIndexed && f.heldNearbyKey(h.key, idx)) {
				needKey = false
			}
		}
	}
	if !adoptsPointer && !needKey {
		return
	}
	old := f.lastFrame(h)
	if old == nil {
		return
	}
	if adoptsPointer && old.pointer != nil && !xutil.Same(old.pointer, h.pointer) {
		// h.pointer is not reflect.Pointer (otherwise adopt took adoptPointer),
		// so it is never in prevHandler and heldLastFrame would be false.
		pointer.Adopt(old.pointer)
	}
	if needKey && old.key != nil && !sameKeyAsPtr {
		if keyIsPtr {
			if old.key != h.key && !f.heldLastFrame(h.key) {
				key.Adopt(old.key)
			}
		} else if !xutil.Same(old.key, h.key) && !xutil.Same(h.key, h.pointer) {
			key.Adopt(old.key)
		}
	}
}

// heldLastFrame reports whether handler, a pointer, was a handler of one
// of last frame's regions. One of another kind is not looked for.
func (f *frameState) heldLastFrame(handler any) bool { return f.prevHandler[handler] }

// lastFrame finds the region h takes over from: the one with the same ID,
// or, when h has none, the one that held the same Rect. Where two match,
// the one painted last wins, as it is the one on top.
//
// An ID the language cannot compare, which Interactive.SetKey accepts, matches
// nothing rather than bringing the process down.
func (f *frameState) lastFrame(h *hitRegion) *hitRegion {
	if !f.prevIndexed {
		f.indexPrev()
	}
	idx := len(f.hits)
	if h.id != nil {
		if !fastHashableID(h.id) {
			return nil
		}
		if !f.prevHasDupID {
			if idx < len(f.prev) {
				if p := &f.prev[idx]; p.id != nil && p.id == h.id {
					return p
				}
			}
			if idx > 0 && idx-1 < len(f.prev) {
				if p := &f.prev[idx-1]; p.id != nil && p.id == h.id {
					return p
				}
			}
		}
		if i, ok := f.prevByID[h.id]; ok {
			return &f.prev[i]
		}
		return nil
	}
	if !f.prevHasDupRect {
		if idx < len(f.prev) {
			if p := &f.prev[idx]; p.id == nil && p.rect == h.rect {
				return p
			}
		}
		if idx > 0 && idx-1 < len(f.prev) {
			if p := &f.prev[idx-1]; p.id == nil && p.rect == h.rect {
				return p
			}
		}
	}
	if i, ok := f.prevByRect[h.rect]; ok {
		return &f.prev[i]
	}
	return nil
}

// indexPrev records where each of last frame's regions is. Walking forward
// leaves the last of any duplicates in the map, which is the one a scan
// backwards from the end would have stopped at.
func (f *frameState) indexPrev() {
	f.prevIndexed = true
	f.prevHasDupID = false
	f.prevHasDupRect = false
	prev := f.prev
	prevHandler := f.prevHandler
	prevByID := f.prevByID
	prevByRect := f.prevByRect
	for i := range prev {
		p := &prev[i]
		var ptrAny any
		if p.pointer != nil {
			ptrAny = p.pointer
			if reflect.TypeOf(ptrAny).Kind() == reflect.Pointer {
				if prevHandler == nil {
					prevHandler = make(map[any]bool, len(prev))
					f.prevHandler = prevHandler
				}
				prevHandler[ptrAny] = true
			} else {
				ptrAny = nil
			}
		}
		if p.key != nil {
			keyAny := any(p.key)
			if !(ptrAny != nil && keyAny == ptrAny) && reflect.TypeOf(keyAny).Kind() == reflect.Pointer {
				if prevHandler == nil {
					prevHandler = make(map[any]bool, len(prev))
					f.prevHandler = prevHandler
				}
				prevHandler[keyAny] = true
			}
		}
		switch {
		case p.id == nil:
			if prevByRect == nil {
				prevByRect = make(map[Rect]int, len(prev))
				f.prevByRect = prevByRect
			}
			n := len(prevByRect)
			prevByRect[p.rect] = i
			if len(prevByRect) == n {
				f.prevHasDupRect = true
			}
		case fastHashableID(p.id):
			if prevByID == nil {
				prevByID = make(map[any]int, len(prev))
				f.prevByID = prevByID
			}
			n := len(prevByID)
			prevByID[p.id] = i
			if len(prevByID) == n {
				f.prevHasDupID = true
			}
		}
	}
}

// Group paints fn with every hit region it registers marked as belonging
// to g, so that GroupBusy can tell, frames later, whether g holds the focus
// or a pointer capture. A list that keeps rows built off screen paints each
// row in a group of its own and keeps the busy ones when it lets the rest
// go: a row scrolled away mid-drag, or with focus in its text field, is not
// disposed under the user. g is compared as a map key, so it is a pointer,
// as a row's own state is, or another comparable value, and never nil.
// Groups do not nest: the innermost Group marks the regions painted in it.
func (c *Canvas) Group(g any, fn func()) {
	if c == nil {
		fn()
		return
	}
	prev := c.group
	c.group = g
	defer func() { c.group = prev }()
	fn()
}

// Grouped is the group that the innermost Group around this paint marks
// the hit regions registered now with, or nil outside every Group: it is
// to Group what Enclosing is to Enclose. A row reads it to learn the group
// its list paints it in, which is what GroupBusy is asked of.
func (c *Canvas) Grouped() any {
	if c == nil {
		return nil
	}
	return c.group
}

// GroupBusy reports whether a region painted in group g, through
// Canvas.Group, holds the focus, a pointer button's press or a touch the
// user is dragging. It answers as of the last input the frame loop running
// on this goroutine dispatched, and so holds from then through the layout
// and the paint that follow, which is where a list asks it before letting
// a row go. Outside every frame loop, and for a nil or uncomparable g, it
// is false.
func GroupBusy(g any) bool {
	return g != nil && isHashable(g) && activeWorld().busy[g]
}

// HitPointer registers r as a region that receives pointer events. Regions
// painted later sit on top of earlier ones, so a container registers itself
// before painting its children.
func (c *Canvas) HitPointer(r Rect, h PointerHandler) {
	reg := hitRegion{pointer: h}
	c.fillRegion(&reg, r, h)
	c.addRegion(&reg, nil)
}

// HitWithin registers r as a region that is told of what goes on inside
// it: at r, where nothing painted over it by another widget takes the
// event, and in every region painted inside it, wherever that shows. It
// takes no input by itself. h implements any of PointerWithinHandler,
// FocusWithinHandler and KeyWithinHandler. A region is inside another when
// the widget that registered it was painted, through any number of widgets,
// by the one that registered the other, so a container calls HitWithin
// before it paints its children. A region it registers at the Rect of the
// one before, as HitPointer for the same handler, is one region with it.
func (c *Canvas) HitWithin(r Rect, h any) {
	if h == nil {
		return
	}
	var reg hitRegion
	c.fillRegion(&reg, r, h)
	c.addRegion(&reg, h)
}

// HitKey registers r as a region that receives keyboard events while focused.
func (c *Canvas) HitKey(r Rect, h KeyHandler) {
	reg := hitRegion{key: h}
	c.fillRegion(&reg, r, h)
	c.addRegion(&reg, nil)
}

// fillRegion fills in what every registration shares: the Rect, the handler's
// identity and semantics, and the focus scope.
func (c *Canvas) fillRegion(reg *hitRegion, r Rect, h any) {
	reg.rect, reg.id = r, idOf(h)
	if c != nil {
		reg.scope, reg.group = c.scope, c.group
	}
	if s, ok := h.(Semantic); ok {
		reg.role, reg.label = s.Semantics()
	}
}

// region fills in what every registration shares: the Rect, the handler's
// identity and semantics, and the focus scope.
func (c *Canvas) region(r Rect, h any, reg hitRegion) hitRegion {
	c.fillRegion(&reg, r, h)
	return reg
}

// HitCursor asks for the mouse cursor to take shape while it is over r.
// The topmost region under the pointer that asks decides, so one that
// asks for CursorShapeDefault shows the arrow over a region beneath it
// that asks for another shape: a panel floating over a text field, or a
// button inside one.
func (c *Canvas) HitCursor(r Rect, shape CursorShape) {
	reg := hitRegion{cursor: shape, shaped: true}
	c.fillRegion(&reg, r, nil)
	c.addRegion(&reg, nil)
}

// RequestFocus asks the frame to focus a painted, enabled key handler. Composite
// controls use it after navigation or validation. Requests for absent controls
// are ignored; normal focus trapping still applies.
func (c *Canvas) RequestFocus(h KeyHandler) {
	if c != nil && !c.inert {
		f := c.fs()
		if !f.focusRequestFromPaint {
			f.savedFocusRequest = f.focusRequest
			f.focusRequestFromPaint = true
		}
		f.focusRequest = h
	}
}

// RequestReveal asks every Scroll around r to move the least it must to show
// it, as moving focus there with the keyboard would, without moving focus:
// a list whose arrow keys a parent handles keeps its selection in view.
// It takes effect once, after this paint; ask again only when the target
// changes, or the user can no longer scroll away from it.
func (c *Canvas) RequestReveal(r Rect) {
	if c != nil && !c.inert {
		f := c.fs()
		f.revealRequests = append(f.revealRequests, c.toWindow(r))
	}
}

// ReportCaret records where the focused text editor's caret shows in this
// frame, in c's coordinates, so the native input method positions its
// candidate and indicator windows there and hides them when the caret is
// clipped or covered by something painted over it. Call it at the end of
// painting the focused editor, after its own selection and caret fills.
func (c *Canvas) ReportCaret(r Rect) {
	if c == nil || c.inert {
		return
	}
	f := c.fs()
	f.caretReported = true
	if c.invisible || r.Empty() {
		f.caretRect = Rect{}
		f.caretOccluded = true
		return
	}
	win := c.visibleWindowRect(r)
	f.caretRect = win
	f.caretOccluded = win.Empty()
}

// CaretRect returns the focused text editor's visible caret rectangle
// reported so far in this paint pass, in c's coordinates, and whether it
// is visible (reported, non-empty, and not clipped or covered by anything
// painted over it). A wrapper that paints an editor can call CaretRect
// after painting it to place an overlay such as a completion list at the
// caret.
func (c *Canvas) CaretRect() (Rect, bool) {
	if c == nil {
		return Rect{}, false
	}
	f := c.fs()
	if !f.caretReported || f.caretOccluded || f.caretRect.Empty() {
		return Rect{}, false
	}
	return c.space.localBounds(f.caretRect), true
}

// visibleWindowRect returns the part of r visible through c's clip, any
// enclosing Transforms and outer clips, and the window's logical viewport.
func (c *Canvas) visibleWindowRect(r Rect) Rect {
	if c == nil {
		return Rect{}
	}
	r = c.Visible(r)
	if r.Empty() {
		return Rect{}
	}
	if c.space != nil {
		r = c.space.window(r, false)
	}
	if sz := c.fs().logical; sz.W > 0 && sz.H > 0 {
		r = r.Intersect(Rect{Size: sz})
	}
	return r
}

// needsCover reports whether any caret, active NativeLoop watch, or native
// view slot in this paint pass requires occlusion tracking from noteCover.
func (c *Canvas) needsCover() bool {
	if c == nil || c.invisible {
		return false
	}
	f := c.fs()
	return (f.caretReported && !f.caretOccluded) || f.activeLoops > 0 || len(f.nativeSlots) > 0
}

// noteCover marks the frame's reported caret occluded and any registered
// noteCover marks the frame's reported caret occluded, active compositor
// motion watches covered, and native view slots occluded if a visible fill,
// image, gradient or backdrop blur painted over them overlaps their window
// rect.
func (c *Canvas) noteCover(r Rect, col color.Color) {
	if c == nil || c.invisible || r.Empty() {
		return
	}
	f := c.fs()
	needCaret := f.caretReported && !f.caretOccluded
	needLoops := f.activeLoops > 0
	needNative := len(f.nativeSlots) > 0
	if !needCaret && !needLoops && !needNative {
		return
	}
	if col != nil && isZeroAlpha(col) {
		return
	}
	win := c.visibleWindowRect(r)
	if win.Empty() {
		return
	}
	if needCaret && win.Overlaps(f.caretRect) {
		f.caretOccluded = true
	}
	if !needLoops && !needNative {
		return
	}
	dm := f.tileMask(win)
	if needLoops {
		markLoopCover(f, win, dm)
	}
	if needNative {
		if f.nativeTileMask == 0 {
			for i := range f.nativeSlots {
				f.nativeTileMask |= f.tileMask(f.nativeSlots[i].clip)
			}
		}
		if dm&f.nativeTileMask == 0 {
			return
		}
		var wr image.Rectangle
		wrReady := false
		for i := range f.nativeSlots {
			sl := &f.nativeSlots[i]
			if sl.fullyOccluded || !win.Overlaps(sl.clip) {
				continue
			}
			if !wrReady {
				wr = rectToImageRect(win)
				wrReady = true
				if wr.Empty() {
					return
				}
			}
			covered := false
			for _, occ := range sl.occluders {
				if wr.In(occ) {
					covered = true
					break
				}
			}
			if covered {
				continue
			}
			if clipImg := rectToImageRect(sl.clip); !clipImg.Empty() && clipImg.In(wr) {
				sl.occluders = append(sl.occluders[:0], wr)
				sl.fullyOccluded = true
				continue
			}
			sl.occluders = append(sl.occluders, wr)
		}
	}
}

func markLoopCover(f *frameState, win Rect, dm uint64) {
	if f.loopTileMask == 0 {
		for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
			lw := &f.loopWatches[i]
			if lw.armed && !lw.covered {
				lw.tileMask = f.tileMask(lw.rect)
				f.loopTileMask |= lw.tileMask
			}
		}
	}
	if dm&f.loopTileMask == 0 {
		return
	}
	for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
		lw := &f.loopWatches[i]
		if lw.armed && !lw.covered && (lw.tileMask == 0 || dm&lw.tileMask != 0) && win.Overlaps(lw.rect) {
			lw.covered = true
			f.activeLoops--
			if f.activeLoops == 0 {
				f.loopTileMask = 0
				break
			}
		}
	}
}

// NoteLoopCover marks any active compositor-offloaded motion layer whose
// bounds overlap r (in c's logical coordinates) as covered so it falls back
// below subsequent text, lines, or strokes instead of bleeding above them.
// Unlike fill occlusion, it does not subtract from OS pass-through regions of
// native underlays or hide text carets. Passing a zero-alpha col is a no-op;
// a nil col is treated as visible.
func (c *Canvas) NoteLoopCover(r Rect, col color.Color) {
	c.noteLoopCover(r, col)
}

func (c *Canvas) noteLoopCover(r Rect, col color.Color) {
	if c == nil || c.invisible || r.Empty() {
		return
	}
	f := c.fs()
	if f.activeLoops == 0 {
		return
	}
	if col != nil && isZeroAlpha(col) {
		return
	}
	win := c.visibleWindowRect(r)
	if win.Empty() {
		return
	}
	markLoopCover(f, win, f.tileMask(win))
}

// noteLoopCoverStrokeRect marks active motion layers overlapped by the four
// w-thick perimeter strips of r and any rounded corner arcs of k whose radius
// exceeds w, without treating the hollow interior as covering (so a border
// drawn around a spinner does not demote it).
func (c *Canvas) noteLoopCoverStrokeRect(r Rect, k Corners, w float64, col color.Color) {
	if c == nil || c.invisible || r.Empty() || !(w > 0) || c.fs().activeLoops == 0 {
		return
	}
	if col != nil && isZeroAlpha(col) {
		return
	}
	c.noteLoopCover(Rct(r.Origin, Sz(r.Size.W, w)), nil)
	c.noteLoopCover(Rct(Pt(r.Origin.X, r.Origin.Y+r.Size.H-w), Sz(r.Size.W, w)), nil)
	if innerH := r.Size.H - 2*w; innerH > 0 {
		c.noteLoopCover(Rct(Pt(r.Origin.X, r.Origin.Y+w), Sz(w, innerH)), nil)
		c.noteLoopCover(Rct(Pt(r.Origin.X+r.Size.W-w, r.Origin.Y+w), Sz(w, innerH)), nil)
	}
	if k.IsZero() || c.fs().activeLoops == 0 {
		return
	}
	norm := func(v float64) float64 {
		if !(v > 0) || !isFinite(v) {
			return 0
		}
		return v
	}
	tl, tr, br, bl := norm(k.TopLeft), norm(k.TopRight), norm(k.BottomRight), norm(k.BottomLeft)
	scale := 1.0
	if s := tl + tr; s > r.Size.W {
		scale = min(scale, r.Size.W/s)
	}
	if s := bl + br; s > r.Size.W {
		scale = min(scale, r.Size.W/s)
	}
	if s := tl + bl; s > r.Size.H {
		scale = min(scale, r.Size.H/s)
	}
	if s := tr + br; s > r.Size.H {
		scale = min(scale, r.Size.H/s)
	}
	tl, tr, br, bl = tl*scale, tr*scale, br*scale, bl*scale

	x0, y0 := r.Origin.X, r.Origin.Y
	x1, y1 := x0+r.Size.W, y0+r.Size.H
	corners := [4]struct {
		rad    float64
		quad   Rect
		center Point
	}{
		{tl, Rct(Pt(x0, y0), Sz(tl, tl)), Pt(x0+tl, y0+tl)},
		{tr, Rct(Pt(x1-tr, y0), Sz(tr, tr)), Pt(x1-tr, y0+tr)},
		{br, Rct(Pt(x1-br, y1-br), Sz(br, br)), Pt(x1-br, y1-br)},
		{bl, Rct(Pt(x0, y1-bl), Sz(bl, bl)), Pt(x0+bl, y1-bl)},
	}
	for _, corner := range corners {
		if corner.rad > w {
			c.noteLoopCoverCornerArc(corner.quad, corner.center, corner.rad, w)
			if c.fs().activeLoops == 0 {
				return
			}
		}
	}
}

// noteLoopCoverCornerArc marks active motion layers whose intersection with
// corner quadrant quad extends past the inner arc of radius (radius - w)
// centered at center. All ggui CornerShape curves have exponent >= 2, so the
// circular inner arc lies wholly inside the stroke's inner boundary.
func (c *Canvas) noteLoopCoverCornerArc(quad Rect, center Point, radius, w float64) {
	f := c.fs()
	if f.activeLoops == 0 || quad.Empty() {
		return
	}
	win := c.visibleWindowRect(quad)
	if win.Empty() {
		return
	}
	dm := f.tileMask(win)
	if c.space != nil {
		markLoopCover(f, win, dm)
		return
	}
	if f.loopTileMask == 0 {
		for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
			lw := &f.loopWatches[i]
			if lw.armed && !lw.covered {
				lw.tileMask = f.tileMask(lw.rect)
				f.loopTileMask |= lw.tileMask
			}
		}
	}
	if dm&f.loopTileMask == 0 {
		return
	}
	inner := max(0, radius-w)
	innerSq := inner * inner
	for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
		lw := &f.loopWatches[i]
		if !lw.armed || lw.covered || (lw.tileMask != 0 && dm&lw.tileMask == 0) {
			continue
		}
		sub := win.Intersect(lw.rect)
		if sub.Empty() {
			continue
		}
		if innerSq > 0 && rectInsideCircle(sub, center, innerSq) {
			continue
		}
		lw.covered = true
		f.activeLoops--
		if f.activeLoops == 0 {
			f.loopTileMask = 0
			break
		}
	}
}

// noteLoopCoverAnnulus marks active motion layers that overlap the ring of
// outer radius and stroke width w around center, leaving layers wholly inside
// the hollow interior untouched.
func (c *Canvas) noteLoopCoverAnnulus(center Point, radius, w float64, col color.Color) {
	if c == nil || c.invisible || !(radius > 0) || !(w > 0) {
		return
	}
	f := c.fs()
	if f.activeLoops == 0 {
		return
	}
	if col != nil && isZeroAlpha(col) {
		return
	}
	r := Rct(center.Add(Pt(-radius, -radius)), Sz(2*radius, 2*radius))
	win := c.visibleWindowRect(r)
	if win.Empty() {
		return
	}
	dm := f.tileMask(win)
	if c.space != nil {
		markLoopCover(f, win, dm)
		return
	}
	if f.loopTileMask == 0 {
		for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
			lw := &f.loopWatches[i]
			if lw.armed && !lw.covered {
				lw.tileMask = f.tileMask(lw.rect)
				f.loopTileMask |= lw.tileMask
			}
		}
	}
	if dm&f.loopTileMask == 0 {
		return
	}
	inner := max(0, radius-w)
	innerSq := inner * inner
	for i := f.loopWatchBase; i < len(f.loopWatches); i++ {
		lw := &f.loopWatches[i]
		if !lw.armed || lw.covered || (lw.tileMask != 0 && dm&lw.tileMask == 0) || !win.Overlaps(lw.rect) {
			continue
		}
		// If every corner of lw.rect lies strictly inside the inner circle,
		// the stroke ring surrounds the loop without crossing it.
		if innerSq > 0 && rectInsideCircle(lw.rect, center, innerSq) {
			continue
		}
		lw.covered = true
		f.activeLoops--
		if f.activeLoops == 0 {
			f.loopTileMask = 0
			break
		}
	}
}

func rectInsideCircle(r Rect, center Point, radiusSq float64) bool {
	x0, x1 := r.Origin.X-center.X, r.Origin.X+r.Size.W-center.X
	y0, y1 := r.Origin.Y-center.Y, r.Origin.Y+r.Size.H-center.Y
	dx := max(math.Abs(x0), math.Abs(x1))
	dy := max(math.Abs(y0), math.Abs(y1))
	return dx*dx+dy*dy < radiusSq
}
