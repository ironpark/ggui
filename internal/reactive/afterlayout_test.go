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
