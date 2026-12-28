package record

import (
	"bytes"
	"compress/lzw"
	"fmt"
	"image/color"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func bruteNearest(centers [][3]float64, c [3]float64) (int, float64) {
	best, bd := 0, -1.0
	for i, x := range centers {
		if d := dist(x, c); bd < 0 || d < bd {
			best, bd = i, d
		}
	}
	return best, bd
}

func bruteNearest2(centers [][3]float64, c [3]float64) (bestIdx int, bestDist, secondDist float64) {
	bestIdx = math.MaxInt
	bestDist = math.Inf(1)
	secondDist = math.Inf(1)
	for i, x := range centers {
		d := dist(x, c)
		if d < bestDist || (d == bestDist && i < bestIdx) {
			if bestIdx != math.MaxInt {
				secondDist = bestDist
			}
			bestDist = d
			bestIdx = i
		} else if d < secondDist {
			secondDist = d
		}
	}
	return bestIdx, bestDist, secondDist
}

func bruteRefine(entries []entry, centers [][3]float64, fixed, rounds int) {
	n := make([]float64, len(centers))
	sum := make([][3]float64, len(centers))
	for range rounds {
		clear(n)
		clear(sum)
		for _, e := range entries {
			i, _ := bruteNearest(centers, e.c)
			n[i] += e.n
			for c := range 3 {
				sum[i][c] += e.n * e.c[c]
			}
		}
		for i := fixed; i < len(centers); i++ {
			if n[i] > 0 {
				centers[i] = [3]float64{sum[i][0] / n[i], sum[i][1] / n[i], sum[i][2] / n[i]}
			}
		}
	}
}

func TestKDTreeExactEquivalenceHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		mode := t.Draw("mode", gen.OneOf("random", "duplicates", "grid_ties", "single"))
		t.CoverOneOf("mode", 10, mode, "random", "duplicates", "grid_ties", "single")

		var centers [][3]float64
		switch mode {
		case "single":
			centers = [][3]float64{{
				t.Draw("L", gen.FloatRange(0.0, 1.0)),
				t.Draw("a", gen.FloatRange(-0.4, 0.4)),
				t.Draw("b", gen.FloatRange(-0.4, 0.4)),
			}}
		case "duplicates":
			// Coincident & partially-shared-coordinate centers test 3-way partition and tie-breaking.
			n := t.Draw("n", gen.IntRangeEdges(2, 64, 2, 3, 8, 32, 64))
			basePts := make([][3]float64, t.Draw("n_base", gen.IntRange(1, 5)))
			for i := range basePts {
				basePts[i] = [3]float64{
					t.Draw("bL", gen.OneOf(0.0, 0.5, 1.0)),
					t.Draw("ba", gen.OneOf(-0.2, 0.0, 0.2)),
					t.Draw("bb", gen.OneOf(-0.2, 0.0, 0.2)),
				}
			}
			centers = make([][3]float64, n)
			for i := range centers {
				centers[i] = basePts[t.Draw("pick", gen.Index(len(basePts)))]
			}
		case "grid_ties":
			// Symmetric grid points produce exact floating-point distance ties at midpoints.
			for _, l := range []float64{0.0, 0.5, 1.0} {
				for _, a := range []float64{-0.25, 0.0, 0.25} {
					for _, b := range []float64{-0.25, 0.0, 0.25} {
						centers = append(centers, [3]float64{l, a, b})
					}
				}
			}
		default:
			n := t.Draw("n", gen.IntRangeEdges(2, 256, 2, 3, 7, 16, 64, 128, 255, 256))
			seed := t.Draw("seed", gen.Uint64())
			rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
			centers = make([][3]float64, n)
			for i := range centers {
				centers[i] = [3]float64{rng.Float64(), rng.Float64()*0.8 - 0.4, rng.Float64()*0.8 - 0.4}
			}
		}

		var kd kdTree
		kd.build(centers)

		qSeed := t.Draw("qseed", gen.Uint64())
		qrng := rand.New(rand.NewPCG(qSeed, 17))
		queries := make([][3]float64, 24)
		for i := range queries {
			switch i % 4 {
			case 0:
				// Exact midpoint between two centers (triggers ties!).
				p0 := centers[qrng.IntN(len(centers))]
				p1 := centers[qrng.IntN(len(centers))]
				queries[i] = [3]float64{(p0[0] + p1[0]) * 0.5, (p0[1] + p1[1]) * 0.5, (p0[2] + p1[2]) * 0.5}
			case 1:
				// Exact center point.
				queries[i] = centers[qrng.IntN(len(centers))]
			default:
				queries[i] = [3]float64{qrng.Float64(), qrng.Float64()*0.8 - 0.4, qrng.Float64()*0.8 - 0.4}
			}
		}

		for _, q := range queries {
			gotI, gotD := kd.nearest(q)
			wantI, wantD := bruteNearest(centers, q)
			if gotI != wantI || gotD != wantD {
				t.FailureID("record_kdtree:nearest_mismatch")
				t.Fatalf("nearest(%v): got (%d, %g), want (%d, %g)", q, gotI, gotD, wantI, wantD)
			}

			gotI2, gotD1, gotD2 := kd.nearest2(q)
			wantI2, wantD1, wantD2 := bruteNearest2(centers, q)
			if gotI2 != wantI2 || gotD1 != wantD1 || gotD2 != wantD2 {
				t.FailureID("record_kdtree:nearest2_mismatch")
				t.Fatalf("nearest2(%v): got (%d, %g, %g), want (%d, %g, %g)", q, gotI2, gotD1, gotD2, wantI2, wantD1, wantD2)
			}
		}
	}, homun.WithChecks(300), homun.WithStrictCoverage(), homun.WithPropID("record_kdtree_nearest"))
}

func TestRefineMatchesBruteForceExact(t *testing.T) {
	t.Parallel()
	img := benchGradientImage(200, 140)
	h := new(histogram)
	h.add(img, img.Rect)
	entries := h.entries()
	total := toOklab(entries)

	for _, k := range []int{1, 2, 16, 64, 256} {
		anchors := keepAnchors(entries, total, k)
		boxes := medianCut(entries, max(k-len(anchors), 1))
		baseCenters := centersOf(anchors, boxes)
		if len(baseCenters) > k {
			baseCenters = baseCenters[:k]
		}
		for _, rounds := range []int{1, 4, 6} {
			got := slices.Clone(baseCenters)
			want := slices.Clone(baseCenters)
			fixed := min(len(anchors), len(baseCenters))
			refine(entries, got, fixed, rounds)
			bruteRefine(entries, want, fixed, rounds)
			if !slices.Equal(got, want) {
				t.Fatalf("k=%d rounds=%d: refine diverged from brute-force", k, rounds)
			}
		}
	}
}

func TestMapperDirectCacheZeroBlackAndCollisions(t *testing.T) {
	t.Parallel()
	// Palette with pure black at index 0 and pure white at index 255.
	pal := make(color.Palette, 256)
	pal[0] = color.RGBA{R: 0, G: 0, B: 0, A: 0xff}
	for i := 1; i < 255; i++ {
		pal[i] = color.RGBA{
			R: uint8((i * 53) & 0xff),
			G: uint8((i * 97) & 0xff),
			B: uint8((i * 193) & 0xff),
			A: 0xff,
		}
	}
	pal[255] = color.RGBA{R: 255, G: 255, B: 255, A: 0xff}

	labPal := make([][3]float64, len(pal))
	for i, c := range pal {
		labPal[i] = oklabOf(c)
	}

	m := newMapper(pal, 0)

	// Explicitly verify rgb24 == 0 (pure black) with idx == 0, both miss and cache hit!
	if got := m.index(0, 0, 0, 0, 0); got != 0 {
		t.Fatalf("black miss = %d, want 0", got)
	}
	// Bust m.last so the next black query hits m.cache instead of m.last!
	if got := m.index(255, 255, 255, 1, 0); got != 255 {
		t.Fatalf("white miss = %d, want 255", got)
	}
	if got := m.index(0, 0, 0, 2, 0); got != 0 {
		t.Fatalf("black cache hit = %d, want 0", got)
	}
	if got := m.index(255, 255, 255, 3, 0); got != 255 {
		t.Fatalf("white cache hit = %d, want 255", got)
	}

	// Verify direct-mapped cache produces exact brute-force answers over many
	// colliding colors (> 65536 distinct RGB colors forces slot evictions/collisions).
	rng := rand.New(rand.NewPCG(7, 13))
	for step := range 100000 {
		r, g, b := uint8(rng.Uint32()), uint8(rng.Uint32()), uint8(rng.Uint32())
		got := m.index(r, g, b, step&63, (step>>6)&63)
		want, _ := bruteNearest(labPal, oklab(float64(r), float64(g), float64(b)))
		if int(got) != want {
			t.Fatalf("step %d rgb(%d,%d,%d): got %d, want %d", step, r, g, b, got, want)
		}
	}

	// Also verify dithered mapping matches brute-force on an image.
	md := newMapper(pal, 0.75)
	img := benchGradientImage(64, 64)
	for y := range 64 {
		for x := range 64 {
			c := img.RGBAAt(x, y)
			got := md.index(c.R, c.G, c.B, x, y)
			d := int((float64(bayer8[(y&7)*8+x&7])+0.5)/64*(0.75*32) - (0.75*32)/2)
			want, _ := bruteNearest(labPal, oklab(float64(add8(c.R, d)), float64(add8(c.G, d)), float64(add8(c.B, d))))
			if int(got) != want {
				t.Fatalf("dither (%d,%d): got %d, want %d", x, y, got, want)
			}
		}
	}
}

func TestLZWEncoderGenWraparoundAndReuse(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(123, 456))
	var e lzwEncoder
	// Start right before uint32 generation wraparound so resets cross MaxUint32 -> 0 -> 1.
	e.gen = math.MaxUint32 - 2

	for iter := range 12 {
		lit := 2 + (iter % 7)
		maxSym := 1 << lit
		n := 5000 // large enough to trigger internal 4095 dictionary resets too
		want := make([]byte, n)
		for i := range want {
			want[i] = byte(rng.IntN(maxSym))
		}
		chosen := make([]byte, n)
		var buf bytes.Buffer
		if err := e.encode(&buf, lit, frameCodes{want: want, clear: -1, chosen: chosen}); err != nil {
			t.Fatalf("iter %d lit %d encode: %v", iter, lit, err)
		}
		rc := lzw.NewReader(bytes.NewReader(buf.Bytes()), lzw.LSB, lit)
		decoded, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("iter %d lit %d decode: %v", iter, lit, err)
		}
		if !bytes.Equal(decoded, want) || !bytes.Equal(chosen, want) {
			t.Fatalf("iter %d lit %d round-trip mismatch (gen=%d)", iter, lit, e.gen)
		}
	}
	if e.gen == 0 {
		t.Fatal("gen must never remain 0 after reset")
	}
	_ = fmt.Sprintf("final gen=%d", e.gen)
}
