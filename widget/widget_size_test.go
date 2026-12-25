package widget

import (
	"image/color"
	"reflect"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/xutil"
)

// steadyTextFrame lays w out and paints it, as a frame that finds nothing
// changed does.
func steadyTextFrame(b *testing.B, w ggui.Widget, env ggui.Env) {
	img := ggfx.NewImage(200, 200)
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(200, 200))
	frame := func() {
		ggui.MeasureWidget(w, ggui.Loose(r.Size), env)
		(&ggui.Canvas{Image: img}).Paint(w, r)
	}
	for range 4 {
		frame()
	}
	b.ReportAllocs()
	for b.Loop() {
		frame()
	}
}

// A steady frame of a Text lays out and paints nothing new, and allocates
// no more for keeping its rarely used parts apart.
func BenchmarkSteadyTextFrame(b *testing.B) {
	key := ggui.NewEnvKey[ggui.TextStyle]("bench style")
	rtl := ggui.Env{}.With(ggui.DirectionKey, ggui.DirRTL)
	for _, tc := range []struct {
		name string
		w    func() ggui.Widget
		env  ggui.Env
	}{
		{"plain", func() ggui.Widget { return Text("hello world, a plain line of text") }, ggui.Env{}},
		{"rtl", func() ggui.Widget { return Text("שלום world") }, rtl},
		{"mixed", func() ggui.Widget { return Text("hello שלום world") }, ggui.Env{}},
		{"selectable", func() ggui.Widget { return Text("hello world").Selectable() }, ggui.Env{}},
		{"stylekey", func() ggui.Widget { return Text("hello").StyleKey(key, ggui.TextStyle{Size: 20}) }, ggui.Env{}},
		{"textf", func() ggui.Widget { return Textf("n=%d", 42) }, ggui.Env{}},
		{"box", func() ggui.Widget { return Box(Text("in a box")).Pad(4).Fill(color.White) }, ggui.Env{}},
		{"box-decorated", func() ggui.Widget {
			return Box(Text("in a box")).Pad(4).Fill(color.White).
				Gradient(ggui.LinearGradient(0, ggui.GradientStop{Color: color.White}, ggui.GradientStop{Offset: 1, Color: color.Black}))
		}, ggui.Env{}},
	} {
		b.Run(tc.name, func(b *testing.B) { steadyTextFrame(b, tc.w(), tc.env) })
	}
}

// BenchmarkTextHeap reports the heap 10k Texts hold, as built and once
// laid out and painted.
func BenchmarkTextHeap(b *testing.B) {
	const n = 10000
	img := ggfx.NewImage(200, 200)
	r := ggui.Rct(ggui.Pt(0, 0), ggui.Sz(200, 20))
	for _, painted := range []bool{false, true} {
		b.Run(xutil.Pick(painted, "painted", "built"), func(b *testing.B) {
			for b.Loop() {
				var before, after runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&before)
				ws := make([]*TextWidget, n)
				for i := range ws {
					ws[i] = Text("hello world")
					if painted {
						ws[i].Layout(ggui.Loose(r.Size), ggui.Env{})
						ws[i].Paint(&ggui.Canvas{Image: img}, r)
					}
				}
				runtime.GC()
				runtime.ReadMemStats(&after)
				b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc)/n, "heapB/text")
				runtime.KeepAlive(ws)
			}
		})
	}
}

// structPtrData returns the prefix length in bytes up to and including the
// last pointer-bearing word of t, matching the Go runtime's GC ptrdata span.
func structPtrData(t reflect.Type) uintptr {
	ptrSize := unsafe.Sizeof(uintptr(0))
	switch t.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Map, reflect.Func:
		return ptrSize
	case reflect.String, reflect.Slice:
		return ptrSize // data pointer is at offset 0; len/cap follow
	case reflect.Interface:
		return 2 * ptrSize // type/itab + data pointer
	case reflect.Array:
		if t.Len() == 0 {
			return 0
		}
		elem := structPtrData(t.Elem())
		if elem == 0 {
			return 0
		}
		return uintptr(t.Len()-1)*t.Elem().Size() + elem
	case reflect.Struct:
		var maxEnd uintptr
		for i := range t.NumField() {
			f := t.Field(i)
			if end := structPtrData(f.Type); end > 0 {
				maxEnd = max(maxEnd, f.Offset+end)
			}
		}
		return maxEnd
	default:
		return 0
	}
}

// The widgets a screen holds by the hundred stay small: the parts few of
// them use are kept apart, made only when set. Each bound is the Go size
// class the widget is allocated in, and ptrdata bounds the GC-scanned prefix.
func TestWidgetSizes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name             string
		typ              reflect.Type
		maxSize, maxPtrs uintptr
	}{
		{"TextWidget", reflect.TypeFor[TextWidget](), 384, 232},
		{"BoxWidget", reflect.TypeFor[BoxWidget](), 256, 96},
	} {
		gotSize := tc.typ.Size()
		gotPtrs := structPtrData(tc.typ)
		t.Logf("%s: size=%d B, ptrdata=%d B (%.0f%%)", tc.name, gotSize, gotPtrs, float64(gotPtrs)*100/float64(gotSize))
		if gotSize > tc.maxSize {
			t.Errorf("%s size is %d bytes, want at most %d", tc.name, gotSize, tc.maxSize)
		}
		if gotPtrs > tc.maxPtrs {
			t.Errorf("%s ptrdata is %d bytes, want at most %d", tc.name, gotPtrs, tc.maxPtrs)
		}
	}
}

// A Text makes its rarely used parts only on the paths that need them, and
// keeps working when it stops needing them.
func TestTextKeepsRarePartsApart(t *testing.T) {
	t.Parallel()
	c := ggui.Loose(ggui.Sz(300, 100))
	w := Text("hello world")
	w.Layout(c, ggui.Env{})
	w.Paint(&ggui.Canvas{}, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(300, 100)))
	if w.bidi != nil || w.opts != nil || w.rich != nil {
		t.Fatalf("a plain Text made bidi %v, opts %v, rich %v", w.bidi, w.opts, w.rich)
	}
	rtl := ggui.Env{}.With(ggui.DirectionKey, ggui.DirRTL)
	w.Layout(c, rtl)
	if w.bidi == nil || startAlign(w.dir()) != 1 {
		t.Fatal("a Text under DirRTL is not ordered right to left")
	}
	w.Layout(c, ggui.Env{})
	if startAlign(w.dir()) != 0 || w.bidi.lines[0] != nil {
		t.Fatal("a Text back under DirLTR still draws right to left")
	}

	mixed := Text("hello שלום")
	mixed.Layout(c, ggui.Env{})
	if mixed.bidi == nil || mixed.bidi.lines[0] == nil {
		t.Fatal("a line holding right-to-left text was not reordered")
	}

	staticF := Textf("n=%d", 7)
	if staticF.opts != nil || staticF.formatted || staticF.value != "n=7" {
		t.Fatalf("static Textf made opts=%v formatted=%v value=%q", staticF.opts, staticF.formatted, staticF.value)
	}
	staticF.Layout(c, ggui.Env{})
	if staticF.value != "n=7" || staticF.opts != nil {
		t.Fatalf("static Textf laid out %q, opts=%v", staticF.value, staticF.opts)
	}

	n := ggui.State(7)
	f := Textf("n=%d", n)
	f.Layout(c, ggui.Env{})
	if f.value != "n=7" {
		t.Fatalf("dynamic Textf laid out %q", f.value)
	}
	reactive.Set(n, 9)
	f.Layout(c, ggui.Env{})
	if f.value != "n=9" {
		t.Fatalf("dynamic Textf after update laid out %q", f.value)
	}
	f.Content("plain")
	f.Layout(c, ggui.Env{})
	if f.value != "plain" || f.opts.format != "" || f.opts.formatArgs != nil {
		t.Fatalf("Content after Textf laid out %q, kept %+v", f.value, *f.opts)
	}

	b := Box(Text("x")).Shadow()
	b.Gradient(ggui.Gradient{})
	b.Layout(c, ggui.Env{})
	b.Paint(&ggui.Canvas{}, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(10, 10)))
	if b.deco != nil || b.extra != nil {
		t.Fatalf("a plain Box made deco=%v extra=%v", b.deco, b.extra)
	}
	b.Width(50).Height(20)
	if b.extra != nil {
		t.Fatalf("static Width/Height made boxExtra: %+v", b.extra)
	}
}
