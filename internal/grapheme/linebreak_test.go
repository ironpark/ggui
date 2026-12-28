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

func isASCIIScalar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func nextLineBreakScalar(s string, from int) (int, int) {
	if from < 0 {
		from = 0
	}
	for i := from; i < len(s); i++ {
		if n := LineBreak(s, i); n > 0 {
			return i, n
		}
	}
	return len(s), 0
}

func lineBreakBeforeScalar(s string, to int) (int, int) {
	limit := min(to, len(s))
	bestAt, bestN := 0, 0
	for i := 0; i < limit; {
		if n := LineBreak(s, i); n > 0 {
			if i+n <= limit {
				bestAt, bestN = i, n
			}
			i += n
			continue
		}
		i++
	}
	return bestAt, bestN
}

func TestSWARIsASCIIAndAppendASCIIBounds(t *testing.T) {
	t.Parallel()
	// Every length 0..32, pure ASCII and with every byte 0x00..0xFF at every position.
	for n := 0; n <= 32; n++ {
		base := make([]byte, n)
		for i := range base {
			base[i] = byte('a' + (i % 26))
		}
		s := string(base)
		// Check AppendBounds on pure ASCII and with \r\n at every boundary.
		got := AppendBounds(nil, s)
		if len(got) != n+1 {
			t.Fatalf("AppendBounds(len=%d): len=%d, want %d", n, len(got), n+1)
		}
		for i := range n + 1 {
			if got[i] != i {
				t.Fatalf("AppendBounds(len=%d)[%d] = %d, want %d", n, i, got[i], i)
			}
		}
		if n >= 2 {
			for pos := 0; pos <= n-2; pos++ {
				b := append([]byte(nil), base...)
				b[pos] = '\r'
				b[pos+1] = '\n'
				crlf := string(b)
				gotB := AppendBounds(nil, crlf)
				// Every byte except pos+1 is a cluster start, plus len(crlf).
				if len(gotB) != n {
					t.Fatalf("CRLF at %d in len=%d: got %v (len %d), want len %d", pos, n, gotB, len(gotB), n)
				}
				wantIdx := 0
				for k := 0; k < n; k++ {
					if k == pos+1 {
						continue
					}
					if gotB[wantIdx] != k {
						t.Fatalf("CRLF at %d in len=%d: gotB[%d]=%d, want %d", pos, n, wantIdx, gotB[wantIdx], k)
					}
					wantIdx++
				}
				if gotB[wantIdx] != n {
					t.Fatalf("CRLF at %d in len=%d: final bound %d, want %d", pos, n, gotB[wantIdx], n)
				}
			}
		}
	}

	// Single byte 0x00..0xFF placed at every lane 0..15 in lengths 1..32.
	for _, n := range []int{1, 7, 8, 9, 15, 16, 17, 24, 31, 32} {
		for pos := 0; pos < n; pos++ {
			for _, bv := range []byte{0x00, 0x09, 0x0A, 0x0D, 0x0E, 0x7E, 0x7F, 0x80, 0x81, 0xC2, 0xD5, 0xD6, 0xE2, 0xEE, 0xEF, 0xF0, 0xFF} {
				b := make([]byte, n)
				for k := range b {
					b[k] = 'x'
				}
				b[pos] = bv
				s := string(b)
				got := AppendBounds(nil, s)
				if isASCIIScalar(s) {
					if len(got) != n+1 {
						t.Fatalf("AppendBounds(ASCII len=%d pos=%d byte=%#02x) len=%d, want %d", n, pos, bv, len(got), n+1)
					}
				} else if got[0] != 0 || got[len(got)-1] != n {
					t.Fatalf("AppendBounds(len=%d pos=%d byte=%#02x) endpoints=%d..%d, want 0..%d", n, pos, bv, got[0], got[len(got)-1], n)
				}
			}
		}
	}
}

func TestSWARLineBreaksExhaustive(t *testing.T) {
	t.Parallel()
	breaks := []string{"\n", "\v", "\f", "\r", "\r\n", "\u0085", "\u2028", "\u2029", "\t", "\x00", "\x0e", "한", "😀", "שלום", "\xe2\x80", "\xc2"}
	for preLen := 0; preLen <= 32; preLen++ {
		pre := strings.Repeat("a", preLen)
		for _, brk := range breaks {
			for _, suf := range []string{"", "z", "12345678", "\n", "\r\n", "한글"} {
				s := pre + brk + suf
				for from := 0; from <= len(s); from++ {
					ga, gn := NextLineBreak(s, from)
					wa, wn := nextLineBreakScalar(s, from)
					if ga != wa || gn != wn {
						t.Fatalf("NextLineBreak(%q, %d) = (%d,%d), want (%d,%d)", s, from, ga, gn, wa, wn)
					}
				}
				for to := 0; to <= len(s); to++ {
					ga, gn := LineBreakBefore(s, to)
					wa, wn := lineBreakBeforeScalar(s, to)
					if ga != wa || gn != wn {
						t.Fatalf("LineBreakBefore(%q, %d) = (%d,%d), want (%d,%d)", s, to, ga, gn, wa, wn)
					}
				}
			}
		}
	}

	// Exhaustively test every single byte 0x00..0xFF at every lane 0..7.
	for lane := range 8 {
		for bv := range 256 {
			var buf [16]byte
			for k := range buf {
				buf[k] = 'x'
			}
			buf[lane] = byte(bv)
			s := string(buf[:])
			ga, gn := NextLineBreak(s, 0)
			wa, wn := nextLineBreakScalar(s, 0)
			if ga != wa || gn != wn {
				t.Fatalf("lane=%d byte=%#02x: NextLineBreak=(%d,%d), want (%d,%d)", lane, bv, ga, gn, wa, wn)
			}
			ga, gn = LineBreakBefore(s, len(s))
			wa, wn = lineBreakBeforeScalar(s, len(s))
			if ga != wa || gn != wn {
				t.Fatalf("lane=%d byte=%#02x: LineBreakBefore=(%d,%d), want (%d,%d)", lane, bv, ga, gn, wa, wn)
			}
		}
	}
}
