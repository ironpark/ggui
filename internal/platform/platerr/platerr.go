// Package platerr defines sentinel errors shared between internal/platform
// bridges and the public platform package, keeping internal/platform free of
// reverse imports of platform.
package platerr

import (
	"errors"
	"fmt"
)

// ErrNotRunning is returned by a platform service asked for while no App or
// window is running.
var ErrNotRunning = errors.New("platform: no running app")

// ErrUnsupported is returned where the platform does not support the requested
// service. It wraps errors.ErrUnsupported.
var ErrUnsupported = fmt.Errorf("platform: not supported on this platform: %w", errors.ErrUnsupported)
