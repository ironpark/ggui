package reactive

import "testing"

// A halted subtree runs nothing again, nor does what is made in it later, and
// is cleaned up as it is disposed.
func TestHalt(t *testing.T) {
	rt := NewRuntime()
	n := State(0)
	observed, effects, later, cleaned, beside := 0, 0, 0, 0, 0
	var root *Computation
	disposeBeside := rt.Root(func() { Observe(func() { Get(n); beside++ }) })
	defer disposeBeside()
	dispose := rt.Root(func() {
		root = CurrentOwner()
		Observe(func() {
			Get(n)
			observed++
			OnCleanup(func() { cleaned++ })
			Effect(func() Cleanup { Get(n); effects++; return nil })
		})
	})
	flush := func() {
		rt.Flush()
		rt.FlushUsers(nil)
	}
	flush()
	Set(n, 1) // queued before it is halted
	root.Halt()
	flush()
	Set(n, 2)
	flush()
	WithOwner(root, func() { Effect(func() Cleanup { later++; return nil }) })
	flush()
	if observed != 1 || effects != 1 || later != 0 || cleaned != 0 || beside != 3 {
		t.Errorf("halted: observed %d, effects %d, later %d, cleaned %d, beside %d", observed, effects, later, cleaned, beside)
	}
	if !rt.Settled() {
		t.Error("the runtime does not settle")
	}
	dispose()
	if cleaned != 1 {
		t.Errorf("disposed, it was cleaned up %d times", cleaned)
	}
}
