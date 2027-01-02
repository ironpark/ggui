//go:build windows

package ggui

import "github.com/ironpark/ggui/internal/platform/a11ybridge"

func init() {
	nativeUIABridge.Store(&nativeUIABridgeOps{
		register:    a11ybridge.RegisterNativeUIACookie,
		revoke:      a11ybridge.RevokeNativeUIACookie,
		publish:     a11ybridge.PublishNativeUIACookie,
		update:      a11ybridge.UpdateNativeUIAClientState,
		updateFocus: a11ybridge.UpdateNativeUIAFocus,
		unregister:  a11ybridge.RemoveNativeUIAProvider,
	})
}
