package virtual

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

func TestFixedReachesTheRowsTheWindowOverlaps(t *testing.T) {
	for _, tt := range []struct {
		n                 int
		pitch, at, extent float64
		first, last       int
	}{
		{100, 20, 0, 100, 0, 5},
		{100, 20, 10, 100, 0, 6},      // half a row either end
		{100, 20, 1990, 100, 99, 100}, // past the end
		{100, 20, -50, 100, 0, 3},     // before the start
		{0, 20, 0, 100, 0, 0},
		{10, 0, 0, 100, 0, 10}, // no pitch: every row
		{100, 20, 0, math.Inf(1), 0, 100},
		{100, 20, math.Inf(1), 100, 100, 100},
		{100, 20, math.Inf(-1), math.Inf(1), 0, 100},
		{100, 20, 1e30, 100, 100, 100},
		{100, 20, math.NaN(), 100, 0, 0},
		{100, math.NaN(), 0, 100, 0, 100},
	} {
		first, last := Fixed(tt.n, tt.pitch, tt.at, tt.extent)
		if first != tt.first || last != tt.last {
			t.Errorf("Fixed(%d, %v, %v, %v) = %d, %d; want %d, %d", tt.n, tt.pitch, tt.at, tt.extent, first, last, tt.first, tt.last)
		}
	}
}

func TestPlaceUsesMeasuredSizesAndTheEstimateForTheRest(t *testing.T) {
	var e Estimate[string]
	keys := []string{"a", "b", "c", "d"}
	e.Measure("b", 50)
	e.Measure("d", 10)
	e.Place(keys, 30, 2)
	want := []float64{0, 32, 84, 116, 128}
	for i, w := range want {
		if got, ok := e.Start(i); !ok || got != w {
			t.Fatalf("Start(%d) = %v, %v; want %v", i, got, ok, w)
		}
	}
	if _, ok := e.Start(len(want)); ok {
		t.Fatal("Start past the end was found")
	}
	if _, ok := e.Start(-1); ok {
		t.Fatal("Start(-1) was found")
	}
	if got := e.Total(); got != 126 {
		t.Fatalf("Total = %v, want 126", got)
	}
}

func TestRowAtFindsTheRowReachingPastV(t *testing.T) {
	var e Estimate[int]
	e.Place([]int{0, 1, 2}, 10, 0)
	for v, want := range map[float64]int{0: 0, 9.9: 0, 10: 1, 25: 2, 30: 3, 100: 3, -5: 0} {
		if got := e.RowAt(v); got != want {
			t.Errorf("RowAt(%v) = %d, want %d", v, got, want)
		}
	}
}

func TestAnchorMovesWithTheRowsAboveIt(t *testing.T) {
	var e Estimate[int]
	keys := []int{1, 2, 3, 4, 5}
	e.Place(keys, 20, 0)
	e.Anchor(keys, 45) // row 2, key 3, at 40
	if got := e.Moved(keys); got != 0 {
		t.Fatalf("Moved before any change = %v", got)
	}
	e.Measure(1, 50) // 30 more than estimated, above the anchor
	e.Measure(4, 90) // below it: no move
	e.Place(keys, 20, 0)
	if got := e.Moved(keys); got != 30 {
		t.Fatalf("Moved = %v, want 30", got)
	}
	// A row coming in above moves it by as much again.
	keys = append([]int{0}, keys...)
	e.KeysChanged(keys)
	e.Place(keys, 20, 0)
	if got := e.TakeMoved(keys); got != 50 {
		t.Fatalf("TakeMoved after an insert above = %v, want 50", got)
	}
	if got := e.Moved(keys); got != 0 {
		t.Fatalf("Moved after TakeMoved = %v", got)
	}
	// The anchor gone: nothing to measure from.
	e.Anchor(keys, 45)
	e.KeysChanged([]int{4, 5})
	e.Place([]int{4, 5}, 20, 0)
	if got := e.Moved([]int{4, 5}); got != 0 {
		t.Fatalf("Moved with the anchor gone = %v", got)
	}
	e.KeysChanged(keys)
	e.Place(keys, 20, 0)
	// Past the end there is no row to anchor.
	e.Anchor(keys, 1e9)
	if got := e.Moved(keys); got != 0 {
		t.Fatalf("Moved anchored past the end = %v", got)
	}
}

func TestKeysChangedForgetsRowsThatLeft(t *testing.T) {
	var e Estimate[int]
	for k := range 10 {
		e.Measure(k, 100)
	}
	e.KeysChanged([]int{2, 3})
	if len(e.measured) != 2 {
		t.Fatalf("%d sizes kept, want 2", len(e.measured))
	}
	e.Place([]int{2, 5}, 10, 0)
	if got, _ := e.Start(1); got != 100 {
		t.Fatalf("row 2 kept no size: row 5 starts at %v", got)
	}
	if got := e.Total(); got != 110 {
		t.Fatalf("row 5 kept its size: Total %v, want 110", got)
	}
	// KeysChanged prunes stale keys even when len(measured) <= len(keys).
	var e2 Estimate[int]
	e2.Measure(1, 50)
	e2.Measure(2, 60)
	e2.KeysChanged([]int{2, 3, 4, 5})
	if len(e2.measured) != 1 || e2.measured[2] != 60 {
		t.Fatalf("stale key not pruned when len(measured) <= len(keys): %v", e2.measured)
	}
}

func TestAnchorAndMovedBoundsCheckedBeforePlace(t *testing.T) {
	var e Estimate[int]
	keys := []int{1, 2, 3}
	e.Anchor(keys, 0)
	if got := e.Moved(keys); got != 0 {
		t.Fatalf("Moved before Place = %v, want 0", got)
	}
	e.Place(keys[:1], 20, 0)
	e.Anchor(keys, 0)
	if got := e.Moved([]int{10, 20, 1}); got != 0 {
		t.Fatalf("Moved when anchor moved past placed starts = %v, want 0", got)
	}
}

// However rows are measured, the starts climb by each row's size and gap,
// RowAt agrees with them, and the anchor moves by exactly the change in
// size of the rows above it.
func FuzzEstimate(f *testing.F) {
	f.Add(uint64(1), 20, 3.0)
	f.Add(uint64(7), 200, 0.0)
	f.Add(uint64(1), 80, 584.0/7.0)
	f.Fuzz(func(t *testing.T, seed uint64, n int, gap float64) {
		if n < 1 || n > 500 || !(gap >= 0 && gap <= 100) {
			return
		}
		r := rand.New(rand.NewPCG(seed, 0))
		keys := make([]int, n)
		for i := range keys {
			keys[i] = i * 3
		}
		var e Estimate[int]
		e.Place(keys, 25, gap)
		a := r.IntN(n)
		at, _ := e.Start(a)
		e.Anchor(keys, at)
		above := 0.0
		for i, k := range keys {
			if r.IntN(2) == 0 {
				size := float64(r.IntN(100))
				e.Measure(k, size)
				if i < a {
					above += size - 25
				}
			}
		}
		e.Place(keys, 25, gap)
		for i := range n {
			s0, _ := e.Start(i)
			s1, _ := e.Start(i + 1)
			// Start(i) evaluates sum + (i-cnt)*estimate + i*gap analytically, so
			// for a zero-size row with a non-dyadic gap, s0+gap can exceed s1 by
			// a few ULPs even though s1 is exact; starts must still never decrease.
			if s1 < s0 || s1+1e-9*max(1, math.Abs(s1)) < s0+gap {
				t.Fatalf("row %d starts at %v, the next at %v, with gap %v", i, s0, s1, gap)
			}
			if s1 > s0 {
				if got := e.RowAt(s0); got != i {
					t.Fatalf("RowAt(%v) = %d, want %d", s0, got, i)
				}
			}
		}
		if got := e.Moved(keys); !(math.Abs(got-above) <= 1e-9*max(1, math.Abs(above))) {
			t.Fatalf("Moved = %v, want %v", got, above)
		}
	})
}

func BenchmarkFixed(b *testing.B) {
	for b.Loop() {
		Fixed(100_000, 24, 1_234_567, 800)
	}
}

// A layout of a long list as EstimatedExtent makes it: placing every row,
// finding the window's first by where its anchor moved to, measuring the
// rows in view, placing again only if one changed, and anchoring anew.
func BenchmarkEstimateLayout(b *testing.B) {
	for _, n := range []int{1000, 100_000} {
		for _, resize := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/resize=%v", n, resize), func(b *testing.B) {
				keys := make([]int, n)
				var e Estimate[int]
				size := func(k int) float64 { return float64(20 + k%40) }
				for i := range keys {
					keys[i] = i
					if i%3 == 0 {
						e.Measure(i, size(i))
					}
				}
				e.Place(keys, 30, 4)
				e.Anchor(keys, e.Total()/2)
				b.ReportAllocs()
				grow := 0.0
				for b.Loop() {
					e.Place(keys, 30, 4)
					first := e.RowAt(e.Total()/2 + e.Moved(keys))
					changed := false
					if resize {
						grow++
					}
					for i := first; i < min(first+30, n); i++ {
						changed = e.Measure(keys[i], size(i)+grow) || changed
					}
					if changed {
						e.Place(keys, 30, 4)
					}
					at, _ := e.Start(first)
					e.TakeMoved(keys)
					e.Anchor(keys, at)
				}
			})
		}
	}
}

func BenchmarkEstimateKeysChanged(b *testing.B) {
	keys := make([]int, 10_000)
	for i := range keys {
		keys[i] = i
	}
	b.ReportAllocs()
	for b.Loop() {
		var e Estimate[int]
		for k := range 12_000 {
			e.Measure(k, 1)
		}
		e.KeysChanged(keys)
	}
}

// A Place after rows were measured by index works out only the rows from
// the first one changed, and lands every start where placing afresh does;
// the anchor moves by the change in size of the rows above it all the
// same. A Place with nothing changed keeps every start.
func TestPlaceAfterMeasureAtMatchesAFreshPlace(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 0))
	keys := make([]int, 500)
	for i := range keys {
		keys[i] = i * 7
	}
	var e Estimate[int]
	e.Place(keys, 25, 2)
	sizes := make([]float64, len(keys)) // each row's size, as the test keeps it
	for i := range sizes {
		sizes[i] = 25
	}
	for round := range 40 {
		a := r.IntN(len(keys))
		at, _ := e.Start(a)
		e.Anchor(keys, at)
		before := 0.0
		for _, size := range sizes[:a] {
			before += size
		}
		for range 1 + r.IntN(10) {
			i := r.IntN(len(keys))
			sizes[i] = float64(r.IntN(80))
			e.MeasureAt(i, keys[i], sizes[i])
		}
		above := -before
		for _, size := range sizes[:a] {
			above += size
		}
		e.Place(keys, 25, 2)
		if round%3 == 0 {
			e.Place(keys, 25, 2) // nothing changed: every start kept
		}
		var fresh Estimate[int]
		for k, size := range e.measured {
			fresh.Measure(k, size)
		}
		fresh.Place(keys, 25, 2)
		for i := range len(keys) + 1 {
			got, _ := e.Start(i)
			want, _ := fresh.Start(i)
			if got != want {
				t.Fatalf("round %d: row %d starts at %v, a fresh Place puts it at %v", round, i, got, want)
			}
		}
		if got := e.TakeMoved(keys); math.Abs(got-above) > 1e-9 {
			t.Fatalf("round %d: the anchor moved %v, want %v", round, got, above)
		}
	}
	// Keys changed in place are placed afresh once KeysChanged says so.
	keys[0], keys[1] = keys[1], keys[0]
	e.KeysChanged(keys)
	e.Place(keys, 25, 2)
	if got, _ := e.Start(1); got != sizes[1]+2 {
		t.Fatalf("row 1 starts at %v after the keys changed, want %v", got, sizes[1]+2)
	}
	e.Measure(keys[0], 1000)
	e.Place(keys, 25, 2)
	if got, _ := e.Start(1); got != 1002 {
		t.Fatalf("row 1 starts at %v after the keys changed, want 1002", got)
	}
}

// A layout that only scrolled places nothing again.
func BenchmarkEstimatePlaceUnchanged(b *testing.B) {
	keys := make([]int, 100_000)
	for i := range keys {
		keys[i] = i
	}
	var e Estimate[int]
	e.Place(keys, 30, 4)
	b.ReportAllocs()
	for b.Loop() {
		e.Place(keys, 30, 4)
	}
}

func BenchmarkEstimateMeasureAt(b *testing.B) {
	const n = 100_000
	keys := make([]int, n)
	var e Estimate[int]
	for i := range keys {
		keys[i] = i
		if i%3 == 0 {
			e.Measure(i, float64(20+i%40))
		}
	}
	e.Place(keys, 30, 4)
	b.ReportAllocs()
	grow := 0.0
	for b.Loop() {
		grow++
		for i := 50_000; i < 50_030; i++ {
			e.MeasureAt(i, keys[i], float64(20+i%40)+grow)
		}
		e.Place(keys, 30, 4)
		_ = e.RowAt(e.Total() / 2)
		_, _ = e.Start(50_000)
	}
}

func BenchmarkEstimateChangeEstimate(b *testing.B) {
	const n = 100_000
	keys := make([]int, n)
	var e Estimate[int]
	for i := range keys {
		keys[i] = i
		if i%10 == 0 {
			e.Measure(i, float64(20+i%40))
		}
	}
	e.Place(keys, 30, 4)
	b.ReportAllocs()
	est := 30.0
	for b.Loop() {
		est = 61 - est
		e.Place(keys, est, 4)
		_ = e.Total()
	}
}

// TestEstimateFenwickMatchesOracle verifies the Fenwick-tree Estimate matches
// a naive O(N) prefix-sum oracle across Measure, MeasureAt (including values
// equal to the current estimate followed by an estimate change), Place with
// varying estimate/gap, KeysChanged, Anchor, Moved, TakeMoved, Start, Total,
// and RowAt.
func TestEstimateFenwickMatchesOracle(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(42, 99))
	keys := make([]int, 120)
	for i := range keys {
		keys[i] = i * 5
	}
	var e Estimate[int]
	measured := map[int]float64{}
	est, gap := 25.0, 3.0

	oracleStarts := func(ks []int, estimate, g float64) []float64 {
		starts := make([]float64, len(ks)+1)
		at := 0.0
		for i, k := range ks {
			starts[i] = at
			sz, ok := measured[k]
			if !ok {
				sz = estimate
			}
			at += sz + g
		}
		starts[len(ks)] = at
		return starts
	}

	e.Place(keys, est, gap)
	// Edge case: measure a row to exact current estimate, then change estimate.
	if e.MeasureAt(10, keys[10], est) {
		t.Fatal("MeasureAt with value == estimate reported changed=true")
	}
	measured[keys[10]] = est
	if e.Measure(keys[20], est) {
		t.Fatal("Measure with value == estimate reported changed=true")
	}
	measured[keys[20]] = est
	est = 40.0
	e.Place(keys, est, gap)
	want := oracleStarts(keys, est, gap)
	for i, w := range want {
		if got, ok := e.Start(i); !ok || got != w {
			t.Fatalf("after estimate change: Start(%d) = %v, %v; want %v", i, got, ok, w)
		}
	}

	// Randomized rounds mixing MeasureAt, Measure, estimate/gap changes, and KeysChanged.
	nextKey := 10_000
	for round := range 80 {
		if len(keys) > 0 && round%4 == 0 {
			a := r.IntN(len(keys))
			at, _ := e.Start(a)
			e.Anchor(keys, at)
		}
		switch r.IntN(5) {
		case 0: // MeasureAt burst
			for range 1 + r.IntN(8) {
				if len(keys) == 0 {
					break
				}
				i := r.IntN(len(keys))
				sz := float64(r.IntN(100))
				e.MeasureAt(i, keys[i], sz)
				measured[keys[i]] = sz
			}
		case 1: // index-less Measure
			for range 1 + r.IntN(5) {
				if len(keys) == 0 {
					break
				}
				k := keys[r.IntN(len(keys))]
				sz := float64(r.IntN(100))
				e.Measure(k, sz)
				measured[k] = sz
			}
		case 2: // change estimate and/or gap
			est = float64(10 + r.IntN(50))
			gap = float64(r.IntN(10))
		case 3: // KeysChanged: insert/delete/swap
			if len(keys) > 10 && r.IntN(2) == 0 {
				del := r.IntN(len(keys))
				delete(measured, keys[del])
				keys = append(keys[:del], keys[del+1:]...)
			} else {
				pos := r.IntN(len(keys) + 1)
				keys = append(keys, 0)
				copy(keys[pos+1:], keys[pos:])
				keys[pos] = nextKey
				nextKey++
			}
			e.KeysChanged(keys)
		case 4: // measure exact current estimate then change estimate
			if len(keys) > 0 {
				i := r.IntN(len(keys))
				e.MeasureAt(i, keys[i], est)
				measured[keys[i]] = est
				est = float64(10 + r.IntN(50))
			}
		}
		e.Place(keys, est, gap)
		want = oracleStarts(keys, est, gap)
		for i, w := range want {
			if got, ok := e.Start(i); !ok || math.Abs(got-w) > 1e-9 {
				t.Fatalf("round %d: Start(%d) = %v, %v; want %v", round, i, got, ok, w)
			}
		}
		wantTotal := max(want[len(keys)]-gap, 0)
		if len(keys) == 0 {
			wantTotal = 0
		}
		if got := e.Total(); math.Abs(got-wantTotal) > 1e-9 {
			t.Fatalf("round %d: Total() = %v, want %v", round, got, wantTotal)
		}
		// Spot-check RowAt across boundaries.
		for _, v := range []float64{-10, 0, wantTotal / 3, wantTotal / 2, wantTotal - 0.5, wantTotal, wantTotal + 100} {
			wantRow := 0
			for wantRow < len(keys) && want[wantRow+1] <= v {
				wantRow++
			}
			if got := e.RowAt(v); got != wantRow {
				t.Fatalf("round %d: RowAt(%v) = %d, want %d", round, v, got, wantRow)
			}
		}
	}
}

// PERF-5: Unindexed Measure near anchor/cursor resolves incrementally without
// full O(N) rebuild, falls back cleanly for out-of-window keys and small-slice
// duplicates, and KeysChanged reuses measuredSpare without per-call map allocs.
func TestEstimateUnindexedMeasureIncrementalAndSpareMapReuse(t *testing.T) {
	t.Parallel()
	const n = 2000
	keys := make([]int, n)
	var e Estimate[int]
	want := make([]float64, n)
	for i := range keys {
		keys[i] = i * 3
		want[i] = 30
	}
	e.Place(keys, 30, 4)
	e.Anchor(keys, e.Total()/2)

	// 1. In-window unindexed Measure around cursor/anchor resolves incrementally.
	first := e.RowAt(e.Total() / 2)
	for i := first; i < first+30; i++ {
		sz := float64(25 + i%45)
		e.Measure(keys[i], sz)
		want[i] = sz
	}
	e.Place(keys, 30, 4)

	// 2. Out-of-window unindexed Measure falls back to full rebuild cleanly.
	e.Measure(keys[5], 99)
	want[5] = 99
	e.Measure(keys[n-3], 77)
	want[n-3] = 77
	e.Place(keys, 30, 4)

	at := 0.0
	for i := range n {
		got, ok := e.Start(i)
		if !ok || math.Abs(got-at) > 1e-9 {
			t.Fatalf("Start(%d) = (%v, %v), want %v", i, got, ok, at)
		}
		at += want[i] + 4
	}

	// 3. Small slice with duplicate keys still updates all occurrences.
	dupKeys := []int{10, 20, 10, 30}
	var ed Estimate[int]
	ed.Place(dupKeys, 10, 0)
	ed.Measure(10, 25)
	ed.Place(dupKeys, 10, 0)
	// Row 0: 25, Row 1: 10, Row 2: 25, Row 3: 10 -> total 70.
	if got := ed.Total(); got != 70 {
		t.Fatalf("duplicate-key unindexed Measure Total() = %v, want 70", got)
	}

	// 4. KeysChanged swaps measured and measuredSpare in steady state.
	e.KeysChanged(keys)
	e.KeysChanged(keys)
	if e.measuredSpare == nil {
		t.Fatal("KeysChanged did not populate measuredSpare for reuse")
	}
	e.Place(keys, 30, 4)
	if got, _ := e.Start(6); math.Abs(got-(5*34+99+4)) > 1e-9 {
		t.Fatalf("after steady KeysChanged, Start(6) = %v, want %v", got, 5*34+99+4)
	}
}

// Regression test: mixing MeasureAt and unindexed Measure on the same key
// before Place on a fresh Estimate (where measuredIdx == nil) must always land
// on the latest size in both orderings (MeasureAt->Measure and Measure->MeasureAt),
// both in-window and out-of-window.
func TestEstimateFreshMixedMeasureAtAndMeasureOrdering(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		n    int
		idx  int
	}{
		{"small", 20, 5},
		{"large_in_window", 2000, 10},
		{"large_out_of_window", 2000, 1500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			keys := make([]int, tc.n)
			for i := range keys {
				keys[i] = i * 7
			}
			const est, gap = 30.0, 4.0

			// Ordering 1: MeasureAt(i, k, 50) then Measure(k, 80) -> want 80.
			var e1 Estimate[int]
			e1.Place(keys, est, gap)
			if e1.measuredIdx != nil {
				t.Fatal("expected nil measuredIdx on fresh unmeasured Estimate")
			}
			e1.MeasureAt(tc.idx, keys[tc.idx], 50)
			e1.Measure(keys[tc.idx], 80)
			e1.Place(keys, est, gap)
			wantStart1 := float64(tc.idx)*(est+gap) + 80 + gap
			if got, ok := e1.Start(tc.idx + 1); !ok || math.Abs(got-wantStart1) > 1e-9 {
				t.Fatalf("MeasureAt->Measure: Start(%d) = (%v, %v), want %v", tc.idx+1, got, ok, wantStart1)
			}
			wantTotal1 := float64(tc.n-1)*est + 80 + float64(tc.n-1)*gap
			if got := e1.Total(); math.Abs(got-wantTotal1) > 1e-9 {
				t.Fatalf("MeasureAt->Measure: Total() = %v, want %v", got, wantTotal1)
			}

			// Ordering 2: Measure(k, 50) then MeasureAt(i, k, 80) -> want 80.
			var e2 Estimate[int]
			e2.Place(keys, est, gap)
			e2.Measure(keys[tc.idx], 50)
			e2.MeasureAt(tc.idx, keys[tc.idx], 80)
			e2.Place(keys, est, gap)
			if got, ok := e2.Start(tc.idx + 1); !ok || math.Abs(got-wantStart1) > 1e-9 {
				t.Fatalf("Measure->MeasureAt: Start(%d) = (%v, %v), want %v", tc.idx+1, got, ok, wantStart1)
			}
			if got := e2.Total(); math.Abs(got-wantTotal1) > 1e-9 {
				t.Fatalf("Measure->MeasureAt: Total() = %v, want %v", got, wantTotal1)
			}

			// Ordering 3: MeasureAt(i, k, 50) -> Measure(k, 80) -> MeasureAt(i, k, 95) -> want 95.
			var e3 Estimate[int]
			e3.Place(keys, est, gap)
			e3.MeasureAt(tc.idx, keys[tc.idx], 50)
			e3.Measure(keys[tc.idx], 80)
			e3.MeasureAt(tc.idx, keys[tc.idx], 95)
			e3.Place(keys, est, gap)
			wantStart3 := float64(tc.idx)*(est+gap) + 95 + gap
			if got, ok := e3.Start(tc.idx + 1); !ok || math.Abs(got-wantStart3) > 1e-9 {
				t.Fatalf("MeasureAt->Measure->MeasureAt: Start(%d) = (%v, %v), want %v", tc.idx+1, got, ok, wantStart3)
			}
		})
	}
}

func BenchmarkEstimateKeysChangedSteady(b *testing.B) {
	keys := make([]int, 10_000)
	var e Estimate[int]
	for i := range keys {
		keys[i] = i
		e.Measure(i, float64(20+i%30))
	}
	e.KeysChanged(keys) // warm spare map
	b.ReportAllocs()
	for b.Loop() {
		e.KeysChanged(keys)
	}
}

func TestEstimateSplicePositionalDrasticShrink(t *testing.T) {
	t.Parallel()
	const n = 5000
	keys := make([]int, n)
	for i := range keys {
		keys[i] = i
	}
	var e Estimate[int]
	e.Place(keys, 30, 4)
	e.MeasureAt(2, 2, 50)
	e.MeasureAt(100, 100, 75)
	e.MeasureAt(4000, 4000, 90)
	e.Place(keys, 30, 4)

	// Shrink drastically from 5000 to 10: must prune measured rows >= 10 without
	// invoking dropKey O(oldLen-newLen) times.
	dropCalls := 0
	e.SplicePositional(n, 10, func(i int) int {
		dropCalls++
		return i
	})
	if dropCalls != 0 {
		t.Fatalf("drastic shrink called dropKey %d times, want 0", dropCalls)
	}
	e.Place(keys[:10], 30, 4)
	// Row 2 is 50, remaining 9 rows are 30, 9 gaps of 4 => 50 + 9*30 + 9*4 = 356.
	if got := e.Total(); got != 356 {
		t.Fatalf("Total after drastic shrink = %v, want 356", got)
	}

	// Shrink to 0 must clear measured state cleanly.
	e.SplicePositional(10, 0, func(i int) int { return i })
	e.Place(nil, 30, 4)
	if got := e.Total(); got != 0 {
		t.Fatalf("Total after shrink to 0 = %v, want 0", got)
	}
}
