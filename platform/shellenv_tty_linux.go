//go:build linux && !android

package platform

import "golang.org/x/sys/unix"

func isFdTTY(fd int) bool {
	_, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	return err == nil
}
