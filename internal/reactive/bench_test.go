package reactive

import (
	"fmt"
	"testing"
)

// The graph is measured here on its own, with no widget, window or frame
// around it: what a change to how a value tells its readers costs.

func BenchmarkStateGet(b *testing.B) {
	s := State(1)
	b.ReportAllocs()
	for b.Loop() {
		_ = Get(s)
	}
}

// A read inside a computation subscribes it, once: the reads after are the
// ones a component's render makes of a value it already watches.
func BenchmarkStateGetTracked(b *testing.B) {
	rt := NewRuntime()
	s := State(1)
	b.ReportAllocs()
	dispose := rt.Root(func() {
		Observe(func() {
			for b.Loop() {
				_ = Get(s)
			}
		})
	})
	dispose()
}

// A set reaches n computations that read the value, and the flush runs
// them again.
func BenchmarkSetFlush(b *testing.B) {
	for _, n := range []int{1, 100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rt := NewRuntime()
			s := State(0)
			dispose := rt.Root(func() {
				for range n {
					Observe(func() { Get(s) })
				}
			})
			defer dispose()
			rt.Flush()
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				Set(s, i)
				rt.Flush()
			}
		})
	}
}

// A set equal to the value it replaces wakes no one.
func BenchmarkSetUnchanged(b *testing.B) {
	rt := NewRuntime()
	s := State(0)
	dispose := rt.Root(func() {
		for range 100 {
			Observe(func() { Get(s) })
		}
	})
	defer dispose()
	rt.Flush()
	b.ReportAllocs()
	for b.Loop() {
		Set(s, 0)
		rt.Flush()
	}
}

// A chain of deriveds, each of the one before, read at its end after its
// head changes.
func BenchmarkDerivedChain(b *testing.B) {
	for _, depth := range []int{10, 100} {
		b.Run(fmt.Sprint(depth), func(b *testing.B) {
			rt := NewRuntime()
			head := State(0)
			var tail Readable[int]
			dispose := rt.Root(func() {
				var r Readable[int] = head
				for range depth {
					prev := r
					r = Derived(func() int { return Get(prev) + 1 })
				}
				tail = r
				Observe(func() { Get(tail) })
			})
			defer dispose()
			rt.Flush()
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				Set(head, i)
				rt.Flush()
				if Get(tail) != i+depth {
					b.Fatal("the chain's end is stale")
				}
			}
		})
	}
}

// One value read by n deriveds whose results do not change: the set wakes
// them all and stops there, with nothing past them to run.
func BenchmarkDerivedFanOutCutoff(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rt := NewRuntime()
			s := State(0)
			dispose := rt.Root(func() {
				for range n {
					d := Derived(func() bool { return Get(s) >= 0 })
					Observe(func() { Get(d) })
				}
			})
			defer dispose()
			rt.Flush()
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				Set(s, i)
				rt.Flush()
			}
		})
	}
}

// A diamond: two deriveds of one value, and a third of both, which runs
// once for each change of the value however many paths reach it.
func BenchmarkDerivedDiamond(b *testing.B) {
	rt := NewRuntime()
	s := State(0)
	runs := 0
	dispose := rt.Root(func() {
		l := Derived(func() int { return Get(s) + 1 })
		r := Derived(func() int { return Get(s) * 2 })
		j := Derived(func() int { runs++; return Get(l) + Get(r) })
		Observe(func() { Get(j) })
	})
	defer dispose()
	rt.Flush()
	runs = 0
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		Set(s, i)
		rt.Flush()
	}
	if runs != i {
		b.Fatalf("the join ran %d times for %d changes", runs, i)
	}
}

// What a frame with nothing changed costs when n computations are alive.
func BenchmarkIdleEffects(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rt := NewRuntime()
			value := State(0)
			dispose := rt.Root(func() {
				for range n {
					Observe(func() { Get(value) })
				}
			})
			defer dispose()
			rt.Flush()
			b.ReportAllocs()
			for b.Loop() {
				rt.Flush()
			}
		})
	}
}

// The same for user effects, which run after the frame's own.
func BenchmarkIdleUserEffects(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rt := NewRuntime()
			value := State(0)
			dispose := rt.Root(func() {
				for range n {
					Effect(func() Cleanup { Get(value); return nil })
				}
			})
			defer dispose()
			rt.FlushUsers(nil)
			b.ReportAllocs()
			for b.Loop() {
				rt.FlushUsers(nil)
			}
		})
	}
}

// A user effect that reads the value runs again, with its cleanup, after
// each change.
func BenchmarkUserEffectRerun(b *testing.B) {
	rt := NewRuntime()
	s := State(0)
	cleaned := 0
	dispose := rt.Root(func() {
		for range 100 {
			Effect(func() Cleanup { Get(s); return func() { cleaned++ } })
		}
	})
	defer dispose()
	rt.FlushUsers(nil)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		Set(s, i)
		rt.Flush()
		rt.FlushUsers(nil)
	}
}

// Building a root of n computations and disposing of it: what a component
// coming and going costs the graph.
func BenchmarkRootBuildDispose(b *testing.B) {
	for _, n := range []int{10, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rt := NewRuntime()
			s := State(0)
			b.ReportAllocs()
			for b.Loop() {
				dispose := rt.Root(func() {
					for range n {
						Observe(func() { Get(s) })
					}
				})
				dispose()
			}
		})
	}
}

func BenchmarkDerivedCreate(b *testing.B) {
	s := State(0)
	fn := func() int { return Get(s) + 1 }
	b.ReportAllocs()
	for b.Loop() {
		_ = Derived(fn)
	}
}

func BenchmarkAfterLayoutLarge(b *testing.B) {
	keys := make([]any, 64)
	for i := range keys {
		keys[i] = new(int)
	}
	noop := func() {}
	b.ReportAllocs()
	for b.Loop() {
		leave := EnterLayout()
		for _, k := range keys {
			AfterLayout(k, noop)
		}
		for _, k := range keys {
			AfterLayout(k, noop)
		}
		leave()
	}
}

func BenchmarkHasAncestor(b *testing.B) {
	rt := NewRuntime()
	var root, leaf *Computation
	var build func(depth int)
	build = func(depth int) {
		if depth == 0 {
			leaf = CurrentOwner()
			return
		}
		Observe(func() { build(depth - 1) })
	}
	dispose := rt.Root(func() {
		root = CurrentOwner()
		build(10)
	})
	defer dispose()
	b.ReportAllocs()
	for b.Loop() {
		if !leaf.HasAncestor(root) {
			b.Fatal("expected ancestor")
		}
	}
}
