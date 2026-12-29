package ggui

import (
	"image/color"
	"math"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// nativePlaceholder is what a native slot shows while its view does not:
// before it is attached, while it is not presentable, and where none can be.
var nativePlaceholder = color.NRGBA{R: 24, G: 26, B: 30, A: 255}

// nativeWidget is the slot of a native view: it fills what it is given.
type nativeWidget struct {
	host *nativeHost
	bare bool   // it shows nothing, not the placeholder, while the view does not
	alt  string // what a screen reader is told the view shows, if anything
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
	if w.alt != "" {
		c.Leaf(r, SemanticsNode{Role: RoleImage, Name: w.alt})
	}
	clipRect := c.visibleWindowRect(r)
	if clipRect.Empty() {
		return
	}
	fullRect := r
	if c.space != nil {
		fullRect = c.space.window(r, true)
	}

	f := c.fs()
	h := w.host
	hitStart := len(f.hits)
	// Register a focusable hit region so Tab traversal and ggui focus tracking
	// see the slot and deliver KeyFocus/KeyBlur to nativeInput.
	if h.takesFocus() {
		c.HitKey(r, h.input)
	}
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
	punched, drew := false, false
	switch mode := h.lastMode(); {
	case mode == nativeTexture && !f.nativeWindow.refusesNative(h):
		// The window takes up new images before it paints, but for a view
		// new to it, and a Probe, with no window, never does.
		if v, ok := h.view.(*TextureViewController); ok && !f.nativeWindow.drainsNative(h) {
			v.drainFrame()
		}
		if tex := h.texture(); tex != nil {
			c.drawInSlot(tex, r, h.fit())
			drew = true
		} else if !w.bare {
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
		drewTexture: drew,
		pixels:      slotPixels(r, c.Scale()),
		shown:       c.slotReach(r),
	})
	f.nativeTileMask |= f.tileMask(clipRect)
}

// snapSlot is r moved to whole device pixels, at the size slotPixels gives a
// texture view for it, so that an image of that size is not resampled. In a
// transformed space there are no whole pixels to move to.
func (c *Canvas) snapSlot(r Rect) Rect {
	if c.space != nil {
		return r
	}
	size := slotPixels(r, c.Scale())
	w, h := float64(size.X), float64(size.Y)
	// Not past the pixels r reaches, which a clip to r leaves.
	x := min(snapPx(c.px(r.Origin.X)), math.Ceil(c.px(r.Origin.X+r.Size.W))-w)
	y := min(snapPx(c.px(r.Origin.Y)), math.Ceil(c.px(r.Origin.Y+r.Size.H))-h)
	return Rct(Pt(c.dp(x), c.dp(y)), Sz(c.dp(w), c.dp(h)))
}

// drawInSlot draws img, an image of device pixels, in the slot r as f places
// it, on whole pixels where there are any.
func (c *Canvas) drawInSlot(img *ggfx.Image, r Rect, f ImageFit) {
	slot := c.snapSlot(r)
	size := img.Bounds().Size()
	at := f.Place(Sz(c.dp(float64(size.X)), c.dp(float64(size.Y))), slot)
	if at != slot && c.space == nil {
		x, y := snapPx(c.px(at.Origin.X)), snapPx(c.px(at.Origin.Y))
		w, h := max(snapPx(c.px(at.Size.W)), 1), max(snapPx(c.px(at.Size.H)), 1)
		at = Rct(Pt(c.dp(x), c.dp(y)), Sz(c.dp(w), c.dp(h)))
	}
	if at.Intersect(slot) != at {
		c = c.Clip(slot)
	}
	c.DrawImage(img, at, ImageOptions{Fit: FitFill})
}

// slotReach is the part of the window that an image drawn in the slot r may
// change, whatever region of it is being painted: what the layout's clips
// leave of it. It is a device pixel more than the slot, for the pixels it
// covers in part, and that before a Transform, whose filter spreads the edge
// as it scales. A scaled Layer does not tell where on the screen it puts what
// is painted in it: there it is the whole window.
func (c *Canvas) slotReach(r Rect) Rect {
	if c.fs().scaledLayers > 0 {
		return Rect{Size: c.fs().logical}
	}
	px := c.dp(1)
	r = c.layoutVisible(r).Grow(px)
	if c.space != nil {
		r = c.space.layoutWindow(r).Grow(px)
	}
	return r.Intersect(Rect{Size: c.fs().logical})
}

// layoutVisible is Visible but for the region a frame paints in part.
func (c *Canvas) layoutVisible(r Rect) Rect {
	if clip, ok := c.enclosingLayoutClip(); ok {
		return r.Intersect(clip)
	}
	return r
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
