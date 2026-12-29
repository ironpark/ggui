package ggui

import (
	"image"
	"os"
	"testing"

	"github.com/ironpark/ggui/internal/gfxtest"
)

// The tests paint with no renderer: see gfxtest.MainHeadless. Those that
// read pixels run in a process of their own: see TestRendered.
func TestMain(m *testing.M) {
	if os.Getenv(renderedEnv) != "" {
		gfxtest.MainInFrame(m)
	}
	// New reads these in the background, and what that allocates is counted
	// by whichever test then measures its own allocations.
	systemUIFonts()
	SystemFonts()
	gfxtest.MainHeadless(m)
}

// A whole frame of a window, damage and all, around a tree that costs
// nothing to paint: what Window.draw itself costs a frame.
func BenchmarkWindowDraw(b *testing.B) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(64, 64))
	defer p.Close()
	p.Step(0)
	w, screen := p.w, p.screen
	if w.root == nil || w.drew != FrameWhole {
		b.Fatal("expected a mounted tree and a whole frame")
	}
	setDamage := func([]image.Rectangle) {}
	b.ReportAllocs()
	for b.Loop() {
		w.draw(screen, 1, false, setDamage, offloadSink{})
	}
}

// A layer's, a transform's and an inert paint's Canvases are the frame's,
// as a Clip's are: once the frame has made them, the next makes none.
func TestDerivedCanvasesAllocateNothing(t *testing.T) {
	c := &Canvas{}
	f := c.fs()
	derive := func() {
		f.resetCanvases()
		c.Inert().into(nil).Inert()
	}
	derive()
	if n := testing.AllocsPerRun(100, derive); n != 0 {
		t.Fatalf("deriving Canvases allocates %v times a frame", n)
	}
}
