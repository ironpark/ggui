//go:build unix && !js

package webview

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"sync"
	"sync/atomic"

	"golang.org/x/sys/unix"
)

// ipcConn is a framed Unix domain socketpair connection supporting atomic
// SCM_RIGHTS file descriptor passing without read-ahead across frame boundaries.
type ipcConn struct {
	uc     *net.UnixConn
	closed atomic.Bool

	sendMu sync.Mutex

	recvMu     sync.Mutex
	oob        []byte
	pendingFDs []int
}

// newUnixSocketPair creates a private AF_UNIX SOCK_STREAM socketpair with
// CLOEXEC set on both ends. The parent receives an *ipcConn; childFile is
// passed via cmd.ExtraFiles (which duplicates it to fd 3 in the helper child)
// and must be closed by the parent after cmd.Start().
func newUnixSocketPair() (parent *ipcConn, childFile *os.File, err error) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("webview/ipc: socketpair: %w", err)
	}
	unix.CloseOnExec(fds[0])
	unix.CloseOnExec(fds[1])

	pConn, err := newIPCConnFromFD(fds[0], "webview-ipc-parent")
	if err != nil {
		_ = unix.Close(fds[0])
		_ = unix.Close(fds[1])
		return nil, nil, err
	}
	childFile = os.NewFile(uintptr(fds[1]), "webview-ipc-child")
	return pConn, childFile, nil
}

// newUnixIPCConnPair creates two connected in-process *ipcConn endpoints.
func newUnixIPCConnPair() (*ipcConn, *ipcConn, error) {
	parent, childFile, err := newUnixSocketPair()
	if err != nil {
		return nil, nil, err
	}
	child, err := newIPCConnFromFile(childFile)
	if err != nil {
		_ = parent.Close()
		_ = childFile.Close()
		return nil, nil, err
	}
	return parent, child, nil
}

// openInheritedIPCConn opens the helper end of the socketpair inherited from
// the parent process (via GGUI_WEBVIEW_HELPER_FD, defaulting to fd 3).
// It immediately sets CLOEXEC on the FD so WebKit subprocesses cannot inherit it.
func openInheritedIPCConn() (*ipcConn, error) {
	fd := DefaultHelperFD
	if raw := os.Getenv(HelperFDEnv); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 3 {
			return nil, fmt.Errorf("webview/ipc: invalid %s=%q", HelperFDEnv, raw)
		}
		fd = v
	}
	unix.CloseOnExec(fd)
	if _, err := unix.GetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_TYPE); err != nil {
		return nil, fmt.Errorf("webview/ipc: fd %d is not a valid socket: %w", fd, err)
	}
	return newIPCConnFromFD(fd, "webview-ipc-helper")
}

func newIPCConnFromFD(fd int, name string) (*ipcConn, error) {
	f := os.NewFile(uintptr(fd), name)
	if f == nil {
		return nil, fmt.Errorf("webview/ipc: invalid fd %d", fd)
	}
	conn, err := newIPCConnFromFile(f)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return conn, nil
}

func newIPCConnFromFile(f *os.File) (*ipcConn, error) {
	// net.FileConn dups f onto a non-blocking netpoll-managed socket; close f
	// immediately so we do not hold a duplicate descriptor.
	c, err := net.FileConn(f)
	_ = f.Close()
	if err != nil {
		return nil, fmt.Errorf("webview/ipc: file conn: %w", err)
	}
	uc, ok := c.(*net.UnixConn)
	if !ok {
		_ = c.Close()
		return nil, errors.New("webview/ipc: inherited fd is not a unix socket")
	}
	return &ipcConn{
		uc:  uc,
		oob: make([]byte, unix.CmsgSpace(4*maxIPCFrameFDs)),
	}, nil
}

// dupFD creates a new CLOEXEC duplicate of fd so borrowed FDs can be safely
// queued for SCM_RIGHTS without taking ownership of the source descriptor.
func dupFD(fd int) (int, error) {
	if fd < 0 {
		return -1, errors.New("webview/ipc: negative fd")
	}
	nfd, err := unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		return -1, fmt.Errorf("webview/ipc: dup fd %d: %w", fd, err)
	}
	return nfd, nil
}

func closeOSFD(fd int) error {
	if fd < 0 {
		return nil
	}
	return unix.Close(fd)
}

func closeFDs(fds []int) {
	for _, fd := range fds {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
	}
}

// Send writes a single framed IPC message and optional ancillary FDs.
// The caller retains ownership of fds (and may close its copies as soon as Send returns).
func (c *ipcConn) Send(msg IPCMessage, fds []int) error {
	for _, fd := range fds {
		if fd < 0 {
			return errors.New("webview/ipc: cannot send negative fd")
		}
	}
	frame, err := encodeIPCFrame(msg, len(fds))
	if err != nil {
		return err
	}

	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	if c.closed.Load() {
		return net.ErrClosed
	}

	if len(fds) > 0 {
		oob := unix.UnixRights(fds...)
		// Attach SCM_RIGHTS strictly to the 12-byte header so the peer receives
		// the descriptors aligned with this exact frame boundary.
		n, _, err := c.uc.WriteMsgUnix(frame[:ipcHeaderSize], oob, nil)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		frame = frame[n:]
	}
	for len(frame) > 0 {
		n, err := c.uc.Write(frame)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		frame = frame[n:]
	}
	return nil
}

// Recv reads the next framed IPC message and its exact set of ancillary FDs.
// Ownership of returned FDs transfers to the caller. On any error, all buffered
// or partially received FDs are closed before returning.
func (c *ipcConn) Recv() (IPCMessage, []int, error) {
	c.recvMu.Lock()
	defer c.recvMu.Unlock()

	var hdr [ipcHeaderSize]byte
	if err := c.readExact(hdr[:], true); err != nil {
		return IPCMessage{}, nil, err
	}
	numFDs, payloadLen, err := decodeIPCFrameHeader(hdr[:])
	if err != nil {
		c.drainPendingFDs()
		return IPCMessage{}, nil, err
	}
	payload := make([]byte, payloadLen)
	if err := c.readExact(payload, false); err != nil {
		return IPCMessage{}, nil, err
	}
	if len(c.pendingFDs) != int(numFDs) {
		got := len(c.pendingFDs)
		c.drainPendingFDs()
		return IPCMessage{}, nil, fmt.Errorf("%w: header declared %d, received %d", errIPCFDCountMismatch, numFDs, got)
	}

	var fds []int
	if numFDs > 0 {
		fds = make([]int, len(c.pendingFDs))
		copy(fds, c.pendingFDs)
		c.pendingFDs = c.pendingFDs[:0]
	}

	var msg IPCMessage
	if err := json.Unmarshal(payload, &msg); err != nil {
		closeFDs(fds)
		return IPCMessage{}, nil, fmt.Errorf("webview/ipc: unmarshal message: %w", err)
	}
	if msg.Method == "" {
		closeFDs(fds)
		return IPCMessage{}, nil, errIPCMissingMethod
	}
	if err := validateIPCMessage(msg, numFDs); err != nil {
		closeFDs(fds)
		return IPCMessage{}, nil, err
	}
	return msg, fds, nil
}

func (c *ipcConn) drainPendingFDs() {
	if len(c.pendingFDs) > 0 {
		closeFDs(c.pendingFDs)
		c.pendingFDs = c.pendingFDs[:0]
	}
}

func (c *ipcConn) collectFDs(oob []byte) error {
	if len(oob) == 0 {
		return nil
	}
	scms, err := unix.ParseSocketControlMessage(oob)
	if err != nil {
		return fmt.Errorf("webview/ipc: parse cmsg: %w", err)
	}
	for _, scm := range scms {
		fds, err := unix.ParseUnixRights(&scm)
		if err != nil {
			continue
		}
		for _, fd := range fds {
			if ipcRecvMsgFlags == 0 {
				unix.CloseOnExec(fd)
			}
			c.pendingFDs = append(c.pendingFDs, fd)
		}
	}
	return nil
}

func (c *ipcConn) recvChunk(dst []byte) (n, oobn int, err error) {
	rc, err := c.uc.SyscallConn()
	if err != nil {
		return 0, 0, err
	}
	var recvErr error
	var flags int
	err = rc.Read(func(fd uintptr) bool {
		for {
			n, oobn, flags, _, recvErr = unix.Recvmsg(int(fd), dst, c.oob, ipcRecvMsgFlags)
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
		_ = c.collectFDs(c.oob[:oobn])
		c.drainPendingFDs()
		return 0, 0, errors.New("webview/ipc: control message truncated")
	}
	return n, oobn, nil
}

func (c *ipcConn) readExact(dst []byte, allowEOF bool) error {
	off := 0
	for off < len(dst) {
		n, oobn, err := c.recvChunk(dst[off:])
		if oobn > 0 {
			if cerr := c.collectFDs(c.oob[:oobn]); cerr != nil {
				c.drainPendingFDs()
				return cerr
			}
		}
		if n > 0 {
			off += n
		}
		if err != nil {
			c.drainPendingFDs()
			return err
		}
		if n == 0 && oobn == 0 {
			c.drainPendingFDs()
			if off == 0 && allowEOF {
				return io.EOF
			}
			return io.ErrUnexpectedEOF
		}
	}
	return nil
}

// Close shuts down the Unix socketpair endpoint and closes any unread pending FDs.
func (c *ipcConn) Close() error {
	if c == nil {
		return nil
	}
	if c.closed.Swap(true) {
		return nil
	}
	// Closing uc first unblocks any goroutine currently blocked in Recvmsg.
	err := c.uc.Close()
	c.recvMu.Lock()
	c.drainPendingFDs()
	c.recvMu.Unlock()
	return err
}
