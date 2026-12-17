package ggui

import (
	"image"
	"slices"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

// paintedWebSlot is recorded during a paint pass for each painted WebView widget.
type paintedWebSlot struct {
	ctrl      *WebViewController
	rect      Rect
	hitStart  int
	hitEnd    int
	occluders []image.Rectangle
}

// underlaySink bridges ggui's webHost reconciliation to either a live ggwd/wdfx
// surface or a WindowProbe's test hooks.
type underlaySink struct {
	supportsUnderlay bool
	setOpaque        func(bool)
	syncNextPresent  func(func()) bool
	setPassThrough   func([]image.Rectangle)
	focusRenderView  func()
}

type mountedWebSlot struct {
	ctrl    *WebViewController
	view    webview.View
	mode    webview.RenderMode
	bounds  image.Rectangle
	scale   float64
	visible bool
}

// webHost manages native WebView slots leased by a single Window.
type webHost struct {
	driver          webview.Driver // nil -> webview.DefaultDriver()
	sink            underlaySink
	mounted         map[*WebViewController]*mountedWebSlot
	hadSlots        bool
	lastOpaque      bool
	opaqueInit      bool
	lastPassThrough []image.Rectangle
	pointerInHole   bool
	shortcuts       atomic.Pointer[ShortcutSnapshot]
}

func (h *webHost) activeDriver() webview.Driver {
	if h.driver != nil {
		return h.driver
	}
	return webview.DefaultDriver()
}

func (h *webHost) renderMode() webview.RenderMode {
	d := h.activeDriver()
	if d == nil || !d.Available() {
		return webview.RenderNone
	}
	return d.RenderMode()
}

func (h *webHost) activeOrPrevious() bool {
	return len(h.mounted) > 0 || h.hadSlots
}

func (h *webHost) forgetController(ctrl *WebViewController) {
	if h.mounted != nil {
		delete(h.mounted, ctrl)
	}
}

func (h *webHost) shortcutSnapshot() *ShortcutSnapshot {
	if s := h.shortcuts.Load(); s != nil {
		return s
	}
	return &ShortcutSnapshot{}
}

// detachAll hides all leased native WebViews and releases their leases WITHOUT
// calling ctrl.Close(). Called on window close and hide.
func (h *webHost) detachAll(w *Window, sink underlaySink) {
	if len(h.mounted) > 0 {
		ctrls := make([]*WebViewController, 0, len(h.mounted))
		for ctrl := range h.mounted {
			ctrls = append(ctrls, ctrl)
		}
		clear(h.mounted)
		for _, ctrl := range ctrls {
			ctrl.detachFrom(w)
		}
	}
	h.hadSlots = false
	h.pointerInHole = false
	if len(h.lastPassThrough) > 0 {
		h.lastPassThrough = nil
		if sink.setPassThrough != nil {
			sink.setPassThrough(nil)
		}
	}
	if h.opaqueInit && !h.lastOpaque {
		h.lastOpaque = true
		if sink.setOpaque != nil {
			sink.setOpaque(true)
		}
	}
}

// windowUnderlaySink constructs an underlaySink for a live ggwd.Window + wdfx.View.
func (w *Window) windowUnderlaySink(nw *ggwd.Window, supportsUnderlay bool, setOpaque func(bool), syncNextPresent func(func()) bool) underlaySink {
	sink := underlaySink{
		supportsUnderlay: supportsUnderlay,
		setOpaque:        setOpaque,
		syncNextPresent:  syncNextPresent,
	}
	if nw != nil {
		sink.setPassThrough = func(rects []image.Rectangle) {
			native.SetPassThroughRects(nw, rects)
		}
		sink.focusRenderView = func() {
			native.FocusRenderView(nw)
		}
	}
	return sink
}

func (w *Window) webHostTarget(scale float64) webview.HostTarget {
	t := webview.HostTarget{
		Platform: native.CurrentPlatform(),
		Scale:    scale,
	}
	if nw := w.window.Load(); nw != nil {
		t.WindowHandle = native.Handle(nw)
		t.ContentView = native.ContentView(nw)
		t.RenderView = native.RenderView(nw)
	}
	return t
}

// onWebViewFocused synchronizes ggui focus and IME state when a native WebView
// gains OS focus (for example from a user click inside the hole).
func (w *Window) onWebViewFocused(ctrl *WebViewController) {
	// Cancel any active ggui text-input / IME session and clear held modifiers
	// so keys never stick across the ggui -> WebView focus boundary.
	w.input.ime.disable()
	w.keyboard.Reset()
	if ctrl != nil && ctrl.keyProxy != nil && !ctrl.keyProxy.inFlight {
		w.input.pendingFocus = ctrl.keyProxy
		w.input.applyPendingFocus()
	}
}

// ShortcutSnapshot returns the immutable keyboard shortcut snapshot from the
// last frame, for native WebView backends deciding whether to intercept a chord.
func (w *Window) ShortcutSnapshot() *ShortcutSnapshot {
	return w.web.shortcutSnapshot()
}

// reconcileWebViews synchronizes mounted native WebViews, pass-through hit rects,
// surface opacity, and synchronized main-thread presents after a whole paint pass.
func (w *Window) reconcileWebViews(fs *frameState, scale float64, sink underlaySink) {
	// Always publish the latest immutable shortcut snapshot.
	w.web.shortcuts.Store(buildShortcutSnapshot(&w.input))

	slots := fs.webSlots
	if len(slots) == 0 && len(w.web.mounted) == 0 && !w.web.hadSlots {
		return
	}

	drv := w.web.activeDriver()
	target := w.webHostTarget(scale)
	seen := make(map[*WebViewController]bool, len(slots))

	var (
		passThrough    []image.Rectangle
		underlayActive bool
		pendingOps     []func()
		stateChanged   bool
	)

	if w.web.mounted == nil && len(slots) > 0 {
		w.web.mounted = make(map[*WebViewController]*mountedWebSlot, len(slots))
	}

	for i := range slots {
		sl := &slots[i]
		ctrl := sl.ctrl
		if ctrl == nil || ctrl.Closed() || ctrl.Suspended() {
			continue
		}
		seen[ctrl] = true

		// Also subtract any hit regions registered AFTER this slot (e.g. popovers,
		// modals, dropdowns, menus — even transparent click-away backdrops).
		slotRect := rectToImageRect(sl.rect)
		occs := sl.occluders
		for hi := sl.hitEnd; hi < len(fs.hits); hi++ {
			hr := rectToImageRect(fs.hits[hi].rect)
			if !hr.Empty() && hr.Overlaps(slotRect) {
				occs = append(occs, hr)
			}
		}

		mode, view, ok := ctrl.attach(w, drv, target)
		if !ok || view == nil {
			continue
		}

		prev := w.web.mounted[ctrl]
		if prev == nil {
			prev = &mountedWebSlot{ctrl: ctrl, view: view, mode: mode}
			w.web.mounted[ctrl] = prev
			stateChanged = true
		}

		if mode == webview.RenderUnderlay {
			underlayActive = true
			ptRects := subtractRects(slotRect, occs)
			passThrough = append(passThrough, ptRects...)
		}

		needBounds := prev.view != view || prev.bounds != slotRect || prev.scale != scale
		needVisible := prev.view != view || !prev.visible
		if needBounds || needVisible {
			stateChanged = true
			v := view
			b := slotRect
			sc := scale
			prev.view = view
			prev.mode = mode
			prev.bounds = slotRect
			prev.scale = scale
			prev.visible = true
			pendingOps = append(pendingOps, func() {
				if needBounds {
					v.SetBounds(b, sc)
				}
				if needVisible {
					v.SetVisible(true)
				}
			})
		}
	}

	// Detach & hide any previously mounted controller that was NOT painted this
	// frame (for example scrolled out of view or switched to another tab).
	for ctrl, prev := range w.web.mounted {
		if seen[ctrl] {
			continue
		}
		delete(w.web.mounted, ctrl)
		stateChanged = true
		c := ctrl
		v := prev.view
		pendingOps = append(pendingOps, func() {
			if v != nil {
				v.SetVisible(false)
			}
			c.detachFrom(w)
		})
	}

	w.web.hadSlots = len(w.web.mounted) > 0

	// Toggle surface opacity dynamically: non-opaque ONLY while at least one
	// RenderUnderlay slot is mounted on this window.
	wantOpaque := !underlayActive
	if !w.web.opaqueInit || w.web.lastOpaque != wantOpaque {
		w.web.opaqueInit = true
		w.web.lastOpaque = wantOpaque
		stateChanged = true
		if sink.setOpaque != nil {
			sink.setOpaque(wantOpaque)
		}
	}

	// Apply native geometry/visibility mutations atomically inside the next
	// presentation transaction when supported, or directly otherwise.
	if len(pendingOps) > 0 || stateChanged {
		apply := func() {
			for _, op := range pendingOps {
				op()
			}
		}
		if len(pendingOps) > 0 {
			if sink.syncNextPresent == nil || !sink.syncNextPresent(apply) {
				apply()
			}
		} else if sink.syncNextPresent != nil {
			// Opacity toggled with no pending child ops: still sync present.
			_ = sink.syncNextPresent(func() {})
		}
	}

	// Publish pass-through rects only when they actually changed.
	if !slices.Equal(w.web.lastPassThrough, passThrough) {
		if len(passThrough) == 0 {
			w.web.lastPassThrough = nil
		} else {
			w.web.lastPassThrough = append(w.web.lastPassThrough[:0], passThrough...)
		}
		if sink.setPassThrough != nil {
			sink.setPassThrough(w.web.lastPassThrough)
		}
	}
}
