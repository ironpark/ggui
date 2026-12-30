package ggui

import (
	"context"
	"maps"
	"slices"
	"sync/atomic"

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

func (w *Window) ensureAuthStateLocked() *windowAuthState {
	if w.auth == nil {
		w.auth = &windowAuthState{cancels: map[uint64]context.CancelFunc{}}
	}
	return w.auth
}

func (w *Window) maybeClearAuthStateLocked(st *windowAuthState) {
	if w.auth == st && st.override == nil && len(st.cancels) == 0 && len(st.pending) == 0 {
		w.auth = nil
	}
}

func (p *Probe) ensureAuthStateLocked() *probeAuthState {
	if p.auth == nil {
		p.auth = &probeAuthState{
			auth:    &platform.StubAuthenticator{Available: true},
			cancels: map[uint64]context.CancelFunc{},
		}
	}
	return p.auth
}

func releaseProbeAuth(p *Probe) {
	if p == nil {
		return
	}
	p.authMu.Lock()
	var cancels []context.CancelFunc
	if st := p.auth; st != nil && len(st.cancels) > 0 {
		for _, c := range st.cancels {
			cancels = append(cancels, c)
		}
		clear(st.cancels)
	}
	p.authMu.Unlock()
	for _, c := range cancels {
		c()
	}
}

func releaseWindowAuth(w *Window) {
	if w == nil {
		return
	}
	w.authMu.Lock()
	w.authReleased = true
	st := w.auth
	w.auth = nil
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
	w.authMu.Unlock()
	for _, c := range cancels {
		c()
	}
	if w.app != nil {
		for _, fn := range pending {
			w.app.postApp(fn)
		}
	}
}

func releaseAppAuth(a *App) {
	if a == nil {
		return
	}
	a.authMu.Lock()
	a.auth = nil
	a.authMu.Unlock()
}

// Authenticator returns the local authenticator for w: any per-window override
// installed by Window.SetAuthenticator, else any app-wide override installed
// by App.SetAuthenticator, else the platform's native authenticator bound to w.
func (w *Window) Authenticator() platform.Authenticator {
	if w == nil {
		return platform.NativeAuthenticator()
	}
	w.authMu.Lock()
	if st := w.auth; st != nil && st.override != nil {
		a := st.override
		w.authMu.Unlock()
		return a
	}
	w.authMu.Unlock()
	if w.app != nil {
		w.app.authMu.Lock()
		a := w.app.auth
		w.app.authMu.Unlock()
		if a != nil {
			return a
		}
	}
	return platform.NativeAuthenticatorForWindow(w.nativeAuthWindowHandle)
}

func (w *Window) isAuthReleased() bool {
	if w == nil || w.Closed() {
		return true
	}
	w.authMu.Lock()
	released := w.authReleased
	w.authMu.Unlock()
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
	w.authMu.Lock()
	defer w.authMu.Unlock()
	if a == nil {
		if st := w.auth; st != nil {
			st.override = nil
			w.maybeClearAuthStateLocked(st)
		}
		return w
	}
	if w.authReleased || w.Closed() {
		return w
	}
	w.ensureAuthStateLocked().override = a
	return w
}

// Authenticator returns the app-wide local authenticator: any override
// installed by App.SetAuthenticator, else the platform's native authenticator.
func (a *App) Authenticator() platform.Authenticator {
	if a == nil {
		return platform.NativeAuthenticator()
	}
	a.authMu.Lock()
	auth := a.auth
	a.authMu.Unlock()
	if auth != nil {
		return auth
	}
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
	a.authMu.Lock()
	if auth == nil || a.quit.Load() {
		a.auth = nil
	} else {
		a.auth = auth
	}
	a.authMu.Unlock()
	if a.main != nil {
		a.main.SetAuthenticator(nil)
	}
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

	w.authMu.Lock()
	if w.authReleased || w.Closed() {
		w.authMu.Unlock()
		cancel()
		deliverCanceled()
		return
	}
	st := w.ensureAuthStateLocked()
	st.nextID++
	id := st.nextID
	st.cancels[id] = cancel
	w.authMu.Unlock()

	go func() {
		cleaned := false
		defer func() {
			cancel()
			if !cleaned {
				w.authMu.Lock()
				if w.auth == st {
					delete(st.cancels, id)
					w.maybeClearAuthStateLocked(st)
				}
				w.authMu.Unlock()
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
				w.authMu.Lock()
				if w.auth == st {
					delete(st.pending, id)
					w.maybeClearAuthStateLocked(st)
				}
				w.authMu.Unlock()
				done(err)
			}
		}

		// Lock order strictly matches SetAuthenticator/Authenticate: authMu -> postMu.
		// Never hold either lock while calling w.wake() or w.app.postApp().
		w.authMu.Lock()
		cleaned = true
		released := w.auth != st || st.released.Load() || w.authReleased
		if w.auth == st {
			delete(st.cancels, id)
		}
		if deliverOnce == nil {
			w.maybeClearAuthStateLocked(st)
			w.authMu.Unlock()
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
			w.maybeClearAuthStateLocked(st)
		}
		w.authMu.Unlock()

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
	p.authMu.Lock()
	a := p.ensureAuthStateLocked().auth
	p.authMu.Unlock()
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
	p.authMu.Lock()
	p.ensureAuthStateLocked().auth = a
	p.authMu.Unlock()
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
	// Lock order strictly matches Window auth: authMu -> postMu.
	p.authMu.Lock()
	p.postMu.Lock()
	closed := p.closed
	p.postMu.Unlock()
	if closed {
		p.authMu.Unlock()
		if done != nil {
			err := ctx.Err()
			if err == nil {
				err = context.Canceled
			}
			done(err)
		}
		return
	}
	st := p.ensureAuthStateLocked()
	auth := st.auth
	childCtx, cancel := context.WithCancel(ctx)
	st.nextID++
	id := st.nextID
	st.cancels[id] = cancel
	p.authMu.Unlock()

	go func() {
		defer func() {
			cancel()
			p.authMu.Lock()
			if p.auth == st {
				delete(st.cancels, id)
			}
			p.authMu.Unlock()
		}()
		err := auth.Authenticate(childCtx, reason)
		if done == nil {
			return
		}
		p.tryPost(func() { done(err) })
	}()
}
