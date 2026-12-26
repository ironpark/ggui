package ggui

import (
	"context"
	"maps"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"weak"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

// AuthHost is the optional sub-interface implemented by Window and Probe
// for local user authentication (Touch ID / Windows Hello) without growing Host.
type AuthHost interface {
	// Authenticator returns the host's Authenticator: native under a Window
	// (unless overridden) and an isolated *platform.StubAuthenticator under a Probe.
	Authenticator() platform.Authenticator
	// Authenticate runs Authenticator().Authenticate off the UI thread and
	// delivers the result to done on the UI thread.
	Authenticate(ctx context.Context, reason string, done func(error))
}

var (
	_ AuthHost = (*Window)(nil)
	_ AuthHost = (*Probe)(nil)
)

// CurrentAuthenticator returns the Authenticator of the active Host — the
// Window or Probe that owns the current reactive computation, or else the one
// whose frame is running — falling back to platform.NativeAuthenticator()
// outside any live window or probe.
//
// Call CurrentAuthenticator on the UI thread (during Setup, build, or a
// handler) and pass the returned Authenticator into Async or a goroutine.
func CurrentAuthenticator() platform.Authenticator {
	if l := loopOf(reactive.CurrentOwner()); l != nil && !l.closed && l.host != nil {
		if ah, ok := l.host.(AuthHost); ok {
			return ah.Authenticator()
		}
	}
	if l := runningLoop(); l != nil && !l.closed && l.host != nil {
		if ah, ok := l.host.(AuthHost); ok {
			return ah.Authenticator()
		}
	}
	return platform.NativeAuthenticator()
}

type windowAuthState struct {
	override platform.Authenticator
	released atomic.Bool
	nextID   uint64
	cancels  map[uint64]context.CancelFunc
	pending  map[uint64]func()
}

type probeAuthState struct {
	auth    platform.Authenticator
	nextID  uint64
	cancels map[uint64]context.CancelFunc
}

var (
	authMu          sync.Mutex
	appAuths        = map[*App]platform.Authenticator{}
	windowAuths     = map[*Window]*windowAuthState{}
	releasedWindows = map[weak.Pointer[Window]]struct{}{}
	probeAuths      = map[weak.Pointer[Probe]]*probeAuthState{}
)

func init() {
	registerWindowReleasingHook(releaseWindowAuth)
	registerAppClosedHook(releaseAppAuth)
}

func ensureWindowAuthStateLocked(w *Window) *windowAuthState {
	st := windowAuths[w]
	if st == nil {
		st = &windowAuthState{cancels: map[uint64]context.CancelFunc{}}
		windowAuths[w] = st
	}
	return st
}

func maybeDeleteWindowAuthStateLocked(w *Window, st *windowAuthState) {
	if windowAuths[w] == st && st.override == nil && len(st.cancels) == 0 && len(st.pending) == 0 {
		delete(windowAuths, w)
	}
}

func ensureProbeAuthStateLocked(p *Probe) *probeAuthState {
	wp := weak.Make(p)
	st := probeAuths[wp]
	if st == nil {
		st = &probeAuthState{
			auth:    &platform.StubAuthenticator{Available: true},
			cancels: map[uint64]context.CancelFunc{},
		}
		probeAuths[wp] = st
		runtime.AddCleanup(p, cleanupProbeAuth, wp)
	}
	return st
}

func releaseProbeAuth(p *Probe) {
	if p == nil {
		return
	}
	wp := weak.Make(p)
	authMu.Lock()
	var cancels []context.CancelFunc
	if st := probeAuths[wp]; st != nil && len(st.cancels) > 0 {
		for _, c := range st.cancels {
			cancels = append(cancels, c)
		}
		clear(st.cancels)
	}
	authMu.Unlock()
	for _, c := range cancels {
		c()
	}
}

func isWindowAuthReleasedLocked(w *Window) bool {
	if w == nil {
		return true
	}
	_, ok := releasedWindows[weak.Make(w)]
	return ok
}

func releaseWindowAuth(w *Window) {
	if w == nil {
		return
	}
	wp := weak.Make(w)
	authMu.Lock()
	if _, already := releasedWindows[wp]; !already {
		releasedWindows[wp] = struct{}{}
		runtime.AddCleanup(w, cleanupReleasedWindow, wp)
	}
	st := windowAuths[w]
	delete(windowAuths, w)
	var cancels []context.CancelFunc
	var pending []func()
	if st != nil {
		st.released.Store(true)
		for _, c := range st.cancels {
			cancels = append(cancels, c)
		}
		clear(st.cancels)
		if len(st.pending) > 0 {
			for _, id := range slices.Sorted(maps.Keys(st.pending)) {
				pending = append(pending, st.pending[id])
			}
			clear(st.pending)
		}
	}
	authMu.Unlock()
	for _, c := range cancels {
		c()
	}
	if w.app != nil {
		for _, fn := range pending {
			w.app.postApp(fn)
		}
	}
}

func cleanupReleasedWindow(wp weak.Pointer[Window]) {
	authMu.Lock()
	delete(releasedWindows, wp)
	authMu.Unlock()
}

func releaseAppAuth(a *App) {
	authMu.Lock()
	delete(appAuths, a)
	authMu.Unlock()
}

func cleanupProbeAuth(wp weak.Pointer[Probe]) {
	authMu.Lock()
	delete(probeAuths, wp)
	authMu.Unlock()
}

// Authenticator returns the local authenticator for w: any per-window override
// installed by Window.SetAuthenticator, else any app-wide override installed
// by App.SetAuthenticator, else the platform's native authenticator bound to w.
func (w *Window) Authenticator() platform.Authenticator {
	if w == nil {
		return platform.NativeAuthenticator()
	}
	authMu.Lock()
	if st := windowAuths[w]; st != nil && st.override != nil {
		a := st.override
		authMu.Unlock()
		return a
	}
	if w.app != nil {
		if a := appAuths[w.app]; a != nil {
			authMu.Unlock()
			return a
		}
	}
	authMu.Unlock()
	return platform.NativeAuthenticatorForWindow(w.nativeAuthWindowHandle)
}

func (w *Window) isAuthReleased() bool {
	if w == nil || w.Closed() {
		return true
	}
	authMu.Lock()
	released := isWindowAuthReleasedLocked(w)
	authMu.Unlock()
	return released
}

func (w *Window) nativeAuthWindowHandle() uintptr {
	if w.isAuthReleased() {
		return 0
	}
	var handle uintptr
	ggwd.RunOnMainThread(func() {
		if w.isAuthReleased() {
			return
		}
		if nw := w.window.Load(); nw != nil {
			handle = native.Handle(nw)
		}
	})
	return handle
}

// SetAuthenticator installs a per-window Authenticator override. Passing nil
// clears the override so the window falls back to the App override or native
// platform authenticator.
func (w *Window) SetAuthenticator(a platform.Authenticator) *Window {
	if w == nil {
		return nil
	}
	authMu.Lock()
	defer authMu.Unlock()
	if a == nil {
		if st := windowAuths[w]; st != nil {
			st.override = nil
			maybeDeleteWindowAuthStateLocked(w, st)
		}
		return w
	}
	if isWindowAuthReleasedLocked(w) || w.Closed() {
		return w
	}
	ensureWindowAuthStateLocked(w).override = a
	return w
}

// Authenticator returns the app-wide local authenticator: any override
// installed by App.SetAuthenticator, else the platform's native authenticator.
func (a *App) Authenticator() platform.Authenticator {
	if a == nil {
		return platform.NativeAuthenticator()
	}
	authMu.Lock()
	if auth := appAuths[a]; auth != nil {
		authMu.Unlock()
		return auth
	}
	authMu.Unlock()
	return platform.NativeAuthenticator()
}

// SetAuthenticator installs an app-wide Authenticator override inherited by
// every window of a unless overridden on a specific window. Any prior override
// on the main window is cleared so MainWindow().Authenticator() reflects the
// app-wide override, matching App.SetKeychain. Passing nil clears the override
// so windows fall back to the native platform authenticator.
func (a *App) SetAuthenticator(auth platform.Authenticator) *App {
	if a == nil {
		return nil
	}
	authMu.Lock()
	if auth == nil || a.quit.Load() {
		delete(appAuths, a)
	} else {
		appAuths[a] = auth
	}
	if a.main != nil {
		if st := windowAuths[a.main]; st != nil {
			st.override = nil
			maybeDeleteWindowAuthStateLocked(a.main, st)
		}
	}
	authMu.Unlock()
	return a
}

// Authenticate runs w.Authenticator().Authenticate asynchronously off the UI
// thread and delivers the result to done on the UI thread.
//
// The derived context is canceled automatically if w closes while
// authentication is in flight; in that case done is delivered via the owning
// App's post queue if the app still has surviving windows.
func (w *Window) Authenticate(ctx context.Context, reason string, done func(error)) {
	if w == nil {
		return
	}
	if fn, a := done, w.app; fn != nil && a != nil {
		done = func(err error) { a.handling(func() { fn(err) })() }
	}
	if ctx == nil {
		ctx = context.Background()
	}
	deliverCanceled := func() {
		if done == nil {
			return
		}
		err := ctx.Err()
		if err == nil {
			err = context.Canceled
		}
		if w.app != nil {
			w.app.postApp(func() { done(err) })
		}
	}

	if w.isAuthReleased() {
		deliverCanceled()
		return
	}

	auth := w.Authenticator()
	childCtx, cancel := context.WithCancel(ctx)

	authMu.Lock()
	if isWindowAuthReleasedLocked(w) || w.Closed() {
		authMu.Unlock()
		cancel()
		deliverCanceled()
		return
	}
	st := ensureWindowAuthStateLocked(w)
	st.nextID++
	id := st.nextID
	st.cancels[id] = cancel
	authMu.Unlock()

	go func() {
		cleaned := false
		defer func() {
			cancel()
			if !cleaned {
				authMu.Lock()
				if cur := windowAuths[w]; cur == st {
					delete(st.cancels, id)
					maybeDeleteWindowAuthStateLocked(w, st)
				}
				authMu.Unlock()
			}
		}()
		err := auth.Authenticate(childCtx, reason)

		var delivered atomic.Bool
		var deliverOnce func()
		if done != nil {
			deliverOnce = func() {
				if delivered.Swap(true) {
					return
				}
				authMu.Lock()
				if cur := windowAuths[w]; cur == st {
					delete(st.pending, id)
					maybeDeleteWindowAuthStateLocked(w, st)
				}
				authMu.Unlock()
				done(err)
			}
		}

		// Lock order strictly matches SetAuthenticator/Authenticate: authMu -> postMu.
		// Never hold either lock while calling w.wake() or w.app.postApp().
		authMu.Lock()
		cleaned = true
		released := windowAuths[w] != st || st.released.Load() || isWindowAuthReleasedLocked(w)
		if cur := windowAuths[w]; cur == st {
			delete(st.cancels, id)
		}
		if deliverOnce == nil {
			maybeDeleteWindowAuthStateLocked(w, st)
			authMu.Unlock()
			return
		}
		w.postMu.Lock()
		queued := !released && !w.closed
		if queued {
			w.posted = append(w.posted, deliverOnce)
			if st.pending == nil {
				st.pending = map[uint64]func(){}
			}
			st.pending[id] = deliverOnce
		}
		w.postMu.Unlock()
		if !queued {
			maybeDeleteWindowAuthStateLocked(w, st)
		}
		authMu.Unlock()

		if queued {
			if w.wake != nil {
				w.wake()
			}
			return
		}
		if w.app != nil {
			w.app.postApp(deliverOnce)
		}
	}()
}

// Authenticator returns the probe's Authenticator, lazily installing a fresh
// *platform.StubAuthenticator{Available: true} per Probe.
func (p *Probe) Authenticator() platform.Authenticator {
	if p == nil {
		return &platform.StubAuthenticator{Available: true}
	}
	authMu.Lock()
	a := ensureProbeAuthStateLocked(p).auth
	authMu.Unlock()
	return a
}

// SetAuthenticator replaces the probe's Authenticator. Passing nil installs a
// fresh *platform.StubAuthenticator{Available: true}.
func (p *Probe) SetAuthenticator(a platform.Authenticator) *Probe {
	if p == nil {
		return nil
	}
	if a == nil {
		a = &platform.StubAuthenticator{Available: true}
	}
	authMu.Lock()
	ensureProbeAuthStateLocked(p).auth = a
	authMu.Unlock()
	return p
}

// Authenticate runs p.Authenticator().Authenticate asynchronously off the UI
// thread and delivers the result to done on the probe's next frame, matching
// Window.Authenticate. The derived context is canceled automatically if p
// closes while authentication is in flight.
func (p *Probe) Authenticate(ctx context.Context, reason string, done func(error)) {
	if p == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	wp := weak.Make(p)
	// Lock order strictly matches Window auth: authMu -> postMu.
	authMu.Lock()
	p.postMu.Lock()
	closed := p.closed
	p.postMu.Unlock()
	if closed {
		authMu.Unlock()
		if done != nil {
			err := ctx.Err()
			if err == nil {
				err = context.Canceled
			}
			done(err)
		}
		return
	}
	st := ensureProbeAuthStateLocked(p)
	auth := st.auth
	childCtx, cancel := context.WithCancel(ctx)
	st.nextID++
	id := st.nextID
	st.cancels[id] = cancel
	authMu.Unlock()

	go func() {
		defer func() {
			cancel()
			authMu.Lock()
			if cur := probeAuths[wp]; cur == st {
				delete(st.cancels, id)
			}
			authMu.Unlock()
		}()
		err := auth.Authenticate(childCtx, reason)
		if done == nil {
			return
		}
		p.tryPost(func() { done(err) })
	}()
}
