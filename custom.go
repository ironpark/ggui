package ggui

import (
	"fmt"
	"reflect"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// Semantics is the accessibility description returned by Handlers.Describe.
// It aliases SemanticsNode so custom nodes and built-in widgets share one type.
type Semantics = SemanticsNode

// ScrollEvent is a wheel or trackpad scroll event delivered to Handlers.Scroll.
type ScrollEvent struct {
	// Pos is the scroll event's position, in the same coordinates as the
	// Rect the node paints in, pc.Rect(): window coordinates, unless the
	// node paints under a Transform (a Scroll's OverscrollStretch among
	// them), as for PointerEvent.Pos. It is not relative to the node. An
	// enclosing Scroll moves the node's Rect, not Pos, so Pos minus the
	// pc.Rect().Origin kept from Paint is the point in the node, with no
	// scroll offset to adjust for. A touch pan, and the fling after it,
	// report where the pan started rather than where the finger is.
	Pos Point
	// Delta and Scroll are turned for Shift+wheel as PointerEvent's are:
	// a vertical scroll with Shift alone held arrives in X. See
	// PointerEvent.Mods.
	Delta    Point       // scroll distance in logical pixels (from PointerEvent.ScrollBy)
	Scroll   Point       // wheel notches or pixel delta
	Pixels   bool        // true for trackpad/touch precise pixel scrolling
	Momentum bool        // true during inertial scrolling
	Step     bool        // true for stepped wheel notches
	Phase    ScrollPhase // gesture phase when reported by the platform
	Mods     Mods        // modifiers held during the scroll
}

// Handlers is a single-record event and accessibility registration passed once
// at mount time via Mount.Handle, incurring zero per-frame allocations.
// Pointer and Scroll get positions in the coordinates the node paints in,
// those of pc.Rect(), not relative to the node; see ScrollEvent.Pos.
// A Pointer that takes a down should also handle PointerCancel to end
// any drag when capture is lost, including after the node was removed.
type Handlers struct {
	Pointer     func(UI, PointerEvent) bool
	Key         func(UI, KeyEvent) bool
	Activate    func(UI)
	Focus       func(focused bool)
	Hover       func(hovered bool)
	Scroll      func(ScrollEvent) bool
	CaptureDrag bool
	Describe    func() Semantics
	OnAction    func(SemanticsAction) bool
}

func (h Handlers) hasPointer() bool {
	return h.Pointer != nil || h.Hover != nil || h.Scroll != nil || h.Activate != nil
}

func (h Handlers) hasKey() bool {
	return h.Key != nil || h.Focus != nil || h.Activate != nil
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
	sc       *reactive.Scope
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
		m.node.handler = &customHandler{id: m.node.key, cm: m.node}
	}
	m.node.handler.cm = m.node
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
		mount:    m.node.key,
		funcPC:   m.node.funcPC,
		nodeType: m.node.nodeType,
		slot:     slot,
		typ:      reflect.TypeFor[S](),
	}
	store := m.node.world.keepStoreFor(m.node.scopeOwner)
	if !m.node.freshKeep {
		if existing, ok := store.entries[k]; ok {
			return existing.(*S)
		}
	}
	var val S
	reactive.WithOwner(m.node.scopeOwner, func() {
		val = reactive.Untrack(init)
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
			reactive.OnCleanup(fn)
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
// registering Effects, Watches, Stores, Present, and cleanups during mount.
func (m *Mount) Build() Build {
	if m == nil {
		panic("ggui: Mount.Build called on nil Mount")
	}
	m.tok.mustValid("Mount")
	return Build{tok: m.tok, sc: m.sc, owner: m.node.mountOwner, env: m.node.liveEnvOf}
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
	sc          *reactive.Scope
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
	if _, ok := src.(*funcBinding[T]); ok {
		return readSourceScoped(lc.sc, lc.env, src)
	}
	if _, ok := src.(reactive.Contextual[T]); ok {
		return readSourceScoped(lc.sc, lc.env, src)
	}
	return reactive.GetIn(lc.tok.activeScope(lc.sc), src)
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
	sc       *reactive.Scope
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
	if pc.recordFn == nil {
		if pc.node != nil {
			if pc.node.paintRecordFn == nil {
				pc.node.paintRecordFn = pc.node.recordPaintDep
			}
			pc.recordFn = pc.node.paintRecordFn
		} else {
			bounds := pc.winRect
			pc.recordFn = func(dep reactive.LayoutSource, version uint64) {
				recordPaintReadVersion(bounds, dep, version)
			}
		}
	}
	mg := reactive.BeginMeasure(pc.recordFn, false)
	defer mg.End()
	if _, ok := src.(*funcBinding[T]); ok {
		return readSourceScoped(pc.sc, pc.env, src)
	}
	if _, ok := src.(reactive.Contextual[T]); ok {
		return readSourceScoped(pc.sc, pc.env, src)
	}
	sc := pc.tok.activeScope(pc.sc)
	return reactive.GetIn(sc, src)
}

// --- Blueprints: Custom and Leaf ---

var blueprintSeq atomic.Uint64

type customMountable interface {
	blueprintID() uint64
	blueprintFuncPC() uintptr
	blueprintNodeType() reflect.Type
	blueprintKey() any
	instantiate(m *Mount) CustomNode
}

// CustomWidget is an immutable Widget blueprint backed by a stateful CustomNode.
// Placing the same CustomWidget value multiple times (for example Row(a, sep, b, sep))
// mounts independent instances with isolated state, rects, and handlers.
type CustomWidget struct {
	widgetseal.Impl
	id       uint64
	funcPC   uintptr
	nodeType reflect.Type
	mount    func(m *Mount) CustomNode
	userKey  any
	maker    *reactive.Computation // the build that made it, in a ggui_debug build; see watchMaker
}

// Custom builds an immutable CustomWidget blueprint backed by a stateful CustomNode.
// Placing the same CustomWidget value multiple times (for example Row(a, sep, b, sep))
// mounts independent instances with isolated state, rects, and handlers.
func Custom[N CustomNode](mount func(m *Mount) N) CustomWidget {
	if mount == nil {
		panic("ggui: Custom requires a non-nil mount function")
	}
	b := CustomWidget{
		id:       blueprintSeq.Add(1),
		funcPC:   reflect.ValueOf(mount).Pointer(),
		nodeType: reflect.TypeFor[N](),
		mount: func(m *Mount) CustomNode {
			return mount(m)
		},
	}
	if reactive.Debug {
		b.maker = reactive.CurrentOwner()
	}
	return b
}

// Key assigns a comparable explicit identity key to this CustomWidget placement
// so its mount identity and Mount.Keep state stay stable even if sibling indices shift.
func (b CustomWidget) Key(k any) CustomWidget {
	if k != nil && !isHashable(k) {
		panic("ggui: CustomWidget.Key requires a comparable key")
	}
	b.userKey = k
	return b
}

func (b CustomWidget) blueprintID() uint64             { return b.id }
func (b CustomWidget) blueprintFuncPC() uintptr        { return b.funcPC }
func (b CustomWidget) blueprintNodeType() reflect.Type { return b.nodeType }
func (b CustomWidget) blueprintKey() any               { return b.userKey }

func (b CustomWidget) instantiate(m *Mount) CustomNode {
	return b.mount(m)
}

func (b CustomWidget) Layout(c Constraints, env Env) Size {
	w := env.world()
	cm := w.resolveCustomMountForLayout(b, env)
	return cm.layout(c, env)
}

func (b CustomWidget) Paint(dst *Canvas, r Rect) {
	w := canvasWorld(dst)
	cm := w.resolveCustomMountForPaint(b, dst, r)
	if cm == nil {
		// No mount was laid out for this node: a bare Paint without a
		// Layout, as a synthetic test makes, or, inside a paint pass, a
		// container painting a node its layout did not reach or lost the
		// mount of, which is its bug, reported. The new mount is laid out
		// at the rect it paints in, so that its Paint finds its slots
		// measured and placed rather than panicking for a stale layout.
		cm = w.resolveCustomMountForLayout(b, currentEnv())
		if w.paintPass.inPaintPass {
			ReportDiagnostic(Diagnostic{
				Kind:    "custom-paint-unlaid",
				Message: fmt.Sprintf("ggui: Custom node %v painted with no mount laid out; laid out at its paint rect", b.nodeType),
			})
		}
		cm.layout(Tight(r.Size), cm.lastEnv)
	}
	cm.paint(dst, r)
}

func (b CustomWidget) Baseline() (float64, bool) {
	if cm := activeWorld().lookupCustom(b.id, b.userKey); cm != nil {
		return cm.baseline, cm.hasBaseline
	}
	return 0, false
}

func (b CustomWidget) Vacant() bool {
	if cm := activeWorld().lookupCustom(b.id, b.userKey); cm != nil {
		return cm.absent
	}
	return false
}

// Leaf builds an immutable CustomWidget blueprint from stateless layout and paint
// callbacks. paint may be nil for invisible spacers or layout-only nodes.
func Leaf(layout func(lc *Layout, c Constraints) Size, paint func(pc *Paint)) CustomWidget {
	if layout == nil {
		panic("ggui: Leaf requires a non-nil layout function")
	}
	w := Custom(func(*Mount) *leafNode {
		return &leafNode{layout: layout, paint: paint}
	})
	w.funcPC = reflect.ValueOf(layout).Pointer()
	return w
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

type stableID struct{ SlotScope }

type stableEnvVal struct {
	id         *stableID
	owner      *reactive.Computation
	outerCache *CachedWidget
}

var stableEnvKey = NewEnvKey[stableEnvVal]("stableIdentity")

// StableWidget preserves a subtree's mount identity, Mount.Keep state, and
// keyboard focus across structural nesting depth changes (such as switching
// branches in Responsive or If). Construct one with Stable.
type StableWidget struct {
	widgetseal.Impl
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
	w := env.world()
	if w.spanCollector != nil && s.owner != nil && !s.owner.Disposed() {
		defer w.restoreSpanCollector(w.spanCollector)
		w.spanCollector = nil
	}
	owner := s.resolveOwner()
	outerCache, _ := env.Get(cacheOwner)
	leave := w.enterStableLayoutSlot(s.id, outerCache)
	defer func() {
		leave.Leave()
		EndParentLayoutIn(env, s.id)
	}()
	innerEnv := env.With(stableEnvKey, stableEnvVal{id: s.id, owner: owner, outerCache: outerCache})
	return MeasureWidget(s.child, c, innerEnv)
}

// Paint implements Widget.
func (s StableWidget) Paint(dst *Canvas, r Rect) {
	w := canvasWorld(dst)
	w.paintSlots = append(w.paintSlots, activeSlot{
		parent:     s.id,
		slot:       0,
		isStable:   true,
		outerCache: w.paintPass.paintCache,
	})
	defer w.popPaintSlot()
	dst.Paint(s.child, r)
}

// Baseline implements Baseliner: the child's.
func (s StableWidget) Baseline() (float64, bool) {
	leave := activeWorld().enterStableLayoutSlot(s.id, nil)
	defer leave.Leave()
	return BaselineOf(s.child)
}

// Vacant implements Vacant: the child's.
func (s StableWidget) Vacant() bool {
	leave := activeWorld().enterStableLayoutSlot(s.id, nil)
	defer leave.Leave()
	return IsVacant(s.child)
}

// ProxyChild implements ProxyWidget so RoleOf transparently sees through Stable.
func (s StableWidget) ProxyChild() Widget { return s.child }
