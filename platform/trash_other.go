//go:build !(darwin && !ios) && !windows && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package platform

import "fmt"

var errNoTrash = fmt.Errorf("platform: move to trash: %w", ErrUnsupported)

func moveToTrash(string) error { return errNoTrash }
