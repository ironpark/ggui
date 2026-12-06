package widget

import (
	"slices"
	"testing"

	"github.com/ironpark/ggui"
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
