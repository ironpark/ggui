package textedit

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

// A document of mixed scripts, emoji and combining marks, 16 KiB long.
var benchDoc = func() string {
	line := "The quick brown fox — 빠른 갈색 여우 — 素早い茶色の狐 👩‍👩‍👧 é\n"
	return strings.Repeat(line, 16<<10/len(line))
}()

// Typing into the middle of the document, a key at a time, each one
// joining the undo step of the last. Putting the document back between
// runs is measured too; it costs little beside the typing.
func BenchmarkTyping(b *testing.B) {
	now := time.Unix(0, 0)
	e := Editor{Now: func() time.Time { return now }}
	mid := len(benchDoc) / 2
	b.ReportAllocs()
	for b.Loop() {
		e.SetText(benchDoc)
		e.MoveTo(e.Snap(mid), false)
		for _, r := range "hello, world" {
			e.Replace(string(r))
			now = now.Add(10 * time.Millisecond)
		}
	}
}

// Holding Backspace at the document's end: each press steps back over a
// cluster of the text the press before made, so what one costs is finding
// the clusters of a new string, the line the caret is on.
func BenchmarkBackspace(b *testing.B) {
	var e Editor
	b.ReportAllocs()
	for b.Loop() {
		if e.Caret < 64 {
			e.SetText(benchDoc)
			e.MoveTo(len(benchDoc), false)
		}
		e.Backspace(false)
	}
}

// Moving by word from one end of the document to the other.
func BenchmarkMoveByWord(b *testing.B) {
	var e Editor
	e.SetText(benchDoc)
	b.ReportAllocs()
	for b.Loop() {
		e.MoveTo(0, false)
		for e.Caret < len(e.Text) {
			e.MoveBy(1, true, false)
		}
	}
}

// Moving backward by word across a long single line (exercises runStart).
func BenchmarkMoveByWordBackward(b *testing.B) {
	line := strings.Repeat("The quick brown fox jumps over the lazy dog, fast! ", 40)
	var e Editor
	e.SetText(line)
	b.ReportAllocs()
	for b.Loop() {
		e.MoveTo(len(line), false)
		for e.Caret > 0 {
			e.MoveBy(-1, true, false)
		}
	}
}

// Non-coalesced edits in a 128 KiB document (exercises push / undo delta).
func BenchmarkEditLargeDocNoCoalesce(b *testing.B) {
	doc := strings.Repeat(benchDoc, 128<<10/len(benchDoc))
	now := time.Unix(0, 0)
	e := Editor{Now: func() time.Time { return now }}
	e.SetText(doc)
	e.MoveTo(e.Snap(len(doc)/2), false)
	b.ReportAllocs()
	for b.Loop() {
		now = now.Add(2 * time.Second)
		e.Replace("x")
		now = now.Add(2 * time.Second)
		e.Backspace(false)
	}
}

// Undoing and redoing a long history.
func BenchmarkUndoRedo(b *testing.B) {
	now := time.Unix(0, 0)
	e := Editor{Now: func() time.Time { return now }}
	e.SetText(benchDoc)
	for i := range 100 {
		e.MoveTo(e.Snap(i*97%len(e.Text)), false)
		e.Replace("x")
		now = now.Add(time.Second) // each its own step
	}
	b.ReportAllocs()
	for b.Loop() {
		for e.Undo() {
		}
		for e.Redo() {
		}
	}
}

// Typing a key at a time into a 1 MiB document, measuring besides what a
// keystroke allocates how many copies of the document stay alive between
// keystrokes: held-docs. The text and the start of the undo step are two;
// anything above that is the editor keeping a text it no longer needs.
func BenchmarkTypingHeld(b *testing.B) {
	doc := strings.Repeat(benchDoc, 1<<20/len(benchDoc))
	now := time.Unix(0, 0)
	e := &Editor{Now: func() time.Time { return now }}
	e.SetText(strings.Clone(doc))
	e.MoveTo(e.Snap(len(doc)/2), false)
	e.Replace("x")
	doc = "" //nolint:ineffassign // drop the document, so that only the editor can hold a copy
	b.ReportAllocs()
	for b.Loop() {
		e.Replace("x") // within undoCoalesce of the last: one undo step
	}
	b.StopTimer()
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	held := m.HeapAlloc
	n := len(e.Text)
	e = nil
	runtime.GC()
	runtime.ReadMemStats(&m)
	b.ReportMetric(float64(held-m.HeapAlloc)/float64(n), "held-docs")
}
