package ggui

import (
	"math"
	"slices"

	"github.com/ironpark/ggui/bvh"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/property"
)

// paintDep records a Paint-channel dependency read while painting within bounds.
// pure is true for explicit Paint-channel reads (Paint.Get / RecordPaintRead)
// that affect pixels alone, and false for implicit Paint-pass reads captured
// automatically during paintTree (which may also affect semantics or overlays).
type paintDep struct {
	bounds        Rect
	src           reactive.LayoutSource
	version       uint64
	pure          bool
	pendingForget bool
}

type rectKey [4]uint64

func floatBitsKey(f float64) uint64 {
	if f == 0 {
		return 0
	}
	return math.Float64bits(f)
}

func rectBitsKey(r Rect) rectKey {
	return rectKey{
		floatBitsKey(r.Origin.X),
		floatBitsKey(r.Origin.Y),
		floatBitsKey(r.Size.W),
		floatBitsKey(r.Size.H),
	}
}

type paintDepKey struct {
	src    reactive.LayoutSource
	bounds rectKey
}

type paintDepUpdate struct {
	idx int
	ver uint64
}

// RecordPaintRead records that painting within bounds (in window logical
// coordinates) read src on the Paint channel. Changes to src alone trigger a
// partial repaint of bounds without running Layout.
func RecordPaintRead(bounds Rect, src reactive.LayoutSource) {
	if src == nil {
		return
	}
	recordPaintReadVersion(bounds, src, src.LayoutVersion())
}

func recordPaintReadVersion(bounds Rect, src reactive.LayoutSource, version uint64) {
	l := runningLoop()
	if l == nil || src == nil || l.strictRunning {
		return
	}
	l.recordPaintDep(bounds, src, version, true)
}

func (l *frameLoop) recordImplicitPaintDep(src reactive.LayoutSource, version uint64) {
	if l.strictRunning || l.paintRecordFS == nil {
		return
	}
	var bounds Rect
	// A frame painted in part adds to what the last whole one read, and
	// keeps each source once, wherever a widget that moves reads it.
	if scopes := l.paintRecordFS.scopes; len(scopes) > 0 && !l.paintRecordFS.partial {
		bounds = scopes[len(scopes)-1].rect
	}
	l.recordPaintDep(bounds, src, version, false)
}

// recordPaint runs paint, a pass over f, noting what it reads outside the
// Paint channel. That is all of a pass, overlays included, whole or in part:
// a widget may read a source only once the pointer is over it. A write to
// one missed would pass for one that nothing shows.
func (l *frameLoop) beginRecordPaint(f *frameState) reactive.MeasureGuard {
	l.paintRecordFS = f
	if l.paintRecordFn == nil {
		l.paintRecordFn = l.recordImplicitPaintDep
	}
	return reactive.BeginMeasure(l.paintRecordFn, false)
}

func (l *frameLoop) endRecordPaint(g reactive.MeasureGuard) {
	g.End()
	l.paintRecordFS = nil
}

func (l *frameLoop) updateExistingPaintDep(i int, version uint64, pure bool) {
	dep := &l.paintDeps[i]
	dep.version = version
	dep.pendingForget = false
	if !pure && dep.pure {
		dep.pure = false
		if l.paintDepBVHValid && l.paintDepBVH.Len() == len(l.paintDeps) {
			l.paintDepBVH.Update(i, bvh.EmptyBox(), 0)
		} else {
			l.paintDepBVHValid = false
		}
	}
}

func (l *frameLoop) recordPaintDep(bounds Rect, src reactive.LayoutSource, version uint64, pure bool) {
	if l == nil || src == nil || l.strictRunning {
		return
	}
	if bounds.Empty() {
		bounds = Rect{}
	}
	l.paintDepUpdatesValid = false
	if _, ok := src.(reactive.AnyReader); !ok {
		l.hasCustomPaintDep = true
	}
	if len(l.paintDepIdx) > 0 && len(l.paintDepIdx) == len(l.paintDeps) {
		k := paintDepKey{src: src, bounds: rectBitsKey(bounds)}
		if i, ok := l.paintDepIdx[k]; ok {
			l.updateExistingPaintDep(i, version, pure)
			return
		}
		l.paintDepBVHValid = false
		l.paintDepIdx[k] = len(l.paintDeps)
		l.paintDeps = append(l.paintDeps, paintDep{bounds: bounds, src: src, version: version, pure: pure})
		return
	}
	if len(l.paintDeps) > mostScannedReads {
		if l.paintDepIdx == nil {
			l.paintDepIdx = make(map[paintDepKey]int, len(l.paintDeps)+1)
		} else {
			clear(l.paintDepIdx)
		}
		for i, dep := range l.paintDeps {
			l.paintDepIdx[paintDepKey{src: dep.src, bounds: rectBitsKey(dep.bounds)}] = i
		}
		k := paintDepKey{src: src, bounds: rectBitsKey(bounds)}
		if i, ok := l.paintDepIdx[k]; ok {
			l.updateExistingPaintDep(i, version, pure)
			return
		}
		l.paintDepBVHValid = false
		l.paintDepIdx[k] = len(l.paintDeps)
		l.paintDeps = append(l.paintDeps, paintDep{bounds: bounds, src: src, version: version, pure: pure})
		return
	}
	for i := len(l.paintDeps) - 1; i >= 0; i-- {
		if l.paintDeps[i].src == src && l.paintDeps[i].bounds == bounds {
			l.updateExistingPaintDep(i, version, pure)
			return
		}
	}
	l.paintDepBVHValid = false
	l.paintDeps = append(l.paintDeps, paintDep{bounds: bounds, src: src, version: version, pure: pure})
}

// commitPaintDepVersions advances recorded versions on all tracked Paint-channel
// dependencies after a partial paint path consumes them, so off-screen, skipped,
// or conditional paint branches never loop as permanently dirty.
func (l *frameLoop) commitPaintDepVersions() {
	if l.paintDepUpdatesValid {
		for _, u := range l.paintDepUpdates {
			l.paintDeps[u.idx].version = u.ver
		}
		l.paintDepUpdates = l.paintDepUpdates[:0]
		l.paintDepUpdatesValid = false
	} else {
		for i := range l.paintDeps {
			l.paintDeps[i].version = l.paintDeps[i].src.LayoutVersion()
		}
	}
	l.laidStateGen = reactive.StateGen()
	l.laidPropGen = property.ChangeGen()
	l.laidStateGenValid = true
}

const paintDepBVHThreshold = 32

func (l *frameLoop) dropPaintDepAt(i int, hasIdx bool) {
	dep := l.paintDeps[i]
	last := len(l.paintDeps) - 1
	if hasIdx {
		delete(l.paintDepIdx, paintDepKey{src: dep.src, bounds: rectBitsKey(dep.bounds)})
	}
	if i != last {
		moved := l.paintDeps[last]
		l.paintDeps[i] = moved
		if hasIdx {
			l.paintDepIdx[paintDepKey{src: moved.src, bounds: rectBitsKey(moved.bounds)}] = i
		}
	}
	l.paintDeps[last] = paintDep{}
	l.paintDeps = l.paintDeps[:last]
}

func (l *frameLoop) collapseOffWindowAt(i int, hasIdx bool) (dropped bool) {
	dep := &l.paintDeps[i]
	emptyKey := paintDepKey{src: dep.src}
	exists := false
	if hasIdx {
		_, exists = l.paintDepIdx[emptyKey]
	} else {
		for j := range l.paintDeps {
			if j != i && l.paintDeps[j].src == dep.src && l.paintDeps[j].bounds == (Rect{}) {
				exists = true
				break
			}
		}
	}
	if exists {
		l.dropPaintDepAt(i, hasIdx)
		return true
	}
	if hasIdx {
		delete(l.paintDepIdx, paintDepKey{src: dep.src, bounds: rectBitsKey(dep.bounds)})
		l.paintDepIdx[emptyKey] = i
	}
	dep.bounds = Rect{}
	return false
}

func (l *frameLoop) collapseOffWindowPaintDeps(window Rect, start int) bool {
	hasIdx := len(l.paintDepIdx) > 0 && len(l.paintDepIdx) == len(l.paintDeps)
	changed := false
	for i := start; i < len(l.paintDeps); {
		dep := &l.paintDeps[i]
		if dep.pure && !dep.bounds.Empty() && dep.bounds.Intersect(window).Empty() {
			changed = true
			if l.collapseOffWindowAt(i, hasIdx) {
				continue
			}
		}
		i++
	}
	if changed {
		l.paintDepUpdatesValid = false
		l.paintDepBVHValid = false
	}
	return changed
}

func (l *frameLoop) buildPaintDepBVH(window Rect) bool {
	n := len(l.paintDeps)
	if n < paintDepBVHThreshold {
		l.paintDepBVHValid = false
		return false
	}
	boxes := l.paintDepBVH.Prepare(n)
	for i := range n {
		dep := &l.paintDeps[i]
		if !dep.pure || dep.bounds.Empty() {
			boxes[i] = bvh.EmptyBox()
			continue
		}
		shows := dep.bounds.Intersect(window)
		if shows.Empty() {
			boxes[i] = bvh.EmptyBox()
			continue
		}
		boxes[i] = bvh.Box{
			MinX: shows.Origin.X,
			MinY: shows.Origin.Y,
			MaxX: shows.Origin.X + shows.Size.W,
			MaxY: shows.Origin.Y + shows.Size.H,
		}
	}
	l.paintDepBVH.Finish()
	l.paintDepBVHWindow = window
	l.paintDepBVHValid = true
	l.paintDepBVHBuilds++
	return true
}

func (l *frameLoop) ensurePaintDepBVH(window Rect) bool {
	n := len(l.paintDeps)
	if n < paintDepBVHThreshold {
		return false
	}
	if l.paintDepBVHValid && l.paintDepBVH.Len() == n && l.paintDepBVHWindow == window {
		return true
	}
	l.paintDepBVHValid = false
	boxes := l.paintDepBVH.Prepare(n)
	for i := range n {
		dep := &l.paintDeps[i]
		if !dep.pure || dep.bounds.Empty() {
			boxes[i] = bvh.EmptyBox()
			continue
		}
		shows := dep.bounds.Intersect(window)
		if shows.Empty() {
			if len(l.paintDepPending) > 0 {
				return false
			}
			l.collapseOffWindowPaintDeps(window, i)
			return l.buildPaintDepBVH(window)
		}
		boxes[i] = bvh.Box{
			MinX: shows.Origin.X,
			MinY: shows.Origin.Y,
			MaxX: shows.Origin.X + shows.Size.W,
			MaxY: shows.Origin.Y + shows.Size.H,
		}
	}
	l.paintDepBVH.Finish()
	l.paintDepBVHWindow = window
	l.paintDepBVHValid = true
	l.paintDepBVHBuilds++
	return true
}

// markForgottenPaintDeps marks Paint-channel reads whose visible portion inside
// window is held by regions as pending drop. A subsequent recordPaintDep for
// the same (src, bounds) key clears the mark without invalidating paintDepBVH;
// sweepForgottenPaintDeps drops only entries that were not re-recorded, while
// cancelForgetPaintDeps clears marks if a partial paint aborts.
// Off-window pure paint reads are collapsed to empty bounds (deduplicated per
// source) rather than evicted, so later writes to them remain paint-only
// without dirtying any region or accumulating per animated step.
func (l *frameLoop) markForgottenPaintDeps(regions []Rect, window Rect) {
	if len(l.paintDeps) == 0 {
		return
	}
	if l.ensurePaintDepBVH(window) {
		for _, r := range regions {
			if r.Empty() {
				continue
			}
			q := bvh.Box{
				MinX: r.Origin.X,
				MinY: r.Origin.Y,
				MaxX: r.Origin.X + r.Size.W,
				MaxY: r.Origin.Y + r.Size.H,
			}
			l.paintDepBVH.QueryBox(q, 0, func(i int) bool {
				dep := &l.paintDeps[i]
				if dep.pendingForget || !dep.pure || dep.bounds.Empty() {
					return true
				}
				shows := dep.bounds.Intersect(window)
				if !shows.Empty() && heldBy(regions, shows) {
					dep.pendingForget = true
					l.paintDepPending = append(l.paintDepPending, i)
				}
				return true
			})
		}
		return
	}
	hasIdx := len(l.paintDepIdx) > 0 && len(l.paintDepIdx) == len(l.paintDeps)
	collapseAllowed := len(l.paintDepPending) == 0
	collapsed := false
	for i := 0; i < len(l.paintDeps); {
		dep := &l.paintDeps[i]
		if dep.pure && !dep.bounds.Empty() {
			shows := dep.bounds.Intersect(window)
			if shows.Empty() {
				if collapseAllowed {
					collapsed = true
					if l.collapseOffWindowAt(i, hasIdx) {
						continue
					}
				}
				i++
				continue
			}
			if !dep.pendingForget && heldBy(regions, shows) {
				dep.pendingForget = true
				l.paintDepPending = append(l.paintDepPending, i)
			}
		}
		i++
	}
	if collapsed {
		l.paintDepUpdatesValid = false
		l.paintDepBVHValid = false
	}
}

// sweepForgottenPaintDeps removes entries marked by markForgottenPaintDeps that
// were not re-recorded during the partial paint pass. When every marked entry
// was re-recorded at the same bounds, paintDeps and paintDepBVH remain intact.
func (l *frameLoop) sweepForgottenPaintDeps() {
	if len(l.paintDepPending) == 0 {
		return
	}
	nDeps := len(l.paintDeps)
	drop := l.paintDepPending[:0]
	for _, idx := range l.paintDepPending {
		if idx < nDeps && l.paintDeps[idx].pendingForget {
			l.paintDeps[idx].pendingForget = false
			drop = append(drop, idx)
		}
	}
	l.paintDepPending = drop[:0]
	if len(drop) == 0 {
		return
	}
	if len(drop) > 1 {
		slices.Sort(drop)
	}
	hasIdx := len(l.paintDepIdx) > 0 && len(l.paintDepIdx) == len(l.paintDeps)
	prev := -1
	for k := len(drop) - 1; k >= 0; k-- {
		idx := drop[k]
		if idx == prev {
			continue
		}
		prev = idx
		l.dropPaintDepAt(idx, hasIdx)
	}
	l.paintDepUpdatesValid = false
	l.paintDepBVHValid = false
}

// cancelForgetPaintDeps clears any pending-drop marks without evicting entries,
// used when a partial paint aborts or panics before committing.
func (l *frameLoop) cancelForgetPaintDeps() {
	nDeps := len(l.paintDeps)
	for _, idx := range l.paintDepPending {
		if idx < nDeps {
			l.paintDeps[idx].pendingForget = false
		}
	}
	l.paintDepPending = l.paintDepPending[:0]
}

// forgetPaintDeps drops the Paint-channel reads whose visible portion inside
// window is held by regions immediately, collapsing off-window pure reads.
func (l *frameLoop) forgetPaintDeps(regions []Rect, window Rect) {
	l.markForgottenPaintDeps(regions, window)
	l.sweepForgottenPaintDeps()
}

// readsPiledUp reports whether frames painted in part have left many more
// reads than the last whole one made. forgetPaintDeps cannot tell that a read
// is made no more where the regions do not hold it: one a clip cuts, one
// larger than what its widget moves, or one with no size. A whole frame starts
// over from the reads there are, however many, so that it is not soon due again.
func (l *frameLoop) readsPiledUp() bool { return len(l.paintDeps) > 2*l.paintedDeps+64 }

// checkPaintDeps checks whether any Paint-channel dependency changed version
// since the last paint and accumulates damaged bounds into l.paintDamages.
// If any implicit (non-pure) Paint-pass dependency changed, it returns false so
// a full repaint updates both pixels and semantics/overlays cleanly.
func (l *frameLoop) checkPaintDeps() bool {
	var seen map[rectKey]struct{}
	l.paintDepUpdates = l.paintDepUpdates[:0]
	l.paintDepUpdatesValid = false
	var prevSrc reactive.LayoutSource
	var prevVer uint64
	var verCache map[reactive.LayoutSource]uint64
	if len(l.paintDeps) >= paintDepBVHThreshold {
		if l.paintSrcVerCache == nil {
			l.paintSrcVerCache = make(map[reactive.LayoutSource]uint64, 16)
		} else {
			clear(l.paintSrcVerCache)
		}
		verCache = l.paintSrcVerCache
		defer clear(verCache)
	}
	for i := range l.paintDeps {
		dep := &l.paintDeps[i]
		var ver uint64
		if dep.src == prevSrc {
			ver = prevVer
		} else if verCache != nil {
			if cached, ok := verCache[dep.src]; ok {
				ver = cached
			} else {
				ver = dep.src.LayoutVersion()
				verCache[dep.src] = ver
			}
			prevSrc, prevVer = dep.src, ver
		} else {
			ver = dep.src.LayoutVersion()
			prevSrc, prevVer = dep.src, ver
		}
		if ver != dep.version {
			if !dep.pure {
				if seen != nil {
					clear(seen)
				}
				l.paintDirty = false
				l.paintDamages = l.paintDamages[:0]
				l.paintDepUpdates = l.paintDepUpdates[:0]
				return false
			}
			l.paintDirty = true
			l.paintDepUpdates = append(l.paintDepUpdates, paintDepUpdate{idx: i, ver: ver})
			if dep.bounds.Empty() {
				continue
			}
			if seen != nil {
				bk := rectBitsKey(dep.bounds)
				if _, ok := seen[bk]; !ok {
					seen[bk] = struct{}{}
					l.paintDamages = append(l.paintDamages, dep.bounds)
				}
			} else if len(l.paintDamages) > mostScannedReads {
				if l.paintDamageSeen == nil {
					l.paintDamageSeen = make(map[rectKey]struct{}, len(l.paintDamages)+1)
				} else {
					clear(l.paintDamageSeen)
				}
				seen = l.paintDamageSeen
				for _, r := range l.paintDamages {
					seen[rectBitsKey(r)] = struct{}{}
				}
				bk := rectBitsKey(dep.bounds)
				if _, ok := seen[bk]; !ok {
					seen[bk] = struct{}{}
					l.paintDamages = append(l.paintDamages, dep.bounds)
				}
			} else if !slices.Contains(l.paintDamages, dep.bounds) {
				l.paintDamages = append(l.paintDamages, dep.bounds)
			}
		}
	}
	if seen != nil {
		clear(seen)
	}
	l.paintDepUpdatesValid = true
	return l.paintDirty
}

// paintOnlyChange reports whether the current layoutGen change comes purely
// from Paint-channel dependencies with zero Layout-channel or structural
// changes.
func (l *frameLoop) paintOnlyChange(logical Size) bool {
	if len(l.paintDeps) == 0 && !l.paintDirty {
		return false
	}
	stateGen := reactive.StateGen()
	propGen := property.ChangeGen()
	if !l.paintDirty && !l.hasCustomPaintDep && l.laidStateGenValid &&
		stateGen == l.laidStateGen && propGen == l.laidPropGen {
		return false
	}
	if l.overlays.active() || l.overlays.rev != l.laidOverlayRev || l.overlay != nil || l.inspector != nil {
		return false
	}
	scale := l.canvas.Scale()
	env := l.layoutEnv()
	fGen := fontGen()
	if logical != l.laidSize || scale != l.laidScale ||
		!l.rootCache.valid || l.rootCache.dirty ||
		l.rootCache.cons != Tight(logical) ||
		l.rootCache.rev != env.rev ||
		l.rootCache.fontGen != fGen ||
		l.rootCache.scale != scale {
		return false
	}
	layoutG := reactive.LayoutGen()
	if layoutG != stateGen {
		return false
	}
	if !l.hasCustomPaintDep && l.paintOnlyVerdictValid &&
		stateGen == l.paintOnlyStateGen &&
		layoutG == l.paintOnlyLayoutGen &&
		propGen == l.paintOnlyPropGen &&
		fGen == l.paintOnlyFontGen &&
		l.overlays.rev == l.paintOnlyOverlayRev &&
		env.rev == l.paintOnlyEnvRev &&
		logical == l.paintOnlySize &&
		scale == l.paintOnlyScale &&
		l.paintDirty == l.paintOnlyPaintDirty {
		return l.paintOnlyVerdict
	}
	w := l.world()
	prevPass := w.beginInputsPass()
	passID := w.inputsPass
	eq := l.rootCache.inputsEqualIn(w)
	w.endInputsPass(prevPass)
	if !eq {
		l.reuseInputsPass = 0
		if !l.hasCustomPaintDep {
			l.paintOnlyVerdictValid = true
			l.paintOnlyVerdict = false
			l.paintOnlyStateGen = stateGen
			l.paintOnlyLayoutGen = layoutG
			l.paintOnlyPropGen = propGen
			l.paintOnlyFontGen = fGen
			l.paintOnlyOverlayRev = l.overlays.rev
			l.paintOnlyEnvRev = env.rev
			l.paintOnlySize = logical
			l.paintOnlyScale = scale
			l.paintOnlyPaintDirty = l.paintDirty
		}
		return false
	}
	// Preserve this pass ID so pass 0 of an immediately following settle()
	// can hit CachedWidget.hitPass without re-walking the tree when no state
	// changed in between.
	l.reuseInputsPass = passID
	l.reusePassStateGen = stateGen
	l.reusePassPropGen = propGen
	l.reusePassEnvRev = env.rev
	ok := l.checkPaintDeps()
	if !l.hasCustomPaintDep {
		l.paintOnlyVerdictValid = true
		l.paintOnlyVerdict = ok
		l.paintOnlyStateGen = stateGen
		l.paintOnlyLayoutGen = layoutG
		l.paintOnlyPropGen = propGen
		l.paintOnlyFontGen = fGen
		l.paintOnlyOverlayRev = l.overlays.rev
		l.paintOnlyEnvRev = env.rev
		l.paintOnlySize = logical
		l.paintOnlyScale = scale
		l.paintOnlyPaintDirty = l.paintDirty
	}
	return ok
}
