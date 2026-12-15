package ui

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func assertButtonBindPanics(t *testing.T, label string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", label)
		}
	}()
	fn()
}

func TestPhase3ButtonBindVariantNilPanics(t *testing.T) {
	t.Parallel()
	var nilVariantSrc *ggui.StateValue[*ButtonVariant]
	assertButtonBindPanics(t, "Button.BindVariant(nil)", func() {
		Button("Save", nil).BindVariant(nil)
	})
	assertButtonBindPanics(t, "Button.BindVariant(typedNil)", func() {
		Button("Save", nil).BindVariant(nilVariantSrc)
	})
}

func TestPhase3ButtonBindVariantReactive(t *testing.T) {
	t.Parallel()

	variantSig := ggui.State(ButtonPrimary)
	taps := 0
	btn := Button("Action", func(ggui.UI) { taps++ }).BindVariant(variantSig)
	root := widget.Column(btn).Align(widget.AlignStart)

	p := ggui.NewProbe(root, ggui.Sz(240, 100))
	defer p.Close()

	th := theme.Default()

	checkVariant := func(want *ButtonVariant) {
		t.Helper()
		p.Frame()
		wantStyle := want.Style(th)
		if btn.variant != want {
			t.Fatalf("btn.variant = %v, want %v", btn.variant, want)
		}
		if btn.style != wantStyle {
			t.Fatalf("btn.style for %v = %+v, want %+v", want, btn.style, wantStyle)
		}
	}

	// Primary
	checkVariant(ButtonPrimary)

	// Switch to Outline without rebuilding button
	reactive.Set(variantSig, ButtonOutline)
	checkVariant(ButtonOutline)

	// Switch to Destructive
	reactive.Set(variantSig, ButtonDestructive)
	checkVariant(ButtonDestructive)

	// Switch to Ghost
	reactive.Set(variantSig, ButtonGhost)
	checkVariant(ButtonGhost)

	// Switch to Secondary and Link
	reactive.Set(variantSig, ButtonSecondary)
	checkVariant(ButtonSecondary)
	reactive.Set(variantSig, ButtonLink)
	checkVariant(ButtonLink)

	// Nil value from signal falls back safely to ButtonPrimary without panicking.
	reactive.Set(variantSig, nil)
	checkVariant(ButtonPrimary)

	// Button remained the exact same instance and is still interactive.
	if !btn.Act(ggui.SemanticsAction{Kind: ggui.ActionPress}) || taps != 1 {
		t.Fatalf("button press after variant switches failed: taps=%d", taps)
	}
}

func TestPhase3ButtonBindVariantStaticOverride(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		apply func(*ButtonWidget) *ButtonWidget
		want  *ButtonVariant
	}{
		{"Primary", func(b *ButtonWidget) *ButtonWidget { return b.Primary() }, ButtonPrimary},
		{"Secondary", func(b *ButtonWidget) *ButtonWidget { return b.Secondary() }, ButtonSecondary},
		{"Outline", func(b *ButtonWidget) *ButtonWidget { return b.Outline() }, ButtonOutline},
		{"Ghost", func(b *ButtonWidget) *ButtonWidget { return b.Ghost() }, ButtonGhost},
		{"Destructive", func(b *ButtonWidget) *ButtonWidget { return b.Destructive() }, ButtonDestructive},
		{"Link", func(b *ButtonWidget) *ButtonWidget { return b.Link() }, ButtonLink},
		{"Variant", func(b *ButtonWidget) *ButtonWidget { return b.Variant(ButtonOutline) }, ButtonOutline},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sig := ggui.State(ButtonPrimary)
			btn := Button("Btn", nil).BindVariant(sig)
			p := ggui.NewProbe(widget.Column(btn), ggui.Sz(200, 80))
			defer p.Close()
			p.Frame()

			tc.apply(btn)
			p.Frame()
			if btn.variant != tc.want {
				t.Fatalf("after static %s: variant = %v, want %v", tc.name, btn.variant, tc.want)
			}

			// Mutating the old signal must no longer affect the button.
			other := ButtonDestructive
			if tc.want == ButtonDestructive {
				other = ButtonGhost
			}
			reactive.Set(sig, other)
			p.Frame()
			if btn.variant != tc.want {
				t.Fatalf("detached signal mutated variant to %v, want %v", btn.variant, tc.want)
			}
		})
	}
}
