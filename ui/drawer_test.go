package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func drawerGrip(s *ui.DrawerWidget) ggui.Point {
	r := s.Rect()
	return ggui.Pt(r.Origin.X+r.Size.W/2, r.Origin.Y+8)
}

func TestDrawerDragDismissesAndReturnsFocus(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	closed := 0
	s := ui.Drawer(open, widget.Text("Content")).Name("Details").Size(200).OnClose(func() { closed++ })
	p := ggui.NewProbe(widget.Column(ui.Button("Show", func() { open.Set(true) }), s), ggui.Sz(400, 300))
	defer p.Close()
	p.Key("tab", "enter")
	p.Frame()
	p.Advance(time.Second)
	start := drawerGrip(s)
	p.Press(start)
	p.Move(start.Add(ggui.Pt(0, 70)))
	p.Frame()
	if !ggui.Peek(open) || s.Rect().Origin.Y != 170 {
		t.Fatalf("drag open=%v rect=%v", ggui.Peek(open), s.Rect())
	}
	p.Release(start.Add(ggui.Pt(0, 140)))
	if ggui.Peek(open) || closed != 1 {
		t.Fatalf("dismiss open=%v closed=%d", ggui.Peek(open), closed)
	}
	p.Frame()
	p.Advance(time.Second)
	p.Move(ggui.Pt(0, 0)) // focus traps restore on input dispatch
	if n, ok := p.Semantics().Focused(); !ok || n.Name != "Show" {
		t.Fatalf("focus not restored: %+v", n)
	}
	p.Frame()
	if closed != 1 {
		t.Fatal("duplicate close")
	}
}

func TestDrawerSnapsOnReleaseAndFollowsBinding(t *testing.T) {
	t.Parallel()
	selected := ggui.State(0)
	changes := 0
	s := ui.Drawer(ggui.State(true), widget.Text("Content")).Name("Details").SnapPoints(80, 160, 260).BindSnapPoint(selected).OnSnapChange(func(int) { changes++ })
	p := openSheet(t, s)
	if s.Rect().Origin.Y != 220 {
		t.Fatalf("initial snap: %v", s.Rect())
	}
	start := drawerGrip(s)
	p.Press(start)
	p.Move(start.Add(ggui.Pt(0, -100)))
	if ggui.Peek(selected) != 0 || changes != 0 {
		t.Fatal("drag changed selected index before release")
	}
	p.Release(start.Add(ggui.Pt(0, -100)))
	p.Frame()
	p.Advance(time.Second)
	if ggui.Peek(selected) != 1 || changes != 1 || s.Rect().Origin.Y != 140 {
		t.Fatalf("snap=%d changes=%d rect=%v", ggui.Peek(selected), changes, s.Rect())
	}
	selected.Set(2)
	p.Frame()
	p.Frame()
	p.Advance(time.Second)
	if s.Rect().Origin.Y != 40 || changes != 1 {
		t.Fatalf("external snap rect=%v changes=%d", s.Rect(), changes)
	}
	act(t, p, ggui.RoleSlider, "Details size", ggui.Action{Kind: ggui.ActionDecrement})
	p.Frame()
	p.Advance(time.Second)
	if ggui.Peek(selected) != 1 || changes != 2 {
		t.Fatal("accessible decrement did not snap")
	}
	p.Click(drawerGrip(s))
	p.Key("end")
	p.Frame()
	p.Advance(time.Second)
	if ggui.Peek(selected) != 2 {
		t.Fatal("keyboard End did not snap")
	}
	p.Key("home")
	p.Frame()
	p.Advance(time.Second)
	if ggui.Peek(selected) != 0 {
		t.Fatal("keyboard Home did not snap")
	}
}

func TestDrawerControlledSnapCanBeRejected(t *testing.T) {
	t.Parallel()
	requested := -1
	s := ui.Drawer(ggui.State(true), widget.Text("Content")).SnapPoints(80, 160, 260).BindSnapPoint(ggui.Controlled(0, func(i int) { requested = i }))
	p := openSheet(t, s)
	start := drawerGrip(s)
	p.Press(start)
	p.Release(start.Add(ggui.Pt(0, -170)))
	p.Frame()
	p.Advance(time.Second)
	if requested != 2 || s.Rect().Origin.Y != 220 {
		t.Fatalf("rejected snap requested=%d rect=%v", requested, s.Rect())
	}
}

func TestDrawerNonDismissibleDragSettlesAndEscapeStillCloses(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	s := ui.Drawer(open, widget.Text("Content")).SnapPoints(80, 160).SnapPoint(1).Dismissible(false)
	p := openSheet(t, s)
	start := drawerGrip(s)
	p.Press(start)
	p.Move(start.Add(ggui.Pt(0, 140)))
	p.Release(start.Add(ggui.Pt(0, 140)))
	p.Frame()
	p.Advance(time.Second)
	if !ggui.Peek(open) || s.Rect().Origin.Y != 220 {
		t.Fatalf("non-dismissible open=%v rect=%v", ggui.Peek(open), s.Rect())
	}
	p.Key("escape")
	if ggui.Peek(open) {
		t.Fatal("Escape compatibility broken")
	}
}

func TestDrawerDragDoesNotStealContentAndCanBeDisabled(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	clicks := 0
	s := ui.Drawer(open, ui.Button("Save", func() { clicks++ })).Size(200)
	p := openSheet(t, s)
	p.Tap("Save")
	if clicks != 1 {
		t.Fatal("content button blocked")
	}
	s.Draggable(false)
	p.Frame()
	start := drawerGrip(s)
	p.Press(start)
	p.Release(start.Add(ggui.Pt(0, 180)))
	p.Frame()
	p.Advance(time.Second)
	if !ggui.Peek(open) || s.Rect().Origin.Y != 100 {
		t.Fatalf("disabled drag changed drawer: %v", s.Rect())
	}
	if len(rangeNodes(p)) != 0 {
		t.Fatal("disabled drag handle remains focusable")
	}
}

func TestDrawerSnapPointsClampToViewportAndRespectReducedMotion(t *testing.T) {
	t.Parallel()
	selected := ggui.State(1)
	s := ui.Drawer(ggui.State(true), widget.Text("Content")).SnapPoints(80, 600).BindSnapPoint(selected)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, s), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	if s.Rect().Origin.Y != 0 || s.Rect().Size.H != 300 {
		t.Fatalf("viewport: %v", s.Rect())
	}
	selected.Set(0)
	p.Frame()
	if s.Rect().Origin.Y != 220 {
		t.Fatalf("reduced motion: %v", s.Rect())
	}
}

func TestKeyedDrawerReleaseWithoutDragFrameKeepsReleaseHeight(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	var drawer *ui.DrawerWidget

	p := ggui.ProbeBuilder(func() ggui.Widget {
		drawer = ui.Drawer(open, widget.EmptyBox().Size(300, 200)).Size(200).HandleBar(true).Key("d")
		return widget.Column(widget.Text("page"), drawer)
	}, ggui.Sz(400, 400))
	defer p.Close()
	p.Advance(0)
	p.Advance(time.Second)

	grip, ok := p.Semantics().Find(ggui.RoleSlider, "")
	if !ok {
		t.Fatal("drawer grip not found")
	}
	start := grip.Rect.Center()
	// Press then release 140px down (leaving 60px visible, below dismiss half=100)
	// with NO intermediate PointerDrag frame.
	p.Press(start)
	p.Release(ggui.Pt(start.X, start.Y+140))
	if ggui.Untrack(open.Get) {
		t.Fatal("drawer should close when released 140px below 200px top")
	}
	// First exit frame must start near y = 400 - 60 = 340, NOT jump back to y = 200.
	p.Advance(10 * time.Millisecond)
	if top := drawer.Rect().Origin.Y; top < 330 {
		t.Fatalf("drawer jumped back to y=%v on close after release without drag frame, want >= 330", top)
	}
}

func TestInlineDrawerPreservesActiveDragAndUncontrolledSnapAcrossRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return widget.Column(
				widget.Text("page"),
				ui.Drawer(open, widget.Text("body")).SnapPoints(80, 160).HandleBar(true),
			)
		})
	}, ggui.Sz(400, 400))
	defer p.Close()
	p.Advance(0)
	p.Advance(time.Second)

	// 1. Keyboard snap selection (80 -> 160) must survive parent rebuild.
	grip, ok := p.Semantics().Find(ggui.RoleSlider, "")
	if !ok {
		t.Fatal("drawer grip not found")
	}
	p.Click(grip.Rect.Center())
	p.Type(ggui.Mods{}, ggui.KeyArrowUp)
	p.Advance(time.Second)
	if n, _ := p.Semantics().Find(ggui.RoleSlider, ""); n.Now != 1 {
		t.Fatalf("snap index = %v before rebuild, want 1", n.Now)
	}
	rev.Set(1)
	p.Frame()
	p.Advance(time.Second)
	if n, _ := p.Semantics().Find(ggui.RoleSlider, ""); n.Now != 1 {
		t.Fatalf("uncontrolled drawer snap index reset to %v after rebuild, want 1", n.Now)
	}

	// 2. Active drag across rebuild must still honor release to dismiss.
	grip, _ = p.Semantics().Find(ggui.RoleSlider, "")
	start := grip.Rect.Center()
	p.Press(start)
	rev.Set(2)
	p.Frame()
	p.Release(ggui.Pt(start.X, start.Y+140))
	if ggui.Untrack(open.Get) {
		t.Fatal("drawer release after mid-drag rebuild was ignored")
	}
}

func TestDrawerSnapPointResetInvalidatesAndWindowProbeAnimatesOverlayMotion(t *testing.T) {
	t.Parallel()
	// 1. Normal motion WindowProbe: Drawer overlay snapMotion must not be skipped.
	open := ggui.State(true)
	var d *ui.DrawerWidget
	wp := ggui.NewWindowProbe(func() ggui.Widget {
		d = ui.Drawer(open, widget.Text("body")).SnapPoints(80, 160).HandleBar(true)
		return widget.Column(widget.Text("page"), d)
	}, ggui.Sz(400, 400))
	defer wp.Close()
	wp.Step(0)
	// Request semantics once so WindowProbe publishes its accessibility tree.
	_ = wp.Window().Semantics()
	for range 40 {
		wp.Step(25 * time.Millisecond)
	}
	grip, ok := wp.Window().Semantics().Find(ggui.RoleSlider, "")
	if !ok {
		t.Fatal("drawer grip not found in WindowProbe")
	}
	wp.Window().PerformAction(grip.ID, ggui.Action{Kind: ggui.ActionIncrement})
	for range 60 {
		wp.Step(16 * time.Millisecond)
	}
	if top := d.Rect().Origin.Y; top > 245 {
		t.Fatalf("WindowProbe drawer stuck at y=%v after ActionIncrement, want ~240 (400-160)", top)
	}

	// 2. ReducedMotion: explicit SnapPoint(0) after user picked 1 must invalidate and return to 80.
	open2 := ggui.State(true)
	var d2 *ui.DrawerWidget
	wp2 := ggui.NewWindowProbe(func() ggui.Widget {
		d2 = ui.Drawer(open2, widget.Text("body")).SnapPoints(80, 160).HandleBar(true)
		return ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(widget.Text("page"), d2))
	}, ggui.Sz(400, 400))
	defer wp2.Close()
	wp2.Step(0)
	_ = wp2.Window().Semantics()
	wp2.Step(16 * time.Millisecond)
	grip2, ok := wp2.Window().Semantics().Find(ggui.RoleSlider, "")
	if !ok {
		t.Fatal("drawer2 grip not found in WindowProbe")
	}
	wp2.Window().PerformAction(grip2.ID, ggui.Action{Kind: ggui.ActionIncrement})
	wp2.Step(16 * time.Millisecond)
	wp2.Step(16 * time.Millisecond)
	if top := d2.Rect().Origin.Y; top != 240 {
		t.Fatalf("before SnapPoint(0), y=%v, want 240", top)
	}
	wp2.Window().Post(func() { d2.SnapPoint(0) })
	wp2.Step(16 * time.Millisecond)
	wp2.Step(16 * time.Millisecond)
	if top := d2.Rect().Origin.Y; top != 320 {
		t.Fatalf("after SnapPoint(0), y=%v, want 320 (400-80)", top)
	}
}
