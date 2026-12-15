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
}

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
	sc := current()
	sc.derivedDepth++
	defer func() { sc.derivedDepth-- }()

	var newDeps []depVer
	outer := sc.measuring
	sc.measuring = func(src LayoutSource, version uint64) {
		newDeps = append(newDeps, depVer{src: src, ver: version})
	}
	value := func() T {
		defer func() { sc.measuring = outer }()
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
		m.eff.running = true
		prevListener, prevOwner := current().listener, current().owner
		current().listener, current().owner = nil, nil
		completed := false
		defer func() {
			current().listener, current().owner = prevListener, prevOwner
			m.eff.running = false
			if !completed && !m.eff.disposed {
				m.eff.state = stateDirty
			}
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
}

// WithEqual controls whether a newly computed value notifies readers.
func (m *DerivedValue[T]) WithEqual(eq func(T, T) bool) *DerivedValue[T] {
	m.sig.WithEqual(eq)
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

// Get returns the memoized value and subscribes the running Effect, if any.
func (m *DerivedValue[T]) Get() T {
	m.sig.checkThread("DerivedValue.Get")
	sc := current()
	m.ensureFresh(sc.listener != nil || m.connected)
	return m.sig.Get()
}

// GetAny returns the value as any and subscribes, for Sprintf.
func (m *DerivedValue[T]) GetAny() any { return m.Get() }

// Dispose detaches m from upstream sources. Readers keep seeing the last computed value.
func (m *DerivedValue[T]) Dispose() {
	if m.eff.disposed {
		return
	}
	m.eff.disposed = true
	m.disconnect()
}

// Map chains another derivation onto m.
func (m *DerivedValue[T]) Map[U any](fn func(T) U) *DerivedValue[U] {
	return Derived(func() U { return fn(m.Get()) })
}
