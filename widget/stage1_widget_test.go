package widget

import (
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestFlowProvideComponentSeesProvidedEnvDuringSetup(t *testing.T) {
	t.Parallel()

	envKey := ggui.NewEnvKey[int]("stage1-flow-key")

	t.Run("Column", func(t *testing.T) {
		got := 0
		var childRect ggui.Rect
		col := Column(
			EmptyBox().Size(50, 20),
			ggui.Provide(envKey, 42, ggui.Component(func(b ggui.Build) ggui.Widget {
				b.Effect(func(r ggui.Read) ggui.Cleanup {
					got, _ = r.Env().Get(envKey)
					return nil
				})
				return Expanded(probe(10, 10, &childRect))
			})),
		)
		p := ggui.ProbeApp(func() ggui.Widget { return col }, ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()

		if got != 42 {
			t.Fatalf("Column Component setup saw key=%d, want 42", got)
		}
		if childRect.Size.H != 80 {
			t.Fatalf("Column Expanded child height=%v, want 80", childRect.Size.H)
		}
	})

	t.Run("Row", func(t *testing.T) {
		got := 0
		var childRect ggui.Rect
		row := Row(
			EmptyBox().Size(40, 20),
			ggui.Provide(envKey, 42, ggui.Component(func(b ggui.Build) ggui.Widget {
				b.Effect(func(r ggui.Read) ggui.Cleanup {
					got, _ = r.Env().Get(envKey)
					return nil
				})
				return Expanded(probe(10, 10, &childRect))
			})),
		)
		p := ggui.ProbeApp(func() ggui.Widget { return row }, ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()

		if got != 42 {
			t.Fatalf("Row Component setup saw key=%d, want 42", got)
		}
		if childRect.Size.W != 160 {
			t.Fatalf("Row Expanded child width=%v, want 160", childRect.Size.W)
		}
	})

	t.Run("Styled threads text env to Component setup", func(t *testing.T) {
		var gotSize float64
		row := Row(
			Styled(ggui.Component(func(b ggui.Build) ggui.Widget {
				b.Effect(func(r ggui.Read) ggui.Cleanup {
					gotSize = r.Env().Text().Size
					return nil
				})
				return Expanded(EmptyBox())
			})).Size(24),
		)
		p := ggui.ProbeApp(func() ggui.Widget { return row }, ggui.Sz(200, 40))
		defer p.Close()
		p.Frame()

		if gotSize != 24 {
			t.Fatalf("Styled Component setup saw text size=%v, want 24", gotSize)
		}
	})
}

func TestRowTransparentWrappersAroundExpandedDoNotPanic(t *testing.T) {
	t.Parallel()

	var rStyled, rClip, rShortcut, rFocus, rSem, rAutoFocus, rFade, rBlur, rBackdrop, rTransform ggui.Rect
	row := Row(
		Styled(Expanded(probe(1, 20, &rStyled))).Size(14),
		ClipRoundRect(Expanded(probe(1, 20, &rClip)), 8),
		Shortcut(Expanded(probe(1, 20, &rShortcut)), ggui.MustChord("alt+k"), func() {}),
		Focus(Expanded(probe(1, 20, &rFocus))),
		Semantics(Expanded(probe(1, 20, &rSem)), ggui.RoleGroup, "g"),
		AutoFocus(Expanded(probe(1, 20, &rAutoFocus))),
		FadeEdges(Expanded(probe(1, 20, &rFade)), 4),
		Blur(Expanded(probe(1, 20, &rBlur)), 2),
		BackdropBlur(Expanded(probe(1, 20, &rBackdrop)), 2),
		Transform(Expanded(probe(1, 20, &rTransform))),
	)

	p := ggui.ProbeApp(func() ggui.Widget { return row }, ggui.Sz(500, 40))
	defer p.Close()
	p.Frame()

	for name, rect := range map[string]ggui.Rect{
		"Styled":        rStyled,
		"ClipRoundRect": rClip,
		"Shortcut":      rShortcut,
		"Focus":         rFocus,
		"Semantics":     rSem,
		"AutoFocus":     rAutoFocus,
		"FadeEdges":     rFade,
		"Blur":          rBlur,
		"BackdropBlur":  rBackdrop,
		"Transform":     rTransform,
	} {
		if !closeTo(rect.Size.W, 50) {
			t.Errorf("%s(Expanded) width = %v, want 50", name, rect.Size.W)
		}
	}
}

func TestBoxTwoLayerHitBoundsMatchRenderedRect(t *testing.T) {
	t.Parallel()

	t.Run("Tap wrapping Box.MaxWidth under Column.Stretch", func(t *testing.T) {
		taps := 0
		root := Column(
			Tap(Box(EmptyBox().Height(40)).MaxWidth(100), func(ggui.UI) { taps++ }),
		).Stretch()

		p := ggui.ProbeApp(func() ggui.Widget { return root }, ggui.Sz(400, 200))
		defer p.Close()
		p.Frame()

		// Inside the 100px rendered box: must hit.
		p.Click(ggui.Pt(50, 20))
		if taps != 1 {
			t.Fatalf("taps after click inside boxRect = %d, want 1", taps)
		}
		// Inside the 400px stretched slot, outside the 100px rendered box: must NOT hit.
		p.Click(ggui.Pt(250, 20))
		if taps != 1 {
			t.Fatalf("taps after click outside boxRect = %d, want 1", taps)
		}
	})

	t.Run("Tap wrapping proxy around Box.Width under Column.Stretch", func(t *testing.T) {
		taps := 0
		root := Column(
			Tap(Opacity(Box(EmptyBox().Height(40)).Width(100), 0.8), func(ggui.UI) { taps++ }),
		).Stretch()

		p := ggui.ProbeApp(func() ggui.Widget { return root }, ggui.Sz(400, 200))
		defer p.Close()
		p.Frame()

		p.Click(ggui.Pt(250, 20))
		if taps != 0 {
			t.Fatalf("taps after click outside proxied boxRect = %d, want 0", taps)
		}
		p.Click(ggui.Pt(50, 20))
		if taps != 1 {
			t.Fatalf("taps after click inside proxied boxRect = %d, want 1", taps)
		}
	})

	t.Run("Focus wrapping Box.MaxWidth under Column.Stretch", func(t *testing.T) {
		focused := false
		root := Column(
			Focus(Box(EmptyBox().Height(40)).MaxWidth(100)).OnFocus(func(v bool) { focused = v }),
		).Stretch()

		p := ggui.ProbeApp(func() ggui.Widget { return root }, ggui.Sz(400, 200))
		defer p.Close()
		p.Frame()

		p.Click(ggui.Pt(250, 20))
		if focused {
			t.Fatal("Focus gained focus from click outside Box.MaxWidth rendered bounds")
		}
		p.Click(ggui.Pt(50, 20))
		if !focused {
			t.Fatal("Focus did not gain focus from click inside Box.MaxWidth rendered bounds")
		}
	})
}

func TestVirtualListOutsideScrollEmitsDiagnostic(t *testing.T) {
	t.Parallel()

	items := ggui.State([]int{1, 2, 3, 4, 5})
	makeVL := func() *VirtualListWidget[int, int] {
		return VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, _ int, _ ggui.Source[int]) ggui.Widget {
			return EmptyBox().Size(100, 20)
		}).ItemExtent(20)
	}

	t.Run("VirtualList inside Column without Scroll emits diagnostic", func(t *testing.T) {
		p := ggui.ProbeApp(func() ggui.Widget {
			return Column(makeVL())
		}, ggui.Sz(200, 200))
		defer p.Close()
		p.Frame()

		diags := p.Diagnostics()
		found := false
		for _, d := range diags {
			if d.Kind == "virtual-list-unbounded" {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected virtual-list-unbounded diagnostic, got %+v", diags)
		}
	})

	t.Run("VirtualList inside bounded Scroll emits no diagnostic", func(t *testing.T) {
		p := ggui.ProbeApp(func() ggui.Widget {
			return Scroll(makeVL())
		}, ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()

		if diags := p.Diagnostics(); len(diags) != 0 {
			t.Fatalf("expected 0 diagnostics inside bounded Scroll, got %+v", diags)
		}
	})
}

func TestReorderableWithDuplicateKeysMovesIntendedElement(t *testing.T) {
	t.Parallel()

	t.Run("move visible row 2 (item 3) to start", func(t *testing.T) {
		items := ggui.State([]int{1, 1, 2, 3})
		var list *ReorderableWidget[int, int]
		p := ggui.ProbeApp(func() ggui.Widget {
			list = Reorderable(items, func(v int) int { return v }, func(it EachItem[int]) ggui.Widget {
				return EmptyBox().Size(100, 20)
			})
			return list
		}, ggui.Sz(200, 200))
		defer p.Close()
		p.Frame()

		// Drag row 2 (item 3, y=40..60) up to y=5 (before row 0 / item 1).
		p.Press(ggui.Pt(20, 50))
		p.Move(ggui.Pt(20, 5))
		p.Release(ggui.Pt(20, 5))
		p.Frame()

		got := reactive.Peek(items)
		want := []int{3, 1, 1, 2}
		if !slices.Equal(got, want) {
			t.Fatalf("after dragging item 3 to start: items = %v, want %v", got, want)
		}
		if !slices.Equal(list.list.keys, []int{3, 1, 2}) {
			t.Fatalf("visible keys = %v, want [3 1 2]", list.list.keys)
		}
	})

	t.Run("move visible row 1 (item 2) down by 1", func(t *testing.T) {
		items := ggui.State([]int{1, 1, 2, 3})
		var list *ReorderableWidget[int, int]
		p := ggui.ProbeApp(func() ggui.Widget {
			list = Reorderable(items, func(v int) int { return v }, func(it EachItem[int]) ggui.Widget {
				return EmptyBox().Size(100, 20)
			})
			return list
		}, ggui.Sz(200, 200))
		defer p.Close()
		p.Frame()

		if !list.move(2, 1) {
			t.Fatal("list.move(2, 1) returned false")
		}
		p.Frame()

		got := reactive.Peek(items)
		want := []int{1, 1, 3, 2}
		if !slices.Equal(got, want) {
			t.Fatalf("after moving item 2 down: items = %v, want %v", got, want)
		}
		if !slices.Equal(list.list.keys, []int{1, 3, 2}) {
			t.Fatalf("visible keys = %v, want [1 3 2]", list.list.keys)
		}
	})

	t.Run("move duplicated visible row 0 (item 1) down past item 2", func(t *testing.T) {
		items := ggui.State([]int{1, 1, 2, 3})
		var list *ReorderableWidget[int, int]
		p := ggui.ProbeApp(func() ggui.Widget {
			list = Reorderable(items, func(v int) int { return v }, func(it EachItem[int]) ggui.Widget {
				return EmptyBox().Size(100, 20)
			})
			return list
		}, ggui.Sz(200, 200))
		defer p.Close()
		p.Frame()

		if !list.move(1, 1) {
			t.Fatal("list.move(1, 1) returned false")
		}
		p.Frame()

		got := reactive.Peek(items)
		want := []int{2, 1, 1, 3}
		if !slices.Equal(got, want) {
			t.Fatalf("after moving item 1 down: items = %v, want %v", got, want)
		}
		if !slices.Equal(list.list.keys, []int{2, 1, 3}) {
			t.Fatalf("visible keys = %v, want [2 1 3]", list.list.keys)
		}
	})
}
