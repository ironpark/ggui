//go:build windows

package taskbar

import (
	"math"
	"sync"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

const (
	clsctxInprocServer = 0x1

	tbpfNoProgress    uintptr = 0x00000000
	tbpfIndeterminate uintptr = 0x00000001
	tbpfNormal        uintptr = 0x00000002
	tbpfError         uintptr = 0x00000004
	tbpfPaused        uintptr = 0x00000008

	smCxSmIcon   = 49
	dibRGBColors = 0
	biRGB        = 0
)

var (
	clsidTaskbarList = win32.MustGUID("{56FDF344-FD6D-11d0-958A-006097C9A090}")
	iidTaskbarList3  = win32.MustGUID("{EA1AFB91-9E28-4B86-90E9-9E9F8A5EEFAF}")

	dllGdi32                   = windows.NewLazySystemDLL("gdi32.dll")
	procCreateDIBSection       = dllGdi32.NewProc("CreateDIBSection")
	procCreateBitmap           = dllGdi32.NewProc("CreateBitmap")
	procDeleteObject           = dllGdi32.NewProc("DeleteObject")
	procCreateIconIndirect     = win32.User32.NewProc("CreateIconIndirect")
	procDestroyIcon            = win32.User32.NewProc("DestroyIcon")
	procGetSystemMetrics       = win32.User32.NewProc("GetSystemMetrics")
	procGetSystemMetricsForDpi = win32.User32.NewProc("GetSystemMetricsForDpi")
)

type bitmapInfoHeader struct {
	size          uint32
	width         int32
	height        int32
	planes        uint16
	bitCount      uint16
	compression   uint32
	sizeImage     uint32
	xPelsPerMeter int32
	yPelsPerMeter int32
	clrUsed       uint32
	clrImportant  uint32
}

type iconInfo struct {
	icon     uint32
	xHotspot uint32
	yHotspot uint32
	mask     windows.Handle
	bmColor  windows.Handle
}

type winProgress struct {
	state ProgressState
	value float64
}

var (
	winTaskbarSubOnce sync.Once

	winTaskbarMu    sync.Mutex
	winBadge        string
	winWindows      = map[uintptr]winProgress{}
	winPumpCOMInited bool
	winTaskbarList  uintptr // owned exclusively by the win32 service pump STA thread
)

func ensureTaskbarBroadcastSub() {
	winTaskbarSubOnce.Do(func() {
		win32.SubscribeBroadcast("TaskbarCreated", func(_ uintptr, _ uint32, _, _ uintptr) (uintptr, bool) {
			// Explorer restarted: recreate ITaskbarList3 and reapply cached badge
			// and per-window progress directly on this service pump thread.
			if winTaskbarList != 0 {
				win32.ComRelease(winTaskbarList)
				winTaskbarList = 0
			}
			reapplyAllOnPump()
			return 0, false
		})
	})
}

func ensureTaskbarListOnPump() uintptr {
	if winTaskbarList != 0 {
		return winTaskbarList
	}
	if !winPumpCOMInited {
		hr, _, _ := win32.ProcCoInitializeEx.Call(0, win32.CoInitApartmentThreaded)
		if !win32.HResultFailed(hr) || uint32(hr) == win32.RPC_E_CHANGED_MODE {
			winPumpCOMInited = true
		}
	}
	var tbl uintptr
	hr, _, _ := win32.ProcCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidTaskbarList)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidTaskbarList3)),
		uintptr(unsafe.Pointer(&tbl)),
	)
	if win32.HResultFailed(hr) || tbl == 0 {
		return 0
	}
	if hr := win32.ComCall(tbl, 3); win32.HResultFailed(hr) { // ITaskbarList::HrInit
		win32.ComRelease(tbl)
		return 0
	}
	winTaskbarList = tbl
	return tbl
}

func setTaskbarProgressValue(tbl, hwnd uintptr, completed, total uint64) uintptr {
	if unsafe.Sizeof(uintptr(0)) == 4 {
		return win32.ComCall(
			tbl, 9,
			hwnd,
			uintptr(uint32(completed)), uintptr(uint32(completed>>32)),
			uintptr(uint32(total)), uintptr(uint32(total>>32)),
		)
	}
	return win32.ComCall(tbl, 9, hwnd, uintptr(completed), uintptr(total))
}

func applyProgressOnPump(tbl, hwnd uintptr, p winProgress) {
	if tbl == 0 || hwnd == 0 {
		return
	}
	switch p.state {
	case ProgressNone:
		win32.ComCall(tbl, 10, hwnd, tbpfNoProgress)
	case ProgressIndeterminate:
		win32.ComCall(tbl, 10, hwnd, tbpfIndeterminate)
	case ProgressNormal:
		setTaskbarProgressValue(tbl, hwnd, uint64(math.Round(p.value*10000)), 10000)
		win32.ComCall(tbl, 10, hwnd, tbpfNormal)
	case ProgressPaused:
		setTaskbarProgressValue(tbl, hwnd, uint64(math.Round(p.value*10000)), 10000)
		win32.ComCall(tbl, 10, hwnd, tbpfPaused)
	case ProgressError:
		setTaskbarProgressValue(tbl, hwnd, uint64(math.Round(p.value*10000)), 10000)
		win32.ComCall(tbl, 10, hwnd, tbpfError)
	}
}

func smallIconSizeForWindow(hwnd uintptr) int {
	dpi := uint32(96)
	if hwnd != 0 && win32.GetDpiForWindow.Find() == nil {
		if d, _, _ := win32.GetDpiForWindow.Call(hwnd); d > 0 {
			dpi = uint32(d)
		}
	}
	if procGetSystemMetricsForDpi.Find() == nil {
		if sz, _, _ := procGetSystemMetricsForDpi.Call(smCxSmIcon, uintptr(dpi)); sz > 0 {
			return int(sz)
		}
	}
	if sz, _, _ := procGetSystemMetrics.Call(smCxSmIcon); sz > 0 {
		return int(sz)
	}
	return 16
}

func createBadgeIcon(label string, size int) windows.Handle {
	bgra := RenderBadgeBGRA(label, size)
	if len(bgra) == 0 {
		return 0
	}
	hdr := bitmapInfoHeader{
		width:       int32(size),
		height:      -int32(size), // top-down DIB
		planes:      1,
		bitCount:    32,
		compression: biRGB,
	}
	hdr.size = uint32(unsafe.Sizeof(hdr))

	var bits unsafe.Pointer
	colorBmp, _, _ := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&hdr)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if colorBmp == 0 || bits == nil {
		return 0
	}
	defer procDeleteObject.Call(colorBmp)

	dst := unsafe.Slice((*byte)(bits), len(bgra))
	copy(dst, bgra)

	maskBits := make([]byte, (size+15)/16*2*size)
	maskBmp, _, _ := procCreateBitmap.Call(
		uintptr(size),
		uintptr(size),
		1,
		1,
		uintptr(unsafe.Pointer(&maskBits[0])),
	)
	if maskBmp == 0 {
		return 0
	}
	defer procDeleteObject.Call(maskBmp)

	info := iconInfo{
		icon:    1,
		mask:    windows.Handle(maskBmp),
		bmColor: windows.Handle(colorBmp),
	}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&info)))
	return windows.Handle(hIcon)
}

func applyBadgeOnPump(tbl, hwnd uintptr, label string) {
	if tbl == 0 || hwnd == 0 {
		return
	}
	if label == "" {
		win32.ComCall(tbl, 18, hwnd, 0, 0)
		return
	}
	size := smallIconSizeForWindow(hwnd)
	hIcon := createBadgeIcon(label, size)
	if hIcon == 0 {
		win32.ComCall(tbl, 18, hwnd, 0, 0)
		return
	}
	defer procDestroyIcon.Call(uintptr(hIcon))

	var descPtr uintptr
	if u16, err := windows.UTF16PtrFromString(label); err == nil {
		descPtr = uintptr(unsafe.Pointer(u16))
	}
	win32.ComCall(tbl, 18, hwnd, uintptr(hIcon), descPtr)
}

func reapplyAllOnPump() {
	winTaskbarMu.Lock()
	label := winBadge
	snap := make(map[uintptr]winProgress, len(winWindows))
	for h, p := range winWindows {
		snap[h] = p
	}
	winTaskbarMu.Unlock()

	if len(snap) == 0 {
		return
	}
	tbl := ensureTaskbarListOnPump()
	if tbl == 0 {
		return
	}
	for hwnd, p := range snap {
		applyBadgeOnPump(tbl, hwnd, label)
		applyProgressOnPump(tbl, hwnd, p)
	}
}

func setAppID(string) {}

func setBadge(label string) {
	ensureTaskbarBroadcastSub()
	winTaskbarMu.Lock()
	winBadge = label
	hwnds := make([]uintptr, 0, len(winWindows))
	for h := range winWindows {
		hwnds = append(hwnds, h)
	}
	winTaskbarMu.Unlock()

	if len(hwnds) == 0 {
		return
	}
	win32.RunOnServicePump(func(uintptr) {
		tbl := ensureTaskbarListOnPump()
		if tbl == 0 {
			return
		}
		for _, hwnd := range hwnds {
			applyBadgeOnPump(tbl, hwnd, label)
		}
	})
}

func setSharedProgress(ProgressState, float64) {}

func setWindowProgress(hwnd uintptr, state ProgressState, value float64) {
	if hwnd == 0 {
		return
	}
	ensureTaskbarBroadcastSub()
	p := winProgress{state: state, value: value}
	winTaskbarMu.Lock()
	winWindows[hwnd] = p
	winTaskbarMu.Unlock()

	win32.RunOnServicePump(func(uintptr) {
		tbl := ensureTaskbarListOnPump()
		if tbl == 0 {
			return
		}
		applyProgressOnPump(tbl, hwnd, p)
	})
}

func windowOpened(hwnd uintptr, state ProgressState, value float64) {
	if hwnd == 0 {
		return
	}
	ensureTaskbarBroadcastSub()
	p := winProgress{state: state, value: value}
	winTaskbarMu.Lock()
	winWindows[hwnd] = p
	label := winBadge
	winTaskbarMu.Unlock()

	win32.RunOnServicePump(func(uintptr) {
		tbl := ensureTaskbarListOnPump()
		if tbl == 0 {
			return
		}
		if label != "" {
			applyBadgeOnPump(tbl, hwnd, label)
		}
		if p.state != ProgressNone {
			applyProgressOnPump(tbl, hwnd, p)
		}
	})
}

func windowClosed(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	winTaskbarMu.Lock()
	delete(winWindows, hwnd)
	winTaskbarMu.Unlock()
}
