package reactive

import (
	"sync"
	"testing"
)

// A recorder sees Get calls even inside Untrack, and a nested Measure
// sees only its own and then hands the outer recorder back.
func TestMeasureRecordsReadsAndNests(t *testing.T) {
	t.Parallel()
	a, b := State(1), State(2)
	var outer, inner []LayoutSource
	if Recording() || Recorder() != nil {
		t.Fatal("a recorder is installed before any Measure")
	}
	Record(a, 0) // with no recorder: nothing to report to
	Measure(func(src LayoutSource, _ uint64) { outer = append(outer, src) }, func() {
		if !Recording() || Recorder() == nil {
			t.Error("Measure did not install its recorder")
		}
		Get(a)
		Measure(func(src LayoutSource, _ uint64) { inner = append(inner, src) }, func() {
			Untrack(func() int { return Get(b) })
		})
		Record(b, 7)
	})
	if Recording() {
		t.Fatal("the recorder outlived Measure")
	}
	if len(outer) != 2 || outer[0] != a || outer[1] != b {
		t.Fatalf("the outer layout recorded %v, want a then b", outer)
	}
	if len(inner) != 1 || inner[0] != b {
		t.Fatalf("the inner layout recorded %v, want the untracked read of b", inner)
	}
}

func TestMeasureRestoresTheRecorderAfterAPanic(t *testing.T) {
	t.Parallel()
	panicOf(func() {
		Measure(func(LayoutSource, uint64) {}, func() { panic("layout failed") })
	})
	if Recording() {
		t.Fatal("a panicking layout left its recorder installed")
	}
}

func TestStateVersionAdvancesOnlyOnChange(t *testing.T) {
	t.Parallel()
	s := State("x")
	v := s.LayoutVersion()
	Set(s, "x")
	if s.LayoutVersion() != v {
		t.Fatal("an equal write advanced the layout version")
	}
	Set(s, "y")
	if s.LayoutVersion() != v+1 {
		t.Fatalf("a write moved the version from %d to %d, want one step", v, s.LayoutVersion())
	}
}

func TestLayoutDepthNests(t *testing.T) {
	t.Parallel()
	if InLayout() {
		t.Fatal("in layout before entering it")
	}
	outer := EnterLayout()
	inner := EnterLayout()
	inner()
	if !InLayout() {
		t.Fatal("leaving the inner layout left the outer one too")
	}
	outer()
	if InLayout() {
		t.Fatal("still in layout after leaving both")
	}
}

// Layout and state generations are the running goroutine's: a write or a
// layout request made on another goroutine moves neither.
func TestGenerationsBelongToTheirGoroutine(t *testing.T) {
	t.Parallel()
	state, layout := StateGen(), LayoutGen()
	RequestLayout()
	if LayoutGen() == layout || StateGen() != state {
		t.Fatal("RequestLayout must advance the layout generation and only that")
	}
	layout = LayoutGen()
	done := make(chan struct{})
	go func() {
		Set(State(0), 1)
		RequestLayout()
		close(done)
	}()
	<-done
	if LayoutGen() != layout || StateGen() != state {
		t.Fatal("another goroutine's write moved this goroutine's generations")
	}
}

func TestRunningLoopIsRememberedUntilCleared(t *testing.T) {
	t.Parallel()
	a, b := new(int), new(int)
	if RunningLoop() != nil {
		t.Fatal("a fresh goroutine has a running loop")
	}
	SetRunningLoop(a)
	ClearRunningLoop(b)
	if RunningLoop() != a {
		t.Fatal("clearing another loop forgot the running one")
	}
	done := make(chan any)
	go func() { done <- RunningLoop() }()
	if <-done != nil {
		t.Fatal("the running loop leaked to another goroutine")
	}
	ClearRunningLoop(a)
	if RunningLoop() != nil {
		t.Fatal("ClearRunningLoop kept the loop")
	}
}

func TestZeroGoidNoScopeLeakAcrossShortLivedGoroutines(t *testing.T) {
	// Not t.Parallel: asserts ActiveScopeCount() == 0 globally after all
	// short-lived goroutines exit.
	if got := ActiveScopeCount(); got != 0 {
		t.Fatalf("initial ActiveScopeCount() = %d, want 0", got)
	}
	const workers = 200
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			rt := NewRuntime()
			s := State(0)
			d := Derived(func() int { return Get(s) * 2 })
			Set(s, 1)
			_ = Get(d)
			dispose := rt.Root(func() {
				var seen int
				Observe(func() { seen = Get(d) })
				Set(s, 2)
				rt.Flush()
				if seen != 4 {
					panic("unexpected derived value")
				}
			})
			Measure(func(LayoutSource, uint64) {}, func() {
				_ = Get(s)
			})
			leave := EnterLayout()
			_ = InLayout()
			leave()
			RequestLayout()
			dispose()
		}()
	}
	wg.Wait()
	if got := ActiveScopeCount(); got != 0 {
		t.Fatalf("ActiveScopeCount() after %d short-lived goroutines = %d, want 0", workers, got)
	}
}

func TestGoroutineIDZeroAllocs(t *testing.T) {
	id := GoroutineID()
	if id <= 0 {
		t.Fatalf("GoroutineID() = %d, want > 0", id)
	}
	if allocs := testing.AllocsPerRun(50, func() { _ = GoroutineID() }); allocs != 0 {
		t.Fatalf("GoroutineID() allocated %v times, want 0", allocs)
	}
}

// A peek is a read a recorder hears of, in layout and in paint, but not one
// the running computation subscribes to.
func TestPeekMeasurement(t *testing.T) {
	t.Parallel()
	for name, measure := range map[string]func(func(LayoutSource, uint64), func()){"paint": Measure, "layout": MeasureLayout} {
		s, reads, runs := State(1), 0, 0
		rt := NewRuntime()
		dispose := rt.Root(func() {
			Observe(func() {
				runs++
				measure(func(src LayoutSource, _ uint64) {
					if src != LayoutSource(s) {
						t.Errorf("%s: recorded %v, want the peeked state", name, src)
					}
					reads++
				}, func() {
					if Peek(s) != runs {
						t.Errorf("%s: wrong snapshot", name)
					}
				})
			})
		})
		if reads != 1 {
			t.Errorf("%s: Peek recorded %d reads, want 1", name, reads)
		}
		Set(s, 2)
		rt.Flush()
		if runs != 1 {
			t.Errorf("%s: Peek subscribed the computation around it", name)
		}
		dispose()
	}
}

func TestPeekAllocatesNothing(t *testing.T) {
	s := State(1)
	if n := testing.AllocsPerRun(100, func() { Peek(s) }); n != 0 {
		t.Errorf("Peek allocates %v times", n)
	}
	Measure(func(LayoutSource, uint64) {}, func() {
		if n := testing.AllocsPerRun(100, func() { Peek(s) }); n != 0 {
			t.Errorf("Peek under a recorder allocates %v times", n)
		}
	})
}

func TestLayoutRecorderIsolation(t *testing.T) {
	t.Parallel()
	s := State(1)
	layout, paint := 0, 0
	MeasureLayout(func(LayoutSource, uint64) { layout++ }, func() {
		RecordLayout(s, 0)
		Measure(func(LayoutSource, uint64) { paint++ }, func() {
			RecordLayout(s, 0)
			Get(s)
		})
		RecordLayout(s, 0)
	})
	if layout != 2 || paint != 1 {
		t.Fatalf("got %d layout and %d paint reads", layout, paint)
	}
}
