package reactive

import (
	"fmt"
	"sync"
	"testing"
)

// A runtime's flush runs only its own computations, never another runtime's.
func TestRuntimeFlushesOnlyItsOwn(t *testing.T) {
	a, b := NewRuntime(), NewRuntime()
	n := State(0)
	var inA, inB int
	disposeA := a.Root(func() { Observe(func() { Get(n); inA++ }) })
	defer disposeA()
	disposeB := b.Root(func() { Observe(func() { Get(n); inB++ }) })
	defer disposeB()
	inA, inB = 0, 0

	Set(n, 1)
	if !a.Flush() {
		t.Fatal("a did not settle")
	}
	if inA != 1 || inB != 0 {
		t.Fatalf("a's flush ran a=%d b=%d, want 1 0", inA, inB)
	}
	if b.Settled() {
		t.Fatal("b took itself for settled with a stale computation")
	}
	b.Flush()
	if inB != 1 {
		t.Fatalf("b's flush ran b=%d, want 1", inB)
	}
}

// A computation belongs to its owner's runtime, however deep.
func TestComputationsInheritTheirOwnersRuntime(t *testing.T) {
	rt := NewRuntime()
	var inner *Computation
	dispose := rt.Root(func() {
		Observe(func() {
			Root(func() { inner = CurrentOwner() })
		})
	})
	if inner.rt != rt {
		t.Fatal("a nested root left its owner's runtime")
	}
	if rt.Count() == 0 {
		t.Fatal("the runtime registered nothing")
	}
	dispose()
	if rt.Count() != 0 {
		t.Fatalf("disposing the root left %d computations in the runtime", rt.Count())
	}
	if CurrentOwner() != nil {
		t.Fatal("an owner leaked out of Root")
	}
}

// A memo in one runtime read by an effect in another reaches the reader
// through markCheck alone, which must be enough to make the reader's
// runtime flush.
func TestDerivedReadAcrossRuntimes(t *testing.T) {
	a, b := NewRuntime(), NewRuntime()
	n := State(1)
	var double *DerivedValue[int]
	disposeA := a.Root(func() { double = Derived(func() int { return Get(n) * 2 }) })
	defer disposeA()
	got := 0
	disposeB := b.Root(func() { Observe(func() { got = Get(double) }) })
	defer disposeB()
	if got != 2 {
		t.Fatalf("first run read %d, want 2", got)
	}
	Set(n, 5)
	if b.Settled() {
		t.Fatal("a reader of a stale memo in another runtime took itself for settled")
	}
	b.Flush()
	if got != 10 {
		t.Fatalf("after the write the reader saw %d, want 10", got)
	}
}

// User effects are post-layout work: FlushUsers runs a runtime's own and
// Default's, and leaves another runtime's pending for its own pass.
func TestFlushUsersStaysInItsRuntime(t *testing.T) {
	a, b := NewRuntime(), NewRuntime()
	n := State(0)
	var inA, inB int
	disposeA := a.Root(func() { Effect(func() Cleanup { Get(n); inA++; return nil }) })
	defer disposeA()
	disposeB := b.Root(func() { Effect(func() Cleanup { Get(n); inB++; return nil }) })
	defer disposeB()
	a.FlushUsers(nil)
	if inA != 1 || inB != 0 {
		t.Fatalf("a's pass ran a=%d b=%d, want 1 0", inA, inB)
	}
	b.FlushUsers(nil)
	if inB != 1 {
		t.Fatalf("b's pass ran b=%d, want 1", inB)
	}
	Set(n, 1)
	a.FlushUsers(nil)
	if inA != 2 || inB != 1 {
		t.Fatalf("after a write a's pass ran a=%d b=%d, want 2 1", inA, inB)
	}
}

// Runtimes on goroutines of their own track and flush independently: what
// one goroutine runs never becomes the listener or owner of another's reads.
// Run it with -race.
func TestRuntimesRunOnGoroutinesOfTheirOwn(t *testing.T) {
	const goroutines, writes = 8, 200
	done := make(chan error, goroutines)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := range goroutines {
		go func() {
			defer wg.Done()
			rt := NewRuntime()
			n := State(0)
			var seen, runs int
			dispose := rt.Root(func() {
				double := Derived(func() int { return Get(n) * 2 })
				Observe(func() { seen = Get(double); runs++ })
			})
			defer dispose()
			for i := 1; i <= writes; i++ {
				Set(n, i)
				if !rt.Flush() {
					done <- fmt.Errorf("goroutine %d: flush did not settle", g)
					return
				}
				if seen != 2*i {
					done <- fmt.Errorf("goroutine %d: saw %d after writing %d", g, seen, i)
					return
				}
			}
			if runs != writes+1 {
				done <- fmt.Errorf("goroutine %d: effect ran %d times, want %d", g, runs, writes+1)
				return
			}
			if CurrentOwner() != nil {
				done <- fmt.Errorf("goroutine %d: an owner leaked out", g)
				return
			}
			done <- nil
		}()
	}
	wg.Wait()
	for range goroutines {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

// A flush walks its queue in creation order, and a computation marked
// while the pass runs joins it in that order if it comes later than the
// one that marked it, or waits for the next pass if it comes earlier: the
// sorted queue and the heap of what was marked meanwhile merge as one.
func TestFlushOrdersComputationsMarkedMidPass(t *testing.T) {
	rt := NewRuntime()
	s, mid := State(0), State(0)
	var log []string
	dispose := rt.Root(func() {
		Observe(func() { Get(mid); log = append(log, "early") })
		Observe(func() {
			if v := Get(s); v > 0 {
				Set(mid, v)
			}
			log = append(log, "writer")
		})
		Observe(func() { Get(mid); log = append(log, "between") })
		Observe(func() { Get(s); log = append(log, "last") })
	})
	defer dispose()
	rt.Flush()
	log = nil
	Set(s, 1)
	if !rt.Flush() {
		t.Fatal("the flush did not settle")
	}
	if got, want := fmt.Sprint(log), "[writer between last early]"; got != want {
		t.Fatalf("ran %s, want %s", got, want)
	}
}

// Running again reuses what the last run recorded its reads and cleanups
// in, and a re-run reading fewer values leaves none of the old ones
// subscribed.
func TestRerunDropsReadsItNoLongerMakes(t *testing.T) {
	rt := NewRuntime()
	a, b, gate := State(0), State(0), State(true)
	runs, cleaned := 0, 0
	dispose := rt.Root(func() {
		Observe(func() {
			runs++
			Get(a)
			if Get(gate) {
				Get(b)
			}
			OnCleanup(func() { cleaned++ })
		})
	})
	defer dispose()
	Set(gate, false)
	rt.Flush()
	runs = 0
	Set(b, 1)
	rt.Flush()
	if runs != 0 {
		t.Fatalf("a value read only by an earlier run ran the computation %d times", runs)
	}
	Set(a, 1)
	rt.Flush()
	if runs != 1 || cleaned != 2 {
		t.Fatalf("runs %d and cleanups %d after a write, want 1 and 2", runs, cleaned)
	}
}

func TestRuntimeLiveTracksRootsAndComputations(t *testing.T) {
	var nilRT *Runtime
	if got := nilRT.Live(); got != 0 {
		t.Fatalf("nil Runtime.Live() = %d, want 0", got)
	}

	rt := NewRuntime()
	if got := rt.Live(); got != 0 {
		t.Fatalf("fresh Runtime.Live() = %d, want 0", got)
	}

	s := State(0)
	var disposeEffect func()
	var disposeNested func()
	disposeRoot := rt.Root(func() {
		// 1 (root)
		if got := rt.Live(); got != 1 {
			t.Fatalf("inside empty root, Live() = %d, want 1", got)
		}
		disposeEffect = Effect(func() Cleanup {
			_ = Get(s)
			return nil
		})
		// 2 (root + effect)
		Observe(func() {
			_ = Get(s)
		})
		// 3 (root + effect + observe)
		disposeNested = Root(func() {
			Watch(s, func(int) {})
		})
		// 5 (root + effect + observe + nested root + watch)
	})

	if got := rt.Live(); got != 5 {
		t.Fatalf("after mounting tree, Live() = %d, want 5", got)
	}

	// Disposing an effect decrements once; double-dispose must not underflow.
	disposeEffect()
	disposeEffect()
	if got := rt.Live(); got != 4 {
		t.Fatalf("after double-disposing effect, Live() = %d, want 4", got)
	}

	// Disposing nested root tears down both nested root and its child watch.
	disposeNested()
	disposeNested()
	if got := rt.Live(); got != 2 {
		t.Fatalf("after double-disposing nested root, Live() = %d, want 2", got)
	}

	// Disposing top root drops Live() to 0; double-dispose stays 0.
	disposeRoot()
	disposeRoot()
	if got := rt.Live(); got != 0 {
		t.Fatalf("after disposing root, Live() = %d, want 0", got)
	}

	// Panic inside rt.Root cleans up the root and any children created before panic.
	func() {
		defer func() { _ = recover() }()
		rt.Root(func() {
			Observe(func() {})
			panic("boom")
		})
	}()
	if got := rt.Live(); got != 0 {
		t.Fatalf("after panicking Root, Live() = %d, want 0", got)
	}
}

func TestRuntimeLiveConcurrentIndependentRuntimes(t *testing.T) {
	t.Parallel()
	const workers = 8
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			rt := NewRuntime()
			s := State(0)
			for range 100 {
				dispose := rt.Root(func() {
					Observe(func() { _ = Get(s) })
					Effect(func() Cleanup { _ = Get(s); return nil })
				})
				if got := rt.Live(); got != 3 {
					t.Errorf("Live() = %d, want 3", got)
				}
				dispose()
				if got := rt.Live(); got != 0 {
					t.Errorf("after dispose Live() = %d, want 0", got)
				}
			}
		}()
	}
	wg.Wait()
}
