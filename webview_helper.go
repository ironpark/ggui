package ggui

import "github.com/ironpark/ggui/internal/platform/webview"

// RunWebViewHelper executes the process-isolated Linux WPEPlatform 2.0 WebView
// helper process over the inherited Unix socketpair (GGUI_WEBVIEW_HELPER_FD).
// Linux dispatches the marked helper process automatically during initialization.
func RunWebViewHelper() error {
	return webview.RunLinuxHelper()
}
