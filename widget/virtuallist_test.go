package widget

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func expectPanicContains(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic containing %q, got no panic", want)
		}
		if got := strings.TrimSpace(reflect.ValueOf(r).String()); want != "" && !strings.Contains(got, want) {
			// Fall back to fmt-like check via error/string.
			if err, ok := r.(error); ok && strings.Contains(err.Error(), want) {
				return
			}
			t.Fatalf("panic = %v, want substring %q", r, want)
		}
	}()
	fn()
}

func TestEachAndVirtualListConstructorNilGuards(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{1, 2, 3})
	keyFn := func(v int) int { return v }
	buildFn := func(_ ggui.Build, _ int, _ ggui.Source[int]) ggui.Widget { return EmptyBox().Size(10, 10) }

	expectPanicContains(t, "non-nil", func() { EachKeyed[int, int](nil, keyFn, buildFn) })
	expectPanicContains(t, "key", func() { EachKeyed(items, nil, buildFn) })
	expectPanicContains(t, "build", func() { EachKeyed(items, keyFn, nil) })

	eachBuildFn := func(_ int, _ EachItem[int]) ggui.Widget { return EmptyBox().Size(10, 10) }
	expectPanicContains(t, "non-nil", func() { Each[int](nil, eachBuildFn) })
	expectPanicContains(t, "build", func() { Each(items, nil) })

	expectPanicContains(t, "non-nil", func() { VirtualList[int, int](nil, keyFn, buildFn) })
	expectPanicContains(t, "key", func() { VirtualList(items, nil, buildFn) })
	expectPanicContains(t, "build", func() { VirtualList(items, keyFn, nil) })
}

func TestVirtualListRequiresExtentBeforeMount(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{1, 2, 3})
	vl := VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, _ int, _ ggui.Source[int]) ggui.Widget {
		return EmptyBox().Size(50, 20)
	})
	expectPanicContains(t, "widget: VirtualList requires ItemExtent or EstimatedExtent before mount", func() {
		vl.Layout(ggui.Loose(ggui.Sz(200, 200)), ggui.Env{})
	})
}

func TestVirtualListInvalidExtentPanics(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{1, 2, 3})
	makeList := func() *VirtualListWidget[int, int] {
		return VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, _ int, _ ggui.Source[int]) ggui.Widget {
			return EmptyBox().Size(50, 20)
		})
	}
	for _, bad := range []float64{0, -1, -0.001, math.NaN(), math.Inf(1), math.Inf(-1)} {
		expectPanicContains(t, "positive finite", func() { makeList().ItemExtent(bad) })
		expectPanicContains(t, "positive finite", func() { makeList().EstimatedExtent(bad) })
	}
}

func TestVirtualListExcludesTransitionAndStickyHeadersAtCompileTime(t *testing.T) {
	t.Parallel()
	typ := reflect.TypeOf((*VirtualListWidget[int, int])(nil))
	if _, ok := typ.MethodByName("Transition"); ok {
		t.Fatal("VirtualListWidget must not expose Transition")
	}
	if _, ok := typ.MethodByName("StickyHeaders"); ok {
		t.Fatal("VirtualListWidget must not expose StickyHeaders")
	}
}

func TestVirtualListFixedExtentDefaultLRURetainAndCleanup(t *testing.T) {
	t.Parallel()
	const total = 500
	data := make([]int, total)
	for i := range data {
		data[i] = i
	}
	items := ggui.State(data)

	cleanupCount := map[int]int{}
	created := 0
	cleaned := 0
	vl := VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, key int, _ ggui.Source[int]) ggui.Widget {
		created++
		reactive.OnCleanup(func() {
			cleaned++
			cleanupCount[key]++
		})
		return EmptyBox().Size(100, 20)
	}).ItemExtent(20)

	offset := ggui.State(0.0)
	p := ggui.NewProbe(Scroll(vl).BindOffset(offset), ggui.Sz(100, 100)) // 5 rows visible
	defer p.Close()

	// Scroll across 100 rows in steps of 5 (5 visible rows per jump) so > DefaultVirtualRetain offscreen rows accumulate.
	for step := 0; step < 25; step++ {
		reactive.Set(offset, float64(step*5*20))
		p.Frame()

		visible := vl.list.last - vl.list.first
		mounted := len(vl.list.entries)
		maxAllowed := visible + DefaultVirtualRetain
		if mounted > maxAllowed {
			t.Fatalf("step %d: mounted=%d exceeds visible(%d)+DefaultVirtualRetain(%d)=%d",
				step, mounted, visible, DefaultVirtualRetain, maxAllowed)
		}
		if live := created - cleaned; live != mounted {
			t.Fatalf("step %d: live=%d != mounted=%d (created=%d cleaned=%d)", step, live, mounted, created, cleaned)
		}
	}

	if cleaned == 0 {
		t.Fatal("expected LRU eviction to dispose offscreen rows once DefaultVirtualRetain was exceeded")
	}
	// Verify every evicted row's OnCleanup ran exactly once (and earliest keys were evicted while recent keys stayed).
	for k, n := range cleanupCount {
		if n != 1 {
			t.Fatalf("key %d cleaned %d times, want 1", k, n)
		}
	}
	if _, stillMounted := vl.list.entries[0]; stillMounted {
		t.Fatal("expected earliest offscreen row 0 to be evicted by LRU")
	}
	// Rows just visited on the previous step (step 23: rows 115..119) should still be retained.
	if _, retained := vl.list.entries[115]; !retained {
		t.Fatal("expected recently seen offscreen row 115 to remain retained in LRU cache")
	}

	// Closing the probe disposes all remaining mounted entries cleanly (each once).
	p.Close()
	if created != cleaned {
		t.Fatalf("after close: created=%d cleaned=%d, want equal", created, cleaned)
	}
}

func TestVirtualListEstimatedExtentDefaultLRURetain(t *testing.T) {
	t.Parallel()
	const total = 400
	data := make([]int, total)
	for i := range data {
		data[i] = i
	}
	items := ggui.State(data)

	created, cleaned := 0, 0
	vl := VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, key int, _ ggui.Source[int]) ggui.Widget {
		created++
		reactive.OnCleanup(func() { cleaned++ })
		h := float64(18 + (key%4)*8)
		return EmptyBox().Size(100, h)
	}).EstimatedExtent(24).Gap(2)

	offset := ggui.State(0.0)
	p := ggui.NewProbe(Scroll(vl).BindOffset(offset), ggui.Sz(100, 100))
	defer p.Close()

	for step := 0; step < 25; step++ {
		reactive.Set(offset, float64(step*250))
		p.Frame()

		shown := vl.list.last - vl.list.first // visible + overscan window
		mounted := len(vl.list.entries)
		if mounted > shown+DefaultVirtualRetain {
			t.Fatalf("step %d: mounted=%d exceeds shown(%d)+DefaultVirtualRetain(%d)",
				step, mounted, shown, DefaultVirtualRetain)
		}
		if live := created - cleaned; live != mounted {
			t.Fatalf("step %d: live=%d != mounted=%d", step, live, mounted)
		}
	}
	if cleaned == 0 {
		t.Fatal("expected LRU eviction under EstimatedExtent when > DefaultVirtualRetain offscreen rows accumulate")
	}
}

func TestVirtualListRetainAllAndRetainZero(t *testing.T) {
	t.Parallel()
	data := make([]int, 300)
	for i := range data {
		data[i] = i
	}

	t.Run("RetainAll keeps offscreen rows mounted", func(t *testing.T) {
		items := ggui.State(data)
		cleaned := 0
		vl := VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, _ int, _ ggui.Source[int]) ggui.Widget {
			reactive.OnCleanup(func() { cleaned++ })
			return EmptyBox().Size(100, 20)
		}).ItemExtent(20).RetainAll()

		offset := ggui.State(0.0)
		p := ggui.NewProbe(Scroll(vl).BindOffset(offset), ggui.Sz(100, 100))
		defer p.Close()

		for step := 0; step < 20; step++ {
			reactive.Set(offset, float64(step*5*20))
			p.Frame()
		}
		if cleaned != 0 {
			t.Fatalf("RetainAll cleaned %d rows, want 0", cleaned)
		}
		if got := len(vl.list.entries); got != 20*5 {
			t.Fatalf("RetainAll mounted %d rows, want 100", got)
		}
	})

	t.Run("Retain(0) and negative Retain clamp to 0 and evict all offscreen rows", func(t *testing.T) {
		for _, n := range []int{0, -10} {
			items := ggui.State(data)
			cleaned := 0
			vl := VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, _ int, _ ggui.Source[int]) ggui.Widget {
				reactive.OnCleanup(func() { cleaned++ })
				return EmptyBox().Size(100, 20)
			}).ItemExtent(20).Retain(n)

			offset := ggui.State(0.0)
			p := ggui.NewProbe(Scroll(vl).BindOffset(offset), ggui.Sz(100, 100))
			p.Frame()
			reactive.Set(offset, 1000)
			p.Frame()
			if got := len(vl.list.entries); got != 5 {
				t.Fatalf("Retain(%d): mounted=%d, want 5 (0 offscreen retained)", n, got)
			}
			if cleaned != 5 {
				t.Fatalf("Retain(%d): cleaned=%d, want 5 evicted offscreen rows", n, cleaned)
			}
			p.Close()
		}
	})
}

func TestEachKeyedExcludesVirtualizationMethodsAtCompileTime(t *testing.T) {
	t.Parallel()
	typ := reflect.TypeOf((*EachWidget[int, int])(nil))
	for _, name := range []string{"ItemExtent", "EstimatedExtent", "Overscan", "Retain", "RetainAll", "ScrollOffset"} {
		if _, ok := typ.MethodByName(name); ok {
			t.Fatalf("EachWidget must not expose virtualization method %s (belongs exclusively on VirtualList)", name)
		}
	}
}

func TestVirtualListScrollToKeyAndOptions(t *testing.T) {
	t.Parallel()
	data := make([]int, 200)
	for i := range data {
		data[i] = i * 10
	}
	items := ggui.State(data)
	vl := VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, key int, it ggui.Source[int]) ggui.Widget {
		return TextOf(ggui.Sprintf("row %d", it))
	}).ItemExtent(20).Gap(4).Stretch().Unlisted()

	if vl.ScrollToKey(100) {
		t.Fatal("ScrollToKey before mount/layout should return false")
	}

	var sc ScrollController
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, Scroll(vl).Controller(&sc)), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	if vl.Len() != 200 {
		t.Fatalf("Len() = %d, want 200", vl.Len())
	}
	if vl.ScrollToKey(999999) {
		t.Fatal("ScrollToKey for missing key should return false")
	}
	if !vl.ScrollToKey(100) { // index 10 -> 10 * (20 + 4) = 240
		t.Fatal("ScrollToKey(100) returned false")
	}
	p.Frame()
	p.Advance(time.Second)
	p.Frame()
	if sc.Offset() != 240 {
		t.Fatalf("ScrollToKey(100) reached offset %v, want 240", sc.Offset())
	}

	// Also works without a ScrollController (direct BindOffset).
	offset := ggui.State(0.0)
	vl2 := VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, _ int, _ ggui.Source[int]) ggui.Widget {
		return EmptyBox().Size(100, 20)
	}).ItemExtent(20).Gap(5)
	p2 := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, Scroll(vl2).BindOffset(offset)), ggui.Sz(200, 100))
	defer p2.Close()
	p2.Frame()
	if !vl2.ScrollToKey(200) { // index 20 -> 20 * 25 = 500
		t.Fatal("ScrollToKey(200) without controller returned false")
	}
	p2.Frame()
	if reactive.Get(offset) != 500 {
		t.Fatalf("ScrollToKey(200) without controller reached %v, want 500", reactive.Get(offset))
	}
}

func TestDuplicateKeyDeterministicIsolationAndCleanup(t *testing.T) {
	t.Parallel()
	type row struct {
		ID   int
		Name string
	}

	for _, tc := range []struct {
		name    string
		virtual bool
	}{
		{"EachKeyed", false},
		{"VirtualList", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := ggui.State([]row{
				{1, "first-1"},
				{2, "first-2"},
				{1, "dup-1"},
				{3, "first-3"},
				{2, "dup-2"},
			})
			var painted []string
			cleanups := map[int]int{}
			build := func(_ ggui.Build, key int, it ggui.Source[row]) ggui.Widget {
				reactive.OnCleanup(func() { cleanups[key]++ })
				return ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(100, 20)) },
					func(*ggui.Canvas, ggui.Rect) { painted = append(painted, reactive.Get(it).Name) },
				)
			}

			var root ggui.Widget
			if tc.virtual {
				root = Scroll(VirtualList(items, func(r row) int { return r.ID }, build).ItemExtent(20))
			} else {
				root = EachKeyed(items, func(r row) int { return r.ID }, build)
			}

			p := ggui.NewProbe(root, ggui.Sz(100, 200))
			defer p.Close()
			p.Frame()

			wantPainted := []string{"first-1", "first-2", "first-3"}
			if !slices.Equal(painted, wantPainted) {
				t.Fatalf("painted = %v, want %v (first occurrence wins)", painted, wantPainted)
			}

			diags := p.Diagnostics()
			if len(diags) != 2 {
				t.Fatalf("got %d diagnostics (%+v), want 2 duplicate-key diagnostics", len(diags), diags)
			}
			for _, d := range diags {
				if d.Kind != "duplicate-key" {
					t.Fatalf("diagnostic Kind = %q, want %q", d.Kind, "duplicate-key")
				}
			}
			if !strings.Contains(diags[0].Message, "duplicate key 1") || !strings.Contains(diags[0].Message, "index 2") {
				t.Fatalf("first diagnostic = %q, want key 1 at index 2", diags[0].Message)
			}
			if !strings.Contains(diags[1].Message, "duplicate key 2") || !strings.Contains(diags[1].Message, "index 4") {
				t.Fatalf("second diagnostic = %q, want key 2 at index 4", diags[1].Message)
			}

			// Probe.Strict() catches unhandled duplicate-key diagnostics; ExpectDiagnostics allows them.
			p.ExpectDiagnostics("duplicate-key")
			p.StrictDiagnostics(t)
			p.ClearDiagnostics()

			// Subsequent deduplicated update updates kept keys cleanly and disposes removed key 2 exactly once.
			painted = nil
			reactive.Set(items, []row{{1, "updated-1"}, {3, "updated-3"}})
			p.Frame()
			if !slices.Equal(painted, []string{"updated-1", "updated-3"}) {
				t.Fatalf("after deduped update: painted = %v, want [updated-1 updated-3]", painted)
			}
			if len(p.Diagnostics()) != 0 {
				t.Fatalf("expected 0 diagnostics after deduped update, got %+v", p.Diagnostics())
			}
			if cleanups[2] != 1 || cleanups[1] != 0 || cleanups[3] != 0 {
				t.Fatalf("cleanups after removing key 2 = %v, want map[2:1]", cleanups)
			}

			// Clearing list disposes remaining keys exactly once each.
			reactive.Set(items, nil)
			p.Frame()
			if cleanups[1] != 1 || cleanups[2] != 1 || cleanups[3] != 1 {
				t.Fatalf("cleanups after clearing list = %v, want 1 each for keys 1, 2, 3", cleanups)
			}
		})
	}
}

func TestEachKeyedDirectImmutableKeyWithoutInitial(t *testing.T) {
	t.Parallel()
	type person struct {
		ID   string
		Name string
	}
	items := ggui.State([]person{{ID: "u1", Name: "Alice"}, {ID: "u2", Name: "Bob"}})
	keysSeen := map[string]int{}
	latestNames := map[string]string{}

	list := EachKeyed(items, func(p person) string { return p.ID }, func(_ ggui.Build, key string, item ggui.Source[person]) ggui.Widget {
		keysSeen[key]++
		return ggui.Reactive(func() ggui.Widget {
			latestNames[key] = reactive.Get(item).Name
			return Text(key + ":" + reactive.Get(item).Name)
		})
	})

	p := ggui.NewProbe(list, ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	if keysSeen["u1"] != 1 || keysSeen["u2"] != 1 {
		t.Fatalf("keysSeen = %v, want 1 each", keysSeen)
	}
	if latestNames["u1"] != "Alice" || latestNames["u2"] != "Bob" {
		t.Fatalf("latestNames = %v, want Alice/Bob", latestNames)
	}

	// Reorder and update values: keys are NOT rebuilt, reactive item.Value updates in place.
	reactive.Set(items, []person{{ID: "u2", Name: "Bobby"}, {ID: "u1", Name: "Alicia"}})
	p.Frame()

	if keysSeen["u1"] != 1 || keysSeen["u2"] != 1 {
		t.Fatalf("keysSeen after update = %v, want still 1 each (reused)", keysSeen)
	}
	if latestNames["u1"] != "Alicia" || latestNames["u2"] != "Bobby" {
		t.Fatalf("latestNames after update = %v, want Alicia/Bobby", latestNames)
	}
}

// BUG-61: VirtualListWidget.ScrollToKey must converge on EstimatedExtent lists
// even when the parent Scroll has no user-supplied ScrollController, and must
// target the right list when multiple VirtualLists share one Scroll.
func TestVirtualListEstimatedExtentScrollToKeyConvergesWithoutController(t *testing.T) {
	t.Parallel()
	data := make([]int, 200)
	for i := range data {
		data[i] = i
	}
	rowH := func(k int) float64 {
		// Variable heights 40..120px, far larger than EstimatedExtent(20).
		return float64(40 + (k%5)*20)
	}

	for _, reduced := range []bool{true, false} {
		name := "animated"
		if reduced {
			name = "reduced"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			items := ggui.State(data)
			paintedY := map[int]float64{}
			vl := VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, key int, _ ggui.Source[int]) ggui.Widget {
				h := rowH(key)
				return ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(200, h)) },
					func(_ *ggui.Canvas, r ggui.Rect) { paintedY[key] = r.Origin.Y },
				)
			}).EstimatedExtent(20).Gap(4)

			// No .Controller(...) on Scroll: must converge via internal auto controller.
			p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, reduced, Scroll(vl)), ggui.Sz(200, 240))
			defer p.Close()
			p.Frame()

			stepToSettle := func() {
				for range 30 {
					clear(paintedY)
					p.Advance(50 * time.Millisecond)
					p.Frame()
				}
			}

			// Jump forward to key 120.
			if !vl.ScrollToKey(120) {
				t.Fatal("ScrollToKey(120) returned false")
			}
			stepToSettle()
			y, ok := paintedY[120]
			if !ok {
				t.Fatalf("key 120 was not mounted/painted after ScrollToKey; painted keys=%d", len(paintedY))
			}
			if math.Abs(y) > 0.5 {
				t.Fatalf("key 120 painted at y=%v, want within 0.5px of viewport top (0)", y)
			}

			// Jump backward to key 15.
			if !vl.ScrollToKey(15) {
				t.Fatal("ScrollToKey(15) returned false")
			}
			stepToSettle()
			y, ok = paintedY[15]
			if !ok || math.Abs(y) > 0.5 {
				t.Fatalf("key 15 after upward ScrollToKey: ok=%v y=%v, want ok=true y≈0", ok, y)
			}
		})
	}

	// Two VirtualLists inside one Scroll: ScrollToKey on the second must target
	// only the second list.
	t.Run("two_lists_in_one_scroll", func(t *testing.T) {
		t.Parallel()
		itemsA := ggui.State(data[:40])
		itemsB := ggui.State(data[:80])
		paintedB := map[int]float64{}
		vlA := VirtualList(itemsA, func(v int) int { return v }, func(_ ggui.Build, key int, _ ggui.Source[int]) ggui.Widget {
			return EmptyBox().Size(200, rowH(key))
		}).EstimatedExtent(20)
		vlB := VirtualList(itemsB, func(v int) int { return v }, func(_ ggui.Build, key int, _ ggui.Source[int]) ggui.Widget {
			h := rowH(key)
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(200, h)) },
				func(_ *ggui.Canvas, r ggui.Rect) { paintedB[key] = r.Origin.Y },
			)
		}).EstimatedExtent(20)

		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, Scroll(Column(vlA, vlB))), ggui.Sz(200, 240))
		defer p.Close()
		p.Frame()

		if !vlB.ScrollToKey(50) {
			t.Fatal("vlB.ScrollToKey(50) returned false")
		}
		for range 20 {
			clear(paintedB)
			p.Advance(16 * time.Millisecond)
			p.Frame()
		}
		y, ok := paintedB[50]
		if !ok || math.Abs(y) > 0.5 {
			t.Fatalf("second VirtualList key 50: ok=%v y=%v, want ok=true y≈0", ok, y)
		}
	})
}
