package inspect

import "github.com/ironpark/ggui/internal/framestats"

// FrameStats counts the frames the app's windows have run since the
// program started, by why, and the time they took; see the fields.
//
// On macOS (Apple Silicon), submitting Metal work at least every ~1-2 s keeps
// ~270-520 MB of GPU driver memory dirty; a submission-free gap >= ~2 s lets
// it become reclaimable. Use FrameStats.LongestGap or NewIdleSampler to verify
// whether windows reach idle.
type FrameStats = framestats.Stats

// WindowIdle describes submitted-frame idle gaps for a single window.
type WindowIdle = framestats.WindowIdle

// IdleReport summarizes process-wide and per-window longest gaps between
// submitted (non-skipped) frames.
type IdleReport = framestats.IdleReport

// IdleSampler tracks the longest gap between submitted frames over successive
// polling intervals, both process-wide and per window. Call Close when done.
type IdleSampler = framestats.IdleSampler

// MotionReport is what moved in the last frame a window painted, and why
// frames that could have been painted in part were painted whole; see the
// fields.
type MotionReport = framestats.Report

// ReadFrameStats reports the frames run so far. It is safe to call from
// any goroutine.
func ReadFrameStats() FrameStats { return framestats.Read() }

// ReadIdleReport reports cumulative process-wide and per-window submitted-frame
// idle gaps. It is safe to call from any goroutine.
func ReadIdleReport() IdleReport { return framestats.ReadIdleReport() }

// NewIdleSampler creates an interval sampler for submitted-frame idle gaps.
// It is safe to call from any goroutine.
func NewIdleSampler() *IdleSampler { return framestats.NewIdleSampler() }

// ReadMotionReport reports what moves and what keeps frames whole. It is
// safe to call from any goroutine.
func ReadMotionReport() MotionReport { return framestats.ReadReport() }

// TextureBytes is how many bytes of GPU images ggui keeps now, by kind:
// the ones that grow with the display's scale. See the fields.
type TextureBytes = framestats.TextureBytes

// ReadTextureBytes reports the bytes of GPU images ggui keeps now. It is
// safe to call from any goroutine.
func ReadTextureBytes() TextureBytes { return framestats.ReadTextures() }

// LayerUse is what the layer images one widget method made take: those
// kept now, and all it made.
type LayerUse = framestats.LayerUse

// ReadLayers reports the layer images by the widget method whose paint
// made them, most bytes made first: the Layers of TextureBytes, told apart.
func ReadLayers() []LayerUse { return framestats.ReadLayers() }

// FrameRecord is the frame counters as one line of a frame log: each
// counted since the program started, so two give what happened between
// them. ggui frames reads a log of them; see docs/cli.md.
type FrameRecord = framestats.Record

// ReadFrameRecord reports the counters now as a line of a frame log. It is
// safe to call from any goroutine.
func ReadFrameRecord() FrameRecord { return framestats.ReadRecord() }

// FrameLog writes a line of JSON, a FrameRecord, to a file every so often,
// for ggui frames to read: what a long session painted, and why, is then
// there to look at after it. Setting the GGUI_FRAMELOG environment
// variable to a path starts one for any ggui app as it runs.
type FrameLog = framestats.Log

// FrameLogOptions are how a frame log is written; see the fields.
type FrameLogOptions = framestats.LogOptions

// StartFrameLog starts a frame log at path, appended to if it is there.
// Close the log when done.
func StartFrameLog(path string, opts FrameLogOptions) (*FrameLog, error) {
	return framestats.StartLog(path, opts)
}

// FrameLogEnv is the environment variable that starts a frame log for any
// ggui app, set to the log's path.
const FrameLogEnv = framestats.LogEnv

// OffloadRefusal is how often one site's motion was painted by frames
// where the window hands motion to the OS compositor, and why.
type OffloadRefusal = framestats.OffloadRefusal

// ReadOffloadRefusals reports the motion painted by frames where the
// window could have handed it to the compositor, the most often first:
// each keeps the window drawing, and the GPU's memory held.
func ReadOffloadRefusals() []OffloadRefusal { return framestats.ReadOffloadRefusals() }
