package reactive

import (
	"reflect"
	"testing"
)

func TestAfterLayoutRunsOnceTheOutermostLayoutEnds(t *testing.T) {
	var ran []string
	AfterLayout("outside", func() { ran = append(ran, "outside") })
	if !reflect.DeepEqual(ran, []string{"outside"}) {
		t.Fatalf("outside any layout: ran %v, want it at once", ran)
	}
	ran = nil
	leave := EnterLayout()
	AfterLayout("a", func() { ran = append(ran, "a1") })
	inner := EnterLayout()
	AfterLayout("b", func() { ran = append(ran, "b") })
	AfterLayout("a", func() { ran = append(ran, "a2") }) // takes a1's place
	inner()
	if len(ran) != 0 {
		t.Fatalf("an inner layout ending ran %v", ran)
	}
	leave()
	if !reflect.DeepEqual(ran, []string{"a2", "b"}) {
		t.Fatalf("ran %v, want [a2 b]: the last of each key, in the order first asked", ran)
	}

	// A second layout starts with nothing held, and allocates nothing for
	// what it holds.
	ran = nil
	commit := func() { ran = append(ran, "c") }
	if n := testing.AllocsPerRun(20, func() {
		leave := EnterLayout()
		AfterLayout("c", commit)
		leave()
	}); n != 0 {
		t.Errorf("a layout holding one commit allocates %v times", n)
	}
	if len(ran) != 21 {
		t.Errorf("ran %d commits over 21 layouts", len(ran))
	}
}

// A commit that asks for another while it runs, outside the layout now,
// has it run at once.
func TestAfterLayoutAskedFromACommitRunsAtOnce(t *testing.T) {
	var ran []string
	leave := EnterLayout()
	AfterLayout("a", func() {
		ran = append(ran, "a")
		AfterLayout("b", func() { ran = append(ran, "b") })
	})
	leave()
	if !reflect.DeepEqual(ran, []string{"a", "b"}) {
		t.Fatalf("ran %v, want [a b]", ran)
	}
}

// A commit that lays something out, a measurement made outside a frame,
// ends a layout of its own while the commits run. The scope stays the
// goroutine's until they have all run, rather than go back to the pool,
// where another goroutine could take it while the commits still use it.
func TestAfterLayoutKeepsTheScopeWhileItCommits(t *testing.T) {
	var before, during, after *Scope
	leave := EnterLayout()
	before = peekCurrent()
	AfterLayout("a", func() {
		EnterLayout()() // a layout of its own, ended
		during = peekScope(goroutineID())
	})
	AfterLayout("b", func() { after = peekScope(goroutineID()) })
	leave()
	if during != before || after != before {
		t.Fatalf("the scope %p was let go while it committed: %p during, %p after", before, during, after)
	}
}

// A commit that panics, a setter that fails, recovered by the caller of
// the layout: the commits after it are dropped, and the scope is let go
// as after any layout, rather than held as if it still committed.
func TestAfterLayoutLetsTheScopeGoAfterACommitPanics(t *testing.T) {
	ran := false
	func() {
		defer func() { _ = recover() }()
		leave := EnterLayout()
		AfterLayout("a", func() { panic("a setter failed") })
		AfterLayout("b", func() { ran = true })
		leave()
	}()
	if ran {
		t.Error("a commit after the one that panicked ran")
	}
	if s := peekScope(goroutineID()); s != nil {
		t.Fatalf("the scope is still the goroutine's after the layout ended: committing %v, %d held", s.committing, len(s.afterLayout))
	}
	// The next layout commits as ever.
	leave := EnterLayout()
	AfterLayout("c", func() { ran = true })
	leave()
	if !ran {
		t.Error("the next layout's commit did not run")
	}
	if s := peekScope(goroutineID()); s != nil {
		t.Errorf("the scope is still the goroutine's after the next layout: committing %v", s.committing)
	}
}

func TestAfterLayoutLargeKeySetPreservesOrderAndReusesIndex(t *testing.T) {
	var ran []int
	leave := EnterLayout()
	// Insert 40 unique keys (crossing the 16-entry lazy map threshold).
	for i := range 40 {
		v := i
		AfterLayout(i, func() { ran = append(ran, v) })
	}
	// Overwrite keys added both before and after the threshold.
	AfterLayout(2, func() { ran = append(ran, 200) })
	AfterLayout(16, func() { ran = append(ran, 1600) })
	AfterLayout(35, func() { ran = append(ran, 3500) })
	leave()

	if len(ran) != 40 {
		t.Fatalf("ran %d commits, want 40", len(ran))
	}
	for i := range 40 {
		want := i
		switch i {
		case 2:
			want = 200
		case 16:
			want = 1600
		case 35:
			want = 3500
		}
		if ran[i] != want {
			t.Fatalf("ran[%d] = %d, want %d (first-insertion FIFO order broken)", i, ran[i], want)
		}
	}

	// Verify nested >16-key layout inside a commit works cleanly.
	var nested []string
	leave = EnterLayout()
	for i := range 20 {
		idx := i
		AfterLayout(idx, func() {
			if idx == 5 {
				inner := EnterLayout()
				for j := range 20 {
					jj := j
					AfterLayout(100+jj, func() {
						if jj == 0 || jj == 19 {
							nested = append(nested, "inner")
						}
					})
				}
				inner()
			}
			if idx == 5 || idx == 19 {
				nested = append(nested, "outer")
			}
		})
	}
	leave()
	wantNested := []string{"inner", "inner", "outer", "outer"}
	if !reflect.DeepEqual(nested, wantNested) {
		t.Fatalf("nested = %v, want %v", nested, wantNested)
	}

	// Verify panic unwind clears index and allows scope eviction.
	func() {
		defer func() { _ = recover() }()
		leave := EnterLayout()
		for i := range 25 {
			idx := i
			AfterLayout(idx, func() {
				if idx == 3 {
					panic("large commit panic")
				}
			})
		}
		leave()
	}()
	if s := peekScope(goroutineID()); s != nil {
		t.Fatalf("scope leaked after large-layout commit panic: indexed=%v len=%d", s.afterLayoutIndexed, len(s.afterLayout))
	}
}

func TestAfterLayoutUnhashableKeysDoNotPanic(t *testing.T) {
	var ran []int
	// Below threshold (<=16).
	leave := EnterLayout()
	AfterLayout([]int{1}, func() { ran = append(ran, 1) })
	AfterLayout([]int{1}, func() { ran = append(ran, 2) })
	AfterLayout("ok", func() { ran = append(ran, 3) })
	AfterLayout("ok", func() { ran = append(ran, 4) })
	leave()
	if !reflect.DeepEqual(ran, []int{1, 2, 4}) {
		t.Fatalf("below threshold unhashable ran = %v, want [1 2 4]", ran)
	}

	// Crossing and above threshold (>16) mixed with hashable keys.
	ran = nil
	leave = EnterLayout()
	AfterLayout([]int{1}, func() { ran = append(ran, 100) })
	for i := range 20 {
		v := i
		AfterLayout(i, func() { ran = append(ran, v) })
	}
	AfterLayout([]int{2}, func() { ran = append(ran, 200) })
	AfterLayout(0, func() { ran = append(ran, 999) })
	leave()
	if len(ran) != 22 || ran[0] != 100 || ran[1] != 999 || ran[21] != 200 {
		t.Fatalf("above threshold unhashable ran = %v", ran)
	}
}

// BUG-19: SetLayoutDepth(0) leak recovery clears pending afterLayout commits
// and allows the Scope to be evicted instead of pinning it in activeByGID.
func TestSetLayoutDepthZeroClearsAfterLayout(t *testing.T) {
	aborted := 0
	_ = EnterLayout()
	for i := range 20 {
		AfterLayout(i, func() { aborted++ })
	}
	// Recover from leaked layout depth without calling leave().
	SetLayoutDepth(0)

	if s := peekScope(goroutineID()); s != nil {
		t.Fatalf("scope remained pinned after SetLayoutDepth(0): depth=%d pending=%d indexed=%v",
			s.layoutDepth, len(s.afterLayout), s.afterLayoutIndexed)
	}

	// Next layout must not run aborted commits.
	ran := 0
	leave := EnterLayout()
	AfterLayout("fresh", func() { ran++ })
	leave()
	if aborted != 0 || ran != 1 {
		t.Fatalf("aborted=%d ran=%d, want 0 and 1", aborted, ran)
	}
}

// PERF-27: ComparableKey fast-paths pointers and primitives with zero allocs.
func TestComparableKeyFastPaths(t *testing.T) {
	type ifaceBox struct{ v any }
	p := new(int)
	if !ComparableKey(nil) || !ComparableKey(p) || !ComparableKey("abc") || !ComparableKey(42) || !ComparableKey(ifaceBox{v: 1}) {
		t.Fatal("comparable keys reported false")
	}
	if ComparableKey([]int{1}) || ComparableKey(map[int]int{}) || ComparableKey(func() {}) || ComparableKey(ifaceBox{v: []int{1}}) {
		t.Fatal("uncomparable keys reported true")
	}
	var key any = p
	if allocs := testing.AllocsPerRun(100, func() {
		if !ComparableKey(key) {
			t.Fatal("pointer key not comparable")
		}
	}); allocs != 0 {
		t.Fatalf("ComparableKey(pointer) allocated %v times, want 0", allocs)
	}
}
