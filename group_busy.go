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

// GroupKeyer is implemented by Canvas.Group tokens that carry a logical key
// across container rebuilds. While a mounted row pointer identifies eviction,
// pointer-capture continuity compares GroupKey values for tokens of the same
// concrete type.
type GroupKeyer interface {
	GroupKey() any
}

func sameGroup(a, b any) bool {
	if xutil.Same(a, b) {
		return true
	}
	left, ok := a.(GroupKeyer)
	if !ok || reflect.TypeOf(a) != reflect.TypeOf(b) {
		return false
	}
	return xutil.Same(left.GroupKey(), b.(GroupKeyer).GroupKey())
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

// PressedGroup returns the pressed group token immediately inside the
// current Canvas.Group, or nil if no pointer press is captured under it.
// Virtualized or culling containers use it to look up a culled row in O(1).
func (c *Canvas) PressedGroup() any {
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

// PreservePressedGroup keeps a retained but unpainted group's pointer capture
// alive as clipped while it is scrolled out of view; its handler receives no
// drags until the group paints again.
func (c *Canvas) PreservePressedGroup(group any) {
	if group != nil && xutil.Same(group, c.PressedGroup()) {
		f := c.fs()
		f.recordPress(f.pressRegion.pointer, true)
	}
}
