package grapheme

import (
	"strings"
	"testing"
)

// A document of mixed scripts, emoji and combining marks, 16 KiB long.
var benchDoc = func() string {
	line := "The quick brown fox — 빠른 갈색 여우 — 素早い茶色の狐 👩‍👩‍👧 é\n"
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
