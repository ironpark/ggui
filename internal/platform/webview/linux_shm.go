package webview

import (
	"errors"
	"fmt"
	"image"
	"sync"

	"github.com/ironpark/ggfx"
)

const WPEPixelFormatARGB8888 uint32 = 0

var errSHMSurfaceClosed = errors.New("webview/shm: surface closed")

// shmSurface maintains a reusable *ggfx.Image for CPU/SHM fallback frames when
// zero-copy Vulkan DMA-BUF import is unavailable (e.g. GGFX_DRIVER=go OpenGL
// fallback, VM, or unsupported modifier driver).
type shmSurface struct {
	mu     sync.Mutex
	img    *ggfx.Image
	width  int
	height int
	rgba   []byte
	closed bool
}

func newSHMSurface() *shmSurface {
	return &shmSurface{}
}

// UploadBytes converts raw SHM pixel bytes (in DRM fourcc format, defaulting to
// ARGB8888 when format == 0) into tightly-packed premultiplied RGBA and uploads
// them via (*ggfx.Image).WritePixels, reusing the existing *ggfx.Image whenever
// width and height are unchanged.
func (s *shmSurface) UploadBytes(width, height, stride int, format uint32, src []byte) (*ggfx.Image, error) {
	if err := validateSHMGeometry(width, height, stride, int64(len(src))); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, errSHMSurfaceClosed
	}

	needRGBA := width * height * 4
	if len(s.rgba) != needRGBA {
		s.rgba = make([]byte, needRGBA)
	}
	if err := convertPixelsToRGBA(s.rgba, src, width, height, stride, format); err != nil {
		return nil, err
	}

	if s.img == nil || s.width != width || s.height != height {
		if s.img != nil {
			s.img.Deallocate()
			s.img = nil
		}
		s.img = ggfx.NewImage(width, height)
		s.width = width
		s.height = height
	}
	s.img.WritePixels(s.rgba)
	return s.img, nil
}

// Current returns the most recently uploaded *ggfx.Image, or nil.
func (s *shmSurface) Current() *ggfx.Image {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	return s.img
}

// SnapshotRGBA returns a detached copy of the most recently uploaded frame.
func (s *shmSurface) SnapshotRGBA() *image.RGBA {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.width <= 0 || s.height <= 0 || len(s.rgba) != s.width*s.height*4 {
		return nil
	}
	out := image.NewRGBA(image.Rect(0, 0, s.width, s.height))
	copy(out.Pix, s.rgba)
	return out
}

// Close deallocates the backing *ggfx.Image idempotently.
func (s *shmSurface) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	img := s.img
	s.img = nil
	s.rgba = nil
	s.width = 0
	s.height = 0
	s.mu.Unlock()

	if img != nil {
		img.Deallocate()
	}
}

// convertPixelsToRGBA converts a little-endian DRM pixel buffer into tightly
// packed RGBA (4 bytes/pixel) suitable for (*ggfx.Image).WritePixels.
func convertPixelsToRGBA(dst, src []byte, width, height, stride int, format uint32) error {
	if format == WPEPixelFormatARGB8888 {
		format = DRMFormatARGB8888
	}
	rowBytes := width * 4
	if len(dst) < height*rowBytes {
		return fmt.Errorf("webview/shm: dst buffer too small (%d < %d)", len(dst), height*rowBytes)
	}
	if int64(len(src)) < int64(stride)*int64(height) {
		return fmt.Errorf("webview/shm: src buffer too small (%d < %d)", len(src), int64(stride)*int64(height))
	}

	switch format {
	case DRMFormatARGB8888:
		// Little-endian memory layout: B, G, R, A -> R, G, B, A.
		for y := range height {
			srow := src[y*stride : y*stride+rowBytes]
			drow := dst[y*rowBytes : (y+1)*rowBytes]
			for x := 0; x < rowBytes; x += 4 {
				drow[x+0] = srow[x+2]
				drow[x+1] = srow[x+1]
				drow[x+2] = srow[x+0]
				drow[x+3] = srow[x+3]
			}
		}
	case DRMFormatXRGB8888:
		// Little-endian memory layout: B, G, R, X -> R, G, B, 0xff.
		for y := range height {
			srow := src[y*stride : y*stride+rowBytes]
			drow := dst[y*rowBytes : (y+1)*rowBytes]
			for x := 0; x < rowBytes; x += 4 {
				drow[x+0] = srow[x+2]
				drow[x+1] = srow[x+1]
				drow[x+2] = srow[x+0]
				drow[x+3] = 0xff
			}
		}
	case DRMFormatABGR8888:
		// Little-endian memory layout is already R, G, B, A.
		if stride == rowBytes {
			copy(dst[:height*rowBytes], src[:height*rowBytes])
		} else {
			for y := range height {
				copy(dst[y*rowBytes:(y+1)*rowBytes], src[y*stride:y*stride+rowBytes])
			}
		}
	case DRMFormatXBGR8888:
		// Little-endian memory layout: R, G, B, X -> R, G, B, 0xff.
		for y := range height {
			srow := src[y*stride : y*stride+rowBytes]
			drow := dst[y*rowBytes : (y+1)*rowBytes]
			for x := 0; x < rowBytes; x += 4 {
				drow[x+0] = srow[x+0]
				drow[x+1] = srow[x+1]
				drow[x+2] = srow[x+2]
				drow[x+3] = 0xff
			}
		}
	default:
		return fmt.Errorf("webview/shm: unsupported pixel format 0x%08x", format)
	}
	return nil
}
