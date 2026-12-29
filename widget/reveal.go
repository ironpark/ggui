package widget

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

// RevealWidget shows its child while a condition holds and folds it away
// while it does not: its height eases between nothing and the child's, so
// what lies below slides down to make room and back up after. Build one
// with Reveal.
//
// The child is laid out at its own height and clipped to the share of it
// showing. While it folds away it is painted inert, taking no input, and
// once it is gone it is neither laid out nor painted, so it registers no
// hit region, focus or semantics node. Under reduced motion it opens and
// closes at once.
//
// Rebuilt in a keyed builder, or given the same Key, a Reveal carries on
// from where the one it replaces had got: a click that opens it and a
// rebuild that follows it a moment later make one motion, not two.
type RevealWidget struct {
	widgetseal.Impl
	props      property.Owner
	open       ggui.Readable[bool]
	child      ggui.Widget
	duration   time.Duration
	ease       ggui.Easing
	horizontal bool
	fromEnd    bool

	motion   *ggui.Motion // remembered by the Reveal's identity, if it has one
	shown    bool         // open, as the last layout read it
	progress float64      // how far open the last layout left it
	size     ggui.Size    // the child's own, as laid out; zero while it is gone
}

// Reveal shows child while open is true, easing it open and closed over
// 200ms with EaseOut until Duration and Easing say otherwise. open is read
// as the Reveal is laid out, so pass a signal or something reading one.
// The first layout shows it as open is, without easing.
//
//	more := ggui.State(false)
//	widget.Column(
//		widget.Tap(widget.Text("Details"), func() { ggui.RunAction(ggui.ToggleOn(more)) }),
//		widget.Reveal(more, details),
//	)
func Reveal(open ggui.Readable[bool], child ggui.Widget) *RevealWidget {
	mustChild("Reveal", child)
	r := &RevealWidget{open: open, child: child, duration: 200 * time.Millisecond, ease: ggui.EaseOut, motion: new(ggui.Motion)}
	r.remember(reactive.AutoID())
	return r
}

// revealMemo keys a Reveal's motion in ggui.Remember.
type revealMemo struct{ id any }

// Key gives the Reveal an identity of its own, for one whose place among
// what its builder makes changes from one build to the next: rebuilt with
// the same key, it eases on from where the one it replaces had got. Give
// two Reveals of one build different keys. Configure it before mount.
func (r *RevealWidget) Key(k any) *RevealWidget {
	r.remember(k)
	return r
}

// remember takes the motion kept for the identity k across builds, when
// k is one a map can hold.
func (r *RevealWidget) remember(k any) {
	if k == nil || !reactive.ComparableKey(k) {
		return
	}
	r.motion = ggui.Remember(revealMemo{k}, func() *ggui.Motion { return new(ggui.Motion) })
}

// Duration sets how long opening or closing all the way takes.
func (r *RevealWidget) Duration(d time.Duration) *RevealWidget {
	defer property.Watch(&r.props, &r.duration)()
	r.duration = d
	return r
}

// Easing sets the curve; see ggui.EaseLinear, EaseIn, EaseOut, EaseInOut.
func (r *RevealWidget) Easing(e ggui.Easing) *RevealWidget {
	r.ease = e
	return r
}

// Horizontal eases the width instead of the height: a side panel that
// slides out from its edge and pushes what is beside it along.
func (r *RevealWidget) Horizontal() *RevealWidget {
	defer property.Watch(&r.props, &r.horizontal)()
	r.horizontal = true
	return r
}

// FromEnd slides the child's trailing edge into view first (for example a
// left sidebar sliding rightward or a top drawer sliding downward), keeping
// the child's layout size fixed while clipping from its leading edge.
func (r *RevealWidget) FromEnd() *RevealWidget {
	defer property.Watch(&r.props, &r.fromEnd)()
	r.fromEnd = true
	return r
}

// Progress returns how far open the last layout left it, from zero for
// gone to one for all there, for a look that moves with it, such as a
// chevron turning. An overshooting Easing may take it a little past either
// end on the way.
func (r *RevealWidget) Progress() float64 { return r.progress }

// Layout implements ggui.Widget. The child is offered the constraints
// given, less any minimum along the axis it folds on, and is laid out while
// it is open or still on its way closed.
func (r *RevealWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer r.props.Layout().EndLayout()
	r.shown = reactive.Get(r.open)
	r.progress = r.motion.Easing(r.ease).LayoutToggle(env, r.shown, r.duration)
	r.size = ggui.Size{}
	if !r.shown && r.progress <= 0 {
		return c.Constrain(ggui.Size{})
	}
	inner := c
	var size ggui.Size
	if r.horizontal {
		inner.MinW = 0
		r.size = ggui.MeasureWidget(r.child, inner, env)
		size = ggui.Sz(r.size.W*max(r.progress, 0), r.size.H)
	} else {
		inner.MinH = 0
		r.size = ggui.MeasureWidget(r.child, inner, env)
		size = ggui.Sz(r.size.W, r.size.H*max(r.progress, 0))
	}
	return c.Constrain(size)
}

// Paint implements ggui.Widget: the child at its own size, clipped to the
// Reveal's Rect, and inert while it folds away.
func (r *RevealWidget) Paint(dst *ggui.Canvas, rect ggui.Rect) {
	if r.progress <= 0 {
		return
	}
	body := dst.Clip(rect)
	if !r.shown {
		body = body.Inert()
	}
	origin := rect.Origin
	if r.fromEnd {
		if r.horizontal {
			origin.X += min(rect.Size.W, r.size.W) - r.size.W
		} else {
			origin.Y += min(rect.Size.H, r.size.H) - r.size.H
		}
	}
	body.Paint(r.child, ggui.Rct(origin, r.size))
}

// Baseline implements ggui.Baseliner: the child's, once it is all the way
// open.
func (r *RevealWidget) Baseline() (float64, bool) {
	if r.progress < 1 {
		return 0, false
	}
	if b, ok := r.child.(ggui.Baseliner); ok {
		return b.Baseline()
	}
	return 0, false
}
