package bvh

import (
	"errors"
	"fmt"
)

// Validate checks all structural and geometric invariants of the tree.
// It is intended for testing and debugging.
func (t *Tree[T]) Validate() error {
	if t.rootPlus1 == 0 {
		if t.count != 0 {
			return fmt.Errorf("bvh: null root with count=%d", t.count)
		}
		for s, node := range t.slotNode {
			if node != nullNode {
				return fmt.Errorf("bvh: live slot %d -> node %d with null root", s, node)
			}
		}
		return nil
	}
	root := t.rootPlus1 - 1
	if root < 0 || int(root) >= len(t.nodes) {
		return fmt.Errorf("bvh: root %d out of range [0, %d)", root, len(t.nodes))
	}
	if t.nodes[root].parent != nullNode {
		return fmt.Errorf("bvh: root %d has non-null parent %d", root, t.nodes[root].parent)
	}

	visited := make([]bool, len(t.nodes))
	liveLeaves := 0

	var check func(id, expectedParent int32) (int32, Box, error)
	check = func(id, expectedParent int32) (int32, Box, error) {
		if id < 0 || int(id) >= len(t.nodes) {
			return 0, emptySentinel, fmt.Errorf("bvh: node %d out of range", id)
		}
		if visited[id] {
			return 0, emptySentinel, fmt.Errorf("bvh: cycle detected at node %d", id)
		}
		visited[id] = true
		n := &t.nodes[id]
		if n.parent != expectedParent {
			return 0, emptySentinel, fmt.Errorf("bvh: node %d parent=%d, want %d", id, n.parent, expectedParent)
		}
		if n.isLeaf() {
			if n.height != 0 {
				return 0, emptySentinel, fmt.Errorf("bvh: leaf %d has height=%d", id, n.height)
			}
			slot := n.child1
			if slot < 0 || int(slot) >= len(t.slotNode) {
				return 0, emptySentinel, fmt.Errorf("bvh: leaf %d slot=%d out of range", id, slot)
			}
			if t.slotNode[slot] != id {
				return 0, emptySentinel, fmt.Errorf("bvh: slot %d points to %d, want leaf %d", slot, t.slotNode[slot], id)
			}
			tb := t.tight[slot]
			if !tb.IsEmpty() && !n.box.ContainsBox(tb) {
				return 0, emptySentinel, fmt.Errorf("bvh: leaf %d fat box %+v does not contain tight %+v", id, n.box, tb)
			}
			liveLeaves++
			return 0, n.box, nil
		}
		h1, b1, err := check(n.child1, id)
		if err != nil {
			return 0, emptySentinel, err
		}
		h2, b2, err := check(n.child2, id)
		if err != nil {
			return 0, emptySentinel, err
		}
		wantH := 1 + max(h1, h2)
		if n.height != wantH {
			return 0, emptySentinel, fmt.Errorf("bvh: node %d height=%d, want %d", id, n.height, wantH)
		}
		wantBox := unionRaw(b1, b2)
		if n.box != wantBox {
			return 0, emptySentinel, fmt.Errorf("bvh: node %d box=%+v, want %+v", id, n.box, wantBox)
		}
		return wantH, wantBox, nil
	}

	if _, _, err := check(root, nullNode); err != nil {
		return err
	}
	if liveLeaves != t.count {
		return fmt.Errorf("bvh: reachable leaves=%d, want count=%d", liveLeaves, t.count)
	}
	// Verify every unvisited node is on the free list.
	freeSeen := 0
	for cur := t.freeNodePlus1 - 1; cur != nullNode; cur = t.nodes[cur].parent {
		if cur < 0 || int(cur) >= len(t.nodes) {
			return fmt.Errorf("bvh: corrupt free node list index %d", cur)
		}
		if visited[cur] {
			return errors.New("bvh: free list overlaps live tree or contains cycle")
		}
		if t.nodes[cur].height != -1 {
			return fmt.Errorf("bvh: free node %d has height=%d, want -1", cur, t.nodes[cur].height)
		}
		visited[cur] = true
		freeSeen++
	}
	for id, seen := range visited {
		if !seen {
			return fmt.Errorf("bvh: leaked node %d not in tree or free list", id)
		}
	}
	_ = freeSeen
	return nil
}
