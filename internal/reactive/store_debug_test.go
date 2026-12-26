//go:build ggui_debug

package reactive

import (
	"runtime"
	"sync"
	"testing"
)

// Frames on goroutines of their own check the stores at once, while the
// stores of some are let go: each keeps what the others found live, and
// none reads past what another left.
func TestCheckStoresOnGoroutinesAtOnce(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 200 {
				for range 4 {
					NewStore(struct{}{})
				}
				runtime.GC()
				CheckStores()
			}
		})
	}
	wg.Wait()
}

func TestCheckStoresSkipsUnreadAndDirtySelects(t *testing.T) {
	store := NewStore(storeModel{title: "a"})
	evals := 0
	sel := Select(store, func(m *storeModel) string {
		evals++
		return m.title
	})
	defer sel.Dispose()

	// Never evaluated: CheckStores must not eagerly evaluate it.
	CheckStores()
	if evals != 0 {
		t.Fatalf("CheckStores evaluated unread Select %d times, want 0", evals)
	}

	// Evaluate once, then publish an update so Select is stateDirty.
	if got := Get(sel); got != "a" || evals != 1 {
		t.Fatalf("got=%q evals=%d, want a and 1", got, evals)
	}
	Edit(store, func(m *storeModel) { m.title = "b" })
	CheckStores()
	if evals != 1 {
		t.Fatalf("CheckStores eagerly evaluated dirty Select: evals=%d, want 1", evals)
	}
}

// BUG-28: Unobserved Selects detect unpublished model mutations, and transient
// ownerless Selects are held weakly so GC collects them and prunes store.checks.
func TestCheckStoresUnobservedAndWeakSelect(t *testing.T) {
	store := NewStore(storeModel{title: "init"})
	sel := Select(store, func(m *storeModel) string { return m.title })
	if got := Get(sel); got != "init" {
		t.Fatalf("Get(sel) = %q, want init", got)
	}

	// Unpublished mutation on an unobserved Select must be detected.
	store.Model().title = "mutated"
	reported := 0
	store.checkStale(func(_, _ string) { reported++ })
	if reported != 1 {
		t.Fatalf("unobserved Select reported %d stale hits, want 1", reported)
	}
	sel.Dispose()
	store.checkStale(func(_, _ string) {})

	// Transient Selects without Dispose must be weakly referenced and pruned after GC.
	for range 20 {
		tmp := Select(store, func(m *storeModel) string { return m.title })
		_ = Get(tmp)
	}
	for range 10 {
		runtime.GC()
		store.checkStale(func(_, _ string) {})
		if len(store.checks) == 0 {
			break
		}
	}
	if len(store.checks) != 0 {
		t.Fatalf("transient Selects stayed pinned in store.checks: len=%d, want 0", len(store.checks))
	}
}
