package text

import (
	"bytes"
	"testing"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// measuredFace counts how many times it is measured.
type measuredFace struct {
	Face
	measures *int
}

func (f measuredFace) advanceAt(text string, indexInBytes int) float64 {
	*f.measures++
	return f.Face.advanceAt(text, indexInBytes)
}

func goTextFace(t *testing.T, ttf []byte, size float64) *GoTextFace {
	t.Helper()
	src, err := NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		t.Fatal(err)
	}
	return &GoTextFace{Source: src, Size: size}
}

// A text of many runs, as Korean with a Latin font's spaces is, is measured
// run by run once, and then remembered: wrapping asks for the same widths
// over and over. A part of the text is still measured as asked.
func TestMultiFaceMeasuresAWholeTextOnce(t *testing.T) {
	measures := 0
	lower := NewLimitedFace(goTextFace(t, goregular.TTF, 15))
	lower.AddUnicodeRange('a', 'z')
	m, err := NewMultiFace(measuredFace{lower, &measures}, measuredFace{goTextFace(t, gomono.TTF, 14), &measures})
	if err != nil {
		t.Fatal(err)
	}
	const line = "ab CD ef GH ij"
	want := m.advanceAt(line, len(line))
	if measures != 5 {
		t.Fatalf("%q was measured in %d runs, want 5", line, measures)
	}
	measures = 0
	// Past the end, and with another line after it, it is the same text.
	for _, s := range []string{line, line + "\n", line + "\nmore"} {
		if got := m.advanceAt(s, len(s)); got != want {
			t.Errorf("%q advances %v, want %v", s, got, want)
		}
	}
	if measures != 0 {
		t.Errorf("a text measured before was measured again, %d runs of it", measures)
	}
	if got := m.advanceAt(line, 2); got <= 0 || got >= want || measures != 1 {
		t.Errorf("the first run alone advances %v in %d measures, want part of %v in one", got, measures, want)
	}
}

// A FallbackFace finds its faces as text asks for them, and one found for a
// later text can have a glyph for a rune nothing was found for before: the
// width remembered for that rune's text goes with how it draws now.
func TestMultiFaceAdvanceFollowsFacesFoundLater(t *testing.T) {
	bold := goTextFace(t, gobold.TTF, 30)
	lower := NewLimitedFace(goTextFace(t, goregular.TTF, 15))
	lower.AddUnicodeRange('a', 'z')
	// Q is in bold's font, and the resolver, as an index of the fonts that
	// is out of date with them may, does not know it.
	fallback := NewFallbackFace(func(r rune) Face {
		if r == 'A' {
			return bold
		}
		return nil
	}, goTextFace(t, gomono.TTF, 14))
	m, err := NewMultiFace(lower, fallback)
	if err != nil {
		t.Fatal(err)
	}
	outer, err := NewMultiFace(m)
	if err != nil {
		t.Fatal(err)
	}
	const line = "ab Q cd"
	drawn := func() float64 {
		_, a := m.appendLazyGlyphsForLineAdvance(nil, line, 0, 0, 0, glyphCull{})
		return a
	}
	before := drawn()
	for _, f := range []Face{m, outer} {
		if got := f.advanceAt(line, len(line)); got != before {
			t.Fatalf("%q advances %v, and draws %v wide", line, got, before)
		}
	}
	m.advanceAt("A", 1)
	after := drawn()
	if after == before {
		t.Fatal("the face found later does not draw the text: nothing is tested")
	}
	for _, f := range []Face{m, outer} {
		if got := f.advanceAt(line, len(line)); got != after {
			t.Errorf("%q advances %v once another face is found, and draws %v wide", line, got, after)
		}
	}
}
