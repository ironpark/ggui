package ui

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestWindowBlurCancelsSlider(t *testing.T) {
	commits := 0
	s := Slider(ggui.State(50.), 0, 100).OnCommit(func(float64) { commits++ })
	p := ggui.NewWindowProbe(func() ggui.Widget { return s }, ggui.Sz(224, 40))
	defer p.Close()
	p.Step(0)
	p.Press(ggui.Pt(60, 18))
	p.Step(0)
	if !s.inter.Pressed {
		t.Fatal("slider not pressed")
	}
	p.SetFocused(false)
	p.Step(0)
	p.Release(ggui.Pt(120, 18))
	p.Step(0)
	if s.inter.Pressed || commits != 0 {
		t.Fatalf("pressed=%v commits=%d after blur", s.inter.Pressed, commits)
	}
}

func TestCancelSliderOnInertOrUnmount(t *testing.T) {
	for _, inert := range []bool{false, true} {
		show := ggui.State(true)
		commits, ups := 0, 0
		s := Slider(ggui.State(50.), 0, 100).OnCommit(func(float64) { commits++ })
		tree := widget.Pointer(ggui.If(show, func() ggui.Widget { return s })).OnUp(func(ggui.PointerEvent) { ups++ })
		p := ggui.NewProbe(tree, ggui.Sz(224, 40))
		defer p.Close()
		at := ggui.Pt(80, 18)
		p.Press(at)
		if !s.inter.Pressed {
			t.Fatal("missing down")
		}
		if inert {
			s.Disabled(true)
		} else {
			p.Set(show, false)
		}
		p.Move(at)
		p.Release(at)
		if s.inter.Pressed || commits+ups != 0 {
			t.Fatalf("inert=%t pressed=%v commits=%d leaked=%d", inert, s.inter.Pressed, commits, ups)
		}
	}
}

func TestCancelCapturedControls(t *testing.T) {
	cancel := ggui.PointerEvent{Kind: ggui.PointerCancel, Button: ggui.MouseButtonLeft}
	commits := 0
	s := RangeSlider(ggui.State([]float64{20, 80}), 0, 100).OnCommit(func([]float64) { commits++ })
	p := ggui.NewProbe(s, ggui.Sz(224, 40))
	defer p.Close()
	p.Press(ggui.Pt(110, 18))
	if !s.inter.Pressed || !s.HandlePointer(cancel) || s.inter.Pressed {
		t.Fatal("track press not canceled")
	}
	p.Release(ggui.Pt(110, 18))
	p.Press(ggui.Pt(176, 18))
	thumb := s.thumbs[1]
	if !thumb.Pressed || !thumb.HandlePointer(cancel) || thumb.Pressed {
		t.Fatal("thumb press not canceled")
	}
	p.Release(ggui.Pt(176, 18))
	if commits != 0 {
		t.Fatalf("canceled range committed %d times", commits)
	}

	c := &CarouselWidget{dragging: true, velocity: 200}
	c.inter.Pressed = true
	if !c.HandlePointer(cancel) || c.dragging || c.velocity != 0 || c.inter.Pressed {
		t.Fatal("carousel still dragging")
	}
	r := &ResizableWidget{dragOffset: 20}
	r.inter.Pressed = true
	if !r.HandlePointer(cancel) || r.inter.Pressed || r.dragOffset != 0 {
		t.Fatal("divider still dragging")
	}
	o := &InputOTPWidget{dragAnchor: 3}
	o.inter.Pressed = true
	if !o.HandlePointer(cancel) || o.inter.Pressed || o.dragAnchor != 0 {
		t.Fatal("OTP still dragging")
	}
}

func TestMenuEscapeDropsLateUpOverBackground(t *testing.T) {
	commits, ups := 0, 0
	menu := Menu("Audio", MenuSlider("Volume", ggui.State(50.), 0, 100).OnCommit(func(float64) { commits++ }))
	root := widget.Pointer(widget.Column(menu)).OnUp(func(ggui.PointerEvent) { ups++ })
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, root), ggui.Sz(400, 300))
	defer p.Close()
	menu.Popup().Show()
	row, ok := p.FindRole(ggui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("missing slider")
	}
	pos := ggui.Pt(row.Rect.Center().X, row.Rect.Origin.Y+row.Rect.Size.H-14)
	it := menu.items[0]
	p.Press(pos)
	if !it.slider.inter.Pressed {
		t.Fatal("slider not pressed")
	}
	p.Key("Escape")
	p.Release(pos)
	if menu.Popup().IsOpen() || it.slider.inter.Pressed || it.inter.Pressed || commits+ups != 0 {
		t.Fatalf("after Escape: open=%t pressed=%t commits=%d background ups=%d", menu.Popup().IsOpen(), it.slider.inter.Pressed, commits, ups)
	}
	p.Release(pos)
	if ups != 1 {
		t.Fatalf("background did not receive subsequent release: %d", ups)
	}
}

func TestSliderReleaseAndBlurOrder(t *testing.T) {
	for _, upFirst := range []bool{true, false} {
		commits := 0
		s := Slider(ggui.State(50.), 0, 100).OnCommit(func(float64) { commits++ })
		p := ggui.NewWindowProbe(func() ggui.Widget { return s }, ggui.Sz(224, 40))
		defer p.Close()
		p.Step(0)
		p.Press(ggui.Pt(60, 18))
		p.Step(0)
		if upFirst {
			p.Release(ggui.Pt(120, 18))
		}
		p.SetFocused(false)
		if !upFirst {
			p.Release(ggui.Pt(120, 18))
		}
		p.Step(0)
		if s.inter.Pressed || upFirst && commits != 1 || !upFirst && commits != 0 {
			t.Errorf("upFirst=%t pressed=%t commits=%d", upFirst, s.inter.Pressed, commits)
		}
	}
}

func TestPressPrefersHandlerOverDuplicateKey(t *testing.T) {
	t.Run("button", func(t *testing.T) {
		taps := 0
		first := Button("Delete", func(ggui.UI) { taps++ }).Key("delete")
		second := Button("Delete", func(ggui.UI) { t.Fatal("second tapped") }).Key("delete")
		p := ggui.NewProbe(widget.Column(first, second), ggui.Sz(240, 120))
		defer p.Close()
		p.Click(ggui.Pt(20, 16))
		if taps != 1 || first.inter.Pressed || second.inter.Pressed {
			t.Fatalf("taps=%d pressed=%v/%v", taps, first.inter.Pressed, second.inter.Pressed)
		}
	})
	t.Run("slider", func(t *testing.T) {
		commits := 0
		first := Slider(ggui.State(0.), 0, 100).Key("volume").OnCommit(func(float64) { commits++ })
		second := Slider(ggui.State(0.), 0, 100).Key("volume").OnCommit(func(float64) { t.Fatal("second committed") })
		p := ggui.NewProbe(widget.Column(first, second), ggui.Sz(240, 120))
		defer p.Close()
		p.Click(ggui.Pt(70, 16))
		if commits != 1 || first.inter.Pressed || second.inter.Pressed {
			t.Fatalf("commits=%d pressed=%v/%v", commits, first.inter.Pressed, second.inter.Pressed)
		}
	})
}

func TestModalOpenedByDown(t *testing.T) {
	for _, mode := range []string{"Popup", "Popover", "nested", "If", "external"} {
		t.Run(mode, func(t *testing.T) {
			open := ggui.State(false)
			ups, taps, built := 0, 0, 0
			modal := func() ggui.Overlay {
				return ggui.NewOverlay(ggui.OverlaySpec{Modal: true, TrapFocus: true, Build: func(func()) ggui.Widget {
					built++
					return widget.EmptyBox().Size(30, 30)
				}})
			}
			opener := widget.Pointer(widget.EmptyBox().Size(100, 40)).
				OnDown(func(ggui.PointerEvent) {
					ggui.RunAction(func(u ggui.UI) {
						if mode == "nested" {
							u.Present(modal())
							u.Present(modal())
						} else if mode != "external" {
							u.Set(open, true)
						}
					})
				}).OnUp(func(ggui.PointerEvent) { ups++ }).OnTap(func(ggui.UI) { taps++ })
			var panel ggui.Widget
			var isOpen func() bool
			switch mode {
			case "Popup", "external":
				pop := widget.Popup(widget.EmptyBox().Size(80, 30), widget.Text("content")).BindOpen(open)
				panel, isOpen = pop, pop.IsOpen
			case "Popover":
				pop := Popover("open", widget.Text("content")).Modal(true).BindOpen(open)
				panel, isOpen = pop, pop.IsOpen
			case "If":
				panel = ggui.If(open, func() ggui.Widget {
					return ggui.Component(func(b ggui.Build) ggui.Widget {
						b.Present(open, modal())
						return widget.EmptyBox()
					})
				})
			default:
				panel = widget.EmptyBox()
			}
			p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(opener, panel)), ggui.Sz(320, 220))
			defer p.Close()
			at := ggui.Pt(10, 15)
			p.Press(at)
			p.Frame()
			want := 1
			if mode == "external" {
				p.Set(open, true)
				want = 0
			}
			p.Move(at)
			p.Release(at)
			if isOpen != nil && !isOpen() || mode == "nested" && built != 2 || mode == "If" && built != 1 {
				t.Fatalf("modal not open, built=%d", built)
			}
			if ups != want || taps != want {
				t.Fatalf("ups=%d taps=%d want=%d", ups, taps, want)
			}
		})
	}
}

func TestRebuiltControlPress(t *testing.T) {
	t.Run("column grip", func(t *testing.T) {
		width, rebuild := ggui.State(144.), ggui.State(false)
		p := ggui.NewProbe(ggui.View(rebuild, func(bool) ggui.Widget {
			return &columnGrip{cell: widget.EmptyBox(), width: width}
		}), ggui.Sz(100, 40))
		defer p.Close()
		p.Press(ggui.Pt(97, 12))
		p.Set(rebuild, true)
		p.Move(ggui.Pt(107, 12))
		p.Release(ggui.Pt(107, 12))
		if got := p.Read(width); got != 154 {
			t.Fatalf("width=%v, lost origin of drag", got)
		}
	})
	t.Run("sidebar rail", func(t *testing.T) {
		collapsed, rebuild := ggui.State(false), ggui.State(false)
		p := ggui.NewProbe(ggui.View(rebuild, func(bool) ggui.Widget {
			return Sidebar(ggui.State("a"), SidebarItem("a", "Alpha")).Collapsible(SidebarCollapseIcon).BindCollapsed(collapsed).Rail(true)
		}), ggui.Sz(256, 220))
		defer p.Close()
		rail, ok := p.FindRole(ggui.RoleButton, "")
		if !ok {
			t.Fatal("no rail")
		}
		p.Press(rail.Center())
		p.Set(rebuild, true)
		p.Release(rail.Center())
		if !p.Read(collapsed) {
			t.Fatal("sidebar did not collapse")
		}
	})
	t.Run("tree toggle", func(t *testing.T) {
		expanded, rebuild := ggui.State(map[int]bool{}), ggui.State(false)
		p := ggui.NewProbe(ggui.View(rebuild, func(bool) ggui.Widget {
			return Tree(ggui.Const([]int{1}), func(i int) int { return i }, func(i int) []int {
				if i == 1 {
					return []int{2}
				}
				return nil
			}, func(ggui.Readable[int]) ggui.Widget { return widget.Text("item") }).BindExpanded(expanded)
		}), ggui.Sz(240, 120))
		defer p.Close()
		at := ggui.Pt(16, 16)
		p.Press(at)
		p.Set(rebuild, true)
		p.Release(at)
		if !p.Read(expanded)[1] {
			t.Fatal("tree did not expand")
		}
	})
}

type cancelBinding[T any] struct {
	ggui.Binding[T]
	cancels int
}

func (b *cancelBinding[T]) CancelEdit(ggui.UI) { b.cancels++ }

func TestSliderBindingsCancelPreview(t *testing.T) {
	rangeValue := &cancelBinding[[]float64]{Binding: ggui.State([]float64{20, 80})}
	s := RangeSlider(rangeValue, 0, 100)
	p := ggui.NewWindowProbe(func() ggui.Widget { return s }, ggui.Sz(224, 40))
	defer p.Close()
	p.Step(0)
	for i, x := range []float64{110, 176} {
		p.Press(ggui.Pt(x, 18))
		p.Step(0)
		if i == 0 && !s.inter.Pressed || i == 1 && !s.thumbs[1].Pressed {
			t.Fatalf("expected press at %v", x)
		}
		p.SetFocused(false)
		p.Step(0)
		p.SetFocused(true)
		p.Step(0)
		if rangeValue.cancels != i+1 {
			t.Fatalf("range cancels=%d", rangeValue.cancels)
		}
	}
	value := &cancelBinding[float64]{Binding: ggui.State(0.)}
	menu := Menu("Audio", MenuSlider("Volume", value, 0, 100))
	q := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(menu)), ggui.Sz(400, 300))
	defer q.Close()
	menu.Popup().Show()
	row, ok := q.FindRole(ggui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("missing slider")
	}
	at := ggui.Pt(row.Rect.Center().X, row.Rect.Origin.Y+row.Rect.Size.H-14)
	q.Press(at)
	q.Key("Escape")
	q.Release(at)
	if value.cancels != 1 {
		t.Fatalf("menu slider cancels=%d", value.cancels)
	}
}

func TestDirectCullingKeepsPress(t *testing.T) {
	t.Run("menu column", func(t *testing.T) {
		taps := 0
		row := widget.Tap(widget.EmptyBox().Size(100, 40), func(ggui.UI) { taps++ })
		col := newMenuColumn([]ggui.Widget{row, widget.EmptyBox().Size(100, 400)})
		var scroll widget.ScrollController
		p := ggui.NewProbe(widget.Scroll(col).Controller(&scroll), ggui.Sz(100, 80))
		defer p.Close()
		at := ggui.Pt(10, 10)
		p.Press(at)
		scroll.JumpTo(200)
		p.Move(at)
		scroll.JumpTo(0)
		p.Release(at)
		if taps != 1 {
			t.Fatalf("taps=%d after menu scroll", taps)
		}
	})
	t.Run("command", func(t *testing.T) {
		taps := 0
		entries := []CommandEntry{CommandItem("First", func(ggui.UI) { taps++ })}
		for range 12 {
			entries = append(entries, CommandItem("Other", func(ggui.UI) {}))
		}
		c := Command(ggui.State(""), entries...).Height(60)
		p := ggui.NewProbe(widget.Column(c), ggui.Sz(300, 160))
		defer p.Close()
		first, ok := p.FindRole(ggui.RoleMenuItem, "First")
		if !ok {
			t.Fatal("first command missing")
		}
		at := first.Center()
		p.Press(at)
		p.Set(c.offset, 200)
		p.Move(at)
		if _, ok := p.FindRole(ggui.RoleMenuItem, "First"); ok {
			t.Fatal("command was not culled")
		}
		p.Set(c.offset, 0)
		p.Release(at)
		if taps != 1 {
			t.Fatalf("taps=%d after command scroll", taps)
		}
	})
	t.Run("carousel", func(t *testing.T) {
		taps := 0
		selected := ggui.State(0)
		c := Carousel(selected, widget.Tap(widget.EmptyBox(), func(ggui.UI) { taps++ }), widget.EmptyBox())
		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, c), ggui.Sz(320, 200))
		defer p.Close()
		at := ggui.Pt(160, 100)
		p.Press(at)
		p.Set(selected, 1)
		p.Move(at)
		p.Set(selected, 0)
		p.Release(at)
		if taps != 1 {
			t.Fatalf("taps=%d after slide returned", taps)
		}
	})
}

func TestRebuiltBoundOverlayDuringOpenerPress(t *testing.T) {
	open, rebuild := ggui.State(false), ggui.State(false)
	taps, builds := 0, 0
	opener := widget.Tap(widget.EmptyBox().Size(100, 40), func(ggui.UI) { taps++ }).OnDown(func(ggui.PointerEvent) { ggui.RunAction(ggui.SetTo(open, true)) })
	panel := ggui.View(rebuild, func(bool) ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ggui.NewOverlay(ggui.OverlaySpec{Modal: true, Build: func(func()) ggui.Widget {
				builds++
				return widget.Text("modal")
			}}))
			return widget.EmptyBox()
		})
	})
	p := ggui.NewProbe(widget.Column(opener, panel), ggui.Sz(240, 180))
	defer p.Close()
	at := ggui.Pt(10, 15)
	p.Press(at)
	p.Set(rebuild, true)
	p.Release(at)
	if builds != 2 || taps != 1 || !p.Read(open) {
		t.Fatalf("builds=%d taps=%d open=%t", builds, taps, p.Read(open))
	}
}

func TestRebuiltContainerKeepsRowPress(t *testing.T) {
	for _, mode := range []string{"carousel tap", "carousel button", "menu column"} {
		t.Run(mode, func(t *testing.T) {
			rebuild := ggui.State(false)
			selected := ggui.State(0)
			builds, taps := 0, 0
			tap := func(ggui.UI) { taps++ }
			tree := ggui.View(rebuild, func(bool) ggui.Widget {
				builds++
				var row ggui.Widget = widget.Tap(widget.EmptyBox().Size(200, 60), tap)
				if mode == "menu column" {
					return newMenuColumn([]ggui.Widget{row})
				}
				if mode == "carousel button" {
					row = Button("Select", tap)
				}
				return Carousel(selected, row).Controls(false).Height(60)
			})
			p := ggui.NewProbe(tree, ggui.Sz(200, 60))
			defer p.Close()
			at := ggui.Pt(100, 30)
			p.Press(at)
			p.Set(rebuild, true)
			p.Release(at)
			if builds != 2 || taps != 1 {
				t.Fatalf("builds=%d taps=%d", builds, taps)
			}
		})
	}
}
