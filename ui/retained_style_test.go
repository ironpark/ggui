package ui

import (
	"reflect"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestRetainedTextFollowsTheme(t *testing.T) {
	t.Parallel()
	light := theme.Default()
	light.Label.Tracking = .35
	light.Label.Italic = ggui.ItalicOn
	dark := theme.Dark()
	room := ggui.Loose(ggui.Sz(135, 400))
	// Exercise both direct measurement and text measured inside a retained column.
	for name, build := range map[string]func() (ggui.Widget, *widget.TextWidget){
		"field": func() (ggui.Widget, *widget.TextWidget) {
			f := FieldTitle("Settings and preferences")
			return f, f.text
		},
		"alert": func() (ggui.Widget, *widget.TextWidget) {
			a := Alert("Settings and preferences", "")
			return a, a.title
		},
	} {
		t.Run(name, func(t *testing.T) {
			kept, label := build()
			for _, th := range []*theme.Theme{light, dark, light, dark} {
				env := th.Apply(ggui.Env{})
				fresh, wantLabel := build()
				got := ggui.MeasureWidget(kept, room, env)
				want := ggui.MeasureWidget(fresh, room, env)
				if got != want || !reflect.DeepEqual(label.InspectFields(), wantLabel.InspectFields()) {
					t.Fatalf("retained text %v %v, fresh %v %v", got, label.InspectFields(), want, wantLabel.InspectFields())
				}
			}
		})
	}
}

func TestRetainedMenuLabelFollowsSurface(t *testing.T) {
	t.Parallel()
	light := theme.Default()
	inverted := theme.Config{MenuColor: theme.MenuColorInverted}.Light()
	room := ggui.Loose(ggui.Sz(500, 200))
	label := newMenuLabel("Settings and preferences", chromeMenu)
	label.menu = newMenu()
	for _, th := range []*theme.Theme{light, inverted, theme.Dark(), light} {
		env := theme.MenuEnv(th.Apply(ggui.Env{}))
		surface := th.Menu()
		for _, bar := range []bool{true, false} {
			label.menu.checkLeft = bar
			label.Layout(room, env)
			want := Caption("Settings and preferences").NoWrap().Weight(ggui.WeightMedium).Color(surface.MutedFg)
			if bar {
				want.Size(surface.Text.Size).LineHeight(surface.Text.LineHeight)
			}
			size := want.Layout(room, env)
			if label.size != size || !reflect.DeepEqual(label.text.InspectFields(), want.InspectFields()) {
				t.Fatalf("bar=%v retained label %v %v, want %v %v", bar, label.size, label.text.InspectFields(), size, want.InspectFields())
			}
		}
	}
}

func TestRetainedTextLayoutZeroAllocs(t *testing.T) {
	room := ggui.Loose(ggui.Sz(500, 300))
	for name, w := range map[string]ggui.Widget{
		"Alert":      Alert("Title", "Description"),
		"CardHeader": CardHeader("Title", "Description"),
		"Breadcrumb": Breadcrumb(Crumb("Settings", nil)),
		"Dialog":     Dialog("Title", widget.EmptyBox()).Description("Description").OverlaySpec().Build(func() {}),
		"FieldSet":   FieldSet(widget.EmptyBox()).Legend("Title").Description("Description"),
		"EmptyState": EmptyState("Title", "Description"),
		"Item":       Item("Title", "Description"),
		"ItemSmall":  Item("Title", "Description").Small(),
	} {
		t.Run(name, func(t *testing.T) {
			env := theme.Default().Apply(ggui.Env{})
			ggui.MeasureWidget(w, room, env)
			if n := testing.AllocsPerRun(100, func() { ggui.MeasureWidget(w, room, env) }); n != 0 {
				t.Fatalf("unchanged layout allocated %v times, want 0", n)
			}
		})
	}
}
