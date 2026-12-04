//go:build darwin && !ios

package taskbar

import (
	"testing"

	"github.com/ironpark/ggui/internal/platform/cocoa"
)

func TestDarwinRGBAToNSImage(t *testing.T) {
	cocoa.WithAutoreleasePool(func() {
		composed := RenderDockProgress(nil, ProgressNormal, 0.5, 0)
		nsImg := rgbaToNSImage(composed)
		if nsImg == 0 {
			t.Fatal("rgbaToNSImage returned nil NSImage")
		}
		nsImg.Send(cocoa.SelRelease)
	})
}

func TestDarwinProgressGenGuard(t *testing.T) {
	setSharedProgress(ProgressIndeterminate, 0)
	darwinMu.Lock()
	indGen := darwinAnimGen
	darwinMu.Unlock()
	if !isDarwinGenCurrent(indGen) {
		t.Fatalf("expected gen %d to be current", indGen)
	}

	setSharedProgress(ProgressNone, 0)
	if isDarwinGenCurrent(indGen) {
		t.Fatalf("stale indeterminate gen %d should no longer be current after ProgressNone", indGen)
	}
}
