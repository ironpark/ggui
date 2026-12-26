package text_test

import (
	"bytes"
	"image/color"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/third_party/text"
)

func glyphColor(end int, c color.Color) text.GlyphColor {
	g := text.GlyphColor{End: end}
	g.Scale.ScaleWithColor(c)
	return g
}

func pixels(img *ggfx.Image) []byte {
	b := img.Bounds()
	px := make([]byte, 4*b.Dx()*b.Dy())
	img.ReadPixels(px)
	return px
}

// Glyphs drawn as one in the colors of their text are those of each color
// drawn on their own in it, whatever order the glyphs come in: a color glyph
// has its own colors, and only the alpha of its text's.
func TestColoredGlyphsAreEachInTheirTextsColor(t *testing.T) {
	regular, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	colr, err := os.ReadFile(filepath.Join("testdata", "chromacheck-colr.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	colorSource, err := text.NewGoTextFaceSource(bytes.NewReader(colr))
	if err != nil {
		t.Fatal(err)
	}
	chain := func(dir text.Direction) text.Face {
		letters := text.NewLimitedFace(&text.GoTextFace{Source: regular, Size: 18, Direction: dir})
		letters.AddUnicodeRange(0, 0x2FFF)
		m, err := text.NewMultiFace(letters, &text.GoTextFace{Source: colorSource, Size: 24, Direction: dir})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}

	const s = "one \uE900 two\uE900 e\u0301te\u0301 end"
	// The first color glyph is of half-transparent text, the second not.
	colors := []text.GlyphColor{
		glyphColor(4, color.NRGBA{255, 0, 0, 255}),
		glyphColor(8, color.NRGBA{0, 255, 0, 128}),
		glyphColor(15, color.NRGBA{0, 0, 255, 255}),
		glyphColor(len(s), color.NRGBA{255, 255, 255, 64}),
	}
	const w, h = 240, 48
	for name, dir := range map[string]text.Direction{"left to right": text.DirectionLeftToRight, "right to left": text.DirectionRightToLeft} {
		glyphs := text.AppendLazyGlyphs(nil, s, chain(dir), nil)
		op := &text.DrawOptions{}
		op.GeoM.Scale(1.25, 1.25)
		op.GeoM.Translate(3.5, 4)
		dst := ggfx.NewImage(w, h)
		from := 0
		for _, c := range colors {
			var its []text.LazyGlyph
			for _, g := range glyphs {
				if from <= g.StartIndexInBytes && g.StartIndexInBytes < c.End {
					its = append(its, g)
				}
			}
			from = c.End
			one := *op
			one.ColorScale = c.Scale
			text.DrawLazyGlyphs(dst, its, &one)
		}
		want := pixels(dst)

		rng := rand.New(rand.NewPCG(1, 2))
		for _, order := range []string{"as shaped", "shuffled"} {
			// The options' own color is not drawn in, and they come back
			// as they were.
			op.ColorScale.Scale(0, 0, 0, .1)
			before := *op
			dst.Clear()
			if !text.DrawColoredGlyphs(dst, glyphs, op, colors) {
				t.Fatalf("%s, %s: not drawn", name, order)
			}
			if *op != before {
				t.Errorf("%s, %s: the options were changed", name, order)
			}
			if !bytes.Equal(pixels(dst), want) {
				t.Errorf("%s, %s: the picture is not that of each color on its own", name, order)
			}
			rng.Shuffle(len(glyphs), func(i, j int) { glyphs[i], glyphs[j] = glyphs[j], glyphs[i] })
		}
	}
}

// Glyphs that cannot each be in one color are not drawn at all, so that the
// caller can draw them another way.
func TestColoredGlyphsOfTwoColorsAreNotDrawn(t *testing.T) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	const s = "ab e\u0301"
	glyphs := text.AppendLazyGlyphs(nil, s, &text.GoTextFace{Source: src, Size: 18}, nil)
	dst := ggfx.NewImage(80, 32)
	for what, colors := range map[string][]text.GlyphColor{
		"a cluster cut in two":   {glyphColor(4, color.White), glyphColor(len(s), color.Black)},
		"text past the last one": {glyphColor(2, color.White)},
		"no colors":              nil,
	} {
		if text.DrawColoredGlyphs(dst, glyphs, nil, colors) {
			t.Errorf("%s: said to be drawn", what)
		}
		if px := pixels(dst); !bytes.Equal(px, make([]byte, len(px))) {
			t.Errorf("%s: something was drawn", what)
		}
	}
	if !text.DrawColoredGlyphs(dst, nil, nil, nil) {
		t.Error("no glyphs: not drawn")
	}
}
