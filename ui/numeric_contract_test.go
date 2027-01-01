package ui

import (
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestControlKitNumericContracts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		v              float64
		finite         bool
		signed, nonneg float64
	}{
		{-1, true, -1, 0}, {0, true, 0, 0}, {3, true, 3, 3},
		{math.NaN(), false, 0, 0}, {math.Inf(1), false, 0, 0},
		{math.Inf(-1), false, 0, 0}, {1e300, true, 1e300, 1e300},
	} {
		finite := controlkit.Finite(tc.v)
		signed, nonneg := controlkit.FiniteOrZero(tc.v), controlkit.NonNegFinite(tc.v)
		if finite != tc.finite || signed != tc.signed || nonneg != tc.nonneg {
			t.Errorf("controlkit input %v gave (%v, %v, %v), want (%v, %v, %v)",
				tc.v, finite, signed, nonneg, tc.finite, tc.signed, tc.nonneg)
		}
	}
}

func TestStyleNumericContracts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		v, want float64
	}{
		{-1, 0}, {0, 0}, {3, 3}, {math.NaN(), 0},
		{math.Inf(1), 0}, {math.Inf(-1), 0}, {1e300, 1e300},
	} {
		// Keep one side set so the theme's default padding does not apply.
		pad := ggui.Insets(tc.v, tc.v, tc.v, 4)
		want := ggui.Insets(tc.want, tc.want, tc.want, 4)
		th := theme.Default().Set(TooltipStyleKey, TooltipStyle{Pad: pad})
		if got := tooltipLookOf(th, ggui.Env{}).Pad; got != want {
			t.Errorf("tooltip padding %v = %+v, want %+v", tc.v, got, want)
		}
		s := MenuStyle{RowPad: pad, SubmenuGap: tc.v, Edge: tc.v, SpareHeight: tc.v}
		look := s.look(th, ggui.Env{})
		if look.pad != want || look.SubmenuGap != tc.want {
			t.Errorf("menu %v gave padding %+v and gap %v, want %+v and %v", tc.v, look.pad, look.SubmenuGap, want, tc.want)
		}
		p := widget.Popup(widget.EmptyBox(), widget.EmptyBox())
		var room menuRoom
		s.place(p, &room)
		if set := tc.want > 0; room.edge != set || room.spare != set {
			t.Errorf("menu %v set room %+v, want both %v", tc.v, room, set)
		}
		MenuStyle{}.place(p, &room)
		if room != (menuRoom{}) {
			t.Errorf("menu %v left room overrides %+v after reset", tc.v, room)
		}
	}
}

func TestSliderNumericContracts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		v, step, snapped, incremented float64
	}{
		{-1, 0, 4.5, 5.5},
		{0, 0, 4.5, 5.5},
		{2, 2, 4, 6},
		{math.NaN(), 0, 4.5, 5.5},
		{math.Inf(1), 0, 4.5, 5.5},
		{math.Inf(-1), 0, 4.5, 5.5},
		{1e300, 1e300, 0, 100},
	} {
		value := ggui.State(1.0)
		s := Slider(value, 0, 100).Step(tc.v)
		s.Act(ggui.SemanticsAction{Kind: ggui.ActionSetValue, Num: 4.5})
		if got := reactive.Peek(value); s.step != tc.step || got != tc.snapped {
			t.Errorf("Step(%v) stored %v and snapped to %v, want %v and %v", tc.v, s.step, got, tc.step, tc.snapped)
		}
		s.Act(ggui.SemanticsAction{Kind: ggui.ActionIncrement})
		if got := reactive.Peek(value); got != tc.incremented {
			t.Errorf("Step(%v) incremented to %v, want %v", tc.v, got, tc.incremented)
		}

		if tc.step > 0 {
			if got := s.LargeStep(tc.v).largeStep; got != tc.v {
				t.Errorf("LargeStep(%v) stored %v", tc.v, got)
			}
			continue
		}
		func() {
			defer func() {
				if got := recover(); got != "ui: Slider large step must be finite and positive" || s.largeStep != 10 {
					t.Errorf("LargeStep(%v) panic=%v, stored %v, want validation panic and unchanged default", tc.v, got, s.largeStep)
				}
			}()
			s.LargeStep(tc.v)
		}()
	}
}
