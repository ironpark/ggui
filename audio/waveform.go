package audio

import (
	"image/color"
	"math"
	"time"

	"github.com/ggstaxx/ggau"
	"github.com/ggstaxx/ggau/peaks"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

const (
	defaultWaveformHeight   = 64.0
	defaultWaveformWidth    = 240.0
	defaultWaveformBarWidth = 2.0
	defaultWaveformBarGap   = 1.0
	defaultWaveformPeriod   = 50 * time.Millisecond
	maxWaveformBars         = 4096
	waveformKeyStep         = 0.02
	waveformLargeKeyStep    = 0.10
)

// FrameRange selects a half-open [From, To) sample-frame window of a waveform
// for zooming. When To <= From, the entire waveform [0, Frames()) is shown.
type FrameRange struct {
	From int64
	To   int64
}

type waveformConfig struct {
	peaks     *peaks.Peaks
	peaksBind ggui.Source[*peaks.Peaks]

	ctrl         *Controller
	progressBind ggui.Source[float64]
	onSeek       func(float64)

	clip     *ggau.Clip
	clipBind ggui.Source[*ggau.Clip]

	frameRange     FrameRange
	frameRangeBind ggui.Source[FrameRange]

	channel     int
	splitStereo bool
	showRMS     bool
	barWidth    float64
	barGap      float64
	period      time.Duration

	width    float64
	height   float64
	radius   float64
	radiusOk bool

	color         color.Color
	playedColor   color.Color
	playheadColor color.Color
	background    color.Color
	disabled      bool
	disabledBind  ggui.Source[bool]
	name          string
}

// WaveformWidget renders a multi-resolution audio waveform from *peaks.Peaks
// (and optionally exact samples from *ggau.Clip when zoomed past the finest
// peak bucket). It supports live growth while recording or building peaks,
// Controller playhead syncing, and pointer/keyboard scrubbing.
// Configure fluent setters before mount.
type WaveformWidget struct {
	ggui.CustomWidget
	cfg *waveformConfig
}

// Waveform constructs a waveform view for pk. pk may be nil when BindPeaks is
// used to supply peaks asynchronously.
func Waveform(pk *peaks.Peaks) *WaveformWidget {
	cfg := &waveformConfig{
		peaks:    pk,
		channel:  peaks.Mix,
		showRMS:  true,
		barWidth: defaultWaveformBarWidth,
		barGap:   defaultWaveformBarGap,
		period:   defaultWaveformPeriod,
	}
	w := &WaveformWidget{cfg: cfg}
	w.CustomWidget = ggui.Custom(func(m *ggui.Mount) *waveformNode {
		n := &waveformNode{cfg: cfg}
		n.inter.AutoKey()
		if cfg.name != "" {
			n.inter.SetName(cfg.name)
		}
		if cfg.disabledBind != nil {
			n.inter.BindInert(cfg.disabledBind)
		} else if cfg.disabled {
			n.inter.SetInert(true)
		}
		if cfg.ctrl != nil || cfg.onSeek != nil {
			n.inter.Role = ggui.RoleSlider
			m.Handle(ggui.Handlers{
				Pointer:     n.handlePointer,
				Key:         n.handleKey,
				CaptureDrag: true,
				Focus:       func(focused bool) { n.inter.Focused, n.inter.FocusVisible = focused, focused },
				Hover:       func(hovered bool) { n.inter.Hovered = hovered },
				Describe:    n.describe,
				OnAction:    n.onAction,
			})
		} else {
			n.inter.Role = ggui.RoleImage
			m.Handle(ggui.Handlers{
				Describe: n.describe,
			})
		}
		return n
	})
	return w
}

// Key assigns an explicit mount identity key.
func (w *WaveformWidget) Key(k any) *WaveformWidget {
	w.CustomWidget = w.CustomWidget.Key(k)
	return w
}

// BindPeaks follows a reactive *peaks.Peaks source.
func (w *WaveformWidget) BindPeaks(src ggui.Source[*peaks.Peaks]) *WaveformWidget {
	if src == nil {
		panic("audio: Waveform.BindPeaks requires a non-nil source")
	}
	w.cfg.peaksBind = src
	return w
}

// Controller connects playback state, playhead display, and click/drag/keyboard
// seeking directly to ctrl.
func (w *WaveformWidget) Controller(ctrl *Controller) *WaveformWidget {
	w.cfg.ctrl = ctrl
	return w
}

// BindProgress supplies a standalone normalized playhead position in [0, 1]
// when Controller is not attached.
func (w *WaveformWidget) BindProgress(src ggui.Source[float64]) *WaveformWidget {
	if src == nil {
		panic("audio: Waveform.BindProgress requires a non-nil source")
	}
	w.cfg.progressBind = src
	return w
}

// OnSeek enables pointer and keyboard scrubbing and invokes fn with the
// committed normalized fraction in [0, 1].
func (w *WaveformWidget) OnSeek(fn func(float64)) *WaveformWidget {
	w.cfg.onSeek = fn
	return w
}

// Clip provides a decoded *ggau.Clip for exact sub-bucket sample rendering
// when zoomed tighter than Peaks.Resolution().
func (w *WaveformWidget) Clip(clip *ggau.Clip) *WaveformWidget {
	w.cfg.clip = clip
	return w
}

// BindClip follows a reactive *ggau.Clip source for sub-bucket zoom detail.
func (w *WaveformWidget) BindClip(src ggui.Source[*ggau.Clip]) *WaveformWidget {
	if src == nil {
		panic("audio: Waveform.BindClip requires a non-nil source")
	}
	w.cfg.clipBind = src
	return w
}

// Range displays only frames in [from, to). Pass to <= from to show all frames.
func (w *WaveformWidget) Range(from, to int64) *WaveformWidget {
	w.cfg.frameRange = FrameRange{From: from, To: to}
	return w
}

// BindRange follows a reactive FrameRange for interactive zooming and panning.
func (w *WaveformWidget) BindRange(src ggui.Source[FrameRange]) *WaveformWidget {
	if src == nil {
		panic("audio: Waveform.BindRange requires a non-nil source")
	}
	w.cfg.frameRangeBind = src
	return w
}

// Channel selects which channel to draw (peaks.Mix by default, or 0/1).
func (w *WaveformWidget) Channel(ch int) *WaveformWidget {
	w.cfg.channel = ch
	w.cfg.splitStereo = false
	return w
}

// SplitStereo draws left and right channels in upper and lower lanes when the
// waveform has two channels.
func (w *WaveformWidget) SplitStereo() *WaveformWidget {
	w.cfg.splitStereo = true
	return w
}

// ShowRMS toggles the inner RMS energy overlay inside the min/max envelope
// (enabled by default).
func (w *WaveformWidget) ShowRMS(on bool) *WaveformWidget {
	w.cfg.showRMS = on
	return w
}

// BarWidth sets the logical width of each bar and the gap between bars.
// Set gap to 0 for a continuous filled envelope.
func (w *WaveformWidget) BarWidth(width, gap float64) *WaveformWidget {
	if width > 0 {
		w.cfg.barWidth = width
	}
	w.cfg.barGap = max(0, gap)
	return w
}

// Period sets the ggui.Paced refresh interval while live peaks grow or play.
func (w *WaveformWidget) Period(d time.Duration) *WaveformWidget {
	if d <= 0 {
		d = defaultWaveformPeriod
	}
	w.cfg.period = d
	return w
}

// Width sets a preferred logical width.
func (w *WaveformWidget) Width(width float64) *WaveformWidget {
	w.cfg.width = max(0, width)
	return w
}

// Height sets a preferred logical height (default 64).
func (w *WaveformWidget) Height(height float64) *WaveformWidget {
	w.cfg.height = max(0, height)
	return w
}

// Size sets preferred logical width and height.
func (w *WaveformWidget) Size(width, height float64) *WaveformWidget {
	w.cfg.width = max(0, width)
	w.cfg.height = max(0, height)
	return w
}

// Radius sets the background container corner radius.
func (w *WaveformWidget) Radius(r float64) *WaveformWidget {
	w.cfg.radius = max(0, r)
	w.cfg.radiusOk = true
	return w
}

// Color sets the unplayed / primary waveform color.
func (w *WaveformWidget) Color(c color.Color) *WaveformWidget {
	w.cfg.color = c
	return w
}

// PlayedColor sets the color of bars to the left of the playhead.
func (w *WaveformWidget) PlayedColor(c color.Color) *WaveformWidget {
	w.cfg.playedColor = c
	return w
}

// PlayheadColor sets the vertical playhead cursor color.
func (w *WaveformWidget) PlayheadColor(c color.Color) *WaveformWidget {
	w.cfg.playheadColor = c
	return w
}

// Background sets the container fill color (defaults to Theme.Card).
func (w *WaveformWidget) Background(c color.Color) *WaveformWidget {
	w.cfg.background = c
	return w
}

// Disabled prevents pointer and keyboard seeking while true.
func (w *WaveformWidget) Disabled(v bool) *WaveformWidget {
	w.cfg.disabled = v
	return w
}

// BindDisabled follows a reactive disabled flag.
func (w *WaveformWidget) BindDisabled(src ggui.Source[bool]) *WaveformWidget {
	if src == nil {
		panic("audio: Waveform.BindDisabled requires a non-nil source")
	}
	w.cfg.disabledBind = src
	return w
}

// Name sets the accessibility name for Probe.Find and screen readers.
func (w *WaveformWidget) Name(name string) *WaveformWidget {
	w.cfg.name = name
	return w
}

type clipPeakCacheKey struct {
	clip   *ggau.Clip
	ch     int
	from   int64
	to     int64
	count  int
	frames int
}

type waveformNode struct {
	cfg   *waveformConfig
	inter ggui.Interactive
	theme theme.Theme

	rect      ggui.Rect
	dragging  bool
	dragFrac  float64 // global [0, 1] fraction while scrubbing
	lastFrac  float64 // last painted global [0, 1] fraction
	lastTotal int64
	lastFrom  int64
	lastTo    int64

	// Reusable per-mount scratch buffers for zero-allocation steady-state paint.
	bufL   []peaks.Peak
	bufR   []peaks.Peak
	rawBuf []float32

	// Per-lane cached clip peak reductions so steady-state playhead repaints
	// do not re-scan raw PCM on every frame.
	clipCacheL      clipPeakCacheKey
	clipCacheLValid bool
	clipCacheR      clipPeakCacheKey
	clipCacheRValid bool
}

func (n *waveformNode) interactive() bool {
	return n.cfg.ctrl != nil || n.cfg.onSeek != nil
}

func (n *waveformNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.Present()
	n.inter.Sync()
	if n.inter.IsInert() {
		n.dragging = false
		n.inter.Pressed = false
	}
	n.theme = theme.Of(lc.Env())
	w := n.cfg.width
	if w == 0 {
		if !math.IsInf(c.MaxW, 0) && c.MaxW > 0 {
			w = c.MaxW
		} else {
			w = defaultWaveformWidth
		}
	}
	h := n.cfg.height
	if h == 0 {
		h = defaultWaveformHeight
	}
	return c.Constrain(ggui.Sz(w, h))
}

func (n *waveformNode) Paint(pc *ggui.Paint) {
	dst, r := pc.Canvas(), pc.Rect()
	n.rect = r
	if !(r.Size.W > 0) || !(r.Size.H > 0) {
		return
	}
	t := theme.Of(pc.Env())

	pk := n.cfg.peaks
	if n.cfg.peaksBind != nil {
		pk = pc.Get(n.cfg.peaksBind)
	}
	clip := n.cfg.clip
	if n.cfg.clipBind != nil {
		clip = pc.Get(n.cfg.clipBind)
	}
	fr := n.cfg.frameRange
	if n.cfg.frameRangeBind != nil {
		fr = pc.Get(n.cfg.frameRangeBind)
	}

	// Determine playhead progress and pacing.
	hasPlayhead := false
	prog := 0.0
	if n.cfg.ctrl != nil {
		hasPlayhead = true
		prog = pc.Get(n.cfg.ctrl.Progress())
	} else if n.cfg.progressBind != nil {
		hasPlayhead = true
		prog = clamp01(pc.Get(n.cfg.progressBind))
	}
	if n.dragging {
		hasPlayhead = true
		prog = n.dragFrac
	}
	n.lastFrac = prog

	// Keep live-growing waveforms (recording or background peaks.Build)
	// refreshing via ggui.Paced while visible.
	if pk != nil && !pk.Complete() {
		ggui.Paced(n.cfg.period)
	}

	// Determine total frame count and visible [from, to) range.
	var total int64
	var channels int
	if pk != nil {
		total = pk.Frames()
		channels = pk.Format().Channels
	}
	if clip != nil {
		if cf := int64(clip.Frames()); cf > total {
			total = cf
		}
		if channels == 0 {
			channels = clip.Format().Channels
		}
	}
	from, to := int64(0), total
	if fr.To > fr.From {
		from = max(0, fr.From)
		to = fr.To
		if total > 0 && to > total {
			to = total
		}
		if from > to {
			from = to
		}
	}
	n.lastTotal, n.lastFrom, n.lastTo = total, from, to

	rad := t.RadiusSm
	if n.cfg.radiusOk {
		rad = n.cfg.radius
	}
	bg := n.cfg.background
	if bg == nil {
		bg = t.Card
	}
	dst.FillRoundRect(r, rad, bg)
	if t.Border != nil {
		dst.StrokeRoundRect(r, rad, t.BorderWidth, t.Border)
	}

	padX, padY := 4.0, 4.0
	inner := ggui.Rct(
		ggui.Pt(r.Origin.X+padX, r.Origin.Y+padY),
		ggui.Sz(max(0, r.Size.W-2*padX), max(0, r.Size.H-2*padY)),
	)
	if !(inner.Size.W > 0) || !(inner.Size.H > 0) {
		return
	}

	playedCol := n.cfg.playedColor
	if playedCol == nil {
		playedCol = t.Primary
	}
	unplayedCol := n.cfg.color
	if unplayedCol == nil {
		if hasPlayhead {
			unplayedCol = theme.Fade(playedCol, 0.35)
		} else {
			unplayedCol = t.Primary
		}
	}
	if n.inter.IsInert() {
		playedCol = t.Disabled(playedCol)
		unplayedCol = t.Disabled(unplayedCol)
	}

	playheadCol := n.cfg.playheadColor
	if playheadCol == nil {
		playheadCol = t.Fg
	}

	// Compute playhead X inside the visible range.
	playheadX := -1.0
	if hasPlayhead && total > 0 && to > from {
		playFrame := prog * float64(total)
		local := (playFrame - float64(from)) / float64(to-from)
		if local >= 0 && local <= 1 {
			playheadX = inner.Origin.X + local*inner.Size.W
		} else if local > 1 {
			playheadX = inner.Origin.X + inner.Size.W + 1
		}
	}

	barW := max(1.0, n.cfg.barWidth)
	barGap := max(0.0, n.cfg.barGap)
	step := barW + barGap
	numBars := int(math.Floor((inner.Size.W + barGap) / step))
	numBars = max(1, min(numBars, maxWaveformBars))

	split := n.cfg.splitStereo && channels == 2
	if total > 0 && to > from {
		if split {
			laneGap := 2.0
			laneH := (inner.Size.H - laneGap) / 2
			lane0 := ggui.Rct(inner.Origin, ggui.Sz(inner.Size.W, laneH))
			lane1 := ggui.Rct(ggui.Pt(inner.Origin.X, inner.Origin.Y+laneH+laneGap), ggui.Sz(inner.Size.W, laneH))
			n.fillPeaks(pk, clip, 0, from, to, numBars, &n.bufL, &n.clipCacheL, &n.clipCacheLValid)
			n.fillPeaks(pk, clip, 1, from, to, numBars, &n.bufR, &n.clipCacheR, &n.clipCacheRValid)
			n.drawLane(dst, lane0, n.bufL[:numBars], barW, step, hasPlayhead, playheadX, playedCol, unplayedCol, t.Border)
			n.drawLane(dst, lane1, n.bufR[:numBars], barW, step, hasPlayhead, playheadX, playedCol, unplayedCol, t.Border)
		} else {
			ch := n.cfg.channel
			n.fillPeaks(pk, clip, ch, from, to, numBars, &n.bufL, &n.clipCacheL, &n.clipCacheLValid)
			n.drawLane(dst, inner, n.bufL[:numBars], barW, step, hasPlayhead, playheadX, playedCol, unplayedCol, t.Border)
		}
	} else if t.Border != nil {
		// Empty state centerline.
		cy := inner.Origin.Y + inner.Size.H/2
		dst.StrokeLine(ggui.Pt(inner.Origin.X, cy), ggui.Pt(inner.Origin.X+inner.Size.W, cy), 1, theme.Fade(t.Border, 0.5))
	}

	if hasPlayhead && playheadX >= inner.Origin.X && playheadX <= inner.Origin.X+inner.Size.W {
		const cursorW = 2.0
		cx := max(inner.Origin.X, min(playheadX-cursorW/2, inner.Origin.X+inner.Size.W-cursorW))
		dst.FillRoundRect(ggui.Rct(ggui.Pt(cx, inner.Origin.Y), ggui.Sz(cursorW, inner.Size.H)), 1, playheadCol)
	}

	if n.interactive() {
		n.inter.FocusRing(dst, r, rad, t.Ring)
	}
}

func (n *waveformNode) drawLane(
	dst *ggui.Canvas,
	lane ggui.Rect,
	data []peaks.Peak,
	barW, step float64,
	hasPlayhead bool,
	playheadX float64,
	playedCol, unplayedCol, borderCol color.Color,
) {
	if !(lane.Size.W > 0) || !(lane.Size.H > 0) {
		return
	}
	cy := lane.Origin.Y + lane.Size.H/2
	halfH := lane.Size.H / 2
	if borderCol != nil {
		dst.StrokeLine(ggui.Pt(lane.Origin.X, cy), ggui.Pt(lane.Origin.X+lane.Size.W, cy), 1, theme.Fade(borderCol, 0.35))
	}

	for i, p := range data {
		x := lane.Origin.X + float64(i)*step
		if x >= lane.Origin.X+lane.Size.W {
			break
		}
		bw := min(barW, lane.Origin.X+lane.Size.W-x)
		if !(bw > 0) {
			continue
		}

		col := unplayedCol
		if hasPlayhead && x+bw/2 <= playheadX {
			col = playedCol
		}

		topY := cy - float64(clampAmp(p.Max))*halfH
		botY := cy - float64(clampAmp(p.Min))*halfH
		if botY < topY {
			topY, botY = botY, topY
		}
		h := botY - topY
		if h < 1 && (p.Min != 0 || p.Max != 0 || p.RMS != 0) {
			topY = cy - 0.5
			h = 1
		}
		if h > 0 {
			envCol := col
			if n.cfg.showRMS {
				envCol = theme.Fade(col, 0.55)
			}
			dst.FillRect(ggui.Rct(ggui.Pt(x, topY), ggui.Sz(bw, h)), envCol)
		}
		if n.cfg.showRMS && p.RMS > 0 {
			rmsH := float64(clampAmp(p.RMS)) * halfH
			if rmsH < 0.5 {
				rmsH = 0.5
			}
			dst.FillRect(ggui.Rct(ggui.Pt(x, cy-rmsH), ggui.Sz(bw, 2*rmsH)), col)
		}
	}
}

func (n *waveformNode) fillPeaks(pk *peaks.Peaks, clip *ggau.Clip, ch int, from, to int64, count int, dst *[]peaks.Peak, cacheKey *clipPeakCacheKey, cacheValid *bool) {
	if cap(*dst) < count {
		*dst = make([]peaks.Peak, count)
		*cacheValid = false
	}
	out := (*dst)[:count]

	// When zoomed tighter than Peaks.Resolution() and a Clip is supplied, read
	// exact PCM samples directly for crisp sample-level detail.
	framesPerBar := float64(to-from) / float64(count)
	useClip := clip != nil && (pk == nil || framesPerBar < float64(pk.Resolution()))
	if useClip {
		key := clipPeakCacheKey{
			clip:   clip,
			ch:     ch,
			from:   from,
			to:     to,
			count:  count,
			frames: clip.Frames(),
		}
		if *cacheValid && *cacheKey == key {
			return
		}
		n.fillFromClip(clip, ch, from, to, out)
		*cacheKey = key
		*cacheValid = true
		return
	}
	*cacheValid = false
	if pk == nil {
		clear(out)
		return
	}
	pk.Read(out, ch, from, to)
}

func (n *waveformNode) fillFromClip(clip *ggau.Clip, ch int, from, to int64, out []peaks.Peak) {
	clear(out)
	f := clip.Format()
	chans := f.Channels
	if chans < 1 || len(out) == 0 || to <= from {
		return
	}
	span := to - from
	clipFrames := int64(clip.Frames())
	// Read each bar across its full [a, end) span in bounded chunks using the
	// reusable rawBuf so long clips without Peaks are neither truncated at
	// maxChunkFrames nor allocate per bar.
	const maxChunkFrames = 4096
	for i := range out {
		a := from + (int64(i)*span)/int64(len(out))
		b := from + (int64(i+1)*span)/int64(len(out))
		if b <= a {
			b = a + 1
		}
		if a < 0 {
			a = 0
		}
		if a >= clipFrames || b <= a {
			continue
		}
		end := min(b, clipFrames)
		var minV, maxV float32 = math.MaxFloat32, -math.MaxFloat32
		var sumSq float64
		var valid int
		for pos := a; pos < end; {
			need := int(min(end-pos, int64(maxChunkFrames)))
			samplesNeeded := need * chans
			if cap(n.rawBuf) < samplesNeeded {
				n.rawBuf = make([]float32, samplesNeeded)
			}
			buf := n.rawBuf[:samplesNeeded]
			got := clip.ReadFramesAt(buf, int(pos))
			if got <= 0 {
				break
			}
			for fr := range got {
				if ch == peaks.Mix {
					for c := range chans {
						v := buf[fr*chans+c]
						if v != v {
							continue
						}
						if v < minV {
							minV = v
						}
						if v > maxV {
							maxV = v
						}
						sumSq += float64(v) * float64(v)
						valid++
					}
				} else if ch >= 0 && ch < chans {
					v := buf[fr*chans+ch]
					if v != v {
						continue
					}
					if v < minV {
						minV = v
					}
					if v > maxV {
						maxV = v
					}
					sumSq += float64(v) * float64(v)
					valid++
				}
			}
			pos += int64(got)
		}
		if valid > 0 {
			out[i] = peaks.Peak{
				Min: clampAmp(minV),
				Max: clampAmp(maxV),
				RMS: clampAmp(float32(math.Sqrt(sumSq / float64(valid)))),
			}
		}
	}
}

func (n *waveformNode) globalFractionAt(pos ggui.Point) float64 {
	if !(n.rect.Size.W > 0) {
		return 0
	}
	padX := 4.0
	innerW := max(1.0, n.rect.Size.W-2*padX)
	local := clamp01((pos.X - (n.rect.Origin.X + padX)) / innerW)
	if n.lastTotal > 0 && n.lastTo > n.lastFrom {
		frame := float64(n.lastFrom) + local*float64(n.lastTo-n.lastFrom)
		return clamp01(frame / float64(n.lastTotal))
	}
	return local
}

func (n *waveformNode) previewSeek(u ggui.UI, f float64) {
	f = clamp01(f)
	n.dragFrac = f
	n.lastFrac = f
	if n.cfg.ctrl != nil {
		u.Set(n.cfg.ctrl.Progress(), f)
	}
}

func (n *waveformNode) commitSeek(f float64) {
	f = clamp01(f)
	n.lastFrac = f
	if n.cfg.ctrl != nil {
		n.cfg.ctrl.SeekProgress(f)
	}
	if n.cfg.onSeek != nil {
		n.cfg.onSeek(f)
	}
}

func (n *waveformNode) handlePointer(u ggui.UI, ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerCancel {
		n.dragging = false
		if n.cfg.ctrl != nil {
			n.cfg.ctrl.CancelScrub(u)
		}
		return n.inter.Pointer(ev, nil)
	}
	if n.inter.IsInert() || !n.interactive() {
		n.dragging = false
		n.inter.Pressed = false
		return false
	}
	switch ev.Kind {
	case ggui.PointerDown:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		n.dragging = true
		n.previewSeek(u, n.globalFractionAt(ev.Pos))
	case ggui.PointerDrag:
		if n.dragging || n.inter.Pressed {
			n.dragging = true
			n.previewSeek(u, n.globalFractionAt(ev.Pos))
		}
	case ggui.PointerUp:
		if n.dragging || n.inter.Pressed {
			f := n.globalFractionAt(ev.Pos)
			n.dragging = false
			n.commitSeek(f)
		}
	}
	return n.inter.Pointer(ev, nil)
}

func (n *waveformNode) handleKey(u ggui.UI, ev ggui.KeyEvent) bool {
	if n.inter.IsInert() || !n.interactive() || ev.Kind != ggui.KeyPress {
		return false
	}
	step := waveformKeyStep
	if ev.Mods.Shift || ev.Key == ggui.KeyPageUp || ev.Key == ggui.KeyPageDown {
		step = waveformLargeKeyStep
	}
	cur := n.currentFrac(u)
	var next float64
	switch ev.Key {
	case ggui.KeyHome:
		next = 0
	case ggui.KeyEnd:
		next = 1
	case ggui.KeyArrowLeft, ggui.KeyArrowDown, ggui.KeyPageDown:
		next = clamp01(cur - step)
	case ggui.KeyArrowRight, ggui.KeyArrowUp, ggui.KeyPageUp:
		next = clamp01(cur + step)
	default:
		return false
	}
	n.dragging = false
	n.commitSeek(next)
	return true
}

func (n *waveformNode) currentFrac(u ggui.UI) float64 {
	if n.cfg.ctrl != nil {
		return n.cfg.ctrl.storedProgress(u)
	}
	if n.cfg.progressBind != nil {
		return clamp01(u.Peek(n.cfg.progressBind))
	}
	return n.lastFrac
}

func (n *waveformNode) describe() ggui.Semantics {
	name := n.inter.SemanticName()
	if name == "" {
		name = "Waveform"
	}
	if !n.interactive() {
		return ggui.Semantics{
			Role: ggui.RoleImage,
			Name: name,
		}
	}
	now := n.lastFrac
	if n.dragging {
		now = n.dragFrac
	} else if n.cfg.ctrl != nil {
		ggui.RunAction(func(u ggui.UI) { now = n.cfg.ctrl.storedProgress(u) })
	} else if n.cfg.progressBind != nil {
		ggui.RunAction(func(u ggui.UI) { now = clamp01(u.Peek(n.cfg.progressBind)) })
	}
	return ggui.Semantics{
		Role:     ggui.RoleSlider,
		Name:     name,
		Min:      0,
		Max:      1,
		Now:      now,
		Disabled: n.inter.IsInert(),
		Actions:  ggui.ActionIncrement | ggui.ActionDecrement | ggui.ActionSetValue | ggui.ActionFocus,
	}
}

func (n *waveformNode) onAction(a ggui.SemanticsAction) bool {
	if n.inter.IsInert() || !n.interactive() {
		return false
	}
	cur := n.lastFrac
	if n.cfg.ctrl != nil {
		ggui.RunAction(func(u ggui.UI) { cur = n.cfg.ctrl.storedProgress(u) })
	} else if n.cfg.progressBind != nil {
		ggui.RunAction(func(u ggui.UI) { cur = clamp01(u.Peek(n.cfg.progressBind)) })
	}
	switch a.Kind {
	case ggui.ActionIncrement:
		n.commitSeek(cur + waveformKeyStep)
	case ggui.ActionDecrement:
		n.commitSeek(cur - waveformKeyStep)
	case ggui.ActionSetValue:
		n.commitSeek(a.Num)
	default:
		return false
	}
	return true
}

func clampAmp(v float32) float32 {
	if v != v {
		return 0
	}
	if v < -1 {
		return -1
	}
	if v > 1 {
		return 1
	}
	return v
}
