//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package filedrag

import (
	"errors"
	"testing"

	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

func TestStartPlatformWaylandReturnsUnsupportedWithoutCallingOnEnd(t *testing.T) {
	prev := currentPlatform
	t.Cleanup(func() { currentPlatform = prev })
	currentPlatform = func() native.Platform { return native.PlatformWayland }

	// Even when XWayland has DISPLAY set, Wayland windows must never attempt
	// X11 Dial / CancelMousePress / GrabPointer and must not invoke onEnd.
	t.Setenv("DISPLAY", ":0")
	called := 0
	err := startPlatform(new(ggwd.Window), []string{"/tmp/example.txt"}, nil, func(bool) {
		called++
	})
	if !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("startPlatform on Wayland = %v, want platform.ErrUnsupported", err)
	}
	if called != 0 {
		t.Fatalf("onEnd called %d times on error, want 0", called)
	}
}
