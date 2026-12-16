package widget

import (
	"fmt"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/xutil"
)

func TestMeasuredReportsTheSizeOfItsChild(t *testing.T) {
	size := ggui.State(ggui.Size{})
	width := ggui.State(120.0)
	child := Box(EmptyBox()).BindWidth(width).Height(40)
	p := ggui.NewProbe(Align(Measured(child, size)).Top().Left(), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	if got := p.Read(size); got != ggui.Sz(120, 40) {
		t.Fatalf("size = %v, want 120 by 40", got)
	}
	p.Set(width, 250)
	p.Frame()
	if got := p.Read(size); got != ggui.Sz(250, 40) {
		t.Errorf("size after the child grew = %v, want 250 by 40", got)
	}
}

func TestMeasuredFollowsTheWindow(t *testing.T) {
	size := ggui.State(ggui.Size{})
	p := ggui.NewProbe(Measured(Scroll(Box(EmptyBox()).Size(50, 5000)), size), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	if got := p.Read(size); got != ggui.Sz(400, 300) {
		t.Fatalf("size = %v, want the window's 400 by 300", got)
	}
	p.Resize(ggui.Sz(640, 480))
	p.Frame()
	if got := p.Read(size); got != ggui.Sz(640, 480) {
		t.Errorf("size after a resize = %v, want 640 by 480", got)
	}
}

// What reads the size is laid out with it in the frame that found it,
// wherever it sits in the tree.
func TestMeasuredIsReadInTheSameFrame(t *testing.T) {
	size := ggui.State(ggui.Size{})
	width := ggui.State(80.0)
	label := TextOf(ggui.Map(size, func(s ggui.Size) string { return fmt.Sprintf("%.0f wide", s.W) }))
	p := ggui.NewProbe(Column(
		label, // laid out before the child it describes
		Measured(Box(EmptyBox()).BindWidth(width).Height(20), size),
	), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "80 wide"); !ok {
		t.Fatalf("the first frame does not show the size:\n%v", p.Semantics())
	}
	p.Set(width, 200)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "200 wide"); !ok {
		t.Errorf("the frame after a change does not show the size:\n%v", p.Semantics())
	}
}

func TestMeasuredWritesOnlyChanges(t *testing.T) {
	size := ggui.State(ggui.Size{})
	writes := 0
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Watch(size, func(ggui.UI, ggui.Size) ggui.Cleanup { writes++; return nil })
		return Measured(Box(EmptyBox()).Size(30, 30), size)
	}), ggui.Sz(400, 300))
	defer p.Close()
	for range 5 {
		p.Frame()
	}
	if writes > 2 { // its first value and the measured one
		t.Errorf("the size was written %d times over frames that changed nothing", writes)
	}
}

func TestMeasuredPanicsWithoutABinding(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Measured with a nil binding did not panic")
		}
	}()
	Measured(EmptyBox(), nil)
}

// A container that measures the child twice in a pass, at one size and
// then at the size it is given, settles on the size it is given.
func TestMeasuredSettlesUnderAContainerThatMeasuresTwice(t *testing.T) {
	for name, build := range map[string]func(ggui.Binding[ggui.Size]) ggui.Widget{
		"shrinkable row": func(size ggui.Binding[ggui.Size]) ggui.Widget {
			return Row(
				Shrinkable(Measured(Box(EmptyBox()).Size(80, 20), size)),
				Shrinkable(Box(EmptyBox()).Size(80, 20)),
			)
		},
		"stretched column": func(size ggui.Binding[ggui.Size]) ggui.Widget {
			return Hug(Column(Measured(Box(EmptyBox()).Size(30, 20), size), Box(EmptyBox()).Size(60, 20)).Stretch())
		},
	} {
		t.Run(name, func(t *testing.T) {
			size := ggui.State(ggui.Size{})
			label := TextOf(ggui.Map(size, func(s ggui.Size) string { return fmt.Sprintf("%.0f wide", s.W) }))
			p := ggui.NewProbe(Column(label, Align(build(size)).Top().Left()), ggui.Sz(100, 200))
			defer p.Close()
			p.Frame()
			got := p.Read(size)
			if _, ok := p.Semantics().Find(ggui.RoleText, fmt.Sprintf("%.0f wide", got.W)); !ok || got.W <= 0 {
				t.Errorf("size %v; the label does not show it:\n%v", got, p.Semantics())
			}
		})
	}
	size := ggui.State(ggui.Size{})
	p := ggui.NewProbe(Align(Row(
		Shrinkable(Measured(Box(EmptyBox()).Size(80, 20), size)),
		Shrinkable(Box(EmptyBox()).Size(80, 20)),
	)).Top().Left(), ggui.Sz(100, 40))
	defer p.Close()
	p.Frame()
	if got := p.Read(size); got != ggui.Sz(50, 20) {
		t.Errorf("shrunk to share 100 with another, the size is %v, want 50 by 20", got)
	}
}

// Two Measured writing one binding settle on one of their sizes, rather
// than write each in turn in every pass.
func TestMeasuredSharingABindingSettles(t *testing.T) {
	size := ggui.State(ggui.Size{})
	p := ggui.NewProbe(Column(
		Measured(Box(EmptyBox()).Size(30, 10), size),
		Measured(Box(EmptyBox()).Size(60, 10), size),
	), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if got := p.Read(size); got != ggui.Sz(30, 10) && got != ggui.Sz(60, 10) {
		t.Errorf("size %v", got)
	}
}

func TestMeasuredSharingAWrappedBindingSettles(t *testing.T) {
	type wrapper struct{ ggui.Binding[ggui.Size] }
	type labeled struct {
		ggui.Binding[ggui.Size]
		labels []string
	}
	for name, size := range map[string]ggui.Binding[ggui.Size]{
		"comparable":    wrapper{ggui.State(ggui.Size{})},
		"noncomparable": labeled{Binding: ggui.State(ggui.Size{})},
	} {
		t.Run(name, func(t *testing.T) {
			p := ggui.NewProbe(Column(
				Measured(Box(EmptyBox()).Size(30, 10), size),
				Measured(Box(EmptyBox()).Size(60, 10), size),
			), ggui.Sz(100, 100))
			defer p.Close()
			p.Frame()
			if got := p.Read(size); got != ggui.Sz(60, 10) {
				t.Errorf("last measurement = %v, want 60 by 10", got)
			}
		})
	}
}

// Two Measured sharing a binding into a Store, which SelectBind makes, settle
// as two sharing a State do.
func TestMeasuredSharingAStoreBindingSettles(t *testing.T) {
	type model struct{ Size ggui.Size }
	store := ggui.NewStore(model{})
	size := ggui.SelectBind(store, func(m *model) ggui.Size { return m.Size }, func(m *model, s ggui.Size) { m.Size = s })
	p := ggui.NewProbe(Column(
		Measured(Box(EmptyBox()).Size(30, 10), size),
		Measured(Box(EmptyBox()).Size(60, 10), size),
	), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if got := p.Read(size); got != ggui.Sz(30, 10) && got != ggui.Sz(60, 10) {
		t.Errorf("size %v", got)
	}
}

// A Measured around a child that shows nothing takes no gap in a Column.
func TestMeasuredIsVacantWhenItsChildIs(t *testing.T) {
	size := ggui.State(ggui.Size{})
	env := ggui.Env{}
	with := ggui.MeasureWidget(Column(EmptyBox().Size(10, 10), Measured(ggui.Empty(), size), EmptyBox().Size(10, 10)).Gap(10), ggui.Loose(ggui.Sz(100, 200)), env)
	without := ggui.MeasureWidget(Column(EmptyBox().Size(10, 10), ggui.Empty(), EmptyBox().Size(10, 10)).Gap(10), ggui.Loose(ggui.Sz(100, 200)), env)
	if with != without {
		t.Errorf("a Column with an empty Measured is %v, without it %v", with, without)
	}
}

// A size measured outside a frame, by a direct measurement, is written
// as the measurement ends.
func TestMeasuredOutsideAFrame(t *testing.T) {
	size := ggui.State(ggui.Size{})
	ggui.MeasureWidget(Measured(EmptyBox().Size(12, 34), size), ggui.Loose(ggui.Sz(100, 100)), ggui.Env{})
	if got := reactive.Peek(size); got != ggui.Sz(12, 34) {
		t.Errorf("size %v, want 12 by 34", got)
	}
}

func TestMeasuredPanicsWithATypedNilBinding(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Measured with a typed nil binding did not panic")
		}
	}()
	var size *ggui.StateValue[ggui.Size]
	Measured(EmptyBox(), size)
}

// In a window, a scroll's move is painted within its viewport when
// nothing outside it changed. A Measured inside it whose size changes
// with the move changes what a reader outside shows, and that frame
// paints the reader too, not the scroll alone.
func TestMeasuredInAScrollRepaintsItsReaderOutside(t *testing.T) {
	size := ggui.State(ggui.Size{})
	// Taller once the scroll has moved, as a header that unfolds does.
	grows := ggui.Leaf(func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
		lc.Present()
		vp, _ := ScrollViewportOf(lc.Env())
		return ggui.Sz(50, xutil.Pick(vp.Offset > 0, 30.0, 20.0))
	}, func(*ggui.Paint) {})
	rows := []ggui.Widget{Measured(grows, size)}
	for range 40 {
		rows = append(rows, EmptyBox().Size(100, 20))
	}
	// What a reader outside the scroll last painted.
	painted := 0.0
	label := ggui.Leaf(func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
		lc.Present()
		return ggui.Sz(100, 100)
	}, func(pc *ggui.Paint) { painted = pc.Get(size).H })
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return Row(Box(Scroll(Column(rows...))).Size(100, 100), label)
	}, ggui.Sz(200, 100))
	defer p.Close()
	p.Step(0)
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -30))
	fr := p.Step(frameTime)
	if fr.Painted == ggui.FrameContained {
		t.Errorf("the move changed the label outside the scroll, and the frame was painted within the scroll alone")
	}
	if got := reactive.Peek(size).H; got != 30 {
		t.Errorf("size %v after the move, want 30 tall", reactive.Peek(size))
	}
	if painted != 30 {
		t.Errorf("the reader outside the scroll last painted %v, want 30", painted)
	}
}
