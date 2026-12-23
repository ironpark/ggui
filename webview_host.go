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
	ctrl        *WebViewController
	bounds      Rect // full unclipped viewport in logical window coords
	clip        Rect // visible clipped rect in logical window coords
	hitStart    int
	hitEnd      int
	holePunched bool
	occluders   []image.Rectangle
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
	gen     uint64
	mode    webview.RenderMode
	bounds  image.Rectangle
	clip    image.Rectangle
	scale   float64
	visible bool // the view is shown; false for one mounted but not presentable
	// region is the part of clip nothing covers, as last given to a
	// webview.VisibleRegionView. It is replaced, never changed in place: the
	// present hook reads the slice it was handed on the main thread.
	region []image.Rectangle
}

type pendingWebHide struct {
	ctrl *WebViewController
	view webview.View
	gen  uint64
}

// webHost manages native WebView slots leased by a single Window.
// All fields except shortcuts, appliedSyncGen and invalidated are confined to
// the Window's UI thread.
type webHost struct {
	driver          webview.Driver // nil -> webview.DefaultDriver()
	sink            underlaySink
	mounted         map[*WebViewController]*mountedWebSlot
	pendingHides    []pendingWebHide
	hadSlots        bool
	lastOpaque      bool
	opaqueInit      bool
	lastPassThrough []image.Rectangle
	needsSync       bool
	forcePTSync     bool
	wantSyncGen     uint64
	appliedSyncGen  atomic.Uint64
	shortcuts       atomic.Pointer[ShortcutSnapshot]
	// invalidated is set from the time a native view asks for its slot to be
	// painted again until the frame that will paint it takes the window's
	// dirt (Window.takeDirty), so that a view announcing sixty frames a
	// second marks the window dirty once for each one painted.
	invalidated atomic.Bool
}

// invalidate asks w, whose host h is, for a whole frame because a native
// view has something new to show: a frame, a cursor, or itself, now
// presentable. It may be called from any goroutine and does no more than mark
// the window dirty and wake its loop, once for all the calls that come before
// the frame is painted.
func (h *webHost) invalidate(w *Window) {
	if h.invalidated.CompareAndSwap(false, true) {
		wakeWindow(w)
	}
}

// drainOnPaint lets a driver that stages work for the UI goroutine
// (webview.PaintDrainer) carry it out. See there for when it is called.
func (h *webHost) drainOnPaint() {
	if d, ok := h.activeDriver().(webview.PaintDrainer); ok {
		d.DrainOnPaint()
	}
}

// windowMoved tells the mounted native views that need to know
// (webview.WindowMoveView) that the window moved on screen. UI thread only.
func (h *webHost) windowMoved() {
	for _, sl := range h.mounted {
		if !sl.ctrl.ownsView(sl.gen, sl.view) {
			continue
		}
		if mv, ok := sl.view.(webview.WindowMoveView); ok {
			mv.WindowMoved()
		}
	}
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
	mode := d.RenderMode()
	if mode == webview.RenderUnderlay && !h.sink.supportsUnderlay {
		return webview.RenderNone
	}
	return mode
}

func (h *webHost) activeOrPrevious() bool {
	return len(h.mounted) > 0 || h.hadSlots || h.needsSync || len(h.pendingHides) > 0 || h.forcePTSync || h.appliedSyncGen.Load() < h.wantSyncGen
}

func (h *webHost) pendingResync() bool {
	return h.needsSync || len(h.pendingHides) > 0 || h.forcePTSync || h.appliedSyncGen.Load() < h.wantSyncGen
}

// forgetAndInvalidate removes ctrl from this window's mounted map (UI thread only)
// and marks the window as needing a full web-slot sync on the next frame so a
// suspended/closed/reparented slot never leaves a stale transparent hole behind.
func (h *webHost) forgetAndInvalidate(ctrl *WebViewController) {
	if h.mounted != nil {
		if _, ok := h.mounted[ctrl]; ok {
			delete(h.mounted, ctrl)
			h.needsSync = true
		}
	}
}

func (h *webHost) shortcutSnapshot() *ShortcutSnapshot {
	if s := h.shortcuts.Load(); s != nil {
		return s
	}
	return &ShortcutSnapshot{}
}

// detachAll hides all leased native WebViews and releases their leases WITHOUT
// calling ctrl.Close(). Called on window close and hide (UI thread only).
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
	// A hide queued for a present that has not run will not run now: the
	// window is closing or hidden and presents nothing more, and the next
	// frame after a Show starts from an empty queue. Hide those views here,
	// or one unmounted in the last frame stays showing over the window, or
	// over the one it is mounted in next. applyNativeHide leaves alone a view
	// another window has since taken.
	if len(h.pendingHides) > 0 {
		for _, ph := range h.pendingHides {
			ph.ctrl.applyNativeHide(ph.view)
		}
		clear(h.pendingHides)
		h.pendingHides = h.pendingHides[:0]
	}
	h.hadSlots = false
	h.needsSync = true
	h.forcePTSync = true
	h.wantSyncGen++
	h.appliedSyncGen.Store(h.wantSyncGen)
	if len(h.lastPassThrough) > 0 {
		h.lastPassThrough = nil
		if sink.setPassThrough != nil {
			sink.setPassThrough(nil)
		}
	}
	if sink.setOpaque != nil {
		if !h.opaqueInit || !h.lastOpaque {
			h.opaqueInit = true
			h.lastOpaque = true
			sink.setOpaque(true)
		}
	} else {
		// Could not apply opacity while hidden/closing; invalidate cache so the
		// next frame after Show() restores opaque=true if no slots are mounted.
		h.opaqueInit = false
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
// gains OS focus (for example from a user click inside the hole). UI thread only.
func (w *Window) onWebViewFocused(ctrl *WebViewController) {
	// Cancel any active ggui text-input / IME session and clear held modifiers
	// so keys never stick across the ggui -> WebView focus boundary.
	w.input.ime.disable()
	w.keyboard.Reset()
	if ctrl != nil && ctrl.keyProxy != nil && !ctrl.keyProxy.inFlight.Load() {
		w.input.pendingFocus = ctrl.keyProxy
		w.input.applyPendingFocus()
	}
}

// onWebViewKey dispatches a shortcut chord intercepted from a focused native
// WebView through ggui's standard key path once and resets held keyboard state
// so neither the key nor its modifiers can stick after the native view eats keyUp.
func (w *Window) onWebViewKey(ev webview.KeyEvent) {
	w.onKeyEvent(ggwd.KeyEvent{
		Key:       ev.Key,
		Pressed:   true,
		Repeat:    ev.Repeat,
		Modifiers: ev.Mods,
	})
	w.keyboard.Reset()
}

// ShortcutSnapshot returns the immutable keyboard shortcut snapshot from the
// last frame, for native WebView backends deciding whether to intercept a chord.
func (w *Window) ShortcutSnapshot() *ShortcutSnapshot {
	return w.web.shortcutSnapshot()
}

// attachPendingUnderlaySlots attaches any newly painted RenderUnderlay slots
// before the frame is published so drawWhole can immediately retry paint ONCE
// and punch holes in exact Z-order with zero blank or placeholder frames (and
// still fall back to the opaque placeholder if Create fails).
func (w *Window) attachPendingUnderlaySlots(fs *frameState, scale float64) bool {
	if len(fs.webSlots) == 0 || !w.web.sink.supportsUnderlay {
		return false
	}
	if w.web.renderMode() != webview.RenderUnderlay {
		return false
	}
	drv := w.web.activeDriver()
	if drv == nil {
		return false
	}
	target := w.webHostTarget(scale)
	attached := false
	for i := range fs.webSlots {
		sl := &fs.webSlots[i]
		if sl.holePunched || sl.ctrl == nil || sl.ctrl.Closed() {
			continue
		}
		mode, view, _, _, ok := sl.ctrl.attach(w, drv, target)
		// A view not presentable yet gets no hole, so painting again would
		// only paint the placeholder again: its OnInvalidate brings the frame
		// that punches one.
		if ok && view != nil && mode == webview.RenderUnderlay && viewPresentable(view) {
			attached = true
		}
	}
	return attached
}

// reconcileWebViews synchronizes mounted native WebViews, pass-through hit rects,
// surface opacity, and synchronized main-thread presents after a whole paint pass.
// All map and reactive state updates stay on the UI thread; the hook handed to
// SyncNextPresent performs ONLY idempotent, generation-guarded native calls.
func (w *Window) reconcileWebViews(fs *frameState, scale float64, sink underlaySink) {
	// Always publish the latest immutable shortcut snapshot (including inspector chord).
	w.web.shortcuts.Store(buildShortcutSnapshot(&w.input, w.cfg.Inspector != "", w.inspectChord))

	if len(w.web.pendingHides) > 0 {
		applied := w.web.appliedSyncGen.Load()
		w.web.pendingHides = slices.DeleteFunc(w.web.pendingHides, func(ph pendingWebHide) bool {
			return ph.gen != 0 && ph.gen <= applied
		})
	}

	slots := fs.webSlots
	if len(slots) == 0 && len(w.web.mounted) == 0 && !w.web.hadSlots && !w.web.pendingResync() {
		return
	}

	// The slots have painted: what a driver staged for this frame's paint is
	// drawn, and what the paint replaced can go.
	w.web.drainOnPaint()

	drv := w.web.activeDriver()
	effectiveMode := w.web.renderMode()
	target := w.webHostTarget(scale)
	seen := make(map[*WebViewController]bool, len(slots))

	type showCmd struct {
		ctrl   *WebViewController
		view   webview.View
		gen    uint64
		bounds image.Rectangle
		clip   image.Rectangle
		scale  float64
		reveal bool
		region []image.Rectangle
	}
	type hideCmd struct {
		ctrl *WebViewController
		view webview.View
	}

	var (
		passThrough    []image.Rectangle
		underlayActive bool
		shows          []showCmd
		hides          []hideCmd
		stateChanged   = w.web.pendingResync()
	)

	if w.web.mounted == nil && len(slots) > 0 {
		w.web.mounted = make(map[*WebViewController]*mountedWebSlot, len(slots))
	}

	for i := range slots {
		sl := &slots[i]
		ctrl := sl.ctrl
		if ctrl == nil || ctrl.Closed() {
			continue
		}
		if effectiveMode == webview.RenderNone {
			// The slot shows the placeholder: say why, when the driver can.
			reportWebViewUnavailable(ctrl, drv)
			continue
		}
		seen[ctrl] = true

		// Subtract any hit regions registered AFTER this slot (popovers, modals,
		// dropdowns, menus — including transparent click-away backdrops).
		fullBounds := rectToImageRect(sl.bounds)
		clipRect := rectToImageRect(sl.clip)
		occs := sl.occluders
		for hi := sl.hitEnd; hi < len(fs.hits); hi++ {
			hr := rectToImageRect(fs.hits[hi].rect)
			if !hr.Empty() && hr.Overlaps(clipRect) {
				occs = append(occs, hr)
			}
		}

		// Note: suspended controllers ARE attached here so remounting a suspended
		// tab automatically resumes it from its saved URL.
		mode, view, gen, attached, ok := ctrl.attach(w, drv, target)
		if !ok || view == nil {
			continue
		}
		if mode == webview.RenderUnderlay && !sink.supportsUnderlay {
			continue
		}
		if attached && mode == webview.RenderTexture {
			// The slot painted before it had this view: paint it again, to
			// draw what the view has and to register the regions that
			// forward it the pointer. (An underlay attaches before its
			// frame is published; see attachPendingUnderlaySlots.)
			wakeWindow(w)
		}

		// reveal says whether this frame shows the view. An underlay shows
		// through the hole the paint punched, which it punched only for a
		// view presentable then; a texture is drawn whenever the view has
		// one. A view not revealed stays mounted, so that its lease is
		// released like any other's, but hidden under the opaque placeholder
		// with no pass-through, until its OnInvalidate brings a frame that
		// reveals it.
		presentable := viewPresentable(view)
		reveal := presentable
		if mode == webview.RenderUnderlay {
			reveal = sl.holePunched
			if !reveal && presentable {
				// It became presentable, or was attached, after the paint
				// that would have punched its hole: paint again.
				wakeWindow(w)
			}
		}

		prev := w.web.mounted[ctrl]
		if prev == nil {
			prev = &mountedWebSlot{ctrl: ctrl, view: view, gen: gen, mode: mode}
			w.web.mounted[ctrl] = prev
			stateChanged = true
		}

		// A view that takes its pointer input from ggui is handed what ggui's
		// hit-testing routes to its slot (webViewKeyHandler.HandlePointer),
		// so the OS must not route the pointer past ggui there.
		_, forwardsPointer := view.(webview.PointerInputView)
		_, wantsRegion := view.(webview.VisibleRegionView)
		var region []image.Rectangle
		if reveal && (mode == webview.RenderUnderlay || wantsRegion) {
			region = subtractRects(clipRect, occs)
		}
		if reveal && mode == webview.RenderUnderlay {
			underlayActive = true
			if !forwardsPointer {
				passThrough = append(passThrough, region...)
			}
		}

		if prev.view != view || prev.gen != gen || prev.bounds != fullBounds || prev.clip != clipRect || prev.scale != scale ||
			prev.visible != reveal || !slices.Equal(prev.region, region) {
			stateChanged = true
			prev.view = view
			prev.gen = gen
			prev.mode = mode
			prev.bounds = fullBounds
			prev.clip = clipRect
			prev.scale = scale
			prev.visible = reveal
			prev.region = region
		}

		// Always capture the full desired state for idempotent main-thread application.
		shows = append(shows, showCmd{
			ctrl:   ctrl,
			view:   view,
			gen:    gen,
			bounds: fullBounds,
			clip:   clipRect,
			scale:  scale,
			reveal: reveal,
			region: region,
		})
	}

	// Drop any pending hides for controllers that were remounted in this window.
	if len(w.web.pendingHides) > 0 {
		w.web.pendingHides = slices.DeleteFunc(w.web.pendingHides, func(ph pendingWebHide) bool {
			return seen[ph.ctrl]
		})
	}

	// Release leases synchronously on the UI thread for any previously mounted
	// controller NOT painted this frame (scroll-out, tab switch, or unavailable).
	for ctrl, prev := range w.web.mounted {
		if seen[ctrl] {
			continue
		}
		delete(w.web.mounted, ctrl)
		stateChanged = true
		// Release lease & reactive focus on UI thread now; pass ONLY the guarded
		// native hide call to the main-thread present hook.
		v := ctrl.detachLease(w)
		if v != nil {
			// As detachFrom does: a view that keeps the focus while it is
			// hidden has it still when it is mounted again, with ggui's
			// focus elsewhere.
			v.Blur()
		} else {
			v = prev.view
		}
		if v != nil {
			already := slices.ContainsFunc(w.web.pendingHides, func(ph pendingWebHide) bool {
				return ph.ctrl == ctrl && ph.view == v
			})
			if !already {
				w.web.pendingHides = append(w.web.pendingHides, pendingWebHide{ctrl: ctrl, view: v})
			}
		}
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

	passThroughChanged := !slices.Equal(w.web.lastPassThrough, passThrough)
	if passThroughChanged {
		stateChanged = true
		if len(passThrough) == 0 {
			w.web.lastPassThrough = nil
		} else {
			w.web.lastPassThrough = append(w.web.lastPassThrough[:0], passThrough...)
		}
	}

	if stateChanged {
		w.web.needsSync = false
		w.web.wantSyncGen++
		syncGen := w.web.wantSyncGen
		for i := range w.web.pendingHides {
			if w.web.pendingHides[i].gen == 0 {
				w.web.pendingHides[i].gen = syncGen
			}
			hides = append(hides, hideCmd{ctrl: w.web.pendingHides[i].ctrl, view: w.web.pendingHides[i].view})
		}

		// Immutable snapshot of pass-through rects so the main-thread present
		// hook commits hit-testing in lockstep with the newly presented pixels.
		var ptSnapshot []image.Rectangle
		if len(w.web.lastPassThrough) > 0 {
			ptSnapshot = make([]image.Rectangle, len(w.web.lastPassThrough))
			copy(ptSnapshot, w.web.lastPassThrough)
		}
		setPT := sink.setPassThrough
		syncPT := passThroughChanged || w.web.forcePTSync || w.web.appliedSyncGen.Load() < syncGen-1
		w.web.forcePTSync = false

		// Pure native, idempotent, generation-guarded hook: NO reactive.Set, NO
		// mounted-map writes, NO detachFrom.
		apply := func() {
			for _, h := range hides {
				h.ctrl.applyNativeHide(h.view)
			}
			for _, s := range shows {
				s.ctrl.applyNativeShow(s.gen, s.view, s.bounds, s.clip, s.scale, s.reveal, s.region)
			}
			for {
				cur := w.web.appliedSyncGen.Load()
				if syncGen <= cur {
					return
				}
				if w.web.appliedSyncGen.CompareAndSwap(cur, syncGen) {
					break
				}
			}
			if syncPT && setPT != nil {
				setPT(ptSnapshot)
			}
		}

		if sink.syncNextPresent == nil || !sink.syncNextPresent(apply) {
			apply()
		}
	}
}
