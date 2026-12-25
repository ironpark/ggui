package property

import (
	"image/color"
	"math"
	"testing"
)

func BenchmarkEqualFloat64(b *testing.B) {
	a, c := 12.5, 12.5
	b.ReportAllocs()
	for b.Loop() {
		if !Equal(a, c) {
			b.Fatal("expected equal")
		}
	}
}

func BenchmarkEqualFloat64NaN(b *testing.B) {
	a, c := math.NaN(), math.NaN()
	b.ReportAllocs()
	for b.Loop() {
		if !Equal(a, c) {
			b.Fatal("expected equal")
		}
	}
}

func BenchmarkEqualInt(b *testing.B) {
	a, c := 42, 42
	b.ReportAllocs()
	for b.Loop() {
		if !Equal(a, c) {
			b.Fatal("expected equal")
		}
	}
}

func BenchmarkEqualString(b *testing.B) {
	a, c := "hello world", "hello world"
	b.ReportAllocs()
	for b.Loop() {
		if !Equal(a, c) {
			b.Fatal("expected equal")
		}
	}
}

func BenchmarkEqualBool(b *testing.B) {
	a, c := true, true
	b.ReportAllocs()
	for b.Loop() {
		if !Equal(a, c) {
			b.Fatal("expected equal")
		}
	}
}

func BenchmarkEqualPlainStruct(b *testing.B) {
	type insets struct{ Top, Right, Bottom, Left float64 }
	a, c := insets{1, 2, 3, 4}, insets{1, 2, 3, 4}
	b.ReportAllocs()
	for b.Loop() {
		if !Equal(a, c) {
			b.Fatal("expected equal")
		}
	}
}

func BenchmarkEqualColor(b *testing.B) {
	var a, c color.Color = color.RGBA{255, 128, 64, 255}, color.RGBA{255, 128, 64, 255}
	b.ReportAllocs()
	for b.Loop() {
		if !Equal(a, c) {
			b.Fatal("expected equal")
		}
	}
}
