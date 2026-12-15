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

// InLayoutSlot reports whether a parent has established a child slot.
// Containers can skip copying borrowed engine buffers outside a slot.
func InLayoutSlot() bool { return len(activeWorld().layoutSlots) != 0 }

// InLayoutSlotIn reports whether env's world has an active layout slot.
func InLayoutSlotIn(env Env) bool { return len(env.world().layoutSlots) != 0 }

var slotSeed = maphash.MakeSeed()

// Mix the enclosing placement as well as the immediate parent and index.
// A shared parent can visit its own slot zero in several different subtrees.
func slotHash(slots []activeSlot, parent any, index int) uint32 {
	h := maphash.Comparable(slotSeed, parent)
	if n := len(slots); n > 0 {
		h ^= uint64(slots[n-1].hash) << 32
	}
	h += uint64(index) * 0x9e3779b97f4a7c15
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	return max(1, uint32(h^h>>32))
}

// LayoutSlotHashIn returns a compact placement stamp, or zero outside a slot.
func LayoutSlotHashIn(env Env) uint32 {
	slots := env.world().layoutSlots
	if len(slots) == 0 {
		return 0
	}
	return slots[len(slots)-1].hash
}
