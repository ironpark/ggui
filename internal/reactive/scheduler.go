package reactive

import (
	"cmp"
	"slices"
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
	if e.rt != nil && !e.isUser() {
		e.rt.effects.dirtyGen++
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
	if e.isDisposed() || e.isHalted() || e.isRunning() || e.state == stateClean {
		return false
	}
	return refreshIn(nil, e)
}

func refreshIn(sc *Scope, e *Computation) (ran bool) {
	if e.isDisposed() || e.isHalted() || e.isRunning() || e.state == stateClean {
		return false
	}
	if e.state == stateCheck {
		e.settleSourcesIn(sc)
		if e.isDisposed() || e.isHalted() || e.state == stateClean {
			return false
		}
	}
	if e.isDisposed() || e.isHalted() {
		return false
	}
	if e.state == stateDirty {
		return runEffectIn(sc, e)
	}
	e.state = stateClean
	return false
}

// settleSourcesIn refreshes the producers e read, stopping once e is dirty,
// settled or disposed.
func (e *Computation) settleSourcesIn(sc *Scope) {
	for _, ent := range e.sources {
		p := ent.src.memo
		if p == nil {
			continue
		}
		if p.isRunning() && e.cell != nil {
			panic("ggui: cyclic Derived")
		}
		refreshIn(sc, p)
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

func trimSourcesSafely(e *Computation, firstPanic *any, hasPanic *bool) {
	defer func() {
		if r := recover(); r != nil && !*hasPanic {
			*firstPanic = r
			*hasPanic = true
		}
	}()
	e.trimSources()
}

func drainPendingDisconnectSafely(sc *Scope, base int, firstPanic *any, hasPanic *bool) {
	defer func() {
		if r := recover(); r != nil && !*hasPanic {
			*firstPanic = r
			*hasPanic = true
		}
	}()
	drainPendingDisconnect(sc, base)
}

func runEffectIn(sc *Scope, e *Computation) bool {
	if e.isDisposed() || e.isHalted() {
		return false
	}
	pushed := false
	if sc == nil {
		sc = pushScope(e.rt)
		pushed = true
	}
	basePending := len(sc.pendingDisconnect)
	sc.runEffectDepth++

	var (
		prevListener  *Computation
		prevDeps      *[]depVer
		prevOwner     *Computation
		prevBuilding  bool
		prevMeasuring func(LayoutSource, uint64)
		prevLayout    bool
		scopeSaved    bool
		started       bool
		completed     bool
		inRegion      bool
	)
	defer func() {
		if inRegion {
			sc.contained--
		}
		if started {
			e.setRunning(false)
			if !completed && !e.isDisposed() {
				e.mark(stateDirty)
			}
		}
		if scopeSaved {
			sc.setRecorder(prevMeasuring, prevLayout)
			sc.setTracking(prevListener, prevDeps)
			sc.owner, sc.building = prevOwner, prevBuilding
		}
		var teardownPanic any
		var hasTeardownPanic bool
		if started && !e.isDisposed() && int(e.trackIdx) < len(e.sources) {
			trimSourcesSafely(e, &teardownPanic, &hasTeardownPanic)
		}
		sc.runEffectDepth--
		if len(sc.pendingDisconnect) > basePending {
			drainPendingDisconnectSafely(sc, basePending, &teardownPanic, &hasTeardownPanic)
		}
		if pushed {
			popScope(sc)
		}
		if completed && hasTeardownPanic {
			panic(teardownPanic)
		}
	}()

	// Run reset before modifying scope tracking; memos never have children or cleanups,
	// and plain computations with no children/cleanups skip reset entirely.
	if e.cell == nil && (e.firstChild != nil || e.flags&flagHasCleanups != 0) {
		e.reset(false)
		if e.isDisposed() {
			return false
		}
	}

	e.seq = 0
	e.trackIdx = 0

	childOwner := e
	if e.cell != nil {
		childOwner = nil
	}
	prevListener, prevDeps, prevOwner = sc.listener, sc.depsTarget, sc.owner
	prevBuilding = sc.building
	prevMeasuring, prevLayout = sc.measuring, sc.layoutMeasuring
	scopeSaved = true
	sc.setRecorder(nil, false)
	sc.owner, sc.building = childOwner, false

	if e.cell == nil {
		// Notify EffectLoop untracked before installing e as sc.listener so
		// external EffectRan hooks cannot spuriously subscribe e or unbalance listenerCount.
		sc.setTracking(nil, nil)
		if l, ok := e.loop.(EffectLoop); ok {
			l.EffectRan()
		} else {
			e.rt.looseRuns++
		}
		if e.isDisposed() {
			return false
		}
	}
	sc.setTracking(e, nil)
	e.state = stateClean
	e.setRunning(true)
	started = true
	if e.region != nil && *e.region {
		sc.contained++
		inRegion = true
	}
	e.fnIn(sc)
	completed = true
	return true
}

// orderedComp pairs a Computation with its cached creation order so sorting
// and 4-ary min-heap sifting never chase pointers into 240 B Computation structs.
type orderedComp struct {
	comp  *Computation
	order uint64
}

type passFrame struct {
	pass   []orderedComp
	idx    int
	marked []orderedComp // 4-ary min-heap by order
	later  []*Computation
}

type effectSet struct {
	count     atomic.Int64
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
	userPending          bool

	// Active runPass stack frames; non-empty during a pass so a nested Flush
	// can reclaim and settle remaining outer computations.
	frames []passFrame

	// The effects the last pass ran, kept for ErrCycle. The slice is
	// reused, so a settled frame allocates nothing for it.
	lastPass []*Computation

	// Reusable scratch buffers pooled across passes to keep steady-state
	// flushes zero-allocation.
	passBuf     []orderedComp
	markedBuf   []orderedComp
	radixBuf    []orderedComp
	laterBuf    []*Computation
	userPassBuf []orderedComp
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
	s.nextOrder++
	e.order = s.nextOrder
	e.flags |= flagRegistered
	s.count.Add(1)
}

func (s *effectSet) remove(e *Computation) {
	if !e.isRegistered() {
		return
	}
	e.flags &^= flagRegistered
	s.count.Add(-1)
}

// unsettled returns the effects the last flush pass ran, which when the
// passes ran out are the ones the cycle turns, with how many effects there
// were in all. Reading the states afterwards would miss half of them: an
// Computation in a cycle is clean the moment after it runs and dirty the moment
// after its partner does.
func (s *effectSet) unsettled() (stuck []*Computation, total int) {
	return s.lastPass, int(s.count.Load())
}

func (s *effectSet) len() int {
	return int(s.count.Load())
}

// MaxFlushPasses bounds how far a change propagates through derived values in
// one frame. Chains settle in a pass or two; the cap only stops a cycle.
const MaxFlushPasses = 16

// settled reports whether every write this set was told of has been
// flushed and no outer pass still holds pending computations.
func (s *effectSet) settled() bool { return len(s.frames) == 0 && s.dirtyGen == s.settledGen }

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

// Concrete zero-alloc 4-ary min-heap over orderedComp by order.
func heapPush4(h []orderedComp, item orderedComp) []orderedComp {
	h = append(h, item)
	i := len(h) - 1
	for i > 0 {
		p := (i - 1) >> 2
		if h[p].order <= item.order {
			break
		}
		h[i] = h[p]
		i = p
	}
	h[i] = item
	return h
}

func heapPop4(h []orderedComp) (orderedComp, []orderedComp) {
	top := h[0]
	last := len(h) - 1
	item := h[last]
	h[last] = orderedComp{}
	h = h[:last]
	if last == 0 {
		return top, h
	}
	i := 0
	for {
		c := (i << 2) + 1
		if c >= last {
			break
		}
		best := c
		bestOrd := h[c].order
		end := min(c+4, last)
		for j := c + 1; j < end; j++ {
			if h[j].order < bestOrd {
				best = j
				bestOrd = h[j].order
			}
		}
		if item.order <= bestOrd {
			break
		}
		h[i] = h[best]
		i = best
	}
	h[i] = item
	return top, h
}

// sortOrderedComps sorts a in ascending order using an O(N) already-sorted
// check, pdqsort for small batches, and zero-alloc LSD radix sort for large
// unsorted batches (>= 64).
func (s *effectSet) sortOrderedComps(a []orderedComp) {
	n := len(a)
	if n <= 1 {
		return
	}
	sorted := true
	minOrd, maxOrd := a[0].order, a[0].order
	for i := 1; i < n; i++ {
		ord := a[i].order
		if ord < a[i-1].order {
			sorted = false
		}
		if ord < minOrd {
			minOrd = ord
		}
		if ord > maxOrd {
			maxOrd = ord
		}
	}
	if sorted {
		return
	}
	if n < 64 {
		slices.SortFunc(a, func(x, y orderedComp) int { return cmp.Compare(x.order, y.order) })
		return
	}
	span := maxOrd - minOrd
	passes := 0
	for v := span; v > 0; v >>= 8 {
		passes++
	}
	tmp := slices.Grow(s.radixBuf[:0], n)[:n]
	src, dst := a, tmp
	var counts [256]int
	for p := range passes {
		shift := uint(p * 8)
		counts = [256]int{}
		for i := range n {
			b := ((src[i].order - minOrd) >> shift) & 0xff
			counts[b]++
		}
		off := 0
		for b := range 256 {
			c := counts[b]
			counts[b] = off
			off += c
		}
		for i := range n {
			b := ((src[i].order - minOrd) >> shift) & 0xff
			dst[counts[b]] = src[i]
			counts[b]++
		}
		src, dst = dst, src
	}
	if passes&1 == 1 {
		copy(a, src)
	}
	clear(tmp)
	s.radixBuf = tmp[:0]
}

// reclaimOuterFrames pulls any remaining unrun computations from enclosing
// runPass frames into s.queue so a nested Flush sees and settles them.
func (s *effectSet) reclaimOuterFrames() {
	for fi := range s.frames {
		f := &s.frames[fi]
		for f.idx < len(f.pass) {
			e := f.pass[f.idx].comp
			f.pass[f.idx] = orderedComp{}
			f.idx++
			if !e.isDisposed() && e.state != stateClean {
				e.setQueued(true)
				s.queue = append(s.queue, e)
			} else {
				e.setQueued(false)
			}
		}
		if len(f.marked) > 0 {
			for _, item := range f.marked {
				e := item.comp
				if !e.isDisposed() && e.state != stateClean {
					e.setQueued(true)
					s.queue = append(s.queue, e)
				} else {
					e.setQueued(false)
				}
			}
			clear(f.marked)
			f.marked = f.marked[:0]
		}
		if len(f.later) > 0 {
			for _, e := range f.later {
				if !e.isDisposed() && e.state != stateClean {
					e.setQueued(true)
					s.queue = append(s.queue, e)
				} else {
					e.setQueued(false)
				}
			}
			clear(f.later)
			f.later = f.later[:0]
		}
	}
}

func (s *effectSet) runPassIn(sc *Scope, recordLast bool) (ran bool) {
	pass := s.passBuf[:0]
	s.passBuf = nil
	pass = slices.Grow(pass, len(s.queue))
	for _, e := range s.queue {
		pass = append(pass, orderedComp{comp: e, order: e.order})
	}
	clear(s.queue)
	s.queue = s.queue[:0]
	s.sortOrderedComps(pass)
	depth := len(s.frames)
	later := s.laterBuf[:0]
	s.laterBuf = nil
	marked := s.markedBuf[:0]
	s.markedBuf = nil
	s.frames = append(s.frames, passFrame{pass: pass, marked: marked, later: later})
	var cur *Computation
	defer func() {
		f := &s.frames[depth]
		if cur != nil && !cur.isDisposed() && cur.state != stateClean {
			s.enqueue(cur)
		}
		for _, item := range f.pass[f.idx:] {
			e := item.comp
			if !e.isDisposed() && e.state != stateClean {
				e.setQueued(true)
				s.queue = append(s.queue, e)
			} else {
				e.setQueued(false)
			}
		}
		for _, item := range f.marked {
			e := item.comp
			if !e.isDisposed() && e.state != stateClean {
				e.setQueued(true)
				s.queue = append(s.queue, e)
			} else {
				e.setQueued(false)
			}
		}
		for _, e := range f.later {
			if !e.isDisposed() && e.state != stateClean {
				e.setQueued(true)
				s.queue = append(s.queue, e)
			} else {
				e.setQueued(false)
			}
		}
		clear(f.pass)
		if cap(f.pass) > cap(s.passBuf) {
			s.passBuf = f.pass[:0]
		}
		clear(f.marked)
		if cap(f.marked) > cap(s.markedBuf) {
			s.markedBuf = f.marked[:0]
		}
		clear(f.later)
		if cap(f.later) > cap(s.laterBuf) {
			s.laterBuf = f.later[:0]
		}
		s.frames[depth] = passFrame{}
		s.frames = s.frames[:depth]
	}()
	for {
		f := &s.frames[depth]
		hasMarked := len(f.marked) > 0
		if f.idx >= len(f.pass) && !hasMarked {
			break
		}
		var e *Computation
		var eOrder uint64
		if hasMarked && (f.idx == len(f.pass) || f.marked[0].order < f.pass[f.idx].order) {
			var top orderedComp
			top, f.marked = heapPop4(f.marked)
			e, eOrder = top.comp, top.order
		} else {
			item := f.pass[f.idx]
			f.pass[f.idx] = orderedComp{}
			f.idx++
			e, eOrder = item.comp, item.order
		}
		if e.isRunning() {
			// Actively executing in an enclosing stack frame; retain in later
			// so the enclosing flush re-runs it once it exits.
			if !e.isDisposed() && e.state != stateClean {
				f.later = append(f.later, e)
			} else {
				e.setQueued(false)
			}
			continue
		}
		e.setQueued(false)
		cur = e
		if refreshIn(sc, e) {
			ran = true
			if recordLast {
				s.lastPass = append(s.lastPass, e)
			}
		}
		cur = nil
		f = &s.frames[depth]
		for _, n := range s.queue {
			if n.isDisposed() || n.state == stateClean {
				n.setQueued(false)
				continue
			}
			if n.order > eOrder {
				f.marked = heapPush4(f.marked, orderedComp{comp: n, order: n.order})
			} else {
				f.later = append(f.later, n)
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
	for pass := range MaxFlushPasses {
		recordLast := pass == MaxFlushPasses-1
		if !rt.flushPassIn(sc, recordLast) {
			if len(rt.effects.frames) == 0 {
				rt.effects.settledGen = rt.effects.dirtyGen
			}
			if len(rt.effects.lastPass) > 0 {
				clear(rt.effects.lastPass)
				rt.effects.lastPass = rt.effects.lastPass[:0]
			}
			return len(rt.effects.queue) == 0
		}
	}
	return false
}

// flushPassIn runs one pass over rt's computations, reporting whether any ran.
func (rt *Runtime) flushPassIn(sc *Scope, recordLast bool) bool {
	s := &rt.effects
	if len(s.frames) > 0 {
		s.reclaimOuterFrames()
	}
	if recordLast && len(s.lastPass) > 0 {
		clear(s.lastPass)
		s.lastPass = s.lastPass[:0]
	}
	if len(s.queue) == 0 || s.settled() {
		return false
	}
	return s.runPassIn(sc, recordLast)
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
	return rt.effects.flushUsersIn(sc, loop)
}

func (s *effectSet) flushUsersIn(sc *Scope, loop any) (ran bool) {
	s.userPending = false
	pending := s.userPassBuf[:0]
	s.userPassBuf = nil
	kept := s.userQueue[:0]
	for _, e := range s.userQueue {
		switch {
		case e.isDisposed() || e.state == stateClean:
			e.setQueued(false)
		case e.loop == nil || e.loop == loop:
			pending = append(pending, orderedComp{comp: e, order: e.order})
		default:
			kept = append(kept, e)
			s.userPending = true
		}
	}
	clear(s.userQueue[len(kept):])
	s.userQueue = kept
	s.sortOrderedComps(pending)
	clear(s.lastPass)
	s.lastPass = s.lastPass[:0]
	var cur *Computation
	i := 0
	defer func() {
		if cur != nil && !cur.isDisposed() && cur.state != stateClean {
			s.enqueue(cur)
		}
		for _, item := range pending[i:] {
			e := item.comp
			if !e.isDisposed() && e.state != stateClean {
				e.setQueued(true)
				s.userPending = true
				s.userQueue = append(s.userQueue, e)
			} else {
				e.setQueued(false)
			}
		}
		clear(pending)
		if cap(pending) > cap(s.userPassBuf) {
			s.userPassBuf = pending[:0]
		}
	}()
	for i < len(pending) {
		e := pending[i].comp
		i++
		if e.isRunning() {
			if !e.isDisposed() && e.state != stateClean {
				e.setQueued(true)
				s.userPending = true
				s.userQueue = append(s.userQueue, e)
			} else {
				e.setQueued(false)
			}
			continue
		}
		e.setQueued(false)
		cur = e
		if refreshIn(sc, e) {
			ran = true
			s.lastPass = append(s.lastPass, e)
		}
		cur = nil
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
