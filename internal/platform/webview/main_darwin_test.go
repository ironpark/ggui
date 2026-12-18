//go:build darwin

package webview

import "testing"

// runPlatformTests runs the tests as they are while no macOS backend is in
// the package. The WKWebView backend replaces this file with one that locks
// the main thread and pumps NSRunLoop while the tests run beside it.
func runPlatformTests(m *testing.M) int { return m.Run() }
