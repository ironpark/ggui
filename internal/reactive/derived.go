package reactive

// Map returns a DerivedValue holding fn applied to s's value, recomputed whenever s
// changes. It is ownerless and observation-based: while unobserved it holds no
// upstream subscriptions, and when the last subscriber unsubscribes it detaches
// automatically.
func (s *StateValue[T]) Map[U any](fn func(T) U) *DerivedValue[U] {
	return Derived(func() U { return fn(s.Get()) })
}

type depVer struct {
	src LayoutSource
	ver uint64
}

// DerivedValue is a lazy, ownerless derived value: it recomputes only when
// read and an input changed, and detaches upstream subscriptions whenever it
// has zero active subscribers.
type DerivedValue[T any] struct {
	SourceSeal
	sig       *StateValue[T]
	eff       *Computation
	fn        func() T
	deps      []depVer
	computed  bool
	connected bool

	getIn        func(ctx any) T
	onWithEqual  func(func(T, T) bool)
	onDispose    func()
	onDisconnect func()
}

// HasListener reports whether a reactive computation is currently tracking reads.
func HasListener() bool {
	sc := peekCurrent()
	return sc != nil && sc.listener != nil
}

// SetContextHooks attaches optional context-aware routing hooks to m.
func (m *DerivedValue[T]) SetContextHooks(
	getIn func(ctx any) T,
	onWithEqual func(func(T, T) bool),
	onDispose func(),
) {
	m.getIn = getIn
	m.onWithEqual = onWithEqual
	m.onDispose = onDispose
}

// SetOnDisconnect registers fn to run whenever m detaches on 0 subscribers.
func (m *DerivedValue[T]) SetOnDisconnect(fn func()) {
	m.onDisconnect = fn
}

// Disposed reports whether m has been disposed.
func (m *DerivedValue[T]) Disposed() bool { return m.eff.Disposed() }

// Derived creates a lazy, ownerless read-only value. fn runs on the first Get
// and when read after its dependencies change. State writes inside fn panic.
func Derived[T any](fn func() T) *DerivedValue[T] {
	m := &DerivedValue[T]{sig: State(*new(T)), fn: fn}
	e := &Computation{
		origin: effectOrigin(),
	}
	e.fn = func() { m.compute() }
	e.onVersion = func() { m.ensureFresh(false) }
	e.onLastUnsub = func() { m.disconnect() }
	m.eff = e
	m.sig.memo, e.cell = e, m.sig
	e.state = stateDirty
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

func (m *DerivedValue[T]) compute() {
	sc := pushScope(nil)
	sc.derivedDepth++
	defer func() {
		sc.derivedDepth--
		popScope(sc)
	}()

	var newDeps []depVer
	outer := sc.measuring
	if outer == nil {
		measuringCount.Add(1)
	}
	sc.measuring = func(src LayoutSource, version uint64) {
		newDeps = append(newDeps, depVer{src: src, ver: version})
	}
	value := func() T {
		defer func() {
			if outer == nil {
				measuringCount.Add(-1)
			}
			sc.measuring = outer
		}()
		return m.fn()
	}()
	m.sig.store(sc, value)
	m.deps = newDeps
	m.computed = true
}

func (m *DerivedValue[T]) ensureFresh(wantConnect bool) {
	if m.eff.disposed {
		return
	}
	if m.eff.running {
		panic("ggui: cyclic Derived")
	}
	if wantConnect {
		if !m.connected {
			m.connected = true
			// Force a tracked run so m.eff subscribes to upstream sources.
			m.eff.state = stateDirty
		}
		Refresh(m.eff)
		return
	}
	if m.connected {
		Refresh(m.eff)
		return
	}
	if !m.computed || m.depsStale() {
		sc := pushScope(nil)
		m.eff.running = true
		prevListener, prevOwner := sc.listener, sc.owner
		sc.listener, sc.owner = nil, nil
		completed := false
		defer func() {
			sc.listener, sc.owner = prevListener, prevOwner
			m.eff.running = false
			if !completed && !m.eff.disposed {
				m.eff.state = stateDirty
			}
			popScope(sc)
		}()
		m.compute()
		completed = true
		m.eff.state = stateClean
	}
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
	return Derived(func() U { return fn(r.Get()) })
}

// Combine derives a value from two reactive sources.
func Combine[A, B, C any](a Readable[A], b Readable[B], fn func(A, B) C) *DerivedValue[C] {
	return Derived(func() C { return fn(a.Get(), b.Get()) })
}

// GetPrimary evaluates m directly without invoking any context routing hook.
func (m *DerivedValue[T]) GetPrimary() T {
	m.sig.checkThread("DerivedValue.Get")
	sc := peekCurrent()
	m.ensureFresh((sc != nil && sc.listener != nil) || m.connected)
	return m.sig.Get()
}

// Get returns the memoized value and subscribes the running Effect, if any.
func (m *DerivedValue[T]) Get() T {
	if m.getIn != nil {
		return m.getIn(nil)
	}
	return m.GetPrimary()
}

// GetIn evaluates m in an optional caller-supplied context.
func (m *DerivedValue[T]) GetIn(ctx any) T {
	if m.getIn != nil {
		return m.getIn(ctx)
	}
	return m.GetPrimary()
}

// GetAny returns the value as any and subscribes, for Sprintf.
func (m *DerivedValue[T]) GetAny() any { return m.Get() }

// GetAnyIn evaluates m in an optional caller-supplied context and returns it as any.
func (m *DerivedValue[T]) GetAnyIn(ctx any) any { return m.GetIn(ctx) }

// Dispose detaches m from upstream sources. Readers keep seeing the last computed value.
func (m *DerivedValue[T]) Dispose() {
	if m.eff.disposed {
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
	return Derived(func() U { return fn(m.Get()) })
}
