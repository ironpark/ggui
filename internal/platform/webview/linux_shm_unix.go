//go:build unix && !js

package webview

import (
	"fmt"
	"image"

	"github.com/ironpark/ggfx"
	"golang.org/x/sys/unix"
)

// UploadFD mmaps an incoming SHM/memfd file descriptor read-only, converts and
// uploads its pixels into the backing *ggfx.Image, unmaps, and always closes fd.
func (s *shmSurface) UploadFD(fd int, width, height, stride int, format uint32, shmSize int64) (*ggfx.Image, error) {
	defer func() {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
	}()
	if fd < 0 {
		return nil, fmt.Errorf("webview/shm: invalid fd %d", fd)
	}
	if err := validateSHMGeometry(width, height, stride, shmSize); err != nil {
		return nil, err
	}
	mapped, err := unix.Mmap(fd, 0, int(shmSize), unix.PROT_READ, unix.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("webview/shm: mmap %d bytes: %w", shmSize, err)
	}
	defer func() { _ = unix.Munmap(mapped) }()
	return s.UploadBytes(width, height, stride, format, mapped)
}

// readSHMFDToRGBA mmaps fd, converts its pixels to an *image.RGBA, unmaps, and
// always closes fd.
func readSHMFDToRGBA(fd int, width, height, stride int, format uint32, shmSize int64) (*image.RGBA, error) {
	defer func() {
		if fd >= 0 {
			_ = unix.Close(fd)
		}
	}()
	if fd < 0 {
		return nil, fmt.Errorf("webview/shm: invalid fd %d", fd)
	}
	if err := validateSHMGeometry(width, height, stride, shmSize); err != nil {
		return nil, err
	}
	mapped, err := unix.Mmap(fd, 0, int(shmSize), unix.PROT_READ, unix.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("webview/shm: mmap snapshot %d bytes: %w", shmSize, err)
	}
	defer func() { _ = unix.Munmap(mapped) }()

	out := image.NewRGBA(image.Rect(0, 0, width, height))
	if err := convertPixelsToRGBA(out.Pix, mapped, width, height, stride, format); err != nil {
		return nil, err
	}
	return out, nil
}
