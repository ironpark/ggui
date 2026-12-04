//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package taskbar

import (
	"sync"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

var (
	fdMu            sync.Mutex
	fdConn          *dbus.Conn
	fdAppID         string
	fdBadge         string
	fdState         ProgressState
	fdValue         float64
	fdHasState      bool
	fdWatchingClose bool
)

func setAppID(id string) {
	fdMu.Lock()
	fdAppID = id
	fdMu.Unlock()
}

func setBadge(label string) {
	fdMu.Lock()
	fdBadge = label
	fdHasState = true
	appID, badge, state, value := fdAppID, fdBadge, fdState, fdValue
	fdMu.Unlock()
	sendFreedesktopUpdate(appID, badge, state, value)
}

func setSharedProgress(state ProgressState, value float64) {
	fdMu.Lock()
	fdState = state
	fdValue = value
	fdHasState = true
	appID, badge := fdAppID, fdBadge
	fdMu.Unlock()
	sendFreedesktopUpdate(appID, badge, state, value)
}

func setWindowProgress(uintptr, ProgressState, float64) {}
func windowOpened(uintptr, ProgressState, float64)      {}
func windowClosed(uintptr)                              {}

func getFreedesktopConn() *dbus.Conn {
	fdMu.Lock()
	c := fdConn
	fdMu.Unlock()
	if c != nil && c.Err() == nil {
		return c
	}

	fresh, err := dbus.DialSession(nil)
	if err != nil {
		return nil
	}

	fdMu.Lock()
	if fdConn != nil && fdConn.Err() == nil {
		existing := fdConn
		fdMu.Unlock()
		_ = fresh.Close()
		return existing
	}
	fdConn = fresh
	watch := !fdWatchingClose
	if watch {
		fdWatchingClose = true
	}
	fdMu.Unlock()

	if watch {
		go watchFreedesktopConn(fresh)
	}
	return fresh
}

func watchFreedesktopConn(c *dbus.Conn) {
	<-c.Done()
	fdMu.Lock()
	if fdConn == c {
		fdConn = nil
	}
	fdWatchingClose = false
	hasState := fdHasState
	appID, badge, state, value := fdAppID, fdBadge, fdState, fdValue
	fdMu.Unlock()

	// If the session bus restarted and we still have active state, attempt a
	// fresh dial and re-emit current state.
	if hasState && (badge != "" || state != ProgressNone) {
		if reconnected := getFreedesktopConn(); reconnected != nil {
			_ = emitLauncherEntryUpdate(reconnected, appID, badge, state, value)
		}
	}
}

func sendFreedesktopUpdate(appID, badge string, state ProgressState, value float64) {
	c := getFreedesktopConn()
	if c == nil {
		return
	}
	if err := emitLauncherEntryUpdate(c, appID, badge, state, value); err == nil {
		return
	}
	// Connection may have dropped mid-write; close and reconnect once to re-emit.
	_ = c.Close()
	fdMu.Lock()
	if fdConn == c {
		fdConn = nil
	}
	appID, badge, state, value = fdAppID, fdBadge, fdState, fdValue
	fdMu.Unlock()

	if c2 := getFreedesktopConn(); c2 != nil {
		_ = emitLauncherEntryUpdate(c2, appID, badge, state, value)
	}
}
