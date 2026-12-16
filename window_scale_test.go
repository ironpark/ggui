package ggui

import (
	"fmt"
	"math"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/reactive"
)

// scaleReader is a widget that names what it would rasterize from the
// scale of the window, as one drawing for the screen does, and counts
// how often the name is derived.
func scaleReader(name *string, derived *int) Widget {
	return Component(func(Build) Widget {
		src := Map(WindowScale(), func(scale float64) string {
			*derived++
			return fmt.Sprintf("page@%gx", scale)
		})
		return Leaf(func(lc *Layout, c Constraints) Size {
			lc.Present()
			*name = lc.Get(src)
			return Sz(10, 10)
		}, func(*Paint) {})
	})
}

func TestWindowScaleFollowsTheProbe(t *testing.T) {
	var name string
	var derived int
	p := NewProbe(scaleReader(&name, &derived), Sz(100, 100))
	defer p.Close()
	p.SetScale(2)
	p.Frame()
	// Derived once, at the scale of the first layout, not at a guess first.
	if name != "page@2x" || derived != 1 {
		t.Fatalf("first frame: %q after %d derivations, want page@2x after 1", name, derived)
	}
	p.Frame()
	if derived != 1 {
		t.Errorf("a frame that changed nothing derived the name again (%d times)", derived)
	}
	p.SetScale(1.5)
	p.Frame()
	if name != "page@1.5x" || derived != 2 {
		t.Errorf("after SetScale: %q after %d derivations, want page@1.5x after 2", name, derived)
	}
}

func TestWindowScaleFollowsTheWindow(t *testing.T) {
	var name string
	var derived int
	wp := NewWindowProbe(func() Widget { return scaleReader(&name, &derived) }, Sz(32, 32))
	defer wp.Close()
	w := wp.Window()
	w.start()
	screen := ggfx.NewImage(32, 32)
	defer screen.Deallocate()
	if got := reactive.Peek(w.Scale()); got != 1 {
		t.Fatalf("Scale before the first frame = %v, want 1", got)
	}
	w.frameOn(screen, 2, false, nil, offloadSink{})
	// The first layout already has the scale of the first frame.
	if got := reactive.Peek(w.Scale()); got != 2 || name != "page@2x" || derived != 1 {
		t.Fatalf("first frame: scale %v, %q after %d derivations, want 2 and page@2x after 1", got, name, derived)
	}
	// The window moves to a screen of another density, and what the frame
	// runs before its layout sees the new factor too.
	var atInput float64
	cleanup := w.OnFrame(func() { atInput = reactive.Peek(w.Scale()) })
	defer cleanup()
	w.frameOn(screen, 1, true, nil, offloadSink{})
	if got := reactive.Peek(w.Scale()); got != 1 || name != "page@1x" || derived != 2 {
		t.Errorf("after the move: scale %v, %q after %d derivations, want 1 and page@1x after 2", got, name, derived)
	}
	if atInput != 1 {
		t.Errorf("the frame's OnFrame saw the scale %v, want the new 1", atInput)
	}
}

func TestProbeSetScaleIgnoresNoScale(t *testing.T) {
	p := NewProbe(Leaf(func(lc *Layout, c Constraints) Size { lc.Present(); return Sz(1, 1) }, func(*Paint) {}), Sz(10, 10))
	defer p.Close()
	p.SetScale(2)
	for _, bad := range []float64{0, -1, math.NaN()} {
		p.SetScale(bad)
	}
	p.Frame()
	if got := p.canvas.Scale(); got != 2 {
		t.Errorf("after setting no scale the probe's is %v, want the 2 it was", got)
	}
}
