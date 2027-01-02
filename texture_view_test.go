package ggui_test

import (
	"fmt"
	"image"
	"image/color"
	"math/rand"
	"os"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ggstaxx/ggfx"
	. "github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
)

// These use what an application can, and nothing more.

const tick = 16 * time.Millisecond

// viewAt shows ctrl at at while show is set, over a window otherwise empty.
func viewAt(ctrl *TextureViewController, at *StateValue[Rect], show *StateValue[bool]) Builder {
	return func() Widget {
		return Leaf(
			func(lc *Layout, c Constraints) Size { lc.Present(); return c.Max() },
			func(pc *Paint) {
				if pc.Get(show) {
					pc.Canvas().Paint(TextureView(ctrl), pc.Get(at))
				}
			})
	}
}

func rest(t *testing.T, p *WindowProbe) {
	t.Helper()
	for range 12 {
		if p.Step(tick).Painted == FrameSkipped {
			return
		}
	}
	t.Fatal("the window never came to rest")
}

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

// Each picture shown is let go of once, and not while the slot draws it or
// may yet, whatever becomes of the view and its window meanwhile.
func TestTextureViewLetsGoOfEachPictureOnce(t *testing.T) {
	for seed := range int64(300) {
		rng := rand.New(rand.NewSource(seed))
		at, show := State(Rct(Pt(10, 10), Sz(80, 60))), State(true)
		ctrl := NewTextureViewController(TextureViewConfig{})
		p := NewWindowProbe(viewAt(ctrl, at, show), Sz(200, 150))
		other := NewWindowProbe(viewAt(ctrl, at, show), Sz(200, 150))

		done := map[int]int{}
		shown, last := 0, -1
		log := ""
		for range 40 {
			switch op := rng.Intn(12); op {
			case 0, 1, 2, 3:
				id := shown
				shown++
				last = id
				ctrl.Show(ggfx.NewImage(8, 8), func() { done[id]++ })
				log += fmt.Sprint(" show", id)
			case 4:
				ctrl.Clear()
				last = -1
				log += " clear"
			case 5:
				RunAction(ToggleOn(show))
				log += " toggle"
			case 6:
				p.Window().Hide()
				log += " hide"
			case 7:
				p.Window().Show()
				log += " unhide"
			case 8:
				other.Window().Repaint()
				other.Step(tick)
				log += " other"
			default:
				p.Step(tick)
				log += " step"
			}
			if last >= 0 && done[last] != 0 {
				t.Fatalf("seed %d: picture %d was let go of while it is the one to show:%s", seed, last, log)
			}
			if held := shown - len(done); held > 3 {
				t.Fatalf("seed %d: the view holds %d pictures:%s", seed, held, log)
			}
		}
		// Closed in any order, and shown one more after.
		ends := []func(){ctrl.Close, p.Close, other.Close}
		rng.Shuffle(len(ends), func(i, j int) { ends[i], ends[j] = ends[j], ends[i] })
		for _, end := range ends {
			end()
		}
		ctrl.Close()
		ctrl.Show(ggfx.NewImage(8, 8), func() { done[shown]++ })
		for id := range shown + 1 {
			if done[id] != 1 {
				t.Fatalf("seed %d: picture %d was let go of %d times:%s", seed, id, done[id], log)
			}
		}
	}
}

// An image shown again, drawn into since, stays the view's until another
// takes its place, and then the last done is the one called.
func TestTextureViewShowsAnImageAgain(t *testing.T) {
	at, show := State(Rct(Pt(10, 10), Sz(80, 60))), State(true)
	ctrl := NewTextureViewController(TextureViewConfig{})
	defer ctrl.Close()
	p := NewWindowProbe(viewAt(ctrl, at, show), Sz(200, 150))
	defer p.Close()
	a, b := ggfx.NewImage(80, 60), ggfx.NewImage(80, 60)
	var said []string
	say := func(s string) func() { return func() { said = append(said, s) } }

	ctrl.Show(a, say("a1"))
	rest(t, p)
	ctrl.Show(a, say("a2"))
	if p.Step(tick).Painted != FramePartial {
		t.Error("the image shown again was not painted again")
	}
	ctrl.Show(a, say("a3"))
	ctrl.Show(b, say("b1"))
	if len(said) != 0 {
		t.Errorf("let go of %v while a is drawn", said)
	}
	rest(t, p)
	if !slices.Equal(said, []string{"a3"}) {
		t.Errorf("let go of %v, want a3 alone", said)
	}
	ctrl.Show(b, say("b2"))
	ctrl.Close()
	if !slices.Equal(said, []string{"a3", "b2"}) {
		t.Errorf("closed as b was shown again, it let go of %v, want a3 and b2", said)
	}
}

// The view is told of its slot's size before it has a picture, and of coming
// into sight and out of it by every way there is.
func TestTextureViewTellsItsSlot(t *testing.T) {
	at, show := State(Rct(Pt(10, 10), Sz(80, 60))), State(true)
	var told []TextureSlot
	ctrl := NewTextureViewController(TextureViewConfig{OnSlot: func(s TextureSlot) { told = append(told, s) }})
	p := NewWindowProbe(viewAt(ctrl, at, show), Sz(200, 150))
	defer p.Close()
	expect := func(what string, want ...TextureSlot) {
		t.Helper()
		if !slices.Equal(told, want) {
			t.Errorf("%s: told %v, want %v", what, told, want)
		}
		if len(want) > 0 && ctrl.Slot() != want[len(want)-1] {
			t.Errorf("%s: Slot is %v, want %v", what, ctrl.Slot(), want[len(want)-1])
		}
		told = nil
	}
	in := TextureSlot{Pixels: image.Pt(80, 60), Scale: 1, Visible: true}
	out := in
	out.Visible = false

	rest(t, p)
	expect("first frame", in)
	ctrl.ShowPixels(solid(80, 60, color.RGBA{A: 255}))
	rest(t, p)
	expect("a picture")
	RunAction(SetTo(at, Rct(Pt(30, 20), Sz(80, 60))))
	rest(t, p)
	expect("moved")
	RunAction(SetTo(show, false))
	rest(t, p)
	expect("taken out", out)
	RunAction(SetTo(show, true))
	rest(t, p)
	expect("put back", in)
	p.Window().Hide()
	expect("window hidden", out)
	p.Window().Show()
	rest(t, p)
	expect("window shown", in)
	// From a handler or posted work the window is hidden with a frame under
	// way, which still paints.
	p.Window().Post(p.Window().Hide)
	p.Step(tick)
	expect("window hidden in a frame", out)
	p.Window().Show()
	expect("window shown after that, before it has painted", in)
	rest(t, p)
	RunAction(SetTo(at, Rct(Pt(500, 500), Sz(80, 60))))
	rest(t, p)
	expect("scrolled out", out)
	RunAction(SetTo(at, Rct(Pt(150, 100), Sz(100, 90))))
	rest(t, p)
	expect("scrolled partly in, larger", TextureSlot{Pixels: image.Pt(100, 90), Scale: 1, Visible: true})
	p.Close()
	expect("window closed", TextureSlot{Pixels: image.Pt(100, 90), Scale: 1})
	ctrl.Close()
	expect("closed")
}

// A view may be ended, and others started, from what tells it of its slot.
func TestTextureViewClosedByItsSlot(t *testing.T) {
	at, show := State(Rct(Pt(10, 10), Sz(80, 60))), State(true)
	var ctrl *TextureViewController
	calls := 0
	ctrl = NewTextureViewController(TextureViewConfig{OnSlot: func(s TextureSlot) {
		calls++
		ctrl.SetFit(FitCover)
		ctrl.ShowPixels(solid(4, 4, color.RGBA{A: 255}))
		if !s.Visible {
			ctrl.Close()
		}
	}})
	p := NewWindowProbe(viewAt(ctrl, at, show), Sz(200, 150))
	defer p.Close()
	rest(t, p)
	RunAction(SetTo(show, false))
	rest(t, p)
	RunAction(SetTo(show, true))
	rest(t, p)
	if calls != 2 {
		t.Errorf("told of the slot %d times, want 2: shown, and taken out", calls)
	}
}

// A new picture paints the slot alone, one of another shape too; what
// changes more than the picture paints the window.
func TestTextureViewPaintsItsSlotAlone(t *testing.T) {
	at, show := State(Rct(Pt(10, 10), Sz(80, 60))), State(true)
	ctrl := NewTextureViewController(TextureViewConfig{})
	defer ctrl.Close()
	p := NewWindowProbe(viewAt(ctrl, at, show), Sz(200, 150))
	defer p.Close()
	ctrl.ShowPixels(solid(80, 60, color.RGBA{A: 255}))
	rest(t, p)
	for i, size := range []image.Point{{80, 60}, {40, 60}, {300, 20}} {
		ctrl.ShowPixels(solid(size.X, size.Y, color.RGBA{A: 255}))
		if fr := p.Step(tick); fr.Painted != FramePartial || fr.Next {
			t.Errorf("picture %d: painted %v, and asks for another frame: %v", i, fr.Painted, fr.Next)
		}
	}
	ctrl.Clear()
	rest(t, p)
	ctrl.SetFit(FitContain)
	if got := p.Step(tick).Painted; got != FrameSkipped {
		t.Errorf("the fit it had painted %v", got)
	}
	ctrl.SetFit(FitFill)
	if got := p.Step(tick).Painted; got != FrameWhole {
		t.Errorf("another fit painted %v", got)
	}
}

// Pictures of one size, however many, take a few images and no more, and
// Close gives them all back.
func TestTextureViewReusesItsImages(t *testing.T) {
	// ShowPixels keeps its handles private. Run this test alone in a fresh
	// process so only this view contributes to the Images delta. Even a
	// serial test can otherwise see cleanups from earlier tests.
	const marker = "GGUI_TEST_TEXTURE_VIEW"
	if os.Getenv(marker) != t.Name() {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), marker+"="+t.Name())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated texture view: %v\n%s", err, out)
		}
		return
	}
	at, show := State(Rct(Pt(10, 10), Sz(80, 60))), State(true)
	before := inspect.ReadTextureBytes().Images
	ctrl := NewTextureViewController(TextureViewConfig{})
	t.Cleanup(ctrl.Close)
	p := NewWindowProbe(viewAt(ctrl, at, show), Sz(200, 150))
	defer p.Close()
	const one = 80 * 60 * 4
	for i := range 200 {
		for range i % 4 {
			ctrl.ShowPixels(solid(80, 60, color.RGBA{A: 255}))
		}
		p.Step(tick)
		if held := inspect.ReadTextureBytes().Images - before; i > 0 && (held < one || held > 5*one || held%one != 0) {
			t.Fatalf("frame %d: the view holds %d bytes, want 1 to 5 images of %d bytes", i, held, one)
		}
	}
	for i := range 20 {
		ctrl.ShowPixels(solid(20+i, 30, color.RGBA{A: 255}))
		p.Step(tick)
	}
	ctrl.Close()
	if left := inspect.ReadTextureBytes().Images - before; left != 0 {
		t.Errorf("a closed view keeps %d bytes of images", left)
	}
}

// typist is what an application puts around a TextureView that is typed
// into: a remote screen, a terminal, a map with a search of its own.
type typist struct {
	view      ChildSlot
	ime       IME
	rect      Rect
	drag      []Point
	composing string
	text      string
	keys      []KeyboardKey
}

func (n *typist) Layout(lc *Layout, c Constraints) Size {
	size := lc.Measure(n.view, c)
	lc.Place(n.view, Pt(0, 0))
	return size
}

func (n *typist) Paint(pc *Paint) {
	n.rect = pc.Rect()
	pc.Child(n.view)
	pc.Canvas().HitKey(pc.Rect(), n)
}

func (n *typist) HandleKey(ev KeyEvent) {
	switch ev.Kind {
	case KeyText:
		n.ime.Typed(ev.Text)
	case KeyPress:
		n.keys = append(n.keys, ev.Key)
	}
}

func (n *typist) HandleTick() bool {
	took, _ := n.ime.Update(image.Rect(0, 0, 1, 16))
	return took
}

// composer is an input method that says what it is told to.
type composer struct {
	h    IMEHandler
	next []func(IMEHandler)
}

func (c *composer) Update(image.Rectangle) (bool, error) {
	if len(c.next) == 0 {
		return false, nil
	}
	c.next[0](c.h)
	c.next = c.next[1:]
	return true, nil
}
func (c *composer) Confirm()              {}
func (c *composer) Cancel()               {}
func (c *composer) Rebase(string, string) {}
func (c *composer) Typed(s string)        { c.h.Commit(s) }

// The pointer, the keys and an input method's composition reach a widget
// around the view, which itself takes none of them and is no stop for Tab.
func TestTextureViewLeavesInputToWhatIsAround(t *testing.T) {
	ctrl := NewTextureViewController(TextureViewConfig{})
	defer ctrl.Close()
	im := &composer{}
	defer SetIME(func(h IMEHandler) IME { im.h = h; return im })()
	var node *typist
	p := NewWindowProbe(func() Widget {
		return Custom(func(m *Mount) *typist {
			n := &typist{view: m.Slot(TextureView(ctrl))}
			n.ime = NewIME(IMEHandler{
				Session:     func() (image.Rectangle, string, string) { return image.Rectangle{}, n.text, "" },
				Composition: func(s string, _ int) { n.composing = s },
				Commit:      func(s string) { n.composing = ""; n.text += s },
				Replace:     func(string, string, string) {},
			})
			m.Handle(Handlers{
				CaptureDrag: true,
				Pointer: func(_ UI, ev PointerEvent) bool {
					if ev.Kind == PointerDrag {
						n.drag = append(n.drag, Pt(ev.Pos.X-n.rect.Origin.X, ev.Pos.Y-n.rect.Origin.Y))
					}
					return true
				},
			})
			node = n
			return n
		})
	}, Sz(200, 150))
	defer p.Close()
	ctrl.ShowPixels(solid(200, 150, color.RGBA{A: 255}))
	rest(t, p)

	p.Press(Pt(40, 30))
	p.Step(tick)
	p.Move(Pt(60, 50))
	p.Step(tick)
	p.Release(Pt(60, 50))
	p.Step(tick)
	if !slices.Contains(node.drag, Pt(60, 50)) {
		t.Errorf("a drag over the view was heard as %v", node.drag)
	}
	im.next = []func(IMEHandler){
		func(h IMEHandler) { h.Composition("하", 3) },
		func(h IMEHandler) { h.Composition("한", 3) },
	}
	p.Window().Repaint()
	p.Step(tick)
	p.Window().Repaint()
	p.Step(tick)
	if node.composing != "한" || node.text != "" {
		t.Errorf("composing %q after %q, want 한", node.composing, node.text)
	}
	im.next = []func(IMEHandler){func(h IMEHandler) { h.Commit("한") }}
	p.Window().Repaint()
	p.Step(tick)
	p.Text("a")
	p.Key("Enter")
	p.Step(tick)
	if node.text != "한a" || len(node.keys) == 0 {
		t.Errorf("typed %q and pressed %v, want 한a and Enter", node.text, node.keys)
	}
}

// A view with an Alt is an image to a screen reader, and one without is not
// there.
func TestTextureViewAlt(t *testing.T) {
	for _, alt := range []string{"", "Front door"} {
		ctrl := NewTextureViewController(TextureViewConfig{Alt: alt})
		p := NewProbe(TextureView(ctrl), Sz(100, 80))
		p.Frame()
		_, found := p.Semantics().Find(RoleImage, "Front door")
		if found != (alt != "") {
			t.Errorf("Alt %q: found by its name: %v", alt, found)
		}
		p.Close()
		ctrl.Close()
	}
}

// Sources on goroutines of their own show, clear and resize while the window
// moves the view about and closes it under them. For the race detector.
func TestTextureViewProducersRace(t *testing.T) {
	at, show := State(Rct(Pt(10, 10), Sz(80, 60))), State(true)
	ctrl := NewTextureViewController(TextureViewConfig{OnSlot: func(TextureSlot) {}})
	p := NewWindowProbe(viewAt(ctrl, at, show), Sz(200, 150))
	defer p.Close()
	var made, gone atomic.Int64
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() {
			rng := rand.New(rand.NewSource(int64(i)))
			for n := 0; ; n++ {
				switch rng.Intn(6) {
				case 0:
					ctrl.Clear()
				case 1:
					ctrl.SetFit(ImageFit(rng.Intn(4)))
				case 2:
					ctrl.ShowPixels(solid(10+rng.Intn(3), 10, color.RGBA{A: 255}))
				default:
					_ = ctrl.Slot()
					made.Add(1)
					ctrl.Show(ggfx.NewImage(8, 8), func() { gone.Add(1) })
				}
				select {
				case <-stop:
					return
				case <-time.After(20 * time.Microsecond):
				}
			}
		})
	}
	for i := range 200 {
		if i%10 == 9 {
			RunAction(SetTo(show, i%20 == 19))
		}
		p.Step(tick)
		if i == 150 {
			wg.Go(ctrl.Close)
		}
	}
	close(stop)
	wg.Wait()
	ctrl.Close()
	if made.Load() != gone.Load() {
		t.Errorf("%d pictures were shown and %d let go of", made.Load(), gone.Load())
	}
}
