package reactive

import (
	"slices"
	"strings"
	"testing"
)

func TestEffectRequiresAnOwner(t *testing.T) {
	t.Parallel()
	msg, _ := panicOf(func() { Effect(func() Cleanup { return nil }) }).(string)
	if !strings.Contains(msg, "requires an owner") {
		t.Fatalf("Effect with no owner panicked with %q, want a message saying it needs one", msg)
	}
	msg, _ = panicOf(func() { OnCleanup(func() {}) }).(string)
	if !strings.Contains(msg, "requires an owner") {
		t.Fatalf("OnCleanup with no owner panicked with %q, want a message saying it needs one", msg)
	}
}

// A user effect waits for the post-layout pass, and its cleanup runs before
// each re-run and once on disposal.
func TestEffectRunsAfterLayoutAndCleansUpBeforeEachRun(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	n := State(0)
	var log []string
	dispose := rt.Root(func() {
		Effect(func() Cleanup {
			v := Get(n)
			log = append(log, "run", string(rune('0'+v)))
			return func() { log = append(log, "cleanup") }
		})
	})
	if len(log) != 0 {
		t.Fatal("Effect ran before the post-layout pass")
	}
	if !rt.FlushUsers(nil) {
		t.Fatal("the first pass reported that no effect ran")
	}
	if rt.FlushUsers(nil) {
		t.Fatal("a pass with nothing changed reported a run")
	}
	Set(n, 1)
	rt.Flush() // internal bindings only: the user effect stays pending
	if len(log) != 2 {
		t.Fatalf("Flush ran a user effect: %v", log)
	}
	rt.FlushUsers(nil)
	dispose()
	if want := []string{"run", "0", "cleanup", "run", "1", "cleanup"}; !slices.Equal(log, want) {
		t.Fatalf("effect log = %v, want %v", log, want)
	}
	if rt.Count() != 0 {
		t.Fatalf("disposing the root left %d computations", rt.Count())
	}
}

func TestWatchPassesTheValue(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	n := State("a")
	var seen []string
	dispose := rt.Root(func() { Watch[string](n, func(v string) { seen = append(seen, v) }) })
	defer dispose()
	rt.FlushUsers(nil)
	Set(n, "b")
	rt.FlushUsers(nil)
	if !slices.Equal(seen, []string{"a", "b"}) {
		t.Fatalf("Watch saw %v, want [a b]", seen)
	}
}

// An effect belongs to its owner's frame loop, and a pass for another loop
// leaves it pending rather than dropping it.
func TestFlushUsersRunsOnlyTheGivenLoopsEffects(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	loopA, loopB := new(int), new(int)
	runs := 0
	var eff *Computation
	dispose := rt.Root(func() {
		CurrentOwner().SetLoop(loopA)
		Effect(func() Cleanup { runs++; return nil })
		eff = CurrentOwner().Children()[0]
	})
	defer dispose()
	if eff.Loop() != loopA {
		t.Fatal("the effect did not inherit its owner's loop")
	}
	if rt.FlushUsers(loopB) || runs != 0 {
		t.Fatal("another loop's pass ran the effect")
	}
	if !rt.FlushUsers(loopA) || runs != 1 {
		t.Fatalf("its own loop's pass ran the effect %d times, want 1", runs)
	}
}

func TestCleanupsRunInReverseOrderUntrackedAndOwnerless(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	n, other := State(0), State(0)
	var order []int
	var ownerInCleanup *Computation
	runs := 0
	dispose := rt.Root(func() {
		Observe(func() {
			Get(n)
			runs++
			for i := range 3 {
				OnCleanup(func() {
					order = append(order, i)
					Get(other)
					ownerInCleanup = CurrentOwner()
				})
			}
		})
	})
	defer dispose()
	Set(n, 1)
	rt.Flush()
	if !slices.Equal(order, []int{2, 1, 0}) {
		t.Fatalf("cleanups ran in order %v, want [2 1 0]", order)
	}
	if ownerInCleanup != nil {
		t.Fatal("a cleanup ran with an owner")
	}
	runs = 0
	Set(other, 1)
	rt.Flush()
	if runs != 0 {
		t.Fatal("a read in a cleanup subscribed the effect")
	}
}

// Registering a cleanup on an owner that is already gone runs it at once:
// there is no later disposal to wait for.
func TestOnCleanupOnADisposedOwnerRunsImmediately(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	var c *Computation
	var dispose func()
	rt.Root(func() {
		c, dispose = EffectWith(func() {})
	})
	dispose()
	if !c.Disposed() {
		t.Fatal("the disposed computation does not report Disposed")
	}
	ran := false
	WithOwner(c, func() { OnCleanup(func() { ran = true }) })
	if !ran {
		t.Fatal("a cleanup registered on a disposed owner did not run")
	}
}

// A re-run disposes what the last run created, except roots, which live
// until they are disposed or their owner is: that is what lets a keyed
// list keep its rows across its own re-runs. A RootWith is not persistent.
func TestRerunDisposesChildrenButKeepsRoots(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	n := State(0)
	var disposed []string
	var kept func()
	first := true
	stop := rt.Root(func() {
		Observe(func() {
			Get(n)
			Observe(func() { OnCleanup(func() { disposed = append(disposed, "child") }) })
			RootWith(nil, "", func() { OnCleanup(func() { disposed = append(disposed, "keyed") }) })
			if first {
				first = false
				kept = Root(func() { OnCleanup(func() { disposed = append(disposed, "root") }) })
			}
		})
	})
	Set(n, 1)
	rt.Flush()
	if !slices.Equal(disposed, []string{"child", "keyed"}) {
		t.Fatalf("a re-run disposed %v, want [child keyed]", disposed)
	}
	disposed = nil
	stop()
	if !slices.Contains(disposed, "root") {
		t.Fatalf("disposing the owner disposed %v, not the root it kept", disposed)
	}
	kept() // already gone with its owner; disposing again is harmless
}

func TestRootDisposesItselfWhenItsFunctionPanics(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	before := rt.Count()
	cleaned := false
	v := panicOf(func() {
		rt.Root(func() {
			OnCleanup(func() { cleaned = true })
			Observe(func() {})
			panic("boom")
		})
	})
	if v != "boom" {
		t.Fatalf("Root swallowed or replaced the panic: %v", v)
	}
	if !cleaned || rt.Count() != before || CurrentOwner() != nil {
		t.Fatal("a panicking Root left its cleanup unrun, a computation registered or its owner set")
	}
}

func TestUntrackReadsWithoutSubscribingButKeepsTheOwner(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	tracked, untracked := State(0), State(0)
	runs := 0
	var owners []*Computation
	var self *Computation
	dispose := rt.Root(func() {
		Observe(func() {
			runs++
			self = CurrentOwner()
			Get(tracked)
			Untrack(func() int {
				owners = append(owners, CurrentOwner())
				return Get(untracked)
			})
		})
	})
	defer dispose()
	Set(untracked, 1)
	rt.Flush()
	if runs != 1 {
		t.Fatal("a write to an untracked read re-ran the effect")
	}
	Set(tracked, 1)
	rt.Flush()
	if runs != 2 {
		t.Fatal("the tracked read no longer subscribes after an Untrack")
	}
	if owners[0] == nil || owners[1] != self {
		t.Fatal("Untrack dropped the owner")
	}
	if Untrack(func() int { return 7 }) != 7 {
		t.Fatal("Untrack outside an effect did not return fn's value")
	}
}

// Two effects that each write what the other reads never settle: Flush
// gives up after MaxFlushPasses and Unsettled names both.
func TestFlushReportsACycle(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	x, y := State(0), State(0)
	var a, b *Computation
	dispose := rt.Root(func() {
		a, _ = EffectWith(func() { Set(y, Get(x)+1) })
		b, _ = EffectWith(func() { Set(x, Get(y)+1) })
	})
	defer dispose()
	if rt.Flush() {
		t.Fatal("Flush settled a cycle")
	}
	stuck, total := rt.Unsettled()
	if !slices.Contains(stuck, a) || !slices.Contains(stuck, b) {
		t.Fatalf("Unsettled named %d computations, want both halves of the cycle", len(stuck))
	}
	if total < 2 {
		t.Fatalf("Unsettled counted %d computations in all, want at least 2", total)
	}
	if Debug != (a.Origin() != "") {
		t.Fatalf("Origin = %q with Debug %v", a.Origin(), Debug)
	}
	if Debug && !strings.Contains(a.Origin(), "owner_test.go") {
		t.Fatalf("Origin = %q, want this test file", a.Origin())
	}
}

// AutoID derives a widget's identity from the keyed component it is built
// in and its place there, so a rebuild gives the same widget the same id,
// and a named root keeps its ids whatever order it is built in.
func TestAutoIDIsStableAcrossRebuilds(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	if AutoID() != nil {
		t.Fatal("AutoID outside any owner is not nil")
	}
	rt.Root(func() {
		if AutoID() != nil {
			t.Error("AutoID outside a keyed component is not nil")
		}
	})()

	order := State([]string{"a", "b"})
	ids := map[string][]any{}
	var own []any
	dispose := rt.RootWith("component", func() {
		Observe(func() {
			own = append(own, AutoID(), AutoID())
			for _, key := range Get(order) {
				RootWith(nil, key, func() { ids[key] = append(ids[key], AutoID()) })
			}
		})
	})
	defer dispose()
	Set(order, []string{"b", "a"})
	rt.Flush()

	if own[0] == own[1] {
		t.Fatal("two widgets built in one run got the same id")
	}
	if own[0] != own[2] || own[1] != own[3] {
		t.Fatalf("a rebuild changed the ids: %v", own)
	}
	for key, got := range ids {
		if len(got) != 2 || got[0] != got[1] || got[0] == nil {
			t.Fatalf("keyed root %q got ids %v across a reorder, want one stable id", key, got)
		}
	}
	if ids["a"][0] == ids["b"][0] {
		t.Fatal("two keyed roots got the same id")
	}
	other := rt.RootWith("another", func() { own = append(own, AutoID()) })
	defer other()
	if own[len(own)-1] == own[0] {
		t.Fatal("two component instances gave the same id")
	}
}

// These assert the core's own leak invariants -- that a signal drops stale
// subscribers and a panicking effect leaves nothing registered -- so they
// read the fields directly and live beside them.

func TestSubscriptionsFollowTheLastRun(t *testing.T) {
	rt := NewRuntime()
	flag, a := State(true), State(0)
	runs := 0
	dispose := rt.Root(func() {
		Observe(func() {
			runs++
			if Get(flag) {
				Get(a)
			}
		})
	})
	defer dispose()
	Set(flag, false)
	rt.Flush()
	runs = 0
	Set(a, 1)
	rt.Flush()
	if runs != 0 {
		t.Fatalf("effect re-ran %d times on a signal it no longer reads", runs)
	}
	if a.subCount() != 0 {
		t.Fatalf("signal keeps %d stale subscriptions, want 0", a.subCount())
	}
}

func TestPanicInEffectLeavesNoResidue(t *testing.T) {
	rt := NewRuntime()
	before := rt.Count()
	func() {
		defer func() { recover() }()
		rt.Root(func() {
			Observe(func() {
				Observe(func() {})
				panic("boom")
			})
		})
	}()
	if o := CurrentOwner(); o != nil {
		t.Fatal("owner left set after a panicking effect")
	}
	after := rt.Count()
	if after != before {
		t.Fatalf("%d effects left registered after a panicking effect, want 0", after-before)
	}
}

func TestDisposedChildrenLeaveOwnerInCreationOrder(t *testing.T) {
	rt := NewRuntime()
	var owner *Computation
	var stops []func()
	var cleaned []int
	dispose := rt.Root(func() {
		owner = CurrentOwner()
		for i := range 5 {
			stops = append(stops, Observe(func() {
				OnCleanup(func() { cleaned = append(cleaned, i) })
			}))
		}
	})
	defer dispose()
	// Remove the middle, first, and last child; only 1 and 3 must remain.
	for _, i := range []int{2, 0, 4} {
		stops[i]()
	}
	if owner.firstChild == nil || owner.lastChild == nil ||
		owner.firstChild.nextSibling != owner.lastChild ||
		owner.lastChild.prevSibling != owner.firstChild ||
		owner.firstChild.prevSibling != nil || owner.lastChild.nextSibling != nil {
		t.Fatal("disposed children remain linked or surviving order changed")
	}
	cleaned = nil
	dispose()
	if len(cleaned) != 2 || cleaned[0] != 1 || cleaned[1] != 3 {
		t.Fatalf("remaining cleanup order = %v, want [1 3]", cleaned)
	}
	if owner.firstChild != nil || owner.lastChild != nil {
		t.Fatal("closed owner retains children")
	}
}

func TestRuntimeRootDetachesFromEnclosingOwner(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	disposedInner := false
	var disposeInner func()

	disposeOuter := rt.Root(func() {
		disposeInner = rt.Root(func() {
			OnCleanup(func() { disposedInner = true })
		})
	})
	defer disposeInner()

	disposeOuter()
	if disposedInner {
		t.Fatal("independent (rt *Runtime).Root was disposed when enclosing owner disposed")
	}
	disposeInner()
	if !disposedInner {
		t.Fatal("independent root did not run its own cleanup on dispose")
	}
}

func TestPersistentRootsUnderKeyedAncestorGetDistinctAutoIDs(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	tick := State(0)
	var ids []any
	dispose := rt.RootWith("root", func() {
		Observe(func() {
			_ = Get(tick)
			Root(func() {
				ids = append(ids, AutoID())
			})
		})
	})
	defer dispose()
	Set(tick, 1)
	rt.Flush()
	if len(ids) != 2 || ids[0] == nil || ids[1] == nil || ids[0] == ids[1] {
		t.Fatalf("persistent Roots across Observe re-runs produced colliding AutoIDs: %#v", ids)
	}
}

func TestComputationHasAncestor(t *testing.T) {
	rt := NewRuntime()
	var root, child1, child2, grandchild *Computation
	var stopChild1 func()

	dispose := rt.Root(func() {
		root = CurrentOwner()
		stopChild1 = Observe(func() {
			child1 = CurrentOwner()
			Observe(func() {
				grandchild = CurrentOwner()
			})
		})
		Observe(func() {
			child2 = CurrentOwner()
		})
	})
	defer dispose()

	// Nil cases.
	var nilComp *Computation
	if nilComp.HasAncestor(nilComp) || nilComp.HasAncestor(root) || root.HasAncestor(nilComp) {
		t.Fatal("HasAncestor with nil returned true")
	}

	// Self, parent, grandparent.
	if !root.HasAncestor(root) || !child1.HasAncestor(child1) || !grandchild.HasAncestor(grandchild) {
		t.Fatal("HasAncestor(self) returned false")
	}
	if !child1.HasAncestor(root) || !child2.HasAncestor(root) || !grandchild.HasAncestor(child1) || !grandchild.HasAncestor(root) {
		t.Fatal("HasAncestor returned false for live ancestor")
	}

	// Reverse and sibling checks.
	if root.HasAncestor(child1) || root.HasAncestor(grandchild) || child1.HasAncestor(grandchild) {
		t.Fatal("HasAncestor returned true for descendant")
	}
	if child1.HasAncestor(child2) || child2.HasAncestor(child1) || grandchild.HasAncestor(child2) {
		t.Fatal("HasAncestor returned true for sibling/cousin")
	}

	// Unrelated runtime.
	rt2 := NewRuntime()
	var other *Computation
	dispose2 := rt2.Root(func() { other = CurrentOwner() })
	defer dispose2()
	if other.HasAncestor(root) || grandchild.HasAncestor(other) {
		t.Fatal("HasAncestor returned true across independent runtimes")
	}

	// Zero allocations on live walk.
	if allocs := testing.AllocsPerRun(100, func() {
		if !grandchild.HasAncestor(root) {
			t.Fatal("expected true")
		}
	}); allocs != 0 {
		t.Fatalf("HasAncestor allocated %v times, want 0", allocs)
	}

	// Disposing child1 detaches both child1 and grandchild.
	stopChild1()
	if child1.HasAncestor(root) || grandchild.HasAncestor(root) || grandchild.HasAncestor(child1) {
		t.Fatal("disposed/detached computation still reports ancestor")
	}
	// Self remains true even after disposal, matching ownerContains semantics.
	if !child1.HasAncestor(child1) {
		t.Fatal("disposed computation HasAncestor(self) returned false")
	}
	if !child2.HasAncestor(root) {
		t.Fatal("surviving sibling lost ancestor after sibling disposal")
	}
}

func TestCursorDependencyDiffingReordersDuplicatesAndLargeSets(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	// 1. Reordering, duplicates, middle insertion, and trimming on small set.
	a, b, c, d := State(1), State(2), State(3), State(4)
	mode := State(0)
	var obs *Computation
	runs := 0
	dispose := rt.Root(func() {
		obs, _ = EffectWith(func() {
			runs++
			switch Get(mode) {
			case 0:
				// [mode, a, b, c] with adjacent & non-adjacent duplicates
				Get(a)
				Get(a)
				Get(b)
				Get(a)
				Get(c)
				Get(c)
			case 1:
				// Reordered: [mode, c, a, b]
				Get(c)
				Get(a)
				Get(b)
			case 2:
				// Insert d in middle and drop b: [mode, a, d, c]
				Get(a)
				Get(d)
				Get(c)
			case 3:
				// Shrink to just mode
			}
		})
	})
	defer dispose()

	if len(obs.sources) != 4 || stateSubCount(a) != 1 || stateSubCount(b) != 1 || stateSubCount(c) != 1 {
		t.Fatalf("mode 0: sources=%d subs=(%d,%d,%d)", len(obs.sources), stateSubCount(a), stateSubCount(b), stateSubCount(c))
	}

	Set(mode, 1)
	rt.Flush()
	if len(obs.sources) != 4 || stateSubCount(a) != 1 || stateSubCount(b) != 1 || stateSubCount(c) != 1 {
		t.Fatalf("mode 1: sources=%d subs=(%d,%d,%d)", len(obs.sources), stateSubCount(a), stateSubCount(b), stateSubCount(c))
	}

	Set(mode, 2)
	rt.Flush()
	if len(obs.sources) != 4 || stateSubCount(a) != 1 || stateSubCount(b) != 0 || stateSubCount(c) != 1 || stateSubCount(d) != 1 {
		t.Fatalf("mode 2: sources=%d subs=(%d,%d,%d,%d)", len(obs.sources), stateSubCount(a), stateSubCount(b), stateSubCount(c), stateSubCount(d))
	}
	runs = 0
	Set(b, 99)
	rt.Flush()
	if runs != 0 {
		t.Fatalf("dropped signal b triggered %d runs", runs)
	}
	Set(d, 40)
	rt.Flush()
	if runs != 1 {
		t.Fatalf("inserted signal d triggered %d runs, want 1", runs)
	}

	Set(mode, 3)
	rt.Flush()
	if len(obs.sources) != 1 || stateSubCount(a) != 0 || stateSubCount(c) != 0 || stateSubCount(d) != 0 {
		t.Fatalf("mode 3: sources=%d subs=(%d,%d,%d)", len(obs.sources), stateSubCount(a), stateSubCount(c), stateSubCount(d))
	}

	// 2. Large dependency set (>16 sources, exercising lazy sourceIndex).
	const N = 30
	sigs := make([]*StateValue[int], N)
	for i := range N {
		sigs[i] = State(i)
	}
	largeMode := State(0)
	var largeObs *Computation
	largeRuns := 0
	disposeLarge := rt.Root(func() {
		largeObs, _ = EffectWith(func() {
			largeRuns++
			switch Get(largeMode) {
			case 0:
				for i := range N {
					Get(sigs[i])
				}
				// Duplicates inside large set
				Get(sigs[0])
				Get(sigs[15])
				Get(sigs[N-1])
			case 1:
				// Reverse order
				for i := N - 1; i >= 0; i-- {
					Get(sigs[i])
				}
			case 2:
				// Shrink below 16
				for i := range 5 {
					Get(sigs[i])
				}
			}
		})
	})
	defer disposeLarge()

	if len(largeObs.sources) != N+1 || largeObs.sourceIndex == nil {
		t.Fatalf("large mode 0: len=%d sourceIndex=%v", len(largeObs.sources), largeObs.sourceIndex != nil)
	}
	Set(largeMode, 1)
	rt.Flush()
	if len(largeObs.sources) != N+1 {
		t.Fatalf("large mode 1: len=%d, want %d", len(largeObs.sources), N+1)
	}
	largeRuns = 0
	Set(sigs[20], 200)
	rt.Flush()
	if largeRuns != 1 {
		t.Fatalf("large mode 1 signal 20 triggered %d runs, want 1", largeRuns)
	}

	Set(largeMode, 2)
	rt.Flush()
	if len(largeObs.sources) != 6 || largeObs.sourceIndex != nil {
		t.Fatalf("large mode 2: len=%d sourceIndex=%v, want 6 and nil", len(largeObs.sources), largeObs.sourceIndex != nil)
	}
	for i := 5; i < N; i++ {
		if stateSubCount(sigs[i]) != 0 {
			t.Fatalf("signal %d still has %d subs after shrink", i, stateSubCount(sigs[i]))
		}
	}
	largeRuns = 0
	Set(sigs[4], 400)
	rt.Flush()
	if largeRuns != 1 {
		t.Fatalf("retained signal 4 triggered %d runs, want 1", largeRuns)
	}
}

func TestCursorDiffingWriteToStaleTailAndDirtyDerivedDuringRerun(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	// 1. Writing a stale tail source (not yet read in current run) must not
	// spuriously re-trigger the running computation.
	gate, stale := State(true), State(0)
	runs := 0
	dispose := rt.Root(func() {
		Observe(func() {
			runs++
			if Get(gate) {
				Get(stale)
			} else {
				Set(stale, 42)
			}
		})
	})
	defer dispose()
	runs = 0
	Set(gate, false)
	if !rt.Flush() {
		t.Fatal("Flush did not settle after writing stale tail source")
	}
	if runs != 1 || stateSubCount(stale) != 0 {
		t.Fatalf("runs=%d stale subs=%d, want 1 and 0", runs, stateSubCount(stale))
	}

	// 2. Writing a previously-read source BEFORE re-reading it must not cause a
	// spurious second run / cycle.
	trigger, target := State(0), State(0)
	runs2 := 0
	dispose2 := rt.Root(func() {
		Observe(func() {
			runs2++
			v := Get(trigger)
			Set(target, v*10)
			_ = Get(target)
		})
	})
	defer dispose2()
	runs2 = 0
	Set(trigger, 3)
	if !rt.Flush() {
		t.Fatal("Flush did not settle when writing target before reading it")
	}
	if runs2 != 1 || Peek(target) != 30 {
		t.Fatalf("runs2=%d target=%d, want 1 and 30", runs2, Peek(target))
	}

	// 3. Updating both a direct State and a Derived's upstream State in the same
	// batch must run the observer ONCE (not twice when Derived refreshes mid-run).
	x, y := State(1), State(10)
	d := Derived(func() int { return Get(y) * 2 })
	defer d.Dispose()
	var seen [][2]int
	dispose3 := rt.Root(func() {
		Observe(func() {
			seen = append(seen, [2]int{Get(x), Get(d)})
		})
	})
	defer dispose3()
	seen = nil
	Set(x, 2)
	Set(y, 20)
	if !rt.Flush() {
		t.Fatal("Flush did not settle")
	}
	if len(seen) != 1 || seen[0] != [2]int{2, 40} {
		t.Fatalf("seen = %v, want [[2 40]]", seen)
	}
}

func TestCursorDiffingPanicTrimsStaleTailAndDisconnectsDerived(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	a, b := State(1), State(10)
	d := Derived(func() int { return Get(b) * 3 })
	defer d.Dispose()

	boom := false
	var last int
	dispose := rt.Root(func() {
		Observe(func() {
			v := Get(a)
			if boom {
				panic("mid-run boom")
			}
			last = v + Get(d)
		})
	})
	defer dispose()

	if last != 31 || !d.connected || stateSubCount(b) != 1 {
		t.Fatalf("initial: last=%d connected=%v bSubs=%d", last, d.connected, stateSubCount(b))
	}

	boom = true
	Set(a, 2)
	if v := panicOf(func() { rt.Flush() }); v != "mid-run boom" {
		t.Fatalf("panic = %v, want mid-run boom", v)
	}
	// Stale tail source d was not read before panic, so it must be trimmed and disconnected.
	if d.connected || stateSubCount(b) != 0 || stateSubCount(&d.sig) != 0 {
		t.Fatalf("after panic: connected=%v bSubs=%d dSubs=%d, want false/0/0", d.connected, stateSubCount(b), stateSubCount(&d.sig))
	}

	// Recovering and flushing again re-runs and re-subscribes cleanly.
	boom = false
	Set(b, 20)
	if !rt.Flush() {
		t.Fatal("Flush after recovery did not settle")
	}
	if last != 62 || !d.connected || stateSubCount(b) != 1 {
		t.Fatalf("after recovery: last=%d connected=%v bSubs=%d, want 62/true/1", last, d.connected, stateSubCount(b))
	}
}

func TestResetManyChildrenAndNestedFlushUsers(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	// Exercise reset with >8 children (exceeding stackKids[8]).
	tick := State(0)
	cleaned := 0
	dispose := rt.Root(func() {
		Observe(func() {
			_ = Get(tick)
			for range 20 {
				Observe(func() {
					OnCleanup(func() { cleaned++ })
				})
			}
		})
	})
	Set(tick, 1)
	rt.Flush()
	if cleaned != 20 {
		t.Fatalf("after re-run with 20 children, cleaned=%d, want 20", cleaned)
	}
	dispose()
	if cleaned != 40 {
		t.Fatalf("after dispose with 20 children, cleaned=%d, want 40", cleaned)
	}

	// Exercise nested FlushUsers with userPassBuf reuse.
	s := State(0)
	ranNested := 0
	dispose2 := rt.Root(func() {
		Effect(func() Cleanup {
			if Get(s) == 1 {
				rt.FlushUsers(nil)
			}
			return nil
		})
		Effect(func() Cleanup {
			if Get(s) == 1 {
				ranNested++
			}
			return nil
		})
	})
	defer dispose2()
	rt.FlushUsers(nil)
	Set(s, 1)
	rt.FlushUsers(nil)
	if ranNested != 1 {
		t.Fatalf("nested FlushUsers ran second effect %d times, want 1", ranNested)
	}
}

// The disposal of a tree marks it disposed once, from the top, before any
// cleanup runs. The levels below dispose without marking theirs again: the
// first cleanup takes a mark off here, and the last level finds it still off.
func TestDisposalMarksATreeOnce(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	var leaf *Computation
	marked, remarked := false, false
	dispose := rt.Root(func() {
		Observe(func() {
			OnCleanup(func() {
				marked = leaf.Disposed()
				leaf.disposedAtomic.Store(false)
			})
		})
		Observe(func() {
			Observe(func() {
				Observe(func() { OnCleanup(func() { remarked = leaf.Disposed() }) })
				Observe(func() { leaf = CurrentOwner() })
			})
		})
	})
	dispose()
	if !marked {
		t.Error("the leaf was not marked before the first cleanup ran")
	}
	if remarked {
		t.Error("a level below the root marked its subtree again")
	}
	if !leaf.Disposed() || rt.Count() != 0 || rt.Live() != 0 {
		t.Errorf("leaf disposed %v, %d computations registered, %d live; want true, 0 and 0", leaf.Disposed(), rt.Count(), rt.Live())
	}
}

// What a cleanup makes under an owner still to be reached by the disposal
// under way is disposed from the start, down to what it makes in turn, as
// the rest of the tree is, and torn down when the disposal gets there.
func TestAComputationJoiningADoomedOwnerIsDisposed(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	var doomed, joined, below *Computation
	cleaned := false
	dispose := rt.Root(func() {
		Observe(func() {
			OnCleanup(func() {
				WithOwner(doomed, func() {
					Root(func() {
						joined = CurrentOwner()
						Observe(func() {
							below = CurrentOwner()
							OnCleanup(func() { cleaned = true })
						})
					})
				})
				if !joined.Disposed() || !below.Disposed() {
					t.Errorf("joining a doomed owner: disposed %v, and below it %v; want both", joined.Disposed(), below.Disposed())
				}
				if cleaned {
					t.Error("torn down before the disposal reached it")
				}
			})
		})
		Observe(func() { doomed = CurrentOwner() })
	})
	dispose()
	if !cleaned || rt.Count() != 0 || rt.Live() != 0 {
		t.Errorf("after the disposal: cleaned up %v, %d computations registered, %d live; want true, 0 and 0", cleaned, rt.Count(), rt.Live())
	}
}
