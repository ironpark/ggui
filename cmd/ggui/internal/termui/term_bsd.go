//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package termui

import "golang.org/x/sys/unix"

const ioctlReadTermios = unix.TIOCGETA
