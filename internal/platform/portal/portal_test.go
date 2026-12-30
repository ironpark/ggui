package portal

import (
	"bufio"
	"context"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

func startFakePortalBus(t *testing.T, onCall func(srv net.Conn, m *dbus.Message)) (*dbus.Conn, net.Conn) {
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
		reply := func(m *dbus.Message, sig string, body ...any) {
			seq++
			rep := &dbus.Message{Type: dbus.MsgReturn, ReplySerial: m.Serial, Sig: sig, Body: body}
			b, _ := rep.Marshal(seq)
			_, _ = server.Write(b)
		}
		for {
			m, err := dbus.ReadMessage(r)
			if err != nil {
				return
			}
			if m.Type == dbus.MsgCall && m.Interface == "org.freedesktop.DBus" {
				switch m.Member {
				case "Hello":
					reply(m, "s", ":1.42")
				case "AddMatch", "RemoveMatch":
					reply(m, "")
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
		t.Fatalf("NewConn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, server
}

func emitResponse(srv net.Conn, serial uint32, sender, path string, code uint32, results []dbus.DictEntry) {
	sig := &dbus.Message{
		Type:      dbus.MsgSignal,
		Sender:    sender,
		Path:      path,
		Interface: RequestInterface,
		Member:    "Response",
		Sig:       "ua{sv}",
		Body:      []any{code, results},
	}
	b, _ := sig.Marshal(serial)
	_, _ = srv.Write(b)
}

func emitNameOwnerChanged(srv net.Conn, serial uint32, name, oldOwner, newOwner string) {
	sig := &dbus.Message{
		Type:      dbus.MsgSignal,
		Sender:    DBusDest,
		Path:      DBusPath,
		Interface: DBusInterface,
		Member:    "NameOwnerChanged",
		Sig:       "sss",
		Body:      []any{name, oldOwner, newOwner},
	}
	b, _ := sig.Marshal(serial)
	_, _ = srv.Write(b)
}

func TestRequestPathAndToken(t *testing.T) {
	if got := RequestPath(":1.42", "tok_1"); got != "/org/freedesktop/portal/desktop/request/1_42/tok_1" {
		t.Fatalf("RequestPath = %q", got)
	}
	a, b := NewToken(), NewToken()
	if a == "" || b == "" || a == b || !strings.HasPrefix(a, "ggui_") {
		t.Fatalf("unexpected tokens %q, %q", a, b)
	}
}

func TestCallRequestEarlyAndLegacyResponse(t *testing.T) {
	for _, tc := range []struct {
		name         string
		legacyHandle string
	}{
		{"early response on expected handle", ""},
		{"early response on legacy handle", "/org/freedesktop/portal/desktop/request/1_42/legacy_99"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn, _ := startFakePortalBus(t, func(srv net.Conn, m *dbus.Message) {
				if m.Member != "OpenFile" {
					return
				}
				opts := DictToMap(m.Body[2])
				tok, _ := opts["handle_token"].Val.(string)
				handle := tc.legacyHandle
				if handle == "" {
					handle = RequestPath(":1.42", tok)
				}
				// Emit a spoofed early Response from another peer first, then the genuine one.
				emitResponse(srv, 49, ":1.999", handle, ResponseCancelled, nil)
				emitResponse(srv, 50, ":1.7", handle, ResponseSuccess, []dbus.DictEntry{
					{Key: "uris", Val: dbus.Variant{Sig: "as", Val: []string{"file:///tmp/a.txt"}}},
				})
				rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: m.Serial, Sig: "o", Body: []any{handle}}
				b, _ := rep.Marshal(51)
				_, _ = srv.Write(b)
			})

			code, res, err := CallRequest(context.Background(), conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
				opts := []dbus.DictEntry{{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}}}
				return conn.Call(callCtx, Dest, Path, FileChooserInterface, "OpenFile", "ssa{sv}", "", "Open", opts)
			})
			if err != nil {
				t.Fatalf("CallRequest: %v", err)
			}
			if code != ResponseSuccess {
				t.Fatalf("code = %d, want 0 (spoofed sender must be ignored)", code)
			}
			uris, _ := res["uris"].Val.([]any)
			if len(uris) != 1 || uris[0] != "file:///tmp/a.txt" {
				t.Fatalf("uris = %#v, want [file:///tmp/a.txt]", uris)
			}
		})
	}
}

func TestCallRequestIgnoresSpoofedSenderAfterReply(t *testing.T) {
	conn, _ := startFakePortalBus(t, func(srv net.Conn, m *dbus.Message) {
		if m.Member != "OpenFile" {
			return
		}
		opts := DictToMap(m.Body[2])
		tok, _ := opts["handle_token"].Val.(string)
		handle := RequestPath(":1.42", tok)
		rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: m.Serial, Sig: "o", Body: []any{handle}}
		b, _ := rep.Marshal(52)
		_, _ = srv.Write(b)
		go func() {
			time.Sleep(15 * time.Millisecond)
			emitResponse(srv, 53, ":1.666", handle, ResponseCancelled, nil)
			time.Sleep(15 * time.Millisecond)
			emitResponse(srv, 54, ":1.7", handle, ResponseSuccess, []dbus.DictEntry{
				{Key: "uris", Val: dbus.Variant{Sig: "as", Val: []string{"file:///tmp/real.txt"}}},
			})
		}()
	})

	code, res, err := CallRequest(context.Background(), conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := []dbus.DictEntry{{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}}}
		return conn.Call(callCtx, Dest, Path, FileChooserInterface, "OpenFile", "ssa{sv}", "", "Open", opts)
	})
	if err != nil || code != ResponseSuccess {
		t.Fatalf("CallRequest = (%d, %v), want (0, nil)", code, err)
	}
	uris, _ := res["uris"].Val.([]any)
	if len(uris) != 1 || uris[0] != "file:///tmp/real.txt" {
		t.Fatalf("uris = %#v, want [file:///tmp/real.txt]", uris)
	}
}

func TestCallRequestUnblocksWhenPortalOwnerExits(t *testing.T) {
	conn, _ := startFakePortalBus(t, func(srv net.Conn, m *dbus.Message) {
		if m.Member != "OpenFile" {
			return
		}
		opts := DictToMap(m.Body[2])
		tok, _ := opts["handle_token"].Val.(string)
		handle := RequestPath(":1.42", tok)
		rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: m.Serial, Sig: "o", Body: []any{handle}}
		b, _ := rep.Marshal(55)
		_, _ = srv.Write(b)
		go func() {
			time.Sleep(20 * time.Millisecond)
			emitNameOwnerChanged(srv, 56, Dest, ":1.7", "")
		}()
	})

	_, _, err := CallRequest(context.Background(), conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := []dbus.DictEntry{{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}}}
		return conn.Call(callCtx, Dest, Path, FileChooserInterface, "OpenFile", "ssa{sv}", "", "Open", opts)
	})
	if err == nil || !strings.Contains(err.Error(), "exited") {
		t.Fatalf("CallRequest err = %v, want portal exited error", err)
	}
}

func TestCallRequestRejectsEmptyOrInvalidHandleReply(t *testing.T) {
	conn, _ := startFakePortalBus(t, func(srv net.Conn, m *dbus.Message) {
		if m.Member != "OpenFile" {
			return
		}
		rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: m.Serial, Sig: "u", Body: []any{uint32(123)}}
		b, _ := rep.Marshal(57)
		_, _ = srv.Write(b)
	})

	if _, _, err := CallRequest(context.Background(), conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := []dbus.DictEntry{{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}}}
		return conn.Call(callCtx, Dest, Path, FileChooserInterface, "OpenFile", "ssa{sv}", "", "Open", opts)
	}); err == nil {
		t.Fatal("expected error for non-string handle reply")
	}
}

func TestCallRequestCancelCallsCloseWithoutWaitingForResponse(t *testing.T) {
	var closed atomic.Bool
	conn, _ := startFakePortalBus(t, func(srv net.Conn, m *dbus.Message) {
		switch m.Member {
		case "OpenFile":
			opts := DictToMap(m.Body[2])
			tok, _ := opts["handle_token"].Val.(string)
			handle := RequestPath(":1.42", tok)
			rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: m.Serial, Sig: "o", Body: []any{handle}}
			b, _ := rep.Marshal(60)
			_, _ = srv.Write(b)
		case "Close":
			closed.Store(true)
			rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: m.Serial}
			b, _ := rep.Marshal(61)
			_, _ = srv.Write(b)
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()

	_, _, err := CallRequest(ctx, conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := []dbus.DictEntry{{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}}}
		return conn.Call(callCtx, Dest, Path, FileChooserInterface, "OpenFile", "ssa{sv}", "", "Open", opts)
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if !closed.Load() {
		t.Fatal("Request.Close() was not called when ctx was cancelled")
	}
}

func TestStartRequestWaitDetachedDoesNotSendCloseOnTimeout(t *testing.T) {
	var closed atomic.Bool
	conn, _ := startFakePortalBus(t, func(srv net.Conn, m *dbus.Message) {
		switch m.Member {
		case "OpenURI":
			opts := DictToMap(m.Body[2])
			tok, _ := opts["handle_token"].Val.(string)
			handle := RequestPath(":1.42", tok)
			rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: m.Serial, Sig: "o", Body: []any{handle}}
			b, _ := rep.Marshal(62)
			_, _ = srv.Write(b)
		case "Close":
			closed.Store(true)
			rep := &dbus.Message{Type: dbus.MsgReturn, Sender: ":1.7", ReplySerial: m.Serial}
			b, _ := rep.Marshal(63)
			_, _ = srv.Write(b)
		}
	})

	req, err := StartRequest(context.Background(), conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := []dbus.DictEntry{{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}}}
		return conn.Call(callCtx, Dest, Path, OpenURIInterface, "OpenURI", "ssa{sv}", "", "https://example.com", opts)
	})
	if err != nil {
		t.Fatalf("StartRequest: %v", err)
	}
	waitCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, _, err = req.WaitDetached(waitCtx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("WaitDetached err = %v, want DeadlineExceeded", err)
	}
	if closed.Load() {
		t.Fatal("WaitDetached must not call Request.Close on timeout")
	}
}

func TestVersionAndErrorClassification(t *testing.T) {
	conn, _ := startFakePortalBus(t, func(srv net.Conn, m *dbus.Message) {
		if m.Interface == PropertiesInterface && m.Member == "Get" {
			iface, _ := m.Body[0].(string)
			switch iface {
			case FileChooserInterface:
				rep := &dbus.Message{
					Type:        dbus.MsgReturn,
					ReplySerial: m.Serial,
					Sig:         "v",
					Body:        []any{dbus.Variant{Sig: "u", Val: uint32(4)}},
				}
				b, _ := rep.Marshal(70)
				_, _ = srv.Write(b)
			case "org.freedesktop.portal.GLibMissing":
				// GDBus returns InvalidArgs ("No such interface") for unregistered interfaces.
				rep := &dbus.Message{
					Type:        dbus.MsgError,
					ReplySerial: m.Serial,
					ErrorName:   "org.freedesktop.DBus.Error.InvalidArgs",
					Sig:         "s",
					Body:        []any{"No such interface"},
				}
				b, _ := rep.Marshal(71)
				_, _ = srv.Write(b)
			default:
				rep := &dbus.Message{
					Type:        dbus.MsgError,
					ReplySerial: m.Serial,
					ErrorName:   "org.freedesktop.DBus.Error.UnknownInterface",
					Sig:         "s",
					Body:        []any{"no such interface"},
				}
				b, _ := rep.Marshal(72)
				_, _ = srv.Write(b)
			}
		}
	})

	v, err := Version(context.Background(), conn, FileChooserInterface)
	if err != nil || v != 4 {
		t.Fatalf("Version(FileChooser) = (%d, %v), want (4, nil)", v, err)
	}
	if _, err := Version(context.Background(), conn, "org.freedesktop.portal.Missing"); !IsUnavailable(err) {
		t.Fatalf("expected IsUnavailable for UnknownInterface, got %v", err)
	}
	if _, err := Version(context.Background(), conn, "org.freedesktop.portal.GLibMissing"); !IsUnavailable(err) {
		t.Fatalf("expected IsUnavailable for GLib InvalidArgs on Version, got %v", err)
	}

	// Verify Spawn.*, TimedOut, NoReply are unavailable; InvalidArgs alone is NOT globally unavailable.
	for _, name := range []string{
		"org.freedesktop.DBus.Error.TimedOut",
		"org.freedesktop.DBus.Error.NoReply",
		"org.freedesktop.DBus.Error.Spawn.ExecFailed",
		"org.freedesktop.DBus.Error.Spawn.ChildExited",
	} {
		if !IsUnavailable(&dbus.RemoteError{Name: name}) {
			t.Errorf("IsUnavailable(%s) = false, want true", name)
		}
	}
	if IsUnavailable(&dbus.RemoteError{Name: "org.freedesktop.DBus.Error.InvalidArgs"}) {
		t.Error("global IsUnavailable(InvalidArgs) = true, want false")
	}

	for _, name := range []string{
		"org.freedesktop.portal.Error.NotAllowed",
		"org.freedesktop.portal.Error.Cancelled",
		"org.freedesktop.DBus.Error.AccessDenied",
		"org.freedesktop.DBus.Error.InteractiveAuthorizationRequired",
	} {
		err := &dbus.RemoteError{Name: name}
		if !IsDenied(err) {
			t.Errorf("IsDenied(%s) = false, want true", name)
		}
		if IsUnavailable(err) {
			t.Errorf("IsUnavailable(%s) = true, want false (policy denial must not trigger fallback)", name)
		}
	}
}

func TestInSandboxDetection(t *testing.T) {
	noFile := func(string) bool { return false }

	if inFlatpakWith(noFile) {
		t.Fatal("inFlatpakWith reported true without /.flatpak-info")
	}
	if !inFlatpakWith(func(p string) bool { return p == "/.flatpak-info" }) {
		t.Fatal("inFlatpakWith did not detect /.flatpak-info")
	}

	envOf := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	idEval := func(p string) (string, error) { return p, nil }
	strictYAML := func(string) ([]byte, error) {
		return []byte("name: myapp\nconfinement: strict\n"), nil
	}
	classicYAML := func(string) ([]byte, error) {
		return []byte("name: code\nconfinement: classic # ide\n"), nil
	}

	root := t.TempDir()
	snapDir := filepath.Join(root, "snap", "myapp", "42")
	snapExe := filepath.Join(snapDir, "bin", "myapp")
	varSnapDir := filepath.Join(root, "var", "lib", "snapd", "snap", "myapp", "42")
	varSnapExe := filepath.Join(varSnapDir, "bin", "myapp")
	codeSnapDir := filepath.Join(root, "snap", "code", "123")
	codeSnapExe := filepath.Join(codeSnapDir, "usr", "bin", "code")
	hostExe := filepath.Join(root, "usr", "local", "bin", "myapp")

	// Confined snap binary under $SNAP.
	if !inSnapWith(
		envOf(map[string]string{"SNAP": snapDir}),
		func() (string, error) { return snapExe, nil },
		idEval,
		strictYAML,
	) {
		t.Fatal("confined snap not detected")
	}

	// Symlinked /snap -> /var/lib/snapd/snap (Fedora/Arch).
	if !inSnapWith(
		envOf(map[string]string{"SNAP": snapDir}),
		func() (string, error) { return varSnapExe, nil },
		func(p string) (string, error) {
			if p == snapDir {
				return varSnapDir, nil
			}
			return p, nil
		},
		strictYAML,
	) {
		t.Fatal("confined snap behind /snap symlink not detected")
	}

	// Host process spawned from a Snap terminal (inherited SNAP env, executable outside $SNAP).
	if inSnapWith(
		envOf(map[string]string{"SNAP": codeSnapDir}),
		func() (string, error) { return hostExe, nil },
		idEval,
		strictYAML,
	) {
		t.Fatal("host binary inheriting SNAP env falsely detected as snap sandbox")
	}

	// Classic snap must NOT be treated as confined sandbox.
	if inSnapWith(
		envOf(map[string]string{"SNAP": codeSnapDir}),
		func() (string, error) { return codeSnapExe, nil },
		idEval,
		classicYAML,
	) {
		t.Fatal("classic snap falsely detected as confined sandbox")
	}

	// Relative SNAP value must be ignored.
	if inSnapWith(
		envOf(map[string]string{"SNAP": "relative/snap"}),
		func() (string, error) { return "relative/snap/bin/app", nil },
		idEval,
		strictYAML,
	) {
		t.Fatal("relative SNAP env falsely detected as snap sandbox")
	}
}
