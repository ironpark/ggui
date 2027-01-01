package ggui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// wantSelfNested lays p out and wants the panic that names a widget holding
// itself.
func wantSelfNested(t *testing.T, p *ggui.Probe) (msg string) {
	t.Helper()
	defer func() {
		t.Helper()
		if msg = fmt.Sprint(recover()); !strings.Contains(msg, "contains itself") {
			t.Fatalf("recovered %q", msg)
		}
	}()
	p.Frame()
	return ""
}

// A widget whose builder places the widget itself is named in a panic, where
// measuring it would overflow the stack and end the process.
func TestWidgetContainingItselfPanics(t *testing.T) {
	on, items := ggui.State(true), ggui.State([]int{1})
	key := func(i int) int { return i }
	for name, build := range map[string]func(self *ggui.Widget) ggui.Widget{
		"View": func(self *ggui.Widget) ggui.Widget {
			return ggui.View(on, func(bool) ggui.Widget { return *self })
		},
		"Component": func(self *ggui.Widget) ggui.Widget {
			return ggui.Component(func(ggui.Build) ggui.Widget { return *self })
		},
		"If": func(self *ggui.Widget) ggui.Widget {
			return widget.Column(ggui.If(on, func() ggui.Widget { return *self }))
		},
		"Switcher": func(self *ggui.Widget) ggui.Widget {
			return widget.Switcher(on, func(bool) ggui.Widget { return *self })
		},
		"Each": func(self *ggui.Widget) ggui.Widget {
			return widget.Each(items, func(int, widget.EachItem[int]) ggui.Widget { return *self })
		},
		"VirtualList": func(self *ggui.Widget) ggui.Widget {
			return widget.VirtualList(items, key, func(ggui.Build, int, ggui.Source[int]) ggui.Widget { return *self }).ItemExtent(20)
		},
		"Reorderable": func(self *ggui.Widget) ggui.Widget {
			return widget.Reorderable(items, key, func(widget.EachItem[int]) ggui.Widget { return *self })
		},
		"ListBox": func(self *ggui.Widget) ggui.Widget {
			return ui.ListBox(items, key, func(ggui.Readable[int]) ggui.Widget { return *self })
		},
		"Tree": func(self *ggui.Widget) ggui.Widget {
			return ui.Tree(items, key, func(int) []int { return nil }, func(ggui.Readable[int]) ggui.Widget { return *self })
		},
		"Table": func(self *ggui.Widget) ggui.Widget {
			return ui.Table(items, key, ui.Col("", func(ggui.Readable[int]) ggui.Widget { return *self }))
		},
	} {
		t.Run(name, func(t *testing.T) {
			var w ggui.Widget
			w = build(&w)
			msg := wantSelfNested(t, ggui.NewProbe(w, ggui.Sz(100, 100)))
			if name == "View" && reactive.Debug && !strings.Contains(msg, "selfnested_test.go:") {
				t.Errorf("a debug build does not say where the view was made: %q", msg)
			}
		})
		t.Run(name+" in a parent", func(t *testing.T) {
			var w, parent ggui.Widget
			w = build(&parent)
			parent = widget.Box(widget.Column(widget.Box(w))).Pad(1)
			wantSelfNested(t, ggui.NewProbe(parent, ggui.Sz(100, 100)))
		})
		t.Run(name+" in a box", func(t *testing.T) {
			var w, parent ggui.Widget
			w = build(&parent)
			parent = widget.Box(w)
			wantSelfNested(t, ggui.NewProbe(widget.Column(parent), ggui.Sz(100, 100)))
		})
	}
}

// A widget that comes to hold itself as a value changes is caught then, and
// one placed twice, side by side, holds itself nowhere.
func TestWidgetContainingItselfLater(t *testing.T) {
	over := ggui.State(false)
	var w ggui.Widget
	self := &w
	w = ggui.View(over, func(o bool) ggui.Widget {
		if o {
			return widget.Box(*self)
		}
		return widget.Text("x")
	})
	shared := ggui.View(ggui.State(0), func(int) ggui.Widget { return widget.Text("y") })
	p := ggui.NewProbe(widget.Column(shared, w, widget.Box(shared)), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	reactive.Set(over, true)
	wantSelfNested(t, p)
}
