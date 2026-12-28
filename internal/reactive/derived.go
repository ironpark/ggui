package reactive

import "sync/atomic"

// Map returns a DerivedValue holding fn applied to s's value, recomputed whenever s
// changes. It is ownerless and observation-based: while unobserved it holds no
// upstream subscriptions, and when the last subscriber unsubscribes it detaches
// automatically.
func (s *StateValue[T]) Map[U any](fn func(T) U) *DerivedValue[U] {
	return Derived(func() U { return fn(Get(s)) })
}

type depVer struct {
	src LayoutSource
	ver uint64
}

// ContextHooks routes context-aware reads and propagates WithEqual/Dispose to
// per-Env memo variants without allocating three closure fields per Derived.
type ContextHooks[T any] interface {
	GetIn(ctx any) T
	OnWithEqual(eq func(T, T) bool)
	OnDispose()
}

// DerivedValue is a lazy, ownerless derived value: it recomputes only when
// read and an input changed, and detaches upstream subscriptions whenever it
// has zero active subscribers.
type DerivedValue[T any] struct {
	fn           func() T
	hooks        ContextHooks[T]
	onDisconnect func()
	depsBuf      [1]depVer
	deps         []depVer
	sig          StateValue[T]
	eff          Computation
	// checked is the genSeq deps were last found, or made, up to date at.
	// It is atomic because goroutines may read one settled memo at once.
	checked   atomic.Uint64
	computed  bool
	connected bool
	hasValue  bool
}

func (m *DerivedValue[T]) markSubsCheck()             { m.sig.markSubsCheck() }
func (m *DerivedValue[T]) hasSubs() bool              { return m.sig.hasSubs() }
func (m *DerivedValue[T]) computeMemoIn(sc *Scope)    { m.computeIn(sc) }
func (m *DerivedValue[T]) refreshVersionIn(sc *Scope) { m.ensureFreshIn(sc, false) }
func (m *DerivedValue[T]) disconnectMemo()            { m.disconnect() }

// HasListener reports whether a reactive computation is currently tracking reads.
func HasListener() bool {
	sc := peekCurrent()
	return sc != nil && sc.listener != nil
}

// SetContextHooks attaches optional context-aware routing hooks to m.
func SetContextHooks[T any](m *DerivedValue[T], h ContextHooks[T]) {
	m.hooks = h
}

// SetOnDisconnect registers fn to run whenever m detaches on 0 subscribers.
func SetOnDisconnect[T any](m *DerivedValue[T], fn func()) {
	m.onDisconnect = fn
}

// Disposed reports whether m has been disposed.
func (m *DerivedValue[T]) Disposed() bool { return m.eff.Disposed() }

// IsClean reports whether m holds a valid, up-to-date computed value that can
// be read without recomputing m's function.
func (m *DerivedValue[T]) IsClean() bool {
	if m == nil || !m.computed || m.eff.isDisposed() || m.eff.isRunning() {
		return false
	}
	if m.connected {
		return m.eff.state == stateClean
	}
	// An unobserved DerivedValue must re-run to attach upstream subscriptions
	// if read under an active reactive listener.
	if listenerCount.Load() != 0 {
		if sc := peekCurrent(); sc != nil && sc.listener != nil {
			return false
		}
	}
	return m.checked.Load() == genSeq.Load()
}

// Derived creates a lazy, ownerless read-only value. fn runs on the first Get
// and when read after its dependencies change. State writes inside fn panic.
func Derived[T any](fn func() T) *DerivedValue[T] {
	m := &DerivedValue[T]{
		sig: StateValue[T]{
			valueThread: madeHere(),
			eq:          ComparableEqual[T](),
		},
		eff: Computation{
			state: stateDirty,
		},
		fn: fn,
	}
	m.eff.setOrigin(effectOrigin())
	m.sig.memo = &m.eff
	m.eff.cell = m
	return m
}

func (m *DerivedValue[T]) depsStale() bool {
	for _, d := range m.deps {
		if d.src.LayoutVersion() != d.ver {
			return true
		}
	}
	return false
}

func (m *DerivedValue[T]) computeIn(sc *Scope) {
	pushed := false
	if sc == nil {
		sc = pushScope(nil)
		pushed = true
	}
	sc.derivedDepth++
	prevDeps := sc.depsTarget
	prevMeasuring, prevLayout := sc.measuring, sc.layoutMeasuring
	prevBuilding := sc.building
	sc.setRecorder(nil, false)
	sc.building = false
	// A panic leaves an incomplete dependency list. Retry even when detached.
	m.computed = false
	if m.deps == nil {
		m.deps = m.depsBuf[:0]
	} else {
		clear(m.deps)
		m.deps = m.deps[:0]
	}
	sc.setDepsTarget(&m.deps)
	restored := false
	defer func() {
		if !restored {
			sc.setDepsTarget(prevDeps)
			sc.setRecorder(prevMeasuring, prevLayout)
			sc.building = prevBuilding
		}
		if len(m.deps) > len(m.depsBuf) {
			m.depsBuf[0] = depVer{}
		}
		sc.derivedDepth--
		if pushed {
			popScope(sc)
		}
	}()
	value := m.fn()
	sc.setDepsTarget(prevDeps)
	sc.setRecorder(prevMeasuring, prevLayout)
	sc.building = prevBuilding
	restored = true
	m.sig.store(sc, value, !m.hasValue)
	m.hasValue = true
	m.computed = true
}

func (m *DerivedValue[T]) ensureFreshIn(sc *Scope, wantConnect bool) {
	if m.eff.isDisposed() {
		return
	}
	if m.eff.isRunning() {
		panic("ggui: cyclic Derived")
	}
	if wantConnect {
		if !m.connected {
			m.connected = true
			// Force a tracked run so m.eff subscribes to upstream sources.
			m.eff.state = stateDirty
			completed := false
			defer func() {
				if !completed && !m.sig.hasSubs() {
					m.disconnect()
				}
			}()
			refreshIn(sc, &m.eff)
			completed = true
			return
		}
		refreshIn(sc, &m.eff)
		return
	}
	if m.connected {
		refreshIn(sc, &m.eff)
		return
	}
	// Every write that can move a dependency's version advances genSeq. While
	// it stands still there is nothing to look for, and a memo reached by
	// several paths of a graph is walked once, not once a path. It is loaded
	// first, so that a write made meanwhile is looked for next time.
	seq := genSeq.Load()
	if m.computed && m.checked.Load() == seq {
		return
	}
	if !m.computed || m.depsStale() {
		pushed := false
		if sc == nil {
			sc = pushScope(nil)
			pushed = true
		}
		m.eff.setRunning(true)
		prevListener, prevDeps, prevOwner := sc.listener, sc.depsTarget, sc.owner
		sc.setTracking(nil, nil)
		sc.owner = nil
		completed := false
		defer func() {
			sc.setTracking(prevListener, prevDeps)
			sc.owner = prevOwner
			m.eff.setRunning(false)
			if !completed && !m.eff.isDisposed() {
				m.eff.state = stateDirty
			}
			if pushed {
				popScope(sc)
			}
		}()
		m.computeIn(sc)
		completed = true
		m.eff.state = stateClean
	}
	m.checked.Store(seq)
}

func (m *DerivedValue[T]) disconnect() {
	if !m.connected {
		return
	}
	m.connected = false
	m.eff.clearSources()
	m.eff.state = stateDirty
	if m.onDisconnect != nil {
		m.onDisconnect()
	}
}

// WithEqual controls whether a newly computed value notifies readers.
func (m *DerivedValue[T]) WithEqual(eq func(T, T) bool) *DerivedValue[T] {
	m.sig.WithEqual(eq)
	if m.hooks != nil {
		m.hooks.OnWithEqual(eq)
	}
	return m
}

// Map derives a value from any reactive source.
func Map[T, U any](r Readable[T], fn func(T) U) *DerivedValue[U] {
	return Derived(func() U { return fn(Get(r)) })
}

// Combine derives a value from two reactive sources.
func Combine[A, B, C any](a Readable[A], b Readable[B], fn func(A, B) C) *DerivedValue[C] {
	return Derived(func() C { return fn(Get(a), Get(b)) })
}

// GetPrimary evaluates m directly without invoking any context routing hook.
func GetPrimary[T any](m *DerivedValue[T]) T { return m.primary(peekCurrent()) }
func (m *DerivedValue[T]) primary(sc *Scope) T {
	m.sig.checkThread("DerivedValue.Get")
	m.ensureFreshIn(sc, (sc != nil && sc.listener != nil) || m.connected)
	v := m.sig.getIn(sc)
	if sc != nil && sc.listener != nil && sc.listener.isDisposed() && m.connected && !m.eff.isDisposed() && !m.sig.hasSubs() {
		m.disconnect()
	}
	return v
}
func (m *DerivedValue[T]) getIn(sc *Scope) T {
	if m.hooks != nil {
		return m.hooks.GetIn(nil)
	}
	return m.primary(sc)
}
func (m *DerivedValue[T]) readContext(ctx any) T {
	if m.hooks != nil {
		return m.hooks.GetIn(ctx)
	}
	return m.primary(peekCurrent())
}
func (m *DerivedValue[T]) getAnyIn(sc *Scope) any     { return m.getIn(sc) }
func (m *DerivedValue[T]) readAnyContext(ctx any) any { return m.readContext(ctx) }

// Dispose detaches m from upstream sources. Readers keep seeing the last computed value.
func (m *DerivedValue[T]) Dispose() {
	if m.eff.isDisposed() {
		return
	}
	m.eff.markDisposed()
	clear(m.deps)
	m.deps = nil
	m.depsBuf[0] = depVer{}
	m.disconnect()
	if m.hooks != nil {
		m.hooks.OnDispose()
	}
}

// Map chains another derivation onto m.
func (m *DerivedValue[T]) Map[U any](fn func(T) U) *DerivedValue[U] {
	return Derived(func() U { return fn(Get(m)) })
}
