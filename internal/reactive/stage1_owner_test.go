package reactive

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

func TestStage1ComputationDisposedAtomicRace(t *testing.T) {
	t.Parallel()

	for iter := 0; iter < 50; iter++ {
		rt := NewRuntime()
		var parent, child *Computation
		dispose := rt.Root(func() {
			parent = CurrentOwner()
			Root(func() {
				child = CurrentOwner()
				OnCleanup(func() {
					// Keep disposal active briefly while readers poll.
					_ = child.Disposed()
				})
			})
		})

		var wg sync.WaitGroup
		start := make(chan struct{})
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for i := 0; i < 200; i++ {
					_ = parent.Disposed()
					_ = child.Disposed()
				}
			}()
		}
		close(start)
		dispose()
		wg.Wait()

		if !parent.Disposed() || !child.Disposed() {
			t.Fatalf("iter %d: expected parent and child disposed, got parent=%v child=%v", iter, parent.Disposed(), child.Disposed())
		}
	}
}

func TestStage1OnCleanupTicketCompactionOrderAndRace(t *testing.T) {
	t.Parallel()

	// Panics outside an owner.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("OnCleanupTicket outside owner did not panic")
			}
		}()
		OnCleanupTicket(func() {})
	}()

	rt := NewRuntime()
	var owner *Computation
	var order []string
	var unregs []func()

	dispose := rt.Root(func() {
		owner = CurrentOwner()
		OnCleanup(func() { order = append(order, "plain-1") })
		u1 := OnCleanupTicket(func() { order = append(order, "ticket-kept") })
		_ = u1

		// 500 sequential register + unregister cycles must stay bounded.
		for i := 0; i < 500; i++ {
			u := OnCleanupTicket(func() { order = append(order, "should-not-run") })
			if owner.CleanupCount() > 3 {
				t.Fatalf("CleanupCount grew to %d at iteration %d", owner.CleanupCount(), i)
			}
			u()
			// Idempotent second call.
			u()
		}
		if got := owner.CleanupCount(); got != 2 {
			t.Fatalf("after 500 sequential register+unregister cycles, CleanupCount = %d, want 2", got)
		}

		// Register 50 tickets and unregister them concurrently from worker goroutines.
		for i := 0; i < 50; i++ {
			unregs = append(unregs, OnCleanupTicket(func() { order = append(order, "concurrent-unreg") }))
		}
		OnCleanup(func() { order = append(order, "plain-2") })
	})

	var wg sync.WaitGroup
	for _, u := range unregs {
		u := u
		wg.Add(1)
		go func() {
			defer wg.Done()
			u()
			u()
		}()
	}
	wg.Wait()

	if got := owner.CleanupCount(); got != 3 {
		t.Fatalf("after concurrent unregisters, CleanupCount = %d, want 3", got)
	}

	dispose()

	want := []string{"plain-2", "ticket-kept", "plain-1"}
	if !slices.Equal(order, want) {
		t.Fatalf("cleanup LIFO order = %v, want %v", order, want)
	}
	if got := owner.CleanupCount(); got != 0 {
		t.Fatalf("after dispose, CleanupCount = %d, want 0", got)
	}

	// Registering on an already-disposed owner runs fn immediately and returns a no-op.
	var ranImmediately atomic.Bool
	WithOwner(owner, func() {
		u := OnCleanupTicket(func() { ranImmediately.Store(true) })
		u()
	})
	if !ranImmediately.Load() {
		t.Fatal("OnCleanupTicket on disposed owner did not run immediately")
	}
}
