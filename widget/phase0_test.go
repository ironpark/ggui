package widget

import (
	"math"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui"
)

func TestWrapAndGridSpaceThenRunOrRowGap(t *testing.T) {
	t.Parallel()

	// Wrap: .Space(1).RunGap(20) must keep Space(1)=8 for main gap and use 20px for run gap.
	var w1, w2, w3 ggui.Rect
	wrap := Wrap(
		probe(40, 20, &w1),
		probe(40, 20, &w2),
		probe(40, 20, &w3),
	).Space(1).RunGap(20)

	// Default space unit is 8px, so Space(1) = 8px; 40+8+40 = 88 <= 100, third wraps to row 2.
	pWrap := ggui.NewProbe(wrap, ggui.Sz(100, 100))
	defer pWrap.Close()
	pWrap.Frame()

	if w2.Origin.X != 48 {
		t.Fatalf("Wrap item 2 X = %v, want 48 (40 + Space(1)=8)", w2.Origin.X)
	}
	if w3.Origin.Y != 40 {
		t.Fatalf("Wrap item 3 Y = %v, want 40 (20 + RunGap(20))", w3.Origin.Y)
	}

	// Reverse order: .RunGap(20).Space(1) sets both axes to Space(1)=8.
	var rw1, rw2, rw3 ggui.Rect
	rwrap := Wrap(
		probe(40, 20, &rw1),
		probe(40, 20, &rw2),
		probe(40, 20, &rw3),
	).RunGap(20).Space(1)
	pRWrap := ggui.NewProbe(rwrap, ggui.Sz(100, 100))
	defer pRWrap.Close()
	pRWrap.Frame()
	if rw3.Origin.Y != 28 {
		t.Fatalf("Wrap RunGap(20).Space(1) item 3 Y = %v, want 28 (20 + Space(1)=8)", rw3.Origin.Y)
	}

	// Grid: .Space(1).RowGap(20) must keep Space(1)=8 for column gap and use 20px for row gap.
	var g1, g2, g3 ggui.Rect
	grid := Grid(2,
		probe(40, 20, &g1),
		probe(40, 20, &g2),
		probe(40, 20, &g3),
	).Space(1).RowGap(20)

	pGrid := ggui.NewProbe(grid, ggui.Sz(88, 100))
	defer pGrid.Close()
	pGrid.Frame()

	if g2.Origin.X != 48 {
		t.Fatalf("Grid item 2 X = %v, want 48 (40 + Space(1)=8)", g2.Origin.X)
	}
	if g3.Origin.Y != 40 {
		t.Fatalf("Grid item 3 Y = %v, want 40 (20 + RowGap(20))", g3.Origin.Y)
	}

	// Column/Row: .Gap(10).Space(0) must clear the previous Gap(10) to 0.
	var c1, c2 ggui.Rect
	col := Column(probe(40, 20, &c1), probe(40, 20, &c2)).Gap(10).Space(0)
	pCol := ggui.NewProbe(col, ggui.Sz(100, 100))
	defer pCol.Close()
	pCol.Frame()
	if c2.Origin.Y != 20 {
		t.Fatalf("Column.Gap(10).Space(0) item 2 Y = %v, want 20", c2.Origin.Y)
	}

	var r1, r2 ggui.Rect
	row := Row(probe(40, 20, &r1), probe(40, 20, &r2)).Gap(10).Space(0)
	pRow := ggui.NewProbe(row, ggui.Sz(100, 100))
	defer pRow.Close()
	pRow.Frame()
	if r2.Origin.X != 40 {
		t.Fatalf("Row.Gap(10).Space(0) item 2 X = %v, want 40", r2.Origin.X)
	}
}

func TestPopupVirtualListMountsBoundedRows(t *testing.T) {
	t.Parallel()
	const total = 100_000
	items := make([]int, total)
	for i := range items {
		items[i] = i
	}
	src := ggui.State(items)

	var built atomic.Int64
	list := Scroll(
		VirtualList(src, func(n int) int { return n }, func(_ ggui.Build, _ int, item ggui.Source[int]) ggui.Widget {
			built.Add(1)
			return EmptyBox().Size(160, 32)
		}).ItemExtent(32),
	)

	popup := Popup(EmptyBox().Size(100, 24), list)
	pr := ggui.NewProbe(Column(EmptyBox().Size(10, 40), popup), ggui.Sz(400, 320))
	defer pr.Close()

	popup.Show()
	pr.Frame()

	got := built.Load()
	if got == 0 {
		t.Fatal("Popup virtual list mounted 0 rows")
	}
	if got > 64 {
		t.Fatalf("Popup virtual list mounted %d of %d rows; expected bounded viewport rows", got, total)
	}
}

func FuzzFlowAndWrapGapInvariants(f *testing.F) {
	f.Add(uint8(0), 2, 16.0, 120.0, 200.0)
	f.Add(uint8(1), 3, 0.0, 80.0, 150.0)
	f.Add(uint8(2), 0, 12.0, 100.0, 100.0)
	f.Add(uint8(3), 4, -5.0, 60.0, 120.0)

	f.Fuzz(func(t *testing.T, order uint8, space int, pxGap float64, width float64, height float64) {
		if math.IsNaN(pxGap) || math.IsInf(pxGap, 0) || math.IsNaN(width) || math.IsInf(width, 0) || math.IsNaN(height) || math.IsInf(height, 0) {
			return
		}
		if space < -4 || space > 16 || pxGap < -10 || pxGap > 64 {
			return
		}
		if width < 40 || width > 400 || height < 40 || height > 400 {
			return
		}

		var r1, r2, r3 ggui.Rect
		w := Wrap(probe(30, 15, &r1), probe(30, 15, &r2), probe(30, 15, &r3))
		sp := float64(space)
		var expectMain, expectRun float64
		switch order % 4 {
		case 0:
			w.Space(sp).RunGap(pxGap)
			expectMain, expectRun = sp*8, pxGap
		case 1:
			w.RunGap(pxGap).Space(sp)
			expectMain, expectRun = sp*8, sp*8
		case 2:
			w.Gap(pxGap).Space(sp)
			expectMain, expectRun = sp*8, sp*8
		case 3:
			w.Space(sp).Gap(pxGap)
			expectMain, expectRun = pxGap, pxGap
		}

		p := ggui.NewProbe(w, ggui.Sz(width, height))
		sz := p.Frame()
		p.Close()

		if math.IsNaN(sz.W) || math.IsInf(sz.W, 0) || math.IsNaN(sz.H) || math.IsInf(sz.H, 0) || sz.W < 0 || sz.H < 0 {
			t.Fatalf("invalid Wrap size: %+v", sz)
		}
		for i, r := range []ggui.Rect{r1, r2, r3} {
			if math.IsNaN(r.Origin.X) || math.IsInf(r.Origin.X, 0) || math.IsNaN(r.Origin.Y) || math.IsInf(r.Origin.Y, 0) {
				t.Fatalf("child %d has non-finite origin: %+v", i, r)
			}
			if expectMain >= 0 && expectRun >= 0 && (r.Origin.X < 0 || r.Origin.Y < 0) {
				t.Fatalf("child %d has negative origin with non-negative gaps (%v, %v): %+v", i, expectMain, expectRun, r)
			}
		}
	})
}
