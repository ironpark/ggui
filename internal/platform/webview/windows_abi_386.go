//go:build windows && 386

package webview

import (
	"math"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
)

// On Windows x86 (32-bit stdcall), RECT is pushed as 4 32-bit stack arguments.
func comCallRectArg(obj uintptr, vtblSlot int, r win32Rect) uintptr {
	return win32.ComCall(obj, vtblSlot,
		uintptr(uint32(r.Left)), uintptr(uint32(r.Top)),
		uintptr(uint32(r.Right)), uintptr(uint32(r.Bottom)),
	)
}

func comCallPointArg(obj uintptr, vtblSlot int, pt win32Point) uintptr {
	return win32.ComCall(obj, vtblSlot, uintptr(uint32(pt.X)), uintptr(uint32(pt.Y)))
}

func comCallPutBounds(controller uintptr, r win32Rect) uintptr {
	return comCallRectArg(controller, vtblControllerPutBounds, r)
}

func comCallSendMouseInput(comp uintptr, kind, vkeys, mouseData uint32, pt win32Point) uintptr {
	return win32.ComCall(comp, vtblCompSendMouseInput,
		uintptr(kind), uintptr(vkeys), uintptr(mouseData),
		uintptr(uint32(pt.X)), uintptr(uint32(pt.Y)),
	)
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

func comCallPutZoomFactor(controller uintptr, factor float64) uintptr {
	bits := math.Float64bits(factor)
	return win32.ComCall(controller, vtblControllerPutZoomFactor, uintptr(uint32(bits)), uintptr(uint32(bits>>32)))
}

// On Windows x86, LARGE_INTEGER (64-bit) is pushed as two 32-bit stack words (lo, hi).
func comCallStreamSeek(stream uintptr, offset int64, origin uint32, newPos *uint64) uintptr {
	u := uint64(offset)
	return win32.ComCall(stream, vtblStreamSeek,
		uintptr(uint32(u)), uintptr(uint32(u>>32)),
		uintptr(origin), uintptr(unsafe.Pointer(newPos)),
	)
}

// On Windows x86, EventRegistrationToken (64-bit struct by value) is pushed as (lo, hi).
func comCallRemoveEventHandler(obj uintptr, vtblSlot int, token int64) uintptr {
	u := uint64(token)
	return win32.ComCall(obj, vtblSlot, uintptr(uint32(u)), uintptr(uint32(u>>32)))
}
