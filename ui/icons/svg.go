package icons

import (
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"weak"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/svgx"
)

// SVG is a parsed monochrome SVG. Its alpha coverage is tinted at draw time,
// including currentColor strokes and fills. Gradients and multicolor artwork
// should use widget.Image instead. SVGs are intended to be trusted local assets.
// A shared SVG retains at most eight device-resolution rasterizations, and
// every SVG's together at most 32 MB, the least recently drawn let go first.
type SVG struct {
	doc        *svgx.Document
	cache      []*raster // under rasters.mu, least recently drawn first
	cleanupSet bool      // under rasters.mu; runtime.AddCleanup registered

	layers func() (ink, tone *SVG) // what Duotone gave it, or nil

	// Cached CPU alpha-mask sprites for compositor-driven NativeLoops (e.g. Spinner).
	spriteMu    sync.Mutex
	spriteID    uint64
	spriteMasks []spriteMask
}

type spriteMask struct {
	size int
	img  *image.RGBA
}

var nextIconSpriteID atomic.Uint64

// raster is an SVG drawn at a size, on the GPU. It is on its SVG's cache
// and on rasters, the list of every SVG's by when each was last drawn.
type raster struct {
	size       int
	image      *ggfx.Image
	owner      weak.Pointer[SVG] // weak, so the list keeps no SVG alive
	prev, next *raster
}

// rasterFormat is a raster's pixel format: an icon is white coverage, so
// alpha-only, a byte a pixel.
const rasterFormat = ggfx.PixelFormatAlpha

func (r *raster) bytes() int64 { return ggui.ImageBytes(r.size, r.size, rasterFormat) }

// rasterBudget is the bytes of rasters every SVG together keeps.
const rasterBudget = 32 << 20

// rasters is every SVG's rasters, by when each was last drawn. Its lock
// guards the list and every SVG's cache. Draw is on the UI thread only, so
// it is uncontended.
var rasters rasterList

type rasterList struct {
	mu         sync.Mutex
	head, tail *raster // most and least recently drawn
	bytes      int64
	budget     int64 // rasterBudget when 0; tests lower it
}

func (l *rasterList) unlink(r *raster) {
	if r.prev != nil {
		r.prev.next = r.next
	} else {
		l.head = r.next
	}
	if r.next != nil {
		r.next.prev = r.prev
	} else {
		l.tail = r.prev
	}
	r.prev, r.next = nil, nil
}

func (l *rasterList) pushFront(r *raster) {
	r.next = l.head
	if l.head != nil {
		l.head.prev = r
	} else {
		l.tail = r
	}
	l.head = r
}

// add puts r, new, on the list as drawn now.
func (l *rasterList) add(r *raster) {
	l.pushFront(r)
	n := r.bytes()
	l.bytes += n
	ggui.AccountTexture(ggui.TextureIcons, n)
}

// touch marks r drawn now.
func (l *rasterList) touch(r *raster) {
	if l.head != r {
		l.unlink(r)
		l.pushFront(r)
	}
}

// free takes r off the list and its SVG's cache, and deallocates it.
func (l *rasterList) free(r *raster) {
	l.unlink(r)
	n := r.bytes()
	l.bytes -= n
	if s := r.owner.Value(); s != nil {
		if i := slices.Index(s.cache, r); i >= 0 {
			s.cache = slices.Delete(s.cache, i, i+1)
		}
	}
	r.image.Deallocate()
	ggui.AccountTexture(ggui.TextureIcons, -n)
}

// sweepDead frees every raster whose owning SVG has been garbage collected.
func (l *rasterList) sweepDead() {
	for r := l.tail; r != nil; {
		prev := r.prev
		if r.owner.Value() == nil {
			l.free(r)
		}
		r = prev
	}
}

// trim frees dead owners' rasters first and then the least recently drawn
// rasters past the budget, sparing the one most recently drawn.
func (l *rasterList) trim() {
	budget := l.budget
	if budget == 0 {
		budget = rasterBudget
	}
	if l.bytes <= budget {
		return
	}
	for r := l.tail; r != nil && l.bytes > budget; {
		prev := r.prev
		if r != l.head && r.owner.Value() == nil {
			l.free(r)
		}
		r = prev
	}
	for l.bytes > budget && l.tail != nil && l.tail != l.head {
		l.free(l.tail)
	}
}

// scratch is the CPU images upload draws into.
var scratch = sync.Pool{New: func() any { return new(image.RGBA) }}

// mostScratch is the largest buffer, in bytes, scratch keeps: an icon 256
// pixels square. A larger one is let go, not pinned for every small one after.
const mostScratch = 256 << 10

// scratchRGBA returns a clear size×size image from scratch.
func scratchRGBA(size int) *image.RGBA {
	img := scratch.Get().(*image.RGBA)
	n := 4 * size * size
	if cap(img.Pix) < n {
		img.Pix = make([]byte, n)
	} else {
		img.Pix = img.Pix[:n]
		clear(img.Pix)
	}
	img.Stride, img.Rect = 4*size, image.Rect(0, 0, size, size)
	return img
}

// releaseScratch returns img, from scratchRGBA, to scratch unless it is past
// mostScratch.
func releaseScratch(img *image.RGBA) {
	if cap(img.Pix) <= mostScratch {
		scratch.Put(img)
	}
}

// upload makes the GPU image of a raster of size, by way of scratch: only
// its alpha, which the image keeps, so the mask is not whitened first.
func (s *SVG) upload(size int) *ggfx.Image {
	img := scratchRGBA(size)
	defer releaseScratch(img)
	s.drawCoverage(img)
	return ggui.UploadTexture(img, rasterFormat)
}

// Parse compiles SVG paths once without creating GPU resources.
func Parse(data []byte) (*SVG, error) {
	source := strings.ReplaceAll(string(data), "currentColor", "#ffffff")
	doc, err := svgx.Parse(strings.NewReader(source))
	if err != nil {
		return nil, fmt.Errorf("icons: parse SVG: %w", err)
	}
	return checked(doc)
}

// checked is doc as an icon, which needs a box to be fitted by.
func checked(doc *svgx.Document) (*SVG, error) {
	vb := doc.ViewBox()
	if vb.W <= 0 || vb.H <= 0 || math.IsNaN(vb.W+vb.H+vb.X+vb.Y) || math.IsInf(vb.W+vb.H+vb.X+vb.Y, 0) {
		return nil, fmt.Errorf("icons: SVG needs a finite positive viewBox")
	}
	return &SVG{doc: doc}, nil
}

// MarshalBinary returns what parsing the SVG arrived at, for an icon known
// ahead of time to be kept without its source and read back by ParseBinary
// without parsing it. An icon of shapes in plain colors has such a form; one
// with gradients, clip paths, masks or markers does not, and is kept as SVG.
func (s *SVG) MarshalBinary() ([]byte, error) { return s.doc.MarshalBinary() }

// ParseBinary is the SVG that MarshalBinary wrote as data. It draws as the
// one it was written from does, and costs none of the reading of the source.
func ParseBinary(data []byte) (*SVG, error) {
	doc := new(svgx.Document)
	if err := doc.UnmarshalBinary(data); err != nil {
		return nil, fmt.Errorf("icons: %w", err)
	}
	return checked(doc)
}

// Load reads an SVG from an embedded or other filesystem.
func Load(files fs.FS, path string) (*SVG, error) {
	data, err := fs.ReadFile(files, path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

func (s *SVG) rasterize(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	s.draw(img)
	return img
}

// draw draws the icon as a white mask over img, clear and square.
func (s *SVG) draw(img *image.RGBA) {
	s.drawCoverage(img)
	// Store a white coverage mask so recoloring never requires rasterization.
	for i := 0; i < len(img.Pix); i += 4 {
		a := img.Pix[i+3]
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = a, a, a
	}
}

// drawCoverage draws the icon over img, clear and square, as the document
// colors it: only its alpha is the icon.
func (s *SVG) drawCoverage(img *image.RGBA) {
	size := img.Rect.Dx()
	vb := s.doc.ViewBox()
	scale := float64(size) / max(vb.W, vb.H)
	var m svgx.Matrix
	m.Translate(-vb.X, -vb.Y)
	m.Scale(scale, scale)
	m.Translate((float64(size)-vb.W*scale)/2, (float64(size)-vb.H*scale)/2)
	_ = s.doc.Draw(img, m, &svgx.DrawOptions{Static: true})
}

// Image is the icon drawn size pixels square, in white over clear: a mask
// whose alpha is the icon, as a template image wants, such as a tray's.
func (s *SVG) Image(size int) *image.RGBA {
	if s == nil || size < 1 {
		return nil
	}
	return s.rasterize(size)
}

// SpriteMask returns a cached white-alpha RGBA mask of s at size×size pixels
// and a stable SpriteID identifying this icon for compositor-driven loops.
func (s *SVG) SpriteMask(size int) (uint64, *image.RGBA) {
	if s == nil || size < 1 {
		return 0, nil
	}
	s.spriteMu.Lock()
	defer s.spriteMu.Unlock()
	if s.spriteID == 0 {
		s.spriteID = nextIconSpriteID.Add(1)
	}
	for _, m := range s.spriteMasks {
		if m.size == size {
			return s.spriteID, m.img
		}
	}
	img := s.rasterize(size)
	if len(s.spriteMasks) >= 4 {
		s.spriteMasks = s.spriteMasks[1:]
	}
	s.spriteMasks = append(s.spriteMasks, spriteMask{size: size, img: img})
	return s.spriteID, img
}

// Draw paints the icon centered in r, preserving its aspect ratio. Rotation is
// clockwise in radians. Call on the UI thread, as with other Canvas methods.
func (s *SVG) Draw(dst *ggui.Canvas, r ggui.Rect, col color.Color, rotation float64) {
	if s == nil || dst == nil || dst.Image == nil || col == nil {
		return
	}
	side := min(r.Size.W, r.Size.H)
	if side <= 0 || math.IsNaN(side) || math.IsInf(side, 0) {
		return
	}
	size := int(min(1024, math.Ceil(side*dst.Scale())))
	if size < 1 {
		return
	}
	at := ggui.FitContain.Place(ggui.Sz(1, 1), r)
	opts := ggui.ImageOptions{Fit: ggui.FitFill, Tint: col, Rotation: rotation}
	rasters.mu.Lock()
	for i, c := range s.cache {
		if c.size == size {
			s.cache = append(slices.Delete(s.cache, i, i+1), c)
			rasters.touch(c)
			img := c.image
			rasters.mu.Unlock()
			dst.DrawImage(img, at, opts)
			runtime.KeepAlive(s)
			return
		}
	}
	rasters.mu.Unlock()

	img := s.upload(size)

	rasters.mu.Lock()
	for i, c := range s.cache {
		if c.size == size {
			s.cache = append(slices.Delete(s.cache, i, i+1), c)
			rasters.touch(c)
			cached := c.image
			rasters.mu.Unlock()
			img.Deallocate()
			dst.DrawImage(cached, at, opts)
			runtime.KeepAlive(s)
			return
		}
	}
	if len(s.cache) == 8 {
		rasters.free(s.cache[0])
	}
	if !s.cleanupSet {
		s.cleanupSet = true
		runtime.AddCleanup(s, func(struct{}) {
			rasters.mu.Lock()
			rasters.sweepDead()
			rasters.mu.Unlock()
		}, struct{}{})
	}
	c := &raster{size: size, image: img, owner: weak.Make(s)}
	s.cache = append(s.cache, c)
	rasters.add(c)
	rasters.trim()
	rasters.mu.Unlock()
	dst.DrawImage(img, at, opts)
	runtime.KeepAlive(s)
}
