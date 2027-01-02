package widget

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

// absentBox takes size but reports itself vacant, as a View with nothing to
// show that was handed a tight size does: the child after it starts where
// it does.
type absentBox struct{ ggui.Widget }

func (absentBox) Vacant() bool { return true }

func (a absentBox) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(a.Widget, c, env)
}

func (a absentBox) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(a.Widget, r) }

// searchCase is a long column drawn at random, which notes the children it
// paints, and what changes the look of one of them.
type searchCase struct {
	col     *ColumnWidget
	port    ggui.Widget
	look    *ggui.StateValue[int]
	painted []int
}

func newSearchCase(rnd *rand.Rand) *searchCase {
	pick := func(vs ...float64) float64 { return vs[rnd.IntN(len(vs))] }
	s := &searchCase{look: ggui.State(0)}
	n := mostScannedChildren - 2 + rnd.IntN(90)
	changes := rnd.IntN(n)
	absent, flexible, far := rnd.IntN(4) == 0, rnd.IntN(3) == 0, rnd.IntN(8) == 0
	children := make([]ggui.Widget, n)
	for i := range children {
		size := ggui.Sz(pick(0, 30, 120, 160), pick(0, 0.1, 7.3, 20, 20, 33.35, 130))
		over := pick(0, 0, 12, 40)
		if far && i%17 == 0 {
			over = 90
		}
		leaf := ggui.Leaf(func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
			lc.Present()
			return c.Constrain(size)
		}, func(pc *ggui.Paint) {
			s.painted = append(s.painted, i)
			if i == changes {
				pc.Get(s.look)
			}
			pc.Canvas().FillRect(pc.Rect().Grow(over), color.Gray{Y: uint8(i)})
		})
		children[i] = leaf
		switch {
		case absent && i%9 == 0:
			children[i] = absentBox{leaf}
		case flexible && i%11 == 0:
			children[i] = Expanded(leaf)
		}
	}
	s.col = Column(children...).Gap(pick(0, 0, 4, 0.7, -15, math.NaN())).
		Justify([]Justify{JustifyStart, JustifyCenter, JustifyEnd, SpaceBetween, SpaceAround, SpaceEvenly}[rnd.IntN(6)]).
		Align([]CrossAlign{AlignStart, AlignCenter, AlignEnd, AlignStretch}[rnd.IntN(4)])
	s.port = s.col
	switch rnd.IntN(3) {
	case 0:
		s.port = Scroll(s.col).Offset(pick(0, 55.5, 400))
	case 1: // taller than its children, or overflowing
		s.port = Box(s.col).Size(200, pick(200, 9000))
	}
	return s
}

// A long column painted in part searches for the children the frame reaches,
// and paints those that asking each of them would have painted, in the same
// order: with no gap or one that is no size, children of no size, absent
// ones that have one, justified, overflowing, scrolled, drawing past their
// Rects by a little or by far.
func TestALongColumnSearchedPaintsWhatAskingEachDoes(t *testing.T) {
	// Clipped-out Scroll children skip frames instead of emitting empty partial
	// frames, so draw enough cases to hit >=80 genuine on-screen searched frames.
	const cases = 1200
	run := func(seed uint64, search bool) (painted []int, searched bool, how ggui.FramePaint) {
		s := newSearchCase(rand.New(rand.NewPCG(seed, 1)))
		p := ggui.NewWindowProbe(func() ggui.Widget { return s.port }, ggui.Sz(400, 500))
		defer p.Close()
		p.Step(0)
		p.Step(frameTime)
		s.painted = nil
		s.col.ordered = s.col.ordered && search
		reactive.Set(s.look, 1)
		fr := p.Step(frameTime)
		return s.painted, s.col.ordered, fr.Painted
	}
	searched, unordered, fewer := 0, 0, 0
	for seed := range uint64(cases) {
		want, _, how := run(seed, false)
		got, by, gotHow := run(seed, true)
		if how != gotHow || !slices.Equal(got, want) {
			t.Fatalf("case %d, painted %v (%v), want %v (%v)", seed, got, gotHow, want, how)
		}
		if how != ggui.FramePartial {
			continue
		}
		if by {
			searched++
			if len(got) > 0 && len(got) < mostScannedChildren {
				fewer++
			}
		} else {
			unordered++
		}
	}
	// The cases drawn cover what they are to.
	if searched < 80 || fewer < 40 || unordered < 10 {
		t.Fatalf("%d cases searched, %d of them for a few children, and %d not searched; the draw has changed", searched, fewer, unordered)
	}
}

// The children searched for are those near what the frame paints, however
// many there are.
func TestALongColumnIsSearchedForTheFewInReach(t *testing.T) {
	children := make([]ggui.Widget, 5000)
	for i := range children {
		children[i] = EmptyBox().Size(100, 20)
	}
	col := Column(children...)
	col.Layout(ggui.Loose(ggui.Sz(100, math.Inf(1))), ggui.Env{})
	if !col.ordered {
		t.Fatal("a column of rows of one size cannot be searched")
	}
	at := ggui.Rct(ggui.Pt(0, -40000), ggui.Sz(100, 100000))
	if lo, hi := col.reached(at, ggui.Rct(ggui.Pt(0, 10), ggui.Sz(100, 85))); lo != 2000 || hi != 2005 {
		t.Fatalf("rows %d to %d reach a region from 10 to 95, want 2000 to 2005", lo, hi)
	}
}

// A column with other children than it laid out is not searched by Rects
// that are not theirs.
func TestALongColumnWithChildrenItDidNotLayOutIsNotSearched(t *testing.T) {
	look, painted := ggui.State(0), 0
	children := make([]ggui.Widget, 2*mostScannedChildren)
	for i := range children {
		children[i] = ggui.Leaf(func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
			lc.Present()
			return c.Constrain(ggui.Sz(100, 10))
		}, func(pc *ggui.Paint) {
			painted++
			if i == 0 {
				pc.Get(look)
			}
		})
	}
	col := Column(children...)
	p := ggui.NewWindowProbe(func() ggui.Widget { return col }, ggui.Sz(400, 500))
	defer p.Close()
	p.Step(0)
	p.Step(frameTime)
	col.children, painted = children[:3], 0
	reactive.Set(look, 1)
	if reactive.Debug {
		defer func() {
			msg := fmt.Sprint(recover())
			if painted != 0 || !strings.Contains(msg, fmt.Sprintf("children=3, laid=%d", len(children))) {
				t.Fatalf("painted %d children, diagnostic %q", painted, msg)
			}
		}()
	}
	if fr := p.Step(frameTime); fr.Painted != ggui.FramePartial || painted != 0 {
		t.Fatalf("a frame painted %v painted %d children, want a partial frame with none", fr.Painted, painted)
	}
}
