//go:build !unix || js

package dbus

import (
	"io"
	"net"
)

func canNegotiateUnixFD(net.Conn) bool { return false }

func closeFDs([]int) {}

func newUnixReader(net.Conn) msgReader { return nil }

func writeMessage(c net.Conn, data []byte, fds []int) error {
	if len(fds) > 0 {
		return ErrUnixFDUnsupported
	}
	for len(data) > 0 {
		n, err := c.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}
