package main

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/icons/facet"
	"github.com/ironpark/ggui/ui/icons/heroiconsset"
	"github.com/ironpark/ggui/ui/icons/lucideset"
	"github.com/ironpark/ggui/ui/icons/tablerset"
	"github.com/ironpark/ggui/widget"
)

func iconPreview() ggui.Widget {
	selected := ggui.State("Lucide")
	alternate := ggui.State(false)
	checked := ggui.State(true)
	// Overrides only Check: every other role still falls back to Lucide.
	plus, err := lucideset.Asset("plus")
	if err != nil {
		panic(err)
	}
	custom := icons.Map{icons.Check: plus}
	return widget.Column(
		ui.Select(selected).Options([]string{"Lucide", "Tabler", "Heroicons", "Facet"}).Name("Icon library"),
		// Keyed remounts the subtree when the library changes: the checkbox
		// inside is rebuilt on purpose, so it picks up the new check glyph.
		ggui.Remount(selected, func(_ ggui.Build, library string) ggui.Widget {
			var set icons.Set = lucideset.Set()
			switch library {
			case "Tabler":
				set = tablerset.Set()
			case "Heroicons":
				set = heroiconsset.Set()
			case "Facet":
				set = facet.Set(facet.Outline)
			}
			return ggui.Provide(icons.SetKey, set, widget.Column(
				widget.Row(ui.Icon(icons.Check), ui.Icon(icons.Close), ui.Icon(icons.Search),
					ui.Icon(icons.Download), ui.Icon(icons.File), ui.Icon(icons.Sun), ui.Icon(icons.Moon)).Gap(16),
				widget.Row(ui.Icon(icons.ChevronLeft), ui.Icon(icons.ChevronRight), ui.Icon(icons.ChevronUp),
					ui.Icon(icons.ChevronDown), ui.Icon(icons.Alert), ui.Icon(icons.Info), ui.Icon(icons.Plus),
					ui.Icon(icons.Minus), ui.Icon(icons.Grip), ui.Spinner()).Gap(12),
				ui.Checkbox(checked, "Selected library checkbox"),
			).Gap(14))
		}),
		ui.Switch(alternate, "Replace check with plus"),
		ggui.Remount(alternate, func(_ ggui.Build, replaced bool) ggui.Widget {
			var set icons.Set = lucideset.Set()
			if replaced {
				set = custom
			}
			return ggui.Provide(icons.SetKey, set, widget.Row(
				ui.Checkbox(checked, "Scoped icon override"), ui.Icon(icons.Close),
			).Gap(16))
		}),
		ui.Caption("The same placeholders follow the theme or a local icon set. Missing roles keep their defaults."),
	).Gap(14)
}
