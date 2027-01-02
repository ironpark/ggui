package reactive

import (
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
)

func trackLive(rt *Runtime) {
	if rt != nil {
		rt.live.Add(1)
	}
}

func untrackLive(rt *Runtime) {
	if rt != nil {
		rt.live.Add(-1)
	}
}

// Live returns the number of live (non-disposed) computations and roots
// currently owned by rt. A nil runtime returns 0.
func (rt *Runtime) Live() int {
	if rt == nil {
		return 0
	}
	return int(rt.live.Load())
}

// An Computation is clean, or it may be stale. A StateValue write marks its direct
// subscribers dirty and everything downstream of a memo check: check means
// "an input of yours may have changed", and is resolved by refreshing the
// upstream memos, which turns it into dirty or back into clean. It is what
// keeps a reader from seeing one input updated and another not.
const (
	stateClean uint8 = iota
	stateCheck
	stateDirty
)

// Compact bitfield flags for Computation (all UI-thread confined; concurrent
// disposal checks use Computation.disposedAtomic).
const (
	flagUser uint16 = 1 << iota
	flagPersistent
	flagRunning
	flagDisposed
	flagRegistered
	flagLiveTracked
	flagQueued
	flagPlaced      // place() was called on this Computation
	flagNamedPlace  // place() received a non-empty elem, stored in path until materialized
	flagPathReady   // path has been materialized into its full "/..." form
	flagHasCleanups // at least one cleanup was registered since the last reset
	flagHasTicket   // at least one OnCleanupTicket was registered (requires cleanupsMu)
	flagHalted      // halted while leaving: effects, observers, and posted callbacks no longer run
	flagOutroHost   // marks a removable subtree's root Computation as an outro host boundary
)

type Computation struct {
	// Where this Computation was created, in the ggui_debug build only: what
	// lets ErrCycle name the effects a cycle is made of. Zero-sized in release
	// builds, and placed first so Go never adds trailing zero-size padding.
	//
	//lint:ignore U1000 read and written only in ggui_debug builds
	origin debugOrigin

	// Pointer-bearing fields are grouped at the front of the struct so Go GC's
	// ptrdata stops before the pure scalar section below.
	callback func()
	// rt is the Runtime whose flushes run this Computation: its owner's, or
	// the creating goroutine's Base for one created with no owner.
	rt *Runtime
	// loop is the frame loop this Computation belongs to, held only so that
	// flushUsers can tell one loop's effects from another's. It is never
	// dereferenced here, so the reactive core needs no frame loop type.
	loop any

	// cell is the memo's value this Computation computes, if it is a memo's:
	// what carries staleness on to the memo's own readers and drives lazy
	// recomputation and disconnect.
	cell downstream

	// region, when not nil, is the flag of the region the computation was
	// made in or its owner was; see InRegion.
	region *bool

	owner                    *Computation
	firstChild, lastChild    *Computation
	prevSibling, nextSibling *Computation
	sourceIndex              map[*signalCore]int

	// Identity for what is constructed under this Computation: keyRoot is the
	// identity of the mounted component or block this Computation is the root
	// of, and path is lazily materialized on first AutoID() under a keyRoot
	// (holding a pending named elem before materialization when flagNamedPlace
	// is set).
	keyRoot any
	path    string

	cleanups []cleanupEntry

	// sources are the signals this computation read when it last ran.
	// During a re-run, sources[:trackIdx] holds the unique signals already
	// read in the current run and sources[trackIdx:] holds remaining
	// subscriptions from the previous run to be reused or trimmed on exit.
	// sourceIndex is lazily populated when len(sources) > 16.
	//
	// sourcesBuf provides inline backing storage for 1 source so common
	// single-signal computations avoid a heap slice allocation while keeping
	// Computation in the 240 B size class and DerivedValue[int/string] in 416 B.
	// sources is placed last in the pointer prefix so its len/cap words sit
	// outside GC ptrdata.
	sourcesBuf [1]sourceEntry
	sources    []sourceEntry

	// Pure scalar (pointer-free) fields: excluded from GC scanning.
	// order is the computation's place in its runtime's creation order,
	// which is the order a flush runs them in: an owner before what it
	// made.
	order          uint64
	cleanupsMu     sync.Mutex
	trackIdx       int32
	seq            int32
	placeSeq       int32
	flags          uint16
	state          uint8
	disposedAtomic atomic.Bool
	haltedAtomic   atomic.Bool
}

func (e *Computation) isUser() bool        { return e.flags&flagUser != 0 }
func (e *Computation) isPersistent() bool  { return e.flags&flagPersistent != 0 }
func (e *Computation) isRunning() bool     { return e.flags&flagRunning != 0 }
func (e *Computation) isDisposed() bool    { return e.flags&flagDisposed != 0 }
func (e *Computation) isHalted() bool      { return e.flags&flagHalted != 0 }
func (e *Computation) isRegistered() bool  { return e.flags&flagRegistered != 0 }
func (e *Computation) isLiveTracked() bool { return e.flags&flagLiveTracked != 0 }
func (e *Computation) isQueued() bool      { return e.flags&flagQueued != 0 }

func (e *Computation) setRunning(v bool) {
	if v {
		e.flags |= flagRunning
	} else {
		e.flags &^= flagRunning
	}
}

func (e *Computation) setQueued(v bool) {
	if v {
		e.flags |= flagQueued
	} else {
		e.flags &^= flagQueued
	}
}

// autoKey is the identity a widget gets from the keyed component it was
// constructed in: the component's mount instance and the widget's place, by
// construction order, under it. It is the same across the component's
// rebuilds, so the widget's hit region, retained state and adoption
// follow it without a Key of its own.
type autoKey struct {
	root any
	path string
	seq  int32
}

// AutoID returns the identity for a widget being constructed now: nil
// outside a keyed component.
func AutoID() any {
	o := CurrentOwner()
	if o == nil {
		return nil
	}
	var root any
	for r := o; r != nil; r = r.owner {
		if r.keyRoot != nil {
			root = r.keyRoot
			break
		}
	}
	if root == nil {
		return nil
	}
	k := autoKey{root: root, path: o.ensurePath(), seq: o.seq}
	o.seq++
	return k
}

// place records e's construction position under owner without allocating path
// strings eagerly; ensurePath materializes e.path only if AutoID is ever called
// under a keyed ancestor.
func (e *Computation) place(owner *Computation, elem string) {
	if owner == nil {
		return
	}
	e.flags |= flagPlaced
	if elem == "" {
		e.placeSeq = owner.seq
		owner.seq++
		return
	}
	e.path = elem
	e.flags |= flagNamedPlace
}

// ensurePath lazily materializes e.path from its ancestor chain and caches it.
func (e *Computation) ensurePath() string {
	if e.flags&flagPlaced == 0 || e.flags&flagPathReady != 0 {
		return e.path
	}
	var parentPath string
	if e.owner != nil {
		parentPath = e.owner.ensurePath()
	}
	if e.flags&flagNamedPlace != 0 {
		e.path = parentPath + "/" + e.path
	} else {
		e.path = parentPath + "/" + strconv.Itoa(int(e.placeSeq))
	}
	e.flags |= flagPathReady
	return e.path
}

// attach appends e, new and with no children yet, to its owner's ordered
// list. Joining an owner that the disposal of an ancestor has marked and not
// reached yet, it takes the mark: what is under a marked computation is
// marked too, which dispose relies on.
func (e *Computation) attach(owner *Computation) {
	e.owner = owner
	e.prevSibling = owner.lastChild
	if owner.lastChild != nil {
		owner.lastChild.nextSibling = e
	} else {
		owner.firstChild = e
	}
	owner.lastChild = e
	if owner.disposedAtomic.Load() {
		e.disposedAtomic.Store(true)
	}
	if owner.haltedAtomic.Load() {
		e.flags |= flagHalted
		e.haltedAtomic.Store(true)
	}
}

// detach releases the parent's reference before running cleanup. reset can
// then consume its first child repeatedly, even if cleanup disposes siblings.
func (e *Computation) detach() {
	if e.owner == nil {
		return
	}
	if e.keyRoot != nil && e.flags&flagPlaced != 0 && e.flags&flagPathReady == 0 {
		e.ensurePath()
	}
	if e.prevSibling != nil {
		e.prevSibling.nextSibling = e.nextSibling
	} else {
		e.owner.firstChild = e.nextSibling
	}
	if e.nextSibling != nil {
		e.nextSibling.prevSibling = e.prevSibling
	} else {
		e.owner.lastChild = e.prevSibling
	}
	e.owner, e.prevSibling, e.nextSibling = nil, nil, nil
}

type cleanupEntry struct {
	fn     func()
	ticket *cleanupTicket
}

type cleanupTicket struct {
	removed atomic.Bool
}

func (e *Computation) markDisposed() {
	e.flags |= flagDisposed
	e.disposedAtomic.Store(true)
}

// Halt freezes e and every computation owned under it without running cleanups:
// effects, observers, memos, posted callbacks, timers, and frame/key listeners
// owned under e stop firing until e is later disposed. Halt is idempotent and
// one-way; once halted, a subtree is not resumed.
func (e *Computation) Halt() {
	if e == nil || e.isDisposed() || e.isHalted() {
		return
	}
	e.flags |= flagHalted
	e.haltedAtomic.Store(true)
	for c := e.firstChild; c != nil; c = c.nextSibling {
		c.Halt()
	}
}

// Halted reports whether e or an ancestor has been halted. Safe to call from
// any goroutine.
func (e *Computation) Halted() bool { return e != nil && e.haltedAtomic.Load() }

// Stopped reports whether e is either disposed or halted. Safe to call from
// any goroutine.
func (e *Computation) Stopped() bool {
	return e != nil && (e.disposedAtomic.Load() || e.haltedAtomic.Load())
}

// MarkOutroHost marks e as an outro boundary for local-by-default exit
// transitions registered within e's subtree.
func (e *Computation) MarkOutroHost() {
	if e != nil {
		e.flags |= flagOutroHost
	}
}

// FindOutroHost returns the nearest ancestor of e (including e itself) marked
// with MarkOutroHost, or nil if none exists.
func (e *Computation) FindOutroHost() *Computation {
	for c := e; c != nil; c = c.owner {
		if c.flags&flagOutroHost != 0 {
			return c
		}
	}
	return nil
}

func (e *Computation) markSubtreeDisposedAtomic() {
	e.disposedAtomic.Store(true)
	for c := e.firstChild; c != nil; c = c.nextSibling {
		c.markSubtreeDisposedAtomic()
	}
}

func (e *Computation) removeCleanupTicket(t *cleanupTicket) {
	e.cleanupsMu.Lock()
	defer e.cleanupsMu.Unlock()
	for i := len(e.cleanups) - 1; i >= 0; i-- {
		if e.cleanups[i].ticket == t {
			copy(e.cleanups[i:], e.cleanups[i+1:])
			last := len(e.cleanups) - 1
			e.cleanups[last] = cleanupEntry{}
			e.cleanups = e.cleanups[:last]
			if len(e.cleanups) == 0 && cap(e.cleanups) > 16 {
				e.cleanups = nil
			}
			return
		}
	}
}

func disposeChildSafely(c *Computation, firstPanic *any, hasPanic *bool) {
	defer func() {
		if r := recover(); r != nil && !*hasPanic {
			*firstPanic = r
			*hasPanic = true
		}
	}()
	c.dispose()
}

func runCleanupSafely(fn func(), firstPanic *any, hasPanic *bool) {
	defer func() {
		if r := recover(); r != nil && !*hasPanic {
			*firstPanic = r
			*hasPanic = true
		}
	}()
	fn()
}

func (e *Computation) disposeChildren(firstPanic *any, hasPanic *bool) {
	if e.isDisposed() {
		for e.firstChild != nil {
			child := e.firstChild
			disposeChildSafely(child, firstPanic, hasPanic)
			if e.firstChild == child {
				break
			}
		}
		return
	}
	var stackKids [8]*Computation
	children := stackKids[:0]
	for child := e.firstChild; child != nil; child = child.nextSibling {
		if !child.isPersistent() {
			children = append(children, child)
		}
	}
	for _, child := range children {
		disposeChildSafely(child, firstPanic, hasPanic)
	}
}

func unsubscribeSafely(ent sourceEntry, e *Computation, firstPanic *any, hasPanic *bool) {
	defer func() {
		if r := recover(); r != nil && !*hasPanic {
			*firstPanic = r
			*hasPanic = true
		}
	}()
	ent.src.unsubscribeAt(e, ent.subIdx)
}

// reset undoes what the last run set up: child effects, cleanups, and
// (when clearSubs is true or e is disposed) upstream subscriptions.
// Re-runs pass clearSubs=false and diff subscriptions in place via trackIdx.
func (e *Computation) reset(clearSubs bool) {
	var cleanups []cleanupEntry
	var firstPanic any
	var hasPanic bool
	hasTicket := e.flags&flagHasTicket != 0
	defer func() {
		var unsubPanic any
		var hasUnsubPanic bool
		disposed := e.isDisposed()
		if (clearSubs || disposed) && len(e.sources) > 0 {
			for i, ent := range e.sources {
				e.sources[i] = sourceEntry{}
				unsubscribeSafely(ent, e, &unsubPanic, &hasUnsubPanic)
			}
			e.trackIdx = 0
			e.sourceIndex = nil
		}
		if len(cleanups) > 0 {
			clear(cleanups)
		}
		needLock := hasTicket || e.flags&flagHasTicket != 0
		if needLock {
			e.cleanupsMu.Lock()
		}
		if disposed {
			clear(e.sourcesBuf[:])
			e.sources = nil
			clear(e.cleanups)
			e.cleanups = nil
			if needLock {
				e.cleanupsMu.Unlock()
			}
			if hasUnsubPanic && !hasPanic {
				panic(unsubPanic)
			}
			return
		}
		if e.cleanups == nil && cleanups != nil {
			e.cleanups = cleanups[:0]
		}
		if needLock {
			e.cleanupsMu.Unlock()
		}
		if clearSubs {
			e.sources = e.sources[:0]
		}
		if hasUnsubPanic && !hasPanic {
			panic(unsubPanic)
		}
	}()

	if e.firstChild != nil {
		e.disposeChildren(&firstPanic, &hasPanic)
	}

	// The cleanups and sources slices are kept for the next run, emptied,
	// so that a computation running again allocates nothing to record what
	// it reads: every re-run used to grow both afresh. The cleanups are
	// taken first, so that one which somehow registers another sees an
	// empty list rather than the one being run.
	if e.flags&(flagHasCleanups|flagHasTicket) != 0 {
		if hasTicket || e.flags&flagHasTicket != 0 {
			hasTicket = true
			e.cleanupsMu.Lock()
			cleanups = e.cleanups
			e.cleanups = nil
			e.cleanupsMu.Unlock()
		} else {
			cleanups = e.cleanups
			e.cleanups = nil
		}
		e.flags &^= flagHasCleanups
	}
	if len(cleanups) > 0 {
		WithOwner(nil, func() {
			for _, entry := range slices.Backward(cleanups) {
				if entry.ticket != nil && !entry.ticket.removed.CompareAndSwap(false, true) {
					continue
				}
				runCleanupSafely(entry.fn, &firstPanic, &hasPanic)
			}
		})
	}
	if hasPanic {
		panic(firstPanic)
	}
}

func (e *Computation) patchSourceBackIdx(pos int) {
	ent := e.sources[pos]
	if len(ent.src.subs) == 0 {
		ent.src.sub0SrcIdx = uint32(pos)
	} else {
		ent.src.subs[ent.subIdx].srcIdx = uint32(pos)
	}
}

// trackSourceSlow handles non-fast-path source tracking: duplicate reads of
// earlier sources, reordered reads from e.sources[trackIdx+1:], and lazy map
// indexing when len(e.sources) > 16. Returns true if e is already subscribed.
func (e *Computation) trackSourceSlow(s *signalCore) bool {
	ti := int(e.trackIdx)
	if e.sourceIndex == nil && len(e.sources) <= 16 {
		for i := 0; i < ti-1; i++ {
			if e.sources[i].src == s {
				return true
			}
		}
		for j := ti + 1; j < len(e.sources); j++ {
			if e.sources[j].src == s {
				e.sources[ti], e.sources[j] = e.sources[j], e.sources[ti]
				e.patchSourceBackIdx(ti)
				e.patchSourceBackIdx(j)
				e.trackIdx++
				return true
			}
		}
		return false
	}
	if e.sourceIndex == nil {
		e.sourceIndex = make(map[*signalCore]int, len(e.sources)*2)
		for i, ent := range e.sources {
			e.sourceIndex[ent.src] = i
		}
	}
	if idx, ok := e.sourceIndex[s]; ok {
		if idx < ti {
			return true
		}
		other := e.sources[ti]
		e.sources[ti] = e.sources[idx]
		e.sources[idx] = other
		e.patchSourceBackIdx(ti)
		e.patchSourceBackIdx(idx)
		e.sourceIndex[s] = ti
		e.sourceIndex[other.src] = idx
		e.trackIdx++
		return true
	}
	return false
}

// insertSource records a newly subscribed source s at e.trackIdx, displacing
// any unseen source at that slot to the end so remaining tail elements stay
// aligned for subsequent reads, and returns its slot index in e.sources.
func (e *Computation) insertSource(s *signalCore) uint32 {
	if e.sources == nil {
		e.sources = e.sourcesBuf[:0]
	}
	spilling := len(e.sources) == len(e.sourcesBuf) && &e.sources[0] == &e.sourcesBuf[0]
	ti := int(e.trackIdx)
	if ti == len(e.sources) {
		e.sources = append(e.sources, sourceEntry{src: s})
		if spilling {
			clear(e.sourcesBuf[:])
		}
		if e.sourceIndex != nil {
			e.sourceIndex[s] = ti
		}
		e.trackIdx++
		return uint32(ti)
	}
	displaced := e.sources[ti]
	e.sources = append(e.sources, displaced)
	if spilling {
		clear(e.sourcesBuf[:])
	}
	newPos := len(e.sources) - 1
	e.patchSourceBackIdx(newPos)
	e.sources[ti] = sourceEntry{src: s}
	if e.sourceIndex != nil {
		e.sourceIndex[displaced.src] = newPos
		e.sourceIndex[s] = ti
	}
	e.trackIdx++
	return uint32(ti)
}

// hasTracked reports whether s has already been read in the current run of e
// (i.e. sits in e.sources[:e.trackIdx]). Used while e.running is true so
// writes to stale tail sources do not spuriously mark e dirty/check.
func (e *Computation) hasTracked(s *signalCore) bool {
	ti := int(e.trackIdx)
	if e.sourceIndex != nil {
		idx, ok := e.sourceIndex[s]
		return ok && idx < ti
	}
	for i := 0; i < ti; i++ {
		if e.sources[i].src == s {
			return true
		}
	}
	return false
}

// trimSources unsubscribes any stale tail sources not read during the just-
// finished run of e.
func (e *Computation) trimSources() {
	n := len(e.sources)
	start := int(e.trackIdx)
	if start >= n {
		return
	}
	dropIndex := e.sourceIndex != nil && start <= 16
	var firstPanic any
	var hasPanic bool
	for i := start; i < n; i++ {
		ent := e.sources[i]
		e.sources[i] = sourceEntry{}
		if e.sourceIndex != nil && !dropIndex {
			delete(e.sourceIndex, ent.src)
		}
		unsubscribeSafely(ent, e, &firstPanic, &hasPanic)
	}
	e.sources = e.sources[:start]
	if dropIndex {
		e.sourceIndex = nil
	}
	if hasPanic {
		panic(firstPanic)
	}
}

// clearSources unsubscribes e from all upstream sources without disposing e
// or running cleanups; used when an ownerless DerivedValue detaches on 0 subs.
func (e *Computation) clearSources() {
	if len(e.sources) == 0 {
		e.trackIdx = 0
		e.sourceIndex = nil
		return
	}
	var firstPanic any
	var hasPanic bool
	for i, ent := range e.sources {
		e.sources[i] = sourceEntry{}
		unsubscribeSafely(ent, e, &firstPanic, &hasPanic)
	}
	e.sources = e.sources[:0]
	e.trackIdx = 0
	e.sourceIndex = nil
	if hasPanic {
		panic(firstPanic)
	}
}

func (e *Computation) dispose() {
	if e.isDisposed() {
		return
	}
	// Marked by an ancestor's disposal, e has a subtree marked with it: each
	// level marking its own again would make a deep tree's disposal quadratic.
	marked := e.disposedAtomic.Load()
	e.markDisposed()
	if !marked {
		e.markSubtreeDisposedAtomic()
	}
	if e.isLiveTracked() {
		e.flags &^= flagLiveTracked
		untrackLive(e.rt)
	}
	e.detach()
	if e.rt != nil {
		defer e.rt.effects.remove(e)
	}
	e.reset(true)
}

// Watch runs fn with src's value after layout, and after changes. Reads made
// inside fn are untracked so Watch subscribes only to src. It returns a
// dispose function, like Effect.
func Watch[T any](src Readable[T], fn func(T)) (dispose func()) {
	return Effect(func() Cleanup {
		v := Get(src)
		Untrack(func() struct{} {
			fn(v)
			return struct{}{}
		})
		return nil
	})
}

// Observe runs fn now and again when what it read changes, without making
// it a user effect. It is Effect without the post-layout pass.
func Observe(fn func()) (dispose func()) {
	_, dispose = EffectWith(fn)
	return dispose
}

// Cleanup releases an effect or a mounted resource. It may be nil.
type Cleanup = func()

// Effect schedules a side effect after layout. It belongs to the current
// owner; its cleanup runs untracked before another execution and on disposal.
func Effect(fn func() Cleanup) Cleanup {
	CheckUIThread("Effect")
	e := newComputation(func() {
		if cleanup := fn(); cleanup != nil {
			OnCleanup(cleanup)
		}
	}, true)
	if e.isDisposed() {
		return e.dispose
	}
	e.rt.effects.userPending = true
	e.rt.effects.dirtyGen++
	e.mark(stateDirty)
	return e.dispose
}

// newComputation makes a computation under the current owner.
func newComputation(fn func(), user bool) *Computation {
	sc := peekCurrent()
	var owner *Computation
	if sc != nil {
		owner = sc.owner
	}
	if owner == nil {
		if user {
			panic("ggui: Effect requires an owner; use Component or Root")
		}
		panic("ggui: Observe requires an owner; use Component or Root")
	}
	var flags uint16
	if user {
		flags = flagUser
	}
	e := &Computation{callback: fn, region: sc.region, flags: flags}
	e.setOrigin(effectOrigin())
	e.loop, e.rt = owner.loop, owner.rt
	if e.region == nil {
		e.region = owner.region
	}
	if owner.isDisposed() {
		e.markDisposed()
		return e
	}
	if e.rt == nil {
		panic("ggui: owner has no reactive Runtime")
	}
	e.attach(owner)
	e.place(owner, "")
	e.rt.effects.add(e)
	e.flags |= flagLiveTracked
	trackLive(e.rt)
	return e
}

// EffectWith runs an internal binding immediately. User effects use a
// separate post-layout phase and never drive widget construction.
func EffectWith(fn func()) (*Computation, func()) {
	e := newComputation(fn, false)
	if e.isDisposed() {
		return e, e.dispose
	}
	ok := false
	defer func() {
		if !ok {
			e.dispose()
		}
	}()
	runEffectIn(peekCurrent(), e)
	ok = true
	return e, e.dispose
}

// Root runs fn untracked under a fresh owner that never re-runs, so effects
// and components fn creates live until the returned dispose is called or the
// enclosing owner is disposed. It is how a container keeps children alive
// across its own re-runs; EachKeyed uses it per key.
func Root(fn func()) (dispose func()) {
	return rootIn(nil, nil, "", true, fn)
}

// RootWith is Root for a root that is the instance of a keyed component
// (identity) or has a name of its own under its owner (elem), for the
// identities AutoID derives.
func RootWith(identity any, elem string, fn func()) (dispose func()) {
	return rootIn(nil, identity, elem, false, fn)
}

// Root is the package Root for a root whose computations rt flushes,
// whatever the current owner's runtime: how a frame loop gives the tree it
// builds a graph of its own.
func (rt *Runtime) Root(fn func()) (dispose func()) {
	return rootIn(rt, nil, "", true, fn)
}

// RootWith is (rt *Runtime).Root with a root identity so AutoID produces
// stable positional keys for top-level builders and reactive blocks directly
// under this runtime's root owner.
func (rt *Runtime) RootWith(identity any, fn func()) (dispose func()) {
	return rootIn(rt, identity, "", true, fn)
}

func hasKeyRoot(o *Computation) bool {
	for r := o; r != nil; r = r.owner {
		if r.keyRoot != nil {
			return true
		}
	}
	return false
}

// rootIn is RootWith with the root's runtime chosen: rt, or when nil the
// owner's, or the goroutine's Base. A persistent root is Root's.
// When rt is non-nil (an independent top-level runtime root such as a window
// or app root), it is never attached to prevOwner so closing another window or
// unmounting a component cannot dispose an independent window.
func rootIn(rt *Runtime, identity any, elem string, persistent bool, fn func()) (dispose func()) {
	if rt == nil {
		cur := peekCurrent()
		if cur == nil || cur.owner == nil || cur.owner.rt == nil {
			panic("ggui: Root requires an owner or Runtime")
		}
	}
	var flags uint16
	if persistent {
		flags = flagPersistent
	}
	r := &Computation{keyRoot: identity, flags: flags}
	r.setOrigin(effectOrigin())
	sc, prevListener, prevDeps, prevOwner := enter(rt, nil, r)
	ok := false
	defer func() {
		sc.setTracking(prevListener, prevDeps)
		sc.owner = prevOwner
		if !ok {
			r.dispose()
		}
		popScope(sc)
	}()
	r.region = sc.region
	if rt == nil && prevOwner != nil {
		r.loop, r.rt = prevOwner.loop, prevOwner.rt
		if r.region == nil {
			r.region = prevOwner.region
		}
		if prevOwner.isDisposed() {
			r.markDisposed()
		} else {
			r.attach(prevOwner)
			if persistent && identity == nil && hasKeyRoot(prevOwner) {
				// Each persistent Root under a keyed ancestor gets its own
				// mount token so independent controls created across Observe
				// re-runs never collide on the same positional AutoID path.
				r.keyRoot = r
			} else {
				r.place(prevOwner, elem)
			}
		}
	}
	if rt != nil {
		r.rt = rt
	}
	if !r.isDisposed() && r.rt != nil {
		r.flags |= flagLiveTracked
		trackLive(r.rt)
	}
	if !r.isHalted() {
		fn()
	}
	ok = true
	return r.dispose
}

// OwnerGuard restores an owner scope opened with BeginOwner.
type OwnerGuard struct {
	sc           *Scope
	prevListener *Computation
	prevDeps     *[]depVer
	prevOwner    *Computation
}

// BeginOwner installs owner as the current owner with no listener, without
// requiring a closure. Callers must invoke g.End() (typically via defer).
func BeginOwner(owner *Computation) OwnerGuard {
	var rt *Runtime
	if owner != nil {
		rt = owner.rt
	}
	sc, prevListener, prevDeps, prevOwner := enter(rt, nil, owner)
	return OwnerGuard{sc: sc, prevListener: prevListener, prevDeps: prevDeps, prevOwner: prevOwner}
}

// End restores the previous listener, dependency target, and owner.
func (g OwnerGuard) End() {
	g.sc.setTracking(g.prevListener, g.prevDeps)
	g.sc.owner = g.prevOwner
	popScope(g.sc)
}

// WithOwner runs fn with owner as the current owner and no listener.
func WithOwner(owner *Computation, fn func()) {
	g := BeginOwner(owner)
	defer g.End()
	fn()
}

// CurrentOwner returns the running goroutine's owner, or nil.
func CurrentOwner() *Computation {
	if sc := peekCurrent(); sc != nil {
		return sc.owner
	}
	return nil
}

// OnCleanup registers fn to run before the enclosing Effect re-runs and when
// it is disposed. Call it from inside an Effect, a Builder or a Component
// setup, for timers, subscriptions and anything else that must be undone.
func OnCleanup(fn func()) {
	o := CurrentOwner()
	if o == nil {
		panic("ggui: OnCleanup requires an owner")
	}
	if o.isDisposed() {
		WithOwner(nil, fn)
		return
	}
	if o.flags&flagHasTicket != 0 {
		o.cleanupsMu.Lock()
		o.cleanups = append(o.cleanups, cleanupEntry{fn: fn})
		o.cleanupsMu.Unlock()
	} else {
		o.cleanups = append(o.cleanups, cleanupEntry{fn: fn})
	}
	o.flags |= flagHasCleanups
}

// OnCleanupTicket registers fn on the current owner like OnCleanup and returns
// an idempotent, goroutine-safe unregister function that removes fn from the
// owner and reclaims its slot. If the owner is already disposed, fn runs
// immediately and the returned unregister is a no-op.
func OnCleanupTicket(fn func()) (unregister func()) {
	o := CurrentOwner()
	if o == nil {
		panic("ggui: OnCleanupTicket requires an owner")
	}
	if fn == nil {
		return func() {}
	}
	if o.isDisposed() {
		WithOwner(nil, fn)
		return func() {}
	}
	t := &cleanupTicket{}
	o.cleanupsMu.Lock()
	o.flags |= flagHasCleanups | flagHasTicket
	o.cleanups = append(o.cleanups, cleanupEntry{fn: fn, ticket: t})
	o.cleanupsMu.Unlock()
	return func() {
		if !t.removed.CompareAndSwap(false, true) {
			return
		}
		o.removeCleanupTicket(t)
	}
}

// The frame loop drives the reactive core from the root package. These are
// the entry points it needs; everything else here stays private.

// Disposed reports whether this computation's owner has been torn down.
// Safe to call concurrently from any goroutine.
func (e *Computation) Disposed() bool { return e.disposedAtomic.Load() }

// CleanupCount returns the number of currently registered cleanups on e.
func (e *Computation) CleanupCount() int {
	if e == nil {
		return 0
	}
	e.cleanupsMu.Lock()
	n := len(e.cleanups)
	e.cleanupsMu.Unlock()
	return n
}

// Origin is where this computation was created, in a ggui_debug build, for
// the ErrCycle message the frame loop builds.
func (e *Computation) Origin() string { return e.getOrigin() }

// Derived reports whether this computation computes a memo's value.
func (e *Computation) Derived() bool { return e.cell != nil }

// Loop and SetLoop carry the frame loop an effect belongs to. It is opaque
// here: the reactive core only ever compares one against another.
func (e *Computation) Loop() any         { return e.loop }
func (e *Computation) SetLoop(v any)     { e.loop = v }
func (e *Computation) Runtime() *Runtime { return e.rt }

// HasAncestor reports whether e is ancestor or a live descendant of ancestor,
// walking owner pointers upward with zero allocations.
func (e *Computation) HasAncestor(ancestor *Computation) bool {
	if e == nil || ancestor == nil {
		return false
	}
	for cur := e; cur != nil; cur = cur.owner {
		if cur == ancestor {
			return true
		}
	}
	return false
}

// Children lists this computation's live children, oldest first. The
// ownership tree is private; this is for a caller that only needs to see
// what is still attached.
func (e *Computation) Children() []*Computation {
	var out []*Computation
	for c := e.firstChild; c != nil; c = c.nextSibling {
		out = append(out, c)
	}
	return out
}

// fnIn runs while the scheduler has installed e as the listener on sc.
func (e *Computation) fnIn(sc *Scope) {
	if e.callback != nil {
		e.callback()
	} else if e.cell != nil {
		e.cell.computeMemoIn(sc)
	}
}
