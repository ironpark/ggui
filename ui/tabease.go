package ui

import (
	"slices"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
)

const defaultTabEaseDuration = 180 * time.Millisecond

// TabEase eases tabs smoothly in and out of a tab bar: a tab opened, moved in,
// or unfolded grows from zero to its width, and one closed, moved out, or
// folded away shrinks to zero while painting its last appearance inertly.
// Keep one TabEase per tab bar across rebuilds.
type TabEase struct {
	duration time.Duration
	tabs     map[string]*easedTab
	order    []string
	built    bool
}

type easedTab struct {
	share   ggui.Motion
	face    ggui.Widget
	group   string
	leaving bool
}

// TabSlot is one slot in a tab bar planned by TabEase.Plan: a visible tab, a
// hidden/folded tab, or a removed tab still shrinking out.
type TabSlot struct {
	ID     string
	Hidden bool
	Gone   bool
}

// NewTabEase creates a TabEase with the default 180ms transition duration.
func NewTabEase() *TabEase {
	return &TabEase{
		duration: defaultTabEaseDuration,
		tabs:     make(map[string]*easedTab),
	}
}

// Duration configures the grow/shrink transition duration.
func (e *TabEase) Duration(d time.Duration) *TabEase {
	if d >= 0 {
		e.duration = d
	}
	return e
}

func (e *TabEase) dur() time.Duration {
	if e.duration > 0 {
		return e.duration
	}
	return defaultTabEaseDuration
}

func (e *TabEase) ensureMap() {
	if e.tabs == nil {
		e.tabs = make(map[string]*easedTab)
	}
}

// Replace hands off old's slot and width share directly to next so an in-place
// tab replacement stays at full width instead of shrinking out while the
// replacement grows from zero.
func (e *TabEase) Replace(old, next string) {
	if e == nil || old == "" || next == "" || old == next {
		return
	}
	e.ensureMap()
	t := e.tabs[old]
	if t == nil {
		return
	}
	now := ggui.FrameTime()
	share, _ := t.share.At(now)
	if existing := e.tabs[next]; existing != nil {
		if cur, _ := existing.share.At(now); cur > share {
			share = cur
		}
		existing.leaving = false
		existing.share.Easing(ggui.EaseInOut).MoveTo(share, now, 0)
	} else {
		cloned := &easedTab{
			face:  t.face,
			group: t.group,
		}
		cloned.share.Easing(ggui.EaseInOut).MoveTo(share, now, 0)
		e.tabs[next] = cloned
	}
	delete(e.tabs, old)
	out := make([]string, 0, len(e.order))
	replaced := false
	for _, id := range e.order {
		if id == next {
			continue
		}
		if id == old {
			out = append(out, next)
			replaced = true
			continue
		}
		out = append(out, id)
	}
	if !replaced {
		out = append(out, next)
	}
	e.order = out
}

// Plan computes the ordered tab slots for tabs, omitting lifted tabs
// immediately, folding hidden tabs to zero width, and interleaving recently
// removed tabs while they shrink away. When grouped is true, a removed tab
// only stays while adjacent to another remaining tab with the same group key.
func (e *TabEase) Plan(tabs []string, hidden, lifted map[string]bool, groups map[string]string, grouped bool) []TabSlot {
	e.ensureMap()
	now := ggui.FrameTime()
	in := make(map[string]bool, len(tabs))
	slots := make([]TabSlot, 0, len(tabs))
	for _, id := range tabs {
		in[id] = true
		t := e.tabs[id]
		if t == nil {
			t = &easedTab{}
			t.share.Easing(ggui.EaseInOut).MoveTo(pick(!e.built && !hidden[id], 1.0, 0.0), now, 0)
			e.tabs[id] = t
		}
		if lifted[id] {
			t.leaving, t.group = false, groups[id]
			t.share.Easing(ggui.EaseInOut).MoveTo(1.0, now, 0)
			continue
		}
		t.leaving, t.group = hidden[id], groups[id]
		slots = append(slots, TabSlot{ID: id, Hidden: hidden[id]})
	}
	for i, id := range e.order {
		t := e.tabs[id]
		if in[id] || lifted[id] || t == nil {
			continue
		}
		if v, moving := t.share.At(now); t.face == nil || v <= 0 && !moving {
			delete(e.tabs, id)
			continue
		}
		t.leaving = true
		at := 0
		for k := i - 1; k >= 0; k-- {
			if j := slices.IndexFunc(slots, func(s TabSlot) bool { return s.ID == e.order[k] }); j >= 0 {
				at = j + 1
				break
			}
		}
		slots = slices.Insert(slots, at, TabSlot{ID: id, Hidden: true, Gone: true})
	}
	if grouped {
		var gone []string
		for i, s := range slots {
			if !s.Gone {
				continue
			}
			key := e.tabs[s.ID].group
			beside := func(step int) bool {
				for j := i + step; j >= 0 && j < len(slots); j += step {
					if !slots[j].Gone {
						return groups[slots[j].ID] == key
					}
				}
				return false
			}
			if !beside(-1) && !beside(1) {
				gone = append(gone, s.ID)
			}
		}
		slots = slices.DeleteFunc(slots, func(s TabSlot) bool { return slices.Contains(gone, s.ID) })
		for _, id := range gone {
			delete(e.tabs, id)
		}
	}
	e.order = e.order[:0]
	kept := make(map[string]bool, len(slots))
	for _, s := range slots {
		e.order = append(e.order, s.ID)
		kept[s.ID] = true
	}
	for id := range e.tabs {
		if !kept[id] && !in[id] {
			delete(e.tabs, id)
		}
	}
	e.built = true
	return slots
}

// Group returns the last recorded group key for id (including tabs shrinking out).
func (e *TabEase) Group(id string) string {
	if e == nil || e.tabs == nil {
		return ""
	}
	if t := e.tabs[id]; t != nil {
		return t.group
	}
	return ""
}

// Cell wraps a tab's widget in an eased width cell. Pass wrapped == nil for a
// hidden or removed tab to paint its last saved face inertly as it shrinks.
func (e *TabEase) Cell(id string, face, wrapped ggui.Widget) ggui.Widget {
	t := e.tabs[id]
	if t == nil {
		if wrapped != nil {
			return wrapped
		}
		return ggui.Empty()
	}
	if wrapped == nil {
		if t.face == nil {
			return ggui.Empty()
		}
		return &easedTabCell{t: t, child: t.face, dur: e.dur()}
	}
	t.face = face
	return &easedTabCell{t: t, child: wrapped, dur: e.dur()}
}

// Built reports whether Plan has been called at least once.
func (e *TabEase) Built() bool { return e != nil && e.built }

// Settled reports whether id has finished growing to full width.
func (e *TabEase) Settled(id string) bool {
	if e == nil || e.tabs == nil {
		return true
	}
	t := e.tabs[id]
	if t == nil {
		return true
	}
	v, moving := t.share.At(ggui.FrameTime())
	return v >= 1 && !moving
}

type easedTabCell struct {
	widgetseal.Impl
	t     *easedTab
	child ggui.Widget
	dur   time.Duration
	size  ggui.Size
	share float64
}

func (c *easedTabCell) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	c.size = ggui.MeasureWidget(c.child, cs.Loosen(), env)
	c.share = c.t.share.LayoutTo(env, pick(c.t.leaving, 0.0, 1.0), c.dur)
	return ggui.Sz(c.size.W*c.share, c.size.H)
}

func (c *easedTabCell) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if c.t.leaving {
		if c.share <= 0 {
			return
		}
		dst = dst.Inert()
	}
	at := ggui.Rct(r.Origin, c.size)
	if c.share >= 1 {
		dst.Paint(c.child, at)
		return
	}
	dst.Clip(r).Layer(ggui.LayerOptions{Fade: 1 - c.share}, func(dst *ggui.Canvas) { dst.Paint(c.child, at) })
}
