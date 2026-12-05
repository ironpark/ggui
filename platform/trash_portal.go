//go:build unix && !js

package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
	"golang.org/x/sys/unix"
)

const portalTrashSymlinkErrMsg = "platform: move to trash: symbolic links cannot be trashed via desktop portal"

var trashInSandbox = portal.InSandbox

// trashFilePortal opens abs without following symlinks, verifies its identity
// against info via Fstat to prevent TOCTOU swaps, and asks the host desktop's
// org.freedesktop.portal.Trash service to move it to the trash.
func trashFilePortal(abs string, info os.FileInfo) error {
	fd, err := openForPortalTrash(abs, info)
	if err != nil {
		return err
	}
	defer unix.Close(fd)

	conn, err := dbus.DialSession(nil)
	if err != nil {
		return fmt.Errorf("platform: move to trash: connect session bus: %w", err)
	}
	defer conn.Close()

	return trashFilePortalWithConn(context.Background(), conn, fd)
}

// trashPathPortalWithConn resolves path without following symlinks, rejects
// symbolic links, opens the target safely for the Trash portal, and invokes
// org.freedesktop.portal.Trash.TrashFile over conn.
func trashPathPortalWithConn(ctx context.Context, conn *dbus.Conn, path string) error {
	abs, info, err := resolveTrashPath(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s: %w", portalTrashSymlinkErrMsg, ErrUnsupported)
	}
	fd, err := openForPortalTrash(abs, info)
	if err != nil {
		return err
	}
	defer unix.Close(fd)

	return trashFilePortalWithConn(ctx, conn, fd)
}

// trashFilePortalWithConn invokes org.freedesktop.portal.Trash.TrashFile(h)
// over conn with the open file descriptor fd.
func trashFilePortalWithConn(ctx context.Context, conn *dbus.Conn, fd int) error {
	if conn == nil {
		return fmt.Errorf("platform: move to trash: %w", portal.ErrUnavailable)
	}
	rep, err := conn.CallWithFDs(
		ctx,
		portal.Dest,
		portal.Path,
		portal.TrashInterface,
		"TrashFile",
		"h",
		[]int{fd},
		dbus.UnixFD(0),
	)
	if err != nil {
		return fmt.Errorf("platform: move to trash: portal: %w", err)
	}
	defer rep.CloseFDs()

	if len(rep.Body) < 1 {
		return errors.New("platform: move to trash: empty portal reply")
	}
	result, ok := rep.Body[0].(uint32)
	if !ok {
		return fmt.Errorf("platform: move to trash: unexpected portal reply type %T", rep.Body[0])
	}
	switch result {
	case 1:
		return nil
	case 0:
		return errors.New("platform: move to trash: portal refused to trash file")
	default:
		return fmt.Errorf("platform: move to trash: unexpected portal result %d", result)
	}
}

// openForPortalTrash opens abs with portal-compatible writable flags and
// verifies that the opened descriptor still refers to the same inode and file
// type recorded in info (blocking parent-directory and symlink TOCTOU swaps).
//
// Directories on Linux use O_PATH|O_CLOEXEC (without O_NOFOLLOW, matching GLib
// gtrashportal.c so xdg-desktop-portal accepts them as writable); non-directory
// entries use O_RDWR|O_NOFOLLOW|O_CLOEXEC|O_NONBLOCK (preventing FIFO blocks
// and never falling back to O_RDONLY, which sandboxed portals reject).
func openForPortalTrash(abs string, info os.FileInfo) (int, error) {
	var (
		fd  int
		err error
	)
	if info.IsDir() {
		fd, err = openDirForPortalTrash(abs)
	} else {
		fd, err = openNoFollow(abs, unix.O_RDWR|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK)
	}
	if err != nil {
		return -1, wrapPortalOpenError(abs, err)
	}
	if err := verifyPortalTrashFD(fd, abs, info); err != nil {
		_ = unix.Close(fd)
		return -1, err
	}
	return fd, nil
}

func verifyPortalTrashFD(fd int, abs string, info os.FileInfo) error {
	orig, ok := info.Sys().(*syscall.Stat_t)
	if !ok || orig == nil {
		return errors.New("platform: move to trash: unable to verify opened descriptor identity")
	}
	if isSymlinkPath(abs) {
		return fmt.Errorf("%s: %w", portalTrashSymlinkErrMsg, ErrUnsupported)
	}
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return fmt.Errorf("platform: move to trash: fstat %q: %w", abs, err)
	}
	if uint64(st.Dev) != uint64(orig.Dev) || uint64(st.Ino) != uint64(orig.Ino) ||
		uint32(st.Mode)&unix.S_IFMT != uint32(orig.Mode)&unix.S_IFMT {
		if uint32(st.Mode)&unix.S_IFMT == unix.S_IFLNK || isSymlinkPath(abs) {
			return fmt.Errorf("%s: %w", portalTrashSymlinkErrMsg, ErrUnsupported)
		}
		return fmt.Errorf("platform: move to trash: path %q changed while opening", abs)
	}
	return nil
}

func openNoFollow(path string, flags int) (int, error) {
	for {
		fd, err := unix.Open(path, flags, 0)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		return fd, err
	}
}

func isSymlinkOpenError(err error) bool {
	// Linux/macOS/OpenBSD return ELOOP for O_NOFOLLOW on a symlink;
	// FreeBSD/DragonFly return EMLINK.
	return errors.Is(err, unix.ELOOP) || errors.Is(err, unix.EMLINK)
}

func wrapPortalOpenError(abs string, err error) error {
	if isSymlinkOpenError(err) || isSymlinkPath(abs) {
		return fmt.Errorf("%s: %w", portalTrashSymlinkErrMsg, ErrUnsupported)
	}
	return fmt.Errorf("platform: move to trash: open %q: %w", abs, err)
}

func isSymlinkPath(abs string) bool {
	fi, err := os.Lstat(abs)
	return err == nil && fi.Mode()&os.ModeSymlink != 0
}
