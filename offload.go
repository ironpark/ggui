package ggui

import (
	"encoding/binary"
	"hash/maphash"
	"image"
	"image/color"
	"math"
	"slices"
	"time"
	"unsafe"

	"github.com/ggstaxx/ggfx/host"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/widgetseal"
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

// offloadSink is a surface's SetMotionLayers, optional resident-sprite query,
// and what of motion its compositor runs; zero for a surface whose compositor
// runs none.
type offloadSink struct {
	set       func([]host.MotionLayer, host.MotionCommit) bool
	hasSprite func(id, version uint64) bool
	caps      host.MotionCaps
}

// offloadGroup is what one Offload handed the compositor: its layers, the
// first the root of the rest, and all the window's pixels they reach as
// they move, which a frame painting there paints them again.
type offloadGroup struct {
	id         uint64
	reach      image.Rectangle
	layers     []host.MotionLayer
	onUploaded func() // pass-only callback; cleared before retaining in activeOffloads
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
	// OnUploaded, if non-nil, is called on the UI thread immediately after
	// this frame's offload layers are accepted by the compositor surface
	// (including when unchanged layers skip re-submission). Widgets using
	// SupportsResidentOffloadSprites use it to release CPU pixel buffers
	// right after GPU upload.
	OnUploaded func()
}

// SupportsOffloadFrames reports whether the compositor Offload hands
// motion to shows layers of MotionFrames: flip books, played by a track
// of MotionFrame. Ask it once SupportsOffload says yes.
func (c *Canvas) SupportsOffloadFrames() bool {
	return c != nil && c.fs().offloadCaps.Frames
}

// SupportsOffloadClipFade reports whether the compositor Offload hands
// motion to supports feathered clip edges (MotionLayer.ClipFade). Ask it
// once SupportsOffload says yes.
func (c *Canvas) SupportsOffloadClipFade() bool {
	return c != nil && c.fs().offloadCaps.ClipFade
}

// SupportsResidentOffloadSprites reports whether the compositor Offload hands
// motion to accepts keyed MotionSprite and MotionFrames layers without CPU
// pixels once resident on this surface, and answers residency via
// HasOffloadSprite. Ask it once SupportsOffload says yes.
func (c *Canvas) SupportsResidentOffloadSprites() bool {
	if c == nil {
		return false
	}
	f := c.fs()
	return f.offloadEnabled && f.offloadCaps.ResidentSprites && f.offloadHasSprite != nil
}

// HasOffloadSprite reports whether this canvas's compositor surface currently
// holds GPU-resident pixels for the keyed sprite or flip book (id, version).
// It returns false when id == 0, version == 0, the surface does not support
// resident offload sprites, or the window is recovering from a rejected
// resident reference.
func (c *Canvas) HasOffloadSprite(id, version uint64) bool {
	if c == nil || id == 0 || version == 0 {
		return false
	}
	f := c.fs()
	if !f.offloadEnabled || !f.offloadCaps.ResidentSprites || f.offloadHasSprite == nil || f.offloadForceUpload {
		return false
	}
	return f.offloadHasSprite(id, version)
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
	vis, at, clip, ownerScope, armed, result, proceed := c.offloadPrepare(r, spec.ID)
	if !proceed {
		return result
	}
	f := c.fs()
	w := f.nativeWindow
	var layers []host.MotionLayer
	passStart := -1
	if w != nil {
		if len(f.offloads) == 0 && len(w.passOffloadLayers) > 0 {
			w.resetPassOffloadLayers()
		}
		passStart = len(w.passOffloadLayers)
		w.passOffloadLayers = append(w.passOffloadLayers, spec.Layers...)
		layers = w.passOffloadLayers[passStart:len(w.passOffloadLayers):len(w.passOffloadLayers)]
	} else {
		layers = make([]host.MotionLayer, len(spec.Layers))
		copy(layers, spec.Layers)
	}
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
	if !c.offloadCommit(vis, spec.ID, ownerScope, armed, layers, clip, reach, spec.OnUploaded) {
		if w != nil && passStart >= 0 {
			clear(w.passOffloadLayers[passStart:])
			w.passOffloadLayers = w.passOffloadLayers[:passStart]
		}
		return false
	}
	return true
}

// offload is what NativeLoop and Offload share: it hands the layers build
// makes for r, at its pixels at and within the layout's clip, to the
// compositor, unless the motion is to be painted.
func (c *Canvas) offload(r Rect, id uint64, build func(at, clip image.Rectangle) ([]host.MotionLayer, image.Rectangle)) bool {
	vis, at, clip, ownerScope, armed, result, proceed := c.offloadPrepare(r, id)
	if !proceed {
		return result
	}
	layers, reach := build(at, clip)
	return c.offloadCommit(vis, id, ownerScope, armed, layers, clip, reach, nil)
}

func (c *Canvas) offloadPrepare(r Rect, id uint64) (vis Rect, at, clip image.Rectangle, ownerScope int, armed, result, proceed bool) {
	if !c.SupportsOffload() {
		return Rect{}, image.Rectangle{}, image.Rectangle{}, 0, false, false, false
	}
	f := c.fs()
	vis = c.offloadVisibleRect(r)
	if vis.Empty() {
		// Wholly clipped out: nothing to paint or wake.
		return Rect{}, image.Rectangle{}, image.Rectangle{}, 0, false, true, false
	}
	ownerScope = len(f.scopes)
	armed = ownerScope == 0
	if f.coveredLoops[id] {
		c.refuseOffload("covered")
		// Covered by an overlay on the last pass: watch whether anything painted
		// AFTER this widget still covers it, and return false so this widget
		// paints its GPU fallback underneath the overlay.
		f.addLoopWatch(loopWatch{id: id, rect: vis, ownerScope: ownerScope, armed: armed, accepted: false})
		return Rect{}, image.Rectangle{}, image.Rectangle{}, 0, false, false, false
	}
	at = c.physical(r)
	if at.Empty() {
		return Rect{}, image.Rectangle{}, image.Rectangle{}, 0, false, true, false
	}
	// The clip is the enclosing layout clip (NOT intersected with r and NOT
	// truncated by paintDamage's transient damage clip or FrameContained's
	// SubImage bounds) so a hop or a turned corner is not cut at r. Empty,
	// the compositor clips only to the surface.
	if layoutClip, hasClip := c.enclosingLayoutClip(); hasClip {
		if sz := f.logical; sz.W > 0 && sz.H > 0 {
			layoutClip = layoutClip.Intersect(Rect{Size: sz})
		}
		clip = c.physical(layoutClip)
		if clip.Empty() {
			return Rect{}, image.Rectangle{}, image.Rectangle{}, 0, false, true, false
		}
	}
	return vis, at, clip, ownerScope, armed, false, true
}

func (c *Canvas) offloadCommit(vis Rect, id uint64, ownerScope int, armed bool, layers []host.MotionLayer, clip, reach image.Rectangle, onUploaded func()) bool {
	if len(layers) == 0 {
		return false
	}
	f := c.fs()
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
	g := offloadGroup{id: id, reach: reach, layers: layers, onUploaded: onUploaded}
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
	var fitBuf [8]fit
	var fits []fit
	if len(layers) <= len(fitBuf) {
		fits = fitBuf[:len(layers)]
	} else {
		fits = make([]fit, len(layers))
	}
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

// InternalOffloadSubmitted reports whether a placement claimed id in this
// paint pass. Covered widgets register a watch even when they paint their
// fallback. Transferring their ID would also transfer coverage. Both lists
// span damage rects and reset together on a paint retry.
func (c *Canvas) InternalOffloadSubmitted(id uint64, _ widgetseal.Token) bool {
	if c == nil || id == 0 {
		return false
	}
	f := c.fs()
	return offloadIndex(f.offloads, id) >= 0 ||
		slices.ContainsFunc(f.loopWatches, func(w loopWatch) bool { return w.id == id })
}

func offloadIndex(groups []offloadGroup, id uint64) int {
	for i := range groups {
		if groups[i].id == id {
			return i
		}
	}
	return -1
}

// offloadFlushState keeps an independent deep snapshot of the motion layers
// last accepted by SetMotionLayers, together with the sink identity, surface
// size, capabilities, and commit mode, so unchanged frames can skip redundant
// SetMotionLayers submissions without aliasing caller-owned slices or pinning
// CPU pixel buffers for keyed sprites and flip books.
type offloadFlushState struct {
	valid     bool
	set       func([]host.MotionLayer, host.MotionCommit) bool // retained while valid so closure address cannot be reused by GC
	hasSprite func(id, version uint64) bool                    // retained while valid so closure address cannot be reused by GC
	caps      host.MotionCaps
	size      image.Point
	commit    host.MotionCommit

	layers []host.MotionLayer
	meta   []offloadLayerMeta
	tracks []host.MotionTrack
	values []float32
	times  []float32
	eases  []host.MotionEase
	frames []*image.RGBA // only populated for unkeyed/unversioned MotionFrames layers
}

type offloadLayerMeta struct {
	spriteRect   image.Rectangle
	spriteStride int
	frameCount   int
	hasDims      bool
	pixelHash    uint64 // content hash when SpriteID == 0 for MotionSprite or MotionFrames
}

func isKeyedMotionContent(c *host.MotionContent) bool {
	return (c.Kind == host.MotionSprite || c.Kind == host.MotionFrames) &&
		c.SpriteID != 0 && c.SpriteVersion != 0
}

func stripResidentPixels(layers []host.MotionLayer) {
	for i := range layers {
		c := &layers[i].Content
		if isKeyedMotionContent(c) {
			c.Sprite = nil
			c.Frames = nil
		}
	}
}

func hasPixelLessResidentLayer(layers []host.MotionLayer) bool {
	for i := range layers {
		c := &layers[i].Content
		if !isKeyedMotionContent(c) {
			continue
		}
		if (c.Kind == host.MotionSprite && c.Sprite == nil) ||
			(c.Kind == host.MotionFrames && len(c.Frames) == 0) {
			return true
		}
	}
	return false
}

var (
	offloadPixelHashSeed = maphash.MakeSeed()
	emptyFloat32Slice    = []float32{}
	emptyEasesSlice      = []host.MotionEase{}
)

// offloadSetKey returns the runtime funcval pointer identifying fn's closure
// instance. Because offloadFlushState retains the previous fn in s.set while
// valid, a distinct closure allocated for a recreated surface or replacement
// test hook cannot reuse the same address.
func offloadSetKey(fn func([]host.MotionLayer, host.MotionCommit) bool) uintptr {
	if fn == nil {
		return 0
	}
	return *(*uintptr)(unsafe.Pointer(&fn))
}

func offloadHasSpriteKey(fn func(id, version uint64) bool) uintptr {
	if fn == nil {
		return 0
	}
	return *(*uintptr)(unsafe.Pointer(&fn))
}

func (s *offloadFlushState) clearSlices() {
	clear(s.layers)
	s.layers = s.layers[:0]
	s.meta = s.meta[:0]
	clear(s.tracks)
	s.tracks = s.tracks[:0]
	s.values = s.values[:0]
	s.times = s.times[:0]
	s.eases = s.eases[:0]
	clear(s.frames)
	s.frames = s.frames[:0]
}

func (s *offloadFlushState) invalidate() {
	s.clearSlices()
	s.set = nil
	s.hasSprite = nil
	s.caps = host.MotionCaps{}
	s.size = image.Point{}
	s.commit = 0
	s.valid = false
}

func (s *offloadFlushState) matches(layers []host.MotionLayer, sink offloadSink, size image.Point, commit host.MotionCommit) bool {
	if !s.valid ||
		offloadSetKey(s.set) != offloadSetKey(sink.set) ||
		offloadHasSpriteKey(s.hasSprite) != offloadHasSpriteKey(sink.hasSprite) ||
		s.caps != sink.caps ||
		s.size != size ||
		s.commit != commit {
		return false
	}
	if len(layers) != len(s.layers) {
		return false
	}
	for i := range layers {
		if !motionLayerEqual(&layers[i], &s.layers[i], &s.meta[i], sink) {
			return false
		}
	}
	return true
}

func (s *offloadFlushState) save(layers []host.MotionLayer, sink offloadSink, size image.Point, commit host.MotionCommit) {
	s.clearSlices()

	totalTracks, totalValues, totalTimes, totalEases, totalFrames := 0, 0, 0, 0, 0
	for i := range layers {
		l := &layers[i]
		if !isKeyedMotionContent(&l.Content) {
			totalFrames += len(l.Content.Frames)
		}
		totalTracks += len(l.Tracks)
		for j := range l.Tracks {
			t := &l.Tracks[j]
			totalValues += len(t.Values)
			totalTimes += len(t.Times)
			totalEases += len(t.Eases)
		}
	}
	if cap(s.layers) < len(layers) {
		s.layers = make([]host.MotionLayer, 0, len(layers))
	}
	if cap(s.meta) < len(layers) {
		s.meta = make([]offloadLayerMeta, 0, len(layers))
	}
	if cap(s.tracks) < totalTracks {
		s.tracks = make([]host.MotionTrack, 0, totalTracks)
	}
	if cap(s.values) < totalValues {
		s.values = make([]float32, 0, totalValues)
	}
	if cap(s.times) < totalTimes {
		s.times = make([]float32, 0, totalTimes)
	}
	if cap(s.eases) < totalEases {
		s.eases = make([]host.MotionEase, 0, totalEases)
	}
	if cap(s.frames) < totalFrames {
		s.frames = make([]*image.RGBA, 0, totalFrames)
	}

	for i := range layers {
		l := layers[i]
		var m offloadLayerMeta
		if isKeyedMotionContent(&l.Content) {
			switch l.Content.Kind {
			case host.MotionSprite:
				if l.Content.Sprite != nil {
					m.spriteRect = l.Content.Sprite.Rect
					m.spriteStride = l.Content.Sprite.Stride
					m.hasDims = true
				}
			case host.MotionFrames:
				m.frameCount = len(l.Content.Frames)
				if len(l.Content.Frames) > 0 && l.Content.Frames[0] != nil {
					m.spriteRect = l.Content.Frames[0].Rect
					m.spriteStride = l.Content.Frames[0].Stride
					m.hasDims = true
				}
			}
			// Never pin CPU pixel buffers for keyed sprites or flip books.
			l.Content.Sprite = nil
			l.Content.Frames = nil
		} else {
			if l.Content.Kind == host.MotionSprite && l.Content.Sprite != nil {
				m.spriteRect = l.Content.Sprite.Rect
				m.spriteStride = l.Content.Sprite.Stride
				if l.Content.SpriteID == 0 {
					m.pixelHash = spritePixelHash(l.Content.Sprite)
				}
			} else if l.Content.Kind == host.MotionFrames && l.Content.SpriteID == 0 && len(l.Content.Frames) > 0 {
				m.pixelHash = framesPixelHash(l.Content.Frames)
			}
			if len(l.Content.Frames) > 0 {
				start := len(s.frames)
				s.frames = append(s.frames, l.Content.Frames...)
				l.Content.Frames = s.frames[start:len(s.frames):len(s.frames)]
			} else {
				l.Content.Frames = nil
			}
		}
		if len(l.Tracks) > 0 {
			tStart := len(s.tracks)
			for j := range l.Tracks {
				t := l.Tracks[j]
				if len(t.Values) > 0 {
					vStart := len(s.values)
					s.values = append(s.values, t.Values...)
					t.Values = s.values[vStart:len(s.values):len(s.values)]
				} else {
					t.Values = nil
				}
				if len(t.Times) > 0 {
					tmStart := len(s.times)
					s.times = append(s.times, t.Times...)
					t.Times = s.times[tmStart:len(s.times):len(s.times)]
				} else if t.Times != nil {
					t.Times = emptyFloat32Slice
				}
				if len(t.Eases) > 0 {
					eStart := len(s.eases)
					s.eases = append(s.eases, t.Eases...)
					t.Eases = s.eases[eStart:len(s.eases):len(s.eases)]
				} else if t.Eases != nil {
					t.Eases = emptyEasesSlice
				}
				s.tracks = append(s.tracks, t)
			}
			l.Tracks = s.tracks[tStart:len(s.tracks):len(s.tracks)]
		} else {
			l.Tracks = nil
		}
		s.layers = append(s.layers, l)
		s.meta = append(s.meta, m)
	}

	s.set = sink.set
	s.hasSprite = sink.hasSprite
	s.caps = sink.caps
	s.size = size
	s.commit = commit
	s.valid = true
}

func motionLayerEqual(a, b *host.MotionLayer, meta *offloadLayerMeta, sink offloadSink) bool {
	if a.ID != b.ID ||
		a.Parent != b.Parent ||
		a.Frame != b.Frame ||
		a.Clip != b.Clip ||
		a.ClipRadius != b.ClipRadius ||
		a.ClipFade != b.ClipFade ||
		a.Scale != b.Scale ||
		a.AnchorX != b.AnchorX ||
		a.AnchorY != b.AnchorY {
		return false
	}
	if !motionContentEqual(&a.Content, &b.Content, meta, sink) {
		return false
	}
	if len(a.Tracks) != len(b.Tracks) {
		return false
	}
	for i := range a.Tracks {
		if !motionTrackEqual(&a.Tracks[i], &b.Tracks[i]) {
			return false
		}
	}
	return true
}

func motionContentEqual(a, b *host.MotionContent, meta *offloadLayerMeta, sink offloadSink) bool {
	if a.Kind != b.Kind ||
		a.Color != b.Color ||
		a.CornerRadius != b.CornerRadius ||
		a.SpriteID != b.SpriteID ||
		a.SpriteVersion != b.SpriteVersion {
		return false
	}
	if isKeyedMotionContent(a) {
		if sink.caps.ResidentSprites && sink.hasSprite != nil && !sink.hasSprite(a.SpriteID, a.SpriteVersion) {
			return false
		}
		switch a.Kind {
		case host.MotionSprite:
			if a.Sprite == nil {
				return sink.caps.ResidentSprites || !meta.hasDims
			}
			if meta.hasDims && (a.Sprite.Rect != meta.spriteRect || a.Sprite.Stride != meta.spriteStride) {
				return false
			}
		case host.MotionFrames:
			if len(a.Frames) == 0 {
				return sink.caps.ResidentSprites || meta.frameCount == 0
			}
			if meta.frameCount > 0 && len(a.Frames) != meta.frameCount {
				return false
			}
			if meta.hasDims && a.Frames[0] != nil && (a.Frames[0].Rect != meta.spriteRect || a.Frames[0].Stride != meta.spriteStride) {
				return false
			}
		}
		return true
	}
	if a.Sprite != b.Sprite {
		return false
	}
	if a.Kind == host.MotionSprite && a.Sprite != nil {
		if a.Sprite.Rect != meta.spriteRect || a.Sprite.Stride != meta.spriteStride {
			return false
		}
		if a.SpriteID == 0 && spritePixelHash(a.Sprite) != meta.pixelHash {
			return false
		}
	}
	if len(a.Frames) != len(b.Frames) || !slices.Equal(a.Frames, b.Frames) {
		return false
	}
	if a.Kind == host.MotionFrames && a.SpriteID == 0 && len(a.Frames) > 0 {
		if framesPixelHash(a.Frames) != meta.pixelHash {
			return false
		}
	}
	return true
}

func motionTrackEqual(a, b *host.MotionTrack) bool {
	if a.Property != b.Property ||
		a.Duration != b.Duration ||
		a.Repeat != b.Repeat ||
		a.Alternate != b.Alternate ||
		a.Hold != b.Hold ||
		a.KeepsPhase() != b.KeepsPhase() ||
		a.Begin.IsZero() != b.Begin.IsZero() ||
		!a.Begin.Equal(b.Begin) {
		return false
	}
	if len(a.Values) != len(b.Values) || !slices.Equal(a.Values, b.Values) {
		return false
	}
	if (a.Times == nil) != (b.Times == nil) || len(a.Times) != len(b.Times) || !slices.Equal(a.Times, b.Times) {
		return false
	}
	if (a.Eases == nil) != (b.Eases == nil) || len(a.Eases) != len(b.Eases) || !slices.Equal(a.Eases, b.Eases) {
		return false
	}
	return true
}

func spritePixelHash(sp *image.RGBA) uint64 {
	var h maphash.Hash
	h.SetSeed(offloadPixelHashSeed)
	if sp == nil {
		h.WriteByte(0)
		return h.Sum64()
	}
	b := sp.Bounds()
	if b.Empty() || sp.Stride < 4*b.Dx() {
		h.WriteByte(1)
		return h.Sum64()
	}
	first := sp.PixOffset(b.Min.X, b.Min.Y)
	if first < 0 || len(sp.Pix)-first < (b.Dy()-1)*sp.Stride+4*b.Dx() {
		h.WriteByte(2)
		return h.Sum64()
	}
	h.WriteByte(3)
	var dim [8]byte
	binary.LittleEndian.PutUint32(dim[0:4], uint32(b.Dx()))
	binary.LittleEndian.PutUint32(dim[4:8], uint32(b.Dy()))
	h.Write(dim[:])
	rowLen := 4 * b.Dx()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		i := sp.PixOffset(b.Min.X, y)
		h.Write(sp.Pix[i : i+rowLen])
	}
	return h.Sum64()
}

func framesPixelHash(frames []*image.RGBA) uint64 {
	var h maphash.Hash
	h.SetSeed(offloadPixelHashSeed)
	var buf [8]byte
	binary.LittleEndian.PutUint32(buf[0:4], uint32(len(frames)))
	h.Write(buf[0:4])
	for _, sp := range frames {
		if sp == nil {
			h.WriteByte(0)
			continue
		}
		b := sp.Bounds()
		if b.Empty() || sp.Stride < 4*b.Dx() {
			h.WriteByte(1)
			continue
		}
		first := sp.PixOffset(b.Min.X, b.Min.Y)
		if first < 0 || len(sp.Pix)-first < (b.Dy()-1)*sp.Stride+4*b.Dx() {
			h.WriteByte(2)
			continue
		}
		h.WriteByte(3)
		binary.LittleEndian.PutUint32(buf[0:4], uint32(b.Dx()))
		binary.LittleEndian.PutUint32(buf[4:8], uint32(b.Dy()))
		h.Write(buf[0:8])
		rowLen := 4 * b.Dx()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			i := sp.PixOffset(b.Min.X, y)
			h.Write(sp.Pix[i : i+rowLen])
		}
	}
	return h.Sum64()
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
