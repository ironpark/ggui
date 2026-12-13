package placement

import (
	"testing"

	"github.com/ironpark/ggui/layout"
)

var testScreens = []Display{{ID: "laptop", Area: layout.Rct(layout.Pt(0, 25), layout.Sz(1440, 875))}}

func on(pos layout.Point) Record {
	return Record{Position: &pos, Width: 800, Height: 500, Screen: &Monitor{ID: "laptop"}}
}

func TestPlacedBringsAnUnreachablePositionIntoTheWorkArea(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		at   layout.Point
		want layout.Point
	}{
		{"past the right edge", layout.Pt(5000, 100), layout.Pt(640, 100)},
		{"below the bottom", layout.Pt(100, 5000), layout.Pt(100, 400)},
		{"title bar under the menu bar", layout.Pt(100, -200), layout.Pt(100, 25)},
		{"all but a sliver off the left", layout.Pt(-790, 100), layout.Pt(0, 100)},
	} {
		got := Restore(Request{}, Limits{}, on(c.at), testScreens, true)
		if got.Screen != "laptop" || got.Position == nil || *got.Position != c.want || got.Width != 800 || got.Height != 500 {
			t.Errorf("%s: reopened on %q at %v %dx%d; want laptop at %v 800x500", c.name, got.Screen, got.Position, got.Width, got.Height, c.want)
		}
	}
	// Partly off the edge but within reach, it stays where the user left it.
	if got := Restore(Request{}, Limits{}, on(layout.Pt(1000, 100)), testScreens, true); got.Position == nil || *got.Position != layout.Pt(1000, 100) {
		t.Errorf("a reachable window partly off the edge moved to %v", got.Position)
	}
}

func TestPlacedKeepsTheSizeWithinTheLimitsAndTheWorkArea(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name         string
		cfg          Limits
		w, h         float64
		wantW, wantH int
	}{
		{"larger than the work area", Limits{}, 3000, 2000, 1440, 875},
		{"beyond the maximum", Limits{MaxWidth: 1000, MaxHeight: 500}, 1200, 800, 1000, 500},
		{"below the minimum", Limits{MinWidth: 300, MinHeight: 200}, 100, 50, 300, 200},
		{"a minimum larger than the display", Limits{MinWidth: 2000}, 3000, 600, 2000, 600},
		{"a fraction", Limits{}, 640.6, 480.4, 641, 480},
	} {
		got := Restore(Request{}, c.cfg, Record{Width: c.w, Height: c.h, Screen: &Monitor{ID: "laptop"}}, testScreens, true)
		if got.Width != c.wantW || got.Height != c.wantH {
			t.Errorf("%s: %dx%d; want %dx%d", c.name, got.Width, got.Height, c.wantW, c.wantH)
		}
	}
}
