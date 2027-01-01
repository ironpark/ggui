package widget

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// tall is a 100x300 probe: three 100-high boxes with the middle one tappable.
func tall(taps *int, painted *[3]ggui.Rect) ggui.Widget {
	return Column(
		probe(100, 100, &painted[0]),
		Tap(probe(100, 100, &painted[1]), func(ggui.UI) { *taps++ }),
		probe(100, 100, &painted[2]),
	)
}

func TestScrollGivesChildUnboundedHeightAndFillsViewport(t *testing.T) {
	t.Parallel()
	var painted [3]ggui.Rect
	s := Scroll(tall(nil, &painted))
	got := s.Layout(ggui.Loose(ggui.Sz(100, 120)), ggui.Env{})
	if got != (ggui.Size{W: 100, H: 120}) {
		t.Fatalf("Layout() = %+v, want the viewport {100 120}", got)
	}
	if s.childSize.H != 300 {
		t.Fatalf("child laid out %v high, want 300 unclipped", s.childSize.H)
	}
}

func TestScrollWheelMovesAndClamps(t *testing.T) {
	t.Parallel()
	var painted [3]ggui.Rect
	s := Scroll(tall(nil, &painted)).Speed(10)
	p := ggui.NewProbe(s, ggui.Sz(100, 120))
	defer p.Close()
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -5)) // wheel down: content moves up
	p.Frame()
	if painted[0].Origin.Y != -50 {
		t.Fatalf("first child at y=%v after scrolling 50, want -50", painted[0].Origin.Y)
	}
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -100))
	p.Frame()
	if painted[0].Origin.Y != -180 {
		t.Fatalf("first child at y=%v, want clamped to -(300-120) = -180", painted[0].Origin.Y)
	}
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, 100))
	p.Frame()
	if s.position() != 0 {
		t.Fatalf("offset = %v after scrolling back past the top, want 0", s.position())
	}
}

func TestScrollClipsHitRegions(t *testing.T) {
	t.Parallel()
	taps := 0
	var painted [3]ggui.Rect
	s := Scroll(tall(&taps, &painted)).Speed(10)
	p := ggui.NewProbe(s, ggui.Sz(100, 120))
	defer p.Close()
	p.Click(ggui.Pt(50, 150)) // the tappable box starts at y=100 but the viewport ends at 120
	if taps != 0 {
		t.Fatalf("taps = %d on a point outside the viewport, want 0", taps)
	}
	p.Click(ggui.Pt(50, 110)) // the visible sliver of it
	if taps != 1 {
		t.Fatalf("taps = %d on the visible part, want 1", taps)
	}
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -10)) // scroll by 100
	p.Click(ggui.Pt(50, 50))                   // now the tappable box fills the viewport top
	if taps != 2 {
		t.Fatalf("taps = %d after scrolling the box into view, want 2", taps)
	}
}

func TestScrollOffsetBinding(t *testing.T) {
	t.Parallel()
	var painted [3]ggui.Rect
	pos := ggui.State(0.0)
	s := Scroll(tall(nil, &painted)).BindOffset(pos)
	reactive.Set(pos, 1000)
	size := s.Layout(ggui.Loose(ggui.Sz(100, 120)), ggui.Env{})
	if reactive.Peek(pos) != 180 {
		t.Fatalf("bound offset = %v after layout, want clamped 180", reactive.Peek(pos))
	}
	s.Paint(nil, ggui.Rct(ggui.Pt(0, 0), size))
	if painted[2].Origin.Y != 20 {
		t.Fatalf("last child at y=%v, want 20", painted[2].Origin.Y)
	}
}

func TestScrollDoesNotConsumeWheelWithNothingToScroll(t *testing.T) {
	t.Parallel()
	var got ggui.Point
	s := Pointer(Scroll(EmptyBox().Size(10, 10))).OnScroll(func(d ggui.Point) { got = d })
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.Scroll(ggui.Pt(5, 5), ggui.Pt(0, -1))
	if got != (ggui.Point{X: 0, Y: -1}) {
		t.Fatalf("wheel did not fall through a scroll with no overflow: got %v", got)
	}
}

func TestFillingWidgetsFallBackToContentWhenUnbounded(t *testing.T) {
	t.Parallel()
	unb := ggui.Constraints{MaxW: 100, MaxH: ggui.Unbounded}
	cases := map[string]ggui.Widget{
		"align":   Align(EmptyBox().Size(10, 10)),
		"stack":   Stack(EmptyBox().Size(10, 10)).Expand(),
		"justify": Column(EmptyBox().Size(10, 10)).Justify(JustifyCenter),
		"stretch": Row(EmptyBox().Size(10, 10)).Align(AlignStretch),
		"flex":    Column(Expanded(EmptyBox().Size(10, 10))),
	}
	for name, w := range cases {
		got := ggui.MeasureWidget(w, unb, ggui.Env{})
		if got.H != 10 {
			t.Fatalf("%s: height %v under an unbounded axis, want the content's 10", name, got.H)
		}
	}
}

func TestScrollBarFollowsEnvironmentAndPreservesOverrides(t *testing.T) {
	t.Parallel()
	s := Scroll(EmptyBox().Size(100, 300))
	for _, style := range []ggui.ScrollStyle{{Color: color.Black}, {Color: color.White}} {
		s.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{}.With(ggui.ScrollStyleKey, style))
		if s.bar != style.Color {
			t.Fatal("default scrollbar did not follow environment")
		}
	}
	s.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{})
	r, g, b, a := s.bar.RGBA()
	// Premultiplied channels plus white behind alpha must not become white.
	if r+65535-a == 65535 && g+65535-a == 65535 && b+65535-a == 65535 {
		t.Fatal("scrollbar disappears on white")
	}
	red := color.RGBA{0xff, 0, 0, 0xff}
	s.Bar(red)
	s.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{}.With(ggui.ScrollStyleKey, ggui.ScrollStyle{Color: color.White}))
	if s.bar != red {
		t.Fatal("environment replaced explicit scrollbar color")
	}
	s.Bar(nil)
	s.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{})
	if s.bar != nil {
		t.Fatal("environment made a hidden scrollbar visible")
	}
}

func TestScrollThumbDrag(t *testing.T) {
	t.Parallel()
	for _, horizontal := range []bool{false, true} {
		offset := ggui.State(0.0)
		taps := 0
		content := ggui.Sz(100, 500)
		if horizontal {
			content = ggui.Sz(500, 100)
		}
		s := Scroll(Tap(EmptyBox().Size(content.W, content.H), func(ggui.UI) { taps++ })).BindOffset(offset)
		if horizontal {
			s.Horizontal()
		}
		p := ggui.NewProbe(s, ggui.Sz(100, 100))
		p.Frame()
		grab := s.thumbHit.Origin.Add(ggui.Pt(s.thumbHit.Size.W/2, s.thumbHit.Size.H/2))
		p.Press(grab)
		if !s.dragging || !s.CaptureTouchDrag() {
			t.Fatal("thumb did not capture press")
		}
		delta := ggui.Pt(0, 40)
		if horizontal {
			delta = ggui.Pt(40, 0)
		}
		p.Move(grab.Add(delta))
		if got := reactive.Peek(offset); got != 200 {
			t.Fatalf("horizontal=%v offset=%v, want 200", horizontal, got)
		}
		p.Move(ggui.Pt(1000, 1000))
		if got := reactive.Peek(offset); got != 400 {
			t.Fatalf("drag outside should clamp to end, got %v", got)
		}
		p.Release(ggui.Pt(1000, 1000))
		if s.dragging || taps != 0 {
			t.Fatalf("dragging=%v content taps=%d", s.dragging, taps)
		}
		p.Move(ggui.Pt(0, 0))
		if reactive.Peek(offset) != 400 {
			t.Fatal("scroll moved after release")
		}
		p.Close()
	}
}

func TestScrollHiddenAndTinyThumb(t *testing.T) {
	t.Parallel()
	s := Scroll(EmptyBox().Size(100, 500)).Bar(nil)
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if s.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerDown, Button: ggui.MouseButtonLeft, Pos: ggui.Pt(98, 5)}) {
		t.Fatal("hidden scrollbar intercepted press")
	}
	s.Bar((ggui.Env{}).ScrollStyle().Color)
	p.Resize(ggui.Sz(100, 8))
	p.Frame()
	if s.thumbLength() > 8 {
		t.Fatal("thumb extends beyond tiny viewport")
	}
}

func TestScrollThumbHoverAndDragFeedback(t *testing.T) {
	t.Parallel()
	s := Scroll(EmptyBox().Size(100, 500))
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	at := s.thumbHit.Origin.Add(ggui.Pt(5, 5))
	p.Move(at)
	if !s.thumbHovered {
		t.Fatal("thumb hover not activated")
	}
	p.Press(at)
	p.Move(ggui.Pt(200, 200))
	if !s.thumbHovered || !s.dragging || p.Cursor() != ggui.CursorShapePointer {
		t.Fatal("thumb capture should freeze hover and cursor until release")
	}
	p.Release(ggui.Pt(200, 200))
	if s.thumbHovered || s.dragging {
		t.Fatal("feedback remains after release outside")
	}
}

// FollowEnd keeps a growing log at its end until the user scrolls back,
// and follows again once they scroll to the end, across rebuilds and with
// a bound offset alike.
func TestScrollFollowEnd(t *testing.T) {
	t.Parallel()
	for _, bound := range []bool{false, true} {
		lines, rebuild := ggui.State(10), ggui.State(0)
		pos := ggui.State(0.0)
		var s *ScrollWidget // the one built last
		p := ggui.ProbeBuilder(func() ggui.Widget {
			reactive.Get(rebuild)
			s = Scroll(ggui.Reactive(func() ggui.Widget { return EmptyBox().Size(50, float64(reactive.Get(lines)*20)) })).FollowEnd()
			if bound {
				s.BindOffset(pos)
			}
			return s
		}, ggui.Sz(50, 100))
		offset := func() float64 { return reactive.Untrack(s.position) }
		step := func(what string, want float64) {
			t.Helper()
			p.Frame()
			if got := offset(); got != want {
				t.Fatalf("bound=%v, %s: offset %v, want %v", bound, what, got, want)
			}
		}
		step("opened", 100)
		reactive.Set(lines, 15)
		step("grew at the end", 200)
		p.Scroll(ggui.Pt(10, 10), ggui.Pt(0, 2)) // back 40
		step("scrolled back", 160)
		reactive.Set(lines, 20)
		step("grew while scrolled back", 160)
		reactive.Set(rebuild, 1)
		step("rebuilt while scrolled back", 160)
		p.Scroll(ggui.Pt(10, 10), ggui.Pt(0, -100))
		step("scrolled to the end", 300)
		reactive.Set(lines, 25)
		step("grew after returning", 400)
		reactive.Set(rebuild, 2)
		reactive.Set(lines, 30)
		step("rebuilt and grew at the end", 500)
		p.Close()
	}
}

// A scroll rebuilt with its content, as a View showing a growing log
// rebuilds it every line, keeps following or not as the old one did: the
// new one is laid out before it adopts the old one's state.
func TestScrollFollowEndAcrossContentRebuilds(t *testing.T) {
	t.Parallel()
	for _, bound := range []bool{false, true} {
		lines := ggui.State(10)
		pos := ggui.State(0.0)
		var current *ScrollWidget
		p := ggui.ProbeBuilder(func() ggui.Widget {
			return Column(Text("header"), ggui.View(lines, func(n int) ggui.Widget {
				current = Scroll(EmptyBox().Size(50, float64(n*20))).FollowEnd()
				if bound {
					current.BindOffset(pos)
				}
				return Box(current).Height(100)
			}))
		}, ggui.Sz(50, 200))
		offset := func() float64 { return reactive.Untrack(current.position) }
		step := func(what string, want float64) {
			t.Helper()
			p.Frame()
			p.Frame()
			if got := offset(); got != want {
				t.Fatalf("bound=%v, %s: offset %v, want %v", bound, what, got, want)
			}
		}
		step("opened", 100)
		reactive.Set(lines, 15)
		step("grew at the end", 200)
		p.Scroll(ggui.Pt(10, 50), ggui.Pt(0, 2))
		step("scrolled back", 160)
		reactive.Set(lines, 20)
		step("grew while scrolled back", 160)
		p.Scroll(ggui.Pt(10, 50), ggui.Pt(0, -100))
		step("scrolled to the end", 300)
		reactive.Set(lines, 25)
		step("grew after returning", 400)
		p.Close()
	}
}

// rows is a column of n probes h high whose painted rects land in got.
func rows(n int, h float64, got []ggui.Rect) ggui.Widget {
	children := make([]ggui.Widget, n)
	for i := range children {
		children[i] = probe(100, h, &got[i])
	}
	return Column(children...)
}

func TestStickyPinsItsHeaderUntilTheNextSectionPushesItOut(t *testing.T) {
	t.Parallel()
	var headA, bodyA, headB, bodyB ggui.Rect
	a := Sticky(probe(100, 20, &headA), probe(100, 100, &bodyA))
	b := Sticky(probe(100, 20, &headB), probe(100, 100, &bodyB))
	offset := ggui.State(0.0)
	p := ggui.NewProbe(Scroll(Column(a, b)).BindOffset(offset), ggui.Sz(100, 60))
	defer p.Close()
	p.Frame()
	if headA.Origin.Y != 0 || bodyA.Origin.Y != 20 || headA.Size.W != 100 || a.Pinned() {
		t.Fatalf("at the top: header %v body %v pinned %v; want the header in its place", headA, bodyA, a.Pinned())
	}
	reactive.Set(offset, 50)
	p.Frame()
	if headA.Origin.Y != 0 || bodyA.Origin.Y != -30 || !a.Pinned() {
		t.Fatalf("scrolled 50: header %v body %v pinned %v; want the header pinned at the top", headA, bodyA, a.Pinned())
	}
	reactive.Set(offset, 110)
	p.Frame()
	// Section A spans 0..120, so its header can go no lower than 100.
	if headA.Origin.Y != -10 || headB.Origin.Y != 10 || b.Pinned() {
		t.Fatalf("scrolled 110: header A %v, B %v; want A pushed up to -10 by B at 10", headA, headB)
	}
	reactive.Set(offset, 150)
	p.Frame()
	if headB.Origin.Y != 0 || !b.Pinned() {
		t.Fatalf("scrolled 150: header B %v; want it pinned", headB)
	}
}

func TestStickyOutsideAScrollIsAHeaderAboveItsBody(t *testing.T) {
	t.Parallel()
	var head, body ggui.Rect
	p := ggui.NewProbe(Sticky(probe(50, 20, &head), probe(80, 30, &body)), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if head.Origin.Y != 0 || body.Origin.Y != 20 || head.Size.W != 100 {
		t.Fatalf("header %v, body %v; want the header stretched above the body", head, body)
	}
}

func TestEachStickyHeadersPinInPlainAndVirtualLists(t *testing.T) {
	t.Parallel()
	for _, virtual := range []bool{false, true} {
		n := 100
		list := make([]int, n)
		for i := range list {
			list[i] = i
		}
		items := ggui.State(list)
		painted := map[int]ggui.Rect{}
		each := EachKeyed(items, func(v int) int { return v }, func(_ ggui.Build, v int, _ ggui.Source[int]) ggui.Widget {
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
				func(_ *ggui.Canvas, r ggui.Rect) { painted[v] = r },
			)
		}).StickyHeaders(func(v int) bool { return v%10 == 0 })
		if virtual {
			each.setItemExtent(20)
		}
		offset := ggui.State(250.0)
		p := ggui.NewProbe(Scroll(each).BindOffset(offset), ggui.Sz(100, 60))
		p.Frame()
		if r := painted[10]; r.Origin.Y != 0 {
			t.Fatalf("virtual %v at 250: header 10 at %v, want pinned at 0", virtual, r)
		}
		clear(painted)
		reactive.Set(offset, 390)
		p.Frame()
		if painted[10].Origin.Y != -10 || painted[20].Origin.Y != 10 {
			t.Fatalf("virtual %v at 390: header 10 at %v, 20 at %v; want 10 pushed to -10", virtual, painted[10], painted[20])
		}
		p.Close()
	}
}

func TestScrollControllerAnimatesJumpsAndAddsUp(t *testing.T) {
	t.Parallel()
	got := make([]ggui.Rect, 20)
	var sc ScrollController
	p := ggui.NewProbe(Scroll(rows(20, 50, got)).Controller(&sc), ggui.Sz(100, 100))
	defer p.Close()
	sc.JumpTo(200) // before the first layout: kept until then
	p.Frame()
	if sc.Offset() != 200 || got[4].Origin.Y != 0 || sc.MaxOffset() != 900 {
		t.Fatalf("JumpTo before layout: offset %v, row 4 at %v, max %v", sc.Offset(), got[4], sc.MaxOffset())
	}
	sc.ScrollTo(600)
	p.Frame()
	p.Advance(100 * time.Millisecond)
	if mid := sc.Offset(); mid <= 200 || mid >= 600 || !sc.Animating() {
		t.Fatalf("ScrollTo midway: offset %v animating %v; want between 200 and 600", mid, sc.Animating())
	}
	p.Advance(time.Second)
	p.Frame()
	if sc.Offset() != 600 || sc.Animating() || got[12].Origin.Y != 0 {
		t.Fatalf("ScrollTo done: offset %v, row 12 at %v", sc.Offset(), got[12])
	}
	sc.ScrollBy(100)
	sc.ScrollBy(100)
	p.Advance(time.Second)
	p.Frame()
	if sc.Offset() != 800 {
		t.Fatalf("two ScrollBy(100) from 600 reached %v, want 800", sc.Offset())
	}
	sc.ScrollTo(math.Inf(1))
	p.Advance(time.Second)
	p.Frame()
	if sc.Offset() != 900 {
		t.Fatalf("ScrollTo(+Inf) reached %v, want the end, 900", sc.Offset())
	}
	sc.ScrollTo(0)
	p.Frame()
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -1)) // the wheel takes over
	if sc.Animating() {
		t.Fatal("wheel input left the controller's animation running")
	}
}

func TestScrollControllerUnderReducedMotionJumps(t *testing.T) {
	t.Parallel()
	got := make([]ggui.Rect, 20)
	var sc ScrollController
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, Scroll(rows(20, 50, got)).Controller(&sc)), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	sc.ScrollTo(300)
	p.Frame()
	if sc.Offset() != 300 || sc.Animating() {
		t.Fatalf("reduced motion: offset %v animating %v; want a jump to 300", sc.Offset(), sc.Animating())
	}
}

func TestScrollControllerScrollsToAKeyedRow(t *testing.T) {
	t.Parallel()
	for _, virtual := range []bool{false, true} {
		list := make([]int, 1000)
		for i := range list {
			list[i] = i * 7
		}
		var listWidget ggui.Widget
		if virtual {
			listWidget = VirtualList(ggui.State(list), func(v int) int { return v }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget { return EmptyBox().Size(100, 20) }).ItemExtent(20)
		} else {
			listWidget = EachKeyed(ggui.State(list), func(v int) int { return v }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget { return EmptyBox().Size(100, 20) })
		}
		var head ggui.Rect
		var sc ScrollController
		p := ggui.NewProbe(Scroll(Column(probe(100, 50, &head), listWidget)).Controller(&sc), ggui.Sz(100, 100))
		p.Frame()
		sc.ScrollToKey(70) // the eleventh row, at 50 + 10*20
		p.Frame()
		p.Advance(time.Second)
		p.Frame()
		if sc.Offset() != 250 {
			t.Fatalf("virtual %v: ScrollToKey(70) reached %v, want 250", virtual, sc.Offset())
		}
		sc.JumpToKey(7 * 999)
		p.Frame()
		p.Frame()
		if sc.Offset() != sc.MaxOffset() || sc.MaxOffset() != 50+20000-100 {
			t.Fatalf("virtual %v: JumpToKey(last) reached %v, max %v", virtual, sc.Offset(), sc.MaxOffset())
		}
		sc.ScrollToKey("not a key")
		p.Frame()
		if sc.Offset() != sc.MaxOffset() {
			t.Fatal("a key of another type moved the scroll")
		}
		p.Close()
	}
}

func TestScrollBounceFollowsPastTheEndAndSpringsBack(t *testing.T) {
	t.Parallel()
	var painted [3]ggui.Rect
	s := Scroll(tall(nil, &painted)).Speed(1).Overscroll(OverscrollBounce)
	p := ggui.NewProbe(s, ggui.Sz(100, 120))
	defer p.Close()
	p.Frame()
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, 40)) // pull down at the top
	p.Frame()
	if s.position() != 0 || painted[0].Origin.Y <= 0 || painted[0].Origin.Y >= 40 {
		t.Fatalf("pulled 40 at the top: offset %v, first row at %v; want it to follow, resisted", s.position(), painted[0])
	}
	p.Advance(200 * time.Millisecond)
	p.Advance(time.Second)
	p.Frame()
	if painted[0].Origin.Y != 0 || s.phys.over != 0 {
		t.Fatalf("after the pause: first row at %v, over %v; want it sprung back", painted[0], s.phys.over)
	}
	// A fling into the end stops once it has bounced far enough.
	stopped := false
	for range 50 {
		if !s.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: ggui.Pt(0, -60), ScrollPixels: true, ScrollMomentum: true}) {
			stopped = true
			break
		}
	}
	if !stopped || s.position() != s.maxOffset() || s.phys.over >= 0 {
		t.Fatalf("fling past the end: stopped %v, offset %v, over %v", stopped, s.position(), s.phys.over)
	}
}

func TestScrollClampsByDefaultAndStretchKeepsContentInPlace(t *testing.T) {
	t.Parallel()
	var painted [3]ggui.Rect
	s := Scroll(tall(nil, &painted)).Speed(1)
	p := ggui.NewProbe(s, ggui.Sz(100, 120))
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, 40))
	p.Frame()
	if s.phys.over != 0 || painted[0].Origin.Y != 0 {
		t.Fatalf("default scroll overscrolled: over %v, row at %v", s.phys.over, painted[0])
	}
	p.Close()

	s = Scroll(tall(nil, &painted)).Speed(1).Overscroll(OverscrollStretch)
	p = ggui.NewProbe(s, ggui.Sz(100, 120))
	defer p.Close()
	p.Frame()
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, 40))
	p.Frame()
	if s.phys.over <= 0 || painted[0].Origin.Y != 0 {
		t.Fatalf("stretch: over %v, row at %v; want the pull recorded and the content in place", s.phys.over, painted[0])
	}
}

func TestScrollSnapSettlesOnTheNearestStop(t *testing.T) {
	t.Parallel()
	got := make([]ggui.Rect, 10)
	s := Scroll(rows(10, 50, got)).Speed(1).Snap(50)
	p := ggui.NewProbe(s, ggui.Sz(100, 120))
	defer p.Close()
	p.Frame()
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -70))
	if s.position() != 70 {
		t.Fatalf("offset %v before settling, want 70", s.position())
	}
	p.Advance(50 * time.Millisecond)
	if s.position() != 70 {
		t.Fatalf("snapped to %v before the input paused", s.position())
	}
	p.Advance(100 * time.Millisecond)
	p.Advance(time.Second)
	p.Frame()
	if s.position() != 50 {
		t.Fatalf("settled at %v, want 50", s.position())
	}
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -1000))
	p.Advance(time.Second)
	p.Advance(time.Second)
	if s.position() != 380 {
		t.Fatalf("at the end settled at %v, want the end, 380", s.position())
	}
}

func TestScrollPagingTurnsAPageInTheGesturesDirection(t *testing.T) {
	t.Parallel()
	got := make([]ggui.Rect, 10)
	s := Scroll(rows(10, 50, got)).Speed(1).Paging()
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	settle := func() {
		p.Advance(200 * time.Millisecond)
		p.Advance(time.Second)
		p.Frame()
	}
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -10))
	settle()
	if s.position() != 0 {
		t.Fatalf("a short gesture settled at %v, want back at 0", s.position())
	}
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, -30))
	settle()
	if s.position() != 100 {
		t.Fatalf("a longer gesture settled at %v, want the next page, 100", s.position())
	}
	p.Scroll(ggui.Pt(50, 50), ggui.Pt(0, 25))
	settle()
	if s.position() != 0 {
		t.Fatalf("back by a quarter page settled at %v, want the previous page, 0", s.position())
	}
}

func TestScrollControllerRequestSurvivesARebuiltScroll(t *testing.T) {
	t.Parallel()
	got := make([]ggui.Rect, 20)
	var sc ScrollController
	tick := ggui.State(0)
	p := ggui.NewProbe(ggui.Reactive(func() ggui.Widget {
		_ = reactive.Get(tick)
		return Scroll(rows(20, 50, got)).Controller(&sc)
	}), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	sc.JumpTo(500)
	p.Frame()
	// The rebuilt scroll is laid out before it adopts the one it replaces;
	// a request made in between must not be overwritten by the adoption.
	reactive.Set(tick, 1)
	p.Flush()
	sc.JumpTo(100)
	p.Frame()
	p.Frame()
	if sc.Offset() != 100 || got[2].Origin.Y != 0 {
		t.Fatalf("JumpTo across a rebuild: offset %v, row 2 at %v; want 100", sc.Offset(), got[2])
	}
}

func TestRevealTakesOverFromAnEasedScroll(t *testing.T) {
	t.Parallel()
	reveal := -1
	children := make([]ggui.Widget, 20)
	for i := range children {
		children[i] = &revealer{i: i, want: &reveal}
	}
	var sc ScrollController
	p := ggui.NewProbe(Scroll(Column(children...)).Controller(&sc), ggui.Sz(50, 100))
	defer p.Close()
	p.Frame()
	sc.ScrollTo(900)
	p.Advance(50 * time.Millisecond)
	reveal = 0
	p.Frame()
	reveal = -1
	p.Advance(time.Second)
	p.Frame()
	if sc.Animating() || sc.Offset() != 0 {
		t.Fatalf("after revealing row 0 mid-scroll: offset %v animating %v; want the reveal to win", sc.Offset(), sc.Animating())
	}
}

// wheeled is a window of a scroll, the left half of it, over content 2000
// tall, with config to configure the scroll, and its controller.
func wheeled(config func(*ScrollWidget)) (*ggui.WindowProbe, *ScrollController) {
	sc := &ScrollController{}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		s := Scroll(EmptyBox().Size(100, 2000)).Controller(sc)
		if config != nil {
			config(s)
		}
		return Row(Box(s).Size(100, 100), EmptyBox().Size(100, 100))
	}, ggui.Sz(200, 100))
	p.Run(frameTime, 10)
	return p, sc
}

// offsets runs p's frames until the window rests and returns the scroll's
// offset after each.
func offsets(t *testing.T, p *ggui.WindowProbe, sc *ScrollController) (at []float64) {
	t.Helper()
	for range 60 {
		fr := p.Step(frameTime)
		at = append(at, sc.Offset())
		if !fr.Next {
			return at
		}
	}
	t.Fatalf("the window did not come to rest; offsets %v", at)
	return nil
}

// A wheel's notch moves a view as far as the platform scrolls for it, not
// a distance of the view's own, and the view eases over it: Windows and a
// browser scroll a hundred pixels a notch, and a jump that long loses the
// reader's place.
func TestAWheelsNotchScrollsThePlatformsDistanceEased(t *testing.T) {
	p, sc := wheeled(nil)
	defer p.Close()
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
	at := offsets(t, p, sc)
	if got := at[len(at)-1]; got != 100 {
		t.Fatalf("a notch of 100 came to rest at %v; offsets %v", got, at)
	}
	between := 0
	for i, v := range at {
		if i > 0 && v < at[i-1] {
			t.Fatalf("the notch went back: %v", at)
		}
		if v > 0 && v < 100 {
			between++
		}
	}
	if between < 3 {
		t.Fatalf("the notch jumped: offsets %v", at)
	}
	if n := len(at); n > 15 {
		t.Fatalf("the notch took %d frames; a wheel must not feel slow: %v", n, at)
	}
	// Another platform's notch is another distance.
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 53)
	if at := offsets(t, p, sc); at[len(at)-1] != 153 {
		t.Fatalf("a notch of 53 more came to rest at %v", at[len(at)-1])
	}
}

// Notches that come while the last is still easing add to where it was
// heading: three quick notches scroll three notches.
func TestWheelNotchesAddUpWhileEasing(t *testing.T) {
	p, sc := wheeled(nil)
	defer p.Close()
	for range 3 {
		p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
		p.Step(frameTime)
		p.Step(frameTime)
	}
	if at := offsets(t, p, sc); at[len(at)-1] != 300 {
		t.Fatalf("three notches of 100 came to rest at %v", at[len(at)-1])
	}
	// And one back takes one off, from wherever the view has got to.
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
	p.Step(frameTime)
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, 1), 100)
	if at := offsets(t, p, sc); at[len(at)-1] != 300 {
		t.Fatalf("a notch on and a notch back came to rest at %v, not where they began", at[len(at)-1])
	}
}

// A trackpad's scroll is the view's movement itself, momentum and all, and
// is followed as it comes: easing it would trail the fingers.
func TestATrackpadsScrollIsFollowedAtOnce(t *testing.T) {
	p, sc := wheeled(nil)
	defer p.Close()
	p.Trackpad(ggui.Pt(50, 50), ggui.Pt(0, -37.5))
	p.Step(frameTime)
	if got := sc.Offset(); got != 37.5 {
		t.Fatalf("a trackpad's 37.5 pixels moved the view %v in its frame", got)
	}
}

// A view eases nothing under reduced motion, and Speed still sets a
// distance of the view's own for a wheel's unit.
func TestAWheelsNotchJumpsUnderReducedMotionAndSpeedSetsItsDistance(t *testing.T) {
	sc := &ScrollController{}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Provide(ggui.ReducedMotionKey, true, Box(Scroll(EmptyBox().Size(100, 2000)).Controller(sc)).Size(100, 100))
	}, ggui.Sz(200, 100))
	p.Run(frameTime, 10)
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
	p.Step(frameTime)
	if got := sc.Offset(); got != 100 {
		t.Fatalf("under reduced motion a notch moved the view %v in its frame", got)
	}
	p.Close()

	p, sc = wheeled(func(s *ScrollWidget) { s.Speed(30) })
	defer p.Close()
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -2), 100)
	if at := offsets(t, p, sc); at[len(at)-1] != 60 {
		t.Fatalf("two notches at Speed(30) came to rest at %v", at[len(at)-1])
	}
}

// A notch at the end of the content is the scroll around's: the inner one
// does not take it, and the outer eases as it would for its own.
func TestAWheelsNotchAtTheEndGoesToTheScrollAround(t *testing.T) {
	inner, outer := &ScrollController{}, &ScrollController{}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		in := Box(Scroll(EmptyBox().Size(100, 150)).Controller(inner)).Size(100, 100)
		return Scroll(Column(in, EmptyBox().Size(100, 2000))).Controller(outer)
	}, ggui.Sz(200, 100))
	defer p.Close()
	p.Run(frameTime, 10)
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
	for range 30 {
		p.Step(frameTime)
	}
	if inner.Offset() != 50 || outer.Offset() != 0 {
		t.Fatalf("a notch moved the inner scroll to %v of 50 and the outer to %v", inner.Offset(), outer.Offset())
	}
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
	for range 30 {
		p.Step(frameTime)
	}
	if inner.Offset() != 50 || outer.Offset() != 100 {
		t.Fatalf("a notch at the inner scroll's end left it at %v and moved the outer to %v, not 100", inner.Offset(), outer.Offset())
	}
}

// A snapping scroll settles from where a notch led, not from part of the
// way there.
func TestAWheelsNotchOnASnappingScrollSettlesFromWhereItLed(t *testing.T) {
	p, sc := wheeled(func(s *ScrollWidget) { s.Snap(40) })
	defer p.Close()
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
	var at []float64
	for range 80 {
		fr := p.Step(frameTime)
		at = append(at, sc.Offset())
		if !fr.Next && fr.Wake.IsZero() {
			break
		}
	}
	if got := at[len(at)-1]; got != 80 && got != 120 {
		t.Fatalf("a notch of 100 on a scroll snapping by 40 came to rest at %v; offsets %v", got, at)
	}
	reached := false
	for _, v := range at {
		reached = reached || v == 100
	}
	if !reached {
		t.Fatalf("the snap cut the notch short: offsets %v", at)
	}
}

// The frames a notch eases over are painted within the viewport.
func TestAWheelsNotchEasingPaintsWithinTheViewport(t *testing.T) {
	p, _ := wheeled(nil)
	defer p.Close()
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
	frames := p.Run(frameTime, 60)
	for i, fr := range frames[1:] {
		if fr.Painted != ggui.FrameContained {
			t.Fatalf("frame %d of the notch was painted %v: %v", i+1, fr.Painted, frames)
		}
	}
}

// What a window's scroll events say of distance reaches a handler in
// ScrollBy, and an event that says nothing counts WheelLine a unit.
func TestScrollByIsThePlatformsDistance(t *testing.T) {
	if got := (ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: ggui.Pt(0, -2)}).ScrollBy(); got != ggui.Pt(0, -2*ggui.WheelLine) {
		t.Fatalf("an event that says no distance scrolls by %v", got)
	}
	if got := (ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: ggui.Pt(3, -7), ScrollPixels: true}).ScrollBy(); got != ggui.Pt(3, -7) {
		t.Fatalf("a scroll in pixels scrolls by %v", got)
	}
	var got []ggui.PointerEvent
	p := ggui.NewWindowProbe(func() ggui.Widget { return &scrollCatcher{got: &got} }, ggui.Sz(100, 100))
	defer p.Close()
	p.Run(frameTime, 3)
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -1), 100)
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -2), 100)
	p.Step(frameTime)
	if len(got) != 1 || got[0].Scroll != ggui.Pt(0, -3) || got[0].ScrollBy() != ggui.Pt(0, -300) || !got[0].ScrollStep || got[0].ScrollPixels {
		t.Fatalf("three notches of 100 reached the handler as %+v", got)
	}
	got = nil
	p.Trackpad(ggui.Pt(50, 50), ggui.Pt(0, -12))
	p.Step(frameTime)
	if len(got) != 1 || got[0].ScrollBy() != ggui.Pt(0, -12) || got[0].ScrollStep || !got[0].ScrollPixels {
		t.Fatalf("a trackpad's 12 pixels reached the handler as %+v", got)
	}
}

// scrollCatcher fills the window and keeps the scrolls that reach it.
type scrollCatcher struct {
	widgetseal.Impl
	got *[]ggui.PointerEvent
}

func (c *scrollCatcher) Layout(cs ggui.Constraints, _ ggui.Env) ggui.Size { return cs.Max() }
func (c *scrollCatcher) Paint(dst *ggui.Canvas, r ggui.Rect)              { dst.HitPointer(r, c) }
func (c *scrollCatcher) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerScroll {
		*c.got = append(*c.got, ev)
	}
	return true
}

// A scroll draws its thumb at the thickness and margin of the ScrollStyle
// in its Env, and at 3 logical pixels, 2 from the edge, without them.
func TestScrollbarThumbTakesItsThicknessAndMarginFromTheStyle(t *testing.T) {
	t.Parallel()
	def := ggui.Env{}.ScrollStyle()
	if def.Thickness != 3 || def.HoverThickness != 4.5 || def.Margin != 2 {
		t.Fatalf("default bar is %v thick, %v under the pointer, %v from the edge; want 3, 4.5, 2", def.Thickness, def.HoverThickness, def.Margin)
	}
	style := ggui.ScrollStyle{Color: color.Black, Thickness: 7, HoverThickness: 7, Margin: 1}
	if got := (ggui.Env{}).With(ggui.ScrollStyleKey, style).ScrollStyle(); got.Thickness != 7 || got.HoverThickness != 7 || got.Margin != 1 {
		t.Fatalf("a style's sizes were replaced: %+v", got)
	}
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(100, 100))
	visual, hit := thumbRects(def, r, false, 10, 30, 0)
	if visual != ggui.Rct(ggui.Pt(95, 10), ggui.Sz(3, 30)) || hit != ggui.Rct(ggui.Pt(90, 10), ggui.Sz(10, 30)) {
		t.Fatalf("the default thumb is drawn at %v and grabbed at %v", visual, hit)
	}
	if visual, _ = thumbRects(def, r, false, 10, 30, 1); visual.Size.W != 4.5 {
		t.Fatalf("the default thumb is %v wide under the pointer, want 4.5", visual.Size.W)
	}
	themed := (ggui.Env{}).With(ggui.ScrollStyleKey, style).ScrollStyle()
	for _, amount := range []float64{0, 1} {
		if visual, _ = thumbRects(themed, r, false, 10, 30, amount); visual != ggui.Rct(ggui.Pt(92, 10), ggui.Sz(7, 30)) {
			t.Fatalf("a 7px thumb 1px from the edge is drawn at %v, hovered %v", visual, amount)
		}
	}
	if visual, hit = thumbRects(themed, r, true, 10, 30, 0); visual != ggui.Rct(ggui.Pt(10, 92), ggui.Sz(30, 7)) || hit != ggui.Rct(ggui.Pt(10, 90), ggui.Sz(30, 10)) {
		t.Fatalf("a horizontal 7px thumb is drawn at %v and grabbed at %v", visual, hit)
	}
}

// A scroll and the scroll inside it, along the other axis, are clipped to
// one viewport and so hold one Rect. Each is the widget it was last frame:
// the outer must not adopt the inner's offset as a rebuilt scroll would.
func TestNestedScrollsOfOneViewportKeepTheirOwnOffsets(t *testing.T) {
	var x, y ScrollController
	inner := Scroll(EmptyBox().Size(600, 900)).Horizontal().Controller(&x)
	outer := Scroll(inner).Controller(&y)
	p := ggui.NewWindowProbe(func() ggui.Widget { return outer }, ggui.Sz(300, 300))
	defer p.Close()
	p.Run(time.Second, 10)
	for range 5 {
		p.Trackpad(ggui.Pt(150, 150), ggui.Pt(0, -10))
		p.Step(16 * time.Millisecond)
	}
	if x.Offset() != 0 || y.Offset() != 50 {
		t.Fatalf("five swipes down scrolled to x %v, y %v, want 0 and 50", x.Offset(), y.Offset())
	}
}

// Content a rounding error taller than its viewport, as a sum of
// fractional heights given back less one of them comes out, has nothing to
// scroll: no thumb as long as the track, and the wheel is left to what is
// around. Content a pixel taller scrolls as ever.
func TestScrollTakesARoundingErrorOfOverflowForNone(t *testing.T) {
	t.Parallel()
	header, body := 31.516000000000002, 62.266
	total := header + body
	if total-header >= body {
		t.Fatal("the sum no longer loses a rounding error; pick another")
	}
	var got ggui.Point
	s := Scroll(EmptyBox().Size(100, body))
	w := Pointer(s).OnScroll(func(d ggui.Point) { got = d })
	p := ggui.NewProbe(w, ggui.Sz(100, total-header))
	defer p.Close()
	p.Frame()
	if s.maxOffset() != 0 || s.thumbHit != (ggui.Rect{}) {
		t.Fatalf("content %v over its viewport scrolls %v with a thumb at %v", s.childSize.H-s.viewport.H, s.maxOffset(), s.thumbHit)
	}
	p.Scroll(ggui.Pt(5, 5), ggui.Pt(0, -1))
	if got != (ggui.Point{X: 0, Y: -1}) {
		t.Fatalf("the wheel did not fall through: got %v", got)
	}
	tall := Scroll(EmptyBox().Size(100, 101))
	q := ggui.NewProbe(tall, ggui.Sz(100, 100))
	defer q.Close()
	q.Frame()
	if tall.maxOffset() != 1 || tall.thumbHit == (ggui.Rect{}) {
		t.Fatalf("content a pixel over scrolls %v with a thumb at %v", tall.maxOffset(), tall.thumbHit)
	}
}

func TestTabScrollsTheTargetIntoView(t *testing.T) {
	t.Parallel()
	items := Column(Focus(EmptyBox().Size(50, 50)), Focus(EmptyBox().Size(50, 50)), Focus(EmptyBox().Size(50, 50)))
	sc := Scroll(items)
	p := ggui.NewProbe(sc, ggui.Sz(50, 70))
	defer p.Close()
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyTab)
	if sc.offset != 30 {
		t.Fatalf("offset = %v after tabbing to the second item, want 30 so it is fully shown", sc.offset)
	}
}

// RequestReveal scrolls its Rect into view, once, and leaves focus alone.
func TestRequestRevealScrollsWithoutFocusing(t *testing.T) {
	t.Parallel()
	reveal := -1
	rows := make([]ggui.Widget, 10)
	for i := range rows {
		rows[i] = &revealer{i: i, want: &reveal}
	}
	sc := Scroll(Column(rows...))
	p := ggui.NewProbe(sc, ggui.Sz(50, 70))
	defer p.Close()
	p.Frame()
	reveal = 5
	p.Frame()
	if sc.offset != 50*6-70 {
		t.Fatalf("offset = %v after revealing row 5, want %v", sc.offset, 50*6-70)
	}
	if p.Focused() {
		t.Fatal("RequestReveal moved focus")
	}
	reveal = -1
	p.Scroll(ggui.Pt(10, 10), ggui.Pt(0, -40))
	p.Frame()
	if sc.offset == 50*6-70 {
		t.Fatal("the reveal held the scroll after it was asked once")
	}
}

type revealer struct {
	widgetseal.Impl
	i    int
	want *int
}

func (w *revealer) Layout(ggui.Constraints, ggui.Env) ggui.Size { return ggui.Sz(50, 50) }

func (w *revealer) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if *w.want == w.i {
		dst.RequestReveal(r)
	}
}

// A FocusRef whose widget was scrolled into view by Focus reports the focus
// once the scroll has painted, without waiting for input to refresh it.
func TestFocusRefFocusedAfterScrollingIntoView(t *testing.T) {
	t.Parallel()
	refs := make([]ggui.FocusRef, 30)
	rows := make([]ggui.Widget, len(refs))
	for i := range rows {
		rows[i] = refs[i].Attach(Focus(EmptyBox().Size(100, 20)))
	}
	p := ggui.NewProbe(Scroll(Column(rows...)), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	p.Post(refs[25].Focus)
	p.Frame() // focuses the row, out of view, and scrolls to it
	p.Frame() // paints it in view
	p.Frame() // paints with the focus where it now is
	if !refs[25].Focused() {
		t.Fatal("Focused() = false after the row scrolled into view")
	}
}

func TestScrollAdoptsOffsetAcrossRebuild(t *testing.T) {
	t.Parallel()
	dep := ggui.State(0)
	var s *ScrollWidget // the one built last
	p := ggui.NewProbe(ggui.Reactive(func() ggui.Widget {
		reactive.Get(dep)
		s = Scroll(EmptyBox().Size(50, 500))
		return s
	}), ggui.Sz(50, 100))
	defer p.Close()
	p.Scroll(ggui.Pt(10, 10), ggui.Pt(0, -3))
	if off := s.offset; off != 60 {
		t.Fatalf("offset = %v, want 60", off)
	}
	first := s
	reactive.Set(dep, 1)
	p.Frame()
	if s == first {
		t.Fatal("the scroll was not rebuilt")
	}
	if off := s.offset; off != 60 {
		t.Fatalf("after rebuild offset = %v, want 60", off)
	}
}

func TestTabReachesAControlOutsideTheScrollWindow(t *testing.T) {
	t.Parallel()
	items := Column(Focus(EmptyBox().Size(50, 50)), Focus(EmptyBox().Size(50, 50)), Focus(EmptyBox().Size(50, 50)))
	sc := Scroll(items)
	p := ggui.NewProbe(sc, ggui.Sz(50, 40))
	defer p.Close()
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyTab, ggui.KeyTab)
	if sc.offset != 110 {
		t.Fatalf("offset = %v after tabbing to the third, fully hidden item; want 110", sc.offset)
	}
}

func TestRetainKeepsTheFocusedRow(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	built := map[int]int{}
	list := VirtualList(items, func(i int) int { return i }, func(_ ggui.Build, _ int, rowItem ggui.Source[int]) ggui.Widget {
		built[reactive.Get(rowItem)]++
		return Focus(EmptyBox().Size(50, 10))
	}).ItemExtent(10).Retain(1)
	sc := Scroll(list)
	p := ggui.NewProbe(sc, ggui.Sz(50, 30))
	defer p.Close()
	p.Click(ggui.Pt(5, 5)) // focus row 0
	p.Scroll(ggui.Pt(5, 5), ggui.Pt(0, -5))
	p.Frame()
	p.Frame()
	if sc.offset < 30 {
		t.Fatalf("offset %v, want the first rows out of view", sc.offset)
	}
	p.Scroll(ggui.Pt(5, 5), ggui.Pt(0, 5)) // back up
	p.Frame()
	if built[0] != 1 {
		t.Fatalf("row 0 built %d times: the focused row was evicted", built[0])
	}
	if built[1]+built[2] < 3 {
		t.Fatalf("rows 1 and 2 built %d and %d times: one unfocused row should have been evicted with Retain(1)", built[1], built[2])
	}
}

func TestScrollOffsetDetachesAndClampsLocalPosition(t *testing.T) {
	t.Parallel()
	source := ggui.State(10.0)
	scroll := Scroll(EmptyBox().Size(20, 600)).BindOffset(source)
	p := ggui.NewProbe(scroll, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	scroll.Offset(200)
	p.Frame()
	reactive.Set(source, 30)
	p.Frame()
	if scroll.position() != 200 {
		t.Fatal("old scroll source remained attached")
	}
	scroll.scrollTo(250)
	if reactive.Get(source) != 30 {
		t.Fatal("local scrolling wrote detached source")
	}
	scroll.BindOffset(source)
	p.Frame()
	scroll.scrollTo(70)
	if reactive.Get(source) != 70 {
		t.Fatal("scroll did not write back")
	}
	scroll.Offset(1000)
	p.Frame()
	if scroll.position() != 500 {
		t.Fatal("local scroll not clamped", scroll.position())
	}
}

// A scroll's thumb gives the same ID frame after frame without boxing it
// anew, and a new one once what it is made of changes.
func TestScrollThumbHitIDAllocatesNothing(t *testing.T) {
	s := Scroll(EmptyBox())
	s.barIn = ggui.Rct(ggui.Pt(0, 0), ggui.Sz(10, 10))
	h := scrollThumb{s}
	first := h.HitID()
	if n := testing.AllocsPerRun(100, func() { _ = h.HitID() }); n != 0 {
		t.Fatalf("the thumb's HitID allocates %v times", n)
	}
	s.barIn = ggui.Rct(ggui.Pt(0, 0), ggui.Sz(20, 10))
	if moved := h.HitID(); moved == first || moved != (unkeyedThumb{s.barIn, false}) {
		t.Fatalf("a moved thumb's ID is %v, was %v", moved, first)
	}
	s.Key("k")
	if keyed := h.HitID(); keyed != (struct{ Thumb any }{"k"}) {
		t.Fatalf("a keyed thumb's ID is %v", keyed)
	}
	if n := testing.AllocsPerRun(100, func() { _ = h.HitID() }); n != 0 {
		t.Fatalf("a keyed thumb's HitID allocates %v times", n)
	}
}

// A Scroll stores its viewport in the Env boxed once a frame, for both of
// the keys it goes under, moving or not.
func TestScrollFrameBoxesItsViewportOnce(t *testing.T) {
	painted := map[int]ggui.Rect{}
	offset := ggui.State(0.0)
	s := Scroll(Column(EmptyBox().Size(50, 500))).BindOffset(offset)
	for range 4 {
		frame(s, painted)
	}
	if n := testing.AllocsPerRun(100, func() { frame(s, painted) }); n > 1 {
		t.Fatalf("a still scroll frame allocates %v times; want its viewport boxed once", n)
	}
	i := 0
	if n := testing.AllocsPerRun(100, func() {
		i++
		reactive.Set(offset, float64(i%2*5))
		frame(s, painted)
	}); n > 1 {
		t.Fatalf("a moving scroll frame allocates %v times; want its viewport boxed once", n)
	}
}

// field is a control that takes the pointer and the keys and describes
// itself, as a text field does.
type field struct {
	widgetseal.Impl
	ggui.Interactive
}

func (f *field) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(40, 20)) }
func (f *field) Paint(dst *ggui.Canvas, r ggui.Rect)             { f.Hit(dst, r, f, ggui.CursorShapeText) }
func (f *field) HandlePointer(ggui.PointerEvent) bool            { return true }
func (f *field) HandleKey(ggui.KeyEvent)                         {}

// An accessibility action focusing a control out of view scrolls it in, as
// focus moved by the keyboard does.
func TestPerformFocusesAndScrollsIntoView(t *testing.T) {
	t.Parallel()
	w := &field{}
	w.Role = ggui.RoleTextField
	w.SetName("Name")
	tall := Column(EmptyBox().Size(40, 200), w)
	p := ggui.NewProbe(Scroll(tall), ggui.Sz(100, 60))
	defer p.Close()
	field, ok := p.Semantics().Find(ggui.RoleTextField, "Name")
	if !ok {
		t.Fatal("no field")
	}
	if !field.Offscreen {
		t.Fatal("the field should start out of view")
	}
	p.PerformAction(field.ID, ggui.SemanticsAction{Kind: ggui.ActionFocus})
	if !p.Focused() {
		t.Fatal("the field did not take focus")
	}
	// Focus moved by the keyboard reveals, and the action goes through the
	// same path, so the scroll came along.
	if now, _ := p.Semantics().Find(ggui.RoleTextField, "Name"); now.Offscreen {
		t.Error("the field was focused but not scrolled into view")
	}
}

// A Scroll follows a finger that pans it one to one, whatever its Speed,
// which is the wheel's, and the pan takes the gesture from the control the
// finger came down on: it hears neither release nor tap. A finger's jitter
// is a tap, and a drag across a vertical scroll is the control's.
func TestScrollFollowsATouchPan(t *testing.T) {
	t.Parallel()
	taps, ups, drags := 0, 0, 0
	child := Pointer(EmptyBox().Size(100, 400)).OnTap(func(ggui.UI) { taps++ }).OnUp(func(ggui.PointerEvent) { ups++ }).OnDrag(func(ggui.PointerEvent) { drags++ })
	s := Scroll(child).Speed(99)
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.TouchDown(ggui.Pt(50, 80))
	p.TouchMove(ggui.Pt(50, 77))
	p.TouchUp(ggui.Pt(50, 77))
	if s.position() != 0 || taps != 1 {
		t.Fatalf("a jittering tap scrolled to %v and tapped %d times, want 0 and 1", s.position(), taps)
	}
	p.TouchDown(ggui.Pt(50, 80))
	p.TouchMove(ggui.Pt(50, 60))
	if s.position() != 20 {
		t.Fatalf("offset = %v, want 20 logical pixels", s.position())
	}
	p.TouchMove(ggui.Pt(50, -10))
	if s.position() != 90 {
		t.Fatalf("offset = %v past the viewport, want 90: the pan holds the finger", s.position())
	}
	p.TouchUp(ggui.Pt(50, -10))
	if taps != 1 || ups != 1 {
		t.Fatalf("taps %d, releases %d; only the jittering tap should have fired callbacks", taps, ups)
	}
	drags = 0
	across := Scroll(Pointer(EmptyBox().Size(100, 400)).OnDrag(func(ggui.PointerEvent) { drags++ }))
	q := ggui.NewProbe(across, ggui.Sz(100, 100))
	defer q.Close()
	q.TouchDown(ggui.Pt(10, 50))
	q.TouchMove(ggui.Pt(40, 51))
	if across.position() != 0 || drags != 1 {
		t.Fatalf("a drag across the scroll moved it to %v and reached its control %d times, want 0 and 1", across.position(), drags)
	}
}

// A trackpad's gesture stays with the scroll that took it: one that runs
// the inner scroll to its end, momentum and all, leaves the outer where it
// was, and the next gesture, begun over the inner at its end, moves the
// outer.
func TestATrackpadsGestureStaysWithTheScrollThatTookIt(t *testing.T) {
	inner, outer := &ScrollController{}, &ScrollController{}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		in := Box(Scroll(EmptyBox().Size(100, 150)).Controller(inner)).Size(100, 100)
		return Scroll(Column(in, EmptyBox().Size(100, 2000))).Controller(outer)
	}, ggui.Sz(200, 100))
	defer p.Close()
	p.Run(frameTime, 10)
	at := ggui.Pt(50, 50)
	step := func(px ggui.Point, phase ggui.ScrollPhase) {
		p.TrackpadGesture(at, px, phase)
		p.Step(frameTime)
	}
	step(ggui.Pt(0, -30), ggui.ScrollPhaseBegan)
	step(ggui.Pt(0, -30), ggui.ScrollPhaseChanged)
	step(ggui.Pt(0, -30), ggui.ScrollPhaseChanged)
	step(ggui.Point{}, ggui.ScrollPhaseEnded)
	step(ggui.Pt(0, -20), ggui.ScrollPhaseMomentum)
	step(ggui.Pt(0, -10), ggui.ScrollPhaseMomentumEnded)
	if inner.Offset() != 50 || outer.Offset() != 0 {
		t.Fatalf("inner at %v, outer at %v; want the gesture to run the inner to its end and stop there", inner.Offset(), outer.Offset())
	}
	step(ggui.Pt(0, -30), ggui.ScrollPhaseBegan)
	step(ggui.Pt(0, -30), ggui.ScrollPhaseChanged)
	if inner.Offset() != 50 || outer.Offset() != 60 {
		t.Fatalf("inner at %v, outer at %v; want a gesture begun at the inner's end to move the outer", inner.Offset(), outer.Offset())
	}
}

func TestScrollBounceSpringsBackAsTheFingersLift(t *testing.T) {
	t.Parallel()
	var painted [3]ggui.Rect
	s := Scroll(tall(nil, &painted)).Speed(1).Overscroll(OverscrollBounce)
	p := ggui.NewProbe(s, ggui.Sz(100, 120))
	defer p.Close()
	p.Frame()
	pull := ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: ggui.Pt(0, 40), ScrollPixels: true, ScrollPhase: ggui.ScrollPhaseChanged}
	s.HandlePointer(pull)
	p.Frame()
	pulled := s.phys.over
	if pulled == 0 {
		t.Fatal("a pull at the top did not overscroll")
	}
	s.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, ScrollPixels: true, ScrollPhase: ggui.ScrollPhaseEnded})
	p.Frame()                        // the frame the lift asks for
	p.Advance(40 * time.Millisecond) // well inside the pause a wheel waits for
	if s.phys.over == 0 || math.Abs(s.phys.over) >= math.Abs(pulled) {
		t.Fatalf("40ms after the lift: over %v from %v; want it springing back", s.phys.over, pulled)
	}
	// The momentum the lift goes on with does not pull it out again.
	s.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: ggui.Pt(0, 30), ScrollPixels: true, ScrollMomentum: true, ScrollPhase: ggui.ScrollPhaseMomentum})
	if !s.phys.relaxing {
		t.Fatal("momentum after the lift stopped the spring back")
	}
	p.Advance(time.Second)
	if s.phys.over != 0 || painted[0].Origin.Y != 0 {
		t.Fatalf("a second after the lift: over %v, first row at %v", s.phys.over, painted[0])
	}

	// A wheel, which reports no lift, still waits for its pause.
	s.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: ggui.Pt(0, 40), ScrollPixels: true})
	p.Frame()
	pulled = s.phys.over
	p.Advance(40 * time.Millisecond)
	if s.phys.over != pulled {
		t.Fatalf("a wheel's pull moved %v → %v within its pause", pulled, s.phys.over)
	}
}

// A feed of rows far taller than their estimate, its offset bound, easing
// to its end as a chat goes to its latest: rows measured as they come
// into view move the end, and the frame settles each step.
func TestScrollEasingThroughRowsMeasuredAsTheyComeSettles(t *testing.T) {
	t.Parallel()
	var keys []int
	for i := range 400 {
		keys = append(keys, i)
	}
	items := ggui.State(keys)
	offset := ggui.State(0.0)
	sc := &ScrollController{}
	list := VirtualList(items, func(k int) int { return k }, func(_ ggui.Build, k int, _ ggui.Source[int]) ggui.Widget {
		return EmptyBox().Size(50, float64(40+k%7*30))
	}).Gap(6).Stretch().EstimatedExtent(12)
	s := Scroll(Box(Column(list).Stretch()).Pad(18, 0)).FollowEnd().Controller(sc).BindOffset(offset)
	p := ggui.NewProbe(s, ggui.Sz(300, 400))
	defer p.Close()
	p.Frame()
	sc.ScrollTo(0)
	for range 10 {
		p.Advance(16 * time.Millisecond)
	}
	for range 3 {
		sc.ScrollTo(sc.MaxOffset())
		for range 30 {
			p.Advance(16 * time.Millisecond)
		}
		sc.ScrollTo(sc.MaxOffset() / 3)
		for range 30 {
			p.Advance(16 * time.Millisecond)
		}
	}
}

// offsetSized is as tall as where the scroll around it is: short once it
// is scrolled past at, as a list whose rows are measured as they come into
// view can be.
type offsetSized struct {
	widgetseal.Impl
	at float64
}

func (w offsetSized) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if vp, ok := ScrollViewportOf(env); ok && vp.Offset >= w.at {
		return ggui.Sz(50, 300)
	}
	return ggui.Sz(50, 1000)
}
func (offsetSized) Paint(*ggui.Canvas, ggui.Rect) {}

// A scroll easing to where its content, laid out there, turns out shorter
// than to reach it, is held back by its layout; the easing does not move
// it there again within the frame, which would write its bound offset on
// every pass and never let the frame settle.
func TestScrollEasingPastWhatItsContentReachesSettles(t *testing.T) {
	t.Parallel()
	offset := ggui.State(0.0)
	sc := &ScrollController{}
	s := Scroll(offsetSized{at: 250}).BindOffset(offset).Controller(sc)
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	sc.ScrollTo(800)
	p.Frame()
	for range 20 {
		p.Advance(16 * time.Millisecond)
	}
	if v := reactive.Peek(offset); v > 250 {
		t.Fatalf("the scroll is at %v, past where its content is long enough to reach", v)
	}
}

func TestScrollThumbDragUpdatesDirAndStickyRelayoutsNarrowerOnly(t *testing.T) {
	t.Parallel()
	s := Scroll(EmptyBox().Size(100, 400)).Paging()
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	thumbPt := s.thumbHit.Center()
	p.Press(thumbPt)
	p.Move(thumbPt.Add(ggui.Pt(0, 15)))
	if s.phys.dir <= 0 {
		t.Fatalf("thumb drag downward left phys.dir = %v, want > 0", s.phys.dir)
	}
	p.Release(thumbPt.Add(ggui.Pt(0, 15)))

	// Sticky with unbounded cross axis only re-lays out the narrower child.
	headerLayouts, bodyLayouts := 0, 0
	hdr := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		headerLayouts++
		return c.Constrain(ggui.Sz(40, 20))
	}, func(*ggui.Canvas, ggui.Rect) {})
	body := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		bodyLayouts++
		return c.Constrain(ggui.Sz(120, 80))
	}, func(*ggui.Canvas, ggui.Rect) {})
	st := Sticky(hdr, body)
	st.Layout(ggui.Loose(ggui.Sz(ggui.Unbounded, 200)), ggui.Env{})
	if headerLayouts != 2 || bodyLayouts != 1 {
		t.Fatalf("Sticky layouts: header=%d body=%d, want 2 and 1", headerLayouts, bodyLayouts)
	}
}

// A Gutter lays the content out beside the bar's lane, as wide as the
// thumb under the pointer and its margins, whether or not the content
// scrolls, and a scroll without a bar keeps none.
func TestScrollGutterKeepsTheBarsLane(t *testing.T) {
	t.Parallel()
	const lane = 10 // as wide as the thumb is grabbed across
	for _, tc := range []struct {
		name       string
		scroll     func(child ggui.Widget) *ScrollWidget
		c          ggui.Constraints
		content    ggui.Size
		want, size ggui.Size
	}{
		{"vertical", func(w ggui.Widget) *ScrollWidget { return Scroll(w).Gutter() }, ggui.Tight(ggui.Sz(200, 100)), ggui.Sz(999, 400), ggui.Sz(200-lane, 400), ggui.Sz(200, 100)},
		{"short content", func(w ggui.Widget) *ScrollWidget { return Scroll(w).Gutter() }, ggui.Tight(ggui.Sz(200, 100)), ggui.Sz(999, 40), ggui.Sz(200-lane, 40), ggui.Sz(200, 100)},
		{"horizontal", func(w ggui.Widget) *ScrollWidget { return Scroll(w).Horizontal().Gutter() }, ggui.Tight(ggui.Sz(200, 100)), ggui.Sz(900, 999), ggui.Sz(900, 100-lane), ggui.Sz(200, 100)},
		{"unbounded across", func(w ggui.Widget) *ScrollWidget { return Scroll(w).Gutter() }, ggui.Loose(ggui.Sz(ggui.Unbounded, 100)), ggui.Sz(120, 400), ggui.Sz(120, 400), ggui.Sz(120+lane, 100)},
		{"no bar", func(w ggui.Widget) *ScrollWidget { return Scroll(w).Gutter().Bar(nil) }, ggui.Tight(ggui.Sz(200, 100)), ggui.Sz(999, 400), ggui.Sz(200, 400), ggui.Sz(200, 100)},
		{"no gutter", func(w ggui.Widget) *ScrollWidget { return Scroll(w) }, ggui.Tight(ggui.Sz(200, 100)), ggui.Sz(999, 400), ggui.Sz(200, 400), ggui.Sz(200, 100)},
	} {
		var got ggui.Rect
		s := tc.scroll(probe(tc.content.W, tc.content.H, &got))
		size := s.Layout(tc.c, ggui.Env{})
		s.Paint(nil, ggui.Rct(ggui.Pt(0, 0), size))
		if size != tc.size || got.Size != tc.want || got.Origin != ggui.Pt(0, 0) {
			t.Errorf("%s: the scroll is %v with its content at %v, want %v and %v at the origin", tc.name, size, got, tc.size, tc.want)
		}
	}
}

// The content is cut at the lane too: what is wider than the room it was
// given does not show under the bar.
func TestScrollGutterCutsTheContentAtTheLane(t *testing.T) {
	t.Parallel()
	var clip ggui.Rect
	content := ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return ggui.Sz(500, 40) },
		func(dst *ggui.Canvas, _ ggui.Rect) { clip, _ = dst.ClipBounds() },
	)
	p := ggui.NewProbe(Scroll(content).Gutter(), ggui.Sz(100, 80))
	defer p.Close()
	p.Frame()
	if clip.Size.W != 90 || clip.Size.H != 80 {
		t.Fatalf("the content is drawn within %v, want 90 wide beside a lane of 10", clip)
	}
}

// A discrete mouse wheel notch scrolling back from the bottom of a FollowEnd
// scroll eases away from the end instead of snapping back on each frame, and
// scrolling back to the end resumes following new content.
func TestScrollFollowEndWheelStepScrollsBack(t *testing.T) {
	lines := ggui.State(30) // 600px tall in a 100px viewport -> maxOffset = 500
	var sc ScrollController
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return Scroll(ggui.Reactive(func() ggui.Widget {
			return EmptyBox().Size(100, float64(reactive.Get(lines)*20))
		})).FollowEnd().Controller(&sc)
	}, ggui.Sz(100, 100))
	defer p.Close()

	p.Run(frameTime, 3)
	if got := sc.Offset(); got != 500 {
		t.Fatalf("initial offset = %v, want 500", got)
	}

	// Scroll up one discrete wheel notch (100px).
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, 1), 100)
	p.Run(frameTime, 20)
	if got := sc.Offset(); math.Abs(got-400) > 0.5 {
		t.Fatalf("after wheel-up notch from bottom: offset = %v, want 400", got)
	}

	// Content growing while scrolled away from the bottom stays put.
	reactive.Set(lines, 35) // maxOffset = 600
	p.Run(frameTime, 3)
	if got := sc.Offset(); math.Abs(got-400) > 0.5 {
		t.Fatalf("after growth while scrolled back: offset = %v, want 400", got)
	}

	// Scrolling back to the bottom with discrete wheel notches resumes FollowEnd.
	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, -3), 100)
	p.Run(frameTime, 20)
	if got := sc.Offset(); math.Abs(got-600) > 0.5 {
		t.Fatalf("after wheel-down to bottom: offset = %v, want 600", got)
	}
	reactive.Set(lines, 40) // maxOffset = 700
	p.Run(frameTime, 3)
	if got := sc.Offset(); math.Abs(got-700) > 0.5 {
		t.Fatalf("after growth at bottom again: offset = %v, want 700", got)
	}
}

// ScrollController.ScrollTo from the bottom of a FollowEnd scroll eases away
// instead of being snapped back to the end on the first layout pass.
func TestScrollFollowEndControllerScrollToMovesAway(t *testing.T) {
	var sc ScrollController
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return Scroll(EmptyBox().Size(100, 600)).FollowEnd().Controller(&sc)
	}, ggui.Sz(100, 100))
	defer p.Close()

	p.Run(frameTime, 3)
	if got := sc.Offset(); got != 500 {
		t.Fatalf("initial offset = %v, want 500", got)
	}

	sc.ScrollTo(0)
	p.Run(frameTime, 30)
	if got := sc.Offset(); got > 0.5 {
		t.Fatalf("after ScrollTo(0) from bottom: offset = %v, want 0", got)
	}
}

// Rebuilding a FollowEnd scroll while a wheel-step animation is leaving the
// bottom adopts the in-flight animation without snapping back to the end.
func TestScrollFollowEndRebuildDuringWheelStepDoesNotSnapBack(t *testing.T) {
	lines := ggui.State(30) // maxOffset = 500
	var sc ScrollController
	p := ggui.NewWindowProbe(func() ggui.Widget {
		n := reactive.Get(lines)
		return Scroll(EmptyBox().Size(100, float64(n*20))).FollowEnd().Controller(&sc)
	}, ggui.Sz(100, 100))
	defer p.Close()

	p.Run(frameTime, 3)
	if got := sc.Offset(); got != 500 {
		t.Fatalf("initial offset = %v, want 500", got)
	}

	p.Wheel(ggui.Pt(50, 50), ggui.Pt(0, 1), 100)
	// Rebuild immediately on the next frame while the animation is still leaving the end.
	p.Step(frameTime)
	reactive.Set(lines, 35) // maxOffset grows to 600 during rebuild
	p.Run(frameTime, 20)
	if got := sc.Offset(); got >= 500 {
		t.Fatalf("after rebuild mid wheel-up animation: offset = %v, want < 500", got)
	}
}

// Shift and the wheel scroll a horizontal Scroll, which the wheel alone
// does not move; a precise scroll with no phase does too, and a scroll that
// arrives sideways already, as macOS sends Shift+wheel, is not turned back.
func TestShiftWheelScrollsAHorizontalScroll(t *testing.T) {
	t.Parallel()
	var x ScrollController
	p := ggui.NewProbe(Scroll(EmptyBox().Size(600, 100)).Horizontal().Controller(&x), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	at, shift := ggui.Pt(50, 50), ggui.Mods{Shift: true}
	p.Scroll(at, ggui.Pt(0, -1))
	p.Frame()
	if x.Offset() != 0 {
		t.Fatalf("the wheel alone scrolled a horizontal scroll to %v", x.Offset())
	}
	p.ScrollWith(at, ggui.Pt(0, -1), shift)
	p.Frame()
	if x.Offset() != ggui.WheelLine {
		t.Fatalf("Shift and a notch down scrolled to %v, want %v to the right", x.Offset(), float64(ggui.WheelLine))
	}
	p.ScrollWith(at, ggui.Pt(-1, 0), shift)
	p.Frame()
	if x.Offset() != 2*ggui.WheelLine {
		t.Fatalf("Shift and a notch already sideways scrolled to %v, want %v", x.Offset(), float64(2*ggui.WheelLine))
	}
	p.ScrollPixels(at, ggui.Pt(0, -12), shift)
	p.Frame()
	if x.Offset() != 2*ggui.WheelLine+12 {
		t.Fatalf("Shift and 12 precise pixels down scrolled to %v, want %v", x.Offset(), float64(2*ggui.WheelLine+12))
	}
	p.ScrollWith(at, ggui.Pt(0, 1), shift)
	p.Frame()
	if x.Offset() != ggui.WheelLine+12 {
		t.Fatalf("Shift and a notch up scrolled back to %v, want %v", x.Offset(), float64(ggui.WheelLine+12))
	}
}

// Over a content panned both ways, Shift and the wheel move the horizontal
// scroll and the wheel alone the vertical one. Ctrl held beside Shift, for
// a zoom, leaves the wheel vertical.
func TestShiftWheelPansAContentBothWaysSideways(t *testing.T) {
	t.Parallel()
	var x, y ScrollController
	p := ggui.NewProbe(Scroll(Scroll(EmptyBox().Size(600, 900)).Horizontal().Controller(&x)).Controller(&y), ggui.Sz(300, 300))
	defer p.Close()
	p.Frame()
	at := ggui.Pt(150, 150)
	p.ScrollWith(at, ggui.Pt(0, -1), ggui.Mods{Shift: true})
	p.Frame()
	if x.Offset() != ggui.WheelLine || y.Offset() != 0 {
		t.Fatalf("Shift and a notch scrolled to x %v, y %v, want %v and 0", x.Offset(), y.Offset(), float64(ggui.WheelLine))
	}
	p.Scroll(at, ggui.Pt(0, -1))
	p.Frame()
	if x.Offset() != ggui.WheelLine || y.Offset() != ggui.WheelLine {
		t.Fatalf("a notch scrolled to x %v, y %v, want both %v", x.Offset(), y.Offset(), float64(ggui.WheelLine))
	}
	p.ScrollWith(at, ggui.Pt(0, -1), ggui.Mods{Shift: true, Ctrl: true})
	p.Frame()
	if x.Offset() != ggui.WheelLine || y.Offset() != 2*ggui.WheelLine {
		t.Fatalf("Ctrl, Shift and a notch scrolled to x %v, y %v, want %v and %v", x.Offset(), y.Offset(), float64(ggui.WheelLine), float64(2*ggui.WheelLine))
	}
}

// Shift and the wheel over a vertical list inside a horizontal strip pass
// the list, which does not scroll sideways, and move the strip; the wheel
// alone moves the list.
func TestShiftWheelOverAVerticalListMovesTheHorizontalScrollAround(t *testing.T) {
	t.Parallel()
	var inner, outer ScrollController
	list := Box(Scroll(EmptyBox().Size(100, 400)).Controller(&inner)).Size(100, 100)
	p := ggui.NewProbe(Scroll(Row(list, EmptyBox().Size(500, 100))).Horizontal().Controller(&outer), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	at := ggui.Pt(50, 50)
	p.ScrollWith(at, ggui.Pt(0, -1), ggui.Mods{Shift: true})
	p.Frame()
	if inner.Offset() != 0 || outer.Offset() != ggui.WheelLine {
		t.Fatalf("Shift and a notch over the list scrolled it to %v and the strip to %v, want 0 and %v", inner.Offset(), outer.Offset(), float64(ggui.WheelLine))
	}
	p.Scroll(at, ggui.Pt(0, -1))
	p.Frame()
	if inner.Offset() != ggui.WheelLine || outer.Offset() != ggui.WheelLine {
		t.Fatalf("a notch over the list scrolled it to %v and the strip to %v, want both %v", inner.Offset(), outer.Offset(), float64(ggui.WheelLine))
	}
}

// Shift and the wheel over a vertical list with nothing around it that
// scrolls sideways scroll nothing, as on macOS, where the system turns
// the wheel itself: the list does not take the turned scroll back.
func TestShiftWheelLeavesAVerticalListWithNothingSidewaysAlone(t *testing.T) {
	t.Parallel()
	var y ScrollController
	p := ggui.NewProbe(Scroll(EmptyBox().Size(100, 900)).Controller(&y), ggui.Sz(100, 300))
	defer p.Close()
	p.Frame()
	at, shift := ggui.Pt(50, 50), ggui.Mods{Shift: true}
	p.ScrollWith(at, ggui.Pt(0, -1), shift)
	p.ScrollPixels(at, ggui.Pt(0, -12), shift)
	p.Frame()
	if y.Offset() != 0 {
		t.Fatalf("Shift and the wheel scrolled a vertical list to %v, want 0", y.Offset())
	}
}

// A notch sideways, as Shift and the wheel arrive, at the end of a
// horizontal scroll goes to the horizontal scroll around it, as a notch
// down does for vertical ones.
func TestASidewaysNotchAtTheEndGoesToTheScrollAround(t *testing.T) {
	inner, outer := &ScrollController{}, &ScrollController{}
	p := ggui.NewWindowProbe(func() ggui.Widget {
		in := Box(Scroll(EmptyBox().Size(150, 100)).Horizontal().Controller(inner)).Size(100, 100)
		return Scroll(Row(in, EmptyBox().Size(2000, 100))).Horizontal().Controller(outer)
	}, ggui.Sz(200, 100))
	defer p.Close()
	p.Run(frameTime, 10)
	for range 2 {
		p.Wheel(ggui.Pt(50, 50), ggui.Pt(-1, 0), 100)
		for range 30 {
			p.Step(frameTime)
		}
	}
	if inner.Offset() != 50 || outer.Offset() != 100 {
		t.Fatalf("two notches sideways left the inner scroll at %v of 50 and the outer at %v, not 100", inner.Offset(), outer.Offset())
	}
}

// Under a right-to-left direction, Shift and a notch down move a
// horizontal scroll's offset as they do left to right.
func TestShiftWheelMovesARightToLeftScrollAsLeftToRight(t *testing.T) {
	t.Parallel()
	var x ScrollController
	p := ggui.NewProbe(ggui.Directionality(ggui.DirRTL, Scroll(EmptyBox().Size(600, 100)).Horizontal().Controller(&x)), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	p.ScrollWith(ggui.Pt(50, 50), ggui.Pt(0, -1), ggui.Mods{Shift: true})
	p.Frame()
	if x.Offset() != ggui.WheelLine {
		t.Fatalf("Shift and a notch down moved a right-to-left scroll to %v, want %v", x.Offset(), float64(ggui.WheelLine))
	}
}

func TestScrollToKeyAndNonFiniteBindOffsetUnderStrict(t *testing.T) {
	t.Parallel()

	t.Run("ScrollToKey and JumpToKey pass Probe.Strict", func(t *testing.T) {
		items := make([]int, 100)
		for i := range items {
			items[i] = i * 5
		}
		var sc ScrollController
		list := VirtualList(ggui.State(items), func(v int) int { return v }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
			return EmptyBox().Size(100, 20)
		}).ItemExtent(20)
		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, Scroll(list).Controller(&sc)), ggui.Sz(120, 100))
		defer p.Close()
		p.Strict()
		p.Frame()

		sc.ScrollToKey(50) // index 10 -> offset 200
		p.Frame()
		p.Frame()
		if sc.Offset() != 200 {
			t.Fatalf("ScrollToKey(50) reached %v, want 200", sc.Offset())
		}

		sc.JumpToKey(99 * 5)
		p.Frame()
		p.Frame()
		if sc.Offset() != sc.MaxOffset() {
			t.Fatalf("JumpToKey(last) reached %v, want %v", sc.Offset(), sc.MaxOffset())
		}
	})

	t.Run("BindOffset handles negative and non-finite inputs cleanly", func(t *testing.T) {
		off := ggui.State(-50.0)
		s := Scroll(EmptyBox().Size(100, 500)).BindOffset(off)
		p := ggui.NewProbe(s, ggui.Sz(100, 100))
		defer p.Close()
		p.Strict()
		p.Frame()
		if s.laidAt < 0 || math.IsNaN(s.laidAt) || math.IsInf(s.laidAt, 0) {
			t.Fatalf("laidAt = %v after negative initial BindOffset", s.laidAt)
		}
		if got := p.Read(off); got != 0 {
			t.Fatalf("BindOffset = %v after negative clamp, want 0", got)
		}
		for _, v := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
			p.Set(off, v)
			p.Frame()
			if got := s.position(); math.IsNaN(got) || math.IsInf(got, 0) || got < 0 || got > s.maxOffset() {
				t.Fatalf("position(%v) = %v, out of [0, %v]", v, got, s.maxOffset())
			}
			if math.IsNaN(s.laidAt) || math.IsInf(s.laidAt, 0) || s.laidAt < 0 {
				t.Fatalf("laidAt(%v) = %v, want finite non-negative", v, s.laidAt)
			}
		}
	})
}
