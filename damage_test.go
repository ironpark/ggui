package ggui

import (
	"fmt"
	"image"
	"image/color"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/shape"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggwd"
)

// breathing reads the time as it paints, and draws past its Rect.
func breathing(reach float64) Widget {
	return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(10, 10)) }, func(dst *Canvas, r Rect) {
		Now()
		dst.FillRect(r.Grow(reach), color.White)
	})
}

func TestATimedWidgetLeavesWhereItDrewAsMotion(t *testing.T) {
	t.Parallel()
	still := filled(100, 10, color.Black)
	p := NewProbe(stack(column(still, padded(breathing(3), 20))), Sz(200, 200))
	defer p.Close()
	img := ggfx.NewImage(200, 200)
	defer img.Deallocate()
	p.Draw(img)
	f := p.canvas.fs()
	if len(f.motion) != 1 || f.motionLost {
		t.Fatalf("motion %v, lost %v; want the one breathing widget", f.motion, f.motionLost)
	}
	// At (20, 30), 10 square, drawing 3 beyond it, with culling's pixel.
	if m := f.motion[0]; m.Origin.X > 17 || m.Origin.Y > 27 || m.Size.W < 16 || m.Size.H < 16 || m.Size.W > 20 {
		t.Fatalf("motion %v; want about (17, 27) 16×16", m)
	}
}

func TestAContainerOfATimedWidgetIsNotItselfMotion(t *testing.T) {
	t.Parallel()
	// The timed widget lies within two containers: the inset it is
	// padded in, 90 square, and the stack, 400 square, over a black block.
	p := NewProbe(stack(filled(300, 300, color.Black), padded(breathing(0), 40)), Sz(400, 400))
	defer p.Close()
	p.Frame()
	if m := p.canvas.fs().motion; len(m) != 1 || m[0].Size.W > 20 {
		t.Fatalf("motion %v; want the 10×10 widget alone, not its 300×300 box", m)
	}
}

// What moves under a Transform is placed where the Transform takes it.
func TestMotionUnderATransformIsPlacedWhereItLands(t *testing.T) {
	t.Parallel()
	moved := FromFuncs(func(c Constraints, env Env) Size { return c.Constrain(Sz(50, 50)) }, func(dst *Canvas, r Rect) {
		dst.Transform(Affine{}.Translate(5, 0), func(dst *Canvas) { dst.Paint(breathing(0), r) })
	})
	p := NewProbe(stack(moved), Sz(100, 100))
	defer p.Close()
	p.Frame()
	f := p.canvas.fs()
	if f.motionLost || len(f.motion) != 1 || f.motion[0].Origin.X != 5 {
		t.Fatalf("motion %v, lost %v; want it 5 to the right", f.motion, f.motionLost)
	}
}

// What a Transform moves far from the widget that holds it is painted only
// when that widget is, which a frame painted in part skips when its Rect
// misses the region: the region reaches to it.
func TestMotionMovedFarUnderATransformReachesItsHolder(t *testing.T) {
	t.Parallel()
	moved := FromFuncs(func(c Constraints, env Env) Size { return c.Constrain(Sz(20, 20)) }, func(dst *Canvas, r Rect) {
		dst.Transform(Affine{}.Translate(300, 200), func(dst *Canvas) { dst.Paint(breathing(0), r) })
	})
	p := NewProbe(stack(moved), Sz(400, 300))
	defer p.Close()
	p.Frame()
	f := p.canvas.fs()
	if f.motionLost || len(f.motion) != 1 {
		t.Fatalf("motion %v, lost %v", f.motion, f.motionLost)
	}
	m := f.motion[0]
	if !m.Contains(Pt(305, 205)) || !m.Grow(damageReach).Overlaps(Rct(Point{}, Sz(20, 20))) {
		t.Fatalf("motion %v; want where it lands, reaching the widget at the origin", m)
	}
}

// A holder painted with no Rect is never skipped, but what holds it may
// be: the region reaches to the nearest widget around it that has one.
func TestMotionMovedFarUnderATransformPassesAHolderWithNoRect(t *testing.T) {
	t.Parallel()
	moved := FromFuncs(func(c Constraints, env Env) Size { return c.Constrain(Sz(20, 20)) }, func(dst *Canvas, r Rect) {
		holder := FromFuncs(nil, func(dst *Canvas, _ Rect) {
			dst.Transform(Affine{}.Translate(300, 200), func(dst *Canvas) { dst.Paint(breathing(0), r) })
		})
		dst.Paint(holder, Rect{})
	})
	p := NewProbe(stack(moved), Sz(400, 300))
	defer p.Close()
	p.Frame()
	f := p.canvas.fs()
	if f.motionLost || len(f.motion) != 1 || !f.motion[0].Grow(damageReach).Overlaps(Rct(Point{}, Sz(20, 20))) {
		t.Fatalf("motion %v, lost %v; want it reaching the widget at the origin", f.motion, f.motionLost)
	}
}

// A widget that reads the time, draws nothing and has no Rect gives a frame
// nowhere to paint it: it is lost, and the frame after is painted whole, so
// that it is painted again and goes on moving.
func TestATimedWidgetWithNoRectThatDrawsNothingIsLost(t *testing.T) {
	t.Parallel()
	ticking := FromFuncs(func(c Constraints, env Env) Size { return c.Constrain(Sz(50, 50)) }, func(dst *Canvas, r Rect) {
		dst.Paint(FromFuncs(nil, func(*Canvas, Rect) { Now() }), Rect{})
	})
	p := NewProbe(stack(ticking), Sz(100, 100))
	defer p.Close()
	p.Frame()
	if f := p.canvas.fs(); !f.motionLost {
		t.Fatalf("motion %v placed", f.motion)
	}
	if framestats.ReadReport().Lost["widgetFunc (empty)"] == 0 {
		t.Fatalf("lost %v; want it named as empty", framestats.ReadReport().Lost)
	}
}

func TestPointerUnderShapeClipRemainsPlaced(t *testing.T) {
	t.Parallel()
	reader := FromFuncs(func(c Constraints, env Env) Size { return c.Constrain(Sz(50, 50)) }, func(dst *Canvas, r Rect) {
		dst.Pointer()
	})
	clipped := FromFuncs(func(c Constraints, env Env) Size { return c.Constrain(Sz(50, 50)) }, func(dst *Canvas, r Rect) {
		dst.ClipRoundRect(r, 8, func(dst *Canvas) { dst.Paint(reader, r) })
	})
	p := NewProbe(stack(clipped), Sz(100, 100))
	defer p.Close()
	p.Frame()
	if f := p.canvas.fs(); f.pointerLost || len(f.pointerAt) == 0 {
		t.Fatalf("pointer under ClipRoundRect lost=%v pointerAt=%v; want placed", f.pointerLost, f.pointerAt)
	}
}

func TestMotionRegionsMergeWhereTheyMeet(t *testing.T) {
	window := Rct(Point{}, Sz(1000, 1000))
	got := motionRegions([]Rect{
		Rct(Pt(10, 10), Sz(10, 10)), Rct(Pt(22, 10), Sz(10, 10)), // close: one
		Rct(Pt(500, 500), Sz(10, 10)), // apart
		Rct(Pt(-50, -50), Sz(10, 10)), // off the window
	}, window)
	if len(got) != 2 {
		t.Fatalf("regions %v; want the two near ones as one, the far one, and none off the window", got)
	}
	var many []Rect
	for i := range mostMotionRegions + 1 {
		many = append(many, Rct(Pt(float64(i)*100, 0), Sz(10, 10)))
	}
	if got := motionRegions(many, window); len(got) != mostMotionRegions {
		t.Fatalf("%d regions for %d apart; want the nearest merged into %d", len(got), len(many), mostMotionRegions)
	}
}

func TestAPartialFrameSkipsWhatItsRegionMisses(t *testing.T) {
	f := &frameState{}
	f.partial, f.damage = true, Rct(Pt(100, 100), Sz(10, 10))
	c := &Canvas{}
	if !f.skips(c, Rct(Pt(300, 300), Sz(20, 20))) {
		t.Fatal("a widget far from the region was painted")
	}
	if f.skips(c, Rct(Pt(100+10+damageReach-5, 100), Sz(20, 20))) {
		t.Fatal("a widget whose shadow may reach the region was skipped")
	}
	if f.skips(&Canvas{space: &paintSpace{}}, Rct(Pt(300, 300), Sz(20, 20))) {
		t.Fatal("a widget under a transform, which may be anywhere, was skipped")
	}
	f.partial = false
	if f.skips(c, Rct(Pt(300, 300), Sz(20, 20))) {
		t.Fatal("a whole frame skipped a widget")
	}
}

// A widget that reads the pointer beside what moves, a tooltip's button by
// a spinner, is painted partly within the region of a frame time alone
// asked for. The pointer is where it was, so it shows what it showed, and
// the frame stays painted in part; one a mouse move asked for does not.
func TestAPointerReaderBesideMotionSpillsOnlyWhenThePointerMoved(t *testing.T) {
	paint := func(moved bool) bool {
		f := &frameState{}
		f.logical = Sz(400, 400)
		f.partial, f.moved, f.regions = true, moved, []Rect{Rct(Pt(100, 100), Sz(10, 10))}
		c := &Canvas{}
		f.openScope(c, Rct(Pt(90, 90), Sz(60, 30)), 0)
		f.scopes[len(f.scopes)-1].pointer.any = true
		f.closeScope(sized(0, 0), 0)
		return f.spilled
	}
	if paint(false) {
		t.Fatal("a widget that read a pointer that did not move made the frame whole")
	}
	if !paint(true) {
		t.Fatal("a widget that follows the pointer drew past the regions of a move's frame, and the frame stayed in part")
	}
}

func TestRepaintRectQueuesRegionsForTheNextFrame(t *testing.T) {
	w := &Window{}
	w.RepaintRect(Rect{})
	w.RepaintRect(Rct(Pt(10, 10), Sz(20, 20)))
	w.RepaintRect(Rct(Pt(300, 10), Sz(20, 20)))
	if got := w.takeRepaints(); len(got) != 2 {
		t.Fatalf("asked %v; want the two regions, not the empty one", got)
	}
	if got := w.takeRepaints(); len(got) != 0 {
		t.Fatalf("asked %v after they were taken", got)
	}
	for i := range mostRepaints + 1 {
		w.RepaintRect(Rct(Pt(float64(i)*10, 0), Sz(5, 5)))
	}
	got := w.takeRepaints()
	if len(got) > mostRepaints {
		t.Fatalf("%d regions kept apart; want at most %d", len(got), mostRepaints)
	}
	all := shape.CoverRegions(got)
	if all.Origin.X != 0 || all.Origin.X+all.Size.W != float64(mostRepaints)*10+5 {
		t.Fatalf("regions %v lost some of what was asked", got)
	}
}

func TestWindowRectIsKnownOutsideATransformOnly(t *testing.T) {
	r := Rct(Pt(5, 5), Sz(10, 10))
	if got, ok := (&Canvas{}).WindowRect(r); !ok || got != r {
		t.Fatalf("got %v, %v; want %v", got, ok, r)
	}
	if _, ok := (&Canvas{space: &paintSpace{}}).WindowRect(r); ok {
		t.Fatal("a rect under a transform was placed in the window")
	}
}

// Work posted to a window wakes it without asking for the whole of it, so
// a frame with something moving may still be painted in part; Repaint asks
// for the whole, for a change no signal or layout records.
func TestPostedWorkLeavesTheFrameFreeToBePaintedInPart(t *testing.T) {
	w := newWindow(nil, nil, Config{}, func() Widget { return sized(0, 0) })
	w.Post(func() {})
	if w.dirty.Load() != 0 {
		t.Fatal("posting work asked for the whole window")
	}
	if !w.hasPosted() || !w.wantsFrame(false) {
		t.Fatal("posted work does not get a frame")
	}
	if w.dirty.Load() != 0 {
		t.Fatal("the frame for posted work was taken as dirty")
	}
	w.Repaint()
	if w.dirty.Load() == 0 {
		t.Fatal("Repaint did not ask for the whole window")
	}
}

// Work run while the window draws no frame, as a covered one, asks for the
// whole window only when it changed a signal or the layout: catching up
// settles the layout, so the frame could no longer tell.
func TestDrainedWorkAsksForTheWholeOnlyWhenItChangedSomething(t *testing.T) {
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	a.running = true
	changed := State(0)
	for _, tc := range []struct {
		name  string
		work  func()
		whole bool
	}{
		{"nothing", func() {}, false},
		{"a signal", func() { reactive.Set(changed, reactive.Get(changed)+1) }, true},
		{"the layout", reactive.RequestLayout, true},
	} {
		a.MainWindow().dirty.Store(0)
		a.MainWindow().Post(tc.work)
		if err := a.drain(); err != nil {
			t.Fatal(err)
		}
		if (a.MainWindow().dirty.Load() != 0) != tc.whole {
			t.Errorf("work that changed %s: whole window asked %v, want %v", tc.name, a.MainWindow().dirty.Load() != 0, tc.whole)
		}
	}
}

func TestAKeptFrameIsPaintedOverWithWhatChangesNow(t *testing.T) {
	window := Rct(Point{}, Sz(1000, 1000))
	now := []Rect{Rct(Pt(800, 100), Sz(10, 10))}
	if out, why := repaintFor(true, now, window); why != "" || !slices.Equal(out, now) {
		t.Fatalf("kept: %v, %q; want the change now alone", out, why)
	}
	if _, why := repaintFor(false, now, window); why != "not kept" {
		t.Fatalf("not kept: %q; want it painted whole", why)
	}
	if _, why := repaintFor(true, []Rect{Rct(Point{}, Sz(900, 900))}, window); why != "too much changed" {
		t.Fatalf("most of the window: %q; want it painted whole", why)
	}
}

func TestTheReportNamesThePostedWorkThatMadeTheWholeWindowDirty(t *testing.T) {
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	a.running = true
	changed := State(0)
	a.Post(writeForTheReport(changed))
	if err := a.drain(); err != nil {
		t.Fatal(err)
	}
	for name := range framestats.ReadReport().Dirtiers {
		if strings.Contains(name, "dirty(signal)") && strings.Contains(name, "writeForTheReport") {
			return
		}
	}
	t.Fatalf("no dirtier names the work: %v", framestats.ReadReport().Dirtiers)
}

// Work a helper posts for many callers, as a fetch posts its reply, is
// named by the caller that wrote, not by the helper's closure.
func TestTheReportNamesWhoWroteInWorkAHelperPosted(t *testing.T) {
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	a.running = true
	changed := State(0)
	a.Post(postForTheReport(func() { reactive.Set(changed, reactive.Get(changed)+1) }))
	if err := a.drain(); err != nil {
		t.Fatal(err)
	}
	for name := range framestats.ReadReport().Dirtiers {
		if strings.HasPrefix(name, "dirty(signal) github.com/ironpark/ggui.TestTheReportNamesWhoWroteInWorkAHelperPosted") &&
			strings.Contains(name, "@damage_test.go:") {
			return
		}
	}
	t.Fatalf("no dirtier names the writer: %v", framestats.ReadReport().Dirtiers)
}

// postForTheReport is a helper's posted work, which runs apply.
func postForTheReport(apply func()) func() {
	return func() { apply() }
}

// writeForTheReport is work that writes s.
func writeForTheReport(s *StateValue[int]) func() {
	return func() { reactive.Set(s, reactive.Get(s)+1) }
}

// A mouse move asks for the whole window only when the last paint read
// where the pointer is where what it drew cannot be placed, here outside
// any widget's Paint. A widget that read it in its own Paint is painted
// again in part (see frameOn), and otherwise what the move reaches is.
func TestAMouseMoveRepaintsTheWholeOnlyWhereWhatReadThePointerCannotBePlaced(t *testing.T) {
	w := newWindow(nil, nil, Config{}, func() Widget { return sized(0, 0) })
	if err := w.handle(ggwd.MouseMoveEvent{X: 5, Y: 5}); err != nil {
		t.Fatal(err)
	}
	if w.dirty.Load() != 0 {
		t.Fatal("a mouse move nothing read asked for the whole window")
	}
	f := w.canvas.fs()
	f.openScope(&w.canvas, Rct(Pt(0, 0), Sz(20, 20)), 0)
	w.canvas.Pointer()
	f.closeScope(sized(0, 0), 0)
	if err := w.handle(ggwd.MouseMoveEvent{X: 6, Y: 6}); err != nil {
		t.Fatal(err)
	}
	if w.dirty.Load() != 0 {
		t.Fatal("a mouse move asked for the whole window a widget read the pointer in, in its own Paint")
	}
	if len(f.pointerAt) != 1 || f.pointerAt[0].at != Rct(Pt(0, 0), Sz(20, 20)) {
		t.Fatalf("the widget that read the pointer left %v to paint again", f.pointerAt)
	}
	w.canvas.Pointer()
	if err := w.handle(ggwd.MouseMoveEvent{X: 7, Y: 7}); err != nil {
		t.Fatal(err)
	}
	if w.dirty.Load() == 0 {
		t.Fatal("a mouse move did not ask for the whole window a paint read the pointer in")
	}
}

// laneReader is a widget that reads whether the pointer is in its lane.
type laneReader struct {
	widgetseal.Impl
}

func (laneReader) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(100, 40)) }
func (laneReader) Paint(dst *Canvas, r Rect) {
	dst.PointerIn(Rct(Pt(r.Origin.X+r.Size.W-20, r.Origin.Y), Sz(20, r.Size.H)))
}

// A widget that read whether the pointer is in a rectangle is painted
// again for a move across an edge of it alone, and the report names it as
// who asked.
func TestAMoveAsksForWhatReadWhetherThePointerIsInOnlyAsItCrosses(t *testing.T) {
	w := newWindow(nil, nil, Config{}, func() Widget { return sized(0, 0) })
	f := w.canvas.fs()
	f.openScope(&w.canvas, Rct(Pt(0, 0), Sz(100, 40)), 0)
	laneReader{}.Paint(&w.canvas, Rct(Pt(0, 0), Sz(100, 40)))
	f.closeScope(laneReader{}, 0)
	at, known := Pt(5, 5), false
	move := func(x, y float64) []uintptr {
		t.Helper()
		w.pointerMoved(f, at, known, Pt(x, y))
		at, known = Pt(x, y), true
		if w.dirty.Load() != 0 {
			t.Fatalf("a move to (%v, %v) asked for the whole window", x, y)
		}
		w.repaintMu.Lock()
		defer w.repaintMu.Unlock()
		by := slices.Clone(w.repaintsBy)
		w.repaints, w.repaintsBy = w.repaints[:0], w.repaintsBy[:0]
		return by
	}
	if by := move(30, 20); len(by) != 0 {
		t.Fatalf("a move short of the lane asked for %d regions", len(by))
	}
	by := move(90, 20)
	if len(by) != 1 || !strings.Contains(runtime.FuncForPC(by[0]).Name(), "laneReader.Paint") {
		names := []string{}
		for _, pc := range by {
			names = append(names, runtime.FuncForPC(pc).Name())
		}
		t.Fatalf("a move into the lane was asked for by %v, want laneReader.Paint", names)
	}
	if by := move(95, 30); len(by) != 0 {
		t.Fatalf("a move along the lane asked for %d regions", len(by))
	}
	if by := move(50, 30); len(by) != 1 {
		t.Fatalf("a move out of the lane asked for %d regions, want its widget's", len(by))
	}
}

// Of many widgets that asked whether the pointer is in their lanes, as a
// window shows a tooltip on each of many buttons, a move asks for the one
// whose lane it crossed alone.
func TestAMoveAmongManyPointerInReadersAsksForTheOneItCrossed(t *testing.T) {
	w := newWindow(nil, nil, Config{}, func() Widget { return sized(0, 0) })
	f := w.canvas.fs()
	for i := range 3 * mostRepaints {
		r := Rct(Pt(0, float64(i)*50), Sz(100, 40))
		f.openScope(&w.canvas, r, 0)
		laneReader{}.Paint(&w.canvas, r)
		f.closeScope(laneReader{}, 0)
	}
	w.pointerMoved(f, Pt(30, 20), true, Pt(90, 20))
	if w.dirty.Load() != 0 {
		t.Fatal("the move asked for the whole window")
	}
	if len(w.repaints) != 1 || w.repaints[0] != Rct(Pt(0, 0), Sz(100, 40)) {
		t.Fatalf("the move asked for %v, want the first lane's widget alone", w.repaints)
	}
}

// The regions pointer events reach are what the frame paints again.
func TestDeliveredPointerEventsNoteTheirRegions(t *testing.T) {
	var in inputState
	r := &hitRegion{rect: Rct(Pt(10, 20), Sz(30, 40)), pointer: takesPointer{}}
	in.deliver(r, PointerEvent{Kind: PointerEnter})
	got, _, placed := in.takeTouched()
	if !placed || len(got) != 1 || got[0] != r.rect {
		t.Fatalf("touched %v, %v", got, placed)
	}
	r.space = &paintSpace{}
	in.deliver(r, PointerEvent{Kind: PointerExit})
	if _, _, placed := in.takeTouched(); placed {
		t.Fatal("a region under a transform was taken as placed")
	}
}

// takesPointer consumes every pointer event.
type takesPointer struct{}

func (takesPointer) HandlePointer(PointerEvent) bool { return true }

// A move is noted only where it was claimed, and only when the pointer
// moved since the last frame's: each frame hands one to the regions
// under a pointer at rest.
func TestAMoveIsNotedOnlyWhenThePointerMovedAndItWasClaimed(t *testing.T) {
	var in inputState
	r := &hitRegion{rect: Rct(Pt(0, 0), Sz(10, 10)), pointer: takesPointer{}}
	in.moved = true
	in.deliver(r, PointerEvent{Kind: PointerMove})
	if got, _, _ := in.takeTouched(); len(got) != 1 {
		t.Fatalf("a claimed move after the pointer moved noted %v", got)
	}
	in.moved = false
	in.deliver(r, PointerEvent{Kind: PointerMove})
	if got, _, _ := in.takeTouched(); len(got) != 0 {
		t.Fatalf("a move of a pointer at rest noted %v", got)
	}
	in.moved = true
	in.deliver(&hitRegion{rect: r.rect, pointer: passesPointer{}}, PointerEvent{Kind: PointerMove})
	if got, _, _ := in.takeTouched(); len(got) != 0 {
		t.Fatalf("a move passed on noted %v", got)
	}
}

// A region a claimed move reached is asked for by the handler that claimed
// it, which a report names.
func TestARegionAMoveReachedIsAskedForByItsHandler(t *testing.T) {
	var in inputState
	in.moved = true
	in.deliver(&hitRegion{rect: Rct(Pt(0, 0), Sz(10, 10)), pointer: takesPointer{}}, PointerEvent{Kind: PointerMove})
	_, by, _ := in.takeTouched()
	if len(by) != 1 {
		t.Fatalf("%d askers for one region", len(by))
	}
	if f, _ := runtime.CallersFrames(by).Next(); !strings.HasSuffix(f.Function, "takesPointer.HandlePointer") {
		t.Fatalf("asked for by %s, want takesPointer.HandlePointer", f.Function)
	}
}

// quietPointer claims every pointer event and says it changed nothing.
type quietPointer struct{}

func (quietPointer) HandlePointer(PointerEvent) bool { NoRepaint(); return true }

// A handler that claims an event but calls NoRepaint leaves its region as
// it was, and the next handler's is painted again as ever.
func TestAHandlerThatChangedNothingLeavesItsRegion(t *testing.T) {
	var in inputState
	in.moved = true
	r := Rct(Pt(0, 0), Sz(10, 10))
	for _, ev := range []PointerEvent{{Kind: PointerMove}, {Kind: PointerDown}} {
		in.deliver(&hitRegion{rect: r, pointer: quietPointer{}}, ev)
		if got, _, _ := in.takeTouched(); len(got) != 0 {
			t.Fatalf("%v quietly handled noted %v", ev.Kind, got)
		}
	}
	in.deliver(&hitRegion{rect: r, pointer: takesPointer{}}, PointerEvent{Kind: PointerMove})
	if got, _, _ := in.takeTouched(); len(got) != 1 {
		t.Fatalf("a move claimed after a quiet one noted %v", got)
	}
}

// passesPointer claims no pointer event.
type passesPointer struct{}

func (passesPointer) HandlePointer(PointerEvent) bool { return false }

// A frame for which nothing changed, as for posted work that wrote
// nothing, paints nothing over the kept screen, and a Repaint paints it.
func TestAFrameNothingChangedForPaintsNothing(t *testing.T) {
	w := newWindow(nil, nil, Config{}, func() Widget { return sized(0, 0) })
	screen := ggfx.NewImage(16, 16)
	w.draw(screen, 1, false, nil, offloadSink{})
	skipped := func() int64 { return framestats.Read().Skipped }
	before := skipped()
	w.draw(screen, 1, true, nil, offloadSink{})
	if skipped() != before+1 {
		t.Fatal("a frame nothing changed for was painted")
	}
	w.Repaint()
	w.draw(screen, 1, true, nil, offloadSink{})
	if skipped() != before+1 {
		t.Fatal("a frame after Repaint painted nothing")
	}
	w.draw(screen, 1, false, nil, offloadSink{})
	if skipped() != before+1 {
		t.Fatal("a frame on a screen not kept painted nothing")
	}
}

// A frame after one whose motion could not be placed, as a dialog's,
// which takes no room and paints its panel over the window, is painted
// whole, not skipped as one nothing changed for: the dialog would stand
// half faded until the next input.
func TestAFrameAfterMotionNotPlacedIsPainted(t *testing.T) {
	dialog := FromFuncs(func(c Constraints, _ Env) Size { return Size{} }, func(dst *Canvas, r Rect) { Now() })
	w := newWindow(nil, nil, Config{}, func() Widget { return stack(sized(10, 10), dialog) })
	w.start()
	setRunning(&w.frameLoop)
	screen := ggfx.NewImage(16, 16)
	w.draw(screen, 1, false, nil, offloadSink{})
	w.endFrame(false)
	if !w.motionLost || len(w.motion) != 0 {
		t.Fatalf("motion %v, lost %v: want motion no region says", w.motion, w.motionLost)
	}
	skipped := func() int64 { return framestats.Read().Skipped }
	before := skipped()
	w.draw(screen, 1, true, nil, offloadSink{})
	if skipped() != before {
		t.Fatal("the frame after motion that could not be placed was skipped")
	}
}

// A widget that eases its size, as a disclosure opening does, asks while
// it paints for the layout that moves it on. The window runs that layout in
// a frame of its own and paints it whole: the frame would otherwise be
// taken as one nothing changed for, and the widget would stand where it
// was until the next input.
func TestALayoutAskedForWhilePaintingGetsAWholeFrame(t *testing.T) {
	const steps = 4
	grows, laid, painted := easing(steps)
	p := NewWindowProbe(func() Widget { return stack(grows) }, Sz(16, 16))
	defer p.Close()
	frames := p.Run(0, 2*steps+1)
	if *laid != steps || *painted != steps {
		t.Fatalf("laid out %d times and painted the %dth; want %d of each, with no input", *laid, *painted, steps)
	}
	for i, fr := range frames {
		if fr.Painted != FrameWhole {
			t.Fatalf("frame %d was painted %v, want whole: %v", i, fr.Painted, frames)
		}
	}
	if frames[len(frames)-1].Next {
		t.Fatal("the window still asks for frames after the layout settled")
	}
}

// easing is a widget that grows a step taller at each layout until it is
// steps tall, asking for the next layout as it paints, the way a disclosure
// easing open does. It reports the layouts run and the last one painted.
func easing(steps int) (w Widget, laid, painted *int) {
	var env Env
	laid, painted = new(int), new(int)
	return FromFuncs(func(c Constraints, e Env) Size {
		env = e
		*laid++
		return c.Constrain(Sz(10, float64(*laid)))
	}, func(dst *Canvas, r Rect) {
		*painted = *laid
		if *laid < steps {
			Invalidate(env)
		}
	}), laid, painted
}

// A move over a control inside a hovered region paints the region again
// as well as the control: the region is on the hover path. A region around
// them that passes the move is not.
func TestAHoveredRegionAroundIsPaintedAgain(t *testing.T) {
	inner := onPointer(sized(10, 10), func(PointerEvent) bool { return true })
	hovered := onPointer(padded(inner, 5), func(PointerEvent) bool { return true })
	passes := onPointer(padded(hovered, 5), func(PointerEvent) bool { return false })
	var in inputState
	paintFrame(&in, column(passes), Sz(100, 100))
	in.dispatch(frameInput{pos: Pt(12, 12)})
	got, _, _ := in.takeTouched()
	want := []Rect{Rct(Pt(10, 10), Sz(10, 10)), Rct(Pt(5, 5), Sz(20, 20))}
	for _, r := range want {
		if !slices.Contains(got, r) {
			t.Fatalf("touched %v, want %v among them", got, r)
		}
	}
	if slices.Contains(got, Rct(Pt(0, 0), Sz(30, 30))) {
		t.Fatalf("touched %v: the region that passed the move was painted again", got)
	}
}

func TestPartialAbortPreservesRetainedAndSemanticsNotSkipped(t *testing.T) {
	t.Parallel()
	slot := NewSlot[int]("partial-abort")
	openOverlay := false
	var sawInWhole int
	w := newWindow(nil, nil, Config{}, func() Widget {
		return stack(FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }, func(dst *Canvas, r Rect) {
			Now()
			prev, _ := dst.Retained(Anchor{Rect: r}, slot)
			if !dst.fs().partial {
				sawInWhole = prev
			}
			dst.Retain(Anchor{Rect: r}, slot, prev+1)
			if openOverlay && dst.fs().partial {
				dst.Overlay(func(*Canvas) {})
			}
			dst.FillRect(r, color.White)
		}))
	})
	w.start()
	defer w.Close()
	setRunning(&w.frameLoop)
	screen := ggfx.NewImage(100, 100)
	defer screen.Deallocate()

	// Whole frame 1 stores 1.
	w.draw(screen, 1, false, nil, offloadSink{})
	w.endFrame(false)
	// Frame 2: partial aborts because an overlay opens, falling back to whole.
	// Retained value in the fallback whole frame must still be 1 (not 2!).
	openOverlay = true
	w.draw(screen, 1, true, nil, offloadSink{})
	w.endFrame(false)
	if sawInWhole != 1 {
		t.Fatalf("aborted partial corrupted retained keeps: whole frame saw %d, want 1", sawInWhole)
	}
	if w.canvas.fs().partial {
		t.Fatal("f.partial remained true after drawPartial abort")
	}

	// Semantics() and PerformAction() must not be skipped when semOff is true on an idle window.
	btn := &target{size: Sz(20, 20)}
	p := NewWindowProbe(func() Widget {
		return stack(FromFuncs(btn.Layout, func(dst *Canvas, r Rect) {
			dst.HitPointer(r, btn)
			dst.Describe(r, btn)
		}))
	}, Sz(60, 60))
	defer p.Close()
	p.Step(0) // initial frame with semOff=true
	if !p.w.canvas.fs().semOff {
		t.Fatal("expected initial frame to have semOff=true")
	}
	_ = p.w.Semantics()
	fr := p.Step(0)
	if fr.Painted == FrameSkipped {
		t.Fatal("frame after Semantics() was skipped while semOff was true")
	}
	if _, ok := p.w.Semantics().Find(RoleButton, "target"); !ok {
		t.Fatal("Semantics() did not build tree on next frame")
	}

	// PerformAction() while semOff is true builds tree and executes action without skipping.
	btn2 := &target{size: Sz(20, 20)}
	p2 := NewWindowProbe(func() Widget {
		return stack(FromFuncs(btn2.Layout, func(dst *Canvas, r Rect) {
			dst.HitPointer(r, btn2)
			dst.Describe(r, btn2)
		}))
	}, Sz(60, 60))
	defer p2.Close()
	p2.Step(0) // initial frame with semOff=true
	p2.w.PerformAction(NodeID{Role: RoleButton, Rect: Rct(Pt(0, 0), Sz(20, 20))}, SemanticsAction{Kind: ActionPress})
	f1 := p2.Step(0)
	if f1.Painted == FrameSkipped {
		t.Fatal("first frame after PerformAction() with semOff=true was skipped")
	}
	p2.Step(0)
	if len(btn2.taps()) != 1 {
		t.Fatalf("PerformAction() taps = %d, want 1", len(btn2.taps()))
	}

	// wantsFrame sets dirtyCallback even when timeRead() is true.
	w3 := newWindow(nil, nil, Config{}, func() Widget { return sized(10, 10) })
	w3.start()
	defer w3.Close()
	w3.OnFrame(func() {})
	w3.world().frame.animate()
	w3.dirty.Store(0)
	if !w3.wantsFrame(false) {
		t.Fatal("wantsFrame returned false")
	}
	if dirtyReason(w3.dirty.Load())&dirtyCallback == 0 {
		t.Fatal("timeRead() shadowed dirtyCallback in wantsFrame")
	}
}

// makeReactive makes a Reactive that reads src, from a site of its own.
func makeReactive(src Readable[int]) *ComponentWidget {
	return Reactive(func() Widget { reactive.Get(src); return sized(1, 1) })
}

// The layout a Reactive's rebuild asks for is counted where the Reactive
// was made, not in the effect that rebuilds it.
func TestARebuildsLayoutIsAskedForWhereItsReactiveWasMade(t *testing.T) {
	rt := reactive.NewRuntime()
	src := State(0)
	var comp *ComponentWidget
	dispose := rt.Root(func() { comp = makeReactive(src) })
	defer dispose()
	comp.Layout(Tight(Sz(10, 10)), Env{})
	rt.Flush()
	var got uintptr
	reactive.WatchFree(func() { got = freeWriter() })
	defer reactive.WatchFree(nil)
	reactive.Set(src, 1)
	rt.Flush()
	if f, _ := runtime.CallersFrames([]uintptr{got}).Next(); !strings.HasSuffix(f.Function, ".makeReactive") {
		t.Fatalf("asked for by %q, want makeReactive", f.Function)
	}
}

// fadedBox paints a box at half opacity, through a Layer.
type fadedBox struct{}

func (fadedBox) Paint(dst *Canvas, r Rect) {
	dst.Layer(LayerOptions{Fade: .5}, func(l *Canvas) { l.FillRect(r, color.Black) })
}

// A layer image is counted by the widget whose paint made it, while it is
// kept and among all it made, and is let go of with the window's layers.
func TestALayerIsCountedByTheWidgetThatMadeIt(t *testing.T) {
	use := func() (framestats.LayerUse, bool) {
		for _, u := range framestats.ReadLayers() {
			if strings.Contains(u.Site, "fadedBox.Paint") {
				return u, true
			}
		}
		return framestats.LayerUse{}, false
	}
	img := ggfx.NewImage(64, 32)
	defer img.Deallocate()
	c := &Canvas{Image: img, window: true}
	fadedBox{}.Paint(c, Rct(Pt(4, 4), Sz(20, 10)))
	u, ok := use()
	if !ok || u.Images != 1 || u.Bytes <= 0 || u.Made != 1 {
		t.Fatalf("the faded box's layer counted as %+v (found %v)", u, ok)
	}
	c.freeLayers()
	if u, _ = use(); u.Images != 0 || u.Bytes != 0 || u.Made != 1 {
		t.Fatalf("after its layers were freed, %+v kept", u)
	}
}

// A pointer reader can draw beyond its previous bounds on hover. The
// failed partial pass must leave the last committed value for the retry.
func TestPartialSpillRestoresRetainedState(t *testing.T) {
	slot := NewSlot[int]("spill")
	var partial []bool
	var values []int
	p := NewWindowProbe(func() Widget {
		return stack(FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }, func(dst *Canvas, _ Rect) {
			at := Anchor{Rect: Rct(Pt(5, 5), Sz(10, 10))}
			v, _ := dst.Retained(at, slot)
			values = append(values, v)
			partial = append(partial, dst.fs().partial)
			dst.Retain(at, slot, v+1)
			r := at.Rect
			if pt, _ := dst.Pointer(); pt.X > 0 {
				r.Size.W = 180
			}
			dst.FillRect(r, color.White)
		}))
	}, Sz(400, 400))
	defer p.Close()
	p.Step(0)
	p.Move(Pt(8, 8))
	fr := p.Step(0)
	if fr.Painted != FrameWhole || !slices.Equal(partial, []bool{false, true, false}) || !slices.Equal(values, []int{0, 1, 1}) {
		t.Fatalf("frame %v, partial %v, retained %v", fr.Painted, partial, values)
	}
}

// A widget whose subtree drew past damageReach around its Rect is noted
// with all of where it drew, however deep the one that did is, so that a
// frame painted in part beyond its Rect paints it again. One that kept
// within is not, though the size of its bounds, worked out again from their
// edges, rounds.
func TestWhatDrewFarFromItsRectIsNoted(t *testing.T) {
	far := Rct(Pt(300, 40), Sz(20, 20))
	paintOnly := func(paint paintFunc) Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }, paint)
	}
	in := func(child Widget, at Rect) Widget {
		return paintOnly(func(dst *Canvas, _ Rect) { dst.Paint(child, at) })
	}
	outer, inner := Rct(Pt(10, 10), Sz(60, 60)), Rct(Pt(20, 20), Sz(30, 30))
	spans := func(leaf paintFunc) map[Rect]Rect {
		p := NewWindowProbe(func() Widget { return in(in(paintOnly(leaf), inner), outer) }, Sz(400, 100))
		defer p.Close()
		p.Step(0)
		at := map[Rect]Rect{}
		for _, s := range p.w.canvas.fs().transforms {
			at[s.anchor] = s.reach
		}
		return at
	}

	got := spans(func(dst *Canvas, _ Rect) { dst.FillRect(far, color.Black) })
	for _, r := range []Rect{outer, inner} {
		if reach, ok := got[r]; !ok || !holds(reach, far) {
			t.Errorf("%v around what drew at %v reaches %v", r, far, reach)
		}
	}

	got = spans(func(dst *Canvas, _ Rect) {
		defer func() { _ = recover() }()
		dst.Paint(paintOnly(func(dst *Canvas, _ Rect) {
			dst.FillRect(far, color.Black)
			panic("after drawing")
		}), Rct(Pt(22, 22), Sz(5, 5)))
	})
	for _, r := range []Rect{outer, inner} {
		if reach, ok := got[r]; !ok || !holds(reach, far) {
			t.Errorf("%v around what drew at %v and panicked reaches %v", r, far, reach)
		}
	}

	// The far edge of this one less its near one is not quite its width.
	at := Rct(Pt(30.1, 30), Sz(7.7, 10))
	if at.Origin.X+at.Size.W-at.Origin.X == at.Size.W {
		t.Fatalf("%v does not round", at)
	}
	got = spans(func(dst *Canvas, _ Rect) { dst.Paint(paintOnly(func(*Canvas, Rect) {}), at) })
	if len(got) != 0 {
		t.Errorf("widgets that drew within reach of their Rects were noted: %v", got)
	}
}

// A widget that follows the pointer hands what it draws to a child, which
// a frame painted in part cuts to the regions it paints: that cut is no
// clip of the widget's, and what lies past it still spills.
func TestAChildDrawingPastTheRegionsSpills(t *testing.T) {
	p := NewWindowProbe(func() Widget {
		return stack(FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }, func(dst *Canvas, r Rect) {
			at := r
			if pt, _ := dst.Pointer(); pt.X > 0 {
				at.Size.W = 180
			}
			dst.Paint(filled(at.Size.W, at.Size.H, color.White), at)
		}))
	}, Sz(400, 400))
	defer p.Close()
	p.Step(0)
	p.Move(Pt(8, 8))
	if fr := p.Step(0); fr.Painted != FrameWhole {
		t.Fatalf("a frame that cut what the child drew was painted %v within %v, want whole", fr.Painted, fr.Damage)
	}
}

// What a port cuts is no part of what the widget that shows its child
// through it drew: a Scroll is not noted as reaching all of its content,
// scrolled out of view or not. Any other clip may open as it is painted, and
// is noted with what it hides, as is a port past the widget's Rect.
func TestWhatAPortCutsIsNotNoted(t *testing.T) {
	fill := FromFuncs(func(c Constraints, _ Env) Size { return Size{} }, func(dst *Canvas, r Rect) { dst.FillRect(r, color.Black) })
	port := func(c *Canvas, r Rect) *Canvas { return c.InternalPort(r, widgetseal.Token{}) }
	window := Rct(Point{}, Sz(200, 200))
	noted := func(at, clip, child Rect, open func(*Canvas, Rect) *Canvas) (n int) {
		inner := FromFuncs(nil, func(dst *Canvas, _ Rect) { open(dst, clip).Paint(fill, child) })
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				port(dst, window).Paint(inner, at)
			})
		}, Sz(200, 200))
		defer p.Close()
		p.Step(0)
		return len(p.w.canvas.fs().transforms)
	}
	at, past := Rct(Pt(10, 10), Sz(60, 60)), Rct(Pt(10, 10), Sz(60, 80))
	away, long := Rct(Pt(10, 410), Sz(60, 60)), Rct(Pt(10, -300), Sz(60, 900))
	for _, tc := range []struct {
		name     string
		at, clip Rect
		open     func(*Canvas, Rect) *Canvas
		noted    bool
	}{
		{"a port", at, at, port, false},
		{"a port out of view", away, away, port, false},
		{"a port past its widget", at, past, port, true},
		{"a clip", at, at, (*Canvas).Clip, true},
		{"a clip not open yet", at, Rect{}, (*Canvas).Clip, true},
	} {
		if n := noted(tc.at, tc.clip, long, tc.open); (n > 0) != tc.noted {
			t.Errorf("around %s, %d widgets were noted, want some: %v", tc.name, n, tc.noted)
		}
	}
}

func TestForgetReadsClampsEdgeBlurToBounds(t *testing.T) {
	t.Parallel()
	// BUG-7: edge-adjacent blurs record unclipped reads extending past [0,0,W,H];
	// forgetReads must intersect each read with target.Bounds() so partial frames
	// drop replaced/removed edge reads instead of leaking them forever.
	var w Window
	w.canvas.scale = 1
	bounds := image.Rect(0, 0, 100, 100)
	f := w.canvas.fs()
	// Edge blur at top-left: grown by 3*sigma extends to (-15, -15, 35, 35).
	f.reads = append(f.reads,
		image.Rect(-15, -15, 35, 35),
		image.Rect(120, 120, 150, 150), // wholly outside bounds
		image.Rect(60, 60, 90, 90),     // inside bounds, outside damage
	)
	w.forgetReads([]Rect{Rct(Pt(0, 0), Sz(40, 40))}, bounds)
	if len(f.reads) != 1 || f.reads[0] != image.Rect(60, 60, 90, 90) {
		t.Fatalf("f.reads after forgetReads = %v, want only [(60,60)-(90,90)]", f.reads)
	}
}

func TestNotePointerPartialPreservesDistinctWidgetsAtSameRect(t *testing.T) {
	t.Parallel()
	// BUG-8: during partial frames, a parent reading PointerIn at the same rect
	// as a child reading Pointer() must not overwrite the child's entry.
	parent := sized(40, 40)
	child := sized(40, 40)
	rect := Rct(Pt(10, 10), Sz(40, 40))
	var f frameState
	f.logical = Sz(200, 200)
	f.pointerAt = []pointerReader{{
		at:  rect,
		use: pointerUse{any: true},
		w:   child,
	}}
	f.partial = true
	var parentUse pointerUse
	parentUse.within(nil, rect)
	f.notePointer(&paintScope{rect: rect, bounds: rect, skippable: true, pointer: parentUse}, parent)

	if len(f.pointerAt) != 2 {
		t.Fatalf("pointerAt len = %d, want 2 (child + parent preserved separately)", len(f.pointerAt))
	}
	if !f.pointerAt[0].use.any || f.pointerAt[0].w != child {
		t.Fatalf("child pointerUse was overwritten: %+v", f.pointerAt[0])
	}
}

// --- Item 8: Partial paint overlay scratch buffer reuse ---

func TestPartialPaintOverlaysScratchReuseOrderAndHitRegions(t *testing.T) {
	var drawOrder []string
	hit1, hit2 := &target{size: Sz(10, 10)}, &target{size: Sz(10, 10)}
	ov1Rect := Rct(Pt(10, 10), Sz(10, 10))
	ov2Rect := Rct(Pt(30, 10), Sz(10, 10))
	ov1 := func(dst *Canvas) {
		drawOrder = append(drawOrder, "ov1")
		dst.FillRect(ov1Rect, color.RGBA{R: 255, A: 255})
		dst.HitPointer(ov1Rect, hit1)
	}
	ov2 := func(dst *Canvas) {
		drawOrder = append(drawOrder, "ov2")
		dst.FillRect(ov2Rect, color.RGBA{B: 255, A: 255})
		dst.HitPointer(ov2Rect, hit2)
	}

	// Two anchors whose whole-frame order is ov1 then ov2. On a 6-region partial
	// frame, region 0 covers anchor2 and region 1 covers anchor1 so queued sees
	// ov2 before ov1; paintDamage must restore w.shown order (ov1 then ov2).
	anchor1 := Rct(Pt(100, 0), Sz(40, 20))
	anchor2 := Rct(Pt(0, 0), Sz(40, 20))
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
			dst.Paint(FromFuncs(nil, func(c *Canvas, _ Rect) { c.Overlay(ov1) }), anchor1)
			dst.Paint(FromFuncs(nil, func(c *Canvas, _ Rect) { c.Overlay(ov2) }), anchor2)
		})
	}, Sz(400, 200))
	defer p.Close()

	p.Step(0)
	if len(p.w.shown) != 2 {
		t.Fatalf("expected 2 shown overlays after whole frame, got %d", len(p.w.shown))
	}

	// 1-region partial paint covering both anchors and overlays.
	for _, tc := range []struct {
		name   string
		damage []Rect
	}{
		{"one_region", []Rect{Rct(Pt(0, 0), Sz(150, 40))}},
		{"six_regions_reordered", []Rect{
			Rct(Pt(0, 0), Sz(45, 25)),   // paints anchor2 (ov2) + ov1/ov2
			Rct(Pt(100, 0), Sz(45, 25)), // paints anchor1 (ov1)
			Rct(Pt(10, 0), Sz(35, 25)),  // duplicate registration of ov2
			Rct(Pt(110, 0), Sz(35, 25)), // duplicate registration of ov1
			Rct(Pt(220, 0), Sz(20, 20)),
			Rct(Pt(300, 0), Sz(20, 20)),
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := p.w
			setRunning(&w.frameLoop)
			w.aim(p.screen)
			f := w.beginPaint(&w.canvas)
			f.partial, f.regions = true, tc.damage
			drawOrder = drawOrder[:0]
			changed := w.paintDamage(f, tc.damage, color.Black)
			f.partial, f.regions = false, nil
			if changed {
				endPaint(f)
				t.Fatalf("paintDamage unexpectedly requested whole repaint")
			}
			// Verify draw order in every damage region matches whole-frame order (ov1 then ov2).
			wantDraws := 2 * len(tc.damage)
			if len(drawOrder) != wantDraws {
				endPaint(f)
				t.Fatalf("drawOrder len=%d (%v), want %d", len(drawOrder), drawOrder, wantDraws)
			}
			for i := 0; i < len(drawOrder); i += 2 {
				if drawOrder[i] != "ov1" || drawOrder[i+1] != "ov2" {
					endPaint(f)
					t.Fatalf("region %d draw order = [%s %s], want [ov1 ov2]", i/2, drawOrder[i], drawOrder[i+1])
				}
			}
			// Verify scratch and f.overlays are both cleared (len 0, zeroed backing slots)
			// and do NOT alias the same backing array.
			if len(w.overlayScratch) != 0 || cap(w.overlayScratch) < 2 {
				endPaint(f)
				t.Fatalf("overlayScratch len=%d cap=%d, want len=0 cap>=2", len(w.overlayScratch), cap(w.overlayScratch))
			}
			if len(f.overlays) != 0 || cap(f.overlays) < 2 {
				endPaint(f)
				t.Fatalf("f.overlays len=%d cap=%d, want len=0 cap>=2", len(f.overlays), cap(f.overlays))
			}
			scratchFull := w.overlayScratch[:cap(w.overlayScratch)]
			for i, o := range scratchFull {
				if o.fn != nil || o.owner != (SemRef{}) || o.env.w != nil || o.scope != nil || o.by != 0 {
					endPaint(f)
					t.Fatalf("overlayScratch[%d] leaked reference after paintDamage", i)
				}
			}
			fFull := f.overlays[:cap(f.overlays)]
			for i, o := range fFull {
				if o.fn != nil || o.owner != (SemRef{}) || o.env.w != nil || o.scope != nil || o.by != 0 {
					endPaint(f)
					t.Fatalf("f.overlays[%d] leaked reference after paintDamage", i)
				}
			}
			if &scratchFull[0] == &fFull[0] {
				endPaint(f)
				t.Fatal("overlayScratch and f.overlays aliased the same backing array")
			}
			endPaint(f)
		})
	}

	// Hit regions registered by the overlays on the whole frame must still work after partial paints.
	p.Click(Pt(15, 15))
	p.Step(0)
	p.Click(Pt(35, 15))
	p.Step(0)
	if len(hit1.taps()) != 1 || len(hit2.taps()) != 1 {
		t.Fatalf("overlay hit taps = (%d, %d), want (1, 1)", len(hit1.taps()), len(hit2.taps()))
	}
}

func TestPartialPaintOverlaysEarlyReturnAndNestedCleanScratch(t *testing.T) {
	checkCleared := func(t *testing.T, w *Window) {
		t.Helper()
		if len(w.overlayScratch) != 0 {
			t.Fatalf("overlayScratch len = %d, want 0", len(w.overlayScratch))
		}
		for i, o := range w.overlayScratch[:cap(w.overlayScratch)] {
			if o.fn != nil || o.owner != (SemRef{}) || o.env.w != nil || o.scope != nil || o.by != 0 {
				t.Fatalf("overlayScratch[%d] leaked reference", i)
			}
		}
		f := w.canvas.fs()
		if len(f.overlays) != 0 {
			t.Fatalf("f.overlays len = %d, want 0", len(f.overlays))
		}
		for i, o := range f.overlays[:cap(f.overlays)] {
			if o.fn != nil || o.owner != (SemRef{}) || o.env.w != nil || o.scope != nil || o.by != 0 {
				t.Fatalf("f.overlays[%d] leaked reference", i)
			}
		}
	}

	t.Run("nested_overlay_falls_back_whole_without_aliasing", func(t *testing.T) {
		queueNested := false
		var order []string
		nestedHit := &target{size: Sz(10, 10)}
		nestedRect := Rct(Pt(50, 10), Sz(10, 10))
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				dst.Overlay(func(c *Canvas) {
					order = append(order, "outer")
					c.FillRect(Rct(Pt(10, 10), Sz(10, 10)), color.White)
					if queueNested {
						c.Overlay(func(nc *Canvas) {
							order = append(order, "nested")
							nc.FillRect(nestedRect, color.RGBA{G: 255, A: 255})
							nc.HitPointer(nestedRect, nestedHit)
						})
					}
				})
			})
		}, Sz(200, 100))
		defer p.Close()

		p.Step(0)
		// Trigger partial paint while outer overlay queues a nested overlay.
		queueNested = true
		order = order[:0]
		p.w.RepaintRect(Rct(Pt(0, 0), Sz(30, 30)))
		fr := p.Step(0)
		if fr.Painted != FrameWhole {
			t.Fatalf("expected FrameWhole when nested overlay opens, got %v", fr.Painted)
		}
		checkCleared(t, p.w)
		// The final whole pass must have painted outer then nested.
		if len(order) < 2 || order[len(order)-2] != "outer" || order[len(order)-1] != "nested" {
			t.Fatalf("unexpected draw order: %v", order)
		}
		p.Click(Pt(55, 15))
		p.Step(0)
		if len(nestedHit.taps()) != 1 {
			t.Fatalf("nested overlay hit taps = %d, want 1", len(nestedHit.taps()))
		}
	})

	t.Run("new_overlay_and_closed_overlay_and_duplicate_call", func(t *testing.T) {
		mode := "steady"
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(dst *Canvas, _ Rect) {
				switch mode {
				case "steady":
					dst.Overlay(func(c *Canvas) { c.FillRect(Rct(Pt(10, 10), Sz(10, 10)), color.White) })
				case "open_new":
					dst.Overlay(func(c *Canvas) { c.FillRect(Rct(Pt(10, 10), Sz(10, 10)), color.White) })
					dst.Overlay(func(c *Canvas) { c.FillRect(Rct(Pt(30, 10), Sz(10, 10)), color.White) })
				case "close":
					// No overlay queued -> closes previously shown overlay.
				case "dup_same_site":
					for range 2 {
						dst.Overlay(func(c *Canvas) { c.FillRect(Rct(Pt(10, 10), Sz(10, 10)), color.White) })
					}
				}
			})
		}, Sz(200, 100))
		defer p.Close()

		p.Step(0)
		for _, nextMode := range []string{"open_new", "close", "dup_same_site"} {
			mode = "steady"
			p.w.Repaint()
			p.Step(0)

			mode = nextMode
			p.w.RepaintRect(Rct(Pt(0, 0), Sz(50, 50)))
			fr := p.Step(0)
			if fr.Painted != FrameWhole {
				t.Fatalf("mode %q: got %v, want FrameWhole", nextMode, fr.Painted)
			}
			checkCleared(t, p.w)
		}
	})
}

// --- Item 9: Physical rect conversion reuse in withReads & forgetReads ---

func TestWithReadsAndForgetReadsParityAndEdgeCases(t *testing.T) {
	refWithReads := func(w *Window, now []Rect, window Rect) []Rect {
		reads := w.canvas.fs().reads
		if len(reads) == 0 {
			return now
		}
		bounds := image.Rectangle{Max: w.motionSize}
		for range len(reads) {
			var more []Rect
			for _, read := range reads {
				if slices.ContainsFunc(now, func(r Rect) bool { return cuts(w.canvas.physical(r), read, bounds) }) {
					more = append(more, w.canvas.logicalOf(read).Grow(motionSlack))
				}
			}
			if len(more) == 0 {
				return now
			}
			merged := append(append([]Rect(nil), more...), now...)
			now = w.withOverlays(shape.MergeRegions(merged, window, 0, mostMotionRegions), window)
		}
		return now
	}

	refForgetReads := func(w *Window, reads []image.Rectangle, damage []Rect, bounds image.Rectangle) []image.Rectangle {
		out := slices.Clone(reads)
		return slices.DeleteFunc(out, func(read image.Rectangle) bool {
			clamped := read.Intersect(bounds)
			if clamped.Empty() {
				return true
			}
			return slices.ContainsFunc(damage, func(r Rect) bool { return clamped.In(w.canvas.physical(r)) })
		})
	}

	for _, scale := range []float64{1.0, 1.25, 1.5, 1.75, 2.0} {
		t.Run(fmt.Sprintf("scale=%.2f", scale), func(t *testing.T) {
			window := Rct(Pt(0, 0), Sz(400, 300))
			physBounds := image.Rect(0, 0, int(400*scale), int(300*scale))

			// Mix of edge-clipped reads, chained overlapping blurs, off-screen read,
			// and an overlay that bridges to another blur read.
			baseReads := []image.Rectangle{
				image.Rect(-15, -15, 45, 45),                                 // top-left screen edge
				image.Rect(35, 10, 105, 70),                                  // chained with edge blur
				image.Rect(95, 10, 165, 70),                                  // chained 2nd hop
				image.Rect(physBounds.Max.X-30, 20, physBounds.Max.X+25, 90), // right screen edge
				image.Rect(physBounds.Max.X+40, 10, physBounds.Max.X+80, 40), // wholly outside bounds
				image.Rect(220, 180, 300, 240),                               // reached via overlay
				image.Rect(10, 250, 70, 290),                                 // untouched
			}
			shown := []shownOverlay{
				{
					anchor: Rct(Pt(80, 20), Sz(20, 20)),
					drawn:  Rct(Pt(150, 120), Sz(40, 40)),
				},
			}

			// Test normal (<=6) and overflow (>mostMotionRegions) region counts.
			regionSets := [][]Rect{
				{},
				{Rct(Pt(5, 5), Sz(10, 10))},
				{Rct(Pt(5, 5), Sz(10, 10)), Rct(Pt(380, 25), Sz(15, 20))},
				{
					Rct(Pt(0, 0), Sz(12, 12)),
					Rct(Pt(50, 0), Sz(10, 10)),
					Rct(Pt(100, 0), Sz(10, 10)),
					Rct(Pt(150, 0), Sz(10, 10)),
					Rct(Pt(200, 0), Sz(10, 10)),
					Rct(Pt(250, 0), Sz(10, 10)),
					Rct(Pt(300, 0), Sz(10, 10)),
					Rct(Pt(350, 0), Sz(10, 10)),
				},
			}

			for idx, now := range regionSets {
				var wOpt, wRef Window
				wOpt.canvas.scale, wRef.canvas.scale = scale, scale
				wOpt.motionSize, wRef.motionSize = physBounds.Max, physBounds.Max
				wOpt.shown, wRef.shown = shown, shown
				wOpt.canvas.fs().reads = slices.Clone(baseReads)
				wRef.canvas.fs().reads = slices.Clone(baseReads)

				got := wOpt.withReads(slices.Clone(now), window)
				want := refWithReads(&wRef, slices.Clone(now), window)
				if !slices.Equal(got, want) {
					t.Fatalf("case %d withReads mismatch:\n got: %v\nwant: %v", idx, got, want)
				}

				// Compare forgetReads with both the expanded damage and the original now (>6 case).
				for _, dmg := range [][]Rect{got, now} {
					wOpt.canvas.fs().reads = slices.Clone(baseReads)
					wOpt.forgetReads(dmg, physBounds)
					wantReads := refForgetReads(&wRef, baseReads, dmg, physBounds)
					if !slices.Equal(wOpt.canvas.fs().reads, wantReads) {
						t.Fatalf("case %d forgetReads mismatch:\n got: %v\nwant: %v", idx, wOpt.canvas.fs().reads, wantReads)
					}
				}
			}
		})
	}

	// Zero-reads fast path returns exact input slice with 0 allocations.
	t.Run("no_blur_zero_allocs", func(t *testing.T) {
		var w Window
		w.canvas.scale = 1.5
		w.motionSize = image.Pt(600, 450)
		now := []Rect{Rct(Pt(10, 10), Sz(20, 20))}
		window := Rct(Pt(0, 0), Sz(400, 300))
		if allocs := testing.AllocsPerRun(100, func() {
			got := w.withReads(now, window)
			if len(got) != 1 || got[0] != now[0] {
				t.Fatalf("unexpected withReads result: %v", got)
			}
			w.forgetReads(now, image.Rect(0, 0, 600, 450))
		}); allocs != 0 {
			t.Fatalf("no-blur path allocated %v allocs/op, want 0", allocs)
		}
	})
}
