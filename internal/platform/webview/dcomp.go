package webview

import "github.com/ironpark/ggui/internal/platform/dcomp"

// DCompHost aliases dcomp.Host so WebView2 underlay composition and existing
// internal/platform/webview callers share the exact same DirectComposition
// host contract and HWND registry without forcing wdfx or native composition
// to import internal/platform/webview.
type DCompHost = dcomp.Host

// OnDCompHostRemoved registers a listener invoked synchronously whenever a
// DCompHost is unregistered or replaced on hwnd, BEFORE the underlying DX12
// host surface is disposed. It returns an unsubscribe function.
func OnDCompHostRemoved(fn func(hwnd uintptr, host DCompHost)) func() {
	return dcomp.OnRemoved(fn)
}

// RegisterDCompHost associates a live DirectComposition host surface with hwnd.
func RegisterDCompHost(hwnd uintptr, host DCompHost) {
	dcomp.Register(hwnd, host)
}

// UnregisterDCompHost removes any DirectComposition host registered for hwnd.
func UnregisterDCompHost(hwnd uintptr) {
	dcomp.Unregister(hwnd)
}

// UnregisterDCompHostIf removes hwnd's registration only if it still points to host.
func UnregisterDCompHostIf(hwnd uintptr, host DCompHost) {
	dcomp.UnregisterIf(hwnd, host)
}

// LookupDCompHost returns the DirectComposition host registered for hwnd.
func LookupDCompHost(hwnd uintptr) DCompHost {
	return dcomp.Lookup(hwnd)
}
