package ui

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

func BenchmarkSelectScrollArrowStep2000(b *testing.B) {
	opts := make([]int, 2000)
	for i := range opts {
		opts[i] = i
	}
	val := ggui.State(1500)
	s := Select(val).Options(opts)
	env := theme.Default().Apply(ggui.Env{})
	s.Layout(ggui.Loose(ggui.Sz(240, 40)), env)
	s.viewport.Layout(ggui.Loose(ggui.Sz(240, 300)), theme.MenuEnv(env))
	down := selectScrollArrow[int]{view: s.viewport, up: false}
	up := selectScrollArrow[int]{view: s.viewport, up: true}
	limit := max(0, s.viewport.natural-300)
	b.ReportAllocs()
	for b.Loop() {
		_ = down.step(limit*0.5, limit, 300, 20)
		_ = up.step(limit*0.5, limit, 300, 20)
	}
}

func TestSelectIndexByValAndScrollStep(t *testing.T) {
	t.Parallel()
	val := ggui.State("b")
	s := Select(val).Options([]string{"a", "b", "c", "b", "d"})
	if got := s.indexOf("b"); got != 1 {
		t.Fatalf("indexOf(b) = %d, want first index 1", got)
	}
	if got := s.indexOf("z"); got != -1 {
		t.Fatalf("indexOf(z) = %d, want -1", got)
	}

	opts := make([]int, 100)
	for i := range opts {
		opts[i] = i
	}
	s2 := Select(ggui.State(50)).Options(opts)
	env := theme.Default().Apply(ggui.Env{})
	s2.Layout(ggui.Loose(ggui.Sz(240, 40)), env)
	s2.viewport.Layout(ggui.Loose(ggui.Sz(240, 200)), theme.MenuEnv(env))
	limit := max(0, s2.viewport.natural-200)
	down := selectScrollArrow[int]{view: s2.viewport, up: false}
	up := selectScrollArrow[int]{view: s2.viewport, up: true}
	next := down.step(0, limit, 200, 20)
	if next <= 0 || next > limit {
		t.Fatalf("down.step(0) = %v, want in (0, %v]", next, limit)
	}
	prev := up.step(next, limit, 200, 20)
	if prev >= next {
		t.Fatalf("up.step(%v) = %v, want < %v", next, prev, next)
	}
}
