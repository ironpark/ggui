package bvh

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

func genBox() homun.Gen[Box] {
	return homun.Custom(func(s *homun.Source) Box {
		if s.Draw(gen.Chance(1, 16)) {
			return EmptyBox()
		}
		x := float64(s.Draw(gen.IntRange(-200, 200)))
		y := float64(s.Draw(gen.IntRange(-200, 200)))
		w := float64(s.Draw(gen.IntRange(0, 80)))
		h := float64(s.Draw(gen.IntRange(0, 80)))
		return FromXYWH(x, y, w, h)
	})
}

func genNonEmptyBox() homun.Gen[Box] {
	return homun.Custom(func(s *homun.Source) Box {
		x := float64(s.Draw(gen.IntRange(-250, 250)))
		y := float64(s.Draw(gen.IntRange(-250, 250)))
		w := float64(s.Draw(gen.IntRange(0, 120)))
		h := float64(s.Draw(gen.IntRange(0, 120)))
		return FromXYWH(x, y, w, h)
	})
}

func TestOrderedIndexEquivalenceHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		n := t.Draw("n", gen.IntRange(0, 150))
		usePrepare := t.Draw("prepare", gen.Bool())
		boxes := make([]Box, n)
		masks := make([]uint32, n)
		for i := range n {
			boxes[i] = t.Draw("box", genBox())
			masks[i] = t.Draw("mask", gen.UintRange[uint32](0, 15))
		}

		var idx OrderedIndex
		if usePrepare {
			bs, ms := idx.PrepareMasked(n)
			copy(bs, boxes)
			copy(ms, masks)
			idx.Finish()
		} else {
			idx.ResetMasked(n)
			for i := range n {
				idx.Add(boxes[i], masks[i])
			}
			idx.Finish()
		}

		// Perform a few O(log N) incremental updates too.
		updates := t.Draw("updates", gen.IntRange(0, min(n, 8)))
		for range updates {
			i := t.Draw("upd_i", gen.IntRange(0, n-1))
			nb := t.Draw("upd_box", genBox())
			nm := t.Draw("upd_mask", gen.UintRange[uint32](0, 15))
			boxes[i] = nb
			masks[i] = nm
			idx.Update(i, nb, nm)
		}

		qx := float64(t.Draw("qx", gen.IntRange(-220, 280)))
		qy := float64(t.Draw("qy", gen.IntRange(-220, 280)))
		qmask := t.Draw("qmask", gen.UintRange[uint32](0, 15))
		qbox := t.Draw("qbox", genBox())

		// 1. QueryPoint (ascending)
		var gotPt, wantPt []int
		idx.QueryPoint(qx, qy, qmask, func(i int) bool {
			gotPt = append(gotPt, i)
			return true
		})
		for i := range n {
			if (qmask == 0 || masks[i]&qmask != 0) && boxes[i].Contains(qx, qy) {
				wantPt = append(wantPt, i)
			}
		}
		if !slices.Equal(gotPt, wantPt) {
			t.Fatalf("QueryPoint(%v,%v,mask=%d): got %v, want %v", qx, qy, qmask, gotPt, wantPt)
		}

		// 2. QueryPointReverse (descending, plus early stop at first match)
		var gotRev, wantRev []int
		idx.QueryPointReverse(qx, qy, qmask, func(i int) bool {
			gotRev = append(gotRev, i)
			return true
		})
		for i := n - 1; i >= 0; i-- {
			if (qmask == 0 || masks[i]&qmask != 0) && boxes[i].Contains(qx, qy) {
				wantRev = append(wantRev, i)
			}
		}
		if !slices.Equal(gotRev, wantRev) {
			t.Fatalf("QueryPointReverse: got %v, want %v", gotRev, wantRev)
		}
		firstGot := -1
		idx.QueryPointReverse(qx, qy, qmask, func(i int) bool {
			firstGot = i
			return false
		})
		firstWant := -1
		if len(wantRev) > 0 {
			firstWant = wantRev[0]
		}
		if firstGot != firstWant {
			t.Fatalf("QueryPointReverse early stop: got %d, want %d", firstGot, firstWant)
		}

		// 3. QueryBox (ascending) & QueryBoxReverse (descending)
		var gotBox, wantBox []int
		idx.QueryBox(qbox, qmask, func(i int) bool {
			gotBox = append(gotBox, i)
			return true
		})
		for i := range n {
			if (qmask == 0 || masks[i]&qmask != 0) && boxes[i].Overlaps(qbox) {
				wantBox = append(wantBox, i)
			}
		}
		if !slices.Equal(gotBox, wantBox) {
			t.Fatalf("QueryBox: got %v, want %v", gotBox, wantBox)
		}

		var gotBoxRev []int
		idx.QueryBoxReverse(qbox, qmask, func(i int) bool {
			gotBoxRev = append(gotBoxRev, i)
			return true
		})
		slices.Reverse(wantBox)
		if !slices.Equal(gotBoxRev, wantBox) {
			t.Fatalf("QueryBoxReverse: got %v, want %v", gotBoxRev, wantBox)
		}

		// 4. QueryBoxOrMask (exact ascending order with alwaysMask)
		var gotOr, wantOr []int
		idx.QueryBoxOrMask(qbox, qmask, func(i int) bool {
			gotOr = append(gotOr, i)
			return true
		})
		for i := range n {
			if (qmask != 0 && masks[i]&qmask != 0) || boxes[i].Overlaps(qbox) {
				wantOr = append(wantOr, i)
			}
		}
		if !slices.Equal(gotOr, wantOr) {
			t.Fatalf("QueryBoxOrMask: got %v, want %v", gotOr, wantOr)
		}
	}, homun.WithChecks(200))
}

func TestTreeBulkBuildAndQueriesHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		n := t.Draw("n", gen.IntRange(0, 120))
		fattened := t.Draw("fattened", gen.Bool())
		var opts Options
		if fattened {
			opts = Options{FatMargin: 4, FatRatio: 0.1, DisplacementMultiplier: 1.5}
		}
		entries := make([]Entry[int], n)
		for i := range n {
			entries[i] = Entry[int]{Box: t.Draw("box", genBox()), Value: i}
		}

		tr := New[int](n, opts)
		handles := tr.Build(entries, nil)
		if err := tr.Validate(); err != nil {
			t.Fatalf("Validate after Build: %v", err)
		}
		if tr.Len() != n || len(handles) != n {
			t.Fatalf("len=%d handles=%d want %d", tr.Len(), len(handles), n)
		}

		qx := float64(t.Draw("qx", gen.IntRange(-220, 280)))
		qy := float64(t.Draw("qy", gen.IntRange(-220, 280)))
		qbox := t.Draw("qbox", genNonEmptyBox())
		radius := float64(t.Draw("radius", gen.IntRange(0, 100)))

		// Point query
		var gotPt, wantPt []int
		tr.QueryPoint(qx, qy, func(_ Handle, v int) bool {
			gotPt = append(gotPt, v)
			return true
		})
		for i, e := range entries {
			if e.Box.Contains(qx, qy) {
				wantPt = append(wantPt, i)
			}
		}
		slices.Sort(gotPt)
		if !slices.Equal(gotPt, wantPt) {
			t.Fatalf("QueryPoint: got %v, want %v", gotPt, wantPt)
		}

		// Box query
		var gotBox, wantBox []int
		tr.QueryBox(qbox, func(_ Handle, v int) bool {
			gotBox = append(gotBox, v)
			return true
		})
		for i, e := range entries {
			if e.Box.Overlaps(qbox) {
				wantBox = append(wantBox, i)
			}
		}
		slices.Sort(gotBox)
		if !slices.Equal(gotBox, wantBox) {
			t.Fatalf("QueryBox: got %v, want %v", gotBox, wantBox)
		}

		// Circle query
		var gotCirc, wantCirc []int
		tr.QueryCircle(qx, qy, radius, func(_ Handle, v int) bool {
			gotCirc = append(gotCirc, v)
			return true
		})
		r2 := radius * radius
		for i, e := range entries {
			if e.Box.MinDistSq(qx, qy) <= r2 {
				wantCirc = append(wantCirc, i)
			}
		}
		slices.Sort(gotCirc)
		if !slices.Equal(gotCirc, wantCirc) {
			t.Fatalf("QueryCircle: got %v, want %v", gotCirc, wantCirc)
		}

		// Raycast (full & closest-hit)
		dx := float64(t.Draw("dx", gen.IntRange(-10, 10)))
		dy := float64(t.Draw("dy", gen.IntRange(-10, 10)))
		maxT := float64(t.Draw("maxT", gen.IntRange(0, 500)))
		var invDX, invDY float64
		if dx != 0 {
			invDX = 1 / dx
		}
		if dy != 0 {
			invDY = 1 / dy
		}
		var gotRay, wantRay []int
		wantBestT := math.Inf(1)
		tr.QueryRay(qx, qy, dx, dy, maxT, func(_ Handle, v int, _ float64) (float64, bool) {
			gotRay = append(gotRay, v)
			return maxT, true
		})
		for i, e := range entries {
			if ht, ok := rayBoxHit(e.Box.sanitize(), qx, qy, dx, dy, invDX, invDY, maxT); ok {
				wantRay = append(wantRay, i)
				if ht < wantBestT {
					wantBestT = ht
				}
			}
		}
		slices.Sort(gotRay)
		if !slices.Equal(gotRay, wantRay) {
			t.Fatalf("QueryRay: got %v, want %v", gotRay, wantRay)
		}
		gotBestT := math.Inf(1)
		tr.QueryRay(qx, qy, dx, dy, maxT, func(_ Handle, _ int, ht float64) (float64, bool) {
			if ht < gotBestT {
				gotBestT = ht
			}
			return gotBestT, true
		})
		if gotBestT != wantBestT {
			t.Fatalf("QueryRay closest T = %v, want %v", gotBestT, wantBestT)
		}

		// Nearest & QueryNearest
		maxDist := float64(t.Draw("maxDist", gen.IntRange(0, 300)))
		if t.Draw("unbounded", gen.Bool()) {
			maxDist = math.Inf(1)
		}
		wantNearDist := math.Inf(1)
		wantNearCount := 0
		for _, e := range entries {
			if e.Box.IsEmpty() {
				continue
			}
			d := math.Sqrt(e.Box.MinDistSq(qx, qy))
			if d <= maxDist {
				wantNearCount++
				if d < wantNearDist {
					wantNearDist = d
				}
			}
		}
		_, _, gotDist, gotOK := tr.Nearest(qx, qy, maxDist)
		if (wantNearCount > 0) != gotOK {
			t.Fatalf("Nearest ok=%v, want %v (wantCount=%d)", gotOK, wantNearCount > 0, wantNearCount)
		}
		if gotOK && math.Abs(gotDist-wantNearDist) > 1e-9 {
			t.Fatalf("Nearest dist=%v, want %v", gotDist, wantNearDist)
		}

		prevD := -1.0
		gotNearVals := make([]int, 0, wantNearCount)
		tr.QueryNearest(qx, qy, maxDist, func(_ Handle, v int, d float64) bool {
			if d < prevD-1e-12 {
				t.Fatalf("QueryNearest out of order: %v < %v", d, prevD)
			}
			prevD = d
			gotNearVals = append(gotNearVals, v)
			return true
		})
		if len(gotNearVals) != wantNearCount {
			t.Fatalf("QueryNearest count=%d, want %d", len(gotNearVals), wantNearCount)
		}

		// Pairs (exact unordered overlapping pairs, no duplicates)
		type pair struct{ a, b int }
		var gotPairs, wantPairs []pair
		tr.Pairs(func(_ Handle, av int, _ Handle, bv int) bool {
			if av > bv {
				av, bv = bv, av
			}
			gotPairs = append(gotPairs, pair{av, bv})
			return true
		})
		for i := range n {
			for j := i + 1; j < n; j++ {
				if entries[i].Box.Overlaps(entries[j].Box) {
					wantPairs = append(wantPairs, pair{i, j})
				}
			}
		}
		slices.SortFunc(gotPairs, func(x, y pair) int {
			if x.a != y.a {
				return x.a - y.a
			}
			return x.b - y.b
		})
		if !slices.Equal(gotPairs, wantPairs) {
			t.Fatalf("Pairs mismatch: got %d pairs, want %d pairs", len(gotPairs), len(wantPairs))
		}
	}, homun.WithChecks(150))
}

// --- Stateful Differential Testing of Dynamic Tree[int] ---

type treeModelItem struct {
	box Box
	val int
}

type treeModel struct {
	live    stateful.Bundle[Handle]
	entries map[Handle]treeModelItem
	stale   []Handle
	nextVal int
}

func newTreeModel() treeModel {
	return treeModel{
		entries: make(map[Handle]treeModelItem),
	}
}

type updateArgs struct {
	box    Box
	dx, dy float64
}

func TestTreeStatefulHomun(t *testing.T) {
	t.Parallel()

	updGen := homun.Custom(func(s *homun.Source) updateArgs {
		return updateArgs{
			box: s.Draw(genBox()),
			dx:  float64(s.Draw(gen.IntRange(-20, 20))),
			dy:  float64(s.Draw(gen.IntRange(-20, 20))),
		}
	})

	insertRule := stateful.StaticRule("Insert", 8, genBox(),
		func(sut *Tree[int], b Box) Handle {
			return sut.Insert(b, sut.Len()+1)
		},
		func(m *treeModel, b Box, h Handle) error {
			if !h.Valid() {
				return fmt.Errorf("Insert returned invalid handle")
			}
			if _, dup := m.entries[h]; dup {
				return fmt.Errorf("Insert returned duplicate live handle %v", h)
			}
			m.nextVal++
			m.live.Add(h)
			m.entries[h] = treeModelItem{box: b.sanitize(), val: len(m.entries) + 1}
			return nil
		},
	)

	updateRule := stateful.MixedBundleRule("Update", 8,
		func(m treeModel) stateful.Bundle[Handle] { return m.live },
		0.85,
		gen.OneOf[Handle](0, makeHandle(999, 1)),
		func(Handle, treeModel) homun.Gen[updateArgs] { return updGen },
		func(sut *Tree[int], h Handle, a updateArgs) bool {
			return sut.UpdateDisplaced(h, a.box, a.dx, a.dy)
		},
		func(m *treeModel, h Handle, a updateArgs, ok bool) error {
			item, exists := m.entries[h]
			if ok != exists {
				return fmt.Errorf("Update(%v) = %v, want %v", h, ok, exists)
			}
			if exists {
				item.box = a.box.sanitize()
				m.entries[h] = item
			}
			return nil
		},
	)

	removeRule := stateful.MixedBundleRule("Remove", 6,
		func(m treeModel) stateful.Bundle[Handle] { return m.live },
		0.85,
		gen.OneOf[Handle](0, makeHandle(0, 2)),
		nil,
		func(sut *Tree[int], h Handle, _ struct{}) bool {
			return sut.Remove(h)
		},
		func(m *treeModel, h Handle, _ struct{}, ok bool) error {
			_, exists := m.entries[h]
			if ok != exists {
				return fmt.Errorf("Remove(%v) = %v, want %v", h, ok, exists)
			}
			if exists {
				delete(m.entries, h)
				m.live.Remove(h)
				m.stale = append(m.stale, h)
			}
			return nil
		},
	)

	rebuildRule := stateful.NoArgRule("Rebuild", 2,
		func(sut *Tree[int]) int {
			sut.Rebuild()
			return sut.Len()
		},
		func(m *treeModel, gotLen int) error {
			if gotLen != len(m.entries) {
				return fmt.Errorf("after Rebuild len=%d, want %d", gotLen, len(m.entries))
			}
			return nil
		},
	)

	clearRule := stateful.NoArgRule("Clear", 1,
		func(sut *Tree[int]) int {
			sut.Clear()
			return sut.Len()
		},
		func(m *treeModel, gotLen int) error {
			if gotLen != 0 {
				return fmt.Errorf("after Clear len=%d, want 0", gotLen)
			}
			for h := range m.entries {
				m.stale = append(m.stale, h)
			}
			clear(m.entries)
			m.live = stateful.Bundle[Handle]{}
			return nil
		},
	)

	queryBoxRule := stateful.StaticRule("QueryBox", 5, genNonEmptyBox(),
		func(sut *Tree[int], q Box) []Handle {
			var out []Handle
			sut.QueryBox(q, func(h Handle, _ int) bool {
				out = append(out, h)
				return true
			})
			slices.Sort(out)
			return out
		},
		func(m *treeModel, q Box, got []Handle) error {
			var want []Handle
			for h, item := range m.entries {
				if item.box.Overlaps(q) {
					want = append(want, h)
				}
			}
			slices.Sort(want)
			if !slices.Equal(got, want) {
				return fmt.Errorf("QueryBox(%+v): got %v, want %v", q, got, want)
			}
			return nil
		},
	)

	stateful.Run(t, stateful.Config[*Tree[int], treeModel]{
		Init: func(t *homun.T) (*Tree[int], treeModel) {
			fat := t.Draw("fat", gen.Bool())
			var opts Options
			if fat {
				opts = Options{FatMargin: 3, FatRatio: 0.15, DisplacementMultiplier: 2}
			}
			return New[int](8, opts), newTreeModel()
		},
		Actions: []stateful.ActionSpec[*Tree[int], treeModel]{
			insertRule, updateRule, removeRule, rebuildRule, clearRule, queryBoxRule,
		},
		CheckInvariant: func(sut *Tree[int], m treeModel) error {
			if err := sut.Validate(); err != nil {
				return err
			}
			if sut.Len() != len(m.entries) {
				return fmt.Errorf("Len=%d, want %d", sut.Len(), len(m.entries))
			}
			for _, sh := range m.stale {
				if sut.Has(sh) {
					return fmt.Errorf("stale handle %v still live", sh)
				}
			}
			return nil
		},
		MaxSteps: 60,
	}, homun.WithChecks(150))
}
