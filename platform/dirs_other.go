//go:build !(darwin && !ios) && !windows && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package platform

import "fmt"

var errNoAppDirs = fmt.Errorf("platform: app directories: %w", ErrUnsupported)

func appDirs(string) (Dirs, error) { return Dirs{}, errNoAppDirs }
