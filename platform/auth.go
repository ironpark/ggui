package platform

import (
	"context"
	"errors"
	"slices"
	"sync"
)

var (
	// ErrAuthUnavailable is returned when biometric or user authentication is
	// not available, not enrolled, or disabled on this device.
	ErrAuthUnavailable = errors.New("platform: authentication is not available")
	// ErrAuthFailed is returned when authentication fails (for example,
	// mismatched credentials, lockout, or too many failed attempts).
	ErrAuthFailed = errors.New("platform: authentication failed")
	// ErrAuthBusy is returned when an authentication request is already in
	// progress or the biometric device is busy.
	ErrAuthBusy = errors.New("platform: authentication is already in progress")
)

// Authenticator verifies the current user via the operating system's local
// authentication service (Touch ID / device passcode on macOS, Windows Hello
// on Windows).
type Authenticator interface {
	// CanAuthenticate reports whether the platform can prompt the user for
	// local authentication right now.
	CanAuthenticate() bool
	// Authenticate prompts the user with reason and blocks until verification
	// succeeds, fails, is canceled by the user (ErrCanceled), or ctx ends
	// (ctx.Err()).
	Authenticate(ctx context.Context, reason string) error
}

// NativeAuthenticator returns the platform's local authenticator, attached to
// no window.
func NativeAuthenticator() Authenticator { return NativeAuthenticatorForWindow(nil) }

// NativeAuthenticatorForWindow returns the platform's local authenticator
// bound to the caller's native window handle getter.
func NativeAuthenticatorForWindow(window func() uintptr) Authenticator {
	return nativeAuthenticator{window: window}
}

type nativeAuthenticator struct {
	window func() uintptr
}

func (n nativeAuthenticator) CanAuthenticate() bool {
	return nativeCanAuthenticate(n.window)
}

func (n nativeAuthenticator) Authenticate(ctx context.Context, reason string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nativeAuthenticate(ctx, reason, n.window)
}

// StubAuthenticator is an in-memory Authenticator for tests. Its methods are
// safe for concurrent use. Configure Available and Err before starting
// concurrent or asynchronous Authenticate calls, and read recorded reasons
// via RecordedCalls rather than accessing Calls directly while Authenticate
// may be running.
type StubAuthenticator struct {
	mu        sync.Mutex
	Available bool
	Err       error
	Calls     []string
}

// CanAuthenticate implements Authenticator.
func (s *StubAuthenticator) CanAuthenticate() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Available
}

// Authenticate implements Authenticator. If ctx is already canceled, it
// returns ctx.Err(). Otherwise it records reason and returns Err if set,
// ErrAuthUnavailable if Available is false, or nil.
func (s *StubAuthenticator) Authenticate(ctx context.Context, reason string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	s.mu.Lock()
	s.Calls = append(s.Calls, reason)
	avail := s.Available
	err := s.Err
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if !avail {
		return ErrAuthUnavailable
	}
	return nil
}

// RecordedCalls returns a thread-safe snapshot of all reasons passed to
// Authenticate, in call order.
func (s *StubAuthenticator) RecordedCalls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.Calls)
}
