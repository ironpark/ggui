package ggui

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/devstate"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// Signals are opaque handles. Read, UI, and Probe grant access for a turn.
type (
	// Source is a sealed read-only reactive source.
	Source[T any] = reactive.Source[T]
	// Readable is anything a computation can read and subscribe to.
	Readable[T any] = reactive.Readable[T]
	// Writable is anything a caller can write.
	Writable[T any] = reactive.Writable[T]
	// Binding is both, as a widget takes for two-way state.
	Binding[T any] = reactive.Binding[T]
	// StateValue is a signal: the unit of reactive state.
	StateValue[T any] = reactive.StateValue[T]
	// DerivedValue is a memo: a value computed from other signals.
	DerivedValue[T any] = reactive.DerivedValue[T]
	// Lens is a two-way view onto part of a StateValue.
	Lens[U any] = reactive.Lens[U]
	// Store makes a plain Go model something the UI follows: Select picks
	// what it shows, and UI.Edit publishes a change.
	Store[M any] = reactive.Store[M]
	// Cleanup is what an Effect returns to undo itself.
	Cleanup = reactive.Cleanup
	// Action is an event handler that runs on the UI thread with UI capability.
	Action = func(UI)
	// UIAction is an alias for Action.
	UIAction = Action
)

// State returns a new signal holding v.
func State[T any](v T) *StateValue[T] { return reactive.State(v) }

const maxUntrackedEnvMemos = 32

func untrackedReadEnv() (Env, bool) { return reactive.Untrack(currentEnv), true }

// Derived returns a memo of fn, recomputed when what it reads changes.
// If fn never calls r.Env(), it uses a single memo with zero Env overhead.
// If fn calls r.Env(), evaluations are isolated per subtree Env revision so
// derivedHost implements reactive.ContextHooks[T] without allocating per-Derived
// closures or Env routing tables until fn actually calls r.Env().
type derivedHost[T any] struct {
	primary *DerivedValue[T]
	fn      func(Read) T
	savedEq func(T, T) bool
	router  atomic.Pointer[derivedEnvRouter[T]]
	// Primary computations cannot overlap. Keeping readEnv/gotEnv on the host
	// avoids escaping local variables on every recomputation (0 allocs/turn).
	gotEnv  Env
	readEnv bool
}

type derivedEnvRouter[T any] struct {
	mu             sync.Mutex
	primaryEnvSet  bool
	primaryEnv     Env
	envMemos       map[uint64]*DerivedValue[T]
	untrackedMemos map[uint64]*DerivedValue[T]
}

func peekActiveParentEnv() (Env, bool) {
	w := activeWorld()
	n := len(w.derivedParents)
	if n == 0 {
		return currentEnv(), true
	}
	rf := w.derivedParents[n-1]
	w.derivedParents = w.derivedParents[:n-1]
	defer func() { w.derivedParents = append(w.derivedParents, rf) }()
	if rf == nil {
		return currentEnv(), true
	}
	return reactive.Untrack(func() Env {
		if rf.envFn != nil {
			if live, ok := rf.envFn(); ok {
				return live
			}
		}
		if rf.hasEnv {
			return rf.env
		}
		return currentEnv()
	}), true
}

func (h *derivedHost[T]) ensureRouter() *derivedEnvRouter[T] {
	if r := h.router.Load(); r != nil {
		return r
	}
	nr := &derivedEnvRouter[T]{}
	if h.router.CompareAndSwap(nil, nr) {
		return nr
	}
	return h.router.Load()
}

func (h *derivedHost[T]) computePrimary() T {
	if rt := h.router.Load(); rt != nil {
		rt.mu.Lock()
		pinned := rt.primaryEnvSet
		pEnv := rt.primaryEnv
		rt.mu.Unlock()
		if pinned {
			return withRead(pEnv, true, h.fn)
		}
	}
	w := activeWorld()
	envFn := untrackedReadEnv
	if n := len(w.derivedParents); n > 0 && w.derivedParents[n-1] != nil {
		envFn = peekActiveParentEnv
	}
	h.readEnv, h.gotEnv = false, Env{}
	defer func() { h.gotEnv = Env{} }()
	v := withReadOpts(Env{}, false, envFn, &h.readEnv, &h.gotEnv, h.fn)
	if h.readEnv {
		rt := h.ensureRouter()
		rt.mu.Lock()
		if !rt.primaryEnvSet {
			rt.primaryEnv = h.gotEnv
			rt.primaryEnvSet = true
		}
		rt.mu.Unlock()
		w.derivedDetectedEnv = true
	}
	return v
}

func (h *derivedHost[T]) makeEnvMemo(rt *derivedEnvRouter[T], env Env, tracked bool) *DerivedValue[T] {
	rev := env.rev
	sub := reactive.Derived(func() T {
		return withRead(env, true, h.fn)
	})
	if h.savedEq != nil {
		sub.WithEqual(h.savedEq)
	}
	if tracked {
		reactive.SetOnDisconnect(sub, func() {
			rt.mu.Lock()
			if rt.envMemos[rev] == sub {
				delete(rt.envMemos, rev)
			}
			rt.mu.Unlock()
		})
	}
	return sub
}

func (h *derivedHost[T]) GetIn(ctx any) T {
	if h.primary.Disposed() {
		return reactive.GetPrimary(h.primary)
	}
	rt := h.router.Load()
	if rt == nil {
		if h.primary.IsClean() {
			return reactive.GetPrimary(h.primary)
		}
		var parentFrame *readFrame
		if rf, ok := ctx.(*readFrame); ok {
			parentFrame = rf
		} else if r, ok := ctx.(Read); ok {
			parentFrame = r.frame
		}
		w := activeWorld()
		prevDetected := w.derivedDetectedEnv
		w.derivedParents = append(w.derivedParents, parentFrame)
		w.derivedDetectedEnv = false
		done := false
		defer func() {
			if !done {
				w.derivedParents[len(w.derivedParents)-1] = nil
				w.derivedParents = w.derivedParents[:len(w.derivedParents)-1]
				w.derivedDetectedEnv = prevDetected
			}
		}()
		val := reactive.GetPrimary(h.primary)
		detected := w.derivedDetectedEnv
		w.derivedParents[len(w.derivedParents)-1] = nil
		w.derivedParents = w.derivedParents[:len(w.derivedParents)-1]
		w.derivedDetectedEnv = prevDetected
		done = true
		if detected {
			if parentFrame != nil {
				_ = parentFrame.readEnv()
			} else {
				_ = currentEnv()
			}
		}
		return val
	}

	var env Env
	if rf, ok := ctx.(*readFrame); ok && rf != nil {
		env = rf.readEnv()
	} else if r, ok := ctx.(Read); ok {
		env = r.Env()
	} else {
		env = currentEnv()
	}
	rev := env.rev

	rt.mu.Lock()
	if rt.primaryEnvSet && rev == rt.primaryEnv.rev {
		rt.mu.Unlock()
		return reactive.GetPrimary(h.primary)
	}
	tracked := reactive.HasListener()
	var sub *DerivedValue[T]
	if tracked {
		sub = rt.envMemos[rev]
		if sub == nil {
			if u := rt.untrackedMemos[rev]; u != nil {
				delete(rt.untrackedMemos, rev)
				sub = u
				reactive.SetOnDisconnect(sub, func() {
					rt.mu.Lock()
					if rt.envMemos[rev] == sub {
						delete(rt.envMemos, rev)
					}
					rt.mu.Unlock()
				})
			} else {
				sub = h.makeEnvMemo(rt, env, true)
			}
			if rt.envMemos == nil {
				rt.envMemos = make(map[uint64]*DerivedValue[T])
			}
			rt.envMemos[rev] = sub
		}
	} else {
		if s := rt.envMemos[rev]; s != nil {
			sub = s
		} else if u := rt.untrackedMemos[rev]; u != nil {
			sub = u
		} else {
			sub = h.makeEnvMemo(rt, env, false)
			if rt.untrackedMemos == nil {
				rt.untrackedMemos = make(map[uint64]*DerivedValue[T])
			}
			if len(rt.untrackedMemos) >= maxUntrackedEnvMemos {
				clear(rt.untrackedMemos)
			}
			rt.untrackedMemos[rev] = sub
		}
	}
	rt.mu.Unlock()
	return reactive.Get(sub)
}

func (h *derivedHost[T]) OnWithEqual(eq func(T, T) bool) {
	h.savedEq = eq
	rt := h.router.Load()
	if rt == nil {
		return
	}
	rt.mu.Lock()
	var subs []*DerivedValue[T]
	for _, s := range rt.envMemos {
		subs = append(subs, s)
	}
	for _, s := range rt.untrackedMemos {
		subs = append(subs, s)
	}
	rt.mu.Unlock()
	for _, s := range subs {
		s.WithEqual(eq)
	}
}

func (h *derivedHost[T]) OnDispose() {
	rt := h.router.Load()
	if rt == nil {
		return
	}
	rt.mu.Lock()
	var subs []*DerivedValue[T]
	for _, s := range rt.envMemos {
		subs = append(subs, s)
	}
	for _, s := range rt.untrackedMemos {
		subs = append(subs, s)
	}
	clear(rt.envMemos)
	clear(rt.untrackedMemos)
	rt.mu.Unlock()
	for _, s := range subs {
		s.Dispose()
	}
}

// reading the same Derived under sibling Provide subtrees never pollutes the
// cache across subtrees, and tracked per-Env memos are evicted automatically
// when their last subscriber disconnects.
func Derived[T any](fn func(r Read) T) *DerivedValue[T] {
	if fn == nil {
		panic("ggui: Derived requires a non-nil callback")
	}
	h := &derivedHost[T]{fn: fn}
	h.primary = reactive.Derived(h.computePrimary)
	reactive.SetContextHooks[T](h.primary, h)
	return h.primary
}

type unformattableHandle interface{ isUnformattableHandle() }

var reactivePkgPath = reflect.TypeFor[reactive.Scope]().PkgPath()

func isStoreType(t reflect.Type) bool {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t != nil && t.PkgPath() == reactivePkgPath && strings.HasPrefix(t.Name(), "Store[")
}

func isNilArg(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// ValidateFormatArgs checks formatting arguments at construction time and
// panics immediately if any argument is an unformattable framework handle
// (Widget, Build, Read, UI, Port, Store, ResourceValue), a typed-nil reactive
// source, or a zero-value Lifted source. Untyped nil is allowed as a normal fmt
// argument.
func ValidateFormatArgs(caller string, args []any) {
	for i, arg := range args {
		if arg == nil {
			continue
		}
		if _, ok := arg.(Widget); ok {
			panic(fmt.Sprintf("ggui: %s argument %d is an unformattable Widget (%T)", caller, i, arg))
		}
		if _, ok := arg.(unformattableHandle); ok {
			panic(fmt.Sprintf("ggui: %s argument %d is an unformattable framework handle (%T)", caller, i, arg))
		}
		rv := reflect.ValueOf(arg)
		if isStoreType(rv.Type()) {
			panic(fmt.Sprintf("ggui: %s argument %d is an unformattable Store (%T)", caller, i, arg))
		}
		if isNilArg(rv) {
			if _, ok := arg.(reactive.AnyReader); ok {
				panic(fmt.Sprintf("ggui: %s argument %d is a nil reactive source (%T)", caller, i, arg))
			}
			if _, ok := arg.(interface{ readAny(Read) any }); ok {
				panic(fmt.Sprintf("ggui: %s argument %d is a nil reactive source (%T)", caller, i, arg))
			}
			if _, ok := arg.(interface{ isInvalidSource() bool }); ok {
				panic(fmt.Sprintf("ggui: %s argument %d is a nil reactive source (%T)", caller, i, arg))
			}
			continue
		}
		if inv, ok := arg.(interface{ isInvalidSource() bool }); ok && inv.isInvalidSource() {
			panic(fmt.Sprintf("ggui: %s argument %d is a zero Lifted source (%T)", caller, i, arg))
		}
	}
}

func resolveFormatArg(r Read, arg any) any {
	switch v := arg.(type) {
	case interface{ readAny(Read) any }:
		return v.readAny(r)
	case reactive.ContextualAny:
		return reactive.ReadAnyContext(v, r.frame)
	case reactive.AnyReader:
		return reactive.GetAny(v)
	default:
		return arg
	}
}

// ReadFormatArg unwraps a single formatting argument inside r: a Source/Lifted
// implementing readAny is evaluated with r, an AnyReader via GetAny, and any
// other value is returned unchanged.
func ReadFormatArg(r Read, arg any) any {
	r.mustValid()
	return resolveFormatArg(r, arg)
}

func formatWithRead(r Read, format string, args []any) string {
	var resolved []any
	if len(args) > 0 {
		resolved = make([]any, len(args))
		for i, a := range args {
			resolved[i] = resolveFormatArg(r, a)
		}
	}
	return fmt.Sprintf(format, resolved...)
}

// FormatEnv formats like fmt.Sprintf inside a tracked Read context bound to
// env. Arguments implementing Source/Lifted are unwrapped with that Read so
// they observe env directly; other AnyReader arguments are unwrapped via GetAny.
func FormatEnv(env Env, format string, args []any) string {
	return withRead(env, true, func(r Read) string {
		return formatWithRead(r, format, args)
	})
}

type formatArgs struct {
	format string
	args   *[]any
}

var sprintfEval = NewLift(func(r Read, a formatArgs) string {
	if a.args == nil {
		return formatWithRead(r, a.format, nil)
	}
	return formatWithRead(r, a.format, *a.args)
})

// Sprintf formats like fmt.Sprintf, returning a stateless Source[string] that
// resolves Source/Lifted arguments in the reader's Read context and AnyReader
// arguments via GetAny on each read. It validates arguments at construction
// time and creates no computation or memo.
func Sprintf(format string, args ...any) Source[string] {
	ValidateFormatArgs("Sprintf", args)
	var argsPtr *[]any
	if len(args) > 0 {
		copied := append([]any(nil), args...)
		argsPtr = &copied
	}
	return sprintfEval.Bind(formatArgs{format, argsPtr})
}

// Map returns a memo of fn applied to r.
func Map[T, U any](r Readable[T], fn func(T) U) *DerivedValue[U] { return reactive.Map(r, fn) }

// Combine returns a memo of fn applied to a and b.
func Combine[A, B, C any](a Readable[A], b Readable[B], fn func(A, B) C) *DerivedValue[C] {
	return reactive.Combine(a, b, fn)
}

// Combine3 derives a value from three reactive sources, as Combine does
// from two.
func Combine3[A, B, C, D any](a Readable[A], b Readable[B], c Readable[C], fn func(A, B, C) D) *DerivedValue[D] {
	return Derived(func(r Read) D { return fn(r.Get(a), r.Get(b), r.Get(c)) })
}

// Combine4 derives a value from four reactive sources. More than four read
// better in a Derived.
func Combine4[A, B, C, D, E any](a Readable[A], b Readable[B], c Readable[C], d Readable[D], fn func(A, B, C, D) E) *DerivedValue[E] {
	return Derived(func(r Read) E { return fn(r.Get(a), r.Get(b), r.Get(c), r.Get(d)) })
}

// Distinct follows r and passes a change on only when the new value
// differs from the last by equal: for a source that notifies more often
// than what reads it cares about, such as the Value of an EachKeyed row
// whose item is a struct that holds a slice, of which the row shows two
// fields.
//
//	shown := ggui.Distinct(it.Value, func(a, b Row) bool { return a.Name == b.Name && a.State == b.State })
//
// equal is given two values r held, never a zero value standing in for
// none: the first value is passed on as it is. Map with a function that
// picks the part read does the same for a part that compares by ==.
func Distinct[T any](r Readable[T], equal func(a, b T) bool) *DerivedValue[T] {
	if equal == nil {
		panic("ggui: Distinct requires a non-nil equal")
	}
	return Derived(func(rd Read) T { return rd.Get(r) }).WithEqual(equal)
}

// Root runs fn under a fresh owner and returns a function to dispose it.
func Root(fn func()) (dispose func()) { return reactive.Root(fn) }

// AssertUIThread checks that op is running on the UI goroutine for the
// current owner's runtime (or this goroutine's base runtime when there is no
// owner) under -tags ggui_debug, panicking with op in the message if not.
// Outside ggui_debug builds it is a no-op.
//
// Custom packages such as routers or stores that mutate reactive state or
// host-owned structures call it at their public entry points so off-thread
// calls are caught immediately in debug builds.
func AssertUIThread(op string) { reactive.CheckUIThread(op) }

// DevKeepActive reports whether ggui dev is keeping state for this process
// across rebuilds. Optional packages such as router use it to avoid
// allocating kept state (via StateValue.DevKeep) when the app is not running
// under ggui dev.
//
// Outside ggui dev it returns false without starting a goroutine or opening
// a connection; under ggui dev the first call establishes the session
// synchronously.
func DevKeepActive() bool { return devstate.On() }

// HasKey follows whether key is in a set held in a signal, and notifies
// only when that changes: a row that reads it is not told of the other
// rows' keys.
func HasKey[M ~map[K]bool, K comparable](s Readable[M], key K) *DerivedValue[bool] {
	return Derived(func(r Read) bool { return r.Get(s)[key] })
}

// Const returns a Source that never changes.
func Const[T any](v T) Source[T] { return reactive.Const(v) }

// NewStore wraps model.
func NewStore[M any](model M) *Store[M] { return reactive.NewStore(model) }

// Select is the part of the store's model fn picks, computed again when the
// store publishes a change and passed on to its readers only when it
// differs.
func Select[M, T any](s *Store[M], fn func(*M) T) *DerivedValue[T] { return reactive.Select(s, fn) }

// SelectBind is a Binding over the part of the model get picks: a control
// shows it and hands an edit to set, which runs as an Update.
func SelectBind[M, T any](s *Store[M], get func(*M) T, set func(*M, T)) Binding[T] {
	return reactive.SelectBind(s, get, set)
}

// EditCanceler is an optional binding capability for controls that preview
// edits during a gesture. A slider calls CancelEdit on PointerCancel so the
// binding can discard its preview without invoking the commit callback.
type EditCanceler interface {
	CancelEdit(UI)
}

// Bind adapts a getter and setter pair into a Binding, for controls that
// edit state owned by a model method rather than a signal. The getter
// should read a signal, through the model's StateValue, Lens or Field:
// one that reads plain storage, or a copy captured when the control was
// built, leaves the control showing a stale value, and a ggui_debug build
// says so the first time it runs. State.Field and State.Lens bind part of
// a struct directly.
func Bind[T any](get func(Read) T, set func(UI, T)) Binding[T] {
	if get == nil || set == nil {
		panic("ggui: Bind requires a getter and setter")
	}
	b := &funcBinding[T]{get: get, set: set, origin: reactive.Origin()}
	b.binding = reactive.Bind(func() T { return withRead(Env{}, false, b.read) }, func(v T) { RunAction(func(u UI) { set(u, v) }) })
	return b
}

// Direct capability calls preserve the caller's environment and owner.
// Widget bindings entered by the engine open a fresh turn above.
type funcBinding[T any] struct {
	binding[T]
	get     func(Read) T
	set     func(UI, T)
	origin  string
	checked bool
}

func (b *funcBinding[T]) read(r Read) T {
	if !reactive.Debug || b.checked {
		return b.get(r)
	}
	b.checked = true
	return countReads(b.origin, func() T { return b.get(r) })
}
func (b *funcBinding[T]) readAny(r Read) any { return b.read(r) }

// Controlled binds a control to value, a copy taken when the view was
// built, and asks set for a change instead of making it. It is for a
// control whose change the model may refuse, such as a mode switch that a
// form with an invalid entry blocks: a change set takes rebuilds the view
// with the new value, and one it refuses leaves the control showing value.
// Unlike Bind, it reads no signal on purpose, so the view around it must
// rebuild when the model changes.
//
//	ggui.View(mode, func(m int) ggui.Widget {
//		return ui.ToggleGroup(ggui.Controlled(m, model.SwitchMode)).Options(modes)
//	})
func Controlled[T any](value T, set func(T)) Binding[T] {
	return reactive.Bind(func() T { return value }, set)
}

// countReads runs get, telling a layout recording in progress about what it
// reads as usual, and reports a getter that read no signal.
func countReads[T any](origin string, get func() T) T {
	var v T
	reads := 0
	outer := reactive.Recorder()
	reactive.Measure(func(src reactive.LayoutSource, version uint64) {
		reads++
		if outer != nil {
			outer(src, version)
		}
	}, func() { v = get() })
	if reads == 0 {
		reactive.ReportOnce("bind "+origin, "ggui: the Bind getter at %s read no signal, so its control will not see changes made elsewhere; read a StateValue, or bind with State.Field or State.Lens", origin)
	}
	return v
}

// Not is true while r is false, as a control's BindDisabled wants a "can"
// turned around.
func Not(r Readable[bool]) *DerivedValue[bool] {
	if r == nil {
		panic("ggui: Not requires a non-nil source")
	}
	return Derived(func(rd Read) bool { return !rd.Get(r) })
}

// Or is true while any one of rs is, as a control disabled while busy or
// while nothing is selected is.
func Or(rs ...Readable[bool]) *DerivedValue[bool] {
	copied := slices.Clone(rs)
	for _, r := range copied {
		if r == nil {
			panic("ggui: Or requires non-nil sources")
		}
	}
	return Derived(func(rd Read) bool {
		for _, r := range copied {
			if rd.Get(r) {
				return true
			}
		}
		return false
	})
}

// And is true while every one of rs is true (vacuously true when rs is empty).
func And(rs ...Readable[bool]) *DerivedValue[bool] {
	copied := slices.Clone(rs)
	for _, r := range copied {
		if r == nil {
			panic("ggui: And requires non-nil sources")
		}
	}
	return Derived(func(rd Read) bool {
		for _, r := range copied {
			if !rd.Get(r) {
				return false
			}
		}
		return true
	})
}

// Equal is true while r's value equals target.
func Equal[T comparable](r Readable[T], target T) *DerivedValue[bool] {
	if r == nil {
		panic("ggui: Equal requires a non-nil source")
	}
	return Derived(func(rd Read) bool { return rd.Get(r) == target })
}

// NotEqual is true while r's value differs from target.
func NotEqual[T comparable](r Readable[T], target T) *DerivedValue[bool] {
	if r == nil {
		panic("ggui: NotEqual requires a non-nil source")
	}
	return Derived(func(rd Read) bool { return rd.Get(r) != target })
}

// Len follows the length of a slice held in r.
func Len[S ~[]E, E any](r Readable[S]) *DerivedValue[int] {
	if r == nil {
		panic("ggui: Len requires a non-nil source")
	}
	return Derived(func(rd Read) int { return len(rd.Get(r)) })
}

// IsEmpty is true while the slice held in r has length zero.
func IsEmpty[S ~[]E, E any](r Readable[S]) *DerivedValue[bool] {
	if r == nil {
		panic("ggui: IsEmpty requires a non-nil source")
	}
	return Derived(func(rd Read) bool { return len(rd.Get(r)) == 0 })
}

// NonEmpty is true while the slice held in r has at least one element.
func NonEmpty[S ~[]E, E any](r Readable[S]) *DerivedValue[bool] {
	if r == nil {
		panic("ggui: NonEmpty requires a non-nil source")
	}
	return Derived(func(rd Read) bool { return len(rd.Get(r)) > 0 })
}

// Remember returns the value made for key the last time the widgets around
// it were built, or makes one with init the first time. It is how state a
// View or Reactive builds outlives that View's rebuilds, as a field's draft
// should when the page around it is rebuilt:
//
//	ggui.View(fields, func(fs []Field) ggui.Widget {
//		rows := []ggui.Widget{}
//		for _, f := range fs {
//			text := ggui.Remember(f.ID, func() *ggui.StateValue[string] { return ggui.State(f.Value) })
//			rows = append(rows, ui.TextField(text))
//		}
//		return widget.Column(rows...)
//	})
//
// A value is kept while the builds around it keep asking for it: one a
// View's build stops asking for is let go when that build ends, and so is
// one asked for by a View its parent rebuilt without, and everything made
// in a Component, an If or Key branch or an Each row goes with it. init
// runs untracked under an owner of its own, so a Derived or an Effect it
// makes lives exactly as long as the value.
//
// Keys belong to the nearest Component, branch or row, together with the
// type of the value, so different kinds of state can share a key; two
// Views asking for one key and type share the value. Outside every
// builder, Remember just returns init().
func Remember[K comparable, T any](key K, init func() T) T {
	b, _ := reactive.Memory().(*boundary)
	if b == nil {
		return reactive.Untrack(init)
	}
	m := b.mem
	k := memoKey{key, reflect.TypeFor[T]()}
	e := m.entries[k]
	if e == nil {
		e = &memoEntry{}
		reactive.WithOwner(m.owner, func() {
			e.dispose = reactive.Root(func() { e.value = init() })
		})
		if m.entries == nil {
			m.entries = map[memoKey]*memoEntry{}
		}
		m.entries[k] = e
	}
	if e.hold(b) {
		b.asked = append(b.asked, k)
	}
	if e.value == nil {
		var zero T
		return zero
	}
	return e.value.(T)
}

// memory is what one Component, branch, row or app keeps remembered values
// in; it goes when its owner does, and the values with it.
type memory struct {
	owner        *reactive.Computation
	entries      map[memoKey]*memoEntry
	orphans      []memoKey // asked for by Views since disposed; see boundary.build
	pending      int       // unmounted child boundaries that haven't built yet
	queuedOrphan bool      // registered on world.orphanMems to sweep at endLayoutPass
}

func (m *memory) world() *world {
	if l := loopOf(m.owner); l != nil {
		return l.world()
	}
	if m.owner != nil {
		return worldOf(m.owner.Runtime())
	}
	return activeWorld()
}

func (m *memory) queueOrphanSweep() {
	if len(m.orphans) == 0 || m.queuedOrphan {
		return
	}
	w := m.world()
	if w == nil {
		return
	}
	m.queuedOrphan = true
	w.orphanMems = append(w.orphanMems, m)
}

func (m *memory) sweepOrphans() {
	if len(m.orphans) == 0 {
		return
	}
	orphans := m.orphans
	m.orphans = nil
	if m.owner != nil && m.owner.Disposed() {
		clear(m.entries)
		return
	}
	m.drop(orphans, func(e *memoEntry) bool { return e.pruneDisposed() })
}

type memoKey struct {
	key any
	typ reflect.Type
}

type memoEntry struct {
	value   any
	dispose func()
	holder0 *boundary // inline single-holder fast path (avoids map alloc)
	gen0    uint64
	holders map[*boundary]uint64 // overflow when >1 live boundary holds this entry
}

// hold records that b asked for e during b.gen, reporting whether this is the
// first time b asked in this build.
func (e *memoEntry) hold(b *boundary) bool {
	if e.holders == nil {
		if e.holder0 == nil || e.holder0.disposed {
			e.holder0, e.gen0 = b, b.gen
			return true
		}
		if e.holder0 == b {
			if e.gen0 == b.gen {
				return false
			}
			e.gen0 = b.gen
			return true
		}
		e.holders = map[*boundary]uint64{e.holder0: e.gen0, b: b.gen}
		e.holder0, e.gen0 = nil, 0
		return true
	}
	if seen, ok := e.holders[b]; ok && seen == b.gen {
		return false
	}
	e.holders[b] = b.gen
	return true
}

// release drops b's hold when b did not re-ask for e in gen, and reports
// whether no live holders remain.
func (e *memoEntry) release(b *boundary, gen uint64) bool {
	if e.holders == nil {
		if e.holder0 == b && e.gen0 != gen {
			e.holder0, e.gen0 = nil, 0
		}
		return e.holder0 == nil || e.holder0.disposed
	}
	if seen, ok := e.holders[b]; ok {
		if seen == gen && !b.disposed {
			return false
		}
		delete(e.holders, b)
	}
	for h := range e.holders {
		if !h.disposed {
			return false
		}
		delete(e.holders, h)
	}
	return true
}

// pruneDisposed removes disposed holders and reports whether none remain.
func (e *memoEntry) pruneDisposed() bool {
	if e.holders == nil {
		if e.holder0 != nil && e.holder0.disposed {
			e.holder0, e.gen0 = nil, 0
		}
		return e.holder0 == nil
	}
	for h := range e.holders {
		if h.disposed {
			delete(e.holders, h)
		}
	}
	return len(e.holders) == 0
}

// boundary is a builder Remember is asked in: a View or Reactive, which
// runs again, or the setup of a Component, branch, row or app, which runs
// once and owns the memory.
type boundary struct {
	mem       *memory
	own       memory    // the memory, when this builder owns it
	gen       uint64    // its builds so far
	asked     []memoKey // what its last build asked for
	prevAsked []memoKey // double-buffered slice reused across builds
	disposed  bool
	unmounted bool
}

// remembering runs fn, a builder that runs once, with a memory of its own
// that lasts as long as the owner running it.
func remembering[T any](fn func() T) T {
	b := &boundary{}
	b.own.owner = reactive.CurrentOwner()
	b.mem = &b.own
	prev := reactive.SwapMemory(b)
	defer reactive.SwapMemory(prev)
	return reactive.Build(fn)
}

// newBoundary is the boundary of a View or Reactive being made now, in the
// memory of the builder making it, or nil outside every builder.
func newBoundary() *boundary {
	parent, _ := reactive.Memory().(*boundary)
	if parent == nil {
		return nil
	}
	b := &boundary{mem: parent.mem, unmounted: true}
	parent.mem.pending++
	if reactive.CurrentOwner() != nil {
		reactive.OnCleanup(func() {
			if b.unmounted {
				b.unmounted = false
				b.mem.pending--
			}
			b.disposed = true
			if len(b.asked) > 0 {
				b.mem.orphans = append(b.mem.orphans, b.asked...)
				b.asked = nil
				b.mem.queueOrphanSweep()
			}
		})
	}
	return b
}

// build runs one build of the boundary, then lets go of what it asked for
// last time and not this time, and of what a View this build replaced
// asked for and no new one did.
func (b *boundary) build(fn func() Widget) Widget {
	if b == nil {
		return fn()
	}
	if b.unmounted {
		b.unmounted = false
		b.mem.pending--
	}
	b.gen++
	last := b.asked
	b.asked = b.prevAsked[:0]
	b.prevAsked = last
	prev := reactive.SwapMemory(b)
	defer func() {
		reactive.SwapMemory(prev)
		if len(last) > 0 {
			b.mem.drop(last, func(e *memoEntry) bool { return e.release(b, b.gen) })
			clear(last)
			b.prevAsked = last[:0]
		}
		if b.mem.pending == 0 && len(b.mem.orphans) > 0 {
			b.mem.sweepOrphans()
		}
	}()
	return fn()
}

// drop disposes the entries of keys that gone reports gone.
func (m *memory) drop(keys []memoKey, gone func(*memoEntry) bool) {
	for _, k := range keys {
		if e := m.entries[k]; e != nil && gone(e) {
			delete(m.entries, k)
			e.dispose()
		}
	}
}

// DraftValue is an edit held back from the value it edits until it is
// committed. Build one with Draft.
type DraftValue[T any] struct {
	binding[T]
	source Readable[T]
	commit func(T) error
	value  *StateValue[T]
	dirty  *StateValue[bool]
	err    *StateValue[string]
	eq     func(a, b T) bool
}

// Committer is a Binding that holds an edit back until it is committed, as
// a Draft does. A text input bound to one commits it when it loses focus
// or submits, and reverts it on Escape.
type Committer interface {
	// Commit hands the edit on and reports whether it was taken.
	Commit() bool
	// Revert drops the edit and any error, reporting whether there was
	// either.
	Revert() bool
}

// Draft is a Binding for a text field that edits source without writing
// it on every keystroke: the field shows source until it is edited, then
// the edit, until a commit hands the edit to commit. A commit that fails
// keeps the edit and shows commit's error through Error, so the user can
// repair it; Escape, or Revert, goes back to source.
//
//	name := ggui.Draft(ggui.Select(store, (*Project).Name), func(v string) error {
//		return project.Rename(v)
//	})
//	ui.Field("Name", ui.TextField(name)).BindError(name.Error())
//
// commit runs when the field loses focus or submits, as Commit does. It
// writes the value on to the model, and source follows from there; source
// may normalize what it was given. A Draft made in a View's build is lost
// with that build; keep one with Remember to have it, edit and error
// included, outlive the page rebuilding around it.
func Draft[T any](source Readable[T], commit func(T) error) *DraftValue[T] {
	d := &DraftValue[T]{
		source: source,
		commit: commit,
		value:  State(*new(T)),
		dirty:  State(false),
		err:    State(""),
		eq:     reactive.ComparableEqual[T](),
	}
	d.binding = reactive.Bind(d.get, d.set)
	return d
}

// Get returns the edit while there is one, and source otherwise.
func (d *DraftValue[T]) get() T {
	if reactive.Get(d.dirty) {
		return reactive.Get(d.value)
	}
	return reactive.Get(d.source)
}

// Set makes v the edit, or drops the edit when v is what source holds, and
// clears the error a failed commit left.
func (d *DraftValue[T]) set(v T) {
	if d.eq != nil && d.eq(v, reactive.Peek(d.source)) {
		reactive.Set(d.dirty, false)
	} else {
		reactive.Set(d.value, v)
		reactive.Set(d.dirty, true)
	}
	reactive.Set(d.err, "")
}

// Commit hands the edit to commit, if there is one, and reports whether it
// was taken. A failed commit keeps the edit and sets Error.
func (d *DraftValue[T]) Commit() bool {
	if !reactive.Peek(d.dirty) {
		return true
	}
	if err := d.commit(reactive.Peek(d.value)); err != nil {
		reactive.Set(d.err, err.Error())
		return false
	}
	reactive.Set(d.dirty, false)
	reactive.Set(d.err, "")
	return true
}

// Revert drops the edit and the error, and reports whether there was
// either.
func (d *DraftValue[T]) Revert() bool {
	had := reactive.Peek(d.dirty) || reactive.Peek(d.err) != ""
	reactive.Set(d.dirty, false)
	reactive.Set(d.err, "")
	return had
}

// Fail shows msg as the error, as a check made elsewhere does; Set and a
// commit clear it.
func (d *DraftValue[T]) Fail(msg string) { reactive.Set(d.err, msg) }

// Error is the error of the last failed commit, or Fail's, or "".
func (d *DraftValue[T]) Error() Readable[string] { return d.err }

// Dirty reports whether there is an edit not yet committed.
func (d *DraftValue[T]) Dirty() Readable[bool] { return d.dirty }

// AsyncStatus is the state of one asynchronous request.
type AsyncStatus uint8

const (
	Pending AsyncStatus = iota
	Ready
	Failed
)

// AsyncState is an atomic snapshot. Value is valid in Ready (including its
// zero value); Err is valid in Failed. RequestID identifies a request, not a
// frame, so fast requests still remount an Await branch.
type AsyncState[T any] struct {
	RequestID uint64
	Status    AsyncStatus
	Value     T
	Err       error
}

// ResourceOption configures input comparison before the first request.
type ResourceOption[I any] func(*resourceOptions[I])
type resourceOptions[I any] struct{ equal func(I, I) bool }

// ResourceEqual supplies input equality. Nil restarts on every notification.
func ResourceEqual[I any](equal func(I, I) bool) ResourceOption[I] {
	return func(options *resourceOptions[I]) { options.equal = equal }
}

// ResourceValue owns a cancellable asynchronous task. Read it on the UI
// goroutine; workers receive input snapshots and return results through Post.
type ResourceValue[T any] struct {
	source[AsyncState[T]]
	state    *StateValue[AsyncState[T]]
	reload   *StateValue[uint64]
	disposed bool
}

func (ResourceValue[T]) isUnformattableHandle() {}

// Resource tracks input on the UI goroutine and runs load on a worker. Create
// it in an app/probe setup or a mounted Component. Mutable input references
// must be copied by input before handing them to the worker.
func Resource[I, T any](input func(Read) I, load func(context.Context, I) (T, error), options ...ResourceOption[I]) *ResourceValue[T] {
	reactive.CheckUIThread("Resource")
	owner := reactive.CurrentOwner()
	post := loopPost(owner)
	if post == nil {
		panic("ggui: Resource requires an app or mounted component owner")
	}
	opts := resourceOptions[I]{equal: reactive.ComparableEqual[I]()}
	for _, option := range options {
		option(&opts)
	}
	source := Derived(input).WithEqual(opts.equal)
	r := &ResourceValue[T]{state: State(AsyncState[T]{Status: Pending}), reload: State(uint64(0))}
	r.source = r.state
	reactive.OnCleanup(func() { r.disposed = true })
	var requestID uint64
	var runner *reactive.Computation
	runner, _ = reactive.EffectWith(func() {
		value := reactive.Get(source)
		reactive.Get(r.reload)
		requestID++
		id := requestID
		ctx, cancel := context.WithCancel(context.Background())
		reactive.OnCleanup(cancel)
		reactive.Set(r.state, AsyncState[T]{RequestID: id, Status: Pending})
		reactive.Effect(func() Cleanup {
			go func() {
				value, err := load(ctx, value)
				post(func() {
					if r.disposed || runner.Disposed() {
						return
					}
					// A model write can precede this posted result without a frame flush.
					// Settle its input watcher first so that stale results cannot commit.
					reactive.Refresh(runner)
					if r.disposed || id != requestID || ctx.Err() != nil {
						return
					}
					state := AsyncState[T]{RequestID: id, Status: Ready, Value: value}
					if err != nil {
						state.Status, state.Err = Failed, err
						state.Value = *new(T)
					}
					reactive.Set(r.state, state)
				})
			}()
			return nil
		})
	})
	return r
}

// Reload starts a new request with the current input at the next update.
func (r *ResourceValue[T]) Reload() {
	reactive.CheckUIThread("Resource.Reload")
	if !r.disposed {
		reactive.Update(r.reload, func(n uint64) uint64 { return n + 1 })
	}
}

// AwaitWidget renders one branch of a resource without owning the resource.
type AwaitWidget[T any] struct {
	widgetseal.Impl
	comp    *ComponentWidget
	mounted bool
	pending func() Widget
	then    func(Readable[T]) Widget
	caught  func(Readable[error]) Widget
}

// Await accepts any asynchronous snapshot source, including a State in tests.
// Omitted branches render nothing. Finish configuration before mount.
func Await[T any](source Readable[AsyncState[T]]) *AwaitWidget[T] {
	w := &AwaitWidget[T]{}
	w.comp = Component(func(Build) Widget {
		w.mounted = true
		type branch struct {
			request uint64
			status  AsyncStatus
		}
		selected := Derived(func(Read) branch { s := reactive.Get(source); return branch{s.RequestID, s.Status} })
		return Remount(selected, func(_ Build, b branch) Widget {
			switch b.status {
			case Pending:
				if w.pending != nil {
					return w.pending()
				}
			case Ready:
				if w.then != nil {
					return w.then(Derived(func(Read) T { return reactive.Get(source).Value }))
				}
			case Failed:
				if w.caught != nil {
					return w.caught(Derived(func(Read) error { return reactive.Get(source).Err }))
				}
			default:
				panic("ggui: invalid Await status")
			}
			return nil
		})
	})
	return w
}
func (w *AwaitWidget[T]) checkConfig() {
	if w.mounted {
		panic("ggui: Await configured after mount")
	}
}
func (w *AwaitWidget[T]) Pending(build func() Widget) *AwaitWidget[T] {
	w.checkConfig()
	w.pending = build
	return w
}
func (w *AwaitWidget[T]) Then(build func(Readable[T]) Widget) *AwaitWidget[T] {
	w.checkConfig()
	w.then = build
	return w
}
func (w *AwaitWidget[T]) Catch(build func(Readable[error]) Widget) *AwaitWidget[T] {
	w.checkConfig()
	w.caught = build
	return w
}
func (w *AwaitWidget[T]) Layout(c Constraints, env Env) Size { return w.comp.Layout(c, env) }
func (w *AwaitWidget[T]) Paint(dst *Canvas, r Rect)          { dst.Paint(w.comp, r) }

// Vacant implements Vacant: the current state's builder returned nothing or a
// vacant widget.
func (w *AwaitWidget[T]) Vacant() bool { return isEmptyChild(w.comp) }

// ProxyChild implements ProxyWidget so RoleOf transparently sees through Await.
func (w *AwaitWidget[T]) ProxyChild() Widget {
	if w == nil {
		return nil
	}
	return w.comp
}

// Debounced follows r, but late: it takes r's value at once the first time,
// and afterwards each new value only once r has held it unchanged for d. A
// search field typed into runs one search when the typing pauses rather
// than one per keystroke. Together with Resource, which cancels the request
// for a query that changed, it is search-as-you-type:
//
//	q := ggui.Debounced(query, 250*time.Millisecond)
//	res := ggui.Resource(func(r ggui.Read) string { return r.Get(q) }, search)
//	searching := ggui.Derived(func(r ggui.Read) bool {
//		return q.Pending() || r.Get(res).Status == ggui.Pending
//	})
//
// The value keeps State's equality: when the typing settles on the text it
// started from, as "a", "ab", "a" does, the value does not change and no
// second search runs for text already searched. That is why an indicator
// shown from the first keystroke until the results come must read Pending
// as well as the resource, as searching does above: Pending is true from
// r's change until d has passed, and goes false then whether or not the
// value changed. A search that does start makes the resource pending in
// the same frame, before anything is painted, so the indicator does not
// flicker off between the two.
//
// d is measured by the clock ClockTime reads, so a test steps it with
// Probe.Advance or SetClock; a value comes through in the frame that
// reaches it, or, when no frame does, in work posted for it at that time.
// Nothing is written but on the UI thread. Like Resource it needs an owner
// with a frame loop: create it in App.Setup or a component's setup, and it
// stops with that owner, keeping the last value it took, with nothing
// pending.
func Debounced[T any](r Readable[T], d time.Duration) *DebouncedValue[T] {
	reactive.CheckUIThread("Debounced")
	owner := reactive.CurrentOwner()
	post := loopPost(owner)
	if post == nil {
		panic("ggui: Debounced requires an app or mounted component owner")
	}
	var w *world
	if l := loopOf(owner); l != nil {
		w = l.world()
	} else {
		w = worldOf(owner.Runtime())
	}
	dv := &DebouncedValue[T]{value: State(reactive.Peek(r)), pending: State(false)}
	dv.source = dv.value
	var (
		next     T
		real     *time.Timer
		disposed bool
	)
	t := &clockTimer{fire: func() {
		if disposed || owner.Stopped() {
			return
		}
		reactive.Set(dv.value, next)
		reactive.Set(dv.pending, false)
	}}
	var arm func(time.Duration)
	onTick := func() {
		if disposed || owner.Stopped() {
			return
		}
		now := w.frame.raw()
		w.fireTimers(now)
		// If the timer woke slightly early (or t.due moved later),
		// reschedule for the remaining wait so an idle window never stalls.
		if t.scheduled && now.Before(t.due) {
			arm(t.due.Sub(now))
		}
	}
	firePost := func() {
		post(onTick)
	}
	arm = func(wait time.Duration) {
		if real == nil {
			real = time.AfterFunc(wait, firePost)
			return
		}
		real.Reset(wait)
	}
	first := true
	reactive.Observe(func() {
		v := reactive.Get(r)
		if first {
			first = false
			return
		}
		if d <= 0 {
			reactive.Set(dv.value, v)
			return
		}
		next = v
		reactive.Set(dv.pending, true)
		w.schedule(t, w.frame.raw().Add(d))
		// The frame clock moves only while frames run, and a window that
		// shows nothing new runs none: a timer of the process's own posts
		// the check for the time d is up. It writes nothing itself.
		arm(d)
	})
	reactive.OnCleanup(func() {
		disposed = true
		if real != nil {
			real.Stop()
		}
		w.unschedule(t)
		reactive.Set(dv.pending, false)
	})
	return dv
}

// DebouncedValue is a Readable that follows another late, as Debounced
// makes it, and tells whether a value may still come.
type DebouncedValue[T any] struct {
	source[T]
	value   *StateValue[T]
	pending *StateValue[bool]
}

// Pending reports whether the source changed and the wait since has not
// ended: true from the change until the wait's end, whether or not the
// value it ends with differs from Get's. Like Get, it subscribes the
// running computation.
func (v *DebouncedValue[T]) Pending() bool { return reactive.Get(v.pending) }

// clockTimer is something to do once the frame clock's raw time reaches
// due. It belongs to one world and runs on its UI thread.
type clockTimer struct {
	due       time.Time
	fire      func()
	scheduled bool
}

// schedule has t fire once the raw time reaches due, replacing the time it
// was scheduled for before.
func (w *world) schedule(t *clockTimer, due time.Time) {
	t.due = due
	if !t.scheduled {
		t.scheduled = true
		w.timers = append(w.timers, t)
	}
	if len(w.timers) == 1 || !w.nextTimerDueSet || due.Before(w.nextTimerDue) {
		w.nextTimerDue = due
		w.nextTimerDueSet = true
	}
}

// unschedule drops t if it has not fired.
func (w *world) unschedule(t *clockTimer) {
	if !t.scheduled {
		return
	}
	t.scheduled = false
	if i := slices.Index(w.timers, t); i >= 0 {
		w.timers = slices.Delete(w.timers, i, i+1)
	}
	if len(w.timers) == 0 {
		w.nextTimerDue = time.Time{}
		w.nextTimerDueSet = false
	}
}

// fireTimers fires, in the order they were scheduled, the timers whose time
// now has reached, and forgets them. Each frame's tick calls it, as does
// the work a timer of the process's posts when its time is up.
func (w *world) fireTimers(now time.Time) {
	if len(w.timers) == 0 || (w.nextTimerDueSet && now.Before(w.nextTimerDue)) {
		return
	}
	var due []*clockTimer
	var next time.Time
	hasNext := false
	n := 0
	for i, t := range w.timers {
		if !now.Before(t.due) {
			t.scheduled = false
			due = append(due, t)
			continue
		}
		if n != i {
			w.timers[n] = t
		}
		n++
		if !hasNext || t.due.Before(next) {
			next = t.due
			hasNext = true
		}
	}
	clear(w.timers[n:])
	w.timers = w.timers[:n]
	w.nextTimerDue = next
	w.nextTimerDueSet = hasNext
	for _, t := range due {
		t.fire()
	}
}

type binding[T any] = reactive.Binding[T]
type source[T any] = reactive.Source[T]
