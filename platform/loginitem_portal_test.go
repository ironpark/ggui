package platform

import (
	"bufio"
	"context"
	"errors"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

type fakeBackgroundServer struct {
	mu           sync.Mutex
	callErr      *dbus.RemoteError
	responseCode uint32
	respAuto     bool
	respBg       bool
	omitRespAuto bool

	gotParent  string
	gotOptions map[string]dbus.Variant
}

func startFakeBackgroundBus(t *testing.T, srv *fakeBackgroundServer) *dbus.Conn {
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
		writeMsg := func(m *dbus.Message) {
			seq++
			b, err := m.Marshal(seq)
			if err != nil {
				return
			}
			_, _ = server.Write(b)
		}
		reply := func(m *dbus.Message, sender, sig string, body ...any) {
			writeMsg(&dbus.Message{
				Type:        dbus.MsgReturn,
				Sender:      sender,
				ReplySerial: m.Serial,
				Sig:         sig,
				Body:        body,
			})
		}
		for {
			m, err := dbus.ReadMessage(r)
			if err != nil {
				return
			}
			if m.Type != dbus.MsgCall {
				continue
			}
			if m.Interface == portal.DBusInterface {
				switch m.Member {
				case "Hello":
					reply(m, portal.DBusDest, "s", ":1.42")
				case "AddMatch", "RemoveMatch":
					reply(m, portal.DBusDest, "")
				}
				continue
			}
			if m.Interface == portal.BackgroundInterface && m.Member == "RequestBackground" {
				parent, _ := m.Body[0].(string)
				opts := portal.DictToMap(m.Body[1])
				tok, _ := opts["handle_token"].Val.(string)
				handle := portal.RequestPath(":1.42", tok)

				srv.mu.Lock()
				srv.gotParent = parent
				srv.gotOptions = opts
				callErr := srv.callErr
				code := srv.responseCode
				respAuto := srv.respAuto
				respBg := srv.respBg
				omitAuto := srv.omitRespAuto
				srv.mu.Unlock()

				if callErr != nil {
					writeMsg(&dbus.Message{
						Type:        dbus.MsgError,
						Sender:      ":1.7",
						ReplySerial: m.Serial,
						ErrorName:   callErr.Name,
						Sig:         "s",
						Body:        []any{callErr.Message},
					})
					continue
				}
				reply(m, ":1.7", "o", handle)
				var res []dbus.DictEntry
				if !omitAuto {
					res = append(res,
						dbus.DictEntry{Key: "background", Val: dbus.Variant{Sig: "b", Val: respBg}},
						dbus.DictEntry{Key: "autostart", Val: dbus.Variant{Sig: "b", Val: respAuto}},
					)
				}
				writeMsg(&dbus.Message{
					Type:      dbus.MsgSignal,
					Sender:    ":1.7",
					Path:      handle,
					Interface: portal.RequestInterface,
					Member:    "Response",
					Sig:       "ua{sv}",
					Body:      []any{code, res},
				})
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

func TestSetOpenAtLoginPortal(t *testing.T) {
	t.Run("enable without args omits commandline", func(t *testing.T) {
		srv := &fakeBackgroundServer{responseCode: portal.ResponseSuccess, respBg: true, respAuto: true}
		conn := startFakeBackgroundBus(t, srv)

		if err := setOpenAtLoginPortal(context.Background(), conn, "", true, "/app/bin/editor", nil); err != nil {
			t.Fatalf("setOpenAtLoginPortal: %v", err)
		}
		if auto, _ := srv.gotOptions["autostart"].Val.(bool); !auto {
			t.Fatalf("autostart option = %#v, want true", srv.gotOptions["autostart"])
		}
		if _, has := srv.gotOptions["commandline"]; has {
			t.Fatalf("commandline should be omitted when args is empty: %#v", srv.gotOptions["commandline"])
		}
	})

	t.Run("enable with simple flags sends commandline", func(t *testing.T) {
		srv := &fakeBackgroundServer{responseCode: portal.ResponseSuccess, respBg: true, respAuto: true}
		conn := startFakeBackgroundBus(t, srv)

		if err := setOpenAtLoginPortal(context.Background(), conn, "", true, "/app/bin/editor", []string{"--hidden", "--mode=tray"}); err != nil {
			t.Fatalf("setOpenAtLoginPortal: %v", err)
		}
		rawCmd, _ := srv.gotOptions["commandline"].Val.([]any)
		var gotCmd []string
		for _, v := range rawCmd {
			gotCmd = append(gotCmd, v.(string))
		}
		want := []string{"/app/bin/editor", "--hidden", "--mode=tray"}
		if !slices.Equal(gotCmd, want) {
			t.Fatalf("commandline = %q, want %q", gotCmd, want)
		}
	})

	t.Run("disable sends autostart=false and succeeds when response autostart=false", func(t *testing.T) {
		srv := &fakeBackgroundServer{responseCode: portal.ResponseSuccess, respBg: false, respAuto: false}
		conn := startFakeBackgroundBus(t, srv)

		if err := setOpenAtLoginPortal(context.Background(), conn, "", false, "", nil); err != nil {
			t.Fatalf("setOpenAtLoginPortal(disable): %v", err)
		}
		if auto, ok := srv.gotOptions["autostart"].Val.(bool); !ok || auto {
			t.Fatalf("autostart option = %#v, want false", srv.gotOptions["autostart"])
		}
	})

	t.Run("disable fails when response omits autostart or still reports autostart=true", func(t *testing.T) {
		srvOmit := &fakeBackgroundServer{responseCode: portal.ResponseSuccess, omitRespAuto: true}
		connOmit := startFakeBackgroundBus(t, srvOmit)
		if err := setOpenAtLoginPortal(context.Background(), connOmit, "", false, "", nil); err == nil {
			t.Fatal("expected error when disable response omits autostart")
		}

		srvStillOn := &fakeBackgroundServer{responseCode: portal.ResponseSuccess, respBg: true, respAuto: true}
		connStillOn := startFakeBackgroundBus(t, srvStillOn)
		if err := setOpenAtLoginPortal(context.Background(), connStillOn, "", false, "", nil); err == nil {
			t.Fatal("expected error when disable response still reports autostart=true")
		}
	})

	t.Run("enable denied or ResponseEnded returns error", func(t *testing.T) {
		srvDenied := &fakeBackgroundServer{responseCode: portal.ResponseSuccess, respBg: true, respAuto: false}
		connDenied := startFakeBackgroundBus(t, srvDenied)
		if err := setOpenAtLoginPortal(context.Background(), connDenied, "", true, "/app/bin/editor", nil); err == nil {
			t.Fatal("expected error when portal returns autostart=false for enabled=true")
		}

		srvEnded := &fakeBackgroundServer{responseCode: portal.ResponseEnded}
		connEnded := startFakeBackgroundBus(t, srvEnded)
		if err := setOpenAtLoginPortal(context.Background(), connEnded, "", true, "/app/bin/editor", nil); err == nil || errors.Is(err, ErrCanceled) {
			t.Fatalf("ResponseEnded err = %v, want non-cancel error", err)
		}
	})

	t.Run("ResponseCancelled returns ErrCanceled", func(t *testing.T) {
		srv := &fakeBackgroundServer{responseCode: portal.ResponseCancelled}
		conn := startFakeBackgroundBus(t, srv)

		if err := setOpenAtLoginPortal(context.Background(), conn, "", true, "/app/bin/editor", nil); !errors.Is(err, ErrCanceled) {
			t.Fatalf("err = %v, want ErrCanceled", err)
		}
	})

	t.Run("unavailable portal maps to ErrUnsupported", func(t *testing.T) {
		srv := &fakeBackgroundServer{
			callErr: &dbus.RemoteError{Name: "org.freedesktop.DBus.Error.ServiceUnknown", Message: "missing"},
		}
		conn := startFakeBackgroundBus(t, srv)
		if err := setOpenAtLoginPortal(context.Background(), conn, "", true, "/app/bin/editor", nil); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("ServiceUnknown err = %v, want ErrUnsupported", err)
		}
		if err := setOpenAtLoginPortal(context.Background(), nil, "", true, "/app/bin/editor", nil); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("nil conn err = %v, want ErrUnsupported", err)
		}
	})

	t.Run("rejects unsafe executable or special-character args with ErrUnsupported", func(t *testing.T) {
		srv := &fakeBackgroundServer{responseCode: portal.ResponseSuccess, respAuto: true}
		conn := startFakeBackgroundBus(t, srv)

		for _, badExe := range []string{"", "--inject", "/app/my editor/bin"} {
			if err := setOpenAtLoginPortal(context.Background(), conn, "", true, badExe, []string{"--hidden"}); !errors.Is(err, ErrUnsupported) {
				t.Errorf("exe=%q: err = %v, want ErrUnsupported", badExe, err)
			}
		}
		for _, badArg := range []string{"", "Project One", `say "hi"`, "100%", "$HOME", `a\b`, "a\nb"} {
			if err := setOpenAtLoginPortal(context.Background(), conn, "", true, "/app/bin/editor", []string{badArg}); !errors.Is(err, ErrUnsupported) {
				t.Errorf("arg=%q: err = %v, want ErrUnsupported", badArg, err)
			}
		}
	})
}

func TestFreedesktopAutostartDirSnapAndHost(t *testing.T) {
	env := map[string]string{
		"XDG_CONFIG_HOME": "/home/me/.config",
		"SNAP_USER_DATA":  "/home/me/snap/myapp/42",
	}
	getenv := func(k string) string { return env[k] }

	// Confined Snap uses $SNAP_USER_DATA/.config/autostart even if XDG_CONFIG_HOME points to host.
	if got := freedesktopAutostartDir(true, getenv, "/home/me"); got != "/home/me/snap/myapp/42/.config/autostart" {
		t.Fatalf("snap dir = %q, want /home/me/snap/myapp/42/.config/autostart", got)
	}
	// Non-snap host ignores SNAP_USER_DATA and uses XDG_CONFIG_HOME.
	if got := freedesktopAutostartDir(false, getenv, "/home/me"); got != filepath.Join("/home/me/.config", "autostart") {
		t.Fatalf("host dir = %q, want /home/me/.config/autostart", got)
	}
}
