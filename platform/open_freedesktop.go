//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package platform

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

const openPortalDetachTimeout = 5 * time.Minute

func openPathFDCloser(path string) (int, func(), error) {
	fd, err := openPathFD(path)
	if err != nil {
		return -1, nil, err
	}
	return fd, func() { _ = unix.Close(fd) }, nil
}

func openURLFreedesktop(rawURL string) error {
	err := openURLPortal(rawURL)
	if err == nil {
		return nil
	}
	if !canFallbackOpenPortal(err) {
		return err
	}
	cmd := exec.Command("xdg-open", rawURL)
	if err := cmd.Start(); err != nil {
		return err
	}
	// The opener exits once it has handed the request on; reap it.
	go cmd.Wait()
	return nil
}

func openURLPortal(rawURL string) error {
	conn, err := dbus.DialSession(nil)
	if err != nil {
		return fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
	}

	req, err := startOpenURLPortalWithConn(context.Background(), conn, rawURL, openPathFDCloser)
	if err != nil {
		_ = conn.Close()
		return err
	}
	// Keep conn alive until the portal emits Request.Response (or a bounded
	// safety timeout) so interactive "Open With..." choosers are not torn down
	// when the caller's unique bus name disappears.
	go func() {
		defer conn.Close()
		waitCtx, cancel := context.WithTimeout(context.Background(), openPortalDetachTimeout)
		defer cancel()
		_, _, _ = req.WaitDetached(waitCtx)
	}()
	return nil
}

func revealFreedesktop(abs string) error {
	dir := filepath.Dir(abs)
	go func() {
		if err := revealPortal(abs); err != nil && canFallbackOpenPortal(err) {
			_ = OpenURL(dir)
		}
	}()
	return nil
}

func revealPortal(abs string) error {
	conn, err := dbus.DialSession(nil)
	if err != nil {
		return fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
	}
	defer conn.Close()

	return revealPortalWithConn(context.Background(), conn, abs, openPathFDCloser)
}
