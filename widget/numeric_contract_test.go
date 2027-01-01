package widget

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/third_party/text"
	"golang.org/x/image/font/gofont/goregular"
)

func TestInsetNumericContracts(t *testing.T) {
	t.Parallel()
	c := ggui.Loose(ggui.Sz(100, 100))
	for _, tc := range []struct {
		v, inset, pad float64
	}{
		{-2, -2, 0},
		{0, 0, 0},
		{3, 3, 3},
		{math.NaN(), 0, 0},
		{math.Inf(1), 0, 0},
		{math.Inf(-1), 0, 0},
		{1e300, 1e300, 1e300},
	} {
		in := ggui.Insets(tc.v)
		stack := Stack(EmptyBox().Size(20, 10)).Over(EmptyBox(), in)
		stack.Layout(c, ggui.Env{})
		want := ggui.Rct(ggui.Pt(tc.inset, tc.inset), ggui.Sz(max(20-2*tc.inset, 0), max(10-2*tc.inset, 0)))
		if got := stack.overRects[0]; got != want {
			t.Errorf("Over(%v) = %+v, want %+v", tc.v, got, want)
		}

		size := ggui.Sz(min(20+2*tc.pad, 100), min(10+2*tc.pad, 100))
		for _, b := range []*BoxWidget{
			Box(EmptyBox().Size(20, 10)).Padding(in),
			Padding(EmptyBox().Size(20, 10), tc.v),
		} {
			if got := b.Layout(c, ggui.Env{}); got != size {
				t.Errorf("padding %v gave %+v, want %+v", tc.v, got, size)
			}
		}

		p := Popup(EmptyBox(), EmptyBox()).CollisionPadding(tc.v).SpareHeight(tc.v)
		if p.edge != tc.pad || p.spare != tc.pad {
			t.Errorf("popup(%v) edge=%v spare=%v, want both %v", tc.v, p.edge, p.spare, tc.pad)
		}
	}
}

func TestGridNumericContracts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		width float64
		cols  int
	}{
		{-10, 3}, {0, 3}, {math.NaN(), 3}, {math.Inf(-1), 3},
		// A positive infinite minimum fits only one column in a finite width.
		{math.Inf(1), 1}, {100, 5}, {1e300, 1}, {1e-300, math.MaxInt32},
	} {
		g := Grid(3).MinColumnWidth(tc.width)
		if got := g.columns(500, 0); got != tc.cols {
			t.Errorf("MinColumnWidth(%v) gave %d columns, want %d", tc.width, got, tc.cols)
		}
		if got := g.columns(ggui.Unbounded, 0); got != 3 {
			t.Errorf("unbounded MinColumnWidth(%v) gave %d columns, want 3", tc.width, got)
		}
	}
	// Overflow on both sides of the quotient leaves room for one column.
	if got := Grid(3).MinColumnWidth(math.MaxFloat64).columns(math.MaxFloat64, math.MaxFloat64); got != 1 {
		t.Errorf("overflowing column quotient gave %d columns, want 1", got)
	}
}

func TestTextAtomNumericContracts(t *testing.T) {
	t.Parallel()
	w := TextInput(ggui.State("")).Atoms(testAtoms)
	h := w.height()
	for _, tc := range []struct {
		width, space, want float64
		spaces             int
	}{
		{-1, h, h, 1}, {0, h, h, 1}, {math.NaN(), h, h, 1},
		{math.Inf(1), h, h, 1}, {math.Inf(-1), h, h, 1},
		{1e300, 0.01, maxAtomWidth, maxAtomSpaces},
		{5, 2, 5, 3}, {1, 8, 1, 1}, {5, 0, 5, 1},
	} {
		i, ok := w.atoms.intern("x", TextAtom{Widget: EmptyBox(), Width: tc.width}, tc.space)
		if !ok {
			t.Fatalf("no entry for width %v", tc.width)
		}
		entry := w.atoms.entries[i]
		if entry.width != tc.want || entry.body != strings.Repeat(atomSpace, tc.spaces) {
			t.Errorf("width %v space %v gave width %v and %d spaces, want %v and %d",
				tc.width, tc.space, entry.width, strings.Count(entry.body, atomSpace), tc.want, tc.spaces)
		}
	}
}

// The color is first read once the stroke passes its width check, even
// on a headless canvas.
type strokeColorProbe bool

func (p *strokeColorProbe) RGBA() (r, g, b, a uint32) {
	*p = true
	return 0, 0, 0, 0xffff
}

func TestStrokeWidthNumericContracts(t *testing.T) {
	t.Parallel()
	var c ggui.Canvas
	var path ggui.Path
	path.MoveTo(0, 0)
	path.LineTo(10, 10)
	for _, width := range []float64{-1, 0, math.NaN(), math.Inf(1), math.Inf(-1), 1e300, 2} {
		style := ggui.StrokeStyle{Width: width}
		var direct, shifted strokeColorProbe
		c.StrokePathStyle(&path, style, &direct)
		c.StrokePathStyleAt(&path, ggui.Pt(2, 2), style, &shifted)
		if want := width == 2; bool(direct) != want || bool(shifted) != want {
			t.Errorf("width %v drew direct=%v shifted=%v, want %v", width, direct, shifted, want)
		}
	}
}

func TestSlantNumericContracts(t *testing.T) {
	t.Parallel()
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	face := &text.GoTextFace{Source: src, Size: 64}
	// LazyGlyph includes the cached shaped glyph. Compare it on the same
	// face without rasterizing the extreme slant.
	glyph := func(slant float64) text.LazyGlyph {
		face.Slant = slant
		return text.AppendLazyGlyphs(nil, "l", face, nil)[0]
	}
	upright := glyph(0)
	for _, v := range []float64{-.25, 0, math.NaN(), math.Inf(1), math.Inf(-1), 1e300} {
		got := glyph(v)
		if wantUpright := v != -.25 && v != 1e300; (got == upright) != wantUpright || got != glyph(v) {
			t.Errorf("unexpected glyph cache key for slant %v", v)
		}
	}
}
