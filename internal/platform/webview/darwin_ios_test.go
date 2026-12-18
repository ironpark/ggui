package webview

import "testing"

// The file name limits this to GOOS=ios, which has no WKWebView backend here.
func runPlatformTests(m *testing.M) int { return m.Run() }
