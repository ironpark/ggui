//go:build unix

package webview

import (
	"errors"
	"syscall"
)

// osProcessAlive reports whether pid refers to a currently running Unix process.
func osProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	if err == nil || errors.Is(err, syscall.EPERM) {
		return true
	}
	return !errors.Is(err, syscall.ESRCH)
}
