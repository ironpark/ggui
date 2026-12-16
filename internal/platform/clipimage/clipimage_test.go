package clipimage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"golang.org/x/image/bmp"
)

// dib builds a packed DIB: a header hdrLen bytes long, then extra (masks
// or colors) and pixels.
type dib struct {
	hdrLen        int
	width, height int32
	bpp           uint16
	compression   uint32
	sizeImage     uint32
	colorUsed     uint32
	masks         [4]uint32 // in the header, when it is long enough
	extra         []byte
	pixels        []byte
}

func (d dib) bytes() []byte {
	le := binary.LittleEndian
	h := make([]byte, d.hdrLen)
	le.PutUint32(h[0:], uint32(d.hdrLen))
	le.PutUint32(h[4:], uint32(d.width))
	le.PutUint32(h[8:], uint32(d.height))
	le.PutUint16(h[12:], 1)
	le.PutUint16(h[14:], d.bpp)
	le.PutUint32(h[16:], d.compression)
	le.PutUint32(h[20:], d.sizeImage)
	le.PutUint32(h[32:], d.colorUsed)
	if d.hdrLen >= v4HeaderLen {
		for i, m := range d.masks {
			le.PutUint32(h[40+4*i:], m)
		}
	}
	return append(append(h, d.extra...), d.pixels...)
}

var bgraMasks = [4]uint32{0xff0000, 0xff00, 0xff, 0xff000000}

func maskBytes(masks ...uint32) []byte {
	var b []byte
	for _, m := range masks {
		b = binary.LittleEndian.AppendUint32(b, m)
	}
	return b
}

// pixels32 is a 2x2 image in BGRA, bottom row first: red and green on
// top, blue and white below, every pixel with alpha a.
func pixels32(a byte) []byte {
	return []byte{
		0xff, 0, 0, a, 0xff, 0xff, 0xff, a, // blue, white
		0, 0, 0xff, a, 0, 0xff, 0, a, // red, green
	}
}

func decode(t *testing.T, b []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("FromDIB made no PNG: %v", err)
	}
	return img
}

func wantPixels(t *testing.T, img image.Image, a uint8) {
	t.Helper()
	want := map[image.Point]color.NRGBA{
		{0, 0}: {0xff, 0, 0, a},
		{1, 0}: {0, 0xff, 0, a},
		{0, 1}: {0, 0, 0xff, a},
		{1, 1}: {0xff, 0xff, 0xff, a},
	}
	if got := img.Bounds(); got != image.Rect(0, 0, 2, 2) {
		t.Fatalf("bounds = %v, want 2x2", got)
	}
	for p, w := range want {
		if got := color.NRGBAModel.Convert(img.At(p.X, p.Y)).(color.NRGBA); got != w {
			t.Errorf("pixel %v = %v, want %v", p, got, w)
		}
	}
}

func TestFromDIB(t *testing.T) {
	tests := []struct {
		name  string
		dib   dib
		alpha uint8
	}{
		{
			name: "24-bit",
			dib: dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 24, pixels: []byte{
				0xff, 0, 0, 0xff, 0xff, 0xff, 0, 0, // blue, white, padding
				0, 0, 0xff, 0, 0xff, 0, 0, 0, // red, green, padding
			}},
			alpha: 0xff,
		},
		{
			// A BITMAPINFOHEADER says nothing of alpha, and apps leave it 0.
			name:  "32-bit, info header",
			dib:   dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 32, pixels: pixels32(0)},
			alpha: 0xff,
		},
		{
			// Maskless BI_RGB with V4/V5 header leaves byte 3 undefined,
			// even when mixed non-zero bytes appear in the 4th channel.
			name: "32-bit BI_RGB, v4 header",
			dib: dib{hdrLen: v4HeaderLen, width: 2, height: 2, bpp: 32, compression: biRGB,
				pixels: []byte{
					0xff, 0, 0, 0, 0xff, 0xff, 0xff, 0x80,
					0, 0, 0xff, 0xff, 0, 0xff, 0, 0,
				}},
			alpha: 0xff,
		},
		{
			name: "32-bit BI_RGB, v5 header",
			dib: dib{hdrLen: v5HeaderLen, width: 2, height: 2, bpp: 32, compression: biRGB,
				pixels: []byte{
					0xff, 0, 0, 0x80, 0xff, 0xff, 0xff, 0,
					0, 0, 0xff, 0, 0, 0xff, 0, 0xff,
				}},
			alpha: 0xff,
		},
		{
			name: "32-bit bitfields, info header",
			dib: dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 32, compression: biBitfields,
				extra: maskBytes(0xff0000, 0xff00, 0xff), pixels: pixels32(0x80)},
			alpha: 0xff,
		},
		{
			name: "32-bit with alpha, v5 header",
			dib: dib{hdrLen: v5HeaderLen, width: 2, height: 2, bpp: 32, compression: biBitfields,
				masks: bgraMasks, pixels: pixels32(0x80)},
			alpha: 0x80,
		},
		{
			name: "32-bit with alpha all zero, v5 header",
			dib: dib{hdrLen: v5HeaderLen, width: 2, height: 2, bpp: 32, compression: biBitfields,
				masks: bgraMasks, pixels: pixels32(0)},
			alpha: 0xff,
		},
		{
			name: "32-bit with no alpha mask, v5 header",
			dib: dib{hdrLen: v5HeaderLen, width: 2, height: 2, bpp: 32, compression: biBitfields,
				masks: [4]uint32{0xff0000, 0xff00, 0xff, 0}, pixels: pixels32(0x80)},
			alpha: 0xff,
		},
		{
			name: "32-bit, v5 header with the masks repeated after it",
			dib: dib{hdrLen: v5HeaderLen, width: 2, height: 2, bpp: 32, compression: biBitfields,
				masks: bgraMasks, extra: maskBytes(0xff0000, 0xff00, 0xff), pixels: pixels32(0x80)},
			alpha: 0x80,
		},
		{
			name: "32-bit, v5 header with repeated masks and biSizeImage plus padding",
			dib: dib{hdrLen: v5HeaderLen, width: 2, height: 2, bpp: 32, compression: biBitfields,
				sizeImage: 16, masks: bgraMasks,
				extra:  maskBytes(0xff0000, 0xff00, 0xff),
				pixels: append(pixels32(0x80), make([]byte, 8)...)},
			alpha: 0x80,
		},
		{
			name: "8-bit top-down",
			dib: dib{hdrLen: infoHeaderLen, width: 2, height: -2, bpp: 8, colorUsed: 4,
				extra: []byte{
					0, 0, 0xff, 0, // red
					0, 0xff, 0, 0, // green
					0xff, 0, 0, 0, // blue
					0xff, 0xff, 0xff, 0, // white
				},
				pixels: []byte{0, 1, 0, 0, 2, 3, 0, 0}},
			alpha: 0xff,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := FromDIB(tt.dib.bytes())
			if err != nil {
				t.Fatalf("FromDIB: %v", err)
			}
			wantPixels(t, decode(t, out), tt.alpha)
		})
	}
}

// A clipboard's memory block can be larger than the bitmap in it.
func TestFromDIBTrailingBytes(t *testing.T) {
	b := dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 32, pixels: pixels32(0)}.bytes()
	out, err := FromDIB(append(b, make([]byte, 64)...))
	if err != nil {
		t.Fatalf("FromDIB: %v", err)
	}
	wantPixels(t, decode(t, out), 0xff)
}

// Pixels that happen to match the RGB masks with trailing padding past the
// exact repeated-mask length are not mistaken for repeated masks.
func TestFromDIBMasksInPixelsNotStrippedWithPadding(t *testing.T) {
	pixels := maskBytes(0xff0000, 0xff00, 0xff, 0xffffffff)
	b := dib{
		hdrLen:      v5HeaderLen,
		width:       4,
		height:      1,
		bpp:         32,
		compression: biBitfields,
		masks:       bgraMasks,
		pixels:      append(pixels, make([]byte, 16)...),
	}.bytes()
	out, err := FromDIB(b)
	if err != nil {
		t.Fatalf("FromDIB: %v", err)
	}
	img := decode(t, out)
	if got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA); got != (color.NRGBA{0xff, 0, 0, 0}) {
		t.Fatalf("pixel 0 = %v, want transparent red (not shifted)", got)
	}
	if got := color.NRGBAModel.Convert(img.At(3, 0)).(color.NRGBA); got != (color.NRGBA{0xff, 0xff, 0xff, 0xff}) {
		t.Fatalf("pixel 3 = %v, want opaque white", got)
	}
}

func TestFromDIBRejects(t *testing.T) {
	full := dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 32, pixels: pixels32(0)}.bytes()
	// A complete 1-bpp bitmap exceeding maxPixels (1<<26): 16384x8192 = 1<<27
	// pixels requires only 16 MiB of 1-bpp input, which would otherwise
	// allocate 128 MiB+ in image.Paletted.
	big1bpp := dib{
		hdrLen:    infoHeaderLen,
		width:     16384,
		height:    8192,
		bpp:       1,
		colorUsed: 2,
		extra:     make([]byte, 8),
		pixels:    make([]byte, (16384/8)*8192),
	}.bytes()

	tests := []struct {
		name string
		b    []byte
		want error
	}{
		{"empty", nil, errDIB},
		{"short header", full[:20], errDIB},
		{"header longer than the data", binary.LittleEndian.AppendUint32(nil, 4096), errDIB},
		{"truncated pixels", full[:len(full)-3], errDIB},
		{"huge with no pixels", dib{hdrLen: infoHeaderLen, width: 1 << 19, height: 1 << 19, bpp: 32}.bytes(), errDIB},
		{"too large", dib{hdrLen: infoHeaderLen, width: 1 << 21, height: 1, bpp: 32}.bytes(), bmp.ErrUnsupported},
		{"too many pixels 1-bpp", big1bpp, bmp.ErrUnsupported},
		{"header between info and v3", dib{hdrLen: 48, width: 2, height: 2, bpp: 32, compression: biBitfields,
			pixels: pixels32(0)}.bytes(), bmp.ErrUnsupported},
		{"v3 56-byte header", dib{hdrLen: 56, width: 2, height: 2, bpp: 32, compression: biBitfields,
			pixels: pixels32(0)}.bytes(), bmp.ErrUnsupported},
		{"RGBA masks", dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 32, compression: biBitfields,
			extra: maskBytes(0xff, 0xff00, 0xff0000), pixels: pixels32(0)}.bytes(), bmp.ErrUnsupported},
		{"unsupported alpha mask", dib{hdrLen: v5HeaderLen, width: 2, height: 2, bpp: 32, compression: biBitfields,
			masks: [4]uint32{0xff0000, 0xff00, 0xff, 0x0f000000}, pixels: pixels32(0x80)}.bytes(), bmp.ErrUnsupported},
		{"bitfields with no room for masks", dib{hdrLen: infoHeaderLen, width: 0, height: 0, bpp: 32,
			compression: biBitfields}.bytes(), errDIB},
		{"run-length encoded", dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 8, compression: 1,
			pixels: make([]byte, 1024+8)}.bytes(), bmp.ErrUnsupported},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := FromDIB(tt.b)
			if err == nil {
				t.Fatal("FromDIB succeeded")
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("FromDIB error = %v, want %v", err, tt.want)
			}
		})
	}
}

func FuzzFromDIB(f *testing.F) {
	f.Add(dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 32, pixels: pixels32(0)}.bytes())
	f.Add(dib{hdrLen: v5HeaderLen, width: 2, height: -2, bpp: 32, compression: biBitfields, masks: bgraMasks,
		extra: maskBytes(0xff0000, 0xff00, 0xff), pixels: pixels32(0x80)}.bytes())
	f.Add(dib{hdrLen: infoHeaderLen, width: 2, height: 2, bpp: 8, extra: make([]byte, 1024), pixels: make([]byte, 8)}.bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		out, err := FromDIB(b)
		if err == nil {
			decode(t, out)
		}
	})
}

func TestTrimPNG(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	enc := buf.Bytes()

	if got, ok := TrimPNG(enc); !ok || !bytes.Equal(got, enc) {
		t.Errorf("TrimPNG(png) = %d bytes, %v; want it whole", len(got), ok)
	}
	padded := append(bytes.Clone(enc), make([]byte, 100)...)
	if got, ok := TrimPNG(padded); !ok || !bytes.Equal(got, enc) {
		t.Errorf("TrimPNG(png + padding) = %d bytes, %v; want the %d of the PNG", len(got), ok, len(enc))
	}

	// Signature + empty IEND (no IHDR).
	bareIEND := append([]byte(pngSignature), 0, 0, 0, 0, 'I', 'E', 'N', 'D', 0, 0, 0, 0)
	// Valid PNG with corrupted IHDR CRC.
	badCRC := bytes.Clone(enc)
	badCRC[len(pngSignature)+4+4+13] ^= 0xff
	// Non-empty IEND chunk.
	nonEmptyIEND := append(bytes.Clone(enc[:len(enc)-12]), 0, 0, 0, 1, 'I', 'E', 'N', 'D', 'x', 0, 0, 0, 0)

	for name, b := range map[string][]byte{
		"empty":          nil,
		"not a PNG":      []byte("GIF89a and more bytes than a chunk"),
		"no IEND":        enc[:len(enc)-12],
		"cut in IEND":    enc[:len(enc)-2],
		"huge chunk":     append([]byte(pngSignature), 0xff, 0xff, 0xff, 0xff, 'I', 'D', 'A', 'T', 0, 0, 0, 0),
		"signature only": []byte(pngSignature),
		"bare IEND":      bareIEND,
		"bad IHDR CRC":   badCRC,
		"non-empty IEND": nonEmptyIEND,
	} {
		if _, ok := TrimPNG(b); ok {
			t.Errorf("TrimPNG(%s) = ok, want not", name)
		}
	}
}

func FuzzTrimPNG(f *testing.F) {
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1)))
	f.Add(buf.Bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		if got, ok := TrimPNG(b); ok {
			if !bytes.HasPrefix(b, got) {
				t.Fatal("TrimPNG returned bytes b does not open with")
			}
			if _, err := png.DecodeConfig(bytes.NewReader(got)); err != nil {
				t.Fatalf("TrimPNG returned bytes png.DecodeConfig rejected: %v", err)
			}
		}
	})
}

func TestFits(t *testing.T) {
	for _, c := range []struct {
		w, h int
		want bool
	}{
		{1, 1, true},
		{7680, 4320, true},
		{1 << 13, 1 << 13, true},
		{1 << 13, 1<<13 + 1, false},
		{maxSide + 1, 1, false},
		{0, 10, false},
		{-1, 10, false},
		{65535, 65535, false},
	} {
		if got := Fits(image.Config{Width: c.w, Height: c.h}); got != c.want {
			t.Errorf("Fits(%dx%d) = %v, want %v", c.w, c.h, got, c.want)
		}
	}
}
