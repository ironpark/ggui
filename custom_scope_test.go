package ggui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// mountLog counts the live mounts of the custom nodes made with leaf.
type mountLog struct{ live, mounts int }

type loggedLeaf struct{}

func (loggedLeaf) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.Present()
	return c.Constrain(ggui.Sz(10, 10))
}
func (loggedLeaf) Paint(*ggui.Paint) {}

func (l *mountLog) leaf() ggui.Widget {
	return ggui.Custom(func(m *ggui.Mount) loggedLeaf {
		l.live++
		l.mounts++
		m.OnCleanup(func() { l.live-- })
		return loggedLeaf{}
	})
}

// A node under a plain Cached belongs to the component around the cache, not
// to the window: it goes with the branch, Stable or not.
func TestCustomUnderCachedGoesWithItsComponent(t *testing.T) {
	t.Parallel()
	for name, wrap := range map[string]func(ggui.Widget) ggui.Widget{
		"cached":        func(w ggui.Widget) ggui.Widget { return ggui.Cached(w) },
		"nested caches": func(w ggui.Widget) ggui.Widget { return ggui.Cached(widget.Row(ggui.Cached(w))) },
	} {
		for _, stable := range []bool{false, true} {
			var log mountLog
			show := ggui.State(true)
			var body ggui.Widget = ggui.If(show, func() ggui.Widget { return wrap(widget.Row(log.leaf())) })
			if stable {
				body = ggui.Stable(body)
			}
			p := ggui.NewProbe(body, ggui.Sz(100, 100))
			p.Frame()
			if log.live != 1 {
				t.Fatalf("%s, stable=%v: %d nodes live in the branch, want 1", name, stable, log.live)
			}
			p.Set(show, false)
			p.Frame()
			if log.live != 0 {
				t.Errorf("%s, stable=%v: %d nodes outlived their branch", name, stable, log.live)
			}
			p.Close()
		}
	}
}
