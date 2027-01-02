package reactive

import (
	"sync"
	"testing"
)

func TestComputationHaltFreezesSubtreeUntilDispose(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	sig := State(0)
	obsRuns, effRuns, derivedRuns, cleanups := 0, 0, 0, 0
	var root *Computation
	var memo *DerivedValue[int]

	dispose := rt.Root(func() {
		root = CurrentOwner()
		OnCleanup(func() { cleanups++ })
		memo = Derived(func() int {
			derivedRuns++
			return Get(sig) * 2
		})
		Observe(func() {
			obsRuns++
			_ = Get(memo)
		})
		Effect(func() Cleanup {
			effRuns++
			_ = Get(sig)
			return func() { cleanups++ }
		})
	})
	rt.Flush()
	rt.FlushUsers(nil)

	if obsRuns != 1 || effRuns != 1 || derivedRuns != 1 || cleanups != 0 {
		t.Fatalf("initial: obs=%d eff=%d derived=%d cleanups=%d", obsRuns, effRuns, derivedRuns, cleanups)
	}

	root.Halt()
	if !root.Halted() || !root.Stopped() || root.Disposed() {
		t.Fatalf("after Halt: halted=%v stopped=%v disposed=%v", root.Halted(), root.Stopped(), root.Disposed())
	}
	if cleanups != 0 {
		t.Fatalf("Halt must not run cleanups early: got %d", cleanups)
	}

	// Signal writes must not re-run halted observers, effects, or memos.
	Set(sig, 1)
	rt.Flush()
	rt.FlushUsers(nil)
	Set(sig, 2)
	rt.Flush()
	rt.FlushUsers(nil)
	if obsRuns != 1 || effRuns != 1 || derivedRuns != 1 {
		t.Fatalf("halted computations ran: obs=%d eff=%d derived=%d", obsRuns, effRuns, derivedRuns)
	}

	// Attempting to register a new Observe or child Root under a halted owner
	// must not execute its callback.
	lateRuns := 0
	WithOwner(root, func() {
		Observe(func() { lateRuns++ })
		childDispose := Root(func() { lateRuns++ })
		childDispose()
	})
	if lateRuns != 0 {
		t.Fatalf("new computations under halted owner ran %d times, want 0", lateRuns)
	}

	// Concurrent Halted/Stopped reads from other goroutines must be race-free.
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				if !root.Halted() || !root.Stopped() {
					t.Errorf("concurrent read saw non-halted computation")
				}
			}
		}()
	}
	wg.Wait()

	// Disposal finally runs cleanups.
	dispose()
	if !root.Disposed() || cleanups != 2 {
		t.Fatalf("after dispose: disposed=%v cleanups=%d, want true / 2", root.Disposed(), cleanups)
	}
}

func TestOutroHostLocalByDefault(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	var outer, inner, leaf *Computation
	dispose := rt.Root(func() {
		outer = CurrentOwner()
		outer.MarkOutroHost()
		Root(func() {
			inner = CurrentOwner()
			inner.MarkOutroHost()
			Root(func() {
				leaf = CurrentOwner()
			})
		})
	})
	defer dispose()

	if got := leaf.FindOutroHost(); got != inner {
		t.Fatalf("leaf.FindOutroHost() = %p, want inner %p", got, inner)
	}
	if got := inner.FindOutroHost(); got != inner {
		t.Fatalf("inner.FindOutroHost() = %p, want inner %p", got, inner)
	}
	if got := outer.FindOutroHost(); got != outer {
		t.Fatalf("outer.FindOutroHost() = %p, want outer %p", got, outer)
	}
}
