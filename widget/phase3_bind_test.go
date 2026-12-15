package widget

import (
	"image/color"
	"testing"
	"time"
	"unsafe"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func assertBindPanics(t *testing.T, label string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", label)
		}
	}()
	fn()
}

func TestPhase3BindNilPanics(t *testing.T) {
	t.Parallel()
	var nilFloatSrc *ggui.StateValue[float64]
	var nilInsetsSrc *ggui.StateValue[ggui.EdgeInsets]

	assertBindPanics(t, "Box.BindBorderWidth(nil)", func() { EmptyBox().BindBorderWidth(nil) })
	assertBindPanics(t, "Box.BindBorderWidth(typedNil)", func() { EmptyBox().BindBorderWidth(nilFloatSrc) })
	assertBindPanics(t, "Box.BindPadding(nil)", func() { EmptyBox().BindPadding(nil) })
	assertBindPanics(t, "Box.BindPadding(typedNil)", func() { EmptyBox().BindPadding(nilInsetsSrc) })
	assertBindPanics(t, "Text.BindSize(nil)", func() { Text("hello").BindSize(nil) })
	assertBindPanics(t, "Text.BindSize(typedNil)", func() { Text("hello").BindSize(nilFloatSrc) })
	assertBindPanics(t, "AnimatedBox.BindBorderWidth(nil)", func() { AnimatedBox().BindBorderWidth(nil) })
	assertBindPanics(t, "AnimatedBox.BindBorderWidth(typedNil)", func() { AnimatedBox().BindBorderWidth(nilFloatSrc) })
}

func TestPhase3WidgetStructSizeLimits(t *testing.T) {
	t.Parallel()
	if got := unsafe.Sizeof(BoxWidget{}); got > 288 {
		t.Fatalf("BoxWidget size = %d bytes, want <= 288", got)
	}
	if got := unsafe.Sizeof(TextWidget{}); got > 576 {
		t.Fatalf("TextWidget size = %d bytes, want <= 576", got)
	}
}

func TestPhase3BoxBindBorderWidth(t *testing.T) {
	t.Parallel()

	bwSig := ggui.State(2.0)
	red := color.NRGBA{R: 220, G: 30, B: 30, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	var childRect ggui.Rect
	box := Box(probe(60, 30, &childRect)).
		Pad(4).
		Fill(white).
		Border(1, red).
		BindBorderWidth(bwSig)

	p := ggui.NewProbe(Column(box), ggui.Sz(200, 120))
	defer p.Close()

	img := ggfx.NewImage(200, 120)
	defer img.Deallocate()
	p.Draw(img)

	// Initial: child 60x30 + pad 4*2 + border 2*2 = 72x42; child at (6, 6).
	if childRect != ggui.Rct(ggui.Pt(6, 6), ggui.Sz(60, 30)) {
		t.Fatalf("initial childRect = %+v, want (6,6) 60x30", childRect)
	}
	if box.renderSize != ggui.Sz(72, 42) || box.borderWidth != 2 {
		t.Fatalf("initial renderSize = %+v borderWidth = %v, want 72x42 / 2", box.renderSize, box.borderWidth)
	}

	// Update bound border width to 8 -> outer 84x54, child at (12, 12).
	reactive.Set(bwSig, 8)
	p.Draw(img)
	if childRect != ggui.Rct(ggui.Pt(12, 12), ggui.Sz(60, 30)) {
		t.Fatalf("after BindBorderWidth(8): childRect = %+v, want (12,12) 60x30", childRect)
	}
	if box.renderSize != ggui.Sz(84, 54) || box.borderWidth != 8 {
		t.Fatalf("after BindBorderWidth(8): renderSize = %+v borderWidth = %v, want 84x54 / 8", box.renderSize, box.borderWidth)
	}
	if ib := box.InspectBox(box.renderSize); ib.Border != 8 || ib.Content != ggui.Sz(60, 30) {
		t.Fatalf("InspectBox = %+v, want Border=8 Content=60x30", ib)
	}

	// Update bound border width to 0 -> outer 68x38, child at (4, 4).
	reactive.Set(bwSig, 0)
	p.Draw(img)
	if childRect != ggui.Rct(ggui.Pt(4, 4), ggui.Sz(60, 30)) {
		t.Fatalf("after BindBorderWidth(0): childRect = %+v, want (4,4) 60x30", childRect)
	}
	if box.renderSize != ggui.Sz(68, 38) || box.borderWidth != 0 {
		t.Fatalf("after BindBorderWidth(0): renderSize = %+v borderWidth = %v, want 68x38 / 0", box.renderSize, box.borderWidth)
	}

	// Static Border(3, red) detaches BindBorderWidth.
	box.Border(3, red)
	p.Frame()
	if childRect != ggui.Rct(ggui.Pt(7, 7), ggui.Sz(60, 30)) {
		t.Fatalf("after static Border(3): childRect = %+v, want (7,7) 60x30", childRect)
	}
	reactive.Set(bwSig, 15)
	p.Frame()
	if childRect != ggui.Rct(ggui.Pt(7, 7), ggui.Sz(60, 30)) || box.borderWidth != 3 {
		t.Fatalf("after detached signal change: childRect = %+v borderWidth = %v, want (7,7) 60x30 / 3", childRect, box.borderWidth)
	}
}

func TestPhase3BoxBindPadding(t *testing.T) {
	t.Parallel()

	padSig := ggui.State(ggui.Insets(6))
	var childRect ggui.Rect
	box := Box(probe(50, 20, &childRect)).BindPadding(padSig)

	p := ggui.NewProbe(Column(box), ggui.Sz(200, 120))
	defer p.Close()
	p.Frame()

	if childRect != ggui.Rct(ggui.Pt(6, 6), ggui.Sz(50, 20)) {
		t.Fatalf("initial childRect = %+v, want (6,6) 50x20", childRect)
	}
	if box.renderSize != ggui.Sz(62, 32) {
		t.Fatalf("initial renderSize = %+v, want 62x32", box.renderSize)
	}

	// Asymmetric EdgeInsets update.
	reactive.Set(padSig, ggui.EdgeInsets{Top: 10, Right: 12, Bottom: 14, Left: 16})
	p.Frame()
	if childRect != ggui.Rct(ggui.Pt(16, 10), ggui.Sz(50, 20)) {
		t.Fatalf("after BindPadding update: childRect = %+v, want (16,10) 50x20", childRect)
	}
	if box.renderSize != ggui.Sz(50+16+12, 20+10+14) {
		t.Fatalf("after BindPadding update: renderSize = %+v, want 78x44", box.renderSize)
	}

	// Static Pad detaches BindPadding.
	box.Pad(2)
	p.Frame()
	if childRect != ggui.Rct(ggui.Pt(2, 2), ggui.Sz(50, 20)) {
		t.Fatalf("after static Pad(2): childRect = %+v, want (2,2) 50x20", childRect)
	}
	reactive.Set(padSig, ggui.Insets(25))
	p.Frame()
	if childRect != ggui.Rct(ggui.Pt(2, 2), ggui.Sz(50, 20)) {
		t.Fatalf("after detached signal change (Pad): childRect = %+v, want (2,2) 50x20", childRect)
	}

	// Re-bind and verify static Padding(...) also detaches BindPadding.
	box.BindPadding(padSig)
	p.Frame()
	if childRect != ggui.Rct(ggui.Pt(25, 25), ggui.Sz(50, 20)) {
		t.Fatalf("after re-BindPadding: childRect = %+v, want (25,25) 50x20", childRect)
	}
	box.Padding(ggui.Insets(5))
	p.Frame()
	reactive.Set(padSig, ggui.Insets(30))
	p.Frame()
	if childRect != ggui.Rct(ggui.Pt(5, 5), ggui.Sz(50, 20)) {
		t.Fatalf("after detached signal change (Padding): childRect = %+v, want (5,5) 50x20", childRect)
	}
}

func TestPhase3TextBindSize(t *testing.T) {
	t.Parallel()

	sizeSig := ggui.State(12.0)
	txt := Text("Hello World").LineHeight(1.5).BindSize(sizeSig)
	p := ggui.NewProbe(Column(txt), ggui.Sz(400, 200))
	defer p.Close()
	p.Frame()

	small := txt.natural
	if txt.resolved.Size != 12 {
		t.Fatalf("initial resolved.Size = %v, want 12", txt.resolved.Size)
	}
	if !closeTo(small.H, 18) {
		t.Fatalf("initial height = %v, want 18 (12 * 1.5)", small.H)
	}

	// Updating BindSize grows measured size and line height without rebuilding txt.
	reactive.Set(sizeSig, 24)
	p.Frame()
	large := txt.natural
	if txt.resolved.Size != 24 {
		t.Fatalf("updated resolved.Size = %v, want 24", txt.resolved.Size)
	}
	if !closeTo(large.H, 36) {
		t.Fatalf("updated height = %v, want 36 (24 * 1.5)", large.H)
	}
	if !(large.W > small.W) {
		t.Fatalf("expected width to grow from 12px (%v) to 24px (%v)", small.W, large.W)
	}

	// Zero bound size inherits default / env size cleanly.
	reactive.Set(sizeSig, 0)
	p.Frame()
	if txt.resolved.Size != ggui.DefaultTextSize {
		t.Fatalf("zero bound size resolved to %v, want DefaultTextSize (%v)", txt.resolved.Size, ggui.DefaultTextSize)
	}

	// Static Size(16) detaches BindSize.
	txt.Size(16)
	p.Frame()
	if txt.resolved.Size != 16 || !closeTo(txt.natural.H, 24) {
		t.Fatalf("after static Size(16): resolved=%v height=%v, want 16 / 24", txt.resolved.Size, txt.natural.H)
	}
	reactive.Set(sizeSig, 32)
	p.Frame()
	if txt.resolved.Size != 16 || !closeTo(txt.natural.H, 24) {
		t.Fatalf("after detached signal change: resolved=%v height=%v, want 16 / 24", txt.resolved.Size, txt.natural.H)
	}
}

func TestPhase3AnimatedBoxBorderWidth(t *testing.T) {
	t.Parallel()

	t.Run("smooth interpolation preserves BindBorderColor and border-box inset", func(t *testing.T) {
		red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
		blue := color.NRGBA{R: 0, G: 0, B: 255, A: 255}
		borderCol := ggui.State[color.Color](red)
		var childRect ggui.Rect
		ab := AnimatedBox(probe(0, 0, &childRect)).
			Size(100, 40).
			BindBorderColor(borderCol).
			BorderWidth(2).
			Easing(ggui.EaseLinear).
			Duration(100 * time.Millisecond)

		p := ggui.NewProbe(Column(ab), ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()

		// Initial: 2px border inset on all sides -> child at (2, 2), size 96x36.
		if childRect != ggui.Rct(ggui.Pt(2, 2), ggui.Sz(96, 36)) {
			t.Fatalf("initial childRect = %+v, want (2,2) 96x36", childRect)
		}
		if ab.box.borderWidth != 2 {
			t.Fatalf("initial borderWidth = %v, want 2", ab.box.borderWidth)
		}

		// Animate border width to 10 over 100ms without detaching BindBorderColor.
		ab.BorderWidth(10)
		p.Advance(0)
		p.Advance(0)
		p.Advance(50 * time.Millisecond)

		// Half way: borderWidth = 6 -> child at (6, 6), size 88x28.
		if !closeTo(ab.box.borderWidth, 6) {
			t.Fatalf("half-way borderWidth = %v, want 6", ab.box.borderWidth)
		}
		if childRect != ggui.Rct(ggui.Pt(6, 6), ggui.Sz(88, 28)) {
			t.Fatalf("half-way childRect = %+v, want (6,6) 88x28", childRect)
		}

		p.Advance(time.Second)
		p.Frame()
		if !closeTo(ab.box.borderWidth, 10) {
			t.Fatalf("final borderWidth = %v, want 10", ab.box.borderWidth)
		}
		if childRect != ggui.Rct(ggui.Pt(10, 10), ggui.Sz(80, 20)) {
			t.Fatalf("final childRect = %+v, want (10,10) 80x20", childRect)
		}

		// BindBorderColor must still be active after BorderWidth calls.
		reactive.Set[color.Color](borderCol, blue)
		p.Advance(0)
		p.Advance(time.Second)
		p.Frame()
		if got := color.NRGBAModel.Convert(ab.box.borderColor.shown).(color.NRGBA); got != blue {
			t.Fatalf("BindBorderColor was detached by BorderWidth: got %+v, want %+v", got, blue)
		}
	})

	t.Run("respects reduced motion", func(t *testing.T) {
		var childRect ggui.Rect
		ab := AnimatedBox(probe(0, 0, &childRect)).
			Size(100, 40).
			Border(2, color.Black).
			Duration(200 * time.Millisecond)

		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, Column(ab)), ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()
		if childRect != ggui.Rct(ggui.Pt(2, 2), ggui.Sz(96, 36)) {
			t.Fatalf("initial childRect = %+v, want (2,2) 96x36", childRect)
		}

		ab.BorderWidth(10)
		p.Frame()
		if !closeTo(ab.box.borderWidth, 10) {
			t.Fatalf("reduced-motion borderWidth = %v, want 10 immediately", ab.box.borderWidth)
		}
		if childRect != ggui.Rct(ggui.Pt(10, 10), ggui.Sz(80, 20)) {
			t.Fatalf("reduced-motion childRect = %+v, want (10,10) 80x20", childRect)
		}
	})
}
