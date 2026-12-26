package pixeltest_test

import (
	"bytes"
	"image/color"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/widget"
)

// colorWords colours the words of s, which are two spaces apart, in turn, each
// with the space after it: no glyph is near where a colour ends.
func colorWords(s string) []widget.TextColor {
	palette := []color.Color{color.NRGBA{255, 90, 90, 255}, color.NRGBA{90, 255, 90, 255}, color.NRGBA{90, 90, 255, 128}}
	var out []widget.TextColor
	at, n := 0, 0
	for word := range strings.FieldsSeq(s) {
		at += strings.Index(s[at:], word)
		end := min(at+len(word)+1, len(s))
		// Every fourth word is left out: it has the style's colour.
		if n%4 != 3 {
			out = append(out, widget.TextColor{Start: at, End: end, Color: palette[n%4]})
		}
		at, n = end, n+1
	}
	return out
}

// A multiline field draws a line of several colours glyph by glyph, and a
// field of one line draws it whole for each colour, clipped to where that
// stands. Where no glyph is at the edge of another colour the two are one
// picture: at any display scale, on a wrapped line, and over a selection.
func TestALineOfColorsIsDrawnAsClippedToEach(t *testing.T) {
	const pitch = 24 // a whole pixel at each scale
	font := ggui.MustFont(gomono.TTF).NoFallback()
	st := ggui.TextStyle{Font: font, Size: 15, LineHeight: pitch / 15., Color: color.White}
	size := ggui.Sz(200, 3*pitch)
	// The first line is wrapped after "is": 22 cells of 9 are in 200.
	lines := []string{"the  quick  fox  is", "over  the  lazy  dog", "e\u0301te\u0301  of  ->  !=  42"}
	s := lines[0] + "  " + lines[1] + "\n" + lines[2]
	starts := []int{0, len(lines[0]) + 2, len(lines[0]) + len(lines[1]) + 3}
	colors := colorWords(s)

	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		render := func(w *widget.TextInputWidget, y float64, selected bool) []byte {
			p := ggui.NewProbe(widget.Padding(widget.Box(w).Width(size.W), y, 0, 0, 0), size)
			defer p.Close()
			p.SetScale(scale)
			p.Frame()
			if selected {
				p.Click(ggui.Pt(10, y+8))
				if w.Select(4, 14); !w.Focused() {
					t.Fatal("the field took no focus")
				}
			}
			return uitest.Render(p, size, scale).Pix
		}
		field := func(s string, colors []widget.TextColor) *widget.TextInputWidget {
			return widget.TextInput(ggui.State(s)).Style(st).Colors(func(string) []widget.TextColor { return colors })
		}
		want := make([]byte, len(render(field("", nil), 0, false)))
		for i, line := range lines {
			var its []widget.TextColor
			for _, c := range colors {
				if from := c.Start - starts[i]; from >= 0 && from < len(line) {
					its = append(its, widget.TextColor{Start: from, End: min(c.End-starts[i], len(line)), Color: c.Color})
				}
			}
			for j, v := range render(field(line, its), float64(i*pitch), false) {
				want[j] = max(want[j], v)
			}
			if !bytes.Equal(render(field(line, its).Multiline(), 0, true), render(field(line, its), 0, true)) {
				t.Errorf("at scale %v %q, partly selected, is not drawn as clipped to each colour", scale, line)
			}
		}
		if !bytes.Equal(render(field(s, colors).Multiline(), 0, false), want) {
			t.Errorf("at scale %v lines of colours are not drawn as clipped to each", scale)
		}
	}
}

// A glyph that reaches past where its colour ends, as an italic f does over
// the space after it, is all in its own colour in a multiline field. It was
// once drawn whole in each colour of the line, clipped to it, and so had
// its end in the next one's.
func TestAnOverhangingGlyphKeepsItsColor(t *testing.T) {
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	size := ggui.Sz(120, 60)
	st := ggui.TextStyle{Font: ggui.MustFont(goitalic.TTF).NoFallback(), Size: 40, Color: blue}
	w := widget.TextInput(ggui.State("f  f")).Multiline().Style(st).Colors(func(string) []widget.TextColor {
		return []widget.TextColor{{Start: 0, End: 1, Color: red}}
	})
	p := ggui.NewProbe(w, size)
	defer p.Close()
	img := uitest.Render(p, size, 1)
	advance := int(ggui.MeasureWidget(widget.Text("f").Style(st), ggui.Loose(size), ggui.Env{}).W)
	over := 0
	for y := range img.Bounds().Dy() {
		// The second f leans back no further than its own advance.
		for x := range 2 * advance {
			switch c := img.RGBAAt(x, y); {
			case c.B > 0:
				t.Fatalf("the red f has %v at %d,%d, past its advance of %d", c, x, y, advance)
			case c.R > 0 && x > advance:
				over++
			}
		}
	}
	if over == 0 {
		t.Fatal("the f does not reach past its advance: nothing is tested")
	}
}
