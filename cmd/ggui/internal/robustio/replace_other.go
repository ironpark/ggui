//go:build !windows

package robustio

import (
	"errors"
	"os"
	"runtime"
	"syscall"
)

// syncDir flushes directory entry changes in dir so renames and newly created
// directories survive power loss on POSIX filesystems.
func syncDir(dir string) error {
	if runtime.GOOS == "js" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	syncErr := d.Sync()
	closeErr := d.Close()
	if syncErr != nil {
		if errors.Is(syncErr, syscall.EINVAL) || errors.Is(syncErr, errors.ErrUnsupported) {
			return closeErr
		}
		return errors.Join(syncErr, closeErr)
	}
	return closeErr
}

// Elsewhere an executing binary can be unlinked or renamed over directly.
func renameMoveAside(oldpath, newpath string) error {
	return Rename(oldpath, newpath)
}
