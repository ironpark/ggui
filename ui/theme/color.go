package theme

import (
	"image/color"
	"math"
	"sync/atomic"

	"github.com/ironpark/ggui"
)

// Mix returns a moved amount of the way toward b, the way the state mixes
// tint: Mix(fill, t.Fg, t.HoverMix) is fill under the pointer. A nil color
// gives the other one.
func Mix(a, b color.Color, amount float64) color.Color {
	// At either end the mix is one of the two, as it is: a control at rest
	// mixes no tint, every frame, and needs no new color for it.
	if amount <= 0 && a != nil {
		return a
	}
	if amount >= 1 && b != nil {
		return b
	}
	if ggui.IsEnvColor(a) || ggui.IsEnvColor(b) {
		return mixed{a, b, amount}
	}
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	blend := func(x, y uint32) uint8 { return uint8((float64(x)*(1-amount) + float64(y)*amount) / 257) }
	return internRGBA(blend(ar, br), blend(ag, bg), blend(ab, bb), blend(aa, ba))
}

// Fade returns c at opacity alpha, from 0 to 1: Fade(fg, 1-t.DisabledMix)
// is fg disabled. A nil color stays nil.
func Fade(c color.Color, alpha float64) color.Color {
	if c == nil || alpha == 1 {
		return c
	}
	if math.IsNaN(alpha) {
		alpha = 0
	}
	switch e := c.(type) {
	case Color:
		return e.Alpha(alpha)
	case ggui.EnvColor:
		return faded{e, alpha}
	}
	r, g, b, a := c.RGBA()
	// Every channel scales, alpha included, because a premultiplied color
	// stays premultiplied only if they all do.
	scale := func(v uint32) uint8 { return uint8(min(max(float64(v>>8)*alpha, 0), 255)) }
	return internRGBA(scale(r), scale(g), scale(b), scale(a))
}

// rgbaIntern is a lock-free direct-mapped intern table for boxed color.RGBA
// values produced by Fade and Mix. Keying by the quantized 8-bit output RGBA
// deduplicates across all float alphas/mix amounts that quantize to the same
// color and returns a pre-boxed color.Color with zero allocations and zero
// lock contention on hit.
const (
	rgbaInternSize = 2048
	rgbaInternMask = rgbaInternSize - 1
)

type internedRGBA struct {
	rgba uint32
	col  color.Color
}

var rgbaIntern [rgbaInternSize]atomic.Pointer[internedRGBA]

func internRGBA(r, g, b, a uint8) color.Color {
	packed := uint32(r)<<24 | uint32(g)<<16 | uint32(b)<<8 | uint32(a)
	h := packed
	h ^= h >> 16
	h *= 0x85ebca6b
	h ^= h >> 13
	h *= 0xc2b2ae35
	h ^= h >> 16
	slot := &rgbaIntern[h&rgbaInternMask]
	if e := slot.Load(); e != nil && e.rgba == packed {
		return e.col
	}
	e := &internedRGBA{rgba: packed, col: color.RGBA{R: r, G: g, B: b, A: a}}
	slot.Store(e)
	return e.col
}

// Disabled is c as a disabled control draws it, faded by DisabledMix.
func (t Theme) Disabled(c color.Color) color.Color { return Fade(c, 1-t.DisabledMix) }

// Hovered is c under the pointer, moved HoverMix toward Fg.
func (t Theme) Hovered(c color.Color) color.Color { return Mix(c, t.Fg, t.HoverMix) }

// Pressed is c while pressed, moved PressMix toward Fg.
func (t Theme) Pressed(c color.Color) color.Color { return Mix(c, t.Fg, t.PressMix) }

// Halo is ring as the soft halo around a focused field, at RingAlpha.
func (t Theme) Halo(ring color.Color) color.Color { return Fade(ring, t.RingAlpha) }
