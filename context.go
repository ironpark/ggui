package ggui

import (
	"context"
	"math/bits"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

type turnToken struct {
	cell        *atomic.Uint64
	gen         uint64
	gid         int64
	sc          *reactive.Scope
	fallbackBit uint64
}

// Turns without a bound scope (or deeper than its stack) share these cells.
// A bit stays claimed until the corresponding generation has expired.
var fallbackTurnCells [64]atomic.Uint64
var fallbackTurnMask atomic.Uint64

func fallbackTurnCell() (*atomic.Uint64, uint64) {
	for {
		mask := fallbackTurnMask.Load()
		if ^mask == 0 {
			return new(atomic.Uint64), 0
		}
		slot := bits.TrailingZeros64(^mask)
		bit := uint64(1) << slot
		if fallbackTurnMask.CompareAndSwap(mask, mask|bit) {
			return &fallbackTurnCells[slot], bit
		}
	}
}

func newTurnToken() turnToken {
	return newTurnTokenWithGID(reactive.GoroutineID())
}

func newTurnTokenWithGID(gid int64) turnToken {
	if gid == 0 {
		gid = reactive.GoroutineID()
	}
	sc := reactive.CurrentScope()
	t := turnToken{gid: gid, sc: sc, cell: sc.AcquireTurn(gid)}
	if t.cell == nil {
		t.sc = nil
		t.cell, t.fallbackBit = fallbackTurnCell()
	}
	// A free cell is always even. Only its owner can advance it to odd.
	t.gen = t.cell.Add(1)
	return t
}

func (t turnToken) expire() {
	if t.cell == nil || !t.cell.CompareAndSwap(t.gen, t.gen+1) {
		return
	}
	if t.sc != nil {
		t.sc.ReleaseTurn()
	} else if t.fallbackBit != 0 {
		fallbackTurnMask.And(^t.fallbackBit)
	}
}

func (t turnToken) mustValid(kind string) {
	if t.cell == nil || t.cell.Load() != t.gen {
		panic("ggui: use of zero or expired " + kind + " context")
	}
	if t.gid != reactive.GoroutineID() {
		panic("ggui: cross-goroutine use of " + kind + " context")
	}
}

// A nested loop may borrow the outer turn's tracking scope. Its own
// runtime scope is detached until it becomes the outer loop.
func (t turnToken) activeScope(sc *reactive.Scope) *reactive.Scope {
	if sc.GID() == t.gid {
		return sc
	}
	return reactive.CurrentScope()
}

func scopeFor(owner *reactive.Computation, l *frameLoop) *reactive.Scope {
	if owner != nil {
		if rt := owner.Runtime(); rt != nil {
			return rt.Scope()
		}
	}
	if l != nil {
		if rt := l.runtime(); rt != nil {
			return rt.Scope()
		}
	}
	return reactive.CurrentScope()
}

type readFrame struct {
	cell        atomic.Uint64
	gen         uint64
	gid         int64
	sc          *reactive.Scope
	env         Env
	hasEnv      bool
	envFn       func() (Env, bool)
	envRead     *bool
	envOut      *Env
	fallbackBit uint64
}

var (
	fallbackReadFrames [64]readFrame
	fallbackReadMask   atomic.Uint64
)

func acquireReadFrame(w *world) (f *readFrame, ownedWorld *world) {
	if w != nil {
		if w.readFrames == nil {
			w.readFrames = new([16]readFrame)
		}
		if w.readFrameDepth < len(w.readFrames) {
			f = &w.readFrames[w.readFrameDepth]
			w.readFrameDepth++
			return f, w
		}
	}
	for {
		mask := fallbackReadMask.Load()
		if ^mask == 0 {
			return new(readFrame), nil
		}
		slot := bits.TrailingZeros64(^mask)
		bit := uint64(1) << slot
		if fallbackReadMask.CompareAndSwap(mask, mask|bit) {
			f = &fallbackReadFrames[slot]
			f.fallbackBit = bit
			return f, nil
		}
	}
}

func releaseReadFrame(f *readFrame, ownedWorld *world) {
	// Advance cell to even before clearing fields or releasing the slot so any
	// escaped or cross-goroutine Read sees expiration via atomic load and never
	// reads non-atomic fields of f.
	f.cell.Add(1)
	f.sc = nil
	f.env = Env{}
	f.hasEnv = false
	f.envFn = nil
	f.envRead = nil
	f.envOut = nil
	if ownedWorld != nil {
		ownedWorld.readFrameDepth--
		return
	}
	if bit := f.fallbackBit; bit != 0 {
		f.fallbackBit = 0
		fallbackReadMask.And(^bit)
	}
}

func (f *readFrame) readEnv() Env {
	if f.envRead != nil {
		*f.envRead = true
	}
	var env Env
	switch {
	case f.envFn != nil:
		if live, ok := f.envFn(); ok {
			env = live
		} else if f.hasEnv {
			env = f.env
		} else {
			env = currentEnv()
		}
	case f.hasEnv:
		env = f.env
	default:
		env = currentEnv()
	}
	if f.envOut != nil {
		*f.envOut = env
	}
	return env
}

// Read is a tracked read-only capability passed to Derived, Effect, and Lift
// callbacks. Mutations are absent from Read at compile time, and using a zero
// or expired Read panics at runtime.
type Read struct {
	frame *readFrame
	sc    *reactive.Scope
	gen   uint64
	gid   int64
}

func (Read) isUnformattableHandle() {}

func (r Read) mustValid() *readFrame {
	f := r.frame
	if f == nil || f.cell.Load() != r.gen {
		panic("ggui: use of zero or expired Read context")
	}
	if r.gid != reactive.GoroutineID() {
		panic("ggui: cross-goroutine use of Read context")
	}
	return f
}

func withRead[T any](env Env, hasEnv bool, fn func(Read) T) T {
	return withReadScoped(nil, env, hasEnv, nil, nil, nil, fn)
}

func withReadOpts[T any](env Env, hasEnv bool, envFn func() (Env, bool), envRead *bool, envOut *Env, fn func(Read) T) T {
	return withReadScoped(nil, env, hasEnv, envFn, envRead, envOut, fn)
}

func withReadScoped[T any](sc *reactive.Scope, env Env, hasEnv bool, envFn func() (Env, bool), envRead *bool, envOut *Env, fn func(Read) T) T {
	l := runningLoop()
	if sc == nil {
		sc = scopeFor(reactive.CurrentOwner(), l)
	}
	var owned *world
	if l != nil {
		owned = l.world()
		fc := &owned.frame
		fc.inRead.Add(1)
		defer fc.inRead.Add(-1)
	} else if uw, _ := reactive.PeekDefaultWorld().(*world); uw != nil {
		owned = uw
	}
	f, ownW := acquireReadFrame(owned)
	gid := reactive.GoroutineID()
	gen := f.cell.Load() + 1
	f.gen = gen
	f.gid = gid
	f.sc = sc
	f.env = env
	f.hasEnv = hasEnv
	f.envFn = envFn
	f.envRead = envRead
	f.envOut = envOut
	f.cell.Store(gen)
	defer releaseReadFrame(f, ownW)
	return fn(Read{frame: f, sc: sc, gen: gen, gid: gid})
}

func readSourceScoped[T any](sc *reactive.Scope, env Env, src Source[T]) T {
	return readSourceScopedOpts(sc, env, true, nil, src)
}

func readSourceScopedOpts[T any](sc *reactive.Scope, env Env, hasEnv bool, envFn func() (Env, bool), src Source[T]) T {
	l := runningLoop()
	if sc == nil {
		sc = scopeFor(reactive.CurrentOwner(), l)
	}
	var owned *world
	if l != nil {
		owned = l.world()
		fc := &owned.frame
		fc.inRead.Add(1)
		defer fc.inRead.Add(-1)
	} else if uw, _ := reactive.PeekDefaultWorld().(*world); uw != nil {
		owned = uw
	}
	f, ownW := acquireReadFrame(owned)
	gid := reactive.GoroutineID()
	gen := f.cell.Load() + 1
	f.gen = gen
	f.gid = gid
	f.sc = sc
	f.env = env
	f.hasEnv = hasEnv
	f.envFn = envFn
	f.cell.Store(gen)
	defer releaseReadFrame(f, ownW)
	if b, ok := src.(*funcBinding[T]); ok {
		return b.read(Read{frame: f, sc: sc, gen: gen, gid: gid})
	}
	if rc, ok := src.(reactive.Contextual[T]); ok {
		return reactive.ReadContext(rc, f)
	}
	if sc.GID() != gid {
		sc = reactive.CurrentScope()
	}
	return reactive.GetIn(sc, src)
}

// Get reads src and subscribes the active computation to it.
func (r Read) Get[T any](src Source[T]) T {
	f := r.mustValid()
	if src == nil {
		panic("ggui: Read.Get requires a non-nil Source")
	}
	if b, ok := src.(*funcBinding[T]); ok {
		return b.read(r)
	}
	if rc, ok := src.(reactive.Contextual[T]); ok {
		return reactive.ReadContext(rc, f)
	}
	sc := r.sc
	if sc.GID() != r.gid {
		sc = reactive.CurrentScope()
	}
	return reactive.GetIn(sc, src)
}

// Env returns the active subtree Env when available, or currentEnv() otherwise.
func (r Read) Env() Env {
	return r.mustValid().readEnv()
}

// UI is a UI-thread action capability passed to event handlers, Watch
// callbacks, Port.Post callbacks, and Async completions. Tracked reads are
// absent from UI at compile time.
type UI struct {
	tok    turnToken
	sc     *reactive.Scope
	owner  *reactive.Computation
	post   func(func()) bool
	env    Env
	hasEnv bool
}

func (UI) isUnformattableHandle() {}

func withUI(owner *reactive.Computation, post func(func()) bool, fn func(UI)) {
	withUIEnv(owner, post, Env{}, false, fn)
}

func beginUIEnv(owner *reactive.Computation, post func(func()) bool, env Env, hasEnv bool) (UI, turnToken) {
	tok := newTurnToken()
	l := loopOf(owner)
	if l == nil {
		l = runningLoop()
	}
	sc := scopeFor(owner, l)
	return UI{tok: tok, sc: sc, owner: owner, post: post, env: env, hasEnv: hasEnv}, tok
}

func withUIEnv(owner *reactive.Computation, post func(func()) bool, env Env, hasEnv bool, fn func(UI)) {
	u, tok := beginUIEnv(owner, post, env, hasEnv)
	defer tok.expire()
	fn(u)
}

func withUIGID(owner *reactive.Computation, sc *reactive.Scope, post func(func()) bool, gid int64, fn func(UI)) {
	tok := newTurnTokenWithGID(gid)
	defer tok.expire()
	if sc == nil {
		l := loopOf(owner)
		if l == nil {
			l = runningLoop()
		}
		sc = scopeFor(owner, l)
	}
	fn(UI{tok: tok, sc: sc, owner: owner, post: post})
}

// RunAction invokes fn with a live UI capability bound to the active window or
// probe loop and current reactive owner (falling back to the loop's root owner).
// Does nothing if fn is nil.
func RunAction(fn Action) {
	if fn == nil {
		return
	}
	owner := reactive.CurrentOwner()
	if owner != nil && owner.Disposed() {
		owner = nil
	}
	if owner == nil {
		if l := runningLoop(); l != nil && !l.closed {
			owner = l.owner
		}
	}
	var post func(func()) bool
	if p := loopTryPost(owner); p != nil {
		post = p
	} else if l := runningLoop(); l != nil && !l.closed {
		post = l.tryPost
	}
	withUI(owner, post, fn)
}

// InvokeAction invokes fn with a live UI capability resolved from env (preferring
// the subtree's mount owner if live, else the active window or probe loop's root
// owner). Does nothing if fn is nil.
func InvokeAction(env Env, fn Action) {
	if fn == nil {
		return
	}
	var owner *reactive.Computation
	if ov, ok := env.Get(overlayMountKey); ok && ov.owner != nil && !ov.owner.Disposed() {
		owner = ov.owner
	} else if cw, ok := env.Get(cacheOwner); ok && cw != nil && cw.scopeOwner != nil && !cw.scopeOwner.Disposed() {
		owner = cw.scopeOwner
	}
	if owner == nil {
		if cur := reactive.CurrentOwner(); cur != nil && !cur.Disposed() {
			owner = cur
		}
	}
	if owner == nil {
		if l := runningLoop(); l != nil && !l.closed {
			owner = l.owner
		}
	}
	var post func(func()) bool
	if p := loopTryPost(owner); p != nil {
		post = p
	} else if l := runningLoop(); l != nil && !l.closed {
		post = l.tryPost
	}
	hasEnv := env.rev != 0
	withUIEnv(owner, post, env, hasEnv, fn)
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
	ug := reactive.BeginUntrack()
	defer ug.End()
	return readSourceScopedOpts(u.sc, u.env, u.hasEnv, nil, src)
}

// Set writes v to dst.
func (u UI) Set[T any](dst Binding[T], v T) {
	u.tok.mustValid("UI")
	if dst == nil {
		panic("ggui: UI.Set requires a non-nil target")
	}
	if b, ok := dst.(*funcBinding[T]); ok {
		b.set(u, v)
		return
	}
	reactive.SetIn(u.tok.activeScope(u.sc), dst, v)
}

// Update transforms dst in place via fn.
func (u UI) Update[T any](dst *StateValue[T], fn func(T) T) {
	u.tok.mustValid("UI")
	if dst == nil || fn == nil {
		panic("ggui: UI.Update requires non-nil dst and fn")
	}
	reactive.Update(dst, fn)
}

// Edit mutates st's model via fn and publishes the change.
func (u UI) Edit[M any](st *Store[M], fn func(*M)) {
	u.tok.mustValid("UI")
	if st == nil || fn == nil {
		panic("ggui: UI.Edit requires non-nil store and fn")
	}
	reactive.Edit(st, fn)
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
	env, hasEnv := u.env, u.hasEnv
	post(func() {
		if owner != nil && owner.Disposed() {
			return
		}
		withUIEnv(owner, post, env, hasEnv, fn)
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
	env, hasEnv := u.env, u.hasEnv
	ctx, cancel := context.WithCancel(context.Background())
	var cancelled atomic.Bool
	unregister := func() {}
	stop := func() {
		cancelled.Store(true)
		cancel()
		unregister()
	}
	if owner != nil {
		reactive.WithOwner(owner, func() {
			unregister = reactive.OnCleanupTicket(stop)
		})
	}
	if cancelled.Load() {
		return stop
	}
	go func() {
		submitted := false
		defer func() {
			cancel()
			if !submitted {
				unregister()
			}
		}()
		out, err := work(ctx, in)
		wasCancelled := cancelled.Load() || ctx.Err() != nil
		cancel()
		if wasCancelled || (owner != nil && owner.Disposed()) {
			return
		}
		submitted = true
		if !post(func() {
			unregister()
			if cancelled.Load() || (owner != nil && owner.Disposed()) {
				return
			}
			if done != nil {
				withUIEnv(owner, post, env, hasEnv, func(ui UI) { done(ui, out, err) })
			}
		}) {
			unregister()
		}
	}()
	return stop
}

// Present imperatively pushes a one-shot Overlay onto the active window or
// probe's built-in 5-layer OverlayHost and returns a handle to it: Dismiss
// takes it down (h.Dismiss is an idempotent Cleanup), Update replaces it in
// place, and Active reports whether it is still up. When u's owner has
// unmounted or its window has closed, nothing is pushed and the zero handle
// is returned.
func (u UI) Present(o Overlay) OverlayHandle {
	u.tok.mustValid("UI")
	if o == nil {
		panic("ggui: UI.Present requires a non-nil Overlay")
	}
	spec := o.OverlaySpec()
	if spec.Build == nil {
		panic("ggui: UI.Present requires an Overlay with a non-nil Build function")
	}
	if u.owner != nil && u.owner.Disposed() {
		return OverlayHandle{}
	}
	l := u.resolveLoop()
	if l == nil {
		if u.post == nil && loopOf(u.owner) == nil && runningLoop() == nil {
			panic("ggui: UI.Present requires an active window or probe")
		}
		return OverlayHandle{}
	}
	var candEnv Env
	hasCand := false
	if u.hasEnv {
		candEnv, hasCand = u.env, true
	} else if w := l.world(); w.envSet {
		candEnv, hasCand = w.envAt, true
	}
	envFn, fallbackEnv, hasFallback := l.overlayEnvSource(candEnv, hasCand)
	entry := l.overlays.push(spec, envFn, fallbackEnv, hasFallback, nil)
	return OverlayHandle{entry: entry}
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
		var gid int64
		var sc *reactive.Scope
		if l := loopOf(p.owner); l != nil {
			gid = l.postedGID
			if rt := l.runtime(); rt != nil {
				sc = rt.Scope()
			}
		}
		withUIGID(p.owner, sc, p.post, gid, fn)
	})
}

// Build is a mount-time setup capability passed to Component, Remount, NewApp,
// EachKeyed, and VirtualList builders.
type Build struct {
	tok         turnToken
	sc          *reactive.Scope
	owner       *reactive.Computation
	env         func() (Env, bool)
	trackEnv    func() (Env, bool)
	markEnvSync func()
}

func (Build) isUnformattableHandle() {}

func withBuild[T any](owner *reactive.Computation, envFn func() (Env, bool), fn func(Build) T) T {
	return withBuildOpts(owner, envFn, nil, nil, fn)
}

func withBuildOpts[T any](owner *reactive.Computation, envFn, trackEnv func() (Env, bool), markEnvSync func(), fn func(Build) T) T {
	tok := newTurnToken()
	defer tok.expire()
	l := loopOf(owner)
	if l == nil {
		l = runningLoop()
	}
	sc := scopeFor(owner, l)
	return fn(Build{tok: tok, sc: sc, owner: owner, env: envFn, trackEnv: trackEnv, markEnvSync: markEnvSync})
}

func (b Build) currentEnv() (Env, bool) {
	if b.env != nil {
		if env, ok := b.env(); ok {
			return env, true
		}
	}
	return Env{}, false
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
// closes when open becomes false, as its OverlaySpec.Leave says, and at once
// when b unmounts, and sets open.Set(false) when dismissed via Esc, scrim
// click, or close callback.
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
		// last is the overlay presented last, which may still be leaving.
		var active, last *overlayEntry
		reactive.OnCleanup(func() {
			if active != nil {
				cur := active
				active = nil
				cur.host.remove(cur, false, false, false)
			}
			if last != nil {
				last.host.finishLeaving(last)
			}
		})
		reactive.Observe(func() {
			want := reactive.Get(open)
			reactive.UntrackDo(func() {
				if !want {
					if active != nil {
						cur := active
						active = nil
						cur.host.remove(cur, false, false, true)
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
				// Both may show the same widgets, which are mounted in one
				// overlay at a time.
				if last != nil {
					last.host.finishLeaving(last)
				}
				var entry *overlayEntry
				entry = l.overlays.push(spec, envFn, fallbackEnv, hasFallback, func() {
					if active == entry {
						active = nil
					}
					if reactive.Peek(open) {
						reactive.Set(open, false)
					}
				})
				entry.presenter = owner
				active, last = entry, entry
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
	if b.markEnvSync != nil {
		b.markEnvSync()
	}
	envFn := b.trackEnv
	if envFn == nil {
		envFn = b.env
	}
	sc := b.sc
	reactive.WithOwner(b.owner, func() {
		reactive.Effect(func() Cleanup {
			env, hasEnv := b.currentEnv()
			return withReadScoped(sc, env, hasEnv, envFn, nil, nil, fn)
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
	if b.markEnvSync != nil {
		b.markEnvSync()
	}
	owner := b.owner
	post := loopTryPost(owner)
	envFn := b.trackEnv
	if envFn == nil {
		envFn = b.env
	}
	reactive.WithOwner(owner, func() {
		var cleanup Cleanup
		reactive.OnCleanup(func() {
			if cleanup != nil {
				cleanup()
				cleanup = nil
			}
		})
		reactive.Observe(func() {
			env, hasEnv := b.currentEnv()
			v := readSourceScopedOpts(b.sc, env, hasEnv, envFn, src)
			ug := reactive.BeginUntrack()
			defer ug.End()
			if cleanup != nil {
				cleanup()
				cleanup = nil
			}
			withUIEnv(owner, post, env, hasEnv, func(u UI) {
				cleanup = fn(u, v)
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
		reactive.OnCleanup(fn)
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
	fn func(any, V) T
}

// NewLift creates a LiftEval from fn. External packages use NewLift + Bind to
// implement ggui.Source[T] without allocating per-value closures.
func NewLift[T any, V comparable](fn func(Read, V) T) *LiftEval[T, V] {
	if fn == nil {
		panic("ggui: NewLift requires a non-nil evaluator")
	}
	return &LiftEval[T, V]{fn: func(ctx any, v V) T {
		if rf, ok := ctx.(*readFrame); ok && rf != nil {
			return fn(Read{frame: rf, sc: rf.sc, gen: rf.gen, gid: rf.gid}, v)
		}
		if r, ok := ctx.(Read); ok {
			return fn(r, v)
		}
		return withRead(currentEnv(), true, func(r Read) T { return fn(r, v) })
	}}
}

// Bind returns a comparable Lifted[T, V] value bound to val.
func (e *LiftEval[T, V]) Bind(val V) Lifted[T, V] {
	if e == nil {
		panic("ggui: LiftEval.Bind called on nil evaluator")
	}
	return Lifted[T, V]{reactive.Project(&e.fn, val)}
}

// Lifted is a comparable Source[T] produced by LiftEval.Bind.
type Lifted[T any, V comparable] struct{ projection[T, V] }
type projection[T, V any] = reactive.Projection[T, V]

func (l Lifted[T, V]) isInvalidSource() bool { return !l.Valid() }

type liveEnvSnapshot struct {
	env Env
	ok  bool
}

type envSyncWidget struct {
	widgetseal.Impl
	comp    *ComponentWidget
	envSig  **StateValue[liveEnvSnapshot]
	hasEnv  bool
	lastRev uint64
	child   Widget
}

func (w *envSyncWidget) Layout(c Constraints, env Env) Size {
	if cur, ok := w.comp.liveEnvOf(); ok {
		if !w.hasEnv || w.lastRev != cur.rev {
			w.hasEnv = true
			w.lastRev = cur.rev
			if sig := *w.envSig; sig != nil {
				reactive.Set(sig, liveEnvSnapshot{env: cur, ok: true})
			}
		}
	}
	if w.child == nil {
		return c.Constrain(Size{})
	}
	return MeasureWidget(w.child, c, env)
}

func (w *envSyncWidget) Paint(dst *Canvas, r Rect) {
	if w.child != nil {
		dst.Paint(w.child, r)
	}
}

func (w *envSyncWidget) Baseline() (float64, bool) { return BaselineOf(w.child) }
func (w *envSyncWidget) Vacant() bool              { return w.child == nil || IsVacant(w.child) }
func (w *envSyncWidget) ProxyChild() Widget        { return w.child }

func buildWithLiveEnv(comp *ComponentWidget, setup func(b Build) Widget) Widget {
	var envSig *StateValue[liveEnvSnapshot]
	needsSync := false
	trackEnv := func() (Env, bool) {
		if envSig == nil {
			cur, ok := comp.liveEnvOf()
			envSig = State(liveEnvSnapshot{env: cur, ok: ok}).WithEqual(func(a, b liveEnvSnapshot) bool {
				return a.ok == b.ok && a.env.rev == b.env.rev
			})
		}
		snap := reactive.Get(envSig)
		return snap.env, snap.ok
	}
	markSync := func() { needsSync = true }
	child := withBuildOpts(reactive.CurrentOwner(), comp.liveEnvOf, trackEnv, markSync, setup)
	if !needsSync {
		return child
	}
	return &envSyncWidget{
		comp:   comp,
		envSig: &envSig,
		child:  child,
	}
}

// MountBuildAs mounts a subtree under s with identity id and debug name,
// passing a live Build capability bound to the new subtree's mount owner and
// live envFn.
func (s Scope) MountBuildAs(id any, name string, envFn func() (Env, bool), build func(b Build) Widget) (child Widget, dispose Cleanup) {
	if build == nil {
		panic("ggui: Scope.MountBuildAs requires a non-nil build")
	}
	reactive.WithOwner(s.owner, func() {
		dispose = reactive.RootWith(id, name, func() {
			owner := reactive.CurrentOwner()
			child = normalizeChild(remembering(func() Widget {
				return withBuild(owner, envFn, build)
			}), "")
		})
	})
	return child, dispose
}

// Do returns an Action that calls fn without needing the UI capability.
func Do(fn func()) Action {
	if fn == nil {
		panic("ggui: Do requires a non-nil callback")
	}
	return func(UI) { fn() }
}

// SetTo returns an Action that sets dst to v.
func SetTo[T any](dst Binding[T], v T) Action {
	if dst == nil {
		panic("ggui: SetTo requires a non-nil target")
	}
	return func(u UI) { u.Set(dst, v) }
}

// AddBy returns an Action that adds delta to dst.
func AddBy[T Number](dst *StateValue[T], delta T) Action {
	if dst == nil {
		panic("ggui: AddBy requires a non-nil StateValue")
	}
	return func(u UI) {
		u.Update(dst, func(v T) T { return v + delta })
	}
}

// ToggleOn returns an Action that inverts dst.
func ToggleOn(dst Binding[bool]) Action {
	if dst == nil {
		panic("ggui: ToggleOn requires a non-nil Binding")
	}
	return func(u UI) {
		u.Set(dst, !u.Peek(dst))
	}
}

// StoreAction returns an Action that edits s via fn.
func StoreAction[M any](s *Store[M], fn func(*M)) Action {
	if s == nil || fn == nil {
		panic("ggui: StoreAction requires non-nil store and fn")
	}
	return func(u UI) { u.Edit(s, fn) }
}

// Add increments a numeric state.
func (u UI) Add[N Number](s *StateValue[N], d N) { u.Update(s, func(n N) N { return n + d }) }

// Toggle inverts a boolean binding.
func (u UI) Toggle(s Binding[bool]) { u.Set(s, !u.Peek(s)) }

// Append adds items to a new slice.
func (u UI) Append[T any](s *StateValue[[]T], items ...T) {
	u.tok.mustValid("UI")
	reactive.Append(s, items...)
}

// Remove drops matching items without modifying the original slice.
func (u UI) Remove[T any](s *StateValue[[]T], drop func(T) bool) {
	u.tok.mustValid("UI")
	reactive.Remove(s, drop)
}
