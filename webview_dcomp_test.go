package ggui

import (
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestWebViewHideFlushesDroppedPendingHides(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl0 := NewWebViewController(WebViewConfig{StoreID: "pending-hide-0"})
	ctrl1 := NewWebViewController(WebViewConfig{StoreID: "pending-hide-1"})
	defer ctrl0.Close()
	defer ctrl1.Close()

	active := State(0)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			ctrl := ctrl0
			if reactive.Get(active) == 1 {
				ctrl = ctrl1
			}
			c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}, r)
		})
	}, Sz(300, 300))
	defer p.Close()
	p.SetWebViewDriver(drv)

	// Frame 1: ctrl0 mounted and visible.
	p.Step(0)
	if len(drv.Views) != 1 {
		t.Fatalf("len(drv.Views) = %d, want 1", len(drv.Views))
	}
	v0 := drv.Views[0]
	if _, vis, _, _, _ := v0.State(); !vis {
		t.Fatal("expected ctrl0 native view visible")
	}

	// Frame 2: swap to ctrl1 with deferred present, then drop that present hook so
	// ctrl0 remains in pendingHides while its native view is still visible.
	p.SetDeferredWebPresents(true)
	RunAction(SetTo(active, 1))
	p.Step(16 * time.Millisecond)
	p.DropWebPresents()
	if _, vis, _, _, _ := v0.State(); !vis {
		t.Fatal("expected ctrl0 native view still visible after dropped present")
	}

	// Window.Hide() must flush pendingHides (hiding ctrl0's native view) instead of
	// discarding them silently.
	p.Window().Hide()
	if _, vis, _, _, _ := v0.State(); vis {
		t.Fatal("ctrl0 native view remained visible after Window.Hide() with dropped pending hide")
	}
}
