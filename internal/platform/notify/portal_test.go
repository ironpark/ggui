package notify

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

type fakePortalNotifyServer struct {
	mu            sync.Mutex
	version       uint32
	versionErr    *dbus.RemoteError
	ownerErr      *dbus.RemoteError
	addErr        *dbus.RemoteError
	removeErr     *dbus.RemoteError
	owner         string
	registeredIDs []string
	addedIDs      []string
	addedDicts    []map[string]dbus.Variant
	removedIDs    []string
	matchRules    []string
}

func startFakePortalNotifyBus(t *testing.T, srv *fakePortalNotifyServer) (*dbus.Conn, net.Conn) {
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
		replyErr := func(m *dbus.Message, re *dbus.RemoteError) {
			writeMsg(&dbus.Message{
				Type:        dbus.MsgError,
				ReplySerial: m.Serial,
				ErrorName:   re.Name,
				Sig:         "s",
				Body:        []any{re.Message},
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
			switch m.Interface {
			case portal.DBusInterface:
				switch m.Member {
				case "Hello":
					reply(m, portal.DBusDest, "s", ":1.42")
				case "AddMatch":
					if len(m.Body) > 0 {
						if rule, ok := m.Body[0].(string); ok {
							srv.mu.Lock()
							srv.matchRules = append(srv.matchRules, rule)
							srv.mu.Unlock()
						}
					}
					reply(m, portal.DBusDest, "")
				case "RemoveMatch":
					reply(m, portal.DBusDest, "")
				case "GetNameOwner":
					srv.mu.Lock()
					owner := srv.owner
					ownerErr := srv.ownerErr
					srv.mu.Unlock()
					if ownerErr != nil {
						replyErr(m, ownerErr)
						continue
					}
					reply(m, portal.DBusDest, "s", owner)
				}
			case portal.PropertiesInterface:
				if m.Member == "Get" {
					srv.mu.Lock()
					ver := srv.version
					verErr := srv.versionErr
					owner := srv.owner
					srv.mu.Unlock()
					if verErr != nil {
						replyErr(m, verErr)
						continue
					}
					reply(m, owner, "v", dbus.Variant{Sig: "u", Val: ver})
				}
			case portal.RegistryInterface:
				if m.Member == "Register" && len(m.Body) > 0 {
					appID, _ := m.Body[0].(string)
					srv.mu.Lock()
					srv.registeredIDs = append(srv.registeredIDs, appID)
					owner := srv.owner
					srv.mu.Unlock()
					reply(m, owner, "")
				}
			case portal.NotificationInterface:
				srv.mu.Lock()
				owner := srv.owner
				addErr := srv.addErr
				removeErr := srv.removeErr
				switch m.Member {
				case "AddNotification":
					id, _ := m.Body[0].(string)
					dict := portal.DictToMap(m.Body[1])
					srv.addedIDs = append(srv.addedIDs, id)
					srv.addedDicts = append(srv.addedDicts, dict)
					srv.mu.Unlock()
					if addErr != nil {
						replyErr(m, addErr)
						continue
					}
					reply(m, owner, "")
				case "RemoveNotification":
					id, _ := m.Body[0].(string)
					srv.removedIDs = append(srv.removedIDs, id)
					srv.mu.Unlock()
					if removeErr != nil {
						replyErr(m, removeErr)
						continue
					}
					reply(m, owner, "")
				default:
					srv.mu.Unlock()
				}
			}
		}
	}()
	conn, err := dbus.NewConn(client, nil)
	if err != nil {
		t.Fatalf("dbus.NewConn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, server
}

func emitPortalActionInvoked(srv net.Conn, serial uint32, sender, id, action string) {
	sig := &dbus.Message{
		Type:      dbus.MsgSignal,
		Sender:    sender,
		Path:      portal.Path,
		Interface: portal.NotificationInterface,
		Member:    "ActionInvoked",
		Sig:       "ssav",
		Body:      []any{id, action, []any{}},
	}
	b, _ := sig.Marshal(serial)
	_, _ = srv.Write(b)
}

func emitPortalOwnerChanged(srv net.Conn, serial uint32, oldOwner, newOwner string) {
	sig := &dbus.Message{
		Type:      dbus.MsgSignal,
		Sender:    portal.DBusDest,
		Path:      portal.DBusPath,
		Interface: portal.DBusInterface,
		Member:    "NameOwnerChanged",
		Sig:       "sss",
		Body:      []any{portal.Dest, oldOwner, newOwner},
	}
	b, _ := sig.Marshal(serial)
	_, _ = srv.Write(b)
}

func TestPortalNotificationV1AndV2Fields(t *testing.T) {
	n := Notification{
		ID:       "chat-1",
		Title:    "Ada",
		Subtitle: "#general",
		Body:     "<b>raw & unescaped</b>",
		Sound:    false,
		Data:     "room/42",
		Actions: []Action{
			{ID: "reply", Title: "Reply", Foreground: true},
			{ID: "mute", Title: "Mute"},
		},
	}
	o := Options{AppID: "com.example.chat", Icon: "com.example.chat"}

	// Version 1 must NOT emit v2-only "sound" field.
	srv1 := &fakePortalNotifyServer{version: 1, owner: ":1.7"}
	conn1, _ := startFakePortalNotifyBus(t, srv1)
	p1, err := newPortalNotifier(context.Background(), conn1, o.AppID)
	if err != nil {
		t.Fatalf("newPortalNotifier(v1): %v", err)
	}
	if err := p1.post(context.Background(), n, o); err != nil {
		t.Fatalf("post(v1): %v", err)
	}
	srv1.mu.Lock()
	if len(srv1.addedIDs) != 1 || srv1.addedIDs[0] != p1.wireKey("chat-1") {
		t.Fatalf("v1 addedIDs = %v, want [%s]", srv1.addedIDs, p1.wireKey("chat-1"))
	}
	d1 := srv1.addedDicts[0]
	srv1.mu.Unlock()
	if d1["title"].Val != "Ada" {
		t.Errorf("title = %#v, want Ada", d1["title"])
	}
	if d1["body"].Val != "#general\n<b>raw & unescaped</b>" {
		t.Errorf("body = %#v (portal body must NOT be HTML-escaped)", d1["body"])
	}
	if d1["default-action"].Val != "default" {
		t.Errorf("default-action = %#v, want default", d1["default-action"])
	}
	if _, hasSound := d1["sound"]; hasSound {
		t.Errorf("v1 must NOT send v2-only sound field: %#v", d1["sound"])
	}
	// Verify icon (sv) inner tuple ("themed", ["com.example.chat"]).
	if d1["icon"].Sig != "(sv)" {
		t.Fatalf("icon sig = %q, want (sv)", d1["icon"].Sig)
	}
	iconTuple, _ := d1["icon"].Val.([]any)
	if len(iconTuple) != 2 || iconTuple[0] != "themed" {
		t.Fatalf("icon tuple = %#v, want [themed <as>]", iconTuple)
	}
	iconNames, _ := iconTuple[1].(dbus.Variant).Val.([]any)
	if len(iconNames) != 1 || iconNames[0] != "com.example.chat" {
		t.Fatalf("icon themed names = %#v, want [com.example.chat]", iconNames)
	}
	// Verify buttons aa{sv} contents.
	rawButtons, _ := d1["buttons"].Val.([]any)
	if len(rawButtons) != 2 {
		t.Fatalf("buttons len = %d, want 2", len(rawButtons))
	}
	b0 := portal.DictToMap(rawButtons[0])
	b1 := portal.DictToMap(rawButtons[1])
	if b0["label"].Val != "Reply" || b0["action"].Val != "ggui.reply" {
		t.Errorf("button[0] = %#v", b0)
	}
	if b1["label"].Val != "Mute" || b1["action"].Val != "ggui.mute" {
		t.Errorf("button[1] = %#v", b1)
	}

	// Version 2 emits "sound": "silent" / "default".
	srv2 := &fakePortalNotifyServer{version: 2, owner: ":1.8"}
	conn2, _ := startFakePortalNotifyBus(t, srv2)
	p2, err := newPortalNotifier(context.Background(), conn2, o.AppID)
	if err != nil {
		t.Fatalf("newPortalNotifier(v2): %v", err)
	}
	if err := p2.post(context.Background(), n, o); err != nil {
		t.Fatalf("post(v2 silent): %v", err)
	}
	n.Sound = true
	if err := p2.post(context.Background(), n, o); err != nil {
		t.Fatalf("post(v2 default): %v", err)
	}
	srv2.mu.Lock()
	if got := srv2.addedDicts[0]["sound"].Val; got != "silent" {
		t.Errorf("v2 Sound=false -> sound=%#v, want silent", got)
	}
	if got := srv2.addedDicts[1]["sound"].Val; got != "default" {
		t.Errorf("v2 Sound=true -> sound=%#v, want default", got)
	}
	srv2.mu.Unlock()
}

func TestPortalNotificationBroadcastIsolationOwnerRestartAndRollback(t *testing.T) {
	srv := &fakePortalNotifyServer{version: 2, owner: ":1.7"}
	conn, rawSrv := startFakePortalNotifyBus(t, srv)
	p, err := newPortalNotifier(context.Background(), conn, "com.example.app")
	if err != nil {
		t.Fatalf("newPortalNotifier: %v", err)
	}

	gotCh := make(chan Response, 8)
	unsub := conn.Subscribe(func(m *dbus.Message) {
		if resp, ok := p.handleSignal(m); ok {
			gotCh <- resp
		}
	})
	defer unsub()

	n := Notification{
		ID:    "msg-1",
		Title: "Original",
		Data:  "payload-v1",
		Actions: []Action{
			{ID: "open", Title: "Open", Foreground: true},
			{ID: "dismiss", Title: "Dismiss", Foreground: false},
		},
	}
	if err := p.post(context.Background(), n, Options{}); err != nil {
		t.Fatalf("post: %v", err)
	}
	wireID := p.wireKey("msg-1")

	// Failed replacement of the same ID must restore previous entry (payload-v1), NOT delete it!
	srv.mu.Lock()
	srv.addErr = &dbus.RemoteError{Name: "org.freedesktop.portal.Error.NotAllowed", Message: "denied"}
	srv.mu.Unlock()
	if err := p.post(context.Background(), Notification{ID: "msg-1", Title: "Broken", Data: "payload-v2"}, Options{}); !errors.Is(err, ErrDenied) {
		t.Fatalf("denied post err = %v, want ErrDenied", err)
	}
	srv.mu.Lock()
	srv.addErr = nil
	srv.mu.Unlock()

	// Spoofed sender must be ignored.
	emitPortalActionInvoked(rawSrv, 100, ":1.999", wireID, "ggui.open")
	// Broadcast ActionInvoked from another ggui app (different nonce, same logical ID "msg-1") must be ignored.
	emitPortalActionInvoked(rawSrv, 101, ":1.7", "ggui-deadbeefdeadbeef-id-msg-1", "default")
	// Genuine click on still-visible v1 notification must deliver payload-v1!
	emitPortalActionInvoked(rawSrv, 102, ":1.7", wireID, "ggui.dismiss")

	select {
	case r := <-gotCh:
		want := Response{ID: "msg-1", Data: "payload-v1", Action: "dismiss", Foreground: false}
		if r != want {
			t.Fatalf("got %+v, want %+v", r, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ActionInvoked after failed replacement rollback")
	}

	// Simulate xdg-desktop-portal restarting with a new unique bus name (:1.88).
	srv.mu.Lock()
	srv.owner = ":1.88"
	srv.mu.Unlock()
	emitPortalOwnerChanged(rawSrv, 103, ":1.7", ":1.88")

	// Wait briefly for NameOwnerChanged + background reinit to update owner & re-register host app.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		p.mu.Lock()
		curOwner := p.owner
		reinit := p.needReinit
		p.mu.Unlock()
		if curOwner == ":1.88" && !reinit {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Old owner (:1.7) must now be rejected; new owner (:1.88) must be accepted!
	emitPortalActionInvoked(rawSrv, 104, ":1.7", wireID, "default")
	emitPortalActionInvoked(rawSrv, 105, ":1.88", wireID, "default")
	select {
	case r := <-gotCh:
		want := Response{ID: "msg-1", Data: "payload-v1", Action: "", Foreground: true}
		if r != want {
			t.Fatalf("after restart got %+v, want %+v", r, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ActionInvoked from restarted portal owner :1.88")
	}

	// Remove failure must NOT forget the notification locally.
	srv.mu.Lock()
	srv.removeErr = &dbus.RemoteError{Name: "org.freedesktop.DBus.Error.Failed", Message: "boom"}
	srv.mu.Unlock()
	if err := p.remove(context.Background(), "msg-1"); err == nil {
		t.Fatal("expected error from failing RemoveNotification")
	}
	if _, ok := p.store.lookup(wireID); !ok {
		t.Fatal("failed RemoveNotification deleted local tracking entry")
	}

	// Successful Remove withdraws the notification and forgets it locally.
	srv.mu.Lock()
	srv.removeErr = nil
	srv.mu.Unlock()
	if err := p.remove(context.Background(), "msg-1"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	emitPortalActionInvoked(rawSrv, 106, ":1.88", wireID, "default")
	select {
	case r := <-gotCh:
		t.Fatalf("received response after RemoveNotification: %+v", r)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestPortalNotificationFailClosedWhenOwnerUnavailable(t *testing.T) {
	srv := &fakePortalNotifyServer{
		version:  2,
		ownerErr: &dbus.RemoteError{Name: "org.freedesktop.DBus.Error.NameHasNoOwner", Message: "no owner"},
	}
	conn, _ := startFakePortalNotifyBus(t, srv)
	if _, err := newPortalNotifier(context.Background(), conn, "com.example.app"); err == nil {
		t.Fatal("expected newPortalNotifier to fail closed when GetNameOwner fails")
	}
}

func TestPortalNotificationSentStoreBoundedAndRollback(t *testing.T) {
	var store portalSentStore
	for i := range maxPortalSent + 20 {
		k := "id-" + strconv.Itoa(i)
		store.put(k, fdSent{id: k})
	}
	if _, ok := store.lookup("id-0"); ok {
		t.Fatal("oldest entry was not evicted when exceeding maxPortalSent")
	}
	last := "id-" + strconv.Itoa(maxPortalSent+19)
	if _, ok := store.lookup(last); !ok {
		t.Fatalf("newest entry %q missing after eviction", last)
	}

	// Rollback of a replacement restores the previous entry.
	rb1 := store.put("x", fdSent{id: "x", data: "v1"})
	rb2 := store.put("x", fdSent{id: "x", data: "v2"})
	// Stale rollback does nothing.
	store.rollback("x", rb1)
	if got, ok := store.lookup("x"); !ok || got.data != "v2" {
		t.Fatalf("stale rollback altered entry: (%+v, %v)", got, ok)
	}
	// Matching rollback restores v1.
	store.rollback("x", rb2)
	if got, ok := store.lookup("x"); !ok || got.data != "v1" {
		t.Fatalf("replacement rollback did not restore v1: (%+v, %v)", got, ok)
	}
	// Rollback of initial insert removes it.
	store.rollback("x", rb1)
	if _, ok := store.lookup("x"); ok {
		t.Fatal("initial insert rollback did not delete entry")
	}
}

func TestPortalNotificationAnonymousIDsHaveDistinctNoncesAcrossRuns(t *testing.T) {
	srv := &fakePortalNotifyServer{version: 2, owner: ":1.7"}
	conn, _ := startFakePortalNotifyBus(t, srv)
	pA, err := newPortalNotifier(context.Background(), conn, "")
	if err != nil {
		t.Fatal(err)
	}
	pB, err := newPortalNotifier(context.Background(), conn, "")
	if err != nil {
		t.Fatal(err)
	}
	kA := pA.wireKey("")
	kB := pB.wireKey("")
	if kA == kB {
		t.Fatalf("two notifier instances generated identical anonymous wire key %q", kA)
	}
	if pA.wireKey("update") == pB.wireKey("update") {
		t.Fatalf("two notifier instances generated identical named wire key %q", pA.wireKey("update"))
	}
}
