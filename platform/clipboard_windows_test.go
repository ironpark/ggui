//go:build windows

package platform

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
)

// setClipboard puts data on the clipboard, by format, as an app copying
// would. pad is added to each block, as the memory a block is in can be
// larger than what it holds.
func setClipboard(t *testing.T, data map[uintptr][]byte, pad int) {
	t.Helper()
	clipboardMu.Lock()
	defer clipboardMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !open() {
		t.Skip("another program holds the clipboard")
	}
	defer procCloseClipboard.Call()
	if r, _, err := procEmptyClipboard.Call(); r == 0 {
		t.Fatalf("EmptyClipboard: %v", err)
	}
	for format, b := range data {
		h, _, _ := win32.GlobalAlloc.Call(gmemMoveable, uintptr(len(b)+pad))
		if h == 0 {
			t.Fatal("GlobalAlloc failed")
		}
		p, _, _ := win32.GlobalLock.Call(h)
		if p == 0 {
			win32.GlobalFree.Call(h)
			t.Fatal("GlobalLock failed")
		}
		copy(unsafe.Slice(win32.Deref[byte](p), len(b)+pad), b)
		win32.GlobalUnlock.Call(h)
		if r, _, err := procSetClipboardData.Call(format, h); r == 0 {
			win32.GlobalFree.Call(h)
			t.Fatalf("SetClipboardData: %v", err)
		}
	}
}

// testImage is 2x1: red, then half-transparent blue.
func testImage() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{0xff, 0, 0, 0xff})
	img.SetNRGBA(1, 0, color.NRGBA{0, 0, 0xff, 0x80})
	return img
}

func testDIBV5() []byte {
	le := binary.LittleEndian
	h := make([]byte, 124)
	le.PutUint32(h[0:], 124)
	le.PutUint32(h[4:], 2)
	le.PutUint32(h[8:], 1)
	le.PutUint16(h[12:], 1)
	le.PutUint16(h[14:], 32)
	le.PutUint32(h[16:], 3)
	le.PutUint32(h[40:], 0xff0000)
	le.PutUint32(h[44:], 0xff00)
	le.PutUint32(h[48:], 0xff)
	le.PutUint32(h[52:], 0xff000000)
	return append(h, 0, 0, 0xff, 0xff, 0xff, 0, 0, 0x80)
}

func testDIB24() []byte {
	le := binary.LittleEndian
	h := make([]byte, 40)
	le.PutUint32(h[0:], 40)
	le.PutUint32(h[4:], 2)
	le.PutUint32(h[8:], 1)
	le.PutUint16(h[12:], 1)
	le.PutUint16(h[14:], 24)
	// Red, then blue, padded to 8 bytes.
	return append(h, 0, 0, 0xff, 0xff, 0, 0, 0, 0)
}

// TestReadWindowsImageSelection exercises format priority and fallback
// without touching the desktop clipboard.
func TestReadWindowsImageSelection(t *testing.T) {
	var enc bytes.Buffer
	if err := png.Encode(&enc, testImage()); err != nil {
		t.Fatal(err)
	}
	const fmtPNG, fmtImagePNG = uintptr(0xC001), uintptr(0xC002)
	fmts := []uintptr{fmtPNG, fmtImagePNG}
	read := func(store map[uintptr][]byte) ([]byte, bool, []uintptr) {
		var fetched []uintptr
		got, ok := readWindowsImage(fmts, func(fn func(func(uintptr) []byte)) {
			fn(func(f uintptr) []byte {
				fetched = append(fetched, f)
				return store[f]
			})
		})
		return got, ok, fetched
	}

	t.Run("malformed PNG falls back to DIBV5", func(t *testing.T) {
		badPNG := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x00IEND\x00\x00\x00\x00")
		got, ok, _ := read(map[uintptr][]byte{fmtPNG: badPNG, cfDIBV5: testDIBV5()})
		if !ok {
			t.Fatal("expected fallback to CF_DIBV5")
		}
		if _, err := png.Decode(bytes.NewReader(got)); err != nil {
			t.Fatalf("fallback produced invalid PNG: %v", err)
		}
	})

	t.Run("image/png format used when PNG absent", func(t *testing.T) {
		got, ok, _ := read(map[uintptr][]byte{fmtImagePNG: append(bytes.Clone(enc.Bytes()), make([]byte, 7)...)})
		if !ok || !bytes.Equal(got, enc.Bytes()) {
			t.Fatalf("got %d bytes, %v; want %d bytes", len(got), ok, enc.Len())
		}
	})

	t.Run("CF_DIBV5 skips redundant CF_DIB fetch", func(t *testing.T) {
		_, ok, fetched := read(map[uintptr][]byte{cfDIBV5: testDIBV5(), cfDIB: testDIB24()})
		if !ok {
			t.Fatal("expected CF_DIBV5 to succeed")
		}
		for _, f := range fetched {
			if f == cfDIB {
				t.Fatalf("fetched CF_DIB unnecessarily when CF_DIBV5 succeeded: %v", fetched)
			}
		}
	})

	t.Run("invalid CF_DIBV5 falls back to CF_DIB", func(t *testing.T) {
		got, ok, _ := read(map[uintptr][]byte{cfDIBV5: []byte("bad"), cfDIB: testDIB24()})
		if !ok {
			t.Fatal("expected fallback to CF_DIB")
		}
		img, err := png.Decode(bytes.NewReader(got))
		if err != nil {
			t.Fatalf("fallback produced invalid PNG: %v", err)
		}
		if g := color.NRGBAModel.Convert(img.At(0, 0)); g != (color.NRGBA{0xff, 0, 0, 0xff}) {
			t.Errorf("pixel 0 = %v, want opaque red", g)
		}
	})
}

func TestWinClipboardReadImage(t *testing.T) {
	if testing.Short() {
		t.Skip("touches the user's clipboard")
	}
	fmts := pngFormats()
	if len(fmts) == 0 {
		t.Fatal("RegisterClipboardFormatW returned no PNG formats")
	}
	c := NativeClipboard()
	saved := c.Read()
	defer c.Write(saved)

	var enc bytes.Buffer
	if err := png.Encode(&enc, testImage()); err != nil {
		t.Fatal(err)
	}

	t.Run("PNG", func(t *testing.T) {
		setClipboard(t, map[uintptr][]byte{fmts[0]: enc.Bytes()}, 13)
		got, ok := ReadImage(c)
		if !ok || !bytes.Equal(got, enc.Bytes()) {
			t.Fatalf("ReadImage = %d bytes, %v; want the %d of the PNG put there", len(got), ok, enc.Len())
		}
	})

	t.Run("DIBV5", func(t *testing.T) {
		setClipboard(t, map[uintptr][]byte{cfDIBV5: testDIBV5()}, 0)
		got, ok := ReadImage(c)
		if !ok {
			t.Fatal("ReadImage found no image")
		}
		img, err := png.Decode(bytes.NewReader(got))
		if err != nil {
			t.Fatalf("ReadImage gave no PNG: %v", err)
		}
		want := testImage()
		for x := range 2 {
			if g, w := color.NRGBAModel.Convert(img.At(x, 0)), want.NRGBAAt(x, 0); g != w {
				t.Errorf("pixel %d = %v, want %v", x, g, w)
			}
		}
	})

	t.Run("DIB", func(t *testing.T) {
		setClipboard(t, map[uintptr][]byte{cfDIB: testDIB24()}, 0)
		got, ok := ReadImage(c)
		if !ok {
			t.Fatal("ReadImage found no image")
		}
		img, err := png.Decode(bytes.NewReader(got))
		if err != nil {
			t.Fatalf("ReadImage gave no PNG: %v", err)
		}
		if g := color.NRGBAModel.Convert(img.At(0, 0)); g != (color.NRGBA{0xff, 0, 0, 0xff}) {
			t.Errorf("pixel 0 = %v, want opaque red", g)
		}
		if g := color.NRGBAModel.Convert(img.At(1, 0)); g != (color.NRGBA{0, 0, 0xff, 0xff}) {
			t.Errorf("pixel 1 = %v, want opaque blue", g)
		}
	})

	t.Run("text", func(t *testing.T) {
		c.Write("no image here")
		if got := c.Read(); got != "no image here" {
			t.Fatalf("Read = %q, want %q", got, "no image here")
		}
		if got, ok := ReadImage(c); ok {
			t.Fatalf("ReadImage = %d bytes with only text on the clipboard", len(got))
		}
	})
}
