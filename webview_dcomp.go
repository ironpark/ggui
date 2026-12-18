package ggui

import "github.com/ironpark/ggui/internal/platform/webview"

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
