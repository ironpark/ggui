package icons_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/icons/lucideset"
	"github.com/ironpark/ggui/ui/theme"
)

func BenchmarkIconsResolve(b *testing.B) {
	env := theme.Default().Apply(ggui.Env{})
	fb := lucideset.Set()
	b.ReportAllocs()
	for b.Loop() {
		if svg := icons.Resolve(env, fb, icons.Check); svg == nil {
			b.Fatal("nil icon")
		}
	}
}

func BenchmarkLucideSetResolveDirect(b *testing.B) {
	set := lucideset.Set()
	_ = set.Resolve(icons.Check)
	b.ReportAllocs()
	for b.Loop() {
		if svg := set.Resolve(icons.Check); svg == nil {
			b.Fatal("nil icon")
		}
	}
}

func BenchmarkIconsWidgetLayout(b *testing.B) {
	env := theme.Default().Apply(ggui.Env{})
	w := icons.Placeholder(icons.Check).Fallback(lucideset.Set())
	cs := ggui.Loose(ggui.Sz(32, 32))
	b.ReportAllocs()
	for b.Loop() {
		w.Layout(cs, env)
	}
}
