package render

import (
	"image"
	"slices"

	"github.com/ironpark/ggui/internal/framestats"
)

// Texture is what a LayerPool lends: an image with bounds whose logical
// origin can be moved to reuse the backing GPU texture at any screen position,
// and which is freed when no layer wants it any more. *ggfx.Image is one.
type Texture interface {
	Bounds() image.Rectangle
	SetOrigin(image.Point)
	Deallocate()
}

// LayerPool lends the images layers paint into, by depth: a layer opened
// inside another takes one of the depth below.
//
// An image is sized to the area rounded up to LayerGrid pixels, rather than
// the whole window, and reused across screen positions via SetOrigin so
// scrolling or painting sibling layers at different coordinates never
// allocates additional GPU textures. Each depth keeps only a minimal Pareto
// frontier of incomparable (width, height) shapes (e.g., wide-short and
// narrow-tall); any larger image replaces every smaller one it dominates.
//
// The zero LayerPool is ready to use.
type LayerPool[T Texture] struct {
	// Gauge, when set, is told each image the pool makes and the bytes of
	// its RGBA pixels, and the image and their negation as it frees one.
	// It is told of one made while the Borrow that made it is on the stack.
	Gauge func(img T, bytes int64)

	depths [][]pooled[T]
	depth  int // layers open now
	peak   int // the most open at once this frame
}

// pooled is an image a depth keeps, and whether a layer took it this frame.
type pooled[T Texture] struct {
	img  T
	used bool
	// idle counts the frames since an area needed an image this large: one
	// taken only for areas of a quarter of it or less.
	idle int
	// unused counts consecutive frames without any borrow, so partial paints
	// cannot retain stale textures indefinitely.
	unused int
}

// LayerGrid is the grid in pixels a layer image's dimensions are rounded up
// to.
const LayerGrid = 64

// LayerShrink is how many frames an image is kept for areas of a quarter
// of it or less before a layer takes one of their size instead, which lets
// the large one go, and how many consecutive unused partial frames may pass
// before an untouched image is freed.
const LayerShrink = 120

// Borrow returns an image for the next depth that covers area of whole,
// all of whole when area is empty, making one with alloc when the depth
// keeps none large enough. Reused images have their origin moved to area.Min
// via SetOrigin. The caller clears what it paints into, and calls Return when
// its layer closes.
func (p *LayerPool[T]) Borrow(whole, area image.Rectangle, alloc func(image.Rectangle) T) T {
	if area.Empty() {
		area = whole
	}
	i := p.depth
	if len(p.depths) == i { // depths open one at a time
		p.depths = append(p.depths, nil)
	}
	pool := p.depths[i]
	// Size of an image of the area's own, rounded up to LayerGrid and clamped
	// to whole when the area fits within whole.
	needW := (area.Dx() + LayerGrid - 1) &^ (LayerGrid - 1)
	needH := (area.Dy() + LayerGrid - 1) &^ (LayerGrid - 1)
	if whole.Dx() > 0 && area.Dx() <= whole.Dx() {
		needW = min(needW, whole.Dx())
	}
	if whole.Dy() > 0 && area.Dy() <= whole.Dy() {
		needH = min(needH, whole.Dy())
	}
	needW = max(needW, area.Dx())
	needH = max(needH, area.Dy())
	needPx := needW * needH

	// The smallest pooled image whose dimensions cover area, skipping one
	// that has only served far smaller areas for LayerShrink frames.
	best, bestPx := -1, 0
	for j, l := range pool {
		ib := l.img.Bounds()
		iw, ih := ib.Dx(), ib.Dy()
		px := iw * ih
		if iw < area.Dx() || ih < area.Dy() || l.idle >= LayerShrink && 4*needPx <= px {
			continue
		}
		if best < 0 || px < bestPx {
			best, bestPx = j, px
		}
	}
	if best >= 0 {
		pool[best].img.SetOrigin(area.Min)
		pool[best].used = true
		pool[best].unused = 0
		if 4*needPx > bestPx {
			pool[best].idle = 0
		}
		p.depth++
		p.peak = max(p.peak, p.depth)
		return pool[best].img
	}
	// Any existing image whose dimensions fit inside (needW, needH) is
	// dominated by the new one and freed immediately. Save the compacted slice
	// before alloc so a panic in alloc cannot leave freed textures in p.depths[i].
	b := image.Rect(area.Min.X, area.Min.Y, area.Min.X+needW, area.Min.Y+needH)
	pool = slices.DeleteFunc(pool, func(l pooled[T]) bool {
		ib := l.img.Bounds()
		if ib.Dx() <= needW && ib.Dy() <= needH {
			p.free(l.img)
			return true
		}
		return false
	})
	p.depths[i] = pool
	img := alloc(b)
	if p.Gauge != nil {
		p.Gauge(img, textureBytes(img))
	}
	p.depths[i] = append(pool, pooled[T]{img: img, used: true})
	p.depth++
	p.peak = max(p.peak, p.depth)
	return img
}

// Return closes the deepest layer open.
func (p *LayerPool[T]) Return() { p.depth-- }

// Depth is the count of layers open.
func (p *LayerPool[T]) Depth() int { return p.depth }

// Len is the count of images kept, at every depth.
func (p *LayerPool[T]) Len() int {
	n := 0
	for _, pool := range p.depths {
		n += len(pool)
	}
	return n
}

// EndFrame frees the images no layer took this frame, and the depths past
// the deepest the frame opened.
func (p *LayerPool[T]) EndFrame() {
	for i, pool := range p.depths {
		p.depths[i] = slices.DeleteFunc(pool, func(l pooled[T]) bool {
			if i >= p.peak || !l.used {
				p.free(l.img)
				return true
			}
			return false
		})
		for j := range p.depths[i] {
			p.depths[i][j].used = false
			p.depths[i][j].unused = 0
			p.depths[i][j].idle++
		}
	}
	for len(p.depths) > 0 && len(p.depths[len(p.depths)-1]) == 0 {
		p.depths = p.depths[:len(p.depths)-1]
	}
	p.peak = 0
}

// EndPartialFrame ends a partial-paint frame, keeping images outside the dirty
// regions pooled across short bursts of partial paints while aging and freeing
// images that go unused (or oversized-idle) for LayerShrink frames.
func (p *LayerPool[T]) EndPartialFrame() {
	for i, pool := range p.depths {
		p.depths[i] = slices.DeleteFunc(pool, func(l pooled[T]) bool {
			if !l.used && (l.unused+1 >= LayerShrink || l.idle >= LayerShrink) {
				p.free(l.img)
				return true
			}
			return false
		})
		for j := range p.depths[i] {
			if p.depths[i][j].used {
				p.depths[i][j].used = false
				p.depths[i][j].unused = 0
			} else {
				p.depths[i][j].unused++
			}
			p.depths[i][j].idle++
		}
	}
	for len(p.depths) > 0 && len(p.depths[len(p.depths)-1]) == 0 {
		p.depths = p.depths[:len(p.depths)-1]
	}
	p.peak = 0
}

// FreeAll frees every image kept.
func (p *LayerPool[T]) FreeAll() {
	for _, pool := range p.depths {
		for _, l := range pool {
			p.free(l.img)
		}
	}
	p.depths = p.depths[:0]
	p.peak = 0
}

// free frees img, a pool's image.
func (p *LayerPool[T]) free(img T) {
	if p.Gauge != nil {
		p.Gauge(img, -textureBytes(img))
	}
	img.Deallocate()
}

// textureBytes is the bytes of RGBA pixels t takes.
func textureBytes(t Texture) int64 {
	b := t.Bounds()
	return framestats.ImageBytes(b.Dx(), b.Dy())
}
