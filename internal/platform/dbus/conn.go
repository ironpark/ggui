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
	r      *bufio.Reader
	wmu    sync.Mutex
	serial atomic.Uint32

	dispatchCh chan *Message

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
	if path == "" {
		return nil, errors.New("dbus: empty bus path")
	}
	c, err := net.DialTimeout("unix", path, DefaultCallTimeout)
	if err != nil {
		return nil, err
	}
	return NewConn(c, onMessage)
}

// DialSession connects to the current user's D-Bus session bus.
func DialSession(onMessage func(*Message)) (*Conn, error) {
	p := SessionBusPath()
	if p == "" {
		return nil, errors.New("dbus: no session bus available")
	}
	return Dial(p, onMessage)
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
	b := &Conn{
		c:          c,
		r:          bufio.NewReader(c),
		dispatchCh: make(chan *Message, 128),
		calls:      map[uint32]chan *Message{},
		subs:       map[uint64]func(*Message){},
		done:       make(chan struct{}),
	}
	if onMessage != nil {
		b.nextSub++
		b.subs[b.nextSub] = onMessage
	}
	if err := b.auth(); err != nil {
		c.Close()
		return nil, err
	}
	go b.dispatch()
	go b.read()
	r, err := b.Call(context.Background(), "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "Hello", "")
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

func (b *Conn) auth() error {
	_ = b.c.SetDeadline(time.Now().Add(DefaultCallTimeout))
	defer b.c.SetDeadline(time.Time{})
	uid := hex.EncodeToString([]byte(strconv.Itoa(os.Getuid())))
	if _, err := b.c.Write([]byte("\x00AUTH EXTERNAL " + uid + "\r\n")); err != nil {
		return err
	}
	line, err := b.r.ReadString('\n')
	if err != nil {
		return err
	}
	if !strings.HasPrefix(line, "OK ") {
		// Fallback to empty EXTERNAL identity (for BSD/containers that infer peer creds).
		if _, err := b.c.Write([]byte("AUTH EXTERNAL\r\n")); err != nil {
			return err
		}
		line, err = b.r.ReadString('\n')
		if err != nil {
			return err
		}
		if strings.HasPrefix(line, "DATA") {
			if _, err := b.c.Write([]byte("DATA\r\n")); err != nil {
				return err
			}
			line, err = b.r.ReadString('\n')
			if err != nil {
				return err
			}
		}
		if !strings.HasPrefix(line, "OK ") {
			return fmt.Errorf("dbus: the bus refused to authenticate: %s", strings.TrimSpace(line))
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
	_, err = b.c.Write(data)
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
func (b *Conn) Call(ctx context.Context, dest, path, iface, member, sig string, args ...any) (*Message, error) {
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
		b.mu.Unlock()
		return nil, err
	}
	select {
	case r := <-reply:
		if r.Type == MsgError {
			msg := ""
			if len(r.Body) > 0 {
				msg, _ = r.Body[0].(string)
			}
			return nil, &RemoteError{Name: r.ErrorName, Message: msg}
		}
		return r, nil
	case <-b.done:
		return nil, b.Err()
	case <-ctx.Done():
		b.mu.Lock()
		delete(b.calls, serial)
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

func (b *Conn) read() {
	for {
		m, err := ReadMessage(b.r)
		if err != nil {
			b.CloseWithError(err)
			return
		}
		switch m.Type {
		case MsgReturn, MsgError:
			b.mu.Lock()
			reply := b.calls[m.ReplySerial]
			delete(b.calls, m.ReplySerial)
			b.mu.Unlock()
			if reply != nil {
				reply <- m
			}
		case MsgSignal, MsgCall:
			select {
			case b.dispatchCh <- m:
			case <-b.done:
				return
			}
		}
	}
}

func (b *Conn) dispatch() {
	for {
		select {
		case m := <-b.dispatchCh:
			b.mu.Lock()
			subs := make([]func(*Message), 0, len(b.subs))
			for _, fn := range b.subs {
				subs = append(subs, fn)
			}
			b.mu.Unlock()
			for _, fn := range subs {
				fn(m)
			}
		case <-b.done:
			return
		}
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
