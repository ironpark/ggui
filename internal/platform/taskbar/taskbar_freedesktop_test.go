//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package taskbar

import (
	"bufio"
	"errors"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

type fakeDBusPeer struct {
	conn   *dbus.Conn
	server net.Conn
	sigs   chan *dbus.Message
}

func newFakeDBusPeer(t *testing.T) *fakeDBusPeer {
	t.Helper()
	client, server := net.Pipe()
	sigs := make(chan *dbus.Message, 16)
	go func() {
		r := bufio.NewReader(server)
		_, _ = r.ReadByte() // NUL
		line, err := r.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "AUTH EXTERNAL") {
			return
		}
		_, _ = server.Write([]byte("OK 0123456789abcdef\r\n"))
		line, err = r.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "BEGIN") {
			return
		}
		hello, err := dbus.ReadMessage(r)
		if err != nil {
			return
		}
		reply := &dbus.Message{
			Type:        dbus.MsgReturn,
			ReplySerial: hello.Serial,
			Sig:         "s",
			Body:        []any{":1.42"},
		}
		raw, _ := reply.Marshal(1)
		_, _ = server.Write(raw)

		for {
			m, err := dbus.ReadMessage(r)
			if err != nil {
				return
			}
			if m.Type == dbus.MsgSignal {
				sigs <- m
			}
		}
	}()
	c, err := dbus.NewConn(client, nil)
	if err != nil {
		_ = client.Close()
		_ = server.Close()
		t.Fatalf("dbus.NewConn: %v", err)
	}
	t.Cleanup(func() {
		_ = c.Close()
		_ = server.Close()
	})
	return &fakeDBusPeer{conn: c, server: server, sigs: sigs}
}

func resetFreedesktopForTest(t *testing.T) {
	t.Helper()
	origDial := fdDialSession
	origBackoff := fdReconnectBackoff
	origMaxWait := fdReconnectMaxWait
	origRetries := fdReconnectRetries

	fdMu.Lock()
	cancelFreedesktopReconnectLocked()
	oldConn := fdConn
	fdConn = nil
	fdAppID = ""
	fdBadge = ""
	fdState = ProgressNone
	fdValue = 0
	fdHasState = false
	fdMu.Unlock()
	if oldConn != nil {
		_ = oldConn.Close()
	}

	fdReconnectBackoff = 10 * time.Millisecond
	fdReconnectMaxWait = 20 * time.Millisecond
	fdReconnectRetries = 6

	t.Cleanup(func() {
		fdMu.Lock()
		cancelFreedesktopReconnectLocked()
		c := fdConn
		fdConn = nil
		fdAppID = ""
		fdBadge = ""
		fdState = ProgressNone
		fdValue = 0
		fdHasState = false
		fdMu.Unlock()
		if c != nil {
			_ = c.Close()
		}
		fdDialSession = origDial
		fdReconnectBackoff = origBackoff
		fdReconnectMaxWait = origMaxWait
		fdReconnectRetries = origRetries
	})
}

func TestFreedesktopReconnectWatcherNotSuppressedOnImmediateRedial(t *testing.T) {
	resetFreedesktopForTest(t)

	p1 := newFakeDBusPeer(t)
	p2 := newFakeDBusPeer(t)
	p3 := newFakeDBusPeer(t)

	var dialMu sync.Mutex
	peers := []*fakeDBusPeer{p1, p2, p3}
	dialIdx := 0
	fdDialSession = func() (*dbus.Conn, error) {
		dialMu.Lock()
		defer dialMu.Unlock()
		if dialIdx >= len(peers) {
			return nil, errors.New("no more fake peers")
		}
		c := peers[dialIdx].conn
		dialIdx++
		return c, nil
	}

	setAppID("com.example.reconnect")
	setBadge("3")
	select {
	case <-p1.sigs:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial signal on p1")
	}

	// Simulate p1 dropping and an immediate redial via sendFreedesktopUpdate
	// replacing fdConn with p2 before p1's watcher exits.
	_ = p1.server.Close()
	<-p1.conn.Done()
	setBadge("4")
	select {
	case <-p2.sigs:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for re-emitted signal on p2")
	}

	// Now drop p2 without any user call: p2 MUST have its own active
	// watchFreedesktopConn that reconnects to p3 and re-emits the cached state.
	_ = p2.server.Close()
	select {
	case msg := <-p3.sigs:
		if len(msg.Body) != 2 {
			t.Fatalf("unexpected signal body on p3: %+v", msg.Body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("auto-reconnect failed after p2 dropped (watcher was suppressed)")
	}
}

func TestFreedesktopWriteFailureWithTemporaryBusOutageReconnects(t *testing.T) {
	resetFreedesktopForTest(t)

	p1 := newFakeDBusPeer(t)
	p2 := newFakeDBusPeer(t)

	var calls atomic.Int32
	fdDialSession = func() (*dbus.Conn, error) {
		n := calls.Add(1)
		switch {
		case n == 1:
			return p1.conn, nil
		case n == 2:
			// Immediate redial inside sendFreedesktopUpdate fails (bus restarting).
			return nil, errors.New("bus temporarily down")
		case n == 3:
			return p2.conn, nil
		default:
			return nil, errors.New("unexpected extra dial")
		}
	}

	setAppID("com.example.outage")
	setBadge("7")
	select {
	case <-p1.sigs:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for signal on p1")
	}

	// Drop p1 and trigger a send while the bus is down; watcher must still
	// run its backoff reconnect loop and emit on p2 once dial succeeds.
	_ = p1.server.Close()
	<-p1.conn.Done()
	setBadge("8")

	select {
	case <-p2.sigs:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for reconnect signal on p2 after temporary bus outage")
	}
}
