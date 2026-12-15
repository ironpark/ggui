package ggui

import (
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

func TestDebouncedWaitsForAPauseByTheProbeClock(t *testing.T) {
	t.Parallel()
	query := State("a")
	var q Readable[string]
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		q = Debounced(query, 250*time.Millisecond)
	})
	defer p.Close()
	p.Advance(0) // Pin the clock before the first keystroke.
	if got := reactive.Peek(q); got != "a" {
		t.Fatalf("first value = %q, want it at once", got)
	}
	// Each keystroke is a frame of its own, as typing into a probe is.
	reactive.Set(query, "ab")
	p.Frame()
	p.Advance(200 * time.Millisecond)
	reactive.Set(query, "abc")
	p.Frame()
	p.Advance(200 * time.Millisecond)
	if got := reactive.Peek(q); got != "a" {
		t.Fatalf("value while typing = %q, want the first", got)
	}
	p.Advance(60 * time.Millisecond)
	if got := reactive.Peek(q); got != "abc" {
		t.Fatalf("value after the pause = %q, want abc", got)
	}
}

func TestDebouncedIsPendingUntilItsWaitEnds(t *testing.T) {
	t.Parallel()
	query := State("a")
	var q *DebouncedValue[string]
	var runs int
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		q = Debounced(query, 250*time.Millisecond)
		reactive.Watch[string](q, func(string) { runs++ })
	})
	defer p.Close()
	p.Frame()
	if reactive.Untrack(q.Pending) {
		t.Fatal("pending before any change")
	}
	runs = 0

	// Typing that comes back to where it started: pending from the first
	// change until the wait ends, and nothing new comes out.
	reactive.Set(query, "ab")
	p.Frame()
	if !reactive.Untrack(q.Pending) {
		t.Fatal("not pending after a change")
	}
	p.Advance(100 * time.Millisecond)
	reactive.Set(query, "a")
	p.Frame()
	p.Advance(200 * time.Millisecond)
	if !reactive.Untrack(q.Pending) {
		t.Fatal("not pending before the wait ends")
	}
	p.Advance(60 * time.Millisecond)
	if reactive.Untrack(q.Pending) {
		t.Fatal("still pending after the wait ended")
	}
	if got := reactive.Peek[string](q); got != "a" || runs != 0 {
		t.Fatalf("value = %q after %d runs, want a unchanged", got, runs)
	}

	// A change that sticks: the value comes out as pending ends.
	reactive.Set(query, "abc")
	p.Frame()
	p.Advance(250 * time.Millisecond)
	if reactive.Untrack(q.Pending) || reactive.Peek[string](q) != "abc" || runs != 1 {
		t.Fatalf("pending %v, value %q, %d runs; want abc once, nothing pending", reactive.Untrack(q.Pending), reactive.Peek[string](q), runs)
	}
}

func TestDebouncedPendingTracks(t *testing.T) {
	t.Parallel()
	query := State(0)
	var seen []bool
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		q := Debounced(query, 100*time.Millisecond)
		reactive.Effect(func() Cleanup { seen = append(seen, q.Pending()); return nil })
	})
	defer p.Close()
	p.Frame()
	reactive.Set(query, 1)
	p.Frame()
	p.Advance(100 * time.Millisecond)
	if want := []bool{false, true, false}; !slices.Equal(seen, want) {
		t.Fatalf("an effect reading Pending saw %v, want %v", seen, want)
	}
}

func TestDebouncedStopsWithItsOwner(t *testing.T) {
	t.Parallel()
	query := State(1)
	show := State(true)
	var q *DebouncedValue[int]
	p := ProbeBuilder(func() Widget {
		return If(show, func() Widget {
			return Component(func(Build) Widget {
				q = Debounced(query, 100*time.Millisecond)
				return sized(0, 0)
			})
		})
	}, Sz(10, 10))
	defer p.Close()
	p.Frame()
	reactive.Set(query, 2)
	p.Frame()
	if !reactive.Untrack(q.Pending) {
		t.Fatal("not pending after a change")
	}
	reactive.Set(show, false)
	p.Frame()
	if reactive.Untrack(q.Pending) {
		t.Fatal("a disposed Debounced is still pending")
	}
	p.Advance(time.Second)
	if got := reactive.Peek[int](q); got != 1 {
		t.Fatalf("disposed Debounced took %d", got)
	}
}

func TestDebouncedPostsWhenNoFrameComes(t *testing.T) {
	t.Parallel()
	query := State(1)
	var q Readable[int]
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		q = Debounced(query, 10*time.Millisecond)
	})
	defer p.Close()
	p.Frame()
	reactive.Set(query, 2)
	p.Frame()
	// With the probe's clock on real time, the process's timer posts the
	// check, and the frame that runs it finds the time up.
	deadline := time.Now().Add(5 * time.Second)
	for !p.hasPosted() {
		if time.Now().After(deadline) {
			t.Fatal("no check was posted")
		}
		time.Sleep(time.Millisecond)
	}
	p.Frame()
	if got := reactive.Peek(q); got != 2 {
		t.Fatalf("value = %d, want 2", got)
	}
}
