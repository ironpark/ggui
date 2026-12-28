package ggui

import (
	"hash/maphash"
	"math"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/xutil"
)

// retained is what Retain stored this frame, and last frame's, which
// Retained reads.
//
// Whole frames advance a monotonic generation counter (curGen >= 2) in O(1)
// when the live slot set is unchanged: steady-state Retained + Retain updates
// entries in place in two compact flat open-addressed tables (rect-keyed with
// zero key pointers, and ID-keyed). Whenever a frame drops any previously
// retained slot or replaces a distinct pointer/value, next() immediately nils
// expired references so unmounted widgets are collected without delay. Partial
// frames record their sparse touches in a tiny slice journal instead of
// allocating and clearing three Go maps.
type retained struct {
	rectTable rectRetainTable
	idTable   idRetainTable
	curGen    uint32 // >= 2 once initialized; 0 = empty slot, 1 = tombstone
	prevGen   uint32
	// Live tracking for O(1) steady-state next() with immediate GC release on unmount:
	prevLive         int  // entries written in prevGen
	curLive          int  // entries written in curGen
	retainedFromPrev int  // subset of prevLive re-retained in curGen
	hasStalePrev     bool // true if any curGen slot holds a prevVal != val
	partialOps       []partialRetainOp

	// Chunked Motion slab for Canvas.EaseWith: keeps *Motion pointers stable
	// across frames while avoiding one heap allocation per control.
	motionChunk *[motionSlabSize]Motion
	motionUsed  int
}

const (
	motionSlabSize = 64
	retainEmptyGen = 0
	retainDeadGen  = 1
	retainFirstGen = 2
)

type rectRetainSlot struct {
	val     any
	prevVal any
	rect    Rect
	slot    uint32
	gen     uint32 // 0=empty, 1=tombstone, >=2=generation
	prevGen uint32
}

type rectRetainTable struct {
	slots []rectRetainSlot
	used  int // slots with gen != retainEmptyGen (live + tombstones)
	mask  uint64
}

type idRetainSlot struct {
	id      any
	val     any
	prevVal any
	hash    uint64
	slot    uint32
	gen     uint32
	prevGen uint32
}

type idRetainTable struct {
	slots []idRetainSlot
	used  int
	mask  uint64
}

type partialRetainOp struct {
	rect   Rect
	id     any
	val    any
	slot   uint32
	read   bool
	stored bool
}

var retainHashSeed = maphash.MakeSeed()

func hashRectSlot(r Rect, slot uint32) uint64 {
	h := math.Float64bits(r.Origin.X) ^ (math.Float64bits(r.Origin.Y) * 0x9e3779b97f4a7c15)
	h ^= math.Float64bits(r.Size.W) * 0xbf58476d1ce4e5b9
	h ^= math.Float64bits(r.Size.H) * 0x94d049bb133111eb
	h ^= uint64(slot) * 0x517cc1b727220a95
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	return h ^ (h >> 31)
}

func hashIDSlot(id any, slot uint32) uint64 {
	h := maphash.Comparable(retainHashSeed, id)
	h ^= uint64(slot) * 0x9e3779b97f4a7c15
	h ^= h >> 33
	return h
}

func (r *retained) ensureGen() {
	if r.curGen < retainFirstGen {
		r.curGen = retainFirstGen
	}
}

func (r *retained) allocMotion() *Motion {
	if r.motionChunk == nil || r.motionUsed >= motionSlabSize {
		r.motionChunk = new([motionSlabSize]Motion)
		r.motionUsed = 0
	}
	m := &r.motionChunk[r.motionUsed]
	r.motionUsed++
	return m
}

func (t *rectRetainTable) find(rect Rect, slot uint32) *rectRetainSlot {
	if len(t.slots) == 0 {
		return nil
	}
	idx := hashRectSlot(rect, slot) & t.mask
	for {
		s := &t.slots[idx]
		if s.gen == retainEmptyGen {
			return nil
		}
		if s.gen != retainDeadGen && s.slot == slot && s.rect == rect {
			return s
		}
		idx = (idx + 1) & t.mask
	}
}

func (t *rectRetainTable) rehash(minCap int, prevGen, curGen uint32) {
	newCap := max(len(t.slots), 16)
	for newCap < minCap {
		newCap *= 2
	}
	old := t.slots
	t.slots = make([]rectRetainSlot, newCap)
	t.mask = uint64(newCap - 1)
	t.used = 0
	for i := range old {
		s := &old[i]
		if s.gen < retainFirstGen {
			continue
		}
		if s.gen != curGen && s.gen != prevGen {
			if prevGen >= retainFirstGen && s.prevGen == prevGen {
				s.val = s.prevVal
				s.gen = prevGen
				s.prevVal = nil
				s.prevGen = 0
			} else {
				continue
			}
		} else if s.prevGen != prevGen {
			s.prevVal = nil
			s.prevGen = 0
		}
		idx := hashRectSlot(s.rect, s.slot) & t.mask
		for t.slots[idx].gen != retainEmptyGen {
			idx = (idx + 1) & t.mask
		}
		t.slots[idx] = *s
		t.used++
	}
}

func (t *rectRetainTable) upsert(rect Rect, slot uint32, prevGen, curGen uint32) *rectRetainSlot {
	if len(t.slots) == 0 || (t.used+1)*10 >= len(t.slots)*7 {
		live := 0
		for i := range t.slots {
			g := t.slots[i].gen
			if g == curGen || (prevGen >= retainFirstGen && (g == prevGen || t.slots[i].prevGen == prevGen)) {
				live++
			}
		}
		target := max(len(t.slots), 16)
		if (live+1)*10 >= target*7 {
			target = max(target*2, 16)
		}
		t.rehash(target, prevGen, curGen)
	}
	idx := hashRectSlot(rect, slot) & t.mask
	firstDead := -1
	for {
		s := &t.slots[idx]
		if s.gen == retainEmptyGen {
			if firstDead >= 0 {
				s = &t.slots[firstDead]
			} else {
				t.used++
			}
			s.rect = rect
			s.slot = slot
			s.gen = retainDeadGen
			s.prevGen = 0
			s.val = nil
			s.prevVal = nil
			return s
		}
		if s.gen == retainDeadGen {
			if firstDead < 0 {
				firstDead = int(idx)
			}
		} else if s.slot == slot && s.rect == rect {
			return s
		}
		idx = (idx + 1) & t.mask
	}
}

func (t *idRetainTable) find(id any, slot uint32) *idRetainSlot {
	if len(t.slots) == 0 {
		return nil
	}
	h := hashIDSlot(id, slot)
	idx := h & t.mask
	for {
		s := &t.slots[idx]
		if s.gen == retainEmptyGen {
			return nil
		}
		if s.gen != retainDeadGen && s.hash == h && s.slot == slot && xutil.Same(s.id, id) {
			return s
		}
		idx = (idx + 1) & t.mask
	}
}

func (t *idRetainTable) rehash(minCap int, prevGen, curGen uint32) {
	newCap := max(len(t.slots), 16)
	for newCap < minCap {
		newCap *= 2
	}
	old := t.slots
	t.slots = make([]idRetainSlot, newCap)
	t.mask = uint64(newCap - 1)
	t.used = 0
	for i := range old {
		s := &old[i]
		if s.gen < retainFirstGen {
			continue
		}
		if s.gen != curGen && s.gen != prevGen {
			if prevGen >= retainFirstGen && s.prevGen == prevGen {
				s.val = s.prevVal
				s.gen = prevGen
				s.prevVal = nil
				s.prevGen = 0
			} else {
				continue
			}
		} else if s.prevGen != prevGen {
			s.prevVal = nil
			s.prevGen = 0
		}
		idx := s.hash & t.mask
		for t.slots[idx].gen != retainEmptyGen {
			idx = (idx + 1) & t.mask
		}
		t.slots[idx] = *s
		t.used++
	}
}

func (t *idRetainTable) upsert(id any, slot uint32, prevGen, curGen uint32) *idRetainSlot {
	if len(t.slots) == 0 || (t.used+1)*10 >= len(t.slots)*7 {
		live := 0
		for i := range t.slots {
			g := t.slots[i].gen
			if g == curGen || (prevGen >= retainFirstGen && (g == prevGen || t.slots[i].prevGen == prevGen)) {
				live++
			}
		}
		target := max(len(t.slots), 16)
		if (live+1)*10 >= target*7 {
			target = max(target*2, 16)
		}
		t.rehash(target, prevGen, curGen)
	}
	h := hashIDSlot(id, slot)
	idx := h & t.mask
	firstDead := -1
	for {
		s := &t.slots[idx]
		if s.gen == retainEmptyGen {
			if firstDead >= 0 {
				s = &t.slots[firstDead]
			} else {
				t.used++
			}
			s.id = id
			s.hash = h
			s.slot = slot
			s.gen = retainDeadGen
			s.prevGen = 0
			s.val = nil
			s.prevVal = nil
			return s
		}
		if s.gen == retainDeadGen {
			if firstDead < 0 {
				firstDead = int(idx)
			}
		} else if s.hash == h && s.slot == slot && xutil.Same(s.id, id) {
			return s
		}
		idx = (idx + 1) & t.mask
	}
}

// sweepExpired clears references in slots not retained during curGen and clears
// stale prevVal references from prevGen so GC can reclaim unmounted objects
// immediately at the end of a frame.
func (r *retained) sweepExpired(cur uint32) {
	for i := range r.rectTable.slots {
		s := &r.rectTable.slots[i]
		if s.gen < retainFirstGen {
			continue
		}
		if s.gen != cur {
			s.val = nil
			s.prevVal = nil
			s.gen = retainDeadGen
			s.prevGen = 0
		} else if s.prevVal != nil {
			s.prevVal = nil
			s.prevGen = 0
		}
	}
	for i := range r.idTable.slots {
		s := &r.idTable.slots[i]
		if s.gen < retainFirstGen {
			continue
		}
		if s.gen != cur {
			s.id = nil
			s.val = nil
			s.prevVal = nil
			s.gen = retainDeadGen
			s.prevGen = 0
		} else if s.prevVal != nil {
			s.prevVal = nil
			s.prevGen = 0
		}
	}
}

// next makes this frame's values last frame's. On steady-state frames where
// every previously retained slot was re-retained with no stale prevVal, it is
// O(1) with zero clearing; otherwise it immediately nils expired references.
func (r *retained) next() {
	r.ensureGen()
	cur := r.curGen
	if r.retainedFromPrev < r.prevLive || r.hasStalePrev {
		r.sweepExpired(cur)
	}
	r.prevLive = r.curLive
	r.curLive = 0
	r.retainedFromPrev = 0
	r.hasStalePrev = false
	r.prevGen = cur
	r.curGen = cur + 1
	if r.curGen < retainFirstGen {
		// Wraparound (~4B frames): compact live prevGen entries to retainFirstGen.
		r.rectTable.rehash(max(len(r.rectTable.slots), 16), r.prevGen, 0)
		for i := range r.rectTable.slots {
			if r.rectTable.slots[i].gen == r.prevGen {
				r.rectTable.slots[i].gen = retainFirstGen
			}
		}
		r.idTable.rehash(max(len(r.idTable.slots), 16), r.prevGen, 0)
		for i := range r.idTable.slots {
			if r.idTable.slots[i].gen == r.prevGen {
				r.idTable.slots[i].gen = retainFirstGen
			}
		}
		r.prevGen = retainFirstGen
		r.curGen = retainFirstGen + 1
	}
}

// resetCurrent discards values stored in the current whole paint pass while
// preserving prevGen values (used by frameState.resetTreePass on retry).
func (r *retained) resetCurrent() {
	cur, prev := r.curGen, r.prevGen
	for i := range r.rectTable.slots {
		s := &r.rectTable.slots[i]
		if s.gen == cur {
			if prev >= retainFirstGen && s.prevGen == prev {
				s.val = s.prevVal
				s.gen = prev
			} else {
				s.val = nil
				s.gen = retainDeadGen
			}
			s.prevVal = nil
			s.prevGen = 0
		}
	}
	for i := range r.idTable.slots {
		s := &r.idTable.slots[i]
		if s.gen == cur {
			if prev >= retainFirstGen && s.prevGen == prev {
				s.val = s.prevVal
				s.gen = prev
			} else {
				s.id = nil
				s.val = nil
				s.gen = retainDeadGen
			}
			s.prevVal = nil
			s.prevGen = 0
		}
	}
	r.curLive = 0
	r.retainedFromPrev = 0
	r.hasStalePrev = false
}

func (r *retained) getPrev(at Anchor, slot uint32) (any, bool) {
	prev := r.prevGen
	if prev < retainFirstGen {
		return nil, false
	}
	if at.ID != nil {
		s := r.idTable.find(at.ID, slot)
		if s == nil {
			return nil, false
		}
		if s.gen == prev {
			return s.val, true
		}
		if s.gen == r.curGen && s.prevGen == prev {
			return s.prevVal, true
		}
		return nil, false
	}
	s := r.rectTable.find(at.Rect, slot)
	if s == nil {
		return nil, false
	}
	if s.gen == prev {
		return s.val, true
	}
	if s.gen == r.curGen && s.prevGen == prev {
		return s.prevVal, true
	}
	return nil, false
}

func (r *retained) getCur(at Anchor, slot uint32) (any, bool) {
	cur := r.curGen
	if cur < retainFirstGen {
		return nil, false
	}
	if at.ID != nil {
		s := r.idTable.find(at.ID, slot)
		if s != nil && s.gen == cur {
			return s.val, true
		}
		return nil, false
	}
	s := r.rectTable.find(at.Rect, slot)
	if s != nil && s.gen == cur {
		return s.val, true
	}
	return nil, false
}

func (r *retained) writeRectSlot(s *rectRetainSlot, v any) {
	cur, prev := r.curGen, r.prevGen
	if s.gen != cur {
		r.curLive++
		if prev >= retainFirstGen && s.gen == prev {
			r.retainedFromPrev++
			s.prevVal = s.val
			s.prevGen = prev
			if !xutil.Same(s.val, v) {
				r.hasStalePrev = true
			}
		} else {
			s.prevVal = nil
			s.prevGen = 0
		}
	} else if s.prevVal != nil && !xutil.Same(s.prevVal, v) {
		r.hasStalePrev = true
	}
	s.val = v
	s.gen = cur
}

func (r *retained) writeIDSlot(s *idRetainSlot, v any) {
	cur, prev := r.curGen, r.prevGen
	if s.gen != cur {
		r.curLive++
		if prev >= retainFirstGen && s.gen == prev {
			r.retainedFromPrev++
			s.prevVal = s.val
			s.prevGen = prev
			if !xutil.Same(s.val, v) {
				r.hasStalePrev = true
			}
		} else {
			s.prevVal = nil
			s.prevGen = 0
		}
	} else if s.prevVal != nil && !xutil.Same(s.prevVal, v) {
		r.hasStalePrev = true
	}
	s.val = v
	s.gen = cur
}

func (r *retained) setCur(at Anchor, slot uint32, v any) {
	r.ensureGen()
	cur, prev := r.curGen, r.prevGen
	if at.ID != nil {
		s := r.idTable.upsert(at.ID, slot, prev, cur)
		r.writeIDSlot(s, v)
		return
	}
	s := r.rectTable.upsert(at.Rect, slot, prev, cur)
	r.writeRectSlot(s, v)
}

func (r *retained) deleteCur(at Anchor, slot uint32) {
	cur := r.curGen
	if cur < retainFirstGen {
		return
	}
	if at.ID != nil {
		if s := r.idTable.find(at.ID, slot); s != nil && s.gen == cur {
			if r.curLive > 0 {
				r.curLive--
			}
			s.id = nil
			s.val = nil
			s.prevVal = nil
			s.gen = retainDeadGen
			s.prevGen = 0
		}
		return
	}
	if s := r.rectTable.find(at.Rect, slot); s != nil && s.gen == cur {
		if r.curLive > 0 {
			r.curLive--
		}
		s.val = nil
		s.prevVal = nil
		s.gen = retainDeadGen
		s.prevGen = 0
	}
}

func (r *retained) findPartialOp(at Anchor, slot uint32) int {
	for i := range r.partialOps {
		op := &r.partialOps[i]
		if op.slot != slot {
			continue
		}
		if at.ID != nil {
			if op.id != nil && xutil.Same(op.id, at.ID) {
				return i
			}
		} else if op.id == nil && op.rect == at.Rect {
			return i
		}
	}
	return -1
}

// endPartial commits staged writes from a completed partial frame and drops
// slots read in it and not stored again.
func (r *retained) endPartial() {
	for i := range r.partialOps {
		op := &r.partialOps[i]
		at := Anchor{Rect: op.rect, ID: op.id}
		if op.stored {
			r.setCur(at, op.slot, op.val)
		} else if op.read {
			r.deleteCur(at, op.slot)
		}
	}
	r.abortPartial()
}

// abortPartial discards staged partial-frame writes without modifying keeps.
func (r *retained) abortPartial() {
	clear(r.partialOps)
	r.partialOps = r.partialOps[:0]
}

// snapshot returns a deep-enough copy of the live current-frame entries
// (cloning *Motion values) for Probe.Strict reference passes.
func (r *retained) snapshot() map[retainKey]any {
	cur := r.curGen
	if cur < retainFirstGen {
		return nil
	}
	var out map[retainKey]any
	add := func(k retainKey, v any) {
		if out == nil {
			out = make(map[retainKey]any)
		}
		if m, ok := v.(*Motion); ok && m != nil {
			cp := *m
			out[k] = &cp
			return
		}
		out[k] = v
	}
	for i := range r.rectTable.slots {
		s := &r.rectTable.slots[i]
		if s.gen == cur {
			add(retainKey{rect: s.rect, slot: s.slot}, s.val)
		}
	}
	for i := range r.idTable.slots {
		s := &r.idTable.slots[i]
		if s.gen == cur {
			add(retainKey{id: s.id, slot: s.slot}, s.val)
		}
	}
	return out
}

// loadPrevSnapshot populates prevGen entries from a Probe.Strict snapshot.
func (r *retained) loadPrevSnapshot(snap map[retainKey]any) {
	if len(snap) == 0 {
		return
	}
	r.prevGen = retainFirstGen
	r.curGen = retainFirstGen + 1
	r.prevLive = len(snap)
	r.curLive = 0
	r.retainedFromPrev = 0
	r.hasStalePrev = false
	for k, v := range snap {
		if k.id != nil {
			s := r.idTable.upsert(k.id, k.slot, r.prevGen, r.curGen)
			s.val = v
			s.gen = r.prevGen
		} else {
			s := r.rectTable.upsert(k.rect, k.slot, r.prevGen, r.curGen)
			s.val = v
			s.gen = r.prevGen
		}
	}
}

// adoptIndex is where last frame's regions are, for adopt. It is built on
// a frame's first handoff and not at all in a frame with none, which is
// most of them: only a handful of widgets adopt.
type adoptIndex struct {
	prevByID    map[any]int  // id to its place in prev, the last one painted
	prevByRect  map[Rect]int // the same for a region with no id
	prevHandler map[any]bool // the handlers of prev that are pointers
	prevIndexed bool
}

// reset forgets the index, which a new prev makes stale. The maps keep
// their storage for the next frame that needs them.
func (x *adoptIndex) reset() {
	x.prevIndexed = false
	clear(x.prevByID)
	clear(x.prevByRect)
	clear(x.prevHandler)
}

var nextSlotID atomic.Uint32

// Slot names one value a widget retains on the Canvas between frames,
// typed like an EnvKey. Make one per animated value or timer with
// NewSlot, as a package variable.
type Slot[T any] struct {
	id   uint32
	name string
}

// NewSlot creates a distinct Slot; name is for messages only.
func NewSlot[T any](name string) Slot[T] { return Slot[T]{id: nextSlotID.Add(1), name: name} }

// Anchor is what retained state is attached to: the widget's ID when it
// has one, so the state follows it wherever it moves, or else the Rect it
// painted.
type Anchor struct {
	Rect Rect
	ID   any
}

// retainKey identifies a Retain slot in snapshots: the anchor and the slot ID.
type retainKey struct {
	rect Rect
	id   any
	slot uint32
}

// Retain stores v for the next frame under at and s, and Retained returns
// what was stored under the same pair last frame. It is how a widget
// rebuilt every frame keeps state that has no signal: a ui.Tooltip's hover
// timer, a Transition's start time. A slot nobody retains again is
// dropped, so state goes away with the widget.
func (c *Canvas) Retain[T any](at Anchor, s Slot[T], v T) {
	if c == nil || (at.ID != nil && !isHashable(at.ID)) {
		return
	}
	f := c.fs()
	if f.partial {
		if idx := f.retained.findPartialOp(at, s.id); idx >= 0 {
			f.retained.partialOps[idx].val = v
			f.retained.partialOps[idx].stored = true
			return
		}
		var op partialRetainOp
		if at.ID != nil {
			op.id = at.ID
		} else {
			op.rect = at.Rect
		}
		op.slot = s.id
		op.val = v
		op.stored = true
		f.retained.partialOps = append(f.retained.partialOps, op)
		return
	}
	f.retained.setCur(at, s.id, v)
}

// Retained returns what Retain stored under at and s last frame.
func (c *Canvas) Retained[T any](at Anchor, s Slot[T]) (T, bool) {
	if c == nil || (at.ID != nil && !isHashable(at.ID)) {
		var zero T
		return zero, false
	}
	f := c.fs()
	var raw any
	var ok bool
	if f.partial {
		raw, ok = f.retained.getCur(at, s.id)
		if idx := f.retained.findPartialOp(at, s.id); idx >= 0 {
			f.retained.partialOps[idx].read = true
		} else {
			var op partialRetainOp
			if at.ID != nil {
				op.id = at.ID
			} else {
				op.rect = at.Rect
			}
			op.slot = s.id
			op.read = true
			f.retained.partialOps = append(f.retained.partialOps, op)
		}
	} else {
		raw, ok = f.retained.getPrev(at, s.id)
	}
	if !ok {
		var zero T
		return zero, false
	}
	v, ok := raw.(T)
	return v, ok
}

// Ease moves a Motion retained under at and s toward target over d and
// returns where it is now, so a control rebuilt every frame keeps
// animating; a switch knob and a tab underline use it. It moves along
// EaseOut; EaseWith takes another curve.
func (c *Canvas) Ease(at Anchor, s Slot[*Motion], target float64, d time.Duration) float64 {
	return c.EaseWith(at, s, target, d, nil)
}

// EaseWith is Ease along e, as Motion.Easing takes it: a design system
// whose transitions run on a curve of its own, CSS's
// cubic-bezier(0.4, 0, 0.2, 1) say, passes it here. Pass the same Easing
// every frame rather than one made anew, which would be an allocation a
// frame; a nil e is EaseOut.
func (c *Canvas) EaseWith(at Anchor, s Slot[*Motion], target float64, d time.Duration, e Easing) float64 {
	if c == nil {
		// Nothing keeps the motion: a new one would be at target at once.
		return target
	}
	f := c.fs()
	var now time.Time
	if clk := f.clock; clk != nil {
		now = clk.peek()
	} else {
		now = FrameTime()
	}
	if at.ID != nil && !isHashable(at.ID) {
		m := f.retained.allocMotion()
		m.Easing(e).MoveTo(target, now, d)
		return m.Value(now)
	}
	r := &f.retained
	if f.partial {
		raw, ok := r.getCur(at, s.id)
		var m *Motion
		if ok {
			m, _ = raw.(*Motion)
		}
		if m == nil {
			m = r.allocMotion()
		}
		m.Easing(e).MoveTo(target, now, d)
		if idx := r.findPartialOp(at, s.id); idx >= 0 {
			r.partialOps[idx].val = m
			r.partialOps[idx].read = true
			r.partialOps[idx].stored = true
		} else {
			var op partialRetainOp
			if at.ID != nil {
				op.id = at.ID
			} else {
				op.rect = at.Rect
			}
			op.slot = s.id
			op.val = m
			op.read = true
			op.stored = true
			r.partialOps = append(r.partialOps, op)
		}
		return m.Value(now)
	}
	// Whole-frame single-probe fast path: find or insert in one table probe.
	r.ensureGen()
	cur, prev := r.curGen, r.prevGen
	var m *Motion
	if at.ID != nil {
		sl := r.idTable.upsert(at.ID, s.id, prev, cur)
		if prev >= retainFirstGen {
			if sl.gen == prev {
				m, _ = sl.val.(*Motion)
			} else if sl.gen == cur && sl.prevGen == prev {
				m, _ = sl.prevVal.(*Motion)
			}
		}
		if m == nil {
			m = r.allocMotion()
		}
		m.Easing(e).MoveTo(target, now, d)
		r.writeIDSlot(sl, m)
		return m.Value(now)
	}
	sl := r.rectTable.upsert(at.Rect, s.id, prev, cur)
	if prev >= retainFirstGen {
		if sl.gen == prev {
			m, _ = sl.val.(*Motion)
		} else if sl.gen == cur && sl.prevGen == prev {
			m, _ = sl.prevVal.(*Motion)
		}
	}
	if m == nil {
		m = r.allocMotion()
	}
	m.Easing(e).MoveTo(target, now, d)
	r.writeRectSlot(sl, m)
	return m.Value(now)
}
