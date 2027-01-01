package ggui

import (
	"errors"
	"image"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/native"
)

// NativeView is a view that the OS draws, a video player's or a map's, for a
// NativeHost to show in a window. It lies behind what ggui paints and is seen
// through a hole ggui leaves for it, so that menus and dialogs are over it.
//
// On macOS it is an NSView, which the pointer reaches wherever nothing of
// ggui's covers it. On Windows it is what a DirectComposition visual shows,
// such as a swap chain: no window, so that the pointer stays with ggui, for a
// widget around Native to take. Elsewhere Attach is not called and the slot
// stays dark. For pictures an application has itself, see TextureView.
//
// A view may also implement NativePresenter, NativeFocuser, NativeAttacher,
// NativeWindowMover, and NativeAutomation.
type NativeView interface {
	// Attach puts the view in at's window, hidden: right below RenderView,
	// or in Visual. It is called the first time the view is shown, when it is
	// shown again after Detach, and when another window shows it, with no
	// Detach between. It is called on the window's UI goroutine; AppKit is to
	// be called with ggwd.RunOnMainThread. A view that has nothing to show
	// for a while does not wait for it here but is a NativePresenter. An
	// error leaves the slot dark, and Attach is called again with the next
	// frame.
	Attach(at NativeAttachment) error
	// Place moves the view, shows it and hides it. It is called on the main
	// thread, while the frame that shows the slot there is put on the
	// screen, and may be called again with the same p. It may still come as
	// NativeHost.Close is called: a view that is gone ignores it. ggui itself
	// moves and cuts Visual, and the view gives what is in it a size.
	Place(p NativePlacement)
	// Detach tells the view that no window shows it any more, on the UI
	// goroutine. A Place that hides it follows. It may be shown again.
	Detach()
}

// NativePresenter is a NativeView that is not always ready to be seen. While
// Presentable is false the slot is dark and the view hidden. It is called on
// the UI goroutine, and again after NativeHost.Invalidate.
type NativePresenter interface{ Presentable() bool }

// NativeFocuser is a NativeView that takes the keyboard. Its slot is then a
// stop for Tab. SetFocused gives the view the keyboard, or has it give the
// keyboard back to RenderView if it has it, on the UI goroutine, from Attach to
// Detach. The view reports what the OS does by itself, as on a click, with NativeLease.FocusChanged.
type NativeFocuser interface{ SetFocused(focused bool) }

// NativeAttacher is an optional interface for a NativeView that can tell ggui,
// before any window releases its current lease, whether it can attach now (for
// example returning false while suspended, missing its OS runtime, or backing
// off after an engine crash). Called on the UI goroutine; must not block.
// Call NativeHost.Invalidate once CanAttach becomes true again.
type NativeAttacher interface{ CanAttach() bool }

// NativeWindowMover is an optional interface for a NativeView that must be
// notified when its host window moves on screen without changing the view's
// own bounds (for example to reposition native popups or dropdowns). Called on
// the UI goroutine.
type NativeWindowMover interface{ WindowMoved() }

// NativeAutomation is an optional interface for a NativeView that exposes its
// own Windows UI Automation provider (such as a DirectComposition-hosted
// WebView2's IRawElementProviderSimple/FragmentRoot). AutomationProvider is
// called on the platform main thread during Place and returns a borrowed
// IUnknown* pointer (or 0 when not ready yet). Call NativeHost.Invalidate once
// a provider becomes available. ggui registers it with the accessibility bridge
// and keeps its screen bounds, unoccluded region, visibility, and focus in sync.
type NativeAutomation interface{ AutomationProvider() uintptr }

// NativeAttachment is the window a NativeView is put in.
type NativeAttachment struct {
	// Lease is the view's hold on the window.
	Lease NativeLease
	// Window is the NSWindow or the HWND.
	Window uintptr
	// ContentView is the window's content NSView, and RenderView the subview
	// of that ggui draws in. macOS only.
	ContentView, RenderView uintptr
	// Visual is an IDCompositionVisual made for the view, right below what
	// ggui draws, and Device the IDCompositionDevice it is of. The view gives
	// Visual a content or children, and leaves its offset and clip to ggui,
	// which commits what Attach and Place change; the view commits what it
	// changes at another time. Both are the view's to use until Detach, the
	// next Attach or NativeHost.Close; beyond then it needs references of its
	// own. Windows only.
	Visual, Device uintptr
	// Scale is the host window's display scale factor (device pixels per logical pixel).
	Scale float64
}

// NativePlacement is where a NativeView is, in logical pixels from the top
// left of the window's content.
type NativePlacement struct {
	// Bounds is the whole view, and Clip the part of it to be seen, the rest
	// being scrolled out or outside the window. Both are empty in one that
	// hides a view no window shows.
	Bounds, Clip image.Rectangle
	// Pixels is Bounds in device pixels, those it covers in part included.
	// On Windows its size is what the content of the Visual is to have.
	Pixels image.Rectangle
	// Region is Clip less everything ggui painted over the slot, as
	// non-overlapping rectangles in logical window coordinates. It is empty
	// when the view is hidden or wholly covered.
	Region []image.Rectangle
	// Scale is the host window's display scale factor.
	Scale   float64
	Visible bool
}

// NativeLease is a NativeView's hold on a window, from Attach until the view
// is detached, attached to another or closed. What is reported with it after
// then is dropped, so that the window that had the view does not disturb the
// one that has it. It may be used on any goroutine.
type NativeLease struct{ l nativeLease }

// Live reports whether the window has the view still.
func (l NativeLease) Live() bool { return l.l.live() }

// Post runs fn on the window's UI goroutine if l is live then. It reports
// false if l has ended already.
func (l NativeLease) Post(fn func(UI)) bool {
	return l.l.post(func() { RunAction(fn) })
}

// FocusChanged reports that the OS gave the keyboard to the view, or took it.
func (l NativeLease) FocusChanged(focused bool) { l.l.focusChanged(focused) }

// TakesKey reports whether a shortcut of the application is waiting for key
// with mods. A view that has the keyboard asks before it uses a key, and gives
// one that is taken to SendKey instead.
func (l NativeLease) TakesKey(key KeyboardKey, mods Mods) bool { return l.l.takesKey(key, mods) }

// SendKey gives ggui a key pressed while the view had the keyboard.
func (l NativeLease) SendKey(key KeyboardKey, mods Mods, repeat bool) {
	l.l.sendKey(key, mods, repeat)
}

// NativeHost shows a NativeView in the windows of an application, one at a
// time, wherever Native mounts it. It lives as long as the view.
type NativeHost struct {
	h *nativeHost
	u *underlayView
}

// NewNativeHost returns a host for v, which nothing shows yet.
func NewNativeHost(v NativeView) *NativeHost {
	u := &underlayView{v: v}
	h := &NativeHost{u: u}
	if f, ok := v.(NativeFocuser); ok {
		h.h = newNativeHost(focusableUnderlay{u, f})
	} else {
		h.h = newNativeHost(u)
	}
	u.h = h.h
	return h
}

// Native returns a widget that shows h's view in all the room it is given.
// The view is in one place: two widgets of one host at a time take it from
// each other, and neither shows it.
func Native(h *NativeHost) Widget { return &nativeWidget{host: h.h} }

// Invalidate asks for Presentable, CanAttach, and AutomationProvider to be
// queried again on the next frame. Safe to call from any goroutine.
func (h *NativeHost) Invalidate() {
	if h == nil {
		return
	}
	h.h.syncRequested.Store(true)
	owner, last := h.h.owners()
	if owner == nil {
		owner = last
	}
	wakeWindow(owner)
}

// Focused reports whether the view has the keyboard.
func (h *NativeHost) Focused() Readable[bool] { return h.h.focused }

// Detach ends the view's current window lease without closing the host: if
// Native(h) stays mounted, the next frame calls Attach again (unless
// NativeAttacher.CanAttach returns false). Use Detach for temporary teardown
// such as suspending or recovering from an engine crash while keeping the same
// NativeHost. Safe to call from any goroutine.
func (h *NativeHost) Detach() {
	if h == nil || h.h.isReleased() {
		return
	}
	owner, lastOwner := h.h.endLease()
	h.u.attached.Store(false)
	h.u.clearVisual()
	h.u.unregisterUIA()
	h.h.dispatchUI(owner, lastOwner, func() {
		h.h.resetStaleInput()
		if owner != nil {
			owner.natives.forget(h.h)
			owner.markDirty(dirtyOther)
		}
	})
}

// Close has the window let go of the view for good, with no Detach and no
// Place to hide it. Call it before the view is destroyed, on any goroutine.
func (h *NativeHost) Close() {
	h.h.end()
	h.u.attached.Store(false)
	h.u.setVisual(nil)
	h.u.unregisterUIA()
}

var errNoUnderlay = errors.New("ggui: this window shows no native views")

// underlayView is a NativeView as the core sees it.
type underlayView struct {
	v NativeView
	h *nativeHost
	// attached is from Attach to Detach. The two may run on the UI
	// goroutines of two windows.
	attached atomic.Bool
	hwnd     atomic.Uintptr

	mu     sync.Mutex
	visual *nativeVisual // on Windows, from Attach until the view is hidden
	closed bool

	uiaMu       sync.Mutex
	uiaID       uint64
	uiaHwnd     uintptr
	uiaProvider uintptr
	uiaClip     image.Rectangle
	uiaRegion   []image.Rectangle
	uiaVisible  bool
	uiaHasState bool
}

// clearVisual drops the active DirectComposition visual without marking the
// view permanently closed, so a subsequent Attach can allocate a fresh visual.
func (u *underlayView) clearVisual() {
	u.mu.Lock()
	old := u.visual
	u.visual = nil
	u.mu.Unlock()
	if old != nil {
		old.drop()
	}
}

// setVisual has the view shown in v instead of the visual it had, which goes.
// It reports whether the view takes v: not once it is closed, which v nil does.
func (u *underlayView) setVisual(v *nativeVisual) bool {
	u.mu.Lock()
	old, ok := u.visual, v == nil || !u.closed
	if ok {
		u.visual = v
	}
	u.closed = u.closed || v == nil
	u.mu.Unlock()
	if !ok {
		return false
	}
	if old != nil {
		old.drop()
	}
	return true
}

// dropVisual takes v from the view, if it is shown in v still.
func (u *underlayView) dropVisual(v *nativeVisual) {
	u.mu.Lock()
	if u.visual == v {
		u.visual = nil
	}
	u.mu.Unlock()
	v.drop()
}

func (u *underlayView) nowIn() *nativeVisual {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.visual
}

// showsUnderlays reports whether a NativeView can be shown in w, which has an
// underlay. A WindowProbe, which has no window, asks no more of it.
func showsUnderlays(w *Window) bool {
	return runtime.GOOS == "darwin" || w.window.Load() == nil || w.nativeTarget(1).compositionHost() != nil
}

func (u *underlayView) nativeCanAttach(w *Window, underlay bool) bool {
	if !underlay || !showsUnderlays(w) {
		return false
	}
	if c, ok := u.v.(NativeAttacher); ok {
		return c.CanAttach()
	}
	return true
}

func (u *underlayView) nativeAttach(at nativeAttachment) (nativeMode, error) {
	if !u.nativeCanAttach(at.lease.w, at.underlay) {
		return nativeNone, errNoUnderlay
	}
	if prevHwnd := u.hwnd.Swap(at.target.windowHandle); prevHwnd != 0 && prevHwnd != at.target.windowHandle {
		u.unregisterUIA()
	}
	to := NativeAttachment{
		Lease:       NativeLease{at.lease},
		Window:      at.target.windowHandle,
		ContentView: at.target.contentView,
		RenderView:  at.target.renderView,
		Scale:       at.target.scale,
	}
	var visual *nativeVisual
	if at.target.platform == native.PlatformWin32 && at.target.windowHandle != 0 {
		var err error
		if visual, err = newNativeVisual(at.target, func() { u.lost(at.lease) }); err != nil {
			return nativeNone, err
		}
		if !u.setVisual(visual) {
			visual.drop()
			return nativeNone, errNoUnderlay
		}
		to.Visual, to.Device = visual.visual, visual.device
	}
	if err := u.v.Attach(to); err != nil {
		if visual != nil {
			u.dropVisual(visual)
		}
		return nativeNone, err
	}
	u.attached.Store(true)
	return nativeUnderlay, nil
}

// lost lets go of the view under l, whose window lost the surface that its
// visual was in: the next frame attaches it to the one that comes instead.
func (u *underlayView) lost(l nativeLease) {
	l.post(func() {
		l.h.detachLease(l.w)
		l.w.markDirty(dirtyOther)
	})
}

func (u *underlayView) nativePlace(p nativePlacement) {
	place := func() {
		v := u.nowIn()
		if v != nil {
			v.place(p)
		}
		u.v.Place(NativePlacement{
			Bounds:  p.bounds,
			Clip:    p.clip,
			Pixels:  devicePixels(p.bounds, p.scale),
			Region:  p.region,
			Scale:   p.scale,
			Visible: p.visible,
		})
		if a, ok := u.v.(NativeAutomation); ok {
			if !p.visible && (!u.attached.Load() || u.h.isReleased()) {
				u.unregisterUIA()
			} else {
				u.syncUIA(a.AutomationProvider(), p)
			}
		}
		switch {
		case v == nil:
		case !p.visible && v.hasLeft():
			u.dropVisual(v)
		default:
			v.commit()
		}
	}
	if _, last := u.h.owners(); last == nil || last.window.Load() == nil {
		place() // a WindowProbe
		return
	}
	ggwd.RunOnMainThread(place)
}

func (u *underlayView) nativeDetach() {
	u.attached.Store(false)
	if v := u.nowIn(); v != nil {
		v.leave()
	}
	u.unregisterUIA()
	u.v.Detach()
}

func (u *underlayView) nativeWindowMoved() {
	if !u.attached.Load() || u.h.isReleased() {
		return
	}
	if mv, ok := u.v.(NativeWindowMover); ok {
		mv.WindowMoved()
	}
	u.refreshUIAScreenRect()
}

func (u *underlayView) nativeFocusStateChanged(focused bool) {
	ops := nativeUIABridge.Load()
	if ops == nil || ops.updateFocus == nil {
		return
	}
	u.uiaMu.Lock()
	hwnd, id, registered := u.uiaHwnd, u.uiaID, u.uiaProvider != 0
	u.uiaMu.Unlock()
	if registered && hwnd != 0 && id != 0 {
		ops.updateFocus(hwnd, id, focused)
	}
}

func (u *underlayView) syncUIA(provider uintptr, p nativePlacement) {
	ops := nativeUIABridge.Load()
	if ops == nil {
		return
	}
	hwnd := u.hwnd.Load()
	if hwnd == 0 || provider == 0 {
		u.unregisterUIA()
		return
	}
	scale := p.scale
	if !(scale > 0) {
		scale = 1
	}
	physClip := devicePixels(p.clip, scale)
	var physRegion []image.Rectangle
	if p.visible {
		if len(p.region) == 0 {
			physRegion = []image.Rectangle{}
		} else {
			physRegion = devicePixelRects(p.region, scale)
		}
	} else {
		physRegion = []image.Rectangle{}
	}
	focused := u.h.focusedAtom.Load()

	var (
		unregHwnd uintptr
		unregID   uint64
		needReg   bool
		id        uint64
	)
	u.uiaMu.Lock()
	if u.uiaID == 0 {
		u.uiaID = nextNativeUIAID.Add(1)
	}
	id = u.uiaID
	if u.uiaHwnd != hwnd || u.uiaProvider != provider {
		if u.uiaHwnd != 0 && u.uiaProvider != 0 {
			unregHwnd, unregID = u.uiaHwnd, id
		}
		u.uiaHwnd = hwnd
		u.uiaProvider = provider
		needReg = true
	}
	u.uiaClip = physClip
	u.uiaRegion = physRegion
	u.uiaVisible = p.visible
	u.uiaHasState = true
	u.uiaMu.Unlock()

	if unregHwnd != 0 && ops.unregister != nil {
		ops.unregister(unregHwnd, unregID)
	}
	if needReg && ops.register != nil {
		ops.register(hwnd, id, provider)
	}
	if ops.update != nil {
		ops.update(hwnd, id, physClip, physRegion, p.visible, focused)
	}
}

func (u *underlayView) refreshUIAScreenRect() {
	ops := nativeUIABridge.Load()
	if ops == nil || ops.update == nil {
		return
	}
	u.uiaMu.Lock()
	hwnd, id := u.uiaHwnd, u.uiaID
	registered := u.uiaProvider != 0 && u.uiaHasState
	clip, region, visible := u.uiaClip, u.uiaRegion, u.uiaVisible
	u.uiaMu.Unlock()
	if registered && hwnd != 0 && id != 0 {
		ops.update(hwnd, id, clip, region, visible, u.h.focusedAtom.Load())
	}
}

func (u *underlayView) unregisterUIA() {
	ops := nativeUIABridge.Load()
	u.uiaMu.Lock()
	hwnd, id, registered := u.uiaHwnd, u.uiaID, u.uiaProvider != 0
	u.uiaHwnd = 0
	u.uiaProvider = 0
	u.uiaHasState = false
	u.uiaRegion = nil
	u.uiaMu.Unlock()
	if registered && hwnd != 0 && id != 0 && ops != nil && ops.unregister != nil {
		ops.unregister(hwnd, id)
	}
}

func (u *underlayView) nativePresentable() bool {
	p, ok := u.v.(NativePresenter)
	return !ok || p.Presentable()
}

// focusableUnderlay is an underlayView that takes the focus (takesFocus).
type focusableUnderlay struct {
	*underlayView
	f NativeFocuser
}

// nativeSetFocused leaves out a view that is in no window: ggui's focus goes
// from its slot a frame after the view did.
func (u focusableUnderlay) nativeSetFocused(focused bool) {
	if u.attached.Load() && !u.h.isReleased() {
		u.f.SetFocused(focused)
	}
}
