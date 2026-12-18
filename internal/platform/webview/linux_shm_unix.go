//go:build unix && !js

package webview

import (
	"fmt"
	"image"
	"io"
	"os"

	"github.com/ironpark/ggfx"
	"golang.org/x/sys/unix"
)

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
	mapped, err := readPayload(fd, shmSize)
	if err != nil {
		return nil, fmt.Errorf("webview/shm: read %d bytes: %w", shmSize, err)
	}
	return s.UploadBytes(width, height, stride, format, mapped)
}

func readSHMFDToRGBA(fd int, width, height, stride int, format uint32, shmSize int64) (*image.RGBA, error) {
	return readSHMFDIntoRGBA(nil, fd, width, height, stride, format, shmSize)
}

func readSHMFDIntoRGBA(dst *image.RGBA, fd int, width, height, stride int, format uint32, shmSize int64) (*image.RGBA, error) {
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
	var mapped []byte
	if immutablePayload(fd) {
		if err := checkPayload(fd, shmSize); err != nil {
			return nil, err
		}
		mapped, _ = unix.Mmap(fd, 0, int(shmSize), unix.PROT_READ, unix.MAP_SHARED)
	}
	if mapped != nil {
		defer unix.Munmap(mapped)
	} else {
		var err error
		mapped, err = readPayload(fd, shmSize)
		if err != nil {
			return nil, err
		}
	}
	wantRect := image.Rect(0, 0, width, height)
	out := dst
	if out == nil || out.Rect != wantRect || out.Stride != width*4 || len(out.Pix) != width*height*4 {
		out = image.NewRGBA(wantRect)
	}
	if err := convertPixelsToRGBA(out.Pix, mapped, width, height, stride, format); err != nil {
		return nil, err
	}
	return out, nil
}

func checkPayload(fd int, n int64) error {
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || n <= 0 || n > maxIPCSHMSize || st.Size < n {
		return io.ErrUnexpectedEOF
	}
	return nil
}

// Unsealed files and scheme payloads need owned bytes. A concurrent
// truncate becomes a short read instead of a SIGBUS in the GUI.
func readPayload(fd int, n int64) ([]byte, error) {
	if err := checkPayload(fd, n); err != nil {
		return nil, err
	}
	b := make([]byte, int(n))
	for off := 0; off < len(b); {
		k, err := unix.Pread(fd, b[off:], int64(off))
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			return nil, err
		}
		if k == 0 {
			return nil, io.ErrUnexpectedEOF
		}
		off += k
	}
	return b, nil
}

func tempPayload(data []byte) (int, error) {
	f, err := os.CreateTemp("", "ggui-*")
	if err != nil {
		return -1, err
	}
	defer f.Close()
	if err = os.Remove(f.Name()); err != nil {
		return -1, err
	}
	if _, err = f.Write(data); err != nil {
		return -1, err
	}
	return dupFD(int(f.Fd()))
}

const inlineBodyLimit = 64 << 10

func encodeBody(body *[]byte, size *int64) ([]int, error) {
	if len(*body) <= inlineBodyLimit {
		return nil, nil
	}
	if len(*body) > maxIPCSHMSize {
		return nil, errIPCFrameTooLarge
	}
	fd, err := createSHMMemfd(*body)
	if err != nil {
		return nil, err
	}
	*size = int64(len(*body))
	*body = nil
	return []int{fd}, nil
}
