package ggui

import (
	"image"
	"image/color"
	"math"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggfx/host"
)

// NativeLoopKind identifies a compositor-driven looping animation.
type NativeLoopKind = host.NativeLoopKind

// NativeLoop is a resolved compositor-driven loop passed to the surface.
type NativeLoop = host.NativeLoop

const (
	// NativeLoopRotate spins the content continuously clockwise by 2π per Period.
	NativeLoopRotate = host.NativeLoopRotate
	// NativeLoopPulse breathes opacity smoothly between 1 and MinOpacity over Period.
	NativeLoopPulse = host.NativeLoopPulse
	// NativeLoopHop translates vertically by Hop logical pixels and back over Period.
	NativeLoopHop = host.NativeLoopHop
)

// NativeLoopSpec describes one looping indicator (such as a spinner or pulsing
// placeholder) that Canvas.NativeLoop can hand off to the platform compositor
// (Core Animation on macOS) so the process submits no GPU frames while only
// loops animate.
type NativeLoopSpec struct {
	// ID stably identifies this loop across frames so scroll/resize updates
	// the live compositor sublayer in place without hitching.
	ID uint64

	// Content is either a tinted mask/RGBA sprite (when Sprite != nil, cached
	// by SpriteID + pixel size + Color) or a solid rounded rectangle (when
	// Sprite == nil).
	SpriteID     uint64
	Sprite       *image.RGBA
	Color        color.Color
	CornerRadius float64 // logical pixels, for solid rounded rect content

	// Motion parameters.
	Kind       NativeLoopKind
	Period     time.Duration
	Phase      time.Duration // current phase offset within [0, Period)
	MinOpacity float64       // for NativeLoopPulse (e.g. 0.5)
	Hop        float64       // for NativeLoopHop (logical pixels, negative = up)
}

var nextNativeLoopID atomic.Uint64

// NextNativeLoopID returns a process-unique ID for a widget's NativeLoopSpec.
func NextNativeLoopID() uint64 { return nextNativeLoopID.Add(1) }

type loopWatch struct {
	id         uint64
	rect       Rect // clipped visible rect in window logical coordinates
	ownerScope int  // len(f.scopes) when registered; armed once that scope closes
	armed      bool // true once the widget that called NativeLoop has finished painting
	accepted   bool // true if NativeLoop returned true (widget skipped GPU draw)
	covered    bool // true if a later draw in the same pass overlapped rect
}

// SupportsNativeLoop reports whether c can currently accept a compositor-driven
// NativeLoop. Widgets can call this to skip preparing CPU sprite masks on
// platforms or passes (Probe, Layer, Blur, Transform, Inspector) that will fall
// back to GPU drawing anyway.
func (c *Canvas) SupportsNativeLoop() bool {
	if c == nil || c.invisible || c.space != nil || !c.window && c.clear.Empty() {
		return false
	}
	if !c.fs().nativeLoopsEnabled {
		return false
	}
	if c.explicitInert {
		return false
	}
	return true
}

// NativeLoop tries to register a compositor-driven looping visual at r in c's
// coordinates. When it returns true, the caller must skip painting the visual
// onto c and skip calling Paced/WakeAt — the platform compositor animates it
// over the presented frame with zero GPU submissions.
//
// Returns false (caller falls back to normal GPU drawing + Paced) whenever:
//   - c is nil, invisible, off-window (inside Layer/Blur/ClipRounded/ClipPath/
//     ClipOval/Transform, or headless Probe/recording), or explicitly Inert;
//   - the surface does not support native loops (non-macOS, Zig driver,
//     remote viewer, WindowProbe without loop hook, BackdropBlur backbuffer);
//   - the widget inspector or frame tracing is active;
//   - an overlay/popup/toast covered this loop on the last pass.
func (c *Canvas) NativeLoop(r Rect, spec NativeLoopSpec) bool {
	if !c.SupportsNativeLoop() {
		return false
	}
	if spec.Period <= 0 || r.Empty() || spec.Color == nil {
		return false
	}
	f := c.fs()
	vis := c.visibleWindowRect(r)
	if vis.Empty() {
		// Wholly clipped out: nothing to paint or wake.
		return true
	}
	id := spec.ID
	if id == 0 {
		id = loopFallbackID(r, spec.Kind)
	}
	ownerScope := len(f.scopes)
	armed := ownerScope == 0
	if f.coveredLoops[id] {
		// Covered by an overlay on the last pass: watch whether anything painted
		// AFTER this widget still covers it, and return false so this widget
		// paints its GPU fallback underneath the overlay.
		f.loopWatches = append(f.loopWatches, loopWatch{id: id, rect: vis, ownerScope: ownerScope, armed: armed, accepted: false})
		return false
	}

	boundsPx := c.physical(r)
	if boundsPx.Empty() {
		return true
	}
	if !c.window && !loopReach(boundsPx, spec, c.Scale()).In(c.clear) {
		// Part of it would show through what the layer does to it.
		return false
	}
	// Compute Clip from the enclosing layout clip (NOT intersected with r and
	// NOT truncated by paintDamage's transient damage clip or FrameContained's
	// SubImage bounds) so NativeLoopHop and rotated corners are never clipped
	// to Bounds. Empty Clip lets the compositor clip only to the surface bounds.
	var clipPx image.Rectangle
	if layoutClip, hasClip := c.enclosingLayoutClip(); hasClip {
		if sz := f.logical; sz.W > 0 && sz.H > 0 {
			layoutClip = layoutClip.Intersect(Rect{Size: sz})
		}
		clipPx = c.physical(layoutClip)
		if clipPx.Empty() {
			return true
		}
	}
	scale := c.Scale()
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		scale = 1
	}
	nrgba := color.NRGBAModel.Convert(spec.Color).(color.NRGBA)
	phase := spec.Phase % spec.Period
	if phase < 0 {
		phase += spec.Period
	}
	entry := host.NativeLoop{
		ID:           id,
		Bounds:       boundsPx,
		Clip:         clipPx,
		Scale:        scale,
		SpriteID:     spec.SpriteID,
		Sprite:       spec.Sprite,
		Color:        nrgba,
		CornerRadius: float32(spec.CornerRadius * scale),
		Kind:         spec.Kind,
		Period:       spec.Period,
		Phase:        phase,
		MinOpacity:   float32(spec.MinOpacity),
		HopPx:        float32(spec.Hop * scale),
	}
	// Deduplicate by ID (e.g. if a loop spans two damage rects during drawPartial).
	replaced := false
	for i := range f.nativeLoops {
		if f.nativeLoops[i].ID == id {
			f.nativeLoops[i] = entry
			replaced = true
			break
		}
	}
	if !replaced {
		f.nativeLoops = append(f.nativeLoops, entry)
	}
	f.loopWatches = append(f.loopWatches, loopWatch{id: id, rect: vis, ownerScope: ownerScope, armed: armed, accepted: true})
	return true
}

func loopFallbackID(r Rect, kind NativeLoopKind) uint64 {
	h := uint64(kind+1) * 0x9e3779b97f4a7c15
	h ^= math.Float64bits(math.Round(r.Origin.X*4)) * 0xbf58476d1ce4e5b9
	h ^= math.Float64bits(math.Round(r.Origin.Y*4)) * 0x94d049bb133111eb
	h ^= math.Float64bits(math.Round(r.Size.W * 4))
	h ^= math.Float64bits(math.Round(r.Size.H*4)) << 1
	if h == 0 {
		return 1
	}
	return h
}

// loopReach is all a loop at bounds covers as it moves: a hop lifts it
// clear of where it rests.
func loopReach(bounds image.Rectangle, spec NativeLoopSpec, scale float64) image.Rectangle {
	if spec.Kind != NativeLoopHop || spec.Hop == 0 {
		return bounds
	}
	return bounds.Union(bounds.Add(image.Pt(0, int(math.Floor(spec.Hop*scale)))))
}
