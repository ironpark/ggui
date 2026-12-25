package text

import (
	"bytes"
	"testing"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// The advance a line's glyphs add up to is the one advanceAt finds for
// its end, which a MultiFace placed each face's run by.
func TestALinesGlyphsAdvanceAsAdvanceAtSays(t *testing.T) {
	for _, data := range [][]byte{goregular.TTF, gobold.TTF, gomono.TTF} {
		src, err := NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		for _, size := range []float64{11, 13.5, 26} {
			for _, dir := range []Direction{
				DirectionLeftToRight,
				DirectionRightToLeft,
				DirectionTopToBottomAndLeftToRight,
				DirectionTopToBottomAndRightToLeft,
			} {
				f := &GoTextFace{Source: src, Size: size, Direction: dir}
				for _, line := range []string{"", "a", "Hello, world", "fi fl ffi", "안녕하세요 세계", "日本語のテキスト", "é ä", "مرحبا بالعالم", "mixed مرحبا text", "tab\tand  spaces", "line\nbreak"} {
					_, got := f.appendLazyGlyphsForLineAdvance(nil, line, 0, 0, 0, glyphCull{})
					if want := f.advanceAt(line, len(line)); got != want {
						t.Errorf("%s at %v %v: glyphs advance %v, advanceAt %v", line, size, dir, got, want)
					}
				}
			}
		}
	}
}

// TestMultiAndFallbackLineAdvancer verifies that MultiFace (including nested)
// and FallbackFace implement lineAdvancer and return advances matching
// advanceAt without running a second shaping/advance pass.
func TestMultiAndFallbackLineAdvancer(t *testing.T) {
	regSrc, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	boldSrc, err := NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		t.Fatal(err)
	}
	monoSrc, err := NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		t.Fatal(err)
	}

	for _, dir := range []Direction{DirectionLeftToRight, DirectionRightToLeft} {
		for _, spacing := range []float64{0, 1.5} {
			primary := NewLimitedFace(&GoTextFace{Source: regSrc, Size: 15, Direction: dir, LetterSpacing: spacing})
			primary.AddUnicodeRange('a', 'z')
			primary.AddUnicodeRange(' ', ' ')

			bold := &GoTextFace{Source: boldSrc, Size: 17, Direction: dir, LetterSpacing: spacing}
			last := &GoTextFace{Source: monoSrc, Size: 14, Direction: dir, LetterSpacing: spacing}
			fb := NewFallbackFace(func(r rune) Face {
				if r >= 'A' && r <= 'Z' {
					return bold
				}
				return nil
			}, last)

			inner, err := NewMultiFace(primary, fb)
			if err != nil {
				t.Fatal(err)
			}
			outer, err := NewMultiFace(inner, last)
			if err != nil {
				t.Fatal(err)
			}

			for _, f := range []lineAdvancer{fb, inner, outer} {
				face := f.(Face)
				for _, line := range []string{"", "hello", "HELLO", "Hello 123 World!", "mixed 한글 ABC xyz"} {
					glyphs, got := f.appendLazyGlyphsForLineAdvance(nil, line, 0, 0, 0, glyphCull{})
					want := face.advanceAt(line, len(line))
					if got != want {
						t.Errorf("%T %q (dir=%v, spacing=%v): lineAdvancer=%v, advanceAt=%v", f, line, dir, spacing, got, want)
					}
					plain := face.appendLazyGlyphsForLine(nil, line, 0, 0, 0, glyphCull{})
					if len(glyphs) != len(plain) {
						t.Errorf("%T %q: len(glyphs)=%d, len(plain)=%d", f, line, len(glyphs), len(plain))
					}
				}
			}
		}
	}
}

// BenchmarkMultiFaceWithFallbackLine mirrors fontsys's fallback chain
// (MultiFace containing a FallbackFace).
func BenchmarkMultiFaceWithFallbackLine(b *testing.B) {
	latin, _ := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	bold, _ := NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	mono, _ := NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	primary := NewLimitedFace(&GoTextFace{Source: latin, Size: 13})
	primary.AddUnicodeRange('a', 'z')
	primary.AddUnicodeRange(' ', ' ')
	boldFace := &GoTextFace{Source: bold, Size: 13}
	fb := NewFallbackFace(func(r rune) Face {
		if r >= 'A' && r <= 'Z' {
			return boldFace
		}
		return nil
	}, &GoTextFace{Source: mono, Size: 13})
	m, err := NewMultiFace(primary, fb)
	if err != nil {
		b.Fatal(err)
	}
	line := "The Cache Keeps FALLBACK Sources Once 12345 And Draws Them."
	var glyphs []LazyGlyph
	glyphs = m.appendLazyGlyphsForLine(glyphs[:0], line, 0, 0, 0, glyphCull{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		glyphs = m.appendLazyGlyphsForLine(glyphs[:0], line, 0, 0, 0, glyphCull{})
	}
}

// BenchmarkMultiFaceLine lays a line out that two faces share, as Latin
// and Hangul in a fallback chain do, as each frame that draws it does.
func BenchmarkMultiFaceLine(b *testing.B) {
	latin, _ := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	fallback, _ := NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	m, err := NewMultiFace(&GoTextFace{Source: latin, Size: 13}, &GoTextFace{Source: fallback, Size: 13})
	if err != nil {
		b.Fatal(err)
	}
	line := "The cache keeps 日本語 sources once, その後 in the cache that read them 日本."
	var glyphs []LazyGlyph
	b.ReportAllocs()
	for b.Loop() {
		glyphs = m.appendLazyGlyphsForLine(glyphs[:0], line, 0, 0, 0, glyphCull{})
	}
}

// BenchmarkMultiFaceText lays a paragraph of two faces out as a draw does.
func BenchmarkMultiFaceText(b *testing.B) {
	latin, _ := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	fallback, _ := NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	m, err := NewMultiFace(&GoTextFace{Source: latin, Size: 13}, &GoTextFace{Source: fallback, Size: 13})
	if err != nil {
		b.Fatal(err)
	}
	text := "The cache keeps 日本語 sources once,\nその後 in the cache that read them 日本.\nand a third line of plain words"
	var glyphs []LazyGlyph
	b.ReportAllocs()
	for b.Loop() {
		glyphs = AppendLazyGlyphs(glyphs[:0], text, m, nil)
	}
}
