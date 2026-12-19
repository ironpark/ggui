package reactive

import (
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
)

var liveTracker struct {
	mu     sync.Mutex
	counts map[*Runtime]int
}

func trackLive(rt *Runtime) {
	if rt == nil {
		return
	}
	liveTracker.mu.Lock()
	if liveTracker.counts == nil {
		liveTracker.counts = make(map[*Runtime]int)
	}
	liveTracker.counts[rt]++
	liveTracker.mu.Unlock()
}

func untrackLive(rt *Runtime) {
	if rt == nil {
		return
	}
	liveTracker.mu.Lock()
	if liveTracker.counts != nil {
		n := liveTracker.counts[rt] - 1
		if n <= 0 {
			delete(liveTracker.counts, rt)
		} else {
			liveTracker.counts[rt] = n
		}
	}
	liveTracker.mu.Unlock()
}

// Live returns the number of live (non-disposed) computations and roots
// currently owned by rt. A nil runtime returns 0.
func (rt *Runtime) Live() int {
	if rt == nil {
		return 0
	}
	liveTracker.mu.Lock()
	n := liveTracker.counts[rt]
	liveTracker.mu.Unlock()
	return n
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

type Computation struct {
	callback   func()
	state      uint8
	user       bool
	persistent bool
	// rt is the Runtime whose flushes run this Computation: its owner's, or
	// the creating goroutine's Base for one created with no owner.
	rt *Runtime
	// loop is the frame loop this Computation belongs to, held only so that
	// flushUsers can tell one loop's effects from another's. It is never
	// dereferenced here, so the reactive core needs no frame loop type.
	loop           any
	running        bool
	disposed       bool
	disposedAtomic atomic.Bool

	// cell is the memo's value this Computation computes, if it is a memo's:
	// what carries staleness on to the memo's own readers.
	cell        downstream
	onVersion   func()
	onLastUnsub func()

	// region, when not nil, is the flag of the region the computation was
	// made in or its owner was; see InRegion.
	region *bool

	owner                    *Computation
	firstChild, lastChild    *Computation
	prevSibling, nextSibling *Computation
	cleanupsMu               sync.Mutex
	cleanups                 []cleanupEntry

	// registered is whether the runtime counts the computation; sources
	// are the signals it read when it last ran.
	registered  bool
	liveTracked bool
	sources     []source

	// order is the computation's place in its runtime's creation order,
	// which is the order a flush runs them in: an owner before what it
	// made. queued is set while it waits in that runtime's queue.
	order  uint64
	queued bool

	// Where this Computation was created, in the ggui_debug build only: what
	// lets ErrCycle name the effects a cycle is made of. Empty otherwise.
	origin string

	// Identity for what is constructed under this Computation: keyRoot is the
	// identity of the mounted component or block this Computation is the root of, path
	// is the Computation's place under the nearest such root, by construction
	// order, and seq counts what the current run constructed.
	keyRoot any
	path    string
	seq     int
}

// autoKey is the identity a widget gets from the keyed component it was
// constructed in: the component's mount instance and the widget's place, by
// construction order, under it. It is the same across the component's
// rebuilds, so the widget's hit region, retained state and adoption
// follow it without a Key of its own.
type autoKey struct {
	root any
	path string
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
	k := autoKey{root: root, path: o.path + "/" + strconv.Itoa(o.seq)}
	o.seq++
	return k
}

// place gives e its path under owner: owner's path plus e's construction
// ordinal, or elem when the caller names it, as EachKeyed does with the item key.
func (e *Computation) place(owner *Computation, elem string) {
	if owner == nil {
		return
	}
	if elem == "" {
		elem = strconv.Itoa(owner.seq)
		owner.seq++
	}
	e.path = owner.path + "/" + elem
}

// attach appends a child to its owner's ordered list.
func (e *Computation) attach(owner *Computation) {
	e.owner = owner
	e.prevSibling = owner.lastChild
	if owner.lastChild != nil {
		owner.lastChild.nextSibling = e
	} else {
		owner.firstChild = e
	}
	owner.lastChild = e
}

// detach releases the parent's reference before running cleanup. reset can
// then consume its first child repeatedly, even if cleanup disposes siblings.
func (e *Computation) detach() {
	if e.owner == nil {
		return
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
	e.disposed = true
	e.disposedAtomic.Store(true)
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

// reset undoes everything the last run set up: child effects, cleanups and
// subscriptions. It runs before each re-run and on dispose.
func (e *Computation) reset() {
	var cleanups []cleanupEntry
	defer func() {
		for _, s := range e.sources {
			s.unsubscribe(e)
		}
		clear(cleanups)
		clear(e.sources)
		e.cleanupsMu.Lock()
		if e.disposed {
			e.sources = nil
			clear(e.cleanups)
			e.cleanups = nil
			e.cleanupsMu.Unlock()
			return
		}
		if e.cleanups == nil && cleanups != nil {
			e.cleanups = cleanups[:0]
		}
		e.cleanupsMu.Unlock()
		e.sources = e.sources[:0]
	}()

	var firstPanic any
	var hasPanic bool
	var children []*Computation
	for child := e.firstChild; child != nil; child = child.nextSibling {
		if e.disposed || !child.persistent {
			children = append(children, child)
		}
	}
	for _, child := range children {
		disposeChildSafely(child, &firstPanic, &hasPanic)
	}

	// The cleanups and sources slices are kept for the next run, emptied,
	// so that a computation running again allocates nothing to record what
	// it reads: every re-run used to grow both afresh. The cleanups are
	// taken first, so that one which somehow registers another sees an
	// empty list rather than the one being run.
	e.cleanupsMu.Lock()
	cleanups = e.cleanups
	e.cleanups = nil
	e.cleanupsMu.Unlock()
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

// clearSources unsubscribes e from all upstream sources without disposing e
// or running cleanups; used when an ownerless DerivedValue detaches on 0 subs.
func (e *Computation) clearSources() {
	for _, s := range e.sources {
		s.unsubscribe(e)
	}
	clear(e.sources)
	e.sources = e.sources[:0]
}

func (e *Computation) dispose() {
	if e.disposed {
		return
	}
	e.markDisposed()
	e.markSubtreeDisposedAtomic()
	if e.liveTracked {
		e.liveTracked = false
		untrackLive(e.rt)
	}
	e.detach()
	if e.rt != nil {
		defer e.rt.effects.remove(e)
	}
	e.reset()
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
	if e.disposed {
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
	e := &Computation{callback: fn, user: user, origin: effectOrigin(), region: sc.region}
	e.loop, e.rt = owner.loop, owner.rt
	if e.region == nil {
		e.region = owner.region
	}
	if owner.disposed {
		e.markDisposed()
		return e
	}
	if e.rt == nil {
		panic("ggui: owner has no reactive Runtime")
	}
	e.attach(owner)
	e.place(owner, "")
	e.rt.effects.add(e)
	e.liveTracked = true
	trackLive(e.rt)
	return e
}

// EffectWith runs an internal binding immediately. User effects use a
// separate post-layout phase and never drive widget construction.
func EffectWith(fn func()) (*Computation, func()) {
	e := newComputation(fn, false)
	if e.disposed {
		return e, e.dispose
	}
	ok := false
	defer func() {
		if !ok {
			e.dispose()
		}
	}()
	runEffect(e)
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
	r := &Computation{keyRoot: identity, origin: effectOrigin(), persistent: persistent}
	sc, prevListener, prevOwner := enter(rt, nil, r)
	ok := false
	defer func() {
		sc.setListener(prevListener)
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
		if prevOwner.disposed {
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
	if !r.disposed && r.rt != nil {
		r.liveTracked = true
		trackLive(r.rt)
	}
	fn()
	ok = true
	return r.dispose
}

// WithOwner runs fn with owner as the current owner and no listener.
func WithOwner(owner *Computation, fn func()) {
	var rt *Runtime
	if owner != nil {
		rt = owner.rt
	}
	sc, prevListener, prevOwner := enter(rt, nil, owner)
	defer func() {
		sc.setListener(prevListener)
		sc.owner = prevOwner
		popScope(sc)
	}()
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
	if o.disposed {
		WithOwner(nil, fn)
		return
	}
	o.cleanupsMu.Lock()
	o.cleanups = append(o.cleanups, cleanupEntry{fn: fn})
	o.cleanupsMu.Unlock()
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
	if o.disposed {
		WithOwner(nil, fn)
		return func() {}
	}
	t := &cleanupTicket{}
	o.cleanupsMu.Lock()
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
func (e *Computation) Origin() string { return e.origin }

// Derived reports whether this computation computes a memo's value.
func (e *Computation) Derived() bool { return e.cell != nil }

// Loop and SetLoop carry the frame loop an effect belongs to. It is opaque
// here: the reactive core only ever compares one against another.
func (e *Computation) Loop() any         { return e.loop }
func (e *Computation) SetLoop(v any)     { e.loop = v }
func (e *Computation) Runtime() *Runtime { return e.rt }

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

// fn runs while the scheduler has installed e as the listener. Count nested
// callbacks too, so a zero count always means reads can skip scope lookup.
func (e *Computation) fn() {
	listenerCount.Add(1)
	defer listenerCount.Add(-1)
	e.callback()
}
