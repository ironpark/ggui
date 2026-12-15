package main

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

const (
	lockStyle = iota
	lockBase
	lockAccent
	lockChart
	lockHeading
	lockFont
	lockIcons
	lockRadius
	lockMenu
	lockCount
)

// A tile remains a real Select: the custom face changes its presentation only.
// The lock is a sibling action, not an interactive child of the select node.
func choice[T comparable](m *model, slot int, label string, value ggui.Binding[T], options []T, format func(T) string) ggui.Widget {
	face := widget.Row(
		widget.Expanded(widget.Column(
			widget.Text(label).Size(12).Color(theme.MutedFg).NoWrap(),
			widget.TextOf(ggui.Map(value, format)).Size(14).Weight(ggui.WeightMedium).NoWrap(),
		).Gap(2).Stretch()),
		widget.EmptyBox().Width(22), tileMark(m, slot),
	).Gap(4).Align(widget.AlignCenter)
	selectWidget := ui.Select(value).Options(options).Format(format).Name(label).
		AlignItemWithTrigger(false).TriggerContent(face).Key("setting-" + label)
	styled := theme.Override(func(t *theme.Tokens) {
		t.FieldPad = ggui.Insets(8, 10)
		t.Radius = ggui.Px(10)
	}, selectWidget)
	lock := ui.ButtonWith(lockMark(m, slot), func(u ggui.UI) {
		v := u.Peek(m.locked)
		v[slot] = !v[slot]
		u.Set(m.locked, v)
	}).BindName(ggui.Map(m.locked, func(v [lockCount]bool) string {
		if v[slot] {
			return "Unlock " + label
		}
		return "Lock " + label
	})).Key("lock-" + label).Ghost().Pad(4).Radius(5)
	tooltip := ui.TooltipText(lock, func() string {
		var locked bool
		ggui.RunAction(func(u ggui.UI) { locked = u.Peek(m.locked)[slot] })
		if locked {
			return "Unlock " + label + " for shuffle"
		}
		return "Keep " + label + " when shuffling"
	})
	var hoverInk color.Color
	hovered := ggui.State(false)
	focused := ggui.State(false)
	tile := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		hoverInk = theme.Fade(theme.Of(env).Fg, .045)
		size := styled.Layout(c, env)
		tooltip.Layout(ggui.Tight(ggui.Sz(24, 24)), env)
		return size
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		ggui.RunAction(func(u ggui.UI) {
			dst.Paint(styled, r)
			h := u.Peek(hovered)
			f := u.Peek(focused)
			if h {
				dst.FillRoundRect(r, 10, hoverInk)
			}
			if h || f || u.Peek(m.locked)[slot] {
				dst.Paint(tooltip, ggui.Rct(ggui.Pt(r.Origin.X+r.Size.W-52, r.Origin.Y+(r.Size.H-24)/2), ggui.Sz(24, 24)))
			}
		})
	})
	return widget.Within(tile).OnHover(func(v bool) { ggui.RunAction(ggui.SetTo(hovered, v)) }).OnFocus(func(v bool) { ggui.RunAction(ggui.SetTo(focused, v)) })
}

func tileMark(m *model, slot int) ggui.Widget {
	if slot == lockFont || slot == lockHeading {
		return widget.Text("Aa").Size(16).NoWrap()
	}
	var ink color.Color
	return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		ink = theme.Of(env).Fg
		var s customization
		var dark bool
		ggui.RunAction(func(u ggui.UI) { s = u.Peek(m.settings); dark = s.dark(u.Peek(ggui.SystemDark())) })
		switch slot {
		case lockBase:
			ink = (theme.Preset{Base: s.Theme.Preset.Base}).For(dark).MutedFg
		case lockAccent:
			ink = s.Theme.For(dark).Primary
			if s.Theme.Preset.Accent == theme.AccentBase {
				ink = (theme.Preset{}).For(dark).MutedFg
			}
		case lockChart:
			ink = s.Theme.For(dark).Chart[1]
		}
		return c.Constrain(ggui.Sz(16, 16))
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		x, y := r.Origin.X, r.Origin.Y
		dst = dst.Clip(r)
		switch slot {
		case lockBase, lockAccent, lockChart:
			dst.FillCircle(r.Center(), 7, ink)
		case lockStyle:
			dst.StrokeRoundRect(tileRect(x+2, y+3, 12, 10), 3, 1.4, ink)
		case lockRadius:
			dst.StrokeRoundRect(tileRect(x+2, y+2, 22, 22), 9, 1.4, ink)
		case lockIcons:
			dst.StrokeRoundRect(tileRect(x+1, y+1, 14, 14), 7, 1.2, ink)
			dst.StrokeRoundRect(tileRect(x+4, y+4, 8, 8), 4, 1.2, ink)
		default:
			for i := range 3 {
				dst.StrokeLine(ggui.Pt(x+2, y+3+float64(i)*5), ggui.Pt(x+14-float64(i)*3, y+3+float64(i)*5), 1.4, ink)
			}
		}
	})
}

func lockMark(m *model, slot int) ggui.Widget {
	var ink color.Color
	return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		ink = theme.Of(env).MutedFg
		var locked bool
		ggui.RunAction(func(u ggui.UI) { locked = u.Peek(m.locked)[slot] })
		if locked {
			ink = theme.Of(env).Fg
		}
		return c.Constrain(ggui.Sz(16, 16))
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		ggui.RunAction(func(u ggui.UI) {
			x, y := r.Origin.X, r.Origin.Y
			dst.StrokeRoundRect(tileRect(x+3, y+7, 10, 8), 2, 1.3, ink)
			shackle := tileRect(x+5, y+1, 6, 10)
			if !u.Peek(m.locked)[slot] {
				shackle.Origin.X += 3
			}
			dst.Clip(tileRect(x, y, 16, 8)).StrokeRoundRect(shackle, 3, 1.3, ink)
			dst.StrokeLine(ggui.Pt(x+8, y+10), ggui.Pt(x+8, y+12), 1.3, ink)
		})
	})
}

func menuMark() ggui.Widget {
	var ink color.Color
	return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		ink = theme.Of(env).Fg
		return c.Constrain(ggui.Sz(16, 16))
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		for _, y := range []float64{5, 11} {
			dst.StrokeLine(r.Origin.Add(ggui.Pt(2, y)), r.Origin.Add(ggui.Pt(14, y)), 1.5, ink)
		}
	})
}

func tileRect(x, y, w, h float64) ggui.Rect { return ggui.Rct(ggui.Pt(x, y), ggui.Sz(w, h)) }
