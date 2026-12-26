package ggui

import (
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/platform"
)

// probesOf makes a WindowProbe for each of the windows of one App, on the
// App's runtime and clock as a running App's windows are, and runs each to
// rest or through a few frames.
func probesOf(t testing.TB, size Size, builds ...Builder) (*App, []*WindowProbe) {
	t.Helper()
	cfg := Config{Width: int(size.W), Height: int(size.H)}
	a := New(cfg, builds[0])
	for _, b := range builds[1:] {
		if _, err := a.OpenWindow(cfg, b); err != nil {
			t.Fatal(err)
		}
	}
	var ps []*WindowProbe
	for _, w := range a.windows {
		w.isHeadless = true
		w.dialogs, w.clipboard = &platform.StubFilePicker{}, &platform.MemoryClipboard{}
		ps = append(ps, &WindowProbe{w: w, screen: ggfx.NewImage(int(size.W), int(size.H)), webOpaque: true})
	}
	a.main.world().frame.pinned = time.Unix(1000, 0)
	a.running = true
	t.Cleanup(func() {
		a.running = false
		a.Close()
		for _, p := range ps {
			p.screen.Deallocate()
		}
	})
	for range 3 {
		for _, p := range ps {
			stepIn(t, a, p, 16*time.Millisecond)
		}
	}
	return a, ps
}

// stepIn runs a frame of p's window as a's event loop does: the other
// windows then follow what it wrote.
func stepIn(t testing.TB, a *App, p *WindowProbe, d time.Duration) WindowFrame {
	t.Helper()
	fr := p.Step(d)
	if err := a.follow(p.w); err != nil {
		t.Fatal(err)
	}
	return fr
}
