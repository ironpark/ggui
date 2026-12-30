package reactive

import (
	"sync"
	"sync/atomic"
)

// A Scope holds the active dynamic execution state of one goroutine / reactive
// runtime: the computation its reads subscribe, the owner the computations it
// creates join, the layout recorder its reads report to, how deep it is inside
// Derived and inside layout, and the frame loop whose frame it runs or ran last.
//
// Active scopes are tracked in an active-only binding table (activeByGID) and
// evicted as soon as dynamic scope depth returns to zero and no loop, world,
// layout depth, memory, or watcher remains attached. A Scope is touched by its
// own goroutine alone while active and needs no per-access lock.
type Scope struct {
	gid            atomic.Int64 // bound goroutine ID while active, 0 when detached
	depth          int          // dynamic entry nesting depth
	ownedByRuntime bool         // true for Runtime.scope; never returned to scopePool

	// Escaped capabilities may still read these generations after eviction.
	// Keep the cells for the lifetime of the scope, including across pooling.
	turnCells *[16]atomic.Uint64
	turnDepth int

	listener, owner    *Computation
	depsTarget         *[]depVer
	measuring          func(src LayoutSource, version uint64)
	layoutMeasuring    bool
	derivedDepth       int
	building           bool // inside Build: see SnapshotRead
	memory             any  // what Remember keeps values in; see ggui's reactivity.go
	layoutDepth        int
	afterLayout        []layoutCommit // see AfterLayout
	afterLayoutIdx     map[any]int    // lazy key->index map when len(afterLayout) > afterLayoutMapThreshold
	afterLayoutIndexed bool
	committing         bool   // running what AfterLayout held; see commitLayout
	layoutGen          uint64 // see RequestLayout
	stateGen           uint64 // see StateGen
	loop               any
	contained          int       // depth of Contained
	freeGen            uint64    // see FreeGen
	onFree             func()    // see WatchFree
	onWrite            func()    // see WatchWrites
	region             *bool     // see InRegion
	writes             *[]string // where each write was made, while traced; see TraceWrites

	// pendingDisconnect holds memos whose last subscriber was removed during
	// a computation re-run or iterative disconnect drain.
	pendingDisconnect  []*Computation
	runEffectDepth     int
	drainingDisconnect bool

	// world holds the goroutine's unattached host world (e.g. for SetIME/SetClock
	// in parallel tests before a Probe/App starts), opaque to internal/reactive.
	world any
}

// NewScope allocates a fresh empty Scope.
func NewScope() *Scope { return &Scope{} }

// Owner returns the active computation owner in s, or nil.
func (s *Scope) Owner() *Computation {
	if s == nil {
		return nil
	}
	return s.owner
}

// Listener returns the currently tracking listener computation in s, or nil.
func (s *Scope) Listener() *Computation {
	if s == nil {
		return nil
	}
	return s.listener
}

// InLayout reports whether s is currently inside a layout pass.
func (s *Scope) InLayout() bool { return s != nil && s.layoutDepth > 0 }

// RunningLoop returns the frame loop currently bound to s, or nil.
func (s *Scope) RunningLoop() any {
	if s == nil {
		return nil
	}
	return s.loop
}

// GID returns the goroutine ID currently bound to s, or 0 if detached.
func (s *Scope) GID() int64 {
	if s == nil {
		return 0
	}
	return s.gid.Load()
}

// StateGen returns s's current state write generation.
func (s *Scope) StateGen() uint64 {
	if s == nil {
		return 0
	}
	return s.stateGen
}

// WatchWrites swaps s's write watcher directly without a goroutine lookup.
func (s *Scope) WatchWrites(fn func()) (prev func()) {
	if s == nil {
		return nil
	}
	prev, s.onWrite = s.onWrite, fn
	return prev
}

// Active-only scope binding table: holds entries ONLY while a goroutine has an
// active dynamic scope or attached loop/world/watcher. When depth reaches 0 and
// all attachments clear, the entry is deleted immediately.
const maxFreeScopes = 64

type gidSlot struct {
	gid int64
	sc  *Scope
}

// gidTable is an immutable flat open-addressed lookup table for lock-free
// multi-goroutine peekScope reads, published atomically on rare attach/evict.
type gidTable struct {
	slots []gidSlot
	mask  uint64
}

func (t *gidTable) lookup(gid int64) *Scope {
	if t == nil || len(t.slots) == 0 {
		return nil
	}
	idx := (uint64(gid) * 0x9e3779b97f4a7c15) >> 40 & t.mask
	for {
		s := t.slots[idx]
		if s.gid == 0 {
			return nil
		}
		if s.gid == gid {
			return s.sc
		}
		idx = (idx + 1) & t.mask
	}
}

// Inline lock-free active scope slots avoid heap allocations when 2..64
// goroutines hold active scopes concurrently (multi-window or parallel tests);
// larger concurrencies overflow into the CoW activeTable.
const activeInlineSlots = 64

var (
	activeMu        sync.Mutex
	activeByGID     = map[int64]*Scope{}
	activeSlots     [activeInlineSlots]atomic.Pointer[Scope]
	activeSlotsHigh atomic.Int32
	activeTable     atomic.Pointer[gidTable]
	// activeMoves counts the times scopes were moved from activeTable to
	// activeSlots, for a lookup that looked in each while it had them not.
	activeMoves          atomic.Uint32
	activeCount          atomic.Int32
	measuringCount       atomic.Int32
	layoutMeasuringCount atomic.Int32
	listenerCount        atomic.Int32
	layoutCount          atomic.Int32
	singleActive         atomic.Pointer[Scope]
	freeScopes           []*Scope
)

// ActiveScopeCount returns the number of goroutines currently holding an active
// scope binding. Once dynamic scopes exit and loops/worlds are cleared, this
// drops back to 0.
func ActiveScopeCount() int {
	return int(activeCount.Load())
}

// CurrentScope returns the running goroutine's active Scope, or nil if no
// dynamic scope is currently active on this goroutine.
func CurrentScope() *Scope {
	return peekCurrent()
}

func addActiveScopeLocked(gid int64, s *Scope) {
	activeByGID[gid] = s
	activeCount.Store(int32(len(activeByGID)))
	// Try to place into an inline lock-free slot (0 allocs).
	placed := false
	for i := range activeInlineSlots {
		if activeSlots[i].Load() == nil {
			activeSlots[i].Store(s)
			if int32(i+1) > activeSlotsHigh.Load() {
				activeSlotsHigh.Store(int32(i + 1))
			}
			placed = true
			break
		}
	}
	if len(activeByGID) == 1 {
		singleActive.Store(s)
		activeTable.Store(nil)
		return
	}
	if !placed || activeTable.Load() != nil {
		rebuildActiveTableLocked()
	}
	singleActive.Store(nil)
}

func removeActiveScopeLocked(gid int64, s *Scope) {
	delete(activeByGID, gid)
	activeCount.Store(int32(len(activeByGID)))
	for i := range activeInlineSlots {
		if activeSlots[i].Load() == s {
			activeSlots[i].Store(nil)
			break
		}
	}
	hi := activeInlineSlots
	for hi > 0 && activeSlots[hi-1].Load() == nil {
		hi--
	}
	activeSlotsHigh.Store(int32(hi))
	if len(activeByGID) == 0 {
		singleActive.Store(nil)
		activeTable.Store(nil)
		return
	}
	if len(activeByGID) == 1 {
		for _, rem := range activeByGID {
			singleActive.Store(rem)
		}
	}
	if activeTable.Load() != nil {
		if len(activeByGID) <= activeInlineSlots {
			// Ensure every remaining active scope sits in activeSlots before clearing overflow table.
			allInline := true
			for _, rem := range activeByGID {
				found := false
				for i := range activeInlineSlots {
					if activeSlots[i].Load() == rem {
						found = true
						break
					}
				}
				if !found {
					placed := false
					for i := range activeInlineSlots {
						if activeSlots[i].Load() == nil {
							activeSlots[i].Store(rem)
							if int32(i+1) > activeSlotsHigh.Load() {
								activeSlotsHigh.Store(int32(i + 1))
							}
							placed = true
							break
						}
					}
					if !placed {
						allInline = false
						break
					}
				}
			}
			if allInline {
				// In this order: a lookup that finds no table then sees
				// that it is to look in the slots again.
				activeMoves.Add(1)
				activeTable.Store(nil)
				return
			}
		}
		rebuildActiveTableLocked()
	}
}

func rebuildActiveTableLocked() {
	n := len(activeByGID)
	size := 8
	for size < n*2 {
		size *= 2
	}
	slots := make([]gidSlot, size)
	mask := uint64(size - 1)
	for gid, s := range activeByGID {
		idx := (uint64(gid) * 0x9e3779b97f4a7c15) >> 40 & mask
		for slots[idx].gid != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = gidSlot{gid: gid, sc: s}
	}
	activeTable.Store(&gidTable{slots: slots, mask: mask})
}

func peekScope(gid int64) *Scope {
	if s := singleActive.Load(); s != nil && s.gid.Load() == gid {
		return s
	}
	for {
		moves := activeMoves.Load()
		for i := range int(activeSlotsHigh.Load()) {
			if s := activeSlots[i].Load(); s != nil && s.gid.Load() == gid {
				return s
			}
		}
		if tbl := activeTable.Load(); tbl != nil {
			return tbl.lookup(gid)
		}
		if activeMoves.Load() == moves {
			return nil
		}
	}
}

func peekCurrent() *Scope {
	if activeCount.Load() == 0 {
		return nil
	}
	return peekScope(goroutineID())
}

func getOrCreateScope(gid int64, rt *Runtime) *Scope {
	if s := singleActive.Load(); s != nil && s.gid.Load() == gid {
		return s
	}
	activeMu.Lock()
	s := activeByGID[gid]
	if s == nil {
		if rt != nil {
			if rsc := rt.Scope(); rsc.gid.Load() == 0 {
				s = rsc
			}
		}
		if s == nil {
			if n := len(freeScopes); n > 0 {
				s = freeScopes[n-1]
				freeScopes[n-1] = nil
				freeScopes = freeScopes[:n-1]
			} else {
				s = new(Scope)
			}
		}
		s.stateGen, s.layoutGen, s.freeGen = genCacheGet(gid)
		s.gid.Store(gid)
		addActiveScopeLocked(gid, s)
	}
	activeMu.Unlock()
	return s
}

func pushScope(rt *Runtime) *Scope {
	s := getOrCreateScope(goroutineID(), rt)
	s.depth++
	return s
}

func popScope(s *Scope) {
	if s == nil {
		return
	}
	s.depth--
	maybeEvictScope(s)
}

func (s *Scope) canEvict() bool {
	return s.depth <= 0 && s.turnDepth == 0 &&
		s.loop == nil &&
		s.world == nil &&
		s.layoutDepth == 0 &&
		len(s.afterLayout) == 0 && !s.committing &&
		s.onFree == nil &&
		s.onWrite == nil &&
		s.writes == nil &&
		s.memory == nil &&
		s.listener == nil &&
		s.depsTarget == nil &&
		s.owner == nil &&
		s.measuring == nil &&
		s.derivedDepth == 0 &&
		!s.building &&
		s.contained == 0 &&
		s.region == nil &&
		s.runEffectDepth == 0 &&
		!s.drainingDisconnect
}

func maybeEvictScope(s *Scope) {
	if s == nil || !s.canEvict() {
		return
	}
	gid := s.gid.Load()
	if gid == 0 {
		return
	}
	genCacheSet(gid, s.stateGen, s.layoutGen, s.freeGen)
	activeMu.Lock()
	if activeByGID[gid] == s {
		removeActiveScopeLocked(gid, s)
		s.stateGen, s.layoutGen, s.freeGen = 0, 0, 0
		s.depth = 0
		s.gid.Store(0)
		if !s.ownedByRuntime && len(freeScopes) < maxFreeScopes {
			freeScopes = append(freeScopes, s)
		}
		activeMu.Unlock()
		return
	}
	activeMu.Unlock()
}

// Bounded, pointer-free generation cache for unattached goroutines (e.g. tests
// calling StateGen/LayoutGen/RequestLayout outside an active scope). Because it
// is a fixed-size value array, it never grows and never retains goroutines or
// heap pointers.
const (
	genCacheSets = 256
	genCacheWays = 4
)

type genEntry struct {
	gid       int64
	stateGen  uint64
	layoutGen uint64
	freeGen   uint64
	tick      uint64
}

var (
	genCacheMu   sync.Mutex
	genCacheTick uint64
	genCache     [genCacheSets][genCacheWays]genEntry
)

func genCacheGet(gid int64) (stateGen, layoutGen, freeGen uint64) {
	set := uint64(gid) % genCacheSets
	genCacheMu.Lock()
	for i := range genCacheWays {
		if e := &genCache[set][i]; e.gid == gid {
			genCacheTick++
			e.tick = genCacheTick
			stateGen, layoutGen, freeGen = e.stateGen, e.layoutGen, e.freeGen
			break
		}
	}
	genCacheMu.Unlock()
	return stateGen, layoutGen, freeGen
}

func genCacheSlotLocked(set uint64, gid int64) *genEntry {
	lru := 0
	for i := range genCacheWays {
		e := &genCache[set][i]
		if e.gid == gid {
			return e
		}
		if e.gid == 0 {
			lru = i
			break
		}
		if e.tick < genCache[set][lru].tick {
			lru = i
		}
	}
	e := &genCache[set][lru]
	if e.gid != gid {
		*e = genEntry{gid: gid}
	}
	return e
}

func genCacheSet(gid int64, stateGen, layoutGen, freeGen uint64) {
	if stateGen == 0 && layoutGen == 0 && freeGen == 0 {
		return
	}
	set := uint64(gid) % genCacheSets
	genCacheMu.Lock()
	e := genCacheSlotLocked(set, gid)
	genCacheTick++
	e.tick = genCacheTick
	e.stateGen, e.layoutGen, e.freeGen = stateGen, layoutGen, freeGen
	genCacheMu.Unlock()
}

func genCacheBumpState(gid int64, gen uint64) {
	set := uint64(gid) % genCacheSets
	genCacheMu.Lock()
	e := genCacheSlotLocked(set, gid)
	genCacheTick++
	e.tick = genCacheTick
	e.stateGen, e.layoutGen, e.freeGen = gen, gen, gen
	genCacheMu.Unlock()
}

func genCacheBumpLayout(gid int64, gen uint64) {
	set := uint64(gid) % genCacheSets
	genCacheMu.Lock()
	e := genCacheSlotLocked(set, gid)
	genCacheTick++
	e.tick = genCacheTick
	e.layoutGen, e.freeGen = gen, gen
	genCacheMu.Unlock()
}

// setDepsTarget installs or restores a DerivedValue dependency target.
func (s *Scope) setDepsTarget(next *[]depVer) {
	was := s.listener != nil || s.depsTarget != nil
	s.depsTarget = next
	now := s.listener != nil || s.depsTarget != nil
	if !was && now {
		listenerCount.Add(1)
	} else if was && !now {
		listenerCount.Add(-1)
	}
}

// setTracking updates listener and depsTarget together with at most one
// listenerCount transition.
func (s *Scope) setTracking(listener *Computation, depsTarget *[]depVer) {
	was := s.listener != nil || s.depsTarget != nil
	s.listener = listener
	s.depsTarget = depsTarget
	now := s.listener != nil || s.depsTarget != nil
	if !was && now {
		listenerCount.Add(1)
	} else if was && !now {
		listenerCount.Add(-1)
	}
}

// enter makes listener and owner the running goroutine's (clearing any active
// DerivedValue dependency target) and returns what puts the previous ones back.
// Callers must restore prevListener/prevDeps/prevOwner and call popScope(s).
func enter(rt *Runtime, listener, owner *Computation) (s *Scope, prevListener *Computation, prevDeps *[]depVer, prevOwner *Computation) {
	s = pushScope(rt)
	prevListener, prevDeps, prevOwner = s.listener, s.depsTarget, s.owner
	s.setTracking(listener, nil)
	s.owner = owner
	return s, prevListener, prevDeps, prevOwner
}

// MeasureGuard restores a recording scope opened with BeginMeasure.
type MeasureGuard struct {
	sc        *Scope
	prev      func(LayoutSource, uint64)
	wasLayout bool
}

// BeginMeasure installs record on the current goroutine's scope without
// requiring a closure. Callers must invoke g.End() (typically via defer).
func BeginMeasure(record func(LayoutSource, uint64), layout bool) MeasureGuard {
	s := pushScope(nil)
	prev, wasLayout := s.measuring, s.layoutMeasuring
	s.setRecorder(record, layout && record != nil)
	return MeasureGuard{sc: s, prev: prev, wasLayout: wasLayout}
}

// End restores the previous recorder and pops the scope.
func (g MeasureGuard) End() {
	g.sc.setRecorder(g.prev, g.wasLayout)
	popScope(g.sc)
}

// Measure records signal reads, including those made while painting.
func Measure(record func(LayoutSource, uint64), fn func()) {
	g := BeginMeasure(record, false)
	defer g.End()
	fn()
}

// MeasureLayout also records widget configuration reads.
func MeasureLayout(record func(LayoutSource, uint64), fn func()) {
	g := BeginMeasure(record, true)
	defer g.End()
	fn()
}

func (s *Scope) setRecorder(record func(LayoutSource, uint64), layout bool) {
	if s.measuring == nil && record != nil {
		measuringCount.Add(1)
	} else if s.measuring != nil && record == nil {
		measuringCount.Add(-1)
	}
	if layout != s.layoutMeasuring {
		if layout {
			layoutMeasuringCount.Add(1)
		} else {
			layoutMeasuringCount.Add(-1)
		}
	}
	s.measuring, s.layoutMeasuring = record, layout
}

// RecordLayout reports configuration reads only to a layout recorder.
func RecordLayout(src LayoutSource, version uint64) {
	if layoutMeasuringCount.Load() == 0 {
		return
	}
	if s := peekCurrent(); s != nil && s.layoutMeasuring && s.measuring != nil {
		s.measuring(src, version)
	}
}

// Recorder returns the installed layout recorder, or nil, for a caller
// reporting many reads at once.
func Recorder() func(src LayoutSource, version uint64) {
	if measuringCount.Load() == 0 {
		return nil
	}
	if s := peekCurrent(); s != nil {
		return s.measuring
	}
	return nil
}

// Record reports a read of src at version to the running layout or DerivedValue, if any.
func Record(src LayoutSource, version uint64) {
	if measuringCount.Load() == 0 && listenerCount.Load() == 0 {
		return
	}
	if s := peekCurrent(); s != nil {
		if s.measuring != nil {
			s.measuring(src, version)
		}
		if dt := s.depsTarget; dt != nil {
			if n := len(*dt); n == 0 || (*dt)[n-1].src != src {
				*dt = append(*dt, depVer{src, version})
			}
		}
	}
}

// EnterLayoutRecord enters layout and records a read of src at version in a
// single scope lookup.
func EnterLayoutRecord(src LayoutSource, version uint64) *Scope {
	s := getOrCreateScope(goroutineID(), nil)
	if s.layoutDepth == 0 {
		layoutCount.Add(1)
	}
	s.layoutDepth++
	if s.layoutMeasuring && s.measuring != nil {
		s.measuring(src, version)
	}
	return s
}

// LeaveLayoutRecord records a read of src at version and leaves layout in a
// single scope lookup.
func LeaveLayoutRecord(src LayoutSource, version uint64) {
	LeaveLayoutRecordIn(peekCurrent(), src, version)
}

// LeaveLayoutRecordIn closes the layout entered on s.
func LeaveLayoutRecordIn(s *Scope, src LayoutSource, version uint64) {
	if s == nil {
		if Debug {
			ReportOnce("layout-depth-underflow",
				"ggui: LeaveLayout/EndLayout called with layout depth %d (mismatched with EnterLayout/Layout)", 0)
		}
		return
	}
	if s.layoutMeasuring && s.measuring != nil {
		s.measuring(src, version)
	}
	if s.layoutDepth <= 0 {
		depth := s.layoutDepth
		s.layoutDepth = 0
		if Debug {
			ReportOnce("layout-depth-underflow",
				"ggui: LeaveLayout/EndLayout called with layout depth %d (mismatched with EnterLayout/Layout)", depth)
		}
		maybeEvictScope(s)
		return
	}
	s.leaveLayoutDepth()
}

// SetRunningLoop records loop as the frame loop the running goroutine runs
// a frame of. It stays recorded after the frame, so that a test reading Now
// between frames reads its probe's clock, until ClearRunningLoop or another
// loop replaces it.
func SetRunningLoop(loop any) {
	gid := goroutineID()
	if loop == nil {
		if s := peekScope(gid); s != nil {
			s.loop = nil
			maybeEvictScope(s)
		}
		return
	}
	getOrCreateScope(gid, nil).loop = loop
}

// RunningLoop returns the frame loop the running goroutine last ran a frame
// of, or nil.
func RunningLoop() any {
	if s := peekCurrent(); s != nil {
		return s.loop
	}
	return nil
}

// ClearRunningLoop forgets loop if it is the running goroutine's, as a loop
// that closes does.
func ClearRunningLoop(loop any) {
	if s := peekCurrent(); s != nil && s.loop == loop {
		s.loop = nil
		maybeEvictScope(s)
	}
}

// EnterLayout marks the running goroutine as inside layout until the
// returned function is called. Layout depth is per goroutine: a property
// written while one goroutine lays out must not keep another's writes from
// scheduling a frame.
func EnterLayout() func() {
	s := getOrCreateScope(goroutineID(), nil)
	if s.layoutDepth == 0 {
		layoutCount.Add(1)
	}
	s.layoutDepth++
	return leaveLayout
}

// leaveLayout undoes EnterLayout. It is a function of its own rather than a
// closure over the scope, so that entering layout allocates nothing.
func leaveLayout() {
	s := peekCurrent()
	if s == nil || s.layoutDepth <= 0 {
		depth := 0
		if s != nil {
			depth = s.layoutDepth
			s.layoutDepth = 0
		}
		if Debug {
			ReportOnce("layout-depth-underflow",
				"ggui: LeaveLayout/EndLayout called with layout depth %d (mismatched with EnterLayout/Layout)", depth)
		}
		maybeEvictScope(s)
		return
	}
	s.leaveLayoutDepth()
}

// leaveLayoutDepth leaves one level of layout, and once the outermost one
// ends runs what AfterLayout held.
func (s *Scope) leaveLayoutDepth() {
	s.layoutDepth--
	if s.layoutDepth != 0 {
		maybeEvictScope(s)
		return
	}
	layoutCount.Add(-1)
	// Let go as well when a commit panics and the caller recovers.
	defer maybeEvictScope(s)
	s.commitLayout()
}

// layoutCommit is a write AfterLayout holds until the layout ends.
type layoutCommit struct {
	key    any
	commit func()
}

const afterLayoutMapThreshold = 16

func fastComparableKey(v any) bool {
	if v == nil {
		return true
	}
	switch v.(type) {
	case string, int, int64, uint64, uintptr, bool:
		return true
	}
	return ComparableKey(v)
}

// AfterLayout runs commit once the layout running ends, outside it, or at
// once outside any layout. A later call with the same key in the same
// layout takes the place of an earlier one, so that of a widget a
// container measures twice, at one size and then at the size it is given,
// only the last counts.
//
// It is for state only a layout knows, the size a widget ends up with: a
// write in the middle of the layout would count as a change each time the
// widget is measured anew, and a widget measured at two sizes in each pass
// would change it back and forth in every pass, which never settles.
// Written once the layout ends, the state is still current in the frame
// that laid it out, as a frame's layout runs again while state changes.
func AfterLayout(key any, commit func()) {
	s := peekCurrent()
	if s == nil || s.layoutDepth == 0 {
		commit()
		return
	}
	if !s.afterLayoutIndexed {
		if fastComparableKey(key) {
			for i := range s.afterLayout {
				if s.afterLayout[i].key == key {
					s.afterLayout[i].commit = commit
					return
				}
			}
		}
		s.afterLayout = append(s.afterLayout, layoutCommit{key, commit})
		if len(s.afterLayout) > afterLayoutMapThreshold {
			if s.afterLayoutIdx == nil {
				s.afterLayoutIdx = make(map[any]int, len(s.afterLayout)*2)
			}
			for i := range s.afterLayout {
				if k := s.afterLayout[i].key; fastComparableKey(k) {
					s.afterLayoutIdx[k] = i
				}
			}
			s.afterLayoutIndexed = true
		}
		return
	}
	if fastComparableKey(key) {
		if idx, ok := s.afterLayoutIdx[key]; ok {
			s.afterLayout[idx].commit = commit
			return
		}
		s.afterLayoutIdx[key] = len(s.afterLayout)
	}
	s.afterLayout = append(s.afterLayout, layoutCommit{key, commit})
}

// commitLayout runs what AfterLayout held, in the order it was first
// asked for. A commit that lays something out commits that layout's own
// at its end; one asked for outside any layout runs at once.
//
// The scope is held while they run: a commit's own scope entries and
// layouts end on it, and a scope let go then would go back to the pool,
// where another goroutine could take it while the commits still use it.
// The caller lets it go after, if it may.
func (s *Scope) commitLayout() {
	if len(s.afterLayout) == 0 {
		return
	}
	held := s.committing
	s.committing = true
	pending := s.afterLayout
	s.afterLayout = nil
	if s.afterLayoutIndexed {
		clear(s.afterLayoutIdx)
		s.afterLayoutIndexed = false
	}
	// A commit that panics drops the ones after it, and the rest are
	// cleared as the panic passes, so that the scope can be let go.
	defer func() {
		clear(pending)
		if s.afterLayout == nil {
			s.afterLayout = pending[:0] // kept, so that the next layout allocates nothing
		}
		s.committing = held
	}()
	for i := range pending {
		commit := pending[i].commit
		pending[i] = layoutCommit{}
		commit()
	}
}

// LeaveLayout undoes EnterLayout, for a caller that does not keep the
// function EnterLayout returns.
func LeaveLayout() { leaveLayout() }

// InLayout reports whether the running goroutine is inside layout.
func InLayout() bool {
	if layoutCount.Load() == 0 {
		return false
	}
	if s := peekCurrent(); s != nil {
		return s.layoutDepth > 0
	}
	return false
}

// LayoutDepth returns the current goroutine's nested layout depth, for debug
// leak detection across a frame's layout pass.
func LayoutDepth() int {
	if layoutCount.Load() == 0 {
		return 0
	}
	if s := peekCurrent(); s != nil {
		return s.layoutDepth
	}
	return 0
}

// SetLayoutDepth resets the current goroutine's layout depth after recovering
// from a detected layout-depth leak.
func SetLayoutDepth(n int) {
	n = max(n, 0)
	gid := goroutineID()
	if n == 0 {
		if s := peekScope(gid); s != nil {
			if s.layoutDepth > 0 {
				layoutCount.Add(-1)
			}
			s.layoutDepth = 0
			if len(s.afterLayout) > 0 {
				clear(s.afterLayout)
				s.afterLayout = s.afterLayout[:0]
			}
			if s.afterLayoutIndexed {
				clear(s.afterLayoutIdx)
				s.afterLayoutIndexed = false
			}
			maybeEvictScope(s)
		}
		return
	}
	s := getOrCreateScope(gid, nil)
	if s.layoutDepth == 0 {
		layoutCount.Add(1)
	}
	s.layoutDepth = n
}

// SwapMemory makes m what the running goroutine's builders remember values
// in and returns what it replaces. The reactive package only keeps it.
func SwapMemory(m any) (prev any) {
	gid := goroutineID()
	if m == nil {
		s := peekScope(gid)
		if s == nil {
			return nil
		}
		prev, s.memory = s.memory, nil
		maybeEvictScope(s)
		return prev
	}
	s := getOrCreateScope(gid, nil)
	prev, s.memory = s.memory, m
	return prev
}

// DefaultWorld returns this goroutine's unattached world, calling init on first use.
func DefaultWorld(init func() any) any {
	s := getOrCreateScope(goroutineID(), nil)
	if s.world == nil && init != nil {
		s.world = init()
	}
	return s.world
}

// PeekDefaultWorld returns this goroutine's unattached world if initialized, or nil.
func PeekDefaultWorld() any {
	if s := peekCurrent(); s != nil {
		return s.world
	}
	return nil
}

// Memory returns what SwapMemory installed last.
func Memory() any {
	if s := peekCurrent(); s != nil {
		return s.memory
	}
	return nil
}

// AcquireTurn reserves a generation cell for a dynamically nested callback.
// Only the bound goroutine may touch the stack.
func (s *Scope) AcquireTurn(gid int64) *atomic.Uint64 {
	if s == nil || s.GID() != gid || s.turnDepth == len(s.turnCells) {
		return nil
	}
	if s.turnCells == nil {
		s.turnCells = new([16]atomic.Uint64)
	}
	cell := &s.turnCells[s.turnDepth]
	s.turnDepth++
	return cell
}

// ReleaseTurn pops the innermost callback after its generation has expired.
func (s *Scope) ReleaseTurn() {
	s.turnDepth--
	if s.turnDepth == 0 && s.depth == 0 {
		maybeEvictScope(s)
	}
}
