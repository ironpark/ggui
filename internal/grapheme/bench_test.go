package grapheme

import (
	"fmt"
	"strings"
	"testing"
)

// A document of mixed scripts, emoji and combining marks, 16 KiB long.
var benchDoc = func() string {
	line := "The quick brown fox — 빠른 갈색 여우 — 素早い茶色の狐 👩‍👩‍👧 é\n"
	return strings.Repeat(line, 16<<10/len(line))
}()

var benchASCIIDoc = func() string {
	line := "The quick brown fox jumps over the lazy dog, 0123456789, again and again!\n"
	return strings.Repeat(line, 16<<10/len(line))
}()

func BenchmarkBounds(b *testing.B) {
	b.SetBytes(int64(len(benchDoc)))
	b.ReportAllocs()
	var dst []int
	for b.Loop() {
		dst = AppendBounds(dst[:0], benchDoc)
	}
}

func BenchmarkBoundsASCII(b *testing.B) {
	b.SetBytes(int64(len(benchASCIIDoc)))
	b.ReportAllocs()
	var dst []int
	for b.Loop() {
		dst = AppendBounds(dst[:0], benchASCIIDoc)
	}
}

// Walking across the document by grapheme, as an arrow key held down does.
func BenchmarkNext(b *testing.B) {
	b.SetBytes(int64(len(benchDoc)))
	b.ReportAllocs()
	for b.Loop() {
		for i := 0; i < len(benchDoc); {
			i = Next(benchDoc, i)
		}
	}
}

func BenchmarkNextASCII(b *testing.B) {
	b.SetBytes(int64(len(benchASCIIDoc)))
	b.ReportAllocs()
	for b.Loop() {
		for i := 0; i < len(benchASCIIDoc); {
			i = Next(benchASCIIDoc, i)
		}
	}
}

func BenchmarkPrev(b *testing.B) {
	b.SetBytes(int64(len(benchDoc)))
	b.ReportAllocs()
	for b.Loop() {
		for i := len(benchDoc); i > 0; {
			i = Prev(benchDoc, i)
		}
	}
}

func BenchmarkPrevASCII(b *testing.B) {
	b.SetBytes(int64(len(benchASCIIDoc)))
	b.ReportAllocs()
	for b.Loop() {
		for i := len(benchASCIIDoc); i > 0; {
			i = Prev(benchASCIIDoc, i)
		}
	}
}

// Working set of 128 distinct non-ASCII lines (exceeds 32-entry FIFO).
func BenchmarkBoundsWorkingSet128(b *testing.B) {
	lines := make([]string, 128)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %03d: 빠른 갈색 여우 — 素早い茶色の狐 👍🏽", i)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, ln := range lines {
			_ = Bounds(ln)
		}
	}
}

func BenchmarkNextLineBreakASCII(b *testing.B) {
	b.SetBytes(int64(len(benchASCIIDoc)))
	b.ReportAllocs()
	for b.Loop() {
		for at, n := NextLineBreak(benchASCIIDoc, 0); n > 0; at, n = NextLineBreak(benchASCIIDoc, at+n) {
		}
	}
}

func BenchmarkLineBreakBeforeASCII(b *testing.B) {
	b.SetBytes(int64(len(benchASCIIDoc)))
	b.ReportAllocs()
	for b.Loop() {
		for to := len(benchASCIIDoc); ; {
			at, n := LineBreakBefore(benchASCIIDoc, to)
			if n == 0 {
				break
			}
			to = at
		}
	}
}
