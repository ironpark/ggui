package ggui

import (
	"image"

	"github.com/ironpark/ggui/internal/platform/webview"
)

// WebViewDCompHost is the optional DirectComposition host contract implemented
// by DX12 ggfx surfaces supporting WebView2 visual-hosted underlays on Windows.
type WebViewDCompHost = webview.DCompHost

// RegisterWebViewDCompHost binds a DirectComposition host surface to hwnd for
// Windows WebView2 underlay composition. wdfx registers compatible ggfx
// surfaces automatically; this helper exists for custom hosts and tests.
func RegisterWebViewDCompHost(hwnd uintptr, host WebViewDCompHost) {
	webview.RegisterDCompHost(hwnd, host)
}

// UnregisterWebViewDCompHost removes hwnd's DirectComposition host binding.
func UnregisterWebViewDCompHost(hwnd uintptr) {
	webview.UnregisterDCompHost(hwnd)
}

// LookupWebViewDCompHost returns the DirectComposition host registered for hwnd.
func LookupWebViewDCompHost(hwnd uintptr) WebViewDCompHost {
	return webview.LookupDCompHost(hwnd)
}

// compositionInputView is the optional Windows Composition input interface
// implemented by the WebView2 DirectComposition view.
type compositionInputView interface {
	ForwardMouse(kind, virtualKeys, mouseData uint32, pt image.Point) error
	ForwardWheel(delta int32, horizontal bool, virtualKeys uint32, pt image.Point) error
	NotifyWindowMoved() error
	SystemCursorID() uint32
}

// NotifyWindowMoved notifies a composition-hosted native WebView (such as
// Windows WebView2) that its parent window moved so popups, dropdowns, and IME
// candidate windows stay aligned with the host window.
func (c *WebViewController) NotifyWindowMoved() {
	if c == nil {
		return
	}
	c.mu.Lock()
	v := c.view
	c.mu.Unlock()
	if cv, ok := v.(compositionInputView); ok {
		_ = cv.NotifyWindowMoved()
	}
}

// ForwardWebViewMouse forwards a composition mouse event to the active native
// WebView when the backend uses visual hosting (Windows WebView2).
func (c *WebViewController) ForwardWebViewMouse(kind, virtualKeys, mouseData uint32, pt image.Point) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	v := c.view
	c.mu.Unlock()
	cv, ok := v.(compositionInputView)
	if !ok {
		return false
	}
	return cv.ForwardMouse(kind, virtualKeys, mouseData, pt) == nil
}

// ForwardWebViewWheel forwards a composition mouse-wheel event to the active
// native WebView when the backend uses visual hosting (Windows WebView2).
func (c *WebViewController) ForwardWebViewWheel(delta int32, horizontal bool, virtualKeys uint32, pt image.Point) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	v := c.view
	c.mu.Unlock()
	cv, ok := v.(compositionInputView)
	if !ok {
		return false
	}
	return cv.ForwardWheel(delta, horizontal, virtualKeys, pt) == nil
}
