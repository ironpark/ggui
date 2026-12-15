package widget

import (
	"testing"

	"github.com/ironpark/ggui"
)

// panned is a content 2000 by 5000 panned both ways in a window of 400 by
// 300: a horizontal Scroll, as tall as the content, inside a vertical one.
func panned(x, y *ggui.StateValue[float64]) (*ScrollWidget, *ggui.Probe) {
	inner := Scroll(Box(EmptyBox()).Size(2000, 5000)).Horizontal().BindOffset(x)
	p := ggui.NewProbe(Scroll(inner).BindOffset(y), ggui.Sz(400, 300))
	p.Frame()
	return inner, p
}

func TestAScrollAcrossAnotherKeepsItsBarInTheWindow(t *testing.T) {
	x, y := ggui.State(0.0), ggui.State(0.0)
	inner, p := panned(x, y)
	defer p.Close()

	// The inner scroll is as tall as its content, far taller than the
	// window; its bar is along the bottom of the window all the same.
	if inner.rect.Size != ggui.Sz(400, 5000) {
		t.Fatalf("the inner scroll is %v, want 400 by 5000", inner.rect.Size)
	}
	inWindow := func(when string) {
		t.Helper()
		hit := inner.thumbHit
		if hit.Size.W <= 0 || hit.Size.H <= 0 {
			t.Fatalf("%s: the bar has no thumb", when)
		}
		if bottom := hit.Origin.Y + hit.Size.H; bottom != 300 || hit.Origin.Y < 280 {
			t.Errorf("%s: the thumb is at %v, want it along the bottom of the window", when, hit)
		}
	}
	inWindow("at the top")
	p.Set(y, 1234)
	p.Frame()
	inWindow("scrolled down")
	p.Set(y, 4700) // the end: the content's own bottom edge is the window's
	p.Frame()
	inWindow("at the end")

	// The thumb is where it is drawn: a drag along it pans the content.
	p.Set(y, 1234)
	p.Frame()
	grab := inner.thumbHit
	at := ggui.Pt(grab.Origin.X+grab.Size.W/2, grab.Origin.Y+grab.Size.H/2)
	p.Press(at)
	p.Move(at.Add(ggui.Pt(100, 0)))
	p.Release(at.Add(ggui.Pt(100, 0)))
	if got := p.Read(x); got <= 0 {
		t.Errorf("a drag of the thumb left the content at %v", got)
	}
	if got := p.Read(y); got != 1234 {
		t.Errorf("a drag of the horizontal thumb moved the content down to %v", got)
	}
}

func TestAScrollAcrossAnotherPansBothWays(t *testing.T) {
	x, y := ggui.State(0.0), ggui.State(0.0)
	_, p := panned(x, y)
	defer p.Close()
	// A trackpad's diagonal scroll moves each scroll along its own axis.
	p.ScrollPixels(ggui.Pt(200, 150), ggui.Pt(-30, -50), ggui.Mods{})
	p.Frame()
	if gx, gy := p.Read(x), p.Read(y); gx != 30 || gy != 50 {
		t.Errorf("a diagonal scroll panned to (%v, %v), want (30, 50)", gx, gy)
	}
	// Both offsets are bindings: a place is set in one turn.
	p.Do(func(u ggui.UI) { u.Set(x, 700); u.Set(y, 1200) })
	p.Frame()
	if gx, gy := p.Read(x), p.Read(y); gx != 700 || gy != 1200 {
		t.Errorf("set to (700, 1200), the content is at (%v, %v)", gx, gy)
	}
}

// A scroll bounded across its axis keeps its bar on its own edge, inside
// another scroll or not: a strip of cards in a page that scrolls.
func TestABoundedScrollKeepsItsBarOnItsOwnEdge(t *testing.T) {
	strip := Scroll(Box(EmptyBox()).Size(2000, 100)).Horizontal()
	page := Scroll(Column(Box(EmptyBox()).Size(10, 250), Box(strip).Height(100), Box(EmptyBox()).Size(10, 900)))
	p := ggui.NewProbe(page, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	// The strip is at 250 to 350, cut by the window at 300.
	if got := strip.thumbHit; got.Origin.Y+got.Size.H != 350 {
		t.Errorf("the strip's thumb is at %v, want it on the strip's own bottom edge at 350", got)
	}
}

func TestAVerticalScrollAcrossAHorizontalOne(t *testing.T) {
	inner := Scroll(Box(EmptyBox()).Size(2000, 5000))
	p := ggui.NewProbe(Scroll(inner).Horizontal().Offset(500), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	hit := inner.thumbHit
	if right := hit.Origin.X + hit.Size.W; right != 400 || hit.Size.W <= 0 {
		t.Errorf("the thumb is at %v, want it along the right of the window", hit)
	}
}

// In a window, where a scroll's move is painted within its viewport
// alone, the inner bar follows the outer scroll's moves frame by frame.
func TestTheBarAcrossFollowsTheOuterScrollInAWindow(t *testing.T) {
	inner := Scroll(Box(EmptyBox()).Size(2000, 5000)).Horizontal()
	p := ggui.NewWindowProbe(func() ggui.Widget { return Scroll(inner) }, ggui.Sz(400, 300))
	defer p.Close()
	p.Step(0)
	for i := range 6 {
		p.Scroll(ggui.Pt(200, 150), ggui.Pt(0, -30))
		for range 20 { // a wheel's notch eases
			p.Step(frameTime)
		}
		hit := inner.thumbHit
		if bottom := hit.Origin.Y + hit.Size.H; bottom != 300 || hit.Size.W <= 0 {
			t.Fatalf("after %d notches the thumb is at %v, want it along the bottom of the window", i+1, hit)
		}
	}
	if inner.rect.Origin.Y >= 0 {
		t.Fatalf("the outer scroll did not move: the inner one is painted at %v", inner.rect.Origin)
	}
	// And it is grabbed there.
	grab := inner.thumbHit
	at := ggui.Pt(grab.Origin.X+grab.Size.W/2, grab.Origin.Y+grab.Size.H/2)
	p.Press(at)
	p.Step(frameTime)
	p.Move(at.Add(ggui.Pt(80, 0)))
	p.Step(frameTime)
	p.Release(at.Add(ggui.Pt(80, 0)))
	p.Step(frameTime)
	if inner.position() <= 0 {
		t.Errorf("a drag of the thumb left the content at %v", inner.position())
	}
}
