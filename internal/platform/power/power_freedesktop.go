//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package power

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

const (
	dbusTimeout = 2 * time.Second

	upowerDest = "org.freedesktop.UPower"
	upowerPath = "/org/freedesktop/UPower"

	propsIface = "org.freedesktop.DBus.Properties"

	matchLogin1Sleep   = "type='signal',interface='org.freedesktop.login1.Manager',member='PrepareForSleep',path='/org/freedesktop/login1'"
	matchUPowerChanged = "type='signal',interface='org.freedesktop.DBus.Properties',member='PropertiesChanged',path='/org/freedesktop/UPower'"
	matchScreenSaver   = "type='signal',interface='org.freedesktop.ScreenSaver',member='ActiveChanged'"
)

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

func watchSource(onSource func(Source)) func() {
	ctx, cancel := context.WithCancel(context.Background())
	var stopped atomic.Bool

	var (
		connMu sync.Mutex
		conn   *dbus.Conn
	)

	go func() {
		var (
			mu      sync.Mutex
			hasLive bool
			last    = Unknown
			hasLast bool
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
			changed := !hasLast || src != last
			if changed {
				last = src
				hasLast = true
			}
			mu.Unlock()
			if changed && !stopped.Load() {
				onSource(src)
			}
		}

		c, err := dbus.DialSystem(onMsg)
		if err != nil {
			return
		}
		connMu.Lock()
		if stopped.Load() {
			connMu.Unlock()
			_ = c.Close()
			return
		}
		conn = c
		connMu.Unlock()

		// Subscribe to PropertiesChanged BEFORE initial property read.
		if err := c.AddMatch(ctx, matchUPowerChanged); err != nil {
			_ = c.Close()
			return
		}

		readCtx, readCancel := context.WithTimeout(ctx, dbusTimeout)
		src, ok := readUPowerOnBattery(readCtx, c)
		readCancel()
		if ok {
			mu.Lock()
			emit := !hasLive && (!hasLast || src != last)
			if emit {
				last = src
				hasLast = true
			}
			mu.Unlock()
			if emit && !stopped.Load() {
				onSource(src)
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
	)

	// System D-Bus: org.freedesktop.login1 PrepareForSleep -> Suspend / Resume.
	go func() {
		c, err := dbus.DialSystem(func(m *dbus.Message) {
			if stopped.Load() {
				return
			}
			if ev, ok := parseLogin1PrepareForSleep(m); ok {
				onEvent(ev)
			}
		})
		if err != nil {
			return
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
			_ = c.Close()
		}
	}()

	// Session D-Bus: org.freedesktop.ScreenSaver ActiveChanged -> LockScreen / UnlockScreen.
	go func() {
		c, err := dbus.DialSession(func(m *dbus.Message) {
			if stopped.Load() {
				return
			}
			if ev, ok := parseScreenSaverActiveChanged(m); ok {
				onEvent(ev)
			}
		})
		if err != nil {
			return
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
			_ = c.Close()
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
