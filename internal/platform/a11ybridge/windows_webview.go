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

type nativeUIAKey struct {
	legacy bool
	id     uint64
}

type nativeUIAEntry struct {
	key          nativeUIAKey
	gitCookie    uint32
	screenRect   image.Rectangle
	visibleRects []image.Rectangle // nil => fallback to screenRect; non-nil empty => fully occluded
	visible      bool
	focused      bool
}

type nativeUIASnapshot struct {
	key          nativeUIAKey
	gitCookie    uint32
	screenRect   image.Rectangle
	visibleRects []image.Rectangle
	visible      bool
	focused      bool
}

func (s nativeUIASnapshot) containsPoint(pt image.Point) bool {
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
	nativeUIAMu sync.RWMutex
	nativeUIA   = map[uintptr]map[nativeUIAKey]*nativeUIAEntry{}
)

// RegisterNativeUIAProvider registers a hosted native view's UI Automation
// provider (for example a DirectComposition WebView2 provider) in COM's Global
// Interface Table on the STA thread and stores ONLY the GIT DWORD cookie under
// hwnd. UIA RPC worker threads unmarshal apartment-safe proxies on demand via
// GetInterfaceFromGlobal. It reports whether the provider was registered.
func RegisterNativeUIAProvider(hwnd uintptr, id uint64, provider uintptr) bool {
	return registerNativeUIA(hwnd, nativeUIAKey{id: id}, provider)
}

func registerNativeUIA(hwnd uintptr, key nativeUIAKey, provider uintptr) bool {
	if hwnd == 0 || key.id == 0 || provider == 0 {
		return false
	}
	cookie := gitRegisterUnknown(provider)
	if cookie == 0 {
		return false
	}
	var prevCookie uint32
	nativeUIAMu.Lock()
	m := nativeUIA[hwnd]
	if m == nil {
		m = make(map[nativeUIAKey]*nativeUIAEntry)
		nativeUIA[hwnd] = m
	}
	if old, ok := m[key]; ok {
		prevCookie = old.gitCookie
		old.gitCookie = cookie
	} else {
		m[key] = &nativeUIAEntry{key: key, gitCookie: cookie}
	}
	nativeUIAMu.Unlock()
	if prevCookie != 0 {
		gitRevoke(prevCookie)
	}
	return true
}

// UpdateNativeUIAState updates a registered native view provider's physical
// screen bounds, unoccluded physical visible rectangles, visibility, and focus
// state for UIA hit-testing and focus queries.
//
// When visibleRects is non-nil (including an empty slice when ggui completely
// covers the view), hit-testing checks visibleRects exclusively so points
// occluded by ggui overlays never resolve to native view content.
func UpdateNativeUIAState(hwnd uintptr, id uint64, screenRect image.Rectangle, visibleRects []image.Rectangle, visible, focused bool) {
	updateNativeUIAState(hwnd, nativeUIAKey{id: id}, screenRect, visibleRects, visible, focused)
}

func updateNativeUIAState(hwnd uintptr, key nativeUIAKey, screenRect image.Rectangle, visibleRects []image.Rectangle, visible, focused bool) {
	if hwnd == 0 || key.id == 0 {
		return
	}
	var rectsCopy []image.Rectangle
	if visibleRects != nil {
		rectsCopy = make([]image.Rectangle, len(visibleRects))
		copy(rectsCopy, visibleRects)
	}
	nativeUIAMu.Lock()
	if m := nativeUIA[hwnd]; m != nil {
		if e := m[key]; e != nil {
			e.screenRect = screenRect
			e.visibleRects = rectsCopy
			e.visible = visible
			e.focused = focused
		}
	}
	nativeUIAMu.Unlock()
}

// UpdateNativeUIAClientState converts physical client-area coordinates of hwnd
// to physical screen coordinates via ClientToScreen and updates the registered
// native UIA entry.
func UpdateNativeUIAClientState(hwnd uintptr, id uint64, physClip image.Rectangle, physVisibleRects []image.Rectangle, visible, focused bool) {
	if hwnd == 0 || id == 0 {
		return
	}
	var origin struct{ X, Y int32 }
	if ok, _, _ := procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin))); ok == 0 {
		return
	}
	off := image.Pt(int(origin.X), int(origin.Y))
	screenRect := physClip.Add(off)
	var screenVisible []image.Rectangle
	if physVisibleRects != nil {
		screenVisible = make([]image.Rectangle, len(physVisibleRects))
		for i, r := range physVisibleRects {
			screenVisible[i] = r.Add(off)
		}
	}
	UpdateNativeUIAState(hwnd, id, screenRect, screenVisible, visible, focused)
}

// UpdateNativeUIAFocus updates only the focus state of a registered native UIA
// provider on hwnd. Safe to call from any goroutine.
func UpdateNativeUIAFocus(hwnd uintptr, id uint64, focused bool) {
	if hwnd == 0 || id == 0 {
		return
	}
	nativeUIAMu.Lock()
	if m := nativeUIA[hwnd]; m != nil {
		if e := m[nativeUIAKey{id: id}]; e != nil {
			e.focused = focused
		}
	}
	nativeUIAMu.Unlock()
}

// RemoveNativeUIAProvider removes the native UIA entry registered under
// (hwnd, id) synchronously and returns its Global Interface Table cookie so
// the caller can revoke it via RevokeNativeUIACookie on a COM-initialized STA
// thread.
func RemoveNativeUIAProvider(hwnd uintptr, id uint64) uint32 {
	return removeNativeUIA(hwnd, nativeUIAKey{id: id})
}

func removeNativeUIA(hwnd uintptr, key nativeUIAKey) uint32 {
	if hwnd == 0 || key.id == 0 {
		return 0
	}
	var cookie uint32
	nativeUIAMu.Lock()
	if m := nativeUIA[hwnd]; m != nil {
		if e, ok := m[key]; ok {
			cookie = e.gitCookie
			delete(m, key)
			if len(m) == 0 {
				delete(nativeUIA, hwnd)
			}
		}
	}
	nativeUIAMu.Unlock()
	return cookie
}

// RevokeNativeUIACookie revokes a Global Interface Table cookie returned by
// RemoveNativeUIAProvider. Safe to call with cookie == 0.
func RevokeNativeUIACookie(cookie uint32) {
	if cookie != 0 {
		gitRevoke(cookie)
	}
}

// UnregisterNativeUIAProvider removes the native UIA entry registered under
// (hwnd, id) and revokes its Global Interface Table cookie.
func UnregisterNativeUIAProvider(hwnd uintptr, id uint64) {
	RevokeNativeUIACookie(RemoveNativeUIAProvider(hwnd, id))
}

// RegisterWebViewUIAProvider is a compatibility wrapper for legacy WebView UIA
// providers, namespaced separately from core NativeAutomation IDs so the two
// registries never collide on the same HWND.
func RegisterWebViewUIAProvider(hwnd uintptr, id uint64, provider uintptr) {
	registerNativeUIA(hwnd, nativeUIAKey{legacy: true, id: id}, provider)
}

// UpdateWebViewUIAState is a compatibility wrapper for legacy WebView UIA providers.
func UpdateWebViewUIAState(hwnd uintptr, id uint64, screenRect image.Rectangle, visibleRects []image.Rectangle, visible, focused bool) {
	updateNativeUIAState(hwnd, nativeUIAKey{legacy: true, id: id}, screenRect, visibleRects, visible, focused)
}

// UnregisterWebViewUIAProvider is a compatibility wrapper for legacy WebView UIA providers.
func UnregisterWebViewUIAProvider(hwnd uintptr, id uint64) {
	RevokeNativeUIACookie(removeNativeUIA(hwnd, nativeUIAKey{legacy: true, id: id}))
}

// snapshotNativeUIA returns all visible entries for hwnd in deterministic
// ascending key order without holding nativeUIAMu across COM calls.
func snapshotNativeUIA(hwnd uintptr) []nativeUIASnapshot {
	if hwnd == 0 {
		return nil
	}
	nativeUIAMu.RLock()
	m := nativeUIA[hwnd]
	if len(m) == 0 {
		nativeUIAMu.RUnlock()
		return nil
	}
	snaps := make([]nativeUIASnapshot, 0, len(m))
	for _, e := range m {
		if e.gitCookie != 0 && e.visible {
			snaps = append(snaps, nativeUIASnapshot{
				key:          e.key,
				gitCookie:    e.gitCookie,
				screenRect:   e.screenRect,
				visibleRects: e.visibleRects,
				visible:      e.visible,
				focused:      e.focused,
			})
		}
	}
	nativeUIAMu.RUnlock()
	slices.SortFunc(snaps, func(a, b nativeUIASnapshot) int {
		if a.key.legacy != b.key.legacy {
			if a.key.legacy {
				return -1
			}
			return 1
		}
		if a.key.id < b.key.id {
			return -1
		}
		if a.key.id > b.key.id {
			return 1
		}
		return 0
	})
	return snaps
}

// winNativeRootFragment unmarshals the visible native UIA fragment at index
// idx (0 for first, -1 for last) in deterministic ID order into the caller's
// COM apartment. Caller owns the returned IRawElementProviderFragment reference.
func winNativeRootFragment(hwnd uintptr, idx int) uintptr {
	snaps := snapshotNativeUIA(hwnd)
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

// winEmbeddedNativeRoots returns a SAFEARRAY(VT_UNKNOWN) of all visible hosted
// native UIA providers on hwnd (unmarshaled via GIT into the caller's
// apartment) in deterministic order, or 0 when none are registered.
func winEmbeddedNativeRoots(hwnd uintptr) uintptr {
	snaps := snapshotNativeUIA(hwnd)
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

// winNativeElementFromPoint forwards a screen-coordinate UIA hit-test to a
// visible, unoccluded hosted native UIA provider on hwnd using a GIT-marshaled
// proxy in the calling thread's COM apartment.
func winNativeElementFromPoint(hwnd uintptr, x, y float64, ppRetVal uintptr) bool {
	if hwnd == 0 || ppRetVal == 0 {
		return false
	}
	pt := image.Pt(int(x), int(y))
	snaps := snapshotNativeUIA(hwnd)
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

// winNativeGetFocus forwards a UIA GetFocus query to a focused hosted native
// UIA provider on hwnd via a GIT-marshaled proxy in the calling thread's apartment.
func winNativeGetFocus(hwnd uintptr, ppRetVal uintptr) bool {
	if hwnd == 0 || ppRetVal == 0 {
		return false
	}
	snaps := snapshotNativeUIA(hwnd)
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
