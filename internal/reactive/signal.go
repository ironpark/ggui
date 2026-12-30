package reactive

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
)

// Measurement dependencies are separate from reactive subscriptions: even an
// Untrack read affects layout, but never subscribes the enclosing computation.
type LayoutSource interface{ LayoutVersion() uint64 }

// subEntry stores a subscriber and its back-index into sub.sources so
// unsubscribe is O(1) with swap-remove and zero hash maps.
type subEntry struct {
	sub    *Computation
	srcIdx uint32
}

// sourceEntry stores an upstream signalCore and the computation's back-index
// into src.subs (0 when stored inline in src.sub0).
type sourceEntry struct {
	src    *signalCore
	subIdx uint32
}

// signalCore holds the non-generic reactive dependency edges of a StateValue.
// Inline sub0 avoids a heap slice allocation for the common single-subscriber
// case while keeping StateValue[int] within its 72 B size / 32 B ptrdata class.
type signalCore struct {
	// memo is the Computation that computes this value, when the signal is a
	// DerivedValue's cell rather than state someone writes.
	memo *Computation
	// Inline single-subscriber slot used whenever len(subs) == 0.
	sub0 *Computation
	// Dense subscriber slice used once subscriber count reaches 2 (sub0 is nil
	// whenever len(subs) > 0). Placed last in the pointer prefix so len/cap sit
	// outside GC ptrdata.
	subs []subEntry

	version    uint64
	sub0SrcIdx uint32
}

func (c *signalCore) subCount() int {
	if len(c.subs) > 0 {
		return len(c.subs)
	}
	if c.sub0 != nil {
		return 1
	}
	return 0
}

func (c *signalCore) hasSubs() bool {
	return c.sub0 != nil || len(c.subs) > 0
}

func (c *signalCore) subscribe(e *Computation, srcIdx uint32) uint32 {
	if len(c.subs) == 0 {
		if c.sub0 == nil {
			c.sub0 = e
			c.sub0SrcIdx = srcIdx
			return 0
		}
		// Promote inline sub0 to slice slot 0 (its subIdx is already 0).
		c.subs = append(c.subs,
			subEntry{sub: c.sub0, srcIdx: c.sub0SrcIdx},
			subEntry{sub: e, srcIdx: srcIdx},
		)
		c.sub0 = nil
		c.sub0SrcIdx = 0
		return 1
	}
	idx := uint32(len(c.subs))
	c.subs = append(c.subs, subEntry{sub: e, srcIdx: srcIdx})
	return idx
}

func (c *signalCore) unsubscribeAt(e *Computation, subIdx uint32) {
	if len(c.subs) == 0 {
		if c.sub0 == e {
			c.sub0 = nil
			c.sub0SrcIdx = 0
		}
	} else {
		i := int(subIdx)
		last := len(c.subs) - 1
		if i >= 0 && i <= last && c.subs[i].sub == e {
			if i != last {
				moved := c.subs[last]
				c.subs[i] = moved
				moved.sub.sources[moved.srcIdx].subIdx = subIdx
			}
			c.subs[last] = subEntry{}
			c.subs = c.subs[:last]
		}
	}
	if !c.hasSubs() && c.memo != nil && c.memo.cell != nil {
		sc := pushScope(nil)
		defer popScope(sc)
		if sc.drainingDisconnect || (sc.runEffectDepth > 0 && !e.isDisposed()) {
			sc.pendingDisconnect = append(sc.pendingDisconnect, c.memo)
			return
		}
		base := len(sc.pendingDisconnect)
		sc.pendingDisconnect = append(sc.pendingDisconnect, c.memo)
		drainPendingDisconnect(sc, base)
	}
}

// markSubsCheck notifies every reader of this memo that it may now be stale.
// Marking runs no user code and never mutates subs, so iterating directly
// needs neither a lock nor a scratch copy.
func (c *signalCore) markSubsCheck() {
	if len(c.subs) == 0 {
		if e := c.sub0; e != nil && (!e.isRunning() || e.hasTracked(c)) {
			markCheck(e)
		}
		return
	}
	for _, ent := range c.subs {
		e := ent.sub
		if e.isRunning() && !e.hasTracked(c) {
			continue
		}
		markCheck(e)
	}
}

func (c *signalCore) markSubsDirty() {
	if len(c.subs) == 0 {
		if e := c.sub0; e != nil && (!e.isRunning() || e.hasTracked(c)) {
			markDirty(e)
		}
		return
	}
	for _, ent := range c.subs {
		e := ent.sub
		if e.isRunning() && !e.hasTracked(c) {
			continue
		}
		markDirty(e)
	}
}

// downstream is a memo seen from its Computation: carries staleness on to the
// memo's readers and dispatches compute, version refresh, and disconnect
// without per-instance closure allocations.
type downstream interface {
	markSubsCheck()
	hasSubs() bool
	computeMemoIn(sc *Scope)
	refreshVersionIn(sc *Scope)
	disconnectMemo()
}

// versionKeptBit is set in StateValue.version when DevKeep registers s with
// devstate, enabling striped lock synchronization for cross-goroutine saveKept
// reads without keeping a mutex field on StateValue.
const versionKeptBit uint64 = 1 << 63

// Format formats like fmt.Sprintf, with each argument that is an AnyReader
// replaced by the value it holds now. Read inside a computation, those
// arguments are tracked like any other read.
func Format(format string, args []any) string {
	vals := make([]any, len(args))
	for i, a := range args {
		if r, ok := a.(AnyReader); ok {
			vals[i] = GetAny(r)
		} else {
			vals[i] = a
		}
	}
	return fmt.Sprintf(format, vals...)
}

// GetAny returns the value as any and subscribes, for Sprintf.
func (s *StateValue[T]) getAnyIn(sc *Scope) any { return s.getIn(sc) }

// StateValue is a reactive value. Reads inside an Effect subscribe to it; writes
// mark every subscriber dirty so the next frame recomputes them.
type StateValue[T any] struct {
	// The runtime the value was made in, in a ggui_debug build, for the
	// UI-goroutine check; empty, and first so as not to be padded,
	// otherwise. See thread_debug.go.
	valueThread

	// Pointer-bearing fields come before scalar fields so GC ptrdata ends
	// early for non-pointer T (int, float64, bool, Rect, Size, etc.).
	// signalCore places subs last among pointer-bearing fields so its len/cap
	// words sit outside ptrdata (32 B ptrdata, 72 B total for int).
	eq func(a, b T) bool
	signalCore
	val T
}

func (s *StateValue[T]) bindingKey() any { return s }

// State creates a StateValue holding v. T is inferred from the argument, so
// State(0) is a *StateValue[int] and State("") a *StateValue[string]; name it
// explicitly (State[float64](0), State[Widget](nil)) when the literal would
// infer the wrong type or none at all. Writing an equal value is a no-op
// when T has an Equal method or is comparable; see WithEqual to supply
// equality for other types, or to pass nil so that every write notifies.
func State[T any](v T) *StateValue[T] {
	return &StateValue[T]{valueThread: madeHere(), val: v, eq: ComparableEqual[T]()}
}

// InitState initializes a zero-value embedded StateValue in place with value v
// and equality comparator eq, preserving UI-thread ownership in ggui_debug
// builds without notifying or advancing global generation counters.
func InitState[T any](s *StateValue[T], v T, eq func(a, b T) bool) {
	s.valueThread = madeHere()
	s.val = v
	s.eq = eq
}

// equaler is the equality a type declares for itself, as time.Time does.
// A value that has it is compared with it, so a struct holding a slice or a
// map still drops redundant writes.
type equaler[T any] interface{ Equal(T) bool }

// Pre-boxed concrete comparators for built-in primitive types so
// ComparableEqual avoids both reflect lookups and per-Set interface boxing.
var (
	eqBoolAny       any = func(a, b bool) bool { return a == b }
	eqIntAny        any = func(a, b int) bool { return a == b }
	eqInt8Any       any = func(a, b int8) bool { return a == b }
	eqInt16Any      any = func(a, b int16) bool { return a == b }
	eqInt32Any      any = func(a, b int32) bool { return a == b }
	eqInt64Any      any = func(a, b int64) bool { return a == b }
	eqUintAny       any = func(a, b uint) bool { return a == b }
	eqUint8Any      any = func(a, b uint8) bool { return a == b }
	eqUint16Any     any = func(a, b uint16) bool { return a == b }
	eqUint32Any     any = func(a, b uint32) bool { return a == b }
	eqUint64Any     any = func(a, b uint64) bool { return a == b }
	eqUintptrAny    any = func(a, b uintptr) bool { return a == b }
	eqFloat32Any    any = func(a, b float32) bool { return a == b }
	eqFloat64Any    any = func(a, b float64) bool { return a == b }
	eqComplex64Any  any = func(a, b complex64) bool { return a == b }
	eqComplex128Any any = func(a, b complex128) bool { return a == b }
	eqStringAny     any = func(a, b string) bool { return a == b }

	comparableEqualCache sync.Map // map[reflect.Type]any (func(T, T) bool or nil)
)

// ComparableEqual returns the test Set uses to drop redundant writes: the
// type's own Equal method, else == for comparable T containing no interface
// fields, else nil. Interfaces are excluded from ==: they compare fine until
// holding a dynamic value that does not, at which point == panics.
func ComparableEqual[T any]() func(a, b T) bool {
	switch any((*T)(nil)).(type) {
	case *bool:
		return eqBoolAny.(func(T, T) bool)
	case *int:
		return eqIntAny.(func(T, T) bool)
	case *int8:
		return eqInt8Any.(func(T, T) bool)
	case *int16:
		return eqInt16Any.(func(T, T) bool)
	case *int32:
		return eqInt32Any.(func(T, T) bool)
	case *int64:
		return eqInt64Any.(func(T, T) bool)
	case *uint:
		return eqUintAny.(func(T, T) bool)
	case *uint8:
		return eqUint8Any.(func(T, T) bool)
	case *uint16:
		return eqUint16Any.(func(T, T) bool)
	case *uint32:
		return eqUint32Any.(func(T, T) bool)
	case *uint64:
		return eqUint64Any.(func(T, T) bool)
	case *uintptr:
		return eqUintptrAny.(func(T, T) bool)
	case *float32:
		return eqFloat32Any.(func(T, T) bool)
	case *float64:
		return eqFloat64Any.(func(T, T) bool)
	case *complex64:
		return eqComplex64Any.(func(T, T) bool)
	case *complex128:
		return eqComplex128Any.(func(T, T) bool)
	case *string:
		return eqStringAny.(func(T, T) bool)
	}

	t := reflect.TypeFor[T]()
	if cached, ok := comparableEqualCache.Load(t); ok {
		if cached == nil {
			return nil
		}
		return cached.(func(T, T) bool)
	}

	var eq func(a, b T) bool
	if t.Implements(reflect.TypeFor[equaler[T]]()) {
		switch t.Kind() {
		case reflect.Pointer:
			var zero T
			zeroAny := any(zero)
			eq = func(a, b T) bool {
				aNil := any(a) == zeroAny
				bNil := any(b) == zeroAny
				if aNil || bNil {
					return aNil && bNil
				}
				return any(a).(equaler[T]).Equal(b)
			}
		case reflect.Interface:
			eq = func(a, b T) bool {
				// Guard both nil receivers and nil arguments (including typed-nil
				// pointers wrapped in interfaces) so Equal implementations cannot
				// dereference nil and equality stays symmetric.
				av := reflect.ValueOf(&a).Elem()
				bv := reflect.ValueOf(&b).Elem()
				aNil, bNil := av.IsNil(), bv.IsNil()
				if aNil || bNil {
					return aNil && bNil
				}
				ae, be := av.Elem(), bv.Elem()
				aeNil, beNil := isNilRef(ae), isNilRef(be)
				if aeNil || beNil {
					return aeNil && beNil && ae.Type() == be.Type()
				}
				return any(a).(equaler[T]).Equal(b)
			}
		default:
			eq = func(a, b T) bool {
				return any(a).(equaler[T]).Equal(b)
			}
		}
	} else if safeComparable(t) {
		eq = func(a, b T) bool { return any(a) == any(b) }
	}

	if eq == nil {
		comparableEqualCache.Store(t, nil)
		return nil
	}
	comparableEqualCache.Store(t, eq)
	return eq
}

// isNilRef reports whether a concrete value wrapped inside an interface is a nil
// reference (e.g., a typed-nil pointer receiver).
func isNilRef(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Chan, reflect.Func, reflect.Interface:
		return v.IsNil()
	default:
		return false
	}
}

// safeComparable reports whether == on two values of t can never panic at
// runtime: t is comparable and contains no interface type, directly or inside
// structs or arrays.
func safeComparable(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.String, reflect.Pointer, reflect.UnsafePointer, reflect.Chan:
		return true
	case reflect.Array:
		return safeComparable(t.Elem())
	case reflect.Struct:
		for field := range t.Fields() {
			if !safeComparable(field.Type) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// WithEqual sets the test Set uses to drop redundant writes, and returns s so
// it can be chained onto State. Passing nil makes every write notify.
func (s *StateValue[T]) WithEqual(eq func(a, b T) bool) *StateValue[T] {
	s.eq = eq
	return s
}

// Get returns the current value and subscribes the running Effect, if any.
func (s *StateValue[T]) getIn(sc *Scope) T {
	s.checkThread("StateValue.Get")
	if sc == nil {
		if s.version&versionKeptBit != 0 {
			mu := keptLock(&s.signalCore)
			mu.Lock()
			v := s.val
			mu.Unlock()
			return v
		}
		return s.val
	}
	e := sc.listener
	if Debug && e == nil && sc.depsTarget == nil && sc.building {
		reportSnapshot()
	}

	needSub := false
	core := &s.signalCore
	if e != nil && !e.isDisposed() {
		if i := int(e.trackIdx); i < len(e.sources) && e.sources[i].src == core {
			e.trackIdx = int32(i + 1)
		} else if len(e.sources) == 0 {
			needSub = true
		} else if i == 0 || e.sources[i-1].src != core {
			needSub = !e.trackSourceSlow(core)
		}
	}

	if needSub {
		srcIdx := e.insertSource(core)
		subIdx := core.subscribe(e, srcIdx)
		e.sources[srcIdx].subIdx = subIdx
	}

	var v T
	var ver uint64
	if s.version&versionKeptBit != 0 {
		mu := keptLock(core)
		mu.Lock()
		v = s.val
		ver = s.version
		mu.Unlock()
	} else {
		v = s.val
		ver = s.version
	}
	if sc.measuring != nil {
		sc.measuring(s, ver)
	}
	if dt := sc.depsTarget; dt != nil {
		addDepVer(dt, s, ver)
	}
	return v
}

func addDepVer(dt *[]depVer, src LayoutSource, ver uint64) {
	deps := *dt
	n := len(deps)
	if n > 0 && deps[n-1].src == src {
		return
	}
	// Deduplicate short alternating reads (e.g. a, b, a, b in a loop) in place.
	if n <= 8 {
		for i := range n - 1 {
			if deps[i].src == src {
				return
			}
		}
	}
	*dt = append(deps, depVer{src, ver})
}

// Set stores v and invalidates every subscriber. A write equal to the current
// value changes nothing and notifies no one.
func (s *StateValue[T]) setIn(sc *Scope, v T) {
	if sc != nil && sc.derivedDepth > 0 {
		panic("ggui: state write inside Derived")
	}
	s.store(sc, v, false)
}

// store is Set without the Derived check, for a memo storing its value; sc
// is the running goroutine's active Scope, or nil when outside any active scope.
// When force is true, equality is skipped (used on a DerivedValue's first
// evaluation so it never compares against an uninitialized zero value).
func (s *StateValue[T]) store(sc *Scope, v T, force bool) {
	s.checkThread("StateValue.Set")
	kept := s.version&versionKeptBit != 0
	if !force && s.eq != nil {
		var cur T
		if kept {
			mu := keptLock(&s.signalCore)
			mu.Lock()
			cur = s.val
			mu.Unlock()
		} else {
			cur = s.val
		}
		if s.eq(cur, v) {
			return
		}
	}
	if kept {
		mu := keptLock(&s.signalCore)
		mu.Lock()
		s.val = v
		s.version++
		mu.Unlock()
	} else {
		s.val = v
		s.version++
	}
	var onFree, onWrite func()
	// Lazy Derived recomputation derives from upstream StateValues that
	// already bumped stateGen/layoutGen/freeGen and triggered onFree/noteWrite.
	if s.memo == nil {
		gen := genSeq.Add(1)
		if sc == nil {
			genCacheBumpState(goroutineID(), gen)
		} else {
			onWrite = sc.onWrite
			sc.stateGen = gen
			if sc.writes != nil {
				noteWrite(sc.writes)
			}
			sc.layoutGen = gen
			if sc.contained == 0 {
				sc.freeGen = gen
				onFree = sc.onFree
			}
		}
	}

	s.markSubsDirty()
	if onFree != nil {
		onFree()
	}
	if onWrite != nil {
		onWrite()
	}
}

// Update applies fn to the current value and stores the result. Like Set
// it belongs on the UI thread; it is not an atomic read-modify-write for
// goroutines, which hand their result back with App.Post.
func (s *StateValue[T]) update(fn func(T) T) {
	var cur T
	if s.version&versionKeptBit != 0 {
		mu := keptLock(&s.signalCore)
		mu.Lock()
		cur = s.val
		mu.Unlock()
	} else {
		cur = s.val
	}
	Set(s, fn(cur))
}

func (s *StateValue[T]) LayoutVersion() uint64 {
	if s.memo != nil && !s.memo.isDisposed() {
		if s.memo.cell != nil {
			s.memo.cell.refreshVersionIn(nil)
		} else {
			Refresh(s.memo)
		}
	}
	return s.version
}

// Toggle flips a writable boolean.
func Toggle(s Writable[bool]) { s.update(func(b bool) bool { return !b }) }

// Number is any built-in numeric type accepted by Add.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Add adds d to a writable number.
func Add[N Number](s Writable[N], d N) { s.update(func(n N) N { return n + d }) }

// Append adds items to a writable slice, in a new slice so the
// change is noticed.
func Append[T any](s Writable[[]T], items ...T) {
	s.update(func(ts []T) []T { return append(slices.Clip(ts), items...) })
}

// Remove drops every item of a writable slice that drop accepts, into a new
// slice. Nothing is set, so nothing notifies, when no item matched.
func Remove[T any](s Writable[[]T], drop func(T) bool) {
	ts := Peek(s)
	out := ts[:0:0]
	for _, t := range ts {
		if !drop(t) {
			out = append(out, t)
		}
	}
	if len(out) != len(ts) {
		Set(s, out)
	}
}

// Untrack runs fn without subscribing the running Effect or DerivedValue to
// the signals fn reads. Effects created inside still belong to the running Effect.
func Untrack[T any](fn func() T) T {
	sc := peekCurrent()
	if sc == nil || (sc.listener == nil && sc.depsTarget == nil && !sc.building) {
		return fn()
	}
	sc.depth++
	return untracked(sc, false, fn)
}

// Build runs fn, which builds widgets, untracked. A signal read directly in
// it is a snapshot the widgets it builds never see change, which is almost
// never what was meant; a ggui_debug build reports each place that does,
// once. A read inside Untrack is a snapshot asked for, and a computation fn
// creates, such as a Derived or an Observe, tracks its own reads as usual.
func Build[T any](fn func() T) T { return untracked(pushScope(nil), true, fn) }

// untracked runs fn with no listener or DerivedValue dependency recorder,
// building or not. Caller has already incremented sc.depth.
func untracked[T any](sc *Scope, building bool, fn func() T) T {
	prevListener, prevDeps, wasBuilding := sc.listener, sc.depsTarget, sc.building
	sc.setTracking(nil, nil)
	sc.building = building
	defer func() {
		sc.setTracking(prevListener, prevDeps)
		sc.building = wasBuilding
		popScope(sc)
	}()
	return fn()
}

// ToggleKey flips whether key is in a set held in a signal: a map whose
// keys are its members, as the rows folded away or the ones checked are
// kept. The map is copied, so the change is noticed, and a key taken out
// is deleted, so the set's length is its count.
func ToggleKey[M ~map[K]bool, K comparable](s Writable[M], key K) {
	SetKeys(s, !Peek(s)[key], key)
}

// SetKeys puts keys in a set held in a signal when on, and takes them out
// otherwise, as ToggleKey does one. Nothing is set, so nothing notifies,
// when the set has them already, or none of them.
func SetKeys[M ~map[K]bool, K comparable](s Writable[M], on bool, keys ...K) {
	cur := Peek(s)
	if !slices.ContainsFunc(keys, func(k K) bool { return cur[k] != on }) {
		return
	}
	size := len(cur)
	if on {
		size += len(keys)
	}
	next := make(M, size)
	for k, v := range cur {
		if v {
			next[k] = true
		}
	}
	for _, k := range keys {
		if on {
			next[k] = true
		} else {
			delete(next, k)
		}
	}
	Set(s, next)
}

// UntrackGuard restores a tracking scope paused with BeginUntrack.
type UntrackGuard struct {
	sc           *Scope
	prevListener *Computation
	prevDeps     *[]depVer
	wasBuilding  bool
}

// BeginUntrack pauses subscription tracking on the current goroutine's scope
// without allocating a closure. Callers must invoke g.End() (typically via defer).
func BeginUntrack() UntrackGuard {
	sc := peekCurrent()
	if sc == nil || (sc.listener == nil && sc.depsTarget == nil && !sc.building) {
		return UntrackGuard{}
	}
	sc.depth++
	prevListener, prevDeps, wasBuilding := sc.listener, sc.depsTarget, sc.building
	sc.setTracking(nil, nil)
	sc.building = false
	return UntrackGuard{sc: sc, prevListener: prevListener, prevDeps: prevDeps, wasBuilding: wasBuilding}
}

// End restores the previous tracking state when BeginUntrack changed it.
func (g UntrackGuard) End() {
	if g.sc == nil {
		return
	}
	g.sc.setTracking(g.prevListener, g.prevDeps)
	g.sc.building = g.wasBuilding
	popScope(g.sc)
}

// UntrackDo runs fn without subscribing the running Effect to what it reads,
// for side effects that return no value.
func UntrackDo(fn func()) {
	g := BeginUntrack()
	if g.sc != nil {
		defer g.End()
	}
	fn()
}
