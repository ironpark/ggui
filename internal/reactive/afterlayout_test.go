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
