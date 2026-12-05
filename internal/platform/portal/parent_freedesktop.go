//go:build (linux && !android) || freebsd || netbsd

package portal

import (
	"fmt"

	"github.com/ironpark/ggwd/native"
)

// ParentWindow formats owner as an XDG Desktop Portal parent_window string.
// On X11 it returns "x11:<hex-xid>". Wayland callers export their parent handle
// directly via native.ExportWaylandHandle ("wayland:<handle>") and pass it
// through platform.NativeDialogsForPortalParent; ParentWindow returns "" on
// Wayland and unknown platforms.
func ParentWindow(owner uintptr) string {
	return parentWindowFor(native.CurrentPlatform(), owner)
}

func parentWindowFor(plat native.Platform, owner uintptr) string {
	if plat == native.PlatformX11 && owner != 0 {
		return fmt.Sprintf("x11:%x", uint64(owner))
	}
	return ""
}
