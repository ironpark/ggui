//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package platform

import (
	"os"
	"path/filepath"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

func sleepAppName() string {
	if len(os.Args) > 0 {
		if base := filepath.Base(os.Args[0]); base != "" && base != "." && base != string(filepath.Separator) {
			return base
		}
	}
	return "ggui"
}

func preventSleep(kind SleepKind, reason string) (func(), error) {
	return preventSleepDBusManaged(func() (*dbus.Conn, error) {
		return dbus.DialSession(nil)
	}, kind, sleepAppName(), reason)
}
