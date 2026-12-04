//go:build !(darwin && !ios) && !windows

package platform

import "context"

func nativeCanAuthenticate(_ func() uintptr) bool { return false }

func nativeAuthenticate(ctx context.Context, _ string, _ func() uintptr) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return ErrUnsupported
}
