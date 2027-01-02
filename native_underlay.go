package ggui

import (
	"errors"
	"image"
	"runtime"
	"slices"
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
// IUnknown* pointer (or 0 when not ready yet). The view must release its
// provider on the main thread so it stays valid while ggui registers it.
// Call NativeHost.Invalidate once a provider becomes available. ggui registers
// it with the accessibility bridge and keeps its screen bounds, unoccluded
// region, visibility, and focus in sync.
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
	owner, last, waiting := h.h.wakeTargets()
	if owner != nil {
		wakeWindow(owner)
	} else if last != nil {
		wakeWindow(last)
	}
	for _, w := range waiting {
		if w != owner && w != last {
			wakeWindow(w)
		}
	}
}

// Focused reports whether the view has the keyboard.
func (h *NativeHost) Focused() Readable[bool] { return h.h.focused }

// Detach ends the view's current window lease without closing the host: if
// Native(h) stays mounted, the next frame calls Attach again (unless
// NativeAttacher.CanAttach returns false). Use Detach for caller-driven
// temporary teardown such as suspending or recovering from an engine crash
// while keeping the same NativeHost.
//
// Like Close, Detach does not invoke NativeView.Detach, NativeFocuser.SetFocused,
// or a hiding NativeView.Place: a caller suspending a live OS view should hide
// it and release OS keyboard focus before calling Detach. ggui drops any
// DirectComposition visual, unregisters Windows UIA, and clears its own input
// and Focused state. Safe to call from any goroutine.
func (h *NativeHost) Detach() {
	if h == nil || h.h.isReleased() {
		return
	}
	owner, lastOwner, endedGen := h.h.endLeaseGen()
	h.u.detachGen(endedGen)
	h.h.dispatchUI(owner, lastOwner, func() {
		h.h.resetStaleInput()
		if owner != nil {
			owner.natives.forgetGen(h.h, endedGen)
			owner.markDirty(dirtyOther)
		}
	})
}

// Close has the window let go of the view for good, with no Detach and no
// Place to hide it. Call it before the view is destroyed, on any goroutine.
func (h *NativeHost) Close() {
	if h == nil {
		return
	}
	h.h.end()
	h.u.closeView()
}

var errNoUnderlay = errors.New("ggui: this window shows no native views")

// underlayView is a NativeView as the core sees it.
type underlayView struct {
	v NativeView
	h *nativeHost
	// attached is from Attach to Detach. The two may run on the UI
	// goroutines of two windows.
	attached atomic.Bool

	// When nested, acquire h.mu, mu, then uiaMu. A visual can exist
	// before Attach returns and survive Detach until the hiding Place.
	mu        sync.Mutex
	visual    *nativeVisual // on Windows, from Attach until the view is hidden
	visualGen uint64
	leaseGen  uint64
	hwnd      uintptr
	closed    bool

	uiaMu       sync.Mutex
	uiaGen      uint64 // lease owning the published provider
	uiaEndedGen uint64 // highest generation retired, even if never published
	uiaRevision uint64 // invalidates in-flight registrations within a lease
	uiaID       uint64
	uiaHwnd     uintptr
	uiaProvider uintptr
	uiaClip     image.Rectangle
	uiaRegion   []image.Rectangle
	uiaVisible  bool
	uiaHasState bool
}

// detachGen tears down visual, attached, and UIA state belonging to endedGen
// (or earlier) without disturbing a newer lease that may have re-attached
// concurrently after endLeaseGen released h.mu.
func (u *underlayView) detachGen(endedGen uint64) {
	u.mu.Lock()
	var old *nativeVisual
	if u.visualGen <= endedGen {
		old = u.visual
		u.visual = nil
	}
	if u.leaseGen <= endedGen {
		u.attached.Store(false)
	}
	u.mu.Unlock()
	if old != nil {
		old.drop()
	}
	u.unregisterUIAGen(endedGen)
}

func (u *underlayView) closeView() {
	u.mu.Lock()
	old := u.visual
	u.visual = nil
	ended := u.leaseGen
	u.closed = true
	u.attached.Store(false)
	u.mu.Unlock()
	if old != nil {
		old.drop()
	}
	u.unregisterUIAGen(ended)
}

// setVisualForGen installs v for lease gen unless the view is closed or a
// newer lease already took ownership.
func (u *underlayView) setVisualForGen(v *nativeVisual, gen uint64) bool {
	u.mu.Lock()
	if u.closed || gen < u.visualGen {
		u.mu.Unlock()
		return false
	}
	old := u.visual
	u.visual = v
	u.visualGen = gen
	u.mu.Unlock()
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
	if !at.lease.live() || !u.nativeCanAttach(at.lease.w, at.underlay) {
		return nativeNone, errNoUnderlay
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
		if !u.setVisualForGen(visual, at.lease.gen) {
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
	u.h.mu.Lock()
	u.mu.Lock()
	if u.closed || u.h.released || u.h.gen != at.lease.gen || u.h.owner != at.lease.w {
		u.mu.Unlock()
		u.h.mu.Unlock()
		if visual != nil {
			u.dropVisual(visual)
		}
		return nativeNone, errNoUnderlay
	}
	u.leaseGen = at.lease.gen
	u.attached.Store(true)
	prevHwnd := u.hwnd
	u.hwnd = at.target.windowHandle
	u.mu.Unlock()
	u.h.mu.Unlock()
	if prevHwnd != 0 && prevHwnd != at.target.windowHandle {
		// A later Attach may already have published its own provider.
		u.unregisterUIAGen(at.lease.gen - 1)
	}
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

// withLivePlacement checks the lease and runs a short state change atomically
// with respect to transfers, detach and close. fn must not call the view or COM.
func (u *underlayView) withLivePlacement(gen uint64, hwnd uintptr, fn func()) bool {
	u.h.mu.Lock()
	defer u.h.mu.Unlock()
	if u.h.released || u.h.owner == nil || u.h.gen != gen {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.closed || !u.attached.Load() || u.leaseGen != gen || u.hwnd != hwnd {
		return false
	}
	u.uiaMu.Lock()
	defer u.uiaMu.Unlock()
	if gen <= u.uiaEndedGen {
		return false
	}
	if fn != nil {
		fn()
	}
	return true
}

func (u *underlayView) nativePlace(p nativePlacement) {
	u.mu.Lock()
	hwnd, gen := u.hwnd, p.gen
	u.mu.Unlock()
	place := func() {
		var v *nativeVisual
		if gen == 0 {
			// Another window may have claimed the host during nativeDetach
			// and failed to attach. The previous view still needs its hide.
			u.h.mu.Lock()
			u.mu.Lock()
			hide := !u.closed && u.h.owner == nil
			v = u.visual
			u.mu.Unlock()
			u.h.mu.Unlock()
			if !hide {
				return
			}
		} else if !u.withLivePlacement(gen, hwnd, func() { v = u.visual }) {
			return
		}
		if v != nil {
			v.place(p)
		}
		u.v.Place(NativePlacement{
			Bounds:  p.bounds,
			Clip:    p.clip,
			Pixels:  devicePixels(p.bounds, p.scale),
			Region:  slices.Clone(p.region),
			Scale:   p.scale,
			Visible: p.visible,
		})
		if gen != 0 && !u.withLivePlacement(gen, hwnd, nil) {
			return
		}
		if a, ok := u.v.(NativeAutomation); ok && gen != 0 && hwnd != 0 {
			u.syncUIA(gen, hwnd, a.AutomationProvider(), p)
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
	u.h.mu.Lock()
	if u.h.released {
		u.h.mu.Unlock()
		return
	}
	u.mu.Lock()
	ended, v := u.leaseGen, u.visual
	transferred := u.h.owner != nil
	if transferred {
		// The new owner's Attach may still fail. Mark the old visual for
		// removal on hide, leaving any replacement visual alone.
		ended = u.h.gen - 1
	}
	if u.visualGen > ended {
		v = nil
	}
	if u.leaseGen <= ended {
		u.attached.Store(false)
	}
	u.mu.Unlock()
	u.h.mu.Unlock()
	if v != nil {
		v.leave()
	}
	u.unregisterUIAGen(ended)
	if !transferred {
		u.v.Detach()
	}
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
	if u.uiaProvider != 0 && u.uiaHwnd != 0 && u.uiaID != 0 {
		ops.updateFocus(u.uiaHwnd, u.uiaID, focused)
	}
	u.uiaMu.Unlock()
}

func (u *underlayView) runUIACleanup(cleanup func()) {
	if cleanup == nil {
		return
	}
	if _, last := u.h.owners(); last == nil || last.window.Load() == nil {
		cleanup()
		return
	}
	ggwd.RunOnMainThread(cleanup)
}

func (u *underlayView) syncUIA(gen uint64, hwnd, provider uintptr, p nativePlacement) {
	ops := nativeUIABridge.Load()
	if ops == nil {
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

	update := func() {
		u.uiaClip = physClip
		u.uiaRegion = physRegion
		u.uiaVisible = p.visible
		u.uiaHasState = true
		if ops.update != nil {
			ops.update(hwnd, u.uiaID, physClip, physRegion, p.visible, u.h.focusedAtom.Load())
		}
	}

	var revision uint64
	var old uint32
	var register bool
	if !u.withLivePlacement(gen, hwnd, func() {
		u.uiaRevision++
		revision = u.uiaRevision
		if provider != 0 && u.uiaGen == gen && u.uiaHwnd == hwnd && u.uiaProvider == provider {
			update()
			return
		}
		old = u.unregisterUIALocked(ops)
		register = hwnd != 0 && provider != 0
	}) {
		return
	}
	// Already on the main thread. Both COM calls can re-enter the host.
	if old != 0 {
		defer ops.revoke(old)
	}
	if !register {
		return
	}
	cookie := ops.register(provider)
	if cookie == 0 {
		return
	}
	// Keep the cookie private until we recheck the lease and request.
	// Removing by (hwnd, id) on rollback could remove a newer provider.
	u.withLivePlacement(gen, hwnd, func() {
		if revision != u.uiaRevision {
			return
		}
		if u.uiaID == 0 {
			u.uiaID = nextNativeUIAID.Add(1)
		}
		cookie = ops.publish(hwnd, u.uiaID, cookie)
		u.uiaGen = gen
		u.uiaHwnd = hwnd
		u.uiaProvider = provider
		update()
	})
	if cookie != 0 {
		ops.revoke(cookie)
	}
}

func (u *underlayView) refreshUIAScreenRect() {
	ops := nativeUIABridge.Load()
	if ops == nil || ops.update == nil {
		return
	}
	u.uiaMu.Lock()
	if u.uiaProvider != 0 && u.uiaHasState && u.uiaHwnd != 0 && u.uiaID != 0 {
		ops.update(u.uiaHwnd, u.uiaID, u.uiaClip, u.uiaRegion, u.uiaVisible, u.h.focusedAtom.Load())
	}
	u.uiaMu.Unlock()
}

func (u *underlayView) unregisterUIALocked(ops *nativeUIABridgeOps) uint32 {
	if u.uiaProvider == 0 {
		return 0
	}
	hwnd := u.uiaHwnd
	u.uiaGen = 0
	u.uiaHwnd = 0
	u.uiaProvider = 0
	u.uiaHasState = false
	u.uiaRegion = nil
	if ops == nil || ops.unregister == nil {
		return 0
	}
	return ops.unregister(hwnd, u.uiaID)
}

func (u *underlayView) unregisterUIAGen(ended uint64) {
	ops := nativeUIABridge.Load()
	var cookie uint32
	u.uiaMu.Lock()
	u.uiaEndedGen = max(u.uiaEndedGen, ended)
	if u.uiaProvider != 0 && u.uiaGen <= ended {
		cookie = u.unregisterUIALocked(ops)
	}
	u.uiaMu.Unlock()
	if cookie != 0 && ops != nil && ops.revoke != nil {
		u.runUIACleanup(func() { ops.revoke(cookie) })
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
