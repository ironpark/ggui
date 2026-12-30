package audio

import (
	"errors"
	"sync"
	"sync/atomic"

	"github.com/ggstaxx/ggau"
	"github.com/ironpark/ggui"
)

// SessionState describes the lifecycle of a SessionController.
type SessionState int

const (
	SessionIdle SessionState = iota
	SessionOpening
	SessionOpen
	SessionError
)

// String returns a human-readable state name.
func (s SessionState) String() string {
	switch s {
	case SessionIdle:
		return "idle"
	case SessionOpening:
		return "opening"
	case SessionOpen:
		return "open"
	case SessionError:
		return "error"
	default:
		return "unknown"
	}
}

// SessionController manages a duplex *ggau.Session (microphone + speaker with
// echo cancellation) safely across ggui mount lifetimes.
type SessionController struct {
	eng  *ggau.Engine
	port ggui.Port

	state   *ggui.StateValue[SessionState]
	open    ggui.Source[bool]
	echo    *ggui.StateValue[ggau.EchoState]
	muted   *ggui.StateValue[bool]
	errVal  *ggui.StateValue[error]
	blocked *ggui.StateValue[bool]
	stats   *ggui.StateValue[ggau.SessionStats]
	session *ggui.StateValue[*ggau.Session]

	mutedBind ggui.Binding[bool]

	mu         sync.Mutex
	cur        *ggau.Session
	curGen     uint64
	cancelOpen ggui.Cleanup
	stopWatch  func()
	unsub      func()
	opGen      atomic.Uint64
	closed     atomic.Bool
}

// NewSessionController creates a SessionController tied to b's mount lifetime.
// On unmount, any in-flight open is cancelled and any open session is closed
// off the UI thread.
func NewSessionController(b ggui.Build, eng *ggau.Engine) *SessionController {
	if eng == nil {
		panic("audio: NewSessionController requires a non-nil *ggau.Engine")
	}
	sc := &SessionController{
		eng:     eng,
		port:    b.Port(),
		state:   ggui.State(SessionIdle),
		echo:    ggui.State(ggau.EchoUnknown),
		muted:   ggui.State(false),
		errVal:  ggui.State[error](nil).WithEqual(errorEqual),
		blocked: ggui.State(false),
		stats:   ggui.State(ggau.SessionStats{}),
		session: ggui.State[*ggau.Session](nil),
	}
	sc.open = ggui.Map(sc.state, func(s SessionState) bool { return s == SessionOpen })
	sc.mutedBind = ggui.Bind(
		func(r ggui.Read) bool { return r.Get(sc.muted) },
		func(u ggui.UI, m bool) {
			sc.mu.Lock()
			sess := sc.cur
			sc.mu.Unlock()
			if sess != nil {
				sess.SetMuted(m)
				m = sess.Muted()
			}
			u.Set(sc.muted, m)
		},
	)

	sc.unsub = eng.Subscribe(func(ev ggau.Event) {
		sc.mu.Lock()
		active := sc.cur
		gen := sc.curGen
		sc.mu.Unlock()
		if active == nil {
			return
		}
		switch e := ev.(type) {
		case ggau.EchoChanged:
			if e.Session != active {
				return
			}
			st := e.State
			sc.port.Post(func(u ggui.UI) {
				if sc.closed.Load() || sc.opGen.Load() != gen {
					return
				}
				u.Set(sc.echo, st)
			})
		case ggau.DeviceLost:
			if e.Origin != active {
				return
			}
			sc.handleEnded(active, e.Err)
		case ggau.StreamError:
			if e.Origin != active {
				return
			}
			err := e.Err
			if !e.Retrying {
				sc.handleEnded(active, err)
				return
			}
			blocked := errors.Is(err, ggau.ErrBlocked)
			sc.port.Post(func(u ggui.UI) {
				if sc.closed.Load() || sc.opGen.Load() != gen {
					return
				}
				u.Set(sc.errVal, err)
				u.Set(sc.blocked, blocked)
			})
		case ggau.StreamReopened:
			if e.Origin != active {
				return
			}
			sc.port.Post(func(u ggui.UI) {
				if sc.closed.Load() || sc.opGen.Load() != gen {
					return
				}
				u.Set(sc.blocked, false)
				u.Set(sc.errVal, nil)
				sc.Sync(u)
			})
		}
	})

	b.OnCleanup(func() {
		sc.dispose()
	})
	return sc
}

// State returns the current SessionState.
func (sc *SessionController) State() ggui.Source[SessionState] { return sc.state }

// Open reports whether a duplex session is currently open.
func (sc *SessionController) Open() ggui.Source[bool] { return sc.open }

// Echo returns the current echo cancellation state.
func (sc *SessionController) Echo() ggui.Source[ggau.EchoState] { return sc.echo }

// Muted returns a two-way binding for muting the session microphone.
func (sc *SessionController) Muted() ggui.Binding[bool] { return sc.mutedBind }

// Err returns the last session error, or nil.
func (sc *SessionController) Err() ggui.Source[error] { return sc.errVal }

// Blocked reports whether opening or running the session hit ggau.ErrBlocked.
func (sc *SessionController) Blocked() ggui.Source[bool] { return sc.blocked }

// Stats returns the most recent SessionStats snapshot (updated on Sync).
func (sc *SessionController) Stats() ggui.Source[ggau.SessionStats] { return sc.stats }

// Session returns the active *ggau.Session as a reactive Source (nil when closed).
func (sc *SessionController) Session() ggui.Source[*ggau.Session] { return sc.session }

// InputLevel returns the active session's microphone loudness, or zero when
// closed. Pass LevelFunc(call.InputLevel) to LevelMeter.
func (sc *SessionController) InputLevel() ggau.Level {
	sc.mu.Lock()
	sess := sc.cur
	sc.mu.Unlock()
	if sess == nil {
		return ggau.Level{}
	}
	return sess.InputLevel()
}

// OutputLevel returns the active session's speaker loudness, or zero when
// closed. Pass LevelFunc(call.OutputLevel) to LevelMeter.
func (sc *SessionController) OutputLevel() ggau.Level {
	sc.mu.Lock()
	sess := sc.cur
	sc.mu.Unlock()
	if sess == nil {
		return ggau.Level{}
	}
	return sess.OutputLevel()
}

// Connect opens a duplex call session off the UI thread. If a session is
// already open or opening, it is closed/cancelled first.
func (sc *SessionController) Connect(u ggui.UI, cfg ggau.SessionConfig) {
	if sc.closed.Load() {
		return
	}
	gen := sc.opGen.Add(1)
	sc.cancelPendingOpen()
	sc.closeActiveAsync()

	u.Set(sc.state, SessionOpening)
	u.Set(sc.errVal, nil)
	u.Set(sc.blocked, false)
	u.Set(sc.echo, ggau.EchoUnknown)
	u.Set(sc.session, nil)

	wantMuted := u.Peek(sc.muted)
	cancel := OpenSession(u, sc.eng, cfg, func(u ggui.UI, sess *ggau.Session, err error) {
		sc.onOpened(u, gen, sess, wantMuted, err)
	})
	sc.mu.Lock()
	if sc.opGen.Load() == gen && !sc.closed.Load() {
		sc.cancelOpen = cancel
	} else {
		sc.mu.Unlock()
		cancel()
		return
	}
	sc.mu.Unlock()
}

// Close closes the active session (or cancels a pending Connect) off the UI
// thread.
func (sc *SessionController) Close(u ggui.UI) {
	sc.opGen.Add(1)
	sc.cancelPendingOpen()
	sc.closeActiveAsync()
	u.Set(sc.session, nil)
	u.Set(sc.echo, ggau.EchoUnknown)
	u.Set(sc.state, SessionIdle)
}

// SetDevices switches the open session's input and output devices.
func (sc *SessionController) SetDevices(u ggui.UI, input, output string) {
	sc.mu.Lock()
	sess := sc.cur
	sc.mu.Unlock()
	if sess != nil {
		sess.SetDevices(input, output)
		sc.Sync(u)
	}
}

// Sync refreshes Stats and Echo from the active session, if any.
func (sc *SessionController) Sync(u ggui.UI) {
	sc.mu.Lock()
	sess := sc.cur
	sc.mu.Unlock()
	if sess != nil {
		u.Set(sc.stats, sess.Stats())
		u.Set(sc.echo, sess.Echo())
		u.Set(sc.muted, sess.Muted())
	}
}

func (sc *SessionController) onOpened(u ggui.UI, gen uint64, sess *ggau.Session, wantMuted bool, err error) {
	sc.mu.Lock()
	if sc.closed.Load() || sc.opGen.Load() != gen {
		sc.mu.Unlock()
		if sess != nil {
			go func() { _ = sess.Close() }()
		}
		return
	}
	sc.cancelOpen = nil
	if err != nil {
		sc.mu.Unlock()
		u.Set(sc.errVal, err)
		u.Set(sc.blocked, errors.Is(err, ggau.ErrBlocked))
		u.Set(sc.session, nil)
		u.Set(sc.state, SessionError)
		return
	}
	if wantMuted {
		sess.SetMuted(true)
	}
	sc.cur = sess
	sc.curGen = gen
	stopCh := make(chan struct{})
	var stopOnce sync.Once
	sc.stopWatch = func() { stopOnce.Do(func() { close(stopCh) }) }
	sc.mu.Unlock()

	u.Set(sc.session, sess)
	u.Set(sc.echo, sess.Echo())
	u.Set(sc.muted, sess.Muted())
	u.Set(sc.stats, sess.Stats())
	u.Set(sc.state, SessionOpen)

	doneCh := sess.Done()
	go func() {
		select {
		case <-doneCh:
			sc.handleEnded(sess, sess.Err())
		case <-stopCh:
		}
	}()
}

func (sc *SessionController) handleEnded(sess *ggau.Session, err error) {
	sc.mu.Lock()
	if sc.cur != sess {
		sc.mu.Unlock()
		return
	}
	gen := sc.curGen
	sc.cur = nil
	stopW := sc.stopWatch
	sc.stopWatch = nil
	sc.mu.Unlock()
	if stopW != nil {
		stopW()
	}
	stats := sess.Stats()
	if err == nil {
		err = sess.Err()
	}
	sc.port.Post(func(u ggui.UI) {
		if sc.closed.Load() || sc.opGen.Load() != gen {
			return
		}
		u.Set(sc.stats, stats)
		u.Set(sc.session, nil)
		u.Set(sc.echo, ggau.EchoUnknown)
		if err != nil && !errors.Is(err, ggau.ErrClosed) {
			u.Set(sc.errVal, err)
			u.Set(sc.blocked, errors.Is(err, ggau.ErrBlocked))
			u.Set(sc.state, SessionError)
		} else {
			u.Set(sc.state, SessionIdle)
		}
	})
}

func (sc *SessionController) cancelPendingOpen() {
	sc.mu.Lock()
	cancel := sc.cancelOpen
	sc.cancelOpen = nil
	sc.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (sc *SessionController) closeActiveAsync() {
	sc.mu.Lock()
	sess := sc.cur
	sc.cur = nil
	stopW := sc.stopWatch
	sc.stopWatch = nil
	sc.mu.Unlock()
	if stopW != nil {
		stopW()
	}
	if sess != nil {
		go func() { _ = sess.Close() }()
	}
}

func (sc *SessionController) dispose() {
	if !sc.closed.CompareAndSwap(false, true) {
		return
	}
	sc.opGen.Add(1)
	if sc.unsub != nil {
		sc.unsub()
	}
	sc.cancelPendingOpen()
	sc.closeActiveAsync()
}
