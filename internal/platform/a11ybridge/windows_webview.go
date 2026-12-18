//go:build windows

package a11ybridge

import (
	"image"
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ironpark/ggui/internal/platform/win32"
)

const (
	// VT_UNKNOWN from wtypes.h, used for SAFEARRAY of embedded UIA fragment roots.
	vtUnknown = 13

	// CLSCTX_INPROC_SERVER from wtypesbase.h.
	clsctxInprocServer = 0x1

	// IGlobalInterfaceTable vtable slots after IUnknown (0..2).
	vtblGITRegisterInterfaceInGlobal = 3
	vtblGITRevokeInterfaceFromGlobal = 4
	vtblGITGetInterfaceFromGlobal    = 5

	// IRawElementProviderFragmentRoot vtable slots after IUnknown (0..2).
	vtblUIAFragRootElementFromPoint = 3
	vtblUIAFragRootGetFocus         = 4
)

var (
	// CLSID_StdGlobalInterfaceTable {00000323-0000-0000-C000-000000000046}
	clsidStdGlobalInterfaceTable = winGUID{0x00000323, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0, 0, 0, 0, 0, 0x46}}
	// IID_IGlobalInterfaceTable {00000146-0000-0000-C000-000000000046}
	iidGlobalInterfaceTable = winGUID{0x00000146, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0, 0, 0, 0, 0, 0x46}}

	gitMu  sync.Mutex
	gitObj uintptr

	uiaFromPointFnCache sync.Map // uintptr -> func(uintptr, float64, float64, uintptr) uintptr
)

// getGlobalInterfaceTable lazily creates the process-wide COM Global Interface
// Table singleton. The GIT is free-threaded and safe to invoke from both the
// STA UI thread (for Register/Revoke) and UIA RPC worker threads (for
// GetInterfaceFromGlobal).
func getGlobalInterfaceTable() uintptr {
	gitMu.Lock()
	defer gitMu.Unlock()
	if gitObj != 0 {
		return gitObj
	}
	var p uintptr
	hr, _, _ := win32.ProcCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidStdGlobalInterfaceTable)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidGlobalInterfaceTable)),
		uintptr(unsafe.Pointer(&p)),
	)
	if win32.HResultFailed(hr) || p == 0 {
		return 0
	}
	gitObj = p
	return gitObj
}

func gitRegisterUnknown(provider uintptr) uint32 {
	if provider == 0 {
		return 0
	}
	git := getGlobalInterfaceTable()
	if git == 0 {
		return 0
	}
	var cookie uint32
	hr := win32.ComCall(
		git,
		vtblGITRegisterInterfaceInGlobal,
		provider,
		uintptr(unsafe.Pointer(&iidUnknown)),
		uintptr(unsafe.Pointer(&cookie)),
	)
	if win32.HResultFailed(hr) {
		return 0
	}
	return cookie
}

func gitRevoke(cookie uint32) {
	if cookie == 0 {
		return
	}
	git := getGlobalInterfaceTable()
	if git == 0 {
		return
	}
	_ = win32.ComCall(git, vtblGITRevokeInterfaceFromGlobal, uintptr(cookie))
}

func gitGetInterface(cookie uint32, iid *winGUID) uintptr {
	if cookie == 0 || iid == nil {
		return 0
	}
	git := getGlobalInterfaceTable()
	if git == 0 {
		return 0
	}
	var out uintptr
	hr := win32.ComCall(
		git,
		vtblGITGetInterfaceFromGlobal,
		uintptr(cookie),
		uintptr(unsafe.Pointer(iid)),
		uintptr(unsafe.Pointer(&out)),
	)
	if win32.HResultFailed(hr) {
		return 0
	}
	return out
}

type webViewUIAEntry struct {
	id           uint64
	gitCookie    uint32
	screenRect   image.Rectangle
	visibleRects []image.Rectangle // nil => fallback to screenRect; non-nil empty => fully occluded
	visible      bool
	focused      bool
}

type webViewUIASnapshot struct {
	id           uint64
	gitCookie    uint32
	screenRect   image.Rectangle
	visibleRects []image.Rectangle
	visible      bool
	focused      bool
}

func (s webViewUIASnapshot) containsPoint(pt image.Point) bool {
	if !s.visible {
		return false
	}
	if s.visibleRects != nil {
		for _, r := range s.visibleRects {
			if pt.In(r) {
				return true
			}
		}
		return false
	}
	return pt.In(s.screenRect)
}

var (
	wvUIAMu sync.RWMutex
	wvUIA   = map[uintptr]map[uint64]*webViewUIAEntry{}
)

// RegisterWebViewUIAProvider registers a hosted WebView2 Composition UIA
// provider (returned by ICoreWebView2CompositionController2::get_AutomationProvider)
// in COM's Global Interface Table on the STA thread and stores ONLY the GIT
// DWORD cookie under hwnd. UIA RPC worker threads unmarshal apartment-safe
// proxies on demand via GetInterfaceFromGlobal.
func RegisterWebViewUIAProvider(hwnd uintptr, id uint64, provider uintptr) {
	if hwnd == 0 || id == 0 || provider == 0 {
		return
	}
	cookie := gitRegisterUnknown(provider)
	if cookie == 0 {
		return
	}
	var prevCookie uint32
	wvUIAMu.Lock()
	m := wvUIA[hwnd]
	if m == nil {
		m = make(map[uint64]*webViewUIAEntry)
		wvUIA[hwnd] = m
	}
	if old, ok := m[id]; ok {
		prevCookie = old.gitCookie
		old.gitCookie = cookie
	} else {
		m[id] = &webViewUIAEntry{id: id, gitCookie: cookie}
	}
	wvUIAMu.Unlock()
	if prevCookie != 0 {
		gitRevoke(prevCookie)
	}
}

// UpdateWebViewUIAState updates a registered WebView2 provider's physical
// screen bounds, unoccluded physical visible rectangles, visibility, and focus
// state for UIA hit-testing and focus queries.
//
// When visibleRects is non-nil (including an empty slice when ggui completely
// covers the WebView), hit-testing checks visibleRects exclusively so points
// occluded by ggui overlays never resolve to WebView2 content.
func UpdateWebViewUIAState(hwnd uintptr, id uint64, screenRect image.Rectangle, visibleRects []image.Rectangle, visible, focused bool) {
	if hwnd == 0 || id == 0 {
		return
	}
	var rectsCopy []image.Rectangle
	if visibleRects != nil {
		rectsCopy = make([]image.Rectangle, len(visibleRects))
		copy(rectsCopy, visibleRects)
	}
	wvUIAMu.Lock()
	if m := wvUIA[hwnd]; m != nil {
		if e := m[id]; e != nil {
			e.screenRect = screenRect
			e.visibleRects = rectsCopy
			e.visible = visible
			e.focused = focused
		}
	}
	wvUIAMu.Unlock()
}

// UnregisterWebViewUIAProvider removes the WebView2 UIA entry registered under
// (hwnd, id) and revokes its Global Interface Table cookie.
func UnregisterWebViewUIAProvider(hwnd uintptr, id uint64) {
	if hwnd == 0 || id == 0 {
		return
	}
	var cookie uint32
	wvUIAMu.Lock()
	if m := wvUIA[hwnd]; m != nil {
		if e, ok := m[id]; ok {
			cookie = e.gitCookie
			delete(m, id)
			if len(m) == 0 {
				delete(wvUIA, hwnd)
			}
		}
	}
	wvUIAMu.Unlock()
	if cookie != 0 {
		gitRevoke(cookie)
	}
}

// snapshotWebViewUIA returns all visible entries for hwnd in deterministic
// ascending view-ID order without holding wvUIAMu across COM calls.
func snapshotWebViewUIA(hwnd uintptr) []webViewUIASnapshot {
	if hwnd == 0 {
		return nil
	}
	wvUIAMu.RLock()
	m := wvUIA[hwnd]
	if len(m) == 0 {
		wvUIAMu.RUnlock()
		return nil
	}
	snaps := make([]webViewUIASnapshot, 0, len(m))
	for _, e := range m {
		if e.gitCookie != 0 && e.visible {
			snaps = append(snaps, webViewUIASnapshot{
				id:           e.id,
				gitCookie:    e.gitCookie,
				screenRect:   e.screenRect,
				visibleRects: e.visibleRects,
				visible:      e.visible,
				focused:      e.focused,
			})
		}
	}
	wvUIAMu.RUnlock()
	slices.SortFunc(snaps, func(a, b webViewUIASnapshot) int {
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		return 0
	})
	return snaps
}

// winWebViewRootFragment unmarshals the visible WebView2 UIA fragment at index
// idx (0 for first, -1 for last) in deterministic ID order into the caller's
// COM apartment. Caller owns the returned IRawElementProviderFragment reference.
func winWebViewRootFragment(hwnd uintptr, idx int) uintptr {
	snaps := snapshotWebViewUIA(hwnd)
	if len(snaps) == 0 {
		return 0
	}
	if idx < 0 {
		for i := len(snaps) - 1; i >= 0; i-- {
			if frag := gitGetInterface(snaps[i].gitCookie, &iidRawElementProviderFragment); frag != 0 {
				return frag
			}
		}
		return 0
	}
	for i := idx; i < len(snaps); i++ {
		if frag := gitGetInterface(snaps[i].gitCookie, &iidRawElementProviderFragment); frag != 0 {
			return frag
		}
	}
	return 0
}

// winEmbeddedWebViewRoots returns a SAFEARRAY(VT_UNKNOWN) of all visible hosted
// WebView2 UIA providers on hwnd (unmarshaled via GIT into the caller's
// apartment) in deterministic order, or 0 when none are registered.
func winEmbeddedWebViewRoots(hwnd uintptr) uintptr {
	snaps := snapshotWebViewUIA(hwnd)
	if len(snaps) == 0 {
		return 0
	}
	providers := make([]uintptr, 0, len(snaps))
	for _, s := range snaps {
		if p := gitGetInterface(s.gitCookie, &iidUnknown); p != 0 {
			providers = append(providers, p)
		}
	}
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
		hr, _, _ := procSafeArrayPutElement.Call(arr, uintptr(unsafe.Pointer(&idx)), p)
		if win32.HResultFailed(hr) {
			procSafeArrayDestroy.Call(arr)
			return 0
		}
	}
	return arr
}

func callUIAElementFromPoint(fragRoot uintptr, x, y float64, ppRetVal uintptr) uintptr {
	fnAddr := win32.ComMethod(fragRoot, vtblUIAFragRootElementFromPoint)
	if cached, ok := uiaFromPointFnCache.Load(fnAddr); ok {
		return cached.(func(uintptr, float64, float64, uintptr) uintptr)(fragRoot, x, y, ppRetVal)
	}
	var call func(uintptr, float64, float64, uintptr) uintptr
	purego.RegisterFunc(&call, fnAddr)
	uiaFromPointFnCache.Store(fnAddr, call)
	return call(fragRoot, x, y, ppRetVal)
}

// winWebViewElementFromPoint forwards a screen-coordinate UIA hit-test to a
// visible, unoccluded hosted WebView2 UIA provider on hwnd using a GIT-marshaled
// proxy in the calling thread's COM apartment.
func winWebViewElementFromPoint(hwnd uintptr, x, y float64, ppRetVal uintptr) bool {
	if hwnd == 0 || ppRetVal == 0 {
		return false
	}
	pt := image.Pt(int(x), int(y))
	snaps := snapshotWebViewUIA(hwnd)
	// Walk in reverse ID order (most recently created on top) for deterministic hits.
	for i := len(snaps) - 1; i >= 0; i-- {
		s := snaps[i]
		if !s.containsPoint(pt) {
			continue
		}
		if fragRoot := gitGetInterface(s.gitCookie, &iidRawElementProviderFragmentRoot); fragRoot != 0 {
			hr := callUIAElementFromPoint(fragRoot, x, y, ppRetVal)
			win32.ComRelease(fragRoot)
			if !win32.HResultFailed(hr) && *win32.Deref[uintptr](ppRetVal) != 0 {
				return true
			}
		}
		if frag := gitGetInterface(s.gitCookie, &iidRawElementProviderFragment); frag != 0 {
			*win32.Deref[uintptr](ppRetVal) = frag
			return true
		}
	}
	return false
}

// winWebViewGetFocus forwards a UIA GetFocus query to a focused hosted WebView2
// provider on hwnd via a GIT-marshaled proxy in the calling thread's apartment.
func winWebViewGetFocus(hwnd uintptr, ppRetVal uintptr) bool {
	if hwnd == 0 || ppRetVal == 0 {
		return false
	}
	snaps := snapshotWebViewUIA(hwnd)
	for _, s := range snaps {
		if !s.focused {
			continue
		}
		if fragRoot := gitGetInterface(s.gitCookie, &iidRawElementProviderFragmentRoot); fragRoot != 0 {
			hr := win32.ComCall(fragRoot, vtblUIAFragRootGetFocus, ppRetVal)
			win32.ComRelease(fragRoot)
			if !win32.HResultFailed(hr) && *win32.Deref[uintptr](ppRetVal) != 0 {
				return true
			}
		}
		if frag := gitGetInterface(s.gitCookie, &iidRawElementProviderFragment); frag != 0 {
			*win32.Deref[uintptr](ppRetVal) = frag
			return true
		}
	}
	return false
}
