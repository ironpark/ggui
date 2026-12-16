//go:build !darwin && !windows && !js

package platform

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"

	"github.com/ironpark/ggwd"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

func nativeClipboard() Clipboard { return &x11Clipboard{} }

// x11Clipboard delegates to ggwd.ClipboardText, ggwd.SetClipboardText and
// ggwd.ClipboardData, which back both X11 (CLIPBOARD selection) and Wayland
// (wl_data_device). Before the app runs, what is copied is kept in memory.
type x11Clipboard struct {
	mem MemoryClipboard
}

func (c *x11Clipboard) Read() string {
	s, err := ggwd.ClipboardText()
	if err != nil {
		return c.mem.Read()
	}
	return s
}

func (c *x11Clipboard) Write(s string) {
	if ggwd.SetClipboardText(s) != nil {
		c.mem.Write(s)
	}
}

// clipboardImageTypes are the types an image is read from the clipboard
// in, most wanted first. Apps that copy an image nearly all offer PNG; one
// of the others is turned into PNG.
var clipboardImageTypes = []string{"image/png", "image/jpeg", "image/bmp", "image/gif", "image/webp"}

// ReadImage implements ImageClipboard.
func (c *x11Clipboard) ReadImage() ([]byte, bool) {
	data, typ, err := ggwd.ClipboardData(clipboardImageTypes...)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	if typ == "image/png" {
		return data, true
	}
	return toPNG(data)
}

// toPNG decodes an image in any format registered with package image and
// encodes it as PNG.
func toPNG(data []byte) ([]byte, bool) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, false
	}
	return buf.Bytes(), true
}
