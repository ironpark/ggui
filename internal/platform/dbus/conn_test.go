package dbus

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// startFakeBus plays a minimal D-Bus daemon over net.Pipe for unit tests on any OS.
func startFakeBus(t *testing.T, onCall func(srv net.Conn, m *Message)) *Conn {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() {
		_ = client.Close()
		_ = server.Close()
	})
	go func() {
		r := bufio.NewReader(server)
		// Leading NUL byte + AUTH EXTERNAL line.
		if _, err := r.ReadByte(); err != nil {
			return
		}
		line, err := r.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "AUTH ") {
			return
		}
		_, _ = server.Write([]byte("OK 0123456789abcdef\r\n"))
		line, err = r.ReadString('\n')
		if err != nil || strings.TrimSpace(line) != "BEGIN" {
			return
		}
		for {
			m, err := ReadMessage(r)
			if err != nil {
				return
			}
			if m.Type == MsgCall && m.Member == "Hello" {
				rep := &Message{Type: MsgReturn, ReplySerial: m.Serial, Sig: "s", Body: []any{":1.99"}}
				b, _ := rep.Marshal(1)
				_, _ = server.Write(b)
				continue
			}
			if onCall != nil {
				onCall(server, m)
			}
		}
	}()
	conn, err := NewConn(client, nil)
	if err != nil {
		t.Fatalf("NewConn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// TestSignalHandlerCanCallWithoutDeadlock verifies that incoming signals are
// dispatched off the reader goroutine so a handler making a synchronous Call
// on the same Conn receives its reply instead of deadlocking.
func TestSignalHandlerCanCallWithoutDeadlock(t *testing.T) {
	srvCh := make(chan net.Conn, 1)
	conn := startFakeBus(t, func(srv net.Conn, m *Message) {
		switch m.Member {
		case "Trigger":
			select {
			case srvCh <- srv:
			default:
			}
			// Emit a signal BEFORE replying to Trigger, then reply.
			sig := &Message{Type: MsgSignal, Path: "/p", Interface: "org.test", Member: "Changed", Sig: "s", Body: []any{"hi"}}
			sb, _ := sig.Marshal(10)
			_, _ = srv.Write(sb)
			rep := &Message{Type: MsgReturn, ReplySerial: m.Serial}
			rb, _ := rep.Marshal(11)
			_, _ = srv.Write(rb)
		case "FollowUp":
			rep := &Message{Type: MsgReturn, ReplySerial: m.Serial, Sig: "u", Body: []any{uint32(77)}}
			rb, _ := rep.Marshal(12)
			_, _ = srv.Write(rb)
		case "Fail":
			rep := &Message{Type: MsgError, ReplySerial: m.Serial, ErrorName: "org.test.Boom", Sig: "s", Body: []any{"bad"}}
			rb, _ := rep.Marshal(13)
			_, _ = srv.Write(rb)
		}
	})

	if conn.UniqueName() != ":1.99" {
		t.Fatalf("UniqueName = %q, want :1.99", conn.UniqueName())
	}

	gotCh := make(chan uint32, 1)
	unsub := conn.Subscribe(func(m *Message) {
		if m.Type == MsgSignal && m.Member == "Changed" {
			r, err := conn.Call(context.Background(), "org.test", "/p", "org.test", "FollowUp", "")
			if err != nil {
				t.Errorf("FollowUp inside signal handler failed: %v", err)
				return
			}
			gotCh <- r.Body[0].(uint32)
		}
	})
	defer unsub()

	if _, err := conn.Call(context.Background(), "org.test", "/p", "org.test", "Trigger", ""); err != nil {
		t.Fatalf("Trigger: %v", err)
	}

	select {
	case v := <-gotCh:
		if v != 77 {
			t.Fatalf("FollowUp returned %d, want 77", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for FollowUp inside signal handler (deadlock?)")
	}

	// Verify typed RemoteError.
	_, err := conn.Call(context.Background(), "org.test", "/p", "org.test", "Fail", "")
	var re *RemoteError
	if !errors.As(err, &re) || re.Name != "org.test.Boom" || re.Message != "bad" {
		t.Fatalf("Fail error = %#v, want RemoteError{org.test.Boom, bad}", err)
	}
}
