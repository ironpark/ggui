package bvh

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

func makeBenchEntries(n int, seed uint64) []Entry[int] {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	entries := make([]Entry[int], n)
	span := math.Sqrt(float64(n)) * 20
	for i := range n {
		x := rng.Float64() * span
		y := rng.Float64() * span
		w := 4 + rng.Float64()*24
		h := 4 + rng.Float64()*24
		entries[i] = Entry[int]{Box: FromXYWH(x, y, w, h), Value: i}
	}
	return entries
}

func makeGridBoxes(n int) ([]Box, []uint32) {
	cols := max(int(math.Sqrt(float64(n))), 1)
	boxes := make([]Box, n)
	masks := make([]uint32, n)
	for i := range n {
		col := i % cols
		row := i / cols
		boxes[i] = FromXYWH(float64(col*24), float64(row*20), 20, 16)
		masks[i] = uint32(1 << (i % 4))
	}
	return boxes, masks
}

func BenchmarkOrderedIndexBuild(b *testing.B) {
	for _, n := range []int{128, 512, 2048, 10000} {
		srcBoxes, srcMasks := makeGridBoxes(n)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var idx OrderedIndex
			// Warm capacity.
			bs, ms := idx.PrepareMasked(n)
			copy(bs, srcBoxes)
			copy(ms, srcMasks)
			idx.Finish()
			b.ReportAllocs()
			for b.Loop() {
				bs, ms := idx.PrepareMasked(n)
				copy(bs, srcBoxes)
				copy(ms, srcMasks)
				idx.Finish()
			}
		})
	}
}

func BenchmarkOrderedIndexQueryPointReverse(b *testing.B) {
	for _, n := range []int{128, 512, 2048, 10000} {
		srcBoxes, srcMasks := makeGridBoxes(n)
		var idx OrderedIndex
		bs, ms := idx.PrepareMasked(n)
		copy(bs, srcBoxes)
		copy(ms, srcMasks)
		idx.Finish()

		cols := max(int(math.Sqrt(float64(n))), 1)
		var xs, ys [64]float64
		for i := range 64 {
			k := (i * 37) % n
			xs[i] = float64((k%cols)*24) + 10
			ys[i] = float64((k/cols)*20) + 8
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				idx.QueryPointReverse(xs[i&63], ys[i&63], 0, func(hit int) bool {
					sink += hit
					return false
				})
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkOrderedIndexUpdate(b *testing.B) {
	const n = 2048
	srcBoxes, srcMasks := makeGridBoxes(n)
	var idx OrderedIndex
	bs, ms := idx.PrepareMasked(n)
	copy(bs, srcBoxes)
	copy(ms, srcMasks)
	idx.Finish()

	b.ReportAllocs()
	i := 0
	for b.Loop() {
		k := i % n
		box := srcBoxes[k]
		box.MinX += float64(i & 3)
		box.MaxX += float64(i & 3)
		idx.Update(k, box, srcMasks[k])
		i++
	}
}

func BenchmarkTreeBuild(b *testing.B) {
	for _, n := range []int{1000, 10000, 50000} {
		entries := makeBenchEntries(n, 42)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			tr := New[int](n, Options{})
			handles := make([]Handle, n)
			handles = tr.Build(entries, handles)
			b.ReportAllocs()
			for b.Loop() {
				handles = tr.Build(entries, handles)
			}
			if len(handles) != n {
				b.Fatal("unexpected handle count")
			}
		})
	}
}

func BenchmarkTreeInsertDynamic(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		entries := makeBenchEntries(n, 77)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			tr := New[int](n, Options{FatRatio: 0.1})
			b.ReportAllocs()
			for b.Loop() {
				tr.Clear()
				for i := range entries {
					tr.Insert(entries[i].Box, entries[i].Value)
				}
			}
		})
	}
}

func BenchmarkTreeUpdateFattened(b *testing.B) {
	const n = 10000
	entries := makeBenchEntries(n, 99)
	tr := New[int](n, Options{FatMargin: 8, FatRatio: 0.1, DisplacementMultiplier: 2})
	handles := tr.Build(entries, nil)

	b.Run("small_jitter_inside_fat", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			k := i % n
			eb := entries[k].Box
			d := float64((i&3)-1) * 1.5
			eb.MinX += d
			eb.MaxX += d
			tr.Update(handles[k], eb)
			i++
		}
	})

	b.Run("large_jump_reinsert", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			k := i % n
			eb := entries[k].Box
			d := float64(((i/n)&1)*200 - 100)
			eb.MinX += d
			eb.MaxX += d
			tr.UpdateDisplaced(handles[k], eb, d, 0)
			i++
		}
	})
}

func BenchmarkTreeQueryPoint(b *testing.B) {
	for _, n := range []int{1000, 10000, 50000} {
		entries := makeBenchEntries(n, 11)
		tr := New[int](n, Options{})
		tr.Build(entries, nil)
		var xs, ys [64]float64
		for i := range 64 {
			cx, cy := entries[(i*97)%n].Box.Center()
			xs[i], ys[i] = cx, cy
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i, hits := 0, 0
			for b.Loop() {
				tr.QueryPoint(xs[i&63], ys[i&63], func(Handle, int) bool {
					hits++
					return true
				})
				i++
			}
			if hits == 0 {
				b.Fatal("expected hits")
			}
		})
	}
}

func BenchmarkTreeQueryBox(b *testing.B) {
	for _, n := range []int{1000, 10000, 50000} {
		entries := makeBenchEntries(n, 19)
		tr := New[int](n, Options{})
		tr.Build(entries, nil)
		var queries [64]Box
		for i := range 64 {
			cx, cy := entries[(i*97)%n].Box.Center()
			queries[i] = FromXYWH(cx-40, cy-40, 80, 80)
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i, hits := 0, 0
			for b.Loop() {
				tr.QueryBox(queries[i&63], func(Handle, int) bool {
					hits++
					return true
				})
				i++
			}
			if hits == 0 {
				b.Fatal("expected hits")
			}
		})
	}
}

func BenchmarkTreeQueryRayClosest(b *testing.B) {
	const n = 10000
	entries := makeBenchEntries(n, 23)
	tr := New[int](n, Options{})
	tr.Build(entries, nil)
	span := math.Sqrt(float64(n)) * 20

	b.ReportAllocs()
	i, hits := 0, 0
	for b.Loop() {
		y := float64(i%64) * (span / 64)
		bestT := span * 2
		tr.QueryRay(0, y, 1, 0.15, bestT, func(_ Handle, _ int, hitT float64) (float64, bool) {
			if hitT < bestT {
				bestT = hitT
				hits++
			}
			return bestT, true
		})
		i++
	}
	if hits == 0 {
		b.Fatal("expected ray hits")
	}
}

func BenchmarkTreeNearest(b *testing.B) {
	for _, n := range []int{1000, 10000, 50000} {
		entries := makeBenchEntries(n, 31)
		tr := New[int](n, Options{})
		tr.Build(entries, nil)
		var xs, ys [64]float64
		for i := range 64 {
			cx, cy := entries[(i*97)%n].Box.Center()
			xs[i], ys[i] = cx+7.5, cy-5.5
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				if _, _, _, ok := tr.Nearest(xs[i&63], ys[i&63], math.Inf(1)); !ok {
					b.Fatal("expected nearest")
				}
				i++
			}
		})
	}
}

func BenchmarkTreePairs(b *testing.B) {
	for _, n := range []int{1000, 5000} {
		entries := makeBenchEntries(n, 53)
		tr := New[int](n, Options{})
		tr.Build(entries, nil)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				pairs := 0
				tr.Pairs(func(Handle, int, Handle, int) bool {
					pairs++
					return true
				})
				if pairs == 0 {
					b.Fatal("expected pairs")
				}
			}
		})
	}
}
