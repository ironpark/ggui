package widget

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

// The tests here are of the built-in widgets' properties: what a setter or
// a Bind changes, what it asks to be laid out again for, and what it lets
// go of.

func TestTextfFollowsSignals(t *testing.T) {
	t.Parallel()
	n := ggui.State(1)
	w := Textf("n=%d %s", n, "x")
	p := ggui.NewProbe(w, ggui.Sz(200, 30))
	p.Frame()
	if w.value != "n=1 x" {
		t.Fatalf("value = %q", w.value)
	}
	reactive.Set(n, 2)
	p.Frame()
	if w.value != "n=2 x" {
		t.Fatalf("after set value = %q", w.value)
	}
}

// This reader is intentionally not comparable, but its underlying signal is
// still a measurement dependency.

func measuredPropertyProbe(w ggui.Widget) (*ggui.Probe, *ggui.Size, *int) {
	size := new(ggui.Size)
	layouts := new(int)
	root := ggui.Cached(ggui.FromFuncs(func(cs ggui.Constraints, env ggui.Env) ggui.Size {
		*layouts++
		*size = ggui.MeasureWidget(w, ggui.Loose(cs.Max()), env)
		return cs.Constrain(*size)
	}, func(dst *ggui.Canvas, rc ggui.Rect) { dst.Paint(w, ggui.Rct(rc.Origin, *size)) }))
	return ggui.NewProbe(root, ggui.Sz(600, 400)), size, layouts
}

func TestPropertyDimensionsReplaceSourcesUnderNestedCaches(t *testing.T) {
	t.Parallel()
	a, b := ggui.State(80.0), ggui.State(80.0)
	height := ggui.State(20.0)
	box := EmptyBox().BindWidth(a).BindHeight(height)
	p, size, _ := measuredPropertyProbe(ggui.Cached(box))
	defer p.Close()
	p.Frame()
	if *size != ggui.Sz(80, 20) {
		t.Fatal(*size)
	}
	box.BindWidth(b) // Same result, different dependencies.
	p.Frame()
	reactive.Set(a, 90)
	p.Frame()
	if size.W != 80 {
		t.Fatal("old reader remained connected", *size)
	}
	reactive.Set(b, 140)
	reactive.Set(height, 30)
	p.Frame()
	if *size != ggui.Sz(140, 30) {
		t.Fatal(*size)
	}
	box.Size(140, 30) // Same values still detach both sources.
	reactive.Set(b, 160)
	reactive.Set(height, 60)
	p.Frame()
	if *size != ggui.Sz(140, 30) {
		t.Fatal("Size did not detach", *size)
	}
	box.Size(100, 40).BindWidth(reactive.Reader(func() float64 { return reactive.Get(a) }))
	reactive.Set(a, 110)
	p.Frame()
	if *size != ggui.Sz(110, 40) {
		t.Fatal("non-comparable width reader", *size)
	}
}

func TestPropertyLiteralGeometryUpdatesMountedCaches(t *testing.T) {
	t.Parallel()
	box := Box(Text("x")).Pad(1)
	p, size, layouts := measuredPropertyProbe(box)
	defer p.Close()
	p.Frame()
	before := *size
	box.Padding(ggui.Insets(12))
	p.Frame()
	if size.W != before.W+22 || size.H != before.H+22 {
		t.Fatalf("padding did not invalidate: %v -> %v", before, *size)
	}
	n := *layouts
	box.Pad(12)
	p.Frame()
	if *layouts != n {
		t.Fatal("equivalent shorthand caused layout")
	}
	box.Fill(color.NRGBA{R: 255, A: 255}).Outline(2, color.White)
	p.Frame()
	if *layouts != n {
		t.Fatal("paint-only properties invalidated measurement")
	}
	beforeBorder := *size
	box.Border(2, color.White)
	p.Frame()
	if *layouts == n || size.W != beforeBorder.W+4 || size.H != beforeBorder.H+4 {
		t.Fatalf("border did not invalidate or add inset: layouts %d->%d, size %v->%v", n, *layouts, beforeBorder, *size)
	}
}

func TestPropertyParentConfigurationConverges(t *testing.T) {
	t.Parallel()
	text := Text("unchanged")
	box := Box(text)
	layouts := 0
	root := ggui.FromFuncs(func(cs ggui.Constraints, env ggui.Env) ggui.Size {
		layouts++
		// These intermediate styles differ each pass. The final configuration is
		// consumed in this layout, so it must not force another frame's layout.
		text.Style(ggui.TextStyle{Size: 12, Color: color.Black}).Color(color.White)
		box.Pad(2).Padding(ggui.Insets(3))
		return ggui.Cached(box).Layout(cs, env)
	}, box.Paint)
	p := ggui.NewProbe(root, ggui.Sz(200, 100))
	defer p.Close()
	p.Advance(0)
	p.Frame()
	p.Frame()
	if layouts != 1 {
		t.Fatalf("configuration did not settle: %d", layouts)
	}
}

func TestTextPropertiesPullWithoutEffectsAndDetach(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	start := rt.Count()
	source := ggui.State("a")
	args := []any{source, ggui.Const(3)}
	a := TextOf(source)
	b := Textf("%s %d", args...)
	args[0] = "caller mutation"
	if rt.Count() != start {
		t.Fatal("text construction registered an effect")
	}
	p := ggui.NewProbe(ggui.Cached(Column(a, b)), ggui.Sz(300, 100))
	p.Frame()
	if b.value != "a 3" {
		t.Fatal("Textf did not own its argument list", b.value)
	}
	reactive.Set(source, "b")
	p.Frame()
	if a.value != "b" || b.value != "b 3" {
		t.Fatal(a.value, b.value)
	}
	a.Content("b")
	b.Content("fixed")
	reactive.Set(source, "c")
	p.Frame()
	if a.value != "b" || b.value != "fixed" {
		t.Fatal("Content did not detach")
	}
	b.BindContent(source)
	p.Frame()
	if b.value != "c" {
		t.Fatal("BindContent did not replace formatting")
	}
	p.Close()
	if rt.Count() != start {
		t.Fatal("text leaked computations")
	}
	// Disposing a widget does not dispose a borrowed memo used elsewhere.
	memo := ggui.Derived(func(ggui.Read) string { return reactive.Get(source) + "!" })
	defer memo.Dispose()
	q := ggui.NewProbe(TextOf(memo), ggui.Sz(100, 40))
	q.Frame()
	q.Close()
	reactive.Set(source, "d")
	if reactive.Get(memo) != "d!" {
		t.Fatal("widget disposed borrowed memo")
	}
}

func TestBoundDimensionsFollowAnimationWithoutRebuilding(t *testing.T) {
	t.Parallel()
	tween := ggui.Tween(10.0, 100*time.Millisecond)
	box := EmptyBox().Height(10).BindWidth(tween)
	q, size, _ := measuredPropertyProbe(box)
	defer q.Close()
	q.Advance(0)
	reactive.Set(tween, 100)
	q.Advance(0)
	q.Advance(200 * time.Millisecond)
	if size.W != 100 {
		t.Fatalf("animation width=%v", size.W)
	}
}

// The built-in widgets' Bind setters panic on a nil reader, as the
// kernel's do: see TestPropertyBindingsRejectNilReaders.
func TestWidgetBindingsRejectNilReaders(t *testing.T) {
	t.Parallel()
	var width *ggui.StateValue[float64]
	var text *ggui.StateValue[string]
	var flag *ggui.StateValue[bool]
	cases := map[string]func(){
		"width nil":       func() { EmptyBox().BindWidth(nil) },
		"width typed nil": func() { EmptyBox().BindWidth(width) },
		"height":          func() { EmptyBox().BindHeight(width) },
		"content":         func() { TextOf(text) },
		"offset":          func() { Scroll(EmptyBox()).BindOffset(width) },
		"popup":           func() { Popup(EmptyBox(), EmptyBox()).BindOpen(flag) },
	}
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				v := recover()
				if v == nil || !strings.Contains(v.(string), "non-nil reader") {
					t.Fatalf("unexpected panic: %v", v)
				}
			}()
			run()
		})
	}
}

func TestTimelineDrivesABoundBoxAndHonorsReducedMotion(t *testing.T) {
	t.Parallel()
	var tl *ggui.TimelineValue
	var got ggui.Rect
	box := Box(probe(0, 0, &got))
	p := ggui.NewProbe(Column(box), ggui.Sz(300, 100)).Setup(func() {
		tl = ggui.Timeline(100 * time.Millisecond)
		box.BindWidth(ggui.Interpolate(tl, 100.0, 200.0, ggui.LerpFloat))
	})
	defer p.Close()
	p.Frame()
	if got.Size.W != 100 {
		t.Fatalf("width before playing = %v", got.Size.W)
	}
	tl.Play()
	p.Advance(0)
	p.Advance(50 * time.Millisecond)
	if got.Size.W != 150 {
		t.Fatalf("width half way = %v", got.Size.W)
	}
	p.Advance(time.Second)
	if got.Size.W != 200 {
		t.Fatalf("width at the end = %v", got.Size.W)
	}
	done := false
	tl.OnDone(func() { done = true })
	p.SetEnv(p.Env().With(ggui.ReducedMotionKey, true))
	tl.Reverse()
	p.Frame()
	if reactive.Peek(tl) != 0 || !done || got.Size.W != 100 {
		t.Fatalf("reduced motion: progress %v done %v width %v", reactive.Peek(tl), done, got.Size.W)
	}
}

func TestTextfValidatesArgsAndFormatsInEnv(t *testing.T) {
	t.Parallel()
	var nilState *ggui.StateValue[int]
	var zeroLifted ggui.Lifted[string, int]
	for name, arg := range map[string]any{
		"nil_state":   nilState,
		"zero_lifted": zeroLifted,
		"widget":      Text("child"),
		"store":       ggui.NewStore(1),
		"build":       ggui.Build{},
		"read":        ggui.Read{},
		"ui":          ggui.UI{},
		"port":        ggui.Port{},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("Textf(%s) did not panic", name)
				}
			}()
			_ = Textf("%v", arg)
		})
	}

	// TextWidget.Layout evaluates Lifted sources against the passed env directly
	// without needing EnvWidget / CurrentEnv.
	key := ggui.NewEnvKey[string]("textf-env-key")
	lift := ggui.NewLift(func(r ggui.Read, _ struct{}) string {
		v, _ := r.Env().Get(key)
		return v
	}).Bind(struct{}{})
	tw := Textf("env=%s", lift)
	tw.Layout(ggui.Loose(ggui.Sz(200, 50)), (ggui.Env{}).With(key, "alpha"))
	if got := tw.String(); got != "env=alpha" {
		t.Fatalf("Textf Layout env alpha = %q, want %q", got, "env=alpha")
	}
	tw.Layout(ggui.Loose(ggui.Sz(200, 50)), (ggui.Env{}).With(key, "beta"))
	if got := tw.String(); got != "env=beta" {
		t.Fatalf("Textf Layout env beta = %q, want %q", got, "env=beta")
	}
}
