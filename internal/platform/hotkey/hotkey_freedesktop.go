//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package hotkey

import (
	"os"
	"sync"

	"github.com/ironpark/ggui/internal/platform/x11"
)

var (
	x11MgrMu sync.Mutex
	x11Mgr   *x11Manager
)

func supported() bool {
	return x11DisplaySupported(os.Getenv)
}

func getX11Manager() (*x11Manager, error) {
	x11MgrMu.Lock()
	defer x11MgrMu.Unlock()
	if x11Mgr != nil {
		select {
		case <-x11Mgr.conn.Done():
			x11Mgr = nil
		default:
			return x11Mgr, nil
		}
	}
	conn, err := x11.Dial("")
	if err != nil {
		return nil, err
	}
	x11Mgr = newX11Manager(conn)
	return x11Mgr, nil
}

func register(spec Spec, fn func()) (Handle, error) {
	mgr, err := getX11Manager()
	if err != nil {
		return nil, err
	}
	return mgr.Register(spec, fn)
}
