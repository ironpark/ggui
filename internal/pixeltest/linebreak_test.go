package pixeltest_test

import (
	"bytes"
	"image/color"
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
					laid := w.Layout(ggui.Loose(ggui.Sz(wrapW, 1000)), ggui.Env{})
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
