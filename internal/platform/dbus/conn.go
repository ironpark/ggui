package dbus

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// DefaultCallTimeout bounds a D-Bus method call when the caller passes a
// context without a deadline.
const DefaultCallTimeout = 10 * time.Second

// ErrClosed is returned when operating on a closed Conn.
var ErrClosed = errors.New("dbus: connection closed")

// ErrUnixFDUnsupported is returned when sending file descriptors over a
// connection that did not negotiate UNIX_FD support.
var ErrUnixFDUnsupported = errors.New("dbus: unix FD passing not supported on this connection")

type msgReader interface {
	ReadMessage() (*Message, error)
	close()
}

type bufMsgReader struct {
	r *bufio.Reader
}

func (b *bufMsgReader) ReadMessage() (*Message, error) {
	m, err := ReadMessage(b.r)
	if err != nil {
		return nil, err
	}
	if m.unixFDs > 0 {
		return nil, fmt.Errorf("dbus: message declares %d unix FDs on non-FD connection", m.unixFDs)
	}
	return m, nil
}
func (b *bufMsgReader) close() {}

// RemoteError is an error reply returned by a D-Bus peer.
type RemoteError struct {
	Name    string
	Message string
}

func (e *RemoteError) Error() string {
	if e.Message == "" {
		return e.Name
	}
	return e.Name + ": " + e.Message
}

// Conn is an authenticated D-Bus message bus connection. Incoming signals and
// method calls are dispatched on a dedicated worker goroutine off the reader,
// so handlers may safely make Call or RemoveMatch requests on the same Conn
// without deadlocking.
type Conn struct {
	c      net.Conn
	mr     msgReader
	unixFD bool
	wmu    sync.Mutex
	serial atomic.Uint32

	dispatchMu     sync.Mutex
	dispatchCond   *sync.Cond
	dispatchQueue  []*Message
	dispatchHead   int
	dispatchClosed bool

	mu      sync.Mutex
	calls   map[uint32]chan *Message
	subs    map[uint64]func(*Message)
	nextSub uint64
	unique  string
	err     error
	done    chan struct{}
}

// Dial connects to the D-Bus Unix socket at path, authenticates via EXTERNAL,
// and performs the initial org.freedesktop.DBus.Hello handshake.
// If onMessage is non-nil, it is registered as a subscriber before Hello returns.
func Dial(path string, onMessage func(*Message)) (*Conn, error) {
	return DialContext(context.Background(), path, onMessage)
}

// DialContext connects to the D-Bus Unix socket at path using ctx to bound the
// socket dial, SASL EXTERNAL authentication, and org.freedesktop.DBus.Hello
// handshake. When ctx has no deadline, DefaultCallTimeout is applied.
func DialContext(ctx context.Context, path string, onMessage func(*Message)) (*Conn, error) {
	if path == "" {
		return nil, errors.New("dbus: empty bus path")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultCallTimeout)
		defer cancel()
	}
	c, err := (&net.Dialer{}).DialContext(ctx, "unix", path)
	if err != nil {
		return nil, err
	}
	return newConnContext(ctx, c, onMessage)
}

// DialSession connects to the current user's D-Bus session bus.
func DialSession(onMessage func(*Message)) (*Conn, error) {
	return DialSessionContext(context.Background(), onMessage)
}

// DialSessionContext connects to the current user's D-Bus session bus using ctx
// to bound dial, authentication, and Hello.
func DialSessionContext(ctx context.Context, onMessage func(*Message)) (*Conn, error) {
	p := SessionBusPath()
	if p == "" {
		return nil, errors.New("dbus: no session bus available")
	}
	return DialContext(ctx, p, onMessage)
}

// DialSystem connects to the system D-Bus daemon.
func DialSystem(onMessage func(*Message)) (*Conn, error) {
	p := SystemBusPath()
	if p == "" {
		return nil, errors.New("dbus: no system bus available")
	}
	return Dial(p, onMessage)
}

// NewConn wraps an already-connected transport c, runs EXTERNAL auth + Hello,
// and starts reader and off-reader dispatch goroutines. Useful for tests with net.Pipe.
func NewConn(c net.Conn, onMessage func(*Message)) (*Conn, error) {
	return newConnContext(context.Background(), c, onMessage)
}

func newConnContext(ctx context.Context, c net.Conn, onMessage func(*Message)) (*Conn, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		_ = c.Close()
		return nil, err
	}
	b := &Conn{
		c:     c,
		calls: map[uint32]chan *Message{},
		subs:  map[uint64]func(*Message){},
		done:  make(chan struct{}),
	}
	b.dispatchCond = sync.NewCond(&b.dispatchMu)
	if onMessage != nil {
		b.nextSub++
		b.subs[b.nextSub] = onMessage
	}
	if err := b.auth(ctx); err != nil {
		c.Close()
		return nil, err
	}
	if b.unixFD {
		b.mr = newUnixReader(c)
	}
	if b.mr == nil {
		b.mr = &bufMsgReader{r: bufio.NewReader(c)}
	}
	go b.dispatch()
	go b.read()
	r, err := b.Call(ctx, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "Hello", "")
	if err != nil {
		b.CloseWithError(err)
		return nil, err
	}
	if len(r.Body) > 0 {
		b.unique, _ = r.Body[0].(string)
	}
	return b, nil
}

// UniqueName returns the unique bus name assigned by Hello (e.g. ":1.42").
func (b *Conn) UniqueName() string { return b.unique }

// SupportsUnixFD reports whether this connection negotiated UNIX FD passing.
func (b *Conn) SupportsUnixFD() bool { return b.unixFD }

// readAuthLine reads one CRLF-terminated SASL auth line directly from c
// without buffering ahead, so no bytes or SCM_RIGHTS FDs of subsequent D-Bus
// messages are consumed during handshake.
func readAuthLine(c net.Conn) (string, error) {
	var line []byte
	var one [1]byte
	for len(line) < 4096 {
		n, err := c.Read(one[:])
		if n > 0 {
			line = append(line, one[0])
			if one[0] == '\n' {
				return string(line), nil
			}
		}
		if err != nil {
			return "", err
		}
	}
	return "", errors.New("dbus: auth line too long")
}

func (b *Conn) auth(ctx context.Context) error {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(DefaultCallTimeout)
	}
	_ = b.c.SetDeadline(deadline)
	stopCancel := context.AfterFunc(ctx, func() {
		_ = b.c.SetDeadline(time.Now())
	})
	defer func() {
		stopCancel()
		_ = b.c.SetDeadline(time.Time{})
	}()
	uid := hex.EncodeToString([]byte(strconv.Itoa(os.Getuid())))
	if _, err := b.c.Write([]byte("\x00AUTH EXTERNAL " + uid + "\r\n")); err != nil {
		return err
	}
	line, err := readAuthLine(b.c)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(line, "OK ") {
		// Fallback to empty EXTERNAL identity (for BSD/containers that infer peer creds).
		if _, err := b.c.Write([]byte("AUTH EXTERNAL\r\n")); err != nil {
			return err
		}
		line, err = readAuthLine(b.c)
		if err != nil {
			return err
		}
		if strings.HasPrefix(line, "DATA") {
			if _, err := b.c.Write([]byte("DATA\r\n")); err != nil {
				return err
			}
			line, err = readAuthLine(b.c)
			if err != nil {
				return err
			}
		}
		if !strings.HasPrefix(line, "OK ") {
			return fmt.Errorf("dbus: the bus refused to authenticate: %s", strings.TrimSpace(line))
		}
	}
	if canNegotiateUnixFD(b.c) {
		if _, err := b.c.Write([]byte("NEGOTIATE_UNIX_FD\r\n")); err != nil {
			return err
		}
		fdLine, err := readAuthLine(b.c)
		if err != nil {
			return err
		}
		if strings.HasPrefix(fdLine, "AGREE_UNIX_FD") {
			b.unixFD = true
		}
	}
	_, err = b.c.Write([]byte("BEGIN\r\n"))
	return err
}

func (b *Conn) nextSerial() uint32 {
	for {
		s := b.serial.Add(1)
		if s != 0 {
			return s
		}
	}
}

func (b *Conn) send(m *Message, register func(serial uint32)) error {
	if len(m.FDs) > 0 && !b.unixFD {
		return ErrUnixFDUnsupported
	}
	b.wmu.Lock()
	defer b.wmu.Unlock()
	serial := b.nextSerial()
	data, err := m.Marshal(serial)
	if err != nil {
		return err
	}
	if register != nil {
		register(serial)
	}
	_ = b.c.SetWriteDeadline(time.Now().Add(DefaultCallTimeout))
	err = writeMessage(b.c, data, m.FDs)
	if err != nil {
		b.CloseWithError(err)
	}
	return err
}

// Send writes a raw D-Bus message (reply, error, or signal) to the connection.
func (b *Conn) Send(m *Message) error {
	return b.send(m, nil)
}

// EmitSignal broadcasts a D-Bus signal from path/iface/member with the given signature and args.
func (b *Conn) EmitSignal(path, iface, member, sig string, args ...any) error {
	return b.Send(&Message{
		Type:      MsgSignal,
		Path:      path,
		Interface: iface,
		Member:    member,
		Sig:       sig,
		Body:      args,
	})
}

// Call invokes a D-Bus method and awaits its reply until ctx expires or the
// connection closes. If ctx has no deadline, DefaultCallTimeout is applied.
// Any unexpected FDs attached to the reply are closed automatically; callers
// expecting reply FDs must use CallWithFDs.
func (b *Conn) Call(ctx context.Context, dest, path, iface, member, sig string, args ...any) (*Message, error) {
	r, err := b.CallWithFDs(ctx, dest, path, iface, member, sig, nil, args...)
	if r != nil {
		r.CloseFDs()
	}
	return r, err
}

// CallWithFDs invokes a D-Bus method with attached UNIX file descriptors (for
// 'h' arguments, which reference indices into fds). The caller retains
// ownership of fds and may close them after CallWithFDs returns. Any FDs
// returned in the reply belong to the caller, who should call reply.CloseFDs().
func (b *Conn) CallWithFDs(ctx context.Context, dest, path, iface, member, sig string, fds []int, args ...any) (*Message, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultCallTimeout)
		defer cancel()
	}
	if err := b.Err(); err != nil {
		return nil, err
	}
	reply := make(chan *Message, 1)
	var serial uint32
	m := &Message{
		Type:      MsgCall,
		Dest:      dest,
		Path:      path,
		Interface: iface,
		Member:    member,
		Sig:       sig,
		Body:      args,
		FDs:       fds,
	}
	err := b.send(m, func(s uint32) {
		serial = s
		b.mu.Lock()
		b.calls[s] = reply
		b.mu.Unlock()
	})
	if err != nil {
		b.mu.Lock()
		delete(b.calls, serial)
		select {
		case r := <-reply:
			r.CloseFDs()
		default:
		}
		b.mu.Unlock()
		return nil, err
	}
	select {
	case r := <-reply:
		if r.Type == MsgError {
			r.CloseFDs()
			msg := ""
			if len(r.Body) > 0 {
				msg, _ = r.Body[0].(string)
			}
			return nil, &RemoteError{Name: r.ErrorName, Message: msg}
		}
		return r, nil
	case <-b.done:
		b.mu.Lock()
		delete(b.calls, serial)
		select {
		case r := <-reply:
			r.CloseFDs()
		default:
		}
		b.mu.Unlock()
		return nil, b.Err()
	case <-ctx.Done():
		b.mu.Lock()
		delete(b.calls, serial)
		select {
		case r := <-reply:
			r.CloseFDs()
		default:
		}
		b.mu.Unlock()
		return nil, fmt.Errorf("dbus: %s.%s: %w", iface, member, ctx.Err())
	}
}

// AddMatch registers a D-Bus signal match rule on the bus.
func (b *Conn) AddMatch(ctx context.Context, rule string) error {
	_, err := b.Call(ctx, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "AddMatch", "s", rule)
	return err
}

// RemoveMatch unregisters a previously added match rule.
func (b *Conn) RemoveMatch(ctx context.Context, rule string) error {
	_, err := b.Call(ctx, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "RemoveMatch", "s", rule)
	return err
}

// Subscribe registers fn to receive incoming signals and method calls,
// dispatched off the reader goroutine in FIFO order. Returns an idempotent
// unsubscribe function.
func (b *Conn) Subscribe(fn func(*Message)) func() {
	if fn == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextSub++
	id := b.nextSub
	b.subs[id] = fn
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.subs, id)
		b.mu.Unlock()
	}
}

func (b *Conn) enqueueDispatch(m *Message) {
	b.dispatchMu.Lock()
	if b.dispatchClosed {
		b.dispatchMu.Unlock()
		m.CloseFDs()
		return
	}
	b.dispatchQueue = append(b.dispatchQueue, m)
	b.dispatchCond.Signal()
	b.dispatchMu.Unlock()
}

func (b *Conn) closeDispatch() {
	b.dispatchMu.Lock()
	b.dispatchClosed = true
	b.dispatchCond.Broadcast()
	b.dispatchMu.Unlock()
}

func (b *Conn) read() {
	defer b.mr.close()
	defer b.closeDispatch()
	for {
		m, err := b.mr.ReadMessage()
		if err != nil {
			b.CloseWithError(err)
			return
		}
		switch m.Type {
		case MsgReturn, MsgError:
			b.mu.Lock()
			reply := b.calls[m.ReplySerial]
			delete(b.calls, m.ReplySerial)
			if reply != nil {
				// Buffered size 1, single sender after delete: cannot block.
				reply <- m
			}
			b.mu.Unlock()
			if reply == nil {
				m.CloseFDs()
			}
		case MsgSignal, MsgCall:
			select {
			case <-b.done:
				m.CloseFDs()
				return
			default:
				b.enqueueDispatch(m)
			}
		default:
			m.CloseFDs()
		}
	}
}

func (b *Conn) dispatch() {
	for {
		b.dispatchMu.Lock()
		for b.dispatchHead == len(b.dispatchQueue) && !b.dispatchClosed {
			b.dispatchCond.Wait()
		}
		if b.dispatchHead == len(b.dispatchQueue) {
			b.dispatchQueue = nil
			b.dispatchHead = 0
			b.dispatchMu.Unlock()
			return
		}
		m := b.dispatchQueue[b.dispatchHead]
		b.dispatchQueue[b.dispatchHead] = nil
		b.dispatchHead++
		if b.dispatchHead == len(b.dispatchQueue) {
			b.dispatchQueue = b.dispatchQueue[:0]
			b.dispatchHead = 0
		} else if b.dispatchHead >= 64 && b.dispatchHead*2 >= len(b.dispatchQueue) {
			remaining := copy(b.dispatchQueue, b.dispatchQueue[b.dispatchHead:])
			clear(b.dispatchQueue[remaining:])
			b.dispatchQueue = b.dispatchQueue[:remaining]
			b.dispatchHead = 0
		}
		b.dispatchMu.Unlock()

		select {
		case <-b.done:
			m.CloseFDs()
			continue
		default:
		}
		b.mu.Lock()
		subs := make([]func(*Message), 0, len(b.subs))
		for _, fn := range b.subs {
			subs = append(subs, fn)
		}
		b.mu.Unlock()
		for _, fn := range subs {
			fn(m)
		}
		m.CloseFDs()
	}
}

// Close closes the connection cleanly.
func (b *Conn) Close() error {
	b.CloseWithError(ErrClosed)
	return nil
}

// CloseWithError closes the connection recording err as the first closure reason.
func (b *Conn) CloseWithError(err error) {
	if err == nil {
		err = ErrClosed
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.err != nil {
		return
	}
	b.err = err
	_ = b.c.Close()
	close(b.done)
}

// Err returns the reason the connection ended, or nil while open.
func (b *Conn) Err() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.err
}

// Done is closed when the connection terminates.
func (b *Conn) Done() <-chan struct{} { return b.done }
