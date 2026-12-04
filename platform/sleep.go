package platform

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

// SleepKind specifies what level of system sleep PreventSleep suppresses.
type SleepKind uint8

const (
	// SleepIdle prevents the system from entering idle sleep while allowing
	// the display to dim or sleep.
	SleepIdle SleepKind = iota
	// SleepDisplay prevents both system idle sleep and display sleep.
	SleepDisplay
)

// String returns a human-readable name for k.
func (k SleepKind) String() string {
	switch k {
	case SleepIdle:
		return "Idle"
	case SleepDisplay:
		return "Display"
	default:
		return fmt.Sprintf("SleepKind(%d)", k)
	}
}

const (
	defaultSleepReason = "ggui application activity"

	dbusPortalDest        = "org.freedesktop.portal.Desktop"
	dbusPortalPath        = "/org/freedesktop/portal/desktop"
	dbusPortalInhibit     = "org.freedesktop.portal.Inhibit"
	dbusPortalRequest     = "org.freedesktop.portal.Request"
	dbusGNOMEDest         = "org.gnome.SessionManager"
	dbusGNOMEPath         = "/org/gnome/SessionManager"
	dbusScreenSaverDest   = "org.freedesktop.ScreenSaver"
	dbusScreenSaverPath   = "/org/freedesktop/ScreenSaver"
	dbusInhibitFlagSusp   = uint32(4) // Suspend (system idle sleep)
	dbusInhibitFlagIdle   = uint32(8) // Idle (screensaver / display sleep)
	dbusInhibitCallWait   = 5 * time.Second
	dbusInhibitUnwaitTime = 2 * time.Second
)

// Backoff bounds for re-acquiring a freedesktop D-Bus sleep inhibitor if the
// session bus restarts while active; overridable in tests.
var (
	sleepDBusReconnectInitial = 200 * time.Millisecond
	sleepDBusReconnectMax     = 5 * time.Second
	sleepDBusOnReacquired     func()
)

// PreventSleep asks the operating system to keep the system (and optionally
// the display) awake until the returned release function is called.
//
// The returned release function is safe to call from any goroutine and is
// idempotent. If reason is empty, a default description is used. On platforms
// without sleep-inhibition support, PreventSleep returns nil and an error
// wrapping ErrUnsupported.
func PreventSleep(kind SleepKind, reason string) (release func(), err error) {
	if reason == "" {
		reason = defaultSleepReason
	}
	rawRelease, err := preventSleep(kind, reason)
	if err != nil {
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			if rawRelease != nil {
				rawRelease()
			}
		})
	}, nil
}

func sanitizeSleepReason(reason string) string {
	reason = strings.ReplaceAll(reason, "\x00", "")
	if reason == "" {
		return defaultSleepReason
	}
	return reason
}

// preventSleepDBus acquires a cookie- or request-based sleep inhibitor over
// an authenticated D-Bus session connection. Kept in the platform-independent
// file so it can be unit-tested over net.Pipe on any OS.
func preventSleepDBus(conn *dbus.Conn, kind SleepKind, appName, reason string) (func(), error) {
	return preventSleepDBusCtx(context.Background(), conn, kind, appName, reason)
}

func preventSleepDBusCtx(parent context.Context, conn *dbus.Conn, kind SleepKind, appName, reason string) (func(), error) {
	if conn == nil {
		return nil, ErrUnsupported
	}
	if parent == nil {
		parent = context.Background()
	}
	if appName == "" {
		appName = "ggui"
	}
	reason = sanitizeSleepReason(reason)

	// In both xdg-desktop-portal and GNOME SessionManager:
	//   4 = Suspend (system idle sleep)
	//   8 = Idle (session idle / screensaver / display sleep)
	flags := dbusInhibitFlagSusp
	if kind == SleepDisplay {
		flags = dbusInhibitFlagSusp | dbusInhibitFlagIdle
	}

	ctx, cancel := context.WithTimeout(parent, dbusInhibitCallWait)
	defer cancel()

	// 1. xdg-desktop-portal Inhibit (handles sandboxed & modern Wayland/X11 sessions).
	var lastErr error
	opts := []dbus.DictEntry{
		{Key: "reason", Val: dbus.Variant{Sig: "s", Val: reason}},
	}
	if rep, err := conn.Call(ctx, dbusPortalDest, dbusPortalPath, dbusPortalInhibit, "Inhibit", "sua{sv}", "", flags, opts); err == nil && len(rep.Body) > 0 {
		if reqPath, ok := rep.Body[0].(string); ok && reqPath != "" {
			return func() {
				rctx, rcancel := context.WithTimeout(context.Background(), dbusInhibitUnwaitTime)
				defer rcancel()
				_, _ = conn.Call(rctx, dbusPortalDest, reqPath, dbusPortalRequest, "Close", "")
			}, nil
		}
		lastErr = fmt.Errorf("portal Inhibit returned unexpected body %T", rep.Body[0])
	} else if err != nil {
		lastErr = err
	}
	if parent.Err() != nil {
		return nil, parent.Err()
	}

	// 2. GNOME SessionManager fallback.
	if rep, err := conn.Call(ctx, dbusGNOMEDest, dbusGNOMEPath, dbusGNOMEDest, "Inhibit", "susu", appName, uint32(0), reason, flags); err == nil && len(rep.Body) > 0 {
		if cookie, ok := rep.Body[0].(uint32); ok {
			return func() {
				rctx, rcancel := context.WithTimeout(context.Background(), dbusInhibitUnwaitTime)
				defer rcancel()
				_, _ = conn.Call(rctx, dbusGNOMEDest, dbusGNOMEPath, dbusGNOMEDest, "Uninhibit", "u", cookie)
			}, nil
		}
		lastErr = fmt.Errorf("GNOME SessionManager.Inhibit returned unexpected body %T", rep.Body[0])
	} else if err != nil {
		lastErr = err
	}
	if parent.Err() != nil {
		return nil, parent.Err()
	}

	// 3. freedesktop ScreenSaver fallback (SleepDisplay only).
	if kind == SleepDisplay {
		if rep, err := conn.Call(ctx, dbusScreenSaverDest, dbusScreenSaverPath, dbusScreenSaverDest, "Inhibit", "ss", appName, reason); err == nil && len(rep.Body) > 0 {
			if cookie, ok := rep.Body[0].(uint32); ok {
				return func() {
					rctx, rcancel := context.WithTimeout(context.Background(), dbusInhibitUnwaitTime)
					defer rcancel()
					_, _ = conn.Call(rctx, dbusScreenSaverDest, dbusScreenSaverPath, dbusScreenSaverDest, "UnInhibit", "u", cookie)
				}, nil
			}
			lastErr = fmt.Errorf("ScreenSaver.Inhibit returned unexpected body %T", rep.Body[0])
		} else if err != nil {
			lastErr = err
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, lastErr)
	}
	return nil, ErrUnsupported
}

// preventSleepDBusManaged acquires a D-Bus sleep inhibitor via dial and
// monitors conn.Done() so that if the session bus restarts while active, it
// re-dials and re-acquires the inhibitor with bounded backoff until release()
// is called.
func preventSleepDBusManaged(dial func() (*dbus.Conn, error), kind SleepKind, appName, reason string) (func(), error) {
	conn, err := dial()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	uninh, err := preventSleepDBus(conn, kind, appName, reason)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	var (
		mu          sync.Mutex
		released    bool
		activeConn  = conn
		activeUninh = uninh
	)
	watchCtx, watchCancel := context.WithCancel(context.Background())
	watcherDone := make(chan struct{})

	go func() {
		defer close(watcherDone)
		for {
			mu.Lock()
			if released {
				mu.Unlock()
				return
			}
			curConn := activeConn
			mu.Unlock()

			select {
			case <-watchCtx.Done():
				return
			case <-curConn.Done():
			}

			backoff := sleepDBusReconnectInitial
			if backoff <= 0 {
				backoff = 10 * time.Millisecond
			}
			maxBackoff := sleepDBusReconnectMax
			if maxBackoff < backoff {
				maxBackoff = backoff
			}

			for {
				timer := time.NewTimer(backoff)
				select {
				case <-watchCtx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}

				newConn, err := dial()
				if err == nil {
					newUninh, err := preventSleepDBusCtx(watchCtx, newConn, kind, appName, reason)
					if err == nil {
						mu.Lock()
						if released {
							mu.Unlock()
							newUninh()
							_ = newConn.Close()
							return
						}
						activeConn = newConn
						activeUninh = newUninh
						mu.Unlock()
						if sleepDBusOnReacquired != nil {
							sleepDBusOnReacquired()
						}
						break
					}
					_ = newConn.Close()
				}

				if watchCtx.Err() != nil {
					return
				}
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			}
		}
	}()

	var stopOnce sync.Once
	return func() {
		stopOnce.Do(func() {
			mu.Lock()
			released = true
			curConn := activeConn
			curUninh := activeUninh
			activeConn = nil
			activeUninh = nil
			mu.Unlock()

			watchCancel()
			if curUninh != nil {
				curUninh()
			}
			if curConn != nil {
				_ = curConn.Close()
			}
			<-watcherDone
		})
	}, nil
}
