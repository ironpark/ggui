package widget

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// recorder is a leaf that takes as little room as it may, and records the
// constraints it was last measured with and the Rect it was painted in.
type recorder struct {
	widgetseal.Impl
	c ggui.Constraints
	r ggui.Rect
}

func (x *recorder) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	x.c = c
	return c.Constrain(ggui.Sz(20, 10))
}

func (x *recorder) Paint(_ *ggui.Canvas, r ggui.Rect) { x.r = r }

type layoutPainter interface {
	Layout(ggui.Constraints, ggui.Env) ggui.Size
	Paint(*ggui.Canvas, ggui.Rect)
}

// layOut lays w out under c and paints it at the origin.
func layOut(w layoutPainter, c ggui.Constraints) ggui.Size {
	size := w.Layout(c, ggui.Env{})
	w.Paint(nil, ggui.Rct(ggui.Point{}, size))
	return size
}

// TestFillUnderFlexible is issue #51: a Row with an Expanded child fills a
// Flexible cell only when FillX clears the cell's hug.
func TestFillUnderFlexible(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		cell func(ggui.Widget) ggui.Widget
	}{
		{"Flexible(FillX(row))", func(w ggui.Widget) ggui.Widget { return Flexible(FillX(w)) }},
		{"FillX(Flexible(row))", func(w ggui.Widget) ggui.Widget { return FillX(Flexible(w)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := &recorder{}
			var end ggui.Rect
			inner := Row(Expanded(x), probe(10, 10, &end))
			layOut(Row(EmptyBox().Size(50, 10), tc.cell(inner)), ggui.Loose(ggui.Sz(400, 100)))

			if x.c.MinW != 340 || x.c.MaxW != 340 || x.c.Hug != ggui.AxisNone {
				t.Fatalf("x given %+v, want MinW=MaxW=340 Hug=0", x.c)
			}
			if end.Origin.X != 390 {
				t.Fatalf("end box at x=%v, want 390 (the cell's right edge)", end.Origin.X)
			}
		})
	}

	t.Run("Flexible(row) hugs", func(t *testing.T) {
		x := &recorder{}
		var end ggui.Rect
		inner := Row(Expanded(x), probe(10, 10, &end))
		layOut(Row(EmptyBox().Size(50, 10), Flexible(inner)), ggui.Loose(ggui.Sz(400, 100)))

		if x.c.MinW != 0 || x.c.MaxW != 340 || x.c.Hug&ggui.AxisX == 0 {
			t.Fatalf("x given %+v, want MinW=0 MaxW=340 Hug⊇AxisX", x.c)
		}
		if end.Origin.X != 70 {
			t.Fatalf("end box at x=%v, want 70 (right after x)", end.Origin.X)
		}
	})
}

func TestFillYUnderFlexibleColumn(t *testing.T) {
	t.Parallel()

	for _, fill := range []bool{false, true} {
		y := &recorder{}
		var end ggui.Rect
		var inner ggui.Widget = Column(Expanded(y), probe(10, 10, &end))
		if fill {
			inner = FillY(inner)
		}
		layOut(Column(EmptyBox().Size(10, 50), Flexible(inner)), ggui.Loose(ggui.Sz(100, 400)))

		wantY, wantMin := 60.0, 0.0
		if fill {
			wantY, wantMin = 390, 340
		}
		if end.Origin.Y != wantY || y.c.MinH != wantMin || y.c.MaxH != 340 {
			t.Fatalf("FillY=%v: end at y=%v, y given %+v; want end y=%v, MinH=%v MaxH=340", fill, end.Origin.Y, y.c, wantY, wantMin)
		}
		if fill && y.c.Hug&ggui.AxisY != 0 {
			t.Fatalf("FillY: y given Hug=%v, want no AxisY", y.c.Hug)
		}
	}
}

func TestFillClearsHugOnBothAxes(t *testing.T) {
	t.Parallel()

	loose := ggui.Loose(ggui.Sz(300, 200))
	var r ggui.Rect
	if got := Hug(Align(probe(40, 20, &r))).Layout(loose, ggui.Env{}); got != ggui.Sz(40, 20) {
		t.Fatalf("Hug(Align) = %+v, want 40x20", got)
	}
	for _, tc := range []struct {
		name string
		w    *HugWidget
		want ggui.Size
	}{
		{"Hug(Fill(Align))", Hug(Fill(Align(probe(40, 20, &r)))), ggui.Sz(300, 200)},
		{"Hug(FillX(Align))", Hug(FillX(Align(probe(40, 20, &r)))), ggui.Sz(300, 20)},
		{"Hug(FillY(Align))", Hug(FillY(Align(probe(40, 20, &r)))), ggui.Sz(40, 200)},
	} {
		if got := tc.w.Layout(loose, ggui.Env{}); got != tc.want {
			t.Errorf("%s = %+v, want %+v", tc.name, got, tc.want)
		}
	}

	x := &recorder{}
	Hug(Fill(x)).Layout(loose, ggui.Env{})
	if x.c.Hug != ggui.AxisNone {
		t.Fatalf("Hug(Fill(x)) gave x Hug=%v, want none", x.c.Hug)
	}
	HugY(FillX(x)).Layout(loose.Hugging(ggui.AxisX), ggui.Env{})
	if x.c.Hug != ggui.AxisY {
		t.Fatalf("HugY(FillX(x)) gave x Hug=%v, want AxisY only", x.c.Hug)
	}
}

func TestFillInPopupContent(t *testing.T) {
	t.Parallel()

	// A popup hugs its content on both axes: the row's Spacer collapses
	// and the content is as wide as the anchor, unless FillX lets the row
	// take the room its capped Box gives it.
	for _, fill := range []bool{false, true} {
		var a, b ggui.Rect
		var row ggui.Widget = Row(probe(10, 10, &a), Spacer(), probe(10, 10, &b))
		if fill {
			row = FillX(row)
		}
		pop := Popup(EmptyBox().Size(200, 24), Box(row).MaxWidth(240)).Animated(false)
		pop.Show()
		p := ggui.NewProbe(Align(pop).Top().Left(), ggui.Sz(500, 400))
		p.Frame()
		p.Close()

		wantW, wantGap := 200.0, 10.0
		if fill {
			wantW, wantGap = 240, 230
		}
		if got := pop.Rect().Size.W; got != wantW {
			t.Fatalf("FillX=%v: popup content width %v, want %v", fill, got, wantW)
		}
		if gap := b.Origin.X - a.Origin.X; gap != wantGap {
			t.Fatalf("FillX=%v: end box %v right of the first, want %v", fill, gap, wantGap)
		}
	}
}

func TestFillWidgetPassesThrough(t *testing.T) {
	t.Parallel()

	tx := Text("Ag")
	f := FillX(tx)
	if f.Child() != tx || f.ProxyChild() != tx {
		t.Fatal("FillX Child/ProxyChild do not return the child")
	}
	tx.Layout(ggui.Loose(ggui.Sz(200, 100)), ggui.Env{})
	f.Layout(ggui.Loose(ggui.Sz(200, 100)), ggui.Env{})
	want, wok := tx.Baseline()
	if got, ok := f.Baseline(); got != want || ok != wok || !ok {
		t.Fatalf("Baseline = %v,%v, want %v,%v", got, ok, want, wok)
	}
	if FillX(EmptyBox()).Vacant() {
		t.Fatal("Vacant does not follow the child")
	}
	vacant := ggui.If(ggui.Const(false), func() ggui.Widget { return Text("x") })
	vacant.Layout(ggui.Loose(ggui.Sz(100, 100)), ggui.Env{})
	if !ggui.IsVacant(vacant) || !Fill(vacant).Vacant() {
		t.Fatal("Vacant does not follow a vacant child")
	}

	var nilFill *FillWidget
	if nilFill.Child() != nil || nilFill.ProxyChild() != nil {
		t.Fatal("nil *FillWidget Child/ProxyChild != nil")
	}

	for _, tc := range []struct {
		name string
		w    ggui.Widget
		want ggui.Axes
	}{
		{"Fill", Fill(&filler{axes: ggui.AxisY}), ggui.AxisY},
		{"FillX", FillX(&filler{axes: ggui.AxisBoth}), ggui.AxisBoth},
		{"FillY(Box)", FillY(Box(&filler{axes: ggui.AxisX})), ggui.AxisX},
		{"plain", FillX(Text("a")), ggui.AxisNone},
	} {
		if got := ggui.InternalFillsIn(tc.w, ggui.Env{}, widgetseal.Token{}); got != tc.want {
			t.Errorf("%s: fills %v, want %v", tc.name, got, tc.want)
		}
	}

	// A vertical filler under FillX stays a filler in a Row.
	var after ggui.Rect
	row := Row(probe(10, 30, &ggui.Rect{}), FillX(&filler{axes: ggui.AxisY}), probe(10, 10, &after))
	if got := row.Layout(ggui.Loose(ggui.Sz(200, 200)), ggui.Env{}); got.H != 30 {
		t.Fatalf("Row with FillX(vertical filler) is %v tall, want 30", got.H)
	}
}

func TestFillNilChildPanics(t *testing.T) {
	t.Parallel()
	for name, fn := range map[string]func(){
		"Fill":  func() { Fill(nil) },
		"FillX": func() { FillX(nil) },
		"FillY": func() { FillY(nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s(nil) did not panic", name)
				}
			}()
			fn()
		}()
	}
}
