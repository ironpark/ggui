//go:build linux && !android

package platform

import "golang.org/x/sys/unix"

// openDirForPortalTrash opens a directory for org.freedesktop.portal.Trash.TrashFile
// on Linux using O_PATH|O_CLOEXEC (matching GLib gtrashportal.c).
//
// xdg-desktop-portal requires a writable fd for TrashFile; directories cannot
// be opened O_RDWR, and the portal treats O_PATH fds with access(W_OK)==0 as
// writable, while rejecting O_PATH|O_NOFOLLOW. Symlink swap protection is
// enforced immediately afterward by comparing Fstat(fd) dev/ino/mode against
// the earlier Lstat result.
func openDirForPortalTrash(abs string) (int, error) {
	return openNoFollow(abs, unix.O_PATH|unix.O_CLOEXEC)
}
