package widget

import (
	"testing"

	"github.com/ironpark/ggui"
)

func TestPointerDragStillHoversDropTargets(t *testing.T) {
	drags := 0
	over := false
	source := Pointer(EmptyBox().Size(100, 40)).OnDrag(func(ggui.PointerEvent) { drags++ })
	target := Pointer(EmptyBox().Size(100, 40)).OnHover(func(on bool) { over = on }).Cursor(ggui.CursorShapeCrosshair)
	p := ggui.NewProbe(Column(source, target), ggui.Sz(100, 80))
	defer p.Close()
	p.Press(ggui.Pt(10, 10))
	p.Move(ggui.Pt(10, 60))
	if !over || drags != 1 || p.Cursor() != ggui.CursorShapeCrosshair {
		t.Fatalf("over=%v drags=%d cursor=%v", over, drags, p.Cursor())
	}
}
