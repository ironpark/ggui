package platform

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"sync"
	"testing"
)

func TestStubAuthenticatorBehaviorAndConcurrency(t *testing.T) {
	t.Parallel()

	s := &StubAuthenticator{Available: true}
	if !s.CanAuthenticate() {
		t.Fatal("CanAuthenticate = false, want true")
	}
	if err := s.Authenticate(context.Background(), "Unlock"); err != nil {
		t.Fatalf("Authenticate = %v, want nil", err)
	}
	if err := s.Authenticate(context.Background(), "Sign"); err != nil {
		t.Fatalf("Authenticate = %v, want nil", err)
	}

	snap := s.RecordedCalls()
	if !slices.Equal(snap, []string{"Unlock", "Sign"}) {
		t.Fatalf("RecordedCalls = %v, want [Unlock Sign]", snap)
	}
	// Mutating the snapshot must not mutate internal Calls.
	snap[0] = "tampered"
	if got := s.RecordedCalls(); got[0] != "Unlock" {
		t.Fatalf("RecordedCalls returned aliased slice: %v", got)
	}

	// Pre-canceled context must return ctx.Err().
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Authenticate(canceled, "Canceled"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Authenticate(canceled) = %v, want context.Canceled", err)
	}

	// Unavailable returns ErrAuthUnavailable when Err is nil.
	unavail := &StubAuthenticator{Available: false}
	if unavail.CanAuthenticate() {
		t.Fatal("unavailable CanAuthenticate = true, want false")
	}
	if err := unavail.Authenticate(context.Background(), "Check"); !errors.Is(err, ErrAuthUnavailable) {
		t.Fatalf("unavailable Authenticate = %v, want ErrAuthUnavailable", err)
	}

	// Explicit Err overrides Available.
	failing := &StubAuthenticator{Available: true, Err: ErrCanceled}
	if err := failing.Authenticate(context.Background(), "Prompt"); !errors.Is(err, ErrCanceled) {
		t.Fatalf("failing Authenticate = %v, want ErrCanceled", err)
	}

	// Concurrent calls under -race.
	conc := &StubAuthenticator{Available: true}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 25 {
				_ = conc.CanAuthenticate()
				_ = conc.Authenticate(context.Background(), string(rune('a'+i)))
				_ = conc.RecordedCalls()
			}
		})
	}
	wg.Wait()
	if got := len(conc.RecordedCalls()); got != 8*25 {
		t.Fatalf("concurrent RecordedCalls len = %d, want %d", got, 8*25)
	}
}

func TestNativeAuthenticatorContextCanceledAndWindowGetter(t *testing.T) {
	t.Parallel()

	called := false
	a := NativeAuthenticatorForWindow(func() uintptr {
		called = true
		return 0
	})
	if _, ok := a.(nativeAuthenticator); !ok {
		t.Fatalf("NativeAuthenticatorForWindow() = %T, want nativeAuthenticator", a)
	}
	if _, ok := NativeAuthenticator().(nativeAuthenticator); !ok {
		t.Fatalf("NativeAuthenticator() = %T, want nativeAuthenticator", NativeAuthenticator())
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.Authenticate(ctx, "Should not prompt"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Authenticate(canceled) = %v, want context.Canceled", err)
	}
	if called {
		t.Fatal("window getter ran despite already-canceled context")
	}

	// Smoke-test CanAuthenticate on darwin (never prompts UI).
	if runtime.GOOS == "darwin" {
		_ = NativeAuthenticator().CanAuthenticate()
	}
}
