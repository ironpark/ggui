package ggui

import (
	"errors"
	"image"
	"math"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggwd"
)

// textureBoard is a native view of the other kind than a WebView: an image
// it makes, on a goroutine of its own as a camera or a decoder does, at the
// size its slot has on the screen. Frames are staged with produce, from any
// goroutine, and taken up when the window drains it.
type textureBoard struct {
	host *nativeHost

	mu      sync.Mutex
	lease   nativeLease
	place   nativePlacement
	staged  *image.RGBA
	stagedX *ggfx.Image // an external image staged in place of pixels
	closed  bool
	attach  int
	detach  int
	drains  int
	onFocus []bool

	// The UI goroutine's.
	tex      *ggfx.Image
	retiring []*ggfx.Image // replaced by the last drain
	retired  []*ggfx.Image // replaced by the one before, drawn no more
	pointers []nativePointer
	wheels   []nativeWheel
	keys     []nativeKey
	texts    []string
	shape    CursorShape
}

func newTextureBoard() *textureBoard {
	b := &textureBoard{}
	b.host = newNativeHost(b)
	return b
}

func (b *textureBoard) widget() Widget { return &nativeWidget{host: b.host} }

func (b *textureBoard) nativeAttach(at nativeAttachment) (nativeMode, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nativeNone, errors.New("closed")
	}
	b.lease = at.lease
	b.attach++
	return nativeTexture, nil
}

func (b *textureBoard) nativePlace(p nativePlacement) {
	b.mu.Lock()
	b.place = p
	b.mu.Unlock()
}

func (b *textureBoard) nativeDetach() {
	b.mu.Lock()
	b.detach++
	b.mu.Unlock()
}

func (b *textureBoard) nativePresentable() bool     { return b.tex != nil }
func (b *textureBoard) nativeTexture() *ggfx.Image  { return b.tex }
func (b *textureBoard) nativeSetFocused(focus bool) { b.onFocus = append(b.onFocus, focus) }

func (b *textureBoard) nativePointerSink() nativePointerSink { return b }
func (b *textureBoard) nativeKeySink() nativeKeySink         { return b }
func (b *textureBoard) nativeCursor() (CursorShape, bool)    { return b.shape, true }
func (b *textureBoard) sendPointer(p nativePointer)          { b.pointers = append(b.pointers, p) }
func (b *textureBoard) sendWheel(w nativeWheel)              { b.wheels = append(b.wheels, w) }
func (b *textureBoard) sendKey(k nativeKey) bool             { b.keys = append(b.keys, k); return true }
func (b *textureBoard) sendText(s string)                    { b.texts = append(b.texts, s) }

func (b *textureBoard) nativeFrameDrainer(*Window) nativeDrainer { return b }

func (b *textureBoard) drainFrame() {
	b.mu.Lock()
	b.drains++
	img, ext := b.staged, b.stagedX
	b.staged, b.stagedX = nil, nil
	b.mu.Unlock()
	for _, t := range b.retired {
		t.Deallocate()
	}
	clear(b.retired)
	b.retired, b.retiring = b.retiring, b.retired[:0]
	if ext != nil {
		if b.tex != nil {
			b.retiring = append(b.retiring, b.tex)
		}
		b.tex = ext
		return
	}
	if img == nil {
		return
	}
	if b.tex == nil || b.tex.Bounds() != img.Bounds() {
		if b.tex != nil {
			b.retiring = append(b.retiring, b.tex)
		}
		b.tex = ggfx.NewImage(img.Rect.Dx(), img.Rect.Dy())
	}
	b.tex.WritePixels(img.Pix)
}

// produce stages a frame. Any goroutine.
func (b *textureBoard) produce(img *image.RGBA) {
	b.mu.Lock()
	b.staged = img
	l := b.lease
	b.mu.Unlock()
	l.frameReady()
}

func (b *textureBoard) placed() nativePlacement {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.place
}

func (b *textureBoard) counts() (attach, detach, drains int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.attach, b.detach, b.drains
}

func (b *textureBoard) Close() {
	b.mu.Lock()
	b.closed = true
	ext := b.stagedX
	b.staged, b.stagedX = nil, nil
	b.mu.Unlock()
	if ext != nil {
		ext.Deallocate()
	}
	owner, _, _ := b.host.release()
	wakeWindow(owner)
	if b.tex != nil {
		b.tex.Deallocate()
		b.tex = nil
	}
	for _, t := range append(b.retiring, b.retired...) {
		t.Deallocate()
	}
	b.retiring, b.retired = nil, nil
}

func blank(w, h int) *image.RGBA { return image.NewRGBA(image.Rect(0, 0, w, h)) }

// A window that shows one view after another, as a list of videos scrolled
// through does, drains the views it shows, not every one it ever met.
func TestNativeWindowForgetsTheDrainersOfViewsGone(t *testing.T) {
	cur := State[*textureBoard](nil)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if b := reactive.Get(cur); b != nil {
				c.Paint(b.widget(), Rct(Pt(0, 0), Sz(100, 80)))
			}
		})
	}, Sz(200, 100))
	defer p.Close()
	var all []*textureBoard
	for range 20 {
		b := newTextureBoard()
		all = append(all, b)
		RunAction(SetTo(cur, b))
		p.Step(16 * time.Millisecond)
		b.produce(blank(100, 80))
		settle(t, p)
	}
	_, _, before := all[0].counts()
	all[19].produce(blank(100, 80))
	settle(t, p)
	if _, _, after := all[0].counts(); after != before {
		t.Errorf("a view gone since 19 views ago was drained %d times by a frame", after-before)
	}
	if n := len(p.w.natives.drainers); n > 1 {
		t.Errorf("the window holds %d drainers with one view shown", n)
	}
	for _, b := range all {
		b.Close()
	}
}

// The focus of a texture view is ggui's own: the host reports it without
// the view having to.
func TestNativeTextureFocusIsReported(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	other := &hoverTracker{}
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(b.widget(), Rct(Pt(0, 0), Sz(100, 80)))
			c.HitKey(Rct(Pt(120, 0), Sz(60, 60)), noopKeyHandler{})
			c.HitPointer(Rct(Pt(120, 0), Sz(60, 60)), other)
		})
	}, Sz(200, 100))
	defer p.Close()
	p.Step(0)
	b.produce(blank(100, 80))
	settle(t, p)
	p.Click(Pt(50, 40))
	settle(t, p)
	if !reactive.Peek(b.host.focused) {
		t.Error("a click focused the view and the host does not say so")
	}
	if len(b.onFocus) == 0 || !b.onFocus[len(b.onFocus)-1] {
		t.Fatalf("the view was told of its focus %v", b.onFocus)
	}
	p.Click(Pt(150, 30))
	settle(t, p)
	if reactive.Peek(b.host.focused) || b.onFocus[len(b.onFocus)-1] {
		t.Errorf("focus went elsewhere; the host says %v, the view heard %v", reactive.Peek(b.host.focused), b.onFocus)
	}
}

// A new frame of a small texture view is no reason to paint the window.
func TestNativeTextureFramePaintsItsSlotAlone(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	slot := Rct(Pt(20, 20), Sz(100, 80))
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(b.widget(), slot)
		})
	}, Sz(800, 600))
	defer p.Close()
	p.Step(0)
	b.produce(blank(100, 80))
	settle(t, p)
	b.produce(blank(100, 80))
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FramePartial {
		t.Errorf("a frame of the view painted %v over %v, want its slot in part", fr.Painted, fr.Damage)
	} else if !heldBy(fr.Damage, slot) || areaOf(fr.Damage) > 1.3*slot.Size.W*slot.Size.H {
		t.Errorf("a frame of the view painted %v, want its slot %v and little more", fr.Damage, slot)
	}
}

// The view learns the size its slot has on the screen in device pixels,
// where the slot begins and ends between them too.
func TestNativeTexturePlacementAtFractions(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(b.widget(), Rct(Pt(10.5, 10.5), Sz(100, 80)))
		})
	}, Sz(200, 200))
	defer p.Close()
	p.Step(0)
	if got := b.placed().pixels; got != image.Pt(100, 80) {
		t.Errorf("a slot of 100 by 80 at 10.5 was placed as %v", got)
	}
}

// A texture view hears the pointer, the wheel and the keys its slot gets, in
// its own coordinates, and takes nothing held to the window it moves to.
func TestNativeTextureInputAndMovingWindows(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	b.shape = CursorShapeCrosshair
	window := func(show *StateValue[bool]) *WindowProbe {
		return NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(show) {
					c.Paint(b.widget(), Rct(Pt(20, 10), Sz(100, 80)))
				}
			})
		}, Sz(300, 200))
	}
	inA, inB := State(true), State(false)
	pa, pb := window(inA), window(inB)
	defer pa.Close()
	defer pb.Close()
	pa.Step(0)
	pb.Step(0)
	b.produce(blank(100, 80))
	settle(t, pa)

	pa.Press(Pt(50, 40))
	pa.Step(16 * time.Millisecond)
	pa.handle(ggwd.KeyEvent{Key: KeyB, Pressed: true})
	pa.Text("b")
	pa.Step(16 * time.Millisecond)
	pa.Scroll(Pt(50, 40), Pt(0, -3))
	pa.Step(16 * time.Millisecond)
	down := false
	for _, e := range b.pointers {
		if e.kind == nativePointerDown {
			down = e.x == 30 && e.y == 30 && e.button == nativeButtonLeft && e.clickCount == 1
		}
	}
	if !down || len(b.wheels) == 0 || len(b.texts) != 1 || len(b.keys) == 0 || !b.keys[0].pressed {
		t.Fatalf("pointers %+v wheels %+v keys %+v texts %q", b.pointers, b.wheels, b.keys, b.texts)
	}

	// Moved with the button and the key down, to a window that shows its
	// image at once, for it has one.
	b.pointers, b.keys = nil, nil
	RunAction(SetTo(inA, false))
	RunAction(SetTo(inB, true))
	pb.Step(16 * time.Millisecond)
	pa.Step(16 * time.Millisecond)
	settle(t, pb)
	settle(t, pa)
	up, left := false, false
	for _, e := range b.pointers {
		up = up || e.kind == nativePointerUp
		left = left || e.kind == nativePointerLeave
	}
	if !up || !left || len(b.keys) == 0 || b.keys[0].pressed {
		t.Errorf("the view moved with the button or the key held: pointers %+v keys %+v", b.pointers, b.keys)
	}
	if owner, _ := b.host.owners(); owner != pb.w {
		t.Fatal("the second window does not have the view")
	}
	if !b.placed().visible {
		t.Error("the view is hidden in the window it moved to")
	}
	if reactive.Peek(b.host.focused) {
		t.Error("the focus followed the view")
	}

	// Its frames go to the window that has it, there in part.
	b.produce(blank(100, 80))
	if fr := pa.Step(16 * time.Millisecond); fr.Painted != FrameSkipped {
		t.Errorf("the window it left painted %v for its frame", fr.Painted)
	}
	if fr := pb.Step(16 * time.Millisecond); fr.Painted != FramePartial {
		t.Errorf("the window it is in painted %v for its frame", fr.Painted)
	}
}

// A lease that ended asks nothing of the window it was for.
func TestNativeFrameReadyOfAnEndedLease(t *testing.T) {
	b := newTextureBoard()
	show := State(true)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(show) {
				c.Paint(b.widget(), Rct(Pt(20, 10), Sz(100, 80)))
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.Step(0)
	b.produce(blank(100, 80))
	settle(t, p)
	RunAction(SetTo(show, false))
	settle(t, p)
	b.produce(blank(100, 80))
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameSkipped {
		t.Errorf("a frame of a view not shown painted %v", fr.Painted)
	}
	b.Close()
	b.produce(blank(100, 80))
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FrameSkipped {
		t.Errorf("a frame of a view closed painted %v", fr.Painted)
	}
}

// The first frame may be taken up by a window that has just painted the
// placeholder: the slot is painted whole again, for only that registers what
// brings the view its pointer.
func TestNativeTextureFirstFrameAfterThePaint(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	stage := false
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(b.widget(), Rct(Pt(20, 10), Sz(100, 80)))
			if stage {
				stage = false
				b.mu.Lock()
				b.staged = blank(100, 80)
				b.mu.Unlock()
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.Step(0)
	stage = true
	p.w.Repaint()
	p.Step(16 * time.Millisecond)
	b.mu.Lock()
	l := b.lease
	b.mu.Unlock()
	l.frameReady()
	settle(t, p)
	p.Press(Pt(50, 40))
	settle(t, p)
	if len(b.pointers) == 0 {
		t.Error("the view shows its image and heard nothing of a press on it")
	}
}

// Whatever a slot is turned or scaled by, its view makes an image of the
// slot's own shape.
func TestNativeTexturePixelsUnderATransform(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Clip(Rct(Pt(160, 30), Sz(80, 40))).Transform(Affine{}.Rotate(math.Pi/2).Translate(200, 20), func(c *Canvas) {
				c.Paint(b.widget(), Rct(Pt(0, 0), Sz(100, 50)))
			})
		})
	}, Sz(300, 200))
	defer p.Close()
	p.Step(0)
	if got := b.placed(); got.pixels != image.Pt(100, 50) || got.bounds.Dx() > 51 || got.bounds.Dy() < 100 {
		t.Errorf("a slot of 100 by 50 turned a quarter has %v pixels in %v", got.pixels, got.bounds)
	}
}

// A drainer frees an image two calls after it was replaced, as the Linux
// WebView's does: it is called often enough once its last view went, and then
// let go; a window that closed holds none.
func TestNativeDrainersFreeWhatWasReplaced(t *testing.T) {
	for _, how := range []string{"unmounted", "closed view", "hidden window", "closed window"} {
		t.Run(how, func(t *testing.T) {
			b := newTextureBoard()
			defer b.Close()
			show := State(true)
			p := NewWindowProbe(func() Widget {
				return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
					if reactive.Get(show) {
						c.Paint(b.widget(), Rct(Pt(20, 10), Sz(100, 80)))
					}
				})
			}, Sz(300, 200))
			defer p.Close()
			p.Step(0)
			b.produce(blank(100, 80))
			settle(t, p)
			_, _, before := b.counts()
			want := 3
			switch how {
			case "unmounted":
				RunAction(SetTo(show, false))
			case "closed view":
				// Its slot stays a while, then goes.
				b.Close()
				settle(t, p)
				RunAction(SetTo(show, false))
			case "hidden window":
				p.w.Hide()
				RunAction(SetTo(show, false))
				p.w.Show()
			case "closed window":
				p.w.Close()
				want = 0
			}
			for range 6 {
				p.Step(16 * time.Millisecond)
			}
			if _, _, after := b.counts(); after-before < want {
				t.Errorf("drained %d times once the view went, want %d", after-before, want)
			}
			if n := &p.w.natives; len(n.drainers) != 0 || len(n.leaving) != 0 {
				t.Errorf("the window holds %d drainers and %d leaving", len(n.drainers), len(n.leaving))
			}
		})
	}
}

// A slot that a frame painted in part finds gone is let go: its view hears no
// click where it was.
func TestNativeTextureGoneFromAPartialFrame(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	show := true
	at := Rct(Pt(20, 10), Sz(100, 80))
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if show {
				c.Paint(b.widget(), at)
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.Step(0)
	b.produce(blank(100, 80))
	settle(t, p)
	show = false
	p.w.RepaintRect(at)
	settle(t, p)
	p.Click(Pt(50, 40))
	settle(t, p)
	if _, detach, _ := b.counts(); detach != 1 || len(b.pointers) != 0 {
		t.Errorf("gone, the view was detached %d times and heard %+v", detach, b.pointers)
	}
}

// refusingBoard is a view that attaches in no window but one.
type refusingBoard struct {
	*textureBoard
	only *Window
}

func (b *refusingBoard) nativeCanAttach(w *Window, _ bool) bool { return w == b.only }

// A window a view would not attach in shows its placeholder, comes to rest,
// and leaves the view to the window that has it.
func TestNativeTextureRefusedByAWindow(t *testing.T) {
	b := &refusingBoard{textureBoard: newTextureBoard()}
	b.host = newNativeHost(b)
	defer b.Close()
	window := func() *WindowProbe {
		return NewWindowProbe(func() Widget { return b.widget() }, Sz(100, 80))
	}
	pa, pb := window(), window()
	defer pa.Close()
	defer pb.Close()
	b.only = pa.w
	pa.Step(0)
	b.produce(blank(100, 80))
	settle(t, pa)
	pb.Step(0)
	settle(t, pb)
	_, _, before := b.counts()
	pb.w.Repaint()
	settle(t, pb)
	if _, _, after := b.counts(); after != before {
		t.Errorf("a window without the view drained it %d times", after-before)
	}
	if !pb.w.refusesNative(b.host) {
		t.Error("the window without the view draws its image")
	}
	if owner, _ := b.host.owners(); owner != pa.w {
		t.Error("the view was taken from the window that shows it")
	}
}

// The new frames of a view are no news to a screen reader: they bring no
// whole frame to tell it.
func TestNativeTextureFrameLeavesSemanticsBe(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(b.widget(), Rct(Pt(20, 20), Sz(100, 80)))
		})
	}, Sz(800, 600))
	defer p.Close()
	p.Step(0)
	b.produce(blank(100, 80))
	_ = p.w.Semantics()
	settle(t, p)
	b.produce(blank(100, 80))
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FramePartial || fr.Next {
		t.Errorf("painted %v, and asks for another frame: %v", fr.Painted, fr.Next)
	}
}

// A steady source writes the same few images over and over.
func TestTextureViewWritesItsImagesAgain(t *testing.T) {
	ctrl := NewTextureViewController(TextureViewConfig{})
	defer ctrl.Close()
	p := NewWindowProbe(func() Widget { return TextureView(ctrl) }, Sz(80, 60))
	defer p.Close()
	used := map[*ggfx.Image]bool{}
	for range 100 {
		ctrl.ShowPixels(blank(80, 60))
		p.Step(16 * time.Millisecond)
		used[ctrl.nativeTexture()] = true
	}
	if len(used) > 3 {
		t.Errorf("100 pictures took %d images", len(used))
	}
}

// Only a view with a use for the keys is a place for the focus.
func TestTextureViewRegistersNoRegion(t *testing.T) {
	ctrl := NewTextureViewController(TextureViewConfig{})
	defer ctrl.Close()
	b := newTextureBoard()
	defer b.Close()
	for _, c := range []struct {
		w    Widget
		want bool
	}{{TextureView(ctrl), false}, {b.widget(), true}} {
		p := NewWindowProbe(func() Widget { return c.w }, Sz(80, 60))
		settle(t, p)
		p.w.input.pendingFocus = nil
		p.Key("Tab")
		p.Step(16 * time.Millisecond)
		if got := p.w.input.focused != nil; got != c.want {
			t.Errorf("Tab focused a region: %v, want %v", got, c.want)
		}
		p.Close()
	}
}

// A source hears of its window being minimized and brought back, with no
// frame painted to tell it by, and of no other change of the window's state.
func TestTextureViewTellsOfMinimizing(t *testing.T) {
	var told []bool
	ctrl := NewTextureViewController(TextureViewConfig{OnSlot: func(s TextureSlot) { told = append(told, s.Visible) }})
	defer ctrl.Close()
	p := NewWindowProbe(func() Widget { return TextureView(ctrl) }, Sz(200, 150))
	defer p.Close()
	settle(t, p)
	for _, st := range []ggwd.WindowState{
		ggwd.WindowStateMaximized, ggwd.WindowStateMinimized, ggwd.WindowStateMinimized,
		ggwd.WindowStateNormal, ggwd.WindowStateMaximized,
	} {
		p.w.onWindowEvent(ggwd.WindowStateEvent{State: st})
	}
	if !slices.Equal(told, []bool{true, false, true}) {
		t.Errorf("told it is visible as %v, want shown, minimized and back", told)
	}
}

// Producers on goroutines of their own, as decoders are, while the window
// scrolls the view in and out of sight: for the race detector.
func TestNativeTextureProducersRace(t *testing.T) {
	b := newTextureBoard()
	defer b.Close()
	show := State(true)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(show) {
				c.Paint(b.widget(), Rct(Pt(20, 10), Sz(100, 80)))
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.Step(0)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			// One frame at least, and turns taken with the window: with few
			// processors its frames may all pass before a producer runs.
			for {
				b.produce(blank(100, 80))
				select {
				case <-stop:
					return
				default:
					runtime.Gosched()
				}
			}
		})
	}
	for i := range 200 {
		if i%10 == 9 {
			RunAction(SetTo(show, i%20 == 19))
		}
		p.Step(16 * time.Millisecond)
		runtime.Gosched()
	}
	close(stop)
	wg.Wait()
	settle(t, p)
	b.produce(blank(100, 80))
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FramePartial {
		t.Errorf("a frame announced after the race painted %v", fr.Painted)
	}
}

// What a frame of a 320 by 180 camera costs the window around it, a list of
// 400 rows of text: with invalidate, which paints the window, and frameReady.
func BenchmarkNativeTextureFrame(b *testing.B) {
	for _, whole := range []bool{true, false} {
		b.Run(map[bool]string{true: "invalidate", false: "frameReady"}[whole], func(b *testing.B) {
			board := newTextureBoard()
			defer board.Close()
			p := NewWindowProbe(func() Widget {
				return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
					for i := range 400 {
						c.DrawTextStyle("a row of the list beside the camera", TextStyle{Size: 8}, Pt(float64(i%4)*300, float64(i/4)*9))
					}
					c.Paint(board.widget(), Rct(Pt(900, 700), Sz(320, 180)))
				})
			}, Sz(1280, 900))
			defer p.Close()
			p.Step(0)
			img := blank(320, 180)
			board.produce(img)
			for range 5 {
				p.Step(16 * time.Millisecond)
			}
			b.ReportAllocs()
			for b.Loop() {
				board.mu.Lock()
				board.staged = img
				l := board.lease
				board.mu.Unlock()
				if whole {
					l.invalidate()
				} else {
					l.frameReady()
				}
				p.Step(16 * time.Millisecond)
			}
		})
	}
}
