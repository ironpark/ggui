package widget

import (
	"testing"

	"github.com/ironpark/ggui"
)

func TestRichTextSelectionSurvivesScrollingOutOfClip(t *testing.T) {
	text := RichText(Span("one two three")).Selectable()
	var sc ScrollController
	p := ggui.NewProbe(Scroll(Column(text, EmptyBox().Size(200, 400))).Controller(&sc), ggui.Sz(200, 60))
	defer p.Close()
	p.Frame()
	r := text.rect
	p.Press(textAt(text, r, 0))
	p.Move(textAt(text, r, 3))
	sc.JumpTo(160)
	p.Move(ggui.Pt(25, 20))
	if text.rect.Origin.Y+text.rect.Size.H > 0 || text.SelectedText() != "one" {
		t.Fatalf("expected clipped selection, rect=%v selection=%q", text.rect, text.SelectedText())
	}
	sc.JumpTo(0)
	p.Move(textAt(text, r, 7))
	p.Release(textAt(text, r, 7))
	if got := text.SelectedText(); got != "one two" {
		t.Fatalf("selection after return = %q", got)
	}
}

func TestPointerCancelClearsDragState(t *testing.T) {
	cancel := ggui.PointerEvent{Kind: ggui.PointerCancel, Button: ggui.MouseButtonLeft}
	scroll := &ScrollWidget{dragging: true, thumbHovered: true}
	if !(scrollThumb{scroll}).HandlePointer(cancel) || scroll.dragging || scroll.thumbHovered {
		t.Fatal("scroll thumb held")
	}
	input := &TextInputWidget{thumbDragging: true, thumbHovered: true}
	if !(textInputThumb{input}).HandlePointer(cancel) || input.thumbDragging || input.thumbHovered {
		t.Fatal("input thumb held")
	}
	lines := &LinesWidget[string, int]{dragging: true}
	if !lines.HandlePointer(cancel) || lines.dragging {
		t.Fatal("lines still dragging")
	}

	field := TextInput(ggui.State("input"))
	p := ggui.NewProbe(field, ggui.Sz(160, 32))
	defer p.Close()
	p.Press(ggui.Pt(10, 10))
	if field.clicks.Count() != 1 || !field.HandlePointer(cancel) || field.clicks.Count() != 0 {
		t.Fatal("input selection still dragging")
	}

	text := RichText(Span("click here").OnTap(func() { t.Fatal("canceled link tapped") })).Selectable()
	q := ggui.NewProbe(text, ggui.Sz(200, 40))
	defer q.Close()
	q.Frame()
	q.Press(textAt(text, text.rect, 1))
	q.Move(textAt(text, text.rect, 6))
	link := text.links[0]
	if !link.dragged || text.clicks.Count() != 1 {
		t.Fatal("link did not transfer to selection")
	}
	if !link.HandlePointer(cancel) || link.dragged || link.inter.Pressed || text.clicks.Count() != 0 {
		t.Fatal("link selection still dragging")
	}
}

func TestPointerWidgetLosesCaptureWithoutUpOrTap(t *testing.T) {
	show := ggui.State(true)
	drags := 0
	button := Pointer(EmptyBox()).OnDrag(func(ggui.PointerEvent) { drags++ }).OnUp(func(ggui.PointerEvent) { t.Fatal("up on cancel") }).OnTap(func(ggui.UI) { t.Fatal("tap on cancel") })
	p := ggui.NewProbe(ggui.If(show, func() ggui.Widget { return button }), ggui.Sz(100, 40))
	defer p.Close()
	at := ggui.Pt(10, 10)
	p.Press(at)
	p.Move(at)
	p.Set(show, false)
	p.Move(at)
	p.Release(at)
	if drags != 1 {
		t.Fatalf("drags=%d", drags)
	}
}

func TestRebuiltPointerKeepsPress(t *testing.T) {
	for _, mode := range []string{"Pointer", "Tap", "unrelated"} {
		t.Run(mode, func(t *testing.T) {
			pressed, rebuild := ggui.State(false), ggui.State(false)
			builds, ups, taps, drags := 0, 0, 0, 0
			signal := pressed
			if mode == "unrelated" {
				signal = rebuild
			}
			tree := ggui.View(signal, func(bool) ggui.Widget {
				builds++
				child := EmptyBox().Size(100, 40)
				tap := func(ggui.UI) { taps++ }
				w := Pointer(child).OnTap(tap)
				if mode == "Tap" {
					w = Tap(child, tap)
				}
				return w.OnDown(func(ggui.PointerEvent) { ggui.RunAction(ggui.SetTo(pressed, true)) }).
					OnUp(func(ggui.PointerEvent) { ups++; ggui.RunAction(ggui.SetTo(pressed, false)) }).
					OnDrag(func(ggui.PointerEvent) { drags++ })
			})
			p := ggui.NewProbe(tree, ggui.Sz(100, 40))
			defer p.Close()
			p.Press(ggui.Pt(10, 10))
			if mode == "unrelated" {
				p.Set(rebuild, true)
			}
			p.Move(ggui.Pt(30, 10))
			p.Release(ggui.Pt(30, 10))
			if builds < 2 || ups != 1 || taps != 1 || drags != 1 || p.Read(pressed) {
				t.Fatalf("builds=%d ups=%d taps=%d drags=%d pressed=%v", builds, ups, taps, drags, p.Read(pressed))
			}
		})
	}
}

func TestVirtualListRetainsSelectionPress(t *testing.T) {
	for _, mode := range []string{"Selectable", "SelectionArea", "nested", "removed"} {
		t.Run(mode, func(t *testing.T) {
			data := make([]int, 30)
			for i := range data {
				data[i] = i
			}
			items := ggui.State(data)
			text := RichText(Span("one two three")).Selectable()
			var area *SelectionAreaWidget
			vl := VirtualList(items, func(i int) int { return i }, func(_ ggui.Build, key int, _ ggui.Source[int]) ggui.Widget {
				if key == 0 {
					if mode == "nested" {
						return EachKeyed(ggui.Const([]int{0}), func(i int) int { return i }, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
							return text
						})
					}
					if mode == "SelectionArea" {
						area = SelectionArea(text)
						return area
					}
					return text
				}
				return RichText(Span("one two three")).Selectable()
			}).ItemExtent(30).Retain(0)
			var sc ScrollController
			p := ggui.NewProbe(Scroll(vl).Controller(&sc), ggui.Sz(200, 90))
			defer p.Close()
			p.Frame()
			r := text.rect
			p.Press(textAt(text, r, 0))
			p.Move(textAt(text, r, 3))
			sc.JumpTo(360)
			p.Move(ggui.Pt(25, 20))
			if vl.list.first == 0 || vl.list.entries[0] == nil {
				t.Fatal("row must be retained offscreen")
			}
			if mode == "removed" {
				p.Set(items, data[1:])
				p.Move(ggui.Pt(30, 20))
				if vl.list.entries[0] != nil || text.clicks.Count() != 0 {
					t.Fatal("deleted row still captured")
				}
				return
			}
			sc.JumpTo(0)
			end := textAt(text, r, 13)
			p.Move(end)
			p.Release(end)
			if text.SelectedText() != "one two three" || area != nil && area.SelectedText() != "one two three" {
				t.Fatalf("selection after return = %q", text.SelectedText())
			}
		})
	}
}

func TestMultilineLinkWithClippedLastLine(t *testing.T) {
	taps := 0
	text := RichText(Span("first line\nsecond line").OnTap(func() { taps++ }))
	p := ggui.NewProbe(Scroll(text), ggui.Sz(180, 16))
	defer p.Close()
	p.Frame()
	if len(text.links[0].boxes) < 2 || text.links[0].boxes[1].Origin.Y < 16 {
		t.Fatalf("expected one visible line: %v", text.links[0].boxes)
	}
	p.Click(textAt(text, text.rect, 1))
	if taps != 1 {
		t.Fatalf("taps=%d", taps)
	}
}

func TestRebuiltPressInsideTransform(t *testing.T) {
	for _, mode := range []string{"scale", "rotate", "translate"} {
		t.Run(mode, func(t *testing.T) {
			taps, builds := 0, 0
			rebuild := ggui.State(false)
			w := Transform(ggui.View(rebuild, func(bool) ggui.Widget {
				builds++
				return Tap(EmptyBox(), func(ggui.UI) { taps++ })
			}))
			switch mode {
			case "scale":
				w.Scale(0.75)
			case "rotate":
				w.Rotate(0.3)
			case "translate":
				w.Translate(7, 9)
			}
			p := ggui.NewProbe(w, ggui.Sz(120, 80))
			defer p.Close()
			at := ggui.Pt(60, 40)
			p.Press(at)
			p.Set(rebuild, true)
			p.Release(at)
			if builds != 2 || taps != 1 {
				t.Fatalf("builds=%d taps=%d", builds, taps)
			}
		})
	}
}

func TestModalPopupRebuildDuringOpenerPress(t *testing.T) {
	open, rebuild := ggui.State(false), ggui.State(false)
	taps, builds := 0, 0
	opener := Tap(EmptyBox().Size(100, 40), func(ggui.UI) { taps++ }).OnDown(func(ggui.PointerEvent) { ggui.RunAction(ggui.SetTo(open, true)) })
	popup := ggui.View(rebuild, func(bool) ggui.Widget {
		builds++
		return Popup(EmptyBox().Size(80, 30), Text("popup")).BindOpen(open).Key("panel")
	})
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, Column(opener, popup)), ggui.Sz(240, 180))
	defer p.Close()
	at := ggui.Pt(10, 15)
	p.Press(at)
	p.Set(rebuild, true)
	p.Release(at)
	if builds != 2 || taps != 1 || !p.Read(open) {
		t.Fatalf("builds=%d taps=%d open=%t", builds, taps, p.Read(open))
	}
}

func TestModalPopupInlineBindingDuringOpenerPress(t *testing.T) {
	for _, mode := range []string{"keyed anchor", "external opener"} {
		t.Run(mode, func(t *testing.T) {
			open, rebuild := ggui.State(false), ggui.State(false)
			taps, builds := 0, 0
			opener := Tap(EmptyBox().Size(100, 40), func(ggui.UI) { taps++ }).OnDown(func(ggui.PointerEvent) {
				ggui.RunAction(ggui.SetTo(open, true))
			})
			popup := ggui.View(rebuild, func(bool) ggui.Widget {
				builds++
				bound := ggui.Bind(func(r ggui.Read) bool { return r.Get(open) }, func(u ggui.UI, v bool) { u.Set(open, v) })
				if mode == "keyed anchor" {
					return Popup(opener, Text("popup")).BindOpen(bound).Key("panel")
				}
				return Popup(EmptyBox().Size(80, 30), Text("popup")).BindOpen(bound)
			})
			tree := Column(popup)
			if mode == "external opener" {
				tree = Column(opener, popup)
			}
			p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, tree), ggui.Sz(240, 180))
			defer p.Close()
			at := ggui.Pt(10, 15)
			p.Press(at)
			p.Set(rebuild, true)
			p.Release(at)
			if builds != 2 || taps != 1 || !p.Read(open) {
				t.Fatalf("builds=%d taps=%d open=%t", builds, taps, p.Read(open))
			}
		})
	}
}

func TestVirtualListDoesNotTapReplacementRow(t *testing.T) {
	data := make([]int, 30)
	for i := range data {
		data[i] = i + 1
	}
	up, tap := 0, 0
	list := VirtualList(ggui.Const(data), func(k int) int { return k }, func(_ ggui.Build, k int, _ ggui.Source[int]) ggui.Widget {
		return Tap(EmptyBox().Size(160, 30), func(ggui.UI) { tap = k }).OnUp(func(ggui.PointerEvent) { up = k })
	}).ItemExtent(30).Retain(0)
	var sc ScrollController
	p := ggui.NewProbe(Scroll(list).Controller(&sc), ggui.Sz(160, 90))
	defer p.Close()
	at := ggui.Pt(10, 10)
	p.Press(at)
	sc.JumpTo(600)
	p.Release(at)
	if list.list.first != 20 || tap != 0 || up != 1 {
		t.Fatalf("first=%d up=%d tap=%d", list.list.first, up, tap)
	}
}

func TestRebuiltListKeepsRowPress(t *testing.T) {
	for _, mode := range []string{"EachKeyed", "VirtualList", "OnDown", "nested", "different key", "different outer key"} {
		t.Run(mode, func(t *testing.T) {
			rebuild := ggui.State(false)
			builds, taps := 0, 0
			tree := ggui.View(rebuild, func(changed bool) ggui.Widget {
				builds++
				key := 1
				if changed && (mode == "different key" || mode == "different outer key") {
					key = 21
				}
				items := ggui.Const([]int{key})
				id := func(i int) int { return i }
				row := func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
					return Tap(EmptyBox().Size(160, 30), func(ggui.UI) { taps++ }).OnDown(func(ggui.PointerEvent) {
						if mode == "OnDown" {
							ggui.RunAction(ggui.SetTo(rebuild, true))
						}
					})
				}
				switch mode {
				case "VirtualList":
					return Scroll(VirtualList(items, id, row).ItemExtent(30))
				case "nested", "different outer key":
					return EachKeyed(items, id, func(ggui.Build, int, ggui.Source[int]) ggui.Widget {
						return EachKeyed(ggui.Const([]int{7}), id, row)
					})
				default:
					return EachKeyed(items, id, row)
				}
			})
			p := ggui.NewProbe(tree, ggui.Sz(160, 60))
			defer p.Close()
			at := ggui.Pt(10, 10)
			p.Press(at)
			if mode != "OnDown" {
				p.Set(rebuild, true)
			}
			p.Release(at)
			want := 1
			if mode == "different key" || mode == "different outer key" {
				want = 0
			}
			if builds != 2 || taps != want {
				t.Fatalf("builds=%d taps=%d want=%d", builds, taps, want)
			}
		})
	}
}

func TestBoundPopupAnchorRebuildDuringPress(t *testing.T) {
	for _, external := range []bool{false, true} {
		open, rebuild := ggui.State(false), ggui.State(false)
		builds, taps := 0, 0
		tree := ggui.View(rebuild, func(bool) ggui.Widget {
			builds++
			anchor := Tap(EmptyBox().Size(100, 40), func(ggui.UI) { taps++ }).OnDown(func(ggui.PointerEvent) {
				if !external {
					ggui.RunAction(ggui.SetTo(open, true))
				}
			})
			return Popup(anchor, Text("popup")).BindOpen(open)
		})
		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, Column(tree)), ggui.Sz(240, 180))
		defer p.Close()
		at := ggui.Pt(10, 15)
		p.Press(at)
		want := 1
		if external {
			p.Set(open, true)
			want = 0
		}
		p.Set(rebuild, true)
		p.Release(at)
		if builds != 2 || taps != want || !p.Read(open) {
			t.Errorf("external=%v builds=%d taps=%d open=%v", external, builds, taps, p.Read(open))
		}
	}
}
