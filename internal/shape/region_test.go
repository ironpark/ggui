package shape

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/ironpark/ggui/layout"
)

var (
	pt  = layout.Pt[float64]
	sz  = layout.Sz[float64]
	rct = layout.Rct
)

func TestCoverRegionsLeavesEmptyRectsOut(t *testing.T) {
	if got := CoverRegions(nil); !got.Empty() {
		t.Fatalf("CoverRegions(nil) = %v", got)
	}
	a := rct(pt(10, 10), sz(5, 5))
	want := rct(pt(0, 0), sz(15, 15))
	if got := CoverRegions([]Rect{{}, rct(pt(0, 0), sz(1, 1))}, []Rect{a}); got != want {
		t.Fatalf("CoverRegions = %v, want %v", got, want)
	}
}

func TestMergeRegionsJoinsNearRegionsAndCutsToTheWindow(t *testing.T) {
	window := rct(pt(0, 0), sz(1000, 1000))
	in := []Rect{
		rct(pt(10, 10), sz(10, 10)), rct(pt(22, 10), sz(10, 10)), // close: one
		rct(pt(500, 500), sz(10, 10)), // apart
		rct(pt(-50, -50), sz(10, 10)), // off the window
	}
	keep := append([]Rect(nil), in...)
	got := MergeRegions(in, window, 4, 6)
	if len(got) != 2 {
		t.Fatalf("regions %v; want the two near ones as one and the far one", got)
	}
	if fmt.Sprint(in) != fmt.Sprint(keep) {
		t.Fatal("MergeRegions changed its input")
	}
}

// Past most, the regions nearest each other merge, and those far apart
// stay apart: seven dots, two of them close, paint as six regions, not as
// the strip around them all.
func TestMergeRegionsPastMostMergesTheNearest(t *testing.T) {
	window := rct(pt(0, 0), sz(1000, 1000))
	many := []Rect{rct(pt(0, 0), sz(10, 10)), rct(pt(40, 0), sz(10, 10))}
	for i := range 5 {
		many = append(many, rct(pt(200+float64(i)*150, 600), sz(10, 10)))
	}
	got := MergeRegions(many, window, 4, 6)
	if len(got) != 6 {
		t.Fatalf("%d regions %v; want six", len(got), got)
	}
	total := 0.0
	for _, r := range got {
		total += r.Size.W * r.Size.H
	}
	if total > 7*18*18+30*18 {
		t.Fatalf("regions %v paint %v, more than the dots and the gap between the near two", got, total)
	}
}

// A chain of regions each within slack of the next, given in an order that
// merges them only one pass at a time, still ends as one.
func TestMergeRegionsFollowsAChain(t *testing.T) {
	window := rct(pt(0, 0), sz(1000, 1000))
	var chain []Rect
	for _, i := range []int{0, 4, 2, 6, 1, 5, 3} {
		chain = append(chain, rct(pt(float64(i)*12, 0), sz(10, 10)))
	}
	if got := MergeRegions(chain, window, 4, 100); len(got) != 1 {
		t.Fatalf("chain merged to %v", got)
	}
}

// Whatever comes in, what comes out is inside the window, covers every
// part of the input inside it, and no two regions are within slack.
func FuzzMergeRegions(f *testing.F) {
	f.Add(uint64(1), 10)
	f.Add(uint64(9), 40)
	f.Fuzz(func(t *testing.T, seed uint64, n int) {
		if n < 0 || n > 64 {
			return
		}
		r := rand.New(rand.NewPCG(seed, 0))
		window := rct(pt(0, 0), sz(400, 300))
		in := make([]Rect, n)
		for i := range in {
			in[i] = rct(pt(r.Float64()*500-50, r.Float64()*400-50), sz(r.Float64()*40, r.Float64()*40))
		}
		const slack, most = 4, 6
		out := MergeRegions(in, window, slack, most)
		if len(out) > most {
			t.Fatalf("%d regions, most %d", len(out), most)
		}
		for i, o := range out {
			if o.Intersect(window) != o {
				t.Fatalf("region %v leaves the window", o)
			}
			for _, p := range out[i+1:] {
				if len(out) > 1 && o.Grow(slack).Overlaps(p) {
					t.Fatalf("regions %v and %v were left apart", o, p)
				}
			}
		}
		for _, x := range in {
			x = x.Intersect(window)
			if x.Empty() {
				continue
			}
			covered := false
			for _, o := range out {
				if o.Intersect(x) == x {
					covered = true
				}
			}
			if !covered {
				t.Fatalf("%v is in no region of %v", x, out)
			}
		}
	})
}

func TestMergeRegionsIntoReusesScratch(t *testing.T) {
	window := rct(pt(0, 0), sz(1000, 1000))
	in := []Rect{
		rct(pt(10, 10), sz(10, 10)),
		rct(pt(22, 10), sz(10, 10)),
		rct(pt(500, 500), sz(10, 10)),
		rct(pt(-50, -50), sz(10, 10)),
	}
	want := MergeRegions(in, window, 4, 6)
	scratch := make([]Rect, 0, len(in))
	got := MergeRegionsInto(scratch, in, window, 4, 6)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("MergeRegionsInto = %v, want %v", got, want)
	}
	allocs := testing.AllocsPerRun(100, func() {
		scratch = MergeRegionsInto(scratch, in, window, 4, 6)
	})
	if allocs != 0 {
		t.Fatalf("MergeRegionsInto allocated %v times, want 0", allocs)
	}
}

func BenchmarkMergeRegions(b *testing.B) {
	window := rct(pt(0, 0), sz(1920, 1080))
	for _, n := range []int{4, 32, 128} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			r := rand.New(rand.NewPCG(1, 2))
			in := make([]Rect, n)
			for i := range in {
				in[i] = rct(pt(r.Float64()*1900, r.Float64()*1060), sz(8+r.Float64()*16, 8+r.Float64()*16))
			}
			b.ReportAllocs()
			for b.Loop() {
				MergeRegions(in, window, 4, 6)
			}
		})
	}
}

func BenchmarkMergeRegionsInto(b *testing.B) {
	window := rct(pt(0, 0), sz(1920, 1080))
	r := rand.New(rand.NewPCG(1, 2))
	in := make([]Rect, 4)
	for i := range in {
		in[i] = rct(pt(r.Float64()*1900, r.Float64()*1060), sz(8+r.Float64()*16, 8+r.Float64()*16))
	}
	scratch := make([]Rect, 0, len(in))
	b.ReportAllocs()
	for b.Loop() {
		scratch = MergeRegionsInto(scratch, in, window, 4, 6)
	}
}

func TestMergeRegionsLargeSweepAndZeroAllocInto(t *testing.T) {
	window := rct(pt(0, 0), sz(1920, 1080))
	const slack, most = 4.0, 6

	// Verify L-shape secondary bounding-box absorption in sweep path (N > 32):
	// A and B overlap within slack; their Cover(A,B) encloses C which is far
	// from both A and B individually.
	in := make([]Rect, 0, 200)
	in = append(in,
		rct(pt(10, 10), sz(10, 10)),
		rct(pt(22, 22), sz(10, 10)),
		rct(pt(10, 30), sz(2, 2)), // inside Cover(A,B) = (10,10)-(32,32)
	)
	rng := rand.New(rand.NewPCG(42, 99))
	for len(in) < 200 {
		in = append(in, rct(pt(rng.Float64()*1850, rng.Float64()*1020), sz(8+rng.Float64()*20, 8+rng.Float64()*20)))
	}
	out := MergeRegions(in, window, slack, most)
	if len(out) == 0 || len(out) > most {
		t.Fatalf("len(out) = %d, want in [1, %d]", len(out), most)
	}
	for i, o := range out {
		if o.Intersect(window) != o {
			t.Fatalf("region %v leaves window", o)
		}
		for _, p := range out[i+1:] {
			if o.Grow(slack).Overlaps(p) {
				t.Fatalf("regions %v and %v left within slack", o, p)
			}
		}
	}
	for _, x := range in {
		x = x.Intersect(window)
		if x.Empty() {
			continue
		}
		covered := false
		for _, o := range out {
			if o.Intersect(x) == x {
				covered = true
				break
			}
		}
		if !covered {
			t.Fatalf("input %v not covered by output %v", x, out)
		}
	}

	// MergeRegionsInto for N=128 must allocate 0 times with pre-sized dst.
	in128 := in[:128]
	scratch := make([]Rect, 0, 128)
	allocs := testing.AllocsPerRun(50, func() {
		scratch = MergeRegionsInto(scratch, in128, window, slack, most)
	})
	if allocs != 0 {
		t.Fatalf("MergeRegionsInto(N=128) allocated %v times, want 0", allocs)
	}
}
