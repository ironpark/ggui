package textedit

import (
	"testing"
	"unicode/utf8"
)

func TestStepsClampAtTextEdges(t *testing.T) {
	t.Parallel()
	s := "héllo"
	for _, c := range []struct {
		name      string
		got, want int
	}{
		{"NextRune at end", NextRune(s, len(s)), len(s)},
		{"NextRune over é", NextRune(s, 1), 3},
		{"prevRune at start", prevRune(s, 0), 0},
		{"prevRune over é", prevRune(s, 3), 1},
		{"nextWord at end", nextWord(s, len(s)), len(s)},
		{"prevWord at start", prevWord(s, 0), 0},
		{"prevWord over leading spaces", prevWord("   x", 3), 0},
	} {
		if c.got != c.want {
			t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
		}
	}
}

func TestRuneStepsMatchUTF8Decoding(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"", "abc", "héllo", "한글", "👩\u200d💻", "\xff\u0301", "a\xe2\x80"} {
		for i := 0; i <= len(s); i++ {
			_, size := utf8.DecodeRuneInString(s[i:])
			if got := NextRune(s, i); got != i+size {
				t.Errorf("NextRune(%q, %d) = %d, want %d", s, i, got, i+size)
			}
			_, size = utf8.DecodeLastRuneInString(s[:i])
			if got := prevRune(s, i); got != i-size {
				t.Errorf("prevRune(%q, %d) = %d, want %d", s, i, got, i-size)
			}
		}
	}
}

// Word movement and double-click take a letter with its marks: Devanagari,
// Thai and decomposed Latin put them after it.
func TestWordMovementKeepsMarksWithTheirBase(t *testing.T) {
	t.Parallel()
	s := "café x"
	if got, want := nextWord(s, 0), len("café "); got != want {
		t.Errorf("nextWord(%q, 0) = %d, want %d past the accented word", s, got, want)
	}
	hindi := "नमस्ते" // नमस्ते, one word
	if got := nextWord(hindi, 0); got != len(hindi) {
		t.Errorf("nextWord(%q, 0) = %d, want %d: the virama and vowel sign are part of the word", hindi, got, len(hindi))
	}
	var e Editor
	e.SetText("café")
	e.SelectWord(0)
	if e.Selected() != e.Text {
		t.Errorf("SelectWord(0) selected %q, want the whole word %q", e.Selected(), e.Text)
	}
}
