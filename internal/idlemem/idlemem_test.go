package idlemem

import (
	"runtime/debug"
	"sync/atomic"
	"testing"
	"time"
)

func releaser(after time.Duration, spare uint64) (*Releaser, *atomic.Int32) {
	var n atomic.Int32
	r := &Releaser{after: after, spare: func() uint64 { return spare }, release: func() { n.Add(1) }}
	return r, &n
}

// The heap is released once the windows go quiet, and once for each time
// they do, not while they keep drawing.
func TestTheHeapIsReleasedOnceTheWindowsGoQuiet(t *testing.T) {
	r, n := releaser(40*time.Millisecond, worthIt)
	defer r.Stop()
	for range 6 { // drawing for 120ms, each frame sooner than after
		r.Drew()
		time.Sleep(20 * time.Millisecond)
	}
	if got := n.Load(); got != 0 {
		t.Fatalf("released %d times while drawing", got)
	}
	time.Sleep(120 * time.Millisecond)
	if got := n.Load(); got != 1 {
		t.Fatalf("released %d times once quiet, want 1", got)
	}
	r.Drew()
	time.Sleep(120 * time.Millisecond)
	if got := n.Load(); got != 2 {
		t.Fatalf("released %d times after drawing again, want 2", got)
	}
}

// Little spare is not worth a collection.
func TestLittleSpareIsKept(t *testing.T) {
	r, n := releaser(10*time.Millisecond, worthIt-1)
	defer r.Stop()
	r.Drew()
	time.Sleep(60 * time.Millisecond)
	if got := n.Load(); got != 0 {
		t.Fatalf("released %d times", got)
	}
}

// What the runtime reports spare is what it frees: garbage made shows in
// it.
func TestSpareCountsGarbage(t *testing.T) {
	debug.FreeOSMemory()                             // nothing spare before
	defer debug.SetGCPercent(debug.SetGCPercent(-1)) // no collection in between
	before := spare()
	for range 64 {
		garbage = make([]byte, 1<<20) // the last made is garbage once the next is
	}
	garbage = nil
	if got := spare(); got < before+60<<20 {
		t.Fatalf("spare %d MB after 64 MB of garbage, %d MB before", got>>20, before>>20)
	}
}

// garbage holds what a test allocates where the compiler cannot see it go
// unused.
var garbage []byte
