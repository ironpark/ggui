package widget

import (
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/textlayout"
)

// A field breaks its lines at every line break, a "\r\n" once: it counts
// them so with and without its line table, a triple click selects what is
// between two of them, and a paste brings each in as the one line break a
// field writes, or as a space where there is one line.
func TestTextInputBreaksAtEveryLineBreak(t *testing.T) {
	t.Parallel()
	useFakeIME(t)
	const text = "first\r\nsecond line\u2028third\rfourth\ffifth"
	want := textlayout.BreakSpans("first\nsecond line\nthird\nfourth\nfifth")
	for i := range want[1:] { // the breaks are longer than a "\n"
		want[i+1].Start += []int{1, 3, 3, 3}[i]
		want[i+1].End += []int{1, 3, 3, 3}[i]
	}
	w := TextInput(ggui.State(text)).Multiline().NoWrap()
	if got := w.spans(w.ed.Text); !slices.Equal(got, want) {
		t.Fatalf("the lines are %v, want %v", got, want)
	}
	// As tall as the same lines a "\n" apart, counted without the table.
	lf := TextInput(ggui.State("first\nsecond line\nthird\nfourth\nfifth")).Multiline().NoWrap()
	loose := ggui.Loose(ggui.Sz(300, ggui.Unbounded))
	if got, want := w.Layout(loose, ggui.Env{}).H, lf.Layout(loose, ggui.Env{}).H; got != want {
		t.Fatalf("the field is %v tall, want the %v of its five lines", got, want)
	}
	p := ggui.NewProbe(w, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	at := ggui.Pt(w.advance("sec"), w.spacing()+5)
	for range 3 {
		p.Click(at)
	}
	if got := w.ed.Selected(); got != "second line" {
		t.Fatalf("triple-click selected %q, want the second line", got)
	}
	for multiline, want := range map[bool]string{true: "one\ntwo\nthree\nfour\n", false: "one two three four "} {
		_, p, value := editorProbe(t, "", func(w *TextInputWidget) {
			if multiline {
				w.Multiline()
			}
		})
		p.Clipboard().Write("one\r\ntwo\u2028three\u0085four\v")
		p.Key("cmd+v")
		if got := ggui.Untrack(value.Get); got != want {
			t.Fatalf("multiline %v: paste gave %q, want %q", multiline, got, want)
		}
	}
	if got := placeholderLines("a\r\nb\u2029c", true); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("a placeholder's lines are %q", got)
	}
	if got := placeholderLines("a\r\nb\u2029c", false); !slices.Equal(got, []string{"a b c"}) {
		t.Fatalf("a placeholder on one line is %q", got)
	}
}

// A single-line field shows a value with line breaks in it as one line,
// each break a space as long in bytes as itself: the value is not changed,
// and every offset in it is the same offset in what is measured, drawn,
// hit and read. The line was measured up to the first break and drawn on
// below it, and right-to-left text was laid out as paragraphs apart.
func TestASingleLineFieldShowsLineBreaksAsSpaces(t *testing.T) {
	// Not in parallel: what a field describes of itself is a global.
	ggui.SetAccessibilityDetail(true)
	defer ggui.SetAccessibilityDetail(false)
	for _, text := range []string{
		"ab\r\ncd\u2028ef\ngh\u0085ij\rkl\v\fmn\u2029",
		"\u05e9\u05dc\u05d5\u05dd\r\n\u05e2\u05d5\u05dc\u05dd\u2028abc",
		"\n",
	} {
		w, p, value := editorProbe(t, text)
		line := textlayout.OneLine(text)
		if len(line) != len(text) || textlayout.LineCount(line) != 1 {
			t.Fatalf("%q as one line is %q", text, line)
		}
		if got := w.Layout(ggui.Loose(ggui.Sz(300, 100)), ggui.Env{}).H; got != w.height() {
			t.Fatalf("%q: the field is %v tall, want one line's %v", text, got, w.height())
		}
		// As wide as the line with the spaces typed in it, at every
		// caret position, and each position is found again from its x.
		same := TextInput(ggui.State(line))
		same.Layout(ggui.Loose(ggui.Sz(300, 100)), ggui.Env{})
		r, sr := w.wrap(w.ed.Text), same.wrap(same.ed.Text)
		if len(r.Spans) != 1 || r.Spans[0] != (textlayout.Span{Start: 0, End: len(text)}) {
			t.Fatalf("%q is laid out as %v, want one line of all of it", text, r.Spans)
		}
		for b := 0; ; b = grapheme.Next(text, b) {
			x := w.xAt(r, 0, b)
			if want := same.xAt(sr, 0, b); x != want {
				t.Fatalf("%q: the caret at %d stands at %v, in the line with spaces at %v", text, b, x, want)
			}
			if got, want := w.indexOnLine(r, 0, x), same.indexOnLine(sr, 0, x); got != want {
				t.Fatalf("%q: x %v is offset %d, in the line with spaces %d", text, x, got, want)
			}
			if b >= len(text) {
				break
			}
		}
		// Read as the line shown, with a stop at each of its characters.
		n := w.Describe()
		if n.Value != line {
			t.Fatalf("%q is read as %q, want %q", text, n.Value, line)
		}
		for _, run := range n.Runs {
			for _, st := range run.Stops {
				if st.Byte > len(n.Value) || st.Byte < len(n.Value) && !utf8.RuneStart(n.Value[st.Byte]) {
					t.Fatalf("%q: a stop at byte %d is not at a character of %q", text, st.Byte, n.Value)
				}
			}
		}
		// A composition is shown in the line, wherever the caret is.
		w.ed.MoveTo(len(text), false)
		w.composition, w.compCaret = "\uc870\ud569", 3
		shown, caret := w.rendered()
		if got := w.xAt(w.wrap(shown), 0, caret); !(got > 0) {
			t.Fatalf("%q: the caret in a composition stands at %v", text, got)
		}
		w.composition, w.compCaret = "", 0
		// Three clicks select the line, which is all of the text.
		for range 3 {
			p.Click(ggui.Pt(20, 5))
		}
		if got := w.ed.Selected(); got != text {
			t.Fatalf("%q: a triple click selected %q, want all of it", text, got)
		}
		// An edit changes what it edits and no more: the other breaks
		// stay in the value as they were.
		p.Key("end", "backspace")
		last := 0
		for b := 0; b < len(text); b = grapheme.Next(text, b) {
			last = b
		}
		if got := ggui.Untrack(value.Get); got != text[:last] {
			t.Fatalf("Backspace at the end of %q gave %q, want %q", text, got, text[:last])
		}
	}
}
