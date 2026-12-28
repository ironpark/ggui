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
	tileMask   uint64
	rect       Rect // clipped visible rect in window logical coordinates
	ownerScope int  // len(f.scopes) when registered; armed once that scope closes
	armed      bool // true once the widget that called NativeLoop has finished painting
	accepted   bool // true if NativeLoop returned true (widget skipped GPU draw)
	covered    bool // true if a later draw in the same pass overlapped rect
}

// SupportsNativeLoop reports whether c can currently accept a compositor-driven
// NativeLoop, as SupportsOffload does.
func (c *Canvas) SupportsNativeLoop() bool { return c.SupportsOffload() }

// NativeLoop tries to register a compositor-driven looping visual at r in c's
// coordinates, a one-layer Offload. When it returns true, the caller must skip
// painting the visual onto c and skip calling Paced/WakeAt — the platform
// compositor animates it over the presented frame with zero GPU submissions.
// It returns false, for the caller to paint it and ask for frames, where
// Offload would.
func (c *Canvas) NativeLoop(r Rect, spec NativeLoopSpec) bool {
	if spec.Period <= 0 || r.Empty() || spec.Color == nil {
		return false
	}
	id := spec.ID
	if id == 0 {
		id = loopFallbackID(r, spec.Kind)
	}
	scale := c.Scale()
	return c.offload(r, id, func(at, clip image.Rectangle) ([]host.MotionLayer, image.Rectangle) {
		layer, ok := loopLayer(id, at, clip, scale, spec, FrameTime())
		if !ok {
			return nil, image.Rectangle{}
		}
		return []host.MotionLayer{layer}, loopReach(at, spec, scale)
	})
}

// easeInOut is Core Animation's ease-in-ease-out, a loop's pulse and hop.
var easeInOut = MotionEase{Kind: MotionBezier, X1: 0.42, Y1: 0, X2: 0.58, Y2: 1}

// loopLayer is the layer a loop is at at, begun Phase before now: a
// phase taken from the frame's time, as widgets take it, begins the same
// instant frame after frame, and the compositor keeps it turning.
func loopLayer(id uint64, at, clip image.Rectangle, scale float64, spec NativeLoopSpec, now time.Time) (MotionLayer, bool) {
	phase := spec.Phase % spec.Period
	if phase < 0 {
		phase += spec.Period
	}
	l := MotionLayer{
		ID:      id,
		Frame:   at,
		Clip:    clip,
		Scale:   scale,
		AnchorX: float32(at.Dx()) / 2,
		AnchorY: float32(at.Dy()) / 2,
	}
	tint := color.NRGBAModel.Convert(spec.Color).(color.NRGBA)
	switch {
	case spec.Sprite == nil:
		l.Content = MotionContent{Kind: MotionRect, Color: tint, CornerRadius: float32(spec.CornerRadius * scale)}
	case tint.A == 0:
		return MotionLayer{}, false
	default:
		l.Content = MotionContent{Kind: MotionSprite, Color: tint, SpriteID: spec.SpriteID, Sprite: spec.Sprite}
	}
	t := MotionTrack{Duration: spec.Period, Repeat: math.Inf(1), Begin: now.Add(-phase)}
	switch spec.Kind {
	case NativeLoopRotate:
		t.Property, t.Values = MotionRotate, []float32{0, 2 * math.Pi}
	case NativeLoopPulse:
		t.Property, t.Values = MotionOpacity, []float32{1, float32(min(max(spec.MinOpacity, 0), 1)), 1}
		t.Times, t.Eases = []float32{0, 0.5, 1}, []MotionEase{easeInOut, easeInOut}
	case NativeLoopHop:
		t.Property, t.Values = MotionTranslateY, []float32{0, float32(spec.Hop * scale), 0}
		t.Times, t.Eases = []float32{0, 0.5, 1}, []MotionEase{easeInOut, easeInOut}
	default:
		return MotionLayer{}, false
	}
	l.Tracks = []MotionTrack{t}
	return l, true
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
