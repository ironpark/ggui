//go:build !darwin

package webview

import "testing"

func runPlatformTests(m *testing.M) int { return m.Run() }
