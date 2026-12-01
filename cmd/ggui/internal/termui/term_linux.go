//go:build linux

package termui

import "golang.org/x/sys/unix"

const ioctlReadTermios = unix.TCGETS
