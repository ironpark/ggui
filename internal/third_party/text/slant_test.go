package text

import (
	"bytes"
	"image"
	"math"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

// inkCenter is the mean x of the ink in the rows of img from y0 to y1,
// in the coordinates of the layout: at is where img's corner lies.
func inkCenter(img image.Image, at image.Point, y0, y1 int) (float64, bool) {
	var sum, n float64
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		if ly := at.Y + y - b.Min.Y; ly < y0 || ly >= y1 {
			continue
		}
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x7fff {
				sum += float64(at.X + x - b.Min.X)
				n++
			}
		}
	}
	return sum / n, n > 0
}

// A face with a Slant leans its outlines to the right about the baseline:
// the top of a stem moves right, what is under the line left, the box of the glyph
// grows to hold it, and the text advances as far as it does upright.
func TestSlantLeansOutlines(t *testing.T) {
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	const size = 64
	upright := &GoTextFace{Source: src, Size: size}
	leaning := &GoTextFace{Source: src, Size: size, Slant: 0.25}

	if a, b := AdvanceAt("Hill", 4, upright), AdvanceAt("Hill", 4, leaning); a != b {
		t.Fatalf("advance upright %v, leaning %v: a slant must not change it", a, b)
	}

	glyph := func(f Face) LazyGlyph {
		gs := AppendLazyGlyphs(nil, "|", f, nil)
		if len(gs) != 1 || gs[0].Pixels() == nil {
			t.Fatalf("glyphs of the bar: %d", len(gs))
		}
		return gs[0]
	}
	u, l := glyph(upright), glyph(leaning)
	if u.ImageBounds.Dy() != l.ImageBounds.Dy() {
		t.Fatalf("height upright %d, leaning %d", u.ImageBounds.Dy(), l.ImageBounds.Dy())
	}
	if grew := l.ImageBounds.Dx() - u.ImageBounds.Dx(); grew < 8 || grew > 16 {
		t.Fatalf("the box grew by %d, want about a quarter of the stem's height", grew)
	}
	if got := l.Pixels().Bounds().Size(); got != l.ImageBounds.Size() {
		t.Fatalf("pixels %v for a box of %v", got, l.ImageBounds.Size())
	}

	// The stem at its top and at its foot, upright and leaning.
	top, foot := u.ImageBounds.Min.Y, u.ImageBounds.Max.Y
	at := func(g LazyGlyph, y0, y1 int) float64 {
		x, ok := inkCenter(g.Pixels(), g.ImageBounds.Min, y0, y1)
		if !ok {
			t.Fatalf("no ink in rows %d to %d", y0, y1)
		}
		return x
	}
	uTop, uFoot := at(u, top, top+4), at(u, foot-4, foot)
	lTop, lFoot := at(l, top, top+4), at(l, foot-4, foot)
	if d := uTop - uFoot; d < -0.5 || d > 0.5 {
		t.Fatalf("the upright stem leans by %v", d)
	}
	// A row moves by a quarter of how far it is above the baseline: the
	// foot of a bar that goes under the line moves left, and the row on
	// the baseline stays.
	baseline := upright.Metrics().HAscent
	if d, want := lFoot-uFoot, -0.25*(float64(foot)-2-baseline); d < want-1.5 || d > want+1.5 {
		t.Fatalf("the foot moved by %v, want about %v", d, want)
	}
	want := 0.25 * float64(foot-top-4)
	if d := lTop - lFoot; d < want-2 || d > want+2 {
		t.Fatalf("the top is %v right of the foot, want about %v", d, want)
	}

	// The upright face draws as before, from a cache of its own.
	again := glyph(upright)
	if again.ImageBounds != u.ImageBounds {
		t.Fatalf("upright box %v after the leaning one, was %v", again.ImageBounds, u.ImageBounds)
	}
	if x := at(again, top, top+4); x != uTop {
		t.Fatalf("upright top at %v after the leaning one, was %v", x, uTop)
	}
}

// Vertical text does not lean, and neither does a Slant that is no number.
func TestSlantLeavesTheRestUpright(t *testing.T) {
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	box := func(d Direction, slant float64) image.Rectangle {
		gs := AppendLazyGlyphs(nil, "l", &GoTextFace{Source: src, Size: 64, Direction: d, Slant: slant}, nil)
		if len(gs) != 1 {
			t.Fatalf("%d glyphs", len(gs))
		}
		return gs[0].ImageBounds
	}
	for _, d := range []Direction{DirectionLeftToRight, DirectionTopToBottomAndLeftToRight} {
		want := box(d, 0)
		for _, slant := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			if got := box(d, slant); got != want {
				t.Errorf("direction %v, slant %v: %v, want %v", d, slant, got, want)
			}
		}
	}
	if a, b := box(DirectionTopToBottomAndLeftToRight, 0), box(DirectionTopToBottomAndLeftToRight, 0.25); a != b {
		t.Errorf("vertical text is %v upright and %v leaning", a, b)
	}
}
