//go:build unix && !js

package dbus

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func startFakeUnixBus(t *testing.T, agreeFD bool, onCall func(srv *net.UnixConn, m *Message)) *Conn {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "dbus-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "b.sock")
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		t.Fatalf("ListenUnix: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		srv, err := ln.AcceptUnix()
		if err != nil {
			return
		}
		defer srv.Close()

		var nul [1]byte
		if _, err := io.ReadFull(srv, nul[:]); err != nil {
			return
		}
		line, err := readAuthLine(srv)
		if err != nil || !strings.HasPrefix(line, "AUTH ") {
			return
		}
		_, _ = srv.Write([]byte("OK 0123456789abcdef\r\n"))

		line, err = readAuthLine(srv)
		if err != nil {
			return
		}
		if strings.HasPrefix(line, "NEGOTIATE_UNIX_FD") {
			if agreeFD {
				_, _ = srv.Write([]byte("AGREE_UNIX_FD\r\n"))
			} else {
				_, _ = srv.Write([]byte("ERROR not supported\r\n"))
			}
			line, err = readAuthLine(srv)
			if err != nil {
				return
			}
		}
		if strings.TrimSpace(line) != "BEGIN" {
			return
		}

		var reader msgReader
		if agreeFD {
			reader = newUnixReader(srv)
		} else {
			reader = &bufMsgReader{r: nil}
		}
		defer reader.close()

		var serial uint32 = 1
		for {
			var m *Message
			if agreeFD {
				m, err = reader.ReadMessage()
			} else {
				m, err = ReadMessage(srv)
			}
			if err != nil {
				return
			}
			if m.Type == MsgCall && m.Member == "Hello" {
				rep := &Message{Type: MsgReturn, ReplySerial: m.Serial, Sig: "s", Body: []any{":1.42"}}
				serial++
				raw, _ := rep.Marshal(serial)
				_ = writeMessage(srv, raw, nil)
				m.CloseFDs()
				continue
			}
			if onCall != nil {
				onCall(srv, m)
			}
			m.CloseFDs()
		}
	}()

	conn, err := Dial(sock, nil)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestUnixFDPassingRoundTrip(t *testing.T) {
	conn := startFakeUnixBus(t, true, func(srv *net.UnixConn, m *Message) {
		switch m.Member {
		case "EchoFD":
			if len(m.FDs) != 1 {
				t.Errorf("server received %d FDs, want 1", len(m.FDs))
				return
			}
			f := os.NewFile(uintptr(m.FDs[0]), "recv")
			data, err := io.ReadAll(f)
			// Do not let f.Close double-close; clear m.FDs[0] after reading.
			m.FDs[0] = -1
			_ = f.Close()
			if err != nil {
				t.Errorf("read received FD: %v", err)
				return
			}

			// Reply with a new pipe FD carrying the uppercased text, plus a regular string.
			pr, pw, err := os.Pipe()
			if err != nil {
				t.Errorf("os.Pipe: %v", err)
				return
			}
			_, _ = pw.WriteString(strings.ToUpper(string(data)))
			_ = pw.Close()

			rep := &Message{
				Type:        MsgReturn,
				ReplySerial: m.Serial,
				Sig:         "sh",
				Body:        []any{string(data), UnixFD(0)},
				FDs:         []int{int(pr.Fd())},
			}
			raw, err := rep.Marshal(100)
			if err != nil {
				t.Errorf("Marshal reply: %v", err)
				_ = pr.Close()
				return
			}
			_ = writeMessage(srv, raw, rep.FDs)
			_ = pr.Close()
		case "Ping":
			rep := &Message{Type: MsgReturn, ReplySerial: m.Serial, Sig: "s", Body: []any{"pong"}}
			raw, _ := rep.Marshal(101)
			_ = writeMessage(srv, raw, nil)
		}
	})

	if !conn.SupportsUnixFD() {
		t.Fatal("SupportsUnixFD() = false, want true")
	}

	tmp := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(tmp, []byte("hello portal"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(tmp)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	rep, err := conn.CallWithFDs(context.Background(), "org.test", "/p", "org.test", "EchoFD", "h", []int{int(f.Fd())}, UnixFD(0))
	if err != nil {
		t.Fatalf("CallWithFDs: %v", err)
	}
	defer rep.CloseFDs()

	if got, _ := rep.Body[0].(string); got != "hello portal" {
		t.Fatalf("reply body[0] = %q, want %q", got, "hello portal")
	}
	if len(rep.FDs) != 1 {
		t.Fatalf("reply FDs = %d, want 1", len(rep.FDs))
	}
	rf := os.NewFile(uintptr(rep.FDs[0]), "reply-pipe")
	rep.FDs[0] = -1
	defer rf.Close()
	gotPipe, err := io.ReadAll(rf)
	if err != nil {
		t.Fatalf("read reply FD: %v", err)
	}
	if string(gotPipe) != "HELLO PORTAL" {
		t.Fatalf("reply FD data = %q, want %q", gotPipe, "HELLO PORTAL")
	}

	// Subsequent regular Call without FDs continues cleanly on the same unixReader.
	pong, err := conn.Call(context.Background(), "org.test", "/p", "org.test", "Ping", "")
	if err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if got, _ := pong.Body[0].(string); got != "pong" {
		t.Fatalf("Ping = %q, want pong", got)
	}
}

func TestUnixFDNegotiationRejectedFallsBackCleanly(t *testing.T) {
	conn := startFakeUnixBus(t, false, func(srv *net.UnixConn, m *Message) {
		rep := &Message{Type: MsgReturn, ReplySerial: m.Serial, Sig: "s", Body: []any{"ok"}}
		raw, _ := rep.Marshal(200)
		_ = writeMessage(srv, raw, nil)
	})
	if conn.SupportsUnixFD() {
		t.Fatal("SupportsUnixFD() = true when server rejected NEGOTIATE_UNIX_FD")
	}
	rep, err := conn.Call(context.Background(), "org.test", "/p", "org.test", "Ping", "")
	if err != nil || rep.Body[0] != "ok" {
		t.Fatalf("regular Call after FD rejection = (%v, %v), want ok", rep, err)
	}
	if _, err := conn.CallWithFDs(context.Background(), "org.test", "/p", "org.test", "NeedFD", "h", []int{0}, UnixFD(0)); !errors.Is(err, ErrUnixFDUnsupported) {
		t.Fatalf("CallWithFDs error = %v, want ErrUnixFDUnsupported", err)
	}
}

func TestUnixFDConsecutiveFramesAndCallAutoClosesUnexpectedFDs(t *testing.T) {
	conn := startFakeUnixBus(t, true, func(srv *net.UnixConn, m *Message) {
		switch m.Member {
		case "Burst":
			// Send two consecutive frames back-to-back, each carrying its own pipe FD,
			// to verify exact-frame Recvmsg never bleeds SCM_RIGHTS across frames.
			sendPipeReply := func(serial uint32, replyTo uint32, msgType byte, text string) {
				pr, pw, err := os.Pipe()
				if err != nil {
					t.Errorf("Pipe: %v", err)
					return
				}
				_, _ = pw.WriteString(text)
				_ = pw.Close()
				defer pr.Close()
				out := &Message{
					Type:        msgType,
					ReplySerial: replyTo,
					Path:        "/p",
					Interface:   "org.test",
					Member:      "BurstSig",
					Sig:         "h",
					Body:        []any{UnixFD(0)},
					FDs:         []int{int(pr.Fd())},
				}
				raw, err := out.Marshal(serial)
				if err != nil {
					t.Errorf("Marshal: %v", err)
					return
				}
				_ = writeMessage(srv, raw, out.FDs)
			}
			sendPipeReply(300, 0, MsgSignal, "sig-payload")
			sendPipeReply(301, m.Serial, MsgReturn, "rep-payload")
		case "SneakyFD":
			// Reply with an unexpected FD to a plain Call(); Call() must close it.
			pr, pw, err := os.Pipe()
			if err != nil {
				t.Errorf("Pipe: %v", err)
				return
			}
			_ = pw.Close()
			defer pr.Close()
			rep := &Message{
				Type:        MsgReturn,
				ReplySerial: m.Serial,
				Sig:         "sh",
				Body:        []any{"ok", UnixFD(0)},
				FDs:         []int{int(pr.Fd())},
			}
			raw, _ := rep.Marshal(302)
			_ = writeMessage(srv, raw, rep.FDs)
		}
	})

	sigGot := make(chan string, 1)
	unsub := conn.Subscribe(func(m *Message) {
		if m.Member != "BurstSig" {
			return
		}
		if len(m.FDs) != 1 {
			sigGot <- "bad-fd-count"
			return
		}
		// Duplicate before reading so dispatch's m.CloseFDs() still closes its own FD.
		f := os.NewFile(uintptr(m.FDs[0]), "sig")
		data, _ := io.ReadAll(f)
		m.FDs[0] = -1
		_ = f.Close()
		sigGot <- string(data)
	})
	defer unsub()

	rep, err := conn.CallWithFDs(context.Background(), "org.test", "/p", "org.test", "Burst", "", nil)
	if err != nil {
		t.Fatalf("Burst: %v", err)
	}
	defer rep.CloseFDs()
	if len(rep.FDs) != 1 {
		t.Fatalf("Burst reply FDs = %d, want 1", len(rep.FDs))
	}
	rf := os.NewFile(uintptr(rep.FDs[0]), "rep")
	rep.FDs[0] = -1
	data, _ := io.ReadAll(rf)
	_ = rf.Close()
	if string(data) != "rep-payload" {
		t.Fatalf("Burst reply payload = %q, want rep-payload", data)
	}
	select {
	case got := <-sigGot:
		if got != "sig-payload" {
			t.Fatalf("BurstSig payload = %q, want sig-payload", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for BurstSig")
	}

	plainRep, err := conn.Call(context.Background(), "org.test", "/p", "org.test", "SneakyFD", "")
	if err != nil {
		t.Fatalf("SneakyFD: %v", err)
	}
	if len(plainRep.FDs) != 0 {
		t.Fatalf("Call() left %d reply FDs open, want 0", len(plainRep.FDs))
	}
}

func TestUnixFDRejectsUndeclaredExtraFDs(t *testing.T) {
	conn := startFakeUnixBus(t, true, func(srv *net.UnixConn, m *Message) {
		pr, pw, err := os.Pipe()
		if err != nil {
			t.Errorf("Pipe: %v", err)
			return
		}
		_ = pw.Close()
		defer pr.Close()
		// Declare 0 FDs in header, but send 1 FD over SCM_RIGHTS.
		rep := &Message{Type: MsgReturn, ReplySerial: m.Serial, Sig: "s", Body: []any{"bad"}}
		raw, _ := rep.Marshal(400)
		_ = writeMessage(srv, raw, []int{int(pr.Fd())})
	})

	if _, err := conn.CallWithFDs(context.Background(), "org.test", "/p", "org.test", "Bad", "", nil); err == nil {
		t.Fatal("expected error when peer attaches undeclared FD")
	}
}

func TestNonFDConnectionRejectsUnixFDsHeader(t *testing.T) {
	conn := startFakeUnixBus(t, false, func(srv *net.UnixConn, m *Message) {
		rep := &Message{
			Type:        MsgReturn,
			ReplySerial: m.Serial,
			Sig:         "h",
			Body:        []any{UnixFD(0)},
			FDs:         []int{0},
		}
		raw, _ := rep.Marshal(401)
		_ = writeMessage(srv, raw, nil)
	})
	if _, err := conn.Call(context.Background(), "org.test", "/p", "org.test", "Bad", ""); err == nil {
		t.Fatal("expected error when non-FD connection receives UNIX_FDS header")
	}
}

func TestUnixFDReplyClosedOnCallCancel(t *testing.T) {
	release := make(chan struct{})
	conn := startFakeUnixBus(t, true, func(srv *net.UnixConn, m *Message) {
		<-release
		pr, pw, err := os.Pipe()
		if err != nil {
			return
		}
		_ = pw.Close()
		defer pr.Close()
		rep := &Message{
			Type:        MsgReturn,
			ReplySerial: m.Serial,
			Sig:         "h",
			Body:        []any{UnixFD(0)},
			FDs:         []int{int(pr.Fd())},
		}
		raw, _ := rep.Marshal(500)
		_ = writeMessage(srv, raw, rep.FDs)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := conn.CallWithFDs(ctx, "org.test", "/p", "org.test", "Slow", "", nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Slow call err = %v, want DeadlineExceeded", err)
	}
	close(release)
	// Allow late reply to arrive and be drained/closed cleanly without panicking or leaking.
	time.Sleep(30 * time.Millisecond)
}
