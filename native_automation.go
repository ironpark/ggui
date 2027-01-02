package ggui

import (
	"image"
	"sync/atomic"
)

// nativeUIABridgeOps bridges a NativeAutomation view's platform provider to
// the OS accessibility tree (Windows UI Automation). On non-Windows platforms
// it stays nil unless injected by a test.
type nativeUIABridgeOps struct {
	// register and revoke call COM on the main thread without any host or
	// view locks. publish and unregister only change the map and return
	// any displaced cookie to revoke after unlocking.
	register    func(provider uintptr) uint32
	revoke      func(cookie uint32)
	publish     func(hwnd uintptr, id uint64, cookie uint32) uint32
	update      func(hwnd uintptr, id uint64, physClip image.Rectangle, physRegion []image.Rectangle, visible, focused bool)
	updateFocus func(hwnd uintptr, id uint64, focused bool)
	unregister  func(hwnd uintptr, id uint64) uint32
}

var (
	nativeUIABridge atomic.Pointer[nativeUIABridgeOps]
	nextNativeUIAID atomic.Uint64
)

func devicePixelRects(rects []image.Rectangle, scale float64) []image.Rectangle {
	if rects == nil {
		return nil
	}
	out := make([]image.Rectangle, len(rects))
	for i, r := range rects {
		out[i] = devicePixels(r, scale)
	}
	return out
}
