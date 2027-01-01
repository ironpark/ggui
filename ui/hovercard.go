package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// HoverCardWidget shows a panel of content near its anchor once the cursor
// has rested on it, and keeps it up while the cursor is on either one.
// Build one with HoverCard.
//
// It is Tooltip's larger relative: a preview of what the anchor points at,
// rather than a line of help. The content is painted through an overlay,
// so widgets inside it stay interactive, but nothing about it takes focus:
// a hover card is an aside, and the keyboard never has to visit it.
type HoverCardWidget struct {
	widgetseal.Impl
	props           property.Owner
	anchor, content ggui.Widget
	delay           time.Duration
	closeDelay      time.Duration
	width           float64
	name            property.Value[string]
	side            widget.PopupSide
	align           widget.PopupAlignment
	alignOffset     float64

	panel   *widget.BoxWidget
	effect  *widget.TransitionWidget
	env     ggui.Env
	theme   *theme.Theme
	size    ggui.Size
	userKey any
	autoID  any
}

type hoverCardAnchorKey struct{ id any }

func (h *HoverCardWidget) anchorKey() ggui.Anchor {
	if h.userKey != nil && comparableKey(h.userKey) {
		return ggui.Anchor{ID: hoverCardAnchorKey{id: h.userKey}}
	}
	if h.autoID != nil && comparableKey(h.autoID) {
		return ggui.Anchor{ID: hoverCardAnchorKey{id: h.autoID}}
	}
	return ggui.Anchor{ID: h}
}

// hoverCardState is the open timer and the panel's last place, retained on
// the Canvas so that a card rebuilt every frame neither forgets how long
// the cursor has rested nor loses the cursor as it crosses onto the panel.
type hoverCardState struct {
	since  time.Time
	left   time.Time
	open   bool
	panel  ggui.Rect
	reveal ggui.Motion
}

var hoverCardSlot = ggui.NewSlot[hoverCardState]("hover card")

// hoverCardWidth is a hover card's width until Width says otherwise:
// shadcn's w-64.
const hoverCardWidth = 256

// hoverCardAlignOffset is how far along its anchor's side a hover card
// starts until AlignOffset says otherwise, shadcn's alignOffset = 4: a
// centered card sits four pixels toward the end.
const hoverCardAlignOffset = 4

// HoverCard wraps anchor and shows content below it after 600ms.
//
//	ui.HoverCard(ui.Button("@ada", nil).Ghost(), widget.Column(
//		Title("Ada Lovelace"), Caption("Joined 1843"),
//	).Gap(4))
func HoverCard(anchor, content ggui.Widget) *HoverCardWidget {
	return &HoverCardWidget{anchor: anchor, content: content, delay: 600 * time.Millisecond, closeDelay: 300 * time.Millisecond, width: hoverCardWidth, align: widget.PopupCenter, alignOffset: hoverCardAlignOffset, autoID: autoKey()}
}

// Key gives the hover card an explicit mount identity so its hover and open
// state survive both rebuilds and trigger rect changes (such as scrolling).
func (h *HoverCardWidget) Key(k any) *HoverCardWidget {
	h.userKey = k
	return h
}

// Delay sets how long the cursor must rest before the card appears.
func (h *HoverCardWidget) Delay(d time.Duration) *HoverCardWidget {
	defer property.Watch(&h.props, &h.delay)()
	h.delay = d
	return h
}

// Width sets the card's width in logical pixels.
func (h *HoverCardWidget) Width(w float64) *HoverCardWidget {
	defer property.Watch(&h.props, &h.width)()
	h.width = w
	return h
}

// Side sets the side of the anchor the card opens on, widget.PopupBottom by
// default. It opens on the opposite side when only that one has the room.
func (h *HoverCardWidget) Side(v widget.PopupSide) *HoverCardWidget {
	defer property.Watch(&h.props, &h.side)()
	h.side = v
	return h
}

// Align sets where the card sits along the anchor's side: centered by
// default, or lined up with its logical start or end.
func (h *HoverCardWidget) Align(v widget.PopupAlignment) *HoverCardWidget {
	defer property.Watch(&h.props, &h.align)()
	h.align = v
	return h
}

// AlignOffset moves the card along the anchor's side, away from the edge
// Align lines it up with; see widget.PopupWidget.AlignOffset. It is four
// pixels by default.
func (h *HoverCardWidget) AlignOffset(v float64) *HoverCardWidget {
	defer property.Watch(&h.props, &h.alignOffset)()
	h.alignOffset = v
	return h
}

// Name sets the accessible name of the card.
func (h *HoverCardWidget) Name(s string) *HoverCardWidget {
	property.Set(&h.props, &h.name, s)
	return h
}

// Layout implements ggui.Widget: the card takes no room, so the anchor's
// size is the widget's. The card itself is not measured here -- it is out
// of sight on all but a few frames, and measuring it would mean a layout
// pass over the whole content every frame to answer a question nobody is
// asking yet. Paint measures it once it is about to show.
func (h *HoverCardWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer h.props.Layout().EndLayout()
	h.name.Get()
	h.env, h.theme = env, themeOf(env)
	if h.panel == nil {
		h.panel = widget.Box(h.content)
		h.effect = widget.PopIn(h.panel)
	}
	panelBox(h.panel, h.theme).Radius(h.theme.Radius).Pad(h.theme.Space * 1.25)
	return ggui.MeasureWidget(h.anchor, c, env)
}

// Paint implements ggui.Widget.
func (h *HoverCardWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	th := themeOrDefault(h.theme)
	dst.Paint(h.anchor, r)
	at := h.anchorKey()
	state, _ := dst.Retained(at, hoverCardSlot)
	now := ggui.FrameTime()
	// Include the small gap, so moving from the anchor into its preview
	// doesn't dismiss the panel halfway across.
	bridge := dst.Visible(r)
	if state.panel.Size.H > 0 {
		bridge = bridge.Union(state.panel)
	}
	hovered := dst.PointerIn(bridge)
	if hovered && state.since.IsZero() {
		state.since = now
	}
	if hovered {
		state.left = time.Time{}
		if now.Sub(state.since) >= h.delay {
			state.open = true
		}
		if !state.open {
			ggui.WakeAt(state.since.Add(h.delay))
		}
	} else {
		state.since = time.Time{}
		if state.open {
			if state.left.IsZero() {
				state.left = now
			}
			if now.Sub(state.left) >= h.closeDelay {
				state.open = false
			} else {
				ggui.WakeAt(state.left.Add(h.closeDelay))
			}
		}
	}
	open := state.open
	progress := state.reveal.Toggle(open, now, h.env.Motion(th.MotionOverlay))
	if !open && progress <= 0 {
		state.panel = ggui.Rect{}
		dst.Retain(at, hoverCardSlot, state)
		return
	}
	w := max(h.width, 0)
	if screen := dst.Size(); screen.W > 0 {
		w = min(w, screen.W)
	}
	// Out of view the anchor's clock is hidden, and its wake above is lost.
	away := dst.Visible(r).Empty()
	dst.Overlay(func(dst *ggui.Canvas) {
		h.size = dst.InternalMeasureChild(widgetseal.Token{}, h.effect, ggui.Constraints{MinW: w, MaxW: w, MaxH: ggui.Unbounded}, h.env)
		panel, side, along := widget.PlacePopup(dst.Size(), widget.PopupPlacement{
			Anchor:      r,
			Size:        h.size,
			Side:        h.side,
			Align:       h.align,
			AlignOffset: h.alignOffset,
			Gap:         th.Space / 2,
			RTL:         h.env.Direction() == ggui.DirRTL,
		})
		h.effect.PopFrom(side, along)
		// Whether the pointer is over them was asked of where they were.
		moved := state.panel.Size.H > 0 && state.panel != panel
		state.panel = panel
		dst.Retain(at, hoverCardSlot, state)
		h.effect.InternalFollow(state.reveal, !open, widgetseal.Token{})
		switch {
		case moved:
			ggui.Now()
		case away && open && !hovered:
			ggui.WakeAt(state.left.Add(h.closeDelay))
		}
		if !open {
			dst = dst.Inert()
		}
		// The card is a surface of its own: what it floats over does not
		// choose the cursor on it.
		dst.HitCursor(panel, ggui.CursorShapeDefault)
		dst.DescribeNode(panel, hoverCardPanel{h}, func(dst *ggui.Canvas) { dst.Paint(h.effect, panel) })
	})
}

// hoverCardPanel names the panel in the accessibility tree without giving
// it any action: there is nothing to press, and nothing to focus.
type hoverCardPanel struct{ h *HoverCardWidget }

func (p hoverCardPanel) Semantics() (ggui.Role, string) { return ggui.RoleGroup, p.h.name.Current() }

// BindName follows a non-nil accessible-name reader.
func (h *HoverCardWidget) BindName(r ggui.Readable[string]) *HoverCardWidget {
	property.Bind(&h.props, &h.name, r, "BindName")
	return h
}

// CloseDelay sets the grace period for moving off the preview, 300ms by default.
func (h *HoverCardWidget) CloseDelay(d time.Duration) *HoverCardWidget {
	defer property.Watch(&h.props, &h.closeDelay)()
	h.closeDelay = max(d, 0)
	return h
}
