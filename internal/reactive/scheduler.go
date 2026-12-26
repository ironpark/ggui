package reactive

import (
	"cmp"
	"container/heap"
	"slices"
	"sync"
	"sync/atomic"
)

// A goroutine's layout generation counts the changes on it that can move
// something on screen: every StateValue write and every Invalidate. The
// runtime lays a tree out again only when it has advanced, or the window
// changed size, and paints every frame regardless. Its state generation
// counts the writes alone, so that settle can tell a write that happened
// during a layout and go round again.
//
// Both are kept per goroutine, in its scope: a runtime's signals are
// written on the goroutine that runs its frames, and a write a probe on
// another goroutine makes must neither lay this one out again nor make its
// settle go round. Every generation is drawn from genSeq, so no two are
// equal.
var genSeq atomic.Uint64

// RequestLayout asks the runtime to lay out the trees whose frames run on
// this goroutine again next frame. It belongs on the UI goroutine, as a
// signal write does.
func RequestLayout() {
	gid := goroutineID()
	gen := genSeq.Add(1)
	sc := peekScope(gid)
	if sc == nil {
		genCacheBumpLayout(gid, gen)
		return
	}
	sc.layoutGen = gen
	if sc.contained == 0 {
		sc.freeGen = gen
		if sc.onFree != nil {
			sc.onFree()
		}
	}
}

// Contained runs fn, whose writes and layout requests change only what a
// region of the window shows, as a scroll moving its content does: FreeGen
// does not count them, so a frame can paint that region alone. What
// reacts to them later, outside fn, counts as ever.
func Contained(fn func()) {
	sc := pushScope(nil)
	sc.contained++
	defer func() {
		sc.contained--
		popScope(sc)
	}()
	fn()
}

// FreeGen changes with every StateValue write and layout request made
// outside Contained, on this goroutine.
func FreeGen() uint64 {
	gid := goroutineID()
	if sc := peekScope(gid); sc != nil {
		return sc.freeGen
	}
	_, _, freeGen := genCacheGet(gid)
	return freeGen
}

// InRegion runs fn with the computations it makes, and those they own,
// in the region flag stands for: while *flag is true, what they do when they
// run again is Contained, as what the region's layout does is. A scroll
// lays its content out in one, so the rows that mount as it moves and react
// as they are measured change only its viewport.
func InRegion(flag *bool, fn func()) {
	sc := pushScope(nil)
	prev := sc.region
	sc.region = flag
	defer func() {
		sc.region = prev
		popScope(sc)
	}()
	fn()
}

// WatchFree has fn called, nil for nothing, at every write and layout
// request that moves FreeGen on this goroutine, on the writer's stack: what
// keeps a frame from painting a region alone can then be told.
func WatchFree(fn func()) {
	gid := goroutineID()
	if fn == nil {
		if sc := peekScope(gid); sc != nil {
			sc.onFree = nil
			maybeEvictScope(sc)
		}
		return
	}
	getOrCreateScope(gid, nil).onFree = fn
}

// WatchWrites has fn called, nil for nothing, at every write that moves
// StateGen on this goroutine, on the writer's stack, and returns the fn it
// replaces for the caller to put back: who wrote what a frame was painted
// for can then be told, past the helper that ran the writer.
func WatchWrites(fn func()) (prev func()) {
	gid := goroutineID()
	if fn == nil {
		sc := peekScope(gid)
		if sc == nil {
			return nil
		}
		prev, sc.onWrite = sc.onWrite, nil
		maybeEvictScope(sc)
		return prev
	}
	sc := getOrCreateScope(gid, nil)
	prev, sc.onWrite = sc.onWrite, fn
	return prev
}

// markDirty records that a signal this Computation read has changed, and carries
// check on to the readers of the memo it computes.
func markDirty(e *Computation) {
	if e.rt != nil {
		if e.isUser() {
			e.rt.effects.userPending = true
		} else {
			e.rt.effects.dirtyGen++
		}
	}
	if e.state == stateDirty {
		return
	}
	e.mark(stateDirty)
	if e.cell != nil {
		e.cell.markSubsCheck()
	}
}

// mark moves e out of the clean state and queues it for the next flush:
// every such move goes through here, so a flush that runs only the queue
// misses none.
func (e *Computation) mark(state uint8) {
	e.state = state
	if e.rt != nil {
		e.rt.effects.enqueue(e)
	}
}

// markCheck records that an input of this Computation may have changed. It stops
// at an effect that is already dirty or already checked, so the walk is
// linear and a cycle terminates.
func markCheck(e *Computation) {
	if e.rt != nil && e.isUser() {
		e.rt.effects.userPending = true
	}
	if e.state != stateClean {
		return
	}
	// A reader in another runtime learns of the change only through this
	// mark, so its flush must not take itself for settled.
	if e.rt != nil && !e.isUser() {
		e.rt.effects.dirtyGen++
	}
	e.mark(stateCheck)
	if e.cell != nil {
		e.cell.markSubsCheck()
	}
}

// Refresh settles e now: a checked Computation first settles the memos it read,
// which makes it dirty if one of them actually changed, and a dirty Computation
// re-runs. It reports whether the Computation ran, and leaves e clean either way.
func Refresh(e *Computation) (ran bool) {
	if e.isDisposed() || e.isRunning() || e.state == stateClean {
		return false
	}
	if e.state == stateCheck {
		e.settleSources()
		if e.isDisposed() || e.state == stateClean {
			return false
		}
	}
	if e.isDisposed() {
		return false
	}
	if e.state == stateDirty {
		return runEffect(e)
	}
	e.state = stateClean
	return false
}

// settleSources refreshes the producers e read, stopping once e is dirty,
// settled or disposed.
func (e *Computation) settleSources() {
	for _, src := range e.sources {
		p := src.producer()
		if p == nil {
			continue
		}
		if p.isRunning() && e.cell != nil {
			panic("ggui: cyclic Derived")
		}
		Refresh(p)
		if e.isDisposed() || e.state == stateClean || e.state == stateDirty {
			return
		}
	}
}

func runDisconnectSafely(d downstream, firstPanic *any, hasPanic *bool) {
	defer func() {
		if r := recover(); r != nil && !*hasPanic {
			*firstPanic = r
			*hasPanic = true
		}
	}()
	d.disconnectMemo()
}

func drainPendingDisconnect(sc *Scope, base int) {
	if len(sc.pendingDisconnect) <= base {
		return
	}
	prev := sc.drainingDisconnect
	sc.drainingDisconnect = true
	var firstPanic any
	var hasPanic bool
	defer func() {
		clear(sc.pendingDisconnect[base:])
		sc.pendingDisconnect = sc.pendingDisconnect[:base]
		sc.drainingDisconnect = prev
	}()
	for i := base; i < len(sc.pendingDisconnect); i++ {
		m := sc.pendingDisconnect[i]
		if m.cell != nil && !m.cell.hasSubs() {
			runDisconnectSafely(m.cell, &firstPanic, &hasPanic)
		}
	}
	if hasPanic {
		panic(firstPanic)
	}
}

func runEffect(e *Computation) bool {
	sc := pushScope(e.rt)
	basePending := len(sc.pendingDisconnect)
	sc.runEffectDepth++
	defer func() {
		sc.runEffectDepth--
		drainPendingDisconnect(sc, basePending)
		popScope(sc)
	}()

	e.reset(false)
	if e.isDisposed() {
		return false
	}
	e.seq = 0
	e.trackIdx = 0

	childOwner := e
	if e.cell != nil {
		childOwner = nil
	}
	prevListener, prevOwner := sc.listener, sc.owner
	building, prevMeasuring := sc.building, sc.measuring
	if prevMeasuring != nil {
		measuringCount.Add(-1)
	}
	sc.listener, sc.owner, sc.building, sc.measuring = e, childOwner, false, nil
	defer func() {
		if prevMeasuring != nil {
			measuringCount.Add(1)
		}
		sc.listener, sc.owner, sc.building, sc.measuring = prevListener, prevOwner, building, prevMeasuring
		if !e.isDisposed() && int(e.trackIdx) < len(e.sources) {
			e.trimSources()
		}
	}()

	if e.cell == nil {
		if l, ok := e.loop.(EffectLoop); ok {
			l.EffectRan()
		} else {
			e.rt.looseRuns++
		}
	}
	e.state = stateClean
	e.setRunning(true)
	completed := false
	if e.region != nil && *e.region {
		sc.contained++
		defer func() { sc.contained-- }()
	}
	defer func() {
		e.setRunning(false)
		if !completed && !e.isDisposed() {
			e.mark(stateDirty)
		}
	}()
	e.fn()
	completed = true
	return true
}

type effectSet struct {
	mu        sync.Mutex
	count     int
	nextOrder uint64

	// The computations marked since they last ran, in no order: what a
	// flush runs, so that a frame that changed one row of ten thousand
	// looks at that row and not the ten thousand. Bindings and user
	// effects wait apart, as they run in different phases. Confined to
	// the UI thread, like the states they mirror.
	queue, userQueue []*Computation

	// Like Computation.state, these are confined to the UI thread. A signal
	// write advances dirtyGen; only a quiet flush records settledGen.
	// Internal bindings run immediately; new user effects explicitly mark work.
	dirtyGen, settledGen uint64
	flushDepth           int
	userPending          bool

	// The effects the last pass ran, kept for ErrCycle. The slice is
	// reused, so a settled frame allocates nothing for it.
	lastPass []*Computation

	// passBuf is runPass's sorted copy of the queue, kept from pass to
	// pass and taken while one runs, so that a flush nested in a binding
	// makes its own. userPassBuf is the same for flushUsers.
	passBuf     []*Computation
	userPassBuf []*Computation
}

// Runtime is one reactive graph's scheduler: the computations it owns and
// the bookkeeping that tells a flush whether any of them is stale. Signals
// belong to no runtime; a write marks each reader in the reader's own.
//
// A computation belongs to its owner's runtime, and one created with no
// owner to its goroutine's Base. A frame loop builds its tree under
// Runtime.Root, so what the tree creates is flushed by that loop alone, and
// a loop that is never closed leaves nothing behind in anyone else's frames.
//
// A runtime runs on one goroutine at a time. Two runtimes may run on two
// goroutines at once, as probes under t.Parallel do, as long as nothing one
// of them flushes is written from the other: a signal written by one
// goroutine and read by another's computations is a race, runtimes or not.
type Runtime struct {
	// The goroutine running the runtime's frames, in a ggui_debug build;
	// empty otherwise. See thread_debug.go.
	//lint:ignore U1000 only a ggui_debug build checks the goroutine
	runtimeThread
	effects effectSet
	scope   *Scope
	live    atomic.Int64
	// looseRuns counts the runs of effects that belong to no EffectLoop.
	looseRuns uint64

	// Host is whatever the package driving this runtime keeps beside it.
	// The root package keeps its animations and frame clock here.
	Host any
}

// NewRuntime returns an empty Runtime with its own Scope.
func NewRuntime() *Runtime { return &Runtime{scope: &Scope{ownedByRuntime: true}} }

// Scope returns rt's reactive Scope, initializing it on demand for zero-value
// Runtimes.
func (rt *Runtime) Scope() *Scope {
	if rt == nil {
		return nil
	}
	if rt.scope == nil {
		rt.scope = &Scope{ownedByRuntime: true}
	}
	return rt.scope
}

func (s *effectSet) add(e *Computation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextOrder++
	e.order = s.nextOrder
	e.flags |= flagRegistered
	s.count++
}

func (s *effectSet) remove(e *Computation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !e.isRegistered() {
		return
	}
	e.flags &^= flagRegistered
	s.count--
}

// unsettled returns the effects the last flush pass ran, which when the
// passes ran out are the ones the cycle turns, with how many effects there
// were in all. Reading the states afterwards would miss half of them: an
// Computation in a cycle is clean the moment after it runs and dirty the moment
// after its partner does.
func (s *effectSet) unsettled() (stuck []*Computation, total int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastPass, s.count
}

func (s *effectSet) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.count
}

// MaxFlushPasses bounds how far a change propagates through derived values in
// one frame. Chains settle in a pass or two; the cap only stops a cycle.
const MaxFlushPasses = 16

// settled reports whether every write this set was told of has been
// flushed and no outer pass still holds pending computations.
func (s *effectSet) settled() bool { return s.flushDepth == 0 && s.dirtyGen == s.settledGen }

// enqueue puts a computation that just stopped being clean in line for
// the flush that runs its kind. A memo is not queued: it runs when read.
func (s *effectSet) enqueue(e *Computation) {
	if e.isQueued() || e.cell != nil || e.isDisposed() {
		return
	}
	e.setQueued(true)
	if e.isUser() {
		s.userPending = true
		s.userQueue = append(s.userQueue, e)
	} else {
		s.queue = append(s.queue, e)
	}
}

// orderHeap is a min-heap of computations by creation order.
type orderHeap []*Computation

func (h orderHeap) Len() int           { return len(h) }
func (h orderHeap) Less(i, j int) bool { return h[i].order < h[j].order }
func (h orderHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *orderHeap) Push(x any)        { *h = append(*h, x.(*Computation)) }
func (h *orderHeap) Pop() any {
	old := *h
	e := old[len(old)-1]
	old[len(old)-1] = nil
	*h = old[:len(old)-1]
	return e
}

// runPass runs the queued bindings oldest first, as a scan of every
// computation in creation order would, and reports whether any ran. One
// marked while the pass runs joins it if it comes later in that order, and
// waits for the next pass if it comes earlier, as the scan would leave it.
//
// The queue is sorted once and walked in order. Only what is marked while
// the pass runs, usually nothing, goes into a heap, merged with the walk
// by order: heaping the whole queue spent a third of a large flush in
// container/heap's interface calls. The sorted copy is taken from the set
// for the length of the pass, since a binding may flush in the middle of
// one.
func (s *effectSet) runPass() (ran bool) {
	s.flushDepth++
	pass := append(s.passBuf[:0], s.queue...)
	s.passBuf = nil
	clear(s.queue)
	s.queue = s.queue[:0]
	slices.SortFunc(pass, func(a, b *Computation) int { return cmp.Compare(a.order, b.order) })
	// Only passes that enqueue later work need a heap. Passing its address
	// to container/heap makes it escape even on an empty pass.
	var marked *orderHeap
	var pending [4]*Computation
	later := pending[:0]
	var cur *Computation
	i := 0
	defer func() {
		s.flushDepth--
		if cur != nil && !cur.isDisposed() && cur.state != stateClean {
			s.enqueue(cur)
		}
		for _, e := range pass[i:] {
			if !e.isDisposed() && e.state != stateClean {
				e.setQueued(true)
				s.queue = append(s.queue, e)
			} else {
				e.setQueued(false)
			}
		}
		if marked != nil {
			for _, e := range *marked {
				if !e.isDisposed() && e.state != stateClean {
					e.setQueued(true)
					s.queue = append(s.queue, e)
				} else {
					e.setQueued(false)
				}
			}
		}
		for _, e := range later {
			if !e.isDisposed() && e.state != stateClean {
				e.setQueued(true)
				s.queue = append(s.queue, e)
			} else {
				e.setQueued(false)
			}
		}
		clear(pass)
		s.passBuf = pass[:0]
	}()
	for i < len(pass) || marked != nil && marked.Len() > 0 {
		var e *Computation
		if marked != nil && marked.Len() > 0 && (i == len(pass) || (*marked)[0].order < pass[i].order) {
			e = heap.Pop(marked).(*Computation)
		} else {
			e = pass[i]
			i++
		}
		e.setQueued(false)
		cur = e
		if Refresh(e) {
			ran = true
			s.lastPass = append(s.lastPass, e)
		}
		cur = nil
		for _, n := range s.queue {
			if n.order > e.order {
				if marked == nil {
					marked = new(orderHeap)
				}
				heap.Push(marked, n)
			} else {
				later = append(later, n)
			}
		}
		clear(s.queue)
		s.queue = s.queue[:0]
	}
	return ran
}

// Flush re-runs every dirty Computation of rt, repeating until all are quiet.
func (rt *Runtime) Flush() (settled bool) {
	if rt.Settled() {
		return true
	}
	sc := pushScope(rt)
	defer popScope(sc)
	for range MaxFlushPasses {
		if !rt.flushPass() {
			if rt.effects.flushDepth == 0 {
				rt.effects.settledGen = rt.effects.dirtyGen
			}
			return true
		}
	}
	return false
}

// flushPass runs one pass over rt's computations, reporting whether any ran.
func (rt *Runtime) flushPass() bool {
	s := &rt.effects
	clear(s.lastPass)
	s.lastPass = s.lastPass[:0]
	if len(s.queue) == 0 || s.settled() {
		return false
	}
	return s.runPass()
}

// EffectLoop is a frame loop told of each run of an effect that belongs to
// it, whichever loop's flush runs it. What an effect does besides write
// signals, set a field that a paint draws, say, no signal tells of.
type EffectLoop interface{ EffectRan() }

// LooseEffectRuns counts the runs of rt's effects that belong to no
// EffectLoop: any loop may show what they did.
func (rt *Runtime) LooseEffectRuns() uint64 { return rt.looseRuns }

// Settled reports whether every write reaching rt has been flushed.
func (rt *Runtime) Settled() bool {
	return rt.effects.settled()
}

// FlushUsers executes one post-layout pass of the user effects of rt that
// belong to loop, reporting whether any ran.
func (rt *Runtime) FlushUsers(loop any) bool {
	if !rt.effects.userPending {
		return false
	}
	sc := pushScope(rt)
	defer popScope(sc)
	return rt.effects.flushUsers(loop)
}

func (s *effectSet) flushUsers(loop any) (ran bool) {
	s.userPending = false
	pending := s.userPassBuf[:0]
	s.userPassBuf = nil
	kept := s.userQueue[:0]
	for _, e := range s.userQueue {
		switch {
		case e.isDisposed() || e.state == stateClean:
			e.setQueued(false)
		case e.loop == nil || e.loop == loop:
			e.setQueued(false)
			pending = append(pending, e)
		default:
			kept = append(kept, e)
			s.userPending = true
		}
	}
	clear(s.userQueue[len(kept):])
	s.userQueue = kept
	slices.SortFunc(pending, func(a, b *Computation) int { return cmp.Compare(a.order, b.order) })
	clear(s.lastPass)
	s.lastPass = s.lastPass[:0]
	i := 0
	defer func() {
		for _, e := range pending[i:] {
			if !e.isDisposed() && e.state != stateClean {
				s.userPending = true
				s.enqueue(e)
			}
		}
		clear(pending)
		if cap(pending) > cap(s.userPassBuf) {
			s.userPassBuf = pending[:0]
		}
	}()
	for i < len(pending) {
		e := pending[i]
		if Refresh(e) {
			ran = true
			s.lastPass = append(s.lastPass, e)
		}
		i++
	}
	return ran
}

// Unsettled names the effects the last pass of rt's flush ran, for
// ErrCycle, with how many effects rt holds in all.
func (rt *Runtime) Unsettled() (stuck []*Computation, total int) {
	return rt.effects.unsettled()
}

// Count is how many effects rt holds, for a test asserting that a
// construction or teardown left none behind.
func (rt *Runtime) Count() int { return rt.effects.len() }

// StateGen counts StateValue writes, so that a frame can tell whether one
// happened while it was laying out.
func StateGen() uint64 {
	gid := goroutineID()
	if sc := peekScope(gid); sc != nil {
		return sc.stateGen
	}
	stateGen, _, _ := genCacheGet(gid)
	return stateGen
}

// LayoutGen changes whenever something that can move a tree laid out on
// this goroutine changes: a StateValue write or a RequestLayout here.
func LayoutGen() uint64 {
	gid := goroutineID()
	if sc := peekScope(gid); sc != nil {
		return sc.layoutGen
	}
	_, layoutGen, _ := genCacheGet(gid)
	return layoutGen
}
