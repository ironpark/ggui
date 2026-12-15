package pixeltest_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/widget"
)

// A span's box is its text with the padding around it: Pad makes the line
// that much room on either side of the text, the Background fills it, and
// the Border runs just inside its edge.
func TestASpansBoxCoversItsPadding(t *testing.T) {
	size := ggui.Sz(200, 40)
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	text := func(sp widget.TextSpan) *widget.RichTextWidget {
		return widget.RichText(widget.Span("ab "), sp, widget.Span(" cd")).Size(16).Color(color.White)
	}
	width := func(w ggui.Widget) float64 {
		return ggui.MeasureWidget(w, ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{}).W
	}
	plain, padded := text(widget.Span("code")), text(widget.Span("code").Pad(8, 2).Background(red).Border(1, blue).Radius(4))
	if got, want := width(padded), width(plain)+16; math.Abs(got-want) > 1e-6 {
		t.Fatalf("the padded paragraph is %v wide, want the plain one's %v and 16 of padding", got, want)
	}
	p := ggui.NewProbe(widget.Row(padded), size)
	defer p.Close()
	img := uitest.Render(p, size, 1)
	// The box is the red and blue there is: it starts with its border,
	// which is as wide as it was asked to be on every side, and holds 8
	// of padding before the first glyph's ink.
	box := image.Rectangle{}
	for y := range 40 {
		for x := range 200 {
			if c := img.RGBAAt(x, y); c.R > 128 && c.G < 100 || c.B > 128 && c.G < 100 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if box.Empty() {
		t.Fatal("no box was painted")
	}
	mid := (box.Min.Y + box.Max.Y) / 2
	if c := img.RGBAAt(box.Min.X, mid); c.B < 128 || c.R > 100 {
		t.Fatalf("the box's left edge is %v, want its blue border", c)
	}
	if c := img.RGBAAt(box.Max.X-1, mid); c.B < 128 || c.R > 100 {
		t.Fatalf("the box's right edge is %v, want its blue border", c)
	}
	ink := -1
	for x := box.Min.X; x < box.Max.X && ink < 0; x++ {
		for y := box.Min.Y; y < box.Max.Y; y++ {
			if c := img.RGBAAt(x, y); c.G > 128 {
				ink = x
				break
			}
		}
	}
	if got := ink - box.Min.X; got < 7 || got > 10 {
		t.Fatalf("the text's ink starts %d px into its box, want the 8 of its padding", got)
	}
}

// A padded span that a line break cuts is open at the cut, as CSS slices
// an inline box: the border runs along the top and bottom of both halves
// and closes the box only where the span starts and where it ends. It does
// wherever on the pixel grid a font's metrics put the box.
func TestAWrappedSpansBoxIsOpenWhereTheLineCutIt(t *testing.T) {
	const w, h = 130, 170
	size := ggui.Sz(w, h)
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	for _, shift := range []float64{0, 0.2, 0.35, 0.45, 0.5, 0.65, 0.8} {
		rich := widget.RichText(widget.Span("wrapped words in one long padded span").Pad(6, 2).Background(red).Border(2, blue).Radius(0)).
			Size(14).LineHeight(2.2).Color(red)
		p := ggui.NewProbe(widget.Padding(widget.Box(rich).Width(120), shift, 0, 0, shift), size)
		img := uitest.Render(p, size, 1)
		p.Close()
		// Each line of the box is a band of rows that are painted; within
		// a band the box runs from its first painted column to its last.
		painted := func(x, y int) bool { c := img.RGBAAt(x, y); return c.A > 128 }
		blueAt := func(x, y int) bool { c := img.RGBAAt(x, y); return c.B > 128 && c.R < 100 }
		type band struct{ top, bottom, left, right int }
		var bands []band
		for y := 0; y < h; {
			row := false
			for x := range w {
				row = row || painted(x, y)
			}
			if !row {
				y++
				continue
			}
			b := band{top: y, left: w, right: -1}
			for ; y < h; y++ {
				any := false
				for x := range w {
					if painted(x, y) {
						any = true
						b.left, b.right = min(b.left, x), max(b.right, x)
					}
				}
				if !any {
					break
				}
			}
			b.bottom = y
			bands = append(bands, b)
		}
		if len(bands) < 2 {
			t.Fatalf("shifted %v: %d lines of box, want the span wrapped: %+v", shift, len(bands), bands)
		}
		for i, b := range bands {
			mid := (b.top + b.bottom) / 2
			first, last := i == 0, i == len(bands)-1
			// An edge that falls within a pixel paints part of it, the
			// fill and the border both, so the first painted pixel may be
			// neither's colour: of the two pixels at an edge, a border two
			// wide covers one whole.
			if got := blueAt(b.left, mid) || blueAt(b.left+1, mid); got != first {
				t.Errorf("shifted %v, line %d: a border at its left end is %v, want %v", shift, i, got, first)
			}
			if got := blueAt(b.right, mid) || blueAt(b.right-1, mid); got != last {
				t.Errorf("shifted %v, line %d: a border at its right end is %v, want %v", shift, i, got, last)
			}
			// Along the top the border runs to both ends, cut or not.
			top := func(x int) bool { return blueAt(x, b.top) || blueAt(x, b.top+1) }
			if !top(b.left+3) || !top(b.right-3) {
				t.Errorf("shifted %v, line %d: the border does not run along its top", shift, i)
			}
		}
	}
}

// colourBox is the bounds of the pixels of img that keep.
func colourBox(img *image.RGBA, keep func(color.RGBA) bool) image.Rectangle {
	box := image.Rectangle{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if keep(img.RGBAAt(x, y)) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

// The box of a WidgetSpan is its widget's, not the text's beside it: a
// Background fills the widget's own size and no more with no Pad, and the
// padding around it with one, above and below as well as beside, which the
// line makes room for. It was the height of the font, whatever the widget.
func TestAWidgetSpansBoxIsItsWidgetsSize(t *testing.T) {
	size := ggui.Sz(200, 120)
	red, green := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 255, 0, 255}
	isRed := func(c color.RGBA) bool { return c.R > 128 && c.G < 100 && c.A > 128 }
	isGreen := func(c color.RGBA) bool { return c.G > 128 && c.R < 100 && c.A > 128 }
	for _, tall := range []bool{false, true} {
		h := 6.0
		if tall {
			h = 50
		}
		for _, pad := range [][2]float64{{-1, -1}, {0, 0}, {8, 5}, {3, -4}} {
			// A widget see-through but for a line around it, which its
			// box shows through: green on red.
			w := painter(func(dst *ggui.Canvas, r ggui.Rect) { dst.StrokeRoundRect(r, 0, 1, green) })
			chip := widget.WidgetSpan(widget.Box(w).Size(30, h)).Background(red).Radius(0)
			px, py := 0.0, 0.0
			if pad[0] >= 0 {
				chip = chip.Pad(pad[0], pad[1])
				px, py = pad[0], max(pad[1], 0)
			}
			rich := widget.RichText(widget.Span("ab "), chip, widget.Span(" cd")).Size(16).Color(color.NRGBA{0, 0, 255, 255})
			p := ggui.NewProbe(widget.Row(rich), size)
			img := uitest.Render(p, size, 1)
			p.Close()
			inner, box := colourBox(img, isGreen), colourBox(img, isRed).Union(colourBox(img, isGreen))
			if inner.Dx() != 30 || inner.Dy() != int(h) {
				t.Fatalf("height %v, pad %v: the widget is painted %v, want 30 by %v", h, pad, inner, h)
			}
			want := image.Rect(inner.Min.X-int(px), inner.Min.Y-int(py), inner.Max.X+int(px), inner.Max.Y+int(py))
			if box != want {
				t.Errorf("height %v, pad %v: the span's box is %v, want the widget's %v and its padding, %v", h, pad, box, inner, want)
			}
		}
	}
}
