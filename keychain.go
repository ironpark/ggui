package ggui

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/keychain"
)

// keychainHolder boxes a keychain.Store interface value so keychainSlot can
// swap stores atomically without racing concurrent off-thread readers.
type keychainHolder struct {
	store keychain.Store
}

type keychainSlot struct {
	ptr atomic.Pointer[keychainHolder]
}

func (s *keychainSlot) load() keychain.Store {
	if h := s.ptr.Load(); h != nil {
		return h.store
	}
	return nil
}

func (s *keychainSlot) store(k keychain.Store) {
	if k == nil {
		s.ptr.Store(nil)
		return
	}
	s.ptr.Store(&keychainHolder{store: k})
}

// CurrentKeychain returns the keychain of the active Host — the Window or
// Probe that owns the current reactive computation, or else the one whose
// frame is running — falling back to the lazily opened operating system
// keychain outside any live window or probe.
//
// Call CurrentKeychain on the UI thread (during Setup, build, or a handler)
// and pass the returned Store into Async, Resource, or a goroutine rather
// than calling CurrentKeychain from a worker goroutine, where no host is
// active.
func CurrentKeychain() keychain.Store {
	if l := loopOf(reactive.CurrentOwner()); l != nil && !l.closed && l.host != nil {
		return l.host.Keychain()
	}
	if l := runningLoop(); l != nil && !l.closed && l.host != nil {
		return l.host.Keychain()
	}
	return systemKeychain
}

// CurrentAppKeychain returns a *keychain.Scoped view of CurrentKeychain
// bound to AppID, so an app's secrets live under its own reverse-DNS bundle
// or build identifier on desktop and under an isolated in-memory store in a
// Probe.
//
// Call CurrentAppKeychain on the UI thread (after App.SingleInstance in dev
// runs without a linked build ID) and capture the returned *keychain.Scoped
// before passing it into Async, Resource, or a goroutine.
func CurrentAppKeychain() *keychain.Scoped {
	return keychain.Scope(CurrentKeychain(), AppID())
}

// systemKeychain is the default Store for an App or Window: it opens the
// operating system's keychain lazily on first use so creating a window never
// blocks startup or probes D-Bus / Security.framework when unused.
var systemKeychain keychain.Store = &lazySystemKeychain{}

type lazySystemKeychain struct {
	mu         sync.Mutex
	store      keychain.Store
	openSystem func(context.Context) (keychain.Store, error) // nil uses keychain.System
}

func (l *lazySystemKeychain) open(ctx context.Context) (keychain.Store, error) {
	l.mu.Lock()
	if l.store != nil {
		s := l.store
		l.mu.Unlock()
		return s, nil
	}
	openFn := l.openSystem
	l.mu.Unlock()

	if openFn == nil {
		openFn = func(c context.Context) (keychain.Store, error) {
			return keychain.System(c)
		}
	}
	s, err := openFn(ctx)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	if l.store == nil {
		l.store = s
	} else {
		s = l.store
	}
	l.mu.Unlock()
	return s, nil
}

func (l *lazySystemKeychain) Name() string {
	l.mu.Lock()
	s := l.store
	l.mu.Unlock()
	if s != nil {
		return s.Name()
	}
	switch runtime.GOOS {
	case "darwin":
		return "macOS Keychain"
	case "windows":
		return "Windows Credential Manager"
	case "linux", "freebsd", "netbsd", "openbsd", "dragonfly":
		return "Secret Service"
	default:
		return "system keychain"
	}
}

func validateKeychainCall(ctx context.Context, service, account string) error {
	if ctx == nil {
		panic("ggui: nil Context passed to keychain.Store")
	}
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("%w: %w", keychain.ErrTimeout, err)
		}
		return err
	}
	if service == "" || !utf8.ValidString(service) || strings.IndexByte(service, 0) >= 0 {
		return fmt.Errorf("%w: service must be non-empty valid UTF-8 without NUL bytes", keychain.ErrInvalid)
	}
	if account == "" || !utf8.ValidString(account) || strings.IndexByte(account, 0) >= 0 {
		return fmt.Errorf("%w: account must be non-empty valid UTF-8 without NUL bytes", keychain.ErrInvalid)
	}
	return nil
}

func (l *lazySystemKeychain) Get(ctx context.Context, service, account string) (string, error) {
	if err := validateKeychainCall(ctx, service, account); err != nil {
		return "", err
	}
	s, err := l.open(ctx)
	if err != nil {
		return "", err
	}
	return s.Get(ctx, service, account)
}

func (l *lazySystemKeychain) Set(ctx context.Context, service, account, value string) error {
	if err := validateKeychainCall(ctx, service, account); err != nil {
		return err
	}
	s, err := l.open(ctx)
	if err != nil {
		return err
	}
	return s.Set(ctx, service, account, value)
}

func (l *lazySystemKeychain) Delete(ctx context.Context, service, account string) error {
	if err := validateKeychainCall(ctx, service, account); err != nil {
		return err
	}
	s, err := l.open(ctx)
	if err != nil {
		return err
	}
	return s.Delete(ctx, service, account)
}
