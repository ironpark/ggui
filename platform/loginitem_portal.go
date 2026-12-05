package platform

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

// setOpenAtLoginPortal asks org.freedesktop.portal.Background.RequestBackground
// to enable or disable autostart for a Flatpak desktop application.
//
// When enabled is true and len(args) > 0, commandline is set to [exe, args...];
// when len(args) == 0, commandline is omitted so Flatpak launches the app's
// default command ("flatpak run <app-id>"). Because xdg-desktop-portal >= 1.20
// joins commandline tokens with plain spaces without shell/Desktop-Entry
// quoting while <= 1.18 quotes them, arguments containing whitespace, quotes,
// backslashes, control characters, $, or % cannot be preserved reliably across
// portal versions and are rejected with ErrUnsupported.
func setOpenAtLoginPortal(ctx context.Context, conn *dbus.Conn, parentWindow string, enabled bool, exe string, args []string) error {
	if conn == nil {
		return fmt.Errorf("platform: open at login: %w", ErrUnsupported)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var cmdline []string
	if enabled && len(args) > 0 {
		if exe == "" || strings.HasPrefix(exe, "-") || hasUnsupportedPortalCmdChar(exe) {
			return fmt.Errorf("platform: open at login: executable %q unsupported by desktop portal commandline: %w", exe, ErrUnsupported)
		}
		cmdline = make([]string, 0, 1+len(args))
		cmdline = append(cmdline, exe)
		for _, arg := range args {
			if arg == "" || hasUnsupportedPortalCmdChar(arg) {
				return fmt.Errorf("platform: open at login: argument %q contains characters unsupported by desktop portal commandline: %w", arg, ErrUnsupported)
			}
			cmdline = append(cmdline, arg)
		}
	}

	code, results, err := portal.CallRequest(ctx, conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := []dbus.DictEntry{
			{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}},
			{Key: "autostart", Val: dbus.Variant{Sig: "b", Val: enabled}},
		}
		if len(cmdline) > 0 {
			opts = append(opts, dbus.DictEntry{
				Key: "commandline",
				Val: dbus.Variant{Sig: "as", Val: cmdline},
			})
		}
		return conn.Call(callCtx, portal.Dest, portal.Path, portal.BackgroundInterface, "RequestBackground", "sa{sv}", parentWindow, opts)
	})
	if err != nil {
		if portal.IsUnavailable(err) {
			return fmt.Errorf("platform: open at login: %w: %w", ErrUnsupported, err)
		}
		return err
	}

	switch code {
	case portal.ResponseSuccess:
		autostart, ok := results["autostart"].Val.(bool)
		if !ok {
			return errors.New("platform: open at login: desktop portal response missing autostart status")
		}
		if enabled && !autostart {
			return errors.New("platform: open at login: desktop portal denied autostart")
		}
		if !enabled && autostart {
			return errors.New("platform: open at login: desktop portal did not disable autostart")
		}
		return nil
	case portal.ResponseCancelled:
		return ErrCanceled
	default:
		return fmt.Errorf("platform: open at login: background portal ended with response %d", code)
	}
}

func hasUnsupportedPortalCmdChar(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || unicode.IsSpace(r) {
			return true
		}
		switch r {
		case '"', '\'', '\\', '`', '$', '%':
			return true
		}
	}
	return false
}

// freedesktopAutostartDir resolves the autostart directory for Linux/BSD
// non-Flatpak apps: inside a confined Snap it uses $SNAP_USER_DATA/.config/autostart
// (which snapd's userd autostart watcher reads) when SNAP_USER_DATA is absolute,
// and otherwise uses the standard XDG autostart directory.
func freedesktopAutostartDir(inSnap bool, getenv func(string) string, home string) string {
	if inSnap {
		if snapUserData := getenv("SNAP_USER_DATA"); filepathIsAbsUnix(snapUserData) {
			return snapUserData + "/.config/autostart"
		}
	}
	return autostartDir(getenv, home)
}

func filepathIsAbsUnix(p string) bool {
	return strings.HasPrefix(p, "/")
}
