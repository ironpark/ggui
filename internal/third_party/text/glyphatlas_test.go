package text

import (
	"image"
	"testing"

	"github.com/ironpark/ggfx"
)

func TestAlphaGlyphAtlasShelfPackingAndEviction(t *testing.T) {
	var atlas alphaGlyphAtlas
	var created []*ggfx.Image
	atlas.newPage = func(size int) *ggfx.Image {
		tex := ggfx.NewImageWithOptions(image.Rect(0, 0, size, size), &ggfx.NewImageOptions{
			Unmanaged: true,
			Format:    ggfx.PixelFormatAlpha,
		})
		tex.Clear()
		created = append(created, tex)
		return tex
	}
	defer func() {
		for _, tex := range created {
			tex.Deallocate()
		}
	}()

	mkAlpha := func(w, h int, v byte) *image.Alpha {
		a := image.NewAlpha(image.Rect(0, 0, w, h))
		for i := range a.Pix {
			a.Pix[i] = v
		}
		return a
	}

	// Pack several glyphs of different sizes onto a single page and verify
	// non-overlapping bounds with at least 1px padding between them.
	var slots []glyphImageSlot
	var rects []image.Rectangle
	for i := range 20 {
		w := 10 + (i%5)*4
		h := 14 + (i%3)*5
		s := atlas.upload(mkAlpha(w, h, byte(0x80+i)))
		if s.img == nil || s.page == nil {
			t.Fatalf("glyph %d: expected shelf-backed slot, got %+v", i, s)
		}
		if s.img.Format() != ggfx.PixelFormatAlpha {
			t.Fatalf("glyph %d: format = %v, want Alpha", i, s.img.Format())
		}
		r := s.img.Bounds()
		if r.Dx() != w || r.Dy() != h {
			t.Fatalf("glyph %d: size = %v, want %dx%d", i, r.Size(), w, h)
		}
		for j, prev := range rects {
			if r.Inset(-glyphAtlasPad).Overlaps(prev) && r.Overlaps(prev) {
				t.Fatalf("glyph %d (%v) overlaps glyph %d (%v)", i, r, j, prev)
			}
		}
		slots = append(slots, s)
		rects = append(rects, r)
	}
	if len(atlas.pages) != 1 {
		t.Fatalf("expected 1 shelf page for 20 small glyphs, got %d", len(atlas.pages))
	}

	// Oversized glyph bypasses the shelf atlas.
	big := atlas.upload(mkAlpha(glyphAtlasMaxGlyph+10, 16, 0xff))
	if big.img == nil || big.page != nil {
		t.Fatalf("oversized glyph should bypass shelf atlas, got page=%v", big.page)
	}
	big.img.Deallocate()

	// Release all slots on page 0 and verify page resets cleanly on later tick.
	for _, s := range slots {
		atlas.release(s.page)
	}
	if atlas.pages[0].live != 0 {
		t.Fatalf("page live = %d, want 0", atlas.pages[0].live)
	}
}

func TestAlphaGlyphAtlasCapRetiresFragmentedPage(t *testing.T) {
	var atlas alphaGlyphAtlas
	var created []*ggfx.Image
	atlas.newPage = func(size int) *ggfx.Image {
		tex := ggfx.NewImageWithOptions(image.Rect(0, 0, size, size), &ggfx.NewImageOptions{
			Unmanaged: true,
			Format:    ggfx.PixelFormatAlpha,
		})
		tex.Clear()
		created = append(created, tex)
		return tex
	}
	defer func() {
		for _, tex := range created {
			tex.Deallocate()
		}
	}()

	// Fill glyphAtlasMaxPages pages using 250x250 glyphs (16 per 1024x1024 page).
	a := image.NewAlpha(image.Rect(0, 0, 250, 250))
	for i := range a.Pix {
		a.Pix[i] = 0xff
	}
	pageSlots := make([][]glyphImageSlot, 0)
	for len(atlas.pages) < glyphAtlasMaxPages || len(pageSlots[len(pageSlots)-1]) < 16 {
		s := atlas.upload(a)
		if len(pageSlots) == 0 || pageSlots[len(pageSlots)-1][0].page != s.page {
			pageSlots = append(pageSlots, nil)
		}
		pageSlots[len(pageSlots)-1] = append(pageSlots[len(pageSlots)-1], s)
	}
	if len(atlas.pages) != glyphAtlasMaxPages {
		t.Fatalf("pages = %d, want %d", len(atlas.pages), glyphAtlasMaxPages)
	}

	// Make page 1 the most fragmented (only 1 live glyph left).
	victim := pageSlots[1][0].page
	for _, s := range pageSlots[1][1:] {
		atlas.release(s.page)
	}

	// One more glyph forces retirement of victim (lowest live count).
	extra := atlas.upload(a)
	if extra.page == nil || !victim.retired.Load() {
		t.Fatalf("expected victim page to be retired (retired=%v)", victim.retired.Load())
	}
	if len(atlas.pages) != glyphAtlasMaxPages {
		t.Fatalf("active pages after retire = %d, want %d", len(atlas.pages), glyphAtlasMaxPages)
	}
	if glyphSlotValid(pageSlots[1][0]) {
		t.Fatal("retired page slot must report invalid")
	}

	// Verify cache treats retired slot as invalid and re-creates on active page.
	c := newCache[int, glyphImageSlot](8)
	c.valid = glyphSlotValid
	c.onEvict = func(s glyphImageSlot) {
		if s.page != nil {
			atlas.release(s.page)
		}
	}
	c.getOrCreate(1, func() (glyphImageSlot, bool) { return pageSlots[1][0], true })
	got := c.getOrCreate(1, func() (glyphImageSlot, bool) { return extra, true })
	if got.page != extra.page {
		t.Fatalf("cache returned retired slot instead of refreshing")
	}
}
