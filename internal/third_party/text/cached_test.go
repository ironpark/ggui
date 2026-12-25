package text_test

import (
	"bytes"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/third_party/text"
)

func TestCachedGlyphSize(t *testing.T) {
	if sz := unsafe.Sizeof(text.CachedGlyph{}); sz > 32 {
		t.Fatalf("unsafe.Sizeof(text.CachedGlyph{}) = %d, want <= 32", sz)
	}
}

func TestCachedGlyphPixelIdenticalToLazyGlyphs(t *testing.T) {
	regSrc, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	monoSrc, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		t.Fatal(err)
	}
	cjkData, err := os.ReadFile(filepath.Join("..", "..", "..", "assets", "testdata", "cjk-vf-subset.otf"))
	if err != nil {
		t.Fatal(err)
	}
	cjkSrc, err := text.NewGoTextFaceSource(bytes.NewReader(cjkData))
	if err != nil {
		t.Fatal(err)
	}
	colrData, err := os.ReadFile(filepath.Join("testdata", "chromacheck-colr.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	colrSrc, err := text.NewGoTextFaceSource(bytes.NewReader(colrData))
	if err != nil {
		t.Fatal(err)
	}

	regFace := &text.GoTextFace{Source: regSrc, Size: 15}
	smallSubpixelFace := &text.GoTextFace{Source: regSrc, Size: 13.5, LetterSpacing: 0.3}
	cjkFace := &text.GoTextFace{Source: cjkSrc, Size: 20}
	colrFace := &text.GoTextFace{Source: colrSrc, Size: 28}
	lazyFace := text.NewLazyFace(regFace, func() text.Face { return regFace })
	limFace := text.NewLimitedFace(regFace)
	limFace.AddUnicodeRange(' ', '~')
	multiPrimary, err := text.NewMultiFace(regFace, &text.GoTextFace{Source: monoSrc, Size: 15})
	if err != nil {
		t.Fatal(err)
	}

	makeOp := func(tx, ty, sx, sy, rot float64, c color.Color) *text.DrawOptions {
		op := &text.DrawOptions{}
		if sx != 1 || sy != 1 {
			op.GeoM.Scale(sx, sy)
		}
		if rot != 0 {
			op.GeoM.Rotate(rot)
		}
		op.GeoM.Translate(tx, ty)
		op.ColorScale.ScaleWithColor(c)
		return op
	}

	cases := []struct {
		name string
		face text.Face
		s    string
		op   *text.DrawOptions
		w, h int
	}{
		{"plain_latin", regFace, "The quick brown fox jumps over the lazy dog!", makeOp(4, 4, 1, 1, 0, color.RGBA{20, 40, 200, 255}), 360, 40},
		{"subpixel_offsets", smallSubpixelFace, "iiiii lllll AVATAR fi fl 0.12345", makeOp(3.25, 2.75, 1, 1, 0, color.RGBA{255, 80, 30, 180}), 260, 36},
		{"spaces_and_empty_bounds", regFace, "   a   b   c   ", makeOp(5, 5, 1, 1, 0, color.Black), 160, 36},
		{"spaces_only", regFace, "     ", makeOp(0, 0, 1, 1, 0, color.Black), 64, 32},
		{"empty_string", regFace, "", makeOp(0, 0, 1, 1, 0, color.Black), 32, 32},
		{"scaled_and_rotated", regFace, "Transformed Text", makeOp(40, 10, 1.25, 1.1, math.Pi/18, color.RGBA{10, 180, 90, 220}), 260, 90},
		{"partial_clip_cull", regFace, "Partially clipped offscreen text on both sides!", makeOp(-60, 4, 1, 1, 0, color.Black), 140, 32},
		{"multiline", regFace, "Line one\nLine two\r\nLine three", makeOp(4, 4, 1, 1, 0, color.Black), 140, 48},
		{"non_ascii_greek_cyrillic", regFace, "ΑΒΓΔ абвг café — “quotes”", makeOp(4, 4, 1, 1, 0, color.RGBA{80, 0, 120, 255}), 260, 40},
		{"cjk_hangul", cjkFace, "한글", makeOp(4, 4, 1, 1, 0, color.RGBA{0, 0, 0, 255}), 80, 40},
		{"colrv0_color_alpha", colrFace, "\uE900", makeOp(4, 4, 1, 1, 0, color.RGBA{255, 0, 0, 128}), 64, 64},
		{"lazy_face", lazyFace, "Lazy face test", makeOp(2, 2, 1, 1, 0, color.Black), 160, 32},
		{"limited_face", limFace, "Limited face test", makeOp(2, 2, 1, 1, 0, color.Black), 160, 32},
		{"multiface_primary_only", multiPrimary, "Primary face only!", makeOp(2, 2, 1, 1, 0, color.Black), 180, 32},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lazy := text.AppendLazyGlyphs(nil, tc.s, tc.face, nil)
			cached, ok := text.AppendCachedGlyphs(nil, tc.s, tc.face)
			if !ok {
				t.Fatalf("AppendCachedGlyphs(%q) returned ok=false, want true", tc.s)
			}
			// Verify empty-bounds glyphs (such as spaces) are skipped in CachedGlyph.
			nonEmpty := 0
			for _, lg := range lazy {
				if !lg.ImageBounds.Empty() {
					nonEmpty++
				}
			}
			if len(cached) != nonEmpty {
				t.Fatalf("len(cached)=%d, want %d non-empty glyphs (out of %d lazy glyphs)", len(cached), nonEmpty, len(lazy))
			}

			// Reuse the same destination image (cleared between draws) so GPU
			// atlas placement is identical even under rotation/scale transforms.
			dst := ggfx.NewImage(tc.w, tc.h)
			text.DrawLazyGlyphs(dst, lazy, tc.op)
			wantPx := make([]byte, tc.w*tc.h*4)
			dst.ReadPixels(wantPx)

			dst.Clear()
			text.DrawCachedGlyphs(dst, cached, tc.face, tc.op)
			gotPx := make([]byte, tc.w*tc.h*4)
			dst.ReadPixels(gotPx)
			if !bytes.Equal(gotPx, wantPx) {
				diff := 0
				for i := range wantPx {
					if gotPx[i] != wantPx[i] {
						diff++
					}
				}
				t.Fatalf("DrawCachedGlyphs differed from DrawLazyGlyphs in %d bytes", diff)
			}
		})
	}

	// Unsupported faces must return ok=false and leave dst at original length.
	goxFace := text.NewGoXFace(basicfont.Face7x13)
	if got, ok := text.AppendCachedGlyphs(nil, "hello", goxFace); ok || len(got) != 0 {
		t.Fatalf("GoXFace: got (len=%d, ok=%v), want (0, false)", len(got), ok)
	}
	fbFace := text.NewFallbackFace(func(rune) text.Face { return nil }, regFace)
	if got, ok := text.AppendCachedGlyphs(nil, "hello", fbFace); ok || len(got) != 0 {
		t.Fatalf("FallbackFace: got (len=%d, ok=%v), want (0, false)", len(got), ok)
	}
	// MultiFace requiring fallback face (index > 0) must return ok=false and restore dst.
	limOnlyA := text.NewLimitedFace(regFace)
	limOnlyA.AddUnicodeRange('a', 'a')
	multiFallback, err := text.NewMultiFace(limOnlyA, &text.GoTextFace{Source: monoSrc, Size: 15})
	if err != nil {
		t.Fatal(err)
	}
	prefix, ok := text.AppendCachedGlyphs(nil, "a", regFace)
	if !ok || len(prefix) != 1 {
		t.Fatalf("setup prefix failed: len=%d ok=%v", len(prefix), ok)
	}
	if got, ok := text.AppendCachedGlyphs(prefix, "ab", multiFallback); ok || len(got) != 1 {
		t.Fatalf("MultiFace fallback: got (len=%d, ok=%v), want (1, false)", len(got), ok)
	}
}

func BenchmarkAppendLazyGlyphs(b *testing.B) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		b.Fatal(err)
	}
	face := &text.GoTextFace{Source: src, Size: 14}
	s := "The quick brown fox jumps over the lazy dog, 0123456789, again and again."
	_ = text.AppendLazyGlyphs(nil, s, face, nil)
	var dst []text.LazyGlyph
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		dst = text.AppendLazyGlyphs(dst[:0], s, face, nil)
	}
}

func BenchmarkAppendCachedGlyphs(b *testing.B) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		b.Fatal(err)
	}
	face := &text.GoTextFace{Source: src, Size: 14}
	s := "The quick brown fox jumps over the lazy dog, 0123456789, again and again."
	_, _ = text.AppendCachedGlyphs(nil, s, face)
	var dst []text.CachedGlyph
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		dst, _ = text.AppendCachedGlyphs(dst[:0], s, face)
	}
}

func BenchmarkDrawLazyGlyphs(b *testing.B) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		b.Fatal(err)
	}
	face := &text.GoTextFace{Source: src, Size: 14}
	s := "The quick brown fox jumps over the lazy dog, 0123456789, again and again."
	glyphs := text.AppendLazyGlyphs(nil, s, face, nil)
	dst := ggfx.NewImage(512, 32)
	op := &text.DrawOptions{}
	op.ColorScale.ScaleWithColor(color.Black)
	text.DrawLazyGlyphs(dst, glyphs, op)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		text.DrawLazyGlyphs(dst, glyphs, op)
	}
}

func BenchmarkDrawCachedGlyphs(b *testing.B) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		b.Fatal(err)
	}
	face := &text.GoTextFace{Source: src, Size: 14}
	s := "The quick brown fox jumps over the lazy dog, 0123456789, again and again."
	glyphs, ok := text.AppendCachedGlyphs(nil, s, face)
	if !ok {
		b.Fatal("AppendCachedGlyphs returned false")
	}
	dst := ggfx.NewImage(512, 32)
	op := &text.DrawOptions{}
	op.ColorScale.ScaleWithColor(color.Black)
	text.DrawCachedGlyphs(dst, glyphs, face, op)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		text.DrawCachedGlyphs(dst, glyphs, face, op)
	}
}
