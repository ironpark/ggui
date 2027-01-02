package ggui

import (
	"math"
	"reflect"
	"slices"
	"sync"
	"weak"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/property"
)

// Widget is the unit of composition. Use Custom or Leaf to define a widget.
// MeasureWidget and Canvas.Paint dispatch layout and painting for containers.
type Widget interface {
	GGUIWidget(widgetseal.Token)
}

type rawWidget interface {
	Widget
	Layout(Constraints, Env) Size
	Paint(*Canvas, Rect)
}

// MeasureWidget measures w under c in the supplied layout environment.
func MeasureWidget(w Widget, c Constraints, env Env) Size {
	return w.(rawWidget).Layout(c, env)
}

// Builder constructs a widget tree. App and Component setup run once;
// View, If, Keyed and Each rerun a builder when the value they follow changes.
// A builder runs untracked: a signal it reads itself is a snapshot, and a
// ggui_debug build reports each place that reads one. Reactive alone reruns
// on whatever its builder reads.
type Builder func() Widget

// ComponentWidget is a subtree with its own rebuild boundary. Build one with
// Component, Keyed or Reactive.
type ComponentWidget struct {
	widgetseal.Impl
	child Widget
	// A rebuild boundary is a layout boundary too: the subtree is measured
	// again when this component rebuilds, when the constraints or the
	// inherited Env change, or when something inside calls Invalidate.
	// Without it every StateValue write re-measured the whole tree, since the
	// runtime lays out from the root whenever anything was written.
	cw            CachedWidget
	mount         func(*reactive.Computation) // runs setup at mount; nil while mounted, restored on scope cleanup
	capturedOwner *reactive.Computation       // owner active at construction, if any
	filling       bool                        // what it holds is being asked what it fills; see FillsIn
	ephemeral     bool                        // mounted via a disposed ephemeral runtime during bare Layout

	liveEnv    Env
	hasLiveEnv bool

	// For the inspector: how many times Reactive built the subtree, and in
	// a ggui_debug build where the component was made.
	builds int
	origin string
	// made is the call to Reactive, which a report names for the layout
	// a rebuild asks for.
	made callStack
}

// Component runs setup once when mounted, passing a Build capability. Reads in
// setup are untracked; use bindings, View, Reactive, or control-flow blocks
// for later changes.
func Component(setup func(b Build) Widget) *ComponentWidget {
	if setup == nil {
		panic("ggui: Component requires a non-nil setup")
	}
	c := &ComponentWidget{origin: reactive.Origin(), capturedOwner: reactive.CurrentOwner()}
	var mount func(*reactive.Computation)
	mount = func(owner *reactive.Computation) {
		if owner == nil {
			// Bare mount outside any Probe/Window/Root: run setup under an
			// ephemeral Runtime and dispose it immediately so nothing leaks in
			// liveTracker, while keeping the built child for bare inspection.
			rt := reactive.NewRuntime()
			var built Widget
			dispose := rt.RootWith(c, func() {
				rootOwner := reactive.CurrentOwner()
				built, _, _ = Scope{rootOwner}.mountRawAs(c, "", func() Widget {
					return buildWithLiveEnv(c, setup)
				})
			})
			dispose()
			c.child = built
			c.cw.child = built
			c.cw.scopeOwner = nil
			c.ephemeral = true
			c.mount = mount
			return
		}
		c.ephemeral = false
		c.child, _, _ = Scope{owner}.mountRawAs(c, "", func() Widget {
			c.cw.scopeOwner = reactive.CurrentOwner()
			reactive.OnCleanup(func() {
				c.cw.scopeOwner = nil
				if c.capturedOwner == nil || !c.capturedOwner.Disposed() {
					c.child = nil
					c.cw.child = nil
					c.cw.valid = false
					c.cw.clearChecked()
					c.mount = mount
				} else {
					c.mount = nil
				}
			})
			return buildWithLiveEnv(c, setup)
		})
		c.cw.child = c.child
	}
	c.mount = mount
	return c
}

// Reactive gives build an effect of its own: when the signals it reads
// change, this subtree rebuilds and the parent does not. Use it to keep a
// parent's Builder static so the components it holds survive.
func Reactive[W Widget](build func() W) *ComponentWidget {
	c := &ComponentWidget{
		origin:        reactive.Origin(),
		made:          callerStack(),
		capturedOwner: reactive.CurrentOwner(),
	}
	b := newBoundary()
	var mount func(*reactive.Computation)
	mount = func(owner *reactive.Computation) {
		if owner == nil {
			c.builds++
			c.child = normalizeChild(b.build(func() Widget { return build() }), c.origin)
			c.cw.child = c.child
			c.ephemeral = true
			c.mount = mount
			return
		}
		c.ephemeral = false
		c.cw.scopeOwner = owner
		reactive.WithOwner(owner, func() {
			if b != nil && b.disposed {
				b = newBoundary()
			}
			reactive.OnCleanup(func() {
				c.cw.scopeOwner = nil
				if c.capturedOwner == nil || !c.capturedOwner.Disposed() {
					c.child = nil
					c.cw.child = nil
					c.cw.valid = false
					c.cw.clearChecked()
					c.mount = mount
				} else {
					c.mount = nil
				}
			})
			mounted := false
			reactive.Observe(func() {
				c.builds++
				c.child = normalizeChild(b.build(func() Widget { return build() }), c.origin)
				c.cw.child = c.child
				if mounted {
					defer naming(&c.made)()
					c.cw.invalidate()
				}
				mounted = true
			})
		})
	}
	c.mount = mount
	return c
}

// View builds a widget from a reactive value and rebuilds it when the value
// changes, with the widget type inferred from the constructor. Only r is
// followed: build runs untracked like every other builder, so what it reads
// itself is a snapshot, and a value that changes is bound instead.
//
//	ggui.View(label, widget.Text)
//	ggui.View(rows, func(r []Row) *widget.ColumnWidget { return widget.List(r, rowWidget) })
func View[T any, W Widget](r Readable[T], build func(T) W) Widget {
	return Reactive(func() Widget {
		v := reactive.Get(r)
		return reactive.Build(func() Widget { return build(v) })
	})
}

// ViewOf builds a widget from the part of r that sel picks and rebuilds it
// only when that part changes, not on every change to the rest of r:
//
//	ggui.ViewOf(doc, func(d Doc) Selection { return d.Selection }, inspector)
//
// The part is compared the way a StateValue compares its value: with its
// Equal method or ==, so pick a comparable part, or a Map with WithEqual
// for one holding slices or maps. It is View over Map, with the Map made
// once, outside the rebuilds.
func ViewOf[T, K any, W Widget](r Readable[T], sel func(T) K, build func(K) W) Widget {
	return View(Map(r, sel), build)
}

// IfWidget mounts only the selected branch and disposes it on exit.
type IfWidget struct {
	widgetseal.Impl
	comp     *ComponentWidget
	branches []ifBranch
	other    func() Widget
	mounted  bool
}
type ifBranch struct {
	cond Readable[bool]
	then func() Widget
}

// If creates a conditional block. Finish configuring its branches before mount.
func If(cond Readable[bool], then func() Widget) *IfWidget {
	w := &IfWidget{branches: []ifBranch{{cond, then}}}
	w.comp = Component(func(Build) Widget {
		w.mounted = true
		selected := Derived(func(Read) int {
			for i, branch := range w.branches {
				if reactive.Get(branch.cond) {
					return i
				}
			}
			return len(w.branches)
		})
		return Remount(selected, func(_ Build, index int) Widget {
			if index == len(w.branches) {
				if w.other != nil {
					return w.other()
				}
				return nil
			}
			return w.branches[index].then()
		})
	})
	return w
}
func (w *IfWidget) ElseIf(cond Readable[bool], then func() Widget) *IfWidget {
	if w.mounted {
		panic("ggui: If configured after mount")
	}
	w.branches = append(w.branches, ifBranch{cond, then})
	return w
}
func (w *IfWidget) Else(other func() Widget) *IfWidget {
	if w.mounted {
		panic("ggui: If configured after mount")
	}
	w.other = other
	return w
}
func (w *IfWidget) current() Widget { return blockChild(w.comp) }

// ProxyChild implements ProxyWidget so RoleOf transparently sees through IfWidget.
func (w *IfWidget) ProxyChild() Widget {
	if w == nil {
		return nil
	}
	return w.comp
}

// Vacant implements Vacant: the branch it is on builds nothing or a vacant widget.
func (w *IfWidget) Vacant() bool { return isEmptyChild(w.comp) }

// isEmptyChild reports whether w unwraps to nil or a Vacant widget.
func isEmptyChild(w Widget) bool {
	for {
		switch c := w.(type) {
		case *ComponentWidget:
			w = c.child
		case *remountBody:
			return c.Vacant()
		default:
			return w == nil || IsVacant(w)
		}
	}
}

// blockChild unwraps component and remount boundaries, including an empty branch.
func blockChild(w Widget) Widget {
	for {
		switch c := w.(type) {
		case *ComponentWidget:
			w = c.child
		case *remountBody:
			if c.active == nil {
				return nil
			}
			w = c.active.child
		default:
			return w
		}
	}
}

type remountBranch struct {
	owner    *reactive.Computation
	child    Widget
	dispose  Cleanup
	cache    CachedWidget
	size     Size
	lastEnv  Env
	laidOnce bool
	leaving  bool
	group    *outroGroup
}

type remountBody struct {
	widgetseal.Impl
	invalidate func()
	world      *world
	active     *remountBranch
	leaving    []*remountBranch
	reduced    bool
}

func (b *remountBody) dropLeaving() {
	if len(b.leaving) == 0 {
		return
	}
	list := b.leaving
	b.leaving = nil
	for _, lv := range list {
		if lv == nil {
			continue
		}
		if lv.group != nil {
			b.world.untrackLeavingOutro(lv.group)
			lv.group = nil
		}
		if lv.dispose != nil {
			d := lv.dispose
			lv.dispose = nil
			d()
		}
	}
}

func (b *remountBody) finishLeaving(lv *remountBranch) {
	if lv == nil {
		return
	}
	idx := slices.Index(b.leaving, lv)
	if idx < 0 {
		return
	}
	b.leaving = slices.Delete(b.leaving, idx, idx+1)
	lv.group = nil
	if lv.dispose != nil {
		d := lv.dispose
		lv.dispose = nil
		d()
	}
	b.invalidate()
	RepaintAll()
}

func (b *remountBody) Layout(c Constraints, env Env) Size {
	b.world = env.world()
	b.reduced = env.ReducedMotion()
	if b.reduced && len(b.leaving) > 0 {
		b.dropLeaving()
	}
	var total Size
	if a := b.active; a != nil && a.child != nil {
		a.cache.outer, _ = env.Get(cacheOwner)
		a.cache.child = a.child
		a.cache.scopeOwner = a.owner
		a.lastEnv = env
		leave := EnterLayoutSlotIn(env, a, 0)
		a.size = a.cache.Layout(c, env)
		leave.Leave()
		EndParentLayoutIn(env, a)
		a.laidOnce = true
		total = a.size
	}
	for _, lv := range b.leaving {
		if lv != nil {
			total.W = max(total.W, lv.size.W)
			total.H = max(total.H, lv.size.H)
		}
	}
	if len(b.leaving) == 0 && (b.active == nil || b.active.child == nil) {
		return c.Constrain(Size{})
	}
	return c.Constrain(total)
}

func (b *remountBody) Paint(dst *Canvas, r Rect) {
	for _, lv := range b.leaving {
		if lv == nil || lv.child == nil {
			continue
		}
		func() {
			if lv.lastEnv.w != nil {
				defer enterEnv(lv.lastEnv).leave()
			}
			inert := dst.Inert()
			inert.PaintSlot(lv, 0, &lv.cache, Rct(r.Origin, lv.size))
		}()
	}
	if a := b.active; a != nil && a.child != nil {
		at := r
		if len(b.leaving) > 0 {
			at = Rct(r.Origin, a.size)
		}
		dst.PaintSlot(a, 0, &a.cache, at)
	}
}

func (b *remountBody) Baseline() (float64, bool) {
	if a := b.active; a != nil && a.child != nil {
		leave := EnterLayoutSlot(a, 0)
		base, ok := BaselineOf(a.child)
		leave()
		return base, ok
	}
	if n := len(b.leaving); n > 0 {
		lv := b.leaving[n-1]
		if lv != nil && lv.child != nil {
			leave := EnterLayoutSlot(lv, 0)
			base, ok := BaselineOf(lv.child)
			leave()
			return base, ok
		}
	}
	return 0, false
}

func (b *remountBody) Vacant() bool {
	if len(b.leaving) > 0 {
		return false
	}
	if b.active == nil || b.active.child == nil {
		return true
	}
	leave := EnterLayoutSlot(b.active, 0)
	v := IsVacant(b.active.child)
	leave()
	return v
}

func (b *remountBody) ProxyChild() Widget {
	if b == nil || b.active == nil {
		return nil
	}
	return b.active.child
}

// Remount recreates a subtree whenever its key changes, passing a live Build
// capability for the new subtree. The branch factory is untracked and runs once
// per key; it owns all computations it creates. If a leaving branch registered
// declarative Out transitions, it stays halted and inert in place until its
// exit transitions finish, then disposes.
func Remount[K comparable](key Source[K], build func(b Build, k K) Widget) *ComponentWidget {
	if key == nil {
		panic("ggui: Remount requires a non-nil key")
	}
	if build == nil {
		panic("ggui: Remount requires a non-nil build")
	}
	var outer *ComponentWidget
	outer = Component(func(Build) Widget {
		body := &remountBody{
			invalidate: func() { outer.Invalidate() },
			world:      activeWorld(),
		}
		scope := CurrentScope()
		reactive.OnCleanup(func() {
			body.dropLeaving()
			if body.active != nil {
				if body.active.dispose != nil {
					d := body.active.dispose
					body.active.dispose = nil
					d()
				}
				body.active = nil
			}
		})
		followKey(key, func(value K) {
			if prev := body.active; prev != nil {
				body.active = nil
				startedLeave := false
				if prev.laidOnce && !body.reduced && prev.owner != nil && !prev.owner.Stopped() {
					w := body.world
					if w == nil {
						w = activeWorld()
						body.world = w
					}
					if g := w.outroGroupFor(prev.owner); g != nil {
						if dur, ok := g.begin(); ok && dur > 0 {
							prev.leaving = true
							prev.group = g
							prev.owner.Halt()
							if l := loopOf(prev.owner); l != nil {
								l.overlays.removePresentedBy(prev.owner)
							}
							body.leaving = append(body.leaving, prev)
							w.trackLeavingOutro(g, func() { body.finishLeaving(prev) })
							startedLeave = true
						}
					}
				}
				if !startedLeave && prev.dispose != nil {
					d := prev.dispose
					prev.dispose = nil
					d()
				}
			}
			branch := &remountBranch{}
			branch.child, branch.owner, branch.dispose = scope.mountRawAs(new(int), "", func() Widget {
				owner := reactive.CurrentOwner()
				owner.MarkOutroHost()
				return buildWithLiveEnv(outer, func(b Build) Widget {
					return build(b, value)
				})
			})
			branch.cache.child = branch.child
			branch.cache.scopeOwner = branch.owner
			body.active = branch
			outer.Invalidate()
			if len(body.leaving) > 0 {
				RepaintAll()
			}
		})
		return body
	})
	return outer
}

// followKey calls fn with key's value now and whenever key changes.
func followKey[K comparable](key Readable[K], fn func(K)) (stop func()) {
	var previous K
	var initialized bool
	return reactive.Observe(func() {
		v := reactive.Get(key)
		if initialized && v == previous {
			return
		}
		previous, initialized = v, true
		reactive.UntrackDo(func() { fn(v) })
	})
}

// A Scope is where a builder runs: what is mounted in it, a subtree a Keyed
// branch or an EachKeyed row builds, is disposed with it, and before then
// whenever the Cleanup Mount returned is called. A widget that mounts
// subtrees of its own as it goes, keyed by a value or by the rows of a
// list, takes the Scope of the builder that made it with CurrentScope and
// mounts each in it, as Keyed does:
//
//	comp = ggui.Component(func() ggui.Widget {
//		scope := ggui.CurrentScope()
//		ggui.Follow(page, func(p Page) {
//			if dispose != nil {
//				dispose()
//			}
//			shown, dispose = scope.Mount(func() ggui.Widget { return view(p) })
//			comp.Invalidate()
//		})
//		return body
//	})
//
// The zero Scope belongs to nothing: what is mounted in it lives until its
// Cleanup is called.
type Scope struct {
	owner *reactive.Computation
}

// CurrentScope returns the Scope of the builder or effect running now: a
// Component's setup, a Keyed branch, an EachKeyed row, an App's builder.
// Outside every one it returns the zero Scope.
func CurrentScope() Scope { return Scope{reactive.CurrentOwner()} }

// ScopeIn returns the enclosing mount Scope for env, for widgets whose
// dynamic children are constructed lazily outside a builder (such as a
// floating tooltip).
func ScopeIn(env Env) Scope {
	_, owner := env.world().resolveScopeOwner(env)
	return Scope{owner}
}

// A span's lifetime follows the actual mount. Layout wrappers may change
// independently and may even be non-comparable.
type spanKey struct {
	component *ComponentWidget
	custom    *customMount
}

type dynamicSlot struct {
	world   *world
	owner   *reactive.Computation
	dispose Cleanup
	// Temporary paragraphs built during layout have no unmount callback.
	// Keep them weakly so a long-lived shared child cannot retain them.
	holders map[weak.Pointer[InternalSpanSlots]]struct{}
	queued  bool
	pinned  bool // also used outside bound spans, so lives until the layout parent ends
}

// InternalSpanSlots records the dynamic mounts visited by one paragraph.
// A measurement may nest another paragraph or cross a component boundary.
type InternalSpanSlots struct {
	parent   *reactive.Computation
	leases   map[*dynamicSlot]uint64
	gen      uint64
	stop     func()
	bound    bool
	reported []*dynamicSlot
}

// Begin collects mounts during inline layout without changing Env revisions.
// Defer the returned function to restore the outer collector and retire
// leases that were not visited during this measurement.
func (s *InternalSpanSlots) Begin(_ widgetseal.Token, env Env, builder Scope, bound bool, changed func()) func() {
	w := env.world()
	prev := w.spanCollector
	s.parent, _ = resolveMountOwner(env, nil)
	s.bound = bound
	s.gen++
	w.spanCollector = s
	return func() {
		w.spanCollector = prev
		clear(s.reported)
		s.reported = s.reported[:0]
		for slot, seen := range s.leases {
			if seen != s.gen || slot.owner.Disposed() {
				delete(s.leases, slot)
				slot.release(s, false)
			}
		}
		if len(s.leases) == 0 && s.stop != nil {
			s.stop()
			s.stop = nil
		}
		// Only a shorter-lived builder (e.g. View or Effect) needs a hook.
		// The layout parent already owns the roots and may outlive many
		// temporary paragraphs that must remain collectible.
		b := builder.owner
		if len(s.leases) > 0 && s.stop == nil && b != nil && !b.Disposed() && b != s.parent && b.HasAncestor(s.parent) {
			builder.Run(func() {
				s.stop = reactive.OnCleanupTicket(func() {
					s.stop = nil
					for slot := range s.leases {
						slot.release(s, true)
					}
					clear(s.leases)
					if !b.Disposed() {
						changed()
					}
				})
			})
		}
	}
}

func (s *InternalSpanSlots) keep(slot *dynamicSlot) {
	if slot.owner.Disposed() {
		return
	}
	if s.leases == nil {
		s.leases = make(map[*dynamicSlot]uint64)
	}
	if _, held := s.leases[slot]; !held {
		// Prune dead borrowers as the set grows, including when no live
		// paragraph ever explicitly releases this particular widget.
		if n := len(slot.holders); n > 0 && n&(n-1) == 0 {
			for holder := range slot.holders {
				if holder.Value() == nil {
					delete(slot.holders, holder)
				}
			}
		}
		slot.holders[weak.Make(s)] = struct{}{}
	}
	s.leases[slot] = s.gen
	s.reported = append(s.reported, slot)
}

// An overlay entered during measurement owns its content independently.
// A paragraph inside that overlay can still collect its own descendants.
func (w *world) spanCollectorIn(env Env) *InternalSpanSlots {
	s := w.spanCollector
	if s != nil {
		if ov, _ := env.Get(overlayMountKey); ov.owner != nil && !ov.owner.Disposed() && !s.parent.HasAncestor(ov.owner) {
			return nil
		}
	}
	return s
}

func (w *world) spanOwner(env Env, key spanKey, create bool) *reactive.Computation {
	if w.spanCollector == nil {
		return w.pinSpan(key)
	}
	s := w.spanCollectorIn(env)
	if s == nil {
		return nil
	}
	slot := w.spanSlots[key]
	if slot == nil {
		if !create || !s.bound || s.parent == nil || s.parent.Disposed() {
			return nil
		}
		if w.spanSlots == nil {
			w.spanSlots = make(map[spanKey]*dynamicSlot)
		}
		slot = &dynamicSlot{world: w, holders: make(map[weak.Pointer[InternalSpanSlots]]struct{})}
		reactive.WithOwner(s.parent, func() {
			slot.dispose = reactive.RootWith(new(int), "", func() {
				slot.owner = reactive.CurrentOwner()
				reactive.OnCleanup(func() {
					delete(w.spanSlots, key)
					w.sweepSpanCaches = true
				})
			})
		})
		w.spanSlots[key] = slot
	}
	s.keep(slot)
	return slot.owner
}

// Ordinary layouts have no matching lease release. Once they use a span
// mount, only its original layout parent can safely end it.
func (w *world) pinSpan(key spanKey) *reactive.Computation {
	if slot := w.spanSlots[key]; slot != nil {
		slot.pinned = true
		return slot.owner
	}
	return nil
}

func (s *dynamicSlot) release(paragraph *InternalSpanSlots, rebuilding bool) {
	delete(s.holders, weak.Make(paragraph))
	if s.pinned || s.owner.Disposed() {
		return
	}
	for holder := range s.holders {
		if holder.Value() != nil {
			return
		}
		delete(s.holders, holder)
	}
	w := s.world
	if !rebuilding && !w.inLayoutPass {
		s.dispose()
	} else if !s.queued {
		s.queued = true
		w.orphanSlots = append(w.orphanSlots, s)
	}
}

func (w *world) restoreSpanCollector(s *InternalSpanSlots) { w.spanCollector = s }

// A mounted component owns its descendants. Report this mount even when
// its own layout is cached, then pause collection for setup and the body.
func (c *ComponentWidget) collectSpan(w *world, env Env) {
	var owner *reactive.Computation
	if c.capturedOwner == nil {
		owner = w.spanOwner(env, spanKey{component: c}, c.mount != nil)
	}
	w.spanCollector = nil
	if owner != nil {
		c.ensureMountedIn(env, owner)
	}
}

// IsZero reports whether s is the zero Scope, belonging to no owner.
func (s Scope) IsZero() bool { return s.owner == nil }

// Run runs fn untracked with s as the current owner, so any Derived, Map,
// Effect or OnCleanup fn creates is owned by s and disposed when s is. A
// custom router or container uses it to attach lazily created derived
// computations to a Scope it captured with CurrentScope, even when first asked
// for from a nested effect or another callback.
//
// On the zero Scope, fn runs untracked with no owner: a Derived or Map it
// creates is unowned and must be disposed explicitly, and Effect or OnCleanup
// panics as outside any owner.
func (s Scope) Run(fn func()) { reactive.WithOwner(s.owner, fn) }

// Mount builds a subtree with build, under s, and returns it with the
// Cleanup that disposes it. build runs as a Keyed branch does: untracked, as
// the root of computations of its own, with a Remember memory of its own
// that goes when the subtree does, and with an identity of its own, so the
// controls of a subtree mounted again for the same key start afresh rather
// than taking the state of those the last mount built. Custom nodes,
// Mount.Keep entries, ScopeIn lookups and ownerless Components laid out
// inside the returned subtree belong to this mount's scope and are disposed
// when its Cleanup runs. What was mounted before stays mounted until its own
// Cleanup is called: a Switcher keeps the subtree it switched from while it
// fades out. A container should not keep laying out a subtree after calling
// its Cleanup.
func (s Scope) Mount(build func() Widget) (Widget, Cleanup) {
	// A unique root gives remounted controls fresh identities.
	return s.MountAs(new(int), "", build)
}

// MountAs is Mount with the identity the controls in the subtree derive
// theirs from given, which a subtree mounted again with the same id keeps,
// and with name, which the subtree's computations are listed under in a
// ggui_debug build and the inspector. EachKeyed mounts each row as the
// entry it keeps for it, named by its key: a row whose key comes back after
// it was disposed is a new entry, and starts afresh. When id is not the
// active layout slot parent (for example, remounting a standalone MountAs
// with the same id), each mount isolates its own Custom slots so remounted
// Custom nodes start afresh.
func (s Scope) MountAs(id any, name string, build func() Widget) (Widget, Cleanup) {
	child, owner, dispose := s.mountRawAs(id, name, build)
	return wrapMountedScope(child, owner, id), dispose
}

func (s Scope) mountRawAs(id any, name string, build func() Widget) (child Widget, owner *reactive.Computation, dispose Cleanup) {
	reactive.WithOwner(s.owner, func() {
		dispose = reactive.RootWith(id, name, func() {
			owner = reactive.CurrentOwner()
			child = normalizeChild(remembering(build), "")
		})
	})
	return child, owner, dispose
}

// scopeBoundary marks a non-cache reactive ownership boundary in Env, used
// by Scope.Mount/MountAs/MountBuildAs, StableWidget, and overlay entries.
type scopeBoundary struct {
	owner      *reactive.Computation
	outerCache *CachedWidget
	borrowable bool // true for Scope.Mount; overlays adopt borrowed subtrees on close
}

var scopeBoundaryKey = NewEnvKey[*scopeBoundary]("scopeBoundary")

// resolveScopeBoundary returns the innermost explicit non-cache scope
// boundary active in env. An overlay adopts borrowable subtrees (created via
// Scope.Mount outside the overlay) so they unmount when the overlay closes.
func resolveScopeBoundary(env Env) (until *CachedWidget, boundary *reactive.Computation) {
	sb, _ := env.Get(scopeBoundaryKey)
	ov, _ := env.Get(overlayMountKey)
	if sb != nil && sb.owner != nil {
		if sb.borrowable && ov.owner != nil && !ov.owner.Disposed() && !sb.owner.HasAncestor(ov.owner) {
			return ov.outerCache, ov.owner
		}
		return sb.outerCache, sb.owner
	}
	if ov.entry != nil {
		return ov.outerCache, ov.owner
	}
	return nil, nil
}

// mountedScopeWidget propagates the reactive scope created by Scope.Mount,
// Scope.MountAs, or Scope.MountBuildAs through Layout, Paint, and proxy
// inspection so Custom nodes, Mount.Keep entries, ScopeIn lookups, and
// ownerless Components mounted inside the subtree end when its Cleanup runs.
type mountedScopeWidget struct {
	widgetseal.Impl
	SlotScope
	child        Widget
	owner        *reactive.Computation
	id           any
	boundary     *scopeBoundary
	inWorld      *world
	childValues  *envTable
	inRev        uint64
	childPresent uint64
	childRev     uint64
	lastEnv      Env
	laid         bool
}

func wrapMountedScope(child Widget, owner *reactive.Computation, id any) Widget {
	if child == nil {
		return nil
	}
	return &mountedScopeWidget{child: child, owner: owner, id: id}
}

func (m *mountedScopeWidget) envFor(env Env, outerCache *CachedWidget, cache bool) Env {
	if m.owner == nil || m.owner.Disposed() {
		return env
	}
	boundary := m.boundary
	if boundary == nil || boundary.outerCache != outerCache {
		boundary = &scopeBoundary{owner: m.owner, outerCache: outerCache, borrowable: true}
		if cache {
			m.boundary = boundary
			m.childValues = nil
		}
	}
	if m.childValues != nil && m.inWorld == env.w && m.boundary == boundary &&
		(env.rev != 0 && env.rev == m.inRev || env.rev == 0 && env.vals == nil && m.inRev == 0) {
		out := env
		out.vals = m.childValues
		out.present = m.childPresent
		out.rev = m.childRev
		return out
	}
	out := env
	out.vals = withEnvTable(env.vals, scopeBoundaryKey.id, scopeBoundaryKey.mask, boundary, false)
	out.present |= scopeBoundaryKey.mask
	out.rev = nextRev()
	if cache && (env.rev != 0 || env.vals == nil) {
		m.inWorld = env.w
		m.inRev = env.rev
		m.childValues = out.vals
		m.childPresent = out.present
		m.childRev = out.rev
	}
	return out
}

// useOwnLayoutSlot reports whether m needs an isolated scope slot of its own.
// Containers like EachKeyed and ui.Tree pass their row entry as both
// MountBuildAs's id and their active layout slot parent; skipping a duplicate
// slot preserves their slotted parent tracking and per-row EndParentLayoutIn
// sweeping when inner Views rebuild.
func (m *mountedScopeWidget) useOwnLayoutSlot(w *world) bool {
	if m.id == nil {
		return true
	}
	n := len(w.layoutSlots)
	return n == 0 || !xutil.Same(w.layoutSlots[n-1].parent, m.id)
}

func (m *mountedScopeWidget) useOwnPaintSlot(w *world) bool {
	if m.id == nil {
		return true
	}
	n := len(w.paintSlots)
	return n == 0 || !xutil.Same(w.paintSlots[n-1].parent, m.id)
}

// Layout implements Widget.
func (m *mountedScopeWidget) Layout(c Constraints, env Env) Size {
	w := env.world()
	if w.spanCollector != nil && m.owner != nil && !m.owner.Disposed() {
		defer w.restoreSpanCollector(w.spanCollector)
		w.spanCollector = nil
	}
	outerCache, _ := env.Get(cacheOwner)
	if m.useOwnLayoutSlot(w) {
		leave := w.enterScopeLayoutSlot(m, outerCache)
		defer func() {
			leave.Leave()
			EndParentLayoutIn(env, m)
		}()
	}
	childEnv := m.envFor(env, outerCache, true)
	if m.owner != nil && !m.owner.Disposed() {
		m.lastEnv, m.laid = childEnv, true
	} else {
		m.lastEnv, m.laid = Env{}, false
	}
	return MeasureWidget(m.child, c, childEnv)
}

// Paint implements Widget.
func (m *mountedScopeWidget) Paint(dst *Canvas, r Rect) {
	w := canvasWorld(dst)
	if m.laid && m.owner != nil && !m.owner.Disposed() {
		defer envScope{w, m.lastEnv, true}.enter().leave()
	}
	if m.useOwnPaintSlot(w) {
		w.paintSlots = append(w.paintSlots, activeSlot{
			parent:     m,
			slot:       0,
			isStable:   true,
			outerCache: w.paintPass.paintCache,
		})
		defer w.popPaintSlot()
	}
	dst.Paint(m.child, r)
}

// Baseline implements Baseliner: the child's.
func (m *mountedScopeWidget) Baseline() (float64, bool) {
	w := activeWorld()
	if m.useOwnLayoutSlot(w) {
		leave := w.enterScopeLayoutSlot(m, nil)
		defer leave.Leave()
	}
	return BaselineOf(m.child)
}

// Vacant implements Vacant: the child's.
func (m *mountedScopeWidget) Vacant() bool {
	w := activeWorld()
	if m.useOwnLayoutSlot(w) {
		leave := w.enterScopeLayoutSlot(m, nil)
		defer leave.Leave()
	}
	return IsVacant(m.child)
}

// ProxyChild implements ProxyWidget so RoleOf transparently sees through
// Scope.Mount, Scope.MountAs, and Scope.MountBuildAs.
func (m *mountedScopeWidget) ProxyChild() Widget {
	if m == nil {
		return nil
	}
	return m.child
}

// ProxyChildIn implements EnvProxyWidget so RoleOfIn and FillsIn thread the
// mounted scope boundary into lazy child mounts without clobbering Layout's
// cached child environment.
func (m *mountedScopeWidget) ProxyChildIn(env Env) (Widget, Env) {
	if m == nil {
		return nil, env
	}
	outerCache, _ := env.Get(cacheOwner)
	return m.child, m.envFor(env, outerCache, false)
}

// normalizeChild turns a typed-nil Widget (such as (*widget.BoxWidget)(nil)
// returned from View[T, *widget.BoxWidget]) into an untyped nil Widget so
// ComponentWidget.Vacant treats it as empty instead of panicking in Layout.
func normalizeChild(w Widget, origin string) Widget {
	if w == nil {
		return nil
	}
	v := reflect.ValueOf(w)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if v.IsNil() {
			if reactive.Debug {
				if origin == "" {
					origin = reactive.Origin()
				}
				reactive.ReportOnce("typed-nil "+origin,
					"ggui: %s returned a typed nil (%T) as a Widget; treating it as empty — return ggui.Widget(nil) or type the builder func(...) ggui.Widget",
					origin, w)
			}
			return nil
		}
	}
	return w
}

// Invalidate marks the component's own layout cache stale, and every one
// above it, and asks for a layout: for a widget that changed what the
// component holds without the component rebuilding, as a Switcher does when
// it mounts the subtree of a new key beside the one leaving.
func (c *ComponentWidget) Invalidate() { c.cw.invalidate() }

// Vacant is a widget that may show nothing, as an If whose condition is
// false does: Vacant reports that it currently does, and a Row, Column or
// Wrap around it then leaves out the gap it would place beside it, as if
// it were not there. It is asked after the widget's Layout, which is when
// an If knows its branch.
type Vacant interface {
	Vacant() bool
}

// IsVacant reports whether w is a Vacant that currently shows nothing.
func IsVacant(w Widget) bool {
	v, ok := w.(Vacant)
	return ok && v.Vacant()
}

// Filler is a widget with no intrinsic size along some axes that takes what
// its parent offers there, as a divider takes the length it is given. Fills
// names those axes under env, allowing wrappers to forward what their child
// fills. A Row or Column stretches a child that fills across the flow to the
// cross size set by its siblings without letting it inflate the flow to the
// full offered room.
type Filler interface {
	Fills(env Env) Axes
}

// FillsIn reports the axes w fills under env, unwrapping transparent proxies
// as RoleOfIn does.
func FillsIn(w Widget, env Env) Axes {
	var within *ComponentWidget // the nearest component around the widget asked
	axes, _ := findIn(w, env, func(w Widget, env Env) (Axes, bool) {
		if c, ok := w.(*ComponentWidget); ok {
			within = c
		}
		f, ok := w.(Filler)
		if !ok {
			return AxisNone, false
		}
		// A wrapper asks its own child in turn, and a flow asks before it
		// measures, so a tree that holds itself is met here first.
		if within != nil {
			if within.filling {
				reactive.PanicSelfNested(within, within.origin)
			}
			within.filling = true
			defer func() { within.filling = false }()
		}
		return f.Fills(env), true
	})
	return axes
}

// Layout implements Widget. Showing nothing, it takes no space at all.
func (w *IfWidget) Layout(c Constraints, env Env) Size {
	size := w.comp.Layout(c, env)
	if w.comp.child == nil {
		return Size{}
	}
	return size
}

// Paint implements Widget.
func (w *IfWidget) Paint(dst *Canvas, r Rect) { dst.Paint(w.comp, r) }

// resolveOwnerIn chooses once for both the mount and its lifetime. A widget
// built without an owner (for example by a Derived) belongs to the nearest
// live component in its layout environment, even when first seen in Paint.
func (c *ComponentWidget) resolveOwnerIn(env Env) (owner *reactive.Computation, blocked bool) {
	return resolveMountOwner(env, c.capturedOwner)
}

func resolveMountOwner(env Env, captured *reactive.Computation) (owner *reactive.Computation, blocked bool) {
	// An overlay entry borrows widgets built outside it. They must unmount
	// on close and mount afresh on reopen. Keep owners inside the entry.
	ov, _ := env.Get(overlayMountKey)
	if captured != nil && !captured.Disposed() {
		if ov.owner == nil || ov.owner.Disposed() || captured.HasAncestor(ov.owner) {
			return captured, false
		}
	}
	// As for Custom, a scope boundary (Scope.Mount, Stable, or overlay) stops
	// the cache walk.
	until, boundary := resolveScopeBoundary(env)
	for cache, _ := env.Get(cacheOwner); cache != nil && cache != until; cache = cache.outer {
		if o := cache.scopeOwner; o != nil && !o.Disposed() {
			return o, false
		}
	}
	if boundary != nil && !boundary.Disposed() {
		return boundary, false
	}
	if cur := reactive.CurrentOwner(); cur != nil && !cur.Disposed() {
		return cur, false
	}
	// A deferred mount whose construction owner ended can still be
	// adopted by a new live owner above. Never revive it in a bare layout.
	return nil, captured != nil
}

// ensureMounted runs c's deferred setup at most once per mount lifecycle.
func (c *ComponentWidget) ensureMounted(owner *reactive.Computation) {
	if c != nil && c.mount != nil {
		m := c.mount
		c.mount = nil
		m(owner)
		// A component laid out without an owner keeps the child of that
		// mount and its measurement. Mounted under one it has another child,
		// which that measurement is not of: taken for its own, the child
		// would be painted without ever being laid out.
		c.cw.valid = false
		c.cw.clearChecked()
	}
}

// ensureMountedIn mounts c with env installed as CurrentEnv.
func (c *ComponentWidget) ensureMountedIn(env Env, owner *reactive.Computation) {
	if c == nil || c.mount == nil {
		return
	}
	defer enterEnv(env).leave()
	c.ensureMounted(owner)
}

// ProxyChild implements ProxyWidget so RoleOf transparently sees through
// Component, Reactive, View, and Remount boundaries.
func (c *ComponentWidget) ProxyChild() Widget {
	if c == nil {
		return nil
	}
	if c.mount != nil {
		if owner, _ := c.resolveOwnerIn(currentEnv()); owner != nil {
			c.ensureMounted(owner)
		}
	}
	return c.child
}

// ProxyChildIn implements EnvProxyWidget so RoleOfIn mounts c under the
// resolved env rather than an ancestor CurrentEnv.
func (c *ComponentWidget) ProxyChildIn(env Env) (Widget, Env) {
	if c == nil {
		return nil, env
	}
	c.liveEnv = env
	c.hasLiveEnv = true
	if w := env.world(); w.spanCollector != nil {
		defer w.restoreSpanCollector(w.spanCollector)
		c.collectSpan(w, env)
	} else if len(w.spanSlots) != 0 {
		w.pinSpan(spanKey{component: c})
	}
	if c.mount != nil {
		owner, blocked := c.resolveOwnerIn(env)
		if !blocked && (!c.ephemeral || owner != nil) {
			c.ensureMountedIn(env, owner)
		}
	}
	return c.child, env
}

// liveEnvOf returns the most recent Env passed to c.Layout, if any.
func (c *ComponentWidget) liveEnvOf() (Env, bool) {
	if c == nil || !c.hasLiveEnv {
		return Env{}, false
	}
	return c.liveEnv, true
}

// Layout implements Widget.
func (c *ComponentWidget) Layout(cs Constraints, env Env) Size {
	if c.cw.measuring {
		reactive.PanicSelfNested(c, c.origin)
	}
	c.cw.outer, _ = env.Get(cacheOwner)
	c.liveEnv = env
	c.hasLiveEnv = true
	if w := env.world(); w.spanCollector != nil {
		defer w.restoreSpanCollector(w.spanCollector)
		c.collectSpan(w, env)
	} else if len(w.spanSlots) != 0 {
		w.pinSpan(spanKey{component: c})
	}
	if c.mount != nil {
		owner, blocked := c.resolveOwnerIn(env)
		if blocked {
			return cs.Constrain(Size{})
		}
		if owner != nil {
			c.ensureMountedIn(env, owner)
		} else if !c.ephemeral {
			rt := reactive.NewRuntime()
			var size Size
			var built Widget
			dispose := rt.RootWith(c, func() {
				c.ensureMountedIn(env, reactive.CurrentOwner())
				built = c.child
				if c.child == nil {
					size = cs.Constrain(Size{})
					return
				}
				size = c.cw.Layout(cs, env)
			})
			dispose()
			c.child = built
			c.cw.child = built
			c.cw.scopeOwner = nil
			c.ephemeral = true
			return size
		}
	}
	if c.child == nil {
		return cs.Constrain(Size{})
	}
	return c.cw.Layout(cs, env)
}

// Baseline implements Baseliner: the mounted child's.
func (c *ComponentWidget) Baseline() (float64, bool) { return BaselineOf(c.child) }

// Baseline implements Baseliner: the shown branch's.
func (w *IfWidget) Baseline() (float64, bool) { return w.comp.Baseline() }

// Paint implements Widget.
func (c *ComponentWidget) Paint(dst *Canvas, r Rect) {
	if c.child != nil {
		dst.Paint(&c.cw, r)
	}
}

// Children builds one Widget per item. It is the bridge from data to tree for
// any widget that takes children:
//
//	Column(Children(rows, func(r Row) Widget { return rowWidget(r) })...)
func Children[T any](items []T, build func(T) Widget) []Widget {
	out := make([]Widget, len(items))
	for i, item := range items {
		out[i] = build(item)
	}
	return out
}

type widgetFunc struct {
	widgetseal.Impl
	layout func(Constraints, Env) Size
	paint  func(*Canvas, Rect)
}

func (w widgetFunc) Layout(c Constraints, env Env) Size { return w.layout(c, env) }
func (w widgetFunc) Paint(dst *Canvas, r Rect)          { w.paint(dst, r) }

// FromFuncs builds a Widget from a layout and a paint function, for one-off
// widgets that do not deserve a named type.
func FromFuncs(layout func(Constraints, Env) Size, paint func(*Canvas, Rect)) Widget {
	return widgetFunc{layout: layout, paint: paint}
}

// Empty returns a zero-sized, Vacant widget that paints nothing and adds no
// gap in a Row, Column or Wrap. Use it for required non-nil Widget slots or
// where a typed builder needs a vacant value; its signature also matches Builder.
func Empty() Widget { return emptyWidget{} }

type emptyWidget struct {
	widgetseal.Impl
}

func (emptyWidget) Layout(c Constraints, _ Env) Size { return c.Constrain(Size{}) }
func (emptyWidget) Paint(*Canvas, Rect)              {}
func (emptyWidget) Vacant() bool                     { return true }

// Vacant implements Vacant: it, or a component it mounted, mounted nothing or a
// vacant widget.
func (c *ComponentWidget) Vacant() bool { return isEmptyChild(c) }

// Baseliner is a widget that knows where its first line of text sits: the
// distance from the top of the Rect it was laid out for to that line's
// baseline. Row.Align(AlignBaseline) lines children up on it, so a small
// caption beside a large title shares its baseline instead of its centre.
//
// The answer is valid after Layout, for the size Layout returned. Text and
// widget.TextInput report their face's ascent; Box, Column, Align and the other
// containers report their first child's baseline moved by where that child
// went. A widget with no text in it reports false, and a Row then rests it
// on the baseline by its bottom edge, as CSS does with an image in a line
// of text.
type Baseliner interface {
	Baseline() (float64, bool)
}

// BaselineOf asks w for its baseline, or reports false when w is not a
// Baseliner. A container that is one reports its child's through it, moved
// by where it placed the child.
func BaselineOf(w Widget) (float64, bool) {
	if b, ok := w.(Baseliner); ok {
		return b.Baseline()
	}
	return 0, false
}

// Geometry and constraints are owned by the renderer-independent layout
// package. These aliases keep ggui's public geometry API unchanged.
type (
	// Number is any built-in numeric type. The geometry constructors take
	// one so that pixel counts from ggfx (int) and layout math
	// (float64) can be mixed without a cast at every call site.
	Number = layout.Number

	// Point is a position in logical (device-independent) pixels.
	Point = layout.Point

	// Size is a width/height pair in logical pixels.
	Size = layout.Size

	// Rect is an axis-aligned rectangle anchored at Origin. Paint receives
	// one: the origin its parent chose and the size its own Layout returned.
	Rect = layout.Rect

	// Affine is a 2D affine transform of logical points. The zero value
	// is the identity, and each method returns the transform followed by
	// one more step: Affine{}.Scale(2, 2).Translate(10, 0) scales a point
	// and then moves it.
	Affine = layout.Affine
)

// Pt returns the Point at (x, y), whatever numeric type they are.
func Pt[T Number](x, y T) Point { return layout.Pt(x, y) }

// Sz returns the Size w by h, whatever numeric type they are.
func Sz[T Number](w, h T) Size { return layout.Sz(w, h) }

// Rct returns the Rect at origin with size.
func Rct(origin Point, size Size) Rect { return layout.Rct(origin, size) }

// Unbounded is the maximum a Scroll gives its child along the scroll axis:
// take whatever you need. Widgets that would fill the space they are given
// fall back to their content size on an unbounded axis.
var Unbounded = math.Inf(1)

// Constraints bound the size a widget may choose during layout.
type Constraints = layout.Constraints

// Tight returns constraints that permit exactly one size.
func Tight(s Size) Constraints { return layout.Tight(s) }

// Loose returns constraints that permit anything up to s.
func Loose(s Size) Constraints { return layout.Loose(s) }

// EdgeInsets is padding on the four sides of a box: Top, Right, Bottom and
// Left. Shrink removes it from constraints and Inflate adds it to a size.
type EdgeInsets = layout.EdgeInsets

// Insets builds EdgeInsets with CSS shorthand: one value for every side, two
// for vertical then horizontal, four for top, right, bottom, left.
func Insets(sides ...float64) EdgeInsets {
	switch len(sides) {
	case 0:
		return EdgeInsets{}
	case 1:
		return EdgeInsets{Top: sides[0], Right: sides[0], Bottom: sides[0], Left: sides[0]}
	case 2:
		return EdgeInsets{Top: sides[0], Right: sides[1], Bottom: sides[0], Left: sides[1]}
	case 4:
		return EdgeInsets{Top: sides[0], Right: sides[1], Bottom: sides[2], Left: sides[3]}
	default:
		panic("ggui: Insets takes 1, 2 or 4 values")
	}
}

// CachedWidget skips laying its subtree out again while nothing in it has
// changed. Build one with Cached. App already skips the whole layout on a
// still frame. Component, Reactive and Keyed cache their own subtrees, so a
// signal write in one panel does not
// re-measure every other panel. Cached is for a static subtree that sits
// under something which does rebuild.
//
// The cache holds while the constraints and everything inherited through
// the Env (text style, observed Scroll viewport, Provide values) are the same
// as last time and nothing inside asked for a layout. Reactive, EachKeyed, Scroll
// and widget.TextInput ask when they change; a custom widget whose size depends on
// state outside a signal calls Invalidate with the Env it was laid out
// under.
type CachedWidget struct {
	widgetseal.Impl
	slots       slotStates
	childValues *envTable
	outer       *CachedWidget // the nearest Cached above, told when this one is
	// scopeOwner is the owning reactive computation for custom nodes and
	// Mount.Keep entries mounted under this cache boundary.
	scopeOwner    *reactive.Computation
	*cacheIndexes // allocated only for a large set of children or late reads
	// recordFn caches the bound c.record method value so Layout does not
	// allocate a closure on every measurement pass.
	recordFn func(reactive.LayoutSource, uint64)
	child    Widget
	// sources are what the last measurement read itself, each at the
	// version it read last, and kids the caches it laid out, each at the
	// measurement it took: a source read inside a nested cache is that
	// cache's alone, so a source is kept once, not by every cache above it.
	sources []sourceRead
	kids    []kidCache
	lastEnv Env

	cons         Constraints
	size         Size
	childPresent uint64
	childRev     uint64
	fontGen      uint64
	scale        float64
	rev          uint64 // the Env revision the size was measured under
	gen          uint64 // counts the measurements
	// Per-layout-pass memoization for inputsEqual (see inputsEqualAt) and
	// cache-hit tracking for EndParentLayoutIn mount sweeping.
	// Bit 63 of checkedPass stores checkedOK so CachedWidget stays compact.
	checkedPass uint64
	checkedGen  uint64
	hitPass     uint32
	dirty       bool
	valid       bool
	// measuring is set while the cache measures its child, and again that
	// a Layout inside that measurement called Invalidate; see stale.
	measuring bool
	again     bool
}

type cacheIndexes struct {
	kidIdx    map[*CachedWidget]int
	lateReads map[reactive.LayoutSource]struct{}
}

const checkedOKBit = uint64(1) << 63

func passStamp32(pass uint64) uint32 {
	s := uint32(pass)
	if s == 0 {
		s = 1
	}
	return s
}

// mostLateKids is how many caches laid out after a cache measured, as a
// viewport lays out what scrolls into it, it keeps as its own before it
// measures afresh to let go of those gone.
const mostLateKids = 512

// sourceRead is a source a measurement read, at the version it read.
type sourceRead struct {
	src     reactive.LayoutSource
	version uint64
}

// kidCache is a cache laid out within another's measurement, at the
// measurement of its own it gave.
type kidCache struct {
	c   *CachedWidget
	gen uint64
}

var cacheOwner = NewEnvKey[*CachedWidget]("layoutCache")

// Cached wraps child in a layout cache.
func Cached(child Widget) *CachedWidget { return &CachedWidget{child: child} }

// clearChecked clears cached inputsEqual results on c and every ancestor cache.
func (c *CachedWidget) clearChecked() {
	for ; c != nil; c = c.outer {
		c.checkedPass = 0
	}
}

// invalidate marks this cache and every one above it stale.
func (c *CachedWidget) invalidate() {
	// The runtime lays out only when something moved; a stale cache is
	// such a thing even when no StateValue was written.
	reactive.RequestLayout()
	for ; c != nil; c = c.outer {
		c.dirty = true
		c.checkedPass = 0
	}
}

// stale marks this cache and every one above it stale, as invalidate does,
// for the next layout, asking for none itself. A cache measuring now, as
// one is above a Layout that calls Invalidate, takes the mark when the
// measurement ends: marked now, the end would clear it as done with, and
// the layout asked for would find every cache above the widget as it was
// and lay none of it out again.
func (c *CachedWidget) stale() {
	for ; c != nil; c = c.outer {
		c.checkedPass = 0
		if c.measuring {
			c.again = true
		} else {
			c.dirty = true
		}
	}
}

// invalidateDeep clears cached validity on c and every nested CachedWidget
// recorded in c.kids so a strict differential reference pass re-measures the
// entire subtree fresh.
func (c *CachedWidget) invalidateDeep() {
	if c == nil {
		return
	}
	c.valid = false
	c.dirty = true
	c.clearChecked()
	for _, k := range c.kids {
		k.c.invalidateDeep()
	}
}

// Layout implements Widget.
func (c *CachedWidget) Layout(cs Constraints, env Env) Size {
	if c.measuring {
		reactive.PanicSelfNested(c, "")
	}
	prevOuter := c.outer
	c.outer, _ = env.Get(cacheOwner)
	if prevOuter != nil && prevOuter != c.outer {
		prevOuter.clearChecked()
	}
	w := env.world()
	var prevPass uint64
	startedPass := false
	if w.inputsPass == 0 {
		prevPass = w.beginInputsPass()
		startedPass = true
	}
	collector := w.spanCollectorIn(env)
	gen, scale := fontGen(), CurrentScale()
	if c.valid && !c.dirty && cs == c.cons && (env.rev == c.rev || c.lastEnv.onlyUnreadViewportChanged(env)) && c.fontGen == gen && c.scale == scale && c.inputsEqualIn(w) {
		if len(w.cachedSlots) > 0 {
			for _, slot := range w.cachedSlots[weak.Make(c)] {
				if collector != nil {
					collector.keep(slot)
				} else if w.spanCollector == nil {
					slot.pinned = true
				}
			}
		}
		c.hitPass = passStamp32(w.inputsPass)
		if startedPass {
			w.endInputsPass(prevPass)
		}
		c.tellOuter()
		return c.size
	}
	c.hitPass = 0
	if startedPass {
		defer w.endInputsPass(prevPass)
	}
	prevLen := len(c.sources)
	clear(c.kids)
	c.sources, c.kids = c.sources[:0], c.kids[:0]
	if c.cacheIndexes != nil {
		clear(c.kidIdx)
		clear(c.lateReads)
	}
	if c.recordFn == nil {
		c.recordFn = c.record
	}
	w.resetLayoutOcc(c)
	clear(c.slots)
	prev := w.layoutCache
	w.layoutCache = c
	defer func() {
		w.layoutCache = prev
		c.measuring = false
		if n := len(c.sources); n < prevLen && cap(c.sources) >= prevLen {
			clear(c.sources[n:prevLen])
		}
	}()
	c.measuring = true
	// A wide list can evict its own parent from the bounded Env memo.
	// Keep the private cacheOwner binding beside its one consumer instead.
	childEnv := env
	if c.childValues == nil || env.rev != c.rev {
		childEnv.vals = withEnvTable(env.vals, cacheOwner.id, cacheOwner.mask, c, false)
		childEnv.present |= cacheOwner.mask
		childEnv.rev = nextRev()
	} else {
		childEnv.vals, childEnv.present, childEnv.rev = c.childValues, c.childPresent, c.childRev
	}
	// Save only this subtree's reports. A cache hit must replay them to
	// the active paragraph even when no descendant Layout runs.
	var start int
	if collector != nil {
		start = len(collector.reported)
	}
	c.size = c.measureChild(cs, childEnv)
	if collector != nil && len(collector.reported) > start {
		if w.cachedSlots == nil {
			w.cachedSlots = make(map[weak.Pointer[CachedWidget]][]*dynamicSlot)
		}
		key := weak.Make(c)
		if _, known := w.cachedSlots[key]; !known {
			w.sweepSpanCaches = true
		}
		w.cachedSlots[key] = slices.Clone(collector.reported[start:])
	} else if len(w.cachedSlots) > 0 {
		delete(w.cachedSlots, weak.Make(c))
	}
	c.measuring = false
	c.sources = dedupeReads(c.sources)
	if cap(c.kids) > 4*len(c.kids)+16 {
		c.kids = slices.Clone(c.kids)
	}
	c.gen++
	c.clearChecked()
	c.lastEnv = env
	c.childValues, c.childPresent, c.childRev = childEnv.vals, childEnv.present, childEnv.rev
	c.fontGen, c.scale = gen, scale
	c.cons, c.rev, c.valid, c.dirty, c.again = cs, env.rev, true, c.again, false
	c.tellOuter()
	return c.size
}

func (c *CachedWidget) measureChild(cs Constraints, childEnv Env) Size {
	mg := reactive.BeginMeasure(c.recordFn, true)
	defer mg.End()
	return MeasureWidget(c.child, cs, childEnv)
}

// tellOuter tells the cache above that this one's size, at its current
// measurement, is part of its own: laid out within it, or after it, as a
// viewport lays out what scrolls into it.
func (c *CachedWidget) tellOuter() {
	o := c.outer
	if o == nil {
		return
	}
	if o.cacheIndexes != nil && o.kidIdx != nil && len(o.kidIdx) == len(o.kids) {
		if i, ok := o.kidIdx[c]; ok {
			o.kids[i].gen = c.gen
			return
		}
	} else if len(o.kids) > mostScannedReads {
		if o.cacheIndexes == nil {
			o.cacheIndexes = &cacheIndexes{}
		}
		if o.kidIdx == nil {
			o.kidIdx = make(map[*CachedWidget]int, len(o.kids)+1)
		} else {
			clear(o.kidIdx)
		}
		for i, k := range o.kids {
			o.kidIdx[k.c] = i
		}
		if i, ok := o.kidIdx[c]; ok {
			o.kids[i].gen = c.gen
			return
		}
	} else {
		for i := range o.kids {
			if o.kids[i].c == c {
				o.kids[i].gen = c.gen
				return
			}
		}
	}
	if !o.measuring && len(o.kids) >= mostLateKids {
		// Most of those are likely gone by now.
		o.invalidate()
		return
	}
	idx := len(o.kids)
	o.kids = append(o.kids, kidCache{c, c.gen})
	if o.cacheIndexes != nil && o.kidIdx != nil {
		o.kidIdx[c] = idx
	}
}

// Paint implements Widget.
func (c *CachedWidget) Paint(dst *Canvas, r Rect) {
	w := canvasWorld(dst)
	prev := w.pushPaintCache(c)
	defer w.popPaintCache(prev)
	dst.Paint(c.child, r)
}

// Baseline implements Baseliner: the child's.
func (c *CachedWidget) Baseline() (float64, bool) { return BaselineOf(c.child) }

// ProxyChild implements ProxyWidget so RoleOf transparently sees through Cached.
func (c *CachedWidget) ProxyChild() Widget {
	if c == nil {
		return nil
	}
	return c.child
}

// record notes src as read by this cache's measurement. Layout installs it
// as the reactive core's recorder for the duration of a measurement, saving
// and restoring the previous one so that nested caches nest correctly.
func (c *CachedWidget) record(src reactive.LayoutSource, version uint64) {
	// Most widgets read only a small set of reactive sources, often repeatedly
	// within a single layout pass. Updating an existing entry in place avoids
	// growing c.sources with duplicate reads and eliminates the grow-then-shrink
	// allocation churn in dedupeReads.
	n := len(c.sources)
	// Late measurements have no end-of-layout deduplication pass. Keep
	// each read only once even if a viewport measures it on every paint.
	// A later version must not bless geometry measured before a write.
	// Only a fresh measurement of this cache can advance that version.
	if !c.measuring && n > mostScannedReads {
		if c.cacheIndexes == nil {
			c.cacheIndexes = &cacheIndexes{}
		}
		if c.lateReads == nil {
			c.lateReads = make(map[reactive.LayoutSource]struct{}, n)
		}
		if len(c.lateReads) == 0 {
			for _, r := range c.sources {
				c.lateReads[r.src] = struct{}{}
			}
		}
		if _, seen := c.lateReads[src]; seen {
			return
		}
		c.lateReads[src] = struct{}{}
	}
	if n > 0 && c.sources[n-1].src == src {
		if c.measuring {
			c.sources[n-1].version = version
		}
		return
	}
	if n <= mostScannedReads {
		for i := n - 2; i >= 0; i-- {
			if c.sources[i].src == src {
				if c.measuring {
					c.sources[i].version = version
				}
				return
			}
		}
	}
	c.sources = append(c.sources, sourceRead{src, version})
}

// inputsEqual reports whether every source this cache's measurement read,
// itself or through the caches inside, is at the version it read, and those
// caches stand as they were.
func (c *CachedWidget) inputsEqual() bool {
	return c.inputsEqualAt(0, 0)
}

func (c *CachedWidget) inputsEqualIn(w *world) bool {
	if w != nil && w.inputsPass != 0 {
		gen := reactive.StateGen() + reactive.LayoutGen() + property.ChangeGen()
		return c.inputsEqualAt(w.inputsPass, gen)
	}
	return c.inputsEqualAt(0, 0)
}

func (c *CachedWidget) inputsEqualAt(pass, gen uint64) bool {
	if pass != 0 {
		pass &= ^checkedOKBit
		if c.checkedPass&^checkedOKBit == pass && c.checkedGen == gen {
			return c.checkedPass&checkedOKBit != 0
		}
	}
	ok := true
	for _, r := range c.sources {
		if r.src.LayoutVersion() != r.version {
			ok = false
			break
		}
	}
	if ok {
		for _, k := range c.kids {
			if k.c.gen != k.gen || k.c.dirty || !k.c.valid || !k.c.inputsEqualAt(pass, gen) {
				ok = false
				break
			}
		}
	}
	if pass != 0 {
		v := pass
		if ok {
			v |= checkedOKBit
		}
		c.checkedPass = v
		c.checkedGen = gen
	}
	return ok
}

// mostScannedReads is how many reads dedupeReads compares pairwise before
// it takes a map to.
const mostScannedReads = 32

// readsSeen are dedupeReads' maps, reused: each window lays out on a
// goroutine of its own.
var readsSeen = sync.Pool{New: func() any { return map[reactive.LayoutSource]int{} }}

// dedupeReads keeps each source once, at the version it was read last, in
// the order it was first read, in a slice no larger than it needs.
func dedupeReads(reads []sourceRead) []sourceRead {
	var n int
	if len(reads) <= mostScannedReads {
		// record already deduplicated in place while len <= mostScannedReads.
		n = len(reads)
	} else {
		n = dedupeByMap(reads)
	}
	clear(reads[n:])
	reads = reads[:n]
	if cap(reads) > 4*n+16 {
		return slices.Clone(reads)
	}
	return reads
}

// dedupeByMap is dedupeByScan for many reads, finding those kept in a map.
func dedupeByMap(reads []sourceRead) int {
	readSeen := readsSeen.Get().(map[reactive.LayoutSource]int)
	defer readsSeen.Put(readSeen)
	n := 0
	for _, r := range reads {
		if j, ok := readSeen[r.src]; ok {
			reads[j].version = r.version
			continue
		}
		readSeen[r.src] = n
		reads[n] = r
		n++
	}
	clear(readSeen)
	return n
}

// Invalidate tells the runtime that the widget laid out under env changed
// size, or its children did: the tree is laid out again next frame and the
// nearest Cached above the widget measures its subtree afresh. A StateValue
// write does the first half by itself; a widget that keeps size-affecting
// state outside signals calls Invalidate when that state changes.
//
// Under a layout boundary, a Scroll whose viewport keeps its size whatever
// its content's, a Contain or a pane of ui.Resizable, the change shows
// within that boundary alone, and a frame nothing else changed for is
// painted there and nowhere else: a disclosure easing open in a scrolling
// pane or a fixed panel does not paint the window again at every step. A
// boundary that turns out to follow its content's size is painted whole
// once and passes the next change to the one around it; see
// LayoutBoundary.
//
// It may be called from the widget's own Layout, for a size that is still
// on its way somewhere, as Motion.LayoutTo does: the layout asked for is
// the next frame's, and runs then, not again in this one.
func Invalidate(env Env) {
	c, _ := env.Get(cacheOwner)
	if b := boundaryOf(env).holding(); b != nil {
		reactive.Contained(reactive.RequestLayout)
		c.stale()
		b.hold()
		return
	}
	reactive.RequestLayout()
	c.stale()
}

// Relayout asks for a layout that no boundary holds, and marks the layout
// caches above the widget laid out under env stale, at once: the next
// frame lays the tree out again and measures that widget's subtree afresh.
// It is for a change that shows outside any boundary around the widget, or
// for the widget that is the boundary, whose own layout must run though
// its size has not changed, as a Scroll's does for content to lay out at a
// new offset. Made inside the boundary's LayoutBoundary.Contained, the
// layout it asks for is held there after all, as a Scroll's moves are. A
// cache measuring as it is called, as one around a Layout that calls it
// is, keeps no mark: that measurement is under way, and ends valid.
//
// Invalidate stays the call for a widget whose size changed: it lets the
// boundary around hold that. A widget keeps the Env of its last Layout to
// call either later.
func Relayout(env Env) {
	c, _ := env.Get(cacheOwner)
	c.invalidate()
}
