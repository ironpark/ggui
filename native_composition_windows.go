package ggui

import "github.com/ironpark/ggui/internal/platform/win32"

func init() {
	retainCOM = func(object uintptr) { win32.ComCall(object, 1) }
	releaseCOM = win32.ComRelease
}
