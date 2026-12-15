package reactive

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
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
		return s.Get() * 3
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
	if got := d.Get(); got != 30 {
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
	if got := d.Get(); got != 30 || computes != 1 {
		t.Fatalf("memoized unobserved read got=%d computes=%d, want 30 and 1", got, computes)
	}

	// Upstream writes while unobserved must not recompute during Flush.
	s.Set(20)
	s.Set(25)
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
	if got := d.Get(); got != 75 {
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
						*seen = append(*seen, d.Get())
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
						*seen = append(*seen, d.Get())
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
				return s.Get() * 10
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

			s.Set(2)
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
			if d.connected || stateSubCount(d.sig) != 0 {
				t.Fatalf("after dispose, Derived still attached: connected=%v cellSubs=%d", d.connected, stateSubCount(d.sig))
			}

			// Writes while detached must not recompute Derived or run disposed subscriber.
			beforeComputes := computes
			s.Set(3)
			s.Set(4)
			flush()
			if computes != beforeComputes {
				t.Fatalf("detached Derived recomputed during Flush: before=%d after=%d", beforeComputes, computes)
			}
			if len(seen) != 2 {
				t.Fatalf("disposed subscriber ran again: seen = %v", seen)
			}

			// Unobserved read lazily returns the latest value without attaching.
			if got := d.Get(); got != 40 {
				t.Fatalf("unobserved d.Get() after detach = %d, want 40", got)
			}
			if got := stateSubCount(s); got != 0 || d.connected {
				t.Fatalf("unobserved read re-attached Derived: subs=%d connected=%v", got, d.connected)
			}

			// Re-attach a new subscriber after another unobserved write.
			s.Set(5)
			var seen2 []int
			dispose2, flush2 := kind.wire(rt, d, &seen2)
			flush2()
			if !slices.Equal(seen2, []int{50}) {
				t.Fatalf("re-attached subscriber saw %v, want [50]", seen2)
			}
			if got := stateSubCount(s); got != 1 || !d.connected {
				t.Fatalf("after re-attach: subs=%d connected=%v, want 1 and true", got, d.connected)
			}

			s.Set(6)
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
		return s.Get() * 2
	})
	b := Derived(func() int {
		bRuns++
		return s.Get() * 3
	})
	c := Derived(func() int {
		cRuns++
		av, bv := a.Get(), b.Get()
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
			v := c.Get()
			av, bv := a.Get(), b.Get()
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
		s.Set(next)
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
	s.Set(12)
	s.Set(15)
	if !rt.Flush() {
		t.Fatal("flush while detached did not settle")
	}
	if aRuns != 0 || bRuns != 0 || cRuns != 0 || obsRuns != 0 {
		t.Fatalf("detached diamond recomputed during Flush: a=%d b=%d c=%d obs=%d", aRuns, bRuns, cRuns, obsRuns)
	}

	// Unobserved read of c must lazily compute fresh glitch-free value without re-attaching.
	if got := c.Get(); got != 75 {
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
	s.Set(20)
	resetCounts()
	var seen2 []int
	dispose2 := rt.Root(func() {
		Observe(func() {
			obsRuns++
			seen2 = append(seen2, c.Get())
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
	s.Set(21)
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
		return s1.Get() + 1
	})
	d1 := Derived(func() int {
		d1Runs++
		return d1Base.Get() * 10
	})
	d2 := Derived(func() int {
		d2Runs++
		return s2.Get() * 2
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
			if pick.Get() == 0 {
				seen = append(seen, d1.Get())
			} else {
				seen = append(seen, d2.Get())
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
	pick.Set(1)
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
	s1.Set(5)
	s1.Set(9)
	if !rt.Flush() {
		t.Fatal("flush after writing inactive branch did not settle")
	}
	if d1BaseRuns != b1 || d1Runs != r1 || obsRuns != ro {
		t.Fatalf("inactive branch ran: d1Base %d->%d d1 %d->%d obs %d->%d",
			b1, d1BaseRuns, r1, d1Runs, ro, obsRuns)
	}

	// Writes to s2 must continue updating d2 and obs.
	s2.Set(150)
	if !rt.Flush() {
		t.Fatal("flush after writing active branch s2 did not settle")
	}
	if !slices.Equal(seen, []int{20, 200, 300}) {
		t.Fatalf("after s2 update, seen = %v, want [20 200 300]", seen)
	}

	// Switch back to d1: d2 must detach and d1 must lazily see s1=9 -> (9+1)*10 = 100.
	pick.Set(0)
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
	s2.Set(999)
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

	d1Base := Derived(func() int { return s1.Get() + 1 })
	d1 := Derived(func() int { return d1Base.Get() * 2 })
	d2 := Derived(func() int { return s2.Get() * 3 })
	outer := Derived(func() int {
		if pick.Get() {
			return d1.Get()
		}
		return d2.Get()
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
			seen = append(seen, outer.Get())
		})
	})

	if !slices.Equal(seen, []int{8}) {
		t.Fatalf("initial seen = %v, want [8]", seen)
	}
	if stateSubCount(s1) != 1 || stateSubCount(s2) != 0 {
		t.Fatalf("initial subs: s1=%d s2=%d, want 1 and 0", stateSubCount(s1), stateSubCount(s2))
	}

	pick.Set(false)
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
				d = Derived(func() int { return s.Get()*2 + id })
				Observe(func() {
					obsSeen = d.Get()
				})
				Effect(func() Cleanup {
					effSeen = d.Get()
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
				s.Set(v)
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

// FuzzReactiveLifecycle exercises randomized sequences of state writes, grouped
// batch writes, diamond/chain/dynamic-branch Derived reads, Root/Observe/Effect/
// Watch mount & dispose churn, cleanup accounting, and intentional cycle detection.
func FuzzReactiveLifecycle(f *testing.F) {
	// Seed 1: empty
	f.Add([]byte{})
	// Seed 2: diamond mount, batch writes, flush, read, dispose
	f.Add([]byte{3, 0, 3, 2, 1, 3, 0, 5, 1, 7, 2, 4, 5, 2, 4, 4, 0, 5})
	// Seed 3: mount/dispose churn across Observe, Effect, Watch, dynamic switch
	f.Add([]byte{3, 0, 3, 1, 3, 2, 3, 3, 0, 0, 3, 0, 3, 1, 5, 4, 1, 0, 1, 9, 5, 4, 0, 4, 0, 5})
	// Seed 4: dynamic branch switching back and forth with unobserved reads
	f.Add([]byte{3, 3, 0, 0, 2, 5, 0, 3, 1, 5, 0, 0, 8, 5, 0, 1, 12, 5, 0, 3, 0, 5, 2, 6, 4, 0})
	// Seed 5: intentional cycle creation followed by normal updates
	f.Add([]byte{3, 0, 6, 0, 0, 4, 5, 6, 1, 2, 0, 2, 1, 3, 5, 4, 0})
	// Seed 6: dense batching + repeated cycles + churn
	f.Add([]byte{3, 2, 3, 3, 1, 4, 0, 11, 1, 22, 2, 33, 3, 44, 5, 6, 4, 0, 2, 5, 1, 2, 0, 99, 3, 1, 5})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 256 {
			data = data[:256]
		}
		pos := 0
		next := func() byte {
			if pos >= len(data) {
				return 0
			}
			b := data[pos]
			pos++
			return b
		}

		rt := NewRuntime()
		const numStates = 4
		states := make([]*StateValue[int], numStates)
		model := make([]int, numStates)
		for i := range numStates {
			states[i] = State(i + 1)
			model[i] = i + 1
		}

		// Ground-truth pure reference model for the fixed DAG of ownerless Deriveds.
		wantA0 := func() int { return model[0]*2 + 1 }
		wantA1 := func() int { return model[0]*3 - 1 }
		wantB0 := func() int { return model[1] + 7 }
		wantParity := func() int { return model[2] & 1 }
		wantDiamond := func() int { return wantA0() + wantA1() }
		wantChain := func() int { return wantDiamond() + wantB0() + wantParity() }
		wantSwitch := func() int {
			if model[3]&1 == 0 {
				return wantA0()
			}
			return wantB0()
		}

		var derivedComputes [7]int
		dA0 := Derived(func() int {
			derivedComputes[0]++
			return states[0].Get()*2 + 1
		})
		dA1 := Derived(func() int {
			derivedComputes[1]++
			return states[0].Get()*3 - 1
		})
		dB0 := Derived(func() int {
			derivedComputes[2]++
			return states[1].Get() + 7
		})
		dParity := Derived(func() int {
			derivedComputes[3]++
			return states[2].Get() & 1
		})
		dDiamond := Derived(func() int {
			derivedComputes[4]++
			a0, a1 := dA0.Get(), dA1.Get()
			// Glitch-free invariant: a0 = 2*s0+1 and a1 = 3*s0-1 must derive from the same s0.
			if (a0-1)*3 != (a1+1)*2 {
				t.Fatalf("diamond glitch: a0=%d a1=%d (stale/fresh mix)", a0, a1)
			}
			return a0 + a1
		})
		dChain := Derived(func() int {
			derivedComputes[5]++
			return dDiamond.Get() + dB0.Get() + dParity.Get()
		})
		dSwitch := Derived(func() int {
			derivedComputes[6]++
			if states[3].Get()&1 == 0 {
				return dA0.Get()
			}
			return dB0.Get()
		})
		allDerived := []*DerivedValue[int]{dA0, dA1, dB0, dParity, dDiamond, dChain, dSwitch}
		wantDerived := []func() int{wantA0, wantA1, wantB0, wantParity, wantDiamond, wantChain, wantSwitch}
		defer func() {
			for i := len(allDerived) - 1; i >= 0; i-- {
				allDerived[i].Dispose()
			}
		}()

		// Track every registered cleanup to enforce "runs exactly once on re-run/disposal".
		var cleanupRuns []int
		registerCleanup := func() func() {
			id := len(cleanupRuns)
			cleanupRuns = append(cleanupRuns, 0)
			return func() {
				cleanupRuns[id]++
				if cleanupRuns[id] > 1 {
					t.Fatalf("cleanup %d ran %d times, want at most 1", id, cleanupRuns[id])
				}
			}
		}

		type liveRoot struct {
			kind        int // 0=Observe(diamond/chain), 1=Effect, 2=Watch, 3=DynamicSwitchObserve
			dispose     func()
			disposed    bool
			seen        int
			hasSeen     bool
			runsInFlush int
			target      int // index into allDerived for kinds 0..2
			cleanupIDs  []int
		}

		var roots []*liveRoot
		const maxRoots = 12

		disposeRoot := func(r *liveRoot) {
			if r.disposed {
				return
			}
			r.disposed = true
			r.dispose()
			// Calling dispose twice must be an idempotent no-op.
			r.dispose()
			for _, cid := range r.cleanupIDs {
				if cleanupRuns[cid] != 1 {
					t.Fatalf("after root dispose, cleanup %d ran %d times, want 1", cid, cleanupRuns[cid])
				}
			}
		}

		flushAndVerify := func() {
			for _, r := range roots {
				r.runsInFlush = 0
			}
			if !rt.Flush() {
				t.Fatal("acyclic graph Flush did not settle")
			}
			rt.FlushUsers(nil)
			// Second FlushUsers must be a no-op when effects didn't write state.
			if rt.FlushUsers(nil) {
				t.Fatal("second FlushUsers unexpectedly ran work")
			}
			for idx, r := range roots {
				if r.disposed {
					if r.runsInFlush != 0 {
						t.Fatalf("disposed root %d executed %d times during flush", idx, r.runsInFlush)
					}
					continue
				}
				if r.runsInFlush > 1 {
					t.Fatalf("root %d (kind=%d) ran %d times in a single flush, want <= 1", idx, r.kind, r.runsInFlush)
				}
				var want int
				if r.kind == 3 {
					want = wantSwitch()
				} else {
					want = wantDerived[r.target]()
				}
				if !r.hasSeen || r.seen != want {
					t.Fatalf("root %d (kind=%d target=%d): seen=%d (hasSeen=%v), want %d",
						idx, r.kind, r.target, r.seen, r.hasSeen, want)
				}
			}
		}

		// Dedicated states for intentional cycle testing (isolated from acyclic model).
		cycleX, cycleY := State(0), State(0)

		for pos < len(data) {
			op := next() % 7
			switch op {
			case 0: // State.Set
				si := int(next()) % numStates
				v := int(int8(next()))
				states[si].Set(v)
				model[si] = v

			case 1: // Grouped batch writes (multiple Set calls before a single Flush)
				count := int(next())%3 + 2
				for range count {
					si := int(next()) % numStates
					v := int(int8(next()))
					states[si].Set(v)
					model[si] = v
				}
				flushAndVerify()

			case 2: // Unobserved / direct Derived read & equality check vs reference model
				di := int(next()) % len(allDerived)
				got := Untrack(allDerived[di].Get)
				want := wantDerived[di]()
				if got != want {
					t.Fatalf("Derived[%d].Get() = %d, want %d (model=%v)", di, got, want, model)
				}

			case 3: // Mount a new Root with Observe / Effect / Watch / DynamicSwitch
				if len(roots) >= maxRoots {
					// Recycle an existing live root if at capacity.
					for _, r := range roots {
						if !r.disposed {
							disposeRoot(r)
							break
						}
					}
				}
				kind := int(next()) % 4
				target := int(next()) % len(allDerived)
				r := &liveRoot{kind: kind, target: target}
				r.dispose = rt.Root(func() {
					// Register a root-level cleanup.
					cid := len(cleanupRuns)
					r.cleanupIDs = append(r.cleanupIDs, cid)
					OnCleanup(registerCleanup())

					switch kind {
					case 0: // Observe on a Derived (exercises diamond/chain/cutoff)
						Observe(func() {
							if r.disposed {
								t.Fatalf("disposed Observe ran")
							}
							r.runsInFlush++
							r.seen = allDerived[target].Get()
							r.hasSeen = true
							cid := len(cleanupRuns)
							r.cleanupIDs = append(r.cleanupIDs, cid)
							OnCleanup(registerCleanup())
						})
					case 1: // Effect with returned Cleanup
						Effect(func() Cleanup {
							if r.disposed {
								t.Fatalf("disposed Effect ran")
							}
							r.runsInFlush++
							r.seen = allDerived[target].Get()
							r.hasSeen = true
							cid := len(cleanupRuns)
							r.cleanupIDs = append(r.cleanupIDs, cid)
							return registerCleanup()
						})
					case 2: // Watch on a Derived
						Watch(allDerived[target], func(v int) {
							if r.disposed {
								t.Fatalf("disposed Watch ran")
							}
							r.runsInFlush++
							r.seen = v
							r.hasSeen = true
						})
					case 3: // Dynamic branch-switching Observe (dA0 <-> dB0 based on s3)
						Observe(func() {
							if r.disposed {
								t.Fatalf("disposed dynamic Observe ran")
							}
							r.runsInFlush++
							if states[3].Get()&1 == 0 {
								r.seen = dA0.Get()
							} else {
								r.seen = dB0.Get()
							}
							r.hasSeen = true
							cid := len(cleanupRuns)
							r.cleanupIDs = append(r.cleanupIDs, cid)
							OnCleanup(registerCleanup())
						})
					}
				})
				roots = append(roots, r)

			case 4: // Dispose a live root
				if len(roots) == 0 {
					continue
				}
				idx := int(next()) % len(roots)
				disposeRoot(roots[idx])

			case 5: // Flush and verify against pure reference model
				flushAndVerify()

			case 6: // Intentional cycle test: verify !rt.Flush(), then dispose cycle cleanly
				// Settle acyclic graph first so only the cycle prevents settling.
				flushAndVerify()
				cid := len(cleanupRuns)
				cycleDispose := rt.Root(func() {
					OnCleanup(registerCleanup())
					Observe(func() { cycleY.Set(cycleX.Get() + 1) })
					Observe(func() { cycleX.Set(cycleY.Get() + 1) })
				})
				if rt.Flush() {
					cycleDispose()
					t.Fatal("intentional cycle settled unexpectedly")
				}
				stuck, _ := rt.Unsettled()
				if len(stuck) == 0 {
					cycleDispose()
					t.Fatal("unsettled cycle reported 0 stuck computations")
				}
				cycleDispose()
				if cleanupRuns[cid] != 1 {
					t.Fatalf("cycle root cleanup ran %d times, want 1", cleanupRuns[cid])
				}
				if stateSubCount(cycleX) != 0 || stateSubCount(cycleY) != 0 {
					t.Fatalf("cycle states retained subs after dispose: x=%d y=%d",
						stateSubCount(cycleX), stateSubCount(cycleY))
				}
				if !rt.Flush() {
					t.Fatal("Flush did not settle after disposing cycle root")
				}
			}
		}

		// Final settle & verify before teardown.
		flushAndVerify()

		// Dispose all live roots.
		for _, r := range roots {
			disposeRoot(r)
		}

		// Every cleanup ever registered must have executed exactly once.
		for id, count := range cleanupRuns {
			if count != 1 {
				t.Fatalf("cleanup %d ran %d times at end of fuzz iteration, want 1", id, count)
			}
		}

		// Zero leaked computations in runtime.
		if rt.Count() != 0 {
			t.Fatalf("after disposing all roots, rt.Count() = %d, want 0", rt.Count())
		}

		// Zero leaked subscribers on all States and all Derived nodes detached.
		for i, s := range states {
			if n := stateSubCount(s); n != 0 {
				t.Fatalf("after disposing all roots, states[%d] has %d leaked subscribers", i, n)
			}
		}
		if n := stateSubCount(cycleX); n != 0 {
			t.Fatalf("cycleX has %d leaked subscribers", n)
		}
		if n := stateSubCount(cycleY); n != 0 {
			t.Fatalf("cycleY has %d leaked subscribers", n)
		}
		for i, d := range allDerived {
			if d.connected {
				t.Fatalf("after disposing all roots, Derived[%d] is still connected", i)
			}
			if n := stateSubCount(d.sig); n != 0 {
				t.Fatalf("after disposing all roots, Derived[%d].sig has %d leaked subscribers", i, n)
			}
			if len(d.eff.sources) != 0 {
				t.Fatalf("after disposing all roots, Derived[%d].eff still holds %d upstream sources", i, len(d.eff.sources))
			}
		}

		// Post-teardown writes must trigger 0 Derived recomputations and 0 disposed callbacks.
		before := derivedComputes
		for i, s := range states {
			model[i] += 13
			s.Set(model[i])
		}
		if !rt.Flush() {
			t.Fatal("post-teardown Flush did not settle")
		}
		rt.FlushUsers(nil)
		if derivedComputes != before {
			t.Fatalf("detached Derived recomputed after teardown: before=%v after=%v", before, derivedComputes)
		}
	})
}
