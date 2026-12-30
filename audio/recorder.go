package audio

import (
	"errors"
	"sync"
	"sync/atomic"

	"github.com/ggstaxx/ggau"
	"github.com/ironpark/ggui"
)

// RecorderState describes the lifecycle of a RecorderController.
type RecorderState int

const (
	RecorderIdle RecorderState = iota
	RecorderOpening
	RecorderRecording
	RecorderStopping
	RecorderError
)

// String returns a human-readable state name.
func (s RecorderState) String() string {
	switch s {
	case RecorderIdle:
		return "idle"
	case RecorderOpening:
		return "opening"
	case RecorderRecording:
		return "recording"
	case RecorderStopping:
		return "stopping"
	case RecorderError:
		return "error"
	default:
		return "unknown"
	}
}

// RecorderController manages microphone or session recording safely across
// ggui mount lifetimes. Opening and Stop (which flushes and finalizes sinks
// such as WAV files) always run off the UI thread.
type RecorderController struct {
	eng  *ggau.Engine
	port ggui.Port

	state     *ggui.StateValue[RecorderState]
	recording ggui.Source[bool]
	stats     *ggui.StateValue[ggau.RecordStats]
	errVal    *ggui.StateValue[error]
	blocked   *ggui.StateValue[bool]
	recorder  *ggui.StateValue[*ggau.Recorder]

	mu         sync.Mutex
	cur        *ggau.Recorder
	curGen     uint64
	cancelOpen ggui.Cleanup
	stopWatch  func()
	unsub      func()
	opGen      atomic.Uint64
	closed     atomic.Bool
}

// NewRecorderController creates a RecorderController tied to b's mount
// lifetime. On unmount, any pending open is cancelled and any active recording
// not already being stopped is closed off the UI thread.
func NewRecorderController(b ggui.Build, eng *ggau.Engine) *RecorderController {
	if eng == nil {
		panic("audio: NewRecorderController requires a non-nil *ggau.Engine")
	}
	rc := &RecorderController{
		eng:      eng,
		port:     b.Port(),
		state:    ggui.State(RecorderIdle),
		stats:    ggui.State(ggau.RecordStats{}),
		errVal:   ggui.State[error](nil).WithEqual(errorEqual),
		blocked:  ggui.State(false),
		recorder: ggui.State[*ggau.Recorder](nil),
	}
	rc.recording = ggui.Map(rc.state, func(s RecorderState) bool { return s == RecorderRecording })

	rc.unsub = eng.Subscribe(func(ev ggau.Event) {
		rc.mu.Lock()
		active := rc.cur
		gen := rc.curGen
		rc.mu.Unlock()
		if active == nil {
			return
		}
		switch e := ev.(type) {
		case ggau.SinkFailed:
			if e.Recorder != active {
				return
			}
			rc.handleEnded(active, e.Err)
		case ggau.DeviceLost:
			if e.Origin != active {
				return
			}
			rc.handleEnded(active, e.Err)
		case ggau.StreamError:
			if e.Origin != active {
				return
			}
			err := e.Err
			if !e.Retrying {
				rc.handleEnded(active, err)
				return
			}
			blocked := errors.Is(err, ggau.ErrBlocked)
			rc.port.Post(func(u ggui.UI) {
				if rc.closed.Load() || rc.opGen.Load() != gen {
					return
				}
				u.Set(rc.errVal, err)
				u.Set(rc.blocked, blocked)
			})
		}
	})

	b.OnCleanup(func() {
		rc.dispose()
	})
	return rc
}

// State returns the current RecorderState.
func (rc *RecorderController) State() ggui.Source[RecorderState] { return rc.state }

// Recording reports whether audio is actively being recorded.
func (rc *RecorderController) Recording() ggui.Source[bool] { return rc.recording }

// Stats returns the most recent RecordStats snapshot (updated on Stop or Sync).
func (rc *RecorderController) Stats() ggui.Source[ggau.RecordStats] { return rc.stats }

// Err returns the last recording error (such as ggau.ErrPermission or
// ggau.ErrNoDevice), or nil.
func (rc *RecorderController) Err() ggui.Source[error] { return rc.errVal }

// Blocked reports whether recording failed with ggau.ErrBlocked.
func (rc *RecorderController) Blocked() ggui.Source[bool] { return rc.blocked }

// Recorder returns the active *ggau.Recorder as a reactive Source (nil when
// not recording), suitable for binding to LevelMeter.
func (rc *RecorderController) Recorder() ggui.Source[*ggau.Recorder] { return rc.recorder }

// Level implements LevelSource, returning the active recorder's instantaneous
// loudness or zero when idle. Safe to call from any goroutine.
func (rc *RecorderController) Level() ggau.Level {
	rc.mu.Lock()
	rec := rc.cur
	rc.mu.Unlock()
	if rec == nil {
		return ggau.Level{}
	}
	return rec.Level()
}

// Start begins recording from the microphone configured by cfg into sink.
// Opening runs off the UI thread and cancels cleanly on unmount.
func (rc *RecorderController) Start(u ggui.UI, sink ggau.Sink, cfg ggau.RecordConfig) {
	if rc.closed.Load() {
		return
	}
	gen := rc.opGen.Add(1)
	rc.cancelPendingOpen()
	rc.closeActiveAsync()

	u.Set(rc.state, RecorderOpening)
	u.Set(rc.errVal, nil)
	u.Set(rc.blocked, false)
	u.Set(rc.recorder, nil)

	cancel := StartRecording(u, rc.eng, sink, cfg, func(u ggui.UI, rec *ggau.Recorder, err error) {
		rc.onOpened(u, gen, rec, err)
	})
	rc.mu.Lock()
	if rc.opGen.Load() == gen && !rc.closed.Load() {
		rc.cancelOpen = cancel
	} else {
		rc.mu.Unlock()
		cancel()
		return
	}
	rc.mu.Unlock()
}

// StartOnSession begins recording from an open *ggau.Session into sink.
func (rc *RecorderController) StartOnSession(u ggui.UI, sess *ggau.Session, sink ggau.Sink) {
	if rc.closed.Load() {
		return
	}
	gen := rc.opGen.Add(1)
	rc.cancelPendingOpen()
	rc.closeActiveAsync()

	u.Set(rc.state, RecorderOpening)
	u.Set(rc.errVal, nil)
	u.Set(rc.blocked, false)
	u.Set(rc.recorder, nil)

	cancel := StartSessionRecording(u, sess, sink, func(u ggui.UI, rec *ggau.Recorder, err error) {
		rc.onOpened(u, gen, rec, err)
	})
	rc.mu.Lock()
	if rc.opGen.Load() == gen && !rc.closed.Load() {
		rc.cancelOpen = cancel
	} else {
		rc.mu.Unlock()
		cancel()
		return
	}
	rc.mu.Unlock()
}

// Stop flushes and finalizes the active recording off the UI thread.
//
// Even if the owning component unmounts while Stop is running, rec.Stop()
// still runs to completion so sinks such as WAV writers finish cleanly; only
// the UI update and optional onDone callbacks are skipped if unmounted.
func (rc *RecorderController) Stop(u ggui.UI, onDone ...func(ggui.UI, ggau.RecordStats, error)) {
	stopGen := rc.opGen.Add(1)
	rc.cancelPendingOpen()

	rc.mu.Lock()
	rec := rc.cur
	rc.cur = nil
	stopW := rc.stopWatch
	rc.stopWatch = nil
	rc.mu.Unlock()
	if stopW != nil {
		stopW()
	}

	if rec == nil {
		u.Set(rc.recorder, nil)
		if u.Peek(rc.state) == RecorderOpening {
			u.Set(rc.state, RecorderIdle)
		}
		return
	}

	u.Set(rc.state, RecorderStopping)
	u.Set(rc.recorder, nil)

	// Run Stop independently of mount cleanup so sink finalization is never
	// abandoned on unmount.
	go func() {
		stats, err := rec.Stop()
		rc.port.Post(func(u ggui.UI) {
			if rc.closed.Load() {
				return
			}
			if rc.opGen.Load() == stopGen {
				u.Set(rc.stats, stats)
				if err != nil {
					u.Set(rc.errVal, err)
					u.Set(rc.blocked, errors.Is(err, ggau.ErrBlocked))
					u.Set(rc.state, RecorderError)
				} else {
					u.Set(rc.state, RecorderIdle)
				}
			}
			for _, fn := range onDone {
				if fn != nil {
					fn(u, stats, err)
				}
			}
		})
	}()
}

// Cancel cancels an in-flight Start or closes the active recording immediately
// without waiting to drain buffered audio.
func (rc *RecorderController) Cancel(u ggui.UI) {
	rc.opGen.Add(1)
	rc.cancelPendingOpen()
	rc.closeActiveAsync()
	u.Set(rc.recorder, nil)
	u.Set(rc.state, RecorderIdle)
}

// Sync refreshes Stats from the active recorder, if any.
func (rc *RecorderController) Sync(u ggui.UI) {
	rc.mu.Lock()
	rec := rc.cur
	rc.mu.Unlock()
	if rec != nil {
		u.Set(rc.stats, rec.Stats())
	}
}

func (rc *RecorderController) onOpened(u ggui.UI, gen uint64, rec *ggau.Recorder, err error) {
	rc.mu.Lock()
	if rc.closed.Load() || rc.opGen.Load() != gen {
		rc.mu.Unlock()
		if rec != nil {
			go func() { _ = rec.Close() }()
		}
		return
	}
	rc.cancelOpen = nil
	if err != nil {
		rc.mu.Unlock()
		u.Set(rc.errVal, err)
		u.Set(rc.blocked, errors.Is(err, ggau.ErrBlocked))
		u.Set(rc.recorder, nil)
		u.Set(rc.state, RecorderError)
		return
	}
	rc.cur = rec
	rc.curGen = gen
	stopCh := make(chan struct{})
	var stopOnce sync.Once
	rc.stopWatch = func() { stopOnce.Do(func() { close(stopCh) }) }
	rc.mu.Unlock()

	u.Set(rc.recorder, rec)
	u.Set(rc.stats, rec.Stats())
	u.Set(rc.state, RecorderRecording)

	doneCh := rec.Done()
	go func() {
		select {
		case <-doneCh:
			rc.handleEnded(rec, rec.Err())
		case <-stopCh:
		}
	}()
}

func (rc *RecorderController) handleEnded(rec *ggau.Recorder, err error) {
	rc.mu.Lock()
	if rc.cur != rec {
		rc.mu.Unlock()
		return
	}
	gen := rc.curGen
	rc.cur = nil
	stopW := rc.stopWatch
	rc.stopWatch = nil
	rc.mu.Unlock()
	if stopW != nil {
		stopW()
	}
	stats := rec.Stats()
	if err == nil {
		err = rec.Err()
	}
	rc.port.Post(func(u ggui.UI) {
		if rc.closed.Load() || rc.opGen.Load() != gen {
			return
		}
		u.Set(rc.stats, stats)
		u.Set(rc.recorder, nil)
		if err != nil && !errors.Is(err, ggau.ErrClosed) {
			u.Set(rc.errVal, err)
			u.Set(rc.blocked, errors.Is(err, ggau.ErrBlocked))
			u.Set(rc.state, RecorderError)
		} else {
			u.Set(rc.state, RecorderIdle)
		}
	})
}

func (rc *RecorderController) cancelPendingOpen() {
	rc.mu.Lock()
	cancel := rc.cancelOpen
	rc.cancelOpen = nil
	rc.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (rc *RecorderController) closeActiveAsync() {
	rc.mu.Lock()
	rec := rc.cur
	rc.cur = nil
	stopW := rc.stopWatch
	rc.stopWatch = nil
	rc.mu.Unlock()
	if stopW != nil {
		stopW()
	}
	if rec != nil {
		go func() { _ = rec.Close() }()
	}
}

func (rc *RecorderController) dispose() {
	if !rc.closed.CompareAndSwap(false, true) {
		return
	}
	rc.opGen.Add(1)
	if rc.unsub != nil {
		rc.unsub()
	}
	rc.cancelPendingOpen()
	rc.closeActiveAsync()
}
