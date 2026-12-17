package ggui

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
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
	p.Window().Shortcut("ctrl+tab", func() {})
	p.Window().Shortcut("escape", func() {}) // bare Escape registered on window

	// 1. No FocusTrap / overlay open: modified chords intercepted, bare Escape NOT stolen!
	p.Step(0)
	snap := p.ShortcutSnapshot()
	if !snap.ShouldIntercept(KeyK, Mods{Meta: true}) {
		t.Fatal("Cmd+K must be intercepted")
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
