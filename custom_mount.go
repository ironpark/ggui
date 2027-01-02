package ggui

import (
	"reflect"
	"unique"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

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

func (ch *customHandler) beginUI() (UI, turnToken) {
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
	return beginUIEnv(owner, post, env, hasEnv)
}

func (ch *customHandler) callPointer(ev PointerEvent) bool {
	u, tok := ch.beginUI()
	defer tok.expire()
	return ch.h.Pointer(u, ev)
}

func (ch *customHandler) callKey(ev KeyEvent) bool {
	u, tok := ch.beginUI()
	defer tok.expire()
	return ch.h.Key(u, ev)
}

func (ch *customHandler) callActivate() {
	u, tok := ch.beginUI()
	defer tok.expire()
	ch.h.Activate(u)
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
	case PointerDown, PointerUp, PointerCancel:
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
