package grapheme

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLineBreakIsEachCharacterALineEndsAt(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]int{
		"\n": 1, "\v": 1, "\f": 1, "\r": 1, "\r\n": 2, "\u0085": 2, "\u2028": 3, "\u2029": 3,
		"": 0, "a": 0, " ": 0, "\t": 0, "\x1c": 0, "\x1e": 0, "\u00a0": 0, "\u2027": 0, "\u202a": 0,
		// The first bytes of a break, without the rest of it.
		"\xc2": 0, "\xe2\x80": 0, "\xe2\x81\xa8": 0,
	} {
		if got := LineBreak(s, 0); got != want {
			t.Errorf("LineBreak(%q, 0) = %d, want %d", s, got, want)
		}
	}
	// "\n\r" is two breaks, and a "\r" before a "\r\n" its own.
	const s = "a\n\rb\r\r\nc\u2028"
	var got []int
	for at, n := NextLineBreak(s, 0); n > 0; at, n = NextLineBreak(s, at+n) {
		got = append(got, at, n)
	}
	if want := []int{1, 1, 2, 1, 4, 1, 5, 2, 8, 3}; !equal(got, want) {
		t.Fatalf("the breaks of %q are at %v, want %v", s, got, want)
	}
	// No break ends at or before the middle of a "\r\n".
	if at, n := LineBreakBefore("ab\r\n", 3); n != 0 {
		t.Fatalf("LineBreakBefore finds %d:%d in the middle of a \"\\r\\n\"", at, n)
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The breaks found going forward are those found going back, they are the
// characters the text engine ends a line at, and none of them is inside a
// grapheme cluster: a caret stands before and after each.
func FuzzLineBreaksAreTheSameBothWays(f *testing.F) {
	for _, s := range []string{"", "a\nb", "a\r\nb\r", "\r\r\n\n\r", "x\u0085y\u2028z\u2029", "\v\f", "\xc2\x85\xe2\x80", "\xe2\x80\xa8\xa8\x85", "é\r\ń"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		type brk struct{ at, n int }
		var fwd []brk
		for at, n := NextLineBreak(s, 0); n > 0; at, n = NextLineBreak(s, at+n) {
			fwd = append(fwd, brk{at, n})
		}
		var back []brk
		for to := len(s); ; {
			at, n := LineBreakBefore(s, to)
			if n == 0 {
				break
			}
			back = append(back, brk{at, n})
			to = at
		}
		if len(fwd) != len(back) {
			t.Fatalf("%q: %v forward, %v back", s, fwd, back)
		}
		for i, b := range fwd {
			if b != back[len(back)-1-i] {
				t.Fatalf("%q: %v forward, %v back", s, fwd, back)
			}
		}
		// What is between the breaks holds none of their characters.
		prev := 0
		for _, b := range append(fwd, brk{len(s), 0}) {
			if line := s[prev:b.at]; utf8.ValidString(s) && strings.ContainsAny(line, "\n\v\f\r\u0085\u2028\u2029") {
				t.Fatalf("%q: the line %q holds a line break", s, line)
			}
			if utf8.ValidString(s) && (Next(s, Prev(s, b.at)) != b.at && b.at > 0 && b.at < len(s)) {
				t.Fatalf("%q: the break at %d is inside a grapheme cluster", s, b.at)
			}
			prev = b.at + b.n
		}
	})
}
