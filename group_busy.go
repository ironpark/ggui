package ggui

import (
	"reflect"

	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
)

// InternalBusyGroups copies the groups currently marked busy in the active
// world (focus, pressed row and its ancestors, and active touch drag) into
// out and returns the count written. If more than len(out) groups are busy,
// overflow holds the remaining entries.
//
// Sealed to internal packages (such as widget) so virtualized containers can
// inspect busy groups in O(1) without scanning all offscreen entries.
func InternalBusyGroups(out *[4]any, _ widgetseal.Token) (n int, overflow []any) {
	busy := activeWorld().busy
	if len(busy) == 0 {
		return 0, nil
	}
	for g, ok := range busy {
		if !ok {
			continue
		}
		if n < len(out) {
			out[n] = g
			n++
		} else {
			overflow = append(overflow, g)
		}
	}
	return n, overflow
}

// Nested groups share a link for the duration of a paint. Keeping links
// in the paint's rotating buffers leaves Canvas and hitRegion unchanged.
type groupLink struct {
	group, parent any
}

func groupValue(g any) any {
	if link, ok := g.(*groupLink); ok {
		return link.group
	}
	return g
}

// A mounted row's pointer identifies it for eviction. A rebuilt container
// creates fresh mounts, so compare the logical row keys for capture only.
type keyedGroup interface {
	InternalGroupKey(widgetseal.Token) any
}

func sameGroup(a, b any) bool {
	if xutil.Same(a, b) {
		return true
	}
	left, ok := a.(keyedGroup)
	if !ok || reflect.TypeOf(a) != reflect.TypeOf(b) {
		return false
	}
	tok := widgetseal.Token{}
	return xutil.Same(left.InternalGroupKey(tok), b.(keyedGroup).InternalGroupKey(tok))
}

// Equal inner keys in two different outer rows are distinct placements.
func (v *inputView) samePressGroups(group any) bool {
	if !sameGroup(v.pressRegion.group, groupValue(group)) {
		return false
	}
	for _, parent := range v.pressParents {
		link, ok := group.(*groupLink)
		if !ok || !sameGroup(parent, groupValue(link.parent)) {
			return false
		}
		group = link.parent
	}
	_, nested := group.(*groupLink)
	return !nested
}

// A culled row outlives the frame that painted it. Save its ancestry
// before unlinking the pressed region from that frame.
func (in *inputState) rememberPressParents(r *hitRegion) {
	clear(in.pressParents)
	in.pressParents = in.pressParents[:0]
	if r == nil {
		return
	}
	for link, ok := r.group.(*groupLink); ok; link, ok = link.parent.(*groupLink) {
		in.pressParents = append(in.pressParents, groupValue(link.parent))
	}
}

// InternalPressedGroup returns the pressed row immediately inside the
// current group. A container can look it up in its own retained rows.
func (c *Canvas) InternalPressedGroup(_ widgetseal.Token) any {
	if !c.TakesInput() || c.fs().pressRegion == nil {
		return nil
	}
	f := c.fs()
	child := f.pressRegion.group
	for _, parent := range f.pressParents {
		if xutil.Same(c.Grouped(), parent) {
			return child
		}
		child = parent
	}
	if c.group == nil {
		return child
	}
	return nil
}

// InternalPreservePressedGroup treats a retained but unpainted row as
// clipped. Its captured handler receives no drags until it returns.
func (c *Canvas) InternalPreservePressedGroup(tok widgetseal.Token, group any) {
	if group != nil && xutil.Same(group, c.InternalPressedGroup(tok)) {
		f := c.fs()
		f.recordPress(f.pressRegion.pointer, true)
	}
}
