package ggui

import (
	"errors"
	"image"
	"runtime"
	"sync/atomic"

	"github.com/ironpark/ggwd"
)

// NativeView is a view that the OS draws, a video player's or a map's, for a
// NativeHost to show in a window. It lies behind what ggui paints and is seen
// through a hole ggui leaves for it, so that menus and dialogs are over it,
// and the pointer reaches it wherever nothing of ggui's covers it.
//
// Only macOS shows one yet: elsewhere Attach is not called and the slot stays
// dark. For pictures an application has itself, see TextureView.
//
// A view may also be a NativePresenter and a NativeFocuser.
type NativeView interface {
	// Attach puts the view in at's window, hidden, right below RenderView:
	// the first time it is shown, when it is shown again after Detach, and
	// when another window shows it, with no Detach between. It is called on
	// the window's UI goroutine; AppKit is to be called with
	// ggwd.RunOnMainThread. A view that has nothing to show for a while does
	// not wait for it here but is a NativePresenter. An error leaves the
	// slot dark, and Attach is called again with the next frame.
	Attach(at NativeAttachment) error
	// Place moves the view, shows it and hides it. It is called on the main
	// thread, while the frame that shows the slot there is put on the
	// screen, and may be called again with the same p. It may still come as
	// NativeHost.Close is called: a view that is gone ignores it.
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

// NativeAttachment is the window a NativeView is put in.
type NativeAttachment struct {
	// Lease is the view's hold on the window.
	Lease NativeLease
	// Window is the NSWindow, ContentView its content NSView, and RenderView
	// the subview of that ggui draws in.
	Window, ContentView, RenderView uintptr
}

// NativePlacement is where a NativeView is, in logical pixels from the top
// left of the window's content.
type NativePlacement struct {
	// Bounds is the whole view, and Clip the part of it to be seen, the rest
	// being scrolled out or outside the window. Both are empty in one that
	// hides a view no window shows.
	Bounds, Clip image.Rectangle
	Visible      bool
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
type NativeHost struct{ h *nativeHost }

// NewNativeHost returns a host for v, which nothing shows yet.
func NewNativeHost(v NativeView) *NativeHost {
	u := &underlayView{v: v}
	h := &NativeHost{}
	if f, ok := v.(NativeFocuser); ok {
		h.h = newNativeHost(focusableUnderlay{u, f})
	} else {
		h.h = newNativeHost(u)
	}
	u.h = h.h
	return h
}

// Native returns a widget that shows h's view in all the room it is given.
// The view is in one place: of two widgets of one host, neither is sure to
// have it.
func Native(h *NativeHost) Widget { return &nativeWidget{host: h.h} }

// Invalidate asks for Presentable to be called again. Any goroutine.
func (h *NativeHost) Invalidate() {
	owner, last := h.h.owners()
	if owner == nil {
		owner = last
	}
	wakeWindow(owner)
}

// Focused reports whether the view has the keyboard.
func (h *NativeHost) Focused() Readable[bool] { return h.h.focused }

// Close has the window let go of the view for good, with no Detach and no
// Place to hide it. Call it before the view is destroyed, on any goroutine.
func (h *NativeHost) Close() { h.h.end() }

var errNoUnderlay = errors.New("ggui: this window shows no native views")

// underlayView is a NativeView as the core sees it.
type underlayView struct {
	v NativeView
	h *nativeHost
	// attached is from Attach to Detach. The two may run on the UI
	// goroutines of two windows.
	attached atomic.Bool
}

// showsUnderlays reports whether a NativeView can be shown in w, which has an
// underlay: where one was tried, and in a WindowProbe, which has no window.
func showsUnderlays(w *Window) bool {
	return runtime.GOOS == "darwin" || w.window.Load() == nil
}

func (u *underlayView) nativeCanAttach(w *Window, underlay bool) bool {
	return underlay && showsUnderlays(w)
}

func (u *underlayView) nativeAttach(at nativeAttachment) (nativeMode, error) {
	if !u.nativeCanAttach(at.lease.w, at.underlay) {
		return nativeNone, errNoUnderlay
	}
	err := u.v.Attach(NativeAttachment{
		Lease:       NativeLease{at.lease},
		Window:      at.target.windowHandle,
		ContentView: at.target.contentView,
		RenderView:  at.target.renderView,
	})
	if err != nil {
		return nativeNone, err
	}
	u.attached.Store(true)
	return nativeUnderlay, nil
}

func (u *underlayView) nativePlace(p nativePlacement) {
	place := func() {
		u.v.Place(NativePlacement{Bounds: p.bounds, Clip: p.clip, Visible: p.visible})
	}
	if _, last := u.h.owners(); last == nil || last.window.Load() == nil {
		place() // a WindowProbe
		return
	}
	ggwd.RunOnMainThread(place)
}

func (u *underlayView) nativeDetach() {
	u.attached.Store(false)
	u.v.Detach()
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
