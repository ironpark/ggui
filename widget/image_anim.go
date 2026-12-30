package widget

import (
	"cmp"
	"image"
	"image/color"
	"image/draw"
	"runtime"
	"sync"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/pixelconv"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/widget/internal/imgcache"
)

// maxAnimationPixels is the largest picture an animation is played at,
// 4096x4096: playing one holds a picture of its whole size, whatever part
// its frames draw, so a file of a few bytes could ask for gigabytes.
const maxAnimationPixels = 1 << 24

// DecodeFrames decodes PNG, JPEG, GIF or WebP bytes into the image an
// ImageLoader returns, as LoadImage does for a file: use it in a loader
// that reads them from elsewhere, an archive or the network. An animated
// GIF, PNG or WebP comes back as an *Animation that AsyncImage and
// AnimatedImage play; as an image.Image it is its first frame. It keeps
// data, which must not change afterwards.
//
// An animation whose picture is of more than 4096x4096 pixels is not
// played: it comes back as one picture, as DecodeImage reads it.
func DecodeFrames(data []byte) (image.Image, error) {
	if a := newAnimation(parseAnimation(data)); a != nil {
		return a, nil
	}
	return decodeImage(data)
}

// parseAnimation takes the animated image in data apart, and returns nil
// for what is none: a still image, or nothing it knows.
func parseAnimation(data []byte) *animFile {
	if f := parseGIF(data); f != nil {
		return f.anim()
	}
	if f := parsePNG(data); f != nil {
		return f.anim()
	}
	if f := parseWebP(data); f != nil {
		return f.anim()
	}
	return nil
}

// animFile is an animated image taken apart, not decoded: each frame is
// decoded from its own bytes when it is to be shown. It is what the
// formats have in common, and all a frameDecoder knows of them.
type animFile struct {
	size  image.Point   // the picture's
	n     int           // how many frames it has
	first time.Duration // how long the first frame is shown, once that is decoded
	plays int           // times it is shown through before the last frame stays, 0 for ever
	bytes int64         // the file's length
	// decode decodes frame i alone; ok is false for one that is broken.
	decode func(i int) (f animFrame, ok bool)
	// newDecode, when set, creates a per-frameDecoder decode closure so
	// decoders can reuse scratch buffers without sharing state across streams.
	newDecode func() func(i int) (f animFrame, ok bool)
}

// animFrame is one frame decoded: the part of the picture it draws.
type animFrame struct {
	img     image.Image     // its pixels, of the size of at
	at      image.Rectangle // where in the picture they go
	delay   time.Duration   // how long it is shown
	dispose byte            // what becomes of it before the next is drawn
	replace bool            // it replaces what is under it, where otherwise it is drawn over it
}

// What becomes of a frame before the next is drawn.
const (
	disposeNone       byte = iota // it stays
	disposeBackground             // where it was is cleared to transparent
	disposePrevious               // where it was is put back as it was before it
)

// frameDelay is how long a frame the file gives the time d is shown. One
// of a hundredth of a second or less is shown for a tenth, as browsers
// show it: such files were made for players that could go no faster, and
// played as written they are a blur.
func frameDelay(d time.Duration) time.Duration {
	if d <= 10*time.Millisecond {
		return 100 * time.Millisecond
	}
	return d
}

// Animation is a parsed, streaming animated image (GIF, APNG, or WebP) as
// returned by DecodeFrames. As an image.Image it is its first frame; frames
// after the first are decoded on demand by AsyncImage or AnimatedImage so
// memory stays proportional to the compressed file plus one canvas.
type Animation struct {
	first *image.RGBA // the first frame
	file  *animFile
}

var (
	_ image.Image     = (*Animation)(nil)
	_ imgcache.Keeper = (*Animation)(nil)
)

// ColorModel implements image.Image using the first frame.
func (a *Animation) ColorModel() color.Model { return a.first.ColorModel() }

// Bounds implements image.Image using the first frame.
func (a *Animation) Bounds() image.Rectangle { return a.first.Bounds() }

// At implements image.Image using the first frame.
func (a *Animation) At(x, y int) color.Color { return a.first.At(x, y) }

// FirstFrame returns the decoded first frame as premultiplied RGBA pixels.
func (a *Animation) FirstFrame() *image.RGBA {
	if a == nil {
		return nil
	}
	return a.first
}

// Size returns the animation's natural canvas dimensions in pixels.
func (a *Animation) Size() image.Point {
	if a == nil || a.file == nil {
		return image.Point{}
	}
	return a.file.size
}

// Frames returns the number of frames parsed from the container.
func (a *Animation) Frames() int {
	if a == nil || a.file == nil {
		return 0
	}
	return a.file.n
}

// Plays returns how many times the animation plays through before holding
// its last frame, or 0 for an endless loop.
func (a *Animation) Plays() int {
	if a == nil || a.file == nil {
		return 0
	}
	return a.file.plays
}

// ByteSize returns the approximate memory footprint of the compressed file
// and decoded first frame.
func (a *Animation) ByteSize() int64 {
	if a == nil || a.file == nil {
		return 0
	}
	n := a.file.bytes
	if a.first != nil {
		n += int64(len(a.first.Pix))
	}
	return n
}

// newAnimation is f as an Animation, or nil when f is nil, has no pixels
// or more than maxAnimationPixels, or its first frame does not decode.
func newAnimation(f *animFile) *Animation {
	if f == nil || f.size.X <= 0 || f.size.Y <= 0 || int64(f.size.X)*int64(f.size.Y) > maxAnimationPixels {
		return nil
	}
	d := newFrameDecoder(f)
	delay, _, ok := d.next()
	if !ok {
		return nil
	}
	f.first = delay
	return &Animation{first: d.canvas, file: f}
}

// Keep implements imgcache.Keeper: the cache keeps the file, not the
// first frame's pixels.
func (a *Animation) Keep() (image.Image, any, int64) { return a.first, a.file, a.file.bytes }

// frameDecoder draws an animFile's frames one after another on its
// canvas, each on what the ones before left as their disposal says: left
// as it is, cleared to transparent where the frame was, or put back as it
// was before it. After the last frame it starts again, as often as the
// file says.
type frameDecoder struct {
	file   *animFile
	decode func(i int) (animFrame, bool)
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

func newFrameDecoder(f *animFile) *frameDecoder {
	dec := f.decode
	if f.newDecode != nil {
		dec = f.newDecode()
	}
	return &frameDecoder{file: f, decode: dec, canvas: image.NewRGBA(image.Rectangle{Max: f.size}), n: f.n}
}

// next draws the next frame on the canvas and returns how long it is
// shown; last reports that it is the one that stays, there being no more
// plays. ok is false when there is nothing more to draw.
func (d *frameDecoder) next() (delay time.Duration, last, ok bool) {
	for !d.ended {
		if d.i >= d.n { // around again
			d.played++
			d.i, d.disposal = 0, disposeNone
			clear(d.canvas.Pix)
		}
		f, ok := d.decode(d.i)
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
		case disposeBackground:
			clearRect(d.canvas, d.at)
		case disposePrevious:
			copyRect(d.canvas, d.saved, d.at)
		}
		d.at, d.disposal = f.at.Intersect(d.canvas.Bounds()), f.dispose
		if f.dispose == disposePrevious {
			if d.saved == nil {
				d.saved = image.NewRGBA(d.canvas.Bounds())
			}
			copyRect(d.saved, d.canvas, d.at)
		}
		drawFrame(d.canvas, f, d.at)
		d.i++
		last = d.i >= d.n && d.finalPlay()
		d.ended = last
		return f.delay, last, true
	}
	return 0, false, false
}

// finalPlay reports whether the play under way is the last.
func (d *frameDecoder) finalPlay() bool {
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

// drawFrame draws the part of f that is in r, a part of f.at, on dst.
func drawFrame(dst *image.RGBA, f animFrame, r image.Rectangle) {
	// r in the frame's own pixels.
	sp := f.img.Bounds().Min.Add(r.Min.Sub(f.at.Min))
	if m, ok := f.img.(*image.Paletted); ok {
		drawPaletted(dst, m, r, sp, f.replace)
		return
	}
	if f.replace {
		switch f.img.(type) {
		case *image.NRGBA, *image.RGBA, *image.YCbCr:
			pixelconv.DrawToRGBAAt(dst, r, f.img, sp)
			return
		}
		draw.Draw(dst, r, f.img, sp, draw.Src)
		return
	}
	draw.Draw(dst, r, f.img, sp, draw.Over)
}

// drawPaletted draws src from sp on r of dst, over what is there or, with
// replace, in its place. It is draw.Draw for these two kinds of image,
// which that has no fast path for: each color is converted once, not for
// every pixel.
func drawPaletted(dst *image.RGBA, src *image.Paletted, r image.Rectangle, sp image.Point, replace bool) {
	var lut [256][4]uint8
	for i, c := range src.Palette {
		if i >= len(lut) {
			break
		}
		p := color.RGBAModel.Convert(c).(color.RGBA)
		lut[i] = [4]uint8{p.R, p.G, p.B, p.A}
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		sy := sp.Y + y - r.Min.Y
		in := src.Pix[src.PixOffset(sp.X, sy):src.PixOffset(sp.X+r.Dx(), sy)]
		out := dst.Pix[dst.PixOffset(r.Min.X, y):dst.PixOffset(r.Max.X, y)]
		for x, index := range in {
			p := &lut[index]
			o := out[4*x : 4*x+4 : 4*x+4]
			switch {
			case p[3] == 0xFF || replace:
				o[0], o[1], o[2], o[3] = p[0], p[1], p[2], p[3]
			case p[3] == 0:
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
	_ = reduceInto(dst, src, n, nil)
}

func reduceInto(dst, src *image.RGBA, n int, sums []uint32) []uint32 {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	dw, dh := dst.Rect.Dx(), dst.Rect.Dy()
	need := 4 * dw
	if cap(sums) < need {
		sums = make([]uint32, need)
	} else {
		sums = sums[:need]
	}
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
	return sums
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

	mu         sync.Mutex
	file       *animFile     // nil once there is no more of it to decode
	dec        *frameDecoder // the decoding goroutine's, which makes it
	tex        *ggfx.Image   // the frame shown, nil while it is the entry's
	shown      int           // frames shown so far
	due        time.Time     // when the frame shown gives way to the next
	stays      bool          // the frame shown is the last there is
	next       *streamFrame  // decoded ahead
	spare      *image.RGBA   // the pixels of a frame shown before, to decode another into
	reduceSums []uint32      // reusable row-reduction accumulator owned by the decode goroutine while busy
	busy       bool          // a frame is being decoded
	ready      chan struct{} // closed when that one has been
	closed     bool
}

// streamFrame is a frame decoded ahead.
type streamFrame struct {
	pix   *image.RGBA
	delay time.Duration
	last  bool
}

func newFrameStream(f *animFile, k imgcache.Key) *frameStream {
	return &frameStream{
		first:   f.first,
		n:       streamReduction(f.size.X, f.size.Y, k),
		endless: f.plays == 0,
		file:    f,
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
		ready := s.ready
		s.mu.Unlock()
		<-ready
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
	// One for each frame, closed: all who wait for the frame are told, and
	// none who waits for the next.
	ready := make(chan struct{})
	s.busy, s.ready = true, ready
	file, dec, pix, sums := s.file, s.dec, s.spare, s.reduceSums
	s.spare, s.reduceSums = nil, nil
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
				dec = newFrameDecoder(file)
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
				sums = reduceInto(pix, dec.canvas, s.n, sums)
			} else {
				copy(pix.Pix, dec.canvas.Pix)
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		s.busy, s.dec, s.reduceSums = false, dec, sums
		if !ok || last || s.closed {
			s.file, s.dec, s.reduceSums = nil, nil, nil // with its canvas
		}
		switch {
		case s.closed:
		case ok:
			s.next = &streamFrame{pix: pix, delay: delay, last: last}
		default:
			s.stays = true
		}
		close(ready)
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

// animSlotHold owns the GPU textures and streaming worker for an
// AnimatedImageWidget slot. Separated from animSlotState so runtime.AddCleanup
// on the slot can release resources when the widget unmounts and is collected.
type animSlotHold struct {
	mu     sync.Mutex
	first  *ggfx.Image
	stream *frameStream
}

func (h *animSlotHold) close() {
	h.mu.Lock()
	first, stream := h.first, h.stream
	h.first, h.stream = nil, nil
	h.mu.Unlock()
	if stream != nil {
		stream.close()
	}
	if first != nil {
		freeImage(first)
	}
}

type animSlotState struct {
	anim *Animation
	hold *animSlotHold
}

var animSlot = ggui.NewSlot[*animSlotState]("animated image")

// AnimatedImageWidget plays a decoded *Animation (GIF, APNG, or WebP) using
// ggui's streaming frameStream, decoding one frame ahead off the UI thread.
// Build one with AnimatedImage.
type AnimatedImageWidget struct {
	widgetseal.Impl
	props     property.Owner
	anim      *Animation
	fit       ggui.ImageFit
	width     float64
	height    float64
	pixelated bool
	still     bool
	alt       string
	key       any

	env     ggui.Env
	reduced bool
}

// AnimatedImage creates a widget that streams anim. A nil anim lays out to
// zero (or its explicit Size) and paints nothing.
func AnimatedImage(anim *Animation) *AnimatedImageWidget {
	return &AnimatedImageWidget{anim: anim}
}

// Fit sets how the animation is placed when the box has another shape; the
// default is ggui.FitContain.
func (w *AnimatedImageWidget) Fit(f ggui.ImageFit) *AnimatedImageWidget {
	defer property.Watch(&w.props, &w.fit)()
	w.fit = f
	return w
}

// Size fixes both dimensions. A zero dimension follows the other, keeping
// the aspect ratio, or the animation's natural size when both are zero.
func (w *AnimatedImageWidget) Size(width, height float64) *AnimatedImageWidget {
	defer property.Watch(&w.props, &w.height)()
	defer property.Watch(&w.props, &w.width)()
	w.width, w.height = width, height
	return w
}

// Width fixes the width; the height follows the aspect ratio.
func (w *AnimatedImageWidget) Width(v float64) *AnimatedImageWidget {
	defer property.Watch(&w.props, &w.width)()
	w.width = v
	return w
}

// Height fixes the height; the width follows the aspect ratio.
func (w *AnimatedImageWidget) Height(v float64) *AnimatedImageWidget {
	defer property.Watch(&w.props, &w.height)()
	w.height = v
	return w
}

// Pixelated scales the animation by its nearest pixel instead of smoothing it.
func (w *AnimatedImageWidget) Pixelated(v bool) *AnimatedImageWidget {
	defer property.Watch(&w.props, &w.pixelated)()
	w.pixelated = v
	return w
}

// Alt describes the animation for a screen reader.
func (w *AnimatedImageWidget) Alt(s string) *AnimatedImageWidget {
	defer property.Watch(&w.props, &w.alt)()
	w.alt = s
	return w
}

// Key assigns a stable identity so retained playback state follows the widget
// across repaints, rebuilds, and pan/zoom transforms.
func (w *AnimatedImageWidget) Key(k any) *AnimatedImageWidget {
	defer property.Watch(&w.props, &w.key)()
	w.key = k
	return w
}

// Animated says whether the animation plays, which it does until told
// otherwise. With false it stays on its first frame.
func (w *AnimatedImageWidget) Animated(v bool) *AnimatedImageWidget {
	defer property.Watch(&w.props, &w.still)()
	w.still = !v
	return w
}

func (w *AnimatedImageWidget) natural() ggui.Size {
	if w.anim == nil {
		return ggui.Size{}
	}
	s := w.anim.Size()
	return ggui.Sz(float64(s.X), float64(s.Y))
}

// Layout implements ggui.Widget.
func (w *AnimatedImageWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer w.props.Layout().EndLayout()
	w.env, w.reduced = env, env.ReducedMotion()
	return aspectFit(w.natural(), w.width, w.height, c)
}

// Paint implements ggui.Widget.
func (w *AnimatedImageWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if w.alt != "" {
		dst.Leaf(r, ggui.SemanticsNode{Role: ggui.RoleImage, Name: w.alt})
	}
	if dst == nil || w.anim == nil || w.anim.first == nil || w.anim.file == nil || r.Empty() {
		return
	}
	atAnchor := ggui.Anchor{Rect: r, ID: cmp.Or[any](w.key, w.anim)}
	st, ok := dst.Retained(atAnchor, animSlot)
	if !ok || st == nil || st.anim != w.anim {
		if ok && st != nil && st.hold != nil {
			st.hold.close()
		}
		hold := &animSlotHold{}
		st = &animSlotState{anim: w.anim, hold: hold}
		runtime.AddCleanup(st, func(h *animSlotHold) { h.close() }, hold)
	}
	dst.Retain(atAnchor, animSlot, st)

	var frameTex *ggfx.Image
	if !w.still && !w.reduced {
		st.hold.mu.Lock()
		if st.hold.stream == nil {
			st.hold.stream = newFrameStream(w.anim.file, imgcache.Key{})
		}
		s := st.hold.stream
		st.hold.mu.Unlock()

		switch {
		case s.endless && w.env.DecorativePausedOr(ggui.DecorativePaused()):
			frameTex, _ = s.held()
		case dst.Visible(r).Empty():
			var wake time.Time
			frameTex, wake = s.held()
			if !wake.IsZero() && !r.Empty() {
				ggui.WakeAt(wake)
			}
		default:
			ahead := time.Since(ggui.ClockTime())
			var wake time.Time
			frameTex, wake = s.at(ggui.FrameTime(), ahead < 0 || ahead > time.Millisecond)
			if !wake.IsZero() {
				ggui.WakeAt(wake)
			}
		}
	}

	if dst.Image == nil {
		return
	}
	tex := frameTex
	if tex == nil {
		st.hold.mu.Lock()
		if st.hold.first == nil {
			st.hold.first, _ = uploadImage(w.anim.first)
		}
		tex = st.hold.first
		st.hold.mu.Unlock()
	}
	if tex == nil || tex.Bounds().Empty() {
		return
	}
	at := w.fit.Place(w.natural(), r)
	if at != r {
		dst = dst.Clip(r)
	}
	dst.DrawImage(tex, at, ggui.ImageOptions{Fit: ggui.FitFill, Pixelated: w.pixelated})
}
