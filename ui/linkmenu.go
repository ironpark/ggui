package ui

import (
	"cmp"
	"math"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/widget"
)

// ensureLinkMenuSemantics enables the host's semantics tree lazily when
// running in a Window so link nodes are already published before the first
// right-click. Probe always builds semantics on every Frame() and calling
// Probe.Semantics() during build/Paint would recurse into Frame().
func ensureLinkMenuSemantics() {
	if h, ok := ggui.LookupHost(); ok && h != nil {
		if _, isProbe := h.(*ggui.Probe); !isProbe {
			_ = h.Semantics()
		}
	}
}

// WithLinkMenu wraps a RichTextWidget with a context menu that opens only when
// the user right-clicks a link span inside rt, passing the link destination
// (the span's URL/Value, falling back to its semantic Name) to menu.
// Right-clicking plain non-link text suppresses the menu. Returns rt unchanged
// when rt or menu is nil.
func WithLinkMenu(rt *widget.RichTextWidget, menu func(dest string) []MenuEntry) ggui.Widget {
	if rt == nil || menu == nil {
		return rt
	}
	ensureLinkMenuSemantics()
	scope := &linkMenuScope{child: rt}
	return ContextMenuAt(scope, func(localAt ggui.Point) []MenuEntry {
		dest := scope.linkAt(localAt)
		if dest == "" {
			return nil
		}
		return menu(dest)
	})
}

type linkMenuScope struct {
	widgetseal.Impl
	child ggui.Widget
}

func (s *linkMenuScope) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(s.child, cs, env)
}

func (s *linkMenuScope) Paint(dst *ggui.Canvas, rect ggui.Rect) {
	ensureLinkMenuSemantics()
	dst.DescribeNode(rect, s, func(d *ggui.Canvas) {
		d.Paint(s.child, rect)
	})
}

func (s *linkMenuScope) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleGroup}
}

func (s *linkMenuScope) HitID() any { return s }

func (s *linkMenuScope) Baseline() (float64, bool) {
	return ggui.BaselineOf(s.child)
}

func (s *linkMenuScope) linkAt(localAt ggui.Point) string {
	h, ok := ggui.LookupHost()
	if !ok || h == nil {
		return ""
	}
	sem := h.Semantics()
	if sem == nil {
		return ""
	}
	scopeIdx := -1
	var scopeNode ggui.SemNode
	for i, n := range sem.All() {
		if n.ID.ID == s {
			scopeIdx = i
			scopeNode = n
			break
		}
	}
	if scopeIdx < 0 {
		return ""
	}
	winPt := scopeNode.Full.Origin.Add(localAt)
	bestDest := ""
	bestArea := math.Inf(1)
	var walk func(idx int)
	walk = func(idx int) {
		n := sem.Ref(idx)
		dest := cmp.Or(n.Value, n.Name)
		if n.Role == ggui.RoleLink && !n.Offscreen && dest != "" && n.Rect.Contains(winPt) {
			area := n.Rect.Size.W * n.Rect.Size.H
			if area < bestArea {
				bestArea = area
				bestDest = dest
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, c := range scopeNode.Children {
		walk(c)
	}
	return bestDest
}
