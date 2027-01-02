package ggui_test

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestCanvasLoopCoverParity(t *testing.T) {
	size := ggui.Sz(180, 80)
	box := ggui.Rct(ggui.Pt(20, 20), ggui.Sz(140, 40))
	at := func(x, y float64) ggui.Rect { return ggui.Rct(ggui.Pt(x, y), ggui.Sz(2, 2)) }
	paint := func(fn func(*ggui.Canvas, ggui.Rect)) ggui.Widget {
		return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Max() }, fn)
	}
	border := paint(func(c *ggui.Canvas, r ggui.Rect) {
		c.StrokeRounded(r, ggui.AllCorners(20), 2, color.Black)
	})
	rtl := ggui.Directionality(ggui.DirRTL, widget.Text("שלום abc").Size(16))
	gradient := ggui.LinearGradient(0, ggui.Stops(color.Black, color.White)...)
	clearGradient := ggui.LinearGradient(0, ggui.Stops(nil, color.Transparent)...)
	var path ggui.Path
	path.RoundRect(box, 4)
	src := ggfx.NewImage(4, 4)
	defer src.Deallocate()
	long := widget.RichText(widget.Span(strings.Repeat("abc\n", 100)).Gradient(gradient))
	clipped := ggui.FromFuncs(long.Layout, func(c *ggui.Canvas, r ggui.Rect) {
		long.Paint(c.Clip(r), r)
	})
	shadow := ggui.ShadowStyle{Color: color.Black, Offset: ggui.Pt(0, 40), Blur: 4}
	img := ggfx.NewImage(int(size.W), int(size.H))
	defer img.Deallocate()

	for _, tc := range []struct {
		name  string
		child ggui.Widget
		watch ggui.Rect
		want  bool
	}{
		{"RTL/right", rtl, at(156, 25), true},
		{"RTL/left", rtl, at(21, 25), false},
		{"gradient", widget.Text("abc").Gradient(gradient), at(21, 25), true},
		{"gradient/rect", paint(func(c *ggui.Canvas, r ggui.Rect) { c.FillGradientRect(r, gradient) }), box, true},
		{"gradient/rounded", paint(func(c *ggui.Canvas, r ggui.Rect) { c.FillGradientRounded(r, ggui.AllCorners(4), gradient) }), box, true},
		{"gradient/path", paint(func(c *ggui.Canvas, r ggui.Rect) { c.FillGradientPath(&path, r, gradient) }), box, true},
		{"image/untinted", paint(func(c *ggui.Canvas, r ggui.Rect) { c.DrawImage(src, r, ggui.ImageOptions{}) }), box, true},
		{"image/tinted", paint(func(c *ggui.Canvas, r ggui.Rect) {
			c.DrawImage(src, r, ggui.ImageOptions{Tint: color.Black, Radius: 2})
		}), box, true},
		{"transparent/tint", paint(func(c *ggui.Canvas, r ggui.Rect) { c.DrawImage(src, r, ggui.ImageOptions{Tint: color.Transparent}) }), box, false},
		{"transparent/gradient", paint(func(c *ggui.Canvas, r ggui.Rect) { c.FillGradientRect(r, clearGradient) }), box, false},
		{"transparent/gradient-path", paint(func(c *ggui.Canvas, r ggui.Rect) { c.FillGradientPath(&path, r, clearGradient) }), box, false},
		{"transparent/gradient-text", widget.Text("abc").Gradient(clearGradient), box, false},
		{"transparent/gradient-rich", widget.RichText(widget.Span("abc").Gradient(clearGradient)), box, false},
		{"outline/overhang", widget.Text("abc").Outline(16, color.Black), at(5, 25), true},
		{"shadow/offset", widget.Text("abc").Color(color.Transparent).Shadow(shadow), at(21, 65), true},
		{"shadow/transparent-fill", widget.Text("abc").Color(color.Transparent).Shadow(shadow), at(21, 25), false},
		{"shadow/gap", widget.Text("abc").Size(10).Shadow(shadow), at(21, 43), false},
		{"corner/arc", border, at(25, 25), true},
		{"corner/hollow", border, at(32, 32), false},
		{"transparent/text", widget.Text("abc").Color(color.Transparent), box, false},
		{"transparent/effects", widget.Text("abc").Color(color.Transparent).Outline(2, color.Transparent), box, false},
		{"transparent/rich", widget.RichText(widget.Span("abc").Color(color.Transparent)), box, false},
		{"rich", widget.RichText(widget.Span("abc").Color(color.Black)), box, true},
		{"rich/shadow", widget.RichText(widget.Span("abc").Shadow(shadow)), at(21, 65), true},
		{"rich/shadow-only", widget.RichText(widget.Span(""), widget.Span("abc").Color(color.Transparent).Shadow(shadow)), at(21, 25), false},
		{"rich/shadow-override", widget.Text("abc").Selectable().Shadow(shadow).BindColor(ggui.State[color.Color](color.Transparent)), at(21, 25), false},
		{"rich/background", widget.RichText(widget.Span("abc").Color(color.Transparent).Background(color.Black)), box, true},
		{"rich/border", widget.RichText(widget.Span("abc").Color(color.Transparent).Border(2, color.Black)), box, true},
		{"rich/clipped-long", clipped, at(21, 25), true},
		{"style/default", paint(func(c *ggui.Canvas, r ggui.Rect) { c.DrawTextStyle("abc", ggui.TextStyle{}, r.Origin) }), box, true},
		{"cells/default", paint(func(c *ggui.Canvas, r ggui.Rect) { c.DrawTextCells("abc", ggui.TextStyle{}, r.Origin, 8) }), box, true},
		{"text/ink", paint(func(c *ggui.Canvas, r ggui.Rect) { c.DrawText("abc", nil, 16, r.Origin, color.Black) }), box, true},
		{"text/space", paint(func(c *ggui.Canvas, r ggui.Rect) { c.DrawText("   ", nil, 16, r.Origin, color.Black) }), box, false},
		{"style/space", paint(func(c *ggui.Canvas, r ggui.Rect) { c.DrawTextStyle("   ", ggui.TextStyle{}, r.Origin) }), box, false},
		{"cells/space", paint(func(c *ggui.Canvas, r ggui.Rect) { c.DrawTextCells("   ", ggui.TextStyle{}, r.Origin, 8) }), box, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := func(target *ggfx.Image) ggui.Rect {
				t.Helper()
				var painted bool
				var bounds ggui.Rect
				root := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
					ggui.MeasureWidget(tc.child, ggui.Tight(box.Size), env)
					return c.Max()
				}, func(c *ggui.Canvas, _ ggui.Rect) {
					painted = true
					if c.Image != target {
						t.Fatalf("unexpected Canvas.Image for image=%v", target != nil)
					}
					var covered bool
					covered, bounds = ggui.WatchLoopForTest(c, tc.watch, tc.child, box)
					if covered && bounds.Empty() {
						t.Error("covered the loop without recording any drawing bounds")
					}
					if covered != tc.want {
						t.Errorf("image=%v covered=%v, want %v", target != nil, covered, tc.want)
					}
				})
				p := ggui.NewProbe(root, size)
				defer p.Close()
				if target == nil {
					p.Frame()
				} else {
					p.Draw(target)
				}
				if !painted {
					t.Fatal("probe did not paint")
				}
				return bounds
			}
			headless, gpu := run(nil), run(img)
			if headless != gpu {
				t.Errorf("paint bounds differ, Frame=%v Draw=%v", headless, gpu)
			}
		})
	}
}

func TestInvisibleTextEffectsSkipMask(t *testing.T) {
	offscreen := ggui.ShadowStyle{Color: color.Black, Offset: ggui.Pt(300, 0)}
	clearGradient := ggui.LinearGradient(0, ggui.Stops(nil, color.Transparent)...)
	img := ggfx.NewImage(180, 80)
	defer img.Deallocate()
	for _, w := range []ggui.Widget{
		widget.Text("abc").Color(color.Transparent).Shadow(offscreen),
		widget.RichText(widget.Span("abc").Color(color.Transparent).Shadow(offscreen)),
		widget.Text("abc").Gradient(clearGradient),
		widget.RichText(widget.Span("abc").Gradient(clearGradient)),
	} {
		p := ggui.NewProbe(w, ggui.Sz(180, 80))
		p.Draw(img)
		n := p.Layers()
		p.Close()
		if n != 0 {
			t.Errorf("%T allocated %d mask layers for invisible effects", w, n)
		}
	}
}

func TestRichTextDecorationsCoverCaret(t *testing.T) {
	// Glyphs alone cannot hide a caret. Each decoration must paint its
	// own fill in both passes, including the gradient effect path.
	grad := ggui.LinearGradient(0, ggui.Stops(color.Black, color.White)...)
	img := ggfx.NewImage(180, 80)
	defer img.Deallocate()
	for _, span := range []widget.TextSpan{widget.Span("abc").Underline(), widget.Span("abc").Strike().Gradient(grad)} {
		child := widget.RichText(span)
		paints := 0
		root := ggui.FromFuncs(child.Layout, func(c *ggui.Canvas, r ggui.Rect) {
			paints++
			c.ReportCaret(r)
			c.Paint(child, r)
			if _, visible := c.CaretRect(); visible {
				t.Errorf("decoration left caret visible with image=%v", c.Image != nil)
			}
		})
		p := ggui.NewProbe(root, ggui.Sz(180, 80))
		p.Frame()
		p.Draw(img)
		p.Close()
		if paints < 2 {
			t.Fatalf("expected both passes, got %d", paints)
		}
	}
}
