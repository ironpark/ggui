package widget

import (
	"image/color"
	"slices"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
)

// TransitionWidget animates its child in when it first appears: it fades,
// slides or scales from a starting state to its place over Duration. Build
// one with Transition, and use Presence to animate a child out as well.
//
// Whether the child is new is judged against the previous frame by the
// identity a keyed component gives the transition, else by its Rect, so a
// Builder that rebuilds every frame does not restart the animation; a
// widget that appears at a new place plays it.
type TransitionWidget struct {
	widgetseal.Impl
	props    property.Owner
	child    ggui.Widget
	fade     bool
	dx, dy   float64
	from     float64    // starting scale, 0 for none
	origin   ggui.Point // where the scale is anchored, as fractions of the child
	travel   ggui.Point // how far a scaled entrance also comes from, in pixels
	duration time.Duration
	ease     ggui.Easing
	id       any // from the keyed component it was constructed in

	// Presence drives progress from outside.
	driven   bool
	progress float64
	leaving  bool
	motion   ggui.Motion // what drives it, with Follow
	reduced  bool        // the Env asked for no animation

	// Declarative Svelte-style transitions (In / Out / InOut).
	inSpec       ggui.Transition
	outSpec      ggui.Transition
	hasInSpec    bool
	hasOutSpec   bool
	sameInOut    bool
	createdOwner *reactive.Computation
	outro        *ggui.OutroParticipant
}

// transitionStart is the start time, retained on the Canvas.
type transitionStart struct{ at time.Time }

// Transition wraps child in an enter animation: a fade over 200ms until
// Fade, Slide, Scale, In, Out, or InOut say otherwise.
func Transition(child ggui.Widget) *TransitionWidget {
	mustChild("Transition", child)
	return &TransitionWidget{
		child:        child,
		origin:       ggui.Pt(.5, .5),
		duration:     200 * time.Millisecond,
		ease:         ggui.EaseOut,
		id:           reactive.AutoID(),
		createdOwner: reactive.CurrentOwner(),
	}
}

// In configures an explicit enter ggui.Transition (such as transition.Fly or
// transition.Scale). Passing a zero Transition disables the enter animation.
func (t *TransitionWidget) In(tr ggui.Transition) *TransitionWidget {
	t.inSpec = tr
	t.hasInSpec = true
	t.sameInOut = false
	t.props.Changed()
	return t
}

// Out configures an explicit exit ggui.Transition that participates in the
// nearest enclosing outro host (such as an Overlay). Setting Out alone without
// In or Fade/Slide/Scale does not play an implicit fade entrance.
func (t *TransitionWidget) Out(tr ggui.Transition) *TransitionWidget {
	t.outSpec = tr
	t.hasOutSpec = true
	t.sameInOut = false
	if tr.IsZero() && t.outro != nil {
		t.outro.Unregister(widgetseal.Token{})
	}
	t.props.Changed()
	return t
}

// InOut configures the same ggui.Transition symmetrically for both enter and
// exit, like Svelte's transition: directive.
func (t *TransitionWidget) InOut(tr ggui.Transition) *TransitionWidget {
	t.inSpec = tr
	t.outSpec = tr
	t.hasInSpec = true
	t.hasOutSpec = true
	t.sameInOut = true
	if tr.IsZero() && t.outro != nil {
		t.outro.Unregister(widgetseal.Token{})
	}
	t.props.Changed()
	return t
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Transition.
func (t *TransitionWidget) ProxyChild() ggui.Widget {
	if t == nil {
		return nil
	}
	return t.child
}

// PopIn is the entrance every floating panel shares: a fade with a slight
// scale up, driven through Progress by a Motion. The easing is linear
// because Motion.Value already eases; a curve here would apply twice.
func PopIn(child ggui.Widget) *TransitionWidget {
	mustChild("PopIn", child)
	return Transition(child).Fade().Scale(.95).Easing(ggui.EaseLinear)
}

// Fade animates opacity from transparent.
func (t *TransitionWidget) Fade() *TransitionWidget {
	defer property.Watch(&t.props, &t.fade)()
	t.fade = true
	return t
}

// Slide animates position from dx, dy away from the child's place.
func (t *TransitionWidget) Slide(dx, dy float64) *TransitionWidget {
	defer property.Watch(&t.props, &t.dx)()
	defer property.Watch(&t.props, &t.dy)()
	t.dx, t.dy = dx, dy
	return t
}

// Scale animates size from the given factor around the child's center, or
// around the point ScaleOrigin names.
func (t *TransitionWidget) Scale(from float64) *TransitionWidget {
	defer property.Watch(&t.props, &t.from)()
	t.from = from
	return t
}

// ScaleOrigin sets the point a Scale grows from, as fractions of the child's
// width and height: 0, 0 is its top-left corner, 1, 1 its bottom-right, and
// .5, .5, the default, its center. It is CSS's transform-origin: a panel
// that opens below a button scales from its top edge with ScaleOrigin(.5, 0).
func (t *TransitionWidget) ScaleOrigin(x, y float64) *TransitionWidget {
	defer property.Watch(&t.props, &t.origin)()
	t.origin = ggui.Pt(x, y)
	return t
}

// popTravel is how far a floating panel travels from its anchor as it
// enters.
const popTravel = 8

// PopFrom makes a scaled entrance, PopIn's, come from the anchor of a
// floating panel that sits on side of it: the scale is anchored on the
// panel's edge facing the anchor, along of the way down or across that edge
// (0 its start, .5 its middle, 1 its end), and the panel travels eight
// pixels away from the anchor as it grows. side is one of PopupBottom,
// PopupTop, PopupLeft and PopupRight.
//
// The travel is drawn, not laid out: the panel's hit regions and its Rect
// are where it lands from the first frame, so a press during the entrance
// goes where it will be. Nothing here needs another layout either, so a
// panel that learns its side while it paints may call this then.
func (t *TransitionWidget) PopFrom(side PopupSide, along float64) *TransitionWidget {
	t.GrowFrom(side, along)
	switch side {
	case PopupTop:
		t.travel = ggui.Pt(0, popTravel)
	case PopupLeft:
		t.travel = ggui.Pt(popTravel, 0)
	case PopupRight:
		t.travel = ggui.Pt(-popTravel, 0)
	default:
		t.travel = ggui.Pt(0, -popTravel)
	}
	return t
}

// GrowFrom is PopFrom without the travel: the panel grows from its edge
// facing the anchor, where it stands.
func (t *TransitionWidget) GrowFrom(side PopupSide, along float64) *TransitionWidget {
	t.travel = ggui.Point{}
	switch side {
	case PopupTop:
		t.origin = ggui.Pt(along, 1)
	case PopupLeft:
		t.origin = ggui.Pt(1, along)
	case PopupRight:
		t.origin = ggui.Pt(0, along)
	default:
		t.origin = ggui.Pt(along, 0)
	}
	return t
}

// Duration sets how long the animation takes.
func (t *TransitionWidget) Duration(d time.Duration) *TransitionWidget {
	defer property.Watch(&t.props, &t.duration)()
	t.duration = d
	return t
}

// Easing sets the curve; see EaseLinear, EaseIn, EaseOut, EaseInOut.
func (t *TransitionWidget) Easing(e ggui.Easing) *TransitionWidget {
	if e == nil {
		e = ggui.EaseLinear
	}
	defer property.Watch(&t.props, &t.ease)()
	t.ease = e
	return t
}

// effects reports whether any visual is set; a bare Transition fades.
func (t *TransitionWidget) effects() (fade bool, slide bool, scale bool) {
	fade = t.fade || (!t.fade && t.dx == 0 && t.dy == 0 && t.from == 0)
	return fade, t.dx != 0 || t.dy != 0, t.from != 0 && t.from != 1
}

// enterDuration returns how long an entrance takes for Presence/Switcher/Each.
func (t *TransitionWidget) enterDuration() time.Duration {
	if t.hasInSpec {
		return t.inSpec.TotalDuration()
	}
	if t.hasOutSpec && !t.fade && t.dx == 0 && t.dy == 0 && t.from == 0 {
		return 0
	}
	return t.duration
}

// exitDuration returns how long an exit takes for Presence/Switcher/Each.
func (t *TransitionWidget) exitDuration() time.Duration {
	if t.hasOutSpec {
		return t.outSpec.TotalDuration()
	}
	if t.hasInSpec {
		return t.inSpec.TotalDuration()
	}
	return t.duration
}

// damageRect returns the conservative visual reach of t around r for partial
// paint damage tracking (used by Presence).
func (t *TransitionWidget) damageRect(r ggui.Rect) ggui.Rect {
	out := r
	if t.hasInSpec && !t.inSpec.IsZero() {
		out = out.Union(t.inSpec.PaintBounds(r))
	}
	if t.hasOutSpec && !t.outSpec.IsZero() {
		out = out.Union(t.outSpec.PaintBounds(r))
	}
	if t.dx != 0 || t.dy != 0 {
		out = out.Union(ggui.Rct(r.Origin.Add(ggui.Pt(t.dx, t.dy)), r.Size))
	}
	return out
}

func sampleDrivenSpec(spec ggui.Transition, progress float64, leaving bool, size ggui.Size) ggui.TransitionFrame {
	rawT := xutil.Clamp(progress, 0, 1)
	if delay := spec.Delay; delay > 0 && spec.Duration > 0 {
		total := float64(delay + spec.Duration)
		if leaving {
			elapsed := (1 - rawT) * total
			if elapsed <= float64(delay) {
				rawT = 1
			} else {
				rawT = xutil.Clamp(1-(elapsed-float64(delay))/float64(spec.Duration), 0, 1)
			}
		} else {
			elapsed := rawT * total
			if elapsed <= float64(delay) {
				rawT = 0
			} else {
				rawT = xutil.Clamp((elapsed-float64(delay))/float64(spec.Duration), 0, 1)
			}
		}
	}
	return spec.Sample(rawT, size)
}

// drive sets progress from outside: 0 is fully out, 1 in place; leaving
// makes the child inert.
func (t *TransitionWidget) drive(progress float64, leaving bool) {
	t.driven, t.progress, t.leaving, t.motion = true, progress, leaving, ggui.Motion{}
}

// Progress drives the effect explicitly: zero is hidden, one is fully visible.
// A leaving effect paints without accepting input. Call on each frame when
// using a Motion to coordinate a panel and its backdrop.
func (t *TransitionWidget) Progress(value float64, leaving bool) *TransitionWidget {
	t.drive(xutil.Clamp(value, 0, 1), leaving)
	return t
}

// Follow is Progress driven by m's position, for an effect painted in an
// Overlay: it asks for the frames m moves through from where it is painted
// itself. The widget that steps m asks too, but once a Scroll has taken that
// one out of view its clock is hidden and what moves there is nothing to
// paint, and the overlay it left on screen would stop halfway.
func (t *TransitionWidget) Follow(m ggui.Motion, leaving bool) *TransitionWidget {
	at, _ := m.At(ggui.FrameTime())
	t.Progress(at, leaving)
	t.motion = m
	return t
}

// Baseline implements Baseliner: the child's, where it lands.
func (t *TransitionWidget) Baseline() (float64, bool) { return ggui.BaselineOf(t.child) }

// Layout implements Widget.
func (t *TransitionWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer t.props.Layout().EndLayout()
	t.reduced = env.ReducedMotion()
	if t.hasOutSpec && !t.outSpec.IsZero() {
		if t.outro == nil {
			t.outro = &ggui.OutroParticipant{}
		}
		t.outro.Sync(widgetseal.Token{}, env, t.createdOwner, t.outSpec, t.sameInOut)
	} else if t.outro != nil {
		t.outro.Unregister(widgetseal.Token{})
	}
	return ggui.MeasureWidget(t.child, c, env)
}

// Paint implements Widget.
func (t *TransitionWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	// Declarative outro driven by an enclosing outro host (e.g. OverlayHost).
	if t.outro != nil && t.outro.Leaving(widgetseal.Token{}) {
		if t.reduced || t.outSpec.IsZero() {
			return
		}
		now := ggui.FrameTime()
		if reach := t.outSpec.PaintBounds(r); !reach.Empty() {
			dst.Draws(reach, 0)
		}
		frame := t.outro.Sample(widgetseal.Token{}, now, r.Size)
		if t.outro.Active(widgetseal.Token{}, now) {
			ggui.Now()
		}
		frame.Paint(dst.Inert(), r, func(d *ggui.Canvas, at ggui.Rect) { d.Paint(t.child, at) })
		return
	}

	// Declarative In / Out-only path (when not externally driven by Presence/Switcher).
	if !t.driven && (t.hasInSpec || t.hasOutSpec) {
		if !t.hasInSpec {
			// Out-only without legacy Fade/Slide/Scale: no implicit fade intro.
			if !t.fade && t.dx == 0 && t.dy == 0 && t.from == 0 {
				dst.Paint(t.child, r)
				return
			}
		} else {
			if t.reduced || t.inSpec.IsZero() {
				if t.outro != nil {
					t.outro.RecordEnter(widgetseal.Token{}, 1, ggui.TransitionFrame{})
				}
				dst.Paint(t.child, r)
				return
			}
			now := ggui.FrameTime()
			start := now
			at := ggui.Anchor{Rect: r, ID: t.id}
			if s, ok := dst.Retained(at, transitionSlot); ok {
				start = s.at
			}
			dst.Retain(at, transitionSlot, transitionStart{start})
			elapsed := now.Sub(start)
			delay := max(t.inSpec.Delay, 0)
			rawT := 0.0
			if elapsed > delay {
				rawT = xutil.Clamp(float64(elapsed-delay)/float64(t.inSpec.Duration), 0, 1)
			}
			if rawT >= 1 {
				if t.outro != nil {
					t.outro.RecordEnter(widgetseal.Token{}, 1, ggui.TransitionFrame{})
				}
				dst.Paint(t.child, r)
				return
			}
			if reach := t.inSpec.PaintBounds(r); !reach.Empty() {
				dst.Draws(reach, 0)
			}
			ggui.Now()
			frame := t.inSpec.Sample(rawT, r.Size)
			if t.outro != nil {
				t.outro.RecordEnter(widgetseal.Token{}, rawT, frame)
			}
			frame.Paint(dst, r, func(d *ggui.Canvas, at ggui.Rect) { d.Paint(t.child, at) })
			return
		}
	}

	t.motion.Value(ggui.FrameTime()) // a frame for its next step
	p := t.progress
	if t.reduced {
		// Reduced motion: in place at once; a leaving child is still inert
		// until Presence removes it.
		p = 1
	} else if !t.driven {
		now := ggui.FrameTime()
		start := now
		at := ggui.Anchor{Rect: r, ID: t.id}
		if s, ok := dst.Retained(at, transitionSlot); ok {
			start = s.at
		}
		dst.Retain(at, transitionSlot, transitionStart{start})
		p = 1
		if t.duration > 0 {
			p = xutil.Clamp(float64(now.Sub(start))/float64(t.duration), 0, 1)
		}
		if p < 1 {
			ggui.Now() // a frame for the next step
		}
	}
	if p >= 1 && !t.leaving {
		dst.Paint(t.child, r)
		return
	}
	target := dst
	if t.leaving {
		target = dst.Inert()
	}
	if t.driven && (t.hasInSpec || t.hasOutSpec) {
		var spec ggui.Transition
		useSpec := false
		if t.leaving {
			if t.hasOutSpec {
				spec, useSpec = t.outSpec, true
			} else if t.hasInSpec {
				spec, useSpec = t.inSpec, true
			}
		} else if t.hasInSpec {
			spec, useSpec = t.inSpec, true
		} else if !t.fade && t.dx == 0 && t.dy == 0 && t.from == 0 {
			dst.Paint(t.child, r)
			return
		}
		if useSpec {
			if spec.IsZero() {
				if !t.leaving {
					dst.Paint(t.child, r)
				}
				return
			}
			if reach := spec.PaintBounds(r); !reach.Empty() {
				dst.Draws(reach, 0)
			}
			frame := sampleDrivenSpec(spec, p, t.leaving, r.Size)
			frame.Paint(target, r, func(d *ggui.Canvas, at ggui.Rect) { d.Paint(t.child, at) })
			return
		}
	}
	fade, slide, scale := t.effects()
	e := p
	if t.ease != nil {
		e = t.ease(p)
	}
	at := r
	if slide {
		at.Origin = at.Origin.Add(ggui.Pt((1-e)*t.dx, (1-e)*t.dy))
	}
	if !(fade || scale) {
		target.Paint(t.child, at)
		return
	}
	// Fade and scale apply to the child as a whole, so it paints into a
	// layer that is composited: hit regions still register where the child
	// painted itself.
	o := ggui.LayerOptions{Bounds: at}
	if scale {
		o.Scale = t.from + (1-t.from)*e
		// Scaling about a point moved travel/(1-from) off the origin moves
		// the child by travel at the start and by nothing at the end, which
		// is the slide, without moving what the child registers.
		k := 1 / (1 - t.from)
		o.About = at.Origin.Add(ggui.Pt(at.Size.W*t.origin.X+t.travel.X*k, at.Size.H*t.origin.Y+t.travel.Y*k))
	}
	if fade {
		o.Fade = 1 - e
	}
	target.Layer(o, func(layer *ggui.Canvas) { layer.Paint(t.child, at) })
}

var transitionSlot = ggui.NewSlot[transitionStart]("transition start")

// Presence keeps child on screen while it animates out. While show is
// true the child is laid out and painted as usual, playing its enter
// animation when it first appears; when show turns false the child stays,
// inert to input, and runs the same animation backwards before it is
// removed. child is a Transition, or is wrapped in a fading one.
//
//	widget.Presence(open, widget.Transition(panel).Slide(0, -8).Fade())
func Presence(show ggui.Readable[bool], child ggui.Widget) ggui.Widget {
	mustChild("Presence", child)
	t, ok := child.(*TransitionWidget)
	if !ok {
		t = Transition(child).Fade()
	}
	return ggui.Component(func(ggui.Build) ggui.Widget {
		initial := reactive.Untrack(func() bool { return reactive.Get(show) })
		mounted := ggui.State(initial)
		isMounted := initial
		shown := initial
		paintedShown := initial
		var reduced bool
		var disposed bool
		var unmountPosted bool
		var reveal ggui.Motion
		// The motion is linear: the Transition applies its easing to the
		// progress it is driven with, and a curve here would apply twice.
		reveal.Easing(ggui.EaseLinear)
		reveal.MoveTo(xutil.Pick(initial, 1.0, 0.0), time.Time{}, 0)

		setMounted := func(v bool) {
			isMounted = v
			reactive.Set(mounted, v)
		}

		reactive.OnCleanup(func() { disposed = true })

		// Watch only manages mounting/unmounting when unmounted or reduced-motion;
		// animated show/hide transitions while mounted are woken via the Paint
		// channel read of show in onPaint so they run with zero relayouts and
		// start on the window's true FrameTime.
		reactive.Watch(show, func(v bool) {
			shown = v
			if v {
				unmountPosted = false
				if !isMounted {
					if reduced || t.reduced || t.enterDuration() <= 0 {
						paintedShown = true
						reveal.MoveTo(1, time.Time{}, 0)
					} else {
						paintedShown = false
						reveal.MoveTo(0, time.Time{}, 0)
					}
					setMounted(true)
				}
				return
			}
			if reduced || t.reduced || t.exitDuration() <= 0 {
				paintedShown = false
				reveal.MoveTo(0, time.Time{}, 0)
				setMounted(false)
			}
		})

		scheduleUnmount := func() {
			if unmountPosted || !isMounted {
				return
			}
			if host, ok := ggui.LookupHost(); ok {
				unmountPosted = true
				host.Post(func() {
					unmountPosted = false
					if !disposed && !shown {
						setMounted(false)
					}
				})
				return
			}
			setMounted(false)
		}

		return &presenceWidget{
			child:   t,
			mounted: mounted,
			onLayout: func(env ggui.Env) {
				reduced = env.ReducedMotion()
				if reduced {
					paintedShown = shown
					reveal.MoveTo(xutil.Pick(shown, 1.0, 0.0), time.Time{}, 0)
					if !shown && isMounted {
						setMounted(false)
					}
				}
			},
			onPaint: func(dst *ggui.Canvas, r ggui.Rect) bool {
				if !isMounted {
					return false
				}
				// Subscribe to show on the Paint channel so toggling show while
				// mounted wakes a zero-layout partial repaint and starts the
				// enter/exit motion on the true FrameTime.
				damageR := t.damageRect(r)
				cur := readPaintSource(dst, damageR, show)
				shown = cur
				enterDur, exitDur := t.enterDuration(), t.exitDuration()
				if reduced || t.reduced || (cur && enterDur <= 0 && !paintedShown) || (!cur && exitDur <= 0) {
					paintedShown = cur
					if !cur {
						reveal.MoveTo(0, time.Time{}, 0)
						scheduleUnmount()
						return false
					}
					reveal.MoveTo(1, time.Time{}, 0)
					t.drive(1, false)
					return true
				}
				now := ggui.FrameTime()
				if cur != paintedShown {
					paintedShown = cur
					if cur {
						unmountPosted = false
						reveal.MoveTo(1, now, enterDur)
					} else {
						reveal.MoveTo(0, now, exitDur)
					}
				}
				v := reveal.Value(now)
				if !cur && v <= 0 {
					scheduleUnmount()
					return false
				}
				t.drive(v, !cur)
				return true
			},
		}
	})
}

type presenceWidget struct {
	widgetseal.Impl
	child    ggui.Widget
	mounted  *ggui.StateValue[bool]
	onLayout func(ggui.Env)
	onPaint  func(*ggui.Canvas, ggui.Rect) bool
}

func (w *presenceWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer ggui.EndParentLayoutIn(env, w)
	w.onLayout(env)
	if !reactive.Get(w.mounted) {
		return c.Constrain(ggui.Size{})
	}
	defer ggui.EnterLayoutSlotIn(env, w, 0).Leave()
	return ggui.MeasureWidget(w.child, c, env)
}

func (w *presenceWidget) Baseline() (float64, bool) {
	if !reactive.Peek(w.mounted) {
		return 0, false
	}
	defer ggui.EnterLayoutSlot(w, 0)()
	return ggui.BaselineOf(w.child)
}

func (w *presenceWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !w.onPaint(dst, r) {
		return
	}
	dst.PaintSlot(w, 0, w.child, r)
}

// SwitcherWidget shows the subtree built for the current key and animates
// between subtrees when the key changes: the new one plays its enter
// Transition while the old one plays the same Transition backwards on top
// of nothing, inert to input, and is disposed when it is gone. Sequential
// has the old one leave before the new one enters instead. Build one with
// Switcher.
type SwitcherWidget[K comparable] struct {
	widgetseal.Impl
	comp  *ggui.ComponentWidget
	key   ggui.Readable[K]
	build func(K) ggui.Widget

	fade         bool
	dx, dy       float64
	from         float64 // starting scale, 0 for none
	leave, enter time.Duration
	ease         ggui.Easing
	sequential   bool
	inSpec       ggui.Transition
	outSpec      ggui.Transition
	hasInSpec    bool
	hasOutSpec   bool

	props   property.Owner
	entries []*switchEntry // oldest first; the last is the current key's
	sizes   []ggui.Size
	reduced bool
}

// switchEntry is one subtree the switcher holds: the current key's, or one
// on its way out.
type switchEntry struct {
	t       *TransitionWidget
	dispose ggui.Cleanup
	since   time.Time     // when it started its current move
	from    float64       // its progress then
	d       time.Duration // how long a full move takes, as of its switch
	leaving bool
	// waiting is a sequential switcher's new subtree while the old one
	// leaves: mounted, but neither laid out nor painted until it enters.
	waiting bool
}

// end returns when a leaving e is gone.
func (e *switchEntry) end() time.Time {
	return e.since.Add(time.Duration(e.from * float64(e.d)))
}

// progress returns how far in e is at now, from zero to one.
func (e *switchEntry) progress(now time.Time) float64 {
	d := e.d
	if d <= 0 {
		return xutil.Pick(e.leaving, 0.0, 1.0)
	}
	moved := float64(now.Sub(e.since)) / float64(d)
	if e.leaving {
		return xutil.Clamp(e.from-moved, 0, 1)
	}
	return xutil.Clamp(e.from+moved, 0, 1)
}

// Switcher builds a subtree for key's value, as Key does, and cross-fades
// to a new one when the value changes: the old subtree stays, inert, until
// it has faded out; Sequential has it leave before the new one enters. The
// first subtree appears without animating. Like Key,
// build is untracked and owns what it creates; each subtree is disposed
// once it has left. Its options may change after mount; they apply from
// the next switch.
//
//	widget.Switcher(tab, func(t Tab) ggui.Widget { return page(t) }).Slide(0, 8)
func Switcher[K comparable](key ggui.Readable[K], build func(K) ggui.Widget) *SwitcherWidget[K] {
	s := &SwitcherWidget[K]{key: key, build: build, leave: 200 * time.Millisecond, enter: 200 * time.Millisecond, ease: ggui.EaseOut}
	s.comp = ggui.Component(func(ggui.Build) ggui.Widget {
		scope := ggui.CurrentScope()
		reactive.OnCleanup(func() {
			for _, e := range s.entries {
				e.dispose()
			}
			s.entries = nil
		})
		first := true
		var previous K
		reactive.Observe(func() {
			v := reactive.Get(key)
			if !first && v == previous {
				return
			}
			previous = v
			s.change(v, scope, first)
			first = false
		})
		return &switcherBody[K]{s: s}
	})
	return s
}

// Fade fades the subtrees in and out; it is the default until Slide or
// Scale is set, and combines with them.
func (s *SwitcherWidget[K]) Fade() *SwitcherWidget[K] { s.fade = true; return s }

// Slide moves an entering subtree in from dx, dy away, and a leaving one out
// the same way.
func (s *SwitcherWidget[K]) Slide(dx, dy float64) *SwitcherWidget[K] {
	s.dx, s.dy = dx, dy
	return s
}

// Scale grows an entering subtree from the given factor, and shrinks a
// leaving one to it.
func (s *SwitcherWidget[K]) Scale(from float64) *SwitcherWidget[K] {
	s.from = from
	return s
}

// Duration sets how long a switch takes, 200ms by default: both how long
// the old subtree takes to leave and how long the new one takes to enter.
func (s *SwitcherWidget[K]) Duration(d time.Duration) *SwitcherWidget[K] {
	return s.Durations(d, d)
}

// Durations sets how long the old subtree takes to leave and how long the
// new one takes to enter. Under Sequential a switch takes their sum.
func (s *SwitcherWidget[K]) Durations(leave, enter time.Duration) *SwitcherWidget[K] {
	s.leave, s.enter = leave, enter
	return s
}

// Sequential makes a switch play its two halves one after the other: the
// old subtree leaves first, and only once it is gone does the new one
// enter. The new subtree is built at the switch but is not shown, and takes
// no input, while it waits; the switcher is the leaving subtree's size
// until then, and the entering one's after. A switch while the old subtree
// is still leaving replaces the one waiting, which is disposed without
// having shown; a switch while the new one enters sends it away from as far
// in as it got.
func (s *SwitcherWidget[K]) Sequential() *SwitcherWidget[K] {
	s.sequential = true
	return s
}

// Easing sets the curve, EaseOut by default.
func (s *SwitcherWidget[K]) Easing(e ggui.Easing) *SwitcherWidget[K] {
	if e == nil {
		e = ggui.EaseLinear
	}
	s.ease = e
	return s
}

// In sets the declarative ggui.Transition used when a new subtree enters.
func (s *SwitcherWidget[K]) In(tr ggui.Transition) *SwitcherWidget[K] {
	s.inSpec = tr
	s.hasInSpec = true
	s.enter = tr.TotalDuration()
	return s
}

// Out sets the declarative ggui.Transition used when an old subtree leaves.
func (s *SwitcherWidget[K]) Out(tr ggui.Transition) *SwitcherWidget[K] {
	s.outSpec = tr
	s.hasOutSpec = true
	s.leave = tr.TotalDuration()
	return s
}

// InOut sets the same declarative ggui.Transition for both entering and
// leaving subtrees.
func (s *SwitcherWidget[K]) InOut(tr ggui.Transition) *SwitcherWidget[K] {
	s.inSpec = tr
	s.outSpec = tr
	s.hasInSpec = true
	s.hasOutSpec = true
	d := tr.TotalDuration()
	s.enter, s.leave = d, d
	return s
}

// change makes v's subtree the current one and sends the rest away. A
// subtree still waiting to enter never showed, so it goes at once.
func (s *SwitcherWidget[K]) change(v K, scope ggui.Scope, first bool) {
	now := ggui.FrameTime()
	s.entries = slices.DeleteFunc(s.entries, func(e *switchEntry) bool {
		if e.waiting {
			e.dispose()
		}
		return e.waiting
	})
	others := false
	for _, e := range s.entries {
		if !e.leaving {
			e.from, e.since, e.leaving = e.progress(now), now, true
			e.d = s.leave
		}
		others = true
	}
	e := &switchEntry{since: now, from: xutil.Pick(first, 1.0, 0.0), d: s.enter}
	e.waiting = s.sequential && others
	child, dispose := scope.Mount(func() ggui.Widget { return s.build(v) })
	e.dispose = dispose
	if child == nil {
		child = EmptyBox()
	}
	t := Transition(child).Duration(s.enter).Easing(s.ease)
	if s.hasInSpec {
		t.In(s.inSpec)
	}
	if s.hasOutSpec {
		t.Out(s.outSpec)
	}
	if s.fade {
		t.Fade()
	}
	if s.dx != 0 || s.dy != 0 {
		t.Slide(s.dx, s.dy)
	}
	if s.from != 0 {
		t.Scale(s.from)
	}
	e.t = t
	s.entries = append(s.entries, e)
	s.comp.Invalidate()
}

// switcherBody lays out and paints the switcher's subtrees inside its
// component.
type switcherBody[K comparable] struct {
	widgetseal.Impl
	s *SwitcherWidget[K]
}

// Layout implements Widget: as large as the largest subtree, the leaving
// ones included, all anchored at the top-left corner as in a Stack. A
// subtree waiting to enter does not count.
func (b *switcherBody[K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s := b.s
	defer s.props.Layout().EndLayout()
	s.reduced = env.ReducedMotion()
	now := ggui.FrameTime()
	var gone time.Time // when the last subtree to leave was gone
	leaving := false
	s.entries = slices.DeleteFunc(s.entries, func(e *switchEntry) bool {
		if e.leaving && (s.reduced || e.progress(now) <= 0) {
			if end := e.end(); end.After(gone) {
				gone = end
			}
			e.dispose()
			return true
		}
		leaving = leaving || e.leaving
		return false
	})
	if !leaving {
		for _, e := range s.entries {
			if e.waiting {
				// It enters from when the one before it was gone, so the
				// two halves join up whenever this layout runs.
				start := now
				if !gone.IsZero() && gone.Before(now) {
					start = gone
					if start.Before(e.since) {
						start = e.since
					}
				}
				e.waiting, e.since = false, start
			}
		}
	}
	s.sizes = s.sizes[:0]
	var total ggui.Size
	moving := false
	for _, e := range s.entries {
		if e.waiting {
			moving = true
			s.sizes = append(s.sizes, ggui.Size{})
			continue
		}
		e.t.drive(xutil.Pick(s.reduced, 1.0, e.progress(now)), e.leaving)
		moving = moving || e.leaving || e.t.progress < 1
		size := e.t.Layout(c.Loosen(), env)
		s.sizes = append(s.sizes, size)
		total.W, total.H = max(total.W, size.W), max(total.H, size.H)
	}
	if moving && !s.reduced {
		// The next step is driven, and a finished subtree dropped, by the
		// next layout, which the switcher asks for as a size on its way
		// does: held within the Scroll around it, if one holds it.
		ggui.Invalidate(env)
	}
	return c.Constrain(total)
}

// Paint implements Widget.
func (b *switcherBody[K]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	s := b.s
	for i, e := range s.entries {
		if !e.waiting {
			dst.Paint(e.t, ggui.Rct(r.Origin, s.sizes[i]))
		}
	}
}

// Baseline implements Baseliner: the current subtree's, or while it waits
// to enter, the leaving one's.
func (b *switcherBody[K]) Baseline() (float64, bool) {
	for _, e := range slices.Backward(b.s.entries) {
		if !e.waiting {
			return ggui.BaselineOf(e.t)
		}
	}
	return 0, false
}

// Layout implements Widget.
func (s *SwitcherWidget[K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return s.comp.Layout(c, env)
}

// Paint implements Widget.
func (s *SwitcherWidget[K]) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(s.comp, r) }

// Baseline implements Baseliner: the current subtree's.
func (s *SwitcherWidget[K]) Baseline() (float64, bool) { return s.comp.Baseline() }

// AnimatedBoxWidget is a Box whose fill, border, corner radius, size and
// padding ease to each new value instead of jumping, whether the value is
// set again or comes from a bound reader. Build one with AnimatedBox.
//
// Theme colors are resolved before they blend, so a theme switch fades the
// box too. Under reduced motion every change lands at once. The motion
// lives in the widget: keep one box and change its values, rather than
// building a new box with the new values, which starts where it is told.
type AnimatedBoxWidget struct {
	widgetseal.Impl
	props       property.Owner
	box         *BoxWidget // painted with the values of the moment
	duration    time.Duration
	ease        ggui.Easing
	collapsible bool // a size of zero is zero, eased like any other

	fill, border            property.Value[color.Color]
	width, height           property.Value[float64]
	radius, borderWidth     property.Value[float64]
	padding                 property.Value[ggui.EdgeInsets]
	fillTo, borderTo        follower[color.Color]
	widthTo, heightTo       follower[float64]
	radiusTo, borderWidthTo follower[float64]
	paddingTo               follower[ggui.EdgeInsets]
	size                    ggui.Size // as the last layout left it
}

// AnimatedBox wraps at most one child, as Box does, and animates its looks
// over 200ms with EaseOut until Duration and Easing say otherwise.
//
//	card := widget.AnimatedBox(content).BindFill(tint).Radius(8).Pad(12)
func AnimatedBox(child ...ggui.Widget) *AnimatedBoxWidget {
	var b *BoxWidget
	switch len(child) {
	case 0:
		b = EmptyBox()
	case 1:
		mustChild("AnimatedBox", child[0])
		b = Box(child[0])
	default:
		panic("ggui: AnimatedBox takes at most one child; wrap several in a Column")
	}
	return &AnimatedBoxWidget{box: b, duration: 200 * time.Millisecond, ease: ggui.EaseOut}
}

// animSet assigns a literal and lays out again if it changed.
func animSet[T any](a *AnimatedBoxWidget, p *property.Value[T], v T) *AnimatedBoxWidget {
	property.Set(&a.props, p, v)
	return a
}

// animBind follows a reader and lays out again if it is a new one.
func animBind[T any](a *AnimatedBoxWidget, p *property.Value[T], r ggui.Readable[T], name string) *AnimatedBoxWidget {
	property.Bind(&a.props, p, r, name)
	return a
}

// Duration sets how long each change takes.
func (a *AnimatedBoxWidget) Duration(d time.Duration) *AnimatedBoxWidget {
	defer property.Watch(&a.props, &a.duration)()
	a.duration = d
	return a
}

// Easing sets the curve; see EaseLinear, EaseIn, EaseOut, EaseInOut.
func (a *AnimatedBoxWidget) Easing(e ggui.Easing) *AnimatedBoxWidget {
	a.ease = e
	return a
}

// Fill sets the background color. Nil paints nothing, and fades from or to
// transparent.
func (a *AnimatedBoxWidget) Fill(c color.Color) *AnimatedBoxWidget { return animSet(a, &a.fill, c) }

// BindFill follows a non-nil color reader, easing to each new color.
func (a *AnimatedBoxWidget) BindFill(r ggui.Readable[color.Color]) *AnimatedBoxWidget {
	return animBind(a, &a.fill, r, "BindFill")
}

// Border draws a line of width w in color c just inside the edge.
func (a *AnimatedBoxWidget) Border(w float64, c color.Color) *AnimatedBoxWidget {
	return animSet(animSet(a, &a.borderWidth, w), &a.border, c)
}

// BorderWidth sets the border's line width without replacing its color or
// BindBorderColor binding, easing to each new width.
func (a *AnimatedBoxWidget) BorderWidth(w float64) *AnimatedBoxWidget {
	return animSet(a, &a.borderWidth, w)
}

// BindBorderWidth follows a non-nil reader for the border's line width.
func (a *AnimatedBoxWidget) BindBorderWidth(r ggui.Readable[float64]) *AnimatedBoxWidget {
	return animBind(a, &a.borderWidth, r, "BindBorderWidth")
}

// BindBorderColor follows a non-nil reader for the border's color.
func (a *AnimatedBoxWidget) BindBorderColor(r ggui.Readable[color.Color]) *AnimatedBoxWidget {
	return animBind(a, &a.border, r, "BindBorderColor")
}

// Radius rounds the corners of the fill and border.
func (a *AnimatedBoxWidget) Radius(r float64) *AnimatedBoxWidget { return animSet(a, &a.radius, r) }

// BindRadius follows a non-nil corner radius reader.
func (a *AnimatedBoxWidget) BindRadius(r ggui.Readable[float64]) *AnimatedBoxWidget {
	return animBind(a, &a.radius, r, "BindRadius")
}

// Size fixes both dimensions. Zero leaves that dimension to the child.
func (a *AnimatedBoxWidget) Size(w, h float64) *AnimatedBoxWidget { return a.Width(w).Height(h) }

// Width fixes the width. Zero leaves it to the child: a change to zero
// lands at once, and one from zero eases from the size the child gave.
func (a *AnimatedBoxWidget) Width(w float64) *AnimatedBoxWidget { return animSet(a, &a.width, w) }

// BindWidth follows a non-nil width reader.
func (a *AnimatedBoxWidget) BindWidth(r ggui.Readable[float64]) *AnimatedBoxWidget {
	return animBind(a, &a.width, r, "BindWidth")
}

// Collapsible makes a width or height of zero mean zero, eased to and from
// like any other size, rather than leaving that dimension to the child: a
// gap that opens from nothing and closes back to it.
func (a *AnimatedBoxWidget) Collapsible() *AnimatedBoxWidget {
	defer property.Watch(&a.props, &a.collapsible)()
	a.collapsible = true
	return a
}

// Height fixes the height. Zero leaves it to the child, as in Width.
func (a *AnimatedBoxWidget) Height(h float64) *AnimatedBoxWidget { return animSet(a, &a.height, h) }

// BindHeight follows a non-nil height reader.
func (a *AnimatedBoxWidget) BindHeight(r ggui.Readable[float64]) *AnimatedBoxWidget {
	return animBind(a, &a.height, r, "BindHeight")
}

// Pad sets padding with the CSS shorthand Insets accepts.
func (a *AnimatedBoxWidget) Pad(sides ...float64) *AnimatedBoxWidget {
	return animSet(a, &a.padding, ggui.Insets(sides...))
}

// Padding sets per-side padding.
func (a *AnimatedBoxWidget) Padding(e ggui.EdgeInsets) *AnimatedBoxWidget {
	return animSet(a, &a.padding, e)
}

// BindPadding follows a non-nil padding reader.
func (a *AnimatedBoxWidget) BindPadding(r ggui.Readable[ggui.EdgeInsets]) *AnimatedBoxWidget {
	return animBind(a, &a.padding, r, "BindPadding")
}

// Layout implements Widget.
func (a *AnimatedBoxWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer a.props.Layout().EndLayout()
	d := env.Motion(a.duration)
	b := a.box
	b.Fill(a.fillTo.follow(env, ggui.ResolveColor(a.fill.Get(), env), d, a.ease, ggui.LerpColor))
	b.Border(a.borderWidthTo.follow(env, a.borderWidth.Get(), d, a.ease, ggui.LerpFloat),
		a.borderTo.follow(env, ggui.ResolveColor(a.border.Get(), env), d, a.ease, ggui.LerpColor))
	b.Radius(a.radiusTo.follow(env, a.radius.Get(), d, a.ease, ggui.LerpFloat))
	w := a.followSize(env, &a.widthTo, a.width.Get(), a.size.W, d)
	if !a.collapsible && w <= 0 {
		b.AutoWidth()
	} else {
		b.Width(w)
	}
	h := a.followSize(env, &a.heightTo, a.height.Get(), a.size.H, d)
	if !a.collapsible && h <= 0 {
		b.AutoHeight()
	} else {
		b.Height(h)
	}
	b.Padding(a.paddingTo.follow(env, a.padding.Get(), d, a.ease, ggui.LerpInsets))
	a.size = b.Layout(c, env)
	return a.size
}

func (a *AnimatedBoxWidget) renderedRect(r ggui.Rect) ggui.Rect {
	if a == nil {
		return r
	}
	return a.box.renderedRect(r)
}

// Paint implements Widget.
func (a *AnimatedBoxWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(a.box, r) }

// Baseline implements Baseliner: the child's, below the top padding.
func (a *AnimatedBoxWidget) Baseline() (float64, bool) { return a.box.Baseline() }

// follower eases one property of a widget toward the value its layout
// asks for, from where it was when the target changed. Its progress is a
// Motion moved in Layout, which lays the widget out again for each step
// while it moves, as a size eased there must be, whether the property is
// one or only paints: one Motion for both kinds keeps them in step.
type follower[T any] struct {
	from, to T
	p        ggui.Motion // from zero at from to one at to
	set      bool        // to is a target followed, not a zero value
}

// follow heads for target over d and returns the value of the moment.
func (f *follower[T]) follow(env ggui.Env, target T, d time.Duration, e ggui.Easing, lerp func(a, b T, t float64) T) T {
	if d <= 0 {
		f.jump(target)
		return target
	}
	if !f.set {
		f.jump(target)
		f.set = true
		return target
	}
	if !property.Equal(f.to, target) {
		f.start(f.at(ggui.FrameTime(), lerp), target, e)
	}
	f.p.LayoutTo(env, 1, d)
	return f.at(ggui.FrameTime(), lerp)
}

// jump lands on v at once, with nothing to follow from.
func (f *follower[T]) jump(v T) {
	f.from, f.to, f.set = v, v, false
	f.p = ggui.Motion{}
}

// start sets off from from toward to along e, from this frame.
func (f *follower[T]) start(from, to T, e ggui.Easing) {
	f.from, f.to = from, to
	f.p = ggui.Motion{}
	f.p.Easing(e).MoveTo(0, time.Time{}, 0)
}

// at is where the property is at now: to itself once there, so a target
// lands exactly, whatever lerp makes of one.
func (f *follower[T]) at(now time.Time, lerp func(a, b T, t float64) T) T {
	p, moving := f.p.At(now)
	if !moving {
		return f.to
	}
	return lerp(f.from, f.to, p)
}

// followSize eases a width or height, where zero is no number on the way
// but "as the child sizes it": a move to zero lands at once, and a move
// away from it starts at shown, the size the box last had. A collapsible
// box's zero is a number like any other.
func (a *AnimatedBoxWidget) followSize(env ggui.Env, f *follower[float64], target, shown float64, d time.Duration) float64 {
	if a.collapsible {
		return f.follow(env, target, d, a.ease, ggui.LerpFloat)
	}
	if target <= 0 {
		d = 0
	} else if !f.set && shown > 0 && d > 0 {
		f.jump(shown)
		f.set = true
	}
	return f.follow(env, target, d, a.ease, ggui.LerpFloat)
}
