//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package notify

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

// Linux and the BSDs post notifications over the user's D-Bus session bus,
// using org.freedesktop.portal.Notification inside Flatpak/Snap sandboxes
// (or when org.freedesktop.Notifications is unavailable) and the freedesktop
// Desktop Notifications service directly on unsandboxed hosts.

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
	portal   *portalNotifier     // non-nil when connected via org.freedesktop.portal.Notification
	markup   bool                // the freedesktop service reads markup in the body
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
// after a connection ended, and selects either org.freedesktop.portal.Notification
// or org.freedesktop.Notifications. A bus that cannot be reached is not tried
// again: Post says so from then on.
func connect() (*dbus.Conn, *portalNotifier, error) {
	fd.Lock()
	conn := fd.conn
	pn := fd.portal
	fd.Unlock()
	if conn != nil && conn.Err() == nil {
		return conn, pn, nil
	}
	conn, err := dbus.Dial(busPath(), onSignal)
	if err != nil {
		fd.Lock()
		fd.failed = err
		fd.Unlock()
		return nil, nil, fmt.Errorf("%w: the D-Bus session bus: %w", ErrUnavailable, err)
	}

	appID := options().AppID
	usePortal := func(p *portalNotifier) (*dbus.Conn, *portalNotifier, error) {
		fd.Lock()
		fd.conn, fd.failed, fd.portal, fd.markup = conn, nil, p, false
		fd.ids, fd.sent, fd.early = nil, nil, nil
		fd.Unlock()
		return conn, p, nil
	}
	useDirect := func(markup bool) (*dbus.Conn, *portalNotifier, error) {
		rule := "type='signal',sender='" + fdService + "',path='" + fdPath + "',interface='" + fdService + "'"
		matchCtx, cancel := context.WithTimeout(context.Background(), portal.DefaultCallTimeout)
		err := conn.AddMatch(matchCtx, rule)
		cancel()
		if err != nil {
			conn.CloseWithError(err)
			return nil, nil, wrapNotifyConnectErr(err)
		}
		fd.Lock()
		fd.conn, fd.failed, fd.portal, fd.markup = conn, nil, nil, markup
		fd.ids, fd.sent = map[string]uint32{}, map[uint32]fdSent{}
		fd.early = nil
		fd.Unlock()
		return conn, nil, nil
	}

	if portal.InSandbox() {
		p, perr := newPortalNotifier(context.Background(), conn, appID)
		if perr == nil {
			return usePortal(p)
		}
		if portal.IsDenied(perr) {
			conn.CloseWithError(perr)
			return nil, nil, fmt.Errorf("%w: %w", ErrDenied, perr)
		}
		if !portal.IsUnavailable(perr) {
			conn.CloseWithError(perr)
			return nil, nil, perr
		}
		// Portal is unavailable; try direct service once as a last resort.
		markup, capErr := probeFreeDesktopService(conn)
		if capErr != nil {
			conn.CloseWithError(capErr)
			return nil, nil, wrapNotifyConnectErr(capErr)
		}
		return useDirect(markup)
	}

	// Unsandboxed host: prefer direct org.freedesktop.Notifications and fall
	// back to org.freedesktop.portal.Notification only when direct is absent.
	markup, capErr := probeFreeDesktopService(conn)
	if capErr == nil {
		return useDirect(markup)
	}
	if portal.IsDenied(capErr) {
		conn.CloseWithError(capErr)
		return nil, nil, fmt.Errorf("%w: %w", ErrDenied, capErr)
	}
	if !portal.IsUnavailable(capErr) {
		conn.CloseWithError(capErr)
		return nil, nil, capErr
	}
	p, perr := newPortalNotifier(context.Background(), conn, appID)
	if perr == nil {
		return usePortal(p)
	}
	conn.CloseWithError(perr)
	return nil, nil, wrapNotifyConnectErr(perr)
}

func wrapNotifyConnectErr(err error) error {
	if portal.IsDenied(err) {
		return fmt.Errorf("%w: %w", ErrDenied, err)
	}
	if portal.IsUnavailable(err) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return err
}

func probeFreeDesktopService(conn *dbus.Conn) (markup bool, err error) {
	callCtx, cancel := context.WithTimeout(context.Background(), portal.DefaultCallTimeout)
	defer cancel()
	r, err := conn.Call(callCtx, fdService, fdPath, fdService, "GetCapabilities", "")
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return false, fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
		}
		return false, err
	}
	if len(r.Body) == 1 {
		caps, _ := r.Body[0].([]any)
		markup = slices.Contains(caps, any("body-markup"))
	}
	return markup, nil
}

func post(n Notification) error {
	conn, pn, err := connect()
	if err != nil {
		return err
	}
	o := options()
	if pn != nil {
		return pn.post(context.Background(), n, o)
	}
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
	pn := fd.portal
	num, ok := fd.ids[id]
	conn := fd.conn
	fd.Unlock()
	if pn != nil {
		if err := pn.remove(context.Background(), id); err != nil {
			Report(err)
		}
		return
	}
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
	_, _, err := connect()
	go fn(err == nil)
}

// onSignal follows the service's signals: ActionInvoked for a click,
// NotificationClosed for a notification that went, which this app then
// forgets.
func onSignal(m *dbus.Message) {
	if m == nil || m.Type != dbus.MsgSignal {
		return
	}
	fd.Lock()
	pn := fd.portal
	fd.Unlock()
	if pn != nil {
		if resp, ok := pn.handleSignal(m); ok {
			respond(resp)
		}
		return
	}
	if m.Path != fdPath || m.Interface != fdService || len(m.Body) != 2 {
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
