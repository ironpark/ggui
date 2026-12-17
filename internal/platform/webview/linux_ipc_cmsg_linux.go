//go:build (linux || freebsd || openbsd || netbsd || dragonfly) && !js

package webview

import "golang.org/x/sys/unix"

const ipcRecvMsgFlags = unix.MSG_CMSG_CLOEXEC
