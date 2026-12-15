package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
)

func TestSliderKeyboardRangeAndLargeSteps(t *testing.T) {
	t.Parallel()
	value := ggui.State(50.0)
	slider := ui.Slider(value, 0, 100).Step(1)
	p := ggui.NewProbe(slider, ggui.Sz(200, 32))
	defer p.Close()
	p.Key("tab")
	for _, step := range []struct {
		key  string
		want float64
	}{{"home", 0}, {"end", 100}, {"shift+left", 90}, {"pagedown", 80}, {"pageup", 90}} {
		p.Key(step.key)
		if reactive.Get(value) != step.want {
			t.Fatalf("%s: got %v want %v", step.key, reactive.Get(value), step.want)
		}
	}
}
