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
	fdWatchingClose   bool
	fdReconnectStopCh chan struct{}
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
	return installFreedesktopConn(fresh)
}

func watchFreedesktopConn(c *dbus.Conn) {
	<-c.Done()

	fdMu.Lock()
	if fdConn == c {
		fdConn = nil
	}
	if !fdHasState || (fdBadge == "" && fdState == ProgressNone) || fdConn != nil {
		fdWatchingClose = false
		fdMu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	fdReconnectStopCh = stopCh
	fdMu.Unlock()

	backoff := fdReconnectInitialBackoff
	for attempt := 0; attempt < fdReconnectMaxAttempts; attempt++ {
		timer := time.NewTimer(backoff)
		select {
		case <-stopCh:
			timer.Stop()
			fdMu.Lock()
			if fdReconnectStopCh == stopCh {
				fdReconnectStopCh = nil
			}
			fdWatchingClose = false
			fdMu.Unlock()
			return
		case <-timer.C:
		}

		fdMu.Lock()
		if fdConn != nil || !fdHasState || (fdBadge == "" && fdState == ProgressNone) {
			if fdReconnectStopCh == stopCh {
				fdReconnectStopCh = nil
			}
			fdWatchingClose = false
			fdMu.Unlock()
			return
		}
		fdMu.Unlock()

		fresh, err := dbus.DialSession(nil)
		if err == nil {
			fdMu.Lock()
			if fdConn != nil && fdConn.Err() == nil {
				fdWatchingClose = false
				if fdReconnectStopCh == stopCh {
					fdReconnectStopCh = nil
				}
				fdMu.Unlock()
				_ = fresh.Close()
				return
			}
			fdConn = fresh
			if fdReconnectStopCh == stopCh {
				fdReconnectStopCh = nil
			}
			appID, badge, state, value := fdAppID, fdBadge, fdState, fdValue
			fdMu.Unlock()

			_ = emitLauncherEntryUpdate(fresh, appID, badge, state, value)
			go watchFreedesktopConn(fresh)
			return
		}

		backoff *= 2
		if backoff > fdReconnectMaxBackoff {
			backoff = fdReconnectMaxBackoff
		}
	}

	fdMu.Lock()
	if fdReconnectStopCh == stopCh {
		fdReconnectStopCh = nil
	}
	fdWatchingClose = false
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
