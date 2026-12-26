package ggui

import (
	"context"
	"errors"
	"image"
	"image/color"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

// boxWidget paints a fixed rectangle at a fixed position inside its allocated rect.
type positionedOverlayWidget struct {
	child  Widget
	rect   Rect
	fill   color.Color
	hit    PointerHandler
	key    KeyHandler
	escape func()
	trap   bool
}

func (*positionedOverlayWidget) GGUIWidget(widgetseal.Token) {}

func (p *positionedOverlayWidget) Layout(c Constraints, _ Env) Size {
	return c.Max()
}

func (p *positionedOverlayWidget) Paint(c *Canvas, r Rect) {
	if p.child != nil {
		c.Paint(p.child, r)
	}
	if p.rect.Empty() {
		return
	}
	paintOverlay := func(dst *Canvas) {
		if p.fill != nil {
			dst.FillRect(p.rect, p.fill)
		}
		if p.hit != nil {
			dst.HitPointer(p.rect, p.hit)
		}
		if p.key != nil {
			dst.HitKey(p.rect, p.key)
		}
		if p.escape != nil {
			dst.OnEscape(p.escape)
		}
	}
	if p.trap {
		c.FocusTrap(p, p.escape, paintOverlay)
	} else {
		paintOverlay(c)
	}
}

type noopKeyHandler struct{}

func (noopKeyHandler) HandleKey(KeyEvent) {}

type hoverTracker struct {
	hovered bool
	leaves  int
	enters  int
}

func (h *hoverTracker) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerEnter:
		h.hovered = true
		h.enters++
	case PointerExit:
		h.hovered = false
		h.leaves++
	}
	return true
}

// insetWidget places child at a fixed rect inside the window.
type fixedBoxWidget struct {
	rect  Rect
	child Widget
}

func (*fixedBoxWidget) GGUIWidget(widgetseal.Token) {}

func (f *fixedBoxWidget) Layout(c Constraints, _ Env) Size { return c.Max() }
func (f *fixedBoxWidget) Paint(c *Canvas, _ Rect) {
	if f.child != nil && !f.rect.Empty() {
		c.Paint(f.child, f.rect)
	}
}

// multiWidget paints children in order inside the same parent rect.
type stackWidget struct {
	children []Widget
}

func (*stackWidget) GGUIWidget(widgetseal.Token) {}

func (s *stackWidget) Layout(c Constraints, _ Env) Size { return c.Max() }
func (s *stackWidget) Paint(c *Canvas, r Rect) {
	for _, ch := range s.children {
		if ch != nil {
			c.Paint(ch, r)
		}
	}
}

type hoverButtonWidget struct {
	rect Rect
	h    *hoverTracker
}

func (*hoverButtonWidget) GGUIWidget(widgetseal.Token) {}

func (b *hoverButtonWidget) Layout(c Constraints, _ Env) Size { return c.Max() }
func (b *hoverButtonWidget) Paint(c *Canvas, _ Rect) {
	c.FillRect(b.rect, color.NRGBA{R: 50, G: 60, B: 70, A: 255})
	c.HitPointer(b.rect, b.h)
}

func TestWebViewUnderlayLifecycleAndOcclusion(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{
		StoreID:    "node-a",
		InitialURL: "http://n-nodea.localhost:3000/",
	})
	defer ctrl.Close()

	showWeb := State(true)
	showPopover := State(false)
	slotRect := Rct(Pt(100, 50), Sz(400, 300))
	popoverRect := Rct(Pt(200, 120), Sz(150, 100))

	p := NewWindowProbe(func() Widget {
		return FromFuncs(
			func(c Constraints, _ Env) Size { return c.Max() },
			func(c *Canvas, r Rect) {
				if reactive.Get(showWeb) {
					c.Paint(&fixedBoxWidget{rect: slotRect, child: WebView(ctrl)}, r)
				}
				if reactive.Get(showPopover) {
					c.Paint(&positionedOverlayWidget{
						rect: popoverRect,
						fill: color.NRGBA{R: 30, G: 30, B: 30, A: 240},
						hit:  &hoverTracker{},
					}, r)
				}
			},
		)
	}, Sz(600, 400))
	defer p.Close()
	p.SetWebViewDriver(drv)

	// 1. Initial mount: non-opaque surface, synced present, full slot pass-through.
	p.Step(0)
	if p.WebViewOpaque() {
		t.Fatal("expected WebViewOpaque() == false while RenderUnderlay slot is mounted")
	}
	if p.WebViewSyncPresents() == 0 {
		t.Fatal("expected synchronized present on initial mount")
	}
	if len(drv.Views) != 1 {
		t.Fatalf("len(drv.Views) = %d, want 1", len(drv.Views))
	}
	bounds, visible, _, closed, _ := drv.Views[0].State()
	if !visible || closed || bounds != image.Rect(100, 50, 500, 350) {
		t.Fatalf("view state = bounds:%v visible:%v closed:%v", bounds, visible, closed)
	}
	ptRects := p.WebViewPassThrough()
	if !pointInImageRects(Pt(250, 150), ptRects) {
		t.Fatalf("expected center of unoccluded hole in pass-through, got %v", ptRects)
	}

	// 2. Popover overlapping center of WebView subtracts from pass-through.
	RunAction(SetTo(showPopover, true))
	p.Step(16 * time.Millisecond)
	ptRects = p.WebViewPassThrough()
	if pointInImageRects(Pt(250, 150), ptRects) {
		t.Fatalf("point inside popover must NOT be in pass-through: %v", ptRects)
	}
	if !pointInImageRects(Pt(110, 60), ptRects) || !pointInImageRects(Pt(450, 300), ptRects) {
		t.Fatalf("unoccluded corners of WebView must remain in pass-through: %v", ptRects)
	}

	// 3. Unmounting WebView (e.g. tab switch / scroll out) hides & detaches WITHOUT closing ctrl.
	RunAction(SetTo(showPopover, false))
	RunAction(SetTo(showWeb, false))
	p.Step(16 * time.Millisecond)
	if !p.WebViewOpaque() {
		t.Fatal("expected WebViewOpaque() == true once all WebView slots unmount")
	}
	if got := p.WebViewPassThrough(); len(got) != 0 {
		t.Fatalf("pass-through not cleared on unmount: %v", got)
	}
	_, visible, _, closed, _ = drv.Views[0].State()
	if visible {
		t.Fatal("expected native view hidden after unmount")
	}
	if closed || ctrl.Closed() {
		t.Fatal("unmounting a WebView widget must NOT close the logical controller")
	}

	// 4. Remounting reuses the same native view cleanly.
	RunAction(SetTo(showWeb, true))
	p.Step(16 * time.Millisecond)
	if len(drv.Views) != 1 {
		t.Fatalf("remount created duplicate view: len=%d", len(drv.Views))
	}
	if p.WebViewOpaque() {
		t.Fatal("expected WebViewOpaque() == false after remount")
	}
	_, visible, _, closed, _ = drv.Views[0].State()
	if !visible || closed {
		t.Fatalf("expected visible=true closed=false after remount, got visible=%v closed=%v", visible, closed)
	}
}

func TestWebViewSecondaryWindowCloseAndReparenting(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{
		StoreID:    "node-reparent",
		InitialURL: "http://n-nodea.localhost:3000/start",
	})
	defer ctrl.Close()

	// Mount in secondary window A.
	pA := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(10, 10), Sz(300, 200)), child: WebView(ctrl)}
	}, Sz(400, 300))
	pA.SetWebViewDriver(drv)
	pA.Step(0)

	if len(drv.Views) != 1 {
		t.Fatalf("want 1 view, got %d", len(drv.Views))
	}
	v := drv.Views[0]
	_, visA, _, closedA, genA := v.State()
	if !visA || closedA || genA == 0 {
		t.Fatalf("unexpected initial state: vis=%v closed=%v gen=%d", visA, closedA, genA)
	}

	// Closing secondary window A detaches/hides the native view WITHOUT calling ctrl.Close().
	pA.Close()
	_, visAfterClose, _, closedAfterClose, _ := v.State()
	if visAfterClose {
		t.Fatal("view must be hidden when secondary window closes")
	}
	if closedAfterClose || ctrl.Closed() {
		t.Fatal("closing secondary window must NOT close logical WebViewController")
	}

	// Dock/reparent the SAME controller into main window B.
	pB := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(20, 20), Sz(500, 400)), child: WebView(ctrl)}
	}, Sz(600, 500))
	defer pB.Close()
	pB.SetWebViewDriver(drv)
	pB.Step(0)

	if len(drv.Views) != 1 {
		t.Fatalf("reparent should reuse view without creating a second one, got %d", len(drv.Views))
	}
	boundsB, visB, _, closedB, genB := v.State()
	if !visB || closedB || genB <= genA || boundsB != image.Rect(20, 20, 520, 420) {
		t.Fatalf("unexpected state after reparent: bounds=%v vis=%v closed=%v gen=%d (old=%d)", boundsB, visB, closedB, genB, genA)
	}

	// Stale callback from Window A's generation MUST be discarded.
	v.SimulateURL(genA, "http://stale-from-window-a.example/")
	pB.Step(16 * time.Millisecond)
	if got := reactive.Peek(ctrl.URL()); got == "http://stale-from-window-a.example/" {
		t.Fatalf("stale callback from old generation %d was applied!", genA)
	}

	// Fresh callback with Window B's generation MUST apply.
	v.SimulateURL(genB, "http://n-nodea.localhost:3000/after-dock")
	pB.Step(16 * time.Millisecond)
	if got := reactive.Peek(ctrl.URL()); got != "http://n-nodea.localhost:3000/after-dock" {
		t.Fatalf("fresh callback URL = %q, want updated URL", got)
	}
}

func TestWebViewSuspendAndOpenerProtection(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{
		StoreID:    "node-suspend",
		InitialURL: "http://n-nodea.localhost:3000/page",
	})
	defer ctrl.Close()

	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(300, 200)), child: WebView(ctrl)}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	// Opener protection: Suspend() must refuse while HasOpener() is true.
	ctrl.SetHasOpener(true)
	if ctrl.Suspend() {
		t.Fatal("Suspend() succeeded while HasOpener() == true")
	}
	if _, _, _, closed, _ := drv.Views[0].State(); closed {
		t.Fatal("native view was closed despite HasOpener protection")
	}

	// Clear opener -> Suspend() closes native view while preserving URL.
	ctrl.SetHasOpener(false)
	if !ctrl.Suspend() {
		t.Fatal("Suspend() failed after clearing HasOpener")
	}
	if !ctrl.Suspended() || ctrl.Closed() {
		t.Fatalf("Suspended=%v Closed=%v, want true/false", ctrl.Suspended(), ctrl.Closed())
	}
	if _, _, _, closed, _ := drv.Views[0].State(); !closed {
		t.Fatal("expected native view closed after Suspend()")
	}
	if got := reactive.Peek(ctrl.URL()); got != "http://n-nodea.localhost:3000/page" {
		t.Fatalf("URL lost across Suspend: %q", got)
	}

	// Resuming via LoadURL allocates a fresh view on next frame.
	ctrl.LoadURL("http://n-nodea.localhost:3000/resumed")
	p.Step(16 * time.Millisecond)
	if len(drv.Views) != 2 {
		t.Fatalf("expected second view on resume, got %d", len(drv.Views))
	}
}

func TestWebViewShortcutSnapshotBareKeyProtection(t *testing.T) {
	showModal := State(false)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(
			func(c Constraints, _ Env) Size { return c.Max() },
			func(c *Canvas, r Rect) {
				c.Paint(&positionedOverlayWidget{
					rect: Rct(Pt(0, 0), Sz(300, 200)),
					fill: color.NRGBA{R: 20, G: 20, B: 20, A: 255},
				}, r)
				if reactive.Get(showModal) {
					c.Paint(&positionedOverlayWidget{
						rect:   Rct(Pt(50, 50), Sz(150, 100)),
						fill:   color.NRGBA{R: 40, G: 40, B: 40, A: 255},
						key:    noopKeyHandler{},
						trap:   true,
						escape: func() { reactive.Set(showModal, false) },
					}, r)
				}
			},
		)
	}, Sz(300, 200))
	defer p.Close()

	p.Window().Shortcut("cmd+k", func() {})
	p.Window().Shortcut("meta+m", func() {})
	p.Window().Shortcut("ctrl+tab", func() {})
	p.Window().Shortcut("escape", func() {}) // bare Escape registered on window

	// 1. No FocusTrap / overlay open: modified chords intercepted, bare Escape NOT stolen!
	p.Step(0)
	snap := p.ShortcutSnapshot()
	cmdMod := Mods{Ctrl: true}
	if runtime.GOOS == "darwin" {
		cmdMod = Mods{Meta: true}
	}
	if !snap.ShouldIntercept(KeyK, cmdMod) {
		t.Fatal("Cmd+K must be intercepted")
	}
	if !snap.ShouldIntercept(KeyM, Mods{Meta: true}) {
		t.Fatal("Meta+M must be intercepted")
	}
	if !snap.ShouldIntercept(KeyTab, Mods{Ctrl: true}) {
		t.Fatal("Ctrl+Tab must be intercepted")
	}
	if snap.ShouldIntercept(KeyEscape, Mods{}) {
		t.Fatal("bare Escape MUST NOT be intercepted when no FocusTrap/overlay escape is active")
	}
	if snap.ShouldIntercept(KeyA, Mods{}) {
		t.Fatal("bare letter key MUST NOT be intercepted")
	}

	// 2. FocusTrap modal open: bare Escape IS intercepted to close the modal.
	RunAction(SetTo(showModal, true))
	p.Step(16 * time.Millisecond)
	snap = p.ShortcutSnapshot()
	if !snap.HasFocusTrap || !snap.HasEscapeHandler {
		t.Fatalf("expected HasFocusTrap=true HasEscapeHandler=true, got %+v", snap)
	}
	if !snap.ShouldIntercept(KeyEscape, Mods{}) {
		t.Fatal("bare Escape MUST be intercepted while FocusTrap modal is open")
	}

	// 3. Modal closes: bare Escape returns to web page.
	RunAction(SetTo(showModal, false))
	p.Step(16 * time.Millisecond)
	if p.ShortcutSnapshot().ShouldIntercept(KeyEscape, Mods{}) {
		t.Fatal("bare Escape should no longer be intercepted after FocusTrap closes")
	}
}

func TestWebViewSyntheticPointerLeave(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "node-hover"})
	defer ctrl.Close()

	btnHover := &hoverTracker{}
	btnRect := Rct(Pt(0, 0), Sz(100, 200))
	webRect := Rct(Pt(100, 0), Sz(300, 200))

	p := NewWindowProbe(func() Widget {
		return &stackWidget{children: []Widget{
			&hoverButtonWidget{rect: btnRect, h: btnHover},
			&fixedBoxWidget{rect: webRect, child: WebView(ctrl)},
		}}
	}, Sz(400, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	// Hover the ggui button next to the WebView.
	p.Move(Pt(50, 50))
	p.Step(16 * time.Millisecond)
	if !btnHover.hovered {
		t.Fatal("expected ggui button hovered when pointer is at (50, 50)")
	}

	// Move pointer into the unoccluded WebView hole -> synthetic PointerLeave must clear hover!
	p.Move(Pt(200, 50))
	p.Step(16 * time.Millisecond)
	if btnHover.hovered {
		t.Fatal("ggui button stayed hovered after pointer entered WebView hole (missing synthetic PointerLeave)")
	}
	if btnHover.leaves == 0 {
		t.Fatal("expected PointerLeave to be delivered to button")
	}
}

func TestWebViewTextureModeStaysOpaqueWithNoPassThrough(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderTexture)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "linux-wpe"})
	defer ctrl.Close()

	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(10, 10), Sz(300, 200)), child: WebView(ctrl)}
	}, Sz(400, 300))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	if !p.WebViewOpaque() {
		t.Fatal("RenderTexture mode must keep surface opaque")
	}
	if got := p.WebViewPassThrough(); len(got) != 0 {
		t.Fatalf("RenderTexture mode must publish zero pass-through rects, got %v", got)
	}
}

func TestSubtractRectsProperty(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		bx := t.Draw("bx", gen.IntRange(0, 16))
		by := t.Draw("by", gen.IntRange(0, 16))
		bw := t.Draw("bw", gen.IntRange(0, 24))
		bh := t.Draw("bh", gen.IntRange(0, 24))
		base := image.Rect(bx, by, bx+bw, by+bh)

		nOcc := t.Draw("nOcc", gen.IntRange(0, 6))
		occs := make([]image.Rectangle, nOcc)
		for i := range nOcc {
			ox := t.Draw("ox", gen.IntRange(0, 30))
			oy := t.Draw("oy", gen.IntRange(0, 30))
			ow := t.Draw("ow", gen.IntRange(0, 20))
			oh := t.Draw("oh", gen.IntRange(0, 20))
			occs[i] = image.Rect(ox, oy, ox+ow, oy+oh)
		}

		got := subtractRects(base, occs)

		// 1. Every output rect is non-empty and inside base.
		for i, r := range got {
			if r.Empty() {
				t.Fatalf("output rect %d is empty: %v", i, r)
			}
			if !r.In(base) {
				t.Fatalf("output rect %d (%v) escapes base (%v)", i, r, base)
			}
			// 2. Pairwise disjoint.
			for j := i + 1; j < len(got); j++ {
				if r.Overlaps(got[j]) {
					t.Fatalf("output rects %d (%v) and %d (%v) overlap", i, r, j, got[j])
				}
			}
		}

		// 3. Exact pixel equivalence over base.
		for y := base.Min.Y; y < base.Max.Y; y++ {
			for x := base.Min.X; x < base.Max.X; x++ {
				pt := image.Pt(x, y)
				occluded := false
				for _, o := range occs {
					if pt.In(o) {
						occluded = true
						break
					}
				}
				covered := false
				for _, r := range got {
					if pt.In(r) {
						covered = true
						break
					}
				}
				if covered == occluded {
					t.Fatalf("pixel %v: covered=%v occluded=%v (base=%v occs=%v got=%v)", pt, covered, occluded, base, occs, got)
				}
			}
		}
	})
}

func TestWebViewTwoLiveWindowsReparentDelayedHideDoesNotHideWinner(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "live-reparent", InitialURL: "http://n-a.localhost:3000/"})
	defer ctrl.Close()

	showA := State(true)
	showB := State(false)

	pA := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(showA) {
				c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}, r)
			}
		})
	}, Sz(300, 300))
	defer pA.Close()
	pA.SetWebViewDriver(drv)
	pA.SetDeferredWebPresents(true)

	pB := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(showB) {
				c.Paint(&fixedBoxWidget{rect: Rct(Pt(10, 10), Sz(250, 250)), child: WebView(ctrl)}, r)
			}
		})
	}, Sz(300, 300))
	defer pB.Close()
	pB.SetWebViewDriver(drv)
	pB.SetDeferredWebPresents(true)

	// Window A mounts and presents.
	pA.Step(0)
	pA.FlushWebPresents()
	v := drv.Views[0]
	if _, vis, _, _, _ := v.State(); !vis {
		t.Fatal("expected view visible in Window A")
	}

	// Window A unmounts (queued hide hook NOT flushed yet!), then Window B mounts & flushes FIRST.
	RunAction(SetTo(showA, false))
	pA.Step(16 * time.Millisecond)

	RunAction(SetTo(showB, true))
	pB.Step(16 * time.Millisecond)
	pB.FlushWebPresents()

	// Now Window A's stale unmount hide hook finally runs AFTER Window B won!
	pA.FlushWebPresents()

	bounds, vis, _, closed, _ := v.State()
	if !vis || closed || bounds != image.Rect(10, 10, 260, 260) {
		t.Fatalf("Window A delayed hide clobbered Window B! bounds=%v vis=%v closed=%v", bounds, vis, closed)
	}
}

func TestWebViewDroppedPresentResyncsNextFrame(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "drop-resync"})
	defer ctrl.Close()

	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(20, 30), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 300))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.SetDeferredWebPresents(true)

	p.Step(0)
	// Simulate dropped/failed present: hook never runs.
	p.DropWebPresents()
	if _, vis, _, _, _ := drv.Views[0].State(); vis {
		t.Fatal("view should not be visible while present was dropped")
	}

	// Next frame must NOT skip and must resync bounds + visibility cleanly.
	fr := p.Step(16 * time.Millisecond)
	if fr.Painted == FrameSkipped {
		t.Fatal("frame skipped despite dropped previous WebView present hook")
	}
	p.FlushWebPresents()
	bounds, vis, _, _, _ := drv.Views[0].State()
	if !vis || bounds != image.Rect(20, 30, 220, 180) {
		t.Fatalf("after resync flush: bounds=%v vis=%v", bounds, vis)
	}
}

func TestWebViewSuspendRemountResumesWithoutLoadURL(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "resume-remount", InitialURL: "http://n-a.localhost:3000/saved"})
	defer ctrl.Close()

	show := State(true)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(show) {
				c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)

	p.Step(0)
	if len(drv.Views) != 1 {
		t.Fatalf("want 1 view, got %d", len(drv.Views))
	}

	// Hide tab and suspend controller.
	RunAction(SetTo(show, false))
	p.Step(16 * time.Millisecond)
	if !ctrl.Suspend() || !ctrl.Suspended() {
		t.Fatal("expected Suspend() to succeed")
	}

	// Remount tab WITHOUT calling LoadURL -> must automatically recreate & resume from saved URL!
	RunAction(SetTo(show, true))
	p.Step(16 * time.Millisecond)
	if ctrl.Suspended() {
		t.Fatal("controller remained suspended after remount")
	}
	if len(drv.Views) != 2 {
		t.Fatalf("expected recreated view on remount, got %d", len(drv.Views))
	}
	if got := drv.Views[1].URL; got != "http://n-a.localhost:3000/saved" {
		t.Fatalf("resumed URL = %q, want saved URL", got)
	}
}

func TestWebViewUnsupportedSurfaceNoHoleNoPassThrough(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "no-underlay"})
	defer ctrl.Close()

	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(10, 10), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.SetSupportsUnderlay(false)

	p.Step(0)
	if !p.WebViewOpaque() {
		t.Fatal("surface without underlay support must remain opaque")
	}
	if got := p.WebViewPassThrough(); len(got) != 0 {
		t.Fatalf("surface without underlay support must publish 0 pass-through rects, got %v", got)
	}
	if len(drv.Views) != 0 {
		t.Fatalf("must not create RenderUnderlay view on unsupported surface, got %d", len(drv.Views))
	}
}

type dragCaptureTracker struct {
	moves []Point
}

func (d *dragCaptureTracker) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerDrag || ev.Kind == PointerMove || ev.Kind == PointerDown {
		d.moves = append(d.moves, ev.Pos)
	}
	return true
}

func TestWebViewDragAcrossHolePreservesCapture(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "drag-hole"})
	defer ctrl.Close()

	drag := &dragCaptureTracker{}
	p := NewWindowProbe(func() Widget {
		return &stackWidget{children: []Widget{
			FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, _ Rect) {
				r := Rct(Pt(0, 0), Sz(100, 200))
				c.FillRect(r, color.NRGBA{R: 50, G: 50, B: 50, A: 255})
				c.HitPointer(r, drag)
			}),
			&fixedBoxWidget{rect: Rct(Pt(100, 0), Sz(300, 200)), child: WebView(ctrl)},
		}}
	}, Sz(400, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	// Press inside ggui left pane, then drag across the unoccluded WebView hole at x=250.
	p.Press(Pt(50, 50))
	p.Step(16 * time.Millisecond)
	p.Move(Pt(250, 80))
	p.Step(16 * time.Millisecond)

	if len(drag.moves) == 0 {
		t.Fatal("expected drag handler to receive pointer events")
	}
	last := drag.moves[len(drag.moves)-1]
	if last != Pt(250, 80) {
		t.Fatalf("drag across WebView hole jumped to %v, want (250, 80)", last)
	}
}

func TestWebViewMouseEnterFalseClearsHover(t *testing.T) {
	btnHover := &hoverTracker{}
	p := NewWindowProbe(func() Widget {
		return &hoverButtonWidget{rect: Rct(Pt(0, 0), Sz(100, 100)), h: btnHover}
	}, Sz(200, 200))
	defer p.Close()
	p.Step(0)

	p.Move(Pt(50, 50))
	p.Step(16 * time.Millisecond)
	if !btnHover.hovered {
		t.Fatal("expected button hovered")
	}

	// Simulate ggwd emitting MouseEnterEvent{Entered: false} when cursor enters a hole.
	_ = p.Window().handle(ggwd.MouseEnterEvent{Entered: false})
	p.Step(16 * time.Millisecond)
	if btnHover.hovered {
		t.Fatal("button stayed hovered after MouseEnterEvent{Entered: false}")
	}
}

func TestWebViewPopupLifecycleAndNilHandler(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)

	// 1. Nil OnPopup handler must close child immediately and never block parent Suspend().
	ctrlNoHandler := NewWebViewController(WebViewConfig{StoreID: "popup-nil"})
	defer ctrlNoHandler.Close()
	p1 := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrlNoHandler)}
	}, Sz(200, 200))
	defer p1.Close()
	p1.SetWebViewDriver(drv)
	p1.Step(0)

	v1 := drv.Views[0]
	_, _, _, _, gen1 := v1.State()
	rejectedChild := v1.SimulatePopup(gen1, "https://oauth.example/auth")
	if _, _, _, closed, _ := rejectedChild.State(); !closed {
		t.Fatal("popup child must be closed immediately when OnPopup == nil")
	}
	if ctrlNoHandler.HasOpener() {
		t.Fatal("rejected popup must not increment parent openChildren")
	}

	// 2. Valid OnPopup adopts child, blocks parent Suspend(), and JS window.close() releases it.
	var adopted *WebViewController
	ctrlWithHandler := NewWebViewController(WebViewConfig{
		StoreID: "popup-ok",
		OnPopup: func(child *WebViewController, url string) {
			adopted = child
		},
	})
	defer ctrlWithHandler.Close()
	p2 := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrlWithHandler)}
	}, Sz(200, 200))
	defer p2.Close()
	p2.SetWebViewDriver(drv)
	p2.Step(0)

	v2 := drv.Views[len(drv.Views)-1]
	_, _, _, _, gen2 := v2.State()
	childView := v2.SimulatePopup(gen2, "https://oauth.example/login")
	// Immediately after SimulatePopup (even before UI turn adopts), Suspend must be blocked.
	if ctrlWithHandler.Suspend() {
		t.Fatal("parent Suspend() succeeded while popup adoption is pending")
	}
	p2.Step(16 * time.Millisecond)
	if adopted == nil {
		t.Fatal("expected OnPopup handler to adopt child controller")
	}
	defer adopted.Close()
	if !adopted.HasOpener() || !ctrlWithHandler.HasOpener() {
		t.Fatal("both parent and adopted child should report HasOpener() == true")
	}

	// Simulate JS window.close() on adopted child after mounting it.
	pChild := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(adopted)}
	}, Sz(200, 200))
	defer pChild.Close()
	pChild.SetWebViewDriver(drv)
	pChild.Step(0)
	_, _, _, _, childGen := childView.State()
	childView.SimulateClosed(childGen)
	pChild.Step(16 * time.Millisecond)

	if ctrlWithHandler.HasOpener() {
		t.Fatal("parent openChildren not released after child OnClosed")
	}
	if !ctrlWithHandler.Suspend() {
		t.Fatal("parent Suspend() should succeed once popup closed")
	}
}

func TestWebViewPartialClipPreservesFullBounds(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "partial-clip"})
	defer ctrl.Close()

	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, _ Rect) {
			// Clip to a 200x100 viewport while WebView is 200x300 (partially scrolled out).
			clipped := c.Clip(Rct(Pt(10, 20), Sz(200, 100)))
			clipped.Paint(WebView(ctrl), Rct(Pt(10, 20), Sz(200, 300)))
		})
	}, Sz(400, 400))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	v := drv.Views[0]
	bounds, vis, _, _, _ := v.State()
	clip := v.ClipRect()
	if !vis {
		t.Fatal("expected view visible")
	}
	if bounds != image.Rect(10, 20, 210, 320) {
		t.Fatalf("bounds = %v, want full unclipped (10,20)-(210,320)", bounds)
	}
	if clip != image.Rect(10, 20, 210, 120) {
		t.Fatalf("clip = %v, want clipped (10,20)-(210,120)", clip)
	}
	ptRects := p.WebViewPassThrough()
	if !pointInImageRects(Pt(50, 50), ptRects) {
		t.Fatalf("visible clipped area MUST be in pass-through: %v", ptRects)
	}
	if pointInImageRects(Pt(50, 200), ptRects) {
		t.Fatalf("clipped-out area must NOT be in pass-through: %v", ptRects)
	}
}

func TestWebViewShortcutSnapshotF12AndBackgroundOnEscape(t *testing.T) {
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			// Background non-overlay OnEscape (hitAt == -1) must NOT steal Escape from web pages!
			c.OnEscape(func() {})
			c.Shortcut(MustChord("f12"), func() {})
		})
	}, Sz(300, 200))
	defer p.Close()
	// Even an exclusive bare Escape must NOT steal bare Escape without an active FocusTrap/overlay.
	p.Window().Shortcut("escape", func() {}).Exclusive()

	p.Step(0)
	snap := p.ShortcutSnapshot()
	if snap.ShouldIntercept(KeyEscape, Mods{}) {
		t.Fatal("background OnEscape or exclusive bare Escape must NOT steal Escape from web pages")
	}
	if !snap.ShouldIntercept(KeyF12, Mods{}) {
		t.Fatal("registered F12 function shortcut MUST be intercepted")
	}
}

func TestWebViewHideShowRestoresOpacityCache(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "hide-show"})
	defer ctrl.Close()

	showWeb := State(true)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(showWeb) {
				c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}, r)
			}
		})
	}, Sz(300, 300))
	defer p.Close()
	p.SetWebViewDriver(drv)

	p.Step(0)
	if p.WebViewOpaque() {
		t.Fatal("expected opaque=false while WebView mounted")
	}

	// Window.Hide() detaches with setOpaque=nil -> must invalidate opaqueInit cache!
	p.Window().Hide()
	RunAction(SetTo(showWeb, false))
	p.Window().Show()
	p.Step(16 * time.Millisecond)

	if !p.WebViewOpaque() {
		t.Fatal("expected opaque=true restored on first frame after Hide/Show without WebView slots")
	}
}

func TestWebViewInterceptedShortcutForwardsToWindowOnce(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "shortcut-fwd"})
	defer ctrl.Close()

	cmdKCount := 0
	f12Count := 0
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Shortcut(MustChord("cmd+k"), func() { cmdKCount++ })
			c.Shortcut(MustChord("f12"), func() { f12Count++ })
			c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}, r)
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	v := drv.Views[0]
	// Bare 'a' and bare Escape MUST NOT be intercepted.
	if v.SimulateKey(webview.KeyEvent{Key: KeyA}) {
		t.Fatal("bare 'a' must not be intercepted")
	}
	if v.SimulateKey(webview.KeyEvent{Key: KeyEscape}) {
		t.Fatal("bare Escape without FocusTrap/overlay must not be intercepted")
	}

	// Cmd+K and F12 MUST be intercepted and delivered to ggui once without sticking modifiers.
	cmdMods := MustChord("cmd+k").held()
	if !v.SimulateKey(webview.KeyEvent{Key: KeyK, Mods: cmdMods}) {
		t.Fatal("expected Cmd+K to be intercepted")
	}
	if !v.SimulateKey(webview.KeyEvent{Key: KeyF12}) {
		t.Fatal("expected F12 to be intercepted")
	}
	p.Step(16 * time.Millisecond)

	if cmdKCount != 1 || f12Count != 1 {
		t.Fatalf("shortcut counts = (cmd+k:%d, f12:%d), want (1, 1)", cmdKCount, f12Count)
	}
	if got := p.Window().keyboard.Mods(); got != (Mods{}) {
		t.Fatalf("keyboard modifiers stuck after intercepted WebView shortcut: %+v", got)
	}
}

// KeyA is the zero KeyboardKey. A chord on it is a chord like any other: the
// snapshot must carry it and a WebView must hand it over.
func TestWebViewShortcutKeyAIsAKey(t *testing.T) {
	if KeyA != 0 {
		t.Skip("KeyA is no longer the zero key; the zero-value hazard this guards is gone")
	}
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "key-a"})
	defer ctrl.Close()

	selectAll, painted := 0, 0
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Shortcut(MustChord("cmd+shift+a"), func() { painted++ })
			c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}, r)
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Window().Shortcut("cmd+a", func() { selectAll++ })
	p.Step(0)

	cmd := MustChord("cmd+a").held()
	cmdShift := MustChord("cmd+shift+a").held()
	snap := p.ShortcutSnapshot()
	if !snap.ShouldIntercept(KeyA, cmd) {
		t.Fatalf("Cmd+A, a registered shortcut, is not intercepted: %+v", snap)
	}
	if !snap.ShouldIntercept(KeyA, cmdShift) {
		t.Fatalf("Cmd+Shift+A, a painted shortcut, is not intercepted: %+v", snap)
	}
	if snap.ShouldIntercept(KeyA, Mods{}) || snap.ShouldIntercept(KeyA, Mods{Shift: true}) {
		t.Fatal("a bare or shifted 'a' is typing and must stay the page's")
	}
	if snap.ShouldIntercept(KeyB, cmd) {
		t.Fatal("Cmd+B is no shortcut here and must stay the page's")
	}
	if snap.ShouldIntercept(-1, cmd) || snap.ShouldIntercept(-1, Mods{}) {
		t.Fatal("a key the backend has no name for (negative) must never be intercepted")
	}
	for _, ch := range append(append([]Chord(nil), snap.ModifiedChords...), snap.ExclusiveChords...) {
		if ch == (Chord{}) {
			t.Fatalf("the snapshot holds the zero Chord: %+v", snap)
		}
	}

	// The same through a native view: intercepted, and run once each.
	v := drv.Views[0]
	if !v.SimulateKey(webview.KeyEvent{Key: KeyA, Mods: cmd}) {
		t.Fatal("the view was not told to hand Cmd+A over")
	}
	if !v.SimulateKey(webview.KeyEvent{Key: KeyA, Mods: cmdShift}) {
		t.Fatal("the view was not told to hand Cmd+Shift+A over")
	}
	if v.SimulateKey(webview.KeyEvent{Key: KeyA}) {
		t.Fatal("the view was told to hand a bare 'a' over")
	}
	p.Step(16 * time.Millisecond)
	if selectAll != 1 || painted != 1 {
		t.Fatalf("shortcuts ran (cmd+a:%d, cmd+shift+a:%d) times, want (1, 1)", selectAll, painted)
	}
	if got := p.Window().keyboard.Mods(); got != (Mods{}) {
		t.Fatalf("modifiers stuck after the intercepted chords: %+v", got)
	}
}

func TestWebViewShortcutSnapshotInspectorChord(t *testing.T) {
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(*Canvas, Rect) {})
	}, Sz(300, 200))
	defer p.Close()
	p.Step(0)
	mods := MustChord("cmd+shift+a").held()
	if p.ShortcutSnapshot().ShouldIntercept(KeyA, mods) {
		t.Fatal("no inspector and no shortcut: Cmd+Shift+A is the page's")
	}

	// The inspector's chord goes to the window ahead of every shortcut
	// (Window.onKeyEvent), so a WebView must hand it over too.
	w := p.Window()
	w.cfg.Inspector = "cmd+shift+a"
	w.inspectChord = MustChord(w.cfg.Inspector)
	w.Repaint()
	p.Step(16 * time.Millisecond)
	if !p.ShortcutSnapshot().ShouldIntercept(KeyA, mods) {
		t.Fatalf("the inspector's chord is not intercepted: %+v", p.ShortcutSnapshot())
	}

	w.cfg.Inspector = "f12"
	w.inspectChord = MustChord("f12")
	w.Repaint()
	p.Step(16 * time.Millisecond)
	snap := p.ShortcutSnapshot()
	if !snap.ShouldIntercept(KeyF12, Mods{}) || snap.ShouldIntercept(KeyA, mods) {
		t.Fatalf("a function-key inspector chord: %+v", snap)
	}
}

// settle steps p until a frame is skipped, so that the next frame painted is
// painted for what the test does next.
func settle(t *testing.T, p *WindowProbe) {
	t.Helper()
	for range 8 {
		if p.Step(16*time.Millisecond).Painted == FrameSkipped {
			return
		}
	}
	t.Fatal("the window never came to rest")
}

func TestWebViewInvalidateRepaintsSlot(t *testing.T) {
	for _, mode := range []webview.RenderMode{webview.RenderTexture, webview.RenderUnderlay} {
		t.Run(mode.String(), func(t *testing.T) {
			drv := webview.NewMockDriver(mode)
			ctrl := NewWebViewController(WebViewConfig{StoreID: "invalidate-" + mode.String()})
			defer ctrl.Close()
			p := NewWindowProbe(func() Widget {
				return &fixedBoxWidget{rect: Rct(Pt(10, 10), Sz(200, 150)), child: WebView(ctrl)}
			}, Sz(300, 200))
			defer p.Close()
			p.SetWebViewDriver(drv)
			p.Step(0)
			v := drv.Views[0]
			_, _, _, _, gen := v.State()
			settle(t, p)

			// A new frame of the page, announced from the engine's own thread.
			reads := v.TextureReads()
			done := make(chan struct{})
			go func() {
				defer close(done)
				v.SimulateInvalidate(gen)
			}()
			<-done
			fr := p.Step(16 * time.Millisecond)
			if fr.Painted != FrameWhole {
				t.Fatalf("after OnInvalidate the frame was %v, want painted whole", fr.Painted)
			}
			if mode == webview.RenderTexture && v.TextureReads() <= reads {
				t.Fatal("the frame after OnInvalidate did not paint the slot: Texture was not read again")
			}
			if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameSkipped {
				t.Fatalf("one OnInvalidate painted a second frame: %v", fr.Painted)
			}

			// Sixty of them before a frame comes are one frame.
			for range 60 {
				v.SimulateInvalidate(gen)
			}
			if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameWhole {
				t.Fatalf("after a burst of OnInvalidate the frame was %v, want painted whole", fr.Painted)
			}
			if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameSkipped {
				t.Fatalf("a burst of OnInvalidate painted a second frame: %v", fr.Painted)
			}
			// And the flag that coalesces them is down again for the next.
			v.SimulateInvalidate(gen)
			if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameWhole {
				t.Fatalf("an OnInvalidate after a painted burst was dropped: %v", fr.Painted)
			}
			settle(t, p)

			// One from a lease the view no longer holds is not this window's.
			v.SimulateInvalidate(gen + 100)
			if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameSkipped {
				t.Fatalf("a stale OnInvalidate painted a frame: %v", fr.Painted)
			}
		})
	}
}

// fakeClock is a clock a test moves.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func TestWebViewRecoverableCrashOnlyRecordsError(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "crash-soft"})
	defer ctrl.Close()
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	v := drv.Views[0]
	_, _, _, _, gen := v.State()

	v.SimulateCrash(gen, false, "gpu process restarted")
	p.Step(16 * time.Millisecond)
	if got := reactive.Peek(ctrl.LastError()); got != "gpu process restarted" {
		t.Fatalf("LastError = %q, want the crash's message", got)
	}
	if _, visible, _, closed, _ := v.State(); !visible || closed {
		t.Fatalf("a recoverable crash took the view away: visible=%v closed=%v", visible, closed)
	}
	if len(drv.Views) != 1 || !reactive.Peek(ctrl.Available()) || p.WebViewOpaque() {
		t.Fatalf("a recoverable crash changed the slot: views=%d available=%v opaque=%v",
			len(drv.Views), reactive.Peek(ctrl.Available()), p.WebViewOpaque())
	}
}

func TestWebViewFatalCrashReattachesWithBoundedBackoff(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "crash-hard", InitialURL: "http://n-a.localhost:3000/app"})
	defer ctrl.Close()
	clk := &fakeClock{t: time.Unix(1_800_000_000, 0)}
	ctrl.host.now = clk.now
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	if p.WebViewOpaque() || len(drv.Views) != 1 {
		t.Fatalf("before any crash: opaque=%v views=%d", p.WebViewOpaque(), len(drv.Views))
	}

	// crash kills the newest view and checks the slot fell back to the
	// opaque placeholder with the view closed and nothing passed through.
	crash := func(n int) {
		t.Helper()
		v := drv.Views[len(drv.Views)-1]
		_, _, _, _, gen := v.State()
		// A crash of a lease the view no longer holds is not this one's.
		v.SimulateCrash(gen+100, true, "stale")
		p.Step(16 * time.Millisecond)
		if _, _, _, closed, _ := v.State(); closed {
			t.Fatalf("crash %d: a stale OnCrashed closed the view", n)
		}
		v.SimulateCrash(gen, true, "renderer gone")
		p.Step(16 * time.Millisecond)
		if _, visible, _, closed, _ := v.State(); visible || !closed {
			t.Fatalf("crash %d: the dead view was left visible=%v closed=%v", n, visible, closed)
		}
		if !p.WebViewOpaque() {
			t.Fatalf("crash %d: the surface stayed non-opaque over a dead view", n)
		}
		if pt := p.WebViewPassThrough(); len(pt) != 0 {
			t.Fatalf("crash %d: pass-through left over a dead view: %v", n, pt)
		}
		if reactive.Peek(ctrl.Available()) || reactive.Peek(ctrl.LastError()) != "renderer gone" {
			t.Fatalf("crash %d: available=%v lastError=%q", n, reactive.Peek(ctrl.Available()), reactive.Peek(ctrl.LastError()))
		}
		if ctrl.Closed() || ctrl.Suspended() {
			t.Fatalf("crash %d: a crash closed or suspended the controller", n)
		}
	}
	// waitFor steps past a backoff and checks a view is made only once it has passed.
	waitFor := func(n int, backoff time.Duration) {
		t.Helper()
		views := len(drv.Views)
		clk.advance(backoff - time.Millisecond)
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if len(drv.Views) != views || !p.WebViewOpaque() {
			t.Fatalf("crash %d: a view was made %v into a backoff of %v", n, backoff-time.Millisecond, backoff)
		}
		clk.advance(time.Millisecond)
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
		if len(drv.Views) != views+1 {
			t.Fatalf("crash %d: no view was made after its backoff of %v", n, backoff)
		}
		v := drv.Views[len(drv.Views)-1]
		if _, visible, _, closed, _ := v.State(); !visible || closed {
			t.Fatalf("crash %d: the new view is visible=%v closed=%v", n, visible, closed)
		}
		if v.URL != "http://n-a.localhost:3000/app" {
			t.Fatalf("crash %d: the new view loads %q, want the page that crashed", n, v.URL)
		}
		if p.WebViewOpaque() || !reactive.Peek(ctrl.Available()) {
			t.Fatalf("crash %d: after recovery opaque=%v available=%v", n, p.WebViewOpaque(), reactive.Peek(ctrl.Available()))
		}
	}

	crash(1)
	waitFor(1, webViewCrashBackoff)
	crash(2)
	waitFor(2, 2*webViewCrashBackoff)
	crash(3)
	waitFor(3, 4*webViewCrashBackoff)

	// The fourth within the minute spends the budget: the placeholder stays.
	crash(4)
	views := len(drv.Views)
	for range 5 {
		clk.advance(10 * time.Minute)
		p.Window().Repaint()
		p.Step(16 * time.Millisecond)
	}
	if len(drv.Views) != views || !p.WebViewOpaque() || reactive.Peek(ctrl.Available()) {
		t.Fatalf("a view was made after the crash budget was spent: views=%d (was %d) opaque=%v", len(drv.Views), views, p.WebViewOpaque())
	}

	// Until the application asks for the page again.
	ctrl.Reload()
	p.Step(16 * time.Millisecond)
	if len(drv.Views) != views+1 || p.WebViewOpaque() {
		t.Fatalf("Reload did not bring the view back: views=%d (was %d) opaque=%v", len(drv.Views), views, p.WebViewOpaque())
	}

	// Crashes more than a minute apart never add up.
	for i := range 6 {
		clk.advance(webViewCrashWindow + time.Second)
		crash(10 + i)
		waitFor(10+i, webViewCrashBackoff)
	}
}

func TestWebViewPendingViewStaysOpaqueUntilPresentable(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	drv.CreatePending = true
	ctrl := NewWebViewController(WebViewConfig{StoreID: "pending"})
	defer ctrl.Close()
	slot := image.Rect(20, 30, 220, 180)
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(20, 30), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 200))
	p.SetWebViewDriver(drv)
	p.Step(0)
	p.Step(16 * time.Millisecond)

	if len(drv.Views) != 1 {
		t.Fatalf("the pending view was created %d times, want once", len(drv.Views))
	}
	v := drv.Views[0]
	hidden := func(when string) {
		t.Helper()
		if !p.WebViewOpaque() {
			t.Fatalf("%s: the surface is non-opaque over a view that is not presentable", when)
		}
		if pt := p.WebViewPassThrough(); len(pt) != 0 {
			t.Fatalf("%s: pass-through over a view that is not presentable: %v", when, pt)
		}
		if _, visible, _, _, _ := v.State(); visible {
			t.Fatalf("%s: a view that is not presentable was shown", when)
		}
	}
	hidden("while pending")
	for _, op := range drv.SnapshotOps() {
		if op.Kind == "visible" && op.Visible {
			t.Fatal("a pending view was shown before it was presentable")
		}
	}
	// It is still told where it is, to be created at that size.
	if bounds, _, _, _, _ := v.State(); bounds != slot {
		t.Fatalf("the pending view's bounds = %v, want %v", bounds, slot)
	}
	if region, _ := v.VisibleRegion(); len(region) != 0 {
		t.Fatalf("a pending view was given a visible region: %v", region)
	}
	settle(t, p)

	// The engine finishes: the view says so, and the next frame reveals it.
	v.SetPresentable(true)
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameWhole {
		t.Fatalf("the frame after the view became presentable was %v", fr.Painted)
	}
	if p.WebViewOpaque() {
		t.Fatal("the surface stayed opaque over a presentable view")
	}
	if !pointInImageRects(Pt(100, 100), p.WebViewPassThrough()) {
		t.Fatalf("the presentable view's hole is not passed through: %v", p.WebViewPassThrough())
	}
	if bounds, visible, _, _, _ := v.State(); !visible || bounds != slot {
		t.Fatalf("the presentable view: visible=%v bounds=%v", visible, bounds)
	}
	if len(drv.Views) != 1 {
		t.Fatalf("revealing the view created another: %d", len(drv.Views))
	}

	// It stops being presentable: back under the placeholder, still mounted.
	v.SetPresentable(false)
	p.Step(16 * time.Millisecond)
	hidden("after it stopped being presentable")
	if _, _, _, closed, _ := v.State(); closed {
		t.Fatal("a view that stopped being presentable was closed")
	}
	v.SetPresentable(true)
	p.Step(16 * time.Millisecond)
	if p.WebViewOpaque() {
		t.Fatal("the view did not come back when presentable again")
	}

	// A window that closes over a view still pending releases its lease.
	v.SetPresentable(false)
	p.Step(16 * time.Millisecond)
	p.Close()
	owner, _ := ctrl.host.owners()
	if owner != nil {
		t.Fatal("closing the window left a view that was not presentable leased to it")
	}
	if _, _, _, closed, _ := v.State(); closed {
		t.Fatal("closing the window closed the controller's view")
	}
}

func TestWebViewPendingTextureDrawsNoTexture(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderTexture)
	drv.CreatePending = true
	ctrl := NewWebViewController(WebViewConfig{StoreID: "pending-texture"})
	defer ctrl.Close()
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	p.Step(16 * time.Millisecond)
	v := drv.Views[0]
	if n := v.TextureReads(); n != 0 {
		t.Fatalf("the texture of a view that is not presentable was read %d times", n)
	}
	if _, visible, _, _, _ := v.State(); visible {
		t.Fatal("a view that is not presentable was shown")
	}
	v.SetPresentable(true)
	p.Step(16 * time.Millisecond)
	if v.TextureReads() == 0 {
		t.Fatal("the texture of a presentable view was not read")
	}
	if _, visible, _, _, _ := v.State(); !visible {
		t.Fatal("a presentable view was not shown")
	}
}

func TestWebViewForwardsPointerInput(t *testing.T) {
	for _, mode := range []webview.RenderMode{webview.RenderTexture, webview.RenderUnderlay} {
		t.Run(mode.String(), func(t *testing.T) {
			drv := webview.NewMockDriver(mode)
			drv.PointerInput = true
			ctrl := NewWebViewController(WebViewConfig{StoreID: "pointer-" + mode.String()})
			defer ctrl.Close()
			clk := &fakeClock{t: time.Unix(1_800_000_000, 0)}
			ctrl.host.now = clk.now

			overlay := &hoverTracker{}
			showOverlay := State(false)
			overlayRect := Rct(Pt(250, 100), Sz(100, 80)) // over the slot's lower right
			p := NewWindowProbe(func() Widget {
				return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(100, 50), Sz(300, 200)), child: WebView(ctrl)}, r)
					if reactive.Get(showOverlay) {
						c.Paint(&positionedOverlayWidget{rect: overlayRect, fill: color.NRGBA{R: 30, G: 30, B: 30, A: 255}, hit: overlay}, r)
					}
				})
			}, Sz(500, 300))
			defer p.Close()
			p.SetWebViewDriver(drv)
			p.Step(0)
			// A texture's slot painted before it had a view; the frame its
			// attaching asks for registers the region that takes the pointer.
			p.Step(16 * time.Millisecond)
			v := drv.Views[0]

			if mode == webview.RenderUnderlay {
				// The hole is there, but the pointer must reach ggui to be
				// forwarded: nothing is passed through to the OS.
				if p.WebViewOpaque() {
					t.Fatal("the underlay's hole was not punched")
				}
				if pt := p.WebViewPassThrough(); len(pt) != 0 {
					t.Fatalf("pass-through published for a view ggui forwards the pointer to: %v", pt)
				}
			}

			step := func() []webview.PointerInput {
				t.Helper()
				v.ResetInputs()
				clk.advance(16 * time.Millisecond)
				p.Step(16 * time.Millisecond)
				return v.PointerInputs()
			}
			want := func(got []webview.PointerInput, kinds ...webview.PointerKind) {
				t.Helper()
				if len(got) != len(kinds) {
					t.Fatalf("forwarded %+v, want kinds %v", got, kinds)
				}
				for i, k := range kinds {
					if got[i].Kind != k {
						t.Fatalf("forwarded %+v, want kinds %v", got, kinds)
					}
				}
			}

			// Entering: view-local coordinates, from the slot's corner.
			p.Move(Pt(150, 80))
			got := step()
			want(got, webview.PointerEnter)
			if got[0].X != 50 || got[0].Y != 30 || got[0].Buttons != 0 {
				t.Fatalf("enter = %+v, want at (50,30) with no button", got[0])
			}
			// Resting there is not moving.
			want(step())
			p.Move(Pt(160, 95))
			got = step()
			want(got, webview.PointerMove)
			if got[0].X != 60 || got[0].Y != 45 {
				t.Fatalf("move = %+v, want at (60,45)", got[0])
			}

			// A click, then a second soon after at the same place.
			p.Press(Pt(160, 95))
			got = step()
			want(got, webview.PointerDown)
			if d := got[0]; d.Button != webview.PointerButtonLeft || d.Buttons != webview.PointerButtonLeft.Mask() || d.ClickCount != 1 || d.X != 60 || d.Y != 45 {
				t.Fatalf("down = %+v, want the left button's first click at (60,45)", d)
			}
			p.Release(Pt(160, 95))
			got = step()
			want(got, webview.PointerUp)
			if u := got[0]; u.Button != webview.PointerButtonLeft || u.Buttons != 0 || u.ClickCount != 1 {
				t.Fatalf("up = %+v, want the left button released, no button held", u)
			}
			p.Press(Pt(160, 95))
			got = step()
			want(got, webview.PointerDown)
			if got[0].ClickCount != 2 {
				t.Fatalf("the second press soon after = %+v, want ClickCount 2", got[0])
			}
			p.Release(Pt(160, 95))
			if got = step(); len(got) != 1 || got[0].ClickCount != 2 {
				t.Fatalf("the second release = %+v, want ClickCount 2", got)
			}
			// A press long after is a first click again, as is one elsewhere,
			// which the page hears move there first.
			clk.advance(2 * nativeClickInterval)
			p.Press(Pt(160, 95))
			if got = step(); len(got) != 1 || got[0].ClickCount != 1 {
				t.Fatalf("a press long after = %+v, want ClickCount 1", got)
			}
			p.Release(Pt(160, 95))
			step()
			p.Press(Pt(190, 95))
			got = step()
			want(got, webview.PointerMove, webview.PointerDown)
			if got[0].X != 90 || got[1].X != 90 || got[1].ClickCount != 1 {
				t.Fatalf("a press elsewhere = %+v, want a move to (90,45) then a first click there", got)
			}

			// Held, the pointer is followed out of the slot, and released there.
			p.Move(Pt(40, 20))
			got = step()
			want(got, webview.PointerMove)
			if m := got[0]; m.X != -60 || m.Y != -30 || m.Buttons != webview.PointerButtonLeft.Mask() {
				t.Fatalf("drag out = %+v, want at (-60,-30) with the left button held", m)
			}
			p.Release(Pt(40, 20))
			got = step()
			if len(got) == 0 || got[0].Kind != webview.PointerUp || got[0].Buttons != 0 {
				t.Fatalf("release outside = %+v, want the button's release first", got)
			}
			// Once let go outside, the pointer has left.
			got = append(got, step()...)
			if last := got[len(got)-1]; last.Kind != webview.PointerLeave {
				t.Fatalf("after releasing outside the page heard %+v, want a leave last", got)
			}
			want(step())

			// The wheel, and a trackpad's pixels.
			p.Scroll(Pt(200, 150), Pt(0, -2))
			step()
			wheels := v.WheelInputs()
			if len(wheels) != 1 {
				t.Fatalf("a wheel scroll forwarded %+v, want one", wheels)
			}
			if wh := wheels[0]; wh.X != 100 || wh.Y != 100 || wh.DeltaX != 0 || wh.DeltaY != -2*WheelLine || wh.Precise {
				t.Fatalf("wheel = %+v, want two lines up at (100,100), not precise", wh)
			}
			p.Trackpad(Pt(200, 150), Pt(3, 7))
			step()
			// ggui routes each axis of a scroll by itself, so a diagonal one
			// reaches the page as its two parts.
			var dx, dy float64
			wheels = v.WheelInputs()
			for _, wh := range wheels {
				if !wh.Precise || wh.X != 100 || wh.Y != 100 {
					t.Fatalf("trackpad = %+v, want precise scrolls at (100,100)", wheels)
				}
				dx, dy = dx+wh.DeltaX, dy+wh.DeltaY
			}
			if len(wheels) == 0 || dx != 3 || dy != 7 {
				t.Fatalf("trackpad = %+v, want (3,7) pixels in all", wheels)
			}

			// What ggui paints over the slot takes the pointer from the page.
			RunAction(SetTo(showOverlay, true))
			step()
			p.Move(Pt(300, 140)) // over the overlay, inside the slot
			got = step()
			for _, in := range got {
				if in.Kind == webview.PointerMove || in.Kind == webview.PointerEnter {
					t.Fatalf("the page heard the pointer under an overlay: %+v", got)
				}
			}
			if len(got) == 0 || got[len(got)-1].Kind != webview.PointerLeave {
				t.Fatalf("moving under an overlay forwarded %+v, want a leave", got)
			}
			if !overlay.hovered {
				t.Fatal("the overlay over the slot is not hovered")
			}
			p.Click(Pt(300, 140))
			want(step())
			p.Scroll(Pt(300, 140), Pt(0, 1))
			step()
			if wheels = v.WheelInputs(); len(wheels) != 0 {
				t.Fatalf("the page heard a scroll over an overlay: %+v", wheels)
			}
			// Beside the overlay the page has the pointer again.
			p.Move(Pt(120, 70))
			got = step()
			want(got, webview.PointerEnter)
			if got[0].X != 20 || got[0].Y != 20 {
				t.Fatalf("enter beside the overlay = %+v, want at (20,20)", got[0])
			}
		})
	}
}

func TestWebViewWithoutPointerInputForwardsNone(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderTexture)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "no-pointer"})
	defer ctrl.Close()
	under := &hoverTracker{}
	p := NewWindowProbe(func() Widget {
		return &stackWidget{children: []Widget{
			&hoverButtonWidget{rect: Rct(Pt(0, 0), Sz(300, 200)), h: under},
			&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(300, 200)), child: WebView(ctrl)},
		}}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	p.Move(Pt(50, 50))
	p.Step(16 * time.Millisecond)
	if _, ok := webview.View(drv.Views[0]).(webview.PointerInputView); ok {
		t.Fatal("a MockView implements PointerInputView without its driver's PointerInput")
	}
	// The slot of a view that takes no pointer from ggui registers no
	// pointer region: what is under it is still reached.
	if !under.hovered {
		t.Fatal("a WebView that takes no pointer input from ggui took the pointer")
	}
}

func TestWebViewCursorFollowsPage(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderTexture)
	drv.PointerInput = true
	ctrl := NewWebViewController(WebViewConfig{StoreID: "cursor"})
	defer ctrl.Close()
	showOverlay := State(false)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(&fixedBoxWidget{rect: Rct(Pt(100, 50), Sz(300, 200)), child: WebView(ctrl)}, r)
			if reactive.Get(showOverlay) {
				c.Paint(&positionedOverlayWidget{rect: Rct(Pt(150, 80), Sz(100, 80)), fill: color.NRGBA{A: 255}, hit: &hoverTracker{}}, r)
				c.HitCursor(Rct(Pt(150, 80), Sz(100, 80)), CursorShapeDefault)
			}
		})
	}, Sz(500, 300))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	v := drv.Views[0]

	p.Move(Pt(200, 120))
	p.Step(16 * time.Millisecond)
	if got := p.Window().cursor; got != CursorShapeDefault {
		t.Fatalf("cursor over a page that asks for none = %v, want the arrow", got)
	}
	settle(t, p)

	// Over a link the page asks for the hand, and says so.
	v.SetCursor(CursorShapePointer)
	if fr := p.Step(16 * time.Millisecond); fr.Painted == FrameSkipped {
		t.Fatal("the page's change of cursor painted no frame")
	}
	if got := p.Window().cursor; got != CursorShapePointer {
		t.Fatalf("cursor over the page = %v, want the page's %v", got, CursorShapePointer)
	}
	// Off the slot it is the window's own again.
	p.Move(Pt(20, 20))
	p.Step(16 * time.Millisecond)
	if got := p.Window().cursor; got != CursorShapeDefault {
		t.Fatalf("cursor off the slot = %v, want the arrow", got)
	}
	// And over what covers the slot, the cover's.
	RunAction(SetTo(showOverlay, true))
	p.Move(Pt(200, 120))
	p.Step(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	if got := p.Window().cursor; got != CursorShapeDefault {
		t.Fatalf("cursor over an overlay covering the slot = %v, want the overlay's arrow", got)
	}
	p.Move(Pt(350, 220)) // the slot, beside the overlay
	p.Step(16 * time.Millisecond)
	if got := p.Window().cursor; got != CursorShapePointer {
		t.Fatalf("cursor beside the overlay = %v, want the page's %v", got, CursorShapePointer)
	}
}

func TestWebViewForwardsKeysInTextureMode(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderTexture)
	drv.PointerInput = true
	ctrl := NewWebViewController(WebViewConfig{StoreID: "keys"})
	defer ctrl.Close()
	other := noopKeyHandler{}
	bare, chord := 0, 0
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Shortcut(MustChord("cmd+k"), func() { chord++ })
			c.Shortcut(MustChord("f12"), func() { bare++ })
			c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}, r)
			c.HitKey(Rct(Pt(220, 0), Sz(60, 60)), other)
			c.HitPointer(Rct(Pt(220, 0), Sz(60, 60)), &hoverTracker{})
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	v := drv.Views[0]

	// Unfocused, the page hears no key.
	p.Key("b")
	p.Step(16 * time.Millisecond)
	if got := v.KeyInputs(); len(got) != 0 {
		t.Fatalf("an unfocused WebView was sent keys: %+v", got)
	}

	// A click in the slot focuses it, in ggui and in the page.
	p.Click(Pt(50, 50))
	p.Step(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	if _, _, focused, _, _ := v.State(); !focused {
		t.Fatal("clicking the slot did not focus the view")
	}

	// A typed key: down, its text, up.
	v.ResetInputs()
	p.Window().handle(ggwd.KeyEvent{Key: KeyB, Pressed: true})
	p.Text("b")
	p.Step(16 * time.Millisecond)
	p.Window().handle(ggwd.KeyEvent{Key: KeyB})
	p.Step(16 * time.Millisecond)
	keys := v.KeyInputs()
	if len(keys) != 2 || keys[0].Key != KeyB || !keys[0].Pressed || keys[0].Repeat || keys[1].Key != KeyB || keys[1].Pressed {
		t.Fatalf("typing b sent %+v, want b down then b up", keys)
	}
	if texts := v.TextInputs(); len(texts) != 1 || texts[0] != "b" {
		t.Fatalf("typing b sent text %q, want \"b\"", texts)
	}

	// The key 'a' is the zero key, and a key all the same.
	v.ResetInputs()
	p.Key("a")
	p.Step(16 * time.Millisecond)
	if keys = v.KeyInputs(); len(keys) != 2 || keys[0].Key != KeyA || !keys[0].Pressed || keys[1].Pressed {
		t.Fatalf("typing a sent %+v, want a down then a up", keys)
	}

	// Held, it repeats; a chord with Shift keeps its modifier.
	v.ResetInputs()
	p.Window().handle(ggwd.KeyEvent{Key: KeyArrowDown, Pressed: true, Modifiers: Mods{Shift: true}})
	p.Step(16 * time.Millisecond)
	p.Window().handle(ggwd.KeyEvent{Key: KeyArrowDown, Pressed: true, Repeat: true, Modifiers: Mods{Shift: true}})
	p.Step(16 * time.Millisecond)
	keys = v.KeyInputs()
	if len(keys) != 2 || keys[0].Repeat || !keys[1].Repeat || !keys[1].Pressed || !keys[1].Mods.Shift {
		t.Fatalf("holding Shift+Down sent %+v, want a press then a repeat, both shifted", keys)
	}

	// The chords ggui runs ahead of web content are ggui's, not the page's.
	v.ResetInputs()
	p.Key("cmd+k", "f12")
	p.Step(16 * time.Millisecond)
	if chord != 1 || bare != 1 {
		t.Fatalf("shortcuts ran (cmd+k:%d, f12:%d) times, want (1, 1)", chord, bare)
	}
	for _, k := range v.KeyInputs() {
		if k.Pressed && (k.Key == KeyK || k.Key == KeyF12) {
			t.Fatalf("a chord ggui ran was also sent to the page: %+v", v.KeyInputs())
		}
	}

	// Focus leaving the slot lets go, in the page, of what it still holds.
	v.ResetInputs()
	p.Window().handle(ggwd.KeyEvent{Key: KeyX, Pressed: true})
	p.Step(16 * time.Millisecond)
	p.Click(Pt(240, 20))
	p.Step(16 * time.Millisecond)
	keys = v.KeyInputs()
	if len(keys) < 2 || keys[0].Key != KeyX || !keys[0].Pressed {
		t.Fatalf("pressing x sent %+v", keys)
	}
	released := false
	for _, k := range keys[1:] {
		if k.Key == KeyX && !k.Pressed {
			released = true
		}
	}
	if !released {
		t.Fatalf("focus left the slot with x held and the page never heard it released: %+v", keys)
	}
	if _, _, focused, _, _ := v.State(); focused {
		t.Fatal("the view kept the focus after a click elsewhere")
	}
	v.ResetInputs()
	p.Key("b")
	p.Step(16 * time.Millisecond)
	if got := v.KeyInputs(); len(got) != 0 {
		t.Fatalf("a WebView that lost the focus was sent keys: %+v", got)
	}
}

func TestWebViewUnderlayForwardsNoKeys(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	drv.PointerInput = true
	ctrl := NewWebViewController(WebViewConfig{StoreID: "keys-underlay"})
	defer ctrl.Close()
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	v := drv.Views[0]
	p.Click(Pt(50, 50))
	p.Step(16 * time.Millisecond)
	p.Step(16 * time.Millisecond)
	if _, _, focused, _, _ := v.State(); !focused {
		t.Fatal("clicking the slot did not focus the view")
	}
	// A native underlay holds the OS focus and reads the keyboard itself.
	p.Key("b")
	p.Text("b")
	p.Step(16 * time.Millisecond)
	if keys, texts := v.KeyInputs(), v.TextInputs(); len(keys) != 0 || len(texts) != 0 {
		t.Fatalf("an underlay WebView was sent keys %+v and text %q", keys, texts)
	}
}

func TestWebViewWindowMoveReachesMountedViews(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	shown := NewWebViewController(WebViewConfig{StoreID: "move-shown"})
	defer shown.Close()
	elsewhere := NewWebViewController(WebViewConfig{StoreID: "move-elsewhere"})
	defer elsewhere.Close()
	show := State(true)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(show) {
				c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(shown)}, r)
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	other := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(elsewhere)}
	}, Sz(300, 200))
	defer other.Close()
	other.SetWebViewDriver(drv)
	p.Step(0)
	other.Step(0)
	v, vOther := drv.Views[0], drv.Views[1]

	p.handle(ggwd.MoveEvent{X: 40, Y: 60})
	p.handle(ggwd.MoveEvent{X: 41, Y: 60})
	if got := v.WindowMoves(); got != 2 {
		t.Fatalf("the mounted view heard %d of 2 window moves", got)
	}
	if got := vOther.WindowMoves(); got != 0 {
		t.Fatalf("a view in another window heard %d moves of this one", got)
	}
	// A resize moves nothing on screen that SetBounds does not already tell.
	p.handle(ggwd.ResizeEvent{Width: 300, Height: 200})
	if got := v.WindowMoves(); got != 2 {
		t.Fatalf("a resize was reported as a move: %d", got)
	}
	// Unmounted, the view is no longer this window's to tell.
	RunAction(SetTo(show, false))
	p.Step(16 * time.Millisecond)
	p.handle(ggwd.MoveEvent{X: 50, Y: 60})
	if got := v.WindowMoves(); got != 2 {
		t.Fatalf("an unmounted view heard a window move: %d", got)
	}
}

func TestWebViewVisibleRegionExcludesOccluders(t *testing.T) {
	for _, pointer := range []bool{false, true} {
		name := "os-pointer"
		if pointer {
			name = "forwarded-pointer"
		}
		t.Run(name, func(t *testing.T) {
			drv := webview.NewMockDriver(webview.RenderUnderlay)
			drv.PointerInput = pointer
			ctrl := NewWebViewController(WebViewConfig{StoreID: "region-" + name})
			defer ctrl.Close()
			showPopover := State(false)
			slot := image.Rect(100, 50, 500, 350)
			p := NewWindowProbe(func() Widget {
				return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(100, 50), Sz(400, 300)), child: WebView(ctrl)}, r)
					if reactive.Get(showPopover) {
						c.Paint(&positionedOverlayWidget{rect: Rct(Pt(200, 120), Sz(150, 100)), fill: color.NRGBA{R: 30, G: 30, B: 30, A: 240}, hit: &hoverTracker{}}, r)
					}
				})
			}, Sz(600, 400))
			defer p.Close()
			p.SetWebViewDriver(drv)
			p.Step(0)
			v := drv.Views[0]

			region, sets := v.VisibleRegion()
			if sets == 0 || len(region) != 1 || region[0] != slot {
				t.Fatalf("uncovered, the visible region = %v (set %d times), want the slot %v", region, sets, slot)
			}

			RunAction(SetTo(showPopover, true))
			p.Step(16 * time.Millisecond)
			region, sets2 := v.VisibleRegion()
			if sets2 <= sets {
				t.Fatal("a popover opened over the view and its visible region was not set again")
			}
			if pointInImageRects(Pt(250, 150), region) {
				t.Fatalf("the visible region holds a point under the popover: %v", region)
			}
			if !pointInImageRects(Pt(110, 60), region) || !pointInImageRects(Pt(450, 300), region) {
				t.Fatalf("the visible region lost points nothing covers: %v", region)
			}
			area := 0
			for i, r := range region {
				if r.Empty() || !r.In(slot) {
					t.Fatalf("visible rect %v is empty or outside the slot %v", r, slot)
				}
				for _, o := range region[i+1:] {
					if r.Overlaps(o) {
						t.Fatalf("visible rects %v and %v overlap", r, o)
					}
				}
				area += r.Dx() * r.Dy()
			}
			if want := slot.Dx()*slot.Dy() - 150*100; area != want {
				t.Fatalf("the visible region covers %d px, want the slot less the popover, %d", area, want)
			}
			if pointer {
				if pt := p.WebViewPassThrough(); len(pt) != 0 {
					t.Fatalf("pass-through published for a view ggui forwards the pointer to: %v", pt)
				}
			} else if pt := p.WebViewPassThrough(); !slices.Equal(pt, region) {
				t.Fatalf("pass-through %v and the visible region %v differ", pt, region)
			}

			RunAction(SetTo(showPopover, false))
			p.Step(16 * time.Millisecond)
			if region, _ = v.VisibleRegion(); len(region) != 1 || region[0] != slot {
				t.Fatalf("uncovered again, the visible region = %v, want the slot", region)
			}
		})
	}
}

func TestWebViewDrainsDriverOnPaint(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderTexture)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "drain"})
	defer ctrl.Close()
	show := State(false)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(show) {
				c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)

	// A window with no WebView costs the driver nothing.
	p.Step(0)
	p.Window().Repaint()
	p.Step(16 * time.Millisecond)
	if n := drv.Drains(); n != 0 {
		t.Fatalf("a window with no WebView drained the driver %d times", n)
	}

	// The frame that mounts the slot drains once it has painted.
	RunAction(SetTo(show, true))
	p.Step(16 * time.Millisecond)
	first := drv.Drains()
	if first == 0 {
		t.Fatal("the frame that mounted a WebView did not drain the driver")
	}
	settle(t, p)

	// Every frame painted after drains before its slots paint, so that what
	// was staged is what they draw, and after.
	v := drv.Views[0]
	_, _, _, _, gen := v.State()
	before := drv.Drains()
	v.SimulateInvalidate(gen)
	p.Step(16 * time.Millisecond)
	if got := drv.Drains() - before; got != 2 {
		t.Fatalf("a painted frame drained the driver %d times, want before and after its slots paint", got)
	}
	// A frame that paints nothing drains nothing.
	before = drv.Drains()
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameSkipped || drv.Drains() != before {
		t.Fatalf("a skipped frame (%v) drained the driver %d times", fr.Painted, drv.Drains()-before)
	}
}

func TestWebViewDetachAllFlushesPendingHides(t *testing.T) {
	for _, how := range []string{"hide", "close"} {
		t.Run(how, func(t *testing.T) {
			drv := webview.NewMockDriver(webview.RenderUnderlay)
			ctrl := NewWebViewController(WebViewConfig{StoreID: "flush-" + how})
			defer ctrl.Close()
			show := State(true)
			p := NewWindowProbe(func() Widget {
				return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
					if reactive.Get(show) {
						c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}, r)
					}
				})
			}, Sz(300, 300))
			defer p.Close()
			p.SetWebViewDriver(drv)
			p.SetDeferredWebPresents(true)
			p.Step(0)
			p.FlushWebPresents()
			v := drv.Views[0]
			if _, visible, _, _, _ := v.State(); !visible {
				t.Fatal("the view was not shown")
			}

			// The slot unmounts; the hide waits for a present that never comes,
			// because the window is hidden or closed first.
			RunAction(SetTo(show, false))
			p.Step(16 * time.Millisecond)
			if _, visible, _, _, _ := v.State(); !visible {
				t.Fatal("the hide ran before its present; the test proves nothing")
			}
			p.DropWebPresents()
			if how == "hide" {
				p.Window().Hide()
			} else {
				p.Window().Close()
			}
			if _, visible, _, closed, _ := v.State(); visible || closed {
				t.Fatalf("a hide queued for a dropped present was lost: visible=%v closed=%v", visible, closed)
			}
			if n := len(p.Window().natives.pendingHides); n != 0 {
				t.Fatalf("%d pending hides left queued", n)
			}
		})
	}
}

func TestWebViewDetachAllLeavesViewAnotherWindowTook(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "flush-winner"})
	defer ctrl.Close()
	showA, showB := State(true), State(false)
	build := func(show *StateValue[bool]) Builder {
		return func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(show) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(ctrl)}, r)
				}
			})
		}
	}
	pA := NewWindowProbe(build(showA), Sz(300, 300))
	defer pA.Close()
	pA.SetWebViewDriver(drv)
	pA.SetDeferredWebPresents(true)
	pB := NewWindowProbe(build(showB), Sz(300, 300))
	defer pB.Close()
	pB.SetWebViewDriver(drv)

	pA.Step(0)
	pA.FlushWebPresents()
	v := drv.Views[0]
	// A unmounts it (the hide still queued), B mounts and shows it, then A closes.
	RunAction(SetTo(showA, false))
	pA.Step(16 * time.Millisecond)
	RunAction(SetTo(showB, true))
	pB.Step(16 * time.Millisecond)
	pA.DropWebPresents()
	pA.Window().Close()
	if _, visible, _, closed, _ := v.State(); !visible || closed {
		t.Fatalf("closing the window that lost the view hid it in the window that has it: visible=%v closed=%v", visible, closed)
	}
}

func TestWebViewPopupClosedBeforeAdoptionReleasesOpener(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	adoptions := 0
	parent := NewWebViewController(WebViewConfig{
		StoreID: "popup-early",
		OnPopup: func(child *WebViewController, _ string) { adoptions++ },
	})
	defer parent.Close()
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(parent)}
	}, Sz(200, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	v := drv.Views[0]
	_, _, _, _, gen := v.State()

	// An OAuth popup that redirects and closes itself before the UI turn that
	// would have handed it to the application: it has no callbacks yet, so
	// only the close bound in OnPopup can say so.
	child := v.SimulatePopup(gen, "https://oauth.example/done")
	if !parent.HasOpener() {
		t.Fatal("the opener does not count its pending popup")
	}
	child.SimulateClosed(0)
	if parent.HasOpener() {
		t.Fatal("a popup that closed before it was adopted still counts among its opener's open children")
	}
	p.Step(16 * time.Millisecond)
	if adoptions != 0 {
		t.Fatal("a popup already closed was handed to the application")
	}
	if _, _, _, closed, _ := child.State(); !closed {
		t.Fatal("the closed popup's native view was not released")
	}
	if !parent.Suspend() {
		t.Fatal("the opener cannot be suspended after its only popup closed")
	}
}

func TestWebViewPopupClosedBeforeMountReleasesOpener(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	var adopted *WebViewController
	parent := NewWebViewController(WebViewConfig{
		StoreID: "popup-unmounted",
		OnPopup: func(child *WebViewController, _ string) { adopted = child },
	})
	defer parent.Close()
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(parent)}
	}, Sz(200, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	v := drv.Views[0]
	_, _, _, _, gen := v.State()

	// Adopted, but the application has not mounted it (and may never).
	child := v.SimulatePopup(gen, "https://oauth.example/login")
	p.Step(16 * time.Millisecond)
	if adopted == nil || !parent.HasOpener() || !adopted.HasOpener() {
		t.Fatal("the popup was not adopted")
	}
	defer adopted.Close()
	child.SimulateClosed(0)
	if parent.HasOpener() {
		t.Fatal("a popup that closed before it was mounted still counts among its opener's open children")
	}
	if adopted.HasOpener() {
		t.Fatal("a popup the page closed still claims an opener")
	}
	if adopted.Closed() {
		t.Fatal("the page closing an adopted popup closed the application's controller")
	}

	// Mounted afterwards, the close the view buffered is replayed and
	// changes nothing more.
	pChild := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 200)), child: WebView(adopted)}
	}, Sz(200, 200))
	defer pChild.Close()
	pChild.SetWebViewDriver(drv)
	pChild.Step(0)
	pChild.Step(16 * time.Millisecond)
	if parent.HasOpener() || !parent.Suspend() {
		t.Fatal("the opener is still held after its popup closed and was mounted")
	}
}

func TestWebViewEvalJSAndSnapshotFailFastOnUIGoroutine(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	drv.EvalHook = func(context.Context, *webview.MockView, string) (string, error) { return `"ok"`, nil }
	ctrl := NewWebViewController(WebViewConfig{StoreID: "eval"})
	defer ctrl.Close()
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	drv.ResetOps()

	// This goroutine runs the window's frames: it is its UI goroutine, and
	// the engine's answer would have to come through the loop it would block.
	if got, err := ctrl.EvalJS(context.Background(), "1+1"); !errors.Is(err, ErrWebViewUIThread) || got != "" {
		t.Fatalf("EvalJS on the UI goroutine = %q, %v; want ErrWebViewUIThread", got, err)
	}
	if img, err := ctrl.Snapshot(context.Background()); !errors.Is(err, ErrWebViewUIThread) || img != nil {
		t.Fatalf("Snapshot on the UI goroutine = %v, %v; want ErrWebViewUIThread", img, err)
	}
	// Inside a frame, from posted work, the same.
	var posted error
	p.Window().Post(func() { _, posted = ctrl.EvalJS(context.Background(), "1+1") })
	p.Step(16 * time.Millisecond)
	if !errors.Is(posted, ErrWebViewUIThread) {
		t.Fatalf("EvalJS from posted work = %v, want ErrWebViewUIThread", posted)
	}
	for _, op := range drv.SnapshotOps() {
		if op.Kind == "eval_js" || op.Kind == "snapshot" {
			t.Fatalf("a call refused on the UI goroutine reached the native view: %+v", op)
		}
	}

	// From any other goroutine both go through.
	type result struct {
		js  string
		img *image.RGBA
		err error
	}
	done := make(chan result, 1)
	go func() {
		js, err := ctrl.EvalJS(context.Background(), "document.title")
		if err != nil {
			done <- result{err: err}
			return
		}
		img, err := ctrl.Snapshot(context.Background())
		done <- result{js: js, img: img, err: err}
	}()
	r := <-done
	if r.err != nil || r.js != `"ok"` || r.img == nil {
		t.Fatalf("off the UI goroutine: EvalJS = %q, Snapshot = %v, err = %v", r.js, r.img, r.err)
	}
}

func TestWebViewConfigCheckCertErrorReachesDriver(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	var asked string
	ctrl := NewWebViewController(WebViewConfig{
		StoreID: "cert",
		CheckCertError: func(host string, err error) bool {
			asked = host + ": " + err.Error()
			return host == "dev.internal"
		},
	})
	defer ctrl.Close()
	plain := NewWebViewController(WebViewConfig{StoreID: "cert-default"})
	defer plain.Close()
	p := NewWindowProbe(func() Widget {
		return &stackWidget{children: []Widget{
			&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(100, 100)), child: WebView(ctrl)},
			&fixedBoxWidget{rect: Rct(Pt(100, 0), Sz(100, 100)), child: WebView(plain)},
		}}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	if len(drv.Views) != 2 {
		t.Fatalf("want 2 views, got %d", len(drv.Views))
	}
	var withCheck, without *webview.MockView
	for _, v := range drv.Views {
		if v.Cfg.StoreID == "cert" {
			withCheck = v
		} else {
			without = v
		}
	}
	check := withCheck.Cfg.CheckCertError
	if check == nil {
		t.Fatal("WebViewConfig.CheckCertError did not reach the driver's Config")
	}
	if !check("dev.internal", errors.New("self-signed")) || check("evil.example", errors.New("expired")) {
		t.Fatal("the driver's CheckCertError is not the application's")
	}
	if asked != "evil.example: expired" {
		t.Fatalf("the application's check was asked %q", asked)
	}
	// Unset, the driver sees nil, which it must read as reject.
	if without.Cfg.CheckCertError != nil {
		t.Fatal("an unset CheckCertError reached the driver as a function")
	}
}

// reasonDriver is a MockDriver that says why it is unavailable.
type reasonDriver struct {
	*webview.MockDriver
	reason error
}

func (d reasonDriver) UnavailableReason() error { return d.reason }

func TestWebViewUnavailableReasonInLastError(t *testing.T) {
	ctrl := NewWebViewController(WebViewConfig{StoreID: "reason"})
	defer ctrl.Close()

	silent := reasonDriver{MockDriver: &webview.MockDriver{Disabled: true}}
	reportWebViewUnavailable(ctrl, silent)
	if got := reactive.Peek(ctrl.lastError); got != "" {
		t.Fatalf("LastError = %q with no reason given, want empty", got)
	}

	missing := reasonDriver{MockDriver: &webview.MockDriver{Disabled: true}, reason: webview.ErrLoaderNotFound}
	reportWebViewUnavailable(ctrl, missing)
	reportWebViewUnavailable(ctrl, missing)
	if got := reactive.Peek(ctrl.lastError); got != webview.ErrLoaderNotFound.Error() {
		t.Fatalf("LastError = %q, want %q", got, webview.ErrLoaderNotFound)
	}
}

func TestWebViewControllerCookiesBeforeAndAfterAttach(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{
		StoreID:    "cookies-test",
		InitialURL: "https://example.test/",
		InitialCookies: []WebViewCookie{
			{Name: "sid", Value: "v1", Domain: ".example.test", Path: "/", HTTPOnly: true},
		},
	})
	defer ctrl.Close()

	// Pre-attach SetCookies buffers and upserts by (Name, Domain, Path).
	ctx := context.Background()
	if err := ctrl.SetCookies(ctx, []WebViewCookie{
		{Name: "sid", Value: "v2", Domain: ".example.test", Path: "/", HTTPOnly: true},
		{Name: "pref", Value: "dark", Domain: "example.test", Path: "/"},
	}); err != nil {
		t.Fatalf("pre-attach SetCookies failed: %v", err)
	}

	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(200, 150))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	if len(drv.Views) != 1 {
		t.Fatalf("len(drv.Views) = %d, want 1", len(drv.Views))
	}
	mv := drv.Views[0]
	got := mv.Cookies()
	if len(got) != 2 || got[0].Value != "v2" || got[1].Name != "pref" {
		t.Fatalf("attached cookies = %+v, want sid=v2 and pref=dark", got)
	}

	// Live SetCookies pushes to attached CookieView from a worker goroutine.
	errCh := make(chan error, 1)
	go func() {
		errCh <- ctrl.SetCookies(ctx, []WebViewCookie{
			{Name: "extra", Value: "1", Domain: "example.test", Path: "/"},
		})
	}()
	if err := <-errCh; err != nil {
		t.Fatalf("live SetCookies failed: %v", err)
	}
	if len(mv.Cookies()) != 3 {
		t.Fatalf("live cookies = %+v, want 3 cookies", mv.Cookies())
	}

	// DeleteAllCookies clears both live view and pending buffer.
	go func() {
		errCh <- ctrl.DeleteAllCookies(ctx)
	}()
	if err := <-errCh; err != nil {
		t.Fatalf("DeleteAllCookies failed: %v", err)
	}
	if len(mv.Cookies()) != 0 {
		t.Fatalf("cookies after DeleteAllCookies = %+v, want empty", mv.Cookies())
	}

	// Calling SetCookies or DeleteAllCookies on the UI goroutine returns ErrWebViewUIThread.
	uiSetErr := ctrl.SetCookies(ctx, nil)
	uiDelErr := ctrl.DeleteAllCookies(ctx)
	if !errors.Is(uiSetErr, ErrWebViewUIThread) || !errors.Is(uiDelErr, ErrWebViewUIThread) {
		t.Fatalf("UI thread errors = (%v, %v), want ErrWebViewUIThread", uiSetErr, uiDelErr)
	}
}

func TestWebViewControllerExtensionActions(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{
		StoreID:          "ext-test",
		ExtensionProfile: "profile-a",
		InitialURL:       "https://example.test/",
	})
	defer ctrl.Close()

	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(200, 150))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	if len(drv.Views) != 1 || drv.Views[0].Cfg.ExtensionProfile != "profile-a" {
		t.Fatalf("ExtensionProfile not forwarded to driver: %+v", drv.Views)
	}

	ctx := context.Background()
	errCh := make(chan error, 1)
	go func() {
		errCh <- ctrl.TriggerExtensionAction(ctx, "my.ext", Rct(Pt(10, 20), Sz(28, 24)))
	}()
	if err := <-errCh; err != nil {
		t.Fatalf("TriggerExtensionAction failed: %v", err)
	}
	go func() {
		errCh <- ctrl.OpenExtensionOptions(ctx, "my.ext")
	}()
	if err := <-errCh; err != nil {
		t.Fatalf("OpenExtensionOptions failed: %v", err)
	}

	var sawAction, sawOptions bool
	for _, op := range drv.SnapshotOps() {
		if op.Kind == "ext_action" && op.URL == "my.ext" && op.Bounds == image.Rect(10, 20, 38, 44) {
			sawAction = true
		}
		if op.Kind == "ext_options" && op.URL == "my.ext" {
			sawOptions = true
		}
	}
	if !sawAction || !sawOptions {
		t.Fatalf("expected ext_action and ext_options ops, got %+v", drv.SnapshotOps())
	}

	if !errors.Is(ctrl.TriggerExtensionAction(ctx, "my.ext", Rect{}), ErrWebViewUIThread) {
		t.Fatal("expected ErrWebViewUIThread on UI goroutine")
	}
}

// A window that cannot show an underlay paints a WebView another window
// shows: the view stays where it is, and the other window keeps it.
func TestWebViewWindowWithoutUnderlayLeavesOwner(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "no-underlay-owner", InitialURL: "http://n-a.localhost:3000/"})
	defer ctrl.Close()
	build := func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(10, 10), Sz(200, 150)), child: WebView(ctrl)}
	}
	pA := NewWindowProbe(build, Sz(300, 200))
	defer pA.Close()
	pA.SetWebViewDriver(drv)
	pB := NewWindowProbe(build, Sz(300, 200))
	defer pB.Close()
	pB.SetWebViewDriver(drv)
	pB.SetSupportsUnderlay(false)

	pA.Step(0)
	if len(drv.Views) != 1 {
		t.Fatalf("want 1 view, got %d", len(drv.Views))
	}
	v := drv.Views[0]
	_, _, _, _, gen := v.State()
	for i := range 3 {
		pB.Step(16 * time.Millisecond)
		pA.Step(16 * time.Millisecond)
		if owner, _ := ctrl.host.owners(); owner != pA.Window() {
			t.Fatalf("frame %d: the window that cannot show the view took it", i)
		}
		if _, visible, _, closed, g := v.State(); !visible || closed || g != gen {
			t.Fatalf("frame %d: view visible=%v closed=%v gen=%d, want shown under gen %d", i, visible, closed, g, gen)
		}
		if pA.WebViewOpaque() || !pB.WebViewOpaque() {
			t.Fatalf("frame %d: opaque A=%v B=%v, want only B opaque", i, pA.WebViewOpaque(), pB.WebViewOpaque())
		}
	}
	if len(drv.Views) != 1 {
		t.Fatalf("want the one view, got %d", len(drv.Views))
	}
}

// A surface that stops supporting underlays gets no hole punched for the
// underlay its window still holds when the frame paints.
func TestWebViewSurfaceLosingUnderlayPunchesNoHole(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "lost-underlay"})
	defer ctrl.Close()
	var punched []bool
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(&fixedBoxWidget{rect: Rct(Pt(10, 10), Sz(200, 150)), child: WebView(ctrl)}, r)
			if slots := c.fs().nativeSlots; len(slots) > 0 {
				punched = append(punched, slots[len(slots)-1].holePunched)
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	p.Step(16 * time.Millisecond)
	if len(punched) == 0 || !punched[len(punched)-1] {
		t.Fatalf("an underlay on a surface that supports it punched no hole: %v", punched)
	}

	p.SetSupportsUnderlay(false)
	punched = punched[:0]
	p.Window().Repaint()
	p.Step(16 * time.Millisecond)
	if slices.Contains(punched, true) {
		t.Fatalf("a surface with no underlay had a hole punched: %v", punched)
	}
	if !p.WebViewOpaque() || len(p.WebViewPassThrough()) != 0 {
		t.Fatalf("opaque=%v pass-through=%v, want opaque and none", p.WebViewOpaque(), p.WebViewPassThrough())
	}
}

type failingReparentView struct {
	*webview.MockView
	onReparent func() error
	onClose    func()
	closes     int
}

func (v *failingReparentView) Reparent(target webview.HostTarget, cb webview.Callbacks) error {
	if v.onReparent != nil {
		return v.onReparent()
	}
	return v.MockView.Reparent(target, cb)
}

func (v *failingReparentView) Close() {
	v.closes++
	if v.onClose != nil {
		v.onClose()
	}
	v.MockView.Close()
}

type failingReparentDriver struct {
	*webview.MockDriver
	views      []*failingReparentView
	onReparent func(v *failingReparentView) error
	onClose    func(v *failingReparentView)
	onCreate   func()
}

func (d *failingReparentDriver) Create(cfg webview.Config, target webview.HostTarget, cb webview.Callbacks) (webview.View, error) {
	if d.onCreate != nil {
		d.onCreate()
	}
	mv, err := d.MockDriver.Create(cfg, target, cb)
	if err != nil {
		return nil, err
	}
	fv := &failingReparentView{MockView: mv.(*webview.MockView)}
	fv.onReparent = func() error {
		if d.onReparent != nil {
			return d.onReparent(fv)
		}
		return nil
	}
	fv.onClose = func() {
		if d.onClose != nil {
			d.onClose(fv)
		}
	}
	d.views = append(d.views, fv)
	return fv, nil
}

// BUG-34: On Reparent failure, nativeAttach must detach c.view under c.mu
// before Close/Create, avoid double-close when Close/Suspend races during
// Reparent, and abort before drv.Create when closed or stale.
func TestWebViewReparentFailureDetachesAndAbortsWhenClosed(t *testing.T) {
	// Subcase 1: live reparent failure clears c.view before Close() & Create().
	t.Run("detaches before close and recreate", func(t *testing.T) {
		var ctrl *WebViewController
		var viewDuringClose, viewDuringCreate webview.View
		creates := 0
		drv := &failingReparentDriver{
			MockDriver: webview.NewMockDriver(webview.RenderUnderlay),
			onReparent: func(*failingReparentView) error { return errors.New("reparent failed") },
			onClose: func(*failingReparentView) {
				if ctrl != nil {
					viewDuringClose = ctrl.liveView()
				}
			},
			onCreate: func() {
				creates++
				if creates == 2 && ctrl != nil {
					viewDuringCreate = ctrl.liveView()
				}
			},
		}
		ctrl = NewWebViewController(WebViewConfig{StoreID: "reparent-fail-live"})
		defer ctrl.Close()

		showA := State(true)
		showB := State(false)
		pA := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(showA) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
				}
			})
		}, Sz(300, 200))
		defer pA.Close()
		pA.SetWebViewDriver(drv)
		pB := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(showB) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
				}
			})
		}, Sz(300, 200))
		defer pB.Close()
		pB.SetWebViewDriver(drv)

		pA.Step(0)
		RunAction(SetTo(showA, false))
		RunAction(SetTo(showB, true))
		pA.Step(16 * time.Millisecond)
		pB.Step(16 * time.Millisecond)

		if viewDuringClose != nil {
			t.Fatal("c.view was still exposed while closing failed-reparent view")
		}
		if viewDuringCreate != nil {
			t.Fatal("c.view was still exposed during drv.Create after failed reparent")
		}
		if len(drv.views) != 2 || drv.views[0].closes != 1 {
			t.Fatalf("views=%d first.closes=%d, want 2 views and 1 close", len(drv.views), drv.views[0].closes)
		}
	})

	// Subcase 2: Close() during failing Reparent must neither double-close nor call drv.Create().
	t.Run("close during failing reparent prevents double-close and create", func(t *testing.T) {
		var ctrl *WebViewController
		creates := 0
		drv := &failingReparentDriver{
			MockDriver: webview.NewMockDriver(webview.RenderUnderlay),
			onReparent: func(*failingReparentView) error {
				ctrl.Close()
				return errors.New("reparent failed after close")
			},
			onCreate: func() { creates++ },
		}
		ctrl = NewWebViewController(WebViewConfig{StoreID: "reparent-fail-close"})
		defer ctrl.Close()

		showA := State(true)
		showB := State(false)
		pA := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(showA) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
				}
			})
		}, Sz(300, 200))
		defer pA.Close()
		pA.SetWebViewDriver(drv)
		pB := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(showB) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
				}
			})
		}, Sz(300, 200))
		defer pB.Close()
		pB.SetWebViewDriver(drv)

		pA.Step(0)
		RunAction(SetTo(showA, false))
		RunAction(SetTo(showB, true))
		pA.Step(16 * time.Millisecond)
		pB.Step(16 * time.Millisecond)

		if creates != 1 {
			t.Fatalf("drv.Create called %d times, want 1 (must abort before recreate when closed)", creates)
		}
		if drv.views[0].closes != 1 {
			t.Fatalf("existingView closed %d times, want 1 (double-close regression)", drv.views[0].closes)
		}
	})

	// Subcase 3: Suspend() during failing Reparent invalidates lease and aborts
	// nativeAttach immediately without double-close or drv.Create.
	t.Run("suspend during failing reparent prevents double-close and create", func(t *testing.T) {
		var ctrl *WebViewController
		creates := 0
		drv := &failingReparentDriver{
			MockDriver: webview.NewMockDriver(webview.RenderUnderlay),
			onReparent: func(*failingReparentView) error {
				ctrl.Suspend()
				return errors.New("reparent failed after suspend")
			},
			onCreate: func() { creates++ },
		}
		ctrl = NewWebViewController(WebViewConfig{StoreID: "reparent-fail-suspend"})
		defer ctrl.Close()

		pA := NewWindowProbe(func() Widget {
			return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}
		}, Sz(300, 200))
		defer pA.Close()
		pA.SetWebViewDriver(drv)
		pA.Step(0)
		if creates != 1 {
			t.Fatalf("initial creates = %d, want 1", creates)
		}

		// Acquire a fresh lease on pA's window and invoke nativeAttach directly
		// so Suspend() inside Reparent invalidates the lease mid-call.
		ctrl.host.mu.Lock()
		ctrl.host.gen++
		lease := nativeLease{h: ctrl.host, w: pA.Window(), gen: ctrl.host.gen}
		ctrl.host.mu.Unlock()
		mode, err := ctrl.nativeAttach(nativeAttachment{lease: lease, underlay: true})
		if mode != nativeNone || !errors.Is(err, errWebViewDeclined) {
			t.Fatalf("nativeAttach = (%v, %v), want (nativeNone, errWebViewDeclined)", mode, err)
		}
		if creates != 1 {
			t.Fatalf("drv.Create called %d times, want 1 (must abort before recreate when lease stale)", creates)
		}
		if drv.views[0].closes != 1 {
			t.Fatalf("existingView closed %d times, want 1 (double-close regression)", drv.views[0].closes)
		}
		if ctrl.liveView() != nil {
			t.Fatal("c.view was not cleared after failed reparent + suspend")
		}
	})
}
