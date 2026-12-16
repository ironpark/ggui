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

// The running computation, the owner new computations join and the layout
// recorder a read reports to are the running goroutine's; see scope. This
// mirrors Svelte's automatic dependency tracking and Solid's ownership
// tree: nothing is declared, reads and creations are observed.

// source is anything an effect can subscribe to.
type source interface {
	unsubscribe(e *Computation)
	// producer is the memo Computation that computes this source, or nil for a
	// plain signal: how Refresh finds the upstream to settle first.
	producer() *Computation
}

// downstream is a memo's value seen from its Computation: the readers to carry
// staleness on to.
type downstream interface {
	markSubsCheck()
	hasSubs() bool
}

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
	mu      sync.Mutex
	val     T
	version uint64
	eq      func(a, b T) bool
	// Small subscriber sets use a linear scan. Larger sets keep an index
	// for constant-time subscription and removal.
	subs     []*Computation
	subIndex map[*Computation]int

	// memo is the Computation that computes this value, when the signal is a
	// DerivedValue's cell rather than state someone writes.
	memo *Computation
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

// equaler is the equality a type declares for itself, as time.Time does.
// A value that has it is compared with it, so a struct holding a slice or a
// map still drops redundant writes.
type equaler[T any] interface{ Equal(T) bool }

// ComparableEqual returns the test Set uses to drop redundant writes: the
// type's own Equal method, else == for comparable T containing no interface
// fields, else nil. Interfaces are excluded from ==: they compare fine until
// holding a dynamic value that does not, at which point == panics.
func ComparableEqual[T any]() func(a, b T) bool {
	t := reflect.TypeFor[T]()
	if t.Implements(reflect.TypeFor[equaler[T]]()) {
		if k := t.Kind(); k == reflect.Pointer || k == reflect.Interface {
			return func(a, b T) bool {
				// Guard both nil receivers and nil arguments (including typed-nil
				// pointers wrapped in interfaces) so Equal implementations cannot
				// dereference nil and equality stays symmetric.
				av := reflect.ValueOf(&a).Elem()
				bv := reflect.ValueOf(&b).Elem()
				aNil, bNil := av.IsNil(), bv.IsNil()
				if aNil || bNil {
					return aNil && bNil
				}
				if k == reflect.Interface {
					ae, be := av.Elem(), bv.Elem()
					aeNil, beNil := isNilRef(ae), isNilRef(be)
					if aeNil || beNil {
						return aeNil && beNil && ae.Type() == be.Type()
					}
				}
				return any(a).(equaler[T]).Equal(b)
			}
		}
		return func(a, b T) bool {
			return any(a).(equaler[T]).Equal(b)
		}
	}
	if !safeComparable(t) {
		return nil
	}
	return func(a, b T) bool { return any(a) == any(b) }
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
	s.mu.Lock()
	defer s.mu.Unlock()
	s.eq = eq
	return s
}

// Get returns the current value and subscribes the running Effect, if any.
func (s *StateValue[T]) getIn(sc *Scope) T {
	s.checkThread("StateValue.Get")
	if sc == nil {
		s.mu.Lock()
		v := s.val
		s.mu.Unlock()
		return v
	}
	e := sc.listener
	if Debug && e == nil && sc.building {
		reportSnapshot()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if e != nil && !e.disposed {
		if s.subscriberIndex(e) < 0 {
			if s.subIndex == nil && len(s.subs) == 8 {
				s.subIndex = make(map[*Computation]int, 16)
				for i, sub := range s.subs {
					s.subIndex[sub] = i
				}
			}
			if s.subIndex != nil {
				s.subIndex[e] = len(s.subs)
			}
			s.subs = append(s.subs, e)
			e.sources = append(e.sources, s)
		}
	}
	if sc.measuring != nil {
		sc.measuring(s, s.version)
	}
	return s.val
}

// producer implements source: non-nil only for a memo's cell.
func (s *StateValue[T]) producer() *Computation { return s.memo }

// markSubsCheck implements downstream: every reader of this memo may now be
// stale. Collected under the lock and marked outside it, as Set does.
func (s *StateValue[T]) markSubsCheck() {
	// This recurses down a chain of memos, so each level copies into an
	// array on its own stack: a buffer shared through the scope would be
	// taken by the outermost level and leave every inner one allocating.
	var small [8]*Computation
	s.mu.Lock()
	subs := append(small[:0], s.subs...)
	s.mu.Unlock()
	for _, e := range subs {
		markCheck(e)
	}
}

func (s *StateValue[T]) subscriberIndex(e *Computation) int {
	if s.subIndex == nil {
		return slices.Index(s.subs, e)
	}
	if i, ok := s.subIndex[e]; ok {
		return i
	}
	return -1
}

func (s *StateValue[T]) hasSubs() bool {
	s.mu.Lock()
	n := len(s.subs)
	s.mu.Unlock()
	return n > 0
}

func (s *StateValue[T]) unsubscribe(e *Computation) {
	s.mu.Lock()
	if i := s.subscriberIndex(e); i >= 0 {
		last := len(s.subs) - 1
		s.subs[i] = s.subs[last]
		if s.subIndex != nil {
			s.subIndex[s.subs[i]] = i
			delete(s.subIndex, e)
		}
		s.subs[last] = nil
		s.subs = s.subs[:last]
	}
	empty := len(s.subs) == 0
	s.mu.Unlock()
	if empty && s.memo != nil && s.memo.onLastUnsub != nil {
		sc := pushScope(nil)
		defer popScope(sc)
		if sc.drainingDisconnect || (sc.runEffectDepth > 0 && !e.disposed) {
			sc.pendingDisconnect = append(sc.pendingDisconnect, s.memo)
			return
		}
		base := len(sc.pendingDisconnect)
		sc.pendingDisconnect = append(sc.pendingDisconnect, s.memo)
		drainPendingDisconnect(sc, base)
	}
}

// Set stores v and invalidates every subscriber. A write equal to the current
// value changes nothing and notifies no one.
func (s *StateValue[T]) setIn(sc *Scope, v T) {
	if sc != nil && sc.derivedDepth > 0 {
		panic("ggui: state write inside Derived")
	}
	s.store(sc, v)
}

// swapLocked replaces s.val under s.mu and snapshots subscribers, using
// defer Unlock so a panicking s.eq never leaves s.mu locked.
func (s *StateValue[T]) swapLocked(sc *Scope, v T, small []*Computation, scratch *[]*Computation) (subs []*Computation, changed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.eq != nil && s.eq(s.val, v) {
		return nil, false
	}
	s.val = v
	s.version++
	if len(s.subs) == 0 {
		return nil, true
	}
	if len(s.subs) <= cap(small) || sc == nil {
		return append(small, s.subs...), true
	}
	// The copy goes into the scope's scratch buffer, taken for the length
	// of the marking, so a write reaching a thousand readers allocates
	// nothing. Marking runs no user code, but a write it somehow led to
	// would find the buffer gone and make its own.
	large := append(sc.subsScratch[:0], s.subs...)
	sc.subsScratch = nil
	*scratch = large
	return large, true
}

// store is Set without the Derived check, for a memo storing its value; sc
// is the running goroutine's active Scope, or nil when outside any active scope.
func (s *StateValue[T]) store(sc *Scope, v T) {
	s.checkThread("StateValue.Set")
	var small [8]*Computation
	var scratch []*Computation
	subs, changed := s.swapLocked(sc, v, small[:0], &scratch)
	if !changed {
		return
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

	for _, e := range subs {
		markDirty(e)
	}
	if scratch != nil {
		clear(scratch)
		sc.subsScratch = scratch[:0]
	}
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
	s.mu.Lock()
	cur := s.val
	s.mu.Unlock()
	Set(s, fn(cur))
}

func (s *StateValue[T]) LayoutVersion() uint64 {
	if s.memo != nil && !s.memo.disposed {
		if s.memo.onVersion != nil {
			s.memo.onVersion()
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

// Untrack runs fn without subscribing the running Effect to the signals fn
// reads. Effects created inside still belong to the running Effect.
func Untrack[T any](fn func() T) T {
	sc := peekCurrent()
	if sc == nil || (sc.listener == nil && !sc.building) {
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

// untracked runs fn with no listener, building or not. Caller has already
// incremented sc.depth.
func untracked[T any](sc *Scope, building bool, fn func() T) T {
	prev, wasBuilding := sc.listener, sc.building
	sc.setListener(nil)
	sc.building = building
	defer func() {
		sc.setListener(prev)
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

// UntrackDo runs fn without subscribing the running Effect to what it reads,
// for side effects that return no value.
func UntrackDo(fn func()) {
	Untrack(func() struct{} {
		fn()
		return struct{}{}
	})
}
