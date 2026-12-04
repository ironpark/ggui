package platform

import (
	"bufio"
	"errors"
	"net"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

func TestPreventSleepDarwin(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS IOKit PreventSleep test runs on darwin")
	}
	t.Parallel()

	for _, tc := range []struct {
		name   string
		kind   SleepKind
		reason string
	}{
		{name: "idle_default_reason", kind: SleepIdle, reason: ""},
		{name: "idle_custom_reason", kind: SleepIdle, reason: "ggui unit test idle"},
		{name: "display_custom_reason", kind: SleepDisplay, reason: "ggui unit test display"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			release, err := PreventSleep(tc.kind, tc.reason)
			if err != nil {
				t.Fatalf("PreventSleep(%v, %q): %v", tc.kind, tc.reason, err)
			}
			if release == nil {
				t.Fatal("PreventSleep returned nil release function")
			}
			// Idempotent double-release and concurrent release must not panic.
			release()
			release()
			var wg sync.WaitGroup
			for range 4 {
				wg.Go(release)
			}
			wg.Wait()
		})
	}
}

// startFakeSleepBus starts a minimal in-memory D-Bus daemon over net.Pipe for
// cross-platform unit testing of preventSleepDBus.
func startFakeSleepBus(t *testing.T, onCall func(srv net.Conn, m *dbus.Message)) *dbus.Conn {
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
		var serial uint32 = 1
		for {
			m, err := dbus.ReadMessage(r)
			if err != nil {
				return
			}
			if m.Type == dbus.MsgCall && m.Member == "Hello" {
				rep := &dbus.Message{Type: dbus.MsgReturn, ReplySerial: m.Serial, Sig: "s", Body: []any{":1.42"}}
				serial++
				b, _ := rep.Marshal(serial)
				_, _ = server.Write(b)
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

func replyDBus(srv net.Conn, serial uint32, replyTo uint32, sig string, body ...any) {
	rep := &dbus.Message{
		Type:        dbus.MsgReturn,
		ReplySerial: replyTo,
		Sig:         sig,
		Body:        body,
	}
	b, _ := rep.Marshal(serial)
	_, _ = srv.Write(b)
}

func errorDBus(srv net.Conn, serial uint32, replyTo uint32, errName, msg string) {
	rep := &dbus.Message{
		Type:        dbus.MsgError,
		ReplySerial: replyTo,
		ErrorName:   errName,
		Sig:         "s",
		Body:        []any{msg},
	}
	b, _ := rep.Marshal(serial)
	_, _ = srv.Write(b)
}

func TestPreventSleepDBusPortal(t *testing.T) {
	t.Parallel()

	const reqPath = "/org/freedesktop/portal/desktop/request/1_42/req1"

	var (
		mu          sync.Mutex
		inhibitMsgs []*dbus.Message
		closedPaths []string
		srvSerial   uint32 = 10
	)
	conn := startFakeSleepBus(t, func(srv net.Conn, m *dbus.Message) {
		mu.Lock()
		srvSerial++
		s := srvSerial
		switch {
		case m.Interface == dbusPortalInhibit && m.Member == "Inhibit":
			inhibitMsgs = append(inhibitMsgs, m)
			mu.Unlock()
			replyDBus(srv, s, m.Serial, "o", reqPath)
		case m.Interface == dbusPortalRequest && m.Member == "Close":
			closedPaths = append(closedPaths, m.Path)
			mu.Unlock()
			replyDBus(srv, s, m.Serial, "")
		default:
			mu.Unlock()
			errorDBus(srv, s, m.Serial, "org.freedesktop.DBus.Error.UnknownMethod", "unexpected call")
		}
	})

	// SleepIdle -> flags = 8 (Idle).
	relIdle, err := preventSleepDBus(conn, SleepIdle, "demo", "rendering")
	if err != nil {
		t.Fatalf("preventSleepDBus(SleepIdle): %v", err)
	}
	relIdle()

	// SleepDisplay -> flags = 8|4 (Idle|Suspend).
	relDisp, err := preventSleepDBus(conn, SleepDisplay, "demo", "presenting")
	if err != nil {
		t.Fatalf("preventSleepDBus(SleepDisplay): %v", err)
	}
	relDisp()

	mu.Lock()
	defer mu.Unlock()
	if len(inhibitMsgs) != 2 {
		t.Fatalf("portal Inhibit calls = %d, want 2", len(inhibitMsgs))
	}
	if got := inhibitMsgs[0].Body[1].(uint32); got != dbusInhibitFlagIdle {
		t.Fatalf("SleepIdle portal flags = %d, want %d", got, dbusInhibitFlagIdle)
	}
	if got := inhibitMsgs[1].Body[1].(uint32); got != dbusInhibitFlagIdle|dbusInhibitFlagSusp {
		t.Fatalf("SleepDisplay portal flags = %d, want %d", got, dbusInhibitFlagIdle|dbusInhibitFlagSusp)
	}
	if len(closedPaths) != 2 || closedPaths[0] != reqPath || closedPaths[1] != reqPath {
		t.Fatalf("portal Request.Close paths = %v, want [%s %s]", closedPaths, reqPath, reqPath)
	}
}

func TestPreventSleepDBusGNOMEFallback(t *testing.T) {
	t.Parallel()

	var (
		mu          sync.Mutex
		uninhibited []uint32
		srvSerial   uint32 = 20
	)
	conn := startFakeSleepBus(t, func(srv net.Conn, m *dbus.Message) {
		mu.Lock()
		srvSerial++
		s := srvSerial
		mu.Unlock()
		switch {
		case m.Interface == dbusPortalInhibit:
			errorDBus(srv, s, m.Serial, "org.freedesktop.DBus.Error.ServiceUnknown", "no portal")
		case m.Interface == dbusGNOMEDest && m.Member == "Inhibit":
			replyDBus(srv, s, m.Serial, "u", uint32(777))
		case m.Interface == dbusGNOMEDest && m.Member == "Uninhibit":
			mu.Lock()
			uninhibited = append(uninhibited, m.Body[0].(uint32))
			mu.Unlock()
			replyDBus(srv, s, m.Serial, "")
		default:
			errorDBus(srv, s, m.Serial, "org.freedesktop.DBus.Error.UnknownMethod", "unexpected")
		}
	})

	release, err := preventSleepDBus(conn, SleepIdle, "myapp", "exporting")
	if err != nil {
		t.Fatalf("preventSleepDBus GNOME fallback: %v", err)
	}
	release()

	mu.Lock()
	defer mu.Unlock()
	if len(uninhibited) != 1 || uninhibited[0] != 777 {
		t.Fatalf("GNOME Uninhibit cookies = %v, want [777]", uninhibited)
	}
}

func TestPreventSleepDBusScreenSaverFallbackAndUnsupported(t *testing.T) {
	t.Parallel()

	var (
		mu             sync.Mutex
		ssInhibitCalls int
		ssUninhibited  []uint32
		srvSerial      uint32 = 30
	)
	conn := startFakeSleepBus(t, func(srv net.Conn, m *dbus.Message) {
		mu.Lock()
		srvSerial++
		s := srvSerial
		mu.Unlock()
		switch {
		case m.Interface == dbusPortalInhibit, m.Interface == dbusGNOMEDest:
			errorDBus(srv, s, m.Serial, "org.freedesktop.DBus.Error.ServiceUnknown", "unavailable")
		case m.Interface == dbusScreenSaverDest && m.Member == "Inhibit":
			mu.Lock()
			ssInhibitCalls++
			mu.Unlock()
			replyDBus(srv, s, m.Serial, "u", uint32(999))
		case m.Interface == dbusScreenSaverDest && m.Member == "UnInhibit":
			mu.Lock()
			ssUninhibited = append(ssUninhibited, m.Body[0].(uint32))
			mu.Unlock()
			replyDBus(srv, s, m.Serial, "")
		default:
			errorDBus(srv, s, m.Serial, "org.freedesktop.DBus.Error.UnknownMethod", "unexpected")
		}
	})

	// SleepIdle must NOT fall back to ScreenSaver; returns ErrUnsupported.
	if rel, err := preventSleepDBus(conn, SleepIdle, "myapp", "idle work"); !errors.Is(err, ErrUnsupported) || rel != nil {
		t.Fatalf("SleepIdle without portal/GNOME = (releaseNonNil=%v, err=%v), want (false, ErrUnsupported)", rel != nil, err)
	}
	mu.Lock()
	if ssInhibitCalls != 0 {
		mu.Unlock()
		t.Fatalf("SleepIdle unexpectedly called ScreenSaver.Inhibit %d times", ssInhibitCalls)
	}
	mu.Unlock()

	// SleepDisplay falls back to ScreenSaver.
	release, err := preventSleepDBus(conn, SleepDisplay, "myapp", "video playback")
	if err != nil {
		t.Fatalf("SleepDisplay ScreenSaver fallback: %v", err)
	}
	release()

	mu.Lock()
	defer mu.Unlock()
	if len(ssUninhibited) != 1 || ssUninhibited[0] != 999 {
		t.Fatalf("ScreenSaver UnInhibit cookies = %v, want [999]", ssUninhibited)
	}
}

func TestPreventSleepDBusAllFailReturnsUnsupported(t *testing.T) {
	t.Parallel()

	var srvSerial uint32 = 40
	conn := startFakeSleepBus(t, func(srv net.Conn, m *dbus.Message) {
		srvSerial++
		errorDBus(srv, srvSerial, m.Serial, "org.freedesktop.DBus.Error.ServiceUnknown", "none")
	})

	if rel, err := preventSleepDBus(conn, SleepDisplay, "myapp", "work"); !errors.Is(err, ErrUnsupported) || rel != nil {
		t.Fatalf("preventSleepDBus all-fail = (releaseNonNil=%v, err=%v), want (false, ErrUnsupported)", rel != nil, err)
	}
}
