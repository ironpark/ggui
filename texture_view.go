package ggui

import (
	"image"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/render"
)

// TextureViewConfig sets up a TextureViewController.
type TextureViewConfig struct {
	// Fit places a picture of another shape than the slot. The default,
	// FitContain, shows all of it; what is behind the view shows beside it.
	// FitNone draws a pixel of the picture to a pixel of the screen.
	Fit ImageFit
	// Alt describes the picture for a screen reader. Without one the view
	// stays out of the accessibility tree.
	Alt string
	// OnSlot, when set, is told what the view's slot has become: as it is
	// first shown, changes size, comes into sight or goes out of it. It is
	// where a camera is stopped and started, and a renderer told what size
	// to draw. It runs on the UI goroutine, between a frame's paint and the
	// next, and must not block. It is not called once the controller is
	// closed.
	OnSlot func(TextureSlot)
}

// TextureSlot is where a TextureView is shown.
type TextureSlot struct {
	// Pixels is the slot's size in device pixels. A picture of this size is
	// drawn pixel for pixel. It is zero until the view is first shown, and
	// stays what it was while the view is out of sight.
	Pixels image.Point
	// Scale is how many device pixels a logical one has there.
	Scale float64
	// Visible reports whether the view is on the screen: in a window that is
	// neither hidden nor minimized, and not scrolled or switched out of it.
	// A window that others cover counts, as does one the system hid with the
	// whole app.
	// It does not wait for a picture, so a source that runs only while the
	// view is visible makes its first.
	Visible bool
}

// TextureViewController shows, in the slot TextureView gives it, pictures
// made elsewhere: a camera's, a video decoder's, a map's or a game's. Make
// one for each view with NewTextureViewController and Close it with the
// source of its pictures. It lives on while no window shows it.
//
//	cam := ggui.NewTextureViewController(ggui.TextureViewConfig{
//		OnSlot: func(s ggui.TextureSlot) { source.Run(s.Visible) },
//	})
//	go source.Each(func(frame *image.RGBA) { cam.ShowPixels(frame) })
//
// A new picture repaints the view's slot alone, not the window. Pictures may
// come faster than frames: the latest is drawn, and those it overtook never
// are. Every method may be called from any goroutine.
type TextureViewController struct {
	host   *nativeHost
	alt    string
	onSlot func(TextureSlot)

	mu     sync.Mutex
	lease  nativeLease
	slot   TextureSlot
	fit    ImageFit
	closed bool
	// staged is the picture shown last, until a frame takes it up, and has
	// is whether there is one: a staged picture of no image clears the view.
	staged textureFrame
	has    bool
	cur    textureFrame // what the slot draws
	// retired is the picture cur replaced. It is let go by the drain after
	// the one that replaced it, for the frame being painted then may have
	// drawn it already.
	retired textureFrame
	free    []*ggfx.Image // ShowPixels' own, all of one size, to write again

	// pixMu guards pix, the rows of a picture with room between them.
	pixMu sync.Mutex
	pix   []byte
}

// textureFrame is a picture held by a TextureViewController.
type textureFrame struct {
	img     *ggfx.Image
	done    func()
	recycle bool
}

// letGo gives the picture up: nothing draws it any more.
func (f textureFrame) letGo(c *TextureViewController) {
	switch {
	case f.recycle && f.img != nil:
		c.recycle(f.img)
	case f.done != nil:
		f.done()
	case f.img != nil:
		f.img.Deallocate()
	}
}

// textureViewSpares is how many images ShowPixels keeps to write again. One
// picture is drawn, one waits and one is being let go of, at most, so that a
// steady source allocates no more than these.
const textureViewSpares = 2

// NewTextureViewController makes a controller with nothing to show yet.
func NewTextureViewController(cfg TextureViewConfig) *TextureViewController {
	c := &TextureViewController{alt: cfg.Alt, onSlot: cfg.OnSlot, fit: cfg.Fit}
	c.host = newNativeHost(c)
	// It never shows any other way, attached or not.
	c.host.mode = nativeTexture
	return c
}

// TextureView shows ctrl's picture. It fills the room it is given, so give it
// a size, and draws nothing until there is a picture: put behind it, in a
// Stack, what is to show until then. A controller is shown in one place at a
// time.
//
// It takes no input. Wrap it in a Custom to handle the pointer and the keys
// over it, as over any other widget.
func TextureView(ctrl *TextureViewController) Widget {
	if ctrl == nil {
		return &nativeWidget{bare: true}
	}
	return &nativeWidget{host: ctrl.host, bare: true, alt: ctrl.alt}
}

// Show shows img, in place of the picture before. The controller has img
// until nothing draws it any more, and then calls done, from any goroutine,
// for img to be drawn into or shown again; done must not block. With no done
// img is deallocated then, which gives the memory behind an image imported
// from a decoder or a camera back to it (see ggfx.NewExternalIOSurfaceImage,
// ggfx.NewExternalD3DTextureImage and ggfx.NewExternalDMABufImage).
//
// The image being shown may be drawn into and shown again, for a source that
// keeps to one image; the done of the last time is the one called. A nil img
// is Clear.
func (c *TextureViewController) Show(img *ggfx.Image, done func()) {
	next := textureFrame{img: img, done: done}
	if img == nil {
		next.done = nil
	}
	c.show(next)
}

func (c *TextureViewController) show(next textureFrame) {
	img := next.img
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		next.letGo(c)
		return
	}
	// An image c has already stays, under the done it is shown with now.
	var over textureFrame
	if c.has && c.staged.img != img && c.staged.img != c.cur.img {
		over = c.staged
	}
	if img != nil && img == c.cur.img {
		c.cur.done = next.done
		c.cur.recycle = next.recycle
	}
	if img != nil && img == c.retired.img {
		c.retired = textureFrame{}
	}
	c.staged, c.has = next, true
	l := c.lease
	c.mu.Unlock()
	over.letGo(c)
	l.frameReady()
}

// ShowPixels shows a copy of img, which the caller may change once it
// returns. Its pixels are uploaded on the calling goroutine, not the UI's.
func (c *TextureViewController) ShowPixels(img *image.RGBA) {
	if img == nil || img.Rect.Empty() {
		c.Clear()
		return
	}
	size := img.Rect.Size()
	tex := c.spare(size)
	if tex == nil {
		return
	}
	if row := 4 * size.X; img.Stride == row {
		tex.WritePixels(img.Pix[:row*size.Y])
	} else {
		c.pixMu.Lock()
		if n := row * size.Y; cap(c.pix) < n {
			c.pix = make([]byte, n)
		} else {
			c.pix = c.pix[:n]
		}
		for y := range size.Y {
			copy(c.pix[y*row:(y+1)*row], img.Pix[y*img.Stride:])
		}
		tex.WritePixels(c.pix)
		c.pixMu.Unlock()
	}
	c.show(textureFrame{img: tex, recycle: true})
}

// spare returns an image of size to write, or nil once c is closed.
func (c *TextureViewController) spare(size image.Point) *ggfx.Image {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	if n := len(c.free); n > 0 && c.free[n-1].Bounds().Size() == size {
		tex := c.free[n-1]
		c.free[n-1] = nil
		c.free = c.free[:n-1]
		c.mu.Unlock()
		return tex
	}
	c.mu.Unlock()
	AccountTexture(TextureImages, ImageBytes(size.X, size.Y, ggfx.PixelFormatRGBA))
	return render.NewBlank(size.X, size.Y)
}

// recycle keeps tex, which spare made and nothing draws now, to be written
// again, and drops the images kept of another size.
func (c *TextureViewController) recycle(tex *ggfx.Image) {
	size := tex.Bounds().Size()
	var drop []*ggfx.Image
	c.mu.Lock()
	if len(c.free) > 0 && c.free[0].Bounds().Size() != size {
		drop, c.free = c.free, nil
	}
	if c.closed || len(c.free) >= textureViewSpares {
		drop = append(drop, tex)
	} else {
		c.free = append(c.free, tex)
	}
	c.mu.Unlock()
	freeSpares(drop)
}

func freeSpares(imgs []*ggfx.Image) {
	for _, img := range imgs {
		size := img.Bounds().Size()
		AccountTexture(TextureImages, -ImageBytes(size.X, size.Y, ggfx.PixelFormatRGBA))
		img.Deallocate()
	}
}

// Clear takes the picture away: the view draws nothing until the next.
func (c *TextureViewController) Clear() { c.Show(nil, nil) }

// SetFit changes how a picture of another shape than the slot is placed.
func (c *TextureViewController) SetFit(f ImageFit) {
	c.mu.Lock()
	same := c.fit == f
	c.fit = f
	l := c.lease
	c.mu.Unlock()
	if !same {
		l.invalidate()
	}
}

// Slot returns where the view is shown now, as OnSlot was last told.
func (c *TextureViewController) Slot() TextureSlot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.slot
}

// Close lets go of the pictures c has and shows none from then on: one shown
// later is let go at once. Closing twice is harmless.
func (c *TextureViewController) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.slot.Visible = false
	held := [...]textureFrame{c.staged, c.cur, c.retired}
	if c.staged.img == c.cur.img {
		held[1] = textureFrame{}
	}
	c.staged, c.cur, c.retired, c.has = textureFrame{}, textureFrame{}, textureFrame{}, false
	free := c.free
	c.free = nil
	c.mu.Unlock()

	c.host.end()
	for _, f := range held {
		f.letGo(c)
	}
	freeSpares(free)
}

// What follows is the view's side of the core's contract (nativeView).

func (c *TextureViewController) nativeAttach(at nativeAttachment) (nativeMode, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lease = at.lease
	return nativeTexture, nil
}

func (c *TextureViewController) nativePlace(nativePlacement) {}
func (c *TextureViewController) nativeDetach()               {}

func (c *TextureViewController) nativeTexture() *ggfx.Image {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cur.img
}

func (c *TextureViewController) nativeFit() ImageFit {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.fit
}

func (c *TextureViewController) nativeFrameDrainer(*Window) nativeDrainer { return c }

// drainFrame takes up the picture shown last.
func (c *TextureViewController) drainFrame() {
	c.mu.Lock()
	old := c.retired
	c.retired = textureFrame{}
	if c.has {
		if c.staged.img != c.cur.img {
			c.retired = c.cur
		}
		c.cur, c.staged, c.has = c.staged, textureFrame{}, false
	}
	c.mu.Unlock()
	old.letGo(c)
}

func (c *TextureViewController) nativeSlotChanged(s nativeSlot) {
	slot := TextureSlot{Pixels: s.pixels, Scale: s.scale, Visible: s.visible}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.slot = slot
	c.mu.Unlock()
	if c.onSlot != nil {
		c.onSlot(slot)
	}
}
