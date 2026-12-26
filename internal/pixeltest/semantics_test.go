package pixeltest_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// told is all that the accessibility tree tells of what is on the screen.
func told(p *ggui.WindowProbe) string {
	var b strings.Builder
	for i, n := range p.Window().Semantics().All() {
		fmt.Fprintf(&b, "%d %v %v %+v\n", i, n.Rect, n.Full, n.Node)
	}
	return b.String()
}

// Frames painted in part build no accessibility tree. Once what moved has come
// to rest, one that something reads tells of what is on the screen, after
// one whole frame, and the window rests; with nothing reading it, none is
// painted for it.
func TestTheAccessibilityTreeFollowsFramesPaintedInPart(t *testing.T) {
	ggui.SetAccessibilityDetail(true)
	defer ggui.SetAccessibilityDetail(false)
	size := ggui.Sz(500, 400)
	lines := func() string {
		var b strings.Builder
		for i := range 60 {
			fmt.Fprintln(&b, "line", i)
		}
		return b.String()
	}
	area := func() ggui.Widget { return widget.Box(ui.TextArea(ggui.State(lines()))).Size(300, 120) }
	center := ggui.Pt(250, 200)
	scroll := func(at ggui.Point) func(*ggui.WindowProbe) {
		return func(p *ggui.WindowProbe) { p.Trackpad(at, ggui.Pt(0, 30)) }
	}
	for name, tc := range map[string]struct {
		build func() ggui.Widget
		at    ggui.Point
		act   func(p *ggui.WindowProbe)
	}{
		"a field scrolled": {func() ggui.Widget { return topLeft(area()) }, ggui.Pt(60, 60), scroll(ggui.Pt(60, 60))},
		"a field scrolled in a dialog": {func() ggui.Widget {
			return ggui.Component(func(b ggui.Build) ggui.Widget {
				b.Present(ggui.State(true), ui.Dialog("Notes", area()))
				return widget.EmptyBox()
			})
		}, center, scroll(center)},
		"a selection dragged": {func() ggui.Widget { return topLeft(area()) }, ggui.Pt(40, 30), func(p *ggui.WindowProbe) {
			p.Press(ggui.Pt(20, 20))
			p.Step(refresh)
			p.Move(ggui.Pt(60, 60))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			run := func(read bool) (frames []ggui.WindowFrame, tree, whole string) {
				p := ggui.NewWindowProbe(tc.build, size)
				defer p.Close()
				p.Step(0)
				if read {
					p.Window().Semantics()
				}
				p.Move(tc.at)
				p.Run(refresh, 100)
				before := ""
				if read {
					before = told(p)
				}
				tc.act(p)
				frames = p.Run(refresh, 100)
				if n := len(frames); frames[n-1].Next {
					t.Fatalf("the window did not rest in %d frames", n)
				}
				if !read {
					return frames, "", ""
				}
				if tree = told(p); tree == before {
					t.Error("the tree tells what it told before")
				}
				p.Window().Repaint()
				p.Step(0)
				return frames, tree, told(p)
			}
			frames, tree, whole := run(true)
			if tree != whole {
				t.Errorf("the tree tells\n%s\npainted whole\n%s", tree, whole)
			}
			if c := counts(frames); c[ggui.FrameWhole] != 1 || c[ggui.FramePartial] == 0 {
				t.Errorf("read, frames %v, want one whole after those in part", c)
			}
			if frames, _, _ = run(false); counts(frames)[ggui.FrameWhole] != 0 {
				t.Errorf("unread, frames %v, want none whole", counts(frames))
			}
		})
	}
}

// A caret blinking in a window whose tree is read is painted in part, and
// nothing after it: the window rests between blinks.
func TestACaretBlinksInPartWhileTheTreeIsRead(t *testing.T) {
	p := ggui.NewWindowProbe(func() ggui.Widget { return topLeft(ui.TextField(ggui.State("text"))) }, ggui.Sz(300, 200))
	defer p.Close()
	p.Step(0)
	p.Window().Semantics()
	p.Click(ggui.Pt(20, 15))
	p.Run(refresh, 100)
	frames := p.Idle(refresh, 3*time.Second)
	if c := counts(frames); c[ggui.FramePartial] == 0 || c[ggui.FrameWhole] != 0 || len(frames) > 8 {
		t.Errorf("%d frames %v, want a few in part", len(frames), c)
	}
}

// While something moves on with no end, the tree is not left behind for more
// than a moment.
func TestTheAccessibilityTreeKeepsUpWithEndlessMotion(t *testing.T) {
	level := ggui.State(0.0)
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return topLeft(ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			return c.Constrain(ggui.Sz(40, 40))
		}, func(dst *ggui.Canvas, r ggui.Rect) {
			ggui.Now()
			dst.FillRect(r, gray)
			reactive.Measure(func(dep reactive.LayoutSource, _ uint64) { dst.RecordPaintRead(r, dep) }, func() {
				dst.Leaf(r, ggui.SemanticsNode{Role: ggui.RoleSlider, Now: reactive.Get(level)})
			})
		}))
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Step(0)
	p.Window().Semantics()
	for range 4 {
		p.Step(refresh)
	}
	reactive.Set(level, 7)
	whole := 0
	for range 200 { // over three seconds
		if p.Step(refresh).Painted == ggui.FrameWhole {
			whole++
		}
	}
	if n, ok := p.Window().Semantics().Find(ggui.RoleSlider, ""); !ok || n.Now != 7 {
		t.Errorf("the tree tells of %v, want 7", n.Now)
	}
	if whole == 0 || whole > 4 {
		t.Errorf("%d of 200 frames were painted whole, want one a second", whole)
	}
}

// What only time moves is told of too, where it came to rest.
func TestTheAccessibilityTreeTellsWhereMotionCameToRest(t *testing.T) {
	var began time.Time
	start := false
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return topLeft(ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
			return c.Constrain(ggui.Sz(40, 40))
		}, func(dst *ggui.Canvas, r ggui.Rect) {
			at := 0.0
			if start {
				if began.IsZero() {
					began = ggui.FrameTime()
				}
				if at = float64(ggui.FrameTime().Sub(began)) / float64(200*time.Millisecond); at < 1 {
					ggui.Now()
				}
			}
			dst.FillRect(r, gray)
			dst.Leaf(r, ggui.SemanticsNode{Role: ggui.RoleSlider, Now: min(at, 1)})
		}))
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Step(0)
	p.Window().Semantics()
	p.Step(refresh)
	start = true
	p.Window().Repaint()
	frames := p.Run(refresh, 100)
	if c := counts(frames); c[ggui.FrameWhole] != 2 || c[ggui.FramePartial] < 5 {
		t.Errorf("frames %v, want the first and the last whole", c)
	}
	if n, _ := p.Window().Semantics().Find(ggui.RoleSlider, ""); n.Now != 1 {
		t.Errorf("the tree tells of %v, want 1", n.Now)
	}
}
