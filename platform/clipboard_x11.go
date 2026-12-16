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
var clipboardDecoders = map[string]clipboardDecoder{
	"image/jpeg": {jpeg.DecodeConfig, jpeg.Decode},
	"image/gif":  {gif.DecodeConfig, gif.Decode},
}

// clipboardDecoder reads an image of one type, and its size alone.
type clipboardDecoder struct {
	config func(io.Reader) (image.Config, error)
	decode func(io.Reader) (image.Image, error)
}

// The largest image read from the clipboard. A decoder makes the whole
// image its header claims before it reads a pixel, so a header of a few
// bytes could ask for gigabytes; the size is checked first. 1<<26 pixels
// is twice an 8K screen.
const (
	clipboardMaxSide   = 1 << 20
	clipboardMaxPixels = 1 << 26
)

// clipboardImageFits reports whether data, read by config, holds an image
// no larger than the clipboard reads.
func clipboardImageFits(config func(io.Reader) (image.Config, error), data []byte) bool {
	cfg, err := config(bytes.NewReader(data))
	if err != nil {
		return false
	}
	w, h := int64(cfg.Width), int64(cfg.Height)
	return w > 0 && h > 0 && w <= clipboardMaxSide && h <= clipboardMaxSide && w*h <= clipboardMaxPixels
}

// ReadImage implements ImageClipboard.
func (c *x11Clipboard) ReadImage() ([]byte, bool) {
	data, typ, err := ggwd.ClipboardData(clipboardImageTypes...)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	if typ == "image/png" {
		if !clipboardImageFits(png.DecodeConfig, data) {
			return nil, false
		}
		return data, true
	}
	return toPNG(data, typ)
}

// toPNG decodes data, an image of type typ, and encodes it as PNG, quickly
// rather than small, as a paste waits for it.
func toPNG(data []byte, typ string) ([]byte, bool) {
	d, ok := clipboardDecoders[typ]
	if !ok || !clipboardImageFits(d.config, data) {
		return nil, false
	}
	img, err := d.decode(bytes.NewReader(data))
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
