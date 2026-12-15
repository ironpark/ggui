//go:build ggui_debug

package reactive

import (
	"strings"
	"testing"
)

// offThread runs fn on a goroutine of its own and returns what it panicked
// with, or nil.
func offThread(fn func()) any {
	caught := make(chan any, 1)
	go func() {
		defer func() { caught <- recover() }()
		fn()
	}()
	return <-caught
}

func TestOffThreadWriteIsReported(t *testing.T) {
	rt := NewRuntime()
	MarkUIThread(rt)
	t.Cleanup(func() { UnmarkUIThread(rt) })

	var inTree *StateValue[int]
	dispose := rt.Root(func() { inTree = State(0) })
	defer dispose()
	Set(inTree, 1) // the UI goroutine: nothing to report
	if Peek(inTree) != 1 {
		t.Fatalf("a write on the UI goroutine did not land")
	}

	got := offThread(func() { Set(inTree, 2) })
	if got == nil {
		t.Fatal("a Set from another goroutine was not reported")
	}
	if msg, _ := got.(string); !strings.Contains(msg, "App.Post") {
		t.Fatalf("the panic does not say what to do instead: %v", got)
	}
	if offThread(func() { Peek(inTree) }) == nil {
		t.Fatal("a Get from another goroutine was not reported")
	}
	// What the worker makes for itself is its own.
	if v := offThread(func() { Set(State(0), 1) }); v != nil {
		t.Fatalf("a worker's own state was reported: %v", v)
	}
}

func TestWriteBeforeAnyFrameIsAllowed(t *testing.T) {
	s := State(0)
	if v := offThread(func() { Set(s, 1) }); v != nil {
		t.Fatalf("a write before the first frame was reported: %v", v)
	}
}

func TestUnmarkedRuntimeIsNotChecked(t *testing.T) {
	rt := NewRuntime()
	s := State(0)
	MarkUIThread(rt)
	UnmarkUIThread(rt)
	if v := offThread(func() { Set(s, 1) }); v != nil {
		t.Fatalf("a write after the frames ended was reported: %v", v)
	}
}

func TestRuntimesAreCheckedApart(t *testing.T) {
	// Another goroutine's runtime, marked by its own frames, does not
	// make this goroutine's state its own.
	var theirs *StateValue[int]
	done := make(chan *Runtime)
	go func() {
		rt := NewRuntime()
		MarkUIThread(rt)
		rt.Root(func() { theirs = State(0) })
		done <- rt
	}()
	rt := <-done
	defer UnmarkUIThread(rt)
	mine := State(0)
	Set(mine, 1)
	if v := offThread(func() { Set(theirs, 1) }); v == nil {
		t.Fatal("a write to another runtime's state was not reported")
	}
}
