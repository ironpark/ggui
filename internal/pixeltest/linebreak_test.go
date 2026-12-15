package pixeltest_test

import (
	"bytes"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/widget"
)

// Each line break ends a line as "\n" does, and a "\r\n" ends one: text
// with any of them is as large as the same text with "\n" in its place,
// wraps as it does, and is drawn pixel for pixel as it is. The text was
// once measured up to the break and drawn on past it, over what was beside
// it and without wrapping.
func TestEveryLineBreakEndsALineAsALineFeedDoes(t *testing.T) {
	size := ggui.Sz(120, 120)
	texts := []string{"ab|cd efgh", "aaaa|bbbb cccc dddd", "one|two|", "|שלום עולם|abc"}
	widgets := map[string]func(s string) ggui.Widget{
		"Text":      func(s string) ggui.Widget { return widget.Text(s).Size(14).Color(color.White) },
		"RichText":  func(s string) ggui.Widget { return widget.RichText(widget.Span(s)).Size(14).Color(color.White) },
		"TextInput": func(s string) ggui.Widget { return widget.TextInput(ggui.State(s)).Multiline() },
	}
	for name, build := range widgets {
		for _, text := range texts {
			for _, wrapW := range []float64{120, 70} {
				render := func(brk string) (ggui.Size, []byte) {
					w := build(strings.ReplaceAll(text, "|", brk))
					laid := ggui.MeasureWidget(w, ggui.Loose(ggui.Sz(wrapW, 1000)), ggui.Env{})
					p := ggui.NewProbe(widget.Align(widget.Box(w).Width(wrapW)).At(0, 0), size)
					defer p.Close()
					return laid, uitest.Render(p, size, 1).Pix
				}
				wantSize, want := render("\n")
				for _, brk := range []string{"\v", "\f", "\r", "\r\n", "\u0085", "\u2028", "\u2029"} {
					gotSize, got := render(brk)
					if gotSize != wantSize {
						t.Errorf("%s %q with %q at %v: laid out %v, want %v as with a line feed", name, text, brk, wrapW, gotSize, wantSize)
					}
					if !bytes.Equal(got, want) {
						t.Errorf("%s %q with %q at %v: not drawn as with a line feed", name, text, brk, wrapW)
					}
				}
			}
		}
	}
}

// Text after a bidi paragraph separator in a line that is reordered is
// drawn: the ink reaches the end of the room the text was given, where it
// once stopped with the word before the separator.
func TestTextAfterABidiParagraphSeparatorIsDrawn(t *testing.T) {
	size := ggui.Sz(160, 40)
	for _, sep := range []string{"\x1c", "\x1d", "\x1e"} {
		w := widget.Text("\u05e9\u05dc\u05d5\u05dd" + sep + " world").Size(14).Color(color.White)
		laid := w.Layout(ggui.Loose(size), ggui.Env{})
		p := ggui.NewProbe(widget.Align(w).At(0, 0), size)
		img := uitest.Render(p, size, 1)
		p.Close()
		right := 0
		for y := range 40 {
			for x := range 160 {
				if img.RGBAAt(x, y).R > 128 {
					right = max(right, x)
				}
			}
		}
		if float64(right) < laid.W-6 || float64(right) > laid.W+1 {
			t.Errorf("with %q the text is laid out %v wide and its ink ends at %d", sep, laid.W, right)
		}
	}
}

// One line is one line to everything that draws or measures it: a line
// break in a string given to the Canvas is a space, so what DrawText and
// its kin draw is as wide as TextWidth says and as tall as one line, and
// FitText cuts the line that is drawn. The width was once of the text up
// to the break alone, and the rest was drawn below, over what was there.
func TestTheCanvasDrawsALineBreakAsASpace(t *testing.T) {
	size := ggui.Sz(200, 80)
	draw := func(paint func(dst *ggui.Canvas)) []byte {
		p := ggui.NewProbe(painter(func(dst *ggui.Canvas, _ ggui.Rect) { paint(dst) }), size)
		defer p.Close()
		return uitest.Render(p, size, 1).Pix
	}
	st := ggui.TextStyle{Size: 14, Color: color.White}
	for _, brk := range []string{"\n", "\v", "\f", "\r", "\r\n", "\u0085", "\u2028", "\u2029"} {
		s := "ab" + brk + "cd" + brk + brk + "efgh"
		// One space takes the break's place, whatever its length.
		want := strings.ReplaceAll(s, brk, " ")
		var widths [4]float64
		var fit [3]string
		measure := draw(func(dst *ggui.Canvas) {
			widths = [4]float64{dst.TextWidth(s, nil, 14), dst.TextWidth(want, nil, 14), dst.TextStyleWidth(s, st), dst.TextStyleWidth(want, st)}
			fit = [3]string{dst.FitText(s, nil, 14, 1000), dst.FitText(s, nil, 14, 40), dst.FitText(want, nil, 14, 40)}
		})
		_ = measure
		if widths[0] != widths[1] || widths[2] != widths[3] || widths[0] <= 0 {
			t.Errorf("%q: measured %v and %v wide, the line with spaces %v and %v", brk, widths[0], widths[2], widths[1], widths[3])
		}
		if fit[0] != s {
			t.Errorf("%q: text that fits came back as %q, want it as it was", brk, fit[0])
		}
		if fit[1] != fit[2] || !strings.HasSuffix(fit[1], "…") || strings.Contains(fit[1], brk) {
			t.Errorf("%q: cut short to %q, the line with spaces to %q", brk, fit[1], fit[2])
		}
		for name, paint := range map[string]func(dst *ggui.Canvas, s string){
			"DrawText":      func(dst *ggui.Canvas, s string) { dst.DrawText(s, nil, 14, ggui.Pt(4, 4), color.White) },
			"DrawTextStyle": func(dst *ggui.Canvas, s string) { dst.DrawTextStyle(s, st, ggui.Pt(4, 4)) },
			"DrawTextCells": func(dst *ggui.Canvas, s string) { dst.DrawTextCells(s, st, ggui.Pt(4, 4), 9) },
		} {
			got, line := draw(func(dst *ggui.Canvas) { paint(dst, s) }), draw(func(dst *ggui.Canvas) { paint(dst, want) })
			if !bytes.Equal(got, line) {
				t.Errorf("%s, %q: the text is not drawn as the one line with spaces in place of its breaks", name, brk)
			}
		}
	}
}

// HardLines splits text where a Text breaks it: at every line break, a
// "\r\n" as one, with the offset each line starts at.
func TestHardLinesSplitsWhereTextBreaks(t *testing.T) {
	type line struct {
		at int
		s  string
	}
	for s, want := range map[string][]line{
		"":                    {{0, ""}},
		"one":                 {{0, "one"}},
		"one\ntwo\n":          {{0, "one"}, {4, "two"}, {8, ""}},
		"a\r\nb\rc\r\r\nd":    {{0, "a"}, {3, "b"}, {5, "c"}, {7, ""}, {9, "d"}},
		"a\u2028b\u0085\fc\v": {{0, "a"}, {4, "b"}, {7, ""}, {8, "c"}, {10, ""}},
	} {
		var got []line
		for at, l := range ggui.HardLines(s) {
			got = append(got, line{at, l})
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q splits into %v, want %v", s, got, want)
		}
		// As many lines as a Text of it has.
		for at, l := range ggui.HardLines(s) {
			if s[at:at+len(l)] != l {
				t.Errorf("%q: line %q is not at %d", s, l, at)
			}
			break // and stopping early is no trouble
		}
	}
}

// A single-line field draws a value with line breaks in it as one line, a
// space for each break: pixel for pixel the field with those spaces typed
// in it, left-to-right text and right-to-left. The text past the first
// break was once drawn below the line, outside the field.
func TestASingleLineFieldDrawsLineBreaksAsSpaces(t *testing.T) {
	size := ggui.Sz(240, 80)
	render := func(s string) []byte {
		p := ggui.NewProbe(widget.Align(widget.Box(widget.TextInput(ggui.State(s))).Width(220)).At(0, 0), size)
		defer p.Close()
		return uitest.Render(p, size, 1).Pix
	}
	// The digits either side of a break are two numbers, as either side
	// of a space: a no-break space between them would make them one.
	for _, text := range []string{"ab|cd ef|gh", "|\u05e9\u05dc\u05d5\u05dd \u05e2\u05d5\u05dc\u05dd|abc|", "\u05d0\u05d11|2"} {
		for _, brk := range []string{"\n", "\v", "\f", "\r", "\r\n", "\u0085", "\u2028", "\u2029"} {
			got, want := render(strings.ReplaceAll(text, "|", brk)), render(strings.ReplaceAll(text, "|", " "))
			if !bytes.Equal(got, want) {
				t.Errorf("%q with %q for its breaks is not drawn as the line with spaces", text, brk)
			}
		}
	}
}
