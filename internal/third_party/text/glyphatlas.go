package text

import (
	"image"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggfx"
)

const (
	// glyphAtlasPageSize is the width and height of each dedicated A8 shelf
	// atlas texture (1024x1024 = 1 MB VRAM, holding ~2,000-3,000 glyphs).
	glyphAtlasPageSize = 1024

	// glyphAtlasMaxGlyph is the maximum glyph dimension placed on the shelf
	// atlas; larger glyphs use a standalone unmanaged/managed ggfx.Image.
	glyphAtlasMaxGlyph = 256

	// glyphAtlasPad is the transparent 1px border between packed glyphs so
	// bilinear filtering never bleeds across neighboring glyphs.
	glyphAtlasPad = 1

	// glyphAtlasMaxPages caps total VRAM for monochrome glyphs across all
	// fonts and sizes (6 x 1 MB = 6 MB max).
	glyphAtlasMaxPages = 6

	// glyphAtlasShelfStep quantizes shelf heights to a small multiple of
	// pixels so similarly-sized glyphs pack tightly onto shared shelves.
	glyphAtlasShelfStep = 4
)

type glyphShelf struct {
	y int
	h int
	x int
}

type alphaAtlasPage struct {
	tex         *ggfx.Image
	shelves     []glyphShelf
	nextY       int
	live        int
	lastUseTick int64
	retireAt    int64
	retired     atomic.Bool
}

// glyphImageSlot pairs a cached glyph texture with its owning shelf atlas
// page (nil for standalone/color/oversized glyphs).
type glyphImageSlot struct {
	img  *ggfx.Image
	page *alphaAtlasPage
}

func glyphSlotValid(slot glyphImageSlot) bool {
	return slot.page == nil || !slot.page.retired.Load()
}

func releaseGlyphSlot(slot glyphImageSlot) {
	if slot.img == nil {
		return
	}
	if slot.page == nil {
		slot.img.Deallocate()
		return
	}
	theAlphaGlyphAtlas.release(slot.page)
}

// alphaGlyphAtlas packs monochrome alpha glyphs into a small, bounded set of
// dedicated Unmanaged A8 shelf textures, avoiding per-glyph ggfx/atlas images
// and packing tree nodes.
type alphaGlyphAtlas struct {
	mu       sync.Mutex
	pages    []*alphaAtlasPage
	retiring []*alphaAtlasPage

	// newPage is overridable in unit tests; defaults to allocating a real
	// 1024x1024 Unmanaged PixelFormatAlpha ggfx.Image.
	newPage func(size int) *ggfx.Image
}

var theAlphaGlyphAtlas = alphaGlyphAtlas{
	newPage: func(size int) *ggfx.Image {
		tex := ggfx.NewImageWithOptions(image.Rect(0, 0, size, size), &ggfx.NewImageOptions{
			Unmanaged: true,
			Format:    ggfx.PixelFormatAlpha,
		})
		tex.Clear()
		return tex
	},
}

func (a *alphaGlyphAtlas) upload(img *image.Alpha) glyphImageSlot {
	if img == nil {
		return glyphImageSlot{}
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return glyphImageSlot{}
	}
	if w > glyphAtlasMaxGlyph || h > glyphAtlasMaxGlyph {
		return glyphImageSlot{img: ggfx.NewImageFromImageWithOptions(img, glyphMaskOptions)}
	}

	pix := img.Pix
	if img.Stride != w {
		tight := make([]byte, w*h)
		for y := range h {
			copy(tight[y*w:(y+1)*w], img.Pix[y*img.Stride:y*img.Stride+w])
		}
		pix = tight
	}

	now := currentTick()
	a.mu.Lock()
	var toFree []*ggfx.Image
	toFree = a.reapRetiredLocked(now, toFree)

	page, rect := a.allocRectLocked(w, h, now)
	page.live++
	page.lastUseTick = now
	sub := page.tex.SubImage(rect).(*ggfx.Image)
	sub.WritePixels(pix)
	a.mu.Unlock()

	for _, tex := range toFree {
		tex.Deallocate()
	}
	return glyphImageSlot{img: sub, page: page}
}

func (a *alphaGlyphAtlas) allocRectLocked(w, h int, now int64) (*alphaAtlasPage, image.Rectangle) {
	sh := (h + glyphAtlasShelfStep - 1) &^ (glyphAtlasShelfStep - 1)

	// 1. Fit into an existing shelf with matching height across active pages.
	for _, p := range a.pages {
		for i := range p.shelves {
			s := &p.shelves[i]
			if h <= s.h && s.h <= h+2*glyphAtlasShelfStep && s.x+w+glyphAtlasPad <= glyphAtlasPageSize {
				r := image.Rect(s.x, s.y, s.x+w, s.y+h)
				s.x += w + glyphAtlasPad
				return p, r
			}
		}
	}

	// 2. Open a new shelf on an existing page with vertical space.
	for _, p := range a.pages {
		if p.nextY+sh+glyphAtlasPad <= glyphAtlasPageSize {
			s := glyphShelf{y: p.nextY, h: sh, x: glyphAtlasPad + w + glyphAtlasPad}
			p.shelves = append(p.shelves, s)
			p.nextY += sh + glyphAtlasPad
			return p, image.Rect(glyphAtlasPad, s.y, glyphAtlasPad+w, s.y+h)
		}
	}

	// 3. Enforce global VRAM cap by retiring the most fragmented (fewest live
	// glyphs) page before allocating a fresh one.
	if len(a.pages) >= glyphAtlasMaxPages {
		victimIdx := 0
		for i := 1; i < len(a.pages); i++ {
			if a.pages[i].live < a.pages[victimIdx].live {
				victimIdx = i
			}
		}
		victim := a.pages[victimIdx]
		a.pages = slices.Delete(a.pages, victimIdx, victimIdx+1)
		victim.retired.Store(true)
		victim.retireAt = now
		a.retiring = append(a.retiring, victim)
	}

	p := &alphaAtlasPage{
		tex:         a.newPage(glyphAtlasPageSize),
		nextY:       glyphAtlasPad,
		lastUseTick: now,
	}
	s := glyphShelf{y: p.nextY, h: sh, x: glyphAtlasPad + w + glyphAtlasPad}
	p.shelves = append(p.shelves, s)
	p.nextY += sh + glyphAtlasPad
	a.pages = append(a.pages, p)
	return p, image.Rect(glyphAtlasPad, s.y, glyphAtlasPad+w, s.y+h)
}

func (a *alphaGlyphAtlas) release(page *alphaAtlasPage) {
	now := currentTick()
	a.mu.Lock()
	if page.live > 0 {
		page.live--
	}
	var toFree []*ggfx.Image
	if page.live == 0 && !page.retired.Load() {
		if len(a.pages) > 1 {
			if idx := slices.Index(a.pages, page); idx >= 0 {
				a.pages = slices.Delete(a.pages, idx, idx+1)
				page.retired.Store(true)
				page.retireAt = now
				a.retiring = append(a.retiring, page)
			}
		} else {
			// Single active page with zero live glyphs: reset shelves in place.
			// tex.Clear() is ordered after any earlier GPU draws in the command
			// stream, so resetting the backing texture is safe immediately.
			page.shelves = page.shelves[:0]
			page.nextY = glyphAtlasPad
			page.tex.Clear()
		}
	}
	toFree = a.reapRetiredLocked(now, toFree)
	a.mu.Unlock()

	for _, tex := range toFree {
		tex.Deallocate()
	}
}

// reapRetiredLocked collects textures of retired pages that have survived at
// least 2 ticks so no in-flight frame's DrawImages batch still references them.
func (a *alphaGlyphAtlas) reapRetiredLocked(now int64, dst []*ggfx.Image) []*ggfx.Image {
	a.retiring = slices.DeleteFunc(a.retiring, func(p *alphaAtlasPage) bool {
		if now-p.retireAt >= 2 {
			if p.tex != nil {
				dst = append(dst, p.tex)
				p.tex = nil
			}
			return true
		}
		return false
	})
	return dst
}
