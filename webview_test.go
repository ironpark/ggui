package ggui

import (
	"image"
	"image/color"
	"runtime"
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
