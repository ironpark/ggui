// Package clipimage turns the images system clipboards hold into PNG, the
// one encoding platform.ImageClipboard hands out.
package clipimage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"

	"golang.org/x/image/bmp"
)

// pngSignature opens every PNG stream.
const pngSignature = "\x89PNG\r\n\x1a\n"

// TrimPNG is the PNG stream that b opens with, without what follows its
// IEND chunk, as a clipboard's memory block, rounded up in size, can hold.
// ok is false when b does not hold a whole PNG stream.
func TrimPNG(b []byte) (png []byte, ok bool) {
	if !bytes.HasPrefix(b, []byte(pngSignature)) {
		return nil, false
	}
	off := len(pngSignature)
	for off+12 <= len(b) {
		n := binary.BigEndian.Uint32(b[off:])
		end := off + 12 + int(n)
		if n > 1<<31-1 || end > len(b) || end < off {
			return nil, false
		}
		if string(b[off+4:off+8]) == "IEND" {
			return b[:end], true
		}
		off = end
	}
	return nil, false
}

// The DIB header fields and values FromDIB reads.
const (
	infoHeaderLen = 40 // BITMAPINFOHEADER
	v4HeaderLen   = 108
	biRGB         = 0
	biBitfields   = 3
	maxSide       = 1 << 20
)

// errDIB is the error for a DIB too short for what its header says.
var errDIB = errors.New("clipimage: truncated DIB")

// FromDIB encodes as PNG the packed device-independent bitmap dib, a
// BITMAPINFO header with its color table and pixels as the Windows
// clipboard holds them as CF_DIB and CF_DIBV5. Uncompressed 1, 4, 8, 24
// and 32-bit bitmaps are read, 32-bit ones with their alpha when their
// header has an alpha mask and the alpha is not all zero, as apps that
// leave it unset write it.
func FromDIB(dib []byte) ([]byte, error) {
	if len(dib) < infoHeaderLen {
		return nil, errDIB
	}
	le := binary.LittleEndian
	hdrLen := int(le.Uint32(dib[0:]))
	if hdrLen < infoHeaderLen || hdrLen > len(dib) {
		return nil, errDIB
	}
	hdr := bytes.Clone(dib[:hdrLen])
	rest := dib[hdrLen:]
	width, height := int64(int32(le.Uint32(hdr[4:]))), int64(int32(le.Uint32(hdr[8:])))
	bpp := le.Uint16(hdr[14:])
	compression := le.Uint32(hdr[16:])
	colorUsed := le.Uint32(hdr[32:])
	// No display is anywhere near this large, and sizes stay in range.
	if abs(width) > maxSide || abs(height) > maxSide {
		return nil, bmp.ErrUnsupported
	}

	// A 32-bit bitmap whose header has no alpha mask, or whose alpha is
	// all zero, is opaque.
	opaque := bpp == 32 && hdrLen < v4HeaderLen
	if compression == biBitfields && bpp == 32 {
		var masks []byte
		switch {
		case hdrLen == infoHeaderLen:
			// The masks follow a BITMAPINFOHEADER, between it and the
			// colors.
			if len(rest) < 12 {
				return nil, errDIB
			}
			masks, rest = rest[:12], rest[12:]
		case hdrLen >= infoHeaderLen+16:
			// The header holds the masks, alpha's among them.
			masks = hdr[40:52]
			// Some writers repeat the masks after a larger header too.
			if len(rest) >= 12 && bytes.Equal(rest[:12], masks) &&
				int64(len(rest)-12) >= dibStride(width, bpp)*abs(height) {
				rest = rest[12:]
			}
			if le.Uint32(hdr[52:]) == 0 {
				opaque = true
			}
		default:
			return nil, bmp.ErrUnsupported
		}
		// The BMP decoder reads only the masks of BGRA order, as plain
		// RGB.
		if le.Uint32(masks[0:]) != 0xff0000 || le.Uint32(masks[4:]) != 0xff00 || le.Uint32(masks[8:]) != 0xff {
			return nil, bmp.ErrUnsupported
		}
		le.PutUint32(hdr[16:], biRGB)
	}

	colors := int64(colorUsed)
	if colors == 0 && bpp <= 8 {
		colors = 1 << bpp
	}
	// The decoder makes the image before it reads the pixels, so a header
	// that claims more pixels than came is turned away first.
	if int64(len(rest)) < colors*4+dibStride(width, bpp)*abs(height) {
		return nil, errDIB
	}
	// The BMP file header the decoder wants in front of the DIB.
	pixelOffset := 14 + int64(hdrLen) + colors*4
	size := 14 + int64(hdrLen) + int64(len(rest))
	if pixelOffset > size || size > 1<<32-1 {
		return nil, errDIB
	}
	file := make([]byte, 0, size)
	file = append(file, 'B', 'M')
	file = le.AppendUint32(file, uint32(size))
	file = le.AppendUint32(file, 0)
	file = le.AppendUint32(file, uint32(pixelOffset))
	file = append(file, hdr...)
	file = append(file, rest...)

	img, err := bmp.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	if n, ok := img.(*image.NRGBA); ok && (opaque || allTransparent(n)) {
		for i := 3; i < len(n.Pix); i += 4 {
			n.Pix[i] = 0xff
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// dibStride is the bytes in a row of a DIB width pixels wide: rows are
// padded to 4 bytes.
func dibStride(width int64, bpp uint16) int64 {
	return (abs(width)*int64(bpp) + 31) / 32 * 4
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// allTransparent reports whether every pixel of n has alpha 0.
func allTransparent(n *image.NRGBA) bool {
	for i := 3; i < len(n.Pix); i += 4 {
		if n.Pix[i] != 0 {
			return false
		}
	}
	return true
}
