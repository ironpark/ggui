//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package platform

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

// userAutostartDir is the user's XDG autostart directory (or snapd's
// $SNAP_USER_DATA/.config/autostart inside a confined Snap).
func userAutostartDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return freedesktopAutostartDir(portal.InSnap(), os.Getenv, home), nil
}

func setOpenAtLogin(id string, enabled bool, args []string) error {
	// Only Flatpak uses org.freedesktop.portal.Background; upstream
	// xdg-desktop-portal does not support Snap autostart (snapd reads
	// $SNAP_USER_DATA/.config/autostart directly).
	if portal.InFlatpak() {
		var exe string
		if enabled && len(args) > 0 {
			var err error
			exe, err = loginExecutable()
			if err != nil {
				return err
			}
		}
		conn, err := dbus.DialSession(nil)
		if err != nil {
			return fmt.Errorf("platform: open at login: %w: %w", ErrUnsupported, err)
		}
		defer conn.Close()
		return setOpenAtLoginPortal(context.Background(), conn, "", enabled, exe, args)
	}

	dir, err := userAutostartDir()
	if err != nil {
		return err
	}
	var data []byte
	if enabled {
		exe, err := loginExecutable()
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
		data = autostartEntry(name, exe, args...)
	}
	return setLoginFile(autostartPath(dir, id), data, enabled)
}

func openAtLogin(id string) (bool, error) {
	if portal.InFlatpak() {
		// org.freedesktop.portal.Background provides no read-only query API
		// (calling RequestBackground may prompt the user), and reading
		// ~/.config/autostart inside a Flatpak sandbox only sees the
		// sandbox-private directory rather than the host autostart state.
		return false, fmt.Errorf("platform: open at login status cannot be queried inside a Flatpak sandbox: %w", ErrUnsupported)
	}
	dir, err := userAutostartDir()
	if err != nil {
		return false, err
	}
	return loginFileExists(autostartPath(dir, id))
}
