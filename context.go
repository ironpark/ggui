package ggui

import (
	"context"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/reactive"
)

type turnToken struct {
	alive *atomic.Bool
}

func newTurnToken() turnToken {
	b := &atomic.Bool{}
	b.Store(true)
	return turnToken{alive: b}
}

func (t turnToken) expire() {
	if t.alive != nil {
		t.alive.Store(false)
	}
}

func (t turnToken) mustValid(kind string) {
	if t.alive == nil || !t.alive.Load() {
		panic("ggui: use of zero or expired " + kind + " context")
	}
}

// Read is a tracked read-only capability passed to Derived, Effect, and Lift
// callbacks. Mutations are absent from Read at compile time, and using a zero
// or expired Read panics at runtime.
type Read struct {
	tok    turnToken
	env    Env
	hasEnv bool
}

func (Read) isUnformattableHandle() {}

func withRead[T any](env Env, hasEnv bool, fn func(Read) T) T {
	tok := newTurnToken()
	defer tok.expire()
	if l := runningLoop(); l != nil {
		f := &l.world().frame
		f.inRead.Add(1)
		defer f.inRead.Add(-1)
	}
	return fn(Read{tok: tok, env: env, hasEnv: hasEnv})
}

// Get reads src and subscribes the active computation to it.
func (r Read) Get[T any](src Source[T]) T {
	r.tok.mustValid("Read")
	if src == nil {
		panic("ggui: Read.Get requires a non-nil Source")
	}
	if ri, ok := any(src).(interface{ readIn(Read) T }); ok {
		return ri.readIn(r)
	}
	return src.Get()
}

// Env returns the active subtree Env when available, or CurrentEnv() otherwise.
func (r Read) Env() Env {
	r.tok.mustValid("Read")
	if r.hasEnv {
		return r.env
	}
	return CurrentEnv()
}

// UI is a UI-thread action capability passed to event handlers, Watch
// callbacks, Port.Post callbacks, and Async completions. Tracked reads are
// absent from UI at compile time.
type UI struct {
	tok   turnToken
	owner *reactive.Computation
	post  func(func()) bool
}

func (UI) isUnformattableHandle() {}

func withUI(owner *reactive.Computation, post func(func()) bool, fn func(UI)) {
	tok := newTurnToken()
	defer tok.expire()
	fn(UI{tok: tok, owner: owner, post: post})
}

func (u UI) resolvePost() func(func()) bool {
	if u.post != nil {
		return u.post
	}
	if p := loopTryPost(u.owner); p != nil {
		return p
	}
	if l := runningLoop(); l != nil && !l.closed {
		return l.tryPost
	}
	return nil
}

func (u UI) resolveLoop() *frameLoop {
	if l := loopOf(u.owner); l != nil {
		if l.closed {
			return nil
		}
		return l
	}
	if l := runningLoop(); l != nil && !l.closed {
		return l
	}
	return nil
}

// Peek reads src without subscribing any computation.
func (u UI) Peek[T any](src Source[T]) T {
	u.tok.mustValid("UI")
	if src == nil {
		panic("ggui: UI.Peek requires a non-nil Source")
	}
	return reactive.Untrack(func() T {
		if ri, ok := any(src).(interface{ readIn(Read) T }); ok {
			return withRead(Env{}, false, func(r Read) T { return ri.readIn(r) })
		}
		return src.Get()
	})
}

// Set writes v to dst.
func (u UI) Set[T any](dst interface{ Set(T) }, v T) {
	u.tok.mustValid("UI")
	if dst == nil {
		panic("ggui: UI.Set requires a non-nil target")
	}
	dst.Set(v)
}

// Update transforms dst in place via fn.
func (u UI) Update[T any](dst *StateValue[T], fn func(T) T) {
	u.tok.mustValid("UI")
	if dst == nil || fn == nil {
		panic("ggui: UI.Update requires non-nil dst and fn")
	}
	dst.Update(fn)
}

// Edit mutates st's model via fn and publishes the change.
func (u UI) Edit[M any](st *Store[M], fn func(*M)) {
	u.tok.mustValid("UI")
	if st == nil || fn == nil {
		panic("ggui: UI.Edit requires non-nil store and fn")
	}
	st.Edit(fn)
}

// Post schedules fn to run on the UI thread with a fresh UI capability.
func (u UI) Post(fn func(UI)) {
	u.tok.mustValid("UI")
	if fn == nil {
		panic("ggui: UI.Post requires a non-nil callback")
	}
	post := u.resolvePost()
	if post == nil {
		panic("ggui: UI.Post requires an active window, probe, or app loop")
	}
	owner := u.owner
	post(func() {
		if owner != nil && owner.Disposed() {
			return
		}
		withUI(owner, post, fn)
	})
}

// Async runs work on a background goroutine and delivers the result to done on
// the UI thread. If the owning mount unmounts or the returned Cleanup is
// called before completion, ctx is cancelled and done is suppressed.
func (u UI) Async[In, Out any](in In, work func(context.Context, In) (Out, error), done func(UI, Out, error)) Cleanup {
	u.tok.mustValid("UI")
	if work == nil {
		panic("ggui: UI.Async requires a non-nil work function")
	}
	post := u.resolvePost()
	if post == nil {
		panic("ggui: UI.Async requires an active window, probe, or app loop")
	}
	owner := u.owner
	ctx, cancel := context.WithCancel(context.Background())
	var cancelled atomic.Bool
	stop := func() {
		cancelled.Store(true)
		cancel()
	}
	if owner != nil {
		reactive.WithOwner(owner, func() {
			OnCleanup(stop)
		})
	}
	go func() {
		out, err := work(ctx, in)
		if cancelled.Load() || ctx.Err() != nil {
			return
		}
		post(func() {
			if cancelled.Load() || ctx.Err() != nil || (owner != nil && owner.Disposed()) {
				return
			}
			if done != nil {
				withUI(owner, post, func(ui UI) { done(ui, out, err) })
			}
		})
	}()
	return stop
}

// Present imperatively pushes a one-shot Overlay onto the active window or
// probe's built-in 5-layer OverlayHost and returns an idempotent Cleanup that
// dismisses it.
func (u UI) Present(o Overlay) Cleanup {
	u.tok.mustValid("UI")
	if o == nil {
		panic("ggui: UI.Present requires a non-nil Overlay")
	}
	spec := o.OverlaySpec()
	if spec.Build == nil {
		panic("ggui: UI.Present requires an Overlay with a non-nil Build function")
	}
	if u.owner != nil && u.owner.Disposed() {
		return func() {}
	}
	l := u.resolveLoop()
	if l == nil {
		if loopOf(u.owner) != nil {
			return func() {}
		}
		panic("ggui: UI.Present requires an active window or probe")
	}
	var fallbackEnv Env
	hasFallback := false
	if w := l.world(); w.envSet {
		fallbackEnv, hasFallback = w.envAt, true
	}
	entry := l.overlays.push(spec, nil, fallbackEnv, hasFallback, nil)
	return entry.dismiss
}

// Port is a goroutine-safe handle for posting work back to the UI thread.
type Port struct {
	owner *reactive.Computation
	post  func(func()) bool
}

func (Port) isUnformattableHandle() {}

// Post schedules fn on the UI thread. It returns false if the owning mount,
// window, or app has already shut down.
func (p Port) Post(fn func(UI)) bool {
	if fn == nil {
		panic("ggui: Port.Post requires a non-nil callback")
	}
	if p.post == nil || (p.owner != nil && p.owner.Disposed()) {
		return false
	}
	return p.post(func() {
		if p.owner != nil && p.owner.Disposed() {
			return
		}
		withUI(p.owner, p.post, fn)
	})
}

// Build is a mount-time setup capability passed to ComponentB and RemountB.
type Build struct {
	tok   turnToken
	owner *reactive.Computation
	env   func() (Env, bool)
}

func (Build) isUnformattableHandle() {}

func withBuild[T any](owner *reactive.Computation, envFn func() (Env, bool), fn func(Build) T) T {
	tok := newTurnToken()
	defer tok.expire()
	return fn(Build{tok: tok, owner: owner, env: envFn})
}

func (b Build) resolveLoop() *frameLoop {
	if l := loopOf(b.owner); l != nil && !l.closed {
		return l
	}
	if l := runningLoop(); l != nil && !l.closed {
		return l
	}
	return nil
}

// Present declaratively mounts o onto the active window or probe's built-in
// 5-layer OverlayHost while open is true. The overlay inherits b's live Env,
// closes immediately when open becomes false or b unmounts, and sets
// open.Set(false) when dismissed via Esc, scrim click, or close callback.
func (b Build) Present(open Binding[bool], o Overlay) {
	b.tok.mustValid("Build")
	if open == nil {
		panic("ggui: Build.Present requires a non-nil open Binding")
	}
	if o == nil {
		panic("ggui: Build.Present requires a non-nil Overlay")
	}
	spec := o.OverlaySpec()
	if spec.Build == nil {
		panic("ggui: Build.Present requires an Overlay with a non-nil Build function")
	}
	owner := b.owner
	envFn := b.env
	loop := b.resolveLoop()
	var fallbackEnv Env
	hasFallback := false
	if envFn != nil {
		if live, ok := envFn(); ok {
			fallbackEnv, hasFallback = live, true
		}
	}
	if !hasFallback && loop != nil {
		if w := loop.world(); w.envSet {
			fallbackEnv, hasFallback = w.envAt, true
		}
	}
	reactive.WithOwner(owner, func() {
		var active *overlayEntry
		OnCleanup(func() {
			if active != nil {
				cur := active
				active = nil
				cur.host.remove(cur, false, false)
			}
		})
		reactive.Observe(func() {
			want := open.Get()
			UntrackDo(func() {
				if !want {
					if active != nil {
						cur := active
						active = nil
						cur.host.remove(cur, false, false)
					}
					return
				}
				if active != nil && !active.dismissed {
					return
				}
				l := loop
				if l == nil {
					l = loopOf(owner)
				}
				if l == nil {
					l = runningLoop()
				}
				if l == nil || l.closed {
					return
				}
				var entry *overlayEntry
				entry = l.overlays.push(spec, envFn, fallbackEnv, hasFallback, func() {
					if active == entry {
						active = nil
					}
					if Untrack(open.Get) {
						open.Set(false)
					}
				})
				active = entry
			})
		})
	})
}

// Effect runs fn under this mount's owner and re-runs it whenever any Source
// read via Read.Get changes.
func (b Build) Effect(fn func(r Read) Cleanup) {
	b.tok.mustValid("Build")
	if fn == nil {
		panic("ggui: Build.Effect requires a non-nil callback")
	}
	reactive.WithOwner(b.owner, func() {
		reactive.Effect(func() Cleanup {
			return withRead(Env{}, false, fn)
		})
	})
}

// Watch tracks only src and runs fn untracked inside UI when src changes.
func (b Build) Watch[T any](src Source[T], fn func(u UI, v T) Cleanup) {
	b.tok.mustValid("Build")
	if src == nil {
		panic("ggui: Build.Watch requires a non-nil Source")
	}
	if fn == nil {
		panic("ggui: Build.Watch requires a non-nil callback")
	}
	owner := b.owner
	post := loopTryPost(owner)
	reactive.WithOwner(owner, func() {
		var cleanup Cleanup
		OnCleanup(func() {
			if cleanup != nil {
				cleanup()
				cleanup = nil
			}
		})
		reactive.Observe(func() {
			v := withRead(Env{}, false, func(r Read) T { return r.Get(src) })
			UntrackDo(func() {
				if cleanup != nil {
					cleanup()
					cleanup = nil
				}
				withUI(owner, post, func(u UI) {
					cleanup = fn(u, v)
				})
			})
		})
	})
}

// OnCleanup registers fn to run when this mount unmounts.
func (b Build) OnCleanup(fn func()) {
	b.tok.mustValid("Build")
	if fn == nil {
		panic("ggui: Build.OnCleanup requires a non-nil callback")
	}
	reactive.WithOwner(b.owner, func() {
		OnCleanup(fn)
	})
}

// Port returns a goroutine-safe Port bound to this mount's lifetime.
func (b Build) Port() Port {
	b.tok.mustValid("Build")
	return Port{owner: b.owner, post: loopTryPost(b.owner)}
}

// Store creates a Store owned by this mount's lifetime.
func (b Build) Store[M any](initial M) *Store[M] {
	b.tok.mustValid("Build")
	var st *Store[M]
	reactive.WithOwner(b.owner, func() {
		st = NewStore(initial)
	})
	return st
}

// LiftEval defines a comparable Source[T] projection over a comparable value V
// that reads reactive dependencies and Env through Read at evaluation time.
type LiftEval[T any, V comparable] struct {
	fn func(Read, V) T
}

// NewLift creates a LiftEval from fn. External packages use NewLift + Bind to
// implement ggui.Source[T] without allocating per-value closures.
func NewLift[T any, V comparable](fn func(Read, V) T) *LiftEval[T, V] {
	if fn == nil {
		panic("ggui: NewLift requires a non-nil evaluator")
	}
	return &LiftEval[T, V]{fn: fn}
}

// Bind returns a comparable Lifted[T, V] value bound to val.
func (e *LiftEval[T, V]) Bind(val V) Lifted[T, V] {
	if e == nil {
		panic("ggui: LiftEval.Bind called on nil evaluator")
	}
	return Lifted[T, V]{eval: e, val: val}
}

// Lifted is a comparable Source[T] produced by LiftEval.Bind.
type Lifted[T any, V comparable] struct {
	reactive.SourceSeal
	eval *LiftEval[T, V]
	val  V
}

func (l Lifted[T, V]) readIn(r Read) T {
	if l.eval == nil {
		panic("ggui: read of zero Lifted source")
	}
	return l.eval.fn(r, l.val)
}

func (l Lifted[T, V]) readAny(r Read) any { return l.readIn(r) }

// Get evaluates the lifted source using CurrentEnv().
func (l Lifted[T, V]) Get() T {
	return withRead(CurrentEnv(), true, func(r Read) T { return l.readIn(r) })
}

// GetAny returns the lifted value as any for generic formatting.
func (l Lifted[T, V]) GetAny() any { return l.Get() }

func (l Lifted[T, V]) isInvalidSource() bool { return l.eval == nil }

// ComponentB runs setup once when mounted, passing a Build capability.
func ComponentB(setup func(b Build) Widget) *ComponentWidget {
	if setup == nil {
		panic("ggui: ComponentB requires a non-nil setup")
	}
	var comp *ComponentWidget
	comp = Component(func() Widget {
		return withBuild(reactive.CurrentOwner(), comp.liveEnvOf, setup)
	})
	return comp
}

// RemountB recreates a subtree whenever key changes, passing a Build capability
// for the new subtree.
func RemountB[K comparable](key Source[K], build func(b Build, k K) Widget) *ComponentWidget {
	if key == nil {
		panic("ggui: RemountB requires a non-nil key")
	}
	if build == nil {
		panic("ggui: RemountB requires a non-nil build")
	}
	var comp *ComponentWidget
	comp = Remount(key, func(k K) Widget {
		return withBuild(reactive.CurrentOwner(), comp.liveEnvOf, func(b Build) Widget {
			return build(b, k)
		})
	})
	return comp
}

// SetTo returns a UIAction that sets dst to v.
func SetTo[T any](dst interface{ Set(T) }, v T) UIAction {
	if dst == nil {
		panic("ggui: SetTo requires a non-nil target")
	}
	return func(u UI) { u.Set(dst, v) }
}

// AddBy returns a UIAction that adds delta to dst.
func AddBy[T Number](dst *StateValue[T], delta T) UIAction {
	if dst == nil {
		panic("ggui: AddBy requires a non-nil StateValue")
	}
	return func(u UI) {
		u.Update(dst, func(v T) T { return v + delta })
	}
}

// ToggleOn returns a UIAction that inverts dst.
func ToggleOn(dst Binding[bool]) UIAction {
	if dst == nil {
		panic("ggui: ToggleOn requires a non-nil Binding")
	}
	return func(u UI) {
		u.Set(dst, !reactive.Untrack(dst.Get))
	}
}

// StoreAction returns a UIAction that edits s via fn.
func StoreAction[M any](s *Store[M], fn func(*M)) UIAction {
	if s == nil || fn == nil {
		panic("ggui: StoreAction requires non-nil store and fn")
	}
	return func(u UI) { u.Edit(s, fn) }
}
