// Package hotkey implements OS-level global keyboard shortcuts for desktop
// platforms without cgo.
package hotkey

import (
	"errors"

	"github.com/ironpark/ggui/internal/platform/platerr"
	"github.com/ironpark/ggwd"
)

// ErrConflict is returned when the requested global shortcut is already
// registered by this process or another application.
var ErrConflict = errors.New("hotkey: global shortcut is already registered")

// Spec identifies a normalized physical key and platform modifier set.
type Spec struct {
	Key  ggwd.Key
	Mods ggwd.Mods
}

// Handle represents a registered global shortcut.
type Handle interface {
	// Remove unregisters the global shortcut. It is idempotent and safe to call
	// from any goroutine.
	Remove()
}

// Supported reports whether global shortcuts are supported in the current
// runtime environment.
func Supported() bool {
	return supported()
}

// Register installs a global shortcut for spec that invokes fn when pressed.
// fn may be invoked on a platform or background goroutine; callers that need UI
// thread delivery must post onto the UI thread.
func Register(spec Spec, fn func()) (Handle, error) {
	if fn == nil {
		return nil, errors.New("hotkey: nil callback")
	}
	if !supported() {
		return nil, platerr.ErrUnsupported
	}
	return register(spec, fn)
}
