package widget

import (
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/reactive"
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
		if got := reactive.Peek(value); got != want {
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

// A single-line field shows a value with line breaks in it as one line, a
// space for each break: the value is not changed, and every caret position
// in it is where it is in that line, is found again from there, and is
// read at the offset it has in the line. The line was measured up to the
// first break and drawn on below it, and right-to-left text was laid out
// as paragraphs apart.
func TestASingleLineFieldShowsLineBreaksAsSpaces(t *testing.T) {
	// Not in parallel: what a field describes of itself is a global.
	ggui.SetAccessibilityDetail(true)
	defer ggui.SetAccessibilityDetail(false)
	for _, text := range []string{
		"ab\r\ncd\u2028ef\ngh\u0085ij\rkl\v\fmn\u2029",
		"\u05e9\u05dc\u05d5\u05dd\r\n\u05e2\u05d5\u05dc\u05dd\u2028abc",
		"\u05d0\u05d11\r\n2",
		"\r\n",
	} {
		w, p, value := editorProbe(t, text)
		// The line as it would be typed: one space a break.
		line := ""
		for at, l := range textlayout.Lines(text) {
			if at > 0 {
				line += " "
			}
			line += l
		}
		// Where an offset of the text is in that line, counted out: a
		// break is one byte of it, and an offset inside one its start.
		to := func(b int) int {
			d := 0
			for i := 0; i < b; d++ {
				n := max(grapheme.LineBreak(text, i), 1)
				if i+n > b {
					break
				}
				i += n
			}
			return d
		}
		if got := w.Layout(ggui.Loose(ggui.Sz(300, 100)), ggui.Env{}).H; got != w.height() {
			t.Fatalf("%q: the field is %v tall, want one line's %v", text, got, w.height())
		}
		same := TextInput(ggui.State(line))
		same.Layout(ggui.Loose(ggui.Sz(300, 100)), ggui.Env{})
		r, sr := w.wrap(w.ed.Text), same.wrap(same.ed.Text)
		if r.LineCount() != 1 || r.Span(0) != (textlayout.Span{Start: 0, End: len(text)}) {
			t.Fatalf("%q is laid out as %v, want one line of all of it", text, r.AllSpans())
		}
		for b := 0; ; b = grapheme.Next(text, b) {
			// Where it stands in the line typed with spaces, and found
			// again there: the very offset, where no other shares its x.
			x := w.xAt(r, 0, b)
			if want := same.xAt(sr, 0, to(b)); x != want {
				t.Fatalf("%q: the caret at %d stands at %v, in the line with spaces at %v", text, b, x, want)
			}
			got := w.indexOnLine(r, 0, x)
			if want := same.indexOnLine(sr, 0, x); to(got) != want {
				t.Fatalf("%q: x %v is offset %d, in the line with spaces %d", text, x, got, want)
			}
			if w.xAt(r, 0, got) != x {
				t.Fatalf("%q: the caret at %d, at x %v, is found at %d, which is elsewhere", text, b, x, got)
			}
			// Read where it is in the line.
			w.Select(b, b)
			if n := w.Describe(); n.Value != line || n.SelStart != to(b) || n.SelEnd != to(b) {
				t.Fatalf("%q: the caret at %d is read at %d to %d of %q, want %d of %q", text, b, n.SelStart, n.SelEnd, n.Value, to(b), line)
			}
			if b >= len(text) {
				break
			}
		}
		// Inside a break is its start, to a reader that counts the line.
		if at, n := grapheme.NextLineBreak(text, 0); n > 1 {
			w.Select(at+1, at+1)
			if got := w.Describe().SelStart; got != to(at) {
				t.Fatalf("%q: a caret inside its break at %d is read at %d, want the break's start %d", text, at, got, to(at))
			}
		}
		n := w.Describe()
		for _, run := range n.Runs {
			last := -1
			for _, st := range run.Stops {
				if st.Byte <= last || st.Byte > len(line) || st.Byte < len(line) && !utf8.RuneStart(line[st.Byte]) {
					t.Fatalf("%q: a stop at byte %d, after %d, is not at a character of %q", text, st.Byte, last, line)
				}
				last = st.Byte
			}
			if run.End != len(line) || last != len(line) {
				t.Fatalf("%q: the run ends at %d and its stops at %d, the line read at %d", text, run.End, last, len(line))
			}
		}
		// A composition is shown in the line, where the caret is.
		w.ed.MoveTo(len(text), false)
		end := w.xAt(r, 0, len(text))
		w.composition, w.compCaret = "\uc870\ud569", 3
		shown, caret := w.rendered()
		if got := w.xAt(w.wrap(shown), 0, caret); !(got > end) {
			t.Fatalf("%q: the caret in a composition stands at %v, the text ends at %v", text, got, end)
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
		if got := reactive.Peek(value); got != text[:last] {
			t.Fatalf("Backspace at the end of %q gave %q, want %q", text, got, text[:last])
		}
	}
}

// A field of one line whose value holds line breaks makes the line it
// shows once, not at each frame: painting it again allocates nothing, as
// painting the same line typed with spaces does not.
func TestASingleLineFieldWithLineBreaksPaintsWithoutAllocating(t *testing.T) {
	for _, text := range []string{"one two", "one\r\ntwo\u2028three\nfour"} {
		w := TextInput(ggui.State(text))
		p := ggui.NewProbe(w, ggui.Sz(300, 40))
		p.Frame()
		r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(300, 30))
		w.Paint(nil, r)
		if got := testing.AllocsPerRun(100, func() { w.Paint(nil, r) }); got != 0 {
			t.Errorf("%q: a paint allocates %v times, want none", text, got)
		}
		p.Close()
	}
}
