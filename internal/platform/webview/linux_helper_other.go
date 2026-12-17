//go:build !linux

package webview

// RunLinuxHelper executes the process-isolated Linux WPEPlatform 2.0 WebView
// helper loop. On non-Linux platforms it returns ErrUnavailable.
func RunLinuxHelper() error {
	return ErrUnavailable
}
