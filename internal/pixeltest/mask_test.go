package pixeltest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/widget"
)

// Text filled with a gradient is the text's own shape, glyph edges and all,
// in the gradient's colours: every pixel is covered as the plain text
// covers it, none shows the colour the text was set in, and the fill runs
// across the line as it would across a box.
func TestMaskFillsTextWithAGradient(t *testing.T) {
	size := ggui.Sz(240, 60)
	green := color.NRGBA{0, 255, 0, 255}
	text := func() *widget.TextWidget { return widget.Text("Thinking hard").Size(32).Weight(700).Color(green) }
	sheen := ggui.LinearGradient(0, ggui.Stops(color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255})...)
	render := func(w ggui.Widget) *image.RGBA {
		p := ggui.NewProbe(widget.Row(w), size)
		defer p.Close()
		return uitest.Render(p, size, 2)
	}
	plain := render(text())
	masked := render(widget.Mask(text(), widget.EmptyBox().Gradient(sheen)))
	b := plain.Bounds()
	ink, left, right := 0, b.Max.X, b.Min.X
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			want, got := plain.RGBAAt(x, y), masked.RGBAAt(x, y)
			if d := int(got.A) - int(want.A); d > 3 || d < -3 {
				t.Fatalf("pixel %d,%d is covered %d masked and %d as plain text", x, y, got.A, want.A)
			}
			if got.G > 8 {
				t.Fatalf("pixel %d,%d shows the text's own colour: %v", x, y, got)
			}
			if got.A > 200 {
				ink++
				left, right = min(left, x), max(right, x)
			}
		}
	}
	if ink < 500 {
		t.Fatalf("%d pixels of ink, want a line of text", ink)
	}
	// The gradient runs left to right over the text's width: red where
	// the line starts and blue where it ends.
	redAt, blueAt := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		if c := masked.RGBAAt(left, y); c.A > 200 && c.R > c.B {
			redAt++
		}
		if c := masked.RGBAAt(right, y); c.A > 200 && c.B > c.R {
			blueAt++
		}
	}
	if redAt == 0 || blueAt == 0 {
		t.Fatalf("the text starts red on %d rows and ends blue on %d, want both", redAt, blueAt)
	}
}

// What is masked is still there for a reader and a pointer: the shape and
// the fill register what they would register unmasked, whether or not
// there is anything to draw into.
func TestMaskKeepsWhatItsPartsRegister(t *testing.T) {
	tapped := 0
	shape := widget.Text("Send").Size(20)
	fill := widget.Tap(widget.EmptyBox().Fill(color.White), func(ggui.UI) { tapped++ })
	p := ggui.NewProbe(widget.Row(widget.Mask(shape, fill)), ggui.Sz(120, 40))
	defer p.Close()
	read := func() bool { _, ok := p.Semantics().Find(ggui.RoleText, "Send"); return ok }
	if !read() {
		t.Fatal("the masked text is not there to be read")
	}
	p.Click(ggui.Pt(10, 10))
	if tapped != 1 {
		t.Fatalf("the fill under the mask took %d taps, want 1", tapped)
	}
	// Painted for real, both are still registered.
	uitest.Render(p, ggui.Sz(120, 40), 1)
	p.Click(ggui.Pt(10, 10))
	if !read() || tapped != 2 {
		t.Fatalf("once drawn the text is read: %v, and the fill took %d taps, want 2", read(), tapped)
	}
}
