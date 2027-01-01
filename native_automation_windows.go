//go:build windows

package ggui

import "github.com/ironpark/ggui/internal/platform/a11ybridge"

func init() {
	nativeUIABridge.Store(&nativeUIABridgeOps{
		register:    a11ybridge.RegisterNativeUIAProvider,
		update:      a11ybridge.UpdateNativeUIAClientState,
		updateFocus: a11ybridge.UpdateNativeUIAFocus,
		unregister: func(hwnd uintptr, id uint64) func() {
			cookie := a11ybridge.RemoveNativeUIAProvider(hwnd, id)
			if cookie == 0 {
				return nil
			}
			return func() { a11ybridge.RevokeNativeUIACookie(cookie) }
		},
	})
}
