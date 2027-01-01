package ggui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// A component built with no owner, as the widget of a span that a Derived
// makes, ends with the component it is laid out in.
func TestOwnerlessComponentEndsWithItsSurroundings(t *testing.T) {
	t.Parallel()
	shown, word := ggui.State(true), ggui.State("one")
	ended, made := 0, 0
	p := ggui.NewProbe(ggui.If(shown, func() ggui.Widget {
		spans := ggui.Map(word, func(s string) []widget.TextSpan {
			return []widget.TextSpan{widget.WidgetSpan(ggui.Component(func(b ggui.Build) ggui.Widget {
				made++
				b.OnCleanup(func() { ended++ })
				return widget.Text(s)
			}))}
		})
		return widget.RichText().BindSpans(spans)
	}), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	if made == 0 {
		t.Fatal("the component was not mounted")
	}
	p.Do(ggui.SetTo(shown, false))
	p.Frame()
	if ended != made {
		t.Errorf("%d of %d have ended with what was around them", ended, made)
	}
}
