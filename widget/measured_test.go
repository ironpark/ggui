package widget

import (
	"fmt"
	"testing"

	"github.com/ironpark/ggui"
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
