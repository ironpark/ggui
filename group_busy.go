package ggui

import "github.com/ironpark/ggui/internal/widgetseal"

// InternalBusyGroups copies the groups currently marked busy in the active
// world (focus, pointer press, and active touch drag — at most three) into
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
