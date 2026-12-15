package pixeltest_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/widget"
)

// The content of a clipped Box meets the inner edge of its border in any
// corner shape: there is no gap between the two for the box's own fill to
// show in. A squircle's inner edge is not a squircle of a smaller radius,
// and content clipped to one stopped short of the border at each corner's
// diagonal, by pixels of fill.
//
// Where the two antialiased edges share a pixel each covers part of it and
// up to a quarter of the fill is under both, in a round corner as in any
// other; that is not what this looks for.
func TestAClippedBoxMeetsItsBorderInAnyCornerShape(t *testing.T) {
	size := ggui.Sz(120, 120)
	green, blue, red := color.NRGBA{0, 255, 0, 255}, color.NRGBA{0, 0, 255, 255}, color.NRGBA{255, 0, 0, 255}
	for name, shape := range map[string]ggui.CornerShape{"round": ggui.CornerRound, "squircle": ggui.CornerSquircle, "superellipse 6": ggui.Superellipse(6)} {
		for _, k := range []ggui.Corners{ggui.AllCorners(44), {TopLeft: 50, TopRight: 12, BottomRight: 36}} {
			for _, bw := range []float64{1, 4, 10} {
				for _, scale := range []float64{1, 1.5, 2} {
					fill := painter(func(dst *ggui.Canvas, r ggui.Rect) { dst.FillRect(r.Grow(1), red) })
					box := widget.Box(fill).Size(100, 100).Fill(green).Border(bw, blue).Corners(k).Clip()
					p := ggui.NewProbe(widget.Align(ggui.Provide(ggui.CornerShapeKey, shape, box)).At(0.5, 0.5), size)
					img := uitest.Render(p, size, scale)
					p.Close()
					// A pixel that is mostly fill: more than the quarter
					// the shared edge leaves.
					shown := 0
					b := img.Bounds()
					for y := b.Min.Y; y < b.Max.Y; y++ {
						for x := b.Min.X; x < b.Max.X; x++ {
							if c := img.RGBAAt(x, y); c.G > 110 && c.A > 128 {
								shown++
							}
						}
					}
					if shown > 0 {
						t.Errorf("%s, corners %+v, border %v at scale %v: the box's fill shows in %d pixels between its border and its content", name, k, bw, scale, shown)
					}
				}
			}
		}
	}
}

// Clipped to the inside of a border, input is clipped to the rectangle
// inside it, and a border as wide as the box leaves nothing to paint in.
func TestClipRoundedInsetKeepsInputInsideTheBorder(t *testing.T) {
	size := ggui.Sz(100, 100)
	var got ggui.Rect
	w := painter(func(dst *ggui.Canvas, r ggui.Rect) {
		dst.ClipRoundedInset(r, ggui.AllCorners(30), 10, func(in *ggui.Canvas) {
			got = in.Visible(r)
			in.FillRect(r, color.White)
		})
	})
	p := ggui.NewProbe(w, size)
	img := uitest.Render(p, size, 1)
	p.Close()
	if want := ggui.Rct(ggui.Pt(10, 10), ggui.Sz(80, 80)); got != want {
		t.Fatalf("the content sees %v, want the inside of the border %v", got, want)
	}
	if a := img.RGBAAt(5, 50).A; a != 0 {
		t.Fatalf("the content was painted over the border, alpha %d at its middle", a)
	}
	if a := img.RGBAAt(50, 50).A; a != 255 {
		t.Fatalf("the content is not painted inside the border, alpha %d", a)
	}
	// The corner follows the outer shape 10 in: 12, 12 is inside the
	// rectangle and outside the rounded inner edge.
	if a := img.RGBAAt(12, 12).A; a > 40 {
		t.Fatalf("the corner inside the border is not rounded, alpha %d", a)
	}
}
