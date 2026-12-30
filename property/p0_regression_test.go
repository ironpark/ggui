package property_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui/property"
)

func TestEqualColorsTypedNilVsUntypedNil(t *testing.T) {
	t.Parallel()
	var typedNil *color.RGBA
	var a color.Color = typedNil
	var b color.Color = nil
	if !property.Equal(a, b) {
		t.Fatal("Equal(typedNil color.Color, nil) = false, want true")
	}
	if !property.Equal(b, a) {
		t.Fatal("Equal(nil, typedNil color.Color) = false, want true")
	}
	if property.Equal[color.Color](color.RGBA{R: 1, A: 255}, b) {
		t.Fatal("Equal(non-nil color, nil) = true, want false")
	}
	if property.Equal[color.Color](color.RGBA{R: 1, A: 255}, a) {
		t.Fatal("Equal(non-nil color, typedNil) = true, want false")
	}
}
