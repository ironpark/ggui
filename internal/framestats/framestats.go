// Package framestats counts, for the whole process, the frames ggui's
// windows run and why, and what kept frames from being painted in part:
// what moved, why a frame that could have been painted in part was painted
// whole, and the code that marked frames dirty. Everything here is safe to
// call from any goroutine. ggui/inspect reports it.
package framestats

import (
	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/vector"
	"image"
	"maps"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Reason is why a frame before asked for the next.
type Reason uint8

const (
	Animation Reason = iota // an animation running
	Time                    // a widget read the frame's time to move with it
	Callback                // a callback waiting for the next frame
	Posted                  // work posted to the window
	Input                   // a drag or touch going on
	Layout                  // a layout asked for after the frame's own, as it painted
	reasons
)

var (
	frames, nanos atomic.Int64
	asked         [reasons]atomic.Int64
	partial       atomic.Int64
	skipped       atomic.Int64
	contained     atomic.Int64
	pointer       atomic.Int64
)

// Frame counts a frame run, which took d.
func Frame(d time.Duration) {
	frames.Add(1)
	nanos.Add(int64(d))
}

// For counts a frame the one before asked for, for r.
func For(r Reason) { asked[r].Add(1) }

// CountPartial counts a frame painted in part.
func CountPartial() { partial.Add(1) }

// CountSkipped counts a frame that painted and presented nothing.
func CountSkipped() { skipped.Add(1) }

// CountContained counts a frame painted within the viewports of scrolls
// that moved.
func CountContained() { contained.Add(1) }

// CountPointer counts a frame painted in part, counted by CountPartial
// too, that painted widgets that read the pointer again as it moved.
func CountPointer() { pointer.Add(1) }

// Stats counts the frames the app's windows have run since the program
// started, and the time they took: input, layout, paint and the draw
// handed to the GPU, not the GPU's own. Read twice, they give the frame
// rate, which for an app at rest should be near nothing.
//
// On macOS (Apple Silicon), any process that submits Metal work at least every
// ~1-2 s keeps a large per-process GPU-driver allocation (~270-520 MB) as dirty
// footprint; a submission-free gap of at least ~2 s is needed for that memory
// to become reclaimable (~8-10 s to be released). LongestGap and Windows
// measure gaps between submitted (non-skipped) frames so "never idle" states
// are directly observable.
type Stats struct {
	Frames int64
	Busy   time.Duration

	// Submitted counts frames that actually drew and submitted GPU work
	// (excluding Skipped frames).
	Submitted int64

	// LastSubmit is when any window last submitted a non-skipped frame,
	// or zero before the first submission.
	LastSubmit time.Time

	// LongestGap is the longest submission-free gap across the process
	// since the first submitted frame, including ongoing silence up to
	// when Read was called. Values >= ~2s indicate the process let the
	// GPU rest long enough for macOS Metal driver memory to become
	// reclaimable.
	LongestGap time.Duration

	// Of the frames, those a frame before asked for, by why: an animation
	// running, a widget that read the frame's time to move with it, a
	// callback waiting for the next frame, work posted to the window, or a
	// drag or touch going on. The rest came from outside: an event, an
	// Invalidate, a new frame the window or the platform asked for.
	ForAnimation, ForTime, ForCallback, ForPosted, ForInput, ForLayout int64

	// Partial counts the frames painted in part, where only what moves
	// with time changed. Skipped counts those that painted nothing, as
	// nothing had changed, and presented nothing. Contained counts those
	// painted within the viewports of scrolls that moved, as nothing else
	// changed. Pointer counts those of the frames painted in part that
	// painted again the widgets that read the pointer, as it moved over
	// a window that would otherwise have been painted whole for it.
	Partial, Skipped, Contained, Pointer int64
}

// Read reports the frames run so far.
func Read() Stats {
	return ReadAt(time.Now())
}

// ReadAt is Read evaluated at now, used by deterministic clock tests.
func ReadAt(now time.Time) Stats {
	idleMu.Lock()
	sub, last, longest := idleAll.snapshot(now)
	idleMu.Unlock()
	return Stats{
		Frames: frames.Load(), Busy: time.Duration(nanos.Load()),
		Submitted: sub, LastSubmit: last, LongestGap: longest,
		ForAnimation: asked[Animation].Load(), ForTime: asked[Time].Load(),
		ForCallback: asked[Callback].Load(), ForPosted: asked[Posted].Load(),
		ForInput: asked[Input].Load(), ForLayout: asked[Layout].Load(),
		Partial: partial.Load(), Skipped: skipped.Load(), Contained: contained.Load(),
		Pointer: pointer.Load(),
	}
}

// WindowIdle describes submitted-frame idle gaps for one window.
type WindowIdle struct {
	WindowID   uint64
	Submitted  int64
	LastSubmit time.Time
	LongestGap time.Duration
	Idle       time.Duration // ongoing silence since LastSubmit at sample time
}

// IdleReport summarizes submitted-frame idle gaps across the process and per
// open window over an interval (or since start when read via ReadIdleReport).
//
// On macOS (Apple Silicon), a process-wide LongestGap >= ~2 s is required for
// Metal driver allocations (~270-520 MB) to transition from Dirty to
// Reclaimable.
type IdleReport struct {
	Elapsed    time.Duration // length of the sampled interval (0 for cumulative ReadIdleReport)
	Submitted  int64
	LastSubmit time.Time
	LongestGap time.Duration
	Idle       time.Duration // ongoing process-wide silence since LastSubmit
	Windows    []WindowIdle
}

type gapTracker struct {
	submitted  int64
	lastSubmit time.Time
	longestGap time.Duration
}

func (g *gapTracker) record(at time.Time) {
	if !g.lastSubmit.IsZero() && at.After(g.lastSubmit) {
		if gap := at.Sub(g.lastSubmit); gap > g.longestGap {
			g.longestGap = gap
		}
	}
	g.submitted++
	if g.lastSubmit.IsZero() || at.After(g.lastSubmit) {
		g.lastSubmit = at
	}
}

func (g *gapTracker) snapshot(now time.Time) (submitted int64, last time.Time, longest time.Duration) {
	longest = g.longestGap
	if !g.lastSubmit.IsZero() && now.After(g.lastSubmit) {
		if idle := now.Sub(g.lastSubmit); idle > longest {
			longest = idle
		}
	}
	return g.submitted, g.lastSubmit, longest
}

type intervalTracker struct {
	submitted  int64
	lastSubmit time.Time // last submission across intervals (may precede interval start)
	longestGap time.Duration
}

func (g *intervalTracker) record(start, at time.Time) {
	ref := g.lastSubmit
	if ref.IsZero() {
		ref = start
	}
	if !ref.IsZero() && at.After(ref) {
		if gap := at.Sub(ref); gap > g.longestGap {
			g.longestGap = gap
		}
	}
	g.submitted++
	if g.lastSubmit.IsZero() || at.After(g.lastSubmit) {
		g.lastSubmit = at
	}
}

func (g *intervalTracker) finish(start, now time.Time) (submitted int64, last time.Time, longest, idle time.Duration) {
	longest = g.longestGap
	if !g.lastSubmit.IsZero() && now.After(g.lastSubmit) {
		idle = now.Sub(g.lastSubmit)
		if idle > longest {
			longest = idle
		}
	} else if g.lastSubmit.IsZero() && !start.IsZero() && now.After(start) {
		gap := now.Sub(start)
		idle = gap
		if gap > longest {
			longest = gap
		}
	}
	submitted, last = g.submitted, g.lastSubmit
	g.submitted = 0
	g.longestGap = 0
	return submitted, last, longest, idle
}

var (
	nextWinID atomic.Uint64

	idleMu       sync.Mutex
	idleAll      gapTracker
	idleWins     = map[uint64]*gapTracker{}
	idleSamplers = map[*IdleSampler]struct{}{}
)

// NextWindowID returns a unique identifier for a window's idle-gap tracking.
func NextWindowID() uint64 { return nextWinID.Add(1) }

// Submitted records that window winID drew and submitted a non-skipped GPU
// frame at time at (time.Now() when at is zero).
func Submitted(winID uint64, at time.Time) {
	if at.IsZero() {
		at = time.Now()
	}
	idleMu.Lock()
	idleAll.record(at)
	if winID != 0 {
		w := idleWins[winID]
		if w == nil {
			w = &gapTracker{}
			idleWins[winID] = w
		}
		w.record(at)
	}
	for s := range idleSamplers {
		s.recordLocked(winID, at)
	}
	idleMu.Unlock()
}

// DropWindow removes per-window idle tracking once a window closes.
func DropWindow(winID uint64) {
	if winID == 0 {
		return
	}
	idleMu.Lock()
	delete(idleWins, winID)
	for s := range idleSamplers {
		delete(s.wins, winID)
	}
	idleMu.Unlock()
}

// ReadIdleReport reports cumulative process-wide and per-window idle-gap stats
// evaluated at time.Now().
func ReadIdleReport() IdleReport { return ReadIdleReportAt(time.Now()) }

// ReadIdleReportAt is ReadIdleReport evaluated at now.
func ReadIdleReportAt(now time.Time) IdleReport {
	idleMu.Lock()
	defer idleMu.Unlock()
	sub, last, longest := idleAll.snapshot(now)
	var idle time.Duration
	if !last.IsZero() && now.After(last) {
		idle = now.Sub(last)
	}
	wins := make([]WindowIdle, 0, len(idleWins))
	for id, g := range idleWins {
		ws, wl, wlong := g.snapshot(now)
		var widle time.Duration
		if !wl.IsZero() && now.After(wl) {
			widle = now.Sub(wl)
		}
		wins = append(wins, WindowIdle{
			WindowID:   id,
			Submitted:  ws,
			LastSubmit: wl,
			LongestGap: wlong,
			Idle:       widle,
		})
	}
	slices.SortFunc(wins, func(a, b WindowIdle) int {
		if a.WindowID < b.WindowID {
			return -1
		}
		if a.WindowID > b.WindowID {
			return 1
		}
		return 0
	})
	return IdleReport{
		Submitted:  sub,
		LastSubmit: last,
		LongestGap: longest,
		Idle:       idle,
		Windows:    wins,
	}
}

// IdleSampler measures the longest submission-free GPU idle gap (both
// process-wide and per window) over successive polling intervals. Call Close
// when done.
type IdleSampler struct {
	start  time.Time
	all    intervalTracker
	wins   map[uint64]*intervalTracker
	closed bool
}

// NewIdleSampler starts an interval sampler at time.Now().
func NewIdleSampler() *IdleSampler { return NewIdleSamplerAt(time.Now()) }

// NewIdleSamplerAt starts an interval sampler at start.
func NewIdleSamplerAt(start time.Time) *IdleSampler {
	if start.IsZero() {
		start = time.Now()
	}
	idleMu.Lock()
	s := &IdleSampler{
		start: start,
		all:   intervalTracker{lastSubmit: idleAll.lastSubmit},
		wins:  make(map[uint64]*intervalTracker, len(idleWins)),
	}
	for id, g := range idleWins {
		s.wins[id] = &intervalTracker{lastSubmit: g.lastSubmit}
	}
	idleSamplers[s] = struct{}{}
	idleMu.Unlock()
	return s
}

func (s *IdleSampler) recordLocked(winID uint64, at time.Time) {
	s.all.record(s.start, at)
	if winID != 0 {
		w := s.wins[winID]
		if w == nil {
			w = &intervalTracker{}
			s.wins[winID] = w
		}
		w.record(s.start, at)
	}
}

// Sample returns the idle-gap report for the interval since the sampler was
// created or last sampled, and advances the interval start to time.Now().
func (s *IdleSampler) Sample() IdleReport { return s.SampleAt(time.Now()) }

// SampleAt is Sample evaluated at now.
func (s *IdleSampler) SampleAt(now time.Time) IdleReport {
	if now.IsZero() {
		now = time.Now()
	}
	idleMu.Lock()
	defer idleMu.Unlock()
	start := s.start
	var elapsed time.Duration
	if now.After(start) {
		elapsed = now.Sub(start)
	}
	sub, last, longest, idle := s.all.finish(start, now)
	wins := make([]WindowIdle, 0, len(s.wins))
	for id, w := range s.wins {
		ws, wl, wlong, widle := w.finish(start, now)
		wins = append(wins, WindowIdle{
			WindowID:   id,
			Submitted:  ws,
			LastSubmit: wl,
			LongestGap: wlong,
			Idle:       widle,
		})
	}
	slices.SortFunc(wins, func(a, b WindowIdle) int {
		if a.WindowID < b.WindowID {
			return -1
		}
		if a.WindowID > b.WindowID {
			return 1
		}
		return 0
	})
	s.start = now
	return IdleReport{
		Elapsed:    elapsed,
		Submitted:  sub,
		LastSubmit: last,
		LongestGap: longest,
		Idle:       idle,
		Windows:    wins,
	}
}

// Close unregisters s from frame notifications. Safe to call multiple times.
func (s *IdleSampler) Close() {
	idleMu.Lock()
	if !s.closed {
		s.closed = true
		delete(idleSamplers, s)
	}
	idleMu.Unlock()
}

// What moved and why frames were painted whole.
var (
	mu       sync.Mutex
	movers   []string
	refusals = map[string]int64{}
	// dirtiers counts, by code address, what marked frames dirty. Most are
	// a handful of sites, so the map stays small; past mostDirtiers it
	// takes no new ones.
	dirtiers = map[dirtier]int64{}
)

type dirtier struct {
	why string
	pc  uintptr
}

const mostDirtiers = 256

// SetMovers records what moved in the frame just painted, by widget type.
func SetMovers(m []string) {
	mu.Lock()
	movers = append(movers[:0], m...)
	mu.Unlock()
}

// Refuse counts a frame that could have been painted in part but was
// painted whole, by why: "" when nothing had moved is not counted.
func Refuse(why string) {
	if why == "" {
		return
	}
	mu.Lock()
	refusals[why]++
	mu.Unlock()
}

// Dirtied counts pc, a function's entry or a call site, as having marked a
// frame dirty for why.
func Dirtied(why string, pc uintptr) {
	k := dirtier{why, pc}
	mu.Lock()
	if _, ok := dirtiers[k]; ok || len(dirtiers) < mostDirtiers {
		dirtiers[k]++
	}
	mu.Unlock()
}

// Report is what moved in the last frame a window painted, by widget type,
// and how many frames since the program started could have been painted
// in part but were painted whole, by why: "dirty" when something else
// asked for them, "state changed", "overlay", "unplaced" when what moved
// was under a transform, "inspected", "resized", "not kept" when the last
// frame was not, "too much changed", "spilled" when a widget that moves
// drew past every region the frame painted, "pointer unplaced" when the
// pointer moved over a widget that read it under a transform.
//
// Dirtiers counts, by name, the posted work that wrote a signal
// ("dirty(signal) pkg.func") and the callers of Repaint
// ("dirty(repaint) pkg.func"), whether or not the frame could have been
// painted in part.
type Report struct {
	Movers   []string
	Refusals map[string]int64
	Dirtiers map[string]int64
}

// ReadReport reports what moves and what keeps frames whole.
func ReadReport() Report {
	mu.Lock()
	defer mu.Unlock()
	r := Report{Movers: slices.Clone(movers), Refusals: maps.Clone(refusals), Dirtiers: make(map[string]int64, len(dirtiers))}
	for k, v := range dirtiers {
		name := "?"
		if f := runtime.FuncForPC(k.pc); f != nil {
			name = f.Name()
		}
		r.Dirtiers[k.why+" "+name] += v
	}
	return r
}

// Texture is a kind of GPU image ggui keeps, whose bytes grow with the
// display's scale.
type Texture uint8

const (
	Layers     Texture = iota // the images Layers, blurs and clips paint into
	Backbuffer                // a window's copy of its screen, while BackdropBlurs last
	PathMasks                 // the coverage masks gradient-filled Paths keep
	Icons                     // SVG icons rasterized at device resolution
	Images                    // AsyncImage textures, held or idle in the cache
	textures
)

var textureBytes [textures]atomic.Int64

// AddTexture counts bytes more of t kept, or fewer when bytes is negative.
func AddTexture(t Texture, bytes int64) { textureBytes[t].Add(bytes) }

// TextureBytes is how many bytes of pixels each kind of GPU image
// ggui keeps takes now, as a gauge rather than a count.
type TextureBytes struct {
	Layers, Backbuffer, PathMasks, Icons, Images int64
	// Stencils is what ggfx keeps to fill paths with: its stencil atlas,
	// which grows with the largest path filled lately and shrinks after.
	Stencils int64
}

// Total is the bytes of every kind.
func (b TextureBytes) Total() int64 {
	return b.Layers + b.Backbuffer + b.PathMasks + b.Icons + b.Images + b.Stencils
}

// ReadTextures reports the bytes each kind of GPU image takes now.
func ReadTextures() TextureBytes {
	return TextureBytes{
		Layers: textureBytes[Layers].Load(), Backbuffer: textureBytes[Backbuffer].Load(),
		PathMasks: textureBytes[PathMasks].Load(), Icons: textureBytes[Icons].Load(),
		Images: textureBytes[Images].Load(), Stencils: vector.StencilBytes(),
	}
}

// Kept counts an RGBA image of bounds b more of t kept, and Freed one less.
func Kept(t Texture, b image.Rectangle)  { KeptOf(t, b, ggfx.PixelFormatRGBA) }
func Freed(t Texture, b image.Rectangle) { FreedOf(t, b, ggfx.PixelFormatRGBA) }

// KeptOf is Kept for an image of format f, and FreedOf is Freed.
func KeptOf(t Texture, b image.Rectangle, f ggfx.PixelFormat) {
	AddTexture(t, ImageBytesOf(b.Dx(), b.Dy(), f))
}
func FreedOf(t Texture, b image.Rectangle, f ggfx.PixelFormat) {
	AddTexture(t, -ImageBytesOf(b.Dx(), b.Dy(), f))
}

// ImageBytes is the RGBA bytes of a w×h image.
func ImageBytes(w, h int) int64 { return ImageBytesOf(w, h, ggfx.PixelFormatRGBA) }

// ImageBytesOf is the bytes of a w×h image of format f: one a pixel for
// [ggfx.PixelFormatAlpha], four for RGBA. An alpha image is counted at one
// even where the driver keeps it as RGBA.
func ImageBytesOf(w, h int, f ggfx.PixelFormat) int64 {
	return int64(w) * int64(h) * PixelBytes(f)
}

// PixelBytes is the bytes a pixel of format f takes.
func PixelBytes(f ggfx.PixelFormat) int64 {
	if f == ggfx.PixelFormatAlpha {
		return 1
	}
	return 4
}
