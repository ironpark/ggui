package sumtree

import (
	"fmt"
	"strings"
	"testing"
)

var benchSizes = []int{1_000, 10_000, 100_000, 1_000_000}

// =============================================================================
// ExtentTree Benchmarks
// =============================================================================

func BenchmarkExtentTreeResetUnmeasured(b *testing.B) {
	for _, n := range benchSizes {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var et ExtentTree
			et.Reset(n, 40, 4)
			b.ReportAllocs()
			for b.Loop() {
				et.Reset(n, 40, 4)
			}
		})
	}
}

func BenchmarkExtentTreeStart(b *testing.B) {
	for _, n := range benchSizes {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var et ExtentTree
			et.Reset(n, 40, 4)
			// Measure every 4th row to build a realistic mixed sparse/dense tree.
			for i := 0; i < n; i += 4 {
				et.MeasureAt(i, float64(24+i%48))
			}
			b.ReportAllocs()
			i := 0
			var sink float64
			for b.Loop() {
				s, _ := et.Start((i * 997) % n)
				sink += s
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkExtentTreeRowAt(b *testing.B) {
	for _, n := range benchSizes {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var et ExtentTree
			et.Reset(n, 40, 4)
			for i := 0; i < n; i += 4 {
				et.MeasureAt(i, float64(24+i%48))
			}
			total := et.Total()
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				v := total * float64(i&1023) / 1024.0
				sink += et.RowAt(v)
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkExtentTreeMeasureAt(b *testing.B) {
	for _, n := range benchSizes {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var et ExtentTree
			et.Reset(n, 40, 4)
			for i := range n {
				et.MeasureAt(i, float64(24+i%48))
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				idx := (i * 997) % n
				et.MeasureAt(idx, float64(30+(i&31)))
				i++
			}
		})
	}
}

func BenchmarkExtentTreeMarkerBefore(b *testing.B) {
	for _, n := range benchSizes {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var et ExtentTree
			et.Reset(n, 40, 4)
			for i := 0; i < n; i += 256 {
				et.SetMarker(i, true)
			}
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				sink += et.MarkerBefore((i * 997) % n)
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

// =============================================================================
// Rope Benchmarks
// =============================================================================

func makeBenchText(bytes int) string {
	const line = "The quick brown fox jumps over the lazy dog 0123456789.\n"
	reps := max(1, (bytes+len(line)-1)/len(line))
	s := strings.Repeat(line, reps)
	return s[:bytes]
}

func BenchmarkRopeFromString(b *testing.B) {
	for _, n := range benchSizes {
		text := makeBenchText(n)
		b.Run(fmt.Sprintf("bytes=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r := FromString(text)
				if r.Len() != n {
					b.Fatal("len mismatch")
				}
			}
		})
	}
}

func BenchmarkRopeInsertMiddle(b *testing.B) {
	for _, n := range benchSizes {
		text := makeBenchText(n)
		base := FromString(text)
		b.Run(fmt.Sprintf("bytes=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r := base.Clone()
				r.Insert(n/2, "a")
			}
		})
	}
}

func BenchmarkRopeClone(b *testing.B) {
	r := FromString(makeBenchText(1_000_000))
	b.ReportAllocs()
	for b.Loop() {
		cp := r.Clone()
		if cp.Len() != 1_000_000 {
			b.Fatal("clone len")
		}
	}
}

func BenchmarkRopeByteToLine(b *testing.B) {
	for _, n := range benchSizes {
		r := FromString(makeBenchText(n))
		b.Run(fmt.Sprintf("bytes=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				sink += r.ByteToLine((i * 997) % n)
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkRopeLineStart(b *testing.B) {
	for _, n := range benchSizes {
		r := FromString(makeBenchText(n))
		lines := r.LineCount()
		b.Run(fmt.Sprintf("bytes=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				sink += r.LineStart((i * 997) % lines)
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

// =============================================================================
// LineTree Benchmarks
// =============================================================================

func makeBenchLineTree(n int) *LineTree {
	entries := make([]LineEntry, n)
	for i := range entries {
		entries[i] = LineEntry{
			ByteLen:  uint32(20 + i%60),
			VisLines: uint32(1 + i%3),
			MaxWidth: float64(100 + i%400),
			Handle:   uint32(i),
		}
	}
	var lt LineTree
	lt.Splice(0, 0, entries)
	return &lt
}

func BenchmarkLineTreeHardLineForByte(b *testing.B) {
	for _, n := range benchSizes {
		lt := makeBenchLineTree(n)
		total := lt.TotalBytes()
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				hi, _, _, _ := lt.HardLineForByte((i * 4099) % total)
				sink += hi
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkLineTreeHardLineForVisLine(b *testing.B) {
	for _, n := range benchSizes {
		lt := makeBenchLineTree(n)
		vis := lt.VisLineCount()
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				hi, _, _, _ := lt.HardLineForVisLine((i * 997) % vis)
				sink += hi
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkLineTreeUpdate(b *testing.B) {
	for _, n := range benchSizes {
		lt := makeBenchLineTree(n)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				idx := (i * 997) % n
				lt.Update(idx, LineEntry{ByteLen: 42, VisLines: 2, MaxWidth: 250.5, Handle: uint32(idx)})
				i++
			}
		})
	}
}

func BenchmarkLineTreeSpliceSingle(b *testing.B) {
	for _, n := range benchSizes {
		lt := makeBenchLineTree(n)
		ins := []LineEntry{
			{ByteLen: 35, VisLines: 1, MaxWidth: 180, Handle: 1},
			{ByteLen: 25, VisLines: 1, MaxWidth: 120, Handle: 2},
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				lt.Splice(n/2, 1, ins)
				lt.Splice(n/2, 2, ins[:1])
			}
		})
	}
}

// =============================================================================
// VisTree Benchmarks
// =============================================================================

func makeFragmentedVisTree(n int) *VisTree {
	// Simulate 10% collapsed folders scattered evenly across n nodes.
	var spans []Span
	const stride = 50
	for lo := 0; lo < n; lo += stride {
		hi := min(lo+40, n)
		spans = append(spans, Span{Lo: int32(lo), Hi: int32(hi)})
	}
	var vt VisTree
	vt.ResetSpans(spans)
	return &vt
}

func BenchmarkVisTreeAt(b *testing.B) {
	for _, n := range benchSizes {
		vt := makeFragmentedVisTree(n)
		vis := vt.VisibleCount()
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			var sink int32
			for b.Loop() {
				id, _ := vt.At((i * 997) % vis)
				sink += id
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkVisTreeRankOf(b *testing.B) {
	for _, n := range benchSizes {
		vt := makeFragmentedVisTree(n)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				rk, _ := vt.RankOf(int32((i * 997) % n))
				sink += rk
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkVisTreeCollapseExpand(b *testing.B) {
	for _, n := range benchSizes {
		vt := makeFragmentedVisTree(n)
		lo := int32(n / 2)
		hi := lo + 500
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				saved := vt.RemoveRange(lo, hi)
				vt.InsertSpans(saved)
			}
		})
	}
}
