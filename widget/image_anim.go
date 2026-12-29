package widget

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"io"
	"runtime"
	"sync"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/widget/internal/imgcache"
)

// maxAnimationPixels is the largest picture an animated GIF is played at,
// 4096x4096: playing one holds a picture of its whole size, whatever part
// its frames draw, so a file of a few bytes could ask for gigabytes.
const maxAnimationPixels = 1 << 24

// DecodeFrames decodes PNG, JPEG or GIF bytes into the image an
// ImageLoader returns, as LoadImage does for a file: use it in a loader
// that reads them from elsewhere, an archive or the network. An animated
// GIF comes back as an image an AsyncImage plays; as an image.Image it is
// its first frame. It keeps data, which must not change afterwards.
//
// A GIF whose picture is of more than 4096x4096 pixels is not played: it
// comes back as its first frame, as DecodeImage reads it.
func DecodeFrames(data []byte) (image.Image, error) {
	if a := newAnimation(parseGIF(data)); a != nil {
		return a, nil
	}
	return decodeImage(data)
}

// gifFile is an animated GIF taken apart, not decoded: each frame is
// decoded from its own bytes when it is to be shown.
type gifFile struct {
	head   []byte        // the header, the screen's size and the global color table
	frames [][]byte      // each frame's blocks: its extensions, descriptor and data
	size   image.Point   // the picture's
	first  time.Duration // how long the first frame is shown, once that is decoded
	plays  int           // times it is shown through before the last frame stays, 0 for ever
	bytes  int64         // the file's length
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

// decode decodes frame i alone: the part of the picture it draws, how
// long it is shown and what becomes of it afterwards.
func (f *gifFile) decode(i int) (m *image.Paletted, delay time.Duration, disposal byte, ok bool) {
	g, err := gif.DecodeAll(io.MultiReader(bytes.NewReader(f.head), bytes.NewReader(f.frames[i]), bytes.NewReader(gifTrailer)))
	if err != nil || len(g.Image) != 1 || len(g.Delay) != 1 {
		return nil, 0, 0, false
	}
	if len(g.Disposal) == 1 {
		disposal = g.Disposal[0]
	}
	return g.Image[0], frameDelay(g.Delay[0]), disposal, true
}

// frameDelay is how long a frame of delay hundredths of a second is
// shown. One of a hundredth or less is shown for a tenth, as browsers
// show it: such files were made for players that could go no faster, and
// played as written they are a blur.
func frameDelay(delay int) time.Duration {
	if delay <= 1 {
		delay = 10
	}
	return time.Duration(delay) * 10 * time.Millisecond
}

// animation is an animated GIF as an ImageLoader returns it: its first
// frame as an image.Image, which the image cache uploads and lets go of,
// and the file, which the cache keeps for a frameStream to play.
type animation struct {
	*image.RGBA // the first frame
	file        *gifFile
}

var _ imgcache.Keeper = (*animation)(nil)

// newAnimation is f as an animation, or nil when f is nil, has no pixels
// or more than maxAnimationPixels, or its first frame does not decode.
func newAnimation(f *gifFile) *animation {
	if f == nil || f.size.X <= 0 || f.size.Y <= 0 || f.size.X*f.size.Y > maxAnimationPixels {
		return nil
	}
	d := newGIFDecoder(f)
	delay, _, ok := d.next()
	if !ok {
		return nil
	}
	f.first = delay
	return &animation{RGBA: d.canvas, file: f}
}

// Keep implements imgcache.Keeper: the cache keeps the file, not the
// first frame's pixels.
func (a *animation) Keep() (image.Image, any, int64) { return a.RGBA, a.file, a.file.bytes }

// gifDecoder draws a gifFile's frames one after another on its canvas,
// each over what the ones before left as their disposal says: left as it
// is, cleared to transparent where the frame was, or put back as it was
// before it. After the last frame it starts again, as often as the file
// says.
type gifDecoder struct {
	file   *gifFile
	canvas *image.RGBA
	saved  *image.RGBA // the canvas before a frame that is to be undone
	i      int         // the frame drawn next
	n      int         // the frames that decode: all of them, until one does not
	played int         // times the frames were shown through
	ended  bool
	// What becomes of the frame drawn last, before the next is drawn.
	disposal byte
	at       image.Rectangle
}

func newGIFDecoder(f *gifFile) *gifDecoder {
	return &gifDecoder{file: f, canvas: image.NewRGBA(image.Rectangle{Max: f.size}), n: len(f.frames)}
}

// next draws the next frame on the canvas and returns how long it is
// shown; last reports that it is the one that stays, there being no more
// plays. ok is false when there is nothing more to draw.
func (d *gifDecoder) next() (delay time.Duration, last, ok bool) {
	for !d.ended {
		if d.i >= d.n { // around again
			d.played++
			d.i, d.disposal = 0, gif.DisposalNone
			clear(d.canvas.Pix)
		}
		m, delay, disposal, ok := d.file.decode(d.i)
		if !ok {
			// The file is good as far as the frame before: those are its
			// frames. With none to go back to, or no play left, it ends.
			d.n = d.i
			if d.n < 2 || d.finalPlay() {
				d.ended = true
			}
			continue
		}
		switch d.disposal {
		case gif.DisposalBackground:
			clearRect(d.canvas, d.at)
		case gif.DisposalPrevious:
			copyRect(d.canvas, d.saved, d.at)
		}
		d.at, d.disposal = m.Bounds().Intersect(d.canvas.Bounds()), disposal
		if disposal == gif.DisposalPrevious {
			if d.saved == nil {
				d.saved = image.NewRGBA(d.canvas.Bounds())
			}
			copyRect(d.saved, d.canvas, d.at)
		}
		drawPaletted(d.canvas, m, d.at)
		d.i++
		last = d.i >= d.n && d.finalPlay()
		d.ended = last
		return delay, last, true
	}
	return 0, false, false
}

// finalPlay reports whether the play under way is the last.
func (d *gifDecoder) finalPlay() bool {
	return d.file.plays > 0 && d.played+1 >= d.file.plays
}

// clearRect makes r of dst transparent.
func clearRect(dst *image.RGBA, r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		clear(dst.Pix[dst.PixOffset(r.Min.X, y):dst.PixOffset(r.Max.X, y)])
	}
}

// copyRect copies r of src to dst, two images of one size.
func copyRect(dst, src *image.RGBA, r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		i, j := dst.PixOffset(r.Min.X, y), dst.PixOffset(r.Max.X, y)
		copy(dst.Pix[i:j], src.Pix[i:j])
	}
}

// drawPaletted draws r of src over dst. It is draw.Draw with draw.Over
// for these two kinds of image, which that has no fast path for: each
// color is converted once, not for every pixel.
func drawPaletted(dst *image.RGBA, src *image.Paletted, r image.Rectangle) {
	var lut [256][4]uint8
	for i, c := range src.Palette {
		if i >= len(lut) {
			break
		}
		p := color.RGBAModel.Convert(c).(color.RGBA)
		lut[i] = [4]uint8{p.R, p.G, p.B, p.A}
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		in := src.Pix[src.PixOffset(r.Min.X, y):src.PixOffset(r.Max.X, y)]
		out := dst.Pix[dst.PixOffset(r.Min.X, y):dst.PixOffset(r.Max.X, y)]
		for x, index := range in {
			p := &lut[index]
			o := out[4*x : 4*x+4 : 4*x+4]
			switch p[3] {
			case 0xFF:
				o[0], o[1], o[2], o[3] = p[0], p[1], p[2], p[3]
			case 0:
			default: // p over what is there, both premultiplied
				inv := 0xFF - uint32(p[3])
				o[0] = p[0] + uint8(uint32(o[0])*inv/0xFF)
				o[1] = p[1] + uint8(uint32(o[1])*inv/0xFF)
				o[2] = p[2] + uint8(uint32(o[2])*inv/0xFF)
				o[3] = p[3] + uint8(uint32(o[3])*inv/0xFF)
			}
		}
	}
}

// reduce draws src into dst at one nth of its size, each pixel the mean
// of the nxn it stands for, fewer at the right and bottom edges. dst is
// reducedSize of src.
func reduce(dst, src *image.RGBA, n int) {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	dw, dh := dst.Rect.Dx(), dst.Rect.Dy()
	sums := make([]uint32, 4*dw)
	for y := range dh {
		clear(sums)
		rows := min(n, sh-y*n)
		for r := range rows {
			in := src.Pix[(y*n+r)*src.Stride:][:4*sw]
			for x := range dw {
				o := sums[4*x:][:4]
				for p := in[4*x*n : 4*min((x+1)*n, sw)]; len(p) >= 4; p = p[4:] {
					o[0] += uint32(p[0])
					o[1] += uint32(p[1])
					o[2] += uint32(p[2])
					o[3] += uint32(p[3])
				}
			}
		}
		out := dst.Pix[y*dst.Stride:][:4*dw]
		for x := range dw {
			count := uint32(rows * min(n, sw-x*n))
			o, sum := out[4*x:][:4], sums[4*x:][:4]
			o[0] = uint8((sum[0] + count/2) / count)
			o[1] = uint8((sum[1] + count/2) / count)
			o[2] = uint8((sum[2] + count/2) / count)
			o[3] = uint8((sum[3] + count/2) / count)
		}
	}
}

// reducedSize is the size of a wxh image at one nth.
func reducedSize(w, h, n int) (int, int) { return (w + n - 1) / n, (h + n - 1) / n }

// streamReduction is the whole number a wxh animation's frames are
// reduced by for the entry k: the largest that leaves them no smaller
// than the entry's image, 1 for none.
func streamReduction(w, h int, k imgcache.Key) int {
	fw, fh := imgcache.FitSize(w, h, k.W, k.H, k.Cover)
	if fw <= 0 || fh <= 0 {
		return 1
	}
	return max(min(w/fw, h/fh), 1)
}

// streamPoll is how soon a frame that was not decoded when it was due is
// looked for again.
const streamPoll = 8 * time.Millisecond

// streamSlots holds the streams decoding a frame at once to the
// processors there are, less one for the UI thread.
var streamSlots = make(chan struct{}, max(runtime.GOMAXPROCS(0)-1, 1))

// frameStream plays an animation for the AsyncImages showing one entry of
// the image cache: they share its texture, and so are in step. The first
// frame is the entry's own texture. After it the stream holds one frame,
// the one shown, as a texture, and decodes the next on a goroutine while
// that one is up; nothing is decoded while nobody paints it. The image
// cache makes one when the first AsyncImage plays the entry and closes it
// when the last lets go, so an animation shown again starts from its
// first frame.
//
// A frame is not resampled as the entry's image is, which costs a hundred
// times what decoding it does: it is uploaded as it is, for the GPU to
// scale as it draws, or reduced by a whole number first when it is shown
// at less than half its size. Its texture is so less than twice the
// entry's on a side.
type frameStream struct {
	first   time.Duration // how long the first frame is shown
	n       int           // the whole number frames are reduced by
	endless bool          // it plays for ever

	mu     sync.Mutex
	file   *gifFile      // nil once there is no more of it to decode
	dec    *gifDecoder   // the decoding goroutine's, which makes it
	tex    *ggfx.Image   // the frame shown, nil while it is the entry's
	shown  int           // frames shown so far
	due    time.Time     // when the frame shown gives way to the next
	stays  bool          // the frame shown is the last there is
	next   *streamFrame  // decoded ahead
	spare  *image.RGBA   // the pixels of a frame shown before, to decode another into
	busy   bool          // a frame is being decoded
	ready  chan struct{} // told when one has been
	closed bool
}

// streamFrame is a frame decoded ahead.
type streamFrame struct {
	pix   *image.RGBA
	delay time.Duration
	last  bool
}

func newFrameStream(f *gifFile, k imgcache.Key) *frameStream {
	return &frameStream{
		first:   f.first,
		n:       streamReduction(f.size.X, f.size.Y, k),
		endless: f.plays == 0,
		file:    f,
		ready:   make(chan struct{}, 1),
	}
}

// at returns the frame to draw at now, and when to draw again: the zero
// time when the frame stays. A nil frame is the animation's first, which
// the entry has. It runs on a UI thread.
//
// A frame that is due and still being decoded is shown late, the one
// before it staying up meanwhile; with wait it is waited for instead.
// That is for a clock that is not the time, a test's or a recording's:
// its frames follow one another at once, so that how many of them a
// frame came late by would be chance, and no two runs the same.
func (s *frameStream) at(now time.Time, wait bool) (tex *ggfx.Image, wake time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.stays {
		return s.tex, time.Time{}
	}
	if s.shown == 0 { // the first frame comes up now
		s.shown, s.due = 1, now.Add(s.first)
		s.decode()
	}
	if now.Before(s.due) {
		return s.tex, s.due
	}
	f := s.take(wait)
	if f == nil {
		if s.stays {
			return s.tex, time.Time{}
		}
		return s.tex, now.Add(streamPoll)
	}
	if s.tex == nil {
		s.tex, _ = uploadImage(f.pix)
	} else {
		s.tex.WritePixels(f.pix.Pix)
	}
	s.spare = f.pix
	s.shown++
	if f.last {
		s.stays, s.spare = true, nil
		return s.tex, time.Time{}
	}
	// The file's pace is kept, each frame due its delay after the last
	// was, unless that is already past: after a late frame, or a time
	// nothing painted the image, it goes on from now.
	if s.due = s.due.Add(f.delay); !now.Before(s.due) {
		s.due = now.Add(f.delay)
	}
	s.decode()
	return s.tex, s.due
}

// held returns the frame the stream is at, without going on to the next,
// and when that one is due: the zero time when the stream has not begun
// or has come to its last frame.
func (s *frameStream) held() (tex *ggfx.Image, wake time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.stays || s.shown == 0 {
		return s.tex, time.Time{}
	}
	return s.tex, s.due
}

// take returns the frame decoded ahead, waiting for one under way when
// wait says to.
func (s *frameStream) take(wait bool) *streamFrame {
	if wait && s.next == nil && s.busy {
		s.mu.Unlock()
		<-s.ready
		s.mu.Lock()
		if s.closed {
			return nil
		}
	}
	f := s.next
	s.next = nil
	return f
}

// decode starts decoding the next frame, on a goroutine. The first time
// that is the second frame: the first is drawn for it to be drawn over.
func (s *frameStream) decode() {
	if s.file == nil {
		return
	}
	s.busy = true
	select {
	case <-s.ready: // of a frame taken since
	default:
	}
	file, dec, pix := s.file, s.dec, s.spare
	s.spare = nil
	go func() {
		streamSlots <- struct{}{}
		defer func() { <-streamSlots }()
		s.mu.Lock()
		closed := s.closed
		s.mu.Unlock()
		var (
			delay    time.Duration
			last, ok bool
		)
		if !closed {
			if dec == nil {
				dec = newGIFDecoder(file)
				dec.next()
			}
			delay, last, ok = dec.next()
		}
		if ok {
			// The canvas is the decoder's, which the next frame is drawn
			// on: the stream has the frame in pixels of its own.
			w, h := reducedSize(dec.canvas.Rect.Dx(), dec.canvas.Rect.Dy(), s.n)
			if pix == nil {
				pix = image.NewRGBA(image.Rect(0, 0, w, h))
			}
			if s.n > 1 {
				reduce(pix, dec.canvas, s.n)
			} else {
				copy(pix.Pix, dec.canvas.Pix)
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		s.busy, s.dec = false, dec
		if !ok || last || s.closed {
			s.file, s.dec = nil, nil // with its canvas
		}
		switch {
		case s.closed:
		case ok:
			s.next = &streamFrame{pix: pix, delay: delay, last: last}
		default:
			s.stays = true
		}
		// Told under the lock, so that the next decode, which is started
		// under it, takes no word of this one for its own.
		select {
		case s.ready <- struct{}{}:
		default:
		}
	}()
}

// frames is how many frames the stream has shown.
func (s *frameStream) frames() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.shown
}

// settled reports whether the stream waits for nothing: the next frame is
// decoded, or there is none.
func (s *frameStream) settled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.busy
}

// close lets go of the texture. The image cache calls it, on any
// goroutine, when nothing holds the entry any more.
func (s *frameStream) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed, s.next, s.spare = true, nil, nil
	if s.tex != nil {
		freeImage(s.tex)
		s.tex = nil
	}
}
