package ggui

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggui/platform"
)

func TestAppAndWindowSetAuthenticatorPrecedenceAndCleanup(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()

	wBefore, err := a.OpenWindow(Config{}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}

	// Default is native authenticator (not a StubAuthenticator).
	if _, ok := a.Authenticator().(*platform.StubAuthenticator); ok {
		t.Fatal("default App authenticator should be native, not StubAuthenticator")
	}

	appStub := &platform.StubAuthenticator{Available: true}
	winStub := &platform.StubAuthenticator{Available: false, Err: platform.ErrAuthFailed}
	// App.SetAuthenticator clears any prior main-window override (matching App.SetKeychain).
	a.MainWindow().SetAuthenticator(winStub)
	if a.MainWindow().Authenticator() != winStub {
		t.Fatal("main window SetAuthenticator did not install override")
	}
	if a.SetAuthenticator(appStub) != a {
		t.Fatal("App.SetAuthenticator does not chain")
	}
	if a.Authenticator() != appStub || a.MainWindow().Authenticator() != appStub {
		t.Fatal("App.SetAuthenticator did not clear prior main-window override")
	}
	if wBefore.Authenticator() != appStub {
		t.Fatal("window opened before App.SetAuthenticator did not inherit app override")
	}

	wAfter, err := a.OpenWindow(Config{}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	if wAfter.Authenticator() != appStub {
		t.Fatal("window opened after App.SetAuthenticator did not inherit app override")
	}

	if wAfter.SetAuthenticator(winStub) != wAfter {
		t.Fatal("Window.SetAuthenticator does not chain")
	}
	if wAfter.Authenticator() != winStub || a.Authenticator() != appStub {
		t.Fatal("Window.SetAuthenticator did not isolate per-window override")
	}

	wAfter.SetAuthenticator(nil)
	if wAfter.Authenticator() != appStub {
		t.Fatal("Window.SetAuthenticator(nil) did not fall back to App override")
	}

	// Per-window state is cleaned up on window close.
	wBefore.SetAuthenticator(winStub)
	wBefore.Close()
	wBefore.authMu.Lock()
	stillWindow := wBefore.auth != nil
	wBefore.authMu.Unlock()
	if stillWindow {
		t.Fatal("window auth retained closed window state")
	}

	// App-wide state is cleaned up on app close.
	a.Close()
	a.authMu.Lock()
	stillApp := a.auth != nil
	a.authMu.Unlock()
	if stillApp {
		t.Fatal("app auth retained closed app override")
	}
}

func TestProbeAuthenticatorIsolationAndReset(t *testing.T) {
	t.Parallel()
	p1 := ProbeBuilder(func() Widget { return sized(10, 10) }, Sz(10, 10))
	defer p1.Close()
	p2 := ProbeBuilder(func() Widget { return sized(10, 10) }, Sz(10, 10))
	defer p2.Close()

	s1, ok := p1.Authenticator().(*platform.StubAuthenticator)
	if !ok {
		t.Fatalf("Probe.Authenticator() = %T, want *platform.StubAuthenticator", p1.Authenticator())
	}
	s2, ok := p2.Authenticator().(*platform.StubAuthenticator)
	if !ok {
		t.Fatalf("second Probe.Authenticator() = %T, want *platform.StubAuthenticator", p2.Authenticator())
	}
	if s1 == s2 {
		t.Fatal("two Probes share the same StubAuthenticator")
	}
	if !s1.CanAuthenticate() || !s2.CanAuthenticate() {
		t.Fatal("default Probe StubAuthenticator should have Available == true")
	}
	if p1.Authenticator() != s1 {
		t.Fatal("repeated Probe.Authenticator() calls returned different instances")
	}

	custom := &platform.StubAuthenticator{Available: false, Err: platform.ErrCanceled}
	if p1.SetAuthenticator(custom) != p1 {
		t.Fatal("Probe.SetAuthenticator does not chain")
	}
	if p1.Authenticator() != custom {
		t.Fatal("Probe.SetAuthenticator did not install custom authenticator")
	}

	p1.SetAuthenticator(nil)
	reset, ok := p1.Authenticator().(*platform.StubAuthenticator)
	if !ok || reset == custom || !reset.CanAuthenticate() {
		t.Fatalf("Probe.SetAuthenticator(nil) did not install fresh available StubAuthenticator: %#v", reset)
	}
}

type blockingAuthenticator struct {
	started chan struct{}
	release chan error
	mu      sync.Mutex
	reasons []string
}

func (b *blockingAuthenticator) CanAuthenticate() bool { return true }

func (b *blockingAuthenticator) Authenticate(ctx context.Context, reason string) error {
	b.mu.Lock()
	b.reasons = append(b.reasons, reason)
	b.mu.Unlock()
	select {
	case b.started <- struct{}{}:
	default:
	}
	select {
	case err := <-b.release:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestWindowAuthenticateDispatchesOnUIThread(t *testing.T) {
	wp := NewWindowProbe(func() Widget { return sized(50, 50) }, Sz(50, 50))
	defer wp.Close()

	stub := &platform.StubAuthenticator{Available: true}
	wp.Window().SetAuthenticator(stub)
	wp.Step(0)

	gotCh := make(chan error, 1)
	ranOnUI := false
	wp.Window().Authenticate(context.Background(), "Unlock vault", func(err error) {
		ranOnUI = runningLoop() == &wp.Window().frameLoop
		gotCh <- err
	})

	// Wait until the background goroutine posts the result to the window.
	deadline := time.Now().Add(2 * time.Second)
	for !wp.Window().hasPosted() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !wp.Window().hasPosted() {
		t.Fatal("Authenticate did not post completion callback to window")
	}

	wp.Step(16 * time.Millisecond)

	select {
	case err := <-gotCh:
		if err != nil {
			t.Fatalf("Authenticate delivered err = %v, want nil", err)
		}
	default:
		t.Fatal("done callback did not run during Step")
	}
	if !ranOnUI {
		t.Fatal("done callback did not run on the window's UI thread loop")
	}
	calls := stub.RecordedCalls()
	if len(calls) != 1 || calls[0] != "Unlock vault" {
		t.Fatalf("RecordedCalls = %v, want [Unlock vault]", calls)
	}
}

func TestWindowAuthenticateCancelsWhenWindowCloses(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(10, 10) })
	defer a.Close()

	sec, err := a.OpenWindow(Config{}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}

	blocker := &blockingAuthenticator{
		started: make(chan struct{}, 1),
		release: make(chan error, 1),
	}
	sec.SetAuthenticator(blocker)

	doneErr := make(chan error, 1)
	sec.Authenticate(context.Background(), "Confirm transfer", func(err error) {
		doneErr <- err
	})

	select {
	case <-blocker.started:
	case <-time.After(2 * time.Second):
		t.Fatal("authenticator did not start")
	}

	// Closing the secondary window must cancel the child context and route the
	// completion callback onto App's post queue so surviving windows run it.
	sec.Close()

	deadline := time.Now().Add(2 * time.Second)
	for !a.hasAppPosted() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !a.hasAppPosted() {
		t.Fatal("closing window did not deliver canceled auth callback via App.postApp")
	}

	a.runAppPosted()
	select {
	case err := <-doneErr:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("done err = %v, want context.Canceled", err)
		}
	default:
		t.Fatal("done callback did not execute when app post queue drained")
	}
}

func TestWindowAuthenticateRespectsCallerContextCancel(t *testing.T) {
	wp := NewWindowProbe(func() Widget { return sized(20, 20) }, Sz(20, 20))
	defer wp.Close()

	blocker := &blockingAuthenticator{
		started: make(chan struct{}, 1),
		release: make(chan error, 1),
	}
	wp.Window().SetAuthenticator(blocker)
	wp.Step(0)

	ctx, cancel := context.WithCancel(context.Background())
	gotCh := make(chan error, 1)
	wp.Window().Authenticate(ctx, "Approve", func(err error) {
		gotCh <- err
	})

	select {
	case <-blocker.started:
	case <-time.After(2 * time.Second):
		t.Fatal("authenticator did not start")
	}

	cancel()

	deadline := time.Now().Add(2 * time.Second)
	for !wp.Window().hasPosted() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	wp.Step(16 * time.Millisecond)

	select {
	case err := <-gotCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err = %v, want context.Canceled", err)
		}
	default:
		t.Fatal("done callback did not run after context cancellation")
	}
}

func TestWindowReleaseTombstoneRejectsPostReleaseCalls(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(10, 10) })
	defer a.Close()

	sec, err := a.OpenWindow(Config{}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}

	// Simulate the windowReleasingHooks -> w.close() gap where releaseWindowAuth
	// has run while sec.Closed() is still false.
	releaseWindowAuth(sec)
	if sec.Closed() {
		t.Fatal("expected sec.Closed() == false before sec.Close()")
	}

	stub := &platform.StubAuthenticator{Available: true}
	sec.SetAuthenticator(stub)
	sec.authMu.Lock()
	leakedAfterSet := sec.auth != nil
	sec.authMu.Unlock()
	if leakedAfterSet {
		t.Fatal("SetAuthenticator re-allocated window auth state after releaseWindowAuth")
	}

	doneErr := make(chan error, 1)
	sec.Authenticate(context.Background(), "late", func(err error) {
		doneErr <- err
	})

	sec.authMu.Lock()
	leakedAfterAuth := sec.auth != nil
	sec.authMu.Unlock()
	if leakedAfterAuth {
		t.Fatal("Authenticate re-allocated window auth state after releaseWindowAuth")
	}

	if !a.hasAppPosted() {
		t.Fatal("Authenticate on releasing window did not post cancellation to App")
	}
	a.runAppPosted()
	select {
	case err := <-doneErr:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("done err = %v, want context.Canceled", err)
		}
	default:
		t.Fatal("done callback did not run")
	}
}

func TestCurrentAuthenticatorAndProbeAuthenticate(t *testing.T) {
	// Outside any host, falls back to platform.NativeAuthenticator().
	if CurrentAuthenticator() == nil {
		t.Fatal("CurrentAuthenticator() outside host returned nil")
	}

	stub := &platform.StubAuthenticator{Available: true}
	var seen platform.Authenticator
	p := ProbeBuilder(func() Widget {
		seen = CurrentAuthenticator()
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Size{}) }, func(*Canvas, Rect) {})
	}, Sz(100, 100))
	defer p.Close()
	p.Frame()

	// Default stub installed lazily before SetAuthenticator.
	if seen == nil {
		t.Fatal("CurrentAuthenticator() inside Probe returned nil")
	}

	p.SetAuthenticator(stub)
	var inside platform.Authenticator
	p.Post(func() {
		inside = CurrentAuthenticator()
	})
	p.Frame()
	if inside != stub {
		t.Fatalf("CurrentAuthenticator() = %T, want installed *StubAuthenticator", inside)
	}

	// Probe.Authenticate runs off-thread and delivers on the UI thread via Frame.
	gotErr := make(chan error, 1)
	p.Authenticate(context.Background(), "Unlock vault", func(err error) {
		gotErr <- err
	})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		p.Frame()
		select {
		case err := <-gotErr:
			if err != nil {
				t.Fatalf("Probe.Authenticate err = %v, want nil", err)
			}
			calls := stub.RecordedCalls()
			if len(calls) != 1 || calls[0] != "Unlock vault" {
				t.Fatalf("RecordedCalls = %v, want [Unlock vault]", calls)
			}
			return
		default:
			time.Sleep(5 * time.Millisecond)
		}
	}
	t.Fatal("timed out waiting for Probe.Authenticate callback")
}
