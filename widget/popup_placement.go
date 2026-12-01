package widget

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/xutil"
)

// PopupPlacement describes a floating panel to place beside an anchor: of
// Size, on Side of Anchor and Gap away from it, lined up along that side by
// Align and AlignOffset, in a window that reads right to left when RTL is
// set. Padding keeps the panel that far inside the window's edges; zero
// uses PopupCollisionPadding, and a negative value turns collision padding
// off.
type PopupPlacement struct {
	Anchor      ggui.Rect
	Size        ggui.Size
	Side        PopupSide
	Align       PopupAlignment
	AlignOffset float64
	Gap         float64
	Padding     float64
	RTL         bool
}

// PlacePopup places a floating panel beside its anchor within screen, as
// PopupWidget places its content: for tooltips, hover cards and custom
// floating panels that do not open through PopupWidget.
//
// Logical sides (PopupInlineStart and PopupInlineEnd) resolve against RTL.
// When screen is non-zero, the panel flips to the opposite side if it does
// not fit on Side and the opposite side has more room, and is kept Padding
// (PopupCollisionPadding when zero) inside screen.
//
// It returns the panel's rectangle, the physical side it ended on, and how
// far along that side's edge (0, 0.5 or 1) the panel's entrance grows from,
// for TransitionWidget.PopFrom.
func PlacePopup(screen ggui.Size, spec PopupPlacement) (ggui.Rect, PopupSide, float64) {
	edge := spec.Padding
	if edge == 0 {
		edge = PopupCollisionPadding
	} else if edge < 0 {
		edge = 0
	}
	side := resolvePopupSide(spec.Side, spec.RTL)
	horizontal := side == PopupLeft || side == PopupRight
	bounded := screen != (ggui.Size{})
	if bounded {
		room, other := popupRoom(screen, spec.Anchor, side, spec.Gap, edge)
		need := xutil.Pick(horizontal, spec.Size.W, spec.Size.H)
		if need > room && other > room {
			side = popupOppositeSide(side)
		}
	}
	var at ggui.Point
	var along float64
	if horizontal {
		x := spec.Anchor.Origin.X + spec.Anchor.Size.W + spec.Gap
		if side == PopupLeft {
			x = spec.Anchor.Origin.X - spec.Gap - spec.Size.W
		}
		var y float64
		y, along = alignPopupLeftRight(spec.Anchor, spec.Size, spec.Align, spec.AlignOffset)
		at = ggui.Pt(x, y)
	} else {
		y := spec.Anchor.Origin.Y + spec.Anchor.Size.H + spec.Gap
		if side == PopupTop {
			y = spec.Anchor.Origin.Y - spec.Gap - spec.Size.H
		}
		var x float64
		x, along = alignPopupTopBottom(spec.Anchor, spec.Size, spec.Align, spec.AlignOffset, spec.RTL)
		at = ggui.Pt(x, y)
	}
	if bounded {
		at.X = xutil.Clamp(at.X, edge, max(screen.W-edge-spec.Size.W, edge))
		at.Y = xutil.Clamp(at.Y, edge, max(screen.H-edge-spec.Size.H, edge))
	}
	return ggui.Rct(at, spec.Size), side, along
}

// resolvePopupSide maps logical sides (PopupInlineStart, PopupInlineEnd) to
// physical left or right for rtl, leaving physical sides as they are.
func resolvePopupSide(side PopupSide, rtl bool) PopupSide {
	switch side {
	case PopupInlineStart:
		return xutil.Pick(rtl, PopupRight, PopupLeft)
	case PopupInlineEnd:
		return xutil.Pick(rtl, PopupLeft, PopupRight)
	}
	return side
}

// popupOppositeSide returns the physical side opposite to side.
func popupOppositeSide(side PopupSide) PopupSide {
	switch side {
	case PopupTop:
		return PopupBottom
	case PopupBottom:
		return PopupTop
	case PopupLeft:
		return PopupRight
	default:
		return PopupLeft
	}
}

// popupRoom returns the space available on side of anchor and on the
// opposite side, keeping edge inside screen.
func popupRoom(screen ggui.Size, anchor ggui.Rect, side PopupSide, gap, edge float64) (room, other float64) {
	var before, after float64
	if side == PopupLeft || side == PopupRight {
		before = anchor.Origin.X - gap - edge
		after = screen.W - edge - (anchor.Origin.X + anchor.Size.W + gap)
	} else {
		before = anchor.Origin.Y - gap - edge
		after = screen.H - edge - (anchor.Origin.Y + anchor.Size.H + gap)
	}
	if side == PopupTop || side == PopupLeft {
		return before, after
	}
	return after, before
}

// alignPopupLeftRight aligns a panel of size along anchor's height and
// returns its Y coordinate and how far down its edge the entrance grows from.
func alignPopupLeftRight(anchor ggui.Rect, size ggui.Size, align PopupAlignment, offset float64) (y, along float64) {
	y = anchor.Origin.Y
	switch align {
	case PopupCenter:
		return y + (anchor.Size.H-size.H)/2 + offset, .5
	case PopupEnd:
		return y + anchor.Size.H - size.H - offset, 1
	default:
		return y + offset, 0
	}
}

// alignPopupTopBottom aligns a panel of size along anchor's width (with
// logical start/end mirrored under RTL) and returns its X coordinate and
// how far across its edge the entrance grows from.
func alignPopupTopBottom(anchor ggui.Rect, size ggui.Size, align PopupAlignment, offset float64, rtl bool) (x, along float64) {
	x = anchor.Origin.X
	switch {
	case align == PopupCenter:
		return x + (anchor.Size.W-size.W)/2 + xutil.Pick(rtl, -offset, offset), .5
	case (align == PopupEnd) != rtl:
		return x + anchor.Size.W - size.W - offset, 1
	default:
		return x + offset, 0
	}
}
