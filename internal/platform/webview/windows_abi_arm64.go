//go:build windows && arm64

package webview

import (
	"github.com/ebitengine/purego"
	"github.com/ironpark/ggui/internal/platform/win32"
)

// On Windows ARM64 (AAPCS64), composite types <= 16 bytes (RECT = 4 int32s)
// are passed in two 64-bit integer registers (x1, x2).
func comCallPutBounds(controller uintptr, r win32Rect) uintptr {
	lo := uintptr(uint64(uint32(r.Left)) | uint64(uint32(r.Top))<<32)
	hi := uintptr(uint64(uint32(r.Right)) | uint64(uint32(r.Bottom))<<32)
	return win32.ComCall(controller, vtblControllerPutBounds, lo, hi)
}

// On Windows ARM64, 8-byte structs (POINT) are packed into a single 64-bit register.
func comCallSendMouseInput(comp uintptr, kind, vkeys, mouseData uint32, pt win32Point) uintptr {
	packed := uintptr(uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32)
	return win32.ComCall(comp, vtblCompSendMouseInput, uintptr(kind), uintptr(vkeys), uintptr(mouseData), packed)
}

func comCallPointerPutPixelLocation(info uintptr, pt win32Point) uintptr {
	packed := uintptr(uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32)
	return win32.ComCall(info, vtblPointerInfoPutPixelLocation, packed)
}

// put_ZoomFactor takes a double in D0 on Windows ARM64; purego.RegisterFunc
// handles the floating-point calling convention natively without cgo.
func comCallPutZoomFactor(controller uintptr, factor float64) uintptr {
	fnAddr := win32.ComMethod(controller, vtblControllerPutZoomFactor)
	var fn func(uintptr, float64) uintptr
	purego.RegisterFunc(&fn, fnAddr)
	return fn(controller, factor)
}
