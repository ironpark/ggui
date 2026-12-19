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

	mu       sync.Mutex
	timer    *time.Timer
	deadline time.Time
	stopped  bool
	gen      uint64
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
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gen++
	r.stopped = false
	r.deadline = time.Now().Add(r.after)
	if r.timer == nil {
		r.timer = time.AfterFunc(r.after, r.quiet)
		return
	}
	r.timer.Reset(r.after)
}

// Stop cancels a release not yet run and waits for any in-flight release
// callback to finish before returning.
func (r *Releaser) Stop() {
	r.mu.Lock()
	r.gen++
	r.stopped = true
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
	if r.stopped || r.inFlight || time.Now().Before(r.deadline) {
		r.mu.Unlock()
		return
	}
	gen := r.gen
	r.inFlight = true
	done := make(chan struct{})
	r.done = done
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		r.inFlight = false
		r.done = nil
		close(done)
		r.mu.Unlock()
	}()

	if r.spare() < worthIt {
		return
	}
	r.mu.Lock()
	cancel := r.stopped || r.gen != gen || time.Now().Before(r.deadline)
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
