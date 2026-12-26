package reactive

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

func stateSubCount[T any](s *StateValue[T]) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.subs)
}

func TestDerivedUnobservedDetachmentAndLazyRecompute(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s := State(10)
	computes := 0
	d := Derived(func() int {
		computes++
		return Get(s) * 3
	})
	defer d.Dispose()

	// Newly created Derived is lazy and holds no upstream subscriptions.
	if computes != 0 {
		t.Fatalf("new Derived computed %d times, want 0", computes)
	}
	if got := stateSubCount(s); got != 0 {
		t.Fatalf("unobserved Derived attached %d subs to upstream State, want 0", got)
	}
	if d.connected {
		t.Fatal("new Derived is marked connected before any subscriber")
	}

	// Unobserved read computes lazily without subscribing to upstream State.
	if got := Get(d); got != 30 {
		t.Fatalf("first unobserved d.Get() = %d, want 30", got)
	}
	if computes != 1 {
		t.Fatalf("after first unobserved read, computes = %d, want 1", computes)
	}
	if got := stateSubCount(s); got != 0 {
		t.Fatalf("after unobserved read, upstream State subs = %d, want 0", got)
	}
	if d.connected {
		t.Fatal("unobserved read left Derived connected")
	}

	// Repeated unobserved read with unchanged upstream is memoized.
	if got := Get(d); got != 30 || computes != 1 {
		t.Fatalf("memoized unobserved read got=%d computes=%d, want 30 and 1", got, computes)
	}

	// Upstream writes while unobserved must not recompute during Flush.
	Set(s, 20)
	Set(s, 25)
	if !rt.Flush() {
		t.Fatal("Flush did not settle")
	}
	if computes != 1 {
		t.Fatalf("writes while unobserved triggered recompute: computes = %d, want 1", computes)
	}
	if got := stateSubCount(s); got != 0 {
		t.Fatalf("upstream State subs after writes = %d, want 0", got)
	}

	// Reading unobserved after upstream writes lazily recomputes fresh value.
	if got := Get(d); got != 75 {
		t.Fatalf("lazy unobserved d.Get() = %d, want 75", got)
	}
	if computes != 2 {
		t.Fatalf("after lazy recompute, computes = %d, want 2", computes)
	}
	if got := stateSubCount(s); got != 0 || d.connected {
		t.Fatalf("after lazy recompute: subs=%d connected=%v, want 0 and false", got, d.connected)
	}
}

func TestDerivedAttachDetachLifecycleAcrossSubscribers(t *testing.T) {
	t.Parallel()

	type subKind struct {
		name string
		wire func(rt *Runtime, d *DerivedValue[int], seen *[]int) (dispose func(), flush func())
	}

	kinds := []subKind{
		{
			name: "Observe",
			wire: func(rt *Runtime, d *DerivedValue[int], seen *[]int) (func(), func()) {
				dispose := rt.Root(func() {
					Observe(func() {
						*seen = append(*seen, Get(d))
					})
				})
				return dispose, func() {
					if !rt.Flush() {
						t.Fatal("Flush did not settle")
					}
				}
			},
		},
		{
			name: "Effect",
			wire: func(rt *Runtime, d *DerivedValue[int], seen *[]int) (func(), func()) {
				dispose := rt.Root(func() {
					Effect(func() Cleanup {
						*seen = append(*seen, Get(d))
						return nil
					})
				})
				return dispose, func() {
					if !rt.Flush() {
						t.Fatal("Flush did not settle")
					}
					rt.FlushUsers(nil)
				}
			},
		},
		{
			name: "Watch",
			wire: func(rt *Runtime, d *DerivedValue[int], seen *[]int) (func(), func()) {
				dispose := rt.Root(func() {
					Watch(d, func(v int) {
						*seen = append(*seen, v)
					})
				})
				return dispose, func() {
					if !rt.Flush() {
						t.Fatal("Flush did not settle")
					}
					rt.FlushUsers(nil)
				}
			},
		},
	}

	for _, kind := range kinds {
		t.Run(kind.name, func(t *testing.T) {
			t.Parallel()
			rt := NewRuntime()
			s := State(1)
			computes := 0
			d := Derived(func() int {
				computes++
				return Get(s) * 10
			})
			defer d.Dispose()

			var seen []int
			dispose, flush := kind.wire(rt, d, &seen)
			flush()

			if !slices.Equal(seen, []int{10}) {
				t.Fatalf("initial seen = %v, want [10]", seen)
			}
			if got := stateSubCount(s); got != 1 || !d.connected {
				t.Fatalf("while subscribed: subs=%d connected=%v, want 1 and true", got, d.connected)
			}

			Set(s, 2)
			flush()
			if !slices.Equal(seen, []int{10, 20}) {
				t.Fatalf("after update, seen = %v, want [10 20]", seen)
			}

			// Dispose subscriber: upstream State must drop back to 0 subscribers.
			dispose()
			if rt.Count() != 0 {
				t.Fatalf("after dispose, rt.Count() = %d, want 0", rt.Count())
			}
			if got := stateSubCount(s); got != 0 {
				t.Fatalf("after dispose, upstream State subs = %d, want 0", got)
			}
			if d.connected || stateSubCount(&d.sig) != 0 {
				t.Fatalf("after dispose, Derived still attached: connected=%v cellSubs=%d", d.connected, stateSubCount(&d.sig))
			}

			// Writes while detached must not recompute Derived or run disposed subscriber.
			beforeComputes := computes
			Set(s, 3)
			Set(s, 4)
			flush()
			if computes != beforeComputes {
				t.Fatalf("detached Derived recomputed during Flush: before=%d after=%d", beforeComputes, computes)
			}
			if len(seen) != 2 {
				t.Fatalf("disposed subscriber ran again: seen = %v", seen)
			}

			// Unobserved read lazily returns the latest value without attaching.
			if got := Get(d); got != 40 {
				t.Fatalf("unobserved d.Get() after detach = %d, want 40", got)
			}
			if got := stateSubCount(s); got != 0 || d.connected {
				t.Fatalf("unobserved read re-attached Derived: subs=%d connected=%v", got, d.connected)
			}

			// Re-attach a new subscriber after another unobserved write.
			Set(s, 5)
			var seen2 []int
			dispose2, flush2 := kind.wire(rt, d, &seen2)
			flush2()
			if !slices.Equal(seen2, []int{50}) {
				t.Fatalf("re-attached subscriber saw %v, want [50]", seen2)
			}
			if got := stateSubCount(s); got != 1 || !d.connected {
				t.Fatalf("after re-attach: subs=%d connected=%v, want 1 and true", got, d.connected)
			}

			Set(s, 6)
			flush2()
			if !slices.Equal(seen2, []int{50, 60}) {
				t.Fatalf("after update on re-attached subscriber, seen2 = %v, want [50 60]", seen2)
			}

			dispose2()
			if got := stateSubCount(s); got != 0 || d.connected {
				t.Fatalf("after second dispose: subs=%d connected=%v, want 0 and false", got, d.connected)
			}
		})
	}
}

func TestDerivedDiamondGlitchFreeAcrossDetachReattachCycles(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s := State(1)

	var aRuns, bRuns, cRuns, obsRuns int
	a := Derived(func() int {
		aRuns++
		return Get(s) * 2
	})
	b := Derived(func() int {
		bRuns++
		return Get(s) * 3
	})
	c := Derived(func() int {
		cRuns++
		av, bv := Get(a), Get(b)
		if av*3 != bv*2 {
			t.Errorf("glitch inside diamond c: a=%d b=%d (mismatch)", av, bv)
		}
		return av + bv
	})
	defer func() {
		c.Dispose()
		b.Dispose()
		a.Dispose()
	}()

	resetCounts := func() { aRuns, bRuns, cRuns, obsRuns = 0, 0, 0, 0 }

	// Cycle 1: subscribe and update multiple times.
	var seen []int
	dispose1 := rt.Root(func() {
		Observe(func() {
			obsRuns++
			v := Get(c)
			av, bv := Get(a), Get(b)
			if v != av+bv || av*3 != bv*2 {
				t.Errorf("glitch in Observe: a=%d b=%d c=%d", av, bv, v)
			}
			seen = append(seen, v)
		})
	})

	if !slices.Equal(seen, []int{5}) {
		t.Fatalf("initial diamond seen = %v, want [5]", seen)
	}
	if stateSubCount(s) != 2 {
		t.Fatalf("connected diamond upstream subs = %d, want 2 (a and b)", stateSubCount(s))
	}

	for _, next := range []int{2, 7, 11} {
		resetCounts()
		Set(s, next)
		if !rt.Flush() {
			t.Fatal("diamond flush did not settle")
		}
		if aRuns != 1 || bRuns != 1 || cRuns != 1 || obsRuns != 1 {
			t.Fatalf("after s=%d, runs a=%d b=%d c=%d obs=%d, want 1 each", next, aRuns, bRuns, cRuns, obsRuns)
		}
		if got := seen[len(seen)-1]; got != next*5 {
			t.Fatalf("after s=%d, observed %d, want %d", next, got, next*5)
		}
	}

	// Dispose observer: entire diamond chain must detach from s.
	dispose1()
	if got := stateSubCount(s); got != 0 {
		t.Fatalf("after diamond detach, upstream State subs = %d, want 0", got)
	}
	if a.connected || b.connected || c.connected {
		t.Fatalf("after diamond detach, connected = (a:%v b:%v c:%v), want all false", a.connected, b.connected, c.connected)
	}

	// Writes while detached must not recompute any node during Flush.
	resetCounts()
	Set(s, 12)
	Set(s, 15)
	if !rt.Flush() {
		t.Fatal("flush while detached did not settle")
	}
	if aRuns != 0 || bRuns != 0 || cRuns != 0 || obsRuns != 0 {
		t.Fatalf("detached diamond recomputed during Flush: a=%d b=%d c=%d obs=%d", aRuns, bRuns, cRuns, obsRuns)
	}

	// Unobserved read of c must lazily compute fresh glitch-free value without re-attaching.
	if got := Get(c); got != 75 {
		t.Fatalf("unobserved diamond c.Get() = %d, want 75", got)
	}
	if aRuns != 1 || bRuns != 1 || cRuns != 1 {
		t.Fatalf("unobserved diamond read runs a=%d b=%d c=%d, want 1 each", aRuns, bRuns, cRuns)
	}
	if stateSubCount(s) != 0 || a.connected || b.connected || c.connected {
		t.Fatalf("unobserved diamond read left subscriptions: subs=%d connected=(%v,%v,%v)",
			stateSubCount(s), a.connected, b.connected, c.connected)
	}

	// Cycle 2: write while detached, then re-attach a new observer and verify glitch-free updates.
	Set(s, 20)
	resetCounts()
	var seen2 []int
	dispose2 := rt.Root(func() {
		Observe(func() {
			obsRuns++
			seen2 = append(seen2, Get(c))
		})
	})
	if !slices.Equal(seen2, []int{100}) {
		t.Fatalf("re-attached diamond initial seen2 = %v, want [100]", seen2)
	}
	if stateSubCount(s) != 2 || !a.connected || !b.connected || !c.connected {
		t.Fatalf("re-attached diamond state: subs=%d connected=(%v,%v,%v)",
			stateSubCount(s), a.connected, b.connected, c.connected)
	}

	resetCounts()
	Set(s, 21)
	if !rt.Flush() {
		t.Fatal("re-attached diamond flush did not settle")
	}
	if aRuns != 1 || bRuns != 1 || cRuns != 1 || obsRuns != 1 {
		t.Fatalf("re-attached diamond runs a=%d b=%d c=%d obs=%d, want 1 each", aRuns, bRuns, cRuns, obsRuns)
	}
	if !slices.Equal(seen2, []int{100, 105}) {
		t.Fatalf("re-attached diamond seen2 = %v, want [100 105]", seen2)
	}

	dispose2()
	if stateSubCount(s) != 0 || a.connected || b.connected || c.connected {
		t.Fatalf("after second diamond detach: subs=%d connected=(%v,%v,%v)",
			stateSubCount(s), a.connected, b.connected, c.connected)
	}
}

func TestMidEffectBranchSwitchDetachesStaleDerivedSafely(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	pick := State(0)
	s1 := State(1)
	s2 := State(100)

	var d1BaseRuns, d1Runs, d2Runs, obsRuns int
	d1Base := Derived(func() int {
		d1BaseRuns++
		return Get(s1) + 1
	})
	d1 := Derived(func() int {
		d1Runs++
		return Get(d1Base) * 10
	})
	d2 := Derived(func() int {
		d2Runs++
		return Get(s2) * 2
	})
	defer func() {
		d2.Dispose()
		d1.Dispose()
		d1Base.Dispose()
	}()

	var seen []int
	dispose := rt.Root(func() {
		Observe(func() {
			obsRuns++
			if Get(pick) == 0 {
				seen = append(seen, Get(d1))
			} else {
				seen = append(seen, Get(d2))
			}
		})
	})
	defer dispose()

	// Initially reading d1 (chained through d1Base -> s1); d2 is detached.
	if !slices.Equal(seen, []int{20}) {
		t.Fatalf("initial seen = %v, want [20]", seen)
	}
	if stateSubCount(s1) != 1 || stateSubCount(s2) != 0 {
		t.Fatalf("initial subs: s1=%d s2=%d, want 1 and 0", stateSubCount(s1), stateSubCount(s2))
	}
	if !d1.connected || !d1Base.connected || d2.connected {
		t.Fatalf("initial connected: d1Base=%v d1=%v d2=%v", d1Base.connected, d1.connected, d2.connected)
	}

	// Switch branch to d2: d1 and d1Base must detach cleanly without corrupting d2 tracking.
	Set(pick, 1)
	if !rt.Flush() {
		t.Fatal("flush switching d1 -> d2 did not settle")
	}
	if !slices.Equal(seen, []int{20, 200}) {
		t.Fatalf("after switch to d2, seen = %v, want [20 200]", seen)
	}
	if stateSubCount(s1) != 0 || stateSubCount(s2) != 1 {
		t.Fatalf("after switch to d2, subs: s1=%d s2=%d, want 0 and 1", stateSubCount(s1), stateSubCount(s2))
	}
	if d1.connected || d1Base.connected || !d2.connected {
		t.Fatalf("after switch to d2, connected: d1Base=%v d1=%v d2=%v, want false/false/true",
			d1Base.connected, d1.connected, d2.connected)
	}

	// Writes to s1 must not recompute d1/d1Base or run obs.
	b1, r1, ro := d1BaseRuns, d1Runs, obsRuns
	Set(s1, 5)
	Set(s1, 9)
	if !rt.Flush() {
		t.Fatal("flush after writing inactive branch did not settle")
	}
	if d1BaseRuns != b1 || d1Runs != r1 || obsRuns != ro {
		t.Fatalf("inactive branch ran: d1Base %d->%d d1 %d->%d obs %d->%d",
			b1, d1BaseRuns, r1, d1Runs, ro, obsRuns)
	}

	// Writes to s2 must continue updating d2 and obs.
	Set(s2, 150)
	if !rt.Flush() {
		t.Fatal("flush after writing active branch s2 did not settle")
	}
	if !slices.Equal(seen, []int{20, 200, 300}) {
		t.Fatalf("after s2 update, seen = %v, want [20 200 300]", seen)
	}

	// Switch back to d1: d2 must detach and d1 must lazily see s1=9 -> (9+1)*10 = 100.
	Set(pick, 0)
	if !rt.Flush() {
		t.Fatal("flush switching d2 -> d1 did not settle")
	}
	if !slices.Equal(seen, []int{20, 200, 300, 100}) {
		t.Fatalf("after switch back to d1, seen = %v, want [20 200 300 100]", seen)
	}
	if stateSubCount(s1) != 1 || stateSubCount(s2) != 0 {
		t.Fatalf("after switch back to d1, subs: s1=%d s2=%d, want 1 and 0", stateSubCount(s1), stateSubCount(s2))
	}
	if !d1.connected || !d1Base.connected || d2.connected {
		t.Fatalf("after switch back to d1, connected: d1Base=%v d1=%v d2=%v", d1Base.connected, d1.connected, d2.connected)
	}

	r2, ro := d2Runs, obsRuns
	Set(s2, 999)
	if !rt.Flush() {
		t.Fatal("flush after writing detached s2 did not settle")
	}
	if d2Runs != r2 || obsRuns != ro {
		t.Fatalf("detached d2 ran: d2 %d->%d obs %d->%d", r2, d2Runs, ro, obsRuns)
	}
}

func TestDerivedDynamicBranchSwitchDetachesStaleUpstream(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	pick := State(true)
	s1 := State(3)
	s2 := State(7)

	d1Base := Derived(func() int { return Get(s1) + 1 })
	d1 := Derived(func() int { return Get(d1Base) * 2 })
	d2 := Derived(func() int { return Get(s2) * 3 })
	outer := Derived(func() int {
		if Get(pick) {
			return Get(d1)
		}
		return Get(d2)
	})
	defer func() {
		outer.Dispose()
		d2.Dispose()
		d1.Dispose()
		d1Base.Dispose()
	}()

	var seen []int
	dispose := rt.Root(func() {
		Observe(func() {
			seen = append(seen, Get(outer))
		})
	})

	if !slices.Equal(seen, []int{8}) {
		t.Fatalf("initial seen = %v, want [8]", seen)
	}
	if stateSubCount(s1) != 1 || stateSubCount(s2) != 0 {
		t.Fatalf("initial subs: s1=%d s2=%d, want 1 and 0", stateSubCount(s1), stateSubCount(s2))
	}

	Set(pick, false)
	if !rt.Flush() {
		t.Fatal("flush switching outer Derived branch did not settle")
	}
	if !slices.Equal(seen, []int{8, 21}) {
		t.Fatalf("after branch switch, seen = %v, want [8 21]", seen)
	}
	if stateSubCount(s1) != 0 || stateSubCount(s2) != 1 || d1.connected || d1Base.connected || !d2.connected {
		t.Fatalf("after branch switch: s1=%d s2=%d connected=(d1Base:%v d1:%v d2:%v)",
			stateSubCount(s1), stateSubCount(s2), d1Base.connected, d1.connected, d2.connected)
	}

	dispose()
	if stateSubCount(pick) != 0 || stateSubCount(s1) != 0 || stateSubCount(s2) != 0 {
		t.Fatalf("after dispose: subs pick=%d s1=%d s2=%d, want all 0",
			stateSubCount(pick), stateSubCount(s1), stateSubCount(s2))
	}
	if outer.connected || d1.connected || d1Base.connected || d2.connected {
		t.Fatalf("after dispose: connected=(outer:%v d1Base:%v d1:%v d2:%v), want all false",
			outer.connected, d1Base.connected, d1.connected, d2.connected)
	}
}

func TestParallelRuntimeIsolationNoGlobalLeakage(t *testing.T) {
	t.Parallel()

	const workers = 4
	const steps = 150

	var wg sync.WaitGroup
	errs := make(chan error, workers)
	start := make(chan struct{})

	for w := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-start

			rt := NewRuntime()
			MarkUIThread(rt)
			defer UnmarkUIThread(rt)

			var s *StateValue[int]
			var d *DerivedValue[int]
			var obsSeen, effSeen, watchSeen, cleanups int

			dispose := rt.Root(func() {
				s = State(id * 1000)
				d = Derived(func() int { return Get(s)*2 + id })
				Observe(func() {
					obsSeen = Get(d)
				})
				Effect(func() Cleanup {
					effSeen = Get(d)
					return func() { cleanups++ }
				})
				Watch(d, func(v int) {
					watchSeen = v
				})
			})

			rt.FlushUsers(nil)
			wantInit := (id*1000)*2 + id
			if obsSeen != wantInit || effSeen != wantInit || watchSeen != wantInit {
				errs <- fmt.Errorf("worker %d initial mismatch: obs=%d eff=%d watch=%d want=%d",
					id, obsSeen, effSeen, watchSeen, wantInit)
				dispose()
				return
			}

			for step := 1; step <= steps; step++ {
				v := id*1000 + step
				Set(s, v)
				if !rt.Flush() {
					errs <- fmt.Errorf("worker %d step %d: Flush did not settle", id, step)
					dispose()
					return
				}
				rt.FlushUsers(nil)
				want := v*2 + id
				if obsSeen != want || effSeen != want || watchSeen != want {
					errs <- fmt.Errorf("worker %d step %d: obs=%d eff=%d watch=%d want=%d",
						id, step, obsSeen, effSeen, watchSeen, want)
					dispose()
					return
				}
			}

			dispose()
			d.Dispose()

			if rt.Count() != 0 {
				errs <- fmt.Errorf("worker %d: rt.Count() = %d after dispose, want 0", id, rt.Count())
				return
			}
			if stateSubCount(s) != 0 {
				errs <- fmt.Errorf("worker %d: state subs = %d after dispose, want 0", id, stateSubCount(s))
				return
			}
			if cleanups != steps+1 {
				errs <- fmt.Errorf("worker %d: cleanups = %d, want %d", id, cleanups, steps+1)
				return
			}
			if CurrentOwner() != nil {
				errs <- fmt.Errorf("worker %d: CurrentOwner leaked", id)
				return
			}
		}(w)
	}

	close(start)
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
	}
}

func TestOwnerlessRootAndEffectPanic(t *testing.T) {
	t.Parallel()

	if CurrentOwner() != nil {
		t.Fatal("expected nil CurrentOwner at test start")
	}

	msg, _ := panicOf(func() { Root(func() {}) }).(string)
	if !strings.Contains(msg, "Root requires an owner or Runtime") {
		t.Fatalf("Root with no owner panicked with %q, want owner/Runtime message", msg)
	}

	msg, _ = panicOf(func() { Effect(func() Cleanup { return nil }) }).(string)
	if !strings.Contains(msg, "Effect requires an owner") {
		t.Fatalf("Effect with no owner panicked with %q, want Effect owner message", msg)
	}

	msg, _ = panicOf(func() { Observe(func() {}) }).(string)
	if !strings.Contains(msg, "Observe requires an owner") {
		t.Fatalf("Observe with no owner panicked with %q, want Observe owner message", msg)
	}

	if CurrentOwner() != nil {
		t.Fatal("CurrentOwner was not restored after panicking Root/Effect/Observe")
	}
}

type dagModel struct {
	inputs  [4]int
	targets []int
}

func (m dagModel) values() [7]int {
	x, y, z, branch := m.inputs[0], m.inputs[1], m.inputs[2], m.inputs[3]
	selected := 2*x + 1
	if branch&1 != 0 {
		selected = y + 7
	}
	return [7]int{2*x + 1, 3*x - 1, y + 7, z & 1, 5 * x, 5*x + y + 7 + (z & 1), selected}
}

type dagRoot struct {
	dispose    func()
	seen, runs int
	hasSeen    bool
	disposed   bool
	pending    int
}

func (r *dagRoot) cleanup() Cleanup {
	r.pending++
	called := false
	return func() {
		if called {
			panic("duplicate cleanup")
		}
		called = true
		r.pending--
	}
}

func (r *dagRoot) detach() {
	r.disposed = true
	r.dispose()
	r.dispose()
	if r.pending != 0 {
		panic("missing cleanup on detach")
	}
}

type dagHarness struct {
	rt       *Runtime
	inputs   [4]*StateValue[int]
	nodes    [7]*DerivedValue[int]
	roots    []*dagRoot
	computes int
}

func newDAG() *dagHarness {
	h := &dagHarness{rt: NewRuntime()}
	for i := range h.inputs {
		h.inputs[i] = State(i + 1)
	}
	node := func(fn func() int) *DerivedValue[int] { return Derived(func() int { h.computes++; return fn() }) }
	s, d := h.inputs, &h.nodes
	d[0] = node(func() int { return Get(s[0])*2 + 1 })
	d[1] = node(func() int { return Get(s[0])*3 - 1 })
	d[2] = node(func() int { return Get(s[1]) + 7 })
	d[3] = node(func() int { return Get(s[2]) & 1 })
	d[4] = node(func() int {
		a, b := Get(d[0]), Get(d[1])
		if (a-1)*3 != (b+1)*2 {
			panic(fmt.Sprintf("diamond glitch: %d, %d", a, b))
		}
		return a + b
	})
	d[5] = node(func() int { return Get(d[4]) + Get(d[2]) + Get(d[3]) })
	d[6] = node(func() int {
		if Get(s[3])&1 == 0 {
			return Get(d[0])
		}
		return Get(d[2])
	})
	return h
}

func (h *dagHarness) mount(kind string, target int) {
	r := &dagRoot{}
	h.roots = append(h.roots, r)
	record := func(v int) {
		if r.disposed || r.pending != 1 {
			panic("disposed callback or missing rerun cleanup")
		}
		r.seen = v
		r.hasSeen = true
		r.runs++
	}
	d := h.nodes[target]
	r.dispose = h.rt.Root(func() {
		OnCleanup(r.cleanup())
		switch kind {
		case "observe":
			Observe(func() { record(Get(d)); OnCleanup(r.cleanup()) })
		case "effect":
			Effect(func() Cleanup { record(Get(d)); return r.cleanup() })
		case "watch":
			Watch(d, record)
		}
	})
}

func (h *dagHarness) detached() error {
	if h.rt.Count() != 0 {
		return fmt.Errorf("%d computations after detach", h.rt.Count())
	}
	for i, s := range h.inputs {
		if n := stateSubCount(s); n != 0 {
			return fmt.Errorf("input %d retained %d subscribers", i, n)
		}
	}
	for i, d := range h.nodes {
		if d.connected || stateSubCount(&d.sig) != 0 || len(d.eff.sources) != 0 {
			return fmt.Errorf("node %d still connected", i)
		}
	}
	return nil
}

func (h *dagHarness) close() {
	for _, r := range h.roots {
		r.detach()
	}
	if err := h.detached(); err != nil {
		panic(err)
	}
	before := h.computes
	for _, s := range h.inputs {
		Set(s, Peek(s)+13)
	}
	if !h.rt.Flush() || h.rt.FlushUsers(nil) || h.computes != before {
		panic("work after teardown")
	}
	for i := len(h.nodes) - 1; i >= 0; i-- {
		h.nodes[i].Dispose()
	}
}

type dagWrite struct{ index, value int }

// cycleResult is what flushing two observers that feed each other did.
type cycleResult struct {
	settled bool
	stuck   int
	subs    int
}

// dagStep runs an action against the harness after clearing each root's run
// count, so the invariant sees only the reruns this action caused.
func dagStep[A, R any](fn func(h *dagHarness, a A) R) func(*dagHarness, A) R {
	return func(h *dagHarness, a A) R {
		for _, r := range h.roots {
			r.runs = 0
		}
		return fn(h, a)
	}
}

func applyWrites(h *dagHarness, ws []dagWrite) struct{} {
	for _, w := range ws {
		Set(h.inputs[w.index], w.value)
	}
	return struct{}{}
}

func modelWrites(m *dagModel, ws []dagWrite, _ struct{}) error {
	for _, w := range ws {
		m.inputs[w.index] = w.value
	}
	return nil
}

func reactiveLifecycleConfig() stateful.Config[*dagHarness, dagModel] {
	write := homun.Custom(func(s *homun.Source) dagWrite {
		return dagWrite{s.Draw(gen.IntRange(0, 3)), s.Draw(gen.IntRange(-128, 127))}
	})
	node := gen.IntRange(0, 6)
	cfg := stateful.Config[*dagHarness, dagModel]{
		MaxSteps: 32,
		NewSUT:   newDAG,
		CloseSUT: (*dagHarness).close,
		NewModel: func() dagModel { return dagModel{inputs: [4]int{1, 2, 3, 4}} },
		AfterStep: func(t *homun.T, h *dagHarness, m dagModel) {
			t.TargetNamed("live_roots", float64(len(m.targets)))
			t.TargetNamed("computes", float64(h.computes))
		},
		CheckInvariant: func(h *dagHarness, m dagModel) error {
			if !h.rt.Flush() {
				return fmt.Errorf("acyclic flush did not settle")
			}
			h.rt.FlushUsers(nil)
			if h.rt.FlushUsers(nil) {
				return fmt.Errorf("extra user pass")
			}
			if len(h.roots) != len(m.targets) {
				return fmt.Errorf("root count mismatch")
			}
			if len(h.roots) == 0 {
				return h.detached()
			}
			want := m.values()
			for i, r := range h.roots {
				if !r.hasSeen || r.runs > 1 || r.seen != want[m.targets[i]] {
					return fmt.Errorf("root %d ran %d times, saw %d want %d", i, r.runs, r.seen, want[m.targets[i]])
				}
			}
			return nil
		},
		Actions: []stateful.ActionSpec[*dagHarness, dagModel]{
			stateful.StaticRule("write", 5, gen.SliceOf(write, 1, 1), dagStep(applyWrites), modelWrites),
			stateful.StaticRule("batch", 5, gen.SliceOf(write, 2, 4), dagStep(applyWrites), modelWrites),
			stateful.StaticRule("peek", 2, node,
				dagStep(func(h *dagHarness, i int) int { return Peek(h.nodes[i]) }),
				func(m *dagModel, i int, read int) error {
					if want := m.values()[i]; read != want {
						return fmt.Errorf("peek=%d want %d", read, want)
					}
					return nil
				}),
			stateful.Rule("detach", 5,
				func(m dagModel) homun.Gen[int] { return gen.IntRange(0, max(0, len(m.targets)-1)) },
				dagStep(func(h *dagHarness, i int) struct{} {
					h.roots[i].detach()
					h.roots = slices.Delete(h.roots, i, i+1)
					return struct{}{}
				}),
				func(m *dagModel, i int, _ struct{}) error {
					m.targets = slices.Delete(m.targets, i, i+1)
					return nil
				},
				stateful.RuleOpts[dagModel, int]{Pre: func(m dagModel, i int) bool { return i < len(m.targets) }}),
			stateful.StaticRule("cycle", 1, gen.Const(struct{}{}),
				dagStep(func(h *dagHarness, _ struct{}) cycleResult {
					x, y := State(0), State(0)
					dispose := h.rt.Root(func() {
						Observe(func() { Set(y, Get(x)+1) })
						Observe(func() { Set(x, Get(y)+1) })
					})
					var r cycleResult
					r.settled = h.rt.Flush()
					stuck, _ := h.rt.Unsettled()
					r.stuck = len(stuck)
					dispose()
					r.subs = stateSubCount(x) + stateSubCount(y)
					return r
				}),
				func(_ *dagModel, _ struct{}, r cycleResult) error {
					if r.settled || r.stuck == 0 || r.subs != 0 {
						return fmt.Errorf("cycle detection or disposal failed: %+v", r)
					}
					return nil
				}),
		},
	}
	for _, kind := range []string{"observe", "effect", "watch"} {
		cfg.Actions = append(cfg.Actions, stateful.StaticRule(kind, 2, node,
			dagStep(func(h *dagHarness, i int) struct{} { h.mount(kind, i); return struct{}{} }),
			func(m *dagModel, i int, _ struct{}) error {
				m.targets = append(m.targets, i)
				return nil
			}))
	}
	return cfg
}

func TestReactiveLifecycleStateful(t *testing.T) {
	stateful.Run(t, reactiveLifecycleConfig(), homun.WithChecks(60))
}

func FuzzReactiveLifecycle(f *testing.F) {
	homun.Fuzz(f, stateful.Property(reactiveLifecycleConfig()))
}
