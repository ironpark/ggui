package audio

import (
	"image/color"
	"math"
	"time"

	"github.com/ggstaxx/ggau"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

const (
	defaultMeterPeriod   = 33 * time.Millisecond
	defaultMeterFloorDB  = -60.0
	meterDecayPerSec     = 1.8
	meterHoldDuration    = 600 * time.Millisecond
	meterHoldDecayPerSec = 0.9
	meterSettleEpsilon   = 1e-3
)

// LevelSource provides lock-free audio loudness snapshots.
// *ggau.Engine, *ggau.Recorder, *ggau.Bus, and *RecorderController all
// implement LevelSource directly.
type LevelSource interface {
	Level() ggau.Level
}

// LevelFunc adapts a function such as sess.InputLevel or sess.OutputLevel to
// LevelSource.
type LevelFunc func() ggau.Level

// Level implements LevelSource.
func (f LevelFunc) Level() ggau.Level {
	if f == nil {
		return ggau.Level{}
	}
	return f()
}

type levelMeterConfig struct {
	src        LevelSource
	srcBind    ggui.Source[LevelSource]
	activeBind ggui.Source[bool]

	vertical bool
	mono     bool
	linear   bool
	floorDB  float64
	peakHold bool
	period   time.Duration

	width    float64
	height   float64
	barGap   float64
	radius   float64
	radiusOk bool

	color      color.Color
	warnColor  color.Color
	clipColor  color.Color
	trackColor color.Color
	name       string
}

// LevelMeterWidget displays real-time peak and RMS audio loudness using
// ggui.Paced so hidden or offscreen meters wake zero frames.
// Configure fluent setters before mount.
type LevelMeterWidget struct {
	ggui.CustomWidget
	cfg *levelMeterConfig
}

// LevelMeter constructs a stereo horizontal dB level meter reading from src.
// src may be nil if BindSource will supply it reactively.
func LevelMeter(src LevelSource) *LevelMeterWidget {
	cfg := &levelMeterConfig{
		src:      src,
		floorDB:  defaultMeterFloorDB,
		peakHold: true,
		period:   defaultMeterPeriod,
		barGap:   2,
	}
	w := &LevelMeterWidget{cfg: cfg}
	w.CustomWidget = ggui.Custom(func(m *ggui.Mount) *levelMeterNode {
		n := &levelMeterNode{cfg: cfg}
		m.Handle(ggui.Handlers{
			Describe: n.describe,
		})
		return n
	})
	return w
}

// Key assigns an explicit mount identity key to this meter.
func (w *LevelMeterWidget) Key(k any) *LevelMeterWidget {
	w.CustomWidget = w.CustomWidget.Key(k)
	return w
}

// BindSource follows a reactive LevelSource (such as a dynamically created
// recorder or session).
func (w *LevelMeterWidget) BindSource(src ggui.Source[LevelSource]) *LevelMeterWidget {
	if src == nil {
		panic("audio: LevelMeter.BindSource requires a non-nil source")
	}
	w.cfg.srcBind = src
	return w
}

// BindActive gates pacing on active: when active is false and the meter's
// decay animation has settled to zero, the meter stops scheduling Paced wakes.
func (w *LevelMeterWidget) BindActive(active ggui.Source[bool]) *LevelMeterWidget {
	if active == nil {
		panic("audio: LevelMeter.BindActive requires a non-nil source")
	}
	w.cfg.activeBind = active
	return w
}

// Vertical draws the meter bars growing upward from bottom to top.
func (w *LevelMeterWidget) Vertical() *LevelMeterWidget {
	w.cfg.vertical = true
	return w
}

// Horizontal draws the meter bars growing left to right (the default).
func (w *LevelMeterWidget) Horizontal() *LevelMeterWidget {
	w.cfg.vertical = false
	return w
}

// Stereo displays separate left and right channel bars (the default).
func (w *LevelMeterWidget) Stereo() *LevelMeterWidget {
	w.cfg.mono = false
	return w
}

// Mono merges left and right channels into a single bar.
func (w *LevelMeterWidget) Mono() *LevelMeterWidget {
	w.cfg.mono = true
	return w
}

// Linear switches the meter scale from decibels to linear [0, 1] amplitude.
func (w *LevelMeterWidget) Linear() *LevelMeterWidget {
	w.cfg.linear = true
	return w
}

// Decibels configures a logarithmic dB scale from floorDB (e.g. -60) to 0 dB.
func (w *LevelMeterWidget) Decibels(floorDB float64) *LevelMeterWidget {
	if math.IsNaN(floorDB) || math.IsInf(floorDB, 0) || floorDB >= 0 {
		floorDB = defaultMeterFloorDB
	}
	w.cfg.linear = false
	w.cfg.floorDB = floorDB
	return w
}

// PeakHold toggles the decaying peak-hold indicator tick (enabled by default).
func (w *LevelMeterWidget) PeakHold(on bool) *LevelMeterWidget {
	w.cfg.peakHold = on
	return w
}

// Period sets the ggui.Paced refresh interval (default 33 ms / ~30 fps).
func (w *LevelMeterWidget) Period(d time.Duration) *LevelMeterWidget {
	if d <= 0 {
		d = defaultMeterPeriod
	}
	w.cfg.period = d
	return w
}

// Width sets a preferred logical width.
func (w *LevelMeterWidget) Width(width float64) *LevelMeterWidget {
	w.cfg.width = max(0, width)
	return w
}

// Height sets a preferred logical height.
func (w *LevelMeterWidget) Height(height float64) *LevelMeterWidget {
	w.cfg.height = max(0, height)
	return w
}

// Size sets both preferred logical width and height.
func (w *LevelMeterWidget) Size(width, height float64) *LevelMeterWidget {
	w.cfg.width = max(0, width)
	w.cfg.height = max(0, height)
	return w
}

// BarGap sets the logical gap between stereo channel bars.
func (w *LevelMeterWidget) BarGap(gap float64) *LevelMeterWidget {
	w.cfg.barGap = max(0, gap)
	return w
}

// Radius sets the bar corner radius.
func (w *LevelMeterWidget) Radius(r float64) *LevelMeterWidget {
	w.cfg.radius = max(0, r)
	w.cfg.radiusOk = true
	return w
}

// Color sets the normal-range bar color (defaults to Theme.Primary).
func (w *LevelMeterWidget) Color(c color.Color) *LevelMeterWidget {
	w.cfg.color = c
	return w
}

// WarnColor sets the high-level warning tint above -12 dB (or 0.8 linear).
func (w *LevelMeterWidget) WarnColor(c color.Color) *LevelMeterWidget {
	w.cfg.warnColor = c
	return w
}

// ClipColor sets the clipping tint near 0 dB (defaults to Theme.Destructive).
func (w *LevelMeterWidget) ClipColor(c color.Color) *LevelMeterWidget {
	w.cfg.clipColor = c
	return w
}

// TrackColor sets the unfilled track background color (defaults to Theme.Muted).
func (w *LevelMeterWidget) TrackColor(c color.Color) *LevelMeterWidget {
	w.cfg.trackColor = c
	return w
}

// Name sets the accessibility name for Probe.Find and screen readers.
func (w *LevelMeterWidget) Name(name string) *LevelMeterWidget {
	w.cfg.name = name
	return w
}

type levelMeterNode struct {
	cfg *levelMeterConfig

	theme theme.Theme

	lastAt   time.Time
	dispPeak [2]float64
	dispRMS  [2]float64
	holdVal  [2]float64
	holdAt   [2]time.Time
	lastRaw  float64
	lastSrc  LevelSource
}

func (n *levelMeterNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.Present()
	n.theme = theme.Of(lc.Env())
	w, h := n.cfg.width, n.cfg.height
	if n.cfg.vertical {
		if w == 0 {
			if n.cfg.mono {
				w = 8
			} else {
				w = 14
			}
		}
		if h == 0 {
			if !math.IsInf(c.MaxH, 0) && c.MaxH > 0 {
				h = min(c.MaxH, 120)
			} else {
				h = 120
			}
		}
	} else {
		if w == 0 {
			if !math.IsInf(c.MaxW, 0) && c.MaxW > 0 {
				w = c.MaxW
			} else {
				w = 160
			}
		}
		if h == 0 {
			if n.cfg.mono {
				h = 8
			} else {
				h = 14
			}
		}
	}
	return c.Constrain(ggui.Sz(w, h))
}

func (n *levelMeterNode) Paint(pc *ggui.Paint) {
	dst, r := pc.Canvas(), pc.Rect()
	if !(r.Size.W > 0) || !(r.Size.H > 0) {
		return
	}
	t := theme.Of(pc.Env())

	src := n.cfg.src
	if n.cfg.srcBind != nil {
		src = pc.Get(n.cfg.srcBind)
	}
	n.lastSrc = src
	active := true
	if n.cfg.activeBind != nil {
		active = pc.Get(n.cfg.activeBind)
	}

	rawPeak, rawRMS, maxRaw := n.sample(src)
	n.lastRaw = maxRaw

	wantPace := active || maxRaw > 0 || n.stillDecaying()
	var now time.Time
	if wantPace {
		now = ggui.Paced(n.cfg.period)
	} else {
		now = ggui.FrameTime()
	}

	// Only step decay once per distinct frame timestamp so Describe, Paint,
	// and Probe.Strict reference passes draw identical frames.
	n.step(now, rawPeak, rawRMS)

	trackCol := n.cfg.trackColor
	if trackCol == nil {
		trackCol = t.Muted
	}
	baseCol := n.cfg.color
	if baseCol == nil {
		baseCol = t.Primary
	}
	warnCol := n.cfg.warnColor
	if warnCol == nil {
		warnCol = color.NRGBA{R: 234, G: 179, B: 8, A: 255}
	}
	clipCol := n.cfg.clipColor
	if clipCol == nil {
		clipCol = t.Destructive
	}
	rad := t.RadiusXs
	if n.cfg.radiusOk {
		rad = n.cfg.radius
	}

	channels := 2
	if n.cfg.mono {
		channels = 1
	}
	gap := n.cfg.barGap
	if channels == 1 {
		gap = 0
	}

	for ch := range channels {
		bar := n.channelRect(r, ch, channels, gap)
		if !(bar.Size.W > 0) || !(bar.Size.H > 0) {
			continue
		}
		barRad := min(rad, min(bar.Size.W, bar.Size.H)/2)
		dst.FillRoundRect(bar, barRad, trackCol)

		pk := n.dispPeak[ch]
		rms := min(n.dispRMS[ch], pk)
		if pk > 0 {
			fillCol := n.barColor(pk, baseCol, warnCol, clipCol)
			dst.FillRoundRect(n.fillRect(bar, pk), barRad, theme.Fade(fillCol, 0.55))
		}
		if rms > 0 {
			rmsCol := n.barColor(rms, baseCol, warnCol, clipCol)
			dst.FillRoundRect(n.fillRect(bar, rms), barRad, rmsCol)
		}
		if n.cfg.peakHold && n.holdVal[ch] > meterSettleEpsilon {
			holdCol := baseCol
			if n.holdVal[ch] >= 0.95 {
				holdCol = clipCol
			} else if n.holdVal[ch] >= 0.80 {
				holdCol = warnCol
			}
			dst.FillRect(n.tickRect(bar, n.holdVal[ch]), holdCol)
		}
	}
}

func (n *levelMeterNode) step(now time.Time, rawPeak, rawRMS [2]float64) {
	var dt float64
	if !now.IsZero() && !n.lastAt.IsZero() {
		if now.Equal(n.lastAt) {
			return
		}
		if d := now.Sub(n.lastAt).Seconds(); d > 0 {
			dt = min(d, 0.5)
		}
	}
	if !now.IsZero() {
		n.lastAt = now
	}
	for ch := range 2 {
		if rawPeak[ch] >= n.dispPeak[ch] {
			n.dispPeak[ch] = rawPeak[ch]
		} else if dt > 0 {
			n.dispPeak[ch] = max(rawPeak[ch], n.dispPeak[ch]-meterDecayPerSec*dt)
			if n.dispPeak[ch] < meterSettleEpsilon && rawPeak[ch] == 0 {
				n.dispPeak[ch] = 0
			}
		}
		if rawRMS[ch] >= n.dispRMS[ch] {
			n.dispRMS[ch] = rawRMS[ch]
		} else if dt > 0 {
			n.dispRMS[ch] = max(rawRMS[ch], n.dispRMS[ch]-meterDecayPerSec*dt)
			if n.dispRMS[ch] < meterSettleEpsilon && rawRMS[ch] == 0 {
				n.dispRMS[ch] = 0
			}
		}
		if n.cfg.peakHold {
			if rawPeak[ch] >= n.holdVal[ch] {
				n.holdVal[ch] = rawPeak[ch]
				if !now.IsZero() {
					n.holdAt[ch] = now
				}
			} else if dt > 0 && (now.IsZero() || n.holdAt[ch].IsZero() || now.Sub(n.holdAt[ch]) >= meterHoldDuration) {
				n.holdVal[ch] = max(n.dispPeak[ch], n.holdVal[ch]-meterHoldDecayPerSec*dt)
				if n.holdVal[ch] < meterSettleEpsilon && rawPeak[ch] == 0 {
					n.holdVal[ch] = 0
				}
			}
		}
	}
}

func (n *levelMeterNode) stillDecaying() bool {
	for ch := range 2 {
		if n.dispPeak[ch] > meterSettleEpsilon || n.dispRMS[ch] > meterSettleEpsilon {
			return true
		}
		if n.cfg.peakHold && n.holdVal[ch] > meterSettleEpsilon {
			return true
		}
	}
	return false
}

func (n *levelMeterNode) normalize(v float32) float64 {
	f := float64(v)
	if math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return 0
	}
	if f > 1 {
		f = 1
	}
	if n.cfg.linear {
		return f
	}
	db := 20 * math.Log10(f)
	if db <= n.cfg.floorDB {
		return 0
	}
	return clamp01((db - n.cfg.floorDB) / (-n.cfg.floorDB))
}

func (n *levelMeterNode) barColor(level float64, base, warn, clip color.Color) color.Color {
	if level >= 0.95 {
		return clip
	}
	if level >= 0.80 {
		return warn
	}
	return base
}

func (n *levelMeterNode) channelRect(r ggui.Rect, ch, count int, gap float64) ggui.Rect {
	if count <= 1 {
		return r
	}
	if n.cfg.vertical {
		w := (r.Size.W - gap*float64(count-1)) / float64(count)
		return ggui.Rct(ggui.Pt(r.Origin.X+float64(ch)*(w+gap), r.Origin.Y), ggui.Sz(w, r.Size.H))
	}
	h := (r.Size.H - gap*float64(count-1)) / float64(count)
	return ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+float64(ch)*(h+gap)), ggui.Sz(r.Size.W, h))
}

func (n *levelMeterNode) fillRect(bar ggui.Rect, frac float64) ggui.Rect {
	frac = clamp01(frac)
	if n.cfg.vertical {
		h := bar.Size.H * frac
		return ggui.Rct(ggui.Pt(bar.Origin.X, bar.Origin.Y+bar.Size.H-h), ggui.Sz(bar.Size.W, h))
	}
	return ggui.Rct(bar.Origin, ggui.Sz(bar.Size.W*frac, bar.Size.H))
}

func (n *levelMeterNode) tickRect(bar ggui.Rect, frac float64) ggui.Rect {
	const thick = 2.0
	frac = clamp01(frac)
	if n.cfg.vertical {
		y := bar.Origin.Y + bar.Size.H*(1-frac)
		y = max(bar.Origin.Y, min(y, bar.Origin.Y+bar.Size.H-thick))
		return ggui.Rct(ggui.Pt(bar.Origin.X, y), ggui.Sz(bar.Size.W, thick))
	}
	x := bar.Origin.X + bar.Size.W*frac - thick
	x = max(bar.Origin.X, min(x, bar.Origin.X+bar.Size.W-thick))
	return ggui.Rct(ggui.Pt(x, bar.Origin.Y), ggui.Sz(thick, bar.Size.H))
}

func (n *levelMeterNode) sample(src LevelSource) (rawPeak, rawRMS [2]float64, maxRaw float64) {
	var lvl ggau.Level
	if src != nil {
		lvl = src.Level()
	}
	rawPeak = [2]float64{
		n.normalize(lvl.Peak[0]),
		n.normalize(lvl.Peak[1]),
	}
	rawRMS = [2]float64{
		n.normalize(lvl.RMS[0]),
		n.normalize(lvl.RMS[1]),
	}
	if n.cfg.mono {
		p := max(rawPeak[0], rawPeak[1])
		rms := max(rawRMS[0], rawRMS[1])
		rawPeak[0], rawPeak[1] = p, p
		rawRMS[0], rawRMS[1] = rms, rms
	}
	return rawPeak, rawRMS, max(rawPeak[0], rawPeak[1])
}

func (n *levelMeterNode) describe() ggui.Semantics {
	name := n.cfg.name
	if name == "" {
		name = "Audio level"
	}
	// Keep meter semantics stable across 30 fps Paced partial repaints so
	// assistive technologies are not flooded with per-frame level churn.
	return ggui.Semantics{
		Role: ggui.RoleProgress,
		Name: name,
	}
}
