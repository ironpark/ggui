//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package syspref

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

const (
	portalDest     = "org.freedesktop.portal.Desktop"
	portalPath     = "/org/freedesktop/portal/desktop"
	portalSettings = "org.freedesktop.portal.Settings"
	portalTimeout  = 2 * time.Second
)

const settingChangedMatchRule = "type='signal',interface='org.freedesktop.portal.Settings',member='SettingChanged',path='/org/freedesktop/portal/desktop'"

func readSnapshot() Snapshot {
	conn, err := dbus.DialSession(nil)
	if err != nil {
		return Snapshot{}
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), portalTimeout)
	defer cancel()

	var st portalState
	readPortalInitial(ctx, conn, &st, nil, nil)
	return st.snapshot()
}

func readPortalSetting(ctx context.Context, conn *dbus.Conn, useLegacy *bool, ns, key string) (any, bool) {
	if !*useLegacy {
		r, err := conn.Call(ctx, portalDest, portalPath, portalSettings, "ReadOne", "ss", ns, key)
		if err == nil && len(r.Body) >= 1 {
			return r.Body[0], true
		}
		var re *dbus.RemoteError
		if errors.As(err, &re) {
			if re.Name == "org.freedesktop.portal.Error.NotFound" {
				return nil, false
			}
			if re.Name == "org.freedesktop.DBus.Error.UnknownMethod" {
				*useLegacy = true
			}
		} else if err != nil {
			// Connection or timeout error; fall through to legacy only on UnknownMethod.
			return nil, false
		}
	}
	r, err := conn.Call(ctx, portalDest, portalPath, portalSettings, "Read", "ss", ns, key)
	if err != nil || len(r.Body) < 1 {
		return nil, false
	}
	return r.Body[0], true
}

func readPortalInitial(ctx context.Context, conn *dbus.Conn, st *portalState, mu *sync.Mutex, liveKeys map[string]bool) {
	useLegacy := false
	applyIfNotLive := func(ns, key string, val any) {
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
			if liveKeys[ns+"/"+key] {
				return
			}
		}
		st.apply(ns, key, val)
	}

	if v, ok := readPortalSetting(ctx, conn, &useLegacy, portalNSAppearance, portalKeyReducedMotion); ok {
		applyIfNotLive(portalNSAppearance, portalKeyReducedMotion, v)
	} else if v, ok := readPortalSetting(ctx, conn, &useLegacy, portalNSGnome, portalKeyGnomeAnimations); ok {
		applyIfNotLive(portalNSGnome, portalKeyGnomeAnimations, v)
	}
	if v, ok := readPortalSetting(ctx, conn, &useLegacy, portalNSAppearance, portalKeyContrast); ok {
		applyIfNotLive(portalNSAppearance, portalKeyContrast, v)
	}
	if v, ok := readPortalSetting(ctx, conn, &useLegacy, portalNSAppearance, portalKeyAccentColor); ok {
		applyIfNotLive(portalNSAppearance, portalKeyAccentColor, v)
	}
}

func watch(onChange func(Snapshot)) func() {
	ctx, cancel := context.WithCancel(context.Background())
	var stopped atomic.Bool

	var (
		connMu sync.Mutex
		conn   *dbus.Conn
	)

	go func() {
		var (
			mu       sync.Mutex
			st       portalState
			liveKeys = map[string]bool{}
			ready    bool
			last     Snapshot
		)

		onMsg := func(m *dbus.Message) {
			if stopped.Load() || m == nil || m.Type != dbus.MsgSignal {
				return
			}
			if m.Interface != portalSettings || m.Member != "SettingChanged" || len(m.Body) < 3 {
				return
			}
			ns, ok1 := m.Body[0].(string)
			key, ok2 := m.Body[1].(string)
			if !ok1 || !ok2 {
				return
			}
			mu.Lock()
			changed := st.apply(ns, key, m.Body[2])
			if changed {
				liveKeys[ns+"/"+key] = true
			}
			snap := st.snapshot()
			emit := changed && ready && snap != last
			if emit {
				last = snap
			}
			mu.Unlock()
			if emit && !stopped.Load() {
				onChange(snap)
			}
		}

		c, err := dbus.DialSession(onMsg)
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

		// Subscribe to SettingChanged BEFORE initial reads to prevent losing
		// updates that occur while the initial snapshot is being fetched.
		if err := c.AddMatch(ctx, settingChangedMatchRule); err != nil {
			_ = c.Close()
			return
		}

		readCtx, readCancel := context.WithTimeout(ctx, portalTimeout)
		readPortalInitial(readCtx, c, &st, &mu, liveKeys)
		readCancel()

		mu.Lock()
		ready = true
		snap := st.snapshot()
		last = snap
		mu.Unlock()
		if !stopped.Load() {
			onChange(snap)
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
