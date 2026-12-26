package widget

import (
	"fmt"
	"math"
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

// VirtualListWidget is a dedicated virtualized, keyed list for large
// collections inside a Scroll. It requires either ItemExtent (fixed main-axis
// size) or EstimatedExtent (variable main-axis size) before mount, and bounds
// offscreen mounted rows by a finite LRU limit (DefaultVirtualRetain) unless
// RetainAll is explicitly configured.
//
// Mutually exclusive list features (Transition and StickyHeaders) are
// intentionally absent from VirtualListWidget so invalid combinations are
// compile-time errors.
type VirtualListWidget[T any, K comparable] struct {
	widgetseal.Impl
	list            *EachWidget[T, K]
	warnedUnbounded bool
}

// VirtualList constructs a virtualized, keyed list. It panics immediately if
// src, keyFn, or build is nil. Call ItemExtent or EstimatedExtent before mount
// or layout; mounting without an extent panics.
func VirtualList[T any, K comparable](src ggui.Source[[]T], keyFn func(T) K, build func(b ggui.Build, key K, item ggui.Source[T]) ggui.Widget) *VirtualListWidget[T, K] {
	property.Require(src, "VirtualList")
	if keyFn == nil {
		panic("widget: VirtualList requires non-nil key")
	}
	if build == nil {
		panic("widget: VirtualList requires non-nil build")
	}
	return &VirtualListWidget[T, K]{
		list: EachKeyed(src, keyFn, build),
	}
}

func validateVirtualExtent(method string, size float64) {
	if size <= 0 || math.IsNaN(size) || math.IsInf(size, 0) {
		panic(fmt.Sprintf("widget: VirtualList.%s requires positive finite size, got %v", method, size))
	}
}

// ItemExtent fixes every row's main-axis size to size logical pixels.
// Panics if size <= 0, NaN, or Inf.
func (v *VirtualListWidget[T, K]) ItemExtent(size float64) *VirtualListWidget[T, K] {
	validateVirtualExtent("ItemExtent", size)
	v.list.setItemExtent(size).setEstimatedExtent(0)
	return v
}

// EstimatedExtent virtualizes rows of variable main-axis size using size as
// the initial estimate for unmeasured rows.
// Panics if size <= 0, NaN, or Inf.
func (v *VirtualListWidget[T, K]) EstimatedExtent(size float64) *VirtualListWidget[T, K] {
	validateVirtualExtent("EstimatedExtent", size)
	v.list.setItemExtent(0).setEstimatedExtent(size)
	return v
}

// Retain sets the finite LRU limit of offscreen mounted rows (defaults to
// DefaultVirtualRetain). Negative values clamp to 0. Evicted rows run their
// cleanups and are rebuilt with fresh local state if scrolled back into view.
// Rows holding focus or pointer capture are never evicted.
func (v *VirtualListWidget[T, K]) Retain(n int) *VirtualListWidget[T, K] {
	v.list.setRetain(n)
	return v
}

// RetainAll explicitly opts into unlimited offscreen row retention, disabling
// LRU eviction.
func (v *VirtualListWidget[T, K]) RetainAll() *VirtualListWidget[T, K] {
	v.list.setRetainAll()
	return v
}

// Horizontal lays rows out horizontally along the x axis instead of vertically.
func (v *VirtualListWidget[T, K]) Horizontal() *VirtualListWidget[T, K] {
	v.list.Horizontal()
	return v
}

// Gap sets the space between consecutive rows in logical pixels.
func (v *VirtualListWidget[T, K]) Gap(px float64) *VirtualListWidget[T, K] {
	v.list.Gap(px)
	return v
}

// Space sets the gap to u times the environment spacing unit, resolved at layout.
func (v *VirtualListWidget[T, K]) Space(u float64) *VirtualListWidget[T, K] {
	v.list.Space(u)
	return v
}

// Align places rows across the list's cross axis.
func (v *VirtualListWidget[T, K]) Align(a CrossAlign) *VirtualListWidget[T, K] {
	v.list.Align(a)
	return v
}

// Stretch makes every row fill the list's cross axis: Align(AlignStretch).
func (v *VirtualListWidget[T, K]) Stretch() *VirtualListWidget[T, K] {
	v.list.Stretch()
	return v
}

// ItemEqual supplies a custom equality check so unchanged rows are not
// notified when the list updates.
func (v *VirtualListWidget[T, K]) ItemEqual(eq func(a, b T) bool) *VirtualListWidget[T, K] {
	v.list.ItemEqual(eq)
	return v
}

// Else mounts an empty-list branch when the list has no items.
func (v *VirtualListWidget[T, K]) Else(build func() ggui.Widget) *VirtualListWidget[T, K] {
	v.list.Else(build)
	return v
}

// Unlisted omits the default list/list-item semantics nodes when rows supply
// their own container semantics (such as a table or tree).
func (v *VirtualListWidget[T, K]) Unlisted() *VirtualListWidget[T, K] {
	v.list.Unlisted()
	return v
}

// Len returns the number of unique items currently in the list.
func (v *VirtualListWidget[T, K]) Len() int { return v.list.Len() }

// Baseline implements ggui.Baseliner.
func (v *VirtualListWidget[T, K]) Baseline() (float64, bool) { return v.list.Baseline() }

// ScrollToKey scrolls the enclosing Scroll so the row with key k moves to the
// start of the viewport. Returns false if k is not in the list or the list has
// not been laid out inside a matching-axis Scroll.
func (v *VirtualListWidget[T, K]) ScrollToKey(k K) bool {
	p := v.list.pin.port
	if p == nil {
		return false
	}
	i := slices.Index(v.list.keys, k)
	if i < 0 {
		return false
	}
	if p.phys.ctrl != nil {
		p.phys.ctrl.scrollToKeyFor(v.list, k)
		return true
	}
	if v.list.extent > 0 {
		if c := p.keyCtrl(); c != nil {
			c.clearKey()
		}
		pitch := v.list.extent + v.list.gapFor(v.list.env)
		p.animateTo(v.list.lead+float64(i)*pitch, true)
		return true
	}
	if v.list.estimated() {
		if _, ok := v.list.est.Start(i); !ok {
			return false
		}
		p.ensureKeyCtrl().scrollToKeyFor(v.list, k)
		return true
	}
	return false
}

// Layout implements ggui.Widget. Panics immediately if neither ItemExtent nor
// EstimatedExtent was configured before mount.
func (v *VirtualListWidget[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if !v.list.virtual() {
		panic("widget: VirtualList requires ItemExtent or EstimatedExtent before mount")
	}
	size := v.list.Layout(c, env)
	if len(v.list.items) > 0 && !v.warnedUnbounded {
		vp, hasViewport := viewportAlong(env, v.list.horizontal)
		if !hasViewport || math.IsInf(vp.Extent, 1) || math.IsNaN(vp.Extent) {
			v.warnedUnbounded = true
			axis := "vertical"
			if v.list.horizontal {
				axis = "horizontal"
			}
			ggui.ReportDiagnostic(ggui.Diagnostic{
				Kind:    "virtual-list-unbounded",
				Message: fmt.Sprintf("widget: %s VirtualList laid out outside a bounded same-axis Scroll; all %d rows will be mounted", axis, len(v.list.items)),
				Origin:  v.list.origin,
			})
		}
	}
	return size
}

// Paint implements ggui.Widget.
func (v *VirtualListWidget[T, K]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(v.list, r)
}
