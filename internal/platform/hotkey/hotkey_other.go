//go:build !(darwin && !ios) && !windows && !((linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package hotkey

import "github.com/ironpark/ggui/internal/platform/platerr"

func supported() bool { return false }

func register(Spec, func()) (Handle, error) {
	return nil, platerr.ErrUnsupported
}
