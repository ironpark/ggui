package pixeltest_test

import (
	"fmt"
	"image/color"
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/dev/uitest"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// besideWebView is a window whose tree paint draws, showing underlay web
// views, once their slots have settled.
func besideWebView(tb testing.TB, size ggui.Size, build func() ggui.Widget) *ggui.WindowProbe {
	tb.Helper()
	p := ggui.NewWindowProbe(build, size)
	tb.Cleanup(p.Close)
	p.SetWebViewDriver(webview.NewMockDriver(webview.RenderUnderlay))
	for range 5 {
		p.Step(16 * time.Millisecond)
	}
	return p
}

func newPage(tb testing.TB) ggui.Widget {
	ctrl := ggui.NewWebViewController(ggui.WebViewConfig{InitialURL: "http://a.localhost/"})
	tb.Cleanup(ctrl.Close)
	return ggui.WebView(ctrl)
}

func wholeWindow(paint func(*ggui.Canvas)) ggui.Widget {
	return ggui.FromFuncs(
		func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Max() },
		func(c *ggui.Canvas, _ ggui.Rect) { paint(c) },
	)
}

// A repaint beside a mounted web view paints what was asked for alone, even
// near enough for the slot's widget to be painted again, and leaves the hole
// and what covers it be. One that reaches the slot paints whole, saying why.
func TestRepaintBesideAWebViewIsPainted(t *testing.T) {
	for _, tc := range []struct {
		gap  float64 // from the spot repainted to the page
		want ggui.FramePaint
	}{
		{60, ggui.FramePartial},
		{20, ggui.FramePartial},
		{12, ggui.FramePartial},
		{0, ggui.FrameWhole},
		{-10, ggui.FrameWhole},
	} {
		t.Run(fmt.Sprintf("gap=%v", tc.gap), func(t *testing.T) {
			page, shade := newPage(t), uint8(0)
			spot := ggui.Rct(ggui.Pt(100-tc.gap-20, 60), ggui.Sz(20, 20))
			p := besideWebView(t, ggui.Sz(600, 400), func() ggui.Widget {
				return wholeWindow(func(c *ggui.Canvas) {
					c.Paint(page, ggui.Rct(ggui.Pt(100, 50), ggui.Sz(400, 300)))
					c.FillRect(spot, color.NRGBA{shade, 200, 90, 255})
					c.FillRect(ggui.Rct(ggui.Pt(200, 120), ggui.Sz(150, 100)), red)
				})
			})
			before := uitest.RenderWindow(p)
			refused := framestats.ReadReport().Refusals["native view"]
			shade = 50
			p.Window().RepaintRect(spot)
			if fr := p.Step(16 * time.Millisecond); fr.Painted != tc.want {
				t.Errorf("painted %v, want %v", fr.Painted, tc.want)
			}
			if said := framestats.ReadReport().Refusals["native view"] > refused; said != (tc.want == ggui.FrameWhole) {
				t.Errorf("gave the native view as why it painted whole: %v", said)
			}
			after := uitest.RenderWindow(p)
			if got := after.RGBAAt(int(spot.Origin.X)+10, 70); got.R != 50 {
				t.Errorf("the spot is %v, want it repainted", got)
			}
			for what, at := range map[string][2]int{"hole": {450, 300}, "cover": {250, 150}} {
				if got, want := after.RGBAAt(at[0], at[1]), before.RGBAAt(at[0], at[1]); got != want {
					t.Errorf("the %s is %v, was %v", what, got, want)
				}
			}
			if a := after.RGBAAt(450, 300).A; a != 0 {
				t.Errorf("the hole has alpha %d", a)
			}
		})
	}
}

// A web view that a repaint alone brings into view is attached, whether or
// not another is mounted.
func TestAWebViewARepaintBringsInIsAttached(t *testing.T) {
	for _, beside := range []bool{false, true} {
		t.Run(fmt.Sprintf("beside=%v", beside), func(t *testing.T) {
			first, second, shown := newPage(t), newPage(t), false
			area := ggui.Rct(ggui.Pt(20, 50), ggui.Sz(150, 100))
			p := besideWebView(t, ggui.Sz(600, 400), func() ggui.Widget {
				return wholeWindow(func(c *ggui.Canvas) {
					if beside {
						c.Paint(first, ggui.Rct(ggui.Pt(400, 50), ggui.Sz(150, 300)))
					}
					if shown {
						c.Paint(second, area)
					}
				})
			})
			shown = true
			p.Window().RepaintRect(area)
			for range 5 {
				p.Step(16 * time.Millisecond)
			}
			if got := uitest.RenderWindow(p).RGBAAt(60, 80); got.A != 0 {
				t.Errorf("the slot shows %v, want a hole", got)
			}
		})
	}
}

type takesPointer struct{}

func (takesPointer) HandlePointer(ggui.PointerEvent) bool { return true }

// Two of the same window go through the same random events: a page mounting,
// unmounting and resizing, a menu over it, and repaints beside it and across
// its edge. One is always painted whole, and the other must match it after
// every frame, in pixels, pass-through and opacity.
func TestRepaintsBesideAWebViewMatchWhole(t *testing.T) {
	kinds := map[ggui.FramePaint]int{}
	for seed := range int64(12) {
		type window struct {
			*ggui.WindowProbe
			page, menu, small *ggui.StateValue[bool]
			side, edge        int
		}
		var (
			spot = ggui.Rct(ggui.Pt(10, 10), ggui.Sz(20, 20))
			bar  = ggui.Rct(ggui.Pt(95, 200), ggui.Sz(20, 20))
			menu = ggui.Rct(ggui.Pt(60, 120), ggui.Sz(150, 100))
		)
		open := func() *window {
			w := &window{page: ggui.State(true), menu: ggui.State(false), small: ggui.State(false)}
			page := newPage(t)
			w.WindowProbe = besideWebView(t, ggui.Sz(600, 400), func() ggui.Widget {
				return wholeWindow(func(c *ggui.Canvas) {
					c.FillRect(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(90, 400)), blue)
					c.FillRect(spot, color.NRGBA{uint8(w.side * 7), 200, 90, 255})
					if reactive.Get(w.page) {
						size := ggui.Sz(400, 300)
						if reactive.Get(w.small) {
							size = ggui.Sz(300, 200)
						}
						c.Paint(page, ggui.Rct(ggui.Pt(100, 50), size))
					}
					c.FillRect(bar, color.NRGBA{200, uint8(w.edge * 11), 90, 255})
					if reactive.Get(w.menu) {
						c.FillRect(menu, color.NRGBA{30, uint8(w.edge * 5), 30, 240})
						c.HitPointer(menu, takesPointer{})
					}
				})
			})
			return w
		}
		whole, w := open(), open()
		rng := rand.New(rand.NewSource(seed))
		for step := range 60 {
			ev, on := rng.Intn(10), rng.Intn(2) == 0
			for _, w := range []*window{whole, w} {
				switch ev {
				case 0:
					ggui.RunAction(ggui.SetTo(w.page, on))
				case 1:
					ggui.RunAction(ggui.SetTo(w.menu, on))
				case 2:
					ggui.RunAction(ggui.SetTo(w.small, on))
				case 3:
					w.edge++
					for _, r := range []ggui.Rect{bar, spot, menu} {
						w.Window().RepaintRect(r)
					}
				default:
					w.side++
					w.Window().RepaintRect(spot)
				}
			}
			whole.Window().RepaintRect(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(600, 400)))
			whole.Step(16 * time.Millisecond)
			painted := w.Step(16 * time.Millisecond).Painted
			kinds[painted]++
			if !slices.Equal(uitest.RenderWindow(whole.WindowProbe).Pix, uitest.RenderWindow(w.WindowProbe).Pix) {
				t.Fatalf("seed %d step %d event %d: pixels differ from whole, painted %v", seed, step, ev, painted)
			}
			if got, want := w.WebViewPassThrough(), whole.WebViewPassThrough(); !slices.Equal(got, want) {
				t.Fatalf("seed %d step %d event %d: pass-through %v, whole %v", seed, step, ev, got, want)
			}
			if got, want := w.WebViewOpaque(), whole.WebViewOpaque(); got != want {
				t.Fatalf("seed %d step %d event %d: opaque %v, whole %v", seed, step, ev, got, want)
			}
		}
	}
	if kinds[ggui.FramePartial] <= kinds[ggui.FrameWhole] {
		t.Errorf("frames %v, want most painted in part", kinds)
	}
}

// A sidebar one spot of which repaints each frame, beside a page that never
// changes.
func BenchmarkRepaintBesideWebView(b *testing.B) {
	for _, web := range []bool{false, true} {
		b.Run(fmt.Sprintf("web=%v", web), func(b *testing.B) {
			var rows []ggui.Widget
			for i := range 60 {
				rows = append(rows, widget.Text(fmt.Sprintf("Row %d of the sidebar", i)).Size(11))
			}
			var page ggui.Widget = widget.EmptyBox().Fill(color.Black)
			if web {
				page = newPage(b)
			}
			p := besideWebView(b, ggui.Sz(1440, 900), func() ggui.Widget {
				return widget.Row(widget.Box(widget.Column(rows...)).Width(300), widget.Expanded(page)).Stretch()
			})
			whole := 0
			for b.Loop() {
				p.Window().RepaintRect(ggui.Rct(ggui.Pt(10, 10), ggui.Sz(20, 20)))
				if p.Step(16*time.Millisecond).Painted == ggui.FrameWhole {
					whole++
				}
			}
			b.ReportMetric(float64(whole)/float64(b.N), "whole/frame")
		})
	}
}
