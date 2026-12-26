package ggui

import (
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

type adoptionCounter struct {
	twice
	calls int
	from  any
}

func (a *adoptionCounter) Adopt(prev any) { a.calls++; a.from = prev }

func TestAdoptPreservesHandlerKindsAndPaintOrder(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"pointer", "key", "both"} {
		t.Run(kind, func(t *testing.T) {
			first, last, next := &adoptionCounter{}, &adoptionCounter{}, &adoptionCounter{}
			r := Rct(Pt(0, 0), Sz(20, 20))
			c := withPrev([]hitRegion{
				{rect: r, pointer: first, key: first},
				{rect: r, pointer: last, key: last},
			})
			h := hitRegion{rect: r}
			if kind != "key" {
				h.pointer = next
			}
			if kind != "pointer" {
				h.key = next
			}
			c.adopt(&h)
			if next.calls != 1 || next.from != last {
				t.Fatalf("adopted %d times from %p, want once from %p", next.calls, next.from, last)
			}
		})
	}
}

func TestAdoptTakesTheLastRegionWithTheSameID(t *testing.T) {
	t.Parallel()
	first, last, next := &adoptionCounter{}, &adoptionCounter{}, &adoptionCounter{}
	id := new(byte)
	c := withPrev([]hitRegion{
		{rect: Rct(Pt(0, 0), Sz(20, 20)), id: id, pointer: first},
		{rect: Rct(Pt(50, 50), Sz(20, 20)), id: id, pointer: last},
	})
	h := hitRegion{rect: Rct(Pt(90, 90), Sz(20, 20)), id: id, pointer: next}
	c.adopt(&h)
	if next.calls != 1 || next.from != last {
		t.Fatalf("adopted %d times from %p, want once from %p", next.calls, next.from, last)
	}
}

func TestAdoptSkipsIDsTheLanguageCannotCompare(t *testing.T) {
	t.Parallel()
	// Interactive.SetKey takes any value, so an ID may be a slice. Matching it
	// is impossible, but it must not bring the frame down either.
	old, next := &adoptionCounter{}, &adoptionCounter{}
	r := Rct(Pt(0, 0), Sz(20, 20))
	c := withPrev([]hitRegion{{rect: r, id: []int{1}, pointer: old}})
	h := hitRegion{rect: r, id: []int{1}, pointer: next}
	c.adopt(&h)
	if next.calls != 0 {
		t.Fatalf("adopted %d times from an uncomparable ID, want none", next.calls)
	}
}

func TestAdoptIndexIsRebuiltEachFrame(t *testing.T) {
	t.Parallel()
	first, second := &adoptionCounter{}, &adoptionCounter{}
	r := Rct(Pt(0, 0), Sz(20, 20))
	c := withPrev([]hitRegion{{rect: r, pointer: first}})
	h := hitRegion{rect: r, pointer: &adoptionCounter{}}
	c.adopt(&h)

	// The next frame's prev holds someone else at the same Rect.
	c.fs().prev, c.fs().hits = []hitRegion{{rect: r, pointer: second}}, nil
	c.nextFrame()
	next := &adoptionCounter{}
	h = hitRegion{rect: r, pointer: next}
	c.adopt(&h)
	if next.calls != 1 || next.from != second {
		t.Fatalf("adopted %d times from %p, want once from %p", next.calls, next.from, second)
	}
}

func TestCanvasScaleConvertsToImagePixels(t *testing.T) {
	t.Parallel()
	c := &Canvas{scale: 2}
	if got := c.Px(7.5); got != 15 {
		t.Fatalf("Px(7.5) = %v at scale 2, want 15", got)
	}
	if got := c.physical(Rct(Pt(1.25, 2), Sz(3, 4.5))); got != image.Rect(2, 4, 9, 13) {
		t.Fatalf("physical = %v, want (2,4)-(9,13) rounded outwards", got)
	}
	g := c.Geo(Pt(10, 20))
	x, y := g.Apply(1, 1)
	if x != 22 || y != 42 {
		t.Fatalf("Geo maps (1,1) to (%v,%v), want (22,42)", x, y)
	}
	var zero Canvas
	if zero.Scale() != 1 || (*Canvas)(nil).Scale() != 1 {
		t.Fatal("zero and nil canvases must scale by 1")
	}
}

func TestClipKeepsScale(t *testing.T) {
	t.Parallel()
	c := &Canvas{scale: 2}
	if got := c.Clip(Rct(Pt(0, 0), Sz(10, 10))).Scale(); got != 2 {
		t.Fatalf("clipped canvas scale = %v, want 2", got)
	}
}

func TestFillRectToleratesNilTargets(t *testing.T) {
	t.Parallel()
	(*Canvas)(nil).FillRect(Rect{}, nil)
	(&Canvas{}).FillRect(Rct(Pt(0, 0), Sz(1, 1)), nil)
}

// A Canvas clipped into again is the Clip it would be made anew, with
// nothing kept of what was painted through it before.
func TestClipReusingIsAClipMadeAgain(t *testing.T) {
	t.Parallel()
	c := &Canvas{scale: 2, clip: Rct(Pt(0, 0), Sz(50, 50)), clipped: true}
	var reuse Canvas
	reuse.frameState = &frameState{} // another frame's
	reuse.inert = true
	r := Rct(Pt(10, 10), Sz(100, 100))
	got := c.ClipReusing(&reuse, r)
	want := c.Clip(r)
	if got != &reuse || got.clip != want.clip || got.parent != c || got.Scale() != 2 || got.inert || got.fs() != c.fs() {
		t.Fatalf("reused clip %+v; want %+v made anew", *got, *want)
	}
}

func TestVisiblePaintBounds(t *testing.T) {
	t.Parallel()
	img := ggfx.NewImage(100, 100)
	defer img.Deallocate()
	c := (&Canvas{Image: img, scale: 2}).Clip(Rct(Pt(10, 10), Sz(20, 20)))
	for _, tc := range []struct {
		name  string
		r     Rect
		extra float64
		want  bool
	}{
		{"inside", Rct(Pt(12, 12), Sz(4, 4)), 0, true},
		{"outside", Rct(Pt(35, 12), Sz(4, 4)), 0, false},
		{"stroke reaches clip", Rct(Pt(31, 12), Sz(4, 4)), 2, true},
		{"antialias edge", Rct(Pt(30.25, 12), Sz(4, 4)), 0, true},
		{"negative dimensions fallback", Rct(Pt(40, 12), Sz(-30, 4)), 0, true},
		{"nonfinite fallback", Rct(Pt(math.NaN(), 12), Sz(4, 4)), 0, true},
		{"large float32 fallback", Rct(Pt(1<<24, 12), Sz(4, 4)), 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.visiblePaintBounds(tc.r, tc.extra); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
	empty := c.Clip(Rct(Pt(80, 80), Sz(1, 1)))
	if empty.visiblePaintBounds(Rct(Point{}, Sz(100, 100)), 0) {
		t.Fatal("empty clip draws")
	}
}

func TestEmptyClipRetainsTextSemanticsAndTrace(t *testing.T) {
	img := ggfx.NewImage(100, 100)
	defer img.Deallocate()
	c := &Canvas{Image: img}
	inspectorEnabled.Store(true)
	c.fs().tracing = true
	txt := labelled("offscreen text")
	size := txt.Layout(Tight(Sz(100, 20)), rootEnv())
	clipped := c.Clip(Rct(Pt(200, 200), Sz(10, 10)))
	clipped.Paint(txt, Rct(Pt(200, 200), size))
	if len(c.fs().sem) != 1 || c.fs().sem[0].node.Name != "offscreen text" {
		t.Fatal("drawing cull lost semantics")
	}
	// The trace is collected only once something asked for frames.
	if len(c.fs().trace) != 1 {
		t.Fatal("drawing cull lost inspection")
	}
}

func BenchmarkOffscreenPaintBounds(b *testing.B) {
	img := ggfx.NewImage(100, 100)
	defer img.Deallocate()
	c := &Canvas{Image: img}
	r := Rct(Pt(0, 500), Sz(120, 40))
	b.ReportAllocs()
	for b.Loop() {
		c.visiblePaintBounds(r, 0)
	}
}

// shortcutKeeper registers a chord from Paint, under a focus trap if trap
// is set and on an inert canvas while inert is, with a key region so the
// trap has something to hold.
type shortcutKeeper struct {
	widgetseal.Impl
	chord Chord
	fn    func()
	trap  bool
	inert *StateValue[bool]
}

func (s *shortcutKeeper) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }
func (s *shortcutKeeper) HandleKey(KeyEvent)               {}
func (s *shortcutKeeper) Paint(dst *Canvas, r Rect) {
	if s.inert != nil && reactive.Peek(s.inert) {
		dst = dst.Inert()
	}
	paint := func(dst *Canvas) {
		dst.HitKey(r, s)
		dst.Shortcut(s.chord, s.fn)
	}
	if s.trap {
		dst.FocusTrap(s, nil, paint)
		return
	}
	paint(dst)
}

// A painted shortcut runs while its widget is painted and stops when the
// widget goes, when it is inert, or while a trap it is outside is open.
func TestCanvasShortcutFollowsWhatIsPainted(t *testing.T) {
	t.Parallel()
	shown, inert, dialog := State(true), State(false), State(false)
	var saves, dialogSaves int
	p := ProbeBuilder(func() Widget {
		return column(
			If(shown, func() Widget {
				return &shortcutKeeper{chord: MustChord("cmd+s"), fn: func() { saves++ }, inert: inert}
			}),
			If(dialog, func() Widget {
				return &shortcutKeeper{chord: MustChord("cmd+s"), fn: func() { dialogSaves++ }, trap: true}
			}),
		)
	}, Sz(100, 100))
	defer p.Close()
	press := func(what string, wantSaves, wantDialog int) {
		t.Helper()
		p.Key("cmd+s")
		if saves != wantSaves || dialogSaves != wantDialog {
			t.Fatalf("%s: saves %d, dialog saves %d; want %d, %d", what, saves, dialogSaves, wantSaves, wantDialog)
		}
	}
	p.Frame()
	press("painted", 1, 0)
	reactive.Set(dialog, true)
	p.Frame()
	press("behind a dialog", 1, 1)
	reactive.Set(dialog, false)
	reactive.Set(inert, true)
	p.Frame()
	press("inert", 1, 1)
	reactive.Set(inert, false)
	reactive.Set(shown, false)
	p.Frame()
	press("gone", 1, 1)
	reactive.Set(shown, true)
	p.Frame()
	press("back", 2, 1)
}

func TestClipTakesNoAllocationOnceItsCanvasesAreMade(t *testing.T) {
	c := &Canvas{}
	f := c.fs()
	paint := func() {
		f.resetCanvases()
		for i := range 8 {
			c.Clip(Rct(Pt(float64(i), 0), Sz(10, 10))).Clip(Rct(Point{}, Sz(5, 5)))
		}
	}
	paint()
	if n := testing.AllocsPerRun(100, paint); n != 0 {
		t.Fatalf("a paint's Clips took %v allocations", n)
	}
	if len(f.canvases) != 16 {
		t.Fatalf("%d canvases kept, want the 16 a paint takes", len(f.canvases))
	}
}

func TestAProbesClipsAreHandedOutAgainEachFrame(t *testing.T) {
	p := ProbeBuilder(func() Widget { return twoClips{} }, Sz(20, 20))
	for range 5 {
		p.Frame()
	}
	if n := len(p.canvas.fs().canvases); n != 2 {
		t.Fatalf("%d canvases after 5 frames of 2 Clips each", n)
	}
}

// twoClips paints through two nested Clips.
type twoClips struct {
	widgetseal.Impl
}

func (twoClips) Layout(cs Constraints, _ Env) Size { return cs.Max() }
func (twoClips) Paint(dst *Canvas, r Rect)         { dst.Clip(r).Clip(r) }

// paintLeaf paints nothing: what Canvas.Paint costs a widget of its own.
type paintLeaf struct {
	widgetseal.Impl
}

func (paintLeaf) Layout(c Constraints, _ Env) Size { return c.Max() }
func (paintLeaf) Paint(*Canvas, Rect)              {}

// Every widget a frame paints goes through Canvas.Paint, under as many
// clips as scrolls and boxes around it: its cost is paid thousands of
// times a frame.
func BenchmarkCanvasPaint(b *testing.B) {
	for _, depth := range []int{0, 8} {
		b.Run(fmt.Sprint("clips", depth), func(b *testing.B) {
			c := &Canvas{}
			c.fs().clock = &activeWorld().frame // as a frame's paint has it
			for range depth {
				c = c.Clip(Rct(Point{}, Sz(1000, 1000)))
			}
			r := Rct(Pt(1, 1), Sz(10, 10))
			b.ReportAllocs()
			for b.Loop() {
				c.Paint(paintLeaf{}, r)
			}
		})
	}
}

// A paint finds its world's clock on the frame state, and leaves none
// there: a Canvas painted outside a frame asks the running goroutine, as
// it would have before any frame.
func TestPaintHoldsTheClockOnlyWhilePainting(t *testing.T) {
	t.Parallel()
	var during *frameClock
	p := NewProbe(paintFunc(func(dst *Canvas, r Rect) { during = dst.fs().clock }), Sz(20, 20))
	defer p.Close()
	p.Frame()
	if during != &p.world().frame {
		t.Fatal("the paint did not hold its world's clock")
	}
	if p.canvas.fs().clock != nil {
		t.Fatal("the clock outlived the paint")
	}
	// A Clip shares its root's frame state rather than walking to it.
	clip := p.canvas.Clip(Rct(Point{}, Sz(5, 5)))
	if clip.frameState != p.canvas.fs() {
		t.Fatal("a Clip has a frame state of its own")
	}
}

// paintFunc is a widget that paints with fn.
type paintFunc func(dst *Canvas, r Rect)

func (paintFunc) Layout(c Constraints, _ Env) Size { return c.Max() }
func (f paintFunc) Paint(dst *Canvas, r Rect)      { f(dst, r) }

// withPrev is a root Canvas whose last frame registered prev.
func withPrev(prev []hitRegion) *Canvas {
	c := &Canvas{}
	c.fs().prev = prev
	return c
}

func TestClipNestsAndTrimsRegions(t *testing.T) {
	t.Parallel()
	var c Canvas
	inner := c.Clip(Rct(Pt(0, 0), Sz(50, 50))).Clip(Rct(Pt(25, 25), Sz(100, 100)))
	inner.HitPointer(Rct(Pt(0, 0), Sz(200, 200)), takesPointer{})
	inner.HitPointer(Rct(Pt(60, 60), Sz(10, 10)), takesPointer{})
	if len(c.hits) != 1 || c.hits[0].rect != Rct(Pt(25, 25), Sz(25, 25)) {
		t.Fatalf("hits = %+v, want one region trimmed to {25 25 25 25}", c.hits)
	}
}

func TestPhysicalGuardsEmptyAndNonFiniteAndHashableIDRejectsUncomparableInterface(t *testing.T) {
	t.Parallel()
	c := &Canvas{scale: 2}
	for _, r := range []Rect{
		Rct(Pt(10.3, 10.3), Sz(0, 0)),
		Rct(Pt(10, 10), Sz(-5, 10)),
		Rct(Pt(math.NaN(), 0), Sz(10, 10)),
		Rct(Pt(0, 0), Sz(math.Inf(1), 10)),
	} {
		if got := c.physical(r); !got.Empty() {
			t.Fatalf("physical(%+v) = %v, want empty", r, got)
		}
	}

	type idWrap struct{ V any }
	if isHashable(idWrap{V: []int{1}}) {
		t.Fatal("isHashable accepted struct containing slice inside interface")
	}
	if !isHashable(idWrap{V: "ok"}) {
		t.Fatal("isHashable rejected struct containing string inside interface")
	}
}

func TestHitRegionDoesNotMergeAcrossFocusScopesAndKeysSinceIncludesMergedKey(t *testing.T) {
	t.Parallel()
	r := Rct(Pt(10, 10), Sz(80, 40))

	// A FocusTrap key region sharing the exact Rect of an outer HitPointer must
	// not merge into the outer unscoped region, or the focus trap loses its scope.
	var c Canvas
	var escaped int
	kh := &shortcutKeeper{}
	c.HitPointer(r, takesPointer{})
	c.FocusTrap("trap", func() { escaped++ }, func(dst *Canvas) {
		dst.HitKey(r, kh)
	})
	if len(c.hits) != 2 {
		t.Fatalf("hits = %d, want 2 (must not merge across focus scopes)", len(c.hits))
	}
	if c.hits[0].scope != nil || c.hits[1].scope == nil {
		t.Fatalf("scopes = (%v, %v), want (nil, non-nil)", c.hits[0].scope, c.hits[1].scope)
	}
	var in inputState
	in.setRegions(c.hits, c.withins, c.found)
	if in.activeScope() == nil {
		t.Fatal("activeScope() = nil, want active focus trap")
	}
	in.dispatch(frameInput{keys: []KeyboardKey{KeyEscape}})
	if escaped != 1 {
		t.Fatalf("trap escape count = %d, want 1", escaped)
	}

	// Within the same scope, a child HitKey merging into a container's HitPointer
	// at the exact same Rect must still be returned by KeysSince(mark).
	c.nextFrame()
	c.hits = c.hits[:0]
	c.HitPointer(r, takesPointer{})
	mark := c.HitMark()
	c.HitKey(r, kh)
	got := c.KeysSince(mark, nil)
	if len(got) != 1 || got[0] != kh {
		t.Fatalf("KeysSince(mark) = %v, want [%v]", got, kh)
	}
}

// BUG-33: hitRegion.samePlace must not merge regions that clip to the same
// window rect but differ in full, local, near, origin, or group.
func TestHitRegionSamePlaceChecksFullLocalNearOriginGroup(t *testing.T) {
	t.Parallel()
	clipRect := Rct(Pt(0, 0), Sz(100, 50))
	g1, g2 := new(int), new(int)

	// Different full rects clipped to the same window rect (e.g. scroll viewport vs scrolled child).
	var c Canvas
	cl := c.Clip(clipRect)
	cl.HitPointer(clipRect, takesPointer{})
	cl.HitKey(Rct(Pt(0, -20), Sz(100, 200)), &shortcutKeeper{})
	if len(c.hits) != 2 {
		t.Fatalf("different full rects merged: hits=%d, want 2", len(c.hits))
	}

	// Different groups at identical rect must not merge.
	c = Canvas{}
	c.Group(g1, func() { c.HitPointer(clipRect, takesPointer{}) })
	c.Group(g2, func() { c.HitKey(clipRect, &shortcutKeeper{}) })
	if len(c.hits) != 2 {
		t.Fatalf("different groups merged: hits=%d, want 2", len(c.hits))
	}
	if c.hits[0].group != g1 || c.hits[1].group != g2 {
		t.Fatalf("groups corrupted: got (%v, %v)", c.hits[0].group, c.hits[1].group)
	}

	// Identical group, full, local, near, origin still merge cleanly.
	c = Canvas{}
	c.Group(g1, func() {
		c.HitPointer(clipRect, takesPointer{})
		c.HitKey(clipRect, &shortcutKeeper{})
	})
	if len(c.hits) != 1 || c.hits[0].group != g1 {
		t.Fatalf("matching regions failed to merge: hits=%d group=%v", len(c.hits), c.hits[0].group)
	}

	// Direct samePlace check on local, near, origin.
	base := hitRegion{rect: clipRect, full: clipRect, local: clipRect, origin: Pt(1, 2), group: g1}
	for name, diff := range map[string]hitRegion{
		"local":  {rect: clipRect, full: clipRect, local: Rct(Pt(5, 5), Sz(10, 10)), origin: Pt(1, 2), group: g1},
		"near":   {rect: clipRect, full: clipRect, local: clipRect, near: Rct(Pt(0, 0), Sz(5, 5)), origin: Pt(1, 2), group: g1},
		"origin": {rect: clipRect, full: clipRect, local: clipRect, origin: Pt(9, 9), group: g1},
	} {
		if base.samePlace(&diff) {
			t.Fatalf("samePlace returned true despite different %s", name)
		}
	}
}

// PERF-14: hitRegion.contains short-circuits empty reach and preserves reach
// hits in both window and transformed spaces.
func TestHitRegionContainsShortCircuitAndReach(t *testing.T) {
	t.Parallel()
	r := hitRegion{rect: Rct(Pt(10, 10), Sz(20, 20))}
	if !r.contains(Pt(15, 15)) || r.contains(Pt(5, 5)) {
		t.Fatal("plain hitRegion.contains mismatch")
	}
	r.reach = Rct(Pt(0, 0), Sz(40, 40))
	if !r.contains(Pt(5, 5)) || r.contains(Pt(50, 50)) {
		t.Fatal("reach hitRegion.contains mismatch")
	}
}

// BUG-49: resetTreePass during retryPaint must preserve pre-pass focusRequest
// and restore any FocusRef.pending consumed during pass 1.
func TestResetTreePassPreservesFocusRequestAndFocusRef(t *testing.T) {
	t.Parallel()
	khPre := &shortcutKeeper{}
	khRef := &shortcutKeeper{}

	// 1. Pre-pass focusRequest survives resetTreePass.
	c := &Canvas{}
	f := c.fs()
	f.focusRequest = khPre
	f.beginPass(nil)
	f.resetTreePass(c, false)
	if f.focusRequest != khPre {
		t.Fatalf("pre-pass focusRequest lost on resetTreePass: got %v, want %v", f.focusRequest, khPre)
	}
	f.endPass()

	// 2. FocusRef.pending consumed on pass 1 is restored on resetTreePass so pass 2 claims focus.
	var ref FocusRef
	child := FromFuncs(
		func(cs Constraints, _ Env) Size { return cs.Max() },
		func(dst *Canvas, r Rect) { dst.HitKey(r, khRef) },
	)
	wrapped := ref.Attach(child)
	ref.Focus()

	c = &Canvas{}
	f = c.fs()
	f.focusRequest = khPre
	f.beginPass(nil)
	// Pass 1 consumes ref.pending and overwrites focusRequest with khRef.
	c.Paint(wrapped, Rct(Pt(0, 0), Sz(50, 50)))
	if ref.pending {
		t.Fatal("expected pass 1 to consume ref.pending")
	}
	if f.focusRequest != khRef {
		t.Fatalf("pass 1 focusRequest = %v, want %v", f.focusRequest, khRef)
	}
	// Retry pass resets tree pass: pre-pass focusRequest AND ref.pending must both be restored.
	f.resetTreePass(c, false)
	if !ref.pending {
		t.Fatal("resetTreePass did not restore consumed FocusRef.pending")
	}
	if f.focusRequest != khPre {
		t.Fatalf("resetTreePass focusRequest = %v, want pre-pass %v", f.focusRequest, khPre)
	}
	// Pass 2 re-claims focus cleanly.
	c.Paint(wrapped, Rct(Pt(0, 0), Sz(50, 50)))
	if ref.pending || f.focusRequest != khRef {
		t.Fatalf("pass 2 after retry: pending=%v focusRequest=%v, want false & %v", ref.pending, f.focusRequest, khRef)
	}
	f.endPass()
}
func (paintFunc) GGUIWidget(widgetseal.Token) {}
