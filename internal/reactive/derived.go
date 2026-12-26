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

// DerivedValue is a lazy, ownerless derived value: it recomputes only when
// read and an input changed, and detaches upstream subscriptions whenever it
// has zero active subscribers.
type DerivedValue[T any] struct {
	sig          *StateValue[T]
	eff          *Computation
	fn           func() T
	recordFn     func(LayoutSource, uint64)
	route        func(ctx any) T
	onWithEqual  func(func(T, T) bool)
	onDispose    func()
	onDisconnect func()
	deps         []depVer
	sigBuf       StateValue[T]
	effBuf       Computation
	// checked is the genSeq deps were last found, or made, up to date at.
	// It is atomic because goroutines may read one settled memo at once.
	checked   atomic.Uint64
	computed  bool
	connected bool
}

func (m *DerivedValue[T]) markSubsCheck()  { m.sig.markSubsCheck() }
func (m *DerivedValue[T]) hasSubs() bool   { return m.sig.hasSubs() }
func (m *DerivedValue[T]) computeMemo()    { m.compute() }
func (m *DerivedValue[T]) refreshVersion() { m.ensureFresh(false) }
func (m *DerivedValue[T]) disconnectMemo() { m.disconnect() }

// HasListener reports whether a reactive computation is currently tracking reads.
func HasListener() bool {
	sc := peekCurrent()
	return sc != nil && sc.listener != nil
}

// SetContextHooks attaches optional context-aware routing hooks to m.
func SetContextHooks[T any](m *DerivedValue[T],
	getIn func(ctx any) T,
	onWithEqual func(func(T, T) bool),
	onDispose func(),
) {
	m.route = getIn
	m.onWithEqual = onWithEqual
	m.onDispose = onDispose
}

// SetOnDisconnect registers fn to run whenever m detaches on 0 subscribers.
func SetOnDisconnect[T any](m *DerivedValue[T], fn func()) {
	m.onDisconnect = fn
}

// Disposed reports whether m has been disposed.
func (m *DerivedValue[T]) Disposed() bool { return m.eff.Disposed() }

// Derived creates a lazy, ownerless read-only value. fn runs on the first Get
// and when read after its dependencies change. State writes inside fn panic.
func Derived[T any](fn func() T) *DerivedValue[T] {
	m := &DerivedValue[T]{
		sigBuf: StateValue[T]{
			valueThread: madeHere(),
			eq:          ComparableEqual[T](),
		},
		effBuf: Computation{
			state: stateDirty,
		},
		fn: fn,
	}
	m.sig = &m.sigBuf
	m.eff = &m.effBuf
	m.eff.setOrigin(effectOrigin())
	m.sig.memo = m.eff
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

func (m *DerivedValue[T]) recordDep(src LayoutSource, version uint64) {
	m.deps = append(m.deps, depVer{src, version})
}

func (m *DerivedValue[T]) compute() {
	sc := pushScope(nil)
	sc.derivedDepth++
	outer, wasLayout := sc.measuring, sc.layoutMeasuring
	restored := false
	defer func() {
		if !restored {
			sc.setRecorder(outer, wasLayout)
		}
		sc.derivedDepth--
		popScope(sc)
	}()
	// A panic leaves an incomplete dependency list. Retry even when detached.
	m.computed = false
	clear(m.deps)
	m.deps = m.deps[:0]
	if m.recordFn == nil {
		m.recordFn = m.recordDep
	}
	sc.setRecorder(m.recordFn, false)
	value := m.fn()
	sc.setRecorder(outer, wasLayout)
	restored = true
	m.sig.store(sc, value)
	m.computed = true
}

func (m *DerivedValue[T]) ensureFresh(wantConnect bool) {
	if m.eff.isDisposed() {
		return
	}
	if m.eff.isRunning() {
		panic("ggui: cyclic Derived")
	}
	if wantConnect {
		justConnected := false
		if !m.connected {
			m.connected = true
			justConnected = true
			// Force a tracked run so m.eff subscribes to upstream sources.
			m.eff.state = stateDirty
		}
		if justConnected {
			completed := false
			defer func() {
				if !completed && !m.sig.hasSubs() {
					m.disconnect()
				}
			}()
			Refresh(m.eff)
			completed = true
			return
		}
		Refresh(m.eff)
		return
	}
	if m.connected {
		Refresh(m.eff)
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
		sc := pushScope(nil)
		m.eff.setRunning(true)
		prevListener, prevOwner := sc.listener, sc.owner
		sc.setListener(nil)
		sc.owner = nil
		completed := false
		defer func() {
			sc.setListener(prevListener)
			sc.owner = prevOwner
			m.eff.setRunning(false)
			if !completed && !m.eff.isDisposed() {
				m.eff.state = stateDirty
			}
			popScope(sc)
		}()
		m.compute()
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
	if m.onWithEqual != nil {
		m.onWithEqual(eq)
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
	m.ensureFresh((sc != nil && sc.listener != nil) || m.connected)
	v := m.sig.getIn(sc)
	if sc != nil && sc.listener != nil && sc.listener.isDisposed() && m.connected && !m.eff.isDisposed() && !m.sig.hasSubs() {
		m.disconnect()
	}
	return v
}
func (m *DerivedValue[T]) getIn(sc *Scope) T {
	if m.route != nil {
		return m.route(nil)
	}
	return m.primary(sc)
}
func (m *DerivedValue[T]) readContext(ctx any) T {
	if m.route != nil {
		return m.route(ctx)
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
	m.disconnect()
	if m.onDispose != nil {
		m.onDispose()
	}
}

// Map chains another derivation onto m.
func (m *DerivedValue[T]) Map[U any](fn func(T) U) *DerivedValue[U] {
	return Derived(func() U { return fn(Get(m)) })
}
