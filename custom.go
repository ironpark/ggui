package ggui

import (
	"fmt"
	"reflect"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

// Semantics is the accessibility description returned by Handlers.Describe.
// It aliases SemanticsNode so custom nodes and built-in widgets share one type.
type Semantics = SemanticsNode

// ScrollEvent is a wheel or trackpad scroll event delivered to Handlers.Scroll.
type ScrollEvent struct {
	Pos      Point       // pointer position in the node's paint coordinates
	Delta    Point       // scroll distance in logical pixels (from PointerEvent.ScrollBy)
	Scroll   Point       // raw wheel notches or pixel delta
	Pixels   bool        // true for trackpad/touch precise pixel scrolling
	Momentum bool        // true during inertial scrolling
	Step     bool        // true for stepped wheel notches
	Phase    ScrollPhase // gesture phase when reported by the platform
	Mods     Mods        // modifiers held during the scroll
}

// Handlers is a single-record event and accessibility registration passed once
// at mount time via Mount.Handle, incurring zero per-frame allocations.
type Handlers struct {
	Pointer     func(PointerEvent) bool
	Key         func(KeyEvent) bool
	Focus       func(focused bool)
	Hover       func(hovered bool)
	Scroll      func(ScrollEvent) bool
	CaptureDrag bool
	Describe    func() Semantics
	OnAction    func(Action) bool
}

func (h Handlers) hasPointer() bool {
	return h.Pointer != nil || h.Hover != nil || h.Scroll != nil
}

func (h Handlers) hasKey() bool {
	return h.Key != nil || h.Focus != nil
}

func (h Handlers) hasAny() bool {
	return h.hasPointer() || h.hasKey() || h.Describe != nil || h.OnAction != nil
}

// CustomNode is the minimal 2-method protocol implemented by stateful custom
// widgets mounted via Custom. Blueprints stay immutable; the engine creates an
// independent mounted instance per placement.
type CustomNode interface {
	Layout(lc *Layout, c Constraints) Size
	Paint(pc *Paint)
}

// ChildSlot is an opaque handle to a child widget mounted by a CustomNode via
// Mount.Slot. Passing the zero ChildSlot{} to Measure, Place, Child, ChildAt,
// or Update panics. (Named ChildSlot while canvas_retain.go's generic Slot[T]
// remains exported for Canvas.Retain compatibility.)
type ChildSlot struct {
	id   int
	node *customMount
}

// Mount is the mount-time capability passed to Custom's factory function.
// Using a zero or expired Mount panics.
type Mount struct {
	tok      turnToken
	node     *customMount
	keepSlot int
}

func (Mount) isUnformattableHandle() {}

// Slot mounts child widget w into a new opaque ChildSlot owned by this node.
// Panics if m is invalid or w is nil (including typed nils).
func (m *Mount) Slot(w Widget) ChildSlot {
	if m == nil {
		panic("ggui: Mount.Slot called on nil Mount")
	}
	m.tok.mustValid("Mount")
	if isNilWidget(w) {
		panic("ggui: Mount.Slot requires a non-nil child widget")
	}
	entry := &customSlotEntry{
		parent: m.node,
		index:  len(m.node.slots) + 1,
	}
	entry.setWidget(w)
	m.node.slots = append(m.node.slots, entry)
	return ChildSlot{id: entry.index, node: m.node}
}

// Update replaces the child widget held in slot s.
// Panics if m is invalid, s is zero or belongs to another node, or w is nil.
func (m *Mount) Update(s ChildSlot, w Widget) {
	if m == nil {
		panic("ggui: Mount.Update called on nil Mount")
	}
	m.tok.mustValid("Mount")
	if isNilWidget(w) {
		panic("ggui: Mount.Update requires a non-nil child widget")
	}
	entry := m.node.slotEntry(s, "Mount.Update")
	entry.setWidget(w)
}

// Handle registers event and accessibility handlers once on the mounted node.
func (m *Mount) Handle(h Handlers) {
	if m == nil {
		panic("ggui: Mount.Handle called on nil Mount")
	}
	m.tok.mustValid("Mount")
	if !h.hasAny() {
		m.node.handler = nil
		return
	}
	if m.node.handler == nil {
		m.node.handler = &customHandler{id: m.node.key}
	}
	m.node.handler.h = h
}

// Keep persists state *S across rebuilds at this node's mount path and call
// slot, stored on the owning scope and cleaned up when that scope disposes.
func (m *Mount) Keep[S any](init func() S) *S {
	if m == nil {
		panic("ggui: Mount.Keep called on nil Mount")
	}
	m.tok.mustValid("Mount")
	if init == nil {
		panic("ggui: Mount.Keep requires a non-nil init function")
	}
	slot := m.keepSlot
	m.keepSlot++
	k := keepKey{
		mount: m.node.key,
		slot:  slot,
		typ:   reflect.TypeFor[S](),
	}
	store := m.node.world.keepStoreFor(m.node.scopeOwner)
	if existing, ok := store.entries[k]; ok {
		return existing.(*S)
	}
	var val S
	reactive.WithOwner(m.node.scopeOwner, func() {
		val = Untrack(init)
	})
	ptr := new(S)
	*ptr = val
	store.entries[k] = ptr
	return ptr
}

// OnCleanup registers fn to run when this mounted node is unmounted or replaced.
func (m *Mount) OnCleanup(fn func()) {
	if m == nil {
		panic("ggui: Mount.OnCleanup called on nil Mount")
	}
	m.tok.mustValid("Mount")
	if fn == nil {
		panic("ggui: Mount.OnCleanup requires a non-nil callback")
	}
	if m.node.mountOwner != nil {
		reactive.WithOwner(m.node.mountOwner, func() {
			OnCleanup(fn)
		})
		return
	}
	m.node.cleanups = append(m.node.cleanups, fn)
}

// Port returns a goroutine-safe Port bound to this node's mount lifetime.
func (m *Mount) Port() Port {
	if m == nil {
		panic("ggui: Mount.Port called on nil Mount")
	}
	m.tok.mustValid("Mount")
	owner := m.node.mountOwner
	post := loopTryPost(owner)
	if post == nil {
		if l := runningLoop(); l != nil && !l.closed {
			post = l.tryPost
		}
	}
	return Port{owner: owner, post: post}
}

// Build returns a Build capability bound to this node's mount lifetime for
// registering Effects, Watches, Stores, and cleanups during mount.
func (m *Mount) Build() Build {
	if m == nil {
		panic("ggui: Mount.Build called on nil Mount")
	}
	m.tok.mustValid("Mount")
	return Build{tok: m.tok, owner: m.node.mountOwner}
}

// Tween creates a float64 TweenValue owned by this node's mount lifetime.
func (m *Mount) Tween(v float64, d time.Duration) *TweenValue[float64] {
	if m == nil {
		panic("ggui: Mount.Tween called on nil Mount")
	}
	m.tok.mustValid("Mount")
	var tv *TweenValue[float64]
	reactive.WithOwner(m.node.mountOwner, func() {
		tv = Tween(v, d)
	})
	return tv
}

// Spring creates a float64 SpringValue owned by this node's mount lifetime.
func (m *Mount) Spring(v float64) *SpringValue[float64] {
	if m == nil {
		panic("ggui: Mount.Spring called on nil Mount")
	}
	m.tok.mustValid("Mount")
	var sv *SpringValue[float64]
	reactive.WithOwner(m.node.mountOwner, func() {
		sv = Spring(v)
	})
	return sv
}

// Layout is the layout-pass context passed to CustomNode.Layout. Reads through
// Layout.Get subscribe on the Layout channel (changes trigger Layout + Paint),
// and Absent and Baseline are automatically derived from Measure/Place records.
type Layout struct {
	tok         turnToken
	node        *customMount
	env         Env
	present     bool
	hasBaseline bool
	baseline    float64
}

func (Layout) isUnformattableHandle() {}

// Measure measures slot s under c, enforces parent constraint bounds by
// returning c.Constrain(sz), and records the child's size, absent state, and
// baseline for auto-derivation.
func (lc *Layout) Measure(s ChildSlot, c Constraints) Size {
	if lc == nil {
		panic("ggui: Layout.Measure called on nil Layout")
	}
	lc.tok.mustValid("Layout")
	entry := lc.node.slotEntry(s, "Layout.Measure")
	sz, absent, base, hasBase := entry.measure(c, lc.env)
	sz = c.Constrain(sz)
	entry.measured = true
	entry.size = sz
	entry.absent = absent
	entry.baseline = base
	entry.hasBaseline = hasBase
	return sz
}

// Place records slot s's origin relative to this node's origin.
func (lc *Layout) Place(s ChildSlot, pt Point) {
	if lc == nil {
		panic("ggui: Layout.Place called on nil Layout")
	}
	lc.tok.mustValid("Layout")
	entry := lc.node.slotEntry(s, "Layout.Place")
	entry.placed = true
	entry.origin = pt
}

// Present marks this node as non-absent even when it has no present children
// (for example a leaf visual such as a dial, icon, or spacer).
func (lc *Layout) Present() {
	if lc == nil {
		panic("ggui: Layout.Present called on nil Layout")
	}
	lc.tok.mustValid("Layout")
	lc.present = true
}

// Baseline sets an explicit baseline offset from the top of this node's rect,
// overriding automatic child baseline derivation.
func (lc *Layout) Baseline(y float64) {
	if lc == nil {
		panic("ggui: Layout.Baseline called on nil Layout")
	}
	lc.tok.mustValid("Layout")
	lc.hasBaseline = true
	lc.baseline = y
}

// Get reads src on the Layout channel (using the current layout Env). Changes
// to src invalidate Layout and trigger both Layout and Paint.
func (lc *Layout) Get[T any](src Source[T]) T {
	if lc == nil {
		panic("ggui: Layout.Get called on nil Layout")
	}
	lc.tok.mustValid("Layout")
	if src == nil {
		panic("ggui: Layout.Get requires a non-nil Source")
	}
	return withRead(lc.env, true, func(r Read) T { return r.Get(src) })
}

// Env returns the current layout Env.
func (lc *Layout) Env() Env {
	if lc == nil {
		panic("ggui: Layout.Env called on nil Layout")
	}
	lc.tok.mustValid("Layout")
	return lc.env
}

// Paint is the paint-pass context passed to CustomNode.Paint. Reads through
// Paint.Get subscribe on the Paint channel: changes mark only this node's rect
// damaged for partial repaint and run Layout zero times.
type Paint struct {
	tok      turnToken
	node     *customMount
	dst      *Canvas
	rect     Rect
	winRect  Rect
	env      Env
	recordFn func(reactive.LayoutSource, uint64)
}

func (Paint) isUnformattableHandle() {}

// Canvas returns the active Canvas for drawing.
func (pc *Paint) Canvas() *Canvas {
	if pc == nil {
		panic("ggui: Paint.Canvas called on nil Paint")
	}
	pc.tok.mustValid("Paint")
	return pc.dst
}

// Rect returns the node's assigned Rect in Canvas coordinates.
func (pc *Paint) Rect() Rect {
	if pc == nil {
		panic("ggui: Paint.Rect called on nil Paint")
	}
	pc.tok.mustValid("Paint")
	return pc.rect
}

// Env returns the Env under which this node was laid out.
func (pc *Paint) Env() Env {
	if pc == nil {
		panic("ggui: Paint.Env called on nil Paint")
	}
	pc.tok.mustValid("Paint")
	return pc.env
}

// Child paints slot s at the origin recorded by Layout.Place via Canvas.Paint.
// Panics if s is invalid or was not both measured and placed.
func (pc *Paint) Child(s ChildSlot) {
	if pc == nil {
		panic("ggui: Paint.Child called on nil Paint")
	}
	pc.tok.mustValid("Paint")
	entry := pc.node.slotEntry(s, "Paint.Child")
	if !entry.measured || !entry.placed {
		panic("ggui: Paint.Child called on slot that was not measured and placed")
	}
	childRect := Rct(pc.rect.Origin.Add(entry.origin), entry.size)
	entry.paint(pc.dst, childRect)
}

// ChildAt paints slot s at explicit relative offset pt via Canvas.Paint.
// Panics if s is invalid or was not measured.
func (pc *Paint) ChildAt(s ChildSlot, pt Point) {
	if pc == nil {
		panic("ggui: Paint.ChildAt called on nil Paint")
	}
	pc.tok.mustValid("Paint")
	entry := pc.node.slotEntry(s, "Paint.ChildAt")
	if !entry.measured {
		panic("ggui: Paint.ChildAt called on slot that was not measured")
	}
	childRect := Rct(pc.rect.Origin.Add(pt), entry.size)
	entry.paint(pc.dst, childRect)
}

// Get reads src on the Paint channel (using the node's Env) and registers a
// paint-channel dependency on this node's window Rect so changes to src alone
// trigger partial damage repaint without running Layout.
func (pc *Paint) Get[T any](src Source[T]) T {
	if pc == nil {
		panic("ggui: Paint.Get called on nil Paint")
	}
	pc.tok.mustValid("Paint")
	if src == nil {
		panic("ggui: Paint.Get requires a non-nil Source")
	}
	var out T
	if pc.recordFn == nil {
		bounds := pc.winRect
		pc.recordFn = func(dep reactive.LayoutSource, version uint64) {
			recordPaintReadVersion(bounds, dep, version)
		}
	}
	reactive.Measure(pc.recordFn, func() {
		out = withRead(pc.env, true, func(r Read) T { return r.Get(src) })
	})
	return out
}

// --- Blueprints: Custom and Leaf ---

var blueprintSeq atomic.Uint64

type customMountable interface {
	blueprintID() uint64
	instantiate(m *Mount) CustomNode
}

type customBlueprint[N CustomNode] struct {
	id    uint64
	mount func(m *Mount) N
}

// Custom builds an immutable Widget blueprint backed by a stateful CustomNode.
// Placing the same Widget value multiple times (for example Row(a, sep, b, sep))
// mounts independent instances with isolated state, rects, and handlers.
func Custom[N CustomNode](mount func(m *Mount) N) Widget {
	if mount == nil {
		panic("ggui: Custom requires a non-nil mount function")
	}
	return customBlueprint[N]{
		id:    blueprintSeq.Add(1),
		mount: mount,
	}
}

func (b customBlueprint[N]) blueprintID() uint64 { return b.id }

func (b customBlueprint[N]) instantiate(m *Mount) CustomNode {
	return b.mount(m)
}

func (b customBlueprint[N]) Layout(c Constraints, env Env) Size {
	w := activeWorld()
	cm := w.resolveCustomMountForLayout(b, env)
	return cm.layout(c, env)
}

func (b customBlueprint[N]) Paint(dst *Canvas, r Rect) {
	w := activeWorld()
	cm := w.resolveCustomMountForPaint(b, dst, r)
	if cm == nil {
		// Bare Paint without prior Layout (unusual, e.g. synthetic test).
		cm = w.resolveCustomMountForLayout(b, CurrentEnv())
	}
	cm.paint(dst, r)
}

func (b customBlueprint[N]) Baseline() (float64, bool) {
	if cm := activeWorld().lastCustom(b.id); cm != nil {
		return cm.baseline, cm.hasBaseline
	}
	return 0, false
}

func (b customBlueprint[N]) Vacant() bool {
	if cm := activeWorld().lastCustom(b.id); cm != nil {
		return cm.absent
	}
	return false
}

// Leaf builds an immutable Widget blueprint from stateless layout and paint
// callbacks. paint may be nil for invisible spacers or layout-only nodes.
func Leaf(layout func(lc *Layout, c Constraints) Size, paint func(pc *Paint)) Widget {
	if layout == nil {
		panic("ggui: Leaf requires a non-nil layout function")
	}
	return Custom(func(*Mount) *leafNode {
		return &leafNode{layout: layout, paint: paint}
	})
}

type leafNode struct {
	layout func(lc *Layout, c Constraints) Size
	paint  func(pc *Paint)
}

func (n *leafNode) Layout(lc *Layout, c Constraints) Size {
	return n.layout(lc, c)
}

func (n *leafNode) Paint(pc *Paint) {
	if n.paint != nil {
		n.paint(pc)
	}
}

// --- Stable ---

type stableID struct{}

type stableEnvVal struct {
	id    *stableID
	owner *reactive.Computation
}

var stableEnvKey = NewEnvKey[stableEnvVal]("stableIdentity")

// StableWidget preserves a subtree's mount identity, Mount.Keep state, and
// keyboard focus across structural nesting depth changes (such as switching
// branches in Responsive or If). Construct one with Stable.
type StableWidget struct {
	id    *stableID
	owner *reactive.Computation
	child Widget
}

// Stable wraps child with a stable mount identity that survives structural
// nesting depth changes across branches. Panics if child is nil or typed-nil.
func Stable(child Widget) Widget {
	if isNilWidget(child) {
		panic("ggui: Stable requires a non-nil child widget")
	}
	return StableWidget{
		id:    &stableID{},
		owner: reactive.CurrentOwner(),
		child: child,
	}
}

func (s StableWidget) resolveOwner() *reactive.Computation {
	if s.owner != nil && !s.owner.Disposed() {
		return s.owner
	}
	if l := runningLoop(); l != nil && l.owner != nil {
		return l.owner
	}
	return reactive.CurrentOwner()
}

// Layout implements Widget.
func (s StableWidget) Layout(c Constraints, env Env) Size {
	w := activeWorld()
	owner := s.resolveOwner()
	w.resetLayoutOcc(s.id)
	innerEnv := env.With(stableEnvKey, stableEnvVal{id: s.id, owner: owner})
	return s.child.Layout(c, innerEnv)
}

// Paint implements Widget.
func (s StableWidget) Paint(dst *Canvas, r Rect) {
	w := activeWorld()
	prev := w.pushPaintStable(s.id)
	defer w.popPaintStable(prev)
	dst.Paint(s.child, r)
}

// Baseline implements Baseliner: the child's.
func (s StableWidget) Baseline() (float64, bool) { return BaselineOf(s.child) }

// Vacant implements Vacant: the child's.
func (s StableWidget) Vacant() bool { return IsVacant(s.child) }

// ProxyChild implements ProxyWidget so RoleOf transparently sees through Stable.
func (s StableWidget) ProxyChild() Widget { return s.child }

// --- Mounted Node Runtime ---

type mountKey struct {
	parent any
	index  int
}

type keepKey struct {
	mount mountKey
	slot  int
	typ   reflect.Type
}

type keepStore struct {
	entries map[keepKey]any
}

type customMount struct {
	world      *world
	key        mountKey
	bpID       uint64
	scopeOwner *reactive.Computation
	mountOwner *reactive.Computation
	dispose    func()
	cleanups   []func()

	node    CustomNode
	handler *customHandler
	slots   []*customSlotEntry

	size        Size
	absent      bool
	baseline    float64
	hasBaseline bool
	lastEnv     Env
	hasEnv      bool
	lastWinRect Rect
}

func (cm *customMount) slotEntry(s ChildSlot, caller string) *customSlotEntry {
	if s.node == nil || s.id <= 0 {
		panic("ggui: " + caller + " called with zero or invalid Slot")
	}
	if s.node != cm || s.id > len(cm.slots) {
		panic("ggui: " + caller + " called with Slot belonging to another node")
	}
	return cm.slots[s.id-1]
}

func (cm *customMount) runMount(bp customMountable) {
	tok := newTurnToken()
	defer tok.expire()
	m := &Mount{tok: tok, node: cm}
	if cm.scopeOwner != nil && !cm.scopeOwner.Disposed() {
		reactive.WithOwner(cm.scopeOwner, func() {
			cm.dispose = reactive.Root(func() {
				cm.mountOwner = reactive.CurrentOwner()
				cm.node = Untrack(func() CustomNode { return bp.instantiate(m) })
			})
		})
	} else {
		cm.node = Untrack(func() CustomNode { return bp.instantiate(m) })
	}
}

func (cm *customMount) destroy() {
	for _, s := range cm.slots {
		s.destroy()
	}
	cm.slots = nil
	if cm.dispose != nil {
		d := cm.dispose
		cm.dispose = nil
		d()
	}
	for i := len(cm.cleanups) - 1; i >= 0; i-- {
		cm.cleanups[i]()
	}
	cm.cleanups = nil
}

func (cm *customMount) layout(c Constraints, env Env) Size {
	for _, s := range cm.slots {
		s.measured = false
		s.placed = false
		s.origin = Point{}
		s.size = Size{}
		s.absent = false
		s.baseline = 0
		s.hasBaseline = false
	}
	cm.lastEnv = env
	cm.hasEnv = true

	tok := newTurnToken()
	lc := Layout{tok: tok, node: cm, env: env}
	var sz Size
	func() {
		defer tok.expire()
		sz = cm.node.Layout(&lc, c)
	}()
	sz = c.Constrain(sz)
	cm.size = sz

	// Auto-derive Absent: absent iff !lc.present and no measured slot is present.
	if lc.present {
		cm.absent = false
	} else {
		anyPresent := false
		for _, s := range cm.slots {
			if s.measured && !s.absent {
				anyPresent = true
				break
			}
		}
		cm.absent = !anyPresent
	}

	// Auto-derive Baseline: explicit override wins; else first measured non-absent
	// child with a baseline, offset by its placed Y.
	if lc.hasBaseline {
		cm.baseline = lc.baseline
		cm.hasBaseline = true
	} else {
		cm.baseline = 0
		cm.hasBaseline = false
		for _, s := range cm.slots {
			if s.measured && !s.absent && s.hasBaseline {
				cm.baseline = s.baseline + s.origin.Y
				cm.hasBaseline = true
				break
			}
		}
	}

	cm.world.setLastCustom(cm.bpID, cm)
	return sz
}

func (cm *customMount) paint(dst *Canvas, r Rect) {
	winRect := r
	if dst != nil {
		winRect = dst.toWindow(r)
	}
	if dst == nil || !dst.fs().partial {
		cm.lastWinRect = winRect
	}

	if cm.hasEnv {
		defer enterEnv(cm.lastEnv).leave()
	}

	ch := cm.handler
	if dst != nil && ch != nil {
		needPtr := ch.h.hasPointer()
		needKey := ch.h.hasKey()
		if needPtr || needKey {
			var reg hitRegion
			if needPtr {
				reg.pointer = ch
			}
			if needKey {
				reg.key = ch
			}
			dst.add(dst.region(r, ch, reg))
		}
	}

	runPaint := func(c *Canvas) {
		tok := newTurnToken()
		defer tok.expire()
		pc := Paint{
			tok:     tok,
			node:    cm,
			dst:     c,
			rect:    r,
			winRect: winRect,
			env:     cm.lastEnv,
		}
		cm.node.Paint(&pc)
	}

	if dst != nil && ch != nil && ch.h.Describe != nil {
		dst.DescribeNode(r, ch, runPaint)
	} else {
		runPaint(dst)
	}
}

// customSlotEntry holds a child widget mounted into a CustomNode's Slot.
type customSlotEntry struct {
	parent      *customMount
	index       int
	widget      Widget
	childMount  *customMount // non-nil when widget is a direct customMountable
	adapter     slotMountAdapter
	measured    bool
	placed      bool
	origin      Point
	size        Size
	absent      bool
	baseline    float64
	hasBaseline bool
}

// slotMountAdapter lets Canvas.Paint drive a slot-owned *customMount directly
// without ambiguity even when the same blueprint is mounted in multiple slots.
type slotMountAdapter struct {
	cm *customMount
}

func (a *slotMountAdapter) Layout(c Constraints, env Env) Size { return a.cm.layout(c, env) }
func (a *slotMountAdapter) Paint(dst *Canvas, r Rect)          { a.cm.paint(dst, r) }
func (a *slotMountAdapter) Baseline() (float64, bool)          { return a.cm.baseline, a.cm.hasBaseline }
func (a *slotMountAdapter) Vacant() bool                       { return a.cm.absent }

func (e *customSlotEntry) setWidget(w Widget) {
	if cm, ok := w.(customMountable); ok {
		if e.childMount != nil && e.childMount.bpID == cm.blueprintID() {
			e.widget = w
			return
		}
		if e.childMount != nil {
			e.childMount.destroy()
			e.childMount = nil
		}
		child := &customMount{
			world:      e.parent.world,
			key:        mountKey{parent: e.parent.key, index: e.index},
			bpID:       cm.blueprintID(),
			scopeOwner: e.parent.scopeOwner,
		}
		child.runMount(cm)
		e.childMount = child
		e.adapter.cm = child
		e.widget = w
		return
	}
	if e.childMount != nil {
		e.childMount.destroy()
		e.childMount = nil
		e.adapter.cm = nil
	}
	e.widget = w
}

func (e *customSlotEntry) destroy() {
	if e.childMount != nil {
		e.childMount.destroy()
		e.childMount = nil
		e.adapter.cm = nil
	}
	e.widget = nil
}

func (e *customSlotEntry) measure(c Constraints, env Env) (Size, bool, float64, bool) {
	if e.childMount != nil {
		sz := e.childMount.layout(c, env)
		return sz, e.childMount.absent, e.childMount.baseline, e.childMount.hasBaseline
	}
	sz := e.widget.Layout(c, env)
	base, hasBase := BaselineOf(e.widget)
	return sz, IsVacant(e.widget), base, hasBase
}

func (e *customSlotEntry) paint(dst *Canvas, r Rect) {
	if e.childMount != nil {
		dst.Paint(&e.adapter, r)
		return
	}
	dst.Paint(e.widget, r)
}

// --- Single-record Handler Adapter (allocated once at mount) ---

type customHandler struct {
	id              any
	h               Handlers
	hovered         bool
	focused         bool
	lastKeyConsumed bool
}

var (
	_ PointerHandler    = (*customHandler)(nil)
	_ KeyHandler        = (*customHandler)(nil)
	_ KeyConsumer       = (*customHandler)(nil)
	_ DragCapturer      = (*customHandler)(nil)
	_ TouchDragCapturer = (*customHandler)(nil)
	_ Describer         = (*customHandler)(nil)
	_ Semantic          = (*customHandler)(nil)
	_ Actor             = (*customHandler)(nil)
	_ Identified        = (*customHandler)(nil)
	_ Adopter           = (*customHandler)(nil)
)

func (ch *customHandler) HitID() any             { return ch.id }
func (ch *customHandler) CaptureDrag() bool      { return ch.h.CaptureDrag }
func (ch *customHandler) CaptureTouchDrag() bool { return ch.h.CaptureDrag }

func (ch *customHandler) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerEnter:
		if !ev.Inner && !ch.hovered {
			ch.hovered = true
			if ch.h.Hover != nil {
				ch.h.Hover(true)
			}
		}
		if ch.h.Pointer != nil {
			if ch.h.Pointer(ev) {
				return true
			}
		}
		return ch.h.Hover != nil && !ev.Inner
	case PointerExit:
		if ch.hovered {
			ch.hovered = false
			if ch.h.Hover != nil {
				ch.h.Hover(false)
			}
		}
		if ch.h.Pointer != nil {
			return ch.h.Pointer(ev)
		}
		return ch.h.Hover != nil
	case PointerMove:
		if ch.h.Pointer != nil {
			if ch.h.Pointer(ev) {
				return true
			}
		}
		return ch.h.Hover != nil && !ev.Inner
	case PointerScroll:
		if ch.h.Scroll != nil {
			sev := ScrollEvent{
				Pos:      ev.Pos,
				Delta:    ev.ScrollBy(),
				Scroll:   ev.Scroll,
				Pixels:   ev.ScrollPixels,
				Momentum: ev.ScrollMomentum,
				Step:     ev.ScrollStep,
				Phase:    ev.ScrollPhase,
				Mods:     ev.Mods,
			}
			if ch.h.Scroll(sev) {
				return true
			}
		}
		if ch.h.Pointer != nil {
			return ch.h.Pointer(ev)
		}
		return false
	default:
		if ch.h.Pointer != nil {
			return ch.h.Pointer(ev)
		}
		return false
	}
}

func (ch *customHandler) HandleKey(ev KeyEvent) {
	ch.lastKeyConsumed = false
	switch ev.Kind {
	case KeyFocus:
		if !ch.focused {
			ch.focused = true
			if ch.h.Focus != nil {
				ch.h.Focus(true)
			}
		}
	case KeyBlur:
		if ch.focused {
			ch.focused = false
			if ch.h.Focus != nil {
				ch.h.Focus(false)
			}
		}
	default:
		if ch.h.Key != nil {
			ch.lastKeyConsumed = ch.h.Key(ev)
		}
	}
}

func (ch *customHandler) ConsumesKey(KeyEvent) bool {
	return ch.lastKeyConsumed
}

func (ch *customHandler) Describe() SemanticsNode {
	if ch.h.Describe != nil {
		return ch.h.Describe()
	}
	return SemanticsNode{}
}

func (ch *customHandler) Semantics() (Role, string) {
	if ch.h.Describe != nil {
		d := ch.h.Describe()
		return d.Role, d.Name
	}
	return "", ""
}

func (ch *customHandler) Act(a Action) bool {
	if ch.h.OnAction != nil {
		return ch.h.OnAction(a)
	}
	return false
}

func (ch *customHandler) Adopt(prev any) {
	if p, ok := prev.(*customHandler); ok {
		ch.hovered = p.hovered
		ch.focused = p.focused
	}
}

// --- World Mount & Keep Registry ---

type customRegistry struct {
	mounts       map[mountKey]*customMount
	byScope      map[*reactive.Computation][]mountKey
	keeps        map[*reactive.Computation]*keepStore
	scopeWatched map[*reactive.Computation]bool
	lastByBP     map[uint64]*customMount
	layoutOcc    map[any]int
	paintOcc     map[any]int
}

func (w *world) ensureCustomReg() *customRegistry {
	if w.custom == nil {
		w.custom = &customRegistry{
			mounts:       make(map[mountKey]*customMount),
			byScope:      make(map[*reactive.Computation][]mountKey),
			keeps:        make(map[*reactive.Computation]*keepStore),
			scopeWatched: make(map[*reactive.Computation]bool),
			lastByBP:     make(map[uint64]*customMount),
			layoutOcc:    make(map[any]int),
			paintOcc:     make(map[any]int),
		}
	}
	return w.custom
}

func (w *world) beginLayoutPass() {
	if w.custom != nil {
		clear(w.custom.layoutOcc)
	}
	w.inLayoutPass = true
}

func (w *world) endLayoutPass() {
	w.inLayoutPass = false
}

func (w *world) resetLayoutOcc(parent any) {
	if w.custom != nil {
		delete(w.custom.layoutOcc, parent)
	}
}

type paintPassToken struct {
	inPaintPass bool
	paintCache  any
	paintStable any
}

func (w *world) beginPaintPass(rootCache any) paintPassToken {
	prev := w.paintPass
	if w.custom != nil {
		clear(w.custom.paintOcc)
	}
	w.paintPass = paintPassToken{
		inPaintPass: true,
		paintCache:  rootCache,
	}
	return prev
}

func (w *world) endPaintPass(prev paintPassToken) {
	w.paintPass = prev
}

func (w *world) pushPaintCache(cache any) any {
	prev := w.paintPass.paintCache
	w.paintPass.paintCache = cache
	if w.custom != nil {
		delete(w.custom.paintOcc, cache)
	}
	return prev
}

func (w *world) popPaintCache(prev any) {
	w.paintPass.paintCache = prev
}

func (w *world) pushPaintStable(stable any) any {
	prev := w.paintPass.paintStable
	w.paintPass.paintStable = stable
	if w.custom != nil {
		delete(w.custom.paintOcc, stable)
	}
	return prev
}

func (w *world) popPaintStable(prev any) {
	w.paintPass.paintStable = prev
}

func (w *world) activePaintParent() any {
	if w.paintPass.paintStable != nil {
		return w.paintPass.paintStable
	}
	return w.paintPass.paintCache
}

func (w *world) watchScope(owner *reactive.Computation) {
	if owner == nil || owner.Disposed() {
		return
	}
	r := w.ensureCustomReg()
	if r.scopeWatched[owner] {
		return
	}
	r.scopeWatched[owner] = true
	reactive.WithOwner(owner, func() {
		OnCleanup(func() {
			w.disposeScope(owner)
		})
	})
}

func (w *world) disposeScope(owner *reactive.Computation) {
	if w.custom == nil {
		return
	}
	r := w.custom
	delete(r.scopeWatched, owner)
	delete(r.keeps, owner)
	keys := r.byScope[owner]
	delete(r.byScope, owner)
	for _, k := range keys {
		if cm, ok := r.mounts[k]; ok && cm.scopeOwner == owner {
			delete(r.mounts, k)
			if r.lastByBP[cm.bpID] == cm {
				delete(r.lastByBP, cm.bpID)
			}
			cm.destroy()
		}
	}
}

func (w *world) keepStoreFor(owner *reactive.Computation) *keepStore {
	r := w.ensureCustomReg()
	w.watchScope(owner)
	st := r.keeps[owner]
	if st == nil {
		st = &keepStore{entries: make(map[keepKey]any)}
		r.keeps[owner] = st
	}
	return st
}

func (w *world) setLastCustom(bpID uint64, cm *customMount) {
	r := w.ensureCustomReg()
	r.lastByBP[bpID] = cm
}

func (w *world) lastCustom(bpID uint64) *customMount {
	if w.custom == nil {
		return nil
	}
	return w.custom.lastByBP[bpID]
}

func (w *world) resolveMountContext(env Env) (parent any, scopeOwner *reactive.Computation) {
	if st, ok := env.Get(stableEnvKey); ok && st.id != nil {
		return st.id, st.owner
	}
	if c, ok := env.Get(cacheOwner); ok && c != nil {
		owner := c.scopeOwner
		if owner == nil {
			if l := runningLoop(); l != nil {
				owner = l.owner
			} else {
				owner = reactive.CurrentOwner()
			}
		}
		return c, owner
	}
	if l := runningLoop(); l != nil {
		return l, l.owner
	}
	return nil, reactive.CurrentOwner()
}

func (w *world) resolveCustomMountForLayout(bp customMountable, env Env) *customMount {
	r := w.ensureCustomReg()
	parent, scopeOwner := w.resolveMountContext(env)
	occ := 0
	if w.inLayoutPass {
		occ = r.layoutOcc[parent]
		r.layoutOcc[parent] = occ + 1
	}
	key := mountKey{parent: parent, index: occ}
	bpID := bp.blueprintID()
	sameScope := false
	if existing, ok := r.mounts[key]; ok {
		if existing.bpID == bpID && existing.scopeOwner == scopeOwner {
			return existing
		}
		sameScope = existing.scopeOwner == scopeOwner
		existing.destroy()
	}
	cm := &customMount{
		world:      w,
		key:        key,
		bpID:       bpID,
		scopeOwner: scopeOwner,
	}
	r.mounts[key] = cm
	w.watchScope(scopeOwner)
	if !sameScope {
		r.byScope[scopeOwner] = append(r.byScope[scopeOwner], key)
	}
	cm.runMount(bp)
	return cm
}

func (w *world) resolveCustomMountForPaint(bp customMountable, dst *Canvas, rect Rect) *customMount {
	if w.custom == nil {
		return nil
	}
	r := w.custom
	bpID := bp.blueprintID()
	parent := w.activePaintParent()

	// On a partial paint pass, skipped siblings would shift occurrence indices;
	// match the mount by its window Rect from the last whole paint first.
	if dst != nil && dst.fs().partial {
		winRect := dst.toWindow(rect)
		for k, cm := range r.mounts {
			if k.parent == parent && cm.bpID == bpID && cm.lastWinRect == winRect {
				return cm
			}
		}
	}

	occ := 0
	if w.paintPass.inPaintPass {
		occ = r.paintOcc[parent]
		r.paintOcc[parent] = occ + 1
	}
	key := mountKey{parent: parent, index: occ}
	if cm, ok := r.mounts[key]; ok && cm.bpID == bpID {
		return cm
	}
	// Fallback: if painted standalone without beginPaintPass, return last laid out mount.
	if cm := r.lastByBP[bpID]; cm != nil {
		return cm
	}
	return nil
}

// formatCustomMismatch formats strict-oracle diagnostic info (used in probe.go).
func formatRect(r Rect) string {
	return fmt.Sprintf("(%.2f,%.2f %.2fx%.2f)", r.Origin.X, r.Origin.Y, r.Size.W, r.Size.H)
}
