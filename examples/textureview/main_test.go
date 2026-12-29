package main

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
)

// The source draws at the slot's size, rests while the view is out of sight,
// and follows a drag and a scroll over it.
func TestTextureView(t *testing.T) {
	src := newSource()
	defer src.close()
	p := ggui.NewWindowProbe(func() ggui.Widget { return build(src) }, ggui.Sz(400, 320))
	defer p.Close()
	p.Run(16*time.Millisecond, 4)

	slot := src.view.Slot()
	if !slot.Visible || slot.Pixels.X < 200 || slot.Pixels.Y < 100 {
		t.Fatalf("the view's slot is %+v", slot)
	}
	look := func() (x, width float64) {
		src.mu.Lock()
		defer src.mu.Unlock()
		return src.x, src.width
	}
	x, width := look()
	p.Press(ggui.Pt(200, 160))
	p.Step(16 * time.Millisecond)
	p.Move(ggui.Pt(150, 160))
	p.Step(16 * time.Millisecond)
	p.Release(ggui.Pt(150, 160))
	p.Step(16 * time.Millisecond)
	if got, _ := look(); got <= x {
		t.Errorf("dragged left, the middle went from %v to %v", x, got)
	}
	p.Scroll(ggui.Pt(200, 160), ggui.Pt(0, 3))
	p.Step(16 * time.Millisecond)
	if _, got := look(); got == width {
		t.Error("a scroll did not zoom")
	}

	sw, ok := p.Find("Show the picture")
	if !ok {
		t.Fatal("no switch")
	}
	p.Click(sw.Center())
	p.Run(16*time.Millisecond, 20)
	if src.view.Slot().Visible {
		t.Error("the source was not told that its view is gone")
	}
}
