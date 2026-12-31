//go:build !((darwin && !ios) || windows || (linux && !android) || freebsd || netbsd || openbsd || dragonfly)

package filedrag

import (
	"image"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/platform/platerr"
)

func startPlatform(_ *ggwd.Window, _ []string, _ image.Image, _ func(dropped bool)) error {
	return platerr.ErrUnsupported
}
