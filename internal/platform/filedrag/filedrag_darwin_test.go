//go:build darwin && !ios

package filedrag

import (
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

// TestDraggingSourceClassABI verifies that GguiDraggingSource registers cleanly
// and dispatches both NSDraggingSource methods with the exact C/ObjC ABI
// (including NSPoint / cocoa.Point passed by value in float registers).
func TestDraggingSourceClassABI(t *testing.T) {
	cls, err := initDragSourceClass()
	if err != nil {
		t.Fatalf("initDragSourceClass failed: %v", err)
	}
	if cls == 0 {
		t.Fatal("initDragSourceClass returned 0 class")
	}

	cocoa.WithAutoreleasePool(func() {
		src := objc.ID(cls).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
		if src == 0 {
			t.Fatal("failed to allocate GguiDraggingSource")
		}

		// Verify copy-only operation mask.
		mask := objc.Send[uint](src, selSourceOperationMask, objc.ID(0), int(1))
		if mask != nsDragOperationCopy {
			src.Send(cocoa.SelRelease)
			t.Fatalf("sourceOperationMask = %d, want %d (NSDragOperationCopy)", mask, nsDragOperationCopy)
		}

		// Verify endedAtPoint:operation: receives operation correctly after cocoa.Point.
		var called bool
		var gotDropped bool
		dragSourcesMu.Lock()
		dragSources[src] = func(dropped bool) {
			called = true
			gotDropped = dropped
		}
		dragSourcesMu.Unlock()

		src.Send(selEndedAtPoint, objc.ID(0), cocoa.Point{X: 123.5, Y: 456.25}, nsDragOperationCopy)
		if !called || !gotDropped {
			t.Fatalf("endedAtPoint callback: called=%v dropped=%v, want true/true", called, gotDropped)
		}

		// Verify operation=0 maps to dropped=false.
		src2 := objc.ID(cls).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
		called, gotDropped = false, true
		dragSourcesMu.Lock()
		dragSources[src2] = func(dropped bool) {
			called = true
			gotDropped = dropped
		}
		dragSourcesMu.Unlock()

		src2.Send(selEndedAtPoint, objc.ID(0), cocoa.Point{X: 10, Y: 20}, uint(0))
		if !called || gotDropped {
			t.Fatalf("endedAtPoint(0) callback: called=%v dropped=%v, want true/false", called, gotDropped)
		}
	})
}
