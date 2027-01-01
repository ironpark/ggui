package ggui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// renderedEnv makes this package's test binary run inside a frame of the
// renderer, as gfxtest.MainInFrame has it.
const renderedEnv = "GGUI_TEST_RENDERED"

// The TestRendered tests read pixels, which the package's other tests, and
// how they are run, have no renderer for: this runs them in a process that has.
func TestRendered(t *testing.T) {
	if os.Getenv(renderedEnv) != "" {
		t.Skip("running in the renderer already")
	}
	args := []string{"-test.run=^TestRendered."}
	if testing.Verbose() {
		args = append(args, "-test.v")
	}
	ctx := t.Context()
	if at, ok := t.Deadline(); ok {
		// Before this process's own, so that what it printed is told.
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, at.Add(-5*time.Second))
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, os.Args[0], args...)
	cmd.Env = append(os.Environ(), renderedEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		if missingRenderDisplay(string(out)) {
			const msg = "no headless GL display for pixel tests (on Linux install Mesa with surfaceless EGL)"
			if os.Getenv("CI") != "" {
				t.Fatalf("%s: CI must run TestRendered\n%s", msg, out)
			}
			t.Skipf("%s\n%s", msg, out)
		}
		t.Fatalf("%v\n%s", err, out)
	}
	t.Logf("%s", out)
}

// gfxtest.MainInFrame panics before m.Run if headless.Start fails. Match
// only its startup diagnostic. An unset DISPLAY is normal with surfaceless
// EGL, and failures after acquiring the display must still fail the test.
func missingRenderDisplay(out string) bool {
	line, details, _ := strings.Cut(out, "\n")
	const prefix = "panic: testing: OpenGL needs a context: "
	const missing = ": cannot open shared object file: No such file or directory"
	switch strings.TrimSpace(line) {
	case prefix + "eglInitialize failed: EGL error 0x3001", // EGL_NOT_INITIALIZED
		prefix + "libEGL.so.1" + missing:
		return true
	case "panic: testing: gl: failed to load libGL.so, libOpenGL.so, and libGLESv2.so:":
		// A broken or incompatible library also produces this header.
		loads, _, _ := strings.Cut(details, "\n\n")
		for line := range strings.SplitSeq(loads, "\n") {
			if !strings.HasSuffix(line, missing) {
				return false
			}
		}
		return true
	}
	return strings.HasPrefix(line, prefix+"eglGetPlatformDisplay failed: EGL error ")
}

func TestMissingRenderDisplay(t *testing.T) {
	const startup = "panic: testing: OpenGL needs a context: "
	const missing = startup + "eglGetPlatformDisplay failed: EGL error 0x300c"
	for _, tc := range []struct {
		out  string
		want bool
	}{
		{missing + "\n\ngoroutine 1 [running]:", true},
		{startup + "eglInitialize failed: EGL error 0x3001", true},
		{startup + "libEGL.so.1: cannot open shared object file: No such file or directory", true},
		{"panic: testing: gl: failed to load libGL.so, libOpenGL.so, and libGLESv2.so:\n\twrong ELF class", false},
		{startup + "eglCreateContext failed: EGL error 0x3001", false},
		{"--- FAIL: TestRenderedTextureViewFits\n" + missing, false},
		{"panic: testing: stopping the renderer: " + missing, false},
	} {
		if got := missingRenderDisplay(tc.out); got != tc.want {
			t.Errorf("missingRenderDisplay(%q) = %v, want %v", tc.out, got, tc.want)
		}
	}
}

func needRenderer(t *testing.T) {
	t.Helper()
	if os.Getenv(renderedEnv) == "" {
		t.Skip("run by TestRendered")
	}
}

func shownBy(p *WindowProbe) *image.RGBA {
	out := image.NewRGBA(p.screen.Bounds())
	p.screen.ReadPixels(out.Pix)
	return out
}

// stepScaled is p.Step at scale device pixels to the logical one.
func stepScaled(p *WindowProbe, scale float64) {
	p.w.start()
	p.w.advanceClock(16 * time.Millisecond)
	p.w.natives.sink = p.webSink()
	if _, _, err := p.w.frameOn(p.screen, scale, p.frames > 0, p.setDamage, offloadSink{}); err != nil {
		panic(err)
	}
	p.frames++
}

// checkers is an image no resampling leaves alone.
func checkers(size image.Point) *image.RGBA {
	img := image.NewRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		for x := range size.X {
			c := color.RGBA{A: 255}
			if (x+y)%2 == 0 {
				c = color.RGBA{R: 255, G: uint8(x), B: uint8(y), A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// An image of the size the placement says is on the screen pixel for pixel,
// at any scale, wherever between two pixels the slot begins.
func TestRenderedNativeTextureIsNotResampled(t *testing.T) {
	needRenderer(t)
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, at := range []Rect{
			Rct(Pt(10, 10), Sz(60, 40)),
			Rct(Pt(10.3, 7.7), Sz(60, 40)),
			Rct(Pt(3.5, 12.5), Sz(61.4, 33.6)),
			Rct(Pt(10.5, 10.5), Sz(60.5, 40.5)),
		} {
			b := newTextureBoard()
			p := NewWindowProbe(func() Widget {
				return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
					c.Clip(at).Paint(b.widget(), at)
				})
			}, Sz(200, 160))
			stepScaled(p, scale)
			want := checkers(b.placed().pixels)
			b.produce(want)
			for range 3 {
				stepScaled(p, scale)
			}
			got := shownBy(p)
			// Where the image begins is ggui's to choose, within a pixel.
			best := -1
			for dy := range 2 {
				for dx := range 2 {
					o := image.Pt(int(at.Origin.X*scale)+dx, int(at.Origin.Y*scale)+dy)
					off := 0
					for y := range want.Rect.Dy() {
						for x := range want.Rect.Dx() {
							if got.RGBAAt(o.X+x, o.Y+y) != want.RGBAAt(x, y) {
								off++
							}
						}
					}
					if best < 0 || off < best {
						best = off
					}
				}
			}
			if best != 0 {
				t.Errorf("scale %v, slot %v: %d of %d pixels differ from the image", scale, at, best, len(want.Pix)/4)
			}
			p.Close()
			b.Close()
		}
	}
}

// Whatever lies over and beside texture slots, wherever they move, however
// they are clipped and turned, and whenever a frame is staged, in the middle
// of a paint too, a window at rest shows what one painted whole does.
func TestRenderedNativeTexturesPaintInPartAsWhole(t *testing.T) {
	needRenderer(t)
	partial := 0
	for seed := range int64(120) {
		rng := rand.New(rand.NewSource(seed))
		scale := []float64{1, 1.25, 1.5, 2}[rng.Intn(4)]
		box := func(most float64) Rect {
			return Rct(Pt(rng.Float64()*200-20, rng.Float64()*150-20), Sz(20+rng.Float64()*most, 20+rng.Float64()*most))
		}
		boards := []*textureBoard{newTextureBoard(), newTextureBoard()}
		slots, clips := []Rect{box(80), box(80)}, []Rect{box(200), box(200)}
		turn := Affine{}
		switch rng.Intn(4) {
		case 0:
			turn = turn.Rotate(rng.Float64() * 6)
		case 1:
			turn = turn.Scale(2.5, 1.5)
		}
		spot, cover := box(60), box(60)
		shade := uint8(0)
		var during func() // runs once, after the first slot of a paint
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				c.Clip(clips[0]).Paint(boards[0].widget(), slots[0])
				if fn := during; fn != nil {
					during = nil
					fn()
				}
				c.FillRect(spot, color.NRGBA{R: shade, B: 200, A: 128})
				c.Clip(clips[1]).Transform(turn, func(c *Canvas) { c.Paint(boards[1].widget(), slots[1]) })
				c.FillRect(cover, color.NRGBA{G: 180, A: 100})
			})
		}, Sz(320, 260))
		frame := func(b *textureBoard) {
			size := b.placed().pixels
			if size.X == 0 {
				size = image.Pt(30, 30) // not placed yet
			}
			img := image.NewRGBA(image.Rectangle{Max: size})
			c := color.RGBA{R: uint8(rng.Intn(256)), G: uint8(rng.Intn(256)), B: uint8(rng.Intn(256)), A: 255}
			for y := range size.Y {
				for x := range size.X {
					c.R++
					img.SetRGBA(x, y, c)
				}
			}
			b.produce(img)
		}
		stepScaled(p, scale)
		for i := range 10 {
			what := ""
			for j, b := range boards {
				switch rng.Intn(4) {
				case 0, 1:
					frame(b)
					what += fmt.Sprintf(" frame%d", j)
				case 2:
					during = func() { frame(b) }
					what += fmt.Sprintf(" frame%d-in-paint", j)
				}
			}
			switch rng.Intn(5) {
			case 0:
				shade += 40
				p.w.RepaintRect(spot)
				what += " spot"
			case 1:
				slots[0] = box(80)
				p.w.Repaint()
				what += " move"
			case 2:
				// The clip alone changes, painted by a frame asked for in part.
				old := clips[0]
				clips[0] = box(200)
				p.w.RepaintRect(old)
				p.w.RepaintRect(clips[0])
				what += " clip"
			}
			for n := 0; ; n++ {
				stepScaled(p, scale)
				if p.w.drew == FramePartial {
					partial++
				}
				if p.w.drew == FrameSkipped {
					break
				}
				if n == 12 {
					t.Fatalf("seed %d, step %d,%s: the window never came to rest", seed, i, what)
				}
			}
			got := shownBy(p)
			p.w.Repaint()
			stepScaled(p, scale)
			if d := firstDifference(got, shownBy(p)); d != "" {
				t.Fatalf("seed %d, step %d,%s: %s\nscale %v slots %v clips %v turn %v spot %v cover %v",
					seed, i, what, d, scale, slots, clips, turn, spot, cover)
			}
		}
		p.Close()
		for _, b := range boards {
			b.Close()
		}
	}
	if partial < 300 {
		t.Errorf("only %d frames were painted in part", partial)
	}
}

// Where a slot is scaled, its edge reaches as far as the scale spreads it, and
// a scaled Layer puts it elsewhere than it was painted.
func TestRenderedNativeTextureScaledUp(t *testing.T) {
	needRenderer(t)
	for name, scaled := range map[string]func(*Canvas, func(*Canvas)){
		"transform": func(c *Canvas, fn func(*Canvas)) { c.Transform(Affine{}.Scale(16, 16), fn) },
		"layer":     func(c *Canvas, fn func(*Canvas)) { c.Layer(LayerOptions{Scale: 16}, fn) },
	} {
		b := newTextureBoard()
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				scaled(c, func(c *Canvas) { c.Paint(b.widget(), Rct(Pt(5, 5), Sz(5, 5))) })
			})
		}, Sz(400, 300))
		p.Step(0)
		b.produce(blank(5, 5))
		settle(t, p)
		b.produce(checkers(image.Pt(5, 5)))
		settle(t, p)
		got := shownBy(p)
		p.w.Repaint()
		p.Step(16 * time.Millisecond)
		if d := firstDifference(got, shownBy(p)); d != "" {
			t.Errorf("%s: %s", name, d)
		}
		p.Close()
		b.Close()
	}
}

// A view that lost its image while the slot painted leaves none on the screen.
func TestRenderedNativeTextureLostInThePaint(t *testing.T) {
	needRenderer(t)
	b := newTextureBoard()
	defer b.Close()
	lose := false
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(b.widget(), Rct(Pt(10, 10), Sz(60, 40)))
			if lose {
				lose = false
				b.retiring = append(b.retiring, b.tex)
				b.tex = nil
			}
		})
	}, Sz(200, 160))
	defer p.Close()
	p.Step(0)
	b.produce(checkers(image.Pt(60, 40)))
	settle(t, p)
	lose = true
	p.w.Repaint()
	settle(t, p)
	want := color.RGBA{R: nativePlaceholder.R, G: nativePlaceholder.G, B: nativePlaceholder.B, A: 255}
	if got := shownBy(p).RGBAAt(30, 30); got != want {
		t.Errorf("the slot of a view with no image shows %v", got)
	}
}

func firstDifference(got, want *image.RGBA) string {
	for i := range got.Pix {
		if got.Pix[i] != want.Pix[i] {
			x, y := i%got.Stride/4, i/got.Stride
			return fmt.Sprintf("at %d,%d it shows %v, painted whole %v", x, y, got.RGBAAt(x, y), want.RGBAAt(x, y))
		}
	}
	return ""
}

// A frame may be staged while the window paints for another reason, before
// the view has said so: the slot shows all of it or none, never a part of
// each of two frames.
func TestRenderedNativeTextureIsNotTorn(t *testing.T) {
	needRenderer(t)
	b := newTextureBoard()
	defer b.Close()
	spot := Rct(Pt(60, 40), Sz(30, 30)) // over the slot's corner
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(b.widget(), Rct(Pt(10, 10), Sz(70, 50)))
			c.FillRect(spot, color.NRGBA{B: 200, A: 128})
		})
	}, Sz(320, 260))
	defer p.Close()
	p.Step(0)
	b.produce(blank(70, 50))
	settle(t, p)
	b.mu.Lock()
	b.staged = checkers(image.Pt(70, 50))
	b.mu.Unlock()
	p.w.RepaintRect(spot)
	if fr := p.Step(16 * time.Millisecond); fr.Painted != FramePartial {
		t.Fatalf("the spot was painted %v, want in part", fr.Painted)
	}
	got := shownBy(p)
	p.w.Repaint()
	p.Step(16 * time.Millisecond)
	if d := firstDifference(got, shownBy(p)); d != "" {
		t.Error(d)
	}
}
