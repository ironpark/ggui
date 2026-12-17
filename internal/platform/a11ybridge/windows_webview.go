//go:build windows

package a11ybridge

import (
	"image"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ironpark/ggui/internal/platform/win32"
)

const (
	// VT_UNKNOWN from wtypes.h, used for SAFEARRAY of embedded UIA fragment roots.
	vtUnknown = 13

	// IRawElementProviderFragmentRoot vtable slots after IUnknown (0..2).
	vtblUIAFragRootElementFromPoint = 3
	vtblUIAFragRootGetFocus         = 4
)

type webViewUIAEntry struct {
	provider   uintptr
	screenRect image.Rectangle
	visible    bool
	focused    bool
}

var (
	wvUIAMu sync.RWMutex
	wvUIA   = map[uintptr]map[uint64]*webViewUIAEntry{}
)

// RegisterWebViewUIAProvider registers a hosted WebView2 Composition UIA
// provider (returned by ICoreWebView2CompositionController2::get_AutomationProvider)
// under hwnd so the window's root UIA provider exposes it in
// GetEmbeddedFragmentRoots, ElementProviderFromPoint, and GetFocus.
// The bridge takes its own COM reference via IUnknown::AddRef.
func RegisterWebViewUIAProvider(hwnd uintptr, id uint64, provider uintptr) {
	if hwnd == 0 || id == 0 || provider == 0 {
		return
	}
	win32.ComCall(provider, 1) // IUnknown::AddRef
	var prev uintptr
	wvUIAMu.Lock()
	m := wvUIA[hwnd]
	if m == nil {
		m = make(map[uint64]*webViewUIAEntry)
		wvUIA[hwnd] = m
	}
	if old, ok := m[id]; ok {
		prev = old.provider
		old.provider = provider
	} else {
		m[id] = &webViewUIAEntry{provider: provider}
	}
	wvUIAMu.Unlock()
	if prev != 0 {
		win32.ComRelease(prev)
	}
}

// UpdateWebViewUIAState updates a registered WebView2 provider's physical
// screen bounds, visibility, and focus state for UIA hit-testing and focus queries.
func UpdateWebViewUIAState(hwnd uintptr, id uint64, screenRect image.Rectangle, visible, focused bool) {
	if hwnd == 0 || id == 0 {
		return
	}
	wvUIAMu.Lock()
	if m := wvUIA[hwnd]; m != nil {
		if e := m[id]; e != nil {
			e.screenRect = screenRect
			e.visible = visible
			e.focused = focused
		}
	}
	wvUIAMu.Unlock()
}

// UnregisterWebViewUIAProvider removes the WebView2 UIA provider registered
// under (hwnd, id) and releases the bridge's COM reference.
func UnregisterWebViewUIAProvider(hwnd uintptr, id uint64) {
	if hwnd == 0 || id == 0 {
		return
	}
	var provider uintptr
	wvUIAMu.Lock()
	if m := wvUIA[hwnd]; m != nil {
		if e, ok := m[id]; ok {
			provider = e.provider
			delete(m, id)
			if len(m) == 0 {
				delete(wvUIA, hwnd)
			}
		}
	}
	wvUIAMu.Unlock()
	if provider != 0 {
		win32.ComRelease(provider)
	}
}

// winEmbeddedWebViewRoots returns a SAFEARRAY(VT_UNKNOWN) of all visible hosted
// WebView2 UIA providers on hwnd, or 0 when none are registered.
func winEmbeddedWebViewRoots(hwnd uintptr) uintptr {
	if hwnd == 0 {
		return 0
	}
	wvUIAMu.RLock()
	m := wvUIA[hwnd]
	if len(m) == 0 {
		wvUIAMu.RUnlock()
		return 0
	}
	providers := make([]uintptr, 0, len(m))
	for _, e := range m {
		if e.provider != 0 && e.visible {
			win32.ComCall(e.provider, 1) // retain across lock release
			providers = append(providers, e.provider)
		}
	}
	wvUIAMu.RUnlock()
	if len(providers) == 0 {
		return 0
	}
	defer func() {
		for _, p := range providers {
			win32.ComRelease(p)
		}
	}()

	arr, _, _ := procSafeArrayCreateVector.Call(vtUnknown, 0, uintptr(len(providers)))
	if arr == 0 {
		return 0
	}
	for i, p := range providers {
		idx := int32(i)
		// For VT_UNKNOWN arrays, SafeArrayPutElement takes the IUnknown* directly
		// (not &p) and AddRefs it into the array.
		procSafeArrayPutElement.Call(arr, uintptr(unsafe.Pointer(&idx)), p)
	}
	return arr
}

func uiaQI(obj uintptr, iid *winGUID) uintptr {
	if obj == 0 {
		return 0
	}
	var out uintptr
	hr := win32.ComCall(obj, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if win32.HResultFailed(hr) {
		return 0
	}
	return out
}

// winWebViewElementFromPoint forwards a screen-coordinate UIA hit-test to a
// visible hosted WebView2 UIA provider on hwnd when (x, y) lies inside its bounds.
func winWebViewElementFromPoint(hwnd uintptr, x, y float64, ppRetVal uintptr) bool {
	if hwnd == 0 || ppRetVal == 0 {
		return false
	}
	pt := image.Pt(int(x), int(y))
	var provider uintptr
	wvUIAMu.RLock()
	for _, e := range wvUIA[hwnd] {
		if e.provider != 0 && e.visible && pt.In(e.screenRect) {
			win32.ComCall(e.provider, 1)
			provider = e.provider
			break
		}
	}
	wvUIAMu.RUnlock()
	if provider == 0 {
		return false
	}
	defer win32.ComRelease(provider)

	if fragRoot := uiaQI(provider, &iidRawElementProviderFragmentRoot); fragRoot != 0 {
		defer win32.ComRelease(fragRoot)
		fnAddr := win32.ComMethod(fragRoot, vtblUIAFragRootElementFromPoint)
		var call func(uintptr, float64, float64, uintptr) uintptr
		purego.RegisterFunc(&call, fnAddr)
		hr := call(fragRoot, x, y, ppRetVal)
		if !win32.HResultFailed(hr) && *win32.Deref[uintptr](ppRetVal) != 0 {
			return true
		}
	}
	if frag := uiaQI(provider, &iidRawElementProviderFragment); frag != 0 {
		*win32.Deref[uintptr](ppRetVal) = frag
		return true
	}
	return false
}

// winWebViewGetFocus forwards a UIA GetFocus query to a focused hosted WebView2
// provider on hwnd when one currently holds keyboard focus.
func winWebViewGetFocus(hwnd uintptr, ppRetVal uintptr) bool {
	if hwnd == 0 || ppRetVal == 0 {
		return false
	}
	var provider uintptr
	wvUIAMu.RLock()
	for _, e := range wvUIA[hwnd] {
		if e.provider != 0 && e.visible && e.focused {
			win32.ComCall(e.provider, 1)
			provider = e.provider
			break
		}
	}
	wvUIAMu.RUnlock()
	if provider == 0 {
		return false
	}
	defer win32.ComRelease(provider)

	if fragRoot := uiaQI(provider, &iidRawElementProviderFragmentRoot); fragRoot != 0 {
		defer win32.ComRelease(fragRoot)
		hr := win32.ComCall(fragRoot, vtblUIAFragRootGetFocus, ppRetVal)
		if !win32.HResultFailed(hr) && *win32.Deref[uintptr](ppRetVal) != 0 {
			return true
		}
	}
	if frag := uiaQI(provider, &iidRawElementProviderFragment); frag != 0 {
		*win32.Deref[uintptr](ppRetVal) = frag
		return true
	}
	return false
}
