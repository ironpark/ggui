//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package taskbar

import (
	"sync"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

const (
	fdReconnectInitialBackoff = 250 * time.Millisecond
	fdReconnectMaxBackoff     = 8 * time.Second
	fdReconnectMaxAttempts    = 6
)

var (
	fdMu              sync.Mutex
	fdConn            *dbus.Conn
	fdAppID           string
	fdBadge           string
	fdState           ProgressState
	fdValue           float64
	fdHasState        bool
	fdReconnectStopCh chan struct{}

	// Test hooks for deterministic D-Bus reconnect testing.
	fdDialSession      = func() (*dbus.Conn, error) { return dbus.DialSession(nil) }
	fdReconnectBackoff = fdReconnectInitialBackoff
	fdReconnectMaxWait = fdReconnectMaxBackoff
	fdReconnectRetries = fdReconnectMaxAttempts
)

func cancelFreedesktopReconnectLocked() {
	if fdReconnectStopCh != nil {
		close(fdReconnectStopCh)
		fdReconnectStopCh = nil
	}
}

func setAppID(id string) {
	fdMu.Lock()
	fdAppID = id
	fdMu.Unlock()
}

func setBadge(label string) {
	fdMu.Lock()
	fdBadge = label
	fdHasState = true
	if fdBadge == "" && fdState == ProgressNone {
		cancelFreedesktopReconnectLocked()
	}
	appID, badge, state, value := fdAppID, fdBadge, fdState, fdValue
	fdMu.Unlock()
	sendFreedesktopUpdate(appID, badge, state, value)
}

func setSharedProgress(state ProgressState, value float64) {
	fdMu.Lock()
	fdState = state
	fdValue = value
	fdHasState = true
	if fdBadge == "" && fdState == ProgressNone {
		cancelFreedesktopReconnectLocked()
	}
	appID, badge := fdAppID, fdBadge
	fdMu.Unlock()
	sendFreedesktopUpdate(appID, badge, state, value)
}

func setWindowProgress(uintptr, ProgressState, float64) {}
func windowOpened(uintptr, ProgressState, float64)      {}
func windowClosed(uintptr)                              {}

func installFreedesktopConn(fresh *dbus.Conn) *dbus.Conn {
	fdMu.Lock()
	if fdConn != nil && fdConn.Err() == nil {
		existing := fdConn
		fdMu.Unlock()
		_ = fresh.Close()
		return existing
	}
	fdConn = fresh
	cancelFreedesktopReconnectLocked()
	fdMu.Unlock()

	go watchFreedesktopConn(fresh)
	return fresh
}

func getFreedesktopConn() *dbus.Conn {
	fdMu.Lock()
	c := fdConn
	fdMu.Unlock()
	if c != nil && c.Err() == nil {
		return c
	}

	fresh, err := fdDialSession()
	if err != nil {
		return nil
	}
	return installFreedesktopConn(fresh)
}

func watchFreedesktopConn(c *dbus.Conn) {
	<-c.Done()

	fdMu.Lock()
	if fdConn != c {
		fdMu.Unlock()
		return
	}
	fdConn = nil
	if !fdHasState || (fdBadge == "" && fdState == ProgressNone) {
		fdMu.Unlock()
		return
	}
	cancelFreedesktopReconnectLocked()
	stopCh := make(chan struct{})
	fdReconnectStopCh = stopCh
	backoff := fdReconnectBackoff
	maxWait := fdReconnectMaxWait
	retries := fdReconnectRetries
	fdMu.Unlock()

	for attempt := 0; attempt < retries; attempt++ {
		timer := time.NewTimer(backoff)
		select {
		case <-stopCh:
			timer.Stop()
			fdMu.Lock()
			if fdReconnectStopCh == stopCh {
				fdReconnectStopCh = nil
			}
			fdMu.Unlock()
			return
		case <-timer.C:
		}

		fdMu.Lock()
		if fdConn != nil || !fdHasState || (fdBadge == "" && fdState == ProgressNone) || fdReconnectStopCh != stopCh {
			if fdReconnectStopCh == stopCh {
				fdReconnectStopCh = nil
			}
			fdMu.Unlock()
			return
		}
		fdMu.Unlock()

		fresh, err := fdDialSession()
		if err == nil {
			fdMu.Lock()
			if fdConn != nil && fdConn.Err() == nil {
				if fdReconnectStopCh == stopCh {
					fdReconnectStopCh = nil
				}
				fdMu.Unlock()
				_ = fresh.Close()
				return
			}
			if !fdHasState || (fdBadge == "" && fdState == ProgressNone) || fdReconnectStopCh != stopCh {
				if fdReconnectStopCh == stopCh {
					fdReconnectStopCh = nil
				}
				fdMu.Unlock()
				_ = fresh.Close()
				return
			}
			fdConn = fresh
			fdReconnectStopCh = nil
			appID, badge, state, value := fdAppID, fdBadge, fdState, fdValue
			fdMu.Unlock()

			go watchFreedesktopConn(fresh)
			_ = emitLauncherEntryUpdate(fresh, appID, badge, state, value)
			return
		}

		backoff *= 2
		if backoff > maxWait {
			backoff = maxWait
		}
	}

	fdMu.Lock()
	if fdReconnectStopCh == stopCh {
		fdReconnectStopCh = nil
	}
	fdMu.Unlock()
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
	// Keep fdConn intact until installFreedesktopConn replaces it (or
	// watchFreedesktopConn clears it and enters the reconnect loop if redial fails).
	_ = c.Close()
	fdMu.Lock()
	appID, badge, state, value = fdAppID, fdBadge, fdState, fdValue
	fdMu.Unlock()

	if c2 := getFreedesktopConn(); c2 != nil {
		_ = emitLauncherEntryUpdate(c2, appID, badge, state, value)
	}
}
