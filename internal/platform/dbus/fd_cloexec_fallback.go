//go:build unix && !js && !(linux || freebsd || openbsd || netbsd || dragonfly)

package dbus

const recvMsgFlags = 0
