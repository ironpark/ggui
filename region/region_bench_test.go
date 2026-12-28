package region

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"testing"
)

func makeBenchIntRects(n int, seed uint64) []image.Rectangle {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	span := max(int(math.Sqrt(float64(n)))*32, 64)
	out := make([]image.Rectangle, n)
	for i := range n {
		x := rng.IntN(span)
		y := rng.IntN(span)
		w := 8 + rng.IntN(48)
		h := 8 + rng.IntN(48)
		out[i] = image.Rect(x, y, x+w, y+h)
	}
	return out
}

func makeBenchFloatBoxes(n int, seed uint64) []Box {
	rs := makeBenchIntRects(n, seed)
	out := make([]Box, n)
	for i, r := range rs {
		out[i] = NewBox(float64(r.Min.X)+0.25, float64(r.Min.Y)+0.25, float64(r.Max.X)+0.75, float64(r.Max.Y)+0.75)
	}
	return out
}

func BenchmarkIntRegionSubtractRects(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		occs := makeBenchIntRects(n, 101)
		span := max(int(math.Sqrt(float64(n)))*32, 64) + 64
		base := image.Rect(0, 0, span, span)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var dst IntRegion
			var sc IntScratch
			dst.SubtractRects(base, occs, &sc)
			b.ReportAllocs()
			for b.Loop() {
				dst.SubtractRects(base, occs, &sc)
			}
			if dst.Len() < 0 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkRegionSubtractRects(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		occs := makeBenchFloatBoxes(n, 101)
		span := float64(max(int(math.Sqrt(float64(n)))*32, 64) + 64)
		base := NewBox(0, 0, span, span)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var dst Region
			var sc Scratch
			dst.SubtractRects(base, occs, &sc)
			b.ReportAllocs()
			for b.Loop() {
				dst.SubtractRects(base, occs, &sc)
			}
			if dst.Len() < 0 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkIntRegionUnion(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		var regA, regB IntRegion
		var sc IntScratch
		regA.SetRects(makeBenchIntRects(n, 11), &sc)
		regB.SetRects(makeBenchIntRects(n, 29), &sc)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var dst IntRegion
			dst.Union(&regA, &regB, &sc)
			b.ReportAllocs()
			for b.Loop() {
				dst.Union(&regA, &regB, &sc)
			}
			if dst.Empty() {
				b.Fatal("expected non-empty union")
			}
		})
	}
}

func BenchmarkRegionUnion(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		var regA, regB Region
		var sc Scratch
		regA.SetRects(makeBenchFloatBoxes(n, 11), &sc)
		regB.SetRects(makeBenchFloatBoxes(n, 29), &sc)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var dst Region
			dst.Union(&regA, &regB, &sc)
			b.ReportAllocs()
			for b.Loop() {
				dst.Union(&regA, &regB, &sc)
			}
			if dst.Empty() {
				b.Fatal("expected non-empty union")
			}
		})
	}
}

func BenchmarkIntRegionContainsPoint(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		var reg IntRegion
		var sc IntScratch
		src := makeBenchIntRects(n, 43)
		reg.SetRects(src, &sc)
		var pts [64]image.Point
		for i := range 64 {
			r := src[(i*37)%len(src)]
			pts[i] = image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i, hits := 0, 0
			for b.Loop() {
				if reg.ContainsPoint(pts[i&63]) {
					hits++
				}
				i++
			}
			if hits == 0 {
				b.Fatal("expected hits")
			}
		})
	}
}

func BenchmarkRegionContainsPoint(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		var reg Region
		var sc Scratch
		src := makeBenchFloatBoxes(n, 43)
		reg.SetRects(src, &sc)
		var xs, ys [64]float64
		for i := range 64 {
			r := src[(i*37)%len(src)]
			xs[i] = 0.5 * (r.MinX + r.MaxX)
			ys[i] = 0.5 * (r.MinY + r.MaxY)
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i, hits := 0, 0
			for b.Loop() {
				if reg.ContainsPoint(xs[i&63], ys[i&63]) {
					hits++
				}
				i++
			}
			if hits == 0 {
				b.Fatal("expected hits")
			}
		})
	}
}

func BenchmarkIntRegionContainsRect(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		var reg IntRegion
		var sc IntScratch
		src := makeBenchIntRects(n, 71)
		reg.SetRects(src, &sc)
		var queries [64]image.Rectangle
		for i := range 64 {
			r := src[(i*37)%len(src)]
			queries[i] = image.Rect(r.Min.X, r.Min.Y, min(r.Min.X+12, r.Max.X), min(r.Min.Y+12, r.Max.Y))
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i, hits := 0, 0
			for b.Loop() {
				if reg.ContainsRect(queries[i&63]) {
					hits++
				}
				i++
			}
			if hits == 0 {
				b.Fatal("expected hits")
			}
		})
	}
}

func BenchmarkRegionContainsRect(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		var reg Region
		var sc Scratch
		src := makeBenchFloatBoxes(n, 71)
		reg.SetRects(src, &sc)
		var queries [64]Box
		for i := range 64 {
			r := src[(i*37)%len(src)]
			queries[i] = NewBox(r.MinX, r.MinY, min(r.MinX+12, r.MaxX), min(r.MinY+12, r.MaxY))
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i, hits := 0, 0
			for b.Loop() {
				if reg.ContainsRect(queries[i&63]) {
					hits++
				}
				i++
			}
			if hits == 0 {
				b.Fatal("expected hits")
			}
		})
	}
}

func BenchmarkIntRegionSetRects(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		src := makeBenchIntRects(n, 89)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var dst IntRegion
			var sc IntScratch
			dst.SetRects(src, &sc)
			b.ReportAllocs()
			for b.Loop() {
				dst.SetRects(src, &sc)
			}
			if dst.Empty() {
				b.Fatal("expected non-empty region")
			}
		})
	}
}

func BenchmarkRegionSetRects(b *testing.B) {
	for _, n := range []int{4, 32, 256} {
		src := makeBenchFloatBoxes(n, 89)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var dst Region
			var sc Scratch
			dst.SetRects(src, &sc)
			b.ReportAllocs()
			for b.Loop() {
				dst.SetRects(src, &sc)
			}
			if dst.Empty() {
				b.Fatal("expected non-empty region")
			}
		})
	}
}
