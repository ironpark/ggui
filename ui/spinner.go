package ui

import (
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/icons/lucideset"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
)

// SpinnerWidget is an indeterminate loading indicator; reduced motion freezes it.
type SpinnerWidget struct {
	widgetseal.Impl
	props          property.Owner
	size           float64     // negative is the theme's IconSize
	color          color.Color // nil is the text color around it
	ink            color.Color // what it is painted in, from the last Layout
	name           string      // what a screen reader calls it; empty is nothing
	named          bool        // Name was called; otherwise the Strings' Loading names it
	pauseUnfocused bool        // stop spinning while the OS window lacks focus
	env            ggui.Env
	reduced        bool
	loop           *offloadSlot
}

var spinnerLoopSlot = ggui.NewSlot[*offloadSlot]("spinner loop id")

// The field holding the slot identifies its placement, even when two
// widgets paint at the same rect. A damage revisit has the same owner.
type offloadSlot struct {
	id    uint64
	owner **offloadSlot
}

func retainedLoopID(dst *ggui.Canvas, r ggui.Rect, key ggui.Slot[*offloadSlot], owner **offloadSlot) uint64 {
	anchor := ggui.Anchor{Rect: r}
	if *owner == nil || (*owner).owner != owner {
		prev, _ := dst.Retained(anchor, key)
		var id uint64
		if prev == nil || prev.id == 0 || dst.OffloadSubmitted(prev.id) {
			id = ggui.NextNativeLoopID()
		} else {
			// A refused loop may already have retained prev at its new
			// rect. Leave that entry empty so it cannot take the ID back.
			id = prev.id
			if prev.owner != nil {
				*prev.owner = nil
			}
			*prev = offloadSlot{}
		}
		*owner = &offloadSlot{id: id, owner: owner}
	}
	dst.Retain(anchor, key, *owner)
	return (*owner).id
}

// Spinner creates an indicator the size of the theme's icons, in the color
// of the text around it. A screen reader reads it as a status named by the
// Strings' Loading, "Loading"; add adjacent text to describe the operation
// to everyone.
func Spinner() *SpinnerWidget { return &SpinnerWidget{size: -1} }

// Name sets what a screen reader calls the spinner in place of "Loading":
// the operation, or a word of the app's own. An empty name leaves the
// spinner out of what is read, for one beside text that says it all.
func (s *SpinnerWidget) Name(label string) *SpinnerWidget { s.name, s.named = label, true; return s }

// Size sets the requested diameter in logical pixels.
func (s *SpinnerWidget) Size(px float64) *SpinnerWidget {
	defer property.Watch(&s.props, &s.size)()
	s.size = max(0, px)
	return s
}

// Color paints the spinner in c instead of the text color around it; nil
// goes back to that.
func (s *SpinnerWidget) Color(c color.Color) *SpinnerWidget {
	defer property.Watch(&s.props, &s.color)()
	s.color = c
	return s
}

// PauseWhenUnfocused freezes the spinner (scheduling zero frames and releasing
// any NativeLoop) while the OS window does not hold keyboard focus, resuming
// automatically when focus returns. Unlike IdleMotion.After, it keeps spinning
// while the window remains focused.
func (s *SpinnerWidget) PauseWhenUnfocused(on bool) *SpinnerWidget {
	defer property.Watch(&s.props, &s.pauseUnfocused)()
	s.pauseUnfocused = on
	return s
}

// Layout implements ggui.Widget.
func (s *SpinnerWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	t := theme.Of(env)
	s.env, s.reduced = env, env.ReducedMotion()
	if !s.named {
		s.name = stringsOf(env).Loading
	}
	s.ink = ggui.ResolveColor(controlkit.ColorOr(s.color, controlkit.ColorOr(env.Text().Color, t.Fg)), env)
	side := pick(s.size >= 0, s.size, t.IconSize)
	return c.Constrain(ggui.Sz(side, side))
}

// loopStep is how often a look that loops with no end steps, for
// ggui.Paced: 30 times a second, smooth for a spinner's turn a second, a
// quarter of the frames the display would ask for. Every loop here steps
// on it, so loops showing together share their frames: a spinner at 30 a
// second beside a pulse at 20 would wake the window 50 times a second,
// their steps falling between each other's.
const loopStep = time.Second / 30

// pulse is the factor of a look that breathes every two seconds: 1 at its
// fullest, lo at its faintest, stepped on loopStep.
func pulse(lo float64) float64 {
	mid := (1 + lo) / 2
	return mid + (1-mid)*math.Cos(float64(ggui.Paced(loopStep).UnixMilli()%2000)*2*math.Pi/2000)
}

// spinPhase is how far a spinner has turned, in radians: once a second,
// stepped on loopStep.
func spinPhase() float64 {
	return float64(ggui.Paced(loopStep).UnixMilli()%1000) * 2 * math.Pi / 1000
}

// spinnerLoopSpec prepares the rotating loader NativeLoopSpec at r when the
// icon sprite mask is available. Callers check dst.SupportsNativeLoop() and
// call dst.NativeLoop(...) directly so offload refusal attribution names the
// painting widget.
func spinnerLoopSpec(dst *ggui.Canvas, env ggui.Env, r ggui.Rect, ink color.Color, idFn func(at ggui.Rect) uint64) (ggui.Rect, ggui.NativeLoopSpec, bool) {
	side := min(r.Size.W, r.Size.H)
	pxSize := int(min(1024, math.Ceil(side*dst.Scale())))
	if pxSize < 1 {
		return ggui.Rect{}, ggui.NativeLoopSpec{}, false
	}
	icon := icons.Resolve(env, lucideset.Set(), icons.Loader)
	if icon == nil {
		return ggui.Rect{}, ggui.NativeLoopSpec{}, false
	}
	spriteID, mask := icon.SpriteMask(pxSize)
	if mask == nil {
		return ggui.Rect{}, ggui.NativeLoopSpec{}, false
	}
	at := ggui.FitContain.Place(ggui.Sz(1, 1), r)
	phaseOff := time.Duration(ggui.FrameTime().UnixMilli()%1000) * time.Millisecond
	return at, ggui.NativeLoopSpec{
		ID:       idFn(at),
		SpriteID: spriteID,
		Sprite:   mask,
		Color:    ink,
		Kind:     ggui.NativeLoopRotate,
		Period:   time.Second,
		Phase:    phaseOff,
	}, true
}

// Paint implements ggui.Widget.
func (s *SpinnerWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if min(r.Size.W, r.Size.H) <= 0 {
		return
	}
	if s.name != "" {
		dst.Leaf(r, ggui.SemanticsNode{Role: ggui.RoleStatus, Name: s.name})
	}
	phase := 0.0
	paused := s.reduced || (s.pauseUnfocused && !ggui.WindowFocused())
	if !paused && !dst.Visible(r).Empty() {
		if dst.SupportsNativeLoop() {
			at, spec, ok := spinnerLoopSpec(dst, s.env, r, s.ink, func(at ggui.Rect) uint64 {
				return retainedLoopID(dst, at, spinnerLoopSlot, &s.loop)
			})
			if ok && dst.NativeLoop(at, spec) {
				return
			}
		}
		phase = spinPhase()
	}
	PaintIcon(dst, s.env, icons.Loader, r, s.ink, phase)
}
