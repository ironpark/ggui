// Package idlemem gives the Go heap's spare memory back to the system once
// the windows stop drawing.
//
// The runtime keeps what a collection frees, up to twice the live heap,
// for the next allocations, and its scavenger returns only what lies past
// that: an app with 70 MB live holds some 150 MB while it sits idle, as
// long as it is open. Idle, nothing needs that room soon, and a forced
// collection and scavenge costs a frame nothing, since none is being
// drawn: once the windows have gone a while without drawing, the heap is
// collected and what it does not use is returned.
package idlemem

import (
	"runtime/debug"
	"runtime/metrics"
	"sync"
	"sync/atomic"
	"time"
)

// After is how long the windows go without drawing before the heap's
// spare memory is returned: past the two seconds a GPU driver keeps its
// own after the last frame, so the two are let go of together.
const After = 3 * time.Second

// worthIt is the least the heap must hold spare, freed or garbage, for a
// release to be worth a collection.
const worthIt = 16 << 20

// Releaser returns the heap's spare memory once Drew has not been called
// for a while.
type Releaser struct {
	after   time.Duration
	spare   func() uint64
	release func()

	// Fast-path lock-free state updated by Drew() on every drawn frame:
	// deadlineUnix stores the latest quiet deadline in UnixNano, gen counts
	// Drew/Stop calls, and armed reports whether r.timer is scheduled to fire.
	deadlineUnix atomic.Int64
	gen          atomic.Uint64
	armed        atomic.Bool

	mu       sync.Mutex
	timer    *time.Timer
	stopped  bool
	inFlight bool
	done     chan struct{}
}

// New returns a Releaser that releases after the windows have gone
// without drawing for after.
func New(after time.Duration) *Releaser {
	return &Releaser{after: after, spare: spare, release: debug.FreeOSMemory}
}

// Drew records that a window drew a frame: the release waits for the
// windows to go quiet again. It is cheap enough for every frame.
func (r *Releaser) Drew() {
	r.deadlineUnix.Store(time.Now().Add(r.after).UnixNano())
	r.gen.Add(1)
	if r.armed.Load() {
		return
	}
	r.mu.Lock()
	r.stopped = false
	if !r.armed.Load() {
		r.armed.Store(true)
		if r.timer == nil {
			r.timer = time.AfterFunc(r.after, r.quiet)
		} else {
			r.timer.Reset(r.after)
		}
	}
	r.mu.Unlock()
}

// Stop cancels a release not yet run and waits for any in-flight release
// callback to finish before returning.
func (r *Releaser) Stop() {
	r.mu.Lock()
	r.gen.Add(1)
	r.stopped = true
	r.armed.Store(false)
	if r.timer != nil {
		r.timer.Stop()
	}
	done := r.done
	r.mu.Unlock()
	if done != nil {
		<-done
	}
}

func (r *Releaser) quiet() {
	r.mu.Lock()
	if r.stopped || r.inFlight {
		r.armed.Store(false)
		r.mu.Unlock()
		return
	}
	// Clear armed BEFORE reading deadlineUnix/gen so any concurrent Drew()
	// that skipped locking by observing armed==true is guaranteed (via Go's
	// sequentially consistent atomics) to have already stored its deadline.
	r.armed.Store(false)
	dl := r.deadlineUnix.Load()
	gen := r.gen.Load()
	if rem := time.Duration(dl - time.Now().UnixNano()); rem > 0 {
		r.armed.Store(true)
		r.timer.Reset(rem)
		r.mu.Unlock()
		return
	}
	r.inFlight = true
	done := make(chan struct{})
	r.done = done
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		r.inFlight = false
		r.done = nil
		close(done)
		// If Drew arrived while we were releasing and did not arm a timer yet,
		// ensure a timer is armed for its deadline.
		if !r.stopped && r.gen.Load() != gen && !r.armed.Load() {
			r.armed.Store(true)
			rem := max(time.Duration(r.deadlineUnix.Load()-time.Now().UnixNano()), time.Nanosecond)
			r.timer.Reset(rem)
		}
		r.mu.Unlock()
	}()

	if r.spare() < worthIt {
		return
	}
	r.mu.Lock()
	cancel := r.stopped || r.gen.Load() != gen || time.Now().UnixNano() < r.deadlineUnix.Load()
	r.mu.Unlock()
	if cancel {
		return
	}
	r.release()
}

var spareSamples = []metrics.Sample{
	{Name: "/memory/classes/heap/free:bytes"},
	{Name: "/memory/classes/heap/objects:bytes"},
	{Name: "/gc/heap/live:bytes"},
}

// spare is what a collection and scavenge could give back: the heap's
// free pages not yet returned, and its objects the last collection did not
// find live, garbage since.
func spare() uint64 {
	s := make([]metrics.Sample, len(spareSamples))
	copy(s, spareSamples)
	metrics.Read(s)
	free, objects, live := s[0].Value.Uint64(), s[1].Value.Uint64(), s[2].Value.Uint64()
	return free + objects - min(objects, live)
}
