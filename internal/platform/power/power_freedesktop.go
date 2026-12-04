//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package power

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

const (
	dbusTimeout = 2 * time.Second

	reconnectInitialBackoff = 250 * time.Millisecond
	reconnectMaxBackoff     = 30 * time.Second

	upowerDest = "org.freedesktop.UPower"
	upowerPath = "/org/freedesktop/UPower"

	login1Dest  = "org.freedesktop.login1"
	login1Path  = "/org/freedesktop/login1"
	login1Iface = "org.freedesktop.login1.Manager"

	propsIface = "org.freedesktop.DBus.Properties"

	matchLogin1Sleep   = "type='signal',interface='org.freedesktop.login1.Manager',member='PrepareForSleep',path='/org/freedesktop/login1'"
	matchLogin1Session = "type='signal',interface='org.freedesktop.DBus.Properties',member='PropertiesChanged',arg0='org.freedesktop.login1.Session'"
	matchUPowerChanged = "type='signal',interface='org.freedesktop.DBus.Properties',member='PropertiesChanged',path='/org/freedesktop/UPower'"
	matchScreenSaver   = "type='signal',interface='org.freedesktop.ScreenSaver',member='ActiveChanged'"
)

func hasSyncRead() bool { return false }

func readSource() Source {
	conn, err := dbus.DialSystem(nil)
	if err != nil {
		return Unknown
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), dbusTimeout)
	defer cancel()

	src, ok := readUPowerOnBattery(ctx, conn)
	if !ok {
		return Unknown
	}
	return src
}

func readUPowerOnBattery(ctx context.Context, conn *dbus.Conn) (Source, bool) {
	r, err := conn.Call(ctx, upowerDest, upowerPath, propsIface, "Get", "ss", upowerDest, "OnBattery")
	if err != nil || len(r.Body) < 1 {
		return Unknown, false
	}
	return parseUPowerOnBattery(r.Body[0])
}

func resolveLogin1SessionPath(ctx context.Context, conn *dbus.Conn) string {
	callCtx, cancel := context.WithTimeout(ctx, dbusTimeout)
	defer cancel()

	if r, err := conn.Call(callCtx, login1Dest, login1Path, login1Iface, "GetSessionByPID", "u", uint32(os.Getpid())); err == nil && len(r.Body) >= 1 {
		if p, ok := r.Body[0].(string); ok && p != "" {
			return p
		}
	}
	if r, err := conn.Call(callCtx, login1Dest, login1Path, login1Iface, "GetSession", "s", "auto"); err == nil && len(r.Body) >= 1 {
		if p, ok := r.Body[0].(string); ok && p != "" {
			return p
		}
	}
	return ""
}

func waitBackoff(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func watchSource(onSource func(Source)) func() {
	ctx, cancel := context.WithCancel(context.Background())
	var stopped atomic.Bool

	var (
		connMu sync.Mutex
		conn   *dbus.Conn

		// deliverMu serializes initial reconciliation and live PropertiesChanged
		// callbacks so a stale initial read can never overwrite a live signal.
		// Lock ordering is always deliverMu -> mu.
		deliverMu     sync.Mutex
		hasDelivered  bool
		lastDelivered Source
	)

	setConn := func(c *dbus.Conn) bool {
		connMu.Lock()
		if stopped.Load() {
			connMu.Unlock()
			if c != nil {
				_ = c.Close()
			}
			return false
		}
		conn = c
		connMu.Unlock()
		return true
	}

	clearConn := func(c *dbus.Conn) {
		connMu.Lock()
		if conn == c {
			conn = nil
		}
		connMu.Unlock()
		if c != nil {
			_ = c.Close()
		}
	}

	go func() {
		backoff := reconnectInitialBackoff
		for !stopped.Load() && ctx.Err() == nil {
			var (
				mu      sync.Mutex
				hasLive bool
				hasCur  bool
				cur     = Unknown
				ready   bool
			)

			onMsg := func(m *dbus.Message) {
				if stopped.Load() {
					return
				}
				src, ok := parseUPowerPropertiesChanged(m)
				if !ok {
					return
				}
				mu.Lock()
				hasLive = true
				hasCur = true
				cur = src
				isReady := ready
				mu.Unlock()
				if !isReady {
					return
				}

				deliverMu.Lock()
				mu.Lock()
				latest, latestOK := cur, hasCur
				mu.Unlock()
				if latestOK && !stopped.Load() && (!hasDelivered || lastDelivered != latest) {
					hasDelivered = true
					lastDelivered = latest
					onSource(latest)
				}
				deliverMu.Unlock()
			}

			c, err := dbus.DialSystem(onMsg)
			if err != nil {
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
				continue
			}
			if !setConn(c) {
				return
			}

			// Subscribe to PropertiesChanged BEFORE initial property read.
			if err := c.AddMatch(ctx, matchUPowerChanged); err != nil {
				clearConn(c)
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
				continue
			}

			backoff = reconnectInitialBackoff

			readCtx, readCancel := context.WithTimeout(ctx, dbusTimeout)
			src, ok := readUPowerOnBattery(readCtx, c)
			readCancel()

			deliverMu.Lock()
			mu.Lock()
			if ok && !hasLive {
				cur = src
				hasCur = true
			}
			ready = true
			latest, latestOK := cur, hasCur
			mu.Unlock()
			if latestOK && !stopped.Load() && (!hasDelivered || lastDelivered != latest) {
				hasDelivered = true
				lastDelivered = latest
				onSource(latest)
			}
			deliverMu.Unlock()

			select {
			case <-ctx.Done():
				clearConn(c)
				return
			case <-c.Done():
				clearConn(c)
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
			}
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			stopped.Store(true)
			cancel()
			connMu.Lock()
			c := conn
			conn = nil
			connMu.Unlock()
			if c != nil {
				_ = c.Close()
			}
		})
	}
}

func watchEvents(onEvent func(Event)) func() {
	ctx, cancel := context.WithCancel(context.Background())
	var stopped atomic.Bool

	var (
		connMu      sync.Mutex
		sysConn     *dbus.Conn
		sessionConn *dbus.Conn
		lockDeduper lockStateDeduper
	)

	emit := func(ev Event) {
		if stopped.Load() {
			return
		}
		if !lockDeduper.shouldEmit(ev.Kind) {
			return
		}
		onEvent(ev)
	}

	// System D-Bus: org.freedesktop.login1 PrepareForSleep (Suspend/Resume)
	// and org.freedesktop.login1.Session LockedHint (LockScreen/UnlockScreen).
	go func() {
		backoff := reconnectInitialBackoff
		for !stopped.Load() && ctx.Err() == nil {
			var sessionPathMu sync.RWMutex
			var sessionPath string

			c, err := dbus.DialSystem(func(m *dbus.Message) {
				if stopped.Load() {
					return
				}
				if ev, ok := parseLogin1PrepareForSleep(m); ok {
					emit(ev)
					return
				}
				if ev, ok := parseLogin1SessionLockedHint(m); ok {
					sessionPathMu.RLock()
					wantPath := sessionPath
					sessionPathMu.RUnlock()
					if wantPath == "" || m.Path == wantPath {
						emit(ev)
					}
				}
			})
			if err != nil {
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
				continue
			}

			connMu.Lock()
			if stopped.Load() {
				connMu.Unlock()
				_ = c.Close()
				return
			}
			sysConn = c
			connMu.Unlock()

			if err := c.AddMatch(ctx, matchLogin1Sleep); err != nil {
				connMu.Lock()
				if sysConn == c {
					sysConn = nil
				}
				connMu.Unlock()
				_ = c.Close()
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
				continue
			}

			// Subscribe to login1.Session LockedHint (best-effort; do not tear
			// down PrepareForSleep if session lookup or match fails).
			sp := resolveLogin1SessionPath(ctx, c)
			sessionPathMu.Lock()
			sessionPath = sp
			sessionPathMu.Unlock()
			sessionRule := matchLogin1Session
			if sp != "" {
				sessionRule = "type='signal',interface='org.freedesktop.DBus.Properties',member='PropertiesChanged',path='" + sp + "',arg0='org.freedesktop.login1.Session'"
			}
			_ = c.AddMatch(ctx, sessionRule)

			backoff = reconnectInitialBackoff

			select {
			case <-ctx.Done():
				connMu.Lock()
				if sysConn == c {
					sysConn = nil
				}
				connMu.Unlock()
				_ = c.Close()
				return
			case <-c.Done():
				connMu.Lock()
				if sysConn == c {
					sysConn = nil
				}
				connMu.Unlock()
				_ = c.Close()
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
			}
		}
	}()

	// Session D-Bus: org.freedesktop.ScreenSaver ActiveChanged -> LockScreen / UnlockScreen.
	go func() {
		backoff := reconnectInitialBackoff
		for !stopped.Load() && ctx.Err() == nil {
			c, err := dbus.DialSession(func(m *dbus.Message) {
				if stopped.Load() {
					return
				}
				if ev, ok := parseScreenSaverActiveChanged(m); ok {
					emit(ev)
				}
			})
			if err != nil {
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
				continue
			}

			connMu.Lock()
			if stopped.Load() {
				connMu.Unlock()
				_ = c.Close()
				return
			}
			sessionConn = c
			connMu.Unlock()

			if err := c.AddMatch(ctx, matchScreenSaver); err != nil {
				connMu.Lock()
				if sessionConn == c {
					sessionConn = nil
				}
				connMu.Unlock()
				_ = c.Close()
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
				continue
			}

			backoff = reconnectInitialBackoff

			select {
			case <-ctx.Done():
				connMu.Lock()
				if sessionConn == c {
					sessionConn = nil
				}
				connMu.Unlock()
				_ = c.Close()
				return
			case <-c.Done():
				connMu.Lock()
				if sessionConn == c {
					sessionConn = nil
				}
				connMu.Unlock()
				_ = c.Close()
				if !waitBackoff(ctx, backoff) {
					return
				}
				backoff = min(backoff*2, reconnectMaxBackoff)
			}
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			stopped.Store(true)
			cancel()
			connMu.Lock()
			sc, ss := sysConn, sessionConn
			sysConn, sessionConn = nil, nil
			connMu.Unlock()
			if sc != nil {
				_ = sc.Close()
			}
			if ss != nil {
				_ = ss.Close()
			}
		})
	}
}
