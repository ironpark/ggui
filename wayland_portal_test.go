package ggui

import (
	"slices"
	"testing"

	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

func TestExportWaylandPortalParent(t *testing.T) {
	t.Parallel()

	t.Run("X11 skips native export without main-thread hop", func(t *testing.T) {
		called := false
		h, rel := exportWaylandPortalParent(
			new(ggwd.Window),
			func() native.Platform { return native.PlatformX11 },
			func(*ggwd.Window) (string, func()) {
				called = true
				return "should-not-run", func() {}
			},
		)
		if called {
			t.Fatal("exportFn must not be called on X11")
		}
		if h != "" {
			t.Fatalf("handle = %q, want empty", h)
		}
		if rel == nil {
			t.Fatal("release must be non-nil")
		}
		rel()
	})

	t.Run("nil window skips export", func(t *testing.T) {
		called := false
		h, rel := exportWaylandPortalParent(
			nil,
			func() native.Platform { return native.PlatformWayland },
			func(*ggwd.Window) (string, func()) {
				called = true
				return "h", func() {}
			},
		)
		if called || h != "" || rel == nil {
			t.Fatalf("got (called=%v, h=%q, hasRel=%v), want (false, empty, true)", called, h, rel != nil)
		}
		rel()
	})

	t.Run("Wayland prefixes handle and preserves release", func(t *testing.T) {
		released := 0
		h, rel := exportWaylandPortalParent(
			new(ggwd.Window),
			func() native.Platform { return native.PlatformWayland },
			func(*ggwd.Window) (string, func()) {
				return "abc123", func() { released++ }
			},
		)
		if h != "wayland:abc123" {
			t.Fatalf("handle = %q, want wayland:abc123", h)
		}
		if released != 0 {
			t.Fatalf("release called prematurely (%d)", released)
		}
		rel()
		if released != 1 {
			t.Fatalf("released = %d, want 1", released)
		}
	})

	t.Run("Wayland empty handle releases immediately", func(t *testing.T) {
		released := 0
		h, rel := exportWaylandPortalParent(
			new(ggwd.Window),
			func() native.Platform { return native.PlatformWayland },
			func(*ggwd.Window) (string, func()) {
				return "", func() { released++ }
			},
		)
		if h != "" {
			t.Fatalf("handle = %q, want empty", h)
		}
		if released != 1 {
			t.Fatalf("released = %d, want 1 immediately on empty handle", released)
		}
		rel()
	})
}

func TestSingleInstanceActivationOrderAndTarget(t *testing.T) {
	prevActivate := activateWindowWithToken
	prevVisible := windowVisibleForActivation
	t.Cleanup(func() {
		activateWindowWithToken = prevActivate
		windowVisibleForActivation = prevVisible
	})

	type actCall struct {
		nw    *ggwd.Window
		token string
	}

	t.Run("runs fn before activating and prefers newly opened visible window", func(t *testing.T) {
		app := New(Config{Title: "Main"}, func() Widget { return Empty() })
		defer func() {
			for _, w := range app.Windows() {
				w.window.Store(nil)
			}
			app.Close()
		}()

		mainNW := new(ggwd.Window)
		app.MainWindow().window.Store(mainNW)
		app.focus.Store(app.MainWindow())

		var newNW *ggwd.Window
		var events []string
		var calls []actCall

		visible := map[*Window]bool{app.MainWindow(): true}
		windowVisibleForActivation = func(w *Window) bool { return visible[w] }
		activateWindowWithToken = func(nw *ggwd.Window, tok string) bool {
			events = append(events, "activate")
			calls = append(calls, actCall{nw: nw, token: tok})
			return true
		}

		app.handleSingleInstanceLaunch(platform.Launch{
			Args:            []string{"doc.txt"},
			ActivationToken: "tok-new-win",
		}, true, func(l platform.Launch) {
			events = append(events, "fn")
			w2 := newWindow(app, app.runtime(), Config{Title: "Doc"}, func() Widget { return Empty() })
			newNW = new(ggwd.Window)
			w2.window.Store(newNW)
			visible[w2] = true
			app.mu.Lock()
			app.windows = append(app.windows, w2)
			app.mu.Unlock()
		})

		if !slices.Equal(events, []string{"fn", "activate"}) {
			t.Fatalf("event order = %v, want [fn activate]", events)
		}
		if len(calls) != 1 || calls[0].nw != newNW || calls[0].token != "tok-new-win" {
			t.Fatalf("activation calls = %+v, want single call targeting new window %p", calls, newNW)
		}
	})

	t.Run("skips hidden focused window and picks visible secondary window", func(t *testing.T) {
		app := New(Config{Title: "Main"}, func() Widget { return Empty() })
		defer func() {
			for _, w := range app.Windows() {
				w.window.Store(nil)
			}
			app.Close()
		}()

		mainNW := new(ggwd.Window)
		app.MainWindow().window.Store(mainNW)
		app.focus.Store(app.MainWindow())

		w2 := newWindow(app, app.runtime(), Config{Title: "Visible"}, func() Widget { return Empty() })
		w2NW := new(ggwd.Window)
		w2.window.Store(w2NW)
		app.mu.Lock()
		app.windows = append(app.windows, w2)
		app.mu.Unlock()

		visible := map[*Window]bool{app.MainWindow(): false, w2: true}
		windowVisibleForActivation = func(w *Window) bool { return visible[w] }

		var calls []actCall
		activateWindowWithToken = func(nw *ggwd.Window, tok string) bool {
			calls = append(calls, actCall{nw: nw, token: tok})
			return true
		}

		app.handleSingleInstanceLaunch(platform.Launch{
			ActivationToken: "tok-visible",
		}, true, nil)

		if len(calls) != 1 || calls[0].nw != w2NW || calls[0].token != "tok-visible" {
			t.Fatalf("activation calls = %+v, want visible secondary window %p", calls, w2NW)
		}
	})

	t.Run("ignores empty and NUL-containing activation tokens", func(t *testing.T) {
		app := New(Config{Title: "Main"}, func() Widget { return Empty() })
		defer func() {
			for _, w := range app.Windows() {
				w.window.Store(nil)
			}
			app.Close()
		}()
		app.MainWindow().window.Store(new(ggwd.Window))

		windowVisibleForActivation = func(*Window) bool { return true }
		called := 0
		activateWindowWithToken = func(*ggwd.Window, string) bool {
			called++
			return true
		}

		app.deliverSingleInstanceLaunch(platform.Launch{ActivationToken: ""}, nil)
		app.deliverSingleInstanceLaunch(platform.Launch{ActivationToken: "bad\x00tok"}, nil)
		app.drain()

		if called != 0 {
			t.Fatalf("activateWindowWithToken called %d times for invalid tokens, want 0", called)
		}
	})
}
