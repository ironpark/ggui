//go:build unix && !js

package dbus

import (
	"errors"
	"fmt"
	"io"
	"net"

	"golang.org/x/sys/unix"
)

const (
	unixMaxOOBFDs = 64
)

func canNegotiateUnixFD(c net.Conn) bool {
	_, ok := c.(*net.UnixConn)
	return ok
}

func closeFDs(fds []int) {
	for _, fd := range fds {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
	}
}

func writeMessage(c net.Conn, data []byte, fds []int) error {
	if len(fds) == 0 {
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
	uc, ok := c.(*net.UnixConn)
	if !ok {
		return ErrUnixFDUnsupported
	}
	oob := unix.UnixRights(fds...)
	n, _, err := uc.WriteMsgUnix(data, oob, nil)
	if err != nil {
		return err
	}
	if n == 0 {
		return io.ErrShortWrite
	}
	for n < len(data) {
		m, err := uc.Write(data[n:])
		if err != nil {
			return err
		}
		if m == 0 {
			return io.ErrShortWrite
		}
		n += m
	}
	return nil
}

// unixReader reads D-Bus messages directly from a *net.UnixConn using Recvmsg
// without read-ahead buffering across message boundaries, so SCM_RIGHTS file
// descriptors stay strictly aligned to the frame they arrived with.
type unixReader struct {
	uc  *net.UnixConn
	fds []int
	oob []byte
}

func newUnixReader(c net.Conn) msgReader {
	uc, ok := c.(*net.UnixConn)
	if !ok {
		return nil
	}
	return &unixReader{
		uc:  uc,
		oob: make([]byte, unix.CmsgSpace(4*unixMaxOOBFDs)),
	}
}

func (r *unixReader) close() {
	if len(r.fds) > 0 {
		closeFDs(r.fds)
		r.fds = nil
	}
}

func (r *unixReader) collectFDs(oob []byte) error {
	if len(oob) == 0 {
		return nil
	}
	scms, err := unix.ParseSocketControlMessage(oob)
	if err != nil {
		return err
	}
	for _, scm := range scms {
		fds, err := unix.ParseUnixRights(&scm)
		if err != nil {
			continue
		}
		for _, fd := range fds {
			if recvMsgFlags == 0 {
				unix.CloseOnExec(fd)
			}
			r.fds = append(r.fds, fd)
		}
	}
	return nil
}

func (r *unixReader) recvChunk(dst []byte) (n, oobn int, err error) {
	rc, err := r.uc.SyscallConn()
	if err != nil {
		return 0, 0, err
	}
	var recvErr error
	var flags int
	err = rc.Read(func(fd uintptr) bool {
		for {
			n, oobn, flags, _, recvErr = unix.Recvmsg(int(fd), dst, r.oob, recvMsgFlags)
			if recvErr == unix.EINTR {
				continue
			}
			if recvErr == unix.EAGAIN || recvErr == unix.EWOULDBLOCK {
				return false
			}
			return true
		}
	})
	if err != nil {
		return 0, 0, err
	}
	if recvErr != nil {
		return 0, 0, recvErr
	}
	if flags&unix.MSG_CTRUNC != 0 {
		_ = r.collectFDs(r.oob[:oobn])
		r.close()
		return 0, 0, errors.New("dbus: unix control message truncated")
	}
	return n, oobn, nil
}

func (r *unixReader) readExact(dst []byte, allowEOF bool) error {
	off := 0
	for off < len(dst) {
		n, oobn, err := r.recvChunk(dst[off:])
		if oobn > 0 {
			if cerr := r.collectFDs(r.oob[:oobn]); cerr != nil {
				r.close()
				return cerr
			}
		}
		if n > 0 {
			off += n
		}
		if err != nil {
			r.close()
			return err
		}
		if n == 0 && oobn == 0 {
			r.close()
			if off == 0 && allowEOF {
				return io.EOF
			}
			return io.ErrUnexpectedEOF
		}
	}
	return nil
}

func (r *unixReader) ReadMessage() (*Message, error) {
	var fixed [16]byte
	if err := r.readExact(fixed[:], true); err != nil {
		return nil, err
	}
	order, err := byteOrder(fixed[0])
	if err != nil {
		r.close()
		return nil, err
	}
	bodyLen := order.Uint32(fixed[4:])
	fieldsLen := order.Uint32(fixed[12:])
	if fieldsLen > maxArray || bodyLen > maxMessage {
		r.close()
		return nil, errors.New("dbus: message too long")
	}
	headerLen := 16 + int(fieldsLen)
	padded := (headerLen + 7) &^ 7
	total := padded + int(bodyLen)
	if total > maxMessage {
		r.close()
		return nil, errors.New("dbus: message too long")
	}
	buf := make([]byte, total)
	copy(buf, fixed[:])
	if err := r.readExact(buf[16:], false); err != nil {
		return nil, err
	}
	m := &Message{Type: fixed[1], Flags: fixed[2], Serial: order.Uint32(fixed[8:])}
	if err := m.readHeader(buf[:headerLen], order); err != nil {
		r.close()
		return nil, err
	}
	if uint64(len(r.fds)) != uint64(m.unixFDs) {
		got := len(r.fds)
		r.close()
		return nil, fmt.Errorf("dbus: message declares %d unix FDs but received %d", m.unixFDs, got)
	}
	if m.unixFDs > 0 {
		m.FDs = r.fds
		r.fds = nil
	}
	if err := m.readBody(buf[padded:], order); err != nil {
		m.CloseFDs()
		return nil, err
	}
	return m, nil
}
