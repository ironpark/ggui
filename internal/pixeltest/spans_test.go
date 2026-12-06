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
	width := func(w ggui.Widget) float64 { return w.Layout(ggui.Loose(ggui.Sz(1000, 1000)), ggui.Env{}).W }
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
// and closes the box only where the span starts and where it ends.
func TestAWrappedSpansBoxIsOpenWhereTheLineCutIt(t *testing.T) {
	size := ggui.Sz(120, 160)
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	rich := widget.RichText(widget.Span("wrapped words in one long padded span").Pad(6, 2).Background(red).Border(2, blue).Radius(0)).
		Size(14).LineHeight(2.2).Color(red)
	p := ggui.NewProbe(widget.Box(rich).Width(120), size)
	defer p.Close()
	img := uitest.Render(p, size, 1)
	// Each line of the box is a band of rows that are painted; within a
	// band the box runs from its first painted column to its last.
	painted := func(x, y int) bool { c := img.RGBAAt(x, y); return c.A > 128 }
	blueAt := func(x, y int) bool { c := img.RGBAAt(x, y); return c.B > 128 && c.R < 100 }
	type band struct{ top, bottom, left, right int }
	var bands []band
	for y := 0; y < 160; {
		row := false
		for x := range 120 {
			row = row || painted(x, y)
		}
		if !row {
			y++
			continue
		}
		b := band{top: y, left: 120, right: -1}
		for ; y < 160; y++ {
			any := false
			for x := range 120 {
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
		t.Fatalf("%d lines of box, want the span wrapped: %+v", len(bands), bands)
	}
	for i, b := range bands {
		mid := (b.top + b.bottom) / 2
		first, last := i == 0, i == len(bands)-1
		if got := blueAt(b.left, mid); got != first {
			t.Errorf("line %d: a border at its left end is %v, want %v", i, got, first)
		}
		if got := blueAt(b.right, mid); got != last {
			t.Errorf("line %d: a border at its right end is %v, want %v", i, got, last)
		}
		// Along the top the border runs to both ends, cut or not.
		if !blueAt(b.left+3, b.top) || !blueAt(b.right-3, b.top) {
			t.Errorf("line %d: the border does not run along its top", i)
		}
	}
}
