package ggui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// mountLog counts the live mounts of the custom nodes made with leaf.
type mountLog struct{ live, mounts, paints int }

type loggedLeaf struct{ log *mountLog }

func (loggedLeaf) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.Present()
	return c.Constrain(ggui.Sz(10, 10))
}
func (n loggedLeaf) Paint(*ggui.Paint) { n.log.paints++ }

func (l *mountLog) leaf() ggui.Widget {
	return ggui.Custom(func(m *ggui.Mount) loggedLeaf {
		l.live++
		l.mounts++
		m.OnCleanup(func() { l.live-- })
		return loggedLeaf{l}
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

// paintedContent lays w out as it paints, as a hover card does its content.
func paintedContent(w ggui.Widget) ggui.Widget {
	var env ggui.Env
	return ggui.FromFuncs(func(c ggui.Constraints, e ggui.Env) ggui.Size {
		env = e
		return c.Constrain(ggui.Sz(20, 20))
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		ggui.MeasureWidget(w, ggui.Loose(r.Size), env)
		dst.Paint(w, r)
	})
}

// A widget made outside a View's build, or kept from one build to the next,
// keeps its nodes through every rebuild that shows it, wherever and however
// often it is laid out: that a rebuild's layout did not reach a node, or has
// not yet, does not say that the app is done with it.
func TestARebuildKeepsTheNodesTheAppStillShows(t *testing.T) {
	t.Parallel()
	still := func(build func() ggui.Widget) ggui.Widget {
		return ggui.View(ggui.State(0), func(int) ggui.Widget { return build() })
	}
	for name, tree := range map[string]func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget{
		"a container": func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget {
			row := widget.Row(leaf())
			return ggui.View(n, func(int) ggui.Widget { return widget.Column(row) })
		},
		"a cache that answers without a layout": func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget {
			row := ggui.Cached(widget.Row(ggui.Cached(widget.Row(leaf()))))
			return ggui.View(n, func(int) ggui.Widget { return widget.Column(row) })
		},
		"a container kept by the build": func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget {
			var row ggui.Widget
			return ggui.View(n, func(int) ggui.Widget {
				if row == nil {
					row = widget.Row(leaf())
				}
				return widget.Column(row)
			})
		},
		"a container moving between two views": func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget {
			row := widget.Row(leaf())
			side := func(odd int) ggui.Widget {
				return ggui.View(n, func(v int) ggui.Widget {
					if v%2 == odd {
						return widget.Column(row)
					}
					return widget.Column()
				})
			}
			return widget.Row(side(0), side(1))
		},
		"content painted": func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget {
			row := widget.Row(leaf())
			return ggui.View(n, func(int) ggui.Widget { return paintedContent(row) })
		},
		"content painted, in a cache": func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget {
			row := ggui.Cached(widget.Row(leaf()))
			return ggui.View(n, func(int) ggui.Widget { return paintedContent(row) })
		},
		"content painted, in a view": func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget {
			row := still(func() ggui.Widget { return widget.Row(leaf()) })
			return ggui.View(n, func(int) ggui.Widget { return paintedContent(row) })
		},
		"content painted, its view measured twice a layout": func(n ggui.Readable[int], leaf func() ggui.Widget) ggui.Widget {
			row := widget.Row(leaf())
			view := ggui.View(n, func(int) ggui.Widget { return paintedContent(row) })
			return widget.Column(widget.Row(view, widget.EmptyBox().Size(20, 60)).Stretch())
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var log mountLog
			n := ggui.State(0)
			p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget { return tree(n, log.leaf) }), ggui.Sz(100, 100)).Loose()
			defer p.Close()
			p.Frame()
			for i := range 4 {
				before := log.paints
				p.Set(n, i+1)
				p.Frame()
				if log.live != 1 || log.mounts != 1 || log.paints == before {
					t.Fatalf("rebuild %d: %d nodes live after %d mounts, painted %v; want the first one, painted", i+1, log.live, log.mounts, log.paints > before)
				}
			}
		})
	}
}

// A widget two Views show stays mounted when either stops showing it.
func TestAViewDroppingASharedWidgetLeavesItsNodes(t *testing.T) {
	t.Parallel()
	for name, wrap := range map[string]func(ggui.Widget) ggui.Widget{
		"row":        func(w ggui.Widget) ggui.Widget { return widget.Row(w) },
		"cached row": func(w ggui.Widget) ggui.Widget { return ggui.Cached(widget.Row(w)) },
	} {
		for drop := range 2 {
			var log mountLog
			shown := []*ggui.StateValue[bool]{ggui.State(true), ggui.State(true)}
			p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
				shared := wrap(log.leaf())
				side := func(on ggui.Readable[bool]) ggui.Widget {
					return ggui.View(on, func(on bool) ggui.Widget {
						if on {
							return widget.Column(shared)
						}
						return widget.Column()
					})
				}
				return widget.Row(side(shown[0]), side(shown[1]))
			}), ggui.Sz(100, 100))
			p.Frame()
			live, mounts, paints := log.live, log.mounts, log.paints
			p.Set(shown[drop], false)
			p.Frame()
			p.Frame()
			if log.live != live || log.mounts != mounts || log.paints == paints {
				t.Errorf("%s, view %d drops it: %d of %d nodes live, %d mounts more, painted %v", name, drop, log.live, live, log.mounts-mounts, log.paints > paints)
			}
			p.Close()
		}
	}
}

// The page of a hidden tab, and the content of a closed hover card, keep
// their nodes while the View around them rebuilds.
func TestARebuildKeepsTheNodesOfHiddenContent(t *testing.T) {
	t.Parallel()
	rebuild := func(p *ggui.Probe, n *ggui.StateValue[int]) {
		for i := range 3 {
			p.Set(n, i+1)
			p.Frame()
		}
	}
	for name, wrap := range map[string]func(ggui.Widget) ggui.Widget{
		"row":        func(w ggui.Widget) ggui.Widget { return widget.Row(w) },
		"cached row": func(w ggui.Widget) ggui.Widget { return ggui.Cached(widget.Row(w)) },
		"view": func(w ggui.Widget) ggui.Widget {
			return ggui.View(ggui.State(0), func(int) ggui.Widget { return widget.Row(w) })
		},
	} {
		t.Run("tab/"+name, func(t *testing.T) {
			var log, other mountLog
			n, tab := ggui.State(0), ggui.State(0)
			p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
				tabs := ui.Tabs(tab, ui.Tab("A", wrap(log.leaf())), ui.Tab("B", wrap(other.leaf())))
				return ggui.View(n, func(int) ggui.Widget { return widget.Column(tabs) })
			}), ggui.Sz(200, 200))
			defer p.Close()
			p.Frame()
			p.Set(tab, 1)
			p.Frame()
			rebuild(p, n)
			before := log.paints
			p.Set(tab, 0)
			p.Frame()
			if log.live != 1 || log.mounts != 1 || log.paints == before {
				t.Fatalf("the page shown again: %d nodes live after %d mounts, painted %v; want its first", log.live, log.mounts, log.paints > before)
			}
		})
		for _, closed := range []bool{false, true} {
			t.Run("hover card/"+name+map[bool]string{true: ", closed"}[closed], func(t *testing.T) {
				var log mountLog
				n := ggui.State(0)
				p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
					card := ui.HoverCard(widget.EmptyBox().Size(50, 20), wrap(log.leaf())).Key("card")
					return ggui.View(n, func(int) ggui.Widget { return widget.Column(card) })
				}), ggui.Sz(400, 400)).Loose()
				defer p.Close()
				moveTo := func(at ggui.Point) {
					p.Move(at)
					for range 3 {
						p.Frame()
						p.Advance(time.Second)
					}
				}
				anchor, away := ggui.Pt(10, 10), ggui.Pt(390, 390)
				p.Frame()
				moveTo(anchor)
				if log.mounts != 1 || log.paints == 0 {
					t.Fatalf("the card did not open: %+v", log)
				}
				if closed {
					moveTo(away)
				}
				before := log.paints
				rebuild(p, n)
				if closed {
					moveTo(anchor)
				}
				if log.live != 1 || log.mounts != 1 || log.paints == before {
					t.Fatalf("%d nodes live after %d mounts, painted %v; want the first one, painted", log.live, log.mounts, log.paints > before)
				}
			})
		}
	}
}

// A Component a build returns is made and disposed with it, and the nodes
// in it with the Component, however deep: how a View that builds its
// containers anew leaves none behind.
func TestAComponentEndsItsNodesWithTheBuildThatMadeIt(t *testing.T) {
	t.Parallel()
	for name, wrap := range map[string]func(ggui.Widget) ggui.Widget{
		"row":        func(w ggui.Widget) ggui.Widget { return widget.Row(w) },
		"cached row": func(w ggui.Widget) ggui.Widget { return widget.Row(ggui.Cached(ggui.Cached(widget.Row(w)))) },
		"scroll":     func(w ggui.Widget) ggui.Widget { return widget.Scroll(widget.Row(w)) },
		"contain":    func(w ggui.Widget) ggui.Widget { return widget.Contain(widget.Row(w)) },
		"provide":    func(w ggui.Widget) ggui.Widget { return ggui.Provide(ggui.ReducedMotionKey, true, widget.Row(w)) },
		"painted":    func(w ggui.Widget) ggui.Widget { return paintedContent(widget.Row(w)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var log mountLog
			n := ggui.State(0)
			p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
				return ggui.View(n, func(int) ggui.Widget {
					return ggui.Component(func(ggui.Build) ggui.Widget { return wrap(log.leaf()) })
				})
			}), ggui.Sz(100, 100))
			defer p.Close()
			p.Frame()
			for i := range 5 {
				p.Set(n, i+1)
				p.Frame()
				if log.live != 1 {
					t.Fatalf("rebuild %d: %d nodes live, want 1", i+1, log.live)
				}
			}
			if mounts, _, _ := ggui.CustomRegistryCounts(p); mounts != 1 {
				t.Errorf("%d mounts in the registry, want 1", mounts)
			}
		})
	}
}

// A ggui_debug build reports, once, a View whose builds leave node after
// node mounted, and says nothing of nodes shown again, by turns, or gone
// with their build.
func TestNodesABuildLeavesMountedAreReported(t *testing.T) {
	t.Parallel()
	if !reactive.Debug {
		t.Skip("only a ggui_debug build counts them")
	}
	const rebuilds = 300
	for name, tc := range map[string]struct {
		want int
		tree func(leaf func() ggui.Widget) func(int) ggui.Widget
	}{
		"left": {1, func(leaf func() ggui.Widget) func(int) ggui.Widget {
			return func(int) ggui.Widget { return widget.Scroll(widget.Row(leaf())) }
		}},
		"in a component": {0, func(leaf func() ggui.Widget) func(int) ggui.Widget {
			return func(int) ggui.Widget {
				return ggui.Component(func(ggui.Build) ggui.Widget { return widget.Row(leaf()) })
			}
		}},
		"kept, two shown by turns": {0, func(leaf func() ggui.Widget) func(int) ggui.Widget {
			rows := map[int]ggui.Widget{}
			return func(v int) ggui.Widget {
				if rows[v%2] == nil {
					rows[v%2] = ggui.Cached(widget.Row(leaf()))
				}
				return widget.Column(rows[v%2])
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var log mountLog
			n := ggui.State(0)
			p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget { return ggui.View(n, tc.tree(log.leaf)) }), ggui.Sz(100, 100))
			defer p.Close()
			p.Frame()
			for i := range rebuilds {
				p.Set(n, i+1)
				p.Frame()
			}
			var got []ggui.Diagnostic
			for _, d := range p.Diagnostics() {
				if d.Kind == "custom-nodes-left" {
					got = append(got, d)
				}
			}
			if len(got) != tc.want {
				t.Fatalf("%d reports for %d live nodes, want %d: %v", len(got), log.live, tc.want, got)
			}
			if tc.want > 0 && !strings.Contains(got[0].Origin, "custom_scope_test.go:") {
				t.Errorf("the report does not say where the nodes are made: %v", got[0])
			}
		})
	}
}
