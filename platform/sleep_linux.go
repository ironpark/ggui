//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package platform

import (
	"fmt"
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
	conn, err := dbus.DialSession(nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	release, err := preventSleepDBus(conn, kind, sleepAppName(), reason)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return func() {
		release()
		_ = conn.Close()
	}, nil
}
