//go:build windows && arm64

package webview

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ironpark/ggui/internal/platform/win32"
)

var zoomFactorFnCache sync.Map // uintptr -> func(uintptr, float64) uintptr

// On Windows ARM64 (AAPCS64), composite types <= 16 bytes (RECT = 4 int32s)
// are passed in two 64-bit integer registers (x1, x2).
func comCallRectArg(obj uintptr, vtblSlot int, r win32Rect) uintptr {
	lo := uintptr(uint64(uint32(r.Left)) | uint64(uint32(r.Top))<<32)
	hi := uintptr(uint64(uint32(r.Right)) | uint64(uint32(r.Bottom))<<32)
	return win32.ComCall(obj, vtblSlot, lo, hi)
}

// On Windows ARM64, 8-byte structs (POINT) are packed into a single 64-bit register.
func comCallPointArg(obj uintptr, vtblSlot int, pt win32Point) uintptr {
	packed := uintptr(uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32)
	return win32.ComCall(obj, vtblSlot, packed)
}

func comCallPutBounds(controller uintptr, r win32Rect) uintptr {
	return comCallRectArg(controller, vtblControllerPutBounds, r)
}

func comCallSendMouseInput(comp uintptr, kind, vkeys, mouseData uint32, pt win32Point) uintptr {
	packed := uintptr(uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32)
	return win32.ComCall(comp, vtblCompSendMouseInput, uintptr(kind), uintptr(vkeys), uintptr(mouseData), packed)
}

func comCallPointerPutPixelLocation(info uintptr, pt win32Point) uintptr {
	return comCallPointArg(info, vtblPointerInfoPutPixelLocation, pt)
}

func comCallPointerPutHimetricLocation(info uintptr, pt win32Point) uintptr {
	return comCallPointArg(info, vtblPointerInfoPutHimetricLocation, pt)
}

func comCallPointerPutDeviceRect(info uintptr, r win32Rect) uintptr {
	return comCallRectArg(info, vtblPointerInfoPutPointerDeviceRect, r)
}

func comCallPointerPutDisplayRect(info uintptr, r win32Rect) uintptr {
	return comCallRectArg(info, vtblPointerInfoPutDisplayRect, r)
}

// put_ZoomFactor takes a double in D0 on Windows ARM64; purego.RegisterFunc
// handles the floating-point calling convention natively without cgo.
func comCallPutZoomFactor(controller uintptr, factor float64) uintptr {
	fnAddr := win32.ComMethod(controller, vtblControllerPutZoomFactor)
	if cached, ok := zoomFactorFnCache.Load(fnAddr); ok {
		return cached.(func(uintptr, float64) uintptr)(controller, factor)
	}
	var fn func(uintptr, float64) uintptr
	purego.RegisterFunc(&fn, fnAddr)
	zoomFactorFnCache.Store(fnAddr, fn)
	return fn(controller, factor)
}

func comCallStreamSeek(stream uintptr, offset int64, origin uint32, newPos *uint64) uintptr {
	return win32.ComCall(stream, vtblStreamSeek, uintptr(offset), uintptr(origin), uintptr(unsafe.Pointer(newPos)))
}

func comCallRemoveEventHandler(obj uintptr, vtblSlot int, token int64) uintptr {
	return win32.ComCall(obj, vtblSlot, uintptr(token))
}
