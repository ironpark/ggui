package widget

import (
	"image"
	"image/color"
	"runtime"
	"sync"
	"time"
	"weak"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/wcache"
	"github.com/ironpark/svgx"
)

const (
	// svgMaxSide caps the rasterized device-pixel dimension on either axis,
	// preserving aspect ratio.
	svgMaxSide = 1024

	// svgCacheBudget is the unified VRAM budget across shared static SVG
	// rasters and per-widget dynamic SVG surfaces.
	svgCacheBudget = 64 << 20

	// svgMaxDocVariants is the maximum number of cached static rasters kept
	// for a single svgx.Document across sizes and colors.
	svgMaxDocVariants = 8

	// svgMostScratch is the largest pooled CPU RGBA buffer kept between
	// rasters (1024×1024×4 = 4 MiB, matching svgMaxSide).
	svgMostScratch = svgMaxSide * svgMaxSide * 4
)

// svgScratch pools CPU RGBA images so steady-state SVG animation allocates
// zero pixel buffers.
var svgScratch = xutil.Pool[*image.RGBA]{New: func() *image.RGBA { return new(image.RGBA) }}

func svgScratchRGBA(w, h int) *image.RGBA {
	img := svgScratch.Get()
	n := 4 * w * h
	if cap(img.Pix) < n {
		img.Pix = make([]byte, n)
	} else {
		img.Pix = img.Pix[:n]
		clear(img.Pix)
	}
	img.Stride = 4 * w
	img.Rect = image.Rect(0, 0, w, h)
	return img
}

func releaseSVGScratch(img *image.RGBA) {
	if cap(img.Pix) <= svgMostScratch {
		svgScratch.Put(img)
	}
}

// svgKey identifies the exact rasterized frame held in a private svgSurface.
type svgKey struct {
	doc   *svgx.Document
	w, h  int32
	t     time.Duration
	color uint32
	nodes uint64
}

// staticKey identifies a shared static raster in svgTextures.
type staticKey struct {
	doc   weak.Pointer[svgx.Document]
	w, h  int32
	color uint32
}

// svgPoolKey unifies shared static SVG rasters and per-widget dynamic surfaces
// inside one wcache instance under the unified VRAM budget.
type svgPoolKey struct {
	static staticKey
	owner  *svgSurfaceHandle // non-nil for dynamic surfaces; nil for static rasters
}

type svgPoolVal struct {
	img   *ggfx.Image
	bytes int64
}

// svgTextures is the process-wide S3-FIFO registry tracking all widget.SVG GPU
// textures (shared static + per-widget dynamic) under a unified 64 MiB budget.
var svgTextures svgTexturePool

type svgTexturePool struct {
	mu            sync.Mutex
	cache         *wcache.Cache[svgPoolKey, svgPoolVal]
	budget        int64 // svgCacheBudget when <= 0; tests may lower it
	appliedBudget int64
	nextDocID     uint64
	docIDs        map[weak.Pointer[svgx.Document]]uint64
	docCleanups   map[weak.Pointer[svgx.Document]]struct{}
}

func (p *svgTexturePool) effectiveBudgetLocked() int64 {
	if p.budget > 0 {
		return p.budget
	}
	return svgCacheBudget
}

func (p *svgTexturePool) ensureLocked() {
	b := p.effectiveBudgetLocked()
	if p.cache == nil {
		p.appliedBudget = b
		p.cache = wcache.New(wcache.Config[svgPoolKey, svgPoolVal]{
			MaxBytes:    b,
			MaxPerOwner: svgMaxDocVariants,
			OnEvict: func(k svgPoolKey, v svgPoolVal) {
				if k.owner != nil {
					k.owner.hasTex = false
					k.owner.hasKey = false
				}
				if v.img != nil {
					v.img.Deallocate()
				}
				ggui.AccountTexture(ggui.TextureImages, -v.bytes)
			},
		})
		return
	}
	if p.appliedBudget != b {
		p.appliedBudget = b
		p.cache.SetMaxBytes(b)
	}
}

func (p *svgTexturePool) docOwnerIDLocked(doc *svgx.Document, wp weak.Pointer[svgx.Document]) uint64 {
	if p.docIDs == nil {
		p.docIDs = make(map[weak.Pointer[svgx.Document]]uint64)
		p.docCleanups = make(map[weak.Pointer[svgx.Document]]struct{})
	}
	id, ok := p.docIDs[wp]
	if !ok {
		p.nextDocID++
		id = p.nextDocID
		p.docIDs[wp] = id
	}
	if _, has := p.docCleanups[wp]; !has {
		p.docCleanups[wp] = struct{}{}
		runtime.AddCleanup(doc, func(dead weak.Pointer[svgx.Document]) {
			svgTextures.sweepDoc(dead)
		}, wp)
	}
	return id
}

func (p *svgTexturePool) sweepDoc(wp weak.Pointer[svgx.Document]) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if id, ok := p.docIDs[wp]; ok {
		if p.cache != nil {
			p.cache.DeleteOwner(id, nil)
		}
		delete(p.docIDs, wp)
	}
	delete(p.docCleanups, wp)
}

// drain frees every tracked SVG texture; used by tests to isolate VRAM checks.
func (p *svgTexturePool) drain() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cache != nil {
		p.cache.Clear()
	}
	clear(p.docIDs)
}

// getStatic returns a cached GPU texture for a static SVG render, rasterizing
// and inserting it on a miss. The bool reports whether it was a cache hit.
func (p *svgTexturePool) getStatic(doc *svgx.Document, w, h int, colKey uint32, col color.Color, m svgx.Matrix) (*ggfx.Image, bool) {
	wp := weak.Make(doc)
	pk := svgPoolKey{static: staticKey{doc: wp, w: int32(w), h: int32(h), color: colKey}}

	p.mu.Lock()
	if p.cache != nil {
		if v, ok := p.cache.Get(pk); ok {
			p.mu.Unlock()
			runtime.KeepAlive(doc)
			return v.img, true
		}
	}
	p.mu.Unlock()

	buf := svgScratchRGBA(w, h)
	defer releaseSVGScratch(buf)
	_ = doc.Draw(buf, m, &svgx.DrawOptions{Static: true, CurrentColor: col})
	img := ggui.UploadTexture(buf, ggfx.PixelFormatRGBA)
	bytes := ggui.ImageBytes(w, h, ggfx.PixelFormatRGBA)

	p.mu.Lock()
	p.ensureLocked()
	if v, ok := p.cache.Get(pk); ok {
		p.mu.Unlock()
		img.Deallocate()
		runtime.KeepAlive(doc)
		return v.img, true
	}
	ownerID := p.docOwnerIDLocked(doc, wp)
	ggui.AccountTexture(ggui.TextureImages, bytes)
	p.cache.Put(pk, svgPoolVal{img: img, bytes: bytes}, bytes, ownerID)
	p.mu.Unlock()
	runtime.KeepAlive(doc)
	return img, false
}

// svgSurfaceHandle holds the GPU texture and svgx.Renderer owned by one
// svgSurface. It is separated from svgSurface so runtime.AddCleanup on
// svgSurface can release it idempotently without keeping svgSurface alive.
type svgSurfaceHandle struct {
	doc      *svgx.Document
	renderer *svgx.Renderer
	w, h     int32
	key      svgKey
	hasTex   bool
	hasKey   bool
	released bool
}

func (h *svgSurfaceHandle) release() {
	svgTextures.mu.Lock()
	if h.released {
		svgTextures.mu.Unlock()
		return
	}
	h.released = true
	if h.hasTex && svgTextures.cache != nil {
		svgTextures.cache.Delete(svgPoolKey{owner: h})
	}
	r := h.renderer
	h.renderer = nil
	svgTextures.mu.Unlock()
	if r != nil {
		r.Release()
	}
}

func (h *svgSurfaceHandle) releaseTexture() {
	svgTextures.mu.Lock()
	if h.hasTex && svgTextures.cache != nil {
		svgTextures.cache.Delete(svgPoolKey{owner: h})
	}
	h.hasKey = false
	svgTextures.mu.Unlock()
}

// svgSurface is a per-widget reusable GPU surface and svgx.Renderer for
// animated or programmatically overridden SVGs. It updates its unmanaged
// texture in place via WritePixels when the size is unchanged.
type svgSurface struct {
	h           *svgSurfaceHandle
	rasterCount uint64
	onRaster    func(*image.RGBA) // optional test hook called with each rasterized buffer
}

func newSVGSurface(doc *svgx.Document) *svgSurface {
	h := &svgSurfaceHandle{
		doc:      doc,
		renderer: doc.NewRenderer(),
	}
	s := &svgSurface{h: h}
	runtime.AddCleanup(s, func(handle *svgSurfaceHandle) {
		handle.release()
	}, h)
	return s
}

func (s *svgSurface) releaseTexture() {
	if s != nil && s.h != nil {
		s.h.releaseTexture()
	}
}

func (s *svgSurface) release() {
	if s != nil && s.h != nil {
		s.h.release()
	}
}

// render returns the surface's GPU image for key, re-rasterizing and uploading
// pixels only on a key mismatch or after an eviction.
func (s *svgSurface) render(key svgKey, m svgx.Matrix, opts *svgx.DrawOptions) *ggfx.Image {
	h := s.h
	pk := svgPoolKey{owner: h}
	svgTextures.mu.Lock()
	if !h.released && h.hasTex && h.hasKey && h.key == key && svgTextures.cache != nil {
		if v, ok := svgTextures.cache.Get(pk); ok {
			svgTextures.mu.Unlock()
			runtime.KeepAlive(s)
			return v.img
		}
		h.hasTex = false
		h.hasKey = false
	}
	svgTextures.mu.Unlock()

	w, ht := int(key.w), int(key.h)
	buf := svgScratchRGBA(w, ht)
	defer releaseSVGScratch(buf)
	s.rasterCount++
	_ = h.renderer.Draw(buf, m, opts)
	if s.onRaster != nil {
		s.onRaster(buf)
	}

	svgTextures.mu.Lock()
	svgTextures.ensureLocked()
	if h.hasTex && h.w == key.w && h.h == key.h {
		if v, ok := svgTextures.cache.Get(pk); ok {
			v.img.WritePixels(buf.Pix)
			h.key = key
			h.hasKey = true
			svgTextures.mu.Unlock()
			runtime.KeepAlive(s)
			return v.img
		}
		h.hasTex = false
	}
	if h.hasTex {
		svgTextures.cache.Delete(pk)
	}
	// Mutable animated textures are unmanaged to avoid atlas churn on WritePixels.
	img := ggfx.NewImageWithOptions(image.Rect(0, 0, w, ht), &ggfx.NewImageOptions{
		Unmanaged: true,
		Format:    ggfx.PixelFormatRGBA,
	})
	img.WritePixels(buf.Pix)
	bytes := ggui.ImageBytes(w, ht, ggfx.PixelFormatRGBA)
	ggui.AccountTexture(ggui.TextureImages, bytes)
	svgTextures.cache.Put(pk, svgPoolVal{img: img, bytes: bytes}, bytes, 0)
	h.w, h.h = key.w, key.h
	h.key = key
	h.hasTex = true
	h.hasKey = true
	svgTextures.mu.Unlock()
	runtime.KeepAlive(s)
	return img
}

// packRGBA8 packs a resolved color into a comparable 32-bit premultiplied RGBA8 key.
func packRGBA8(c color.Color) uint32 {
	if c == nil {
		return 0x000000ff
	}
	r, g, b, a := c.RGBA()
	return (r>>8)<<24 | (g>>8)<<16 | (b>>8)<<8 | (a >> 8)
}
