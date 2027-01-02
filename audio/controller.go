package audio

import (
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ggstaxx/ggau"
	"github.com/ironpark/ggui"
)

const defaultPollInterval = 50 * time.Millisecond

// Controller bridges a *ggau.Player to ggui reactive state and actions.
//
// Typical usage inside a component:
//
//	track := audio.NewController(b, eng, src)
//	ui.Button("Play", track.Toggle)
//	ui.Slider(track.Progress(), 0, 1).Step(0).OnCommit(track.SeekProgress)
//
// Progress updates are paced through ggui.Paced while playing and visible, so
// off-screen or paused players wake zero frames. Dragging a bound slider shows
// the preview position without fighting playback and performs a single seek on
// OnCommit.
type Controller struct {
	eng          *ggau.Engine
	player       *ggau.Player
	port         ggui.Port
	ownsPlayer   bool
	pollInterval time.Duration

	state       *ggui.StateValue[ggau.PlayerState]
	playing     ggui.Source[bool]
	position    *ggui.StateValue[time.Duration]
	duration    *ggui.StateValue[time.Duration]
	hasDuration *ggui.StateValue[bool]
	canSeek     *ggui.StateValue[bool]
	progress    *ggui.StateValue[float64]
	errVal      *ggui.StateValue[error]
	blocked     *ggui.StateValue[bool]
	volume      *ggui.StateValue[float64]
	muted       *ggui.StateValue[bool]
	loop        *ggui.StateValue[bool]

	progressBind ggui.Binding[float64]
	volumeBind   ggui.Binding[float64]
	mutedBind    ggui.Binding[bool]
	loopBind     ggui.Binding[bool]

	// UI-thread-only scrubbing and pacing snapshot state.
	scrubbing  bool
	lastSyncAt time.Time
	snapAt     time.Time
	snapPos    time.Duration
	snapDur    time.Duration
	snapHasDur bool
	snapProg   float64

	syncQueued atomic.Bool
	closed     atomic.Bool
	cleanupFn  func()
	closeOnce  sync.Once
}

// NewController creates a *ggau.Player on eng for src and returns a Controller
// bound to b's mount lifetime. When b unmounts, subscriptions are detached
// immediately and the player is closed off the UI thread.
func NewController(b ggui.Build, eng *ggau.Engine, src ggau.Source, opts ...ggau.PlayerOption) *Controller {
	if eng == nil {
		panic("audio: NewController requires a non-nil *ggau.Engine")
	}
	var c *Controller
	var stateMu sync.Mutex
	var pendingState []ggau.PlayerState

	onState := ggau.OnState(func(st ggau.PlayerState) {
		stateMu.Lock()
		ctrl := c
		if ctrl == nil {
			pendingState = append(pendingState, st)
			stateMu.Unlock()
			return
		}
		stateMu.Unlock()
		ctrl.postPlayerState(st)
	})
	allOpts := make([]ggau.PlayerOption, 0, len(opts)+1)
	allOpts = append(allOpts, opts...)
	allOpts = append(allOpts, onState)

	player := eng.NewPlayer(src, allOpts...)
	ctrl := newController(b.Port(), eng, player, true)

	stateMu.Lock()
	c = ctrl
	buffered := pendingState
	pendingState = nil
	stateMu.Unlock()
	for _, st := range buffered {
		ctrl.postPlayerState(st)
	}

	b.OnCleanup(func() {
		ctrl.dispose(true)
	})
	return ctrl
}

// AttachController binds an existing *ggau.Player to b's mount lifetime
// without taking ownership of the player. Unmounting b detaches subscriptions
// but leaves player running (useful for app-wide or session players).
func AttachController(b ggui.Build, eng *ggau.Engine, player *ggau.Player) *Controller {
	ctrl, cleanup := AttachPlayer(b.Port(), eng, player)
	b.OnCleanup(cleanup)
	return ctrl
}

// AttachPlayer binds an existing *ggau.Player to port without taking ownership
// of the player. eng may be nil if engine-level StreamError/Blocked tracking
// is not needed (for example, when attaching to a session player).
func AttachPlayer(port ggui.Port, eng *ggau.Engine, player *ggau.Player) (*Controller, ggui.Cleanup) {
	if player == nil {
		panic("audio: AttachPlayer requires a non-nil *ggau.Player")
	}
	ctrl := newController(port, eng, player, false)
	return ctrl, func() {
		ctrl.dispose(false)
	}
}

func newController(port ggui.Port, eng *ggau.Engine, player *ggau.Player, owns bool) *Controller {
	dur, hasDur := player.Duration()
	pos := player.Position()
	initProg := progressRatio(pos, dur, hasDur)
	st := player.State()

	c := &Controller{
		eng:          eng,
		player:       player,
		port:         port,
		ownsPlayer:   owns,
		pollInterval: defaultPollInterval,
		state:        ggui.State(st),
		position:     ggui.State(pos),
		duration:     ggui.State(dur),
		hasDuration:  ggui.State(hasDur),
		canSeek:      ggui.State(player.CanSeek()),
		progress:     ggui.State(initProg),
		errVal:       ggui.State(player.Err()).WithEqual(errorEqual),
		blocked:      ggui.State(false),
		volume:       ggui.State(player.Volume()),
		muted:        ggui.State(player.Muted()),
		loop:         ggui.State(player.Loop()),
	}
	c.playing = ggui.Map(c.state, func(s ggau.PlayerState) bool { return s == ggau.Playing })

	progress := ggui.Bind(
		func(r ggui.Read) float64 {
			stored := r.Get(c.progress)
			curState := r.Get(c.state)
			if curState == ggau.Playing && !c.scrubbing {
				return c.pulseProgress(stored)
			}
			return stored
		},
		func(u ggui.UI, v float64) {
			v = clamp01(v)
			c.scrubbing = true
			u.Set(c.progress, v)
			if dur, ok := c.player.Duration(); ok && dur > 0 {
				u.Set(c.position, time.Duration(v*float64(dur)))
			}
		},
	)
	c.progressBind = &progressBinding{Binding: progress, controller: c}
	c.volumeBind = ggui.Bind(
		func(r ggui.Read) float64 { return r.Get(c.volume) },
		func(u ggui.UI, v float64) {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return
			}
			if v < 0 {
				v = 0
			}
			c.player.SetVolume(v)
			u.Set(c.volume, c.player.Volume())
		},
	)
	c.mutedBind = ggui.Bind(
		func(r ggui.Read) bool { return r.Get(c.muted) },
		func(u ggui.UI, m bool) {
			c.player.SetMuted(m)
			u.Set(c.muted, c.player.Muted())
		},
	)
	c.loopBind = ggui.Bind(
		func(r ggui.Read) bool { return r.Get(c.loop) },
		func(u ggui.UI, on bool) {
			c.player.SetLoop(on)
			u.Set(c.loop, c.player.Loop())
		},
	)

	var unsub func()
	if eng != nil {
		unsub = eng.Subscribe(func(ev ggau.Event) {
			switch e := ev.(type) {
			case ggau.StreamError:
				if e.Origin != eng {
					return
				}
				err := e.Err
				blocked := errors.Is(err, ggau.ErrBlocked)
				c.port.Post(func(u ggui.UI) {
					u.Set(c.blocked, blocked)
					if err != nil {
						u.Set(c.errVal, err)
					}
				})
			case ggau.DeviceLost:
				if e.Origin != eng {
					return
				}
				err := e.Err
				c.port.Post(func(u ggui.UI) {
					if err != nil {
						u.Set(c.errVal, err)
					}
					c.Sync(u)
				})
			case ggau.StreamReopened:
				if e.Origin != eng {
					return
				}
				c.port.Post(func(u ggui.UI) {
					u.Set(c.blocked, false)
					if errors.Is(u.Peek(c.errVal), ggau.ErrBlocked) {
						u.Set(c.errVal, nil)
					}
				})
			}
		})
	}

	// Watch Done() for attached players (or sources that end without OnState).
	stopDone := make(chan struct{})
	doneCh := player.Done()
	go func() {
		select {
		case <-doneCh:
			c.postPlayerState(player.State())
		case <-stopDone:
		}
	}()

	c.cleanupFn = func() {
		close(stopDone)
		if unsub != nil {
			unsub()
		}
	}
	return c
}

// SetPollInterval adjusts how often playing position/progress signals refresh
// while visible. Zero restores the default (50 ms).
func (c *Controller) SetPollInterval(d time.Duration) *Controller {
	if d <= 0 {
		d = defaultPollInterval
	}
	c.pollInterval = d
	return c
}

// Player returns the underlying *ggau.Player.
func (c *Controller) Player() *ggau.Player { return c.player }

// State returns the reactive ggau.PlayerState.
func (c *Controller) State() ggui.Source[ggau.PlayerState] { return c.state }

// Playing reports whether the player is currently playing.
func (c *Controller) Playing() ggui.Source[bool] { return c.playing }

// Position returns the player's current playback position (or scrub preview
// while a bound slider is being dragged).
func (c *Controller) Position() ggui.Source[time.Duration] { return c.position }

// Duration returns the source's known duration, or 0 if unknown.
func (c *Controller) Duration() ggui.Source[time.Duration] { return c.duration }

// HasDuration reports whether the source's total duration is known.
func (c *Controller) HasDuration() ggui.Source[bool] { return c.hasDuration }

// CanSeek reports whether the source supports seeking.
func (c *Controller) CanSeek() ggui.Source[bool] { return c.canSeek }

// Err returns the player's terminal error or latest output stream error.
func (c *Controller) Err() ggui.Source[error] { return c.errVal }

// Blocked reports whether playback was blocked by the platform (such as
// browser autoplay policy). Call Play or Toggle from a user gesture to retry.
func (c *Controller) Blocked() ggui.Source[bool] { return c.blocked }

type progressBinding struct {
	ggui.Binding[float64]
	controller *Controller
}

func (b *progressBinding) CancelEdit(u ggui.UI) { b.controller.CancelScrub(u) }

// CancelScrub ends the preview without seeking and resumes playhead updates.
func (c *Controller) CancelScrub(u ggui.UI) {
	c.scrubbing = false
	if !c.closed.Load() {
		c.Sync(u)
	}
}

// Progress returns a [0, 1] two-way binding suitable for ui.Slider:
//
//	ui.Slider(track.Progress(), 0, 1).Step(0).OnCommit(track.SeekProgress)
func (c *Controller) Progress() ggui.Binding[float64] { return c.progressBind }

func (c *Controller) storedProgress(u ggui.UI) float64 {
	return clamp01(u.Peek(c.progress))
}

// Volume returns a two-way binding synced with the player's volume.
func (c *Controller) Volume() ggui.Binding[float64] { return c.volumeBind }

// Muted returns a two-way binding synced with the player's mute state.
func (c *Controller) Muted() ggui.Binding[bool] { return c.mutedBind }

// Loop returns a two-way binding synced with the player's loop state.
func (c *Controller) Loop() ggui.Binding[bool] { return c.loopBind }

// Play starts or resumes playback (restarting from 0 if the source ended and
// is seekable). It clears any prior Blocked flag for browser retry-on-gesture.
func (c *Controller) Play(u ggui.UI) {
	if c.closed.Load() {
		return
	}
	u.Set(c.blocked, false)
	if errors.Is(u.Peek(c.errVal), ggau.ErrBlocked) {
		u.Set(c.errVal, nil)
	}
	c.player.Play()
	c.Sync(u)
}

// Pause pauses playback.
func (c *Controller) Pause(u ggui.UI) {
	if c.closed.Load() {
		return
	}
	c.player.Pause()
	c.Sync(u)
}

// Toggle pauses when playing and plays otherwise.
func (c *Controller) Toggle(u ggui.UI) {
	if c.closed.Load() {
		return
	}
	if c.player.State() == ggau.Playing {
		c.Pause(u)
	} else {
		c.Play(u)
	}
}

// Seek seeks the player to d and updates position/progress signals immediately.
func (c *Controller) Seek(u ggui.UI, d time.Duration) error {
	if c.closed.Load() {
		return ggau.ErrClosed
	}
	c.scrubbing = false
	if d < 0 {
		d = 0
	}
	err := c.player.Seek(d)
	if err != nil {
		u.Set(c.errVal, err)
		return err
	}
	c.Sync(u)
	return nil
}

// SeekProgress seeks to a normalized progress fraction in [0, 1]. Its
// signature matches ui.Slider.OnCommit directly.
func (c *Controller) SeekProgress(fraction float64) {
	if c.closed.Load() {
		return
	}
	f := clamp01(fraction)
	c.scrubbing = false
	dur, ok := c.player.Duration()
	var err error
	if ok && dur > 0 {
		target := time.Duration(math.Round(f * float64(dur)))
		err = c.player.Seek(target)
	}
	ggui.RunAction(func(u ggui.UI) {
		if err != nil {
			u.Set(c.errVal, err)
		}
		c.Sync(u)
	})
}

// FadeTo fades the player's volume to v over d and updates Volume().
func (c *Controller) FadeTo(u ggui.UI, v float64, d time.Duration) {
	if c.closed.Load() || math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	if v < 0 {
		v = 0
	}
	c.player.FadeTo(v, d)
	u.Set(c.volume, c.player.Volume())
}

// Sync copies the player's latest state, position, duration, progress, and
// terminal error into UI signals.
func (c *Controller) Sync(u ggui.UI) {
	st := c.player.State()
	dur, hasDur := c.player.Duration()
	pos := c.player.Position()
	if st == ggau.Ended && hasDur && dur > 0 {
		pos = dur
	}
	u.Set(c.state, st)
	u.Set(c.duration, dur)
	u.Set(c.hasDuration, hasDur)
	if !c.scrubbing {
		u.Set(c.position, pos)
		u.Set(c.progress, progressRatio(pos, dur, hasDur))
	}
	if err := c.player.Err(); err != nil && !errors.Is(err, ggau.ErrClosed) {
		u.Set(c.errVal, err)
	}
	c.lastSyncAt = ggui.FrameTime()
	c.snapAt = c.lastSyncAt
	c.snapPos = pos
	c.snapDur = dur
	c.snapHasDur = hasDur
	c.snapProg = progressRatio(pos, dur, hasDur)
}

// Close detaches subscriptions and closes the underlying player off the UI
// thread.
func (c *Controller) Close(u ggui.UI) {
	c.dispose(true)
	u.Set(c.state, ggau.Closed)
}

// Ticker returns an invisible zero-size widget that keeps Position, Duration,
// and Progress refreshed at the controller's poll interval while playing and
// visible. Include Ticker when displaying Position/Duration text without a
// bound Slider or Waveform.
func (c *Controller) Ticker() ggui.Widget {
	return ggui.Leaf(
		func(lc *ggui.Layout, cstr ggui.Constraints) ggui.Size {
			return cstr.Constrain(ggui.Sz(0, 0))
		},
		func(pc *ggui.Paint) {
			if pc.Get(c.state) == ggau.Playing {
				_ = c.pulseProgress(pc.Get(c.progress))
			}
		},
	)
}

// pulseProgress paces visible widgets at c.pollInterval and returns a
// frame-stable progress snapshot so Probe.Strict and multiple widgets in the
// same frame observe identical values.
func (c *Controller) pulseProgress(fallback float64) float64 {
	if c.closed.Load() {
		return fallback
	}
	now := ggui.Paced(c.pollInterval)
	if c.lastSyncAt.IsZero() {
		c.lastSyncAt = now
	}
	// Cache the player snapshot for the current frame instant so incremental
	// and Probe.Strict full passes in the same frame draw identically.
	if now.IsZero() || !now.Equal(c.snapAt) {
		dur, hasDur := c.player.Duration()
		pos := c.player.Position()
		c.snapAt = now
		c.snapPos = pos
		c.snapDur = dur
		c.snapHasDur = hasDur
		c.snapProg = progressRatio(pos, dur, hasDur)
	}
	// Post a coalesced state sync as soon as playback leaves Playing (e.g.,
	// reached Ended) or once pollInterval has elapsed since the last sync,
	// preventing continuous frame wakeups between paced ticks.
	if c.player.State() != ggau.Playing || (!now.IsZero() && now.Sub(c.lastSyncAt) >= c.pollInterval) {
		if c.syncQueued.CompareAndSwap(false, true) {
			c.port.Post(func(u ggui.UI) {
				c.syncQueued.Store(false)
				if !c.closed.Load() {
					c.Sync(u)
				}
			})
		}
	}
	return c.snapProg
}

func (c *Controller) postPlayerState(st ggau.PlayerState) {
	if c.closed.Load() {
		return
	}
	c.port.Post(func(u ggui.UI) {
		if c.closed.Load() {
			return
		}
		if st == ggau.Ended || st == ggau.Closed {
			c.scrubbing = false
		}
		c.Sync(u)
	})
}

func (c *Controller) dispose(closePlayer bool) {
	c.closeOnce.Do(func() {
		c.closed.Store(true)
		if c.cleanupFn != nil {
			c.cleanupFn()
		}
		if closePlayer {
			p := c.player
			go func() {
				_ = p.Close()
			}()
		}
	})
}

func progressRatio(pos, dur time.Duration, hasDur bool) float64 {
	if !hasDur || dur <= 0 {
		return 0
	}
	return clamp01(float64(pos) / float64(dur))
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
