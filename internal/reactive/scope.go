package reactive

import (
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/reactive/goid"
)

// A scope is what one goroutine is running: the computation its reads
// subscribe, the owner the computations it creates join, the layout
// recorder its reads report to, how deep it is inside Derived and inside
// layout, and the frame loop whose frame it runs or ran last.
//
// These were package variables, which was only right while one goroutine
// ran every frame of the process. Probes run under t.Parallel each run on
// a goroutine of their own, so each goroutine gets its own scope, keyed by
// goid.ID. A scope is touched by its own goroutine alone and needs no lock.
type scope struct {
	id              int64 // the goroutine's; never changes
	listener, owner *Computation
	measuring       func(src LayoutSource, version uint64)
	derivedDepth    int
	building        bool // inside Build: see SnapshotRead
	memory          any  // what Remember keeps values in; see ggui's reactivity.go
	layoutDepth     int
	layoutGen       uint64 // see RequestLayout
	stateGen        uint64 // see StateGen
	loop            any
	contained       int       // depth of Contained
	freeGen         uint64    // see FreeGen
	onFree          func()    // see WatchFree
	onWrite         func()    // see WatchWrites
	region          *bool     // see InRegion
	writes          *[]string // where each write was made, while traced; see TraceWrites

	// subsScratch is where a write copies its readers before marking
	// them, kept from write to write; see StateValue.store.
	subsScratch []*Computation

	// pendingDisconnect holds memos whose last subscriber was removed during
	// a computation re-run or iterative disconnect drain.
	pendingDisconnect  []*Computation
	runEffectDepth     int
	drainingDisconnect bool

	// world holds the goroutine's unattached host world (e.g. for SetIME/SetClock
	// in parallel tests before a Probe/App starts), opaque to internal/reactive.
	world any
}

// scopes holds a scope for every goroutine that has entered one. They are
// not dropped when the goroutine ends: a base runtime can outlive it, as
// the widget a test built before its probe outlives neither.
var scopes sync.Map // int64 -> *scope

// lastScope is the scope looked up last, which in an app, where one
// goroutine runs every frame, is the scope of nearly every lookup.
var lastScope atomic.Pointer[scope]

// current returns the running goroutine's scope, making it on first use. A
// goroutine that only reads makes one too, so that its next lookup is the
// cached one rather than a miss in scopes.
func current() *scope {
	id := goid.ID()
	if s := lastScope.Load(); s != nil && s.id == id {
		return s
	}
	if v, ok := scopes.Load(id); ok {
		s := v.(*scope)
		lastScope.Store(s)
		return s
	}
	s := &scope{id: id}
	scopes.Store(id, s)
	lastScope.Store(s)
	return s
}

// enter makes listener and owner the running goroutine's and returns what
// puts the previous ones back.
func enter(listener, owner *Computation) (s *scope, prevListener, prevOwner *Computation) {
	s = current()
	prevListener, prevOwner = s.listener, s.owner
	s.listener, s.owner = listener, owner
	return s, prevListener, prevOwner
}

// Measure runs fn with record installed as the layout recorder, restoring
// whatever was installed before, so that nested layouts each see their own.
func Measure(record func(src LayoutSource, version uint64), fn func()) {
	s := current()
	previous := s.measuring
	s.measuring = record
	defer func() { s.measuring = previous }()
	fn()
}

// Recorder returns the installed layout recorder, or nil, for a caller
// reporting many reads at once.
func Recorder() func(src LayoutSource, version uint64) { return current().measuring }

// Record reports a read of src at version to the running layout, if any.
func Record(src LayoutSource, version uint64) {
	if s := current(); s.measuring != nil {
		s.measuring(src, version)
	}
}

// SetRunningLoop records loop as the frame loop the running goroutine runs
// a frame of. It stays recorded after the frame, so that a test reading Now
// between frames reads its probe's clock, until ClearRunningLoop or another
// loop replaces it.
func SetRunningLoop(loop any) { current().loop = loop }

// RunningLoop returns the frame loop the running goroutine last ran a frame
// of, or nil.
func RunningLoop() any { return current().loop }

// ClearRunningLoop forgets loop if it is the running goroutine's, as a loop
// that closes does.
func ClearRunningLoop(loop any) {
	if s := current(); s.loop == loop {
		s.loop = nil
	}
}

// EnterLayout marks the running goroutine as inside layout until the
// returned function is called. Layout depth is per goroutine: a property
// written while one goroutine lays out must not keep another's writes from
// scheduling a frame.
func EnterLayout() func() {
	current().layoutDepth++
	return leaveLayout
}

// leaveLayout undoes EnterLayout. It is a function of its own rather than a
// closure over the scope, so that entering layout allocates nothing.
func leaveLayout() {
	s := current()
	if s.layoutDepth <= 0 {
		if Debug {
			ReportOnce("layout-depth-underflow",
				"ggui: LeaveLayout/EndLayout called with layout depth %d (mismatched with EnterLayout/Layout)", s.layoutDepth)
		}
		s.layoutDepth = 0
		return
	}
	s.layoutDepth--
}

// LeaveLayout undoes EnterLayout, for a caller that does not keep the
// function EnterLayout returns.
func LeaveLayout() { leaveLayout() }

// InLayout reports whether the running goroutine is inside layout.
func InLayout() bool { return current().layoutDepth > 0 }

// LayoutDepth returns the current goroutine's nested layout depth, for debug
// leak detection across a frame's layout pass.
func LayoutDepth() int { return current().layoutDepth }

// SetLayoutDepth resets the current goroutine's layout depth after recovering
// from a detected layout-depth leak.
func SetLayoutDepth(n int) { current().layoutDepth = max(n, 0) }

// SwapMemory makes m what the running goroutine's builders remember values
// in and returns what it replaces. The reactive package only keeps it.
func SwapMemory(m any) (prev any) {
	s := current()
	prev, s.memory = s.memory, m
	return prev
}

// DefaultWorld returns this goroutine's unattached world, calling init on first use.
func DefaultWorld(init func() any) any {
	s := current()
	if s.world == nil && init != nil {
		s.world = init()
	}
	return s.world
}

// PeekDefaultWorld returns this goroutine's unattached world if initialized, or nil.
func PeekDefaultWorld() any { return current().world }

// Memory returns what SwapMemory installed last.
func Memory() any { return current().memory }
