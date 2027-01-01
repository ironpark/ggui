package ggui

import (
	"image"
	"sync/atomic"
)

// nativeUIABridgeOps bridges a NativeAutomation view's platform provider to
// the OS accessibility tree (Windows UI Automation). On non-Windows platforms
// it stays nil unless injected by a test.
type nativeUIABridgeOps struct {
	register    func(hwnd uintptr, id uint64, provider uintptr) bool
	update      func(hwnd uintptr, id uint64, physClip image.Rectangle, physRegion []image.Rectangle, visible, focused bool)
	updateFocus func(hwnd uintptr, id uint64, focused bool)
	unregister  func(hwnd uintptr, id uint64) func()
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
