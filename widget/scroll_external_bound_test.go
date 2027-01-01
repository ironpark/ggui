package widget

import (
	"math"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func checkExternalOffset(t *testing.T, s *ScrollWidget, want float64) {
	t.Helper()
	if got := s.rawPosition(); got != want {
		t.Fatalf("bound offset = %v, want %v", got, want)
	}
	if p := &s.phys; p.animating || p.stepping || p.relaxing || p.over != 0 || p.settle {
		t.Fatalf("motion survived external write: animating=%v stepping=%v relaxing=%v over=%v settle=%v",
			p.animating, p.stepping, p.relaxing, p.over, p.settle)
	}
}

func TestScrollExternalOffsetStopsWheel(t *testing.T) {
	for _, mode := range []string{"layout", "rebuild", "next notch"} {
		t.Run(mode, func(t *testing.T) {
			off, version := ggui.State(0.0), ggui.State(0)
			var s *ScrollWidget
			p := ggui.NewProbe(ggui.View(version, func(int) ggui.Widget {
				s = Scroll(EmptyBox().Size(100, 1000)).Key("list").BindOffset(off).Speed(100)
				return ggui.Provide(ggui.ReducedMotionKey, false, s)
			}), ggui.Sz(100, 100))
			defer p.Close()
			p.Advance(0)
			notch := func(ggui.UI) {
				s.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, ScrollStep: true, Scroll: ggui.Pt(0, -1)})
			}
			p.Do(notch)
			p.Advance(40 * time.Millisecond)
			if got := s.position(); !s.phys.animating || got <= 0 || got >= 100 {
				t.Fatalf("expected wheel easing between 0 and 100, got %v", got)
			}
			prev := s
			reactive.Set(off, 310)
			switch mode {
			case "rebuild":
				reactive.Set(version, 1)
			case "next notch":
				p.Do(notch) // before Layout or Paint can observe the write
				if got := s.phys.anim.Target(); got != 410 {
					t.Fatalf("next notch heads to %v, want 410", got)
				}
				p.Advance(time.Second)
				if got := s.position(); got != 410 {
					t.Fatalf("next notch landed at %v, want 410", got)
				}
				return
			}
			p.Advance(20 * time.Millisecond)
			if mode == "rebuild" && (s == prev || s.adoptedAtEnd == nil) {
				t.Fatal("expected a rebuilt scroll to adopt the old one")
			}
			checkExternalOffset(t, s, 310)
			p.Advance(time.Second)
			checkExternalOffset(t, s, 310)
		})
	}
}

func TestScrollExternalOffsetUsesBindingIdentity(t *testing.T) {
	type wrapped struct {
		ggui.Binding[float64]
		data []byte
	}
	off := ggui.State(0.0)
	s := Scroll(EmptyBox().Size(100, 1000)).BindOffset(wrapped{Binding: off})
	size := s.Layout(ggui.Loose(ggui.Sz(100, 100)), ggui.Env{})
	paint := func() { s.Paint(nil, ggui.Rct(ggui.Point{}, size)) }
	s.wheelStep(-100)
	reactive.Set(off, 0)
	s.BindOffset(wrapped{Binding: off})
	s.wheelStep(-100)
	if got := s.phys.anim.Target(); got != 200 {
		t.Fatalf("same binding, same value: wheel target = %v, want 200", got)
	}
	reactive.Set(off, 45)
	paint()
	checkExternalOffset(t, s, 45)
	for _, v := range []float64{45, 35} {
		s.wheelStep(-100)
		s.BindOffset(ggui.State(v))
		paint()
		checkExternalOffset(t, s, v)
	}
}

func TestScrollExternalOffsetInlineBindAndRoundingLens(t *testing.T) {
	off := ggui.State(0.0)
	bind := func() ggui.Binding[float64] {
		return ggui.Bind(func(r ggui.Read) float64 { return r.Get(off) }, func(u ggui.UI, v float64) { u.Set(off, v) })
	}
	for _, mode := range []string{"inline", "lens"} {
		t.Run(mode, func(t *testing.T) {
			reactive.Set(off, 0)
			offset := off.Lens(func(v float64) float64 { return v }, func(_, v float64) float64 { return math.Round(v) })
			s := Scroll(EmptyBox().Size(100, 1000)).BindOffset(offset)
			if mode == "inline" {
				s.BindOffset(bind())
			}
			p := ggui.NewProbe(s, ggui.Sz(100, 100))
			defer p.Close()
			p.Advance(0)
			p.Do(func(ggui.UI) { s.wheelStep(-100) })
			p.Advance(40 * time.Millisecond)
			if mode == "inline" {
				s.BindOffset(bind())
			}
			p.Advance(time.Second)
			if got := s.position(); got != 100 {
				t.Fatalf("wheel stopped at %v, want 100", got)
			}
		})
	}
}

func TestScrollExternalOffsetStopsSettling(t *testing.T) {
	for _, mode := range []string{"waiting", "snap", "paging", "bounce"} {
		t.Run(mode, func(t *testing.T) {
			off := ggui.State(0.0)
			s := Scroll(EmptyBox().Size(100, 1000)).BindOffset(off)
			delta := -70.0
			switch mode {
			case "paging":
				s.Paging()
			case "bounce":
				s.Overscroll(OverscrollBounce)
				delta = 40
			default:
				s.Snap(50)
			}
			p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, false, s), ggui.Sz(100, 100))
			defer p.Close()
			p.Advance(0)
			p.ScrollPixels(ggui.Pt(50, 50), ggui.Pt(0, delta), ggui.Mods{})
			if !s.phys.settle {
				t.Fatal("expected pending settle")
			}
			if mode != "waiting" {
				p.Advance(scrollSettleDelay + time.Millisecond)
				if !s.phys.animating && !s.phys.relaxing {
					t.Fatal("expected active settling motion")
				}
			}
			reactive.Set(off, 213)
			p.Advance(10 * time.Millisecond)
			checkExternalOffset(t, s, 213)
			p.Advance(time.Second)
			checkExternalOffset(t, s, 213)
		})
	}
}

func TestScrollExternalOffsetBeforePaintClamp(t *testing.T) {
	for _, tc := range []struct{ raw, want float64 }{
		{math.NaN(), 0}, {math.Inf(-1), 0}, {math.Inf(1), 900}, {1200, 900},
	} {
		off := ggui.State(0.0)
		var painted ggui.Rect
		s := Scroll(probe(100, 1000, &painted)).BindOffset(off)
		size := s.Layout(ggui.Loose(ggui.Sz(100, 100)), ggui.Env{})
		s.wheelStep(-100) // no motion step or self-write yet
		reactive.Set(off, tc.raw)
		s.Paint(nil, ggui.Rct(ggui.Point{}, size)) // Layout was skipped
		checkExternalOffset(t, s, tc.want)
		if painted.Origin.Y != -tc.want {
			t.Fatalf("painted at %v after writing %v, want %v", painted.Origin.Y, tc.raw, -tc.want)
		}
	}
}

func TestScrollExternalOffsetOverridesFollowEnd(t *testing.T) {
	var sc ScrollController
	off, height := ggui.State(0.0), ggui.State(600.0)
	s := Scroll(ggui.View(height, func(h float64) ggui.Widget {
		return EmptyBox().Size(100, h)
	})).BindOffset(off).FollowEnd().Controller(&sc)
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.Advance(0)
	checkExternalOffset(t, s, 500)
	s.wheelStep(100)
	reactive.Set(off, 235)
	reactive.Set(height, 700)
	p.Advance(20 * time.Millisecond)
	checkExternalOffset(t, s, 235)
	p.Advance(time.Second)
	checkExternalOffset(t, s, 235)
	reactive.Set(off, 600)
	reactive.Set(height, 800)
	p.Frame()
	checkExternalOffset(t, s, 700)
	// Even within atEnd's rounding tolerance, an explicit scroll back wins.
	reactive.Set(off, 699.75)
	reactive.Set(height, 900)
	p.Frame()
	checkExternalOffset(t, s, 699.75)
	reactive.Set(off, 225)
	sc.JumpTo(800)
	reactive.Set(height, 1000)
	p.Frame()
	checkExternalOffset(t, s, 900)
}

func TestScrollExternalOffsetAfterEarlyJump(t *testing.T) {
	off := ggui.State(0.0)
	s := Scroll(EmptyBox().Size(100, 1000)).BindOffset(off).FollowEnd()
	s.jumpTo(300)
	reactive.Set(off, 135)
	p := ggui.NewProbe(s, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	checkExternalOffset(t, s, 135)
}

// A controller request applied in Layout is normally replayed at Adopt.
// A newer bound offset between Layout and Paint supersedes that replay too.
func TestScrollExternalOffsetAfterControllerLayout(t *testing.T) {
	var sc ScrollController
	off, version := ggui.State(0.0), ggui.State(0)
	p := ggui.NewProbe(ggui.View(version, func(n int) ggui.Widget {
		s := Scroll(EmptyBox().Size(100, 1000)).BindOffset(off).Key("list").Controller(&sc)
		if n == 1 {
			sc.ScrollTo(500)
		}
		return ggui.FromFuncs(s.Layout, func(dst *ggui.Canvas, r ggui.Rect) {
			if n == 1 && s.phys.applied != nil {
				reactive.Set(off, 235)
			}
			s.Paint(dst, r)
		})
	}), ggui.Sz(100, 100))
	defer p.Close()
	p.Advance(0)
	reactive.Set(version, 1)
	p.Frame()
	checkExternalOffset(t, sc.scroll, 235)
	p.Advance(time.Second)
	checkExternalOffset(t, sc.scroll, 235)
}

func TestScrollExternalOffsetClampedBeforeAdoption(t *testing.T) {
	for _, tc := range []struct{ raw, edge, notch float64 }{
		{math.NaN(), 0, -100}, {-10, 0, -100}, {math.Inf(-1), 0, -100},
		{math.Inf(1), 900, 100}, {1200, 900, 100},
	} {
		off := ggui.State(tc.edge)
		build := func() *ScrollWidget {
			return Scroll(EmptyBox().Size(100, 1000)).BindOffset(off)
		}
		old, next := build(), build()
		c := ggui.Loose(ggui.Sz(100, 100))
		old.Layout(c, ggui.Env{})
		old.wheelStep(tc.notch)
		reactive.Set(off, tc.raw)
		next.Layout(c, ggui.Env{}) // clamps back to what the old scroll saw
		next.Adopt(old)
		checkExternalOffset(t, next, tc.edge)
	}
}

func TestScrollExternalOffsetFollowEndAcrossRebuild(t *testing.T) {
	off, height := ggui.State(0.0), ggui.State(600.0)
	var sc ScrollController
	p := ggui.NewProbe(ggui.View(height, func(h float64) ggui.Widget {
		return Scroll(EmptyBox().Size(100, h)).BindOffset(off).FollowEnd().Controller(&sc)
	}), ggui.Sz(100, 100)).Strict()
	defer p.Close()
	p.Advance(0)
	checkExternalOffset(t, sc.scroll, 500)
	sc.ScrollTo(10)
	reactive.Set(off, 220)
	reactive.Set(height, 700)
	p.Advance(20 * time.Millisecond)
	checkExternalOffset(t, sc.scroll, 220)
	// Returning to the previous end as the content grows resumes following.
	reactive.Set(off, 600)
	reactive.Set(height, 800)
	p.Frame()
	checkExternalOffset(t, sc.scroll, 700)
	reactive.Set(off, 225)
	sc.JumpTo(700)
	reactive.Set(height, 900)
	p.Frame()
	checkExternalOffset(t, sc.scroll, 800)
}

func TestScrollExternalOffsetController(t *testing.T) {
	var sc ScrollController
	off := ggui.State(0.0)
	s := Scroll(EmptyBox().Size(100, 1000)).BindOffset(off).Controller(&sc)
	p := ggui.NewProbe(s, ggui.Sz(100, 100)).Strict()
	defer p.Close()
	sc.JumpTo(400)
	reactive.Set(off, 65)
	p.Advance(0)
	checkExternalOffset(t, s, 65)
	sc.ScrollTo(600)
	reactive.Set(off, 160)
	sc.ScrollBy(50)
	p.Advance(time.Second)
	if got := sc.Offset(); got != 210 {
		t.Fatalf("ScrollBy landed at %v, want 210", got)
	}
}

func TestScrollExternalOffsetCancelsKey(t *testing.T) {
	for _, mode := range []string{"controller", "posted", "virtual"} {
		t.Run(mode, func(t *testing.T) {
			items := make([]int, 100)
			for i := range items {
				items[i] = i
			}
			list := VirtualList(ggui.State(items), func(i int) int { return i }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
				return EmptyBox().Size(100, 20)
			})
			off := ggui.State(0.0)
			s := Scroll(list).BindOffset(off)
			var sc ScrollController
			if mode == "virtual" {
				list.EstimatedExtent(20)
			} else {
				list.ItemExtent(20)
				s.Controller(&sc)
			}
			p := ggui.NewProbe(s, ggui.Sz(100, 100)).Strict()
			defer p.Close()
			p.Advance(0)
			if mode == "virtual" {
				if !list.ScrollToKey(80) {
					t.Fatal("failed to request virtual row")
				}
			} else {
				sc.ScrollToKey(80)
			}
			if mode != "controller" {
				p.Frame() // placeKey posts its move for the next frame
			}
			reactive.Set(off, 135)
			p.Advance(20 * time.Millisecond)
			checkExternalOffset(t, s, 135)
			if s.keyPending() {
				t.Fatal("stale key lookup survived external offset")
			}
			p.Advance(time.Second)
			checkExternalOffset(t, s, 135)
		})
	}
}
