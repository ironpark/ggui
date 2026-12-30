package ggui

import (
	"fmt"
	"hash/maphash"
	"reflect"
	"sync/atomic"
	"time"
	"unique"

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

// --- Mounted Node Runtime ---

type activeSlot struct {
	hash       uint32
	path       unique.Handle[slotPath]
	parent     any
	slot       int
	occ        int
	isStable   bool
	outerCache any
}

type mountKey struct {
	scope   any // non-nil for inner CachedWidget directly inside Stable
	parent  any // parent container/slot owner or fallback cache
	slot    int // parent-assigned slot (0 when userKey != nil)
	occ     int // fallback occurrence within the same slot entry (0 when userKey != nil)
	userKey any // explicit CustomWidget.Key(k), if set
}

type slotBPKey struct {
	parent  any
	slot    int
	bpID    uint64
	userKey any
}

type keepKey struct {
	mount    mountKey
	funcPC   uintptr
	nodeType reflect.Type
	slot     int
	typ      reflect.Type
}

type keepStore struct {
	entries map[keepKey]any
}

type parentBucket struct {
	parent         any
	slottedHead    *customMount
	unslottedHead  *customMount
	slottedCount   int
	unslottedCount int
	bySlot         []*customMount // dense O(1) index for slot >= 0, occ == 0, userKey == nil
	gen            uint64
	lastSeq        uint64
	visitedGen     []uint64       // dense generation array for slot in [0, 4096)
	visitedExtra   map[int]uint64 // overflow for negative or >= 4096 slots
}

const maxDenseVisitedSlot = 4096

func (b *parentBucket) markVisited(slot int) {
	if uint(slot) < maxDenseVisitedSlot {
		if slot >= len(b.visitedGen) {
			need := slot + 1
			if cap(b.visitedGen) < need {
				nextCap := max(cap(b.visitedGen)*2, 16)
				for nextCap < need {
					nextCap *= 2
				}
				buf := make([]uint64, need, nextCap)
				copy(buf, b.visitedGen)
				b.visitedGen = buf
			} else {
				b.visitedGen = b.visitedGen[:need]
			}
		}
		b.visitedGen[slot] = b.gen
		return
	}
	if b.visitedExtra == nil {
		b.visitedExtra = make(map[int]uint64)
	}
	b.visitedExtra[slot] = b.gen
}

func (b *parentBucket) wasVisited(slot int, gen uint64) bool {
	if uint(slot) < uint(len(b.visitedGen)) {
		return b.visitedGen[slot] == gen
	}
	if b.visitedExtra != nil {
		return b.visitedExtra[slot] == gen
	}
	return false
}

func (b *parentBucket) setSlotFast(slot int, cm *customMount) {
	if uint(slot) >= maxDenseVisitedSlot {
		return
	}
	if slot >= len(b.bySlot) {
		if cm == nil {
			return
		}
		need := slot + 1
		if cap(b.bySlot) < need {
			nextCap := max(cap(b.bySlot)*2, 8)
			for nextCap < need {
				nextCap *= 2
			}
			buf := make([]*customMount, need, nextCap)
			copy(buf, b.bySlot)
			b.bySlot = buf
		} else {
			b.bySlot = b.bySlot[:need]
		}
	}
	b.bySlot[slot] = cm
}

func (b *parentBucket) getSlotFast(slot int) *customMount {
	if uint(slot) < uint(len(b.bySlot)) {
		return b.bySlot[slot]
	}
	return nil
}

type customMount struct {
	SlotScope

	world      *world
	key        mountKey
	bpID       uint64
	funcPC     uintptr
	nodeType   reflect.Type
	freshKeep  bool
	scopeOwner *reactive.Computation
	ownerCache *CachedWidget
	mountOwner *reactive.Computation
	rtScope    *reactive.Scope
	dispose    func()
	cleanups   []func()

	// Intrusive doubly-linked list pointers for O(1) unlink on disposeScope
	// and EndParentLayoutIn (eliminating O(N^2) sweepParentKeys scans).
	scopePrev, scopeNext   *customMount
	parentPrev, parentNext *customMount
	bucket                 *parentBucket
	inSlotted              bool

	lastParentGen uint64
	lastSlot      int

	node    CustomNode
	handler *customHandler
	slots   []*customSlotEntry

	size        Size
	absent      bool
	baseline    float64
	hasBaseline bool
	lastEnv     Env
	hasEnv      bool
	left        bool // see countLeft
	lastWinRect Rect

	lc            Layout
	pc            Paint
	paintRecordFn func(reactive.LayoutSource, uint64)
	runPaintFn    func(*Canvas)
	paintRect     Rect
	paintWinRect  Rect
}

func (cm *customMount) liveEnvOf() (Env, bool) {
	if cm == nil || !cm.hasEnv {
		return Env{}, false
	}
	return cm.lastEnv, true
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

func (cm *customMount) scope() *reactive.Scope {
	if cm.rtScope != nil {
		return cm.rtScope
	}
	owner := cm.mountOwner
	if owner == nil {
		owner = cm.scopeOwner
	}
	l := loopOf(owner)
	if l == nil {
		l = runningLoop()
	}
	sc := scopeFor(owner, l)
	if owner != nil || l != nil {
		cm.rtScope = sc
	}
	return sc
}

func (cm *customMount) recordPaintDep(dep reactive.LayoutSource, version uint64) {
	recordPaintReadVersion(cm.pc.winRect, dep, version)
}

func (cm *customMount) runMount(bp customMountable) {
	tok := newTurnToken()
	defer tok.expire()
	m := &Mount{tok: tok, sc: cm.scope(), node: cm}
	if cm.scopeOwner != nil && !cm.scopeOwner.Disposed() {
		reactive.WithOwner(cm.scopeOwner, func() {
			cm.dispose = reactive.Root(func() {
				cm.mountOwner = reactive.CurrentOwner()
				cm.rtScope = nil
				m.sc = cm.scope()
				cm.node = reactive.Untrack(func() CustomNode { return bp.instantiate(m) })
			})
		})
	} else {
		cm.node = reactive.Untrack(func() CustomNode { return bp.instantiate(m) })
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

	sz := cm.runLayout(c, env)
	sz = c.Constrain(sz)
	cm.size = sz

	// Auto-derive Absent: absent iff !cm.lc.present and no measured slot is present.
	if cm.lc.present {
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
	if cm.lc.hasBaseline {
		cm.baseline = cm.lc.baseline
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

	cm.world.setLastCustom(cm)
	return sz
}

func (cm *customMount) runLayout(c Constraints, env Env) Size {
	tok := newTurnToken()
	cm.lc = Layout{tok: tok, sc: cm.scope(), node: cm, env: env}
	defer func() {
		EndParentLayoutIn(env, cm)
		tok.expire()
		cm.lc.env = Env{}
	}()
	return cm.node.Layout(&cm.lc, c)
}

func (cm *customMount) runPaint(c *Canvas) {
	tok := newTurnToken()
	cm.pc = Paint{
		tok:      tok,
		sc:       cm.scope(),
		node:     cm,
		dst:      c,
		rect:     cm.paintRect,
		winRect:  cm.paintWinRect,
		env:      cm.lastEnv,
		recordFn: cm.paintRecordFn,
	}
	defer func() {
		tok.expire()
		cm.pc.dst = nil
		cm.pc.env = Env{}
	}()
	cm.node.Paint(&cm.pc)
}

func (cm *customMount) paint(dst *Canvas, r Rect) {
	cm.left = false
	winRect := r
	paintWinRect := r
	if dst != nil {
		winRect = dst.toWindow(r)
		paintWinRect = dst.paintDepBounds(r)
	}
	if dst == nil || !dst.fs().partial {
		cm.lastWinRect = winRect
	}

	if cm.hasEnv {
		defer envScope{canvasWorld(dst), cm.lastEnv, true}.enter().leave()
	}

	ch := cm.handler
	describing := dst != nil && dst.describing()
	var descNode SemanticsNode
	hasDescNode := false
	if describing && ch != nil && ch.h.Describe != nil {
		descNode = ch.h.Describe()
		hasDescNode = true
	}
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
			reg.rect, reg.id = r, ch.HitID()
			reg.scope, reg.group = dst.scope, dst.group
			if hasDescNode {
				reg.role, reg.label = descNode.Role, descNode.Name
			}
			dst.addRegion(&reg, nil)
		}
	}

	cm.paintRect = r
	cm.paintWinRect = paintWinRect
	if hasDescNode {
		if cm.runPaintFn == nil {
			cm.runPaintFn = cm.runPaint
		}
		ref := dst.describeHandlerWithNode(r, ch, descNode)
		dst.scoped(ref, cm.runPaintFn)
	} else {
		cm.runPaint(dst)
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
	widgetseal.Impl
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
			key:        mountKey{parent: e.parent.key, slot: e.index},
			bpID:       cm.blueprintID(),
			funcPC:     cm.blueprintFuncPC(),
			nodeType:   cm.blueprintNodeType(),
			scopeOwner: e.parent.scopeOwner,
			lastEnv:    e.parent.lastEnv,
			hasEnv:     e.parent.hasEnv,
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
	defer EnterLayoutSlotIn(env, e.parent, e.index).Leave()
	sz := MeasureWidget(e.widget, c, env)
	base, hasBase := BaselineOf(e.widget)
	return sz, IsVacant(e.widget), base, hasBase
}

func (e *customSlotEntry) paint(dst *Canvas, r Rect) {
	if e.childMount != nil {
		dst.Paint(&e.adapter, r)
		return
	}
	dst.PaintSlot(e.parent, e.index, e.widget, r)
}

// --- Single-record Handler Adapter (allocated once at mount) ---

type customHandler struct {
	id              any
	cm              *customMount
	h               Handlers
	hovered         bool
	focused         bool
	lastKeyConsumed bool
}

func (ch *customHandler) runUI(fn func(UI)) {
	var owner *reactive.Computation
	var env Env
	hasEnv := false
	if ch.cm != nil {
		if ch.cm.mountOwner != nil && !ch.cm.mountOwner.Disposed() {
			owner = ch.cm.mountOwner
		} else if ch.cm.scopeOwner != nil && !ch.cm.scopeOwner.Disposed() {
			owner = ch.cm.scopeOwner
		}
		if ch.cm.hasEnv {
			env, hasEnv = ch.cm.lastEnv, true
		}
	}
	if owner == nil {
		if l := runningLoop(); l != nil && !l.closed {
			owner = l.owner
		}
	}
	var post func(func()) bool
	if p := loopTryPost(owner); p != nil {
		post = p
	} else if l := runningLoop(); l != nil && !l.closed {
		post = l.tryPost
	}
	withUIEnv(owner, post, env, hasEnv, fn)
}

func (ch *customHandler) callPointer(ev PointerEvent) bool {
	var handled bool
	ch.runUI(func(u UI) {
		handled = ch.h.Pointer(u, ev)
	})
	return handled
}

func (ch *customHandler) callKey(ev KeyEvent) bool {
	var consumed bool
	ch.runUI(func(u UI) {
		consumed = ch.h.Key(u, ev)
	})
	return consumed
}

func (ch *customHandler) callActivate() {
	ch.runUI(func(u UI) {
		ch.h.Activate(u)
	})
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
			if ch.callPointer(ev) {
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
			return ch.callPointer(ev)
		}
		return ch.h.Hover != nil
	case PointerMove:
		if ch.h.Pointer != nil {
			if ch.callPointer(ev) {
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
			return ch.callPointer(ev)
		}
		return false
	case PointerDown, PointerUp:
		if ch.h.Pointer != nil {
			if ch.callPointer(ev) {
				return true
			}
		}
		return ch.h.Activate != nil
	case PointerTap:
		if ch.h.Pointer != nil {
			if ch.callPointer(ev) {
				return true
			}
		}
		if ch.h.Activate != nil {
			ch.callActivate()
			return true
		}
		return false
	default:
		if ch.h.Pointer != nil {
			return ch.callPointer(ev)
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
			ch.lastKeyConsumed = ch.callKey(ev)
		}
		if !ch.lastKeyConsumed && ch.h.Activate != nil && ev.Kind == KeyPress && (ev.Key == KeyEnter || ev.Key == KeyNumpadEnter || ev.Key == KeySpace) {
			ch.callActivate()
			ch.lastKeyConsumed = true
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

func (ch *customHandler) Act(a SemanticsAction) bool {
	if ch.h.OnAction != nil && ch.h.OnAction(a) {
		return true
	}
	if a.Kind == ActionPress && ch.h.Activate != nil {
		ch.callActivate()
		return true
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

type recentParent struct {
	parent any
	bucket *parentBucket
	valid  bool
}

type customRegistry struct {
	mounts         map[mountKey]*customMount
	byScope        map[*reactive.Computation]*customMount // intrusive list head per scope owner
	parents        map[any]*parentBucket
	slottedParents int // number of parents with slottedCount > 0
	keeps          map[*reactive.Computation]*keepStore
	scopeWatched   map[*reactive.Computation]bool
	lastByBP       map[uint64]*customMount
	lastBySlot     map[slotBPKey]*customMount
	layoutOcc      map[any]int
	paintOcc       map[any]int
	made           map[*reactive.Computation]*madeNodes // see watchMaker
	recent         [4]recentParent
	recentCursor   uint8
}

func (r *customRegistry) invalidateRecentParents() {
	r.recent = [4]recentParent{}
}

func (r *customRegistry) lookupParentBucket(parent any) *parentBucket {
	for i := range r.recent {
		if r.recent[i].valid && r.recent[i].parent == parent {
			return r.recent[i].bucket
		}
	}
	b := r.parents[parent]
	idx := r.recentCursor & 3
	r.recentCursor++
	r.recent[idx] = recentParent{parent: parent, bucket: b, valid: true}
	return b
}

func (r *customRegistry) ensureParentBucket(parent any) *parentBucket {
	if b := r.parents[parent]; b != nil {
		return b
	}
	b := &parentBucket{parent: parent, gen: 1}
	r.parents[parent] = b
	r.invalidateRecentParents()
	return b
}

func (r *customRegistry) markVisitedSlot(parent any, slot int) {
	if b := r.lookupParentBucket(parent); b != nil && b.slottedCount > 0 {
		b.markVisited(slot)
	}
}

func (r *customRegistry) linkMount(cm *customMount, slotted bool) {
	// Link into scope list.
	if head := r.byScope[cm.scopeOwner]; head != nil {
		head.scopePrev = cm
		cm.scopeNext = head
	}
	cm.scopePrev = nil
	r.byScope[cm.scopeOwner] = cm

	// Link into parent bucket list.
	b := r.ensureParentBucket(cm.key.parent)
	cm.bucket = b
	cm.inSlotted = slotted
	cm.parentPrev = nil
	if slotted {
		if b.slottedCount == 0 {
			r.slottedParents++
		}
		if b.slottedHead != nil {
			b.slottedHead.parentPrev = cm
		}
		cm.parentNext = b.slottedHead
		b.slottedHead = cm
		b.slottedCount++
		if cm.key.occ == 0 && cm.key.userKey == nil && cm.key.slot >= 0 {
			b.setSlotFast(cm.key.slot, cm)
		}
	} else {
		if b.unslottedHead != nil {
			b.unslottedHead.parentPrev = cm
		}
		cm.parentNext = b.unslottedHead
		b.unslottedHead = cm
		b.unslottedCount++
	}
}

func (r *customRegistry) unlinkScope(cm *customMount) {
	if cm.scopePrev != nil {
		cm.scopePrev.scopeNext = cm.scopeNext
	} else if r.byScope[cm.scopeOwner] == cm {
		if cm.scopeNext != nil {
			r.byScope[cm.scopeOwner] = cm.scopeNext
		} else {
			delete(r.byScope, cm.scopeOwner)
		}
	}
	if cm.scopeNext != nil {
		cm.scopeNext.scopePrev = cm.scopePrev
	}
	cm.scopePrev, cm.scopeNext = nil, nil
}

func (r *customRegistry) unlinkParent(cm *customMount) {
	b := cm.bucket
	if b == nil {
		return
	}
	if cm.parentPrev != nil {
		cm.parentPrev.parentNext = cm.parentNext
	} else if cm.inSlotted {
		if b.slottedHead == cm {
			b.slottedHead = cm.parentNext
		}
	} else if b.unslottedHead == cm {
		b.unslottedHead = cm.parentNext
	}
	if cm.parentNext != nil {
		cm.parentNext.parentPrev = cm.parentPrev
	}
	if cm.inSlotted {
		b.slottedCount--
		if b.slottedCount == 0 {
			r.slottedParents--
		}
		if cm.key.occ == 0 && cm.key.userKey == nil && cm.key.slot >= 0 && b.getSlotFast(cm.key.slot) == cm {
			b.setSlotFast(cm.key.slot, nil)
		}
	} else {
		b.unslottedCount--
	}
	cm.parentPrev, cm.parentNext = nil, nil
	cm.bucket = nil
	if b.slottedCount == 0 && b.unslottedCount == 0 {
		delete(r.parents, b.parent)
		r.invalidateRecentParents()
	}
}

func (r *customRegistry) unlinkMount(cm *customMount) {
	r.unlinkScope(cm)
	r.unlinkParent(cm)
}

func (w *world) ensureCustomReg() *customRegistry {
	if w.custom == nil {
		w.custom = &customRegistry{
			mounts:       make(map[mountKey]*customMount),
			byScope:      make(map[*reactive.Computation]*customMount),
			parents:      make(map[any]*parentBucket),
			keeps:        make(map[*reactive.Computation]*keepStore),
			scopeWatched: make(map[*reactive.Computation]bool),
			lastByBP:     make(map[uint64]*customMount),
			lastBySlot:   make(map[slotBPKey]*customMount),
			layoutOcc:    make(map[any]int),
			paintOcc:     make(map[any]int),
		}
	}
	return w.custom
}

func (r *customRegistry) clearLastRefs(cm *customMount) {
	if r.lastByBP[cm.bpID] == cm {
		delete(r.lastByBP, cm.bpID)
	}
	sk := slotBPKey{parent: cm.key.parent, slot: cm.lastSlot, bpID: cm.bpID, userKey: cm.key.userKey}
	if r.lastBySlot[sk] == cm {
		delete(r.lastBySlot, sk)
	}
}

// EnterLayoutSlot establishes parent's child slot as the active Layout mount
// slot for Custom widgets laid out inside it, returning a pop
// function. Re-entering the same (parent, slot) within a pass resolves the
// exact same Custom mount with zero remounts.
func EnterLayoutSlot(parent any, slot int) func() {
	return EnterLayoutSlotIn(Env{}, parent, slot).Leave
}

// LayoutSlotGuard retains the world that owns the entered slot.
type LayoutSlotGuard struct{ w *world }

func (w *world) slotParentHash(parent any) uint64 {
	if w.lastSlotParents[0] != nil && w.lastSlotParents[0] == parent {
		return w.lastSlotParentHash[0]
	}
	if w.lastSlotParents[1] != nil && w.lastSlotParents[1] == parent {
		return w.lastSlotParentHash[1]
	}
	h := maphash.Comparable(slotSeed, parent)
	w.lastSlotParents[1] = w.lastSlotParents[0]
	w.lastSlotParentHash[1] = w.lastSlotParentHash[0]
	w.lastSlotParents[0] = parent
	w.lastSlotParentHash[0] = h
	return h
}

// EnterLayoutSlotIn opens a child slot in env's world.
func EnterLayoutSlotIn(env Env, parent any, slot int) LayoutSlotGuard {
	w := env.w
	if w == nil {
		w = activeWorld()
	}
	h := w.slotParentHash(parent)
	n := len(w.layoutSlots)
	if n > 0 {
		h ^= uint64(w.layoutSlots[n-1].hash) << 32
	}
	h += uint64(slot) * 0x9e3779b97f4a7c15
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	hash := max(1, uint32(h^h>>32))
	if n < cap(w.layoutSlots) {
		w.layoutSlots = w.layoutSlots[:n+1]
		s := &w.layoutSlots[n]
		s.hash = hash
		s.parent = parent
		s.slot = slot
	} else {
		w.layoutSlots = append(w.layoutSlots, activeSlot{hash: hash, parent: parent, slot: slot})
	}
	if r := w.custom; r != nil && r.slottedParents > 0 {
		r.markVisitedSlot(parent, slot)
	}
	return LayoutSlotGuard{w}
}

// Leave closes the active slot in its original world.
func (g LayoutSlotGuard) Leave() {
	w := g.w
	if n := len(w.layoutSlots); n > 0 {
		s := &w.layoutSlots[n-1]
		s.parent = nil
		s.occ = 0
		if s.isStable {
			s.outerCache = nil
			s.isStable = false
		}
		if s.path != (unique.Handle[slotPath]{}) {
			s.path = unique.Handle[slotPath]{}
		}
		w.layoutSlots = w.layoutSlots[:n-1]
	}
}

func (w *world) enterStableLayoutSlot(id *stableID, outerCache *CachedWidget) LayoutSlotGuard {
	h := w.slotParentHash(id)
	n := len(w.layoutSlots)
	if n > 0 {
		h ^= uint64(w.layoutSlots[n-1].hash) << 32
	}
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	hash := max(1, uint32(h^h>>32))
	if n < cap(w.layoutSlots) {
		w.layoutSlots = w.layoutSlots[:n+1]
		s := &w.layoutSlots[n]
		s.hash = hash
		s.parent = id
		s.slot = 0
		s.isStable = true
		s.outerCache = outerCache
	} else {
		w.layoutSlots = append(w.layoutSlots, activeSlot{
			hash:       hash,
			parent:     id,
			slot:       0,
			isStable:   true,
			outerCache: outerCache,
		})
	}
	if r := w.custom; r != nil && r.slottedParents > 0 {
		r.markVisitedSlot(id, 0)
	}
	return LayoutSlotGuard{w}
}

// EndParentLayout finishes a parent container's Layout pass and sweeps any
// direct child Custom mounts under parent that were not visited in this pass
// (unless shielded by an inner CachedWidget cache hit in a visited slot).
func EndParentLayout(parent any) {
	EndParentLayoutIn(Env{}, parent)
}

func cacheHitInPass(oc *CachedWidget, pass, lastSeq uint64) bool {
	var want32 uint32
	if pass != 0 {
		want32 = passStamp32(pass)
	}
	for ; oc != nil; oc = oc.outer {
		if oc.measuring {
			return false
		}
		if pass != 0 {
			if oc.hitPass == want32 {
				return true
			}
		} else if oc.hitPass != 0 && int32(oc.hitPass-uint32(lastSeq)) > 0 {
			return true
		}
	}
	return false
}

// EndParentLayoutIn finishes a parent layout in env's world.
func EndParentLayoutIn(env Env, parent any) {
	w := env.w
	if w == nil {
		w = activeWorld()
	}
	r := w.custom
	if r == nil || r.slottedParents == 0 {
		return
	}
	b := r.lookupParentBucket(parent)
	if b == nil || b.slottedCount == 0 {
		return
	}
	gen := b.gen
	pass := w.inputsPass
	lastSeq := b.lastSeq
	var dead []*customMount
	for cm := b.slottedHead; cm != nil; {
		next := cm.parentNext
		if cm.lastParentGen == gen {
			cm = next
			continue
		}
		if b.wasVisited(cm.lastSlot, gen) && cm.ownerCache != nil && cacheHitInPass(cm.ownerCache, pass, lastSeq) {
			cm = next
			continue
		}
		delete(r.mounts, cm.key)
		r.clearLastRefs(cm)
		r.unlinkMount(cm)
		dead = append(dead, cm)
		cm = next
	}
	if b.slottedCount > 0 {
		b.gen = gen + 1
		b.lastSeq = inputsPassSeq.Load()
	}
	for _, cm := range dead {
		cm.destroy()
	}
}

// EnterPaintSlot establishes parent's child slot as the active Paint mount slot
// for Custom widgets painted inside it, returning a zero-allocation pop function.
func EnterPaintSlot(parent any, slot int) func() {
	w := activeWorld()
	w.paintSlots = append(w.paintSlots, activeSlot{parent: parent, slot: slot})
	return popPaintSlot
}

func popPaintSlot() {
	activeWorld().popPaintSlot()
}

func (w *world) popPaintSlot() {
	if n := len(w.paintSlots); n > 0 {
		w.paintSlots[n-1] = activeSlot{}
		w.paintSlots = w.paintSlots[:n-1]
	}
}

func (w *world) beginLayoutPass() {
	if w.custom != nil {
		clear(w.custom.layoutOcc)
	}
	w.inLayoutPass = true
}

func (w *world) endLayoutPass() {
	w.inLayoutPass = false
	w.lastSlotParents = [2]any{}
	if w.custom != nil {
		w.custom.invalidateRecentParents()
	}
	for len(w.orphanMems) > 0 {
		batch := w.orphanMems
		w.orphanMems = nil
		for _, m := range batch {
			m.queuedOrphan = false
			m.sweepOrphans()
		}
		clear(batch)
	}
}

func (w *world) resetLayoutOcc(parent any) {
	if w.custom != nil {
		delete(w.custom.layoutOcc, parent)
	}
}

type paintPassToken struct {
	inPaintPass bool
	paintCache  any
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
		reactive.OnCleanup(func() {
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
	r.forgetMakers()
	head := r.byScope[owner]
	if head == nil {
		return
	}
	delete(r.byScope, owner)
	var dead []*customMount
	for cm := head; cm != nil; {
		next := cm.scopeNext
		cm.scopePrev, cm.scopeNext = nil, nil
		if cur, ok := r.mounts[cm.key]; ok && cur == cm {
			delete(r.mounts, cm.key)
			r.clearLastRefs(cm)
		}
		r.unlinkParent(cm)
		dead = append(dead, cm)
		cm = next
	}
	for _, cm := range dead {
		cm.destroy()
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

func (w *world) setLastCustom(cm *customMount) {
	r := w.ensureCustomReg()
	r.lastByBP[cm.bpID] = cm
	sk := slotBPKey{parent: cm.key.parent, slot: cm.lastSlot, bpID: cm.bpID, userKey: cm.key.userKey}
	r.lastBySlot[sk] = cm
}

func (w *world) lookupCustom(bpID uint64, userKey any) *customMount {
	if w.custom == nil {
		return nil
	}
	r := w.custom
	if n := len(w.layoutSlots); n > 0 {
		top := w.layoutSlots[n-1]
		if cm := r.lastBySlot[slotBPKey{parent: top.parent, slot: top.slot, bpID: bpID, userKey: userKey}]; cm != nil {
			return cm
		}
	}
	return r.lastByBP[bpID]
}

func (w *world) resolveScopeOwner(env Env) (*CachedWidget, *reactive.Computation) {
	curCache, _ := env.Get(cacheOwner)
	if st, ok := env.Get(stableEnvKey); ok && st.id != nil {
		if owner := curCache.scopeWithin(st.outerCache); owner != nil {
			return curCache, owner
		}
		return curCache, st.owner
	}
	if ov, ok := env.Get(overlayMountKey); ok && ov.entry != nil {
		if owner := curCache.scopeWithin(ov.outerCache); owner != nil {
			return curCache, owner
		}
		return curCache, ov.owner
	}
	if owner := curCache.scopeWithin(nil); owner != nil {
		return curCache, owner
	}
	if l := runningLoop(); l != nil {
		return curCache, l.owner
	}
	return curCache, reactive.CurrentOwner()
}

// scopeWithin returns the owner of the innermost scope around what c lays
// out, looking no further out than until: a plain Cached has none of its
// own, so what mounts under it lives as long as the component around it.
func (c *CachedWidget) scopeWithin(until *CachedWidget) *reactive.Computation {
	for ; c != nil && c != until; c = c.outer {
		if c.scopeOwner != nil {
			return c.scopeOwner
		}
	}
	return nil
}

func (w *world) resolveCustomMountForLayout(bp customMountable, env Env) *customMount {
	r := w.ensureCustomReg()
	curCache, scopeOwner := w.resolveScopeOwner(env)
	userKey := bp.blueprintKey()

	var key mountKey
	slotIdx := 0
	slotted := false
	if n := len(w.layoutSlots); n > 0 {
		top := &w.layoutSlots[n-1]
		slotIdx = top.slot
		if top.isStable && curCache != nil && any(curCache) != top.outerCache {
			occ := 0
			if w.inLayoutPass {
				occ = r.layoutOcc[curCache]
				r.layoutOcc[curCache] = occ + 1
			}
			key = mountKey{scope: top.parent, parent: curCache, slot: 0, occ: occ, userKey: userKey}
		} else {
			slotted = true
			occ := top.occ
			top.occ++
			key = mountKey{parent: top.parent, slot: top.slot, occ: occ, userKey: userKey}
		}
	} else {
		var p any
		if curCache != nil {
			p = curCache
		} else if l := runningLoop(); l != nil {
			p = l
		}
		occ := 0
		if w.inLayoutPass {
			occ = r.layoutOcc[p]
			r.layoutOcc[p] = occ + 1
		}
		key = mountKey{parent: p, slot: 0, occ: occ, userKey: userKey}
	}
	if userKey != nil {
		key.slot = 0
		key.occ = 0
	}

	bpID := bp.blueprintID()
	var pb *parentBucket
	if slotted {
		pb = r.ensureParentBucket(key.parent)
		pb.markVisited(slotIdx)
	}

	if existing, ok := r.mounts[key]; ok {
		if existing.bpID == bpID && existing.scopeOwner == scopeOwner {
			existing.ownerCache = curCache
			existing.left = false
			existing.lastSlot = slotIdx
			if pb != nil {
				existing.lastParentGen = pb.gen
			}
			return existing
		}
		r.clearLastRefs(existing)
		r.unlinkMount(existing)
		delete(r.mounts, key)
		existing.destroy()
	}

	// Prevent Mount.Keep bleed when an existing blueprint shifts into a different
	// unkeyed slot (e.g. Row(a, b) -> Row(b) where a and b share a helper closure).
	freshKeep := false
	if userKey == nil {
		if prev := r.lastByBP[bpID]; prev != nil && prev.key != key {
			freshKeep = true
		}
	}

	cm := &customMount{
		world:      w,
		key:        key,
		bpID:       bpID,
		funcPC:     bp.blueprintFuncPC(),
		nodeType:   bp.blueprintNodeType(),
		freshKeep:  freshKeep,
		scopeOwner: scopeOwner,
		ownerCache: curCache,
		lastSlot:   slotIdx,
		lastEnv:    env,
		hasEnv:     true,
	}
	r.mounts[key] = cm
	w.watchScope(scopeOwner)
	r.linkMount(cm, slotted)
	if slotted && cm.bucket != nil {
		cm.bucket.markVisited(slotIdx)
		cm.lastParentGen = cm.bucket.gen
	}
	if cw, ok := bp.(CustomWidget); ok && reactive.Debug {
		w.watchMaker(cw.maker, cm)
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
	userKey := bp.blueprintKey()
	curCache := w.paintPass.paintCache

	var key mountKey
	if n := len(w.paintSlots); n > 0 {
		top := &w.paintSlots[n-1]
		if top.isStable && curCache != nil && curCache != top.outerCache {
			if dst != nil && dst.fs().partial && userKey == nil {
				winRect := dst.toWindow(rect)
				if b := r.lookupParentBucket(curCache); b != nil {
					for cm := b.unslottedHead; cm != nil; cm = cm.parentNext {
						if cm.key.scope == top.parent && cm.key.slot == 0 && cm.key.userKey == nil && cm.bpID == bpID && cm.lastWinRect == winRect {
							return cm
						}
					}
				}
			}
			occ := 0
			if w.paintPass.inPaintPass {
				occ = r.paintOcc[curCache]
				r.paintOcc[curCache] = occ + 1
			}
			key = mountKey{scope: top.parent, parent: curCache, slot: 0, occ: occ, userKey: userKey}
		} else {
			if dst != nil && dst.fs().partial && userKey == nil {
				winRect := dst.toWindow(rect)
				if b := r.lookupParentBucket(top.parent); b != nil {
					if cm := b.getSlotFast(top.slot); cm != nil && cm.bpID == bpID && cm.lastWinRect == winRect {
						return cm
					}
					for cm := b.slottedHead; cm != nil; cm = cm.parentNext {
						if cm.key.slot == top.slot && cm.key.userKey == nil && cm.bpID == bpID && cm.lastWinRect == winRect {
							return cm
						}
					}
				}
			}
			occ := top.occ
			top.occ++
			key = mountKey{parent: top.parent, slot: top.slot, occ: occ, userKey: userKey}
		}
	} else {
		p := curCache
		if p == nil {
			if l := runningLoop(); l != nil {
				p = l
			}
		}
		// On a partial paint pass inside an unslotted container, skipped siblings
		// would shift occurrence indices; match by window Rect first.
		if dst != nil && dst.fs().partial && userKey == nil {
			winRect := dst.toWindow(rect)
			if b := r.lookupParentBucket(p); b != nil {
				for cm := b.unslottedHead; cm != nil; cm = cm.parentNext {
					if cm.key.scope == nil && cm.key.userKey == nil && cm.bpID == bpID && cm.lastWinRect == winRect {
						return cm
					}
				}
				for cm := b.slottedHead; cm != nil; cm = cm.parentNext {
					if cm.key.scope == nil && cm.key.userKey == nil && cm.bpID == bpID && cm.lastWinRect == winRect {
						return cm
					}
				}
			}
		}
		occ := 0
		if w.paintPass.inPaintPass {
			occ = r.paintOcc[p]
			r.paintOcc[p] = occ + 1
		}
		key = mountKey{parent: p, slot: 0, occ: occ, userKey: userKey}
	}
	if userKey != nil {
		key.slot = 0
		key.occ = 0
	}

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
