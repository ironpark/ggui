//go:build (linux && !android) || freebsd || netbsd

package portal

import (
	"fmt"

	"github.com/ironpark/ggwd/native"
)

// ParentWindow formats owner as an XDG Desktop Portal parent_window string.
// On X11 it returns "x11:<hex-xid>"; on Wayland (until xdg-foreign export is
// exposed by ggwd) and unknown platforms it returns "".
func ParentWindow(owner uintptr) string {
	return parentWindowFor(native.CurrentPlatform(), owner)
}

func parentWindowFor(plat native.Platform, owner uintptr) string {
	if plat == native.PlatformX11 && owner != 0 {
		return fmt.Sprintf("x11:%x", uint64(owner))
	}
	return ""
}
