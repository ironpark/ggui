//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package notify

import (
	"context"
	"fmt"
	"os"
	"slices"
	"sync"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

// Linux and the BSDs post to the freedesktop notification service, which
// the desktop runs on the user's session bus, through a connection of the
// package's own: see dbus_wire.go for why not a library. The service
// knows a notification by a number it hands back, which a later one
// replaces by and which its signals name.

// fdSent is what the app keeps of a notification the service shows: what
// a click on it is answered with.
type fdSent struct {
	id, data   string
	foreground []string // the actions that bring the app forward
}

// fdEarly holds signals that arrived for a notification number while a Notify
// call was still in flight (before post recorded the returned number in sent).
type fdEarly struct {
	closed  bool
	actions []string
}

const maxEarlySignals = 64

var fd struct {
	sync.Mutex
	conn     *dbus.Conn
	failed   error               // the reason the bus could not be reached
	markup   bool                // the service reads markup in the body
	ids      map[string]uint32   // a notification's ID to the service's number
	sent     map[uint32]fdSent   // the service's number to the notification
	inFlight int                 // active Notify calls awaiting their reply
	early    map[uint32]*fdEarly // signals received while inFlight > 0
}

func setup() {}

// busPath is the session bus's socket, or "".
func busPath() string { return sessionBusPath(os.Getenv, fileExists) }

func check() error {
	if busPath() == "" {
		return fmt.Errorf("%w: there is no D-Bus session bus", ErrUnavailable)
	}
	fd.Lock()
	defer fd.Unlock()
	if fd.failed != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, fd.failed)
	}
	return nil
}

// connect connects to the session bus, once it is first needed and again
// after a connection ended, and asks for the service's signals. A bus that
// cannot be reached is not tried again: Post says so from then on.
func connect() (*dbus.Conn, error) {
	fd.Lock()
	conn := fd.conn
	fd.Unlock()
	if conn != nil && conn.Err() == nil {
		return conn, nil
	}
	conn, err := dbus.Dial(busPath(), onSignal)
	if err != nil {
		fd.Lock()
		fd.failed = err
		fd.Unlock()
		return nil, fmt.Errorf("%w: the D-Bus session bus: %w", ErrUnavailable, err)
	}
	rule := "type='signal',sender='" + fdService + "',path='" + fdPath + "',interface='" + fdService + "'"
	if err := conn.AddMatch(context.Background(), rule); err != nil {
		conn.CloseWithError(err)
		return nil, err
	}
	markup := false
	if r, err := conn.Call(context.Background(), fdService, fdPath, fdService, "GetCapabilities", ""); err == nil && len(r.Body) == 1 {
		caps, _ := r.Body[0].([]any)
		markup = slices.Contains(caps, any("body-markup"))
	}
	fd.Lock()
	fd.conn, fd.failed, fd.markup = conn, nil, markup
	fd.ids, fd.sent = map[string]uint32{}, map[uint32]fdSent{}
	fd.early = nil
	fd.Unlock()
	return conn, nil
}

func post(n Notification) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	o := options()
	name := o.AppName
	if name == "" {
		name = o.AppID
	}
	fd.Lock()
	fo := fdOptions{appName: name, appID: o.AppID, icon: o.Icon, markup: fd.markup}
	if n.ID != "" {
		fo.replaces = fd.ids[n.ID]
	}
	fd.inFlight++
	fd.Unlock()
	r, err := conn.Call(context.Background(), fdService, fdPath, fdService, "Notify", fdNotify, notifyArgs(n, fo)...)
	if err != nil {
		failPost()
		return err
	}
	var num uint32
	if len(r.Body) == 1 {
		num, _ = r.Body[0].(uint32)
	}
	sent := fdSent{id: n.ID, data: n.Data, foreground: foregroundIDs(n.Actions)}
	if early := finishPost(fo, n, num, sent); early != nil {
		for _, key := range early.actions {
			deliverFDAction(sent, key)
		}
	}
	return nil
}

// failPost releases a Notify call that failed.
func failPost() {
	fd.Lock()
	fd.inFlight--
	if fd.inFlight == 0 {
		fd.early = nil
	}
	fd.Unlock()
}

// finishPost records the outcome of a Notify call under fd's lock and
// returns the early signals it consumed.
func finishPost(fo fdOptions, n Notification, num uint32, sent fdSent) *fdEarly {
	fd.Lock()
	defer fd.Unlock()
	fd.inFlight--
	var early *fdEarly
	if fd.early != nil {
		early = fd.early[num]
		delete(fd.early, num)
	}
	if fd.inFlight == 0 {
		fd.early = nil
	}
	if fo.replaces != 0 && fo.replaces != num {
		delete(fd.sent, fo.replaces)
	}
	if early != nil && early.closed {
		if n.ID != "" && fd.ids[n.ID] == fo.replaces {
			delete(fd.ids, n.ID)
		}
	} else {
		if n.ID != "" {
			fd.ids[n.ID] = num
		}
		fd.sent[num] = sent
	}
	return early
}

func remove(id string) {
	fd.Lock()
	num, ok := fd.ids[id]
	conn := fd.conn
	fd.Unlock()
	if !ok || conn == nil {
		return
	}
	if _, err := conn.Call(context.Background(), fdService, fdPath, fdService, "CloseNotification", "u", num); err != nil {
		Report(err)
	}
	fd.Lock()
	if fd.conn == conn && fd.ids[id] == num {
		delete(fd.ids, id)
		delete(fd.sent, num)
	}
	fd.Unlock()
}

// permission: the service asks nobody.
func permission(fn func(bool)) {
	_, err := connect()
	go fn(err == nil)
}

// onSignal follows the service's signals: ActionInvoked for a click,
// NotificationClosed for a notification that went, which this app then
// forgets.
func onSignal(m *dbus.Message) {
	if m.Type != dbus.MsgSignal || m.Path != fdPath || m.Interface != fdService || len(m.Body) != 2 {
		return
	}
	num, _ := m.Body[0].(uint32)
	s, ok := trackSignal(m, num)
	if m.Member != "ActionInvoked" || !ok {
		return
	}
	key, _ := m.Body[1].(string)
	deliverFDAction(s, key)
}

// trackSignal records m's signal under fd's lock: a sent notification
// that closed is forgotten, and a signal that came before its answer is
// kept as early. It returns the sent notification m names, if any.
func trackSignal(m *dbus.Message, num uint32) (fdSent, bool) {
	fd.Lock()
	defer fd.Unlock()
	s, ok := fd.sent[num]
	if ok {
		if m.Member == "NotificationClosed" {
			delete(fd.sent, num)
			if fd.ids[s.id] == num {
				delete(fd.ids, s.id)
			}
		}
	} else if fd.inFlight > 0 && (m.Member == "NotificationClosed" || m.Member == "ActionInvoked") {
		if fd.early == nil {
			fd.early = map[uint32]*fdEarly{}
		}
		e := fd.early[num]
		if e == nil && len(fd.early) < maxEarlySignals {
			e = &fdEarly{}
			fd.early[num] = e
		}
		if e != nil {
			if m.Member == "NotificationClosed" {
				e.closed = true
			} else if key, _ := m.Body[1].(string); key != "" {
				e.actions = append(e.actions, key)
			}
		}
	}
	return s, ok
}

func deliverFDAction(s fdSent, key string) {
	action, ok := fdAction(key)
	if !ok {
		return
	}
	respond(Response{ID: s.id, Data: s.data, Action: action, Foreground: action == "" || slices.Contains(s.foreground, action)})
}

// fileExists reports whether path names something.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
