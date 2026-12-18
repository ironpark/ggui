//go:build windows

package webview

import (
	"testing"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
)

// Compile- and runtime-verified Windows ABI constants & helpers across
// windows/amd64, windows/arm64, and windows/386.
func TestWindowsWinTrustConstantsAndABIShims(t *testing.T) {
	// WTD_CACHE_ONLY_URL_RETRIEVAL MUST be 0x1000 (not 0x4 = WTD_NO_POLICY_USAGE_FLAG).
	if wtdCacheOnlyURLRetrieval != 0x00001000 {
		t.Fatalf("wtdCacheOnlyURLRetrieval = 0x%x, want 0x1000", wtdCacheOnlyURLRetrieval)
	}
	if wtdRevocationCheckNone != 0x00000010 {
		t.Fatalf("wtdRevocationCheckNone = 0x%x, want 0x10", wtdRevocationCheckNone)
	}

	// Verify ABI shim function references compile with exact signatures on all 3 arches.
	var (
		_ func(uintptr, int64, uint32, *uint64) uintptr = comCallStreamSeek
		_ func(uintptr, int, int64) uintptr             = comCallRemoveEventHandler
		_ func(uintptr, win32Rect) uintptr              = comCallPutBounds
		_ func(uintptr, win32Rect) uintptr              = comCallPointerPutDeviceRect
		_ func(uintptr, win32Rect) uintptr              = comCallPointerPutDisplayRect
		_ func(uintptr, win32Point) uintptr             = comCallPointerPutPixelLocation
		_ func(uintptr, win32Point) uintptr             = comCallPointerPutHimetricLocation
		_ func(uintptr, float64) uintptr                = comCallPutZoomFactor
	)
}

func TestWindowsCOMHandlerAndEnvOptionsLifecycle(t *testing.T) {
	// Verify handler QI, AddRef, Release (including safe double-Release guard).
	var invoked bool
	h := newWV2Handler1(iidWV2CapturePreviewCompletedHandler, func(hr uintptr) uintptr {
		invoked = hr == win32.SOK
		return win32.SOK
	})
	if h == 0 {
		t.Fatal("newWV2Handler1 returned 0")
	}
	var out uintptr
	if hr := win32.ComCall(h, 0, uintptr(unsafe.Pointer(&iidWV2CapturePreviewCompletedHandler)), uintptr(unsafe.Pointer(&out))); win32.HResultFailed(hr) || out != h {
		t.Fatalf("QI(handler) failed: hr=0x%x out=0x%x", uint32(hr), out)
	}
	_ = win32.ComCall(h, 3, win32.SOK)
	if !invoked {
		t.Fatal("handler Invoke did not run")
	}
	win32.ComRelease(out)
	win32.ComRelease(h)

	// Verify EnvironmentOptions + Options4 QI and CustomSchemeRegistration AllowedOrigins.
	opts := newWV2EnvOptions("--proxy-server=http://127.0.0.1:8080", []string{"app-doc"})
	if opts == 0 {
		t.Fatal("newWV2EnvOptions returned 0")
	}
	// The WebView2 loader refuses a NULL TargetCompatibleBrowserVersion with E_INVALIDARG.
	var target uintptr
	if hr := win32.ComCall(opts, 7, uintptr(unsafe.Pointer(&target))); win32.HResultFailed(hr) || target == 0 {
		t.Fatalf("get_TargetCompatibleBrowserVersion failed: hr=0x%x value=0x%x", uint32(hr), target)
	}
	if got := coTaskMemReadAndFreeString(target); got != wv2TargetCompatibleBrowserVersion {
		t.Fatalf("TargetCompatibleBrowserVersion = %q, want %q", got, wv2TargetCompatibleBrowserVersion)
	}
	opts4, hr := win32.ComQueryInterface(opts, &iidWV2EnvironmentOptions4)
	if win32.HResultFailed(hr) || opts4 == 0 {
		t.Fatalf("QI(ICoreWebView2EnvironmentOptions4) failed: hr=0x%x", uint32(hr))
	}
	var count uint32
	var regs uintptr
	if hr := win32.ComCall(opts4, 3, uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&regs))); win32.HResultFailed(hr) || count != 1 || regs == 0 {
		t.Fatalf("GetCustomSchemeRegistrations failed: hr=0x%x count=%d regs=0x%x", uint32(hr), count, regs)
	}
	slots := unsafe.Slice(win32.Deref[uintptr](regs), int(count))
	reg := slots[0]

	var origCount uint32
	var origArr uintptr
	if hr := win32.ComCall(reg, 6, uintptr(unsafe.Pointer(&origCount)), uintptr(unsafe.Pointer(&origArr))); win32.HResultFailed(hr) || origCount != 1 || origArr == 0 {
		t.Fatalf("GetAllowedOrigins failed: hr=0x%x count=%d arr=0x%x", uint32(hr), origCount, origArr)
	}
	origSlots := unsafe.Slice(win32.Deref[uintptr](origArr), int(origCount))
	if got := coTaskMemReadAndFreeString(origSlots[0]); got != "*" {
		t.Fatalf("AllowedOrigins[0] = %q, want \"*\"", got)
	}
	win32.CoTaskMemFree.Call(origArr)
	win32.ComRelease(reg)
	win32.CoTaskMemFree.Call(regs)
	win32.ComRelease(opts4)
	win32.ComRelease(opts)
}
