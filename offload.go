package ggui

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggfx/host"
	"github.com/ironpark/ggui/internal/framestats"
)

// The OS keeps a pool of GPU memory for a process from its first
// submission until it has submitted nothing for about two seconds, so a
// window that draws now and then, a caret's blink, keeps it the whole
// time. Motion handed to the OS compositor runs there with the window
// drawing nothing: these are the layers it moves.

// MotionLayer is a layer the OS compositor shows over the window and moves
// by itself: what it shows, where, and the tracks that move it.
type MotionLayer = host.MotionLayer

// MotionTrack moves one property of a MotionLayer through its Values.
type MotionTrack = host.MotionTrack

// MotionEase is how one segment of a MotionTrack goes from one value to
// the next; MotionEaseKind which way.
type (
	MotionEase     = host.MotionEase
	MotionEaseKind = host.MotionEaseKind
)

// MotionContent is what a MotionLayer shows; MotionContentKind which kind.
type (
	MotionContent     = host.MotionContent
	MotionContentKind = host.MotionContentKind
)

// MotionProperty is what of a MotionLayer a MotionTrack moves.
type MotionProperty = host.MotionProperty

// MotionCaps is what of motion a surface's compositor runs.
type MotionCaps = host.MotionCaps

// MotionInsets are how far a MotionLayer's ClipFade fades in from each edge
// of its clip, in physical pixels.
type MotionInsets = host.MotionInsets

// MotionCommit is when a surface shows the layers it is given.
type MotionCommit = host.MotionCommit

const (
	MotionOpacity    = host.MotionOpacity
	MotionTranslateX = host.MotionTranslateX
	MotionTranslateY = host.MotionTranslateY
	MotionScale      = host.MotionScale
	MotionScaleX     = host.MotionScaleX
	MotionScaleY     = host.MotionScaleY
	MotionRotate     = host.MotionRotate
	MotionFrame      = host.MotionFrame

	MotionLinear = host.MotionLinear
	MotionStep   = host.MotionStep
	MotionBezier = host.MotionBezier

	MotionNone   = host.MotionNone
	MotionRect   = host.MotionRect
	MotionSprite = host.MotionSprite
	MotionFrames = host.MotionFrames
)

// MotionFramesFit reports whether n frames of w by h pixels can be a
// layer of MotionFrames.
func MotionFramesFit(w, h, n int) bool { return host.MotionFramesFit(w, h, n) }

// offloadSink is a surface's SetMotionLayers, and what of motion its
// compositor runs; zero for a surface whose compositor runs none.
type offloadSink struct {
	set  func([]host.MotionLayer, host.MotionCommit) bool
	caps host.MotionCaps
}

// offloadGroup is what one Offload handed the compositor: its layers, the
// first the root of the rest, and all the window's pixels they reach as
// they move, which a frame painting there paints them again.
type offloadGroup struct {
	id     uint64
	reach  image.Rectangle
	layers []host.MotionLayer
}

// OffloadSpec is motion for the OS compositor to run at a Rect: layers in
// physical pixels, a layer without a Parent placed from the Rect's top left
// corner, or over the whole Rect with an empty Frame, each with an ID
// unique in the window (NextNativeLoopID makes one).
// ID names the motion across frames, as a NativeLoopSpec's does.
type OffloadSpec struct {
	ID     uint64
	Layers []MotionLayer
	// Reach is all of the Rect's pixels the layers reach as they move,
	// from its top left corner; empty for the Rect itself.
	Reach image.Rectangle
}

// SupportsOffloadFrames reports whether the compositor Offload hands
// motion to shows layers of MotionFrames: flip books, played by a track
// of MotionFrame. Ask it once SupportsOffload says yes.
func (c *Canvas) SupportsOffloadFrames() bool {
	return c != nil && c.fs().offloadCaps.Frames
}

// SupportsOffload reports whether c can hand motion to the OS compositor
// now. A widget asks before it prepares what Offload takes, as sprites,
// where it would be painted anyway: off the window's own image (in a
// Layer, Blur, rounded clip or Transform, but for the clear middle of a
// FadeEdges), in a headless Probe, inert, while the inspector traces the
// frame, or where the surface's compositor runs no motion (other than
// Metal on macOS, the remote viewer).
func (c *Canvas) SupportsOffload() bool {
	if c == nil || c.invisible || !c.fs().offloadEnabled {
		return false
	}
	switch {
	case c.space != nil:
		c.refuseOffload("transformed")
	case !c.window && c.clear.Empty():
		c.refuseOffload("in a layer")
	case c.explicitInert:
		c.refuseOffload("inert")
	default:
		return true
	}
	return false
}

// offloadVisibleRect returns the layout-clipped visible window rect of r
// (ignoring paintDamage's transient damage clip c.clip), assuming c.space == nil
// (already enforced by SupportsOffload).
func (c *Canvas) offloadVisibleRect(r Rect) Rect {
	vis := r
	if layoutClip, hasClip := c.enclosingLayoutClip(); hasClip {
		vis = vis.Intersect(layoutClip)
		if vis.Empty() {
			return Rect{}
		}
	}
	if sz := c.fs().logical; sz.W > 0 && sz.H > 0 {
		vis = vis.Intersect(Rect{Size: sz})
	}
	return vis
}

// CanOffload reports whether Offload at r with id can be accepted by c in this
// pass, before the caller spends work sampling animations or rasterizing
// sprites. When id was covered on the previous pass, it records the refusal
// and keeps watching r so offload resumes automatically once coverage clears.
func (c *Canvas) CanOffload(r Rect, id uint64) bool {
	if r.Empty() || id == 0 || !c.SupportsOffload() {
		return false
	}
	f := c.fs()
	vis := c.offloadVisibleRect(r)
	if vis.Empty() {
		return false
	}
	ownerScope := len(f.scopes)
	armed := ownerScope == 0
	if f.coveredLoops[id] {
		c.refuseOffload("covered")
		f.addLoopWatch(loopWatch{id: id, rect: vis, ownerScope: ownerScope, armed: armed, accepted: false})
		return false
	}
	at := c.physical(r)
	if at.Empty() {
		return false
	}
	var clip image.Rectangle
	if layoutClip, hasClip := c.enclosingLayoutClip(); hasClip {
		if sz := f.logical; sz.W > 0 && sz.H > 0 {
			layoutClip = layoutClip.Intersect(Rect{Size: sz})
		}
		clip = c.physical(layoutClip)
		if clip.Empty() {
			return false
		}
	}
	shown := at
	if !clip.Empty() {
		shown = shown.Intersect(clip)
	} else if sz := f.logical; sz.W > 0 && sz.H > 0 {
		shown = shown.Intersect(c.physical(Rect{Size: sz}))
	}
	if !c.window && !shown.In(c.clear) {
		if c.fade == nil || !f.offloadCaps.ClipFade || !c.fade.canApply(clip) {
			c.refuseOffload("in a fade")
			return false
		}
	}
	return true
}

// refuseOffload counts motion painted by frames where the window could
// have handed it over, for reason, by the widget that painted it: the
// frame log and the inspector tell which motion keeps the GPU at work.
func (c *Canvas) refuseOffload(reason string) {
	mover, layerAt := offloadCallers(!c.window)
	framestats.RefuseOffload(mover, layerAt, reason)
}

// Offload hands motion at r to the OS compositor, which shows and moves
// spec's layers over the window while the window draws nothing for them.
// When it returns true the caller paints none of it and asks for no frame
// for it; when false it paints it and moves it by frames as it would
// have: where SupportsOffload says, and where an overlay covered it on the
// last pass, and so is painted under it.
func (c *Canvas) Offload(r Rect, spec OffloadSpec) bool {
	if r.Empty() || len(spec.Layers) == 0 || spec.ID == 0 {
		return false
	}
	return c.offload(r, spec.ID, func(at, clip image.Rectangle) ([]host.MotionLayer, image.Rectangle) {
		layers := make([]host.MotionLayer, len(spec.Layers))
		copy(layers, spec.Layers)
		scale := c.Scale()
		for i := range layers {
			l := &layers[i]
			if l.Scale == 0 {
				l.Scale = scale
			}
			if l.Parent != 0 {
				continue
			}
			if l.Frame.Empty() {
				l.Frame = at
			} else {
				l.Frame = l.Frame.Add(at.Min)
			}
			if l.Clip.Empty() {
				l.Clip = clip
			}
		}
		reach := at
		if !spec.Reach.Empty() {
			reach = spec.Reach.Add(at.Min)
		}
		return layers, reach
	})
}

// offload is what NativeLoop and Offload share: it hands the layers build
// makes for r, at its pixels at and within the layout's clip, to the
// compositor, unless the motion is to be painted.
func (c *Canvas) offload(r Rect, id uint64, build func(at, clip image.Rectangle) ([]host.MotionLayer, image.Rectangle)) bool {
	if !c.SupportsOffload() {
		return false
	}
	f := c.fs()
	vis := c.offloadVisibleRect(r)
	if vis.Empty() {
		// Wholly clipped out: nothing to paint or wake.
		return true
	}
	ownerScope := len(f.scopes)
	armed := ownerScope == 0
	if f.coveredLoops[id] {
		c.refuseOffload("covered")
		// Covered by an overlay on the last pass: watch whether anything painted
		// AFTER this widget still covers it, and return false so this widget
		// paints its GPU fallback underneath the overlay.
		f.addLoopWatch(loopWatch{id: id, rect: vis, ownerScope: ownerScope, armed: armed, accepted: false})
		return false
	}
	at := c.physical(r)
	if at.Empty() {
		return true
	}
	// The clip is the enclosing layout clip (NOT intersected with r and NOT
	// truncated by paintDamage's transient damage clip or FrameContained's
	// SubImage bounds) so a hop or a turned corner is not cut at r. Empty,
	// the compositor clips only to the surface.
	var clip image.Rectangle
	if layoutClip, hasClip := c.enclosingLayoutClip(); hasClip {
		if sz := f.logical; sz.W > 0 && sz.H > 0 {
			layoutClip = layoutClip.Intersect(Rect{Size: sz})
		}
		clip = c.physical(layoutClip)
		if clip.Empty() {
			return true
		}
	}
	layers, reach := build(at, clip)
	if len(layers) == 0 {
		return false
	}
	// Of the reach only what shows counts: the compositor clips the rest,
	// as of a row scrolled half out of a list that fades at its foot.
	shown := reach
	if !clip.Empty() {
		shown = shown.Intersect(clip)
	} else if sz := f.logical; sz.W > 0 && sz.H > 0 {
		shown = shown.Intersect(c.physical(Rect{Size: sz}))
	}
	if !c.window && !shown.In(c.clear) {
		// Part of it would show through what the layer does to it: a fade
		// the compositor can do too, or nothing it can.
		if c.fade == nil || !f.offloadCaps.ClipFade || !c.fade.apply(layers) {
			c.refuseOffload("in a fade")
			return false
		}
	}
	g := offloadGroup{id: id, reach: reach, layers: layers}
	// Deduplicate by ID (e.g. if one spans two damage rects during drawPartial).
	if i := offloadIndex(f.offloads, id); i >= 0 {
		f.offloads[i] = g
	} else {
		f.offloads = append(f.offloads, g)
	}
	f.addLoopWatch(loopWatch{id: id, rect: vis, ownerScope: ownerScope, armed: armed, accepted: true})
	return true
}

// fadeClip is a FadeEdges layer's fade, in the window's pixels: the
// rectangle it shows, and how far in from its ends along the axis it fades
// in from clear, lead at the start and trail at the end.
type fadeClip struct {
	rect        image.Rectangle
	horizontal  bool
	lead, trail float32
}

// apply clips the root layers to f's rectangle and fades them at its ends
// as f fades what is painted there: the same smoothstep from the same
// edges. False, changing nothing, where a layer's clip cuts into a band
// short of its edge, where the compositor's fade would start from the cut
// and not where the painted fade does.
func (f *fadeClip) apply(layers []host.MotionLayer) bool {
	type fit struct {
		clip image.Rectangle
		fade host.MotionInsets
	}
	fits := make([]fit, len(layers))
	for i, l := range layers {
		if l.Parent != 0 {
			continue
		}
		clip := f.rect
		if !l.Clip.Empty() {
			clip = l.Clip.Intersect(f.rect)
		}
		if clip.Empty() {
			return false
		}
		start, end := f.rect.Min.Y, f.rect.Max.Y
		from, to := clip.Min.Y, clip.Max.Y
		if f.horizontal {
			start, end, from, to = f.rect.Min.X, f.rect.Max.X, clip.Min.X, clip.Max.X
		}
		lead, ok := band(from-start, f.lead)
		if !ok {
			return false
		}
		trail, ok := band(end-to, f.trail)
		if !ok {
			return false
		}
		fits[i].clip = clip
		if f.horizontal {
			fits[i].fade = host.MotionInsets{Left: lead, Right: trail}
		} else {
			fits[i].fade = host.MotionInsets{Top: lead, Bottom: trail}
		}
	}
	for i := range layers {
		if layers[i].Parent == 0 {
			layers[i].Clip, layers[i].ClipFade = fits[i].clip, fits[i].fade
		}
	}
	return true
}

// canApply reports whether f can apply its fade clip to a root layer clipped
// to clip (empty for unclipped), without allocating layers.
func (f *fadeClip) canApply(clip image.Rectangle) bool {
	rc := f.rect
	if !clip.Empty() {
		rc = clip.Intersect(f.rect)
	}
	if rc.Empty() {
		return false
	}
	start, end := f.rect.Min.Y, f.rect.Max.Y
	from, to := rc.Min.Y, rc.Max.Y
	if f.horizontal {
		start, end, from, to = f.rect.Min.X, f.rect.Max.X, rc.Min.X, rc.Max.X
	}
	if _, ok := band(from-start, f.lead); !ok {
		return false
	}
	if _, ok := band(end-to, f.trail); !ok {
		return false
	}
	return true
}

// band is the fade a clip cut in from its edge takes at that edge: the
// whole of length cut by nothing, none cut past it, and refused cut short
// of it.
func band(cut int, length float32) (float32, bool) {
	switch {
	case cut <= 0:
		return length, true
	case float32(cut) >= length:
		return 0, true
	}
	return 0, false
}

func offloadIndex(groups []offloadGroup, id uint64) int {
	for i := range groups {
		if groups[i].id == id {
			return i
		}
	}
	return -1
}

// BlinkLayer is a layer of c over the whole Rect an Offload is given, shown
// for every and hidden for every by turns from begin, as many times as fit
// in d, then held shown: a caret's blink, which rests lit once the user
// has left it alone.
func BlinkLayer(id uint64, c color.Color, begin time.Time, every, d time.Duration) MotionLayer {
	cycle := 2 * every
	return MotionLayer{
		ID:      id,
		Content: MotionContent{Kind: MotionRect, Color: color.NRGBAModel.Convert(c).(color.NRGBA)},
		Tracks: []MotionTrack{{
			Property: MotionOpacity,
			Values:   []float32{1, 0, 1},
			Times:    []float32{0, 0.5, 1},
			Eases:    []MotionEase{{Kind: MotionStep}, {Kind: MotionStep}},
			Duration: cycle,
			Repeat:   math.Ceil(float64(d) / float64(cycle)),
			Hold:     true,
			Begin:    begin,
		}},
	}
}
