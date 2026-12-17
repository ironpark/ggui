//go:build !unix || js

package webview

func closeOSFD(int) error { return nil }
