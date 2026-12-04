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
