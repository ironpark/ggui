package widget

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

// numbered is n lines, "line 0" on.
func numbered(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("line %d", i)
	}
	return out
}

func plainLine(s string) []TextSpan { return []TextSpan{Span(s)} }

// lineAt is the window point at byte b of the line at index, which must be
// in view.
func lineAt[T any, K comparable](t *testing.T, w *LinesWidget[T, K], index, b int) ggui.Point {
	t.Helper()
	for _, r := range w.rows {
		if r.index == index {
			return textAt(&r.text, r.rect, b)
		}
	}
	t.Fatalf("line %d is not in view: %d rows are", index, len(w.rows))
	return ggui.Point{}
}

func TestLinesBuildsOnlyTheLinesInView(t *testing.T) {
	t.Parallel()
	const n = 10000
	built := 0
	w := Lines(ggui.Const(numbered(n)), func(s string) []TextSpan {
		built++
		return plainLine(s)
	})
	p := ggui.NewProbe(Scroll(w), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	if w.pitch <= 0 {
		t.Fatalf("a line is %v high", w.pitch)
	}
	if got, want := w.list.rects, int(200/w.pitch)+2; len(got) > want {
		t.Fatalf("%d rows were laid out for a window of %d lines", len(got), want)
	}
	if built > 100 {
		t.Fatalf("line ran %d times for the first frame of %d lines", built, n)
	}
	if w.Len() != n {
		t.Fatalf("Len is %d, want %d", w.Len(), n)
	}
}

func TestLinesDragSelectsAcrossLines(t *testing.T) {
	t.Parallel()
	w := Lines(ggui.Const(numbered(20)), plainLine)
	p := ggui.NewProbe(Scroll(w), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	p.Press(lineAt(t, w, 1, 2))
	p.Move(lineAt(t, w, 3, 4))
	p.Release(lineAt(t, w, 3, 4))
	if got, want := w.SelectedText(), "ne 1\nline 2\nline"; got != want {
		t.Fatalf("the drag selected %q, want %q", got, want)
	}
	// Dragged back above where it began, the selection turns round.
	p.Press(lineAt(t, w, 3, 4))
	p.Move(lineAt(t, w, 2, 5))
	p.Release(lineAt(t, w, 2, 5))
	if got, want := w.SelectedText(), "2\nline"; got != want {
		t.Fatalf("the drag upward selected %q, want %q", got, want)
	}
	p.Key("cmd+c")
	if got := p.Clipboard().Read(); got != "2\nline" {
		t.Fatalf("copy put %q on the clipboard", got)
	}
	if p.Cursor() != ggui.CursorShapeText {
		t.Fatalf("the cursor over the lines is %v, want the text cursor", p.Cursor())
	}
	p.Key("escape")
	if w.HasSelection() {
		t.Fatal("Escape left the selection")
	}
}

func TestLinesSelectionHoldsThroughLinesOutOfView(t *testing.T) {
	t.Parallel()
	const n = 2000
	var ctl ScrollController
	w := Lines(ggui.Const(numbered(n)), plainLine)
	p := ggui.NewProbe(Scroll(w).Controller(&ctl), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	p.Click(lineAt(t, w, 2, 5))
	ctl.JumpTo(1500 * w.pitch)
	p.Frame()
	p.Frame()
	p.ClickWith(lineAt(t, w, 1502, 4), ggui.Mods{Shift: true})
	got := strings.Split(w.SelectedText(), "\n")
	if len(got) != 1501 || got[0] != "2" || got[1] != "line 3" || got[1500] != "line" {
		t.Fatalf("the Shift-click selected %d lines, from %q to %q; want 1501, from \"2\" to \"line\"", len(got), got[0], got[len(got)-1])
	}
	// The line the selection began in is no longer built, and is still
	// part of it when it scrolls back.
	ctl.JumpTo(0)
	p.Frame()
	p.Frame()
	if _, _, on, ok := w.selectionIn(2, "line 2"); !ok || !on {
		t.Fatal("the first selected line lost its selection out of view")
	}
	p.Key("cmd+a")
	if got := w.SelectedText(); strings.Count(got, "\n") != n-1 || !strings.HasSuffix(got, "line 1999") {
		t.Fatalf("select-all took %d lines", strings.Count(got, "\n")+1)
	}
}

func TestLinesDoubleAndTripleClick(t *testing.T) {
	t.Parallel()
	w := Lines(ggui.Const([]string{"alpha beta", "gamma delta"}), plainLine)
	p := ggui.NewProbe(w, ggui.Sz(300, 100))
	defer p.Close()
	p.Frame()
	at := lineAt(t, w, 1, 8)
	p.Click(at)
	p.Click(at)
	if got := w.SelectedText(); got != "delta" {
		t.Fatalf("a double click selected %q, want the word \"delta\"", got)
	}
	p.Click(at)
	if got := w.SelectedText(); got != "gamma delta" {
		t.Fatalf("a triple click selected %q, want the line", got)
	}
}

type entry struct {
	seq  int
	text string
}

func TestLinesKeyedKeepsTheSelectionOnItsLines(t *testing.T) {
	t.Parallel()
	var all []entry
	for i := range 10 {
		all = append(all, entry{seq: i, text: fmt.Sprintf("entry %d", i)})
	}
	items := ggui.State(all)
	w := LinesKeyed(items, func(e entry) int { return e.seq }, func(e entry) []TextSpan {
		return []TextSpan{Span("> ").Color(nil), Span(e.text)}
	})
	p := ggui.NewProbe(w, ggui.Sz(300, 400))
	defer p.Close()
	p.Frame()
	p.Press(lineAt(t, w, 5, 2))
	p.Move(lineAt(t, w, 6, 9))
	p.Release(lineAt(t, w, 6, 9))
	const want = "entry 5\n> entry 6"
	if got := w.SelectedText(); got != want {
		t.Fatalf("selected %q, want %q", got, want)
	}
	// A log that keeps its last lines drops the first as it takes more.
	reactive.Set(items, append(all[3:len(all):len(all)], entry{seq: 10, text: "entry 10"}))
	p.Frame()
	if got := w.SelectedText(); got != want {
		t.Fatalf("with three lines dropped above it the selection is %q, want %q", got, want)
	}
	reactive.Set(items, all[6:])
	p.Frame()
	if w.HasSelection() {
		t.Fatalf("the selection outlived the line it began in: %q", w.SelectedText())
	}
}

func TestLinesWrap(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("word ", 40)
	wrap := ggui.State(false)
	w := Lines(ggui.Const([]string{"short", long, "", "last"}), plainLine).BindWrap(wrap)
	p := ggui.NewProbe(Scroll(w), ggui.Sz(200, 400))
	defer p.Close()
	p.Frame()
	if got := w.rows[1].rect.Size.H; got != w.pitch {
		t.Fatalf("unwrapped, the long line is %v high, want one line of %v", got, w.pitch)
	}
	reactive.Set(wrap, true)
	p.Frame()
	p.Frame()
	if got := w.rows[1].rect.Size; got.H < 2*w.pitch || got.W > 200 {
		t.Fatalf("wrapped, the long line is %v, want several lines within 200", got)
	}
	if got := w.rows[2].rect.Size.H; got != w.pitch {
		t.Fatalf("an empty line is %v high, want a line of %v", got, w.pitch)
	}
	if got, want := w.rows[3].rect.Origin.Y, w.rows[2].rect.Origin.Y+w.pitch; got != want {
		t.Fatalf("the last line is at %v, want under the empty one at %v", got, want)
	}
}

func TestLinesAreAsWideAsTheWidestLineMet(t *testing.T) {
	t.Parallel()
	list := numbered(400)
	list[3] = strings.Repeat("wide ", 60)
	var ctl ScrollController
	w := Lines(ggui.Const(list), plainLine)
	p := ggui.NewProbe(Scroll(Scroll(w).Horizontal()).Controller(&ctl), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	wide := w.widest
	if wide <= 200 {
		t.Fatalf("the lines are %v wide, want the long line's width", wide)
	}
	ctl.JumpTo(300 * w.pitch)
	p.Frame()
	p.Frame()
	if w.rows[0].index < 200 {
		t.Fatalf("the window did not move: its first line is %d", w.rows[0].index)
	}
	if w.widest != wide {
		t.Fatalf("with the long line out of view the lines are %v wide, want still %v", w.widest, wide)
	}
}

func TestLinesDragPastTheWindowScrolls(t *testing.T) {
	t.Parallel()
	var ctl ScrollController
	w := Lines(ggui.Const(numbered(500)), plainLine)
	p := ggui.NewProbe(Scroll(w).Controller(&ctl), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	p.Press(lineAt(t, w, 1, 0))
	for i := range 20 {
		p.Move(ggui.Pt(40, 230+float64(i%2)))
	}
	if ctl.Offset() < 10*w.pitch {
		t.Fatalf("a drag below the window scrolled to %v, want %v or more", ctl.Offset(), 10*w.pitch)
	}
	p.Release(ggui.Pt(40, 230))
	if got := strings.Count(w.SelectedText(), "\n"); got < 15 {
		t.Fatalf("the drag selected %d lines, want those scrolled in too", got+1)
	}
}

// Read in the callback that changed the items, before a layout, the
// selection is of the lines as they now are.
func TestLinesSelectedTextFollowsTheItemsAtOnce(t *testing.T) {
	t.Parallel()
	items := ggui.State([]string{"a", "b"})
	w := LinesKeyed(items, func(s string) string { return s }, plainLine)
	p := ggui.NewProbe(w, ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	w.SelectAll()
	reactive.Set(items, []string{"c", "a", "b"})
	if got := w.SelectedText(); got != "a\nb" {
		t.Fatalf("with a line put above it the selection reads %q, want \"a\\nb\"", got)
	}

	// A line whose text changed under the selection is cut between
	// characters, not inside one.
	one := ggui.State([]string{"ab", "tail"})
	v := Lines(one, plainLine)
	q := ggui.NewProbe(v, ggui.Sz(200, 100))
	defer q.Close()
	q.Frame()
	q.Press(lineAt(t, v, 0, 0))
	q.Move(lineAt(t, v, 0, 2))
	q.Release(lineAt(t, v, 0, 2))
	reactive.Set(one, []string{"한", "tail"})
	if got := v.SelectedText(); got != "" && got != "한" {
		t.Fatalf("the selection of a line that changed reads %q, want whole characters", got)
	}
	q.Frame()
	if got := v.SelectedText(); got != "" && got != "한" {
		t.Fatalf("after a frame the selection reads %q, want whole characters", got)
	}
}

// Unwrapped, a row is a line high whatever its spans are set in, and its
// text is cut to it rather than drawn over the line below.
func TestLinesCutASpanTallerThanTheLine(t *testing.T) {
	t.Parallel()
	w := Lines(ggui.Const([]string{"BIG", "next"}), func(s string) []TextSpan {
		if s == "BIG" {
			return []TextSpan{Span(s).Size(64)}
		}
		return plainLine(s)
	})
	p := ggui.NewProbe(w, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	big, next := w.rows[0], w.rows[1]
	if big.rect.Size.H != w.pitch || next.rect.Origin.Y != w.pitch {
		t.Fatalf("the tall line is %v high and the next at %v, want a line of %v each", big.rect.Size.H, next.rect.Origin.Y, w.pitch)
	}
	if !big.over || next.over {
		t.Fatalf("cut: the tall line %v, the next %v; want the tall one alone", big.over, next.over)
	}
	// A click on the second row lands in it, not in the text above.
	p.Click(ggui.Pt(5, w.pitch+w.pitch/2))
	if w.anchor.index != 1 {
		t.Fatalf("a click on the second row landed in line %d", w.anchor.index)
	}
}

// Lines rebuilt in the place of others keep the selection, and another
// list in the place of one starts its width over.
func TestLinesAdoptAndStartTheirWidthOver(t *testing.T) {
	t.Parallel()
	wide := []entry{{seq: 1, text: strings.Repeat("wide ", 60)}, {seq: 2, text: "b"}}
	items := ggui.State(wide)
	build := func() *LinesWidget[entry, int] {
		return LinesKeyed(items, func(e entry) int { return e.seq }, func(e entry) []TextSpan { return plainLine(e.text) })
	}
	version := ggui.State(0)
	var cur *LinesWidget[entry, int]
	root := ggui.View(version, func(int) ggui.Widget {
		cur = build()
		return Scroll(Scroll(cur).Horizontal())
	})
	p := ggui.NewProbe(root, ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	first := cur
	first.SelectAll()
	if first.widest <= 200 {
		t.Fatalf("the lines are %v wide, want the long line's width", first.widest)
	}
	reactive.Set(version, 1)
	p.Frame()
	p.Frame()
	if cur == first {
		t.Fatal("the view did not rebuild the lines")
	}
	if got := cur.SelectedText(); !strings.HasSuffix(got, "\nb") || cur.widest != first.widest {
		t.Fatalf("rebuilt, the selection reads %q and the lines are %v wide; want them as they were, %v wide", got, cur.widest, first.widest)
	}
	// Another log: none of its lines is the one that was last.
	reactive.Set(items, []entry{{seq: 10, text: "x"}, {seq: 11, text: "y"}})
	p.Frame()
	p.Frame()
	if cur.widest > 200 {
		t.Fatalf("with another list in its place the lines are still %v wide", cur.widest)
	}
}

// Lines take the width they are given, so a press beside a short line
// lands in them; in a horizontal Scroll they are as wide as their lines,
// and what is around them does not reach past its window.
func TestLinesWidthGivenAndInAHorizontalScroll(t *testing.T) {
	t.Parallel()
	items := ggui.State([]entry{{seq: 1, text: "x"}, {seq: 2, text: "y"}})
	build := func() *LinesWidget[entry, int] {
		return LinesKeyed(items, func(e entry) int { return e.seq }, func(e entry) []TextSpan { return plainLine(e.text) })
	}
	given := build()
	p := ggui.NewProbe(Scroll(given), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	p.Click(ggui.Pt(150, 5))
	if !given.selected || given.anchor.index != 0 || given.anchor.at != 1 {
		t.Fatalf("a press beside a short line: selected %v at line %d offset %d, want the end of line 0", given.selected, given.anchor.index, given.anchor.at)
	}

	across := Scroll(Padding(build(), 8, 12)).Horizontal()
	q := ggui.NewProbe(Scroll(across), ggui.Sz(200, 100))
	defer q.Close()
	q.Frame()
	q.Frame()
	if reach := across.maxOffset(); reach != 0 {
		t.Fatalf("short lines in a padded horizontal Scroll leave %v to scroll, want none", reach)
	}
}
