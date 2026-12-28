package ggui

import (
	"image/color"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// nativePlaceholder is what a native slot shows while its view does not:
// before it is attached, while it is not presentable, and where none can be.
var nativePlaceholder = color.NRGBA{R: 24, G: 26, B: 30, A: 255}

// nativeWidget is the slot of a native view: it fills what it is given.
type nativeWidget struct {
	host *nativeHost
}

func (*nativeWidget) GGUIWidget(widgetseal.Token) {}

func (w *nativeWidget) Layout(c Constraints, _ Env) Size {
	width := c.MaxW
	if width <= 0 || width > 1e9 {
		width = c.MinW
	}
	height := c.MaxH
	if height <= 0 || height > 1e9 {
		height = c.MinH
	}
	return c.Constrain(Sz(width, height))
}

// Paint registers the slot's regions and paints what shows of the view in
// it: its texture, the transparent hole an underlay shows through, or the
// opaque placeholder. The window attaches and places the view once the
// frame has painted (Window.reconcileNativeViews).
func (w *nativeWidget) Paint(c *Canvas, r Rect) {
	if c == nil || w.host == nil || r.Empty() {
		return
	}
	clipRect := c.visibleWindowRect(r)
	if clipRect.Empty() {
		return
	}
	fullRect := r
	if c.space != nil {
		fullRect = c.space.window(r, false)
	}

	f := c.fs()
	h := w.host
	hitStart := len(f.hits)
	// Register a focusable hit region so Tab traversal and ggui focus tracking
	// see the slot and deliver KeyFocus/KeyBlur to nativeInput.
	c.HitKey(r, h.input)
	// A view that takes its pointer input from ggui gets what ggui's own
	// hit-testing routes to the slot: the same region takes the pointer, and
	// asks for the cursor the view wants, the OS having no surface to ask.
	if h.pointerSink(f.nativeWindow) != nil {
		h.input.origin = r.Origin
		c.HitPointer(r, h.input)
		if shape, ok := h.cursor(); ok {
			c.HitCursor(r, shape)
		}
	}
	hitEnd := len(f.hits)

	// Paint the texture, transparent hole, or opaque placeholder BEFORE appending
	// the paintedNativeSlot so the widget's own placeholder/texture draw never
	// records itself as an occluder via noteCover.
	punched := false
	switch mode := h.lastMode(); {
	case mode == nativeTexture:
		if tex := h.texture(); tex != nil {
			c.DrawImage(tex, r, ImageOptions{Fit: FitFill})
		} else {
			c.FillRect(r, nativePlaceholder)
		}
	case mode == nativeUnderlay && f.nativeWindow != nil && f.nativeWindow.natives.sink.supportsUnderlay && h.isLiveOn(f.nativeWindow):
		c.punchHole(r, clipRect)
		punched = true
	default:
		// Fallback opaque placeholder: no view, none attached yet, a failed
		// attach, a surface with no underlay (PlatformRemote), or a view
		// that is not presentable. No
		// alpha-0 hole is ever punched over one.
		c.FillRect(r, nativePlaceholder)
	}

	// Record the slot (both unclipped viewport bounds and clipped visible rect)
	// AFTER painting this widget so only subsequent overlapping draws occlude it.
	f.nativeSlots = append(f.nativeSlots, paintedNativeSlot{
		host:        h,
		bounds:      fullRect,
		clip:        clipRect,
		hitStart:    hitStart,
		hitEnd:      hitEnd,
		holePunched: punched,
	})
	f.nativeTileMask |= f.tileMask(clipRect)
}

// punchHole clears physical pixels to premultiplied alpha 0 so an OS underlay
// view behind the ggfx surface shows through. When painting inside an offscreen
// Canvas.Layer (c.Image != c.root().Image), it clears BOTH the offscreen layer
// (local coords) and the root window image (window coords) so compositing the
// layer source-over preserves the transparent hole.
func (c *Canvas) punchHole(localRect, clipWinRect Rect) {
	if c == nil || c.Image == nil || clipWinRect.Empty() {
		return
	}
	scale := c.Scale()
	root := c.root()
	if root != nil && root.Image != nil {
		px := snapDeviceRect(clipWinRect, scale).Intersect(root.Image.Bounds())
		if !px.Empty() {
			if sub, ok := root.Image.SubImage(px).(*ggfx.Image); ok {
				sub.Clear()
			}
		}
	}
	if root == nil || c.Image != root.Image {
		clippedLocal := localRect
		if c.clipped {
			clippedLocal = clippedLocal.Intersect(c.clip)
		}
		px := snapDeviceRect(clippedLocal, scale).Intersect(c.Image.Bounds())
		if !px.Empty() {
			if sub, ok := c.Image.SubImage(px).(*ggfx.Image); ok {
				sub.Clear()
			}
		}
	}
}
