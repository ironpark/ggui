package text_test

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/third_party/text"
	"golang.org/x/image/font/gofont/goregular"
)

func mustTestFace(t *testing.T, size float64) text.Face {
	t.Helper()
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	return &text.GoTextFace{Source: src, Size: size}
}

func TestGlyphBatchMatchesDirectDraw(t *testing.T) {
	face := mustTestFace(t, 16)
	g1 := text.AppendLazyGlyphs(nil, "Hello", face, nil)
	g2 := text.AppendLazyGlyphs(nil, "World!", face, nil)

	red := color.RGBA{R: 220, G: 30, B: 30, A: 255}
	blue := color.RGBA{R: 20, G: 80, B: 220, A: 255}

	var op1, op2 text.DrawOptions
	op1.GeoM.Translate(4, 2)
	op1.ColorScale.ScaleWithColor(red)
	op2.GeoM.Translate(60, 12)
	op2.ColorScale.ScaleWithColor(blue)

	var cs1, cs2 ggfx.ColorScale
	cs1.ScaleWithColor(red)
	cs2.ScaleWithColor(blue)
	colors := []text.GlyphColor{{End: 2, Scale: cs1}, {End: len("Hello"), Scale: cs2}}
	var opCol text.DrawOptions
	opCol.GeoM.Translate(4, 26)

	var opRot text.DrawOptions
	opRot.GeoM.Rotate(0.25)
	opRot.GeoM.Translate(80, 20)
	opRot.ColorScale.ScaleWithColor(blue)

	direct := ggfx.NewImage(160, 64)
	text.DrawLazyGlyphs(direct, g1, &op1)
	text.DrawLazyGlyphs(direct, g2, &op2)
	if ok := text.DrawColoredGlyphs(direct, g1, &opCol, colors); !ok {
		t.Fatal("DrawColoredGlyphs returned false for valid colors slice")
	}
	text.DrawLazyGlyphs(direct, g2, &opRot)

	batched := ggfx.NewImage(160, 64)
	var b text.GlyphBatch
	b.AddLazyGlyphs(batched, g1, &op1)
	b.AddLazyGlyphs(batched, g2, &op2)
	if ok := b.AddColoredGlyphs(batched, g1, &opCol, []text.GlyphColor{{End: 1, Scale: cs1}}); ok {
		t.Fatal("AddColoredGlyphs returned true for truncated colors slice")
	}
	if ok := b.AddColoredGlyphs(batched, g1, &opCol, colors); !ok {
		t.Fatal("AddColoredGlyphs returned false for valid colors slice")
	}
	b.AddLazyGlyphs(batched, g2, &opRot)
	b.Flush(batched)

	wantPix := make([]byte, 4*160*64)
	gotPix := make([]byte, 4*160*64)
	direct.ReadPixels(wantPix)
	batched.ReadPixels(gotPix)
	if !bytes.Equal(gotPix, wantPix) {
		t.Fatal("GlyphBatch pixels differ from direct DrawLazyGlyphs/DrawColoredGlyphs")
	}
	var ink bool
	for i := 3; i < len(gotPix); i += 4 {
		if gotPix[i] != 0 {
			ink = true
			break
		}
	}
	if !ink {
		t.Fatal("GlyphBatch drew no visible pixels")
	}

	// Empty and nil flushes must be safe no-ops.
	var empty text.GlyphBatch
	empty.Flush(batched)
	empty.Flush(nil)
	empty.AddLazyGlyphs(nil, g1, &op1)
	empty.Flush(nil)
}
