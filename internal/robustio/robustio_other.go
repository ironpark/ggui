//go:build !windows

package robustio

import (
	"errors"
	"os"
	"runtime"
	"syscall"
)

// Elsewhere an open file is renamed over and removed like any other.
func transient(error) bool { return false }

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
