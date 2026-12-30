package audio

import (
	"context"
	"errors"
	"math"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ggstaxx/ggau"
	"github.com/ironpark/ggui"
)

// Subscribe delivers ggau engine events of type E to fn on the UI thread via
// b.Port() and unsubscribes automatically when b unmounts.
func Subscribe[E ggau.Event](b ggui.Build, eng *ggau.Engine, fn func(ggui.UI, E)) {
	cancel := SubscribePort(b.Port(), eng, fn)
	b.OnCleanup(cancel)
}

// SubscribePort delivers ggau engine events of type E to fn on the UI thread
// via port. Use App.Port() for app-wide subscriptions that outlive individual
// windows, or Build.Port() for component-scoped subscriptions.
func SubscribePort[E ggau.Event](port ggui.Port, eng *ggau.Engine, fn func(ggui.UI, E)) ggui.Cleanup {
	if eng == nil || fn == nil {
		return func() {}
	}
	cancel := ggau.On(eng, func(ev E) {
		port.Post(func(u ggui.UI) {
			fn(u, ev)
		})
	})
	return cancel
}

func deviceListEqual(a, b ggau.DeviceList) bool {
	return a.Incomplete == b.Incomplete && slices.Equal(a.Devices, b.Devices)
}

func errorEqual(a, b error) bool {
	return a == nil && b == nil
}

// EngineState mirrors a *ggau.Engine's devices, volume, mute, output routing,
// errors, and browser autoplay-blocked state into UI-owned reactive signals.
//
// EngineState never closes the underlying *ggau.Engine; engine lifetime belongs
// to the application.
type EngineState struct {
	eng  *ggau.Engine
	port ggui.Port

	outputs    *ggui.StateValue[ggau.DeviceList]
	inputs     *ggui.StateValue[ggau.DeviceList]
	blocked    *ggui.StateValue[bool]
	deviceLost *ggui.StateValue[bool]
	lastErr    *ggui.StateValue[error]
	volume     *ggui.StateValue[float64]
	muted      *ggui.StateValue[bool]
	output     *ggui.StateValue[string]

	volumeBind ggui.Binding[float64]
	mutedBind  ggui.Binding[bool]
	outputBind ggui.Binding[string]

	mu       sync.Mutex
	closed   atomic.Bool
	cancelOp context.CancelFunc
	gen      atomic.Uint64
}

// NewEngineState creates an EngineState tied to b's mount lifetime.
func NewEngineState(b ggui.Build, eng *ggau.Engine) *EngineState {
	st, cleanup := WatchEngine(b.Port(), eng)
	b.OnCleanup(cleanup)
	return st
}

// WatchEngine creates an EngineState that marshals engine events and device
// queries onto the UI thread through port. Call the returned Cleanup to stop
// subscriptions and cancel in-flight device queries.
func WatchEngine(port ggui.Port, eng *ggau.Engine) (*EngineState, ggui.Cleanup) {
	if eng == nil {
		panic("audio: WatchEngine requires a non-nil *ggau.Engine")
	}
	s := &EngineState{
		eng:        eng,
		port:       port,
		outputs:    ggui.State(ggau.DeviceList{}).WithEqual(deviceListEqual),
		inputs:     ggui.State(ggau.DeviceList{}).WithEqual(deviceListEqual),
		blocked:    ggui.State(false),
		deviceLost: ggui.State(false),
		lastErr:    ggui.State[error](nil).WithEqual(errorEqual),
		volume:     ggui.State(eng.Volume()),
		muted:      ggui.State(eng.Muted()),
		output:     ggui.State(eng.Output()),
	}

	s.volumeBind = ggui.Bind(
		func(r ggui.Read) float64 { return r.Get(s.volume) },
		func(u ggui.UI, v float64) {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return
			}
			if v < 0 {
				v = 0
			}
			s.eng.SetVolume(v)
			u.Set(s.volume, s.eng.Volume())
		},
	)
	s.mutedBind = ggui.Bind(
		func(r ggui.Read) bool { return r.Get(s.muted) },
		func(u ggui.UI, m bool) {
			s.eng.SetMuted(m)
			u.Set(s.muted, s.eng.Muted())
		},
	)
	s.outputBind = ggui.Bind(
		func(r ggui.Read) string { return r.Get(s.output) },
		func(u ggui.UI, id string) {
			s.eng.SetOutput(id)
			u.Set(s.output, s.eng.Output())
			u.Set(s.deviceLost, false)
		},
	)

	unsub := eng.Subscribe(func(ev ggau.Event) {
		if s.closed.Load() {
			return
		}
		switch e := ev.(type) {
		case ggau.DevicesChanged:
			s.startRefresh()
		case ggau.StreamError:
			if e.Origin != eng {
				return
			}
			err := e.Err
			blocked := errors.Is(err, ggau.ErrBlocked)
			s.port.Post(func(u ggui.UI) {
				if s.closed.Load() {
					return
				}
				u.Set(s.lastErr, err)
				u.Set(s.blocked, blocked)
			})
		case ggau.DeviceLost:
			if e.Origin != eng {
				return
			}
			err := e.Err
			s.port.Post(func(u ggui.UI) {
				if s.closed.Load() {
					return
				}
				u.Set(s.deviceLost, true)
				if err != nil {
					u.Set(s.lastErr, err)
				}
			})
		case ggau.StreamReopened:
			if e.Origin != eng {
				return
			}
			s.port.Post(func(u ggui.UI) {
				if s.closed.Load() {
					return
				}
				u.Set(s.blocked, false)
				u.Set(s.deviceLost, false)
				u.Set(s.lastErr, nil)
			})
		}
	})

	s.startRefresh()

	var once sync.Once
	cleanup := func() {
		once.Do(func() {
			s.closed.Store(true)
			s.gen.Add(1)
			unsub()
			s.mu.Lock()
			cancel := s.cancelOp
			s.cancelOp = nil
			s.mu.Unlock()
			if cancel != nil {
				cancel()
			}
		})
	}
	return s, cleanup
}

// Engine returns the underlying *ggau.Engine.
func (s *EngineState) Engine() *ggau.Engine { return s.eng }

// Outputs returns the latest snapshot of output devices (speakers/headphones).
func (s *EngineState) Outputs() ggui.Source[ggau.DeviceList] { return s.outputs }

// Inputs returns the latest snapshot of input devices (microphones).
// Check DeviceList.Incomplete when running in a browser before microphone
// permission has been granted.
func (s *EngineState) Inputs() ggui.Source[ggau.DeviceList] { return s.inputs }

// Blocked reports whether the platform (such as a browser autoplay policy)
// blocked audio output until user interaction.
func (s *EngineState) Blocked() ggui.Source[bool] { return s.blocked }

// DeviceLost reports whether the engine's selected output device was lost.
func (s *EngineState) DeviceLost() ggui.Source[bool] { return s.deviceLost }

// LastError returns the latest output stream error, or nil after recovery.
func (s *EngineState) LastError() ggui.Source[error] { return s.lastErr }

// Volume returns a two-way binding synced with the engine's master volume.
func (s *EngineState) Volume() ggui.Binding[float64] { return s.volumeBind }

// Muted returns a two-way binding synced with the engine's master mute flag.
func (s *EngineState) Muted() ggui.Binding[bool] { return s.mutedBind }

// Output returns a two-way binding synced with the engine's selected output
// device ID (empty string means the system default device).
func (s *EngineState) Output() ggui.Binding[string] { return s.outputBind }

// RefreshDevices re-queries input and output device lists off the UI thread.
func (s *EngineState) RefreshDevices(ggui.UI) {
	s.startRefresh()
}

// ClearError clears LastError, Blocked, and DeviceLost flags on the UI thread.
func (s *EngineState) ClearError(u ggui.UI) {
	u.Set(s.lastErr, nil)
	u.Set(s.blocked, false)
	u.Set(s.deviceLost, false)
}

func (s *EngineState) startRefresh() {
	s.mu.Lock()
	if s.closed.Load() {
		s.mu.Unlock()
		return
	}
	if s.cancelOp != nil {
		s.cancelOp()
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelOp = cancel
	s.mu.Unlock()

	gen := s.gen.Add(1)
	go func() {
		defer cancel()
		outs, outErr := s.eng.Devices(ctx, ggau.Output)
		ins, inErr := s.eng.Devices(ctx, ggau.Input)
		if ctx.Err() != nil || s.closed.Load() || s.gen.Load() != gen {
			return
		}
		s.port.Post(func(u ggui.UI) {
			if s.closed.Load() || s.gen.Load() != gen {
				return
			}
			if outErr == nil {
				u.Set(s.outputs, outs)
			}
			if inErr == nil {
				u.Set(s.inputs, ins)
			}
		})
	}()
}
