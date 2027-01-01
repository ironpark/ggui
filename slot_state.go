package ggui

import (
	"hash/maphash"
	"unique"

	"github.com/ironpark/ggui/internal/widgetseal"
)

// A shared container can itself have shared children. Include the entire
// enclosing path so that two occurrences of (container, 0) remain distinct.
// Intern each prefix once per slot traversal.
type slotPath struct {
	outer  unique.Handle[slotPath]
	parent any
	slot   int
}

func pathOf(slots []activeSlot) unique.Handle[slotPath] {
	if len(slots) == 0 {
		return unique.Handle[slotPath]{}
	}
	i := len(slots) - 1
	s := &slots[i]
	if s.path == (unique.Handle[slotPath]{}) {
		s.path = unique.Make(slotPath{pathOf(slots[:i]), s.parent, s.slot})
	}
	return s.path
}

type slotStateKey struct {
	path  unique.Handle[slotPath]
	owner any
}
type slotStates map[slotStateKey]any

// SlotScope is embedded by containers that can be laid out without a cache.
// It keeps standalone geometry with the outermost parent so a long-lived
// world does not retain every tree measured outside a frame.
type SlotScope struct{ states slotStates }

// GGUISlotScope returns the standalone storage for this container.
func (s *SlotScope) GGUISlotScope(widgetseal.Token) *SlotScope { return s }

type slotContainer interface {
	GGUISlotScope(widgetseal.Token) *SlotScope
}

// Geometry has the lifetime of the layout cache that measured it. Cache hits
// retain their geometry even when an enclosing cache measures again.
func (w *world) slotStates(cache *CachedWidget, root any) *slotStates {
	if cache != nil {
		return &cache.slots
	}
	if s, ok := root.(slotContainer); ok {
		return &s.GGUISlotScope(widgetseal.Token{}).states
	}
	return &w.bareSlots
}

// StoreSlotState saves layout data for this placement of owner, a comparable
// widget identity. Outside a slot the widget uses its own fields instead.
func StoreSlotState[T any](owner any, v T) {
	StoreSlotStateIn(Env{}, owner, v)
}

// StoreSlotStateIn saves placement data in the layout environment's world.
func StoreSlotStateIn[T any](env Env, owner any, v T) {
	w := env.world()
	if len(w.layoutSlots) == 0 {
		return
	}
	states := w.slotStates(w.layoutCache, w.layoutSlots[0].parent)
	if *states == nil {
		*states = make(slotStates)
	}
	key := slotStateKey{pathOf(w.layoutSlots), owner}
	cell, ok := (*states)[key].(*T)
	if !ok {
		cell = new(T)
		(*states)[key] = cell
	}
	*cell = v
}

// LoadSlotState retrieves layout data for owner in the active child slot.
// It returns false outside a slot or if no matching state has been stored.
func LoadSlotState[T any](owner any) (T, bool) {
	return LoadSlotStateFrom[T](nil, owner)
}

// LoadSlotStateFrom retrieves placement data from the canvas's world.
func LoadSlotStateFrom[T any](dst *Canvas, owner any) (T, bool) {
	w := canvasWorld(dst)
	slots, cache := w.layoutSlots, w.layoutCache
	if len(slots) == 0 {
		slots = w.paintSlots
		cache, _ = w.paintPass.paintCache.(*CachedWidget)
	}
	if len(slots) == 0 {
		var zero T
		return zero, false
	}
	key := slotStateKey{pathOf(slots), owner}
	v, ok := (*w.slotStates(cache, slots[0].parent))[key].(*T)
	// An overlay may be measured outside the root cache, then painted in
	// the root paint pass.
	if !ok && cache != nil {
		v, ok = (*w.slotStates(nil, slots[0].parent))[key].(*T)
	}
	if !ok {
		var zero T
		return zero, false
	}
	return *v, true
}

// Re-enter the actual paint path, including Stable boundaries. A layout
// slot alone does not imply a layout pass (a popup may open one in Paint).
type mirroredSlots struct {
	w        *world
	previous []activeSlot
	cache    *CachedWidget
	occ      int
}

func (w *world) mirrorPaintSlots(env Env, outer *CachedWidget) mirroredSlots {
	g := mirroredSlots{w: w}
	if len(w.layoutSlots) > 0 {
		g.previous, w.layoutSlots = w.layoutSlots, nil
	}
	for i := range w.paintSlots {
		s := &w.paintSlots[i]
		if s.isStable {
			outer, _ := s.outerCache.(*CachedWidget)
			w.enterStableLayoutSlot(s.parent.(*stableID), outer)
		} else {
			EnterLayoutSlotIn(env, s.parent, s.slot)
		}
		w.layoutSlots[i].occ = s.occ
	}
	// A Custom outside a child slot (or inside a cache below Stable)
	// is addressed by its occurrence within the cache. Start where this
	// paint is, even if no normal layout has run for many frames.
	if r := w.custom; r != nil && outer != nil {
		n := len(w.layoutSlots)
		if n == 0 || w.layoutSlots[n-1].isStable {
			g.cache, g.occ = outer, r.layoutOcc[outer]
			// An overlay can paint in the root cache while measuring
			// under a component. Its cursor cannot name a position in
			// that component, which may already have mounted children.
			if outer == w.paintPass.paintCache {
				r.layoutOcc[outer] = r.paintOcc[outer]
			} else {
				r.layoutOcc[outer] = max(g.occ, r.paintOcc[outer])
			}
		}
	}
	return g
}

func (g mirroredSlots) leave() {
	if g.cache != nil {
		if g.occ == 0 {
			delete(g.w.custom.layoutOcc, g.cache)
		} else {
			g.w.custom.layoutOcc[g.cache] = g.occ
		}
	}
	for len(g.w.layoutSlots) > 0 {
		LayoutSlotGuard{g.w}.Leave()
	}
	if g.previous != nil {
		g.w.layoutSlots = g.previous
	}
}

// InLayoutSlot reports whether a parent has established a child slot.
// Containers can skip copying borrowed engine buffers outside a slot.
func InLayoutSlot() bool { return len(activeWorld().layoutSlots) != 0 }

// InLayoutSlotIn reports whether env's world has an active layout slot.
func InLayoutSlotIn(env Env) bool { return len(env.world().layoutSlots) != 0 }

var slotSeed = maphash.MakeSeed()

// LayoutSlotHashIn returns a compact placement stamp, or zero outside a slot.
func LayoutSlotHashIn(env Env) uint32 {
	slots := env.world().layoutSlots
	if len(slots) == 0 {
		return 0
	}
	return slots[len(slots)-1].hash
}
