package ggui

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/keychain"
)

func TestAppSetKeychainMultiWindowAndFallback(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()

	// Window opened before App.SetKeychain inherits the app-wide store dynamically.
	wBefore, err := a.OpenWindow(Config{}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	if a.Keychain() != systemKeychain || wBefore.Keychain() != systemKeychain {
		t.Fatal("new App and secondary window should default to systemKeychain")
	}

	appMem := keychain.NewMemory()
	if a.SetKeychain(appMem) != a {
		t.Fatal("App.SetKeychain does not chain")
	}
	if a.Keychain() != appMem {
		t.Fatal("main window did not inherit App.SetKeychain")
	}
	if wBefore.Keychain() != appMem {
		t.Fatal("window opened before App.SetKeychain did not inherit app store")
	}

	// Window opened after App.SetKeychain also inherits appMem.
	wAfter, err := a.OpenWindow(Config{}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	if wAfter.Keychain() != appMem {
		t.Fatal("window opened after App.SetKeychain did not inherit app store")
	}

	// Per-window override is isolated and nil clears back to appMem.
	winMem := keychain.NewMemory()
	if wAfter.SetKeychain(winMem) != wAfter {
		t.Fatal("Window.SetKeychain does not chain")
	}
	if wAfter.Keychain() != winMem || a.Keychain() != appMem {
		t.Fatal("Window.SetKeychain did not isolate override")
	}
	wAfter.SetKeychain(nil)
	if wAfter.Keychain() != appMem {
		t.Fatal("Window.SetKeychain(nil) did not fall back to App store")
	}

	// Closing the main window preserves appMem on surviving secondary windows.
	a.MainWindow().Close()
	if wAfter.Keychain() != appMem {
		t.Fatal("surviving window lost App keychain after main window closed")
	}

	// App.SetKeychain(nil) restores systemKeychain across surviving windows.
	a.SetKeychain(nil)
	if wAfter.Keychain() != systemKeychain {
		t.Fatal("App.SetKeychain(nil) did not restore systemKeychain")
	}
}

func TestProbeSettersAndKeychainIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	p1 := ProbeBuilder(func() Widget { return sized(10, 10) }, Sz(10, 10))
	defer p1.Close()
	p2 := ProbeBuilder(func() Widget { return sized(10, 10) }, Sz(10, 10))
	defer p2.Close()

	mem1, ok := p1.Keychain().(*keychain.Memory)
	if !ok {
		t.Fatalf("Probe Keychain = %T, want *keychain.Memory", p1.Keychain())
	}
	mem2, ok := p2.Keychain().(*keychain.Memory)
	if !ok {
		t.Fatalf("second Probe Keychain = %T, want *keychain.Memory", p2.Keychain())
	}
	if mem1 == mem2 {
		t.Fatal("two probes share the same *keychain.Memory")
	}

	if err := mem1.Set(ctx, "svc", "acct", "secret"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if _, err := mem2.Get(ctx, "svc", "acct"); !errors.Is(err, keychain.ErrNotFound) {
		t.Fatalf("second probe saw first probe's secret: %v", err)
	}

	// Probe.SetDialogs, SetClipboard, SetKeychain symmetry and nil reset.
	customDialogs := &platform.StubFilePicker{Paths: []string{"/x"}}
	customClip := &platform.MemoryClipboard{}
	customKC := keychain.NewMemory()
	customKC.SetFail(keychain.ErrLocked)
	if p1.SetDialogs(customDialogs).SetClipboard(customClip).SetKeychain(customKC) != p1 {
		t.Fatal("Probe setters do not chain")
	}
	if p1.Dialogs() != customDialogs || p1.Clipboard() != customClip || p1.Keychain() != customKC {
		t.Fatal("Probe setters did not install custom services")
	}
	if _, err := p1.Keychain().Get(ctx, "svc", "acct"); !errors.Is(err, keychain.ErrLocked) {
		t.Fatalf("custom failing store returned %v, want ErrLocked", err)
	}
	p1.SetDialogs(nil).SetClipboard(nil).SetKeychain(nil)
	if p1.Dialogs() == customDialogs || p1.Clipboard() == customClip || p1.Keychain() == customKC {
		t.Fatal("Probe setters(nil) did not replace custom services")
	}
	if _, ok := p1.Keychain().(*keychain.Memory); !ok {
		t.Fatalf("Probe.SetKeychain(nil) installed %T, want *keychain.Memory", p1.Keychain())
	}
}

func TestCurrentKeychainAndCurrentAppKeychainInProbe(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Outside any running loop, CurrentKeychain returns systemKeychain.
	if got := CurrentKeychain(); got != systemKeychain {
		t.Fatalf("CurrentKeychain outside loop = %T, want systemKeychain", got)
	}

	var (
		gotStore  keychain.Store
		gotScoped *keychain.Scoped
		gotVal    string
		gotErr    error
	)
	p := ProbeBuilder(WithHost(func(h Host) Widget {
		gotStore = CurrentKeychain()
		gotScoped = CurrentAppKeychain()
		_ = gotScoped.Set(ctx, "api-token", "tok_test_123")
		gotVal, gotErr = gotScoped.Get(ctx, "api-token")
		return sized(10, 10)
	}), Sz(10, 10))
	defer p.Close()
	p.Frame()

	if gotStore != p.Keychain() {
		t.Fatal("CurrentKeychain inside Probe did not return Probe.Keychain()")
	}
	if gotScoped.Service() != AppID() {
		t.Fatalf("CurrentAppKeychain().Service() = %q, want %q", gotScoped.Service(), AppID())
	}
	if gotErr != nil || gotVal != "tok_test_123" {
		t.Fatalf("CurrentAppKeychain Get = (%q, %v), want (tok_test_123, nil)", gotVal, gotErr)
	}
	if raw, err := p.Keychain().Get(ctx, AppID(), "api-token"); err != nil || raw != "tok_test_123" {
		t.Fatalf("Probe.Keychain().Get = (%q, %v)", raw, err)
	}

	// Closing the probe from another goroutine must not leave CurrentKeychain
	// returning the closed probe's store on this goroutine.
	closed := make(chan struct{})
	go func() {
		p.Close()
		close(closed)
	}()
	<-closed
	if got := CurrentKeychain(); got != systemKeychain {
		t.Fatalf("CurrentKeychain after foreign-goroutine Close = %T, want systemKeychain", got)
	}
}

func TestCurrentKeychainOwnerResolutionAcrossWindows(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()

	k1 := keychain.NewMemory()
	k2 := keychain.NewMemory()
	a.MainWindow().SetKeychain(k1)

	var trigger *StateValue[int]
	var seenInW2 keychain.Store
	w2, err := a.OpenWindow(Config{}, func() Widget {
		trigger = State(0)
		reactive.Watch(trigger, func(int) {
			seenInW2 = CurrentKeychain()
		})
		return sized(0, 0)
	})
	if err != nil {
		t.Fatal(err)
	}
	w2.SetKeychain(k2)

	// Start both windows on their shared runtime and settle once so w2's
	// Effect subscribes to trigger.
	a.MainWindow().start()
	w2.start()
	if err := w2.settle(Sz(100, 100)); err != nil {
		t.Fatal(err)
	}
	seenInW2 = nil

	// Trigger a flush while Window 1 is the runningLoop; Window 2's owned
	// effect must still see Window 2's keychain via owner-first resolution.
	setRunning(&a.MainWindow().frameLoop)
	defer setRunning(nil)
	reactive.Set(trigger, 1)
	if err := w2.settle(Sz(100, 100)); err != nil {
		t.Fatal(err)
	}
	if seenInW2 != k2 {
		t.Fatalf("CurrentKeychain inside w2 effect during w1 flush = %v, want k2", seenInW2)
	}
}

func TestWindowProbeKeychainPreservesHeadlessMemory(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(10, 10))
	defer p.Close()

	orig, ok := p.Window().Keychain().(*keychain.Memory)
	if !ok {
		t.Fatalf("WindowProbe Keychain = %T, want *keychain.Memory", p.Window().Keychain())
	}
	custom := keychain.NewMemory()
	p.Window().SetKeychain(custom)
	if p.Window().Keychain() != custom {
		t.Fatal("WindowProbe.Window().SetKeychain did not install custom store")
	}
	p.Window().SetKeychain(nil)
	restored, ok := p.Window().Keychain().(*keychain.Memory)
	if !ok || restored == custom || restored == orig {
		t.Fatalf("WindowProbe.Window().SetKeychain(nil) = %T, want fresh *keychain.Memory", p.Window().Keychain())
	}
}

func TestSetKeychainConcurrentWithOffThreadRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	p := ProbeBuilder(func() Widget { return sized(10, 10) }, Sz(10, 10))
	defer p.Close()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 100 {
			p.SetKeychain(keychain.NewMemory())
		}
	}()
	go func() {
		defer wg.Done()
		for range 100 {
			_, _ = p.Keychain().Get(ctx, "svc", "acct")
		}
	}()
	wg.Wait()
}

func TestLazySystemKeychainValidationRetryAndConcurrency(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Pre-open Name() matches platform without probing.
	kDefault := &lazySystemKeychain{}
	wantName := "system keychain"
	switch runtime.GOOS {
	case "darwin":
		wantName = "macOS Keychain"
	case "windows":
		wantName = "Windows Credential Manager"
	case "linux", "freebsd", "netbsd", "openbsd", "dragonfly":
		wantName = "Secret Service"
	}
	if got := kDefault.Name(); got != wantName {
		t.Fatalf("unopened Name() = %q, want %q", got, wantName)
	}

	// Pre-open validation returns ErrInvalid / context.Canceled without opening.
	var openCalls atomic.Int32
	kVal := &lazySystemKeychain{
		openSystem: func(context.Context) (keychain.Store, error) {
			openCalls.Add(1)
			return keychain.NewMemory(), nil
		},
	}
	if _, err := kVal.Get(ctx, "", "acct"); !errors.Is(err, keychain.ErrInvalid) {
		t.Fatalf("Get empty service = %v, want ErrInvalid", err)
	}
	if err := kVal.Set(ctx, "svc", "bad\x00acct", "v"); !errors.Is(err, keychain.ErrInvalid) {
		t.Fatalf("Set NUL account = %v, want ErrInvalid", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := kVal.Delete(canceled, "svc", "acct"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Delete canceled = %v, want context.Canceled", err)
	}
	if openCalls.Load() != 0 {
		t.Fatalf("openSystem called %d times on invalid/canceled input, want 0", openCalls.Load())
	}

	// Default lazySystemKeychain under go test returns ErrUnavailable.
	if _, err := kDefault.Get(ctx, "svc", "acct"); !errors.Is(err, keychain.ErrUnavailable) {
		t.Fatalf("Get in test = %v, want ErrUnavailable", err)
	}

	// Transient open failure is not cached; subsequent call succeeds and caches.
	backing := keychain.NewMemory()
	backing.SetLabel("mock os keychain")
	var attempts atomic.Int32
	kRetry := &lazySystemKeychain{
		openSystem: func(context.Context) (keychain.Store, error) {
			if attempts.Add(1) == 1 {
				return nil, keychain.ErrLocked
			}
			return backing, nil
		},
	}
	if err := kRetry.Set(ctx, "svc", "acct", "v1"); !errors.Is(err, keychain.ErrLocked) {
		t.Fatalf("first Set = %v, want ErrLocked", err)
	}
	if err := kRetry.Set(ctx, "svc", "acct", "v1"); err != nil {
		t.Fatalf("retry Set = %v", err)
	}
	if got := kRetry.Name(); got != "mock os keychain" {
		t.Fatalf("opened Name() = %q, want mock os keychain", got)
	}
	if got, err := kRetry.Get(ctx, "svc", "acct"); err != nil || got != "v1" {
		t.Fatalf("Get = (%q, %v)", got, err)
	}
	if err := kRetry.Delete(ctx, "svc", "acct"); err != nil {
		t.Fatalf("Delete = %v", err)
	}
	if attempts.Load() != 2 {
		t.Fatalf("openSystem attempts = %d, want 2 (cached after success)", attempts.Load())
	}

	// Concurrent cold open tie-breaker under -race.
	var startGate sync.WaitGroup
	startGate.Add(1)
	kRace := &lazySystemKeychain{
		openSystem: func(context.Context) (keychain.Store, error) {
			startGate.Wait()
			time.Sleep(time.Millisecond)
			m := keychain.NewMemory()
			m.SetLabel("raced")
			return m, nil
		},
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = kRace.Set(ctx, "svc", "acct", "v")
			_, _ = kRace.Get(ctx, "svc", "acct")
			_ = kRace.Name()
		}()
	}
	startGate.Done()
	wg.Wait()
	if got := kRace.Name(); got != "raced" {
		t.Fatalf("Name after concurrent open = %q, want raced", got)
	}
}
