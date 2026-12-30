package ggui

import "github.com/ironpark/ggui/internal/platform/win32"

func init() {
	retainCOM = func(object uintptr) {
		if object != 0 {
			win32.ComCall(object, 1)
		}
	}
	releaseCOM = win32.ComRelease
}
