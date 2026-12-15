package ui

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
)

// ThemeMode shows Light, Dark and System as one segmented control bound to
// the mode, as shadcn/ui's mode toggle offers them. Like ThemeSwitch, it
// updates its binding; the application applies the chosen theme with
// theme.Provide:
//
//	mode := ggui.State(theme.ModeSystem)
//	active := ggui.Combine(mode, ggui.SystemDark(), func(m theme.Mode, sys bool) *theme.Theme {
//		if m.Dark(sys) {
//			return theme.Dark()
//		}
//		return theme.Default()
//	})
//	theme.Provide(active, ui.ThemeMode(mode))
//
// Its default accessible name is the Strings' ThemeModeName, "Theme", and
// its options read as their ThemeLight, ThemeDark and ThemeSystem. It is a
// ToggleGroup, so its options, format and icons can be changed as one's
// are.
func ThemeMode(mode ggui.Binding[theme.Mode]) *ToggleGroupWidget[theme.Mode] {
	g := ToggleGroup(mode).Options(theme.Modes())
	g.defaultName = func(s *Strings) string { return s.ThemeModeName }
	g.defaultFormat = func(s *Strings, m theme.Mode) string {
		switch m {
		case theme.ModeLight:
			return s.ThemeLight
		case theme.ModeDark:
			return s.ThemeDark
		}
		return s.ThemeSystem
	}
	return g
}

// ThemeSwitchWidget is a day/night switch bound to whether dark mode is enabled.
// Like Switch, it updates its binding; the application applies the chosen theme.
type ThemeSwitchWidget struct {
	widgetseal.Impl
	sw    *SwitchWidget
	words *Strings // the Strings of the last layout
}

// ThemeSwitch shows an animated sun and moon. True means dark mode.
// Its default accessible name is the Strings' DarkMode, "Dark mode"; no
// text label is drawn.
func ThemeSwitch(dark ggui.Binding[bool]) *ThemeSwitchWidget {
	return &ThemeSwitchWidget{sw: Switch(dark, "")}
}

func (s *ThemeSwitchWidget) name() string {
	return pick(s.sw.inter.SemanticName() != "", s.sw.inter.SemanticName(), s.words.orDefault().DarkMode)
}

// HitID implements ggui.Identified.
func (s *ThemeSwitchWidget) HitID() any { return s.sw.HitID() }

// Adopt implements ggui.Adopter.
func (s *ThemeSwitchWidget) Adopt(prev any) {
	if p, ok := prev.(*ThemeSwitchWidget); ok {
		s.sw.Adopt(p.sw)
		return
	}
	s.sw.Adopt(prev)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (s *ThemeSwitchWidget) Semantics() (ggui.Role, string) { return s.sw.inter.Role, s.name() }

// Describe implements ggui.Describer: the switch's, with the fallback name.
func (s *ThemeSwitchWidget) Describe() ggui.SemanticsNode {
	n := s.sw.Describe()
	n.Name = s.name()
	return n
}

// HandlePointer implements ggui.PointerHandler.
func (s *ThemeSwitchWidget) HandlePointer(ev ggui.PointerEvent) bool {
	return s.sw.HandlePointer(ev)
}

// HandleKey implements ggui.KeyHandler.
func (s *ThemeSwitchWidget) HandleKey(ev ggui.KeyEvent) {
	s.sw.HandleKey(ev)
}

// ConsumesKey implements ggui.KeyConsumer.
func (s *ThemeSwitchWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	return s.sw.ConsumesKey(ev)
}

// SetName sets the accessible name, implementing ui.Named for Field.
func (s *ThemeSwitchWidget) SetName(name string) { s.sw.SetName(name) }

// HasName reports whether an explicit accessible name was set, implementing ui.Named.
func (s *ThemeSwitchWidget) HasName() bool { return s.sw.HasName() }

// Name sets the accessible name without adding a visible label.
func (s *ThemeSwitchWidget) Name(name string) *ThemeSwitchWidget { s.sw.SetName(name); return s }

// OnChange fires after the user changes the mode.
func (s *ThemeSwitchWidget) OnChange(fn func(bool)) *ThemeSwitchWidget {
	s.sw.OnChange(fn)
	return s
}

// Disabled prevents pointer and keyboard changes.
func (s *ThemeSwitchWidget) Disabled(v bool) *ThemeSwitchWidget {
	s.sw.Disabled(v)
	return s
}

// BindDisabled follows a disabled-state binding without rebuilding.
func (s *ThemeSwitchWidget) BindDisabled(r ggui.Readable[bool]) *ThemeSwitchWidget {
	s.sw.BindDisabled(r)
	return s
}

// Invalid marks the theme switch as having failed validation.
func (s *ThemeSwitchWidget) Invalid(v bool) *ThemeSwitchWidget {
	s.sw.Invalid(v)
	return s
}

// BindInvalid follows r for Invalid without rebuilding.
func (s *ThemeSwitchWidget) BindInvalid(r ggui.Readable[bool]) *ThemeSwitchWidget {
	s.sw.BindInvalid(r)
	return s
}

// Layout implements ggui.Widget.
func (s *ThemeSwitchWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s.words = stringsOf(env)
	size := s.sw.layout(c, env, ggui.Sz(64, 36))
	s.sw.motion = env.Motion(themeOrDefault(s.sw.theme).MotionSlow)
	return size
}

var themeSwitchSlot = ggui.NewSlot[*ggui.Motion]("themeSwitch")

// Paint implements ggui.Widget.
func (s *ThemeSwitchWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	box := s.sw.paint(dst, r, s)
	k := controlkit.Ease(dst, themeOrDefault(s.sw.theme), s.sw.inter.Anchor(box), themeSwitchSlot, pick(reactive.Peek(s.sw.on), 1.0, 0.0), s.sw.motion)
	// The celestial body is the thumb itself, with a softly shaded rim.
	track := mix(color.NRGBA{R: 103, G: 187, B: 232, A: 255}, color.NRGBA{R: 33, G: 24, B: 79, A: 255}, k)
	body := mix(color.NRGBA{R: 255, G: 220, B: 111, A: 255}, color.NRGBA{R: 255, G: 251, B: 252, A: 255}, k)
	rim := mix(color.NRGBA{R: 247, G: 182, B: 76, A: 255}, color.NRGBA{R: 239, G: 218, B: 237, A: 255}, k)
	if s.sw.inter.IsInert() {
		track = mix(track, themeOrDefault(s.sw.theme).Muted, .65)
		body = mix(body, track, .4)
		rim = mix(rim, track, .4)
	}
	// A soft feather lifts the pill without a hard outline.
	dst.Shadow(box, 18, ggui.ShadowStyle{Offset: ggui.Pt(0, 2), Blur: 3,
		Color: fade(color.Black, pick(s.sw.inter.IsInert(), .03, .07))})
	dst.FillRoundRect(box, 18, track)
	at := func(x, y float64) ggui.Point { return box.Origin.Add(ggui.Pt(x, y)) }
	// At night the moon rests on the left, revealing the stars to its right.
	stars := fade(color.White, k*pick(s.sw.inter.IsInert(), .3, .9))
	for _, star := range []struct{ x, y, radius float64 }{
		{37, 8, .6}, {35, 18, .4}, {48, 25, .6}, {53, 17, .35}, {59, 20, .5},
	} {
		dst.FillCircle(at(star.x, star.y+2*(1-k)), star.radius, stars)
	}
	cloud := fade(color.White, (1-k)*pick(s.sw.inter.IsInert(), .3, .8))
	for _, c := range []struct{ x, y, radius float64 }{{8, 23, 3}, {13, 21, 4.5}, {18, 24, 3.5}} {
		dst.FillCircle(at(c.x, c.y+3*k), c.radius, cloud)
	}
	center := at(46-28*k, 18)
	// A restrained halo and warm rim soften the large, full-disc thumb.
	dst.FillCircle(center, 16, fade(body, pick(s.sw.inter.IsInert(), .04, .1)))
	dst.FillCircle(center.Add(ggui.Pt(0, 1)), 14, fade(color.Black, .08))
	dst.FillCircle(center, 14, rim)
	dst.FillCircle(center.Add(ggui.Pt(1, -1)), 13, body)
	crater := fade(mix(body, color.NRGBA{R: 223, G: 211, B: 222, A: 255}, .4), k*pick(s.sw.inter.IsInert(), .3, .65))
	for _, c := range []struct{ x, y, radius float64 }{{-3, 4, 2}, {5, 2, 3.2}, {1, -4, 1.2}, {5, -10, 2.5}} {
		dst.FillCircle(center.Add(ggui.Pt(c.x, c.y)), c.radius, crater)
	}
	if s.sw.inter.Hovered && !s.sw.inter.IsInert() {
		dst.StrokeRoundRect(box, 18, 1, fade(body, .25))
	}
	s.sw.inter.FocusRing(dst, box, 18, themeOrDefault(s.sw.theme).Ring)
}
