package ui

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// WindowProbe queues keys and the release together until the next Step.
func openWindowMenuRow(t *testing.T, triggerWidget ggui.Widget, name, label string) (*ggui.WindowProbe, ggui.Found) {
	t.Helper()
	root := ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(triggerWidget))
	p := ggui.NewWindowProbe(func() ggui.Widget { return root }, ggui.Sz(400, 300))
	t.Cleanup(p.Close)
	p.Step(0)
	trigger, ok := p.Find(name)
	if !ok {
		t.Fatalf("missing trigger %q", name)
	}
	p.Click(trigger.Center())
	p.Step(0)
	row, ok := p.Find(label)
	if !ok {
		t.Fatalf("missing row %q", label)
	}
	return p, row
}

func TestMenuSliderEscapeBeforeUpInSameFrame(t *testing.T) {
	for _, test := range []struct {
		name        string
		bar, reopen bool
	}{
		{"close", false, false}, {"reopen", false, true}, {"menubar", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			commits := 0
			menu := Menu("Sound", MenuSlider("Volume", ggui.State(50.), 0, 100).OnCommit(func(float64) { commits++ }))
			var triggerWidget ggui.Widget = menu
			popup := menu.Popup()
			if test.bar {
				bar := Menubar(menu)
				triggerWidget, popup = bar, bar.Popup()
			}
			p, row := openWindowMenuRow(t, triggerWidget, "Sound", "Volume")
			at := ggui.Pt(row.Center().X, row.Rect.Origin.Y+row.Rect.Size.H-14)
			p.Press(at)
			p.Step(0)
			if !menu.sliding() {
				t.Fatal("missing slider capture")
			}
			p.Key("Escape")
			if test.reopen {
				p.Key("Down")
			}
			p.Release(at)
			p.Step(0)
			if popup.IsOpen() != test.reopen || commits != 0 || menu.sliding() || menu.items[0].inter.Pressed {
				t.Fatalf("open=%v commits=%d sliding=%v row pressed=%v", popup.IsOpen(), commits, menu.sliding(), menu.items[0].inter.Pressed)
			}
		})
	}
}

func TestCommandListModes(t *testing.T) {
	t.Parallel()
	entries := []CommandEntry{CommandItem("Scab", nil), CommandItem("Cab", nil)}
	for _, mode := range []commandListMode{commandMode, comboboxListMode} {
		c := newCommandList(ggui.State("cab"), mode, entries)
		c.localize(ggui.Env{})
		c.filter()
		_, name := c.field.Semantics()
		key := func(k ggui.KeyboardKey) bool { return c.key(ggui.KeyEvent{Kind: ggui.KeyPress, Key: k}) }
		if c.items[0].style.chrome() != chromeList || len(c.matched) != 2 {
			t.Fatalf("mode %v: matches %v, style %v", mode, c.matched, c.items[0].style)
		}
		switch mode {
		case commandMode:
			if c.highlight != 1 || name != c.words.SearchCommands || c.emptyLabel() != c.words.NoResults {
				t.Fatalf("command: first %d, name %q, empty %q", c.highlight, name, c.emptyLabel())
			}
			if !key(ggui.KeyEnd) || c.highlight != 0 || !key(ggui.KeyHome) || c.highlight != 1 || !key(ggui.KeyArrowUp) || c.highlight != 1 {
				t.Fatal("command navigation did not stop at the first ranked result")
			}
			c.Loop(true)
			if !key(ggui.KeyArrowUp) || c.highlight != 0 {
				t.Fatal("command Loop did not wrap")
			}
		case comboboxListMode:
			if c.highlight != 0 || name != c.words.SearchOptions || c.emptyLabel() != c.words.NoItemsFound {
				t.Fatalf("combobox: first %d, name %q, empty %q", c.highlight, name, c.emptyLabel())
			}
			if key(ggui.KeyEnd) || key(ggui.KeyHome) || !key(ggui.KeyArrowUp) || c.highlight != 1 || !key(ggui.KeyArrowDown) || c.highlight != 0 {
				t.Fatal("combobox should leave Home/End to the input and wrap in option order")
			}
		}
	}
}

func TestMenuItemEscapeBeforeUpInSameFrame(t *testing.T) {
	for _, reopen := range []bool{false, true} {
		t.Run(pick(reopen, "reopen", "close"), func(t *testing.T) {
			taps := 0
			menu := Menu("File", MenuItem("Delete", func(ggui.UI) { taps++ }))
			p, row := openWindowMenuRow(t, menu, "File", "Delete")
			p.Press(row.Center())
			p.Step(0)
			if !menu.items[0].inter.Pressed {
				t.Fatal("missing row press")
			}
			p.Key("Escape")
			if reopen {
				p.Key("Down")
			}
			p.Release(row.Center())
			p.Step(0)
			if taps != 0 || menu.Popup().IsOpen() != reopen {
				t.Fatalf("Delete ran %d times, open=%v, want 0 and open=%v", taps, menu.Popup().IsOpen(), reopen)
			}
		})
	}
}

func TestMenuItemStandaloneActivation(t *testing.T) {
	for _, viaAction := range []bool{false, true} {
		taps := 0
		menu := Menu("File", MenuItem("Delete", func(ggui.UI) { taps++ }))
		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(menu)), ggui.Sz(400, 300))
		defer p.Close()
		p.Frame()
		menu.Popup().Show()
		p.Frame()
		row, ok := p.Semantics().Find(ggui.RoleMenuItem, "Delete")
		if !ok {
			t.Fatal("missing Delete row")
		}
		if viaAction {
			p.PerformAction(row.ID, ggui.SemanticsAction{Kind: ggui.ActionPress})
		} else {
			menu.items[0].HandlePointer(ggui.PointerEvent{Kind: ggui.PointerTap, Button: ggui.MouseButtonLeft, Pos: row.Rect.Center()})
		}
		if taps != 1 {
			t.Fatalf("viaAction=%v: got %d activations, want 1", viaAction, taps)
		}
	}
}

func TestMenuReopenReleasesOldRows(t *testing.T) {
	volume := MenuSlider("Volume", ggui.State(50.), 0, 100)
	check := func(it *menuItemWidget, reopen func()) {
		t.Helper()
		it.inter.Pressed = true
		if it.slider != nil {
			it.slider.inter.Pressed = true
		}
		reopen()
		if it.inter.Pressed || it.slider != nil && it.slider.inter.Pressed {
			t.Error("reopen preserved a press on the previous row")
		}
	}
	menu := Menu("Sound", Submenu("Output", volume))
	sub := menu.items[0]
	sub.openSub(true)
	check(sub.sub.items[0], func() { sub.openSub(true) })
	for _, ctx := range []*ContextMenuWidget{
		ContextMenuFunc(widget.EmptyBox(), func() []MenuEntry { return []MenuEntry{volume} }),
		NativeContextMenu(widget.EmptyBox(), ggui.MenuAction("Delete", "", func() {})),
	} {
		p := ggui.NewProbe(ctx, ggui.Sz(400, 300))
		open := func() {
			p.Do(func(ggui.UI) { ctx.open(ggui.Point{}, ggui.Point{}, true) })
		}
		open()
		check(ctx.menu.items[0], open)
		p.Close()
	}
}

func TestMenuDisabledRebuildKeepsPointerMotion(t *testing.T) {
	disabled := ggui.State(false)
	extra := ggui.State(true)
	var picked []string

	root := ggui.View(extra, func(showExtra bool) ggui.Widget {
		entries := []MenuEntry{
			MenuItem("Alpha", func(ggui.UI) { picked = append(picked, "Alpha") }),
			MenuItem("Apricot", func(ggui.UI) { picked = append(picked, "Apricot") }),
		}
		if showExtra {
			entries = append(entries, MenuItem("Extra", func(ggui.UI) { picked = append(picked, "Extra") }))
		}
		return widget.Column(Menu("Actions", entries...).BindDisabled(disabled))
	})
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, root), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()

	// Open by pointer and click the second row so the stationary pointer rests there.
	p.Tap("Actions")
	p.Frame()
	p.Tap("Apricot")
	p.Frame()

	// Disable, rebuild while inert (skipping HitKey/Adopt), then re-enable.
	p.Set(disabled, true)
	p.Frame()
	p.Set(extra, false)
	p.Frame()
	p.Frame()
	p.Set(disabled, false)
	p.Frame()

	// Reopen from the keyboard: the stationary pointer on Apricot must not
	// steal the first-row highlight from Alpha.
	for range 4 {
		if f, ok := p.Semantics().Focused(); ok && f.Name == "Actions" {
			break
		}
		p.Type(ggui.Mods{}, ggui.KeyTab)
		p.Frame()
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()

	if len(picked) != 2 || picked[0] != "Apricot" || picked[1] != "Alpha" {
		t.Fatalf("picked = %v, want [Apricot Alpha]", picked)
	}
}
