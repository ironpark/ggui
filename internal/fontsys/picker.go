package fontsys

import (
	"slices"

	"github.com/ironpark/ggui/internal/third_party/text"
)

// Picker finds, rune by rune, the font that draws it, in the order Face's
// fallback chain looks: the chain's own fonts first, then, for a rune none
// of them has, a system font that has it, which joins the end of the chain.
// Whoever shapes the runes makes their faces of the fonts it picks, so a
// right-to-left run or a renderer of its own can draw exactly what a Face
// would.
//
// A Picker is not safe for concurrent use; its fonts are, and Pick may run
// on any goroutine while others pick from the same fonts.
type pickerDirectSlot struct {
	r   rune
	val int32 // 0 = empty, -1 = not found, >= 1 = fontIndex + 1
}

type Picker struct {
	fonts  []ChainFont
	metas  []*text.GoTextFaceSource // each font's cmap, read without its glyphs
	system bool
	weight Weight
	found  map[*Font]int
	misses uint16       // fallback picks before allocating runes cache
	runes  map[rune]int // cached pick index for non-primary runes, -1 for none
	direct [32]pickerDirectSlot
}

// resolvedChain is a cached fallback chain and its cmaps for one weight.
// fonts and metas are clipped to len == cap and immutable once published.
type resolvedChain struct {
	weight Weight
	fonts  []ChainFont
	metas  []*text.GoTextFaceSource
	sys    bool
}

type chainCache struct {
	gen     uint64
	entries []resolvedChain
}

// Picker returns a Picker for f's chain at weight w.
func (f *Font) Picker(w Weight) *Picker {
	f = f.Resolve()
	if f == nil {
		return &Picker{weight: w}
	}
	c := f.cachedChain(w)
	return &Picker{fonts: c.fonts, metas: c.metas, system: c.sys, weight: w}
}

func (f *Font) cachedChain(w Weight) resolvedChain {
	gen := configGen.Load()
	if cc := f.chains.Load(); cc != nil && cc.gen == gen {
		for i := range cc.entries {
			if cc.entries[i].weight == w {
				return cc.entries[i]
			}
		}
	}
	return f.buildCachedChain(w)
}

func (f *Font) buildCachedChain(w Weight) resolvedChain {
	gen := configGen.Load()
	f.mu.RLock()
	own, axis := f.forWeightLocked(w)
	var fallbacks []*Font
	if len(f.fallbacks) > 0 {
		fallbacks = slices.Clone(f.fallbacks)
	}
	sys := f.systemFallbackLocked()
	noFb := f.noFallback.Load()
	hasAlias := f.hasAliasFallback
	f.mu.RUnlock()

	fonts, _ := f.resolveChain(chainSpec{own: own, axis: axis, sys: sys, noFb: noFb}, fallbacks, w)
	metas := make([]*text.GoTextFaceSource, len(fonts))
	for i, cf := range fonts {
		metas[i] = cf.Font.Meta()
	}
	// Clip capacities so Picker.pickFallback appending system fonts allocates
	// its own backing array without mutating the shared cache entry.
	fonts = fonts[:len(fonts):len(fonts)]
	metas = metas[:len(metas):len(metas)]
	rc := resolvedChain{weight: w, fonts: fonts, metas: metas, sys: sys}

	if !hasAlias && configGen.Load() == gen {
		f.mu.Lock()
		if configGen.Load() == gen && !f.hasAliasFallback {
			old := f.chains.Load()
			var entries []resolvedChain
			if old != nil && old.gen == gen {
				for i := range old.entries {
					if old.entries[i].weight == w {
						f.mu.Unlock()
						return old.entries[i]
					}
				}
				if len(old.entries) < 16 {
					entries = make([]resolvedChain, len(old.entries)+1)
					copy(entries, old.entries)
					entries[len(old.entries)] = rc
				}
			}
			if entries == nil {
				entries = []resolvedChain{rc}
			}
			f.chains.Store(&chainCache{gen: gen, entries: entries})
		}
		f.mu.Unlock()
	}
	return rc
}

// DrawsEmoji reports whether f's faces set an emoji font beside its own.
func (f *Font) DrawsEmoji() bool {
	f = f.Resolve()
	return f != nil && !f.noFallback.Load()
}

// Slant is how far the font at i of the chain leans: ObliqueSlant for a font
// that is no italic in the chain of one that is, as Font.Face leans it.
func (p *Picker) Slant(i int) float64 {
	if i <= 0 || i >= len(p.fonts) || !p.fonts[0].Italic || p.fonts[i].Italic {
		return 0
	}
	return ObliqueSlant
}

// Len is how many fonts the chain has: its own, and the system fonts Pick
// has added.
func (p *Picker) Len() int { return len(p.fonts) }

// Font returns the chain's font at i.
func (p *Picker) Font(i int) ChainFont { return p.fonts[i] }

// Pick returns the index of the font that draws r, and false when none
// does: no font of the chain has it, and no system font, or the chain
// looks in none.
func (p *Picker) Pick(r rune) (int, bool) {
	if len(p.metas) > 0 && HasGlyph(p.metas[0], r) {
		return 0, true
	}
	slot := &p.direct[(uint32(r)^(uint32(r)>>5))&31]
	if slot.val != 0 && slot.r == r {
		if slot.val < 0 {
			return 0, false
		}
		return int(slot.val - 1), true
	}
	if p.runes != nil {
		if i, ok := p.runes[r]; ok {
			if i < 0 {
				*slot = pickerDirectSlot{r: r, val: -1}
				return 0, false
			}
			*slot = pickerDirectSlot{r: r, val: int32(i + 1)}
			return i, true
		}
	}
	i, ok := p.pickFallback(r)
	if ok {
		*slot = pickerDirectSlot{r: r, val: int32(i + 1)}
	} else {
		*slot = pickerDirectSlot{r: r, val: -1}
	}
	if p.runes != nil {
		if ok {
			p.runes[r] = i
		} else {
			p.runes[r] = -1
		}
	} else {
		p.misses++
		if p.misses >= 32 {
			p.runes = make(map[rune]int, 64)
			if ok {
				p.runes[r] = i
			} else {
				p.runes[r] = -1
			}
		}
	}
	return i, ok
}

func (p *Picker) pickFallback(r rune) (int, bool) {
	for i := 1; i < len(p.metas); i++ {
		if HasGlyph(p.metas[i], r) {
			return i, true
		}
	}
	if !p.system {
		return 0, false
	}
	fb := SystemFallback(r)
	if fb == nil {
		return 0, false
	}
	if i, ok := p.found[fb]; ok {
		return i, true
	}
	font, axis := fb.ForWeight(p.weight)
	p.fonts = append(p.fonts, ChainFont{Font: font, Axis: axis, Italic: fb.italic.Load() || font.italic.Load()})
	p.metas = append(p.metas, font.Meta())
	if p.found == nil {
		p.found = map[*Font]int{}
	}
	p.found[fb] = len(p.fonts) - 1
	return len(p.fonts) - 1, true
}

// HasGlyph reports whether src's cmap maps r to a glyph, from any
// goroutine without a lock.
func HasGlyph(src *text.GoTextFaceSource, r rune) bool { return src.HasRune(r) }
