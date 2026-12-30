package ggui

import (
	"image"
	"image/color"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/bvh"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/shape"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/region"
)

// A frame that only time asks for, because a widget read the clock, eased
// a value, or asked to be painted again at an instant, changes only where
// those widgets paint: a caret blinking, a dot breathing, a hover fading.
// Where the frame is painted into what still holds the last one, a screen
// its driver keeps (Metal's does) or the backbuffer a BackdropBlur keeps,
// such a frame is painted over it within those regions alone, rather than
// the whole window again for a few pixels. A mouse move is painted so too,
// over the widgets that read where the pointer is in their own Paint, as a
// tooltip does, and the hit regions the move entered or left. Anything else
// that asks for a frame, input, a signal written, a layout, a resize, paints
// it whole.
//
// Canvas.Paint keeps, for each widget, the bounds of what it and its
// subtree drew. A widget that read the time while painting, in its own
// Paint rather than a child's, leaves its bounds as a motion region; the
// next frame, if time is all that asks for it, is painted within them.
// There, a widget whose Rect with damageReach around it misses the region
// is not painted at all, and nothing painted registers input, semantics
// or shortcuts: those of the last whole frame stand, as nothing they
// depend on has changed.

// damageReach is how far beyond its Rect a widget may draw and still be
// painted again within a region it does not itself reach: a shadow, a
// halo, a focus ring.
const damageReach = 48

// motionSlack is how far around a motion region the next frame repaints,
// for a motion that moves a little further each frame.
const motionSlack = 4

// mostMotionRegions is how many separate regions a frame is painted in at
// most; past it the nearest are merged.
const mostMotionRegions = 6

// paintScope is a widget being painted: its window Rect, the bounds its
// subtree drew, in window coordinates whatever space it drew in, and the
// clock's marks when it started and those its children made.
type paintScope struct {
	rect        Rect // the widget's Rect in window coordinates
	bounds      Rect
	start, kids uint64
	// skippable is set for a widget painted outside every Transform and
	// shape clip: one a frame painted in part leaves out when its Rect
	// misses the region painted (see skips). What is painted inside one is
	// painted whenever the widget that opened it is.
	skippable bool
	// port is the clip the widget shows its child through, when ported is
	// set, and held is set for that child; see InternalPort.
	port         Rect
	ported, held bool
	pointer      pointerUse   // what of the pointer it read in its own Paint
	cur          regionCursor // the region cursor as the scope opened, restored as it closes
}

// pointerUse is what a widget's own Paint read of the pointer: where it is,
// which any move changes, or only whether it is inside some rectangles,
// which a move changes only as it crosses an edge of one.
type pointerUse struct {
	any bool
	in  [2]pointerTest
	n   uint8
}

// pointerTest is a rectangle in a space, which a Canvas read the pointer
// against.
type pointerTest struct {
	space *paintSpace
	r     Rect
}

func (t pointerTest) holds(p Point, known bool) bool {
	return known && t.r.Contains(t.space.local(p))
}

// read reports whether the widget read the pointer at all.
func (u pointerUse) read() bool { return u.any || u.n > 0 }

// within notes that the widget read whether the pointer is in r, in space;
// past a couple of such tests, it counts as reading where the pointer is.
func (u *pointerUse) within(space *paintSpace, r Rect) {
	if u.any {
		return
	}
	if int(u.n) == len(u.in) {
		u.any = true
		return
	}
	u.in[u.n] = pointerTest{space, r}
	u.n++
}

// changed reports whether what the widget read differs with the pointer
// moved from was (if it was known) to now.
func (u pointerUse) changed(was Point, known bool, now Point) bool {
	if u.any {
		return true
	}
	for _, t := range u.in[:u.n] {
		if t.holds(was, known) != t.holds(now, true) {
			return true
		}
	}
	return false
}

// pointerReader is where a widget that read the pointer drew, in the
// window, and what of the pointer it read.
type pointerReader struct {
	at  Rect
	use pointerUse
	w   Widget // for a report to name, as who asked for at
}

// openScope begins a widget's scope at r. The regions the widget registers
// are inside the nearest region the widget painting it registered that
// covers r (or covers the painting widget itself, for an overflowing
// child), else the region the painting widget is inside.
func (f *frameState) openScope(c *Canvas, r Rect, marks uint64) {
	f.openScopeAt(c, r, c.toWindow(r), marks)
}

func (f *frameState) openScopeAt(c *Canvas, r, rect Rect, marks uint64) {
	outer := f.cur.outer
	if f.cur.at != outer || outer > int32(len(f.hits)) {
		outer = f.scopeOuter(c, r)
	}
	// Initialize the reused entry in place to avoid copying a whole paintScope.
	n := len(f.scopes)
	if n < cap(f.scopes) {
		f.scopes = f.scopes[:n+1]
	} else {
		f.scopes = append(f.scopes, paintScope{})
	}
	s := &f.scopes[n]
	s.rect, s.bounds = rect, rect
	s.start, s.kids = marks, 0
	s.skippable, s.cur = c.space == nil, f.cur
	s.pointer = pointerUse{}
	s.ported, s.held = false, false
	if n > 0 {
		// The child's own children are painted under this clip too, but
		// into a widget with no port.
		p := &f.scopes[n-1]
		s.held = p.ported && c.hasLayoutClip && c.layoutClip == p.port
	}
	f.cur.outer = outer
	f.cur.at = outer
}

// closeScope ends the widget's scope: a widget that read the time itself
// leaves its bounds as a motion region, and its bounds and marks go to its
// parent's.
func (f *frameState) closeScope(w Widget, marks uint64) {
	// Read in place: what is popped stays in the backing array until the
	// next scope opens.
	s := &f.scopes[len(f.scopes)-1]
	f.scopes = f.scopes[:len(f.scopes)-1]
	f.cur = s.cur
	// Arm any NativeLoop watches registered inside the scope that just closed
	// so draws painted after this widget (popups, menus, toasts) trigger cover
	// detection while the widget's own fallback draw never covers itself.
	if f.unarmedLoops > 0 {
		for i := len(f.loopWatches) - 1; i >= f.loopWatchBase; i-- {
			if f.loopWatches[i].armed {
				continue
			}
			if len(f.scopes) < f.loopWatches[i].ownerScope {
				f.loopWatches[i].armed = true
				f.unarmedLoops--
				if !f.loopWatches[i].covered {
					f.activeLoops++
					tm := f.tileMask(f.loopWatches[i].rect)
					f.loopWatches[i].tileMask = tm
					f.loopTileMask |= tm
				}
				if f.unarmedLoops == 0 {
					break
				}
			}
		}
	}
	total := marks - s.start
	if total-s.kids > 0 {
		if region, why := f.place(s); why == "" {
			f.motion = append(f.motion, region)
			f.moverSites = append(f.moverSites, paintSite(w))
			f.movers = append(f.movers, widgetName(w))
		} else {
			f.motionLost = true
			name := widgetName(w)
			framestats.Lost(name, why)
			f.movers = append(f.movers, name+" (unplaced)")
		}
	}
	if s.pointer.read() {
		f.notePointer(s, w)
	}
	// The widgets around this one need no look here: its bounds go to theirs,
	// which each is judged by as it closes.
	if !f.partial && s.skippable && !s.rect.Empty() && !holds(s.rect.Grow(damageReach), s.bounds) {
		f.recordTransformSpan(s.rect, s.bounds)
	}
	if n := len(f.scopes); n > 0 {
		p := &f.scopes[n-1]
		p.kids += total
		// What a port lets show lies within p's Rect, which its bounds
		// hold already.
		if !s.held {
			p.bounds = p.bounds.Cover(s.bounds)
		}
	}
}

// InternalPort is Clip for the widget painting now to show its child
// through a window that only its layout moves, as a Scroll does its
// viewport: what the child draws past r is then no part of what the widget
// draws, now or in a frame painted in part later. A clip a widget eases open
// as it paints is no such window, for what it hides is painted in part once
// it shows. It is for this module's widgets.
func (c *Canvas) InternalPort(r Rect, _ widgetseal.Token) *Canvas {
	child := c.Clip(r)
	if child == nil {
		return nil
	}
	f := c.fs()
	if n := len(f.scopes); n > 0 && holds(f.scopes[n-1].rect, c.toWindow(r)) {
		s := &f.scopes[n-1]
		s.port, s.ported = child.layoutClip, true
	}
	return child
}

// openOverlay begins the scope of an overlay about to be painted, which
// gathers what it draws: one never skipped, as an overlay is painted
// whenever it is queued.
func (f *frameState) openOverlay(clock *frameClock) {
	f.scopes = append(f.scopes, paintScope{start: clock.marks.Load(), cur: f.cur})
}

// closeOverlay ends an overlay's scope and returns where in the window it
// drew. The widgets it painted placed what they read of the clock and the
// pointer as their scopes closed. What the overlay read itself, outside any
// of them, as a drawer's snap, has no place to be painted again in part.
func (f *frameState) closeOverlay(clock *frameClock) Rect {
	s := &f.scopes[len(f.scopes)-1]
	f.scopes = f.scopes[:len(f.scopes)-1]
	if clock.marks.Load()-s.start > s.kids {
		f.motionLost = true
		framestats.Lost("overlay", "overlay")
	}
	if s.pointer.read() {
		f.pointerLost = true
	}
	return s.bounds
}

// holds reports whether o lies within r. It compares the edges: r's
// Intersect with o may differ from an o within r by a rounding.
func holds(r, o Rect) bool {
	return o.Origin.X >= r.Origin.X && o.Origin.X+o.Size.W <= r.Origin.X+r.Size.W &&
		o.Origin.Y >= r.Origin.Y && o.Origin.Y+o.Size.H <= r.Origin.Y+r.Size.H
}

// place returns the region a frame painted in part repaints s, a widget
// that closed, in: where it drew. One inside a Transform or a shape clip
// is painted only when the widget outside them that holds it is, which a
// frame leaves out when its Rect misses the region (see skips): the region
// then reaches to that widget's Rect. A widget that drew nothing and has
// no Rect, or one with no such widget around it, cannot be placed; why
// says which.
func (f *frameState) place(s *paintScope) (region Rect, why string) {
	if s.bounds.Empty() {
		return Rect{}, "empty"
	}
	if s.skippable {
		return s.bounds, ""
	}
	// The scope closed is popped: the stack holds those around it. One
	// with no Rect is never skipped (see skips): those around it may be.
	for i := len(f.scopes) - 1; i >= 0; i-- {
		if o := f.scopes[i]; o.skippable && !o.rect.Empty() {
			if o.rect.Grow(damageReach).Overlaps(s.bounds.Grow(motionSlack)) {
				return s.bounds, ""
			}
			return s.bounds.Cover(o.rect), ""
		}
	}
	return Rect{}, "transform"
}

// notePointer keeps the bounds of s, a widget that read the pointer, for
// a mouse move that changes what it read to paint again. A frame painted in
// part paints such a widget where the last whole one did, and keeps it
// once, with what it read this time.
func (f *frameState) notePointer(s *paintScope, w Widget) {
	at, why := f.place(s)
	if why != "" {
		f.pointerLost = true
		return
	}
	if s.pointer.changed(f.pointerWas, f.wasKnown, f.pointer) {
		// One whose reading the move left as it was shows what it
		// showed before, wherever it is painted again.
		f.spill(at)
	}
	if f.partial {
		for i := range f.pointerAt {
			if f.pointerAt[i].at == at && xutil.Same(f.pointerAt[i].w, w) {
				f.pointerAt[i].use, f.pointerAt[i].w = s.pointer, w
				f.pointerBVHValid = false
				return
			}
		}
	}
	f.pointerBVHValid = false
	if len(f.pointerAt) >= mostPointerReaders {
		// Past so many, as one that moves is painted in part again and
		// again, the nearest are merged, and each that is counts as
		// reading where the pointer is: which of them read what can no
		// longer be told. A move asks for those whose reading changed
		// alone, which the asked regions merge past mostRepaints.
		rs := make([]Rect, 0, len(f.pointerAt)+1)
		for _, r := range f.pointerAt {
			rs = append(rs, r.at)
		}
		clear(f.pointerAt)
		f.pointerAt = f.pointerAt[:0]
		for _, r := range fewerRegions(append(rs, at)) {
			f.pointerAt = append(f.pointerAt, pointerReader{at: r, use: pointerUse{any: true}})
		}
		return
	}
	f.pointerAt = append(f.pointerAt, pointerReader{at: at, use: s.pointer, w: w})
}

// spill notes, in a frame painted in part, that a widget whose look
// follows the pointer drew at bounds outside every region the frame paints,
// past where it drew last: what it drew there was cut off, and the frame is
// painted whole instead. In a frame no mouse move asked for, the pointer
// is where it was, and such a widget, one beside what moves, shows there
// what it showed before.
//
// A widget that reads the time is not held to it: one that starts to move
// in a frame painted in part, a hover fading in beside the row the pointer
// touched, is often painted only partly within the regions, and shows
// there what it showed before, as an easing shows its start at first.
func (f *frameState) spill(bounds Rect) {
	if !f.partial || !f.moved || f.spilled {
		return
	}
	// The regions are cut to the window, as what is drawn past it is.
	bounds = bounds.Intersect(Rct(Point{}, f.logical))
	if bounds.Empty() {
		return
	}
	if heldByScratch(f.regions, bounds, &f.heldReg, &f.heldScratch) {
		return
	}
	f.spilled = true
}

// drew adds r, with extra around it, in c's coordinates, to the bounds of
// the widget painting, which are the window's: what is drawn through a
// Transform counts where it lands.
func (c *Canvas) drew(r Rect, extra float64) {
	f := c.fs()
	if n := len(f.scopes); n > 0 && !r.Empty() {
		s := &f.scopes[n-1]
		s.bounds = s.bounds.Cover(c.toWindow(r.Grow(extra)))
	}
}

// skips reports whether a partial frame leaves a widget at r unpainted:
// one outside a Transform or a shape clip whose Rect, with damageReach
// around it, misses the region being painted.
func (f *frameState) skips(c *Canvas, r Rect) bool {
	return f.partial && c.space == nil && !r.Empty() && !r.Grow(damageReach).Overlaps(f.damage)
}

// InternalPartialReach returns the part of the window that a frame painted
// in part paints widgets in: one with a size whose Rect misses it is
// skipped (see skips). It is false where a Rect alone does not tell: in a
// whole frame, a traced one, or one with a widget that draws far from its
// Rect. It is for a flow of many children, to search them for those it has
// to paint.
func (c *Canvas) InternalPartialReach(widgetseal.Token) (Rect, bool) {
	if c == nil {
		return Rect{}, false
	}
	f := c.fs()
	if !f.partial || c.space != nil || inspectorEnabled.Load() && f.tracing {
		return Rect{}, false
	}
	if len(f.transforms) != 0 {
		if !f.activeTransformsValid || f.activeTransformDamage != f.damage {
			f.setDamage(f.damage)
		}
		if len(f.activeTransforms) != 0 {
			return Rect{}, false
		}
	}
	// A pixel more than skips grows a Rect by, for the sums that round.
	return f.damage.Grow(damageReach + 1), true
}

// motionRegions are a frame's motion regions as the next frame paints
// them: grown by motionSlack, cut to the window, and merged where they
// overlap, and the nearest merged when there are many.
func motionRegions(motion []Rect, window Rect) []Rect {
	return shape.MergeRegions(motion, window, motionSlack, mostMotionRegions)
}

func motionRegionsInto(dst, motion []Rect, window Rect) []Rect {
	return shape.MergeRegionsInto(dst, motion, window, motionSlack, mostMotionRegions)
}

// motionState is what a frame that only time asks for repaints. scopes
// are the widgets being painted, motion the regions of those that read the
// time, and motionLost that one did where it cannot be placed. partial is
// set while such a frame paints within regions, damage the one it paints
// now, moved that a mouse move asked for it too, and spilled that a widget
// it painted drew outside them all.
type motionState struct {
	scopes      []paintScope
	motion      []Rect
	motionLost  bool
	movers      []string  // the widgets behind motion, by type
	moverSites  []uintptr // the Paint of the widget behind each of motion
	partial     bool
	regions     []Rect
	damage      Rect
	moved       bool
	spilled     bool
	overlaid    bool           // an overlay was painted this frame
	shown       []shownOverlay // where each overlay painted this frame lies
	anchoring   Rect           // the anchor of the overlay being painted, for one it queues
	presenting  bool           // the presented overlays are being painted
	blursUnder  bool           // one of them blurred what lies under it
	blurred     Rect           // what the BackdropBlurs painted so far read, for the overlay being painted
	heldReg     region.Region  // reusable scratch for heldByScratch (>=3 overlaps)
	heldScratch region.Scratch // reusable scratch for heldByScratch (>=3 overlaps)
}

// shownOverlay is where an overlay a frame painted lies in the window:
// anchor, the Rect of the widget that queued it, and drawn, what it drew.
// A frame painted in part keeps the overlays of the last whole one, so
// long as it paints neither: one that painted the anchor would have the
// widget decide again whether it shows. blurred is what its BackdropBlurs
// read, empty when it has none, and by is the call to Overlay.
type shownOverlay struct {
	anchor, drawn, blurred Rect
	by                     uintptr
}

// overlayAnchor is where a frame painted in part would paint again the
// widget painting now, which is queuing an overlay: the Rect of the
// innermost widget around it that such a frame can skip; within an
// overlay, the anchor of that overlay; or else the whole window.
func (f *frameState) overlayAnchor() Rect {
	for i := len(f.scopes) - 1; i >= 0; i-- {
		if s := f.scopes[i]; s.skippable && !s.rect.Empty() {
			return s.rect
		}
	}
	if !f.anchoring.Empty() {
		return f.anchoring
	}
	return Rct(Point{}, f.logical)
}

// queued reports whether q is o queued again: by the same call, for the
// same widget.
func (o shownOverlay) queued(q overlay) bool { return q.anchor == o.anchor && q.by == o.by }

// same reports whether q and o were queued by the same call for the same
// widget.
func (o shownOverlay) same(q shownOverlay) bool { return q.anchor == o.anchor && q.by == o.by }

// startMotion clears what the last frame noted of its motion.
func (f *motionState) startMotion() {
	clear(f.scopes[:cap(f.scopes)])
	clear(f.movers)
	f.scopes, f.motion, f.movers = f.scopes[:0], f.motion[:0], f.movers[:0]
	f.moverSites = f.moverSites[:0]
	f.motionLost, f.overlaid, f.spilled, f.blursUnder, f.blurred = false, false, false, false, Rect{}
	f.shown = f.shown[:0]
	f.partial, f.regions, f.moved = false, nil, false
}

// noteMotion decides, after a frame painted into target, whether the next
// may be painted in part, and where.
func (w *Window) noteMotion(target *ggfx.Image) {
	f := w.canvas.fs()
	w.motion = motionRegionsInto(w.motion, f.motion, Rct(Point{}, f.logical))
	w.moved, w.movedBy = append(w.moved[:0], f.motion...), append(w.movedBy[:0], f.moverSites...)
	w.motionLost = f.motionLost
	// Painted in part, the frame keeps the input, semantics and overlays of
	// the last whole one: nothing may have been painted that reads every
	// frame or traces it, and the overlays it keeps lie where it is told,
	// for drawPartial to leave them be. One it painted again may have grown
	// within the regions.
	if !f.partial {
		w.shown = append(w.shown[:0], f.shown...)
	} else {
		for _, o := range f.shown {
			if i := slices.IndexFunc(w.shown, o.same); i >= 0 {
				w.shown[i].drawn = w.shown[i].drawn.Cover(o.drawn)
				w.shown[i].blurred = w.shown[i].blurred.Cover(o.blurred)
			}
		}
	}
	switch {
	case f.motionLost:
		w.motionWhy = "unplaced"
	case w.overlay != nil || w.inspector != nil || w.inspect || len(w.sinks) > 0 || !w.frame.empty():
		w.motionWhy = "inspected"
	case f.blursUnder:
		// A partial frame paints the presented overlays over each of its
		// regions (see paintPresented). One that blurs what lies under it
		// reads beyond the region.
		w.motionWhy = "overlay"
	default:
		w.motionWhy = "ok"
	}
	framestats.SetMovers(f.movers)
	w.motionGen = reactive.StateGen()
	w.motionSize = target.Bounds().Size()
	w.freeSeen, w.fontSeen = reactive.FreeGen(), fontGen()
}

// stateChanged reports whether a signal was written since the last frame
// painted, or a layout asked for since the last frame ended or the window
// caught up: either way what the screen keeps may no longer show it.
func (w *Window) stateChanged() bool {
	return reactive.StateGen() != w.motionGen || layoutGen() != w.seenGen
}

// freeChanged reports whether, since the last frame painted, a signal was
// written outside a scroll's Contained or a font loaded, either of which
// may show beyond the scroll's viewport.
func (w *Window) freeChanged() bool {
	return reactive.FreeGen() != w.freeSeen || fontGen() != w.fontSeen
}

// A scroll that moves its content changes what its viewport shows and
// nothing else: it makes the move through its LayoutBoundary's Contained,
// which runs it in reactive.Contained and notes the viewport with
// noteContained, as Invalidate under a boundary notes that boundary. A
// frame for which nothing else changed, no write or layout outside a
// Contained, is laid out and painted as a whole frame is, every widget
// registering its regions, semantics and shortcuts, but into the part of
// the screen the viewports cover alone: a widget elsewhere draws into an
// image it misses, which draws nothing, and what the screen kept of the
// last frame shows there.

// mostContained is the share of the window past which a frame a scroll
// contains is painted whole: one pass either way, so higher than
// mostPartial.
const mostContained = 0.85

// noteContained records r, in window coordinates, as all that a change
// just made shows in, for the frame running on this goroutine. A scroll
// that moves twice before the frame, its offset and its overscroll, notes
// its viewport once.
func noteContained(r Rect) {
	if l, ok := reactive.RunningLoop().(*frameLoop); ok {
		if n := len(l.contained); n > 0 && l.contained[n-1] == r {
			return
		}
		l.contained = append(l.contained, r)
		l.watchFree()
	}
}

// mostFreeWriters is how many writes outside a scroll a frame keeps the
// writers of.
const mostFreeWriters = 16

// watchFree has the loop note who writes outside Contained until a frame
// with nothing contained, to name what keeps a scroll's frame whole.
func (l *frameLoop) watchFree() {
	if l.watchingFree {
		return
	}
	l.watchingFree = true
	reactive.WatchFree(func() {
		if len(l.freeWriters) < mostFreeWriters {
			l.freeWriters = append(l.freeWriters, freeWriter())
		}
	})
}

// endFrameFree ends a frame's watch for writes outside a scroll: they are
// counted when refused says the frame was painted whole for them, and the
// watch stops after a frame with nothing contained.
func (l *frameLoop) endFrameFree(contained, refused bool) {
	if refused {
		for _, pc := range l.freeWriters {
			noteDirtier(dirtyFree, pc)
		}
	}
	l.freeWriters = l.freeWriters[:0]
	if !contained && l.watchingFree {
		l.watchingFree = false
		reactive.WatchFree(nil)
	}
}

type freeWriterPCEntry struct {
	resolved uintptr // first non-internal frame PC in this raw PC's inline chain, or 0
	last     uintptr // final frame PC in this raw PC's inline chain
}

var freeWriterPCCache sync.Map // uintptr -> freeWriterPCEntry

func classifyFreeWriterPC(pc uintptr) freeWriterPCEntry {
	if v, ok := freeWriterPCCache.Load(pc); ok {
		return v.(freeWriterPCEntry)
	}
	frames := runtime.CallersFrames([]uintptr{pc})
	var e freeWriterPCEntry
	for {
		f, more := frames.Next()
		e.last = f.PC
		if e.resolved == 0 {
			switch {
			case strings.HasPrefix(f.Function, "github.com/ironpark/ggui/internal/reactive."),
				strings.HasPrefix(f.Function, "github.com/ironpark/ggui.") && (strings.Contains(f.Function, "StateValue[") || strings.Contains(f.Function, "Binding[")):
			default:
				e.resolved = f.PC
			}
		}
		if !more {
			break
		}
	}
	freeWriterPCCache.Store(pc, e)
	return e
}

// freeWriter returns the call site that wrote, past the reactive package
// and ggui's state types.
func freeWriter() uintptr {
	if s := activeWorld().naming; s != nil {
		return s.outside()
	}
	var pcs [16]uintptr
	n := runtime.Callers(3, pcs[:])
	var last uintptr
	for _, pc := range pcs[:n] {
		e := classifyFreeWriterPC(pc)
		if e.resolved != 0 {
			return e.resolved
		}
		if e.last != 0 {
			last = e.last
		}
	}
	return last
}

// naming has what writes or asks for a layout until the returned function
// runs counted where s says, as a rebuild is where its Reactive was made
// rather than in the effect that runs it.
func naming(s *callStack) func() {
	w := activeWorld()
	was := w.naming
	w.naming = s
	return func() { w.naming = was }
}

// takeContained returns the regions noted since the last frame.
func (w *Window) takeContained() []Rect {
	rs := w.frameLoop.contained
	w.frameLoop.contained = w.frameLoop.contained[:0]
	return rs
}

// containedDamage is the part of the screen, in pixels, a frame the
// regions contain paints, or empty, saying why, when it must be painted
// whole.
func (w *Window) containedDamage(target *ggfx.Image, kept bool, contained, asked []Rect) image.Rectangle {
	why := w.partialRefusal(target)
	switch {
	case !kept:
		why = "not kept"
	case why != "":
	case len(w.shown) > 0 || w.overlays.active():
		// Every widget paints again, deciding again whether its overlay
		// shows: one that closes would stay beyond the viewports. Under a
		// presented one it is not tried: one that blurs or moves would show
		// it beyond them too.
		why = "overlay"
		w.noteOverlays(w.shown)
	case w.freeChanged():
		why = "state changed"
		w.frameLoop.endFrameFree(true, true)
	}
	if why != "" {
		framestats.Refuse(why)
		return image.Rectangle{}
	}
	window := Rct(Point{}, w.logicalSize(target))
	all := shape.CoverRegions(contained, w.motion, asked)
	px := w.holdingReads(w.canvas.physical(all.Intersect(window)), target.Bounds())
	all = w.canvas.logicalOf(px)
	if all.Empty() || all.Size.W*all.Size.H > mostContained*window.Size.W*window.Size.H {
		framestats.Refuse(tooMuchChanged + " (contained)")
		if len(asked) > 0 {
			w.noteAskers()
		}
		return image.Rectangle{}
	}
	return px.Intersect(target.Bounds())
}

// partialRegions decides what to repaint before settling the tree.
// Report the reason at the caller, once per rejected attempt.
func (w *Window) partialRegions(kept bool, asked []Rect, window Rect) ([]Rect, string) {
	now := w.motion
	if len(asked) > 0 {
		// MergeRegionsInto leaves its input untouched. A repaint request alone
		// can use the window's request slice directly; otherwise copy into
		// damageMergeBuf so the input never aliases damageRegionsBuf.
		regions := asked
		if len(now) > 0 {
			w.damageMergeBuf = append(append(w.damageMergeBuf[:0], now...), asked...)
			regions = w.damageMergeBuf
		}
		w.damageRegionsBuf = motionRegionsInto(w.damageRegionsBuf, regions, window)
		now = w.damageRegionsBuf
	}
	damage, why := repaintFor(kept, w.withReads(w.withOverlays(now, window), window), window)
	if why == tooMuchChanged {
		w.noteAskers()
		w.noteMovers(window, asked)
		return nil, tooMuchChangedBy(len(w.motion) > 0, len(asked) > 0)
	}
	if why == "" && w.paintsOverOverlay(damage) {
		return nil, "overlay"
	}
	return damage, why
}

// drawPartial paints a frame that only time and RepaintRect asked for over
// the last frame, which target holds when kept, within what changes now,
// and reports false when the caller must repaint the frame
// whole. It gives setDamage, when there is one, what changed.
func (w *Window) drawPartial(screen, target *ggfx.Image, kept bool, asked []Rect, pointer bool, setDamage func([]image.Rectangle), setOffload offloadSink) bool {
	if why := w.partialRefusal(target); why != "" {
		framestats.Refuse(why)
		return false
	}
	logical := w.logicalSize(screen)
	if w.stateChanged() || reactive.Peek(w.viewport) != logical {
		framestats.Refuse("state changed")
		return false
	}
	if w.readsPiledUp() {
		framestats.Refuse("reads piled up")
		return false
	}
	window := Rct(Point{}, logical)
	damage, why := w.partialRegions(kept, asked, window)
	for range len(w.natives.mounted) {
		if why != "" {
			break
		}
		more, added := w.natives.texturesUnder(damage, asked)
		if !added {
			break
		}
		asked = more
		damage, why = w.partialRegions(kept, asked, window)
	}
	if why != "" {
		framestats.Refuse(why)
		return false
	}
	if w.natives.reachedBy(damage) {
		framestats.Refuse(nativeViewReached)
		return false
	}
	setRunning(&w.frameLoop)
	if err := w.settle(logical); err != nil {
		w.frameErr = err
		return true
	}
	if w.closed {
		return true // The target may already have been freed. Do not retry whole.
	}
	if w.stateChanged() || w.frameLoop.unheld || w.effectsRan() || w.root == nil {
		framestats.Refuse("state changed")
		return false
	}
	textures := w.natives.showsTextureIn(damage)
	if textures {
		// As before a whole frame's slots paint: see drawWhole.
		w.natives.drainOnPaint()
	}
	c := &w.canvas
	w.aim(target)
	f := w.beginPaint(c)
	defer endPaint(f)
	f.offloadEnabled = setOffload.set != nil && !w.inspect && len(w.sinks) == 0 && target == screen
	f.offloadCaps = setOffload.caps
	f.offloadHasSprite = setOffload.hasSprite
	f.offloadForceUpload = false
	f.coveredLoops = w.coveredLoops
	f.nativeWindow = w
	// Painted inert, nothing registers input, requests focus or a reveal,
	// observes input or listens for a shortcut: what the last whole frame
	// registered stands.
	background := w.background()
	committed := false
	f.partial, f.regions, f.moved = true, damage, pointer
	defer func() {
		f.partial, f.regions, f.moved = false, nil, false
		if !committed {
			w.cancelForgetPaintDeps()
			// Keep coverage and diagnostics for the whole-frame retry.
			f.retained.abortPartial()
		}
	}()
	w.forgetReads(damage, target.Bounds())
	w.markForgottenPaintDeps(damage, window)
	changed := w.paintDamageRecorded(f, damage, background)
	spilled := f.spilled
	if !spilled {
		for _, r := range damage {
			if w.cutsRead(target, c.physical(r)) {
				spilled = true
				break
			}
		}
	}
	switch {
	case changed:
		framestats.Refuse("overlay")
		return false
	case spilled:
		framestats.Refuse("spilled")
		return false
	case !w.natives.repainted(f.nativeSlots, damage):
		// A slot came into view that is not mounted: only a whole frame
		// attaches its view, and the slot would keep its placeholder.
		framestats.Refuse(nativeViewReached)
		return false
	case w.recordNewlyCoveredLoops(f):
		// A fill inside damage covered a NativeLoop that skipped GPU drawing:
		// fall back to drawWhole so the fallback paints under it cleanly.
		framestats.Refuse("overlay")
		return false
	}
	w.sweepForgottenPaintDeps()
	f.retained.endPartial()
	committed = true
	clear(f.nativeSlots)
	f.nativeSlots = f.nativeSlots[:0]
	f.nativeTileMask = 0
	if textures {
		w.natives.drainOnPaint()
	}
	// Keep layers outside the dirty regions pooled across short bursts of
	// partial paints, while aging and freeing untouched textures after
	// render.LayerShrink consecutive partial frames.
	f.layers.EndPartialFrame()
	framestats.CountPartial()
	framestats.CountPartialArea(areaOf(damage) / (window.Size.W * window.Size.H))
	if pointer {
		framestats.CountPointer()
	}
	w.setDrew(FramePartial)
	w.reportDamage(target, damage, setDamage)
	w.finishPartialOffloads(f, damage, setOffload)
	clear(f.offloads)
	f.offloads = f.offloads[:0]
	w.noteMotion(target)
	w.noteSemantics(len(asked) > 0 && !w.framesOnly)
	w.flushAnnouncements()
	w.finishBackdrop(screen, target, true)
	return true
}

// finishPartialOffloads merges NativeLoops registered inside damage with
// previously active loops lying outside all repainted damage rects.
func (w *Window) finishPartialOffloads(f *frameState, damage []Rect, setOffload offloadSink) {
	if !f.offloadEnabled {
		clear(f.offloads)
		f.offloads = f.offloads[:0]
		return
	}
	// Convert each region once, even when several groups survive it.
	// The presentation sink is optional and clips its own copy to the target.
	var buf [mostMotionRegions]image.Rectangle
	pixels := buf[:0]
	if len(w.activeOffloads) > 0 {
		for _, r := range damage {
			pixels = append(pixels, w.canvas.physical(r))
		}
	}
	w.publishOffloads(f, pixels, setOffload)
}

func (w *Window) paintDamageRecorded(f *frameState, damage []Rect, background color.Color) bool {
	mg := w.beginRecordPaint(f)
	defer w.endRecordPaint(mg)
	return w.paintDamage(f, damage, background)
}

// paintDamage paints the tree, inert, into each of damage over background,
// and reports whether an overlay opened, which a frame painted in part
// cannot show.
func (w *Window) paintDamage(f *frameState, damage []Rect, background color.Color) bool {
	defer reactive.EnterLayout()()
	prev := w.world().beginPaintPass(&w.rootCache)
	defer w.world().endPaintPass(prev)
	for _, d := range damage {
		// Each damage region re-traverses w.root from Z-order 0. Scope
		// noteCover to watches registered in this region so draws below an
		// offloaded widget in a later damage rect do not falsely cover the
		// watch armed by an earlier damage rect.
		f.loopWatchBase = len(f.loopWatches)
		f.unarmedLoops = 0
		f.activeLoops = 0
		f.loopTileMask = 0
		f.setDamage(d)
		at := w.canvas.clipDamage(d)
		at.Image.Fill(background)
		from := len(f.overlays)
		at.Paint(w.root, Rect{Size: w.rootSize})
		for i, o := range f.overlays[from:] {
			// Two of one call for one widget cannot be told apart below.
			if slices.ContainsFunc(f.overlays[from:from+i], o.same) {
				framestats.Dirtied("overlay", o.by)
				clear(f.overlays)
				f.overlays = f.overlays[:0]
				return true
			}
		}
		if w.overlays.active() && !w.paintPresented(f, at) {
			clear(f.overlays)
			f.overlays = f.overlays[:0]
			return true
		}
	}
	f.mergeLoopWatches()
	// The widgets the regions painted again queued their overlays again,
	// once for each region that painted them: each is painted, once over
	// every region, as the last whole frame painted it over the window,
	// for an overlay may lie in a region that did not paint its widget.
	var queued []overlay
	if len(f.overlays) > 0 {
		queued = w.overlayScratch[:0]
		w.overlayScratch = nil
		for _, o := range f.overlays {
			if !slices.ContainsFunc(queued, o.same) {
				queued = append(queued, o)
			}
		}
		clear(f.overlays)
		f.overlays = f.overlays[:0]
		defer func(q []overlay) {
			clear(q)
			w.overlayScratch = q[:0]
		}(queued)
	}
	for _, o := range queued {
		// One the last whole frame did not show opens: its input and
		// semantics are registered painted whole.
		if !slices.ContainsFunc(w.shown, o.shown) {
			framestats.Dirtied("overlay", o.by)
			return true
		}
	}
	next := 0
	for i, o := range w.shown {
		if !w.anchorPainted(o, damage) {
			continue
		}
		// One whose widget a region painted again, which queued it no
		// more, closes, and its input with it, painted whole.
		at := slices.IndexFunc(queued, o.queued)
		if at < 0 || slices.ContainsFunc(w.shown[:i], o.same) {
			framestats.Dirtied("overlay", o.by)
			return true
		}
		// They go in the order they lay in, which is not that of the regions
		// their widgets are painted in.
		queued[next], queued[at] = queued[at], queued[next]
		next++
	}
	if len(queued) == 0 {
		return false
	}
	for _, d := range damage {
		f.setDamage(d)
		f.overlays = append(f.overlays[:0], queued...)
		from := len(f.shown)
		w.canvas.clipDamage(d).paintOverlays()
		for i, o := range f.shown[from:] {
			// The region it lay in last is painted again (see
			// withOverlays): one that draws beyond the regions, which are
			// cut to the window, moves or grows past them. One that blurs
			// reads beyond them, and one past those queued was queued by
			// an overlay, and opens.
			if i >= len(queued) || !o.blurred.Empty() || !heldBy(damage, o.drawn.Intersect(Rct(Point{}, f.logical))) {
				framestats.Dirtied("overlay", o.by)
				return true
			}
		}
	}
	return false
}

// paintPresented paints the presented overlays, a dialog and its scrim say,
// over at, a region of a frame painted in part whose tree was painted, and
// reports false when that painted an overlay a widget queued, in the tree or
// in them: only a whole frame orders the two and registers its input.
func (w *Window) paintPresented(f *frameState, at *Canvas) bool {
	env := w.surfaceEnv()
	if w.owner == nil {
		w.overlays.paint(at, env)
	} else {
		w.paintPresentedOwned(at, env)
	}
	w.noteOverlays(f.shown)
	return len(f.shown) == 0
}

func (w *Window) paintPresentedOwned(at *Canvas, env Env) {
	og := reactive.BeginOwner(w.owner)
	defer og.End()
	w.overlays.paint(at, env)
}

// reportDamage gives setDamage, when there is one, the parts of target
// that now covers, in pixels.
func (w *Window) reportDamage(target *ggfx.Image, now []Rect, setDamage func([]image.Rectangle)) {
	if setDamage == nil {
		return
	}
	// setDamage copies what it is given: the slice is the window's.
	bounds := target.Bounds()
	w.damagePx = w.damagePx[:0]
	for _, r := range now {
		if px := w.canvas.physical(r).Intersect(bounds); !px.Empty() {
			w.damagePx = append(w.damagePx, px)
		}
	}
	setDamage(w.damagePx)
}

// noteMovers counts, among what made a frame whole for too much changing,
// the widget that moved over the most of the window; and, when what moved
// and what was asked for was small but lay apart in more places than a
// frame paints, the merge.
func (w *Window) noteMovers(window Rect, asked []Rect) {
	if len(w.moved) == 0 {
		return
	}
	most := 0
	for i, r := range w.moved {
		if r.Size.W*r.Size.H > w.moved[most].Size.W*w.moved[most].Size.H {
			most = i
		}
	}
	framestats.Dirtied("motion", w.movedBy[most])
	if areaOf(w.moved)+areaOf(asked) <= mostPartial*window.Size.W*window.Size.H {
		framestats.Dirtied("motion", reflect.ValueOf(motionMerged).Pointer())
	}
}

// motionMerged names, as what made a frame whole, regions that moved
// merged into more of the window than they cover.
func motionMerged() {}

// withOverlays is now, the regions a frame paints, merged with where each
// overlay the last whole frame showed lies that they reach: through the
// widget that queued it, which queues it again, and it may look otherwise,
// as a card a hover eases open does; or in the overlay itself, where a menu's
// row eases its hover, which only that widget's paint shows. Reaching one may
// reach another, a menu under it or the one that opened it, but each only
// once, so that there are at most as many rounds as overlays.
func (w *Window) withOverlays(now []Rect, window Rect) []Rect {
	f := w.canvas.fs()
	for range w.shown {
		w.damageMergeBuf = append(w.damageMergeBuf[:0], now...)
		for _, o := range w.shown {
			shows := o.drawn.Intersect(window)
			if shows.Empty() {
				continue
			}
			if !w.anchorPainted(o, now) {
				// Under a presented overlay a queued one is painted whole
				// anyway: see paintPresented.
				at := o.anchor.Intersect(window)
				if at.Empty() || w.overlays.active() || !slices.ContainsFunc(now, o.drawn.Overlaps) {
					continue
				}
				w.damageMergeBuf = append(w.damageMergeBuf, at)
			}
			if !heldByScratch(now, shows, &f.heldReg, &f.heldScratch) {
				w.damageMergeBuf = append(w.damageMergeBuf, shows)
			}
		}
		if len(w.damageMergeBuf) == len(now) {
			break
		}
		w.damageRegionsBuf = motionRegionsInto(w.damageRegionsBuf, w.damageMergeBuf, window)
		now = w.damageRegionsBuf
	}
	return now
}

// heldByTwo reports whether r lies within the union of two rectangles a and b
// that both overlap r, without allocating. For two axis-aligned sub-rectangles
// inside r, their union covers r iff they either both span r's full height and
// cover r's X range continuously, or both span r's full width and cover r's Y
// range continuously.
func heldByTwo(r, a, b Rect) bool {
	rx0, ry0 := r.Origin.X, r.Origin.Y
	rx1, ry1 := rx0+r.Size.W, ry0+r.Size.H
	ax0, ay0 := a.Origin.X, a.Origin.Y
	ax1, ay1 := ax0+a.Size.W, ay0+a.Size.H
	bx0, by0 := b.Origin.X, b.Origin.Y
	bx1, by1 := bx0+b.Size.W, by0+b.Size.H

	if ay0 <= ry0 && ay1 >= ry1 && by0 <= ry0 && by1 >= ry1 {
		if min(ax0, bx0) <= rx0 && max(ax1, bx1) >= rx1 && max(ax0, bx0) <= min(ax1, bx1) {
			return true
		}
	}
	if ax0 <= rx0 && ax1 >= rx1 && bx0 <= rx0 && bx1 >= rx1 {
		if min(ay0, by0) <= ry0 && max(ay1, by1) >= ry1 && max(ay0, by0) <= min(ay1, by1) {
			return true
		}
	}
	return false
}

// heldBy reports whether r lies within the union of regions. Fast-paths 1- and
// 2-rect containment without allocating and falls back to canonical Y-X banded
// region union only when 3+ regions overlap r.
func heldBy(regions []Rect, r Rect) bool {
	return heldByScratch(regions, r, nil, nil)
}

func heldByScratch(regions []Rect, r Rect, reg *region.Region, sc *region.Scratch) bool {
	if r.Empty() {
		return true
	}
	overlaps := 0
	var first, second Rect
	for _, d := range regions {
		if holds(d, r) {
			return true
		}
		if d.Overlaps(r) {
			switch overlaps {
			case 0:
				first = d
			case 1:
				second = d
			}
			overlaps++
		}
	}
	if overlaps < 2 {
		return false
	}
	if overlaps == 2 {
		return heldByTwo(r, first, second)
	}
	var boxes [mostMotionRegions]region.Box
	bs := boxes[:0]
	for _, d := range regions {
		if d.Overlaps(r) {
			bs = append(bs, region.FromXYWH(d.Origin.X, d.Origin.Y, d.Size.W, d.Size.H))
		}
	}
	if reg == nil {
		var local region.Region
		local.SetRects(bs, sc)
		return local.ContainsRect(region.FromXYWH(r.Origin.X, r.Origin.Y, r.Size.W, r.Size.H))
	}
	reg.SetRects(bs, sc)
	return reg.ContainsRect(region.FromXYWH(r.Origin.X, r.Origin.Y, r.Size.W, r.Size.H))
}

// anchorPainted reports whether painting damage paints again the widget
// that queued o.
func (w *Window) anchorPainted(o shownOverlay, damage []Rect) bool {
	return slices.ContainsFunc(damage, o.anchor.Grow(damageReach).Overlaps)
}

// paintsOverOverlay reports whether painting damage over the last frame
// would paint over an overlay it showed whose widget it does not paint
// again, which alone would paint the overlay over it again, or reaches one
// that blurs what lies under it, which reads beyond the regions, and if so
// counts the calls that queued them among what made the frame whole.
func (w *Window) paintsOverOverlay(damage []Rect) bool {
	var hit []shownOverlay
	for _, o := range w.shown {
		painted := w.anchorPainted(o, damage)
		if !painted && slices.ContainsFunc(damage, o.drawn.Overlaps) ||
			!o.blurred.Empty() && (painted || slices.ContainsFunc(damage, o.blurred.Overlaps)) {
			hit = append(hit, o)
		}
	}
	w.noteOverlays(hit)
	return len(hit) > 0
}

// noteOverlays counts the calls that queued shown among what made a frame
// whole.
func (w *Window) noteOverlays(shown []shownOverlay) {
	for _, o := range shown {
		framestats.Dirtied("overlay", o.by)
	}
}

// partialRefusal is why the next frame cannot be painted over the last one
// into target, which noteMotion judged, or "" when it may be.
func (w *Window) partialRefusal(target *ggfx.Image) string {
	switch {
	case w.motionWhy != "ok":
		return w.motionWhy
	case target.Bounds().Size() != w.motionSize || w.closed || w.root == nil:
		return "resized"
	}
	return ""
}

// logicalSize is the size of img in logical pixels.
func (w *Window) logicalSize(img *ggfx.Image) Size {
	b := img.Bounds()
	return Sz(w.canvas.dp(float64(b.Dx())), w.canvas.dp(float64(b.Dy())))
}

// mostPartial is the share of the window past which a frame is painted
// whole: there, painting in part saves little, and paints more than once
// where regions are painted one by one.
const mostPartial = 0.6

// repaintFor is what must be painted over the last frame for it to show
// this one: now, what changes, already merged. When that is all of it, it
// says why instead: the last frame is not kept, or most of window changes.
func repaintFor(kept bool, now []Rect, window Rect) ([]Rect, string) {
	if !kept {
		return nil, "not kept"
	}
	if areaOf(now) > mostPartial*window.Size.W*window.Size.H {
		return nil, tooMuchChanged
	}
	return now, ""
}

// tooMuchChanged is why a frame that changes most of its window is
// painted whole.
const tooMuchChanged = "too much changed"

// tooMuchChangedBy is tooMuchChanged naming what changed: what moved with
// time, what was asked for (by RepaintRect, or a pointer), or both.
func tooMuchChangedBy(moved, asked bool) string {
	switch {
	case moved && asked:
		return tooMuchChanged + " (motion+asked)"
	case asked:
		return tooMuchChanged + " (asked)"
	}
	return tooMuchChanged + " (motion)"
}

// areaOf is the sum of the areas of rs.
func areaOf(rs []Rect) float64 {
	area := 0.0
	for _, r := range rs {
		area += r.Size.W * r.Size.H
	}
	return area
}

// dirtyReason records what marked the window dirty, keeping partial
// redraw from taking the frame.
type dirtyReason uint32

const (
	dirtyRepaint dirtyReason = 1 << iota
	dirtySignal
	dirtyLayout
	dirtyEvent
	dirtyAnim
	dirtyCallback
	dirtyInput
	dirtyScale
	dirtyOther
	// dirtyFree is never a dirty bit: it names, for a frame a scroll
	// contained that was painted whole for it, a write made outside.
	dirtyFree
	// dirtyAsked is never a dirty bit either: it names who asked for
	// regions of a frame painted whole as too much of it changed.
	dirtyAsked
)

var dirtyReasons = []struct {
	flag dirtyReason
	name string
}{
	{dirtyRepaint, "dirty(repaint)"},
	{dirtySignal, "dirty(signal)"},
	{dirtyLayout, "dirty(layout)"},
	{dirtyEvent, "dirty(event)"},
	{dirtyAnim, "dirty(anim)"},
	{dirtyCallback, "dirty(callback)"},
	{dirtyInput, "dirty(input)"},
	{dirtyScale, "dirty(scale)"},
	{dirtyOther, "dirty(other)"},
	{dirtyFree, "state changed"},
	{dirtyAsked, "asked"},
}

// name is how a report names d.
func (d dirtyReason) name() string {
	for _, r := range dirtyReasons {
		if r.flag == d {
			return r.name
		}
	}
	return "dirty"
}

// noteDirtier counts pc, a function's entry or a call site, as having
// marked a frame dirty for why.
func noteDirtier(why dirtyReason, pc uintptr) { framestats.Dirtied(why.name(), pc) }

// postedWriteWatcher reuses the write-watch closure across posted callbacks
// on a frameLoop or App so running posted work allocates zero closures.
type postedWriteWatcher struct {
	site uintptr
	fn   func()
}

func (w *postedWriteWatcher) onWrite() {
	if w.site == 0 {
		w.site = freeWriter()
	}
}

// runPostedWorkWith runs fn, work posted to the window or the app, and counts
// it among what marked frames dirty when it wrote a signal: by where it
// wrote first, past the reactive package and ggui's state types, so that
// work a helper posts for many callers, as a fetch's reply does, is told
// apart by the caller that wrote; by fn itself when that cannot be found.
func runPostedWorkWith(sc *reactive.Scope, w *postedWriteWatcher, fn func()) {
	if w.fn == nil {
		w.fn = w.onWrite
	}
	savedSite := w.site
	w.site = 0
	var before uint64
	var prev func()
	if sc != nil {
		before = sc.StateGen()
		prev = sc.WatchWrites(w.fn)
	} else {
		before = reactive.StateGen()
		prev = reactive.WatchWrites(w.fn)
	}
	defer func() {
		site := w.site
		w.site = savedSite
		var after uint64
		if sc != nil {
			sc.WatchWrites(prev)
			after = sc.StateGen()
		} else {
			reactive.WatchWrites(prev)
			after = reactive.StateGen()
		}
		if after == before {
			return
		}
		if site == 0 {
			site = reflect.ValueOf(fn).Pointer()
		}
		noteDirtier(dirtySignal, site)
	}()
	fn()
}

// noteCaller counts the caller of the function calling it.
func noteCaller(why dirtyReason) {
	var pc [1]uintptr
	if runtime.Callers(3, pc[:]) == 1 {
		noteDirtier(why, pc[0])
	}
}

// callStack is the call stack past a function that recorded it, kept
// unresolved: what in an app or a widget package started an animation,
// say. Turning program counters into frames is what cost an animation's
// start most of its time, and a report needs only the animations still
// running when a frame is counted, so outside resolves it then, once.
type callStack struct {
	pcs [12]uintptr
	n   int
	pc  uintptr // the call site outside this package, once resolved
}

// callerStack records the stack past the function calling it.
func callerStack() (s callStack) {
	s.n = runtime.Callers(3, s.pcs[:])
	return s
}

// outside returns the first call site in s outside this package and
// package widget, resolving it on the first call. A built-in widget is
// plumbing to whoever reads the report, as the kernel is: the line worth
// naming is the application's, which placed the widget. A test is a caller
// wherever it lives, so the widgets' own tests are named.
func (s *callStack) outside() uintptr {
	if s.pc != 0 || s.n == 0 {
		return s.pc
	}
	frames := runtime.CallersFrames(s.pcs[:s.n])
	for {
		f, more := frames.Next()
		own := (strings.HasPrefix(f.Function, "github.com/ironpark/ggui.") ||
			strings.HasPrefix(f.Function, "github.com/ironpark/ggui/widget.")) && !strings.HasSuffix(f.File, "_test.go")
		if !own || !more {
			s.pc = f.PC
			return s.pc
		}
	}
}

// refusePartialDirty counts a frame painted whole for each of bits.
func refusePartialDirty(bits dirtyReason) {
	for _, d := range dirtyReasons {
		if bits&d.flag != 0 {
			framestats.Refuse(d.name)
		}
	}
}

// RepaintRect asks for r, in the window's logical coordinates, to be
// painted again in the next frame, for a widget whose look changed with
// no signal written, as a terminal's does as output comes: if nothing else
// changed by then, the frame paints r alone, and what lies beside it is
// left as it was. Safe to call from any goroutine.
func (w *Window) RepaintRect(r Rect) {
	if r.Empty() {
		return
	}
	var pc [1]uintptr
	runtime.Callers(2, pc[:])
	w.repaintMu.Lock()
	w.addRepaintLocked(r, pc[0])
	w.repaintMu.Unlock()
	w.wakeFrame()
}

// addRepaints asks for rs, grown by damageReach for what a widget draws
// around its region, to be painted again in the frame being run.
func (w *Window) addRepaints(rs []Rect, by []uintptr) {
	if len(rs) == 0 {
		return
	}
	w.repaintMu.Lock()
	defer w.repaintMu.Unlock()
	for i, r := range rs {
		if !r.Empty() {
			w.addRepaintLocked(r.Grow(damageReach), by[i])
		}
	}
}

// pointerTouched and pointerRead name, as askers of regions, the hit
// regions a pointer event reached and the widgets that read the pointer
// where which of them did can no longer be told: a report names who asked
// by a function.
func pointerTouched() {}
func pointerRead()    {}

// addRepaintLocked keeps r among the asked regions, and by, the code that
// asked, among those who did; past mostRepaints of them, the nearest are
// merged.
func (w *Window) addRepaintLocked(r Rect, by uintptr) {
	w.repaints = append(w.repaints, r)
	if len(w.repaints) > mostRepaints {
		w.repaints = fewerRegions(w.repaints)
	}
	if by != 0 && len(w.repaintsBy) < mostRepaints && !slices.Contains(w.repaintsBy, by) {
		w.repaintsBy = append(w.repaintsBy, by)
	}
}

const pointerBVHThreshold = 32

func pointerTestWindowBox(t pointerTest) bvh.Box {
	r := t.r
	if t.space != nil {
		// Inflate slightly to avoid FP rounding false negatives under rotation.
		r = t.space.window(r, true).Grow(1e-3)
	}
	if r.Empty() {
		return bvh.EmptyBox()
	}
	return bvh.Box{
		MinX: r.Origin.X,
		MinY: r.Origin.Y,
		MaxX: r.Origin.X + r.Size.W,
		MaxY: r.Origin.Y + r.Size.H,
	}
}

func (f *frameState) ensurePointerBVH() bool {
	n := len(f.pointerAt)
	if n < pointerBVHThreshold {
		return false
	}
	if f.pointerBVHValid && f.pointerBVH.Len() == n {
		return true
	}
	f.pointerAnyIdx = f.pointerAnyIdx[:0]
	boxes := f.pointerBVH.Prepare(n)
	for i := range n {
		u := &f.pointerAt[i].use
		if u.any {
			boxes[i] = bvh.EmptyBox()
			f.pointerAnyIdx = append(f.pointerAnyIdx, int32(i))
			continue
		}
		b := bvh.EmptyBox()
		for j := uint8(0); j < u.n; j++ {
			b = b.Union(pointerTestWindowBox(u.in[j]))
		}
		boxes[i] = b
	}
	f.pointerBVH.Finish()
	f.pointerBVHValid = true
	return true
}

// pointerMoved asks for the widgets that read the pointer, which f, the
// frame state, noted as they painted, to be painted again in the frame
// being run, for the pointer moved from was (if it was known) to now: each
// where it drew, as one that reads the time is, and only those for which
// what they read changed, a widget that asked whether the pointer is in a
// rectangle when it crossed an edge of it. Where one of them cannot be
// placed, the frame is painted whole.
func (w *Window) pointerMoved(f *frameState, was Point, known bool, now Point) {
	if f.pointerLost {
		framestats.Refuse("pointer unplaced")
		w.dirty.Or(uint32(dirtyEvent))
		return
	}
	w.repaintMu.Lock()
	defer w.repaintMu.Unlock()
	if !f.ensurePointerBVH() {
		for _, r := range f.pointerAt {
			if r.use.changed(was, known, now) {
				w.addRepaintLocked(r.at, paintSite(r.w))
				w.pointerAsked = true
			}
		}
		return
	}
	for _, idx := range f.pointerAnyIdx {
		r := &f.pointerAt[idx]
		w.addRepaintLocked(r.at, paintSite(r.w))
		w.pointerAsked = true
	}
	var seenInline [16]int
	seen := seenInline[:0]
	f.pointerBVH.QueryPoint(now.X, now.Y, 0, func(i int) bool {
		r := &f.pointerAt[i]
		if r.use.changed(was, known, now) {
			seen = append(seen, i)
			w.addRepaintLocked(r.at, paintSite(r.w))
			w.pointerAsked = true
		}
		return true
	})
	if known {
		f.pointerBVH.QueryPoint(was.X, was.Y, 0, func(i int) bool {
			if slices.Contains(seen, i) {
				return true
			}
			r := &f.pointerAt[i]
			if r.use.changed(was, known, now) {
				w.addRepaintLocked(r.at, paintSite(r.w))
				w.pointerAsked = true
			}
			return true
		})
	}
}

// paintSites and handlerSites cache method PCs directly by reflect.Type so
// lookups never box a compound key struct onto the heap.
var (
	paintSites   sync.Map // reflect.Type -> uintptr
	handlerSites sync.Map // reflect.Type -> uintptr
)

// paintSite is w's Paint method, which a report names as asking for where
// w drew, for a move changed what it read of the pointer; else, for regions
// merged past telling whose they are, pointerRead.
func paintSite(w Widget) uintptr {
	if w == nil {
		return reflect.ValueOf(pointerRead).Pointer()
	}
	return cachedMethodSite(&paintSites, reflect.TypeOf(w), "Paint", pointerRead)
}

// handlerSite is h's HandlePointer method, which a report names as asking
// for the region a pointer event reached it in; else pointerTouched.
func handlerSite(h PointerHandler) uintptr {
	if h == nil {
		return reflect.ValueOf(pointerTouched).Pointer()
	}
	return cachedMethodSite(&handlerSites, reflect.TypeOf(h), "HandlePointer", pointerTouched)
}

// cachedMethodSite returns the method name of t, or or's PC, cached in cache.
func cachedMethodSite(cache *sync.Map, t reflect.Type, name string, or func()) uintptr {
	if pc, ok := cache.Load(t); ok {
		return pc.(uintptr)
	}
	pc := reflect.ValueOf(or).Pointer()
	if m, ok := t.MethodByName(name); ok {
		pc = m.Func.Pointer()
	}
	cache.Store(t, pc)
	return pc
}

// mostRepaints is how many asked regions a frame keeps apart.
const mostRepaints = 32

// mostPointerReaders is how many widgets that read the pointer a window
// keeps apart, each with what it read: a window shows a tooltip on each of
// many buttons.
const mostPointerReaders = 8192

// fewerRegions merges the nearest of rs, more than mostRepaints of them,
// into half as many, reusing rs without allocating.
func fewerRegions(rs []Rect) []Rect {
	var buf [mostRepaints]Rect
	merged := shape.MergeRegionsInto(buf[:0], rs, shape.CoverRegions(rs), 0, mostRepaints/2)
	return append(rs[:0], merged...)
}

// takeRepaints returns the regions asked for since the last frame, and
// keeps who asked for them as the frame's askers.
func (w *Window) takeRepaints() []Rect {
	w.repaintMu.Lock()
	if len(w.repaints) == 0 {
		w.repaintsBy = w.repaintsBy[:0]
		w.repaintMu.Unlock()
		w.askedBy = w.askedBy[:0]
		return nil
	}
	out := w.repaints
	w.repaints = w.repaintsBuf[:0]
	w.repaintsBuf = out
	w.askedBy = append(w.askedBy[:0], w.repaintsBy...)
	w.repaintsBy = w.repaintsBy[:0]
	w.repaintMu.Unlock()
	return out
}

// noteAskers counts who asked for the regions of the frame running among
// what made it whole, as too much of it changed.
func (w *Window) noteAskers() {
	for _, pc := range w.askedBy {
		noteDirtier(dirtyAsked, pc)
	}
}

// WindowRect returns where r, in the coordinates dst paints in, lies in
// the window, for a widget to hand to RepaintRect later, and false where
// that cannot be told: under a Transform or a shape clip.
func (c *Canvas) WindowRect(r Rect) (Rect, bool) {
	if c == nil || c.space != nil {
		return Rect{}, false
	}
	return r, true
}

// Window returns the Window currently painting into c, or nil under a Probe
// or an offscreen Canvas. Pair it with WindowRect so a widget that caches
// dirty rectangles in a multi-window app repaints only the window it was
// painted in.
func (c *Canvas) Window() *Window {
	if c == nil {
		return nil
	}
	return CurrentWindow()
}
