package ggui

import "github.com/ironpark/ggui/internal/platform/webview"

// RunWebViewHelper executes the process-isolated Linux WPEPlatform 2.0 WebView
// helper process over the inherited Unix socketpair (GGUI_WEBVIEW_HELPER_FD).
// Applications hosting WebView widgets on Linux should dispatch this early in
// main() (for example when os.Args contains "--webview-helper") before any GUI
// or renderer initialization. On non-Linux platforms it returns ErrWebViewUnavailable.
func RunWebViewHelper() error {
	return webview.RunLinuxHelper()
}
