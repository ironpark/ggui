package widget

import (
	"bytes"
	"hash/maphash"
	"image"
	"math"
	"slices"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/svgx"
)

// An animated SVG that plays as authored is handed to the OS compositor
// where the window can: svgx splits the picture into groups that move,
// turn, scale and fade and the content between them, each content layer
// is drawn once, and each group's motion over its loop is sampled into
// keyframes the compositor runs, so the window draws nothing while it
// plays. What cannot be carried so, and an SVG the user drives, plays by
// frames as before.

// svgSampleRate is how often a group's motion is sampled over its loop:
// keyframes as close as a display's frames, between which the compositor
// moves it in a straight line.
const svgSampleRate = 60

// svgMaxSamples bounds the samples of one loop, so a long loop is sampled
// more sparsely rather than without end.
const svgMaxSamples = 1200

// svgOffload is an SVG handed to the compositor, or found not to be.
type svgOffload struct {
	key     svgOffloadKey
	spec    ggui.OffloadSpec
	begin   time.Time     // when the layers' loops start, at document time t0
	t0      time.Duration // the document time the layers were built at
	end     time.Time     // when the last finite motion ends; zero if none does
	seekSeq uint64        // playhead seekSeq this offload was anchored/built for
	active  bool          // whether the compositor currently has these layers
	// failed is set when the SVG at key cannot be offloaded; until retry,
	// when a loop not yet reached may start, it is not tried again.
	failed bool
	retry  time.Time
}

// canReanchor reports whether o's built loops can be resumed at document time
// t without re-sampling or re-rasterizing: pure looping (no pending finite
// ends) and at or after the document time o was built from.
func (o *svgOffload) canReanchor(t time.Duration) bool {
	return o != nil && !o.failed && o.end.IsZero() && t >= o.t0
}

// reanchor shifts o's loop tracks so document time t lands at wall time now,
// cloning each layer's small track slice so previously presented layers remain
// immutable.
func (o *svgOffload) reanchor(t time.Duration, now time.Time) {
	begin := now.Add(-(t - o.t0))
	o.begin = begin
	for i := range o.spec.Layers {
		l := &o.spec.Layers[i]
		if len(l.Tracks) == 0 {
			continue
		}
		tracks := slices.Clone(l.Tracks)
		for j := range tracks {
			if tracks[j].Duration > 0 {
				tracks[j].Begin = begin
			}
		}
		l.Tracks = tracks
	}
}

// svgOffloadKey is what the layers depend on: they are built again when
// any of it changes.
type svgOffloadKey struct {
	doc       *svgx.Document
	w, h      int
	at        image.Point // the picture's corner in the Rect's pixels
	scale     float64
	color     uint32
	overrides uint64
	flip      bool // whether the compositor shows flip books
}

// offloadable reports whether the SVG plays as authored, which layers can
// carry: playing at its own pace, once through or round its own loop,
// with nothing driving its time and nothing pausing it.
func (w *SVGWidget) offloadable(ph *svgPlayhead, tl svgx.Timeline) bool {
	switch {
	case !ph.playing, ph.dir < 0, w.reduced, w.speed != 1, w.loop != 0, w.alternate:
		return false
	case tl.Span <= 0 && !tl.Infinite:
		return false
	case w.drive != svgDriveNone && (w.ctrl == nil || !w.ctrl.releasedBound):
		return false
	case w.isDecorative(tl) && w.env.DecorativePausedOr(ggui.DecorativePaused()):
		return false
	}
	return w.testTimeline == nil
}

// playOffloaded hands the SVG playing at r to the compositor and reports
// true when it took it: the playhead then follows the wall clock, and
// nothing is painted or paced. Otherwise the playhead is left to frames,
// from where the compositor had it.
func (w *SVGWidget) playOffloaded(dst *ggui.Canvas, r ggui.Rect, ph *svgPlayhead, tl svgx.Timeline, frame svgFrame, now time.Time) bool {
	off := w.slot.offload
	// Overrides that change from paint to paint, as a gaze following the
	// pointer, play by frames: the layers would be built anew at each.
	settled := w.slot.nodesRev == w.slot.lastRev
	w.slot.lastRev = w.slot.nodesRev
	if !settled || !w.offloadable(ph, tl) || dst.Image == nil || !dst.SupportsOffload() {
		w.leaveOffload(ph, now)
		return false
	}
	key, ok := w.offloadKey(dst, r, frame)
	if !ok {
		w.leaveOffload(ph, now)
		return false
	}
	if off != nil && off.key != key {
		w.leaveOffload(ph, now)
		w.slot.offload = nil
		off = nil
	}
	if off != nil && off.failed && off.seekSeq == ph.seekSeq && (off.retry.IsZero() || now.Before(off.retry)) {
		return false
	}
	if off != nil && !off.failed && off.active && off.seekSeq != ph.seekSeq {
		// Seek/Stop/Play-restart moved ph.pos while offloaded: drop active
		// without overwriting ph.pos so the branch below reanchors or rebuilds.
		off.active = false
	}
	if w.slot.offloadID == 0 {
		w.slot.offloadID = ggui.NextNativeLoopID()
	}
	if !dst.CanOffload(r, w.slot.offloadID) {
		w.leaveOffload(ph, now)
		return false
	}
	if off == nil || off.failed {
		// Bring the playhead to now, as a frame would, without asking
		// for the next.
		if !ph.anchor.IsZero() && now.After(ph.anchor) {
			if ph.advance(now.Sub(ph.anchor), tl, w.loop, w.alternate) {
				ph.markDone()
			}
		}
		ph.anchor = time.Time{}
		if !ph.playing {
			return false
		}
		curT := ph.evalTime(tl)
		if !tl.Infinite && tl.Span > 0 && curT >= tl.Span {
			w.slot.offload = nil
			ph.pos = tl.Span
			ph.playing = false
			ph.markDone()
			return false
		}
		off = w.buildOffload(w.slot.offloadID, key, curT, frame, now, key.flip)
		off.seekSeq = ph.seekSeq
		w.slot.offload = off
		if off.failed {
			return false
		}
	} else if !off.active {
		if !ph.anchor.IsZero() && now.After(ph.anchor) {
			if ph.advance(now.Sub(ph.anchor), tl, w.loop, w.alternate) {
				ph.markDone()
			}
		}
		ph.anchor = time.Time{}
		if !ph.playing {
			return false
		}
		curT := ph.evalTime(tl)
		if !tl.Infinite && tl.Span > 0 && curT >= tl.Span {
			w.slot.offload = nil
			ph.pos = tl.Span
			ph.playing = false
			ph.markDone()
			return false
		}
		if off.canReanchor(curT) {
			off.reanchor(curT, now)
			off.seekSeq = ph.seekSeq
		} else {
			off = w.buildOffload(w.slot.offloadID, key, curT, frame, now, key.flip)
			off.seekSeq = ph.seekSeq
			w.slot.offload = off
			if off.failed {
				return false
			}
		}
	}
	if !off.end.IsZero() && !now.Before(off.end) && !tl.Infinite {
		// Played through: finish before submitting to the compositor so the
		// resting frame paints once directly and OnDone fires on this frame.
		off.active = false
		w.slot.offload = nil
		ph.pos = tl.Span
		ph.playing = false
		ph.anchor = time.Time{}
		ph.markDone()
		return false
	}
	if !dst.Offload(r, off.spec) {
		w.leaveOffload(ph, now)
		return false
	}
	off.active = true
	// Where the frames would have it now.
	ph.pos = off.t0 + now.Sub(off.begin)
	ph.anchor = time.Time{}
	if !off.end.IsZero() && now.Before(off.end) && !tl.Infinite {
		ggui.WakeAt(off.end)
	}
	return true
}

// leaveOffload hands the playhead back to frames from where the
// compositor had it, if it had it, while keeping the built offload cached
// for reuse if eligibility returns for the same key.
func (w *SVGWidget) leaveOffload(ph *svgPlayhead, now time.Time) {
	off := w.slot.offload
	if off == nil || off.failed || !off.active {
		return
	}
	off.active = false
	if ph.playing && ph.anchor.IsZero() && off.seekSeq == ph.seekSeq {
		ph.pos = off.t0 + now.Sub(off.begin)
		ph.anchor = now
	}
}

func (w *SVGWidget) offloadKey(dst *ggui.Canvas, r ggui.Rect, frame svgFrame) (svgOffloadKey, bool) {
	nat := w.natural()
	if nat.W <= 0 || nat.H <= 0 {
		return svgOffloadKey{}, false
	}
	at := w.fit.Place(nat, r)
	if at != r && at.Intersect(r) != at {
		return svgOffloadKey{}, false // the picture overflows its Rect, which no layer clips to
	}
	scale := dst.Scale()
	pw, ph := svgPixelSize(at.Size, scale)
	if pw <= 0 || ph <= 0 {
		return svgOffloadKey{}, false
	}
	return svgOffloadKey{
		doc: w.doc, w: pw, h: ph, scale: scale,
		at:        image.Pt(int(math.Round((at.Origin.X-r.Origin.X)*scale)), int(math.Round((at.Origin.Y-r.Origin.Y)*scale))),
		color:     packRGBA8(frame.color),
		overrides: w.slot.nodesRev,
		flip:      dst.SupportsOffloadFrames(),
	}, true
}

// svgLayerPlan is a Motion's layer as the compositor gets it: the IDs it
// goes by, and for a group the parent IDs its children take.
type svgLayerPlan struct {
	outer, inner uint64 // a group turned and scaled unevenly is two layers
}

// buildOffload builds the compositor's layers for the SVG at key, from
// document time t, which wall time now is.
func (w *SVGWidget) buildOffload(id uint64, key svgOffloadKey, t time.Duration, frame svgFrame, now time.Time, flip bool) *svgOffload {
	w.slot.offloadBuilds++
	off := &svgOffload{key: key, t0: t, begin: now}
	fail := func(retry time.Time) *svgOffload {
		off.failed, off.retry = true, retry
		return off
	}
	vb := w.doc.ViewBox()
	kx, ky := float64(key.w)/vb.W, float64(key.h)/vb.H
	if math.Abs(kx-ky) > 1e-3*max(kx, ky) {
		return fail(time.Time{}) // stretched: a turn would skew
	}
	k := kx
	opts := svgx.DrawOptions{Time: t, CurrentColor: frame.color, Overrides: w.slot.overrides}
	m, err := w.doc.Motion(t, w.slot.overrides)
	if err != nil {
		return fail(time.Time{})
	}
	layers := m.Layers()
	plans := make([]svgLayerPlan, len(layers))
	root := ggui.NextNativeLoopID()
	off.spec = ggui.OffloadSpec{ID: id}
	out := []ggui.MotionLayer{{
		ID:    root,
		Frame: image.Rect(key.at.X, key.at.Y, key.at.X+key.w, key.at.Y+key.h),
	}}
	samples := svgSampler{m: m, opts: opts}
	budget := svgMaxBookBytes
	for i, l := range layers {
		parent := root
		if l.Parent >= 0 {
			parent = plans[l.Parent].inner
		}
		window, repeat := time.Duration(0), 1.0
		if l.Frames || l.Group.Valid() {
			tl := m.Timeline(i)
			switch {
			case tl.Infinite && (tl.Loop <= 0 || t < tl.LoopStart):
				// Not looping yet, or not in a loop short enough to
				// sample: frames until it is.
				if tl.Loop > 0 {
					return fail(now.Add(tl.LoopStart - t))
				}
				return fail(time.Time{})
			case tl.Infinite:
				window, repeat = tl.Loop, math.Inf(1)
			case tl.End > t:
				window = tl.End - t
				off.end = later(off.end, now.Add(window))
			}
		}
		if !l.Group.Valid() {
			if window > 0 && !flip {
				return fail(time.Time{}) // a flip book the compositor cannot show
			}
			cl, ok := w.contentLayer(m, i, l, parent, k, vb, opts, window, repeat, now, &budget)
			if !ok {
				return fail(time.Time{})
			}
			if cl.ID != 0 {
				out = append(out, cl)
			}
			continue
		}
		states, ok := samples.over(t, window)
		if !ok {
			return fail(time.Time{})
		}
		group, ok := groupLayers(states, i, parent, l.Parent < 0, k, vb, window, repeat, now)
		if !ok {
			return fail(time.Time{})
		}
		plans[i] = svgLayerPlan{outer: group[0].ID, inner: group[len(group)-1].ID}
		out = append(out, group...)
	}
	off.spec.Layers = out
	return off
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// contentLayer draws content layer i, in the pixels of the group it is in
// or of the picture: once into a sprite, or, changing over window, at
// each of its frames into a flip book played over it repeat times. A
// layer that draws nothing is a zero one, and false is a layer the
// compositor cannot have.
func (w *SVGWidget) contentLayer(m *svgx.Motion, i int, l svgx.MotionLayer, parent uint64, k float64, vb svgx.Rect, opts svgx.DrawOptions, window time.Duration, repeat float64, begin time.Time, budget *int) (ggui.MotionLayer, bool) {
	at := []time.Duration{opts.Time}
	n := 0 // the frames' steps over window
	if window > 0 {
		n = max(2, int(math.Ceil(window.Seconds()*w.flipRate())))
		last := n // a loop's last frame is its first again
		if math.IsInf(repeat, 1) {
			last = n - 1
		}
		at = make([]time.Duration, last+1)
		for j := range at {
			at[j] = opts.Time + time.Duration(float64(window)*float64(j)/float64(n))
		}
	}
	var b svgx.Rect
	drawn := false
	for _, t := range at {
		o := opts
		o.Time = t
		if bt, ok := m.Bounds(i, &o); ok {
			if !drawn {
				b, drawn = bt, true
			} else {
				b = unionRect(b, bt)
			}
		}
	}
	if !drawn {
		return ggui.MotionLayer{}, true
	}
	ox, oy := 0.0, 0.0
	if l.Parent < 0 {
		ox, oy = -vb.X*k, -vb.Y*k // the picture's pixels start at the viewBox's corner
	}
	frame := image.Rect(
		int(math.Floor(b.X*k+ox))-svgSpritePad, int(math.Floor(b.Y*k+oy))-svgSpritePad,
		int(math.Ceil((b.X+b.W)*k+ox))+svgSpritePad, int(math.Ceil((b.Y+b.H)*k+oy))+svgSpritePad,
	)
	if frame.Dx() <= 0 || frame.Dy() <= 0 || frame.Dx() > svgMaxSide || frame.Dy() > svgMaxSide {
		return ggui.MotionLayer{}, false
	}
	if n > 0 && !ggui.MotionFramesFit(frame.Dx(), frame.Dy(), len(at)) {
		return ggui.MotionLayer{}, false
	}
	mat := svgx.NewMatrix(k, 0, 0, k, ox-float64(frame.Min.X), oy-float64(frame.Min.Y))
	type pixelBucket struct {
		first int
		more  []int
	}
	var book []*image.RGBA
	shows := make([]int, len(at))
	seed := maphash.MakeSeed()
	seen := make(map[uint64]pixelBucket, len(at))
	inked := false
	var pic *image.RGBA
	for j, t := range at {
		if pic == nil {
			pic = image.NewRGBA(image.Rect(0, 0, frame.Dx(), frame.Dy()))
		} else {
			clear(pic.Pix)
		}
		o := opts
		o.Time = t
		if err := m.Draw(pic, i, mat, &o); err != nil {
			return ggui.MotionLayer{}, false
		}
		// Each picture once: a still stretch, or one come round again,
		// is the frame it was. Hash with maphash.Bytes and verify with
		// bytes.Equal to avoid copying pic.Pix into string keys.
		h := maphash.Bytes(seed, pic.Pix)
		idx, seenIt := -1, false
		if b, ok := seen[h]; ok {
			if bytes.Equal(book[b.first].Pix, pic.Pix) {
				idx, seenIt = b.first, true
			} else {
				for _, cand := range b.more {
					if bytes.Equal(book[cand].Pix, pic.Pix) {
						idx, seenIt = cand, true
						break
					}
				}
			}
		}
		if !seenIt {
			if *budget -= len(pic.Pix); *budget < 0 {
				return ggui.MotionLayer{}, false
			}
			idx = len(book)
			book = append(book, pic)
			if b, ok := seen[h]; ok {
				b.more = append(b.more, idx)
				seen[h] = b
			} else {
				seen[h] = pixelBucket{first: idx}
			}
			inked = inked || slices.ContainsFunc(pic.Pix, func(b uint8) bool { return b != 0 })
			pic = nil
		}
		shows[j] = idx
	}
	if !inked {
		return ggui.MotionLayer{}, true // draws nothing at any of them
	}
	id := ggui.NextNativeLoopID()
	out := ggui.MotionLayer{ID: id, Parent: parent, Frame: frame}
	if len(book) == 1 {
		out.Content = ggui.MotionContent{Kind: ggui.MotionSprite, SpriteID: id, SpriteVersion: 1, Sprite: book[0]}
		return out, true
	}
	out.Content = ggui.MotionContent{Kind: ggui.MotionFrames, SpriteID: id, SpriteVersion: 1, Frames: book}
	out.Tracks = []ggui.MotionTrack{frameTrack(shows, n, window, repeat, begin)}
	return out, true
}

// frameTrack shows book frame shows[j] from the jth of n steps of window to
// the next, the last held at the end: a key where the frame changes.
func frameTrack(shows []int, n int, window time.Duration, repeat float64, begin time.Time) ggui.MotionTrack {
	tr := ggui.MotionTrack{Property: ggui.MotionFrame, Duration: window, Repeat: repeat, Begin: begin, Hold: true}
	for j, at := range shows {
		if j == 0 || at != shows[j-1] {
			tr.Values = append(tr.Values, float32(at))
			tr.Times = append(tr.Times, float32(j)/float32(n))
		}
	}
	if tr.Times[len(tr.Times)-1] < 1 {
		tr.Values = append(tr.Values, float32(shows[len(shows)-1]))
		tr.Times = append(tr.Times, 1)
	}
	tr.Eases = make([]ggui.MotionEase, len(tr.Values)-1)
	for i := range tr.Eases {
		tr.Eases[i] = ggui.MotionEase{Kind: ggui.MotionStep}
	}
	return tr
}

// svgMaxBookBytes is the most pixels the flip books of one SVG keep,
// here and again in the compositor: more, and it plays by frames.
const svgMaxBookBytes = 24 << 20

// svgFlipRate is how many frames a second a flip book has, unless MaxFPS
// asks for fewer.
const svgFlipRate = 30

func (w *SVGWidget) flipRate() float64 {
	if w.maxFPS > 0 && w.maxFPS < svgFlipRate {
		return float64(w.maxFPS)
	}
	return svgFlipRate
}

func unionRect(a, b svgx.Rect) svgx.Rect {
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	x1, y1 := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return svgx.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// svgSpritePad is the pixels a sprite has around what Bounds counts, for
// strokes, counted by their centre lines, and antialiasing.
const svgSpritePad = 8

// svgSampler evaluates a Motion's groups at the moments of a loop, each
// loop once whichever groups share it.
type svgSampler struct {
	m     *svgx.Motion
	opts  svgx.DrawOptions
	cache map[[2]time.Duration][][]svgx.MotionState
}

// over returns the groups' states at the samples of window from t: the
// first at t, the last at t+window; one sample for an empty window.
func (s *svgSampler) over(t, window time.Duration) ([][]svgx.MotionState, bool) {
	key := [2]time.Duration{t, window}
	if got, ok := s.cache[key]; ok {
		return got, true
	}
	n := 0
	if window > 0 {
		n = min(svgMaxSamples, max(2, int(math.Ceil(window.Seconds()*svgSampleRate))))
	}
	states := make([][]svgx.MotionState, n+1)
	for j := range states {
		opts := s.opts
		if n > 0 {
			opts.Time = t + time.Duration(float64(window)*float64(j)/float64(n))
		}
		var err error
		if states[j], err = s.m.At(nil, &opts); err != nil {
			return nil, false
		}
	}
	if s.cache == nil {
		s.cache = map[[2]time.Duration][][]svgx.MotionState{}
	}
	s.cache[key] = states
	return states, true
}

// groupLayers turns group i's sampled states into its layer, or two when
// it is both turned and scaled unevenly: the outer turning and moving, the
// inner scaling, so neither order of the two is assumed. A group of the
// picture is moved from the viewBox's corner.
func groupLayers(states [][]svgx.MotionState, i int, parent uint64, top bool, k float64, vb svgx.Rect, window time.Duration, repeat float64, begin time.Time) ([]ggui.MotionLayer, bool) {
	n := len(states)
	tx, ty := make([]float64, n), make([]float64, n)
	rot, sx, sy, op := make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)
	uneven, turned := false, false
	for j, st := range states {
		s := st[i]
		x0, y0 := s.Transform.Apply(0, 0)
		ax, ay := s.Transform.Apply(1, 0)
		bx, by := s.Transform.Apply(0, 1)
		a, c := ax-x0, ay-y0 // the x axis's image
		b, d := bx-x0, by-y0 // the y axis's image
		scx := math.Hypot(a, c)
		if scx < 1e-9 {
			return nil, false
		}
		scy := (a*d - b*c) / scx
		if math.Abs(a*b+c*d) > 1e-3*scx*max(math.Abs(scy), 1e-9) {
			return nil, false // skewed
		}
		r := math.Atan2(c, a)
		if j > 0 { // the nearer way round from the last
			r = rot[j-1] + math.Remainder(r-rot[j-1], 2*math.Pi)
		}
		if top {
			x0, y0 = x0-vb.X, y0-vb.Y
		}
		tx[j], ty[j], rot[j], sx[j], sy[j], op[j] = x0*k, y0*k, r, scx, scy, s.Opacity
		uneven = uneven || math.Abs(scx-scy) > 1e-4*max(math.Abs(scx), math.Abs(scy))
		turned = turned || math.Abs(r) > 1e-6
	}
	track := func(p ggui.MotionProperty, v []float64, tol float64) ggui.MotionTrack {
		return svgTrack(p, v, tol, window, repeat, begin)
	}
	outer := ggui.MotionLayer{ID: ggui.NextNativeLoopID(), Parent: parent}
	outer.Tracks = append(outer.Tracks,
		track(ggui.MotionTranslateX, tx, svgTolPixels),
		track(ggui.MotionTranslateY, ty, svgTolPixels),
		track(ggui.MotionOpacity, op, svgTolOpacity))
	if turned {
		outer.Tracks = append(outer.Tracks, track(ggui.MotionRotate, rot, svgTolRadians))
	}
	if !uneven {
		outer.Tracks = append(outer.Tracks, track(ggui.MotionScale, sx, svgTolScale))
		return []ggui.MotionLayer{outer}, true
	}
	inner := ggui.MotionLayer{ID: ggui.NextNativeLoopID(), Parent: outer.ID}
	inner.Tracks = []ggui.MotionTrack{track(ggui.MotionScaleX, sx, svgTolScale), track(ggui.MotionScaleY, sy, svgTolScale)}
	if !turned {
		outer.Tracks = append(outer.Tracks, inner.Tracks...)
		return []ggui.MotionLayer{outer}, true
	}
	return []ggui.MotionLayer{outer, inner}, true
}

// How far a keyframe track may stray from the samples it was made from.
const (
	svgTolPixels  = 0.2
	svgTolRadians = 0.002
	svgTolScale   = 0.001
	svgTolOpacity = 0.003
)

// svgTrack makes a track of property p through samples v, evenly spaced
// over window, keeping the fewest of them that straight lines between
// stray no further than tol from the rest: a still property is one value.
func svgTrack(p ggui.MotionProperty, v []float64, tol float64, window time.Duration, repeat float64, begin time.Time) ggui.MotionTrack {
	keep := simplifySamples(v, tol)
	if len(keep) == 1 || window <= 0 {
		return ggui.MotionTrack{Property: p, Values: []float32{float32(v[0])}}
	}
	tr := ggui.MotionTrack{
		Property: p, Duration: window, Repeat: repeat, Begin: begin, Hold: true,
		Values: make([]float32, len(keep)), Times: make([]float32, len(keep)),
	}
	last := float64(len(v) - 1)
	for j, at := range keep {
		tr.Values[j] = float32(v[at])
		tr.Times[j] = float32(float64(at) / last)
	}
	return tr
}

// simplifySamples returns the indices of v to keep, the first and the last
// among them, such that between each kept pair every sample lies within
// tol of the straight line joining them; all of v the same within tol
// keeps only the first. Uses O(N) slope-envelope intersection.
func simplifySamples(v []float64, tol float64) []int {
	lo, hi := v[0], v[0]
	for _, x := range v {
		lo, hi = min(lo, x), max(hi, x)
	}
	if hi-lo <= tol {
		return []int{0}
	}
	keep := []int{0}
	from := 0
	for from < len(v)-1 {
		to := from + 1
		minSlope, maxSlope := math.Inf(-1), math.Inf(1)
		v0 := v[from]
		for next := from + 2; next < len(v); next++ {
			m := next - 1
			d := float64(m - from)
			minSlope = max(minSlope, (v[m]-tol-v0)/d)
			maxSlope = min(maxSlope, (v[m]+tol-v0)/d)
			if minSlope > maxSlope {
				break
			}
			s := (v[next] - v0) / float64(next-from)
			if s < minSlope || s > maxSlope {
				break
			}
			to = next
		}
		keep = append(keep, to)
		from = to
	}
	return keep
}
