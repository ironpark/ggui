package ggui

import (
	"image"
	"sync"

	"github.com/ironpark/ggui/internal/platform/dcomp"
	"github.com/ironpark/ggwd/native"
)

// retainCOM and releaseCOM count a reference to a COM object, on Windows.
var retainCOM, releaseCOM = func(uintptr) {}, func(uintptr) {}

// nativeVisual is the DirectComposition visual that ggui makes for a
// NativeView on Windows, where a window's own surface is composed over its
// child windows: the view gives the visual content, and ggui places it, cuts
// it and takes it away.
type nativeVisual struct {
	host           dcomp.Host
	visual, device uintptr
	unsubscribe    func()

	mu sync.Mutex
	// left is set once the view was detached, for the Place that hides it to
	// drop the visual. dropped is set once that, or another Attach, did.
	left, dropped bool
}

// compositionHost is what makes the visuals of at's window, nil where native
// views are not composed as visuals and where the window has lost its surface.
func (t nativeTarget) compositionHost() dcomp.Host {
	if t.platform != native.PlatformWin32 || t.windowHandle == 0 {
		return nil
	}
	h := dcomp.Lookup(t.windowHandle)
	if h == nil || h.DCompDevice() == 0 {
		return nil
	}
	return h
}

// newNativeVisual makes a visual right below what ggui paints in t's window.
// lost is called, on any goroutine, if the window loses the surface that the
// visual is composed with.
func newNativeVisual(t nativeTarget, lost func()) (*nativeVisual, error) {
	host := t.compositionHost()
	if host == nil {
		return nil, errNoUnderlay
	}
	visual, err := host.CreateUnderlayVisual()
	if err != nil {
		return nil, err
	}
	device := host.DCompDevice()
	if device == 0 {
		host.RemoveUnderlayVisual(visual)
		_ = host.CommitDComp()
		return nil, errNoUnderlay
	}
	v := &nativeVisual{host: host, visual: visual, device: device}
	// The view may use both until it is told that they are gone, which is
	// after the surface has released them.
	retainCOM(v.visual)
	retainCOM(v.device)
	v.unsubscribe = dcomp.OnRemoved(func(_ uintptr, removed dcomp.Host) {
		if removed == host {
			lost()
		}
	})
	if t.compositionHost() != host { // lost before it was listened for
		v.drop()
		return nil, errNoUnderlay
	}
	return v, nil
}

// place puts the visual at p, on the main thread. The change shows with
// commit. An error is that of a surface that is gone, which lost tells of.
func (v *nativeVisual) place(p nativePlacement) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dropped {
		return
	}
	_ = v.host.SetUnderlayVisualBounds(v.visual, devicePixels(p.bounds, p.scale), devicePixels(p.clip, p.scale), p.visible)
}

// commit shows what changed in the visual, with the frame being presented if
// there is one.
func (v *nativeVisual) commit() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dropped {
		return
	}
	_ = v.host.CommitDComp()
}

// leave has the next Place that hides the view drop the visual.
func (v *nativeVisual) leave() {
	v.mu.Lock()
	v.left = true
	v.mu.Unlock()
}

func (v *nativeVisual) hasLeft() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.left
}

// drop takes the visual out of its window, once. Any goroutine.
func (v *nativeVisual) drop() {
	v.mu.Lock()
	if v.dropped {
		v.mu.Unlock()
		return
	}
	v.dropped = true
	unsub := v.unsubscribe
	v.unsubscribe = nil
	v.host.RemoveUnderlayVisual(v.visual)
	_ = v.host.CommitDComp()
	releaseCOM(v.visual)
	releaseCOM(v.device)
	v.mu.Unlock()
	if unsub != nil {
		unsub()
	}
}

// devicePixels is r, in logical pixels, as the device pixels it touches: the
// way the hole over a view is cut.
func devicePixels(r image.Rectangle, scale float64) image.Rectangle {
	return snapDeviceRect(Rct(Pt(float64(r.Min.X), float64(r.Min.Y)), Sz(float64(r.Dx()), float64(r.Dy()))), scale)
}
