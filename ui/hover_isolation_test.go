package ui

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestSliderFreezesAncestorHoverUntilReleaseOrCancel(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		ancestor, other := false, false
		exits, moves := 0, 0
		s := Slider(ggui.State(50.), 0, 100)
		held := widget.Pointer(s).OnHover(func(on bool) {
			ancestor = on
			if !on {
				exits++
			}
		})
		target := widget.Pointer(widget.EmptyBox().Size(224, 60)).Cursor(ggui.CursorShapeText).
			OnMove(func(ggui.PointerEvent) { moves++ }).OnHover(func(on bool) { other = on })
		p := ggui.NewProbe(widget.Column(held, target), ggui.Sz(224, 100))
		defer p.Close()
		from, to := ggui.Pt(90, 18), ggui.Pt(90, 64)
		p.Press(from)
		if !ancestor || !s.inter.Hovered || !s.inter.Pressed {
			t.Fatal("initial hover path missing")
		}
		p.Move(to)
		p.Move(to)
		if !ancestor || !s.inter.Hovered || other || moves+exits != 0 || p.Cursor() != ggui.CursorShapeDefault {
			t.Fatalf("capture lost hover: ancestor=%v slider=%v other=%v moves=%d exits=%d cursor=%v", ancestor, s.inter.Hovered, other, moves, exits, p.Cursor())
		}
		if cancel {
			s.Disabled(true)
			p.Move(to)
		} else {
			p.Release(to)
		}
		if ancestor || s.inter.Pressed || s.inter.Hovered || !other || moves != 1 || exits != 1 || p.Cursor() != ggui.CursorShapeText {
			t.Fatalf("cancel=%t: ancestor=%v slider=%v other=%v moves=%d exits=%d cursor=%v", cancel, ancestor, s.inter.Hovered, other, moves, exits, p.Cursor())
		}
	}
}

func TestSubmenuSliderKeepsBranchAndRestoresMenubarHover(t *testing.T) {
	sound := Menu("Sound", Submenu("Output", MenuSlider("Volume", ggui.State(50.), 0, 100)), MenuItem("Settings", nil))
	view := Menu("View", MenuItem("Zoom", nil))
	bar := Menubar(sound, view)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(bar)), ggui.Sz(600, 300))
	defer p.Close()
	audio, _ := p.FindRole(ggui.RoleMenu, "Sound")
	p.Click(audio.Center())
	p.Key("down", "right")
	row, ok := p.FindRole(ggui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("missing submenu")
	}
	trigger, _ := p.FindRole(ggui.RoleMenu, "View")
	to := trigger.Center()
	at := ggui.Pt(row.Rect.Center().X, row.Rect.Origin.Y+row.Rect.Size.H-14)
	p.Press(at)
	cursor := p.Cursor()
	if !sound.sliding() {
		t.Fatal("missing slider capture")
	}
	p.Move(ggui.Pt(570, 270))
	if p.Cursor() != cursor {
		t.Fatal("left captured cursor")
	}
	p.Move(to)
	p.Advance(2 * menuSubDelay)
	if bar.active != 0 || !bar.popup.IsOpen() || sound.showing() == nil || !sound.sliding() || view.button.inter.Hovered {
		t.Fatal("hover reached another trigger while dragging")
	}
	p.Release(to)
	if !view.button.inter.Hovered || sound.sliding() || bar.active != 0 {
		t.Fatal("release should restore trigger hover without switching menus")
	}
	p.Move(to.Add(ggui.Pt(1, 0)))
	if bar.active != 1 {
		t.Fatal("next real movement should switch menus")
	}
}

func TestMenuSliderDiscardsPendingSubmenuSwitch(t *testing.T) {
	m := Menu("Sound", MenuSlider("Volume", ggui.State(50.), 0, 100), Submenu("Output", MenuItem("Device", nil)))
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(m)), ggui.Sz(400, 300))
	defer p.Close()
	m.Popup().Show()
	row, _ := p.FindRole(ggui.RoleSlider, "Volume")
	at := ggui.Pt(row.Rect.Center().X, row.Rect.Origin.Y+row.Rect.Size.H-14)
	p.Press(at)
	if !m.sliding() {
		t.Fatal("missing capture")
	}
	m.hover, m.hoverAt = 1, time.Time{}
	p.Advance(2 * menuSubDelay)
	if m.hover != -1 {
		t.Fatal("pending timer left armed during drag")
	}
	p.Release(at)
	p.Advance(2 * menuSubDelay)
	if m.showing() != nil {
		t.Fatal("stale switch fired on release")
	}
}

func TestIdleUnmountEndsHoverIsolation(t *testing.T) {
	show := ggui.State(true)
	s := Slider(ggui.State(0.), 0, 100)
	hovered := false
	target := widget.Pointer(widget.EmptyBox()).OnHover(func(v bool) { hovered = v })
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Provide(ggui.ReducedMotionKey, true, ggui.If(show, func() ggui.Widget { return s }).Else(func() ggui.Widget { return target }))
	}, ggui.Sz(224, 40))
	defer p.Close()
	p.Step(0)
	p.Press(ggui.Pt(60, 18))
	p.Step(0)
	if !s.inter.Pressed || hovered {
		t.Fatal("slider did not capture")
	}
	p.Window().Post(func() { ggui.RunAction(ggui.SetTo(show, false)) })
	fr := p.Step(0)
	if fr.Next {
		p.Step(0)
	}
	if s.inter.Pressed || !hovered {
		t.Fatalf("idle cancellation: next=%t pressed=%t hovered=%t", fr.Next, s.inter.Pressed, hovered)
	}
}
