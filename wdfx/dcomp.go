package wdfx

import (
	"github.com/ironpark/ggfx/host"
	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggwd/renderer"
)

// Compile-time check that ggfx v0.15.0+ *host.Surface directly satisfies webview.DCompHost.
var _ webview.DCompHost = (*host.Surface)(nil)

// registerDCompSurface binds a ggfx DirectComposition surface to its Win32 HWND
// in the shared DirectComposition host registry so Windows WebView2 underlay
// views can attach child visuals to the window's DComp tree.
func registerDCompSurface(t renderer.Target, s *surface) {
	if t.Platform != renderer.PlatformWin32 || t.HWND == 0 || s == nil || s.hs == nil {
		return
	}
	registerDCompHost(t.HWND, s.hs, s)
}

func registerDCompHost(hwnd uintptr, h webview.DCompHost, s *surface) bool {
	if hwnd == 0 || h == nil || h.DCompDevice() == 0 {
		return false
	}
	s.dcompMu.Lock()
	s.dcompHWND = hwnd
	s.dcompHost = h
	s.dcompMu.Unlock()
	webview.RegisterDCompHost(hwnd, h)
	return true
}

func (s *surface) unregisterDComp() {
	if s == nil {
		return
	}
	s.dcompMu.Lock()
	hwnd, h := s.dcompHWND, s.dcompHost
	s.dcompHWND = 0
	s.dcompHost = nil
	s.dcompMu.Unlock()
	if hwnd == 0 {
		return
	}
	if h != nil {
		// Synchronous: detaches any active WebView2 underlay visuals on the
		// main thread BEFORE s.hs.Dispose() tears down the DComp device.
		webview.UnregisterDCompHostIf(hwnd, h)
		return
	}
	webview.UnregisterDCompHost(hwnd)
}
