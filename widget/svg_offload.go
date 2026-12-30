package widget

import (
	"bytes"
	"encoding/binary"
	"hash/maphash"
	"image"
	"image/color"
	"maps"
	"math"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"weak"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/wcache"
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

const (
	// svgOffloadCacheBudget caps the total pixel bytes of rasterized sprites
	// and flipbooks retained by svgOffloadAssets across all widgets. Unpinned
	// entries are evicted LRU-first whenever total bytes exceed this budget;
	// pinned entries remain addressable for cross-widget sharing while active
	// and are trimmed as soon as their last active holder detaches or is GC'd.
	svgOffloadCacheBudget = 64 << 20

	// svgOffloadCacheMaxEntries caps total tracked entries (including empty
	// 0-byte content layers) so metadata cannot grow without bound.
	svgOffloadCacheMaxEntries = 4096

	// svgOffloadSpriteIDBase reserves a disjoint high-bit SpriteID namespace
	// for shared SVG offload sprites/flipbooks so they never collide with
	// ggui.NextNativeLoopID() or ui/icons sprite IDs.
	svgOffloadSpriteIDBase uint64 = 1 << 62
)

var (
	nextSVGOffloadSpriteID atomic.Uint64
	svgOverridesHashSeed   = maphash.MakeSeed()
	svgOffloadAssets       svgOffloadCache
)

// svgOffloadAssetKey identifies a rasterized content layer (sprite, flipbook,
// or empty run) across widgets and windows.
type svgOffloadAssetKey struct {
	doc           weak.Pointer[svgx.Document]
	w, h          int32
	color         uint32
	overridesHash uint64
	hasOverrides  bool
	layer         int32
	t0            time.Duration
	window        time.Duration
	flipRate      uint32 // 0 when window == 0
	infinite      bool   // false when window == 0
}

// svgOffloadAsset is a cached rasterization (or post-upload metadata stub) of
// one SVG motion content layer, shared across all SVGWidgets and windows with
// matching keys.
//
// CPU pixel retention adapts to compositor capabilities:
//   - On surfaces advertising MotionCaps.ResidentSprites (ggfx v0.17.0+, e.g.
//     Go Metal and Zig Metal), CPU pixel buffers (*image.RGBA / []*image.RGBA)
//     are released immediately after SetMotionLayers confirms upload, keeping
//     only lightweight metadata (~200 B: spriteID, spriteVersion, frame bounds,
//     frame count, shows, steps, and logical rasterBytes) so active offloaded
//     SVGs retain 0 bytes of CPU pixel heap. If a second cold window opens or
//     the GPU LRU evicts an entry (HasOffloadSprite == false), CPU pixels are
//     re-rasterized on demand under the same (spriteID, spriteVersion) and
//     released again right after upload.
//   - On non-resident surfaces, CPU pixels remain intact while pinned by an
//     active offload, detach immediately on leaveOffload, and are bounded by
//     LRU eviction (svgOffloadCacheBudget).
//   - Dead svgx.Documents are swept via weak.Pointer + runtime.AddCleanup.
type svgOffloadAsset struct {
	// Immutable once created:
	key           svgOffloadAssetKey
	overrides     svgx.Overrides // immutable clone for collision-free Equal check; nil when !hasOverrides
	spriteID      uint64
	spriteVersion uint64
	kind          ggui.MotionContentKind // MotionNone (empty), MotionSprite, or MotionFrames
	frame         image.Rectangle
	frameCount    int
	shows         []int
	steps         int
	rasterBytes   int64 // logical pixel bytes used for per-SVG budget accounting

	// Guarded by svgOffloadCache.mu:
	sprite       *image.RGBA
	frames       []*image.RGBA
	pixBytes     int64 // CPU pixel bytes currently retained in Go heap (0 once released)
	refs         int   // active metadata holders (prevents cache entry eviction)
	pixelRefs    int   // active CPU pixel holders (prevents CPU pixel release)
	inCache      bool
	wcachePinned bool
}

func (e *svgOffloadAsset) hasPixelsLocked() bool {
	switch e.kind {
	case ggui.MotionSprite:
		return e.sprite != nil
	case ggui.MotionFrames:
		return len(e.frames) > 0
	default:
		return true
	}
}

type svgOffloadBuilt struct {
	kind   ggui.MotionContentKind
	frame  image.Rectangle
	sprite *image.RGBA
	frames []*image.RGBA
	shows  []int
	steps  int
	bytes  int64
}

// svgOffloadHold tracks the assets pinned by one active svgOffload. It is
// separated from svgOffload so runtime.AddCleanup can release pins if an
// unmounted slot is garbage-collected without keeping svgOffload alive.
// All fields are guarded by svgOffloadCache.mu once attached.
type svgOffloadHold struct {
	assets      []*svgOffloadAsset // metadata pins (refs)
	pixelAssets []*svgOffloadAsset // CPU pixel pins (pixelRefs); cleared after resident GPU upload
	resident    bool               // built for a resident-sprite surface; drop unpinned CPU pixels on release
	released    bool
}

// svgOffloadBinding links one content layer index in svgOffload.spec.Layers
// back to its cache key so inactive offloads can detach strong pixel references
// and reattach them on resume without re-rasterizing when still cached.
type svgOffloadBinding struct {
	layerIdx int
	key      svgOffloadAssetKey
}

type svgOffloadCacheStats struct {
	bytes   int64
	count   int
	pinned  int
	hits    uint64
	misses  uint64
	rasters uint64
	evicts  uint64
}

type svgOffloadCache struct {
	mu                sync.Mutex
	cache             *wcache.Cache[*svgOffloadAsset, struct{}]
	budget            int64 // svgOffloadCacheBudget when <= 0; tests may lower it
	maxEntries        int   // svgOffloadCacheMaxEntries when <= 0; tests may lower it
	appliedBudget     int64
	appliedMaxEntries int
	nextDocID         uint64
	buckets           map[svgOffloadAssetKey][]*svgOffloadAsset
	docIDs            map[weak.Pointer[svgx.Document]]uint64
	docCleanups       map[weak.Pointer[svgx.Document]]struct{}

	hits    uint64
	misses  uint64
	rasters uint64
	evicts  uint64
}

func (c *svgOffloadCache) effectiveLimitsLocked() (int64, int) {
	budget := c.budget
	if budget <= 0 {
		budget = svgOffloadCacheBudget
	}
	maxEntries := c.maxEntries
	if maxEntries <= 0 {
		maxEntries = svgOffloadCacheMaxEntries
	}
	return budget, maxEntries
}

func (c *svgOffloadCache) ensureLocked() {
	budget, maxEntries := c.effectiveLimitsLocked()
	if c.cache == nil {
		c.appliedBudget = budget
		c.appliedMaxEntries = maxEntries
		c.cache = wcache.New(wcache.Config[*svgOffloadAsset, struct{}]{
			MaxBytes:            budget,
			MaxEntries:          maxEntries,
			CountPinnedInBudget: true,
			OnEvict: func(e *svgOffloadAsset, _ struct{}) {
				c.onEvictLocked(e)
			},
		})
		return
	}
	if c.appliedBudget != budget {
		c.appliedBudget = budget
		c.cache.SetMaxBytes(budget)
	}
	if c.appliedMaxEntries != maxEntries {
		c.appliedMaxEntries = maxEntries
		c.cache.SetMaxEntries(maxEntries)
	}
}

func (c *svgOffloadCache) docOwnerIDLocked(doc *svgx.Document, wp weak.Pointer[svgx.Document]) uint64 {
	if c.docIDs == nil {
		c.docIDs = make(map[weak.Pointer[svgx.Document]]uint64)
		c.docCleanups = make(map[weak.Pointer[svgx.Document]]struct{})
	}
	id, ok := c.docIDs[wp]
	if !ok {
		c.nextDocID++
		id = c.nextDocID
		c.docIDs[wp] = id
	}
	if _, has := c.docCleanups[wp]; !has {
		c.docCleanups[wp] = struct{}{}
		runtime.AddCleanup(doc, func(dead weak.Pointer[svgx.Document]) {
			c.sweepDoc(dead)
		}, wp)
	}
	return id
}

func (c *svgOffloadCache) forEachDocAssetLocked(wp weak.Pointer[svgx.Document], fn func(*svgOffloadAsset)) {
	if c.cache == nil || c.docIDs == nil {
		return
	}
	id, ok := c.docIDs[wp]
	if !ok {
		return
	}
	c.cache.ForEachOwner(id, func(e *svgOffloadAsset, _ struct{}) bool {
		fn(e)
		return true
	})
}

func (c *svgOffloadCache) touchLocked(e *svgOffloadAsset) {
	if e.inCache && c.cache != nil {
		c.cache.Touch(e)
	}
}

func (c *svgOffloadCache) syncPinLocked(e *svgOffloadAsset) {
	if !e.inCache || c.cache == nil {
		return
	}
	wantPinned := e.refs > 0 || e.pixelRefs > 0
	if wantPinned && !e.wcachePinned {
		c.cache.Pin(e)
		e.wcachePinned = true
	} else if !wantPinned && e.wcachePinned {
		e.wcachePinned = false
		c.cache.Unpin(e)
	}
}

func (c *svgOffloadCache) lookupLocked(key svgOffloadAssetKey, ov svgx.Overrides) *svgOffloadAsset {
	for _, e := range c.buckets[key] {
		if !key.hasOverrides || e.overrides.Equal(ov) {
			return e
		}
	}
	return nil
}

func (c *svgOffloadCache) dropPixelsLocked(e *svgOffloadAsset) {
	if e == nil || e.pixelRefs != 0 {
		return
	}
	e.pixBytes = 0
	e.sprite = nil
	e.frames = nil
	if e.inCache && c.cache != nil {
		c.cache.UpdateWeight(e, 0)
	}
}

func (c *svgOffloadCache) onEvictLocked(e *svgOffloadAsset) {
	if !e.inCache {
		return
	}
	e.inCache = false
	e.wcachePinned = false
	e.pixBytes = 0
	c.evicts++
	if bucket := c.buckets[e.key]; len(bucket) > 0 {
		if i := slices.Index(bucket, e); i >= 0 {
			bucket = slices.Delete(bucket, i, i+1)
		}
		if len(bucket) == 0 {
			delete(c.buckets, e.key)
		} else {
			c.buckets[e.key] = bucket
		}
	}
	e.sprite = nil
	e.frames = nil
	e.shows = nil
	e.overrides = nil
}

func (c *svgOffloadCache) trimLocked(_ *svgOffloadAsset) {
	if c.cache == nil {
		return
	}
	c.ensureLocked()
	c.cache.Trim()
}

func (c *svgOffloadCache) sweepDoc(wp weak.Pointer[svgx.Document]) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.docCleanups, wp)
	if id, ok := c.docIDs[wp]; ok {
		if c.cache != nil {
			c.cache.DeleteUnpinnedOwner(id, nil)
			if c.cache.OwnerLen(id) == 0 {
				delete(c.docIDs, wp)
			}
		} else {
			delete(c.docIDs, wp)
		}
	}
}

func (c *svgOffloadCache) getOrBuild(
	doc *svgx.Document,
	key svgOffloadAssetKey,
	ov svgx.Overrides,
	budget *int,
	needPixels func(spriteID, spriteVersion uint64) bool,
	build func(remBudget *int) (svgOffloadBuilt, bool),
) (*svgOffloadAsset, *image.RGBA, []*image.RGBA, bool, bool) {
	c.mu.Lock()
	if e := c.lookupLocked(key, ov); e != nil {
		if int64(*budget) < e.rasterBytes {
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return nil, nil, nil, false, false
		}
		if e.kind == ggui.MotionNone {
			*budget -= int(e.rasterBytes)
			c.touchLocked(e)
			c.hits++
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return e, nil, nil, false, true
		}
		// Hold a metadata pin while checking surface residency outside c.mu.
		e.refs++
		c.syncPinLocked(e)
		id, ver := e.spriteID, e.spriteVersion
		c.mu.Unlock()

		wantCPU := needPixels == nil || needPixels(id, ver)

		c.mu.Lock()
		if !wantCPU {
			*budget -= int(e.rasterBytes)
			c.touchLocked(e)
			c.hits++
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return e, nil, nil, false, true
		}
		if e.hasPixelsLocked() {
			*budget -= int(e.rasterBytes)
			c.touchLocked(e)
			c.hits++
			e.pixelRefs++
			sp, fr := e.sprite, e.frames
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return e, sp, fr, true, true
		}
		// Pixels were previously released after upload on another surface or
		// before GPU eviction: re-rasterize on demand under the same (id, ver).
		c.mu.Unlock()

		rem := *budget
		built, ok := build(&rem)
		if !ok {
			c.mu.Lock()
			c.unpinLocked(e)
			c.trimLocked(nil)
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return nil, nil, nil, false, false
		}

		c.mu.Lock()
		c.rasters++
		if e.hasPixelsLocked() {
			*budget -= int(e.rasterBytes)
			c.touchLocked(e)
			e.pixelRefs++
			sp, fr := e.sprite, e.frames
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return e, sp, fr, true, true
		}
		if built.kind == e.kind && built.frame == e.frame &&
			(e.kind != ggui.MotionFrames || len(built.frames) == e.frameCount) {
			*budget = rem
			e.sprite = built.sprite
			e.frames = built.frames
			e.pixelRefs++
			c.syncPinLocked(e)
			if e.inCache && c.cache != nil {
				e.pixBytes = built.bytes
				c.ensureLocked()
				c.cache.UpdateWeight(e, e.pixBytes)
			}
			c.touchLocked(e)
			sp, fr := e.sprite, e.frames
			c.trimLocked(e)
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return e, sp, fr, true, true
		}
		// Defensive fallback if raster output shape differed unexpectedly:
		// evict the stale entry from cache and bucket so it cannot shadow
		// the newly built replacement in insertBuilt.
		c.unpinLocked(e)
		if e.inCache {
			c.cache.Delete(e)
			c.onEvictLocked(e)
		}
		c.mu.Unlock()
		return c.insertBuilt(doc, key, ov, budget, rem, built)
	}
	c.misses++
	c.mu.Unlock()

	rem := *budget
	built, ok := build(&rem)
	if !ok {
		runtime.KeepAlive(doc)
		return nil, nil, nil, false, false
	}
	return c.insertBuilt(doc, key, ov, budget, rem, built)
}

func (c *svgOffloadCache) insertBuilt(
	doc *svgx.Document,
	key svgOffloadAssetKey,
	ov svgx.Overrides,
	budget *int,
	rem int,
	built svgOffloadBuilt,
) (*svgOffloadAsset, *image.RGBA, []*image.RGBA, bool, bool) {
	*budget = rem

	c.mu.Lock()
	c.ensureLocked()
	c.rasters++
	if existing := c.lookupLocked(key, ov); existing != nil {
		if existing.kind == ggui.MotionNone {
			c.touchLocked(existing)
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return existing, nil, nil, false, true
		}
		if !existing.hasPixelsLocked() && existing.kind == built.kind && existing.frame == built.frame &&
			(existing.kind != ggui.MotionFrames || len(built.frames) == existing.frameCount) {
			existing.sprite = built.sprite
			existing.frames = built.frames
			if existing.inCache {
				existing.pixBytes = built.bytes
				c.cache.UpdateWeight(existing, existing.pixBytes)
			}
		}
		if existing.hasPixelsLocked() {
			existing.refs++
			existing.pixelRefs++
			c.syncPinLocked(existing)
			sp, fr := existing.sprite, existing.frames
			c.touchLocked(existing)
			c.trimLocked(existing)
			c.mu.Unlock()
			runtime.KeepAlive(doc)
			return existing, sp, fr, true, true
		}
	}
	if c.buckets == nil {
		c.buckets = make(map[svgOffloadAssetKey][]*svgOffloadAsset)
	}
	docID := c.docOwnerIDLocked(doc, key.doc)
	var spriteID, spriteVersion uint64
	refs, pixelRefs := 0, 0
	pinnedPixel := false
	if built.kind != ggui.MotionNone {
		spriteID = svgOffloadSpriteIDBase + nextSVGOffloadSpriteID.Add(1)
		spriteVersion = 1
		refs = 1
		pixelRefs = 1
		pinnedPixel = true
	}
	var ovClone svgx.Overrides
	if key.hasOverrides {
		ovClone = cloneOverrides(ov)
	}
	e := &svgOffloadAsset{
		key:           key,
		overrides:     ovClone,
		spriteID:      spriteID,
		spriteVersion: spriteVersion,
		kind:          built.kind,
		frame:         built.frame,
		frameCount:    len(built.frames),
		shows:         built.shows,
		steps:         built.steps,
		rasterBytes:   built.bytes,
		sprite:        built.sprite,
		frames:        built.frames,
		pixBytes:      built.bytes,
		refs:          refs,
		pixelRefs:     pixelRefs,
		inCache:       true,
	}
	c.buckets[key] = append(c.buckets[key], e)
	if refs > 0 || pixelRefs > 0 {
		e.wcachePinned = true
		c.cache.PutPinned(e, struct{}{}, e.pixBytes, docID)
	} else {
		c.cache.Put(e, struct{}{}, e.pixBytes, docID)
	}
	sp, fr := e.sprite, e.frames
	c.mu.Unlock()
	runtime.KeepAlive(doc)
	return e, sp, fr, pinnedPixel, true
}

type pinnedBinding struct {
	asset       *svgOffloadAsset
	sprite      *image.RGBA
	frames      []*image.RGBA
	pinnedPixel bool
}

func (c *svgOffloadCache) pinBindings(
	bindings []svgOffloadBinding,
	layers []ggui.MotionLayer,
	isResident []bool,
	ov svgx.Overrides,
) ([]pinnedBinding, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	found := make([]pinnedBinding, len(bindings))
	for i, b := range bindings {
		e := c.lookupLocked(b.key, ov)
		if e == nil || e.kind == ggui.MotionNone {
			return nil, false
		}
		l := &layers[b.layerIdx]
		if e.kind != l.Content.Kind || e.frame != l.Frame {
			return nil, false
		}
		if isResident != nil && isResident[i] &&
			e.spriteID == l.Content.SpriteID && e.spriteVersion == l.Content.SpriteVersion {
			found[i] = pinnedBinding{asset: e}
			continue
		}
		if !e.hasPixelsLocked() {
			return nil, false
		}
		found[i] = pinnedBinding{
			asset:       e,
			sprite:      e.sprite,
			frames:      e.frames,
			pinnedPixel: true,
		}
	}
	for i := range found {
		e := found[i].asset
		e.refs++
		if found[i].pinnedPixel {
			e.pixelRefs++
		}
		c.syncPinLocked(e)
		c.touchLocked(e)
		c.hits++
	}
	return found, true
}

func (c *svgOffloadCache) releaseAssets(assets, pixelAssets []*svgOffloadAsset, dropUnpinned bool) {
	if len(assets) == 0 && len(pixelAssets) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ensureLocked()
	for _, e := range pixelAssets {
		if e != nil && e.pixelRefs > 0 {
			e.pixelRefs--
		}
	}
	for _, e := range assets {
		if e != nil && e.refs > 0 {
			e.refs--
		}
	}
	for _, e := range pixelAssets {
		if e != nil && e.pixelRefs == 0 && (e.refs > 0 || dropUnpinned) {
			c.dropPixelsLocked(e)
		}
	}
	for _, e := range assets {
		c.finishUnpinLocked(e)
	}
	c.trimLocked(nil)
}

func (c *svgOffloadCache) releaseUploadedPixels(h *svgOffloadHold) {
	if h == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if h.released || len(h.pixelAssets) == 0 {
		return
	}
	for _, e := range h.pixelAssets {
		if e == nil {
			continue
		}
		if e.pixelRefs > 0 {
			e.pixelRefs--
		}
		if e.pixelRefs == 0 {
			c.dropPixelsLocked(e)
		}
	}
	clear(h.pixelAssets)
	h.pixelAssets = nil
}

func (c *svgOffloadCache) releaseHold(h *svgOffloadHold) {
	if h == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if h.released {
		return
	}
	c.ensureLocked()
	h.released = true
	pixelAssets := h.pixelAssets
	h.pixelAssets = nil
	for _, e := range pixelAssets {
		if e != nil && e.pixelRefs > 0 {
			e.pixelRefs--
		}
	}
	for _, e := range h.assets {
		if e != nil && e.refs > 0 {
			e.refs--
		}
	}
	for _, e := range pixelAssets {
		if e != nil && e.pixelRefs == 0 && (e.refs > 0 || h.resident) {
			c.dropPixelsLocked(e)
		}
	}
	for _, e := range h.assets {
		c.finishUnpinLocked(e)
	}
	clear(pixelAssets)
	clear(h.assets)
	h.assets = nil
	c.trimLocked(nil)
}

func (c *svgOffloadCache) unpinLocked(e *svgOffloadAsset) {
	if e == nil {
		return
	}
	if e.refs > 0 {
		e.refs--
	}
	c.finishUnpinLocked(e)
}

func (c *svgOffloadCache) finishUnpinLocked(e *svgOffloadAsset) {
	if e == nil || !e.inCache || c.cache == nil {
		return
	}
	if e.refs == 0 && e.pixelRefs == 0 && e.key.doc.Value() == nil {
		c.cache.Delete(e)
		return
	}
	c.syncPinLocked(e)
}

func (c *svgOffloadCache) stats() svgOffloadCacheStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	var bytes int64
	var count, pinned int
	if c.cache != nil {
		bytes = c.cache.LiveBytes()
		count = c.cache.Len()
		pinned = c.cache.PinnedLen()
	}
	return svgOffloadCacheStats{
		bytes:   bytes,
		count:   count,
		pinned:  pinned,
		hits:    c.hits,
		misses:  c.misses,
		rasters: c.rasters,
		evicts:  c.evicts,
	}
}

// drain evicts all unpinned entries and resets diagnostic counters; used by
// tests and benchmarks to isolate measurements.
func (c *svgOffloadCache) drain() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cache != nil {
		c.cache.TrimTo(0, 0)
	}
	c.hits, c.misses, c.rasters, c.evicts = 0, 0, 0, 0
}

// svgOffload is an SVG handed to the compositor, or found not to be.
type svgOffload struct {
	key      svgOffloadKey
	spec     ggui.OffloadSpec
	bindings []svgOffloadBinding
	hold     *svgOffloadHold
	cleanup  runtime.Cleanup
	begin    time.Time     // when the layers' loops start, at document time t0
	t0       time.Duration // the document time the layers were built at
	end      time.Time     // when the last finite motion ends; zero if none does
	seekSeq  uint64        // playhead seekSeq this offload was anchored/built for
	active   bool          // whether the compositor currently has these layers
	// failed is set when the SVG at key cannot be offloaded; until retry,
	// when a loop not yet reached may start, it is not tried again.
	failed bool
	retry  time.Time
}

func (o *svgOffload) attachHold(assets, pixelAssets []*svgOffloadAsset, resident bool) {
	if len(assets) == 0 && len(pixelAssets) == 0 {
		return
	}
	h := &svgOffloadHold{assets: assets, pixelAssets: pixelAssets, resident: resident}
	o.hold = h
	o.cleanup = runtime.AddCleanup(o, func(hold *svgOffloadHold) {
		svgOffloadAssets.releaseHold(hold)
	}, h)
}

// hasSpecPixels reports whether any bound content layer in o.spec.Layers
// currently carries CPU pixel buffers.
func (o *svgOffload) hasSpecPixels() bool {
	if o == nil {
		return false
	}
	for _, b := range o.bindings {
		l := &o.spec.Layers[b.layerIdx]
		if (l.Content.Kind == ggui.MotionSprite && l.Content.Sprite != nil) ||
			(l.Content.Kind == ggui.MotionFrames && len(l.Content.Frames) > 0) {
			return true
		}
	}
	return false
}

// needsPixels reports whether any bound content layer in o.spec.Layers lacks
// CPU pixels while dst does not currently hold a GPU-resident copy of it.
func (o *svgOffload) needsPixels(dst *ggui.Canvas) bool {
	if o == nil || o.failed || len(o.bindings) == 0 {
		return false
	}
	resident := dst != nil && dst.SupportsResidentOffloadSprites()
	for _, b := range o.bindings {
		l := &o.spec.Layers[b.layerIdx]
		if (l.Content.Kind == ggui.MotionSprite && l.Content.Sprite != nil) ||
			(l.Content.Kind == ggui.MotionFrames && len(l.Content.Frames) > 0) {
			continue
		}
		if !resident || !dst.HasOffloadSprite(l.Content.SpriteID, l.Content.SpriteVersion) {
			return true
		}
	}
	return false
}

// onUploaded runs on the UI thread immediately after a resident-sprite surface
// accepts this frame's motion layers: it strips CPU pixel refs from o.spec and
// drops shared CPU pixel buffers from svgOffloadAssets once no other holder
// needs them.
func (o *svgOffload) onUploaded() {
	if o == nil {
		return
	}
	o.spec.OnUploaded = nil
	for _, b := range o.bindings {
		l := &o.spec.Layers[b.layerIdx]
		l.Content.Sprite = nil
		l.Content.Frames = nil
	}
	svgOffloadAssets.releaseUploadedPixels(o.hold)
}

// detachPixels clears strong pixel references from o.spec.Layers and unpins
// its cached assets so LRU eviction can reclaim CPU heap while o is inactive
// (offscreen, covered, paused, or refused). Safe because Canvas.Offload copies
// o.spec.Layers by value before passing layers to Window/ggfx.
func (o *svgOffload) detachPixels() {
	if o == nil {
		return
	}
	o.spec.OnUploaded = nil
	for _, b := range o.bindings {
		l := &o.spec.Layers[b.layerIdx]
		l.Content.Sprite = nil
		l.Content.Frames = nil
	}
	if o.hold != nil {
		o.cleanup.Stop()
		o.cleanup = runtime.Cleanup{}
		svgOffloadAssets.releaseHold(o.hold)
		o.hold = nil
	}
}

func (o *svgOffload) release() {
	if o == nil {
		return
	}
	o.detachPixels()
	o.bindings = nil
}

// ensureAssets verifies that every content layer in o.spec.Layers is backed by
// either GPU-resident data on dst or pinned CPU pixel buffers, reattaching
// from svgOffloadAssets if o was previously detached while inactive. Returns
// false if any binding was evicted or needs on-demand CPU re-rasterization.
func (o *svgOffload) ensureAssets(dst *ggui.Canvas, ov svgx.Overrides) bool {
	if o == nil || o.failed {
		return false
	}
	if len(o.bindings) == 0 {
		return true
	}
	if o.hold != nil {
		return !o.needsPixels(dst)
	}
	resident := dst != nil && dst.SupportsResidentOffloadSprites()
	var isResident []bool
	if resident {
		var stackRes [8]bool
		if len(o.bindings) <= len(stackRes) {
			isResident = stackRes[:len(o.bindings)]
		} else {
			isResident = make([]bool, len(o.bindings))
		}
		for i, b := range o.bindings {
			l := &o.spec.Layers[b.layerIdx]
			isResident[i] = dst.HasOffloadSprite(l.Content.SpriteID, l.Content.SpriteVersion)
		}
	}
	found, ok := svgOffloadAssets.pinBindings(o.bindings, o.spec.Layers, isResident, ov)
	if !ok {
		return false
	}
	assets := make([]*svgOffloadAsset, len(found))
	var pixelAssets []*svgOffloadAsset
	for i, b := range o.bindings {
		f := found[i]
		assets[i] = f.asset
		if f.pinnedPixel {
			pixelAssets = append(pixelAssets, f.asset)
		}
		l := &o.spec.Layers[b.layerIdx]
		l.Content.SpriteID = f.asset.spriteID
		l.Content.SpriteVersion = f.asset.spriteVersion
		l.Content.Sprite = f.sprite
		l.Content.Frames = f.frames
	}
	o.attachHold(assets, pixelAssets, resident)
	runtime.KeepAlive(o.key.doc)
	return true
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
		off.release()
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
		if off != nil {
			off.detachPixels()
		}
		return false
	}
	if off != nil && !off.failed && off.active && off.needsPixels(dst) {
		// CPU pixels were released after GPU upload, and this surface no longer
		// reports one or more sprites resident (e.g. GPU LRU eviction, surface
		// switch, or rejected resident-ref recovery). Sync the playhead and
		// reattach or re-rasterize pixels transparently.
		ph.pos = off.t0 + now.Sub(off.begin)
		ph.anchor = time.Time{}
		off.active = false
		off.detachPixels()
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
			if off != nil {
				off.release()
			}
			w.slot.offload = nil
			ph.pos = tl.Span
			ph.playing = false
			ph.markDone()
			return false
		}
		off = w.buildOffloadOn(dst, w.slot.offloadID, key, curT, frame, now, key.flip)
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
			off.detachPixels()
			return false
		}
		curT := ph.evalTime(tl)
		if !tl.Infinite && tl.Span > 0 && curT >= tl.Span {
			off.release()
			w.slot.offload = nil
			ph.pos = tl.Span
			ph.playing = false
			ph.markDone()
			return false
		}
		if off.canReanchor(curT) && off.ensureAssets(dst, w.slot.overrides) {
			off.reanchor(curT, now)
			off.seekSeq = ph.seekSeq
		} else {
			prevT0 := off.t0
			reanchorRebuild := off.canReanchor(curT)
			off.release()
			buildT := curT
			if reanchorRebuild {
				buildT = prevT0
			}
			off = w.buildOffloadOn(dst, w.slot.offloadID, key, buildT, frame, now, key.flip)
			off.seekSeq = ph.seekSeq
			w.slot.offload = off
			if off.failed {
				return false
			}
			if reanchorRebuild {
				off.reanchor(curT, now)
			}
		}
	}
	if !off.end.IsZero() && !now.Before(off.end) && !tl.Infinite {
		// Played through: finish before submitting to the compositor so the
		// resting frame paints once directly and OnDone fires on this frame.
		off.active = false
		off.release()
		w.slot.offload = nil
		ph.pos = tl.Span
		ph.playing = false
		ph.anchor = time.Time{}
		ph.markDone()
		return false
	}
	if dst.SupportsResidentOffloadSprites() && off.hasSpecPixels() {
		off.spec.OnUploaded = off.onUploaded
	} else {
		off.spec.OnUploaded = nil
	}
	if !dst.Offload(r, off.spec) {
		w.leaveOffload(ph, now)
		off.detachPixels()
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
// compositor had it, if it had it, while keeping the built offload metadata
// for reuse and detaching strong pixel references so LRU eviction can reclaim
// CPU memory while inactive.
func (w *SVGWidget) leaveOffload(ph *svgPlayhead, now time.Time) {
	off := w.slot.offload
	if off == nil || off.failed {
		return
	}
	if off.active {
		off.active = false
		if ph.playing && ph.anchor.IsZero() && off.seekSeq == ph.seekSeq {
			ph.pos = off.t0 + now.Sub(off.begin)
			ph.anchor = now
		}
	}
	off.detachPixels()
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
	return w.buildOffloadOn(nil, id, key, t, frame, now, flip)
}

func (w *SVGWidget) buildOffloadOn(dst *ggui.Canvas, id uint64, key svgOffloadKey, t time.Duration, frame svgFrame, now time.Time, flip bool) *svgOffload {
	w.slot.offloadBuilds++
	off := &svgOffload{key: key, t0: t, begin: now}
	resident := dst != nil && dst.SupportsResidentOffloadSprites()
	var pinned []*svgOffloadAsset
	var pinnedPixels []*svgOffloadAsset
	fail := func(retry time.Time) *svgOffload {
		svgOffloadAssets.releaseAssets(pinned, pinnedPixels, resident)
		off.failed, off.retry = true, retry
		return off
	}
	var needPixels func(spriteID, spriteVersion uint64) bool
	if resident {
		needPixels = func(spriteID, spriteVersion uint64) bool {
			return !dst.HasOffloadSprite(spriteID, spriteVersion)
		}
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
	ovHash, hasOv := w.overridesFingerprint()
	colKey := uint32(0)
	if w.doc.UsesCurrentColor() || hasOv {
		colKey = key.color
	}
	docWP := weak.Make(w.doc)
	docTL := w.timeline()
	staticT0 := t
	if docTL.Infinite && docTL.Loop > 0 && t >= docTL.LoopStart && docTL.End <= docTL.LoopStart {
		// All finite animations have settled and the document is in its steady
		// periodic loop, so m.Layers() and every static (window == 0) content
		// layer are time-invariant for all t >= docTL.LoopStart.
		staticT0 = docTL.LoopStart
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
		sampleT := t
		var flipPhase time.Duration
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
				if !l.Group.Valid() && window > 0 {
					// Infinite periodic flipbooks repeat identically from
					// tl.LoopStart; sample at the canonical loop start so
					// widgets starting at any document time share one cached
					// flipbook, and phase-shift the step track to match t.
					sampleT = tl.LoopStart
					flipPhase = (t - tl.LoopStart) % window
				}
			case tl.End > t:
				window = tl.End - t
				off.end = later(off.end, now.Add(window))
			}
		}
		if !l.Group.Valid() {
			if window > 0 && !flip {
				return fail(time.Time{}) // a flip book the compositor cannot show
			}
			assetKey := svgOffloadAssetKey{
				doc:           docWP,
				w:             int32(key.w),
				h:             int32(key.h),
				color:         colKey,
				overridesHash: ovHash,
				hasOverrides:  hasOv,
				layer:         int32(i),
				t0:            sampleT,
				window:        window,
			}
			if !l.Frames && window == 0 {
				assetKey.t0 = staticT0
			} else if window > 0 {
				assetKey.flipRate = uint32(w.flipRate())
				assetKey.infinite = math.IsInf(repeat, 1)
			}
			layerOpts := opts
			layerOpts.Time = sampleT
			cl, asset, pinnedPixel, ok := w.contentLayer(m, i, l, parent, k, vb, layerOpts, window, repeat, now, flipPhase, &budget, assetKey, needPixels)
			if !ok {
				return fail(time.Time{})
			}
			if cl.ID != 0 {
				layerIdx := len(out)
				out = append(out, cl)
				if asset != nil && asset.kind != ggui.MotionNone {
					pinned = append(pinned, asset)
					if pinnedPixel {
						pinnedPixels = append(pinnedPixels, asset)
					}
					off.bindings = append(off.bindings, svgOffloadBinding{
						layerIdx: layerIdx,
						key:      assetKey,
					})
				}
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
	off.attachHold(pinned, pinnedPixels, resident)
	runtime.KeepAlive(w.doc)
	return off
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// contentLayer returns content layer i from the shared svgOffloadAssets cache,
// rasterizing it into a sprite or flip book on a miss. A layer that draws
// nothing returns a zero layer (ID == 0), and false indicates a layer the
// compositor cannot have.
func (w *SVGWidget) contentLayer(
	m *svgx.Motion,
	i int,
	l svgx.MotionLayer,
	parent uint64,
	k float64,
	vb svgx.Rect,
	opts svgx.DrawOptions,
	window time.Duration,
	repeat float64,
	begin time.Time,
	phase time.Duration,
	budget *int,
	assetKey svgOffloadAssetKey,
	needPixels func(spriteID, spriteVersion uint64) bool,
) (ggui.MotionLayer, *svgOffloadAsset, bool, bool) {
	asset, sprite, frames, pinnedPixel, ok := svgOffloadAssets.getOrBuild(w.doc, assetKey, w.slot.overrides, budget, needPixels, func(rem *int) (svgOffloadBuilt, bool) {
		return w.rasterizeContentLayer(m, i, l, k, vb, opts, window, repeat, rem)
	})
	if !ok {
		return ggui.MotionLayer{}, nil, false, false
	}
	if asset.kind == ggui.MotionNone {
		return ggui.MotionLayer{}, nil, false, true
	}
	id := ggui.NextNativeLoopID()
	out := ggui.MotionLayer{ID: id, Parent: parent, Frame: asset.frame}
	switch asset.kind {
	case ggui.MotionSprite:
		out.Content = ggui.MotionContent{
			Kind:          ggui.MotionSprite,
			SpriteID:      asset.spriteID,
			SpriteVersion: asset.spriteVersion,
			Sprite:        sprite,
		}
	case ggui.MotionFrames:
		out.Content = ggui.MotionContent{
			Kind:          ggui.MotionFrames,
			SpriteID:      asset.spriteID,
			SpriteVersion: asset.spriteVersion,
			Frames:        frames,
		}
		out.Tracks = []ggui.MotionTrack{frameTrack(asset.shows, asset.steps, window, repeat, begin, phase)}
	}
	return out, asset, pinnedPixel, true
}

// rasterizeContentLayer draws content layer i into an immutable sprite or flip
// book, deduplicating identical frames and enforcing rem budget.
func (w *SVGWidget) rasterizeContentLayer(
	m *svgx.Motion,
	i int,
	l svgx.MotionLayer,
	k float64,
	vb svgx.Rect,
	opts svgx.DrawOptions,
	window time.Duration,
	repeat float64,
	budget *int,
) (svgOffloadBuilt, bool) {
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
		return svgOffloadBuilt{kind: ggui.MotionNone}, true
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
		return svgOffloadBuilt{}, false
	}
	if n > 0 && !ggui.MotionFramesFit(frame.Dx(), frame.Dy(), len(at)) {
		return svgOffloadBuilt{}, false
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
	var totalBytes int64
	for j, t := range at {
		if pic == nil {
			pic = image.NewRGBA(image.Rect(0, 0, frame.Dx(), frame.Dy()))
		} else {
			clear(pic.Pix)
		}
		o := opts
		o.Time = t
		if err := m.Draw(pic, i, mat, &o); err != nil {
			return svgOffloadBuilt{}, false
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
				return svgOffloadBuilt{}, false
			}
			totalBytes += int64(len(pic.Pix))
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
		// Uninked pixels are discarded, so return them to the per-SVG budget.
		*budget += int(totalBytes)
		return svgOffloadBuilt{kind: ggui.MotionNone}, true
	}
	if len(book) == 1 {
		return svgOffloadBuilt{
			kind:   ggui.MotionSprite,
			frame:  frame,
			sprite: book[0],
			bytes:  totalBytes,
		}, true
	}
	return svgOffloadBuilt{
		kind:   ggui.MotionFrames,
		frame:  frame,
		frames: book,
		shows:  shows,
		steps:  n,
		bytes:  totalBytes,
	}, true
}

// overridesFingerprint returns a cross-widget content hash of w.slot.overrides
// (and whether any non-zero override is present), cached per w.slot.nodesRev.
// Unlike w.slot.nodesRev (a per-widget mutation counter), two separate widgets
// with identical resolved overrides produce the same fingerprint.
func (w *SVGWidget) overridesFingerprint() (uint64, bool) {
	ov := w.slot.overrides
	if len(ov) == 0 {
		return 0, false
	}
	if w.slot.overridesHashValid && w.slot.overridesHashRev == w.slot.nodesRev {
		return w.slot.overridesHash, w.slot.overridesHashHasAny
	}
	h, hasAny := hashOverrides(ov, w.ctrl, w.env)
	w.slot.overridesHash = h
	w.slot.overridesHashRev = w.slot.nodesRev
	w.slot.overridesHashValid = true
	w.slot.overridesHashHasAny = hasAny
	return h, hasAny
}

func cloneOverrides(ov svgx.Overrides) svgx.Overrides {
	if len(ov) == 0 {
		return nil
	}
	out := make(svgx.Overrides, len(ov))
	maps.Copy(out, ov)
	for id, v := range out {
		if v.IsZero() {
			delete(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func hashOverrides(ov svgx.Overrides, ctrl *SVGController, env ggui.Env) (uint64, bool) {
	if len(ov) == 0 {
		return 0, false
	}
	var stackKeys [8]string
	keys := stackKeys[:0]
	for id, nodeOv := range ov {
		if !nodeOv.IsZero() {
			keys = append(keys, id)
		}
	}
	if len(keys) == 0 {
		return 0, false
	}
	slices.Sort(keys)

	var h maphash.Hash
	h.SetSeed(svgOverridesHashSeed)
	hashUint64(&h, uint64(len(keys)))
	for _, id := range keys {
		hashUint64(&h, uint64(len(id)))
		h.WriteString(id)
		nodeOv := ov[id]
		var n *SVGNode
		if ctrl != nil {
			n = ctrl.nodes[id]
		}
		if n != nil && n.resolveCurrent(env).Equal(nodeOv) {
			hashSVGNodeOverride(&h, n, env)
		} else {
			hashRawNodeOverride(&h, nodeOv)
		}
	}
	return h.Sum64(), true
}

// resolveCurrent mirrors (*SVGNode).resolve using Current() instead of Get(),
// avoiding extra reactive reads when hashing already-resolved overrides.
func (n *SVGNode) resolveCurrent(env ggui.Env) svgx.NodeOverride {
	var ov svgx.NodeOverride
	if n.hasOffset {
		p := n.offset.Current()
		ov = ov.Translate(p.X, p.Y)
	}
	if n.hasRotate {
		ov = ov.Rotate(n.rotate.Current())
	}
	switch n.scaleMode {
	case svgScaleUniform:
		s := n.scaleUniform.Current()
		ov = ov.Scale(s, s)
	case svgScaleXY:
		p := n.scaleXY.Current()
		ov = ov.Scale(p.X, p.Y)
	}
	if n.hasRotate || n.scaleMode != svgScaleUnset || n.hasPivot {
		ov = ov.Pivot(n.pivot)
	}
	if n.hasOpacity {
		ov = ov.Opacity(n.opacity.Current())
	}
	if n.hasVisible {
		ov = ov.Visible(n.visible.Current())
	}
	if n.hasFill {
		ov = ov.Fill(toSVGPaint(n.fill.Current(), env))
	}
	if n.hasStroke {
		ov = ov.Stroke(toSVGPaint(n.stroke.Current(), env))
	}
	if n.hasStrokeWidth {
		ov = ov.StrokeWidth(n.strokeWidth.Current())
	}
	if n.hasTrimStart || n.hasTrimEnd {
		start := 0.0
		if n.hasTrimStart {
			start = n.trimStart.Current()
		}
		end := 1.0
		if n.hasTrimEnd {
			end = n.trimEnd.Current()
		}
		ov = ov.Trim(start, end, 0)
	}
	return ov
}

// hashSVGNodeOverride hashes an SVGNode's active resolved properties in
// canonical form consistent with svgx.NodeOverride.Equal (e.g. Scale(s) ==
// ScaleXY(s, s), color.RGBA == color.NRGBA via RGBA(), -0 == +0, NaN == NaN).
func hashSVGNodeOverride(h *maphash.Hash, n *SVGNode, env ggui.Env) {
	h.WriteByte(1) // SVGNode canonical mode
	if n.hasOffset {
		h.WriteByte(1)
		p := n.offset.Current()
		hashFloat64(h, p.X)
		hashFloat64(h, p.Y)
	}
	if n.hasRotate {
		h.WriteByte(2)
		hashFloat64(h, n.rotate.Current())
	}
	switch n.scaleMode {
	case svgScaleUniform:
		h.WriteByte(3)
		s := n.scaleUniform.Current()
		hashFloat64(h, s)
		hashFloat64(h, s)
	case svgScaleXY:
		h.WriteByte(3)
		p := n.scaleXY.Current()
		hashFloat64(h, p.X)
		hashFloat64(h, p.Y)
	}
	if n.hasRotate || n.scaleMode != svgScaleUnset || n.hasPivot {
		h.WriteByte(4)
		hashPivot(h, n.pivot)
	}
	if n.hasOpacity {
		h.WriteByte(5)
		hashFloat64(h, n.opacity.Current())
	}
	if n.hasVisible {
		h.WriteByte(6)
		hashBool(h, n.visible.Current())
	}
	if n.hasFill {
		h.WriteByte(7)
		hashResolvedPaint(h, resolveSVGColor(n.fill.Current(), env))
	}
	if n.hasStroke {
		h.WriteByte(8)
		hashResolvedPaint(h, resolveSVGColor(n.stroke.Current(), env))
	}
	if n.hasStrokeWidth {
		h.WriteByte(9)
		hashFloat64(h, n.strokeWidth.Current())
	}
	if n.hasTrimStart || n.hasTrimEnd {
		start := 0.0
		if n.hasTrimStart {
			start = n.trimStart.Current()
		}
		end := 1.0
		if n.hasTrimEnd {
			end = n.trimEnd.Current()
		}
		if !math.IsNaN(start) && !math.IsNaN(end) {
			h.WriteByte(10)
			hashFloat64(h, start)
			hashFloat64(h, end)
		}
	}
}

func hashRawNodeOverride(h *maphash.Hash, ov svgx.NodeOverride) {
	h.WriteByte(2) // raw svgx.NodeOverride fallback
	hashReflectValue(h, reflect.ValueOf(ov), 0)
}

func hashReflectValue(h *maphash.Hash, v reflect.Value, depth int) {
	if !v.IsValid() || depth > 8 {
		h.WriteByte(0)
		return
	}
	switch v.Kind() {
	case reflect.Bool:
		hashBool(h, v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		hashUint64(h, uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		hashUint64(h, v.Uint())
	case reflect.Float32, reflect.Float64:
		hashFloat64(h, v.Float())
	case reflect.String:
		s := v.String()
		hashUint64(h, uint64(len(s)))
		h.WriteString(s)
	case reflect.Slice, reflect.Array:
		n := v.Len()
		hashUint64(h, uint64(n))
		for i := range n {
			hashReflectValue(h, v.Index(i), depth+1)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			hashReflectValue(h, v.Field(i), depth+1)
		}
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			h.WriteByte(0)
			return
		}
		h.WriteByte(1)
		hashReflectValue(h, v.Elem(), depth+1)
	}
}

func hashPivot(h *maphash.Hash, p svgx.Pivot) {
	v := reflect.ValueOf(p)
	if f := v.FieldByName("box"); f.IsValid() && f.Kind() == reflect.Bool {
		hashBool(h, f.Bool())
	}
	if f := v.FieldByName("x"); f.IsValid() && f.Kind() == reflect.Float64 {
		hashFloat64(h, f.Float())
	}
	if f := v.FieldByName("y"); f.IsValid() && f.Kind() == reflect.Float64 {
		hashFloat64(h, f.Float())
	}
}

func hashResolvedPaint(h *maphash.Hash, c color.Color) {
	if c == nil {
		h.WriteByte(0) // svgx.NoPaint
		return
	}
	h.WriteByte(1)
	r, g, b, a := c.RGBA()
	var buf [16]byte
	binary.LittleEndian.PutUint32(buf[0:4], r)
	binary.LittleEndian.PutUint32(buf[4:8], g)
	binary.LittleEndian.PutUint32(buf[8:12], b)
	binary.LittleEndian.PutUint32(buf[12:16], a)
	h.Write(buf[:])
}

func hashBool(h *maphash.Hash, v bool) {
	if v {
		h.WriteByte(1)
	} else {
		h.WriteByte(0)
	}
}

func hashUint64(h *maphash.Hash, v uint64) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], v)
	h.Write(buf[:])
}

func hashFloat64(h *maphash.Hash, v float64) {
	var bits uint64
	switch {
	case math.IsNaN(v):
		bits = 0x7ff8000000000000
	case v == 0:
		bits = 0 // collapse -0.0 and +0.0 to match floatEq
	default:
		bits = math.Float64bits(v)
	}
	hashUint64(h, bits)
}

// frameTrack shows book frame shows[j] from the jth of n steps of window to
// the next, the last held at the end: a key where the frame changes.
func frameTrack(shows []int, n int, window time.Duration, repeat float64, begin time.Time, phase time.Duration) ggui.MotionTrack {
	tr := ggui.MotionTrack{Property: ggui.MotionFrame, Duration: window, Repeat: repeat, Begin: begin, Hold: true}
	if phase > 0 && window > 0 && math.IsInf(repeat, 1) && len(shows) > 0 && n > 0 {
		p := float64(phase) / float64(window)
		k0 := min(int(math.Floor(p*float64(n))), len(shows)-1)
		lastVal := shows[k0]
		tr.Values = append(tr.Values, float32(lastVal))
		tr.Times = append(tr.Times, 0)
		for m := 1; m <= n; m++ {
			tm := float64(k0+m)/float64(n) - p
			if tm <= 0 {
				continue
			}
			ftm := float32(tm)
			if ftm >= 1 {
				break
			}
			val := shows[(k0+m)%len(shows)]
			if val == lastVal {
				continue
			}
			if ftm <= tr.Times[len(tr.Times)-1] {
				tr.Values[len(tr.Values)-1] = float32(val)
				lastVal = val
				continue
			}
			tr.Values = append(tr.Values, float32(val))
			tr.Times = append(tr.Times, ftm)
			lastVal = val
		}
		if tr.Times[len(tr.Times)-1] < 1 {
			tr.Values = append(tr.Values, float32(lastVal))
			tr.Times = append(tr.Times, 1)
		}
		tr.Eases = make([]ggui.MotionEase, len(tr.Values)-1)
		for i := range tr.Eases {
			tr.Eases[i] = ggui.MotionEase{Kind: ggui.MotionStep}
		}
		return tr
	}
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
