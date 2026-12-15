package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// ThemeMode offers the three modes by name and writes the one tapped.
func TestThemeModeChoosesLightDarkOrSystem(t *testing.T) {
	t.Parallel()
	mode := ggui.State(theme.ModeSystem)
	p := ggui.NewProbe(widget.Row(ui.ThemeMode(mode)), ggui.Sz(320, 80))
	defer p.Close()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleGroup, "Theme"); !ok {
		t.Fatalf("no group named Theme:\n%s", p.Semantics())
	}
	for _, want := range []theme.Mode{theme.ModeDark, theme.ModeLight, theme.ModeSystem} {
		p.Tap(want.String())
		p.Frame()
		if got := reactive.Peek(mode); got != want {
			t.Fatalf("tapping %s set %q", want, string(got))
		}
	}
}

func TestThemeSwitchPointerKeyboardAndDisabled(t *testing.T) {
	t.Parallel()
	dark, disabled := ggui.State(false), ggui.State(false)
	var changes []bool
	s := ui.ThemeSwitch(dark).Name("Appearance").BindDisabled(disabled).
		OnChange(func(v bool) { changes = append(changes, v) })
	p := ggui.NewProbe(s, ggui.Sz(64, 36))
	defer p.Close()
	p.Tap("Appearance")
	if !reactive.Peek(dark) || s.Describe().Checked != ggui.Tri(true) {
		t.Fatal("tap did not enable dark mode or update accessibility")
	}
	p.Type(ggui.Mods{}, ggui.KeySpace)
	if reactive.Peek(dark) || len(changes) != 2 || !changes[0] || changes[1] {
		t.Fatalf("keyboard toggle: dark=%v changes=%v", reactive.Peek(dark), changes)
	}
	reactive.Set(disabled, true)
	p.Frame()
	p.Click(ggui.Pt(32, 18))
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if reactive.Peek(dark) || len(changes) != 2 || !s.Describe().Disabled {
		t.Fatal("disabled theme switch accepted input")
	}
}

func TestThemeSwitchRebuildAndReducedMotion(t *testing.T) {
	t.Parallel()
	for _, reduced := range []bool{false, true} {
		t.Run(map[bool]string{false: "animated", true: "reduced"}[reduced], func(t *testing.T) {
			dark := ggui.State(false)
			p := ggui.ProbeBuilder(func() ggui.Widget {
				reactive.Get(dark)
				return ggui.Provide(ggui.ReducedMotionKey, reduced, ui.ThemeSwitch(dark))
			}, ggui.Sz(64, 36))
			defer p.Close()
			p.Tap("Dark mode")
			p.Advance(80 * time.Millisecond)
			p.Type(ggui.Mods{}, ggui.KeyEnter)
			p.Advance(time.Second)
			if reactive.Peek(dark) {
				t.Fatal("rebuilt switch lost keyboard focus during transition")
			}
			reactive.Set(dark, true)
			p.Frame()
			p.Tap("Dark mode")
			if reactive.Peek(dark) {
				t.Fatal("switch did not follow an external mode change")
			}
		})
	}
}

func TestThemeSwitchFluentSettersReturnThemeSwitchWidget(t *testing.T) {
	t.Parallel()
	dark := ggui.State(false)
	inv := ggui.State(false)
	dis := ggui.State(false)
	name := ggui.State("Night mode")

	// Compile-time static type check: every fluent setter returns *ui.ThemeSwitchWidget.
	var ts *ui.ThemeSwitchWidget = ui.ThemeSwitch(dark).
		Invalid(false).
		BindInvalid(inv).
		Disabled(false).
		BindDisabled(dis).
		Name("Dark").
		BindName(name).
		Key("theme-switch-key").
		OnChange(func(bool) {})

	p := ggui.NewProbe(ts, ggui.Sz(64, 36))
	defer p.AssertCleanClose(t)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleSwitch, "Night mode"); !ok {
		t.Fatalf("ThemeSwitch bound name missing:\n%s", p.Semantics())
	}
	p.Tap("Night mode")
	if !reactive.Peek(dark) {
		t.Fatal("tapping ThemeSwitch did not toggle dark mode")
	}
}
