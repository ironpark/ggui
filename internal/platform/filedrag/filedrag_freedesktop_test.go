//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package filedrag

import (
	"context"
	"errors"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

func TestStartPlatformWaylandRoutesToWaylandBackend(t *testing.T) {
	prevPlat := currentPlatform
	prevDial := dialSessionForDrag
	prevSandbox := inSandboxForDrag
	prevStart := startWaylandDragFn
	resetWaylandFTBus()
	t.Cleanup(func() {
		resetWaylandFTBus()
		currentPlatform = prevPlat
		dialSessionForDrag = prevDial
		inSandboxForDrag = prevSandbox
		startWaylandDragFn = prevStart
	})

	currentPlatform = func() native.Platform { return native.PlatformWayland }
	dialSessionForDrag = func(context.Context) (*dbus.Conn, error) { return nil, errors.New("no bus") }
	inSandboxForDrag = func() bool { return false }

	var calledWayland bool
	startWaylandDragFn = func(_ *ggwd.Window, offers []native.DragOffer, _ func(bool)) error {
		calledWayland = true
		if len(offers) != 1 || offers[0].MIME != "text/uri-list" {
			t.Fatalf("unexpected offers: %+v", offers)
		}
		return native.ErrUnsupported
	}

	// Even when XWayland has DISPLAY set, Wayland windows must route to
	// startWaylandFileDrag instead of X11 Dial/CancelMousePress/GrabPointer,
	// and must not invoke onEnd on error.
	t.Setenv("DISPLAY", ":0")
	onEndCalls := 0
	err := startPlatform(new(ggwd.Window), []string{"/tmp/example.txt"}, nil, func(bool) {
		onEndCalls++
	})
	if !calledWayland {
		t.Fatal("expected startPlatform on Wayland to route to startWaylandFileDrag")
	}
	if !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("startPlatform on Wayland = %v, want platform.ErrUnsupported", err)
	}
	if onEndCalls != 0 {
		t.Fatalf("onEnd called %d times on error, want 0", onEndCalls)
	}
}
