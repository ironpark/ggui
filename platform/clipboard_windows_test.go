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
	procEmptyClipboard.Call()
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
			t.Skipf("SetClipboardData: %v", err)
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

func TestWinClipboardReadImage(t *testing.T) {
	if testing.Short() {
		t.Skip("touches the user's clipboard")
	}
	c := NativeClipboard()
	saved := c.Read()
	defer c.Write(saved)

	var enc bytes.Buffer
	if err := png.Encode(&enc, testImage()); err != nil {
		t.Fatal(err)
	}

	t.Run("PNG", func(t *testing.T) {
		setClipboard(t, map[uintptr][]byte{pngFormats()[0]: enc.Bytes()}, 13)
		got, ok := ReadImage(c)
		if !ok || !bytes.Equal(got, enc.Bytes()) {
			t.Fatalf("ReadImage = %d bytes, %v; want the %d of the PNG put there", len(got), ok, enc.Len())
		}
	})

	t.Run("DIBV5", func(t *testing.T) {
		// A BITMAPV5HEADER, BI_BITFIELDS with alpha, bottom-up.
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
		dib := append(h, 0, 0, 0xff, 0xff, 0xff, 0, 0, 0x80)
		setClipboard(t, map[uintptr][]byte{cfDIBV5: dib}, 0)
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

	t.Run("text", func(t *testing.T) {
		c.Write("no image here")
		if got, ok := ReadImage(c); ok {
			t.Fatalf("ReadImage = %d bytes with only text on the clipboard", len(got))
		}
	})
}
