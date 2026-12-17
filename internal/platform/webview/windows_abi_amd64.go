//go:build windows && amd64

package webview

import (
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ironpark/ggui/internal/platform/win32"
)

// On Windows x64, structs larger than 8 bytes (RECT = 16 bytes) are passed by
// hidden pointer in RDX.
func comCallPutBounds(controller uintptr, r win32Rect) uintptr {
	return win32.ComCall(controller, vtblControllerPutBounds, uintptr(unsafe.Pointer(&r)))
}

// On Windows x64, 8-byte structs (POINT) are packed into a single 64-bit register.
func comCallSendMouseInput(comp uintptr, kind, vkeys, mouseData uint32, pt win32Point) uintptr {
	packed := uintptr(uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32)
	return win32.ComCall(comp, vtblCompSendMouseInput, uintptr(kind), uintptr(vkeys), uintptr(mouseData), packed)
}

func comCallPointerPutPixelLocation(info uintptr, pt win32Point) uintptr {
	packed := uintptr(uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32)
	return win32.ComCall(info, vtblPointerInfoPutPixelLocation, packed)
}

// put_ZoomFactor takes a double in XMM1 on Windows x64; purego.RegisterFunc
// handles the floating-point calling convention natively without cgo.
func comCallPutZoomFactor(controller uintptr, factor float64) uintptr {
	fnAddr := win32.ComMethod(controller, vtblControllerPutZoomFactor)
	var fn func(uintptr, float64) uintptr
	purego.RegisterFunc(&fn, fnAddr)
	return fn(controller, factor)
}
