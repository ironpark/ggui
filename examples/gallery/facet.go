package main

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/icons/facet"
	"github.com/ironpark/ggui/widget"
)

// facetPreview is ggui's own icon library with its Style in the reader's
// hands: every icon, and the controls that draw some, follow it.
func facetPreview() ggui.Widget {
	version := ggui.State("Duotone")
	stroke, corner, cut := ggui.State(1.75), ggui.State(3.0), ggui.State(5.0)
	twoColors, checked, name := ggui.State(true), ggui.State(true), ggui.State("")
	versions := map[string]facet.Style{"Outline": facet.Outline, "Fill": facet.Fill, "Duotone": facet.Duotone}
	style := ggui.Combine4(version, stroke, corner, cut, func(v string, stroke, corner, cut float64) facet.Style {
		return versions[v].Stroke(stroke).Corner(corner).Cut(cut)
	})
	blue := color.NRGBA{R: 96, G: 165, B: 250, A: 255}
	setting := func(label string, v *ggui.StateValue[float64], lo, hi, step float64) ggui.Widget {
		return widget.Row(
			widget.Box(widget.Text(label)).Width(56),
			widget.Expanded(ui.Slider(v, lo, hi).Step(step).Name(label)),
			widget.Box(widget.Textf("%.2f", v)).Width(40),
		).Gap(12)
	}
	return widget.Column(
		ui.ToggleGroup(version).Options([]string{"Outline", "Fill", "Duotone"}).Name("Version").Outline().Spacing(0),
		setting("Stroke", stroke, .5, 3, .25),
		setting("Corner", corner, 0, 6, .5),
		setting("Cut", cut, 0, 6, .5),
		ui.Switch(twoColors, "Second color in duotone"),
		ggui.Remount(ggui.Combine(style, twoColors, func(s facet.Style, two bool) styledIcons { return styledIcons{s, two} }),
			func(_ ggui.Build, k styledIcons) ggui.Widget {
				var tone color.Color
				if k.twoColors {
					tone = blue
				}
				var all []ggui.Widget
				for _, i := range facet.All() {
					all = append(all, ui.Tooltip(i.Icon().Size(24).Alt(i.Name()), i.Name()))
				}
				return ggui.Provide(icons.SetKey, facet.Set(k.style), ggui.Provide(icons.ToneKey, tone, widget.Column(
					widget.Wrap(all...).Gap(14),
					widget.Wrap(
						ui.Button("Upload", nil).Leading(facet.Upload.Icon()).Outline(),
						ui.Button("Delete", nil).Leading(facet.Trash.Icon()).Destructive(),
						ui.Checkbox(checked, "Controls use it too"),
						widget.Box(ui.Select(name).Options([]string{"Search", "Folder"}).Placeholder("Choose").Name("Icon")).Width(140),
						ui.Spinner(),
					).Gap(12),
				).Gap(20)))
			}),
		ui.Caption("Every version comes from one drawing, so weight, corners and cut are settings."),
	).Gap(14).Stretch()
}

type styledIcons struct {
	style     facet.Style
	twoColors bool
}
