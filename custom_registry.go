package ggui

import (
	"fmt"
	"hash/maphash"
	"unique"

	"github.com/ironpark/ggui/internal/reactive"
)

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

func (w *world) enterScopeLayoutSlot(parent any, outerCache *CachedWidget) LayoutSlotGuard {
	h := w.slotParentHash(parent)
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
		s.parent = parent
		s.slot = 0
		s.isStable = true
		s.outerCache = outerCache
	} else {
		w.layoutSlots = append(w.layoutSlots, activeSlot{
			hash:       hash,
			parent:     parent,
			slot:       0,
			isStable:   true,
			outerCache: outerCache,
		})
	}
	if r := w.custom; r != nil && r.slottedParents > 0 {
		r.markVisitedSlot(parent, 0)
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
	// Pop before disposing. A panic in user cleanup leaves the remaining
	// orphans queued for the next pass.
	for len(w.orphanSlots) != 0 {
		i := len(w.orphanSlots) - 1
		slot := w.orphanSlots[i]
		w.orphanSlots[i] = nil
		w.orphanSlots = w.orphanSlots[:i]
		slot.queued = false
		if !slot.pinned && len(slot.holders) == 0 && !slot.owner.Disposed() {
			slot.dispose()
		}
	}
	if w.sweepSpanCaches {
		w.sweepSpanCaches = false
		for key, slots := range w.cachedSlots {
			out := slots[:0]
			for _, slot := range slots {
				if !slot.owner.Disposed() {
					out = append(out, slot)
				}
			}
			clear(slots[len(out):])
			if len(out) == 0 || key.Value() == nil {
				delete(w.cachedSlots, key)
			} else {
				w.cachedSlots[key] = out
			}
		}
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
	if until, boundary := resolveScopeBoundary(env); boundary != nil {
		if owner := curCache.scopeWithin(until); owner != nil {
			return curCache, owner
		}
		if !boundary.Disposed() {
			return curCache, boundary
		}
	}
	if owner := curCache.scopeWithin(nil); owner != nil {
		return curCache, owner
	}
	if l := runningLoop(); l != nil {
		return curCache, l.owner
	}
	return curCache, reactive.CurrentOwner()
}

// scopeWithin returns the owner of the innermost live scope around what c lays
// out, looking no further out than until: a plain Cached has none of its
// own, so what mounts under it lives as long as the component around it.
func (c *CachedWidget) scopeWithin(until *CachedWidget) *reactive.Computation {
	for ; c != nil && c != until; c = c.outer {
		if c.scopeOwner != nil && !c.scopeOwner.Disposed() {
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
		if len(w.spanSlots) != 0 && existing.bpID == bpID {
			if owner := w.spanOwner(env, spanKey{custom: existing}, false); owner != nil {
				scopeOwner = owner
			}
		}
		if existing.bpID == bpID && existing.scopeOwner == scopeOwner {
			if existing.lastSlot != slotIdx {
				oldSK := slotBPKey{parent: existing.key.parent, slot: existing.lastSlot, bpID: existing.bpID, userKey: existing.key.userKey}
				if r.lastBySlot[oldSK] == existing {
					delete(r.lastBySlot, oldSK)
				}
			}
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
	// A Custom blueprint can have several independent placements. Keep
	// the actual mount alive only while its own placement is visited.
	if w.spanCollector != nil {
		if owner := w.spanOwner(env, spanKey{custom: cm}, true); owner != nil {
			cm.scopeOwner = owner
		}
	}
	r.mounts[key] = cm
	w.watchScope(cm.scopeOwner)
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
