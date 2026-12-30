package inspect

import (
	"testing"

	"github.com/ironpark/ggui/layout"
)

func TestFrameInvalidateRebuildsBVHOnInPlaceMutation(t *testing.T) {
	t.Parallel()
	nodes := make([]Node, frameDeepestBVHThreshold+4)
	for i := range nodes {
		nodes[i] = Node{
			Name: "Box",
			Rect: layout.Rct(layout.Pt(float64(i)*10, 0), layout.Sz(10, 10)),
		}
	}
	f := &Frame{Nodes: nodes}

	if got := f.Deepest(layout.Pt(5, 5)); got != 0 {
		t.Fatalf("initial Deepest(5,5) = %d, want 0", got)
	}

	// Mutate node 0's geometry in place without changing len(nodes) or &nodes[0].
	f.Nodes[0].Rect = layout.Rct(layout.Pt(500, 500), layout.Sz(10, 10))
	f.Invalidate()

	if got := f.Deepest(layout.Pt(5, 5)); got != -1 {
		t.Fatalf("after Invalidate Deepest(5,5) = %d, want -1", got)
	}
	if got := f.Deepest(layout.Pt(505, 505)); got != 0 {
		t.Fatalf("after Invalidate Deepest(505,505) = %d, want 0", got)
	}
}
