// Package clipimage turns the images system clipboards hold into PNG, the
// one encoding platform.ImageClipboard hands out.
package clipimage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"io"

	"golang.org/x/image/bmp"
)

// pngSignature opens every PNG stream.
const pngSignature = "\x89PNG\r\n\x1a\n"

// TrimPNG is the PNG stream that b opens with, without what follows its
// IEND chunk, as a clipboard's memory block, rounded up in size, can hold.
// ok is false when b does not hold a valid, bounded PNG stream.
func TrimPNG(b []byte) (out []byte, ok bool) {
	if !bytes.HasPrefix(b, []byte(pngSignature)) {
		return nil, false
	}
	off := len(pngSignature)
	for len(b)-off >= 12 {
		n := binary.BigEndian.Uint32(b[off:])
		if uint64(n) > uint64(len(b)-off-12) {
			return nil, false
		}
		typ := string(b[off+4 : off+8])
		if off == len(pngSignature) && (typ != "IHDR" || n != 13) {
			return nil, false
		}
		end := off + 12 + int(n)
		if typ == "IEND" {
			if n != 0 {
				return nil, false
			}
			trimmed := b[:end]
			cfg, err := png.DecodeConfig(bytes.NewReader(trimmed))
			if err != nil || !Fits(cfg) {
				return nil, false
			}
			return trimmed, true
		}
		off = end
	}
	return nil, false
}

// Fits reports whether an image of cfg's size is one a clipboard is read
// for: decoders make the whole image a header claims before they read a
// pixel, so the size of an image from another app is checked first.
func Fits(cfg image.Config) bool {
	w, h := int64(cfg.Width), int64(cfg.Height)
	return w > 0 && h > 0 && w <= maxSide && h <= maxSide && w*h <= maxPixels
}

// The DIB header fields and values FromDIB reads.
const (
	infoHeaderLen = 40  // BITMAPINFOHEADER
	v4HeaderLen   = 108 // BITMAPV4HEADER
	v5HeaderLen   = 124 // BITMAPV5HEADER
	biRGB         = 0
	biBitfields   = 3
	maxSide       = 1 << 20
	maxPixels     = 1 << 26 // 64 megapixels (~256 MiB NRGBA)
)

// errDIB is the error for a DIB too short for what its header says.
var errDIB = errors.New("clipimage: truncated DIB")

// FromDIB encodes as PNG the packed device-independent bitmap dib, a
// BITMAPINFO, BITMAPV4 or BITMAPV5 header with its color table and pixels
// as the Windows clipboard holds them as CF_DIB and CF_DIBV5. Uncompressed
// 1, 2, 4, 8, 24 and 32-bit bitmaps are read, 32-bit ones with their alpha
// when a V4 or V5 BI_BITFIELDS header declares a standard alpha mask and
// the alpha is not all zero, as apps that leave it unset write it.
func FromDIB(dib []byte) ([]byte, error) {
	if len(dib) < infoHeaderLen {
		return nil, errDIB
	}
	le := binary.LittleEndian
	hdrLenU := le.Uint32(dib[0:])
	if hdrLenU < infoHeaderLen || uint64(hdrLenU) > uint64(len(dib)) {
		return nil, errDIB
	}
	if hdrLenU != infoHeaderLen && hdrLenU != v4HeaderLen && hdrLenU != v5HeaderLen {
		return nil, bmp.ErrUnsupported
	}
	hdrLen := int(hdrLenU)
	hdr := bytes.Clone(dib[:hdrLen])
	rest := dib[hdrLen:]
	width, height := int64(int32(le.Uint32(hdr[4:]))), int64(int32(le.Uint32(hdr[8:])))
	bpp := le.Uint16(hdr[14:])
	compression := le.Uint32(hdr[16:])
	sizeImage := le.Uint32(hdr[20:])
	colorUsed := le.Uint32(hdr[32:])
	absW, absH := abs(width), abs(height)
	// No display is anywhere near this large, and sizes stay in range.
	if absW > maxSide || absH > maxSide {
		return nil, bmp.ErrUnsupported
	}

	colors := int64(colorUsed)
	if colors == 0 && bpp <= 8 {
		colors = 1 << bpp
	}

	// A 32-bit bitmap is opaque unless a V4/V5 BI_BITFIELDS header declares
	// the standard alpha mask (and its alpha channel is not all zero).
	// Maskless BI_RGB V4/V5 bitmaps (including Windows-synthesized CF_DIBV5)
	// leave byte 3 undefined, so they stay opaque.
	opaque := bpp == 32
	if compression == biBitfields && bpp == 32 {
		var masks []byte
		switch hdrLen {
		case infoHeaderLen:
			// The masks follow a BITMAPINFOHEADER, between it and the
			// colors.
			if len(rest) < 12 {
				return nil, errDIB
			}
			masks, rest = rest[:12], rest[12:]
		case v4HeaderLen, v5HeaderLen:
			// The header holds the masks, alpha's among them.
			masks = hdr[40:52]
			alphaMask := le.Uint32(hdr[52:])
			switch alphaMask {
			case 0xff000000:
				opaque = false
			case 0:
				opaque = true
			default:
				return nil, bmp.ErrUnsupported
			}
			// Some writers repeat the 12-byte RGB masks after a V4/V5
			// header too. Skip them only when enough bytes remain for the
			// palette and pixels (and biSizeImage, when set, agrees).
			pixelBytes := dibStride(width, bpp) * absH
			need := colors*4 + pixelBytes
			if len(rest) >= 12 && bytes.Equal(rest[:12], masks) &&
				int64(len(rest)-12) >= need &&
				(sizeImage == 0 || int64(len(rest)-12) >= colors*4+int64(sizeImage)) &&
				(sizeImage != 0 || int64(len(rest)) == need+12) {
				rest = rest[12:]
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

	need := colors*4 + dibStride(width, bpp)*absH
	// The decoder makes the image before it reads the pixels, so a header
	// that claims more pixels than came is turned away first.
	if int64(len(rest)) < need {
		return nil, errDIB
	}
	if absW*absH > maxPixels {
		return nil, bmp.ErrUnsupported
	}
	// The BMP file header the decoder wants in front of the DIB.
	pixelOffset := 14 + int64(hdrLen) + colors*4
	size := 14 + int64(hdrLen) + need
	if size > 1<<32-1 {
		return nil, errDIB
	}
	var fileHdr [14]byte
	fileHdr[0], fileHdr[1] = 'B', 'M'
	le.PutUint32(fileHdr[2:], uint32(size))
	le.PutUint32(fileHdr[10:], uint32(pixelOffset))

	r := io.MultiReader(bytes.NewReader(fileHdr[:]), bytes.NewReader(hdr), bytes.NewReader(rest[:need]))
	img, err := bmp.Decode(r)
	if err != nil {
		return nil, err
	}
	if n, ok := img.(*image.NRGBA); ok && (opaque || allTransparent(n)) {
		for i := 3; i < len(n.Pix); i += 4 {
			n.Pix[i] = 0xff
		}
	}
	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&out, img); err != nil {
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
