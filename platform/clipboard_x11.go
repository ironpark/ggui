//go:build !darwin && !windows && !js

package platform

import (
	"bytes"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"slices"

	"github.com/ironpark/ggui/internal/platform/clipimage"
	"github.com/ironpark/ggwd"
	"golang.org/x/image/bmp"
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
var clipboardImageTypes = []string{"image/png", "image/jpeg", "image/bmp", "image/gif"}

// clipboardDecoders read the types other than PNG, called by the type the
// clipboard names rather than by what image.Decode sniffs. They are those
// package image reads here anyway: widget registers JPEG and GIF, and
// clipimage, which Windows shares, BMP. x/image/webp would register WebP
// with package image on import, so it is left out. A GIF gives its first
// frame.
var clipboardDecoders = map[string]clipboardDecoder{
	"image/jpeg": {jpeg.DecodeConfig, jpeg.Decode},
	"image/bmp":  {bmp.DecodeConfig, bmp.Decode},
	"image/gif":  {gif.DecodeConfig, gif.Decode},
}

// clipboardDecoder reads an image of one type, and its size alone.
type clipboardDecoder struct {
	config func(io.Reader) (image.Config, error)
	decode func(io.Reader) (image.Image, error)
}

// clipboardData reads the clipboard in the first of types it holds; tests
// replace it.
var clipboardData = ggwd.ClipboardData

// ReadImage implements ImageClipboard. When what the clipboard holds in one
// type is no image it can read, it tries the types after it.
func (c *x11Clipboard) ReadImage() ([]byte, bool) {
	types := clipboardImageTypes
	for len(types) > 0 {
		data, typ, err := clipboardData(types...)
		i := slices.Index(types, typ)
		if err != nil || i < 0 {
			return nil, false
		}
		if out, ok := clipboardImage(data, typ); ok {
			return out, true
		}
		types = types[i+1:]
	}
	return nil, false
}

// clipboardImage is data, an image of type typ, as PNG, if it is a whole
// one of a size clipimage.Fits takes. A PNG is handed on as it is, without
// what follows its end.
func clipboardImage(data []byte, typ string) ([]byte, bool) {
	if typ != "image/png" {
		return toPNG(data, typ)
	}
	return clipimage.TrimPNG(data)
}

// toPNG decodes data, an image of type typ, and encodes it as PNG, quickly
// rather than small, as a paste waits for it.
func toPNG(data []byte, typ string) ([]byte, bool) {
	d, ok := clipboardDecoders[typ]
	if !ok {
		return nil, false
	}
	// A decoder makes the whole image its header claims before it reads a
	// pixel, so a header of a few bytes could ask for gigabytes.
	if cfg, err := d.config(bytes.NewReader(data)); err != nil || !clipimage.Fits(cfg) {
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
