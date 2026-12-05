//go:build unix && !js

package platform

import (
	"errors"

	"golang.org/x/sys/unix"
)

// openPathFD opens path read-only with close-on-exec and non-blocking flags
// for passing to XDG Desktop Portal OpenURI methods (OpenFile / OpenDirectory).
//
// Unlike O_PATH (which Snap rejects and Flatpak treats as writable for
// user-writable files, causing OpenURI to reject read-only requests),
// O_RDONLY|O_CLOEXEC|O_NONBLOCK works across host, Flatpak, Snap, and BSD
// portals for both regular files and directories without blocking on FIFOs.
func openPathFD(path string) (int, error) {
	for {
		fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		return fd, err
	}
}
