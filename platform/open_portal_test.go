package platform

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

func startFakeOpenPortalPipeBus(t *testing.T, onCall func(srv net.Conn, m *dbus.Message)) *dbus.Conn {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() {
		_ = client.Close()
		_ = server.Close()
	})
	go func() {
		r := bufio.NewReader(server)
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
		var seq uint32 = 1
		for {
			m, err := dbus.ReadMessage(r)
			if err != nil {
				return
			}
			if m.Type == dbus.MsgCall && m.Interface == "org.freedesktop.DBus" {
				seq++
				switch m.Member {
				case "Hello":
					rep := &dbus.Message{Type: dbus.MsgReturn, ReplySerial: m.Serial, Sig: "s", Body: []any{":1.42"}}
					b, _ := rep.Marshal(seq)
					_, _ = server.Write(b)
				case "AddMatch", "RemoveMatch":
					rep := &dbus.Message{Type: dbus.MsgReturn, ReplySerial: m.Serial}
					b, _ := rep.Marshal(seq)
					_, _ = server.Write(b)
				}
				continue
			}
			if onCall != nil {
				onCall(server, m)
			}
		}
	}()
	conn, err := dbus.NewConn(client, nil)
	if err != nil {
		t.Fatalf("dbus.NewConn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func readOpenTestAuthLine(c net.Conn) (string, error) {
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
	return "", errors.New("auth line too long")
}

type openUnixTestReader struct {
	uc  *net.UnixConn
	buf []byte
	tmp [4096]byte
	oob [512]byte
}

func (r *openUnixTestReader) fill(need int, gotOOB *bool) error {
	for len(r.buf) < need {
		n, oobn, _, _, err := r.uc.ReadMsgUnix(r.tmp[:], r.oob[:])
		if oobn > 0 {
			*gotOOB = true
			closeTestOOBFDs(r.oob[:oobn])
		}
		if n > 0 {
			r.buf = append(r.buf, r.tmp[:n]...)
		}
		if err != nil {
			return err
		}
		if n == 0 && oobn == 0 {
			return io.EOF
		}
	}
	return nil
}

func (r *openUnixTestReader) readMessage() (*dbus.Message, bool, error) {
	var gotOOB bool
	if err := r.fill(16, &gotOOB); err != nil {
		return nil, false, err
	}
	var order binary.ByteOrder = binary.LittleEndian
	if r.buf[0] == 'B' {
		order = binary.BigEndian
	}
	bodyLen := order.Uint32(r.buf[4:8])
	fieldsLen := order.Uint32(r.buf[12:16])
	headerLen := 16 + int(fieldsLen)
	padded := (headerLen + 7) &^ 7
	total := padded + int(bodyLen)
	if err := r.fill(total, &gotOOB); err != nil {
		return nil, false, err
	}
	m, err := dbus.ReadMessage(bytes.NewReader(r.buf[:total]))
	rem := len(r.buf) - total
	copy(r.buf, r.buf[total:])
	r.buf = r.buf[:rem]
	return m, gotOOB, err
}

func startFakeOpenPortalUnixBus(t *testing.T, agreeFD bool, onCall func(srv *net.UnixConn, m *dbus.Message, gotOOB bool)) *dbus.Conn {
	t.Helper()
	if runtime.GOOS == "windows" || runtime.GOOS == "js" {
		t.Skip("Unix domain socket FD passing not supported on this OS")
	}
	dir, err := os.MkdirTemp("/tmp", "ggui-open-dbus-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "bus.sock")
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
		line, err := readOpenTestAuthLine(srv)
		if err != nil || !strings.HasPrefix(line, "AUTH ") {
			return
		}
		_, _ = srv.Write([]byte("OK 0123456789abcdef\r\n"))

		line, err = readOpenTestAuthLine(srv)
		if err != nil {
			return
		}
		if strings.HasPrefix(line, "NEGOTIATE_UNIX_FD") {
			if agreeFD {
				_, _ = srv.Write([]byte("AGREE_UNIX_FD\r\n"))
			} else {
				_, _ = srv.Write([]byte("ERROR not supported\r\n"))
			}
			line, err = readOpenTestAuthLine(srv)
			if err != nil {
				return
			}
		}
		if strings.TrimSpace(line) != "BEGIN" {
			return
		}

		reader := &openUnixTestReader{uc: srv}
		var seq uint32 = 1
		for {
			m, gotOOB, err := reader.readMessage()
			if err != nil {
				return
			}
			if m.Type == dbus.MsgCall && m.Interface == "org.freedesktop.DBus" {
				seq++
				switch m.Member {
				case "Hello":
					rep := &dbus.Message{Type: dbus.MsgReturn, ReplySerial: m.Serial, Sig: "s", Body: []any{":1.42"}}
					b, _ := rep.Marshal(seq)
					_, _ = srv.Write(b)
				case "AddMatch", "RemoveMatch":
					rep := &dbus.Message{Type: dbus.MsgReturn, ReplySerial: m.Serial}
					b, _ := rep.Marshal(seq)
					_, _ = srv.Write(b)
				}
				continue
			}
			if onCall != nil {
				onCall(srv, m, gotOOB)
			}
		}
	}()

	conn, err := dbus.Dial(sock, nil)
	if err != nil {
		t.Fatalf("dbus.Dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func openReplyReturn(w io.Writer, serial, replySerial uint32, sig string, body ...any) {
	rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: replySerial, Sig: sig, Body: body}
	b, _ := rep.Marshal(serial)
	_, _ = w.Write(b)
}

func openEmitResponse(w io.Writer, serial uint32, path string, code uint32) {
	sig := &dbus.Message{
		Type:      dbus.MsgSignal,
		Sender:    ":1.7",
		Path:      path,
		Interface: portal.RequestInterface,
		Member:    "Response",
		Sig:       "ua{sv}",
		Body:      []any{code, []dbus.DictEntry{}},
	}
	b, _ := sig.Marshal(serial)
	_, _ = w.Write(b)
}

func openReplyError(w io.Writer, serial, replySerial uint32, name, msg string) {
	rep := &dbus.Message{
		Type:        dbus.MsgError,
		ReplySerial: replySerial,
		ErrorName:   name,
		Sig:         "s",
		Body:        []any{msg},
	}
	b, _ := rep.Marshal(serial)
	_, _ = w.Write(b)
}

type openFDRecorder struct {
	mu          sync.Mutex
	openedPaths []string
	openCount   int
	closeCount  int
}

func (r *openFDRecorder) open(path string) (int, func(), error) {
	f, err := os.Open(path)
	if err != nil {
		return -1, nil, err
	}
	r.mu.Lock()
	r.openedPaths = append(r.openedPaths, path)
	r.openCount++
	r.mu.Unlock()
	closed := false
	return int(f.Fd()), func() {
		r.mu.Lock()
		if !closed {
			closed = true
			r.closeCount++
		}
		r.mu.Unlock()
		_ = f.Close()
	}, nil
}

func TestOpenURLPortalHTTPSReturnsImmediately(t *testing.T) {
	for _, rawURL := range []string{"https://example.com/path?a=1&b=2", "mailto:user@example.com"} {
		t.Run(rawURL, func(t *testing.T) {
			var called atomic.Bool
			var gotDest, gotPath, gotIface, gotMember, gotParent, gotURI, gotToken string
			var mu sync.Mutex

			conn := startFakeOpenPortalPipeBus(t, func(srv net.Conn, m *dbus.Message) {
				mu.Lock()
				gotDest = m.Dest
				gotPath = m.Path
				gotIface = m.Interface
				gotMember = m.Member
				if len(m.Body) >= 3 {
					gotParent, _ = m.Body[0].(string)
					gotURI, _ = m.Body[1].(string)
					opts := portal.DictToMap(m.Body[2])
					gotToken, _ = opts["handle_token"].Val.(string)
				}
				mu.Unlock()
				called.Store(true)
				// Return request handle ONLY; never emit Request.Response to prove immediate return.
				openReplyReturn(srv, 10, m.Serial, "o", portal.RequestPath(":1.42", gotToken))
			})

			if err := openURLPortalWithConn(context.Background(), conn, rawURL, nil); err != nil {
				t.Fatalf("openURLPortalWithConn(%q): %v", rawURL, err)
			}
			if !called.Load() {
				t.Fatal("portal OpenURI was not called")
			}
			mu.Lock()
			defer mu.Unlock()
			if gotDest != portal.Dest || gotPath != portal.Path || gotIface != portal.OpenURIInterface || gotMember != "OpenURI" {
				t.Fatalf("got call (%q, %q, %q, %q), want OpenURI.OpenURI", gotDest, gotPath, gotIface, gotMember)
			}
			if gotParent != "" || gotURI != rawURL {
				t.Fatalf("got args (%q, %q), want (\"\", %q)", gotParent, gotURI, rawURL)
			}
			if !strings.HasPrefix(gotToken, "ggui_") {
				t.Fatalf("handle_token = %q, want ggui_ prefix", gotToken)
			}
		})
	}
}

func TestOpenURLPortalLocalFileRequiresUnixFD(t *testing.T) {
	conn := startFakeOpenPortalPipeBus(t, func(srv net.Conn, m *dbus.Message) {
		t.Errorf("unexpected portal call %s.%s when UNIX FD is unsupported", m.Interface, m.Member)
	})
	rec := &openFDRecorder{}
	for _, raw := range []string{"/tmp/example.txt", "file:///tmp/example.txt"} {
		err := openURLPortalWithConn(context.Background(), conn, raw, rec.open)
		if !errors.Is(err, dbus.ErrUnixFDUnsupported) {
			t.Fatalf("openURLPortalWithConn(%q) = %v, want ErrUnixFDUnsupported", raw, err)
		}
	}
}

func TestOpenURLPortalLocalFileOverUnixSocket(t *testing.T) {
	dir := t.TempDir()
	samplePath := filepath.Join(dir, "100% a,b c.txt")
	if err := os.WriteFile(samplePath, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	fileURI := (&url.URL{Scheme: "file", Path: samplePath}).String()
	localhostURI := (&url.URL{Scheme: "file", Host: "localhost", Path: samplePath}).String()

	for _, tc := range []struct {
		name   string
		rawURL string
	}{
		{"raw path", samplePath},
		{"file URI", fileURI},
		{"file localhost URI", localhostURI},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var (
				mu         sync.Mutex
				gotMember  string
				gotIface   string
				gotParent  string
				gotFDIdx   dbus.UnixFD
				gotFDIdxOK bool
				gotToken   string
				gotOOB     bool
			)
			conn := startFakeOpenPortalUnixBus(t, true, func(srv *net.UnixConn, m *dbus.Message, oob bool) {
				mu.Lock()
				gotIface = m.Interface
				gotMember = m.Member
				gotOOB = oob
				if len(m.Body) >= 3 {
					gotParent, _ = m.Body[0].(string)
					gotFDIdx, gotFDIdxOK = m.Body[1].(dbus.UnixFD)
					opts := portal.DictToMap(m.Body[2])
					gotToken, _ = opts["handle_token"].Val.(string)
				}
				mu.Unlock()
				// Return handle only; do not emit Request.Response.
				openReplyReturn(srv, 20, m.Serial, "o", portal.RequestPath(":1.42", gotToken))
			})
			if !conn.SupportsUnixFD() {
				t.Fatal("SupportsUnixFD() = false, want true")
			}

			rec := &openFDRecorder{}
			if err := openURLPortalWithConn(context.Background(), conn, tc.rawURL, rec.open); err != nil {
				t.Fatalf("openURLPortalWithConn(%q): %v", tc.rawURL, err)
			}

			mu.Lock()
			defer mu.Unlock()
			if gotIface != portal.OpenURIInterface || gotMember != "OpenFile" {
				t.Fatalf("called %s.%s, want %s.OpenFile", gotIface, gotMember, portal.OpenURIInterface)
			}
			if gotParent != "" || !gotFDIdxOK || gotFDIdx != dbus.UnixFD(0) {
				t.Fatalf("OpenFile args = (%q, %d, ok=%v), want (\"\", 0, ok=true)", gotParent, gotFDIdx, gotFDIdxOK)
			}
			if !strings.HasPrefix(gotToken, "ggui_") {
				t.Fatalf("handle_token = %q, want ggui_ prefix", gotToken)
			}
			if !gotOOB {
				t.Fatal("expected SCM_RIGHTS FD control message on Unix socket")
			}
			if len(rec.openedPaths) != 1 || rec.openedPaths[0] != samplePath {
				t.Fatalf("openedPaths = %v, want [%q]", rec.openedPaths, samplePath)
			}
			if rec.openCount != 1 || rec.closeCount != 1 {
				t.Fatalf("FD open/close counts = %d/%d, want 1/1", rec.openCount, rec.closeCount)
			}
		})
	}
}

func TestOpenURLPortalNonLocalFileURIRejected(t *testing.T) {
	conn := startFakeOpenPortalPipeBus(t, func(srv net.Conn, m *dbus.Message) {
		t.Errorf("unexpected portal call %s.%s", m.Interface, m.Member)
	})
	if err := openURLPortalWithConn(context.Background(), conn, "file://otherhost/tmp/a.txt", nil); err == nil {
		t.Fatal("expected error for non-local file:// URI, got nil")
	}
}

func TestRevealPortalUsesOpenDirectoryWhenSupported(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "a,b c.txt")
	if err := os.WriteFile(target, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}

	var (
		mu             sync.Mutex
		versionQueried bool
		openDirCalled  bool
		showItemsCalls int
		gotParent      string
		gotFDIdx       dbus.UnixFD
		gotFDIdxOK     bool
		gotToken       string
		gotOOB         bool
	)
	conn := startFakeOpenPortalUnixBus(t, true, func(srv *net.UnixConn, m *dbus.Message, oob bool) {
		switch {
		case m.Interface == portal.PropertiesInterface && m.Member == "Get":
			iface, _ := m.Body[0].(string)
			prop, _ := m.Body[1].(string)
			if iface == portal.OpenURIInterface && prop == "version" {
				mu.Lock()
				versionQueried = true
				mu.Unlock()
				openReplyReturn(srv, 30, m.Serial, "v", dbus.Variant{Sig: "u", Val: uint32(3)})
				return
			}
			openReplyError(srv, 31, m.Serial, "org.freedesktop.DBus.Error.UnknownProperty", "unknown")
		case m.Interface == portal.OpenURIInterface && m.Member == "OpenDirectory":
			mu.Lock()
			openDirCalled = true
			gotOOB = oob
			gotParent, _ = m.Body[0].(string)
			gotFDIdx, gotFDIdxOK = m.Body[1].(dbus.UnixFD)
			opts := portal.DictToMap(m.Body[2])
			gotToken, _ = opts["handle_token"].Val.(string)
			handle := portal.RequestPath(":1.42", gotToken)
			mu.Unlock()
			openReplyReturn(srv, 32, m.Serial, "o", handle)
			openEmitResponse(srv, 33, handle, portal.ResponseSuccess)
		case m.Interface == portal.FileManagerInterface && m.Member == "ShowItems":
			mu.Lock()
			showItemsCalls++
			mu.Unlock()
			openReplyReturn(srv, 34, m.Serial, "")
		}
	})

	rec := &openFDRecorder{}
	if err := revealPortalWithConn(context.Background(), conn, target, rec.open); err != nil {
		t.Fatalf("revealPortalWithConn: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !versionQueried {
		t.Fatal("expected OpenURI version query")
	}
	if !openDirCalled {
		t.Fatal("expected OpenURI.OpenDirectory call")
	}
	if showItemsCalls != 0 {
		t.Fatalf("ShowItems called %d times, want 0", showItemsCalls)
	}
	if gotParent != "" || !gotFDIdxOK || gotFDIdx != dbus.UnixFD(0) || !strings.HasPrefix(gotToken, "ggui_") {
		t.Fatalf("unexpected OpenDirectory args: parent=%q fd=%d ok=%v token=%q", gotParent, gotFDIdx, gotFDIdxOK, gotToken)
	}
	if !gotOOB {
		t.Fatal("expected SCM_RIGHTS FD control message for OpenDirectory")
	}
	if rec.openCount != 1 || rec.closeCount != 1 {
		t.Fatalf("FD open/close counts = %d/%d, want 1/1", rec.openCount, rec.closeCount)
	}
}

func TestRevealPortalFallsBackToFileManagerShowItems(t *testing.T) {
	const target = "/tmp/dir/a,b c.txt"
	const wantURI = "file:///tmp/dir/a,b%20c.txt" // literal comma, NO dbus-send %2C hack

	t.Run("no unix FD support", func(t *testing.T) {
		var (
			mu          sync.Mutex
			gotDest     string
			gotPath     string
			gotIface    string
			gotMember   string
			gotURIs     []any
			gotStartup  string
			openDirSeen bool
		)
		conn := startFakeOpenPortalPipeBus(t, func(srv net.Conn, m *dbus.Message) {
			mu.Lock()
			if m.Member == "OpenDirectory" {
				openDirSeen = true
			}
			if m.Interface == portal.FileManagerInterface && m.Member == "ShowItems" {
				gotDest = m.Dest
				gotPath = m.Path
				gotIface = m.Interface
				gotMember = m.Member
				gotURIs, _ = m.Body[0].([]any)
				gotStartup, _ = m.Body[1].(string)
				mu.Unlock()
				openReplyReturn(srv, 40, m.Serial, "")
				return
			}
			mu.Unlock()
			openReplyError(srv, 41, m.Serial, "org.freedesktop.DBus.Error.UnknownMethod", "unexpected")
		})

		if err := revealPortalWithConn(context.Background(), conn, target, nil); err != nil {
			t.Fatalf("revealPortalWithConn: %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if openDirSeen {
			t.Fatal("OpenDirectory should not be called without UNIX FD support")
		}
		if gotDest != portal.FileManagerDest || gotPath != portal.FileManagerPath || gotIface != portal.FileManagerInterface || gotMember != "ShowItems" {
			t.Fatalf("got call (%q, %q, %q, %q), want FileManager1.ShowItems", gotDest, gotPath, gotIface, gotMember)
		}
		if len(gotURIs) != 1 || gotURIs[0] != wantURI || gotStartup != "" {
			t.Fatalf("ShowItems args = (%#v, %q), want ([%q], \"\")", gotURIs, gotStartup, wantURI)
		}
	})

	t.Run("portal OpenURI version < 3", func(t *testing.T) {
		var (
			mu          sync.Mutex
			openDirSeen bool
			gotURIs     []any
			gotStartup  string
		)
		conn := startFakeOpenPortalUnixBus(t, true, func(srv *net.UnixConn, m *dbus.Message, _ bool) {
			switch {
			case m.Interface == portal.PropertiesInterface && m.Member == "Get":
				openReplyReturn(srv, 50, m.Serial, "v", dbus.Variant{Sig: "u", Val: uint32(2)})
			case m.Interface == portal.OpenURIInterface && m.Member == "OpenDirectory":
				mu.Lock()
				openDirSeen = true
				mu.Unlock()
				openReplyError(srv, 51, m.Serial, "org.freedesktop.DBus.Error.UnknownMethod", "no v3")
			case m.Interface == portal.FileManagerInterface && m.Member == "ShowItems":
				mu.Lock()
				gotURIs, _ = m.Body[0].([]any)
				gotStartup, _ = m.Body[1].(string)
				mu.Unlock()
				openReplyReturn(srv, 52, m.Serial, "")
			}
		})

		rec := &openFDRecorder{}
		if err := revealPortalWithConn(context.Background(), conn, target, rec.open); err != nil {
			t.Fatalf("revealPortalWithConn: %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if openDirSeen {
			t.Fatal("OpenDirectory must not be called when OpenURI version < 3")
		}
		if len(gotURIs) != 1 || gotURIs[0] != wantURI || gotStartup != "" {
			t.Fatalf("ShowItems args = (%#v, %q), want ([%q], \"\")", gotURIs, gotStartup, wantURI)
		}
		if rec.openCount != 0 {
			t.Fatalf("openFD should not be called when version < 3, got %d", rec.openCount)
		}
	})

	t.Run("OpenDirectory unavailable error falls back to ShowItems", func(t *testing.T) {
		dir := t.TempDir()
		realTarget := filepath.Join(dir, "a,b c.txt")
		if err := os.WriteFile(realTarget, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		wantRealURI := (&url.URL{Scheme: "file", Path: realTarget}).String()

		var (
			mu          sync.Mutex
			openDirSeen bool
			gotURIs     []any
		)
		conn := startFakeOpenPortalUnixBus(t, true, func(srv *net.UnixConn, m *dbus.Message, _ bool) {
			switch {
			case m.Interface == portal.PropertiesInterface && m.Member == "Get":
				openReplyReturn(srv, 60, m.Serial, "v", dbus.Variant{Sig: "u", Val: uint32(4)})
			case m.Interface == portal.OpenURIInterface && m.Member == "OpenDirectory":
				mu.Lock()
				openDirSeen = true
				mu.Unlock()
				openReplyError(srv, 61, m.Serial, "org.freedesktop.DBus.Error.UnknownMethod", "unsupported")
			case m.Interface == portal.FileManagerInterface && m.Member == "ShowItems":
				mu.Lock()
				gotURIs, _ = m.Body[0].([]any)
				mu.Unlock()
				openReplyReturn(srv, 62, m.Serial, "")
			}
		})

		rec := &openFDRecorder{}
		if err := revealPortalWithConn(context.Background(), conn, realTarget, rec.open); err != nil {
			t.Fatalf("revealPortalWithConn: %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if !openDirSeen {
			t.Fatal("expected OpenDirectory attempt before ShowItems fallback")
		}
		if len(gotURIs) != 1 || gotURIs[0] != wantRealURI {
			t.Fatalf("ShowItems URIs = %#v, want [%q]", gotURIs, wantRealURI)
		}
		if rec.openCount != 1 || rec.closeCount != 1 {
			t.Fatalf("FD open/close counts = %d/%d, want 1/1", rec.openCount, rec.closeCount)
		}
	})

	t.Run("OpenDirectory policy denial (NotAllowed) does NOT fall back to ShowItems", func(t *testing.T) {
		dir := t.TempDir()
		realTarget := filepath.Join(dir, "locked.txt")
		if err := os.WriteFile(realTarget, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}

		var showItemsCalled atomic.Bool
		conn := startFakeOpenPortalUnixBus(t, true, func(srv *net.UnixConn, m *dbus.Message, _ bool) {
			switch {
			case m.Interface == portal.PropertiesInterface && m.Member == "Get":
				openReplyReturn(srv, 63, m.Serial, "v", dbus.Variant{Sig: "u", Val: uint32(4)})
			case m.Interface == portal.OpenURIInterface && m.Member == "OpenDirectory":
				openReplyError(srv, 64, m.Serial, "org.freedesktop.portal.Error.NotAllowed", "disabled by policy")
			case m.Interface == portal.FileManagerInterface && m.Member == "ShowItems":
				showItemsCalled.Store(true)
				openReplyReturn(srv, 65, m.Serial, "")
			}
		})

		rec := &openFDRecorder{}
		err := revealPortalWithConn(context.Background(), conn, realTarget, rec.open)
		if err == nil || !portal.IsDenied(err) {
			t.Fatalf("revealPortalWithConn = %v, want portal policy denial", err)
		}
		if showItemsCalled.Load() {
			t.Fatal("ShowItems must NOT be called when portal returned NotAllowed")
		}
		if canFallbackOpenPortal(err) {
			t.Fatal("canFallbackOpenPortal(NotAllowed) = true, want false")
		}
	})

	t.Run("live symlink skips OpenDirectory and uses FileManager1.ShowItems", func(t *testing.T) {
		dir := t.TempDir()
		targetFile := filepath.Join(dir, "target.txt")
		if err := os.WriteFile(targetFile, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		linkPath := filepath.Join(dir, "link-to-target")
		if err := os.Symlink(targetFile, linkPath); err != nil {
			t.Skipf("symlink unsupported: %v", err)
		}
		wantLinkURI := (&url.URL{Scheme: "file", Path: linkPath}).String()

		var (
			mu          sync.Mutex
			openDirSeen bool
			gotURIs     []any
		)
		conn := startFakeOpenPortalUnixBus(t, true, func(srv *net.UnixConn, m *dbus.Message, _ bool) {
			switch {
			case m.Interface == portal.PropertiesInterface && m.Member == "Get":
				openReplyReturn(srv, 66, m.Serial, "v", dbus.Variant{Sig: "u", Val: uint32(4)})
			case m.Interface == portal.OpenURIInterface && m.Member == "OpenDirectory":
				mu.Lock()
				openDirSeen = true
				mu.Unlock()
				openReplyReturn(srv, 67, m.Serial, "o", "/unused")
			case m.Interface == portal.FileManagerInterface && m.Member == "ShowItems":
				mu.Lock()
				gotURIs, _ = m.Body[0].([]any)
				mu.Unlock()
				openReplyReturn(srv, 68, m.Serial, "")
			}
		})

		rec := &openFDRecorder{}
		if err := revealPortalWithConn(context.Background(), conn, linkPath, rec.open); err != nil {
			t.Fatalf("revealPortalWithConn(symlink): %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if openDirSeen || rec.openCount != 0 {
			t.Fatalf("symlink Reveal must skip OpenDirectory (openDirSeen=%v, openCount=%d)", openDirSeen, rec.openCount)
		}
		if len(gotURIs) != 1 || gotURIs[0] != wantLinkURI {
			t.Fatalf("ShowItems URIs = %#v, want [%q]", gotURIs, wantLinkURI)
		}
	})
}

func TestOpenPortalCanFallbackPolicy(t *testing.T) {
	noFallback := []error{
		&dbus.RemoteError{Name: "org.freedesktop.portal.Error.NotAllowed", Message: "locked down"},
		&dbus.RemoteError{Name: "org.freedesktop.portal.Error.Cancelled", Message: "cancelled"},
		&dbus.RemoteError{Name: "org.freedesktop.DBus.Error.AccessDenied", Message: "denied"},
		&dbus.RemoteError{Name: "org.freedesktop.DBus.Error.InteractiveAuthorizationRequired", Message: "auth"},
		ErrCanceled,
		context.Canceled,
		errInvalidLocalFileURI,
		os.ErrNotExist,
	}
	for _, err := range noFallback {
		if canFallbackOpenPortal(err) {
			t.Errorf("canFallbackOpenPortal(%v) = true, want false", err)
		}
	}
	allowFallback := []error{
		portal.ErrUnavailable,
		&dbus.RemoteError{Name: "org.freedesktop.DBus.Error.ServiceUnknown"},
		&dbus.RemoteError{Name: "org.freedesktop.DBus.Error.UnknownMethod"},
		&dbus.RemoteError{Name: "org.freedesktop.DBus.Error.TimedOut"},
		dbus.ErrUnixFDUnsupported,
		context.DeadlineExceeded,
	}
	for _, err := range allowFallback {
		if !canFallbackOpenPortal(err) {
			t.Errorf("canFallbackOpenPortal(%v) = false, want true", err)
		}
	}
}

func TestRevealPortalBothFailReturnsError(t *testing.T) {
	conn := startFakeOpenPortalPipeBus(t, func(srv net.Conn, m *dbus.Message) {
		openReplyError(srv, 70, m.Serial, "org.freedesktop.DBus.Error.ServiceUnknown", "no service")
	})

	err := revealPortalWithConn(context.Background(), conn, "/tmp/dir/a,b.txt", nil)
	if err == nil {
		t.Fatal("expected error when both OpenDirectory and FileManager1.ShowItems fail")
	}
	var re *dbus.RemoteError
	if !errors.As(err, &re) || re.Name != "org.freedesktop.DBus.Error.ServiceUnknown" {
		t.Fatalf("err = %v, want RemoteError ServiceUnknown", err)
	}
}

func TestOpenPortalURLClassification(t *testing.T) {
	schemeCases := []struct {
		raw  string
		want bool
	}{
		{"https://example.com", true},
		{"http://localhost:8080/foo", true},
		{"mailto:alice@example.com", true},
		{"custom+app://open/1", true},
		{"file:///tmp/a.txt", false},
		{"FILE:///tmp/a.txt", false},
		{"/tmp/a.txt", false},
		{"/tmp/a:b.txt", false},
		{"./relative/file.txt", false},
		{"/tmp/100%real.txt", false},
	}
	for _, tc := range schemeCases {
		if got := hasNonFileScheme(tc.raw); got != tc.want {
			t.Errorf("hasNonFileScheme(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}

	pathCases := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{"file:///tmp/a%2Cb%20c.txt", "/tmp/a,b c.txt", false},
		{"file://localhost/tmp/doc.pdf", "/tmp/doc.pdf", false},
		{"file:/tmp/doc.pdf", "/tmp/doc.pdf", false},
		{"/tmp/100%20literal.txt", "/tmp/100%20literal.txt", false},
		{"./rel/file.txt", "./rel/file.txt", false},
		{"file://remote-host/tmp/doc.pdf", "", true},
		{"file://", "", true},
	}
	for _, tc := range pathCases {
		got, err := localPathFromURL(tc.raw)
		if (err != nil) != tc.wantErr {
			t.Errorf("localPathFromURL(%q) err = %v, wantErr = %v", tc.raw, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("localPathFromURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
