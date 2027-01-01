package widget_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestTextWidgetRasterizeMatchesLayoutScaleAndSkipsUnsupported(t *testing.T) {
	t.Parallel()
	txt := widget.Text("Hello shimmer").Size(14).Ellipsis()
	sz := txt.Layout(ggui.Loose(ggui.Sz(200, 40)), ggui.Env{})
	if sz.W <= 0 || sz.H <= 0 {
		t.Fatalf("layout size = %v", sz)
	}

	for _, scale := range []float64{1, 2} {
		img := txt.Rasterize(sz, scale, color.White)
		if img == nil {
			t.Fatalf("scale=%v: Rasterize returned nil", scale)
		}
		wantW := int(math.Ceil(sz.W * scale))
		wantH := int(math.Ceil(sz.H * scale))
		if img.Bounds().Dx() != wantW || img.Bounds().Dy() != wantH {
			t.Fatalf("scale=%v: bounds = %v, want %dx%d", scale, img.Bounds(), wantW, wantH)
		}
		drawn := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				drawn++
			}
		}
		if drawn == 0 {
			t.Fatalf("scale=%v: Rasterize produced an empty image", scale)
		}
	}

	// Empty, rich, RTL/bidi, and effect-styled text return nil so callers fall back.
	empty := widget.Text("")
	empty.Layout(ggui.Loose(ggui.Sz(100, 40)), ggui.Env{})
	if empty.Rasterize(ggui.Sz(100, 20), 1, color.White) != nil {
		t.Fatal("empty text should return nil")
	}

	rtl := widget.Text("שלום")
	rtlSz := rtl.Layout(ggui.Loose(ggui.Sz(100, 40)), ggui.Env{}.With(ggui.DirectionKey, ggui.DirRTL))
	if rtl.Rasterize(rtlSz, 1, color.White) != nil {
		t.Fatal("RTL/bidi text should return nil")
	}

	outlined := widget.Text("Hello").Outline(1, color.Black)
	outSz := outlined.Layout(ggui.Loose(ggui.Sz(100, 40)), ggui.Env{})
	if outlined.Rasterize(outSz, 1, color.White) != nil {
		t.Fatal("outlined text should return nil")
	}

	// Non-finite and oversized dimensions return nil cleanly without panicking.
	for _, bad := range []ggui.Size{
		ggui.Sz(math.NaN(), 20),
		ggui.Sz(math.Inf(1), 20),
		ggui.Sz(20, math.Inf(1)),
		ggui.Sz(65536, 65536),
		ggui.Sz(16384, 16384),
	} {
		if got := txt.Rasterize(bad, 1, color.White); got != nil {
			t.Fatalf("Rasterize(%v) = non-nil, want nil", bad)
		}
	}
}
