package reactive

import (
	"slices"
	"strings"
	"testing"
)

type uncompErr struct{ items []string }

func (uncompErr) Error() string { return "err" }

type asyncLike struct {
	Val int
	Err error
}

func TestComparableEqualRejectsStructWithInterfaceField(t *testing.T) {
	t.Parallel()
	s := State(asyncLike{Val: 1, Err: uncompErr{items: []string{"a"}}})
	// Must not panic when comparing two structs whose interface field holds an
	// uncomparable dynamic type.
	Set(s, asyncLike{Val: 1, Err: uncompErr{items: []string{"a"}}})
	if got := Peek(s); got.Val != 1 {
		t.Fatalf("got %+v, want Val=1", got)
	}
}

func TestDerivedStoreDoesNotBumpGensOrFreeWatch(t *testing.T) {
	t.Parallel()
	src := State(1)
	d := Derived(func() int { return Get(src) * 2 })
	defer d.Dispose()

	freeCalls := 0
	WatchFree(func() { freeCalls++ })
	defer WatchFree(nil)

	stopTrace := TraceWrites()
	defer stopTrace()

	st, lay, fr := StateGen(), LayoutGen(), FreeGen()
	if got := Get(d); got != 2 {
		t.Fatalf("d.Get() = %d, want 2", got)
	}
	if StateGen() != st || LayoutGen() != lay || FreeGen() != fr {
		t.Fatal("lazy Derived recomputation bumped state/layout/free generation")
	}
	if freeCalls != 0 {
		t.Fatalf("lazy Derived recomputation called WatchFree %d times", freeCalls)
	}
	if writes := stopTrace(); len(writes) != 0 {
		t.Fatalf("lazy Derived recomputation recorded %d writes in TraceWrites", len(writes))
	}
}

func TestStoreUnlockOnEqPanicAndReentrantOnFree(t *testing.T) {
	t.Parallel()
	boom := true
	s := State(1).WithEqual(func(a, b int) bool {
		if boom {
			panic("eq panic")
		}
		return a == b
	})
	if v := panicOf(func() { Set(s, 2) }); v != "eq panic" {
		t.Fatalf("panic = %v, want eq panic", v)
	}
	boom = false
	// Must not deadlock s.mu after s.eq panicked.
	var observed int
	WatchFree(func() { observed = Peek(s) })
	defer WatchFree(nil)
	Set(s, 3)
	if observed != 3 || Peek(s) != 3 {
		t.Fatalf("observed=%d val=%d, want 3", observed, Peek(s))
	}
}

func TestDerivedEvalDuringMeasureDoesNotLeakUpstreamSources(t *testing.T) {
	t.Parallel()
	store := NewStore(storeModel{title: "a"})
	sel := Select(store, func(m *storeModel) string { return m.title })
	defer sel.Dispose()

	var recorded []LayoutSource
	Measure(func(src LayoutSource, _ uint64) {
		recorded = append(recorded, src)
	}, func() {
		if got := Get(sel); got != "a" {
			t.Fatalf("sel.Get() = %q, want a", got)
		}
	})
	if len(recorded) != 1 || recorded[0] != &sel.sig {
		t.Fatalf("Measure recorded %d sources (%v), want only the Derived cell", len(recorded), recorded)
	}
}

func TestRunPassAndFlushUsersSurvivePanic(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s := State(0)
	boom := true
	var ranB, userB int
	dispose := rt.Root(func() {
		Observe(func() {
			if Get(s) > 0 && boom {
				panic("obs boom")
			}
		})
		Observe(func() {
			if Get(s) > 0 {
				ranB++
			}
		})
		Effect(func() Cleanup {
			if Get(s) > 0 && boom {
				panic("eff boom")
			}
			return nil
		})
		Effect(func() Cleanup {
			if Get(s) > 0 {
				userB++
			}
			return nil
		})
	})
	defer dispose()
	rt.FlushUsers(nil)

	Set(s, 1)
	if v := panicOf(func() { rt.Flush() }); v != "obs boom" {
		t.Fatalf("Flush panic = %v, want obs boom", v)
	}
	boom = false
	if !rt.Flush() {
		t.Fatal("Flush after recovered panic did not settle")
	}
	if ranB != 1 {
		t.Fatalf("second observer ran %d times after recovery, want 1", ranB)
	}

	boom = true
	if v := panicOf(func() { rt.FlushUsers(nil) }); v != "eff boom" {
		t.Fatalf("FlushUsers panic = %v, want eff boom", v)
	}
	boom = false
	if !rt.FlushUsers(nil) {
		t.Fatal("FlushUsers after recovered panic did not run remaining effect")
	}
	if userB != 1 {
		t.Fatalf("second user effect ran %d times after recovery, want 1", userB)
	}
}

func TestIndirectCyclicDerivedPanics(t *testing.T) {
	t.Parallel()
	gate := State(false)
	var a, b *DerivedValue[int]
	a = Derived(func() int {
		if Get(gate) {
			return Get(b) + 1
		}
		return 1
	})
	b = Derived(func() int { return Get(a) + 1 })
	defer a.Dispose()
	defer b.Dispose()

	if Get(b) != 2 {
		t.Fatalf("initial b.Get() = %d, want 2", Get(b))
	}
	Set(gate, true)
	msg, _ := panicOf(func() { Get(a) }).(string)
	if !strings.Contains(msg, "cyclic Derived") {
		t.Fatalf("indirect cyclic Derived panicked with %q, want cyclic Derived", msg)
	}
}

func TestDisposedOwnerDoesNotLeakComputations(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	var owner *Computation
	dispose := rt.Root(func() { owner = CurrentOwner() })
	dispose()

	before := rt.Count()
	ran := false
	WithOwner(owner, func() {
		Observe(func() { ran = true })
		Effect(func() Cleanup { ran = true; return nil })
		Root(func() {
			Observe(func() { ran = true })
		})
	})
	if ran {
		t.Fatal("computation attached to a disposed owner ran")
	}
	if rt.Count() != before {
		t.Fatalf("disposed owner leaked %d computations", rt.Count()-before)
	}
}

func TestResetAndDisposeCleanUpAfterCleanupPanic(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s := State(0)
	var comp *Computation
	dispose := rt.Root(func() {
		comp, _ = EffectWith(func() {
			Get(s)
			OnCleanup(func() { panic("cleanup boom") })
		})
	})
	if len(s.subs) != 1 || rt.Count() != 1 {
		t.Fatalf("before dispose: subs=%d count=%d", len(s.subs), rt.Count())
	}
	if v := panicOf(dispose); v != "cleanup boom" {
		t.Fatalf("dispose panic = %v, want cleanup boom", v)
	}
	if !comp.Disposed() || len(s.subs) != 0 || rt.Count() != 0 {
		t.Fatalf("after panicking cleanup: disposed=%v subs=%d count=%d", comp.Disposed(), len(s.subs), rt.Count())
	}
}

func TestRefreshSkipsWhenCleanupDisposesComputation(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s := State(0)
	var stop func()
	runs := 0
	var log []string
	rt.Root(func() {
		stop = Observe(func() {
			v := Get(s)
			runs++
			log = append(log, "run")
			if v == 0 {
				OnCleanup(func() {
					log = append(log, "cleanup-dispose")
					stop()
				})
			}
		})
	})
	Set(s, 1)
	rt.Flush()
	if runs != 1 || !slices.Equal(log, []string{"run", "cleanup-dispose"}) {
		t.Fatalf("runs=%d log=%v, want 1 and [run cleanup-dispose]", runs, log)
	}
}

type idOnlyUser struct {
	ID   int
	Name string
}

func (u idOnlyUser) Equal(other idOnlyUser) bool { return u.ID == other.ID }

type derefVal struct {
	ptr *int
}

func (d derefVal) Equal(other derefVal) bool { return *d.ptr == *other.ptr }

// BUG-14: First DerivedValue evaluation must store the computed value directly
// without comparing against Go's uninitialized zero value.
func TestDerivedFirstEvalSkipsZeroValueComparison(t *testing.T) {
	t.Parallel()

	// 1. Value-receiver Equal ignoring metadata field when ID == 0.
	srcUser := State(idOnlyUser{ID: 0, Name: "Alice"})
	dUser := Derived(func() idOnlyUser { return Get(srcUser) })
	defer dUser.Dispose()
	if got := Get(dUser); got.Name != "Alice" {
		t.Fatalf("unobserved first eval discarded value: got %+v, want Alice", got)
	}
	// Second eval with same ID should still be cut off by Equal.
	rt := NewRuntime()
	userRuns := 0
	disposeUser := rt.Root(func() {
		Observe(func() { _ = Get(dUser); userRuns++ })
	})
	defer disposeUser()
	Set(srcUser, idOnlyUser{ID: 0, Name: "Bob"})
	rt.Flush()
	if userRuns != 1 || Get(dUser).Name != "Alice" {
		t.Fatalf("subsequent equal eval not cut off: runs=%d val=%+v", userRuns, Get(dUser))
	}
	Set(srcUser, idOnlyUser{ID: 1, Name: "Charlie"})
	rt.Flush()
	if userRuns != 2 || Get(dUser).Name != "Charlie" {
		t.Fatalf("changed ID did not propagate: runs=%d val=%+v", userRuns, Get(dUser))
	}

	// 2. Tolerance WithEqual where first value is within tolerance of 0.
	near := func(a, b float64) bool { return a-b < 0.5 && b-a < 0.5 }
	srcF := State(0.3)
	dF := Derived(func() float64 { return Get(srcF) }).WithEqual(near)
	defer dF.Dispose()
	if got := Get(dF); got != 0.3 {
		t.Fatalf("first eval with tolerance eq = %v, want 0.3", got)
	}

	// 3. Equal dereferencing pointer field must not panic on first eval.
	x, y := 10, 10
	srcD := State(derefVal{ptr: &x})
	dD := Derived(func() derefVal { return Get(srcD) })
	defer dD.Dispose()
	if got := Get(dD); got.ptr == nil || *got.ptr != 10 {
		t.Fatalf("first eval derefVal = %+v, want 10", got)
	}
	// Observed path with panicking first eval must still skip eq on retry.
	boom := true
	dObs := Derived(func() derefVal {
		v := Get(srcD)
		if boom {
			panic("first boom")
		}
		return v
	})
	defer dObs.Dispose()
	_ = panicOf(func() { _ = Get(dObs) })
	boom = false
	var seen derefVal
	disposeObs := rt.Root(func() {
		Observe(func() { seen = Get(dObs) })
	})
	defer disposeObs()
	if seen.ptr == nil || *seen.ptr != 10 {
		t.Fatalf("observed retry after first panic = %+v, want 10", seen)
	}
	Set(srcD, derefVal{ptr: &y})
	rt.Flush()
	if got := Get(dObs); got.ptr == nil || *got.ptr != 10 {
		t.Fatalf("after equal derefVal write = %+v, want 10", got)
	}
}

// BUG-16: Unobserved DerivedValue must not track Peek or Untrack reads in m.deps.
func TestUnobservedDerivedIsolatesUntrackAndPeek(t *testing.T) {
	t.Parallel()
	a, b, c := State(1), State(10), State(100)
	computes := 0
	d := Derived(func() int {
		computes++
		return Get(a) + Peek(b) + Untrack(func() int { return Get(c) })
	})
	defer d.Dispose()

	if got := Get(d); got != 111 || computes != 1 {
		t.Fatalf("initial: got=%d computes=%d, want 111 and 1", got, computes)
	}

	// Mutating peeked/untracked sources must NOT trigger recompute.
	Set(b, 20)
	Set(c, 200)
	if got := Get(d); got != 111 || computes != 1 {
		t.Fatalf("after Peek/Untrack writes: got=%d computes=%d, want 111 and 1", got, computes)
	}

	// Same check while an outer Measure is active (measuringCount > 0 path of Peek).
	var recorded []LayoutSource
	Measure(func(src LayoutSource, _ uint64) { recorded = append(recorded, src) }, func() {
		Set(b, 30)
		if got := Get(d); got != 111 || computes != 1 {
			t.Fatalf("under Measure after Peek write: got=%d computes=%d, want 111 and 1", got, computes)
		}
	})
	if len(recorded) != 1 || recorded[0] != &d.sig {
		t.Fatalf("Measure recorded %v, want only [&d.sig]", recorded)
	}

	// Mutating tracked source a must recompute and pick up latest b and c.
	Set(a, 2)
	if got := Get(d); got != 232 || computes != 2 {
		t.Fatalf("after tracked write: got=%d computes=%d, want 232 and 2", got, computes)
	}
}

// PERF-4: Single-dep DerivedValue first evaluation uses inline depsBuf with 0 allocs.
func TestSingleDepDerivedFirstEvalZeroAllocs(t *testing.T) {
	if Debug {
		t.Skip("ggui_debug allocates origin metadata")
	}
	a := State(7)
	single := Derived(func() int { return Get(a) * 2 })
	defer single.Dispose()
	if allocs := testing.AllocsPerRun(1, func() { _ = Get(single) }); allocs != 0 {
		t.Fatalf("single-dep Derived first Get allocated %v times, want 0", allocs)
	}
	if len(single.deps) != 1 || &single.deps[0] != &single.depsBuf[0] {
		t.Fatalf("single-dep Derived did not use inline depsBuf: len=%d", len(single.deps))
	}
}

type sneakyEffectLoop struct {
	other *StateValue[int]
	calls int
}

func (l *sneakyEffectLoop) EffectRan() {
	l.calls++
	_ = Get(l.other)
	_ = Untrack(func() int { return Get(l.other) })
}

// BUG-20: runEffect must clear/restore layoutMeasuring and call EffectRan
// untracked before installing e as sc.listener (never underflowing listenerCount).
func TestRunEffectLayoutMeasuringAndEffectRanOrdering(t *testing.T) {
	rt := NewRuntime()
	trigger := State(0)
	other := State(10)
	loop := &sneakyEffectLoop{other: other}

	runs := 0
	dispose := rt.Root(func() {
		CurrentOwner().SetLoop(loop)
		Observe(func() {
			runs++
			_ = Get(trigger)
		})
	})
	defer dispose()

	if loop.calls != 1 || runs != 1 {
		t.Fatalf("initial: loop.calls=%d runs=%d, want 1 and 1", loop.calls, runs)
	}
	if got := listenerCount.Load(); got != 0 {
		t.Fatalf("listenerCount after initial Observe = %d, want 0", got)
	}

	// Writing `other` read inside EffectRan must NOT re-run the Observe.
	Set(other, 20)
	rt.Flush()
	if runs != 1 {
		t.Fatalf("EffectRan read spuriously subscribed Observe: runs=%d, want 1", runs)
	}

	// Refreshing a Derived inside MeasureLayout must not leak layoutMeasuring.
	d := Derived(func() int {
		RecordLayout(other, 99) // must NOT be recorded by outer MeasureLayout
		return Get(trigger) + 1
	})
	defer d.Dispose()
	var layoutRecorded []LayoutSource
	MeasureLayout(func(src LayoutSource, _ uint64) {
		layoutRecorded = append(layoutRecorded, src)
	}, func() {
		_ = Get(d)
		RecordLayout(trigger, 1)
	})
	if len(layoutRecorded) != 2 || layoutRecorded[0] != &d.sig || layoutRecorded[1] != trigger {
		t.Fatalf("MeasureLayout recorded %v, want [&d.sig, trigger]", layoutRecorded)
	}
	if layoutMeasuringCount.Load() != 0 || measuringCount.Load() != 0 || listenerCount.Load() != 0 {
		t.Fatalf("counts leaked: layoutMeasuring=%d measuring=%d listener=%d",
			layoutMeasuringCount.Load(), measuringCount.Load(), listenerCount.Load())
	}
}

// BUG-21: Nested Runtime.Flush must settle computations sitting in outer
// runPass's local pass/later slices rather than falsely returning true.
func TestNestedFlushSettlesOuterPassAndLater(t *testing.T) {
	t.Parallel()

	// Case 1: obs2 sits in outer pass[1:] when obs1 calls nested Flush.
	rt := NewRuntime()
	s := State(0)
	obs2Runs := 0
	var nestedSettled bool
	var obs2DuringNested int
	dispose := rt.Root(func() {
		Observe(func() {
			if Get(s) == 1 {
				nestedSettled = rt.Flush()
				obs2DuringNested = obs2Runs
			}
		})
		Observe(func() {
			if Get(s) == 1 {
				obs2Runs++
			}
		})
	})
	defer dispose()
	Set(s, 1)
	if !rt.Flush() {
		t.Fatal("outer Flush did not settle")
	}
	if !nestedSettled || obs2DuringNested != 1 || obs2Runs != 1 {
		t.Fatalf("nested Flush missed outer pass: settled=%v during=%d total=%d",
			nestedSettled, obs2DuringNested, obs2Runs)
	}

	// Case 2: obs0 sits in outer `later` when obs2 calls nested Flush.
	rt2 := NewRuntime()
	s0, s1 := State(0), State(0)
	obs0Val := 0
	var obs0AfterNested int
	dispose2 := rt2.Root(func() {
		Observe(func() { obs0Val = Get(s0) })
		Observe(func() {
			if v := Get(s1); v > 0 {
				Set(s0, v*10)
			}
		})
		Observe(func() {
			if Get(s1) > 0 {
				if !rt2.Flush() {
					t.Error("nested Flush with outer later did not settle")
				}
				obs0AfterNested = obs0Val
			}
		})
	})
	defer dispose2()
	Set(s1, 3)
	if !rt2.Flush() {
		t.Fatal("outer Flush 2 did not settle")
	}
	if obs0AfterNested != 30 || obs0Val != 30 {
		t.Fatalf("nested Flush missed outer later: afterNested=%d final=%d, want 30",
			obs0AfterNested, obs0Val)
	}

	// Case 3: nested Flush re-dirties actively-running outer obs1 -> nested returns false,
	// outer Flush then re-runs obs1 and settles.
	rt3 := NewRuntime()
	a, b := State(0), State(0)
	obs1Runs := 0
	var selfNestedSettled bool
	dispose3 := rt3.Root(func() {
		Observe(func() {
			obs1Runs++
			v := Get(a)
			if v == 1 {
				Set(b, 1)
				selfNestedSettled = rt3.Flush()
			}
		})
		Observe(func() {
			if Get(b) == 1 {
				Set(a, 2)
			}
		})
	})
	defer dispose3()
	obs1Runs = 0
	Set(a, 1)
	if !rt3.Flush() {
		t.Fatal("outer Flush 3 did not settle")
	}
	if selfNestedSettled {
		t.Fatal("nested Flush returned true while actively running outer observer was re-dirtied")
	}
	if obs1Runs != 2 {
		t.Fatalf("obs1 ran %d times, want 2 (initial + re-run after self-dirty)", obs1Runs)
	}
}

// BUG-22: flushUsers must not clear flagQueued up front so an earlier user effect
// updating a later queued user effect does not duplicate it into userQueue.
func TestFlushUsersDoesNotLeaveCleanEffectInQueue(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s1, s2 := State(0), State(0)
	d := Derived(func() bool { return Get(s1) > 0 })
	defer d.Dispose()

	eff2Seen := 0
	eff2Runs := 0
	dispose := rt.Root(func() {
		Effect(func() Cleanup {
			if v := Get(s1); v == 1 {
				Set(s2, 42)
			}
			return nil
		})
		Effect(func() Cleanup {
			_ = Get(d)
			eff2Seen = Get(s2)
			eff2Runs++
			return nil
		})
	})
	defer dispose()
	rt.FlushUsers(nil)
	eff2Runs = 0

	Set(s1, 1)
	if !rt.FlushUsers(nil) {
		t.Fatal("FlushUsers did not run")
	}
	if eff2Runs != 1 || eff2Seen != 42 {
		t.Fatalf("eff2 runs=%d seen=%d, want 1 and 42", eff2Runs, eff2Seen)
	}
	if rt.effects.userPending || len(rt.effects.userQueue) != 0 {
		t.Fatalf("stale userQueue after flush: userPending=%v len=%d",
			rt.effects.userPending, len(rt.effects.userQueue))
	}
	if rt.FlushUsers(nil) {
		t.Fatal("second FlushUsers unexpectedly ran")
	}
}

// BUG-29: Panicking onDisconnect during clearSources, reset, or trimSources must
// still unsubscribe all remaining upstream sources.
func TestDisconnectPanicUnsubscribesRemainingSources(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	// 1. reset / dispose
	s1, s2 := State(1), State(2)
	d1 := Derived(func() int { return Get(s1) })
	d2 := Derived(func() int { return Get(s2) })
	defer d1.Dispose()
	defer d2.Dispose()
	SetOnDisconnect(d1, func() { panic("d1 disconnect") })

	dispose := rt.Root(func() {
		Observe(func() { _ = Get(d1) + Get(d2) })
	})
	if v := panicOf(dispose); v != "d1 disconnect" {
		t.Fatalf("dispose panic = %v, want d1 disconnect", v)
	}
	if d1.connected || d2.connected || stateSubCount(s1) != 0 || stateSubCount(s2) != 0 {
		t.Fatalf("reset leaked subs: d1=%v d2=%v s1=%d s2=%d",
			d1.connected, d2.connected, stateSubCount(s1), stateSubCount(s2))
	}

	// 2. clearSources (via outer Derived disconnect)
	s3, s4 := State(3), State(4)
	d3 := Derived(func() int { return Get(s3) })
	d4 := Derived(func() int { return Get(s4) })
	outer := Derived(func() int { return Get(d3) + Get(d4) })
	defer outer.Dispose()
	defer d4.Dispose()
	defer d3.Dispose()
	SetOnDisconnect(d3, func() { panic("d3 disconnect") })

	dispose2 := rt.Root(func() {
		Observe(func() { _ = Get(outer) })
	})
	if v := panicOf(dispose2); v != "d3 disconnect" {
		t.Fatalf("clearSources panic = %v, want d3 disconnect", v)
	}
	if outer.connected || d3.connected || d4.connected || stateSubCount(s3) != 0 || stateSubCount(s4) != 0 || len(outer.eff.sources) != 0 {
		t.Fatalf("clearSources leaked: outer=%v d3=%v d4=%v s3=%d s4=%d sources=%d",
			outer.connected, d3.connected, d4.connected, stateSubCount(s3), stateSubCount(s4), len(outer.eff.sources))
	}

	// 3. trimSources (branch switch drops two memos where first panics on disconnect)
	gate := State(true)
	s5, s6 := State(5), State(6)
	d5 := Derived(func() int { return Get(s5) })
	d6 := Derived(func() int { return Get(s6) })
	defer d5.Dispose()
	defer d6.Dispose()
	SetOnDisconnect(d5, func() { panic("d5 disconnect") })

	dispose3 := rt.Root(func() {
		Observe(func() {
			if Get(gate) {
				_ = Get(d5) + Get(d6)
			}
		})
	})
	defer dispose3()
	Set(gate, false)
	if v := panicOf(func() { rt.Flush() }); v != "d5 disconnect" {
		t.Fatalf("trimSources panic = %v, want d5 disconnect", v)
	}
	if d5.connected || d6.connected || stateSubCount(s5) != 0 || stateSubCount(s6) != 0 {
		t.Fatalf("trimSources leaked: d5=%v d6=%v s5=%d s6=%d",
			d5.connected, d6.connected, stateSubCount(s5), stateSubCount(s6))
	}
}

// DerivedValue.IsClean reports clean/up-to-date state accurately for unobserved,
// connected, listener-attaching, stale, and disposed states.
func TestDerivedIsClean(t *testing.T) {
	var nilD *DerivedValue[int]
	if nilD.IsClean() {
		t.Fatal("nil DerivedValue reported IsClean=true")
	}

	s, other := State(1), State(0)
	var selfClean bool
	var d *DerivedValue[int]
	d = Derived(func() int {
		selfClean = d.IsClean()
		return Get(s) * 2
	})
	defer d.Dispose()

	if d.IsClean() {
		t.Fatal("uncomputed Derived reported IsClean=true")
	}
	if Get(d) != 2 || selfClean {
		t.Fatalf("first Get failed or IsClean=true during compute: selfClean=%v", selfClean)
	}
	if !d.IsClean() {
		t.Fatal("clean unobserved Derived reported IsClean=false")
	}

	// Unrelated write advances genSeq -> unobserved Derived is no longer fast-clean.
	Set(other, 1)
	if d.IsClean() {
		t.Fatal("unobserved Derived reported IsClean=true after genSeq advanced")
	}
	_ = Get(d)
	if !d.IsClean() {
		t.Fatal("re-checked unobserved Derived reported IsClean=false")
	}

	// Inside a reactive listener, an unobserved Derived must return IsClean=false
	// because reading it will re-run fn to attach subscriptions.
	rt := NewRuntime()
	var cleanBeforeAttach, cleanAfterAttach bool
	dispose := rt.Root(func() {
		Observe(func() {
			cleanBeforeAttach = d.IsClean()
			_ = Get(d)
			cleanAfterAttach = d.IsClean()
		})
	})
	if cleanBeforeAttach || !cleanAfterAttach || !d.IsClean() {
		t.Fatalf("attach transition: before=%v after=%v outside=%v, want false/true/true",
			cleanBeforeAttach, cleanAfterAttach, d.IsClean())
	}

	// Connected Derived stays clean across unrelated writes!
	Set(other, 2)
	if !d.IsClean() {
		t.Fatal("connected Derived reported IsClean=false after unrelated write")
	}
	// Dirtying its upstream flips IsClean to false until flushed.
	Set(s, 3)
	if d.IsClean() {
		t.Fatal("dirty connected Derived reported IsClean=true")
	}
	rt.Flush()
	if !d.IsClean() {
		t.Fatal("flushed connected Derived reported IsClean=false")
	}

	dispose()
	d.Dispose()
	if d.IsClean() {
		t.Fatal("disposed Derived reported IsClean=true")
	}
}

// PERF-4: StateValue clears subIndex when empty and Set fan-out with sc == nil allocates 0.
func TestStateSubIndexClearedAndZeroAllocFanOut(t *testing.T) {
	rt := NewRuntime()
	s := State(0)
	dispose := rt.Root(func() {
		for range 32 {
			Observe(func() { _ = Get(s) })
		}
	})
	if s.subIndex == nil {
		t.Fatal("expected subIndex to be built for 32 subscribers")
	}
	rt.Flush()

	if !Debug {
		i := 1
		if allocs := testing.AllocsPerRun(50, func() {
			i++
			Set(s, i)
			rt.Flush()
		}); allocs != 0 {
			t.Fatalf("Set+Flush fan-out (32 subs, sc==nil) allocated %v times, want 0", allocs)
		}
	}

	dispose()
	if len(s.subs) != 0 || s.subIndex != nil {
		t.Fatalf("after unsubscribing all: len(subs)=%d subIndex!=nil=%v, want 0 and nil",
			len(s.subs), s.subIndex != nil)
	}
}
