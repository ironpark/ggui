package reactive

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// panicOf runs fn and returns what it panicked with, or nil.
func panicOf(fn func()) (v any) {
	defer func() { v = recover() }()
	fn()
	return nil
}

func TestDerivedIsLazyAndMemoized(t *testing.T) {
	t.Parallel()
	n := State(2)
	runs := 0
	d := Derived(func() int { runs++; return Get(n) * 10 })
	defer d.Dispose()
	if runs != 0 {
		t.Fatal("Derived ran before anyone read it")
	}
	if first, second := Get(d), Get(d); first != 20 || second != 20 || runs != 1 {
		t.Fatalf("two reads ran fn %d times, want 1", runs)
	}
	Set(n, 3)
	if runs != 1 {
		t.Fatal("a write recomputed an unread Derived eagerly")
	}
	if Get(d) != 30 || runs != 2 {
		t.Fatalf("the read after a write gave %d with %d runs, want 30 and 2", Get(d), runs)
	}
	if !d.eff.Derived() {
		t.Fatal("a memo's computation does not report Derived")
	}
}

// A memo whose result did not change stops the change there: its readers
// are checked, found current, and left alone.
func TestDerivedCutsOffUnchangedResults(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	n := State(1)
	parity := Map(n, func(v int) bool { return v%2 == 0 })
	defer parity.Dispose()
	runs := counter(t, rt, parity)
	Set(n, 3)
	rt.Flush()
	if *runs != 0 {
		t.Fatalf("an unchanged parity ran its reader %d times", *runs)
	}
	Set(n, 4)
	rt.Flush()
	if *runs != 1 {
		t.Fatalf("a changed parity ran its reader %d times, want 1", *runs)
	}

	always := Map(n, func(v int) bool { return true }).WithEqual(nil)
	defer always.Dispose()
	alwaysRuns := counter(t, rt, always)
	Set(n, 5)
	rt.Flush()
	if *alwaysRuns != 1 {
		t.Fatalf("a memo with no equality ran its reader %d times on an equal result, want 1", *alwaysRuns)
	}
}

// Diamond: two memos of one state feed one effect. The effect runs once
// per write and never sees one side updated and the other not.
func TestDiamondRunsTheReaderOnceWithConsistentInputs(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	a := State(1)
	double := a.Map(func(v int) int { return v * 2 })
	next := a.Map(func(v int) int { return v + 1 })
	sum := Combine(double, next, func(x, y int) string { return fmt.Sprint(x, "+", y) })
	chain := sum.Map(strings.ToUpper)
	var seen []string
	dispose := rt.Root(func() {
		Observe(func() { seen = append(seen, Get(chain)+"|"+fmt.Sprint(Get(double), Get(next))) })
	})
	t.Cleanup(dispose)
	for _, d := range []interface{ Dispose() }{double, next, sum, chain} {
		t.Cleanup(d.Dispose)
	}
	Set(a, 5)
	rt.Flush()
	if want := []string{"2+2|2 2", "10+6|10 6"}; !slices.Equal(seen, want) {
		t.Fatalf("the reader saw %q, want %q", seen, want)
	}
}

func TestDisposedDerivedKeepsItsLastValue(t *testing.T) {
	t.Parallel()
	n := State(1)
	d := n.Map(func(v int) int { return v + 100 })
	if Get(d) != 101 {
		t.Fatalf("Get = %d, want 101", Get(d))
	}
	d.Dispose()
	d.Dispose() // a second Dispose is harmless
	Set(n, 2)
	if Get(d) != 101 {
		t.Fatalf("a disposed Derived read %d, want its last value 101", Get(d))
	}
	if !d.eff.Disposed() {
		t.Fatal("the memo's computation does not report Disposed")
	}
}

func TestStateWriteInsideDerivedPanics(t *testing.T) {
	t.Parallel()
	other := State(0)
	d := Derived(func() int { Set(other, 1); return 0 })
	defer d.Dispose()
	msg, _ := panicOf(func() { Get(d) }).(string)
	if !strings.Contains(msg, "inside Derived") {
		t.Fatalf("a write inside Derived panicked with %q, want a message naming Derived", msg)
	}
	// The panic unwound the depth count: writes outside Derived still work.
	Set(other, 2)
	if Peek(other) != 2 {
		t.Fatal("a write after the panic did not land")
	}
}

func TestCyclicDerivedPanics(t *testing.T) {
	t.Parallel()
	var d *DerivedValue[int]
	d = Derived(func() int { return Get(d) + 1 })
	defer d.Dispose()
	msg, _ := panicOf(func() { Get(d) }).(string)
	if !strings.Contains(msg, "cyclic") {
		t.Fatalf("a Derived reading itself panicked with %q, want a cyclic Derived panic", msg)
	}
	if d.eff.isRunning() {
		t.Fatal("the memo is still marked running after its panic")
	}
}

// A memo read by a layout reports its version, and asking the version
// settles the memo first, so a layout sees a change it has not yet read.
func TestDerivedLayoutVersionSettlesTheMemo(t *testing.T) {
	t.Parallel()
	n := State(1)
	parity := Map(n, func(v int) int { return v % 2 })
	defer parity.Dispose()
	var src LayoutSource
	Measure(func(s LayoutSource, _ uint64) { src = s }, func() { Get(parity) })
	if src == nil {
		t.Fatal("reading a memo in layout recorded nothing")
	}
	v := src.LayoutVersion()
	Set(n, 3)
	if src.LayoutVersion() != v {
		t.Fatal("an unchanged memo advanced its layout version")
	}
	Set(n, 4)
	if src.LayoutVersion() == v {
		t.Fatal("a changed memo kept its layout version")
	}
}

func TestDetachedDerivedRetriesAfterPanic(t *testing.T) {
	s := State(1)
	fail := false
	d := Derived(func() int {
		if fail {
			panic("retry")
		}
		return Get(s)
	})
	if Get(d) != 1 {
		t.Fatal("initial read")
	}
	Set(s, 2)
	fail = true
	if panicOf(func() { Get(d) }) != "retry" {
		t.Fatal("expected failed recomputation")
	}
	fail = false
	if Get(d) != 2 {
		t.Fatal("partial dependency list hid a stale value")
	}
}

// checkedSource is an input that counts how often its version is asked for.
type checkedSource struct {
	*StateValue[int]
	checks int
}

func (s *checkedSource) LayoutVersion() uint64 {
	s.checks++
	return s.StateValue.LayoutVersion()
}

func (s *checkedSource) read() int {
	v := Untrack(func() int { return s.val })
	Record(s, s.version)
	return v
}

// ladder is a chain of n diamonds over in: two memos each read the memo
// before, and a third reads both, so 2^n paths lead from the last to in.
func ladder(n int, in func() int) *DerivedValue[int] {
	last := Derived(in)
	for range n {
		p := last
		l, r := Derived(func() int { return Get(p) + 1 }), Derived(func() int { return Get(p) + 2 })
		last = Derived(func() int { return max(Get(l), Get(r)) })
	}
	return last
}

// An unobserved memo has no subscription to tell it of a write, so a read
// asks its inputs. It asks each once after a write, whatever the number of
// paths to it, and none when nothing was written since. No t.Parallel: a
// write any test makes has the memos ask again.
func TestUnobservedDerivedAsksItsInputsOnceAWrite(t *testing.T) {
	src := &checkedSource{StateValue: State(1)}
	other := State(0)
	last := ladder(12, src.read)
	first := Get(last)

	src.checks = 0
	for range 3 {
		Get(last)
	}
	if src.checks != 0 {
		t.Errorf("reads with nothing written asked the input %d times, want 0", src.checks)
	}
	Set(other, 1)
	Get(last)
	if src.checks != 1 {
		t.Errorf("the read after an unrelated write asked the input %d times, want 1", src.checks)
	}
	Set(src.StateValue, 11)
	if got := Get(last); got != first+10 {
		t.Errorf("after its input rose by 10 the memo reads %d, want %d", got, first+10)
	}
}

// A memo read on its own, then through a subscriber, then on its own again
// is up to date each time, for writes made in either state, by whatever
// kind of source, and for one that failed to compute.
func TestDerivedStaysFreshAcrossDetachment(t *testing.T) {
	type form struct{ n int }
	base := State(form{1})
	field := base.Field(func(f *form) *int { return &f.n })
	store := NewStore(form{1})
	part := Select(store, func(f *form) int { return f.n })
	fail := false
	sum := Derived(func() int {
		if fail {
			panic("failed")
		}
		return 100*Get(field) + Get(part)
	})
	last := ladder(3, func() int { return Get(sum) })
	offset := Get(last) - Get(sum)
	want := 101
	check := func(when string) {
		t.Helper()
		if got := Get(last) - offset; got != want {
			t.Fatalf("%s: read %d, want %d", when, got, want)
		}
	}
	rt := NewRuntime()
	for i := 2; i < 6; i++ {
		Set(field, i)
		want = 100*i + i - 1
		check("a write through a field, unobserved")
		seen := 0
		dispose := rt.Root(func() { Observe(func() { seen = Get(last) - offset }) })
		if seen != want {
			t.Fatalf("a new subscriber read %d, want %d", seen, want)
		}
		Edit(store, func(f *form) { f.n = i })
		want = 101 * i
		check("an edit to a store, observed")
		rt.Flush()
		dispose()
		check("detached")

		fail = true
		Set(base, form{0})
		func() {
			defer func() { recover() }()
			Get(last)
			t.Fatal("the failing memo read as if it had not failed")
		}()
		fail = false
		want = i
		check("after a failure, with nothing written since")
	}
}

// Goroutines may read a settled memo at once, as windows and parallel
// probes do one that a package holds; run with -race.
func TestSettledDerivedReadsFromSeveralGoroutines(t *testing.T) {
	s, other := State(1), State(0)
	last := ladder(4, func() int { return Get(s) })
	want := Get(last)
	Set(other, 1) // the readers find the memos in need of a check
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				if got := Get(last); got != want {
					t.Errorf("read %d, want %d", got, want)
				}
			}
		})
	}
	wg.Wait()
}
