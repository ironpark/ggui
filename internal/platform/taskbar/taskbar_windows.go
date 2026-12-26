//go:build windows

package taskbar

import (
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"github.com/ironpark/ggwd"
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

	wmNCDestroy       = 0x0082
	taskbarSubclassID = 0x47475549 // 'GGUI'
)

var (
	clsidTaskbarList = win32.MustGUID("{56FDF344-FD6D-11d0-958A-006097C9A090}")
	iidTaskbarList3  = win32.MustGUID("{EA1AFB91-9E28-4B86-90E9-9E9F8A5EEFAF}")

	dllGdi32                   = windows.NewLazySystemDLL("gdi32.dll")
	dllComctl32                = windows.NewLazySystemDLL("comctl32.dll")
	procCreateDIBSection       = dllGdi32.NewProc("CreateDIBSection")
	procCreateBitmap           = dllGdi32.NewProc("CreateBitmap")
	procDeleteObject           = dllGdi32.NewProc("DeleteObject")
	procCreateIconIndirect     = win32.User32.NewProc("CreateIconIndirect")
	procDestroyIcon            = win32.User32.NewProc("DestroyIcon")
	procGetSystemMetrics       = win32.User32.NewProc("GetSystemMetrics")
	procGetSystemMetricsForDpi = win32.User32.NewProc("GetSystemMetricsForDpi")
	procRegisterWindowMessageW = win32.User32.NewProc("RegisterWindowMessageW")
	procSetWindowSubclass      = dllComctl32.NewProc("SetWindowSubclass")
	procRemoveWindowSubclass   = dllComctl32.NewProc("RemoveWindowSubclass")
	procDefSubclassProc        = dllComctl32.NewProc("DefSubclassProc")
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
	winTaskbarSubOnce      sync.Once
	winSubclassInitOnce    sync.Once
	wmTaskbarButtonCreated uint32
	taskbarSubclassCB      uintptr

	winTaskbarMu     sync.Mutex
	winBadge         string
	winWindows       = map[uintptr]winProgress{}
	winSubclassed    = map[uintptr]bool{}
	winPumpCOMInited bool
	winTaskbarList   uintptr // owned exclusively by the win32 service pump STA thread

	// Test hooks for verifying main-thread subclass marshaling on Windows.
	winRunOnMainThreadFn      = ggwd.RunOnMainThread
	winSetWindowSubclassFn    = callSetWindowSubclass
	winRemoveWindowSubclassFn = callRemoveWindowSubclass
	winEnsureBroadcastSubFn   = ensureTaskbarBroadcastSub
	winInitSubclassFn         = initTaskbarSubclass
	winRunOnServicePumpFn     = win32.RunOnServicePump
)

func callSetWindowSubclass(hwnd, cb, id, ref uintptr) bool {
	if procSetWindowSubclass.Find() != nil {
		return false
	}
	r, _, _ := procSetWindowSubclass.Call(hwnd, cb, id, ref)
	return r != 0
}

func callRemoveWindowSubclass(hwnd, cb, id uintptr) bool {
	if procRemoveWindowSubclass.Find() != nil {
		return false
	}
	r, _, _ := procRemoveWindowSubclass.Call(hwnd, cb, id)
	return r != 0
}

func initTaskbarSubclass() {
	winSubclassInitOnce.Do(func() {
		if p, err := windows.UTF16PtrFromString("TaskbarButtonCreated"); err == nil {
			m, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(p)))
			runtime.KeepAlive(p)
			wmTaskbarButtonCreated = uint32(m)
		}
		taskbarSubclassCB = windows.NewCallback(taskbarSubclassProc)
	})
}

func taskbarSubclassProc(hwnd, msg, wparam, lparam, subclassID, refData uintptr) uintptr {
	switch uint32(msg) {
	case wmNCDestroy:
		winTaskbarMu.Lock()
		delete(winSubclassed, hwnd)
		delete(winWindows, hwnd)
		winTaskbarMu.Unlock()
		if procRemoveWindowSubclass.Find() == nil {
			procRemoveWindowSubclass.Call(hwnd, taskbarSubclassCB, subclassID)
		}
	default:
		if wmTaskbarButtonCreated != 0 && uint32(msg) == wmTaskbarButtonCreated {
			go reapplyWindowOnPump(hwnd)
		}
	}
	r, _, _ := procDefSubclassProc.Call(hwnd, msg, wparam, lparam)
	return r
}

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
	if colorBmp == 0 {
		return 0
	}
	defer procDeleteObject.Call(colorBmp)
	if bits == nil {
		return 0
	}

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
	runtime.KeepAlive(maskBits)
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

	var u16 *uint16
	if p, err := windows.UTF16PtrFromString(label); err == nil {
		u16 = p
	}
	win32.ComCall(tbl, 18, hwnd, uintptr(hIcon), uintptr(unsafe.Pointer(u16)))
	runtime.KeepAlive(u16)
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

func reapplyWindowOnPump(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	win32.RunOnServicePump(func(uintptr) {
		winTaskbarMu.Lock()
		p, open := winWindows[hwnd]
		label := winBadge
		winTaskbarMu.Unlock()
		if !open {
			return
		}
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
		winTaskbarMu.Lock()
		curLabel := winBadge
		live := make([]uintptr, 0, len(winWindows))
		for h := range winWindows {
			live = append(live, h)
		}
		winTaskbarMu.Unlock()
		for _, hwnd := range live {
			applyBadgeOnPump(tbl, hwnd, curLabel)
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
	if _, open := winWindows[hwnd]; !open {
		winTaskbarMu.Unlock()
		return
	}
	winWindows[hwnd] = p
	winTaskbarMu.Unlock()

	win32.RunOnServicePump(func(uintptr) {
		winTaskbarMu.Lock()
		cur, open := winWindows[hwnd]
		winTaskbarMu.Unlock()
		if !open {
			return
		}
		tbl := ensureTaskbarListOnPump()
		if tbl == 0 {
			return
		}
		applyProgressOnPump(tbl, hwnd, cur)
	})
}

func windowOpened(hwnd uintptr, state ProgressState, value float64) {
	if hwnd == 0 {
		return
	}
	winEnsureBroadcastSubFn()
	winInitSubclassFn()

	p := winProgress{state: state, value: value}
	winTaskbarMu.Lock()
	winWindows[hwnd] = p
	label := winBadge
	alreadySub := winSubclassed[hwnd]
	winTaskbarMu.Unlock()

	// Marshal SetWindowSubclass onto the HWND-owning Win32 main thread so it
	// never races with WndProc / MasterSubclassProc on another thread.
	if !alreadySub && taskbarSubclassCB != 0 {
		winRunOnMainThreadFn(func() {
			winTaskbarMu.Lock()
			_, stillOpen := winWindows[hwnd]
			already := winSubclassed[hwnd]
			winTaskbarMu.Unlock()
			if !stillOpen || already {
				return
			}
			if !winSetWindowSubclassFn(hwnd, taskbarSubclassCB, taskbarSubclassID, 0) {
				return
			}
			winTaskbarMu.Lock()
			if _, stillOpen := winWindows[hwnd]; stillOpen {
				winSubclassed[hwnd] = true
				winTaskbarMu.Unlock()
				return
			}
			winTaskbarMu.Unlock()
			winRemoveWindowSubclassFn(hwnd, taskbarSubclassCB, taskbarSubclassID)
		})
	}

	winRunOnServicePumpFn(func(uintptr) {
		winTaskbarMu.Lock()
		cur, open := winWindows[hwnd]
		curLabel := winBadge
		winTaskbarMu.Unlock()
		if !open {
			return
		}
		tbl := ensureTaskbarListOnPump()
		if tbl == 0 {
			return
		}
		if curLabel != "" || label != "" {
			applyBadgeOnPump(tbl, hwnd, curLabel)
		}
		if cur.state != ProgressNone {
			applyProgressOnPump(tbl, hwnd, cur)
		}
	})
}

func windowClosed(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	winTaskbarMu.Lock()
	delete(winWindows, hwnd)
	wasSub := winSubclassed[hwnd]
	delete(winSubclassed, hwnd)
	winTaskbarMu.Unlock()

	if wasSub && taskbarSubclassCB != 0 {
		winRunOnMainThreadFn(func() {
			winRemoveWindowSubclassFn(hwnd, taskbarSubclassCB, taskbarSubclassID)
		})
	}
}
