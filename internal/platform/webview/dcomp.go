package webview

import (
	"image"
	"sync"
)

// DCompHost is the optional DirectComposition surface contract exposed by
// ggfx's DX12 *host.Surface when DirectComposition underlay hosting is active.
// Defining it here as a structural interface lets ggui compile against older
// ggfx releases while binding automatically when DX12 DirectComposition
// underlay methods are present on the surface.
type DCompHost interface {
	DCompDevice() uintptr
	CreateUnderlayVisual() (uintptr, error)
	SetUnderlayVisualBounds(visual uintptr, bounds, clip image.Rectangle, visible bool) error
	RemoveUnderlayVisual(visual uintptr)
	CommitDComp() error
}

var (
	dcompMu    sync.RWMutex
	dcompHosts = map[uintptr]DCompHost{}
)

// RegisterDCompHost associates a live DirectComposition host surface with hwnd.
// Passing hwnd == 0 or host == nil is a no-op (use UnregisterDCompHost to remove).
func RegisterDCompHost(hwnd uintptr, host DCompHost) {
	if hwnd == 0 || host == nil {
		return
	}
	dcompMu.Lock()
	dcompHosts[hwnd] = host
	dcompMu.Unlock()
}

// UnregisterDCompHost removes any DirectComposition host registered for hwnd.
func UnregisterDCompHost(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	dcompMu.Lock()
	delete(dcompHosts, hwnd)
	dcompMu.Unlock()
}

// UnregisterDCompHostIf removes hwnd's registration only if it still points to
// host, preventing a delayed dispose of an older surface from clobbering a
// replacement surface bound to the same HWND.
func UnregisterDCompHostIf(hwnd uintptr, host DCompHost) {
	if hwnd == 0 || host == nil {
		return
	}
	dcompMu.Lock()
	if dcompHosts[hwnd] == host {
		delete(dcompHosts, hwnd)
	}
	dcompMu.Unlock()
}

// LookupDCompHost returns the DirectComposition host registered for hwnd, or
// nil when DirectComposition underlay hosting is unavailable for that window.
func LookupDCompHost(hwnd uintptr) DCompHost {
	if hwnd == 0 {
		return nil
	}
	dcompMu.RLock()
	h := dcompHosts[hwnd]
	dcompMu.RUnlock()
	return h
}
