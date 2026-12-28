package wcache

import (
	"fmt"
	"testing"
)

func BenchmarkGetHit(b *testing.B) {
	for _, n := range []int{256, 4096, 65536} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			c := New(Config[int, int]{MaxEntries: n})
			for i := range n {
				c.Put(i, i*3, 64, 0)
			}
			b.ReportAllocs()
			i := 0
			sink := 0
			for b.Loop() {
				v, ok := c.Get(i & (n - 1))
				if !ok {
					b.Fatal("unexpected miss")
				}
				sink += v
				i++
			}
			if sink == -1 {
				b.Fatal("unreachable")
			}
		})
	}
}

func BenchmarkPutChurn(b *testing.B) {
	for _, n := range []int{256, 4096} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			c := New(Config[int, int]{
				MaxBytes:   int64(n) * 64,
				MaxEntries: n,
			})
			// Pre-warm arena, map, rings, and ghost set.
			for i := range n * 4 {
				c.Put(i, i, 64, 0)
			}
			b.ReportAllocs()
			k := n * 4
			for b.Loop() {
				c.Put(k, k, 64, 0)
				k++
			}
		})
	}
}

func BenchmarkPinUnpin(b *testing.B) {
	const n = 1024
	c := New(Config[int, int]{MaxEntries: n})
	for i := range n {
		c.Put(i, i, 64, 0)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		k := i & (n - 1)
		c.Pin(k)
		c.Unpin(k)
		i++
	}
}

func BenchmarkDeleteOwner(b *testing.B) {
	const owned = 8
	for _, total := range []int{1024, 16384} {
		b.Run(fmt.Sprintf("total=%d/owned=%d", total, owned), func(b *testing.B) {
			c := New(Config[int, int]{MaxPerOwner: owned})
			// Populate background entries under other owners and warm capacity.
			for i := range total {
				c.Put(i, i, 64, uint64(i/owned+2))
			}
			base := total + 100
			for j := range owned {
				c.Put(base+j, j, 64, 1)
			}
			c.DeleteOwner(1, nil)
			b.ReportAllocs()
			for b.Loop() {
				for j := range owned {
					c.Put(base+j, j, 64, 1)
				}
				if got := c.DeleteOwner(1, nil); got != owned {
					b.Fatalf("DeleteOwner = %d, want %d", got, owned)
				}
			}
		})
	}
}

func BenchmarkScanBurstHitRate(b *testing.B) {
	const (
		capacity   = 256
		hotSetSize = 200
		scanSize   = 2560 // 10x capacity scan burst
	)

	b.Run("S3FIFO", func(b *testing.B) {
		b.ReportAllocs()
		var lastPct float64
		for b.Loop() {
			c := New(Config[int, int]{MaxEntries: capacity, SmallRatio: 0.10})
			for i := range hotSetSize {
				c.Put(i, i, 64, 0)
			}
			for range 2 {
				for i := range hotSetSize {
					c.Get(i)
				}
			}
			for i := range scanSize {
				c.Put(100_000+i, i, 64, 0)
			}
			hits := 0
			for i := range hotSetSize {
				if _, ok := c.Get(i); ok {
					hits++
				}
			}
			lastPct = float64(hits) * 100 / float64(hotSetSize)
		}
		b.ReportMetric(lastPct, "hit_%")
	})

	b.Run("LRU", func(b *testing.B) {
		b.ReportAllocs()
		var lastPct float64
		for b.Loop() {
			l := newReferenceLRU(capacity)
			for i := range hotSetSize {
				l.put(i)
			}
			for range 2 {
				for i := range hotSetSize {
					l.get(i)
				}
			}
			for i := range scanSize {
				l.put(100_000 + i)
			}
			hits := 0
			for i := range hotSetSize {
				if l.get(i) {
					hits++
				}
			}
			lastPct = float64(hits) * 100 / float64(hotSetSize)
		}
		b.ReportMetric(lastPct, "hit_%")
	})
}
