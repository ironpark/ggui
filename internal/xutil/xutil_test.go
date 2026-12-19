package xutil

import (
	"math"
	"testing"
)

func TestPickChoosesByCondition(t *testing.T) {
	t.Parallel()
	if got := Pick(true, "a", "b"); got != "a" {
		t.Errorf("Pick(true) = %q, want the first value", got)
	}
	if got := Pick(false, 1, 2); got != 2 {
		t.Errorf("Pick(false) = %d, want the second value", got)
	}
	var none []int
	if got := Pick(false, []int{1}, none); got != nil {
		t.Errorf("Pick(false) with a nil slice = %v, want nil", got)
	}
}

func TestClampKeepsValuesWithinBounds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ v, lo, hi, want int }{
		{5, 0, 10, 5},
		{-3, 0, 10, 0},
		{12, 0, 10, 10},
		{0, 0, 10, 0},
		{10, 0, 10, 10},
		{7, 7, 7, 7},
		{-1, 3, 1, 3}, // contradicting bounds, below both: lo
	} {
		if got := Clamp(tc.v, tc.lo, tc.hi); got != tc.want {
			t.Errorf("Clamp(%d, %d, %d) = %d, want %d", tc.v, tc.lo, tc.hi, got, tc.want)
		}
	}
	if got := Clamp("m", "a", "k"); got != "k" {
		t.Errorf(`Clamp("m", "a", "k") = %q, want "k"`, got)
	}
	if got := Clamp(-0.5, 0.0, 1.0); got != 0 {
		t.Errorf("Clamp(-0.5, 0, 1) = %v, want 0", got)
	}
	if got := Clamp(math.Inf(1), 0, 100.0); got != 100 {
		t.Errorf("Clamp(+Inf, 0, 100) = %v, want 100", got)
	}
	if got := Clamp(math.NaN(), 2.0, 10.0); got != 2.0 {
		t.Errorf("Clamp(NaN, 2, 10) = %v, want 2", got)
	}
	if got := Clamp(float32(math.NaN()), float32(3), float32(1)); got != 3 {
		t.Errorf("Clamp(float32(NaN), 3, 1) = %v, want 3", got)
	}
}

// The package comment promises lo for contradicting bounds whatever v is.
func TestClampContradictingBoundsReturnsLo(t *testing.T) {
	t.Parallel()
	for _, v := range []int{-1, 3, 4, 5, 10} {
		if got := Clamp(v, 5, 3); got != 5 {
			t.Errorf("Clamp(%d, 5, 3) = %d, want lo (5) for contradicting bounds", v, got)
		}
	}
}

func TestBoundedReplacesOnlyPositiveInfinity(t *testing.T) {
	t.Parallel()
	if got := Bounded(math.Inf(1), 42); got != 42 {
		t.Errorf("Bounded(+Inf, 42) = %v, want the fallback", got)
	}
	for _, v := range []float64{0, -7.5, 1e300, math.Inf(-1)} {
		if got := Bounded(v, 42); got != v {
			t.Errorf("Bounded(%v, 42) = %v, want %v unchanged", v, got, v)
		}
	}
	if got := Bounded(math.NaN(), 42); !math.IsNaN(got) {
		t.Errorf("Bounded(NaN, 42) = %v, want NaN unchanged", got)
	}
}

// FuzzClamp checks Clamp against its contract for well-formed bounds: the
// result lies in [lo, hi], a value already inside is kept, clamping twice
// changes nothing, and it agrees with min(max(v, lo), hi).
func FuzzClamp(f *testing.F) {
	f.Add(int64(5), int64(0), int64(10))
	f.Add(int64(-5), int64(0), int64(10))
	f.Add(int64(50), int64(0), int64(10))
	f.Add(int64(3), int64(3), int64(3))
	f.Add(int64(math.MinInt64), int64(math.MinInt64), int64(math.MaxInt64))
	f.Fuzz(func(t *testing.T, v, lo, hi int64) {
		if lo > hi {
			lo, hi = hi, lo
		}
		got := Clamp(v, lo, hi)
		if got < lo || got > hi {
			t.Fatalf("Clamp(%d, %d, %d) = %d, outside the bounds", v, lo, hi, got)
		}
		if v >= lo && v <= hi && got != v {
			t.Fatalf("Clamp(%d, %d, %d) = %d, want the value kept", v, lo, hi, got)
		}
		if again := Clamp(got, lo, hi); again != got {
			t.Fatalf("Clamp is not idempotent: %d then %d", got, again)
		}
		if ref := min(max(v, lo), hi); got != ref {
			t.Fatalf("Clamp(%d, %d, %d) = %d, want %d", v, lo, hi, got, ref)
		}
	})
}

func TestSameComparesWithoutPanicking(t *testing.T) {
	t.Parallel()
	p, q := new(int), new(int)
	ch1, ch2 := make(chan int), make(chan int)
	fn1 := func() {}
	fn2 := func() {}
	var nilFn func()
	var nilSlice []int
	var nilMap map[int]int

	type comparablePair struct {
		a int
		s string
	}
	type funcPair struct {
		a  int
		fn func()
	}
	type slicePair struct {
		a int
		s []int
	}
	type mapPair struct {
		a int
		m map[string]int
	}
	type box struct {
		v any
	}

	for _, c := range []struct {
		name string
		a, b any
		want bool
	}{
		{"both nil", nil, nil, true},
		{"same pointer", p, p, true},
		{"different pointers", p, q, false},
		{"same chan", ch1, ch1, true},
		{"different chans", ch1, ch2, false},
		{"equal strings", "a", "a", true},
		{"different strings", "a", "b", false},
		{"equal bools", true, true, true},
		{"equal ints", 42, 42, true},
		{"different numeric types", 1, int64(1), false},
		{"NaN", math.NaN(), math.NaN(), false},
		{"equal arrays", [2]int{1, 2}, [2]int{1, 2}, true},
		{"different arrays", [2]int{1, 2}, [2]int{1, 3}, false},
		{"equal comparable structs", comparablePair{1, "x"}, comparablePair{1, "x"}, true},
		{"different comparable structs", comparablePair{1, "x"}, comparablePair{2, "x"}, false},
		{"same func", fn1, fn1, false},
		{"different funcs", fn1, fn2, false},
		{"nil funcs", nilFn, nilFn, false},
		{"func vs nil", nilFn, nil, false},
		{"slices", []int{1}, []int{1}, false},
		{"nil slices", nilSlice, nilSlice, false},
		{"slice vs nil", nilSlice, nil, false},
		{"maps", map[int]int{1: 2}, map[int]int{1: 2}, false},
		{"nil maps", nilMap, nilMap, false},
		{"map vs nil", map[int]int{}, nil, false},
		{"struct with func", funcPair{1, nil}, funcPair{1, nil}, false},
		{"struct with slice", slicePair{1, []int{1}}, slicePair{1, []int{1}}, false},
		{"struct with map", mapPair{1, map[string]int{"a": 1}}, mapPair{1, map[string]int{"a": 1}}, false},
		{"array of slices", [1][]int{{1}}, [1][]int{{1}}, false},
		{"interface field holding comparable equal", box{1}, box{1}, true},
		{"interface field holding comparable unequal", box{1}, box{2}, false},
		{"interface field holding slice", box{[]int{1}}, box{[]int{1}}, false},
		{"interface field holding func", box{fn1}, box{fn1}, false},
	} {
		if got := Same(c.a, c.b); got != c.want {
			t.Errorf("%s: Same(%T, %T) = %v, want %v", c.name, c.a, c.b, got, c.want)
		}
	}
}

// Comparing funcs, slices, maps, and statically non-comparable structs takes
// the fast path rather than panicking and recovering in sameGuarded.
func TestSameNonComparableFastPathDoesNotAllocate(t *testing.T) {
	type funcPair struct {
		a  int
		fn func()
	}
	type slicePair struct {
		s []int
	}
	var (
		fnA any = func() {}
		fnB any = func() {}
		slA any = []int{1}
		slB any = []int{1}
		mpA any = map[int]int{1: 2}
		mpB any = map[int]int{1: 2}
		fpA any = funcPair{1, nil}
		fpB any = funcPair{1, nil}
		spA any = slicePair{[]int{1}}
		spB any = slicePair{[]int{1}}
	)
	for _, tc := range []struct {
		name string
		a, b any
	}{
		{"func", fnA, fnB},
		{"slice", slA, slB},
		{"map", mpA, mpB},
		{"struct with func", fpA, fpB},
		{"struct with slice", spA, spB},
	} {
		if allocs := testing.AllocsPerRun(100, func() {
			if Same(tc.a, tc.b) {
				t.Fatalf("%s: Same returned true, want false", tc.name)
			}
		}); allocs != 0 {
			t.Errorf("%s: Same allocated %v times per call, want 0", tc.name, allocs)
		}
	}
}
