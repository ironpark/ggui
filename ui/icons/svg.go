package icons

import (
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"math"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"weak"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/wcache"
	"github.com/ironpark/svgx"
)

// SVG is a parsed monochrome SVG. Its alpha coverage is tinted at draw time,
// including currentColor strokes and fills. Gradients and multicolor artwork
// should use widget.Image instead. SVGs are intended to be trusted local assets.
// A shared SVG retains at most eight device-resolution rasterizations, and
// every SVG's together at most 32 MB, evicted via weighted S3-FIFO.
type SVG struct {
	doc *svgx.Document

	// Protected by rasters.mu:
	rasterID  uint64      // unique non-zero owner ID in rasters.cache; assigned lazily on first Draw
	lastSize  int32       // 1-slot per-SVG hint: last drawn device size (0 = unset)
	lastImg   *ggfx.Image // valid iff (rasterID, lastSize) is currently live in rasters.cache
	lastEpoch uint64      // rasters.epoch when lastImg was last touched in rasters.cache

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

// rasterFormat is a raster's pixel format: an icon is white coverage, so
// alpha-only, a byte a pixel.
const rasterFormat = ggfx.PixelFormatAlpha

// rasterBudget is the bytes of rasters every SVG together keeps.
const rasterBudget = 32 << 20

// maxRastersPerSVG is the maximum number of device sizes kept per SVG.
const maxRastersPerSVG = 8

func rasterBytes(size int) int64 { return ggui.ImageBytes(size, size, rasterFormat) }

type rasterKey struct {
	owner uint64
	size  int32
}

type rasterVal struct {
	img   *ggfx.Image
	owner weak.Pointer[SVG] // weak so the cache never keeps an unreachable SVG alive
}

// rasters is the global GPU raster cache shared across all SVGs, backed by
// weighted S3-FIFO with per-owner capping and O(owned) GC cleanup. Draw is on
// the UI thread only, so mu is uncontended.
var rasters rasterStore

type rasterStore struct {
	mu     sync.Mutex
	cache  *wcache.Cache[rasterKey, rasterVal]
	epoch  uint64
	nextID uint64
}

func (l *rasterStore) ensureInit() {
	if l.cache != nil {
		return
	}
	l.cache = wcache.New(wcache.Config[rasterKey, rasterVal]{
		MaxBytes:    rasterBudget,
		MaxPerOwner: maxRastersPerSVG,
		OnEvict: func(k rasterKey, v rasterVal) {
			if s := v.owner.Value(); s != nil && s.lastSize == k.size && s.lastImg == v.img {
				s.lastSize = 0
				s.lastImg = nil
				s.lastEpoch = 0
			}
			if v.img != nil {
				v.img.Deallocate()
			}
			ggui.AccountTexture(ggui.TextureIcons, -rasterBytes(int(k.size)))
		},
	})
}

func (l *rasterStore) bytes() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cache == nil {
		return 0
	}
	return l.cache.Bytes()
}

func (l *rasterStore) setBudget(budget int64) {
	l.mu.Lock()
	l.ensureInit()
	if budget <= 0 {
		budget = rasterBudget
	}
	l.cache.SetMaxBytes(budget)
	l.epoch++
	l.mu.Unlock()
}

func (l *rasterStore) ownerLen(s *SVG) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cache == nil || s == nil || s.rasterID == 0 {
		return 0
	}
	return l.cache.OwnerLen(s.rasterID)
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
		copy(s.spriteMasks, s.spriteMasks[1:])
		s.spriteMasks[len(s.spriteMasks)-1] = spriteMask{size: size, img: img}
	} else {
		s.spriteMasks = append(s.spriteMasks, spriteMask{size: size, img: img})
	}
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
	size32 := int32(size)
	at := ggui.FitContain.Place(ggui.Sz(1, 1), r)
	opts := ggui.ImageOptions{Fit: ggui.FitFill, Tint: col, Rotation: rotation}

	rasters.mu.Lock()
	if s.lastSize == size32 && s.lastImg != nil {
		img := s.lastImg
		if s.lastEpoch != rasters.epoch {
			rasters.cache.Touch(rasterKey{owner: s.rasterID, size: size32})
			s.lastEpoch = rasters.epoch
		}
		rasters.mu.Unlock()
		dst.DrawImage(img, at, opts)
		runtime.KeepAlive(s)
		return
	}
	if s.rasterID != 0 && rasters.cache != nil {
		if v, ok := rasters.cache.Get(rasterKey{owner: s.rasterID, size: size32}); ok {
			s.lastSize = size32
			s.lastImg = v.img
			s.lastEpoch = rasters.epoch
			img := v.img
			rasters.mu.Unlock()
			dst.DrawImage(img, at, opts)
			runtime.KeepAlive(s)
			return
		}
	}
	rasters.mu.Unlock()

	img := s.upload(size)

	rasters.mu.Lock()
	rasters.ensureInit()
	if s.rasterID == 0 {
		rasters.nextID++
		id := rasters.nextID
		s.rasterID = id
		runtime.AddCleanup(s, func(owner uint64) {
			rasters.mu.Lock()
			if rasters.cache != nil {
				if rasters.cache.DeleteOwner(owner, nil) > 0 {
					rasters.epoch++
				}
			}
			rasters.mu.Unlock()
		}, id)
	}
	key := rasterKey{owner: s.rasterID, size: size32}
	if v, ok := rasters.cache.Get(key); ok {
		s.lastSize = size32
		s.lastImg = v.img
		s.lastEpoch = rasters.epoch
		cached := v.img
		rasters.mu.Unlock()
		img.Deallocate()
		dst.DrawImage(cached, at, opts)
		runtime.KeepAlive(s)
		return
	}
	n := rasterBytes(size)
	ggui.AccountTexture(ggui.TextureIcons, n)
	rasters.epoch++
	rasters.cache.Put(key, rasterVal{img: img, owner: weak.Make(s)}, n, s.rasterID)
	s.lastSize = size32
	s.lastImg = img
	s.lastEpoch = 0
	rasters.mu.Unlock()
	dst.DrawImage(img, at, opts)
	runtime.KeepAlive(s)
}
