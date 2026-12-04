//go:build (darwin && !ios) || freebsd || netbsd || openbsd || dragonfly

package platform

import "golang.org/x/sys/unix"

func isFdTTY(fd int) bool {
	_, err := unix.IoctlGetTermios(fd, unix.TIOCGETA)
	return err == nil
}
