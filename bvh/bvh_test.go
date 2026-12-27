package bvh

import (
	"math"
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

func hasPointers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Map, reflect.Func, reflect.Slice, reflect.String, reflect.Interface:
		return true
	case reflect.Array:
		return t.Len() > 0 && hasPointers(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if hasPointers(t.Field(i).Type) {
				return true
			}
		}
	}
	return false
}

func TestArenaNodeLayoutsArePointerFree(t *testing.T) {
	t.Parallel()
	if hasPointers(reflect.TypeFor[Box]()) {
		t.Fatal("Box must be pointer-free for GC noscan")
	}
	if hasPointers(reflect.TypeFor[treeNode]()) {
		t.Fatal("treeNode must be pointer-free for GC noscan")
	}
	if sz := unsafe.Sizeof(Box{}); sz != 32 {
		t.Errorf("sizeof(Box) = %d, want 32", sz)
	}
	if sz := unsafe.Sizeof(treeNode{}); sz != 48 {
		t.Errorf("sizeof(treeNode) = %d, want 48", sz)
	}
}

func TestBoxPrimitivesAndSpecialFloats(t *testing.T) {
	t.Parallel()
	nan := math.NaN()
	empty := EmptyBox()
	if !empty.IsEmpty() {
		t.Fatal("EmptyBox must be empty")
	}
	if !FromXYWH(0, 0, -1, 5).IsEmpty() || !FromXYWH(nan, 0, 5, 5).IsEmpty() {
		t.Fatal("negative or NaN FromXYWH must be empty")
	}
	pt := FromXYWH(3, 4, 0, 0)
	if pt.IsEmpty() || !pt.Contains(3, 4) || pt.Area() != 0 {
		t.Fatalf("point box broken: %+v", pt)
	}
	a := NewBox(0, 0, 10, 10)
	b := NewBox(10, 0, 20, 10) // touching on x=10
	if !a.Overlaps(b) {
		t.Fatal("touching boxes must overlap in closed Overlaps")
	}
	if a.OverlapsStrict(b) {
		t.Fatal("touching boxes must not overlap in OverlapsStrict")
	}
	if u := a.Union(empty); u != a {
		t.Fatalf("Union with empty = %+v, want %+v", u, a)
	}
	if u := a.Union(NewBox(nan, 0, 5, 5)); u != a {
		t.Fatalf("Union with NaN box = %+v, want %+v", u, a)
	}
	if inter := a.Intersect(NewBox(5, 5, 15, 15)); inter != NewBox(5, 5, 10, 10) {
		t.Fatalf("Intersect = %+v", inter)
	}
	if !a.Intersect(NewBox(20, 20, 30, 30)).IsEmpty() {
		t.Fatal("disjoint Intersect must be empty")
	}
	if got := a.MinDistSq(13, 14); got != 25 {
		t.Fatalf("MinDistSq(13,14) = %v, want 25", got)
	}
	if got := empty.MinDistSq(0, 0); !math.IsInf(got, 1) {
		t.Fatalf("empty.MinDistSq = %v, want +Inf", got)
	}
	if !math.IsInf(a.MinDistSq(nan, 0), 1) {
		t.Fatal("MinDistSq(NaN) must be +Inf")
	}
}

func TestOrderedIndexEdgeCasesAndUpdate(t *testing.T) {
	t.Parallel()
	var idx OrderedIndex
	idx.Reset(0)
	idx.Finish()
	if idx.Len() != 0 || !idx.Bounds().IsEmpty() || idx.Mask() != 0 {
		t.Fatalf("empty index state: len=%d bounds=%+v mask=%d", idx.Len(), idx.Bounds(), idx.Mask())
	}

	// Build with empty/NaN items mixed with valid items and masks.
	idx.ResetMasked(25)
	for i := range 25 {
		switch i {
		case 0, 12, 24:
			idx.Add(EmptyBox(), 1) // empty sentinel tagged with bit 0
		case 5:
			idx.Add(NewBox(math.NaN(), 0, 10, 10), 2)
		default:
			x := float64(i * 10)
			idx.Add(FromXYWH(x, 0, 15, 10), uint32(1<<(i%4)))
		}
	}
	idx.Finish()

	// Infinite query box must still skip empty/NaN leaves.
	infBox := NewBox(math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1))
	var got []int
	idx.QueryBox(infBox, 0, func(i int) bool {
		got = append(got, i)
		return true
	})
	for _, emptyIdx := range []int{0, 5, 12, 24} {
		if slices.Contains(got, emptyIdx) {
			t.Fatalf("QueryBox(inf) returned empty/NaN leaf %d: %v", emptyIdx, got)
		}
	}

	// QueryBoxOrMask must include empty sentinels (mask 1) in exact ascending order.
	got = got[:0]
	idx.QueryBoxOrMask(NewBox(100, 0, 110, 10), 1, func(i int) bool {
		got = append(got, i)
		return true
	})
	if !slices.IsSorted(got) {
		t.Fatalf("QueryBoxOrMask not sorted: %v", got)
	}
	for _, must := range []int{0, 10, 11, 12, 24} {
		if !slices.Contains(got, must) {
			t.Fatalf("QueryBoxOrMask missing %d: got %v", must, got)
		}
	}

	// Update leaf 5 from NaN to a valid box and verify queries see it immediately.
	idx.Update(5, NewBox(500, 500, 510, 510), 8)
	var hits []int
	idx.QueryPointReverse(505, 505, 8, func(i int) bool {
		hits = append(hits, i)
		return true
	})
	if !slices.Equal(hits, []int{5}) {
		t.Fatalf("after Update(5): got %v, want [5]", hits)
	}
	if !idx.Bounds().Contains(505, 505) {
		t.Fatalf("root bounds not updated: %+v", idx.Bounds())
	}
}

func TestOrderedGenericWrapper(t *testing.T) {
	t.Parallel()
	var o Ordered[string]
	o.Reset(4)
	o.Add(FromXYWH(0, 0, 20, 20), 1, "back")
	o.Add(FromXYWH(5, 5, 20, 20), 2, "mid")
	o.Add(FromXYWH(10, 10, 20, 20), 1, "front")
	o.Finish()

	var rev []string
	o.QueryPointReverse(12, 12, 0, func(_ int, v string) bool {
		rev = append(rev, v)
		return true
	})
	if !slices.Equal(rev, []string{"front", "mid", "back"}) {
		t.Fatalf("QueryPointReverse = %v", rev)
	}

	var masked []string
	o.QueryPointReverse(12, 12, 1, func(_ int, v string) bool {
		masked = append(masked, v)
		return true
	})
	if !slices.Equal(masked, []string{"front", "back"}) {
		t.Fatalf("QueryPointReverse masked = %v", masked)
	}
}

func TestTreeZeroValueStaleHandlesAndEdgeCases(t *testing.T) {
	t.Parallel()
	var tr Tree[string] // zero value usable without New
	if tr.Len() != 0 || !tr.Bounds().IsEmpty() || tr.Height() != 0 {
		t.Fatalf("zero Tree state broken")
	}
	if _, _, _, ok := tr.Nearest(0, 0, math.Inf(1)); ok {
		t.Fatal("Nearest on empty tree returned ok=true")
	}
	if tr.Has(0) || tr.Remove(0) || tr.Update(0, NewBox(0, 0, 1, 1)) {
		t.Fatal("zero handle must be rejected")
	}

	h1 := tr.Insert(FromXYWH(0, 0, 10, 10), "one")
	h2 := tr.Insert(EmptyBox(), "empty")
	if err := tr.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	// Empty box should not be returned by Nearest even with +Inf maxDist.
	nh, nv, dist, ok := tr.Nearest(100, 100, math.Inf(1))
	if !ok || nh != h1 || nv != "one" || dist == 0 {
		t.Fatalf("Nearest with empty sibling: ok=%v h=%v v=%q dist=%v", ok, nh, nv, dist)
	}

	// Removing h1 invalidates it even after slot reuse.
	if !tr.Remove(h1) {
		t.Fatal("Remove(h1) failed")
	}
	if tr.Has(h1) || tr.Remove(h1) || tr.SetValue(h1, "stale") {
		t.Fatal("removed handle must remain invalid")
	}
	h3 := tr.Insert(FromXYWH(50, 50, 10, 10), "three")
	if h3 == h1 || tr.Has(h1) {
		t.Fatalf("slot reuse collided handle: h1=%v h3=%v", h1, h3)
	}
	if v, ok := tr.Get(h3); !ok || v != "three" {
		t.Fatalf("Get(h3) = %q, %v", v, ok)
	}
	if !tr.Remove(h2) || !tr.Remove(h3) {
		t.Fatal("cleanup removes failed")
	}
	if tr.Len() != 0 || !tr.Bounds().IsEmpty() {
		t.Fatalf("after removing all: len=%d bounds=%+v", tr.Len(), tr.Bounds())
	}
	if err := tr.Validate(); err != nil {
		t.Fatalf("Validate after drain: %v", err)
	}
}

func TestTreeAxisParallelAndClosestRay(t *testing.T) {
	t.Parallel()
	var tr Tree[int]
	entries := []Entry[int]{
		{Box: FromXYWH(10, 0, 5, 10), Value: 1},
		{Box: FromXYWH(30, 0, 5, 10), Value: 2},
		{Box: FromXYWH(50, 0, 5, 10), Value: 3},
		{Box: FromXYWH(0, 25, 10, 5), Value: 4},
	}
	tr.Build(entries, nil)
	if err := tr.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	// Horizontal ray (dy == 0) along +X hitting 1, 2, 3; closest-hit shrinks maxT.
	bestVal := -1
	bestT := math.Inf(1)
	tr.QueryRay(0, 5, 1, 0, 100, func(_ Handle, v int, hitT float64) (float64, bool) {
		if hitT < bestT {
			bestT = hitT
			bestVal = v
		}
		return bestT, true
	})
	if bestVal != 1 || bestT != 10 {
		t.Fatalf("horizontal ray closest = (%d, %v), want (1, 10)", bestVal, bestT)
	}

	// Vertical ray (dx == 0) along +Y hitting 4.
	bestVal = -1
	bestT = math.Inf(1)
	tr.QueryRay(5, 0, 0, 1, 100, func(_ Handle, v int, hitT float64) (float64, bool) {
		if hitT < bestT {
			bestT = hitT
			bestVal = v
		}
		return bestT, true
	})
	if bestVal != 4 || bestT != 25 {
		t.Fatalf("vertical ray closest = (%d, %v), want (4, 25)", bestVal, bestT)
	}

	// Negative-direction ray along -X starting at x=100 hitting 3 first.
	bestVal = -1
	bestT = math.Inf(1)
	tr.QueryRay(100, 5, -1, 0, 100, func(_ Handle, v int, hitT float64) (float64, bool) {
		if hitT < bestT {
			bestT = hitT
			bestVal = v
		}
		return bestT, true
	})
	if bestVal != 3 || bestT != 45 {
		t.Fatalf("negative ray closest = (%d, %v), want (3, 45)", bestVal, bestT)
	}
}

func TestTreeDegenerateIdenticalBoxesStayBalanced(t *testing.T) {
	t.Parallel()
	var tr Tree[int]
	const n = 512
	box := FromXYWH(10, 10, 20, 20)
	for i := range n {
		tr.Insert(box, i)
	}
	if err := tr.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	// AVL height bound for 512 nodes is <= 13 (strictly O(log N), never 511).
	if h := tr.Height(); h > 16 {
		t.Fatalf("identical boxes produced unbalanced height %d for n=%d", h, n)
	}
}

func TestZeroAllocQueries(t *testing.T) {
	const n = 512
	var oi OrderedIndex
	boxes, masks := oi.PrepareMasked(n)
	entries := make([]Entry[int], n)
	for i := range n {
		b := FromXYWH(float64((i%32)*20), float64((i/32)*20), 16, 16)
		boxes[i] = b
		masks[i] = uint32(1 << (i % 4))
		entries[i] = Entry[int]{Box: b, Value: i}
	}
	oi.Finish()

	var tr Tree[int]
	tr.Build(entries, nil)

	if allocs := testing.AllocsPerRun(50, func() {
		oi.QueryPointReverse(205, 105, 1, func(int) bool { return false })
		oi.QueryBoxOrMask(NewBox(100, 100, 180, 180), 2, func(int) bool { return true })
	}); allocs != 0 {
		t.Fatalf("OrderedIndex warm queries allocated %v times, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(50, func() {
		tr.QueryPoint(205, 105, func(Handle, int) bool { return true })
		tr.QueryBox(NewBox(100, 100, 180, 180), func(Handle, int) bool { return true })
		tr.QueryCircle(205, 105, 30, func(Handle, int) bool { return true })
		tr.QueryRay(0, 105, 1, 0, 800, func(_ Handle, _ int, hitT float64) (float64, bool) { return hitT, true })
		_, _, _, _ = tr.Nearest(205, 105, math.Inf(1))
		tr.Pairs(func(Handle, int, Handle, int) bool { return true })
	}); allocs != 0 {
		t.Fatalf("Tree warm queries allocated %v times, want 0", allocs)
	}
}

func TestEdgeCasesRegression(t *testing.T) {
	t.Parallel()

	// 1. OrderedIndex.Finish called twice must be idempotent.
	var oi OrderedIndex
	oi.Reset(4)
	oi.Add(FromXYWH(0, 0, 10, 10), 1)
	oi.Add(FromXYWH(20, 0, 10, 10), 2)
	oi.Finish()
	oi.Finish()
	if oi.Len() != 2 {
		t.Fatalf("double Finish corrupted Len=%d, want 2", oi.Len())
	}
	var hits []int
	oi.QueryPoint(5, 5, 0, func(i int) bool { hits = append(hits, i); return true })
	if !slices.Equal(hits, []int{0}) {
		t.Fatalf("double Finish QueryPoint = %v, want [0]", hits)
	}

	// 2. Ordered[T].Set and All.
	var ord Ordered[string]
	ord.Reset(2)
	ord.Add(FromXYWH(0, 0, 10, 10), 0, "a")
	ord.Add(FromXYWH(10, 0, 10, 10), 0, "b")
	ord.Finish()
	ord.Set(1, "B")
	var vals []string
	for _, v := range ord.All {
		vals = append(vals, v)
	}
	if !slices.Equal(vals, []string{"a", "B"}) {
		t.Fatalf("Ordered.All after Set = %v", vals)
	}

	// 3. QueryCircle with r=+Inf and r=1e200 (r*r overflow) must skip empty leaves.
	for _, fat := range []bool{false, true} {
		var opts Options
		if fat {
			opts = Options{FatMargin: 4}
		}
		tr := New[string](4, opts)
		tr.Insert(EmptyBox(), "empty")
		tr.Insert(FromXYWH(10, 10, 5, 5), "near")
		tr.Insert(FromXYWH(1e201, 0, 1, 1), "far")

		var gotInf []string
		tr.QueryCircle(0, 0, math.Inf(1), func(_ Handle, v string) bool {
			gotInf = append(gotInf, v)
			return true
		})
		slices.Sort(gotInf)
		if !slices.Equal(gotInf, []string{"far", "near"}) {
			t.Fatalf("fat=%v QueryCircle(+Inf) = %v, want [far near]", fat, gotInf)
		}

		var gotHuge []string
		tr.QueryCircle(0, 0, 1e200, func(_ Handle, v string) bool {
			gotHuge = append(gotHuge, v)
			return true
		})
		if !slices.Equal(gotHuge, []string{"near"}) {
			t.Fatalf("fat=%v QueryCircle(1e200) = %v, want [near]", fat, gotHuge)
		}

		// 4. QueryRay with ±Inf origin/direction must yield zero hits (no 0*Inf=NaN false hits).
		rayHits := 0
		for _, tc := range [][4]float64{
			{math.Inf(1), 0, 1, 0},
			{0, math.Inf(-1), 0, 1},
			{0, 0, math.Inf(1), 0},
			{0, 0, 0, math.Inf(-1)},
		} {
			tr.QueryRay(tc[0], tc[1], tc[2], tc[3], math.Inf(1), func(_ Handle, _ string, tHit float64) (float64, bool) {
				rayHits++
				return tHit, true
			})
		}
		if rayHits != 0 {
			t.Fatalf("fat=%v QueryRay with Inf args produced %d false hits", fat, rayHits)
		}
	}

	// 5. Infinite boxes in dynamic Insert and bulk Build must not corrupt SAH/balance.
	var infTree Tree[int]
	infTree.Insert(NewBox(math.Inf(-1), 0, math.Inf(1), 10), 1)
	infTree.Insert(NewBox(0, math.Inf(-1), 10, math.Inf(1)), 2)
	for i := range 20 {
		infTree.Insert(FromXYWH(float64(i*5), float64(i*5), 4, 4), 10+i)
	}
	if err := infTree.Validate(); err != nil {
		t.Fatalf("Validate with infinite boxes: %v", err)
	}
	var infHits []int
	infTree.QueryPoint(5, 5, func(_ Handle, v int) bool {
		infHits = append(infHits, v)
		return true
	})
	if !slices.Contains(infHits, 1) || !slices.Contains(infHits, 2) {
		t.Fatalf("infinite boxes missing from QueryPoint(5,5): %v", infHits)
	}
	infTree.Rebuild()
	if err := infTree.Validate(); err != nil {
		t.Fatalf("Validate after Rebuild with infinite boxes: %v", err)
	}

	// 6. Clear resets fattened state when options are cleared.
	ft := New[int](4, Options{FatMargin: 5})
	ft.Insert(FromXYWH(0, 0, 10, 10), 1)
	ft.SetOptions(Options{})
	ft.Clear()
	ft.Clear() // idempotent on empty tree
	if ft.fattened {
		t.Fatal("Clear did not reset fattened flag after SetOptions(Options{})")
	}
}
