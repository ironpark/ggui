//go:build windows

package filedrag

import (
	"image"
	"image/draw"
	"runtime"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/platerr"
	"github.com/ironpark/ggui/internal/platform/win32"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
	"golang.org/x/sys/windows"
)

const (
	smSwapButton    = 23
	vkLButton       = 0x01
	vkRButton       = 0x02
	cfHDrop         = 15
	dvAspectContent = 1
	tymedHGlobal    = 1
	gmemMoveable    = 0x0002
	clsctxInproc    = 1

	dropEffectCopy  = 1
	dragDropSDrop   = 0x00040100
	dragDropSCancel = 0x00040101

	biRGB        = 0
	dibRGBColors = 0
	clrNone      = 0xFFFFFFFF
)

var (
	dllGdi32 = windows.NewLazySystemDLL("gdi32.dll")

	procGetSystemMetrics = win32.User32.NewProc("GetSystemMetrics")
	procGetAsyncKeyState = win32.User32.NewProc("GetAsyncKeyState")

	procOleInitialize   = win32.Ole32.NewProc("OleInitialize")
	procOleUninitialize = win32.Ole32.NewProc("OleUninitialize")

	procSHParseDisplayName                = win32.Shell32.NewProc("SHParseDisplayName")
	procSHCreateShellItemArrayFromIDLists = win32.Shell32.NewProc("SHCreateShellItemArrayFromIDLists")
	procSHCreateDataObject                = win32.Shell32.NewProc("SHCreateDataObject")
	procSHDoDragDrop                      = win32.Shell32.NewProc("SHDoDragDrop")

	procCreateDIBSection = dllGdi32.NewProc("CreateDIBSection")
	procDeleteObject     = dllGdi32.NewProc("DeleteObject")

	bhidDataObject       = win32.MustGUID("{B8C0BD9F-ED24-455C-83E6-D5390C4FE8C4}")
	iidIDataObject       = win32.MustGUID("{0000010E-0000-0000-C000-000000000046}")
	clsidDragDropHelper  = win32.MustGUID("{4657278A-411B-11D2-839A-00C04FD918D0}")
	iidIDragSourceHelper = win32.MustGUID("{DE5BF786-477A-11D2-839D-00C04FD918D0}")
)

type formatEtc struct {
	cfFormat uint16
	ptd      uintptr
	dwAspect uint32
	lindex   int32
	tymed    uint32
}

type stgMedium struct {
	tymed          uint32
	data           uintptr
	pUnkForRelease uintptr
}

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

type shDragImage struct {
	cx, cy        int32
	offX, offY    int32
	hbmpDragImage uintptr
	crColorKey    uint32
}

func primaryButtonDown() bool {
	vk := uintptr(vkLButton)
	if swapped, _, _ := procGetSystemMetrics.Call(smSwapButton); swapped != 0 {
		vk = vkRButton
	}
	state, _, _ := procGetAsyncKeyState.Call(vk)
	return state&0x8000 != 0
}

func startPlatform(nw *ggwd.Window, paths []string, icon image.Image, onEnd func(dropped bool)) error {
	if nw == nil {
		return platerr.ErrNotRunning
	}
	if !primaryButtonDown() {
		return ErrNoDragGesture
	}
	hwnd := native.Handle(nw)
	if hwnd == 0 {
		return platerr.ErrNotRunning
	}
	native.CancelMousePress(nw)

	// Run SHDoDragDrop asynchronously off the current frame call, dispatched onto
	// the window's OLE STA main thread so StartFileDrag returns immediately
	// before SHDoDragDrop's modal loop begins.
	go func() {
		ran := false
		dropped := false
		ggwd.RunOnMainThread(func() {
			ran = true
			dropped = runWindowsFileDrag(hwnd, paths, icon)
		})
		if !ran {
			dropped = false
		}
		if onEnd != nil {
			onEnd(dropped)
		}
	}()
	return nil
}

func runWindowsFileDrag(hwnd uintptr, paths []string, icon image.Image) bool {
	hr, _, _ := procOleInitialize.Call(0)
	if uint32(hr) == win32.SOK || uint32(hr) == win32.SFalse {
		defer procOleUninitialize.Call()
	} else if win32.HResultFailed(hr) {
		return false
	}

	dataObj := buildShellDataObject(paths)
	if dataObj == 0 {
		dataObj = buildFallbackDataObject(paths)
	}
	if dataObj == 0 {
		return false
	}
	defer win32.ComRelease(dataObj)

	if icon != nil {
		applyDragImage(dataObj, icon)
	}

	var effect uint32
	hr, _, _ = procSHDoDragDrop.Call(
		hwnd,
		dataObj,
		0, // default IDropSource provided by SHDoDragDrop
		dropEffectCopy,
		uintptr(unsafe.Pointer(&effect)),
	)
	if uint32(hr) == dragDropSCancel {
		return false
	}
	return uint32(hr) == dragDropSDrop && (effect&dropEffectCopy != 0)
}

func buildShellDataObject(paths []string) uintptr {
	if len(paths) == 0 {
		return 0
	}
	pidls := make([]uintptr, 0, len(paths))
	defer func() {
		for _, pidl := range pidls {
			if pidl != 0 {
				win32.CoTaskMemFree.Call(pidl)
			}
		}
	}()
	for _, p := range paths {
		u16, err := windows.UTF16PtrFromString(p)
		if err != nil {
			return 0
		}
		var pidl uintptr
		hr, _, _ := procSHParseDisplayName.Call(
			uintptr(unsafe.Pointer(u16)),
			0,
			uintptr(unsafe.Pointer(&pidl)),
			0,
			0,
		)
		runtime.KeepAlive(u16)
		if win32.HResultFailed(hr) || pidl == 0 {
			return 0
		}
		pidls = append(pidls, pidl)
	}

	var psia uintptr
	hr, _, _ := procSHCreateShellItemArrayFromIDLists.Call(
		uintptr(len(pidls)),
		uintptr(unsafe.Pointer(&pidls[0])),
		uintptr(unsafe.Pointer(&psia)),
	)
	runtime.KeepAlive(pidls)
	if win32.HResultFailed(hr) || psia == 0 {
		return 0
	}
	defer win32.ComRelease(psia)

	var dataObj uintptr
	// IShellItemArray::BindToHandler is vtable slot 3.
	hr = win32.ComCall(
		psia,
		3,
		0,
		uintptr(unsafe.Pointer(&bhidDataObject)),
		uintptr(unsafe.Pointer(&iidIDataObject)),
		uintptr(unsafe.Pointer(&dataObj)),
	)
	if win32.HResultFailed(hr) || dataObj == 0 {
		return 0
	}
	return dataObj
}

func buildFallbackDataObject(paths []string) uintptr {
	var dataObj uintptr
	hr, _, _ := procSHCreateDataObject.Call(
		0,
		0,
		0,
		0,
		uintptr(unsafe.Pointer(&iidIDataObject)),
		uintptr(unsafe.Pointer(&dataObj)),
	)
	if win32.HResultFailed(hr) || dataObj == 0 {
		return 0
	}

	payload := encodeDropFiles(paths)
	hMem, _, _ := win32.GlobalAlloc.Call(gmemMoveable, uintptr(len(payload)))
	if hMem == 0 {
		win32.ComRelease(dataObj)
		return 0
	}
	ptr, _, _ := win32.GlobalLock.Call(hMem)
	if ptr == 0 {
		win32.GlobalFree.Call(hMem)
		win32.ComRelease(dataObj)
		return 0
	}
	dst := unsafe.Slice((*byte)(win32.Ptr(ptr)), len(payload))
	copy(dst, payload)
	win32.GlobalUnlock.Call(hMem)

	fe := formatEtc{
		cfFormat: cfHDrop,
		dwAspect: dvAspectContent,
		lindex:   -1,
		tymed:    tymedHGlobal,
	}
	med := stgMedium{
		tymed: tymedHGlobal,
		data:  hMem,
	}
	// IDataObject::SetData is vtable slot 7; fRelease=1 transfers hMem ownership on success.
	hr = win32.ComCall(
		dataObj,
		7,
		uintptr(unsafe.Pointer(&fe)),
		uintptr(unsafe.Pointer(&med)),
		1,
	)
	if win32.HResultFailed(hr) {
		win32.GlobalFree.Call(hMem)
		win32.ComRelease(dataObj)
		return 0
	}
	return dataObj
}

func applyDragImage(dataObj uintptr, icon image.Image) {
	b := icon.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return
	}

	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), icon, b.Min, draw.Src)

	hdr := bitmapInfoHeader{
		width:       int32(w),
		height:      -int32(h), // top-down DIB
		planes:      1,
		bitCount:    32,
		compression: biRGB,
	}
	hdr.size = uint32(unsafe.Sizeof(hdr))

	var bits unsafe.Pointer
	hbmp, _, _ := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&hdr)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if hbmp == 0 {
		return
	}
	if bits == nil {
		procDeleteObject.Call(hbmp)
		return
	}

	// image.RGBA is already premultiplied RGBA; convert to premultiplied BGRA.
	px := unsafe.Slice((*byte)(bits), w*h*4)
	for i := 0; i < len(px); i += 4 {
		px[i] = rgba.Pix[i+2]
		px[i+1] = rgba.Pix[i+1]
		px[i+2] = rgba.Pix[i]
		px[i+3] = rgba.Pix[i+3]
	}

	var helper uintptr
	hr, _, _ := win32.ProcCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidDragDropHelper)),
		0,
		clsctxInproc,
		uintptr(unsafe.Pointer(&iidIDragSourceHelper)),
		uintptr(unsafe.Pointer(&helper)),
	)
	if win32.HResultFailed(hr) || helper == 0 {
		procDeleteObject.Call(hbmp)
		return
	}
	defer win32.ComRelease(helper)

	di := shDragImage{
		cx:            int32(w),
		cy:            int32(h),
		offX:          int32(w / 2),
		offY:          int32(h / 2),
		hbmpDragImage: hbmp,
		crColorKey:    clrNone,
	}
	// IDragSourceHelper::InitializeFromBitmap is vtable slot 3.
	// On success, the helper takes ownership of hbmp; free only on error.
	hr = win32.ComCall(helper, 3, uintptr(unsafe.Pointer(&di)), dataObj)
	if win32.HResultFailed(hr) {
		procDeleteObject.Call(hbmp)
	}
}
