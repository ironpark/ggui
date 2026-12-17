package widget_test

import (
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func TestTreeLayoutMetamorphicPBT(t *testing.T) {
	homun.Check(t, propTreeLayoutMetamorphic, homun.WithPropID("tree_layout_metamorphic"))
}

func FuzzTreeLayoutMetamorphic(f *testing.F) {
	homun.Fuzz(f, propTreeLayoutMetamorphic, homun.WithPropID("tree_layout_metamorphic"))
}

type treeSpec struct {
	kind     string
	children []treeSpec
	size     ggui.Size
	gap      float64
	flex     int
	provide  bool
	proxies  []string
}

func treeGenerator() homun.Gen[treeSpec] {
	node := homun.Custom(func(s *homun.Source) treeSpec {
		dim := gen.FloatRange(8., 60.)
		return treeSpec{
			size: ggui.Sz(s.Draw(dim), s.Draw(dim)), gap: s.Draw(gen.FloatRange(0., 6.)),
			flex: s.Draw(gen.IntRange(0, 3)), provide: s.Draw(gen.Bool()),
			proxies: s.Draw(gen.SliceOf(gen.OneOf("if", "opacity", "tap", "component", "stable", "styled", "clip"), 0, 2)),
		}
	})
	return gen.Recursive(3, node, func(sub homun.Gen[treeSpec]) homun.Gen[treeSpec] {
		return homun.Custom(func(s *homun.Source) treeSpec {
			n := s.Draw(node)
			n.kind = s.Draw(gen.OneOf("row", "column", "stack", "box", "translate"))
			count := 1
			switch n.kind {
			case "row", "column":
				count = 2
			case "stack":
				count = 3
			}
			n.children = s.Draw(gen.SliceOf(sub, count, count))
			return n
		})
	})
}

func treeProxy(w ggui.Widget, kind string) ggui.Widget {
	switch kind {
	case "if":
		return ggui.If(ggui.Const(true), func() ggui.Widget { return w })
	case "opacity":
		return widget.Opacity(w, 1)
	case "tap":
		return widget.Tap(w, func(ggui.UI) {})
	case "component":
		return ggui.Component(func(ggui.Build) ggui.Widget { return w })
	case "stable":
		return ggui.Stable(w)
	case "styled":
		return widget.Styled(w)
	case "clip":
		return widget.ClipRoundRect(w, 2)
	}
	panic(kind)
}

var treeKey = ggui.NewEnvKey[int]("tree depth")

func propTreeLayoutMetamorphic(t *homun.T) {
	dim := gen.FloatRange(180., 600.)
	win := ggui.Sz(t.Draw("width", dim), t.Draw("height", dim))
	root := treeSpec{kind: t.Draw("flow", gen.OneOf("row", "column")), children: t.Draw("branches", gen.SliceOf(treeGenerator(), 2, 3))}
	if t.Draw("provide component", gen.Bool()) {
		root.children[0].provide = true
		root.children[0].proxies = append(root.children[0].proxies, "component")
	}
	var multi, provided, stack bool
	type leaf struct {
		rect    ggui.Rect
		painted bool
	}
	render := func(proxies bool) []leaf {
		var leaves []leaf
		var build func(treeSpec, int, bool) ggui.Widget
		build = func(n treeSpec, depth int, flow bool) ggui.Widget {
			multi = multi || depth >= 2
			children := make([]ggui.Widget, len(n.children))
			for i, ch := range n.children {
				children[i] = build(ch, depth+1, n.kind == "row" || n.kind == "column")
			}
			var w ggui.Widget
			switch n.kind {
			case "row":
				w = widget.Row(children...).Gap(n.gap)
			case "column":
				w = widget.Column(children...).Gap(n.gap)
			case "stack":
				stack = true
				w = widget.Stack(children[0]).Under(children[1]).Over(children[2], ggui.Insets(n.gap))
			case "box":
				w = widget.Box(children[0]).Padding(ggui.Insets(n.gap)).Border(1, color.Black).MinWidth(n.gap).MaxWidth(n.size.W)
			case "translate":
				w = widget.Transform(children[0]).Translate(n.gap, -n.gap)
			default:
				i := len(leaves)
				leaves = append(leaves, leaf{})
				w = ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(n.size) }, func(_ *ggui.Canvas, r ggui.Rect) { leaves[i] = leaf{r, true} })
			}
			if flow {
				switch n.flex {
				case 1:
					w = widget.Expanded(w)
				case 2:
					w = widget.Flexible(w)
				case 3:
					w = widget.Shrinkable(w)
				}
			}
			if proxies {
				for _, kind := range n.proxies {
					w = treeProxy(w, kind)
				}
				provided = provided || flow && n.provide && slices.Contains(n.proxies, "component")
			}
			if n.provide {
				w = ggui.Provide(treeKey, depth, w)
			}
			return w
		}
		p := ggui.NewProbe(build(root, 0, false), win)
		defer p.Close()
		p.Frame()
		return leaves
	}
	base, wrapped := render(false), render(true)
	t.Cover("multi-depth", 15, multi)
	t.Cover("Provide + Component under Flow", 5, provided)
	t.Cover("Stack Over/Under", 10, stack)
	for i, l := range base {
		for _, v := range []leaf{l, wrapped[i]} {
			r := v.rect
			if !isFinite(r.Origin.X) || !isFinite(r.Origin.Y) || !isFinite(r.Size.W) || !isFinite(r.Size.H) || r.Size.W < 0 || r.Size.H < 0 {
				t.Fatalf("invalid leaf %d: %+v", i, v)
			}
		}
		if l != wrapped[i] {
			t.Fatalf("leaf %d base=%+v wrapped=%+v", i, l, wrapped[i])
		}
	}
	var extent float64
	scroll := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		if vp, ok := widget.ScrollViewportOf(env); ok {
			extent = vp.Extent
		}
		return c.Constrain(ggui.Sz(win.W, win.H*2))
	}, func(*ggui.Canvas, ggui.Rect) {})
	p := ggui.NewProbe(widget.Scroll(scroll), win)
	defer p.Close()
	p.Frame()
	if !isFinite(extent) || extent <= 0 {
		t.Fatalf("invalid scroll extent %v", extent)
	}
}
