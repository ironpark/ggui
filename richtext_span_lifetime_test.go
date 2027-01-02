package ggui_test

import (
	"math"
	"runtime"
	"testing"
	"weak"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

type spanLifetime struct{ made, ended, paints int }

func (l *spanLifetime) component() *ggui.ComponentWidget {
	return ggui.Component(func(b ggui.Build) ggui.Widget {
		l.made++
		b.OnCleanup(func() { l.ended++ })
		return widget.Text("span")
	})
}

func (l *spanLifetime) check(t *testing.T, made, ended int) {
	t.Helper()
	if l.made != made || l.ended != ended {
		t.Fatalf("mounted/cleaned up = %d/%d, want %d/%d", l.made, l.ended, made, ended)
	}
}

func TestRichTextBoundSpanLifetime(t *testing.T) {
	t.Parallel()
	var life spanLifetime
	word := ggui.State(0)
	shown := ggui.State(true)
	p := ggui.NewProbe(ggui.If(shown, func() ggui.Widget {
		return widget.RichText().BindSpans(ggui.Map(word, func(int) []widget.TextSpan {
			return []widget.TextSpan{widget.WidgetSpan(life.component())}
		}))
	}), ggui.Sz(200, 100))
	defer p.Close()
	for i := range 50 {
		p.Set(word, i)
		p.Frame()
		life.check(t, i+1, i)
	}
	p.Set(shown, false)
	p.Frame()
	life.check(t, 50, 50)
}

func TestRichTextBoundSpanReuse(t *testing.T) {
	t.Parallel()
	var a, b, c spanLifetime
	first := widget.WidgetSpan(a.component())
	second := widget.WidgetSpan(b.component())
	third := widget.WidgetSpan(c.component())
	// FromFuncs returns a non-comparable widget. It must never be a map key.
	fn := ggui.FromFuncs(func(ggui.Constraints, ggui.Env) ggui.Size {
		return ggui.Sz(1, 1)
	}, func(*ggui.Canvas, ggui.Rect) {})
	other := widget.WidgetSpan(fn)
	spans := ggui.State([]widget.TextSpan{first, second, first, other, widget.WidgetSpan(ggui.Stable(fn))})
	p := ggui.NewProbe(widget.RichText().BindSpans(spans), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	a.check(t, 1, 0)
	b.check(t, 1, 0)

	p.Set(spans, []widget.TextSpan{other, second, first})
	p.Frame()
	a.check(t, 1, 0)
	b.check(t, 1, 0)

	p.Set(spans, []widget.TextSpan{third, first})
	p.Frame()
	a.check(t, 1, 0)
	b.check(t, 1, 1)
	c.check(t, 1, 0)

	p.Set(spans, []widget.TextSpan{first})
	p.Frame()
	a.check(t, 1, 0)
	c.check(t, 1, 1)
	p.Set(spans, nil)
	p.Frame()
	a.check(t, 1, 1)
}

func TestRichTextBoundSpanBorrowed(t *testing.T) {
	t.Parallel()
	var captured, mounted, nested spanLifetime
	inner := nested.component()
	outside := mounted.component()
	show := ggui.State(true)
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		child := captured.component()
		wrapper := ggui.Component(func(ggui.Build) ggui.Widget { return inner })
		spans := ggui.Map(show, func(visible bool) []widget.TextSpan {
			if !visible {
				return nil
			}
			return []widget.TextSpan{
				widget.WidgetSpan(child), widget.WidgetSpan(outside),
				widget.WidgetSpan(widget.Box(outside)), widget.WidgetSpan(widget.Box(wrapper)),
			}
		})
		return widget.Column(outside, widget.RichText().BindSpans(spans))
	}), ggui.Sz(200, 100))
	func() {
		defer p.Close()
		p.Frame()
		p.Set(show, false)
		p.Frame()
		captured.check(t, 1, 0)
		mounted.check(t, 1, 0)
		nested.check(t, 1, 0)
	}()
	captured.check(t, 1, 1)
	mounted.check(t, 1, 1)
	nested.check(t, 1, 1)
}

func TestRichTextBoundSpanSharedDerived(t *testing.T) {
	t.Parallel()
	var life spanLifetime
	version := ggui.State(0)
	shared := ggui.Map(version, func(int) []widget.TextSpan {
		return []widget.TextSpan{widget.WidgetSpan(life.component())}
	})
	first, second := widget.RichText().BindSpans(shared), widget.RichText().BindSpans(shared)
	p := ggui.NewProbe(widget.Column(first, second), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	life.check(t, 1, 0)
	p.Set(version, 1)
	p.Frame()
	life.check(t, 2, 1)

	// Both paragraphs must release the common mount before it ends.
	p.Do(ggui.Do(func() { second.Spans() }))
	p.Frame()
	life.check(t, 2, 1)
	p.Do(ggui.Do(func() { first.Spans() }))
	p.Frame()
	life.check(t, 2, 2)
}

func TestRichTextBoundSpanRebuild(t *testing.T) {
	t.Parallel()
	var life spanLifetime
	version := ggui.State(0)
	visible := ggui.State(true)
	p := ggui.NewProbe(ggui.View(version, func(int) ggui.Widget {
		spans := ggui.Map(visible, func(show bool) []widget.TextSpan {
			if !show {
				return nil
			}
			return []widget.TextSpan{widget.WidgetSpan(life.component())}
		})
		return widget.RichText().Selectable().BindSpans(spans)
	}), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	p.Set(version, 1)
	p.Frame()
	life.check(t, 2, 1)
	// Adopting selection state must leave the new paragraph's slots intact.
	p.Set(visible, false)
	p.Frame()
	life.check(t, 2, 2)
}

func TestRichTextBoundSpanRemount(t *testing.T) {
	t.Parallel()
	var life spanLifetime
	shown := ggui.State(true)
	spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(life.component())})
	paragraph := widget.RichText().BindSpans(spans)
	p := ggui.NewProbe(ggui.If(shown, func() ggui.Widget { return paragraph }), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	p.Set(shown, false)
	p.Frame()
	life.check(t, 1, 1)
	p.Set(shown, true)
	p.Frame()
	life.check(t, 2, 1)
	p.Set(spans, nil)
	p.Frame()
	life.check(t, 2, 2)
}

func TestRichTextBoundSpanPreservesState(t *testing.T) {
	for _, effect := range []bool{false, true} {
		name := "View"
		if effect {
			name = "Effect"
		}
		t.Run(name, func(t *testing.T) {
			var life spanLifetime
			var state *ggui.StateValue[string]
			child := ggui.Component(func(b ggui.Build) ggui.Widget {
				life.made++
				b.OnCleanup(func() { life.ended++ })
				state = ggui.State("initial")
				return widget.TextOf(state)
			})
			spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(child)})
			version := ggui.State(0)
			root := ggui.Component(func(b ggui.Build) ggui.Widget {
				if effect {
					rt := widget.RichText()
					b.Effect(func(r ggui.Read) ggui.Cleanup {
						r.Get(version)
						rt.BindSpans(spans)
						return nil
					})
					return rt
				}
				return ggui.View(version, func(int) ggui.Widget {
					return widget.RichText().BindSpans(spans)
				})
			})
			p := ggui.NewProbe(root, ggui.Sz(200, 100))
			defer p.Close()
			p.Frame()
			life.check(t, 1, 0)
			p.Set(state, "edited")
			for i := range 10 {
				p.Set(version, i+1)
				p.Frame()
			}
			life.check(t, 1, 0)
			if _, ok := p.FindText("edited"); !ok {
				t.Fatal("span lost its state across rebuilds")
			}
			p.Set(spans, nil)
			p.Frame()
			life.check(t, 1, 1)
		})
	}
}

func TestRichTextBoundSpanSharedRemoval(t *testing.T) {
	for _, first := range []bool{true, false} {
		name := "BA"
		if first {
			name = "AB"
		}
		t.Run(name, func(t *testing.T) {
			var life spanLifetime
			span := widget.WidgetSpan(life.component())
			a := ggui.State([]widget.TextSpan{span})
			b := ggui.State([]widget.TextSpan(nil))
			one := widget.RichText().BindSpans(a)
			two := ggui.Component(func(ggui.Build) ggui.Widget {
				return widget.RichText().BindSpans(b)
			})
			root := widget.Column(one, two)
			if !first {
				root = widget.Column(two, one)
			}
			p := ggui.NewProbe(root, ggui.Sz(200, 100))
			defer p.Close()
			p.Frame()
			p.Set(b, []widget.TextSpan{span})
			p.Frame()
			life.check(t, 1, 0)
			p.Set(a, nil)
			for range 10 {
				p.Frame()
				if _, ok := p.FindText("span"); !ok {
					t.Fatal("remaining paragraph lost its span")
				}
			}
			life.check(t, 1, 0)
			p.Set(b, nil)
			p.Frame()
			life.check(t, 1, 1)
		})
	}
}

func TestRichTextBoundSpanWrappers(t *testing.T) {
	for name, wrap := range map[string]func(ggui.Widget) ggui.Widget{
		"Box":    func(w ggui.Widget) ggui.Widget { return widget.Box(w) },
		"Row":    func(w ggui.Widget) ggui.Widget { return widget.Row(w) },
		"Cached": func(w ggui.Widget) ggui.Widget { return ggui.Cached(w) },
		"Stable": ggui.Stable,
		"If":     func(w ggui.Widget) ggui.Widget { return ggui.If(ggui.State(true), func() ggui.Widget { return w }) },
	} {
		t.Run(name, func(t *testing.T) {
			var life spanLifetime
			version, shown := ggui.State(0), ggui.State(true)
			p := ggui.NewProbe(ggui.If(shown, func() ggui.Widget {
				return widget.RichText().BindSpans(ggui.Map(version, func(int) []widget.TextSpan {
					view := ggui.View(ggui.State(true), func(bool) ggui.Widget { return life.component() })
					return []widget.TextSpan{widget.WidgetSpan(wrap(view))}
				}))
			}), ggui.Sz(200, 100))
			defer p.Close()
			for i := range 50 {
				p.Set(version, i)
				p.Frame()
			}
			life.check(t, 50, 49)
			p.Set(shown, false)
			p.Frame()
			life.check(t, 50, 50)
		})
	}
}

func TestRichTextBoundSpanPanic(t *testing.T) {
	var life spanLifetime
	child := widget.WidgetSpan(life.component())
	bad := widget.WidgetSpan(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.OnCleanup(func() { panic("cleanup") })
		return widget.Text("bad")
	}))
	spans := ggui.State([]widget.TextSpan{bad, child})
	p := ggui.NewProbe(widget.RichText().BindSpans(spans), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	p.Set(spans, []widget.TextSpan{child})
	func() {
		defer func() {
			if got := recover(); got != "cleanup" {
				t.Fatalf("cleanup panic = %v", got)
			}
		}()
		p.Frame()
	}()
	life.check(t, 1, 0)
	p.Set(spans, nil)
	p.Frame()
	life.check(t, 1, 1)
}

func TestRichTextBoundSpanStandalone(t *testing.T) {
	var life spanLifetime
	spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(life.component())})
	text := widget.RichText().BindSpans(spans)
	p := ggui.NewProbe(widget.Text(""), ggui.Sz(200, 100))
	defer p.Close()
	// Use the probe's runtime without running a layout pass or a frame.
	measure := ggui.Do(func() {
		ggui.MeasureWidget(text, ggui.Loose(ggui.Sz(200, 100)), ggui.Env{})
	})
	p.Do(measure)
	life.check(t, 1, 0)
	p.Set(spans, nil)
	p.Do(measure)
	life.check(t, 1, 1)
}

func TestRichTextBoundSpanReplaceWrapper(t *testing.T) {
	for _, name := range []string{"Box", "Row", "Cached", "Stable", "BoxCached", "FromFuncs"} {
		t.Run(name, func(t *testing.T) {
			var life spanLifetime
			child := life.component()
			cached := ggui.Cached(child)
			version := ggui.State(0)
			spans := ggui.Map(version, func(i int) []widget.TextSpan {
				if i < 0 {
					return nil
				}
				var w ggui.Widget
				switch name {
				case "Box":
					w = widget.Box(child)
				case "Row":
					w = widget.Row(child)
				case "Cached":
					w = ggui.Cached(child)
				case "Stable":
					w = ggui.Stable(child)
				case "BoxCached":
					w = widget.Box(cached)
				case "FromFuncs":
					w = ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
						return ggui.MeasureWidget(child, c, env)
					}, func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(child, r) })
				}
				return []widget.TextSpan{widget.WidgetSpan(w)}
			})
			p := ggui.NewProbe(widget.RichText().BindSpans(spans), ggui.Sz(200, 100))
			defer p.Close()
			p.Frame()
			p.Set(version, 1)
			for range 10 {
				p.Frame()
			}
			life.check(t, 1, 0)
			if _, ok := p.FindText("span"); !ok {
				t.Fatal("span disappeared after replacing its wrapper")
			}
			p.Set(version, -1)
			p.Frame()
			life.check(t, 1, 1)
			p.Set(version, 2)
			p.Frame()
			life.check(t, 2, 1)
		})
	}
}

type spanCustomNode struct{ life *spanLifetime }

func (*spanCustomNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.Present()
	return c.Constrain(ggui.Sz(16, 16))
}
func (n *spanCustomNode) Paint(*ggui.Paint) { n.life.paints++ }
func (l *spanLifetime) custom() ggui.Widget {
	return ggui.Custom(func(m *ggui.Mount) *spanCustomNode {
		l.made++
		m.OnCleanup(func() { l.ended++ })
		return &spanCustomNode{life: l}
	})
}

func TestRichTextBoundSpanBorrowStable(t *testing.T) {
	var life spanLifetime
	inline := ggui.State(false)
	p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget {
		child := ggui.Stable(widget.Box(life.custom()))
		spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(child)})
		return ggui.View(inline, func(on bool) ggui.Widget {
			if on {
				return widget.RichText().BindSpans(spans)
			}
			return child
		})
	}), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	for i := range 4 {
		p.Set(inline, i%2 == 0)
		p.Frame()
	}
	life.check(t, 1, 0)
}

func TestRichTextBoundSpanCollectParagraph(t *testing.T) {
	var life spanLifetime
	spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(life.component())})
	var first weak.Pointer[widget.RichTextWidget]
	var text *widget.RichTextWidget
	root := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		next := widget.RichText().BindSpans(spans)
		if text == nil {
			first = weak.Make(next)
		}
		text = next
		return ggui.MeasureWidget(next, c, env)
	}, func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(text, r) })
	p := ggui.NewProbe(root, ggui.Sz(200, 100))
	defer p.Close()
	for i := range 300 {
		p.Resize(ggui.Sz(float64(i+200), 100))
		p.Frame()
	}
	life.check(t, 1, 0)
	for range 6 {
		runtime.GC()
		if first.Value() == nil {
			return
		}
	}
	t.Fatal("layout retained the first paragraph after replacement")
}

func TestRichTextBoundSpanUnchangedCache(t *testing.T) {
	var measured int
	child := ggui.Cached(ggui.FromFuncs(func(ggui.Constraints, ggui.Env) ggui.Size {
		measured++
		return ggui.Sz(15, 15)
	}, func(*ggui.Canvas, ggui.Rect) {}))
	version := ggui.State(0)
	spans := ggui.Map(version, func(i int) []widget.TextSpan {
		return []widget.TextSpan{widget.Span(string(rune('a' + i))), widget.WidgetSpan(child)}
	})
	p := ggui.NewProbe(widget.RichText().BindSpans(spans), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	for i := range 20 {
		p.Set(version, i+1)
		p.Frame()
	}
	if measured != 1 {
		t.Fatalf("measured %d times, want 1", measured)
	}
}

func TestRichTextBoundSpanCustom(t *testing.T) {
	for _, stable := range []bool{false, true} {
		name := "Box"
		if stable {
			name = "Stable"
		}
		t.Run(name, func(t *testing.T) {
			var life spanLifetime
			version := ggui.State(0)
			spans := ggui.Map(version, func(i int) []widget.TextSpan {
				if i < 0 {
					return nil
				}
				var child ggui.Widget = widget.Box(life.custom())
				if stable {
					child = ggui.Stable(child)
				}
				return []widget.TextSpan{widget.WidgetSpan(child)}
			})
			p := ggui.NewProbe(widget.RichText().BindSpans(spans), ggui.Sz(200, 100))
			defer p.Close()
			for i := range 10 {
				p.Set(version, i)
				p.Frame()
			}
			life.check(t, 10, 9)
			p.Set(version, -1)
			p.Frame()
			life.check(t, 10, 10)
		})
	}
}

// Custom blueprints create a separate mount at each placement.
func TestRichTextBoundSpanCustomPlacements(t *testing.T) {
	var life spanLifetime
	blueprint := life.custom()
	a := widget.WidgetSpan(widget.Box(blueprint))
	b := widget.WidgetSpan(widget.Box(blueprint))
	spans := ggui.State([]widget.TextSpan{a, b})
	p := ggui.NewProbe(widget.RichText().BindSpans(spans), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	life.check(t, 2, 0)
	p.Set(spans, []widget.TextSpan{a})
	p.Frame()
	life.check(t, 2, 1)
	p.Set(spans, nil)
	p.Frame()
	life.check(t, 2, 2)
}

func checkOutsideSpan(t *testing.T, p *ggui.Probe, life *spanLifetime) {
	t.Helper()
	for range 10 {
		p.Frame()
	}
	life.check(t, 1, 0)
	if _, ok := p.FindText("span"); !ok {
		t.Fatal("the widget outside BindSpans disappeared")
	}
}

func TestRichTextBoundSpanSharedOutside(t *testing.T) {
	for _, kind := range []string{"Row", "Spans"} {
		for _, nested := range []bool{false, true} {
			for _, first := range []bool{false, true} {
				name := kind
				if nested {
					name += "/Component"
				}
				if first {
					name += "/OutsideFirst"
				} else {
					name += "/InlineFirst"
				}
				t.Run(name, func(t *testing.T) {
					var life spanLifetime
					child := life.component()
					spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(child)})
					inline := widget.RichText().BindSpans(spans)
					var outside ggui.Widget = widget.Row(child)
					if kind == "Spans" {
						outside = widget.RichText().Spans(widget.WidgetSpan(child))
					}
					if nested {
						body := outside
						outside = ggui.Component(func(ggui.Build) ggui.Widget { return body })
					}
					share := ggui.State(false)
					root := ggui.View(share, func(both bool) ggui.Widget {
						if !both {
							return inline
						}
						if first {
							return widget.Column(outside, inline)
						}
						return widget.Column(inline, outside)
					})
					p := ggui.NewProbe(root, ggui.Sz(200, 100))
					defer func() { p.Close(); life.check(t, 1, 1) }()
					p.Frame()
					p.Set(share, true)
					p.Frame()
					life.check(t, 1, 0)
					p.Set(spans, nil)
					checkOutsideSpan(t, p, &life)
				})
			}
		}
	}
}

func TestRichTextBoundSpanMoveToRow(t *testing.T) {
	var life spanLifetime
	child := life.component()
	spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(child)})
	inline := ggui.State(true)
	root := ggui.View(inline, func(show bool) ggui.Widget {
		if show {
			return widget.RichText().BindSpans(spans)
		}
		return widget.Row(child)
	})
	p := ggui.NewProbe(root, ggui.Sz(200, 100))
	defer func() { p.Close(); life.check(t, 1, 1) }()
	p.Frame()
	for i := range 3 {
		p.Set(inline, i%2 != 0)
		checkOutsideSpan(t, p, &life)
	}
}

func TestRichTextBoundSpanSharedCache(t *testing.T) {
	for _, mode := range []string{"Hit", "Miss"} {
		t.Run(mode, func(t *testing.T) {
			var life spanLifetime
			child := life.component()
			measures := 0
			cached := ggui.Cached(ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
				measures++
				return ggui.MeasureWidget(child, c, env)
			}, func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(child, r) }))
			spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(cached)})
			inline := widget.RichText().BindSpans(spans)
			// Match the inline constraints so a hit skips the component entirely.
			outside := widget.Row(ggui.FromFuncs(func(_ ggui.Constraints, env ggui.Env) ggui.Size {
				return ggui.MeasureWidget(cached, ggui.Loose(ggui.Sz(math.Inf(1), math.Inf(1))), env)
			}, func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(cached, r) }))
			share := ggui.State(false)
			root := ggui.View(share, func(both bool) ggui.Widget {
				if !both {
					return inline
				}
				if mode == "Hit" {
					return widget.Column(inline, outside)
				}
				return widget.Column(ggui.Provide(ggui.NewEnvKey[int]("other"), 1, outside), inline)
			})
			p := ggui.NewProbe(root, ggui.Sz(200, 100))
			defer func() { p.Close(); life.check(t, 1, 1) }()
			p.Frame()
			p.Set(share, true)
			p.Frame()
			if (measures == 1) != (mode == "Hit") {
				t.Fatalf("%s measured %d times", mode, measures)
			}
			p.Set(spans, nil)
			checkOutsideSpan(t, p, &life)
		})
	}
}

func TestRichTextBoundSpanSharedCustom(t *testing.T) {
	var life spanLifetime
	// The same Box supplies a single placement for the Custom blueprint.
	child := widget.Box(life.custom())
	spans := ggui.State([]widget.TextSpan{widget.WidgetSpan(child)})
	inline := widget.RichText().BindSpans(spans)
	share := ggui.State(false)
	root := ggui.View(share, func(both bool) ggui.Widget {
		if !both {
			return inline
		}
		return widget.Column(inline, widget.Row(child))
	})
	p := ggui.NewProbe(root, ggui.Sz(200, 100))
	defer func() { p.Close(); life.check(t, 1, 1) }()
	p.Frame()
	p.Set(share, true)
	p.Frame()
	before := life.paints
	p.Set(spans, nil)
	for range 10 {
		p.Frame()
	}
	life.check(t, 1, 0)
	if life.paints == before {
		t.Fatal("the remaining Custom placement was not painted")
	}
}
