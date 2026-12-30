package widget

import (
	"encoding/binary"
	"errors"
	"image"
	"time"

	"github.com/ironpark/ggui/internal/pixelconv"
	"github.com/kolesa-team/go-webp/v2/decoder"
)

// webpFile is an animated WebP taken apart, not decoded: each frame is
// decoded from its own ANMF bitstream when it is to be shown.
type webpFile struct {
	frames []webpFrame
	size   image.Point // canvas dimensions
	plays  int         // times it is shown through before the last frame stays, 0 for ever
	bytes  int64       // the file's length
}

type webpFrame struct {
	at        image.Rectangle
	delay     time.Duration
	dispose   byte
	replace   bool
	bitstream []byte // raw [ALPH] + VP8/VP8L sub-chunks for go-webp/v2 decoder
}

func isWebP(data []byte) bool {
	return len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP"
}

func le24(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16
}

// parseWebP takes the animated WebP in data apart, without decoding any of
// it. It returns nil for what is not an animated WebP of at least two frames,
// and stops at the first chunk that does not parse or frame that does not
// fit the canvas, keeping the frames before it.
func parseWebP(data []byte) *webpFile {
	f, animated, err := parseWebPContainer(data, false)
	if !animated || err != nil || f == nil || len(f.frames) < 2 {
		return nil
	}
	return f
}

// parseWebPContainer inspects a RIFF/WEBP container. If data is not an
// animated VP8X file, animated is false and err is nil.
func parseWebPContainer(data []byte, firstOnly bool) (f *webpFile, animated bool, err error) {
	if !isWebP(data) {
		return nil, false, nil
	}
	riffSize := uint64(binary.LittleEndian.Uint32(data[4:8]))
	if riffSize < 4 {
		return nil, false, errors.New("webp: truncated RIFF size")
	}
	end := len(data)
	if limit := uint64(8) + riffSize; limit < uint64(end) {
		end = int(limit)
	}
	pos := 12
	if pos+8 > end {
		return nil, false, nil
	}
	if string(data[pos:pos+4]) != "VP8X" {
		return nil, false, nil
	}
	vp8xSize := uint64(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
	if vp8xSize < 10 || uint64(pos)+8+vp8xSize > uint64(end) {
		return nil, false, errors.New("webp: invalid VP8X chunk")
	}
	vp8x := data[pos+8 : pos+8+int(vp8xSize)]
	if vp8x[0]&0x02 == 0 {
		return nil, false, nil
	}
	canvasW := int(le24(vp8x[4:7])) + 1
	canvasH := int(le24(vp8x[7:10])) + 1
	if canvasW <= 0 || canvasH <= 0 {
		return nil, true, errors.New("webp: empty canvas")
	}
	pos += 8 + int((vp8xSize+1)&^1)

	f = &webpFile{
		size:  image.Pt(canvasW, canvasH),
		bytes: int64(len(data)),
	}
	hasANIM := false

read:
	for pos+8 <= end {
		fourCC := string(data[pos : pos+4])
		chunkSize := uint64(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		payloadStart := uint64(pos) + 8
		payloadEnd := payloadStart + chunkSize
		if payloadEnd > uint64(end) || payloadEnd < payloadStart {
			break read
		}
		payload := data[payloadStart:payloadEnd:payloadEnd]
		padded := (chunkSize + 1) &^ 1
		nextPos := payloadStart + padded
		if nextPos < payloadStart || nextPos > uint64(end) {
			pos = end
		} else {
			pos = int(nextPos)
		}

		switch fourCC {
		case "ANIM":
			if !hasANIM {
				if len(payload) < 6 {
					break read
				}
				f.plays = int(binary.LittleEndian.Uint16(payload[4:6]))
				hasANIM = true
			}
		case "ANMF":
			if len(payload) < 16 {
				break read
			}
			fx := int(le24(payload[0:3])) * 2
			fy := int(le24(payload[3:6])) * 2
			fw := int(le24(payload[6:9])) + 1
			fh := int(le24(payload[9:12])) + 1
			if fx < 0 || fy < 0 || fw <= 0 || fh <= 0 || fx+fw > canvasW || fy+fh > canvasH {
				break read
			}
			durMs := int(le24(payload[12:15]))
			fflags := payload[15]
			bs, ok := extractANMFBitstream(payload[16:])
			if !ok {
				break read
			}
			dispose := disposeNone
			if fflags&0x01 != 0 {
				dispose = disposeBackground
			}
			f.frames = append(f.frames, webpFrame{
				at:        image.Rect(fx, fy, fx+fw, fy+fh),
				delay:     frameDelay(time.Duration(durMs) * time.Millisecond),
				dispose:   dispose,
				replace:   fflags&0x02 != 0,
				bitstream: bs,
			})
			if firstOnly {
				return f, true, nil
			}
		}
	}
	if len(f.frames) == 0 {
		return nil, true, errors.New("webp: animated container has no valid ANMF frames")
	}
	return f, true, nil
}

// extractANMFBitstream locates the [ALPH] + VP8/VP8L sub-chunks inside an ANMF
// payload. When no unknown sub-chunks sit between ALPH and VP8 it returns a
// zero-copy slice suitable for go-webp/v2's decoder.NewDecoderBytes.
func extractANMFBitstream(sub []byte) ([]byte, bool) {
	pos := 0
	var alphChunk, imgChunk []byte
	alphStart, imgStart, alphEnd := -1, -1, -1

	for pos+8 <= len(sub) {
		tag := string(sub[pos : pos+4])
		size := uint64(binary.LittleEndian.Uint32(sub[pos+4 : pos+8]))
		pEnd := uint64(pos) + 8 + size
		if pEnd > uint64(len(sub)) || pEnd < uint64(pos)+8 {
			return nil, false
		}
		chunkEnd := int((pEnd + 1) &^ 1)
		if chunkEnd > len(sub) {
			chunkEnd = int(pEnd)
		}
		switch tag {
		case "ALPH":
			if alphChunk == nil {
				alphStart = pos
				alphEnd = chunkEnd
				alphChunk = sub[pos:chunkEnd:chunkEnd]
			}
		case "VP8 ", "VP8L":
			imgStart = pos
			imgChunk = sub[pos:pEnd:pEnd]
		}
		if imgChunk != nil {
			break
		}
		pos = chunkEnd
	}
	if imgChunk == nil {
		return nil, false
	}
	if alphChunk == nil || string(imgChunk[0:4]) == "VP8L" {
		return imgChunk, true
	}
	if alphEnd == imgStart {
		return sub[alphStart : imgStart+len(imgChunk) : imgStart+len(imgChunk)], true
	}
	buf := make([]byte, 0, len(alphChunk)+len(imgChunk))
	buf = append(buf, alphChunk...)
	buf = append(buf, imgChunk...)
	return buf, true
}

// anim is f as the frameDecoder takes it. Each frameDecoder gets its own
// decoder closure so it can reuse a single *image.NRGBA scratch buffer safely.
func (f *webpFile) anim() *animFile {
	return &animFile{
		size:      f.size,
		n:         len(f.frames),
		plays:     f.plays,
		bytes:     f.bytes,
		newDecode: f.newDecode,
	}
}

func (f *webpFile) newDecode() func(i int) (animFrame, bool) {
	var reuse *image.NRGBA
	return func(i int) (animFrame, bool) {
		if i < 0 || i >= len(f.frames) {
			return animFrame{}, false
		}
		fr := &f.frames[i]
		dec, err := decoder.NewDecoderBytes(fr.bitstream, nil)
		if err != nil {
			return animFrame{}, false
		}
		feat := dec.GetFeatures()
		if feat.Width != fr.at.Dx() || feat.Height != fr.at.Dy() {
			return animFrame{}, false
		}
		img, err := dec.DecodeInto(reuse)
		if err != nil {
			return animFrame{}, false
		}
		reuse = img
		return animFrame{
			img:     img,
			at:      fr.at,
			delay:   fr.delay,
			dispose: fr.dispose,
			replace: fr.replace,
		}, true
	}
}

// decodeWebPFirstFrame decodes only the first frame of an animated WebP onto
// its canvas, enforcing maxPixels before allocating pixels. For non-animated
// data it returns (nil, false, nil).
func decodeWebPFirstFrame(data []byte, maxPixels int) (image.Image, bool, error) {
	f, animated, err := parseWebPContainer(data, true)
	if !animated {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, err
	}
	if maxPixels > 0 && int64(f.size.X)*int64(f.size.Y) > int64(maxPixels) {
		return nil, true, errors.New("image too large")
	}
	fr := f.frames[0]
	dec, err := decoder.NewDecoderBytes(fr.bitstream, nil)
	if err != nil {
		return nil, true, err
	}
	feat := dec.GetFeatures()
	if feat.Width != fr.at.Dx() || feat.Height != fr.at.Dy() {
		return nil, true, errors.New("webp: ANMF frame dimension mismatch")
	}
	img, err := dec.Decode()
	if err != nil {
		return nil, true, err
	}
	canvas := image.NewRGBA(image.Rectangle{Max: f.size})
	pixelconv.DrawToRGBAAt(canvas, fr.at, img, image.Point{})
	return canvas, true, nil
}
