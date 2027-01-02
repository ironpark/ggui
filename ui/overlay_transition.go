package ui

import (
	"image/color"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/transition"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// themeScrimColor is an EnvColor that resolves to the active theme's Scrim so
// OverlayHost paints and fades modal and sheet scrims directly without a
// full-window offscreen layer.
type themeScrimColor struct{}

func (themeScrimColor) RGBA() (uint32, uint32, uint32, uint32) {
	if s := theme.Default().Scrim; s != nil {
		return s.RGBA()
	}
	return 0, 0, 0, 0
}

func (themeScrimColor) Resolve(env ggui.Env) color.Color {
	return theme.Of(env).Scrim
}

// overlayMotion holds optional declarative enter/exit transitions configured
// on an immutable ui overlay description (Dialog, AlertDialog, Sheet, Drawer,
// Toast). Zero value disables transitions so existing overlays keep instant
// open and synchronous close.
type overlayMotion struct {
	in       ggui.Transition
	out      ggui.Transition
	scrimOut ggui.Transition
	hasIn    bool
	hasOut   bool
	inOut    bool
}

func (m overlayMotion) withIn(tr ggui.Transition) overlayMotion {
	m.in = tr
	m.hasIn = true
	m.inOut = false
	return m
}

func (m overlayMotion) withOut(tr ggui.Transition) overlayMotion {
	m.out = tr
	m.hasOut = true
	m.inOut = false
	return m
}

func (m overlayMotion) withInOut(tr ggui.Transition) overlayMotion {
	m.in = tr
	m.out = tr
	m.hasIn = true
	m.hasOut = true
	m.inOut = true
	return m
}

func (m overlayMotion) withScrimOut(tr ggui.Transition) overlayMotion {
	m.scrimOut = tr
	return m
}

func (m overlayMotion) active() bool {
	return (m.hasIn && !m.in.IsZero()) || (m.hasOut && !m.out.IsZero())
}

func (m overlayMotion) wrap(panel ggui.Widget) ggui.Widget {
	if !m.active() {
		return panel
	}
	t := widget.Transition(panel)
	if m.inOut {
		return t.InOut(m.in)
	}
	if m.hasIn {
		t.In(m.in)
	}
	if m.hasOut {
		t.Out(m.out)
	}
	return t
}

func dialogDefaultMotion() overlayMotion {
	return overlayMotion{
		in:       transition.Scale(0.95, 180*time.Millisecond),
		out:      transition.Scale(0.96, 140*time.Millisecond),
		scrimOut: transition.Fade(140 * time.Millisecond),
		hasIn:    true,
		hasOut:   true,
	}
}

func dockDefaultMotion(side sheetSide) overlayMotion {
	var fx, fy float64
	switch side {
	case sheetLeft:
		fx = -1
	case sheetRight:
		fx = 1
	case sheetTop:
		fy = -1
	default: // sheetBottom
		fy = 1
	}
	slide := transition.SlidePercent(fx, fy, 220*time.Millisecond)
	return overlayMotion{
		in:       slide,
		out:      slide,
		scrimOut: transition.Fade(180 * time.Millisecond),
		hasIn:    true,
		hasOut:   true,
		inOut:    true,
	}
}

func toastDefaultMotion(pos ToastPosition) overlayMotion {
	dy := 12.0
	if pos.top() {
		dy = -12.0
	}
	return overlayMotion{
		in:     transition.Fly(0, dy, 180*time.Millisecond),
		out:    transition.Fade(150 * time.Millisecond),
		hasIn:  true,
		hasOut: true,
	}
}
