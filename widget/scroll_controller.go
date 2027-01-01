package widget

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/xutil"
)

// attach applies what the controller asked for before the first layout.
func (p *scrollPhysics) attach(s *ScrollWidget) {
	c := p.ctrl
	if c == nil {
		return
	}
	c.scroll = s
	if r := c.pending; r != nil {
		c.pending = nil
		s.animateTo(r.offset, r.animate)
		// A rebuilt scroll adopts the one it replaces only at paint, which
		// would overwrite what this did; Adopt applies it again.
		p.applied = r
	}
}

// reapply redoes, after Adopt, a request attach applied before it.
func (p *scrollPhysics) reapply(s *ScrollWidget) {
	if r := p.applied; r != nil {
		p.applied = nil
		s.animateTo(r.offset, r.animate)
	}
}

// ScrollController moves a Scroll from code, eased the way the theme's
// motion is or at once, and scrolls a keyed row into view. The zero value
// is ready; attach it with Scroll.Controller and call it from handlers,
// effects or posted work. A request made before the scroll is first laid
// out is kept until it is.
//
//	var sc widget.ScrollController
//	widget.Scroll(list).Controller(&sc)
//	// in a handler:
//	sc.ScrollTo(0)
//	sc.ScrollToKey(todo.ID)
//
// BindOffset still reports and sets the offset; the controller adds the
// animation and the lookup by key.
type ScrollController struct {
	scroll   *ScrollWidget
	pending  *scrollRequest
	target   any // optional list owner when initiated by VirtualListWidget.ScrollToKey
	key      any
	keyed    bool   // key is waiting for a list to place it
	animate  bool   // whether the key's scroll is animated
	tries    int    // convergence attempts taken so far for key
	placeSeq uint64 // invalidated on any new request or cancellation
}

func (c *ScrollController) clearKey() {
	c.keyed, c.key, c.target, c.tries = false, nil, nil, 0
	c.placeSeq++
}

type scrollRequest struct {
	offset  float64
	animate bool
}

// Controller attaches c, which then drives this scroll and every scroll
// rebuilt in its place. Configure it before mount.
func (s *ScrollWidget) Controller(c *ScrollController) *ScrollWidget {
	s.phys.ctrl = c
	if c != nil {
		c.scroll = s
		s.phys.autoCtrl = nil
	}
	return s
}

func (s *ScrollWidget) keyCtrl() *ScrollController {
	if s.phys.ctrl != nil {
		return s.phys.ctrl
	}
	return s.phys.autoCtrl
}

func (s *ScrollWidget) ensureKeyCtrl() *ScrollController {
	if s.phys.ctrl != nil {
		return s.phys.ctrl
	}
	if s.phys.autoCtrl == nil {
		s.phys.autoCtrl = &ScrollController{scroll: s}
	}
	s.phys.autoCtrl.scroll = s
	return s.phys.autoCtrl
}

// Offset returns the scroll's offset, or zero while it is not attached.
func (c *ScrollController) Offset() float64 {
	if c.scroll == nil {
		return 0
	}
	return c.scroll.position()
}

// MaxOffset returns the largest offset the content allows, as of the last
// layout, or zero before one.
func (c *ScrollController) MaxOffset() float64 {
	if c.scroll == nil || !c.scroll.laidOut {
		return 0
	}
	return c.scroll.maxOffset()
}

// Animating reports whether a scroll the controller started is under way.
func (c *ScrollController) Animating() bool { return c.scroll != nil && c.scroll.phys.animating }

// JumpTo moves the window to offset v at once, clamped to the content.
func (c *ScrollController) JumpTo(v float64) { c.request(v, false) }

// ScrollTo eases the window to offset v, clamped to the content: 0 is the
// start and math.Inf(1) the end. Wheel or touch input takes over from it.
// Under reduced motion it jumps.
func (c *ScrollController) ScrollTo(v float64) { c.request(v, true) }

// ScrollBy eases the window by d from where the scroll is heading, so
// repeated calls add up.
func (c *ScrollController) ScrollBy(d float64) {
	if s := c.scroll; s != nil {
		s.phys.syncExternalBound(s)
	}
	base := c.Offset()
	if r := c.pending; r != nil {
		base = r.offset
	} else if c.scroll != nil && c.scroll.phys.animating {
		base = c.scroll.phys.anim.Target()
	}
	c.request(base+d, true)
}

// ScrollToKey eases the window until the row of an EachKeyed list keyed k
// sits at its start, or as near as the content allows. The list inside the
// scroll places the row when it is next painted, so a row a virtualized
// list has not built yet is found too. k must have the list's key type.
func (c *ScrollController) ScrollToKey(k any) {
	c.scrollToKeyFor(nil, k)
}

func (c *ScrollController) scrollToKeyFor(target, k any) {
	if s := c.scroll; s != nil {
		s.phys.syncExternalBound(s)
	}
	c.target, c.key, c.keyed, c.animate, c.tries = target, k, true, true, 0
	c.placeSeq++
	c.pending = nil
	// The frame the list places the key in changes nothing but the
	// window, which it starts moving.
	if s := c.scroll; s != nil {
		s.contain(s.phys.painted, func() {
			s.relayout()
			reactive.RequestLayout()
		})
		return
	}
	reactive.RequestLayout()
}

// JumpToKey is ScrollToKey without the animation.
func (c *ScrollController) JumpToKey(k any) {
	c.ScrollToKey(k)
	c.animate = false
}

func (c *ScrollController) request(v float64, animate bool) {
	c.clearKey()
	if c.scroll == nil || !c.scroll.phys.painted {
		if s := c.scroll; s != nil {
			s.phys.syncExternalBound(s)
		}
		c.pending = &scrollRequest{offset: v, animate: animate}
		reactive.RequestLayout()
		return
	}
	c.pending = nil
	c.scroll.animateTo(v, animate)
}

const maxKeyScrollTries = 8

// placeKey is how a list inside s answers a ScrollToKey: match reports
// whether the waiting key is one of its rows, where that row starts in
// window coordinates along the axis, and whether that position is final
// rather than computed from unmeasured estimates.
func (s *ScrollWidget) placeKey(dst *ggui.Canvas, match func(k any) (at float64, exact bool, ok bool)) {
	if (dst != nil && !dst.TakesInput()) || !s.keyPending() {
		return
	}
	c := s.keyCtrl()
	at, exact, ok := match(c.key)
	if !ok {
		return
	}
	start := xutil.Pick(s.horizontal, s.rect.Origin.X, s.rect.Origin.Y)
	// at is where the row is drawn now; the content moved by the visible
	// offset to put it there.
	target := s.visualOffset() + at - start
	if s.laidOut {
		target = xutil.Clamp(target, 0, s.maxOffset())
	}
	var animate, more bool
	if exact {
		first := c.tries == 0
		animate = first && c.animate
		c.clearKey()
		if !first && target == s.position() {
			return
		}
	} else {
		if s.phys.animating && !s.phys.stepping {
			return
		}
		c.tries++
		if c.tries >= maxKeyScrollTries {
			c.clearKey()
		} else {
			animate = c.tries == 1 && c.animate
			more = true
		}
	}
	startedAt := ggui.FrameTime()
	seq := c.placeSeq
	apply := func() {
		cur := c.scroll
		if cur == nil || c.placeSeq != seq || cur.phys.syncExternalBound(cur) {
			return
		}
		cur.animateToAt(target, animate, startedAt)
		if more {
			cur.contain(cur.phys.painted, func() {
				cur.relayout()
				reactive.RequestLayout()
			})
		}
	}
	// Defer the offset mutation past the current paint pass so the scrollbar
	// painted later in this frame and Probe.Strict reference passes see a
	// consistent offset, while standalone paints without a host still apply.
	if host, ok := ggui.LookupHost(); ok {
		host.Post(apply)
		return
	}
	apply()
}

// keyPending reports whether a ScrollToKey on s waits for a list to place
// its key, which a list checks before it builds the match.
func (s *ScrollWidget) keyPending() bool {
	c := s.keyCtrl()
	return c != nil && c.keyed && c.scroll == s
}

func (s *ScrollWidget) keyPendingFor(owner any) bool {
	c := s.keyCtrl()
	return c != nil && c.keyed && c.scroll == s && (c.target == nil || c.target == owner)
}
