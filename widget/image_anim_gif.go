package widget

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/gif"
	"io"
	"time"
)

// gifFile is an animated GIF taken apart, not decoded: each frame is
// decoded from its own bytes when it is to be shown.
type gifFile struct {
	head   []byte      // the header, the screen's size and the global color table
	frames [][]byte    // each frame's blocks: its extensions, descriptor and data
	size   image.Point // the picture's
	plays  int         // times it is shown through before the last frame stays, 0 for ever
	bytes  int64       // the file's length
}

// parseGIF takes the GIF in data apart, without decoding any of it. It
// returns nil for what is not a GIF of at least two frames, and stops at
// the first block that does not parse, keeping the frames before it.
func parseGIF(data []byte) *gifFile {
	if len(data) < 13 || string(data[:3]) != "GIF" {
		return nil
	}
	p := 13
	if flags := data[10]; flags&0x80 != 0 {
		p += 3 << (flags&7 + 1) // the global color table
	}
	if p > len(data) {
		return nil
	}
	f := &gifFile{
		head:  data[:p:p],
		size:  image.Pt(int(binary.LittleEndian.Uint16(data[6:])), int(binary.LittleEndian.Uint16(data[8:]))),
		plays: 1, // a GIF that does not say is shown once
		bytes: int64(len(data)),
	}
	// skip passes the data sub-blocks at p, each led by its length, to
	// after the empty one that ends them.
	skip := func() bool {
		for p < len(data) {
			n := int(data[p])
			p += 1 + n
			if n == 0 {
				return p <= len(data)
			}
		}
		return false
	}
	start := p // where the blocks of the frame being read begin
read:
	for p < len(data) {
		switch data[p] {
		case 0x21: // an extension: its label, then sub-blocks
			if ext := data[p:]; len(ext) >= 19 && ext[1] == 0xFF && ext[2] == 11 && string(ext[3:14]) == "NETSCAPE2.0" && ext[14] == 3 && ext[15] == 1 {
				// How many times it starts again, 0 for ever.
				if again := int(binary.LittleEndian.Uint16(ext[16:])); again == 0 {
					f.plays = 0
				} else {
					f.plays = again + 1
				}
			}
			p += 2
			if !skip() {
				break read
			}
		case 0x2C: // an image: its descriptor, color table and data
			if p+10 > len(data) {
				break read
			}
			flags := data[p+9]
			p += 10
			if flags&0x80 != 0 {
				p += 3 << (flags&7 + 1)
			}
			p++ // the code size
			if !skip() {
				break read
			}
			f.frames = append(f.frames, data[start:p:p])
			start = p
		default: // the trailer, or nothing a GIF holds
			break read
		}
	}
	if len(f.frames) < 2 {
		return nil
	}
	return f
}

// gifTrailer ends a GIF.
var gifTrailer = []byte{0x3B}

// anim is f as the frameDecoder takes it.
func (f *gifFile) anim() *animFile {
	return &animFile{size: f.size, n: len(f.frames), plays: f.plays, bytes: f.bytes, decode: f.decode}
}

// decode decodes frame i alone, as a GIF of that one frame.
func (f *gifFile) decode(i int) (animFrame, bool) {
	g, err := gif.DecodeAll(io.MultiReader(bytes.NewReader(f.head), bytes.NewReader(f.frames[i]), bytes.NewReader(gifTrailer)))
	if err != nil || len(g.Image) != 1 || len(g.Delay) != 1 {
		return animFrame{}, false
	}
	m := g.Image[0]
	fr := animFrame{img: m, at: m.Bounds(), delay: frameDelay(time.Duration(g.Delay[0]) * 10 * time.Millisecond)}
	if len(g.Disposal) == 1 {
		switch g.Disposal[0] {
		case gif.DisposalBackground:
			fr.dispose = disposeBackground
		case gif.DisposalPrevious:
			fr.dispose = disposePrevious
		}
	}
	return fr, true
}
