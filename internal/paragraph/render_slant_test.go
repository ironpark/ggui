package paragraph

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"os"
	"testing"

	"golang.org/x/image/font/gofont/goitalic"

	"github.com/ironpark/ggui/internal/fontsys"
)

// rowInk is the mean x of what img has drawn in row y.
func rowInk(img *image.RGBA, y int) (float64, bool) {
	var sum, n float64
	for x := range img.Bounds().Dx() {
		a := float64(img.RGBAAt(x, y).A)
		sum, n = sum+a*float64(x), n+a
	}
	return sum / n, n > 0
}

// Render leans the fallbacks of an italic as the paragraph painted by the
// GPU does, leaves the italic's own glyphs as they are, and cuts nothing off.
func TestRenderLeansAnItalicsFallbacks(t *testing.T) {
	serialFontConfig(t)
	cjk, err := os.ReadFile("../../assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	draw := func(s string, italic bool) *image.RGBA {
		f, err := fontsys.Load(goitalic.TTF)
		if err != nil {
			t.Fatal(err)
		}
		fb, err := fontsys.Load(cjk)
		if err != nil {
			t.Fatal(err)
		}
		f.AddFallbacks(fb)
		if italic {
			f.SetItalic()
		}
		return Render(s, Style{Font: f, Size: 64, Weight: 400, LineHeight: 1.5}, color.Black, 0)
	}
	if a, b := draw("fi", false), draw("fi", true); !bytes.Equal(a.Pix, b.Pix) {
		t.Error("the italic's own glyphs changed")
	}
	// Each row moves by a quarter of how far it is above the baseline, so
	// from one to the next by a quarter of a pixel, all in the picture.
	up, lean := draw("\ud55c", false), draw("\ud55c", true)
	first, last, moved := -1, 0, map[int]float64{}
	for y := range up.Bounds().Dy() {
		a, inA := rowInk(up, y)
		b, inB := rowInk(lean, y)
		if inA != inB {
			t.Fatalf("row %d has ink %v upright and %v leaning", y, inA, inB)
		}
		if inA {
			if first < 0 {
				first = y
			}
			last, moved[y] = y, b-a
		}
	}
	if first < 0 {
		t.Fatal("nothing drawn")
	}
	want := fontsys.ObliqueSlant * float64(last-first)
	if got := moved[first] - moved[last]; math.Abs(got-want) > 1 {
		t.Fatalf("the top moved %v further than the foot, want %v", got, want)
	}
}
