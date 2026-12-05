//go:build (linux || freebsd || openbsd || netbsd || dragonfly) && !js

package dbus

import "golang.org/x/sys/unix"

const recvMsgFlags = unix.MSG_CMSG_CLOEXEC
