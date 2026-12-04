//go:build !(darwin && !ios) && !windows && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package platform

import (
	"context"
	"fmt"
)

var errNoShellEnv = fmt.Errorf("platform: shell environment: %w", ErrUnsupported)

func shellEnv(context.Context) (map[string]string, error) { return nil, errNoShellEnv }

func loadShellEnv() error { return errNoShellEnv }
