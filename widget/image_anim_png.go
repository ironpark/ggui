package widget

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"time"
)

// pngFile is an animated PNG taken apart, not decoded: each frame is
// decoded from its own bytes when it is to be shown.
type pngFile struct {
	header [13]byte    // what IHDR holds: the size, and how the pixels are stored
	before []byte      // the chunks between IHDR and the image data, whole: the palette, the gamma
	frames []pngFrame  // those of the animation, which the picture a still reader sees may not be one of
	size   image.Point // the picture's
	plays  int         // times it is shown through before the last frame stays, 0 for ever
	bytes  int64       // the file's length
}

// pngFrame is one frame as the file has it.
type pngFrame struct {
	at      image.Rectangle
	delay   time.Duration
	dispose byte
	replace bool
	data    [][]byte // its compressed pixels, in the pieces the file has them in
}

const pngSignature = "\x89PNG\r\n\x1a\n"

// parsePNG takes the animated PNG in data apart, without decoding any of
// it. It returns nil for what is not a PNG with an animation of at least
// two frames, and stops at the first chunk that does not parse or frame
// that does not fit the picture, keeping the frames before it.
func parsePNG(data []byte) *pngFile {
	if len(data) < len(pngSignature)+25 || string(data[:len(pngSignature)]) != pngSignature {
		return nil
	}
	f := &pngFile{bytes: int64(len(data))}
	var (
		animated bool      // acTL was read, before the image data
		pixels   bool      // the image data has begun
		cur      *pngFrame // the frame whose data is being read
		first    *pngFrame // the one that is the picture a still reader sees
	)
	// end closes the frame being read, which counts when it has data.
	end := func() {
		if cur != nil && len(cur.data) > 0 {
			f.frames = append(f.frames, *cur)
		}
		cur = nil
	}
read:
	for p := len(pngSignature); p+12 <= len(data); {
		n := int(binary.BigEndian.Uint32(data[p:]))
		if n < 0 || n > len(data)-p-12 {
			break
		}
		kind, body, whole := string(data[p+4:p+8]), data[p+8:p+8+n:p+8+n], data[p:p+12+n:p+12+n]
		p += 12 + n
		switch kind {
		case "IHDR":
			if n != len(f.header) || f.size != (image.Point{}) {
				return nil
			}
			copy(f.header[:], body)
			w, h := binary.BigEndian.Uint32(body), binary.BigEndian.Uint32(body[4:])
			if w == 0 || h == 0 || w > 1<<30 || h > 1<<30 {
				return nil
			}
			f.size = image.Pt(int(w), int(h))
		case "acTL":
			if n != 8 || pixels || animated || f.size == (image.Point{}) {
				return nil
			}
			animated = true
			// How many times it is shown through, 0 for ever.
			f.plays = int(min(binary.BigEndian.Uint32(body[4:]), 1<<30))
		case "fcTL":
			end()
			if !animated || n != 26 {
				break read
			}
			w, h := int64(binary.BigEndian.Uint32(body[4:])), int64(binary.BigEndian.Uint32(body[8:]))
			x, y := int64(binary.BigEndian.Uint32(body[12:])), int64(binary.BigEndian.Uint32(body[16:]))
			if w == 0 || h == 0 || x+w > int64(f.size.X) || y+h > int64(f.size.Y) {
				break read
			}
			// The delay is a fraction of a second, in hundredths when it
			// names no denominator.
			num, den := time.Duration(binary.BigEndian.Uint16(body[20:])), time.Duration(binary.BigEndian.Uint16(body[22:]))
			if den == 0 {
				den = 100
			}
			cur = &pngFrame{
				at:      image.Rect(int(x), int(y), int(x+w), int(y+h)),
				delay:   frameDelay(num * time.Second / den),
				replace: body[25] == 0,
			}
			switch body[24] {
			case 1:
				cur.dispose = disposeBackground
			case 2:
				cur.dispose = disposePrevious
			}
		case "IDAT":
			// The picture a still reader sees is the first frame when a
			// frame was announced before it, and no frame otherwise.
			if !animated {
				return nil
			}
			if cur != nil && !pixels {
				if cur.at.Size() != f.size {
					break read
				}
				first = cur
			}
			if cur != nil && cur == first {
				cur.data = append(cur.data, body)
			}
			pixels = true
		case "fdAT":
			if cur == nil || !pixels || n < 4 {
				break read
			}
			cur.data = append(cur.data, body[4:]) // after its place in the sequence
		case "IEND":
			break read
		default:
			if !pixels {
				f.before = append(f.before, whole...)
			}
		}
	}
	end()
	if !animated || len(f.frames) < 2 {
		return nil
	}
	return f
}

// anim is f as the frameDecoder takes it.
func (f *pngFile) anim() *animFile {
	return &animFile{size: f.size, n: len(f.frames), plays: f.plays, bytes: f.bytes, decode: f.decode}
}

// decode decodes frame i alone, as a PNG of that one frame: the file's
// own header for a picture of the frame's size, what goes before the
// pixels, and the frame's pixels.
func (f *pngFile) decode(i int) (animFrame, bool) {
	fr := &f.frames[i]
	header := f.header
	binary.BigEndian.PutUint32(header[:], uint32(fr.at.Dx()))
	binary.BigEndian.PutUint32(header[4:], uint32(fr.at.Dy()))
	parts := make([]io.Reader, 0, 4+3*len(fr.data))
	parts = append(parts, bytes.NewReader([]byte(pngSignature)))
	parts = pngChunk(parts, "IHDR", header[:])
	parts = append(parts, bytes.NewReader(f.before))
	for _, d := range fr.data {
		parts = pngChunk(parts, "IDAT", d)
	}
	parts = pngChunk(parts, "IEND", nil)
	m, err := png.Decode(io.MultiReader(parts...))
	if err != nil || m.Bounds().Size() != fr.at.Size() {
		return animFrame{}, false
	}
	return animFrame{img: m, at: fr.at, delay: fr.delay, dispose: fr.dispose, replace: fr.replace}, true
}

// pngChunk adds to parts a chunk of the kind and body given: its length
// and kind, the body, which is not copied, and the sum of the two last.
func pngChunk(parts []io.Reader, kind string, body []byte) []io.Reader {
	head := make([]byte, 8, 12)
	binary.BigEndian.PutUint32(head, uint32(len(body)))
	copy(head[4:], kind)
	sum := crc32.Update(crc32.ChecksumIEEE(head[4:8]), crc32.IEEETable, body)
	tail := binary.BigEndian.AppendUint32(head[8:8], sum)
	return append(parts, bytes.NewReader(head), bytes.NewReader(body), bytes.NewReader(tail))
}
