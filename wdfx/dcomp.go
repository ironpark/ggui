package wdfx

import (
	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggwd/renderer"
)

// registerDCompSurface binds a ggfx surface that implements webview.DCompHost
// to its Win32 HWND in the shared DirectComposition host registry so Windows
// WebView2 underlay views can attach child visuals to the window's DComp tree.
func registerDCompSurface(t renderer.Target, s *surface) {
	if t.Platform != renderer.PlatformWin32 || t.HWND == 0 || s == nil {
		return
	}
	registerDCompAny(t.HWND, s.hs, s)
}

func registerDCompAny(hwnd uintptr, candidate any, s *surface) bool {
	if hwnd == 0 || candidate == nil {
		return false
	}
	host, ok := candidate.(webview.DCompHost)
	if !ok || host == nil {
		return false
	}
	s.dcompHWND = hwnd
	s.dcompHost = host
	webview.RegisterDCompHost(hwnd, host)
	return true
}

func (s *surface) unregisterDComp() {
	if s == nil || s.dcompHWND == 0 {
		return
	}
	hwnd, host := s.dcompHWND, s.dcompHost
	s.dcompHWND = 0
	s.dcompHost = nil
	if h, ok := host.(webview.DCompHost); ok && h != nil {
		webview.UnregisterDCompHostIf(hwnd, h)
		return
	}
	webview.UnregisterDCompHost(hwnd)
}
