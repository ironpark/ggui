//go:build windows && 386

package webview

import (
	"math"

	"github.com/ironpark/ggui/internal/platform/win32"
)

// On Windows x86 (32-bit stdcall), RECT is pushed as 4 32-bit stack arguments.
func comCallPutBounds(controller uintptr, r win32Rect) uintptr {
	return win32.ComCall(controller, vtblControllerPutBounds,
		uintptr(uint32(r.Left)), uintptr(uint32(r.Top)),
		uintptr(uint32(r.Right)), uintptr(uint32(r.Bottom)),
	)
}

func comCallSendMouseInput(comp uintptr, kind, vkeys, mouseData uint32, pt win32Point) uintptr {
	return win32.ComCall(comp, vtblCompSendMouseInput,
		uintptr(kind), uintptr(vkeys), uintptr(mouseData),
		uintptr(uint32(pt.X)), uintptr(uint32(pt.Y)),
	)
}

func comCallPointerPutPixelLocation(info uintptr, pt win32Point) uintptr {
	return win32.ComCall(info, vtblPointerInfoPutPixelLocation, uintptr(uint32(pt.X)), uintptr(uint32(pt.Y)))
}

func comCallPutZoomFactor(controller uintptr, factor float64) uintptr {
	bits := math.Float64bits(factor)
	return win32.ComCall(controller, vtblControllerPutZoomFactor, uintptr(uint32(bits)), uintptr(uint32(bits>>32)))
}
