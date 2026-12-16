//go:build !darwin && !windows && !js

package platform

import (
	"bytes"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"

	"github.com/ironpark/ggwd"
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
var clipboardImageTypes = []string{"image/png", "image/jpeg", "image/gif"}

// clipboardDecoders read the types other than PNG, called by the type the
// clipboard names rather than by what image.Decode sniffs. They are those
// ggui reads on every platform: x/image's bmp and webp would register
// themselves with package image on import, and so change what
// image.Decode reads on Linux alone. A GIF gives its first frame.
var clipboardDecoders = map[string]func(io.Reader) (image.Image, error){
	"image/jpeg": jpeg.Decode,
	"image/gif":  gif.Decode,
}

// ReadImage implements ImageClipboard.
func (c *x11Clipboard) ReadImage() ([]byte, bool) {
	data, typ, err := ggwd.ClipboardData(clipboardImageTypes...)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	if typ == "image/png" {
		return data, true
	}
	return toPNG(data, typ)
}

// toPNG decodes data, an image of type typ, and encodes it as PNG, quickly
// rather than small, as a paste waits for it.
func toPNG(data []byte, typ string) ([]byte, bool) {
	decode, ok := clipboardDecoders[typ]
	if !ok {
		return nil, false
	}
	img, err := decode(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, false
	}
	return buf.Bytes(), true
}
