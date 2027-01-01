package ggui

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
)

// clickAt presses and releases the left button at p.
func clickAt(in *inputState, p Point) {
	in.dispatch(frameInput{pos: p, down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: p, up: []MouseButton{MouseButtonLeft}})
}

// paintFrame lays out and paints w into a fresh region list, the way App
// does once per frame, and points in at it.
func paintFrame(in *inputState, w Widget, size Size) {
	c := withPrev(in.regions)
	c.Paint(w, Rct(Pt(0, 0), MeasureWidget(w, Tight(size), Env{})))
	in.regions, in.withins = c.fs().hits, c.fs().withins
}

func TestTapFiresOnDownAndUpInside(t *testing.T) {
	t.Parallel()
	taps := 0
	w := column(sized(50, 50), tapped(sized(50, 50), func() { taps++ }))
	var in inputState
	paintFrame(&in, w, Sz(50, 100))

	inside, outside := Pt(10, 75), Pt(10, 25)
	in.dispatch(frameInput{pos: inside, down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: inside, up: []MouseButton{MouseButtonLeft}})
	if taps != 1 {
		t.Fatalf("taps = %d after down+up inside, want 1", taps)
	}
	in.dispatch(frameInput{pos: inside, down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: outside, up: []MouseButton{MouseButtonLeft}})
	if taps != 1 {
		t.Fatalf("taps = %d after releasing outside, want still 1", taps)
	}
	in.dispatch(frameInput{pos: outside, down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: outside, up: []MouseButton{MouseButtonLeft}})
	if taps != 1 {
		t.Fatalf("taps = %d after clicking the plain box, want still 1", taps)
	}
}

func TestTapSurvivesRebuildBetweenDownAndUp(t *testing.T) {
	t.Parallel()
	taps := 0
	build := func() Widget { return tapped(sized(50, 50), func() { taps++ }) }
	var in inputState
	paintFrame(&in, build(), Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(5, 5), down: []MouseButton{MouseButtonLeft}})
	paintFrame(&in, build(), Sz(50, 50)) // state changed, tree rebuilt
	in.dispatch(frameInput{pos: Pt(5, 5), up: []MouseButton{MouseButtonLeft}})
	if taps != 1 {
		t.Fatalf("taps = %d, want 1 delivered to the rebuilt widget", taps)
	}
}

func TestTopmostRegionWins(t *testing.T) {
	t.Parallel()
	var outer, inner int
	w := tapped(padded(tapped(sized(20, 20), func() { inner++ }), 10), func() { outer++ })
	var in inputState
	paintFrame(&in, w, Sz(40, 40))
	click := func(p Point) {
		in.dispatch(frameInput{pos: p, down: []MouseButton{MouseButtonLeft}})
		in.dispatch(frameInput{pos: p, up: []MouseButton{MouseButtonLeft}})
	}
	click(Pt(20, 20))
	click(Pt(2, 2))
	if inner != 1 || outer != 1 {
		t.Fatalf("inner = %d, outer = %d; want 1 and 1", inner, outer)
	}
}

func TestHoverEnterAndExit(t *testing.T) {
	t.Parallel()
	var log []bool
	w := onPointer(sized(50, 50), func(ev PointerEvent) bool {
		switch ev.Kind {
		case PointerEnter:
			log = append(log, true)
		case PointerExit:
			log = append(log, false)
		}
		return true
	})
	var in inputState
	paintFrame(&in, w, Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10)})
	in.dispatch(frameInput{pos: Pt(20, 20)})
	in.dispatch(frameInput{pos: Pt(80, 80)})
	if len(log) != 2 || !log[0] || log[1] {
		t.Fatalf("hover log = %v, want [true false]", log)
	}
}

func TestUnhandledEventsFallThrough(t *testing.T) {
	t.Parallel()
	var scrolled Point
	taps := false
	w := onPointer(tapped(sized(50, 50), func() { taps = true }), func(ev PointerEvent) bool {
		if ev.Kind == PointerScroll {
			scrolled = ev.Scroll
			return true
		}
		return false
	})
	var in inputState
	paintFrame(&in, w, Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10), wheel: Pt(0, -3)})
	if scrolled != (Point{X: 0, Y: -3}) {
		t.Fatalf("scroll reached %v, want {0 -3} through the tap region", scrolled)
	}
	if taps {
		t.Fatal("scrolling tapped")
	}
}

func TestFocusRoutesKeys(t *testing.T) {
	t.Parallel()
	var keys []KeyboardKey
	var typed string
	var focus []bool
	w := row(
		onKey(sized(50, 50), func(ev KeyEvent) {
			switch ev.Kind {
			case KeyPress:
				keys = append(keys, ev.Key)
			case KeyText:
				typed += ev.Text
			case KeyFocus, KeyBlur:
				focus = append(focus, ev.Kind == KeyFocus)
			}
		}),
		sized(50, 50),
	)
	var in inputState
	paintFrame(&in, w, Sz(100, 50))

	in.dispatch(frameInput{pos: Pt(10, 10), keys: []KeyboardKey{KeyA}})
	if len(keys) != 0 {
		t.Fatal("keys delivered before any click")
	}
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: Pt(10, 10), keys: []KeyboardKey{KeyA}, text: "a"})
	if len(keys) != 1 || keys[0] != KeyA || typed != "a" {
		t.Fatalf("keys = %v, typed = %q; want [KeyA] and \"a\"", keys, typed)
	}
	in.dispatch(frameInput{pos: Pt(75, 10), down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: Pt(75, 10), keys: []KeyboardKey{KeyB}})
	if len(keys) != 1 {
		t.Fatalf("keys = %v, want none after clicking outside", keys)
	}
	if len(focus) != 2 || !focus[0] || focus[1] {
		t.Fatalf("focus log = %v, want [true false]", focus)
	}
}

func TestFocusLostWhenRegionDisappears(t *testing.T) {
	t.Parallel()
	blurred := false
	w := onKey(sized(50, 50), func(ev KeyEvent) {
		if ev.Kind == KeyFocus || ev.Kind == KeyBlur {
			blurred = ev.Kind == KeyBlur
		}
	})
	var in inputState
	paintFrame(&in, w, Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	paintFrame(&in, sized(50, 50), Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10)})
	if !blurred || in.focused != nil {
		t.Fatalf("blurred = %v, focused = %v; want blur and no focus", blurred, in.focused)
	}
}

func TestPressedRegionCapturesDragAndRelease(t *testing.T) {
	t.Parallel()
	var drags, ups int
	var last Point
	w := onPointer(sized(50, 50), func(ev PointerEvent) bool {
		switch ev.Kind {
		case PointerDrag:
			drags++
			last = ev.Pos
		case PointerUp:
			ups++
		}
		return ev.Kind == PointerDown || ev.Kind == PointerUp || ev.Kind == PointerDrag
	})
	var in inputState
	paintFrame(&in, w, Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: Pt(200, 200)})
	in.dispatch(frameInput{pos: Pt(300, 300)})
	in.dispatch(frameInput{pos: Pt(300, 300), up: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: Pt(300, 300)})
	if drags != 2 || last != Pt(300, 300) || ups != 1 {
		t.Fatalf("drags = %d (last %v), ups = %d; want 2 drags outside and the release", drags, last, ups)
	}
}

func TestPointerAroundFocusSharesOneRegion(t *testing.T) {
	t.Parallel()
	taps := 0
	focused := false
	w := tapped(onKey(sized(50, 50), func(ev KeyEvent) {
		if ev.Kind == KeyFocus || ev.Kind == KeyBlur {
			focused = ev.Kind == KeyFocus
		}
	}), func() { taps++ })
	var in inputState
	paintFrame(&in, w, Sz(50, 50))
	if len(in.regions) != 1 {
		t.Fatalf("%d regions for one Rect, want 1 merged", len(in.regions))
	}
	in.dispatch(frameInput{pos: Pt(5, 5), down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: Pt(5, 5), up: []MouseButton{MouseButtonLeft}})
	if taps != 1 || !focused {
		t.Fatalf("taps = %d focused = %v", taps, focused)
	}
}

func TestCursorFollowsTopmostRegion(t *testing.T) {
	t.Parallel()
	w := stack(
		onPointer(sized(100, 100), takesNothing).withCursor(CursorShapeCrosshair),
		onPointer(sized(50, 50), takesNothing).withCursor(CursorShapeText),
	)
	var in inputState
	paintFrame(&in, w, Sz(100, 100))
	in.dispatch(frameInput{pos: Pt(25, 25)})
	if in.cursor != CursorShapeText {
		t.Fatalf("cursor = %v, want text from the top region", in.cursor)
	}
	in.dispatch(frameInput{pos: Pt(75, 75)})
	if in.cursor != CursorShapeCrosshair {
		t.Fatalf("cursor = %v, want crosshair", in.cursor)
	}
	in.dispatch(frameInput{pos: Pt(150, 150)})
	if in.cursor != CursorShapeDefault {
		t.Fatalf("cursor = %v outside, want default", in.cursor)
	}
}

func TestPressedRegionSurvivesBufferReuse(t *testing.T) {
	t.Parallel()
	var drags int
	drag := func(fn func()) Widget {
		return onPointer(sized(50, 50), func(ev PointerEvent) bool {
			if ev.Kind == PointerDrag {
				fn()
			}
			return ev.Kind == PointerDown || ev.Kind == PointerUp || ev.Kind == PointerDrag
		})
	}
	w := row(drag(func() { drags++ }), drag(func() { t.Fatal("drag went to the wrong region") }))
	var in inputState
	paintFrame(&in, w, Sz(100, 50))
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	// The runtime repaints into the same buffer; the pressed region must
	// not follow whatever lands at its old index.
	in.regions[0], in.regions[1] = in.regions[1], in.regions[0]
	in.dispatch(frameInput{pos: Pt(10, 10)})
	if drags != 1 {
		t.Fatalf("drags = %d, want 1 on the region that took the press", drags)
	}
}

func TestAdopterTakesOverAtTheSameRect(t *testing.T) {
	t.Parallel()
	build := func() *adopting { return &adopting{} }
	var in inputState
	first := build()
	paintFrame(&in, first, Sz(50, 50))
	first.n = 7
	second := build()
	paintFrame(&in, second, Sz(50, 50))
	if second.n != 7 || second.from != first {
		t.Fatalf("second adopted n = %d from %p, want 7 from the first", second.n, second.from)
	}
	third := build()
	paintFrame(&in, padded(third, 10), Sz(70, 70)) // a different Rect: nothing to adopt
	if third.from != nil {
		t.Fatal("adopted across different Rects")
	}
}

// adopting is a 50x50 pointer region that carries n across rebuilds.
type adopting struct {
	widgetseal.Impl
	n    int
	from *adopting
}

func (a *adopting) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(50, 50)) }
func (a *adopting) Paint(dst *Canvas, r Rect)        { dst.HitPointer(r, a) }
func (a *adopting) HandlePointer(PointerEvent) bool  { return true }
func (a *adopting) Adopt(prev any) {
	if p, ok := prev.(*adopting); ok {
		a.n, a.from = p.n, p
	}
}

func TestModsCmdIsPlatformSpecific(t *testing.T) {
	t.Parallel()
	m := Mods{Meta: true}
	if m.Cmd() != (runtime.GOOS == "darwin") {
		t.Fatalf("Meta counts as Cmd = %v on %s", m.Cmd(), runtime.GOOS)
	}
}

// keyed is a 50x50 focusable region that records focus events.
type keyed struct {
	widgetseal.Impl
	log *[]string
	id  string
}

func (k *keyed) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(50, 50)) }
func (k *keyed) Paint(dst *Canvas, r Rect)        { dst.HitKey(r, k) }
func (k *keyed) HandleKey(ev KeyEvent) {
	switch ev.Kind {
	case KeyFocus:
		*k.log = append(*k.log, k.id+xutil.Pick(ev.Key == KeyTab, "+tab", ""))
	case KeyBlur:
		*k.log = append(*k.log, "-"+k.id)
	case KeyPress:
		*k.log = append(*k.log, k.id+":"+ev.Key.String())
	}
}

func TestTabMovesFocusInPaintOrder(t *testing.T) {
	t.Parallel()
	var log []string
	w := row(&keyed{log: &log, id: "a"}, sized(50, 50), &keyed{log: &log, id: "b"}, &keyed{log: &log, id: "c"})
	var in inputState
	paintFrame(&in, w, Sz(200, 50))
	tab := func(shift bool) { in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}, mods: Mods{Shift: shift}}) }
	tab(false)
	tab(false)
	tab(false)
	tab(false) // wraps
	tab(true)  // back
	want := []string{"a+tab", "-a", "b+tab", "-b", "c+tab", "-c", "a+tab", "-a", "c+tab"}
	if fmt.Sprint(log) != fmt.Sprint(want) {
		t.Fatalf("focus log = %v\nwant %v", log, want)
	}
	log = nil
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab, KeyA}})
	if fmt.Sprint(log) != fmt.Sprint([]string{"-c", "a+tab", "a:A"}) {
		t.Fatalf("Tab must move focus and be withheld, other keys delivered: %v", log)
	}
	clickAt(&in, Pt(125, 25))
	if log[len(log)-1] != "b" {
		t.Fatalf("mouse focus must not carry the tab mark: %v", log)
	}
}

// claimer is a keyed region that claims Tab and Ctrl chords, as a terminal
// does.
type claimer struct{ keyed }

func (k *claimer) Paint(dst *Canvas, r Rect) { dst.HitKey(r, k) }
func (k *claimer) ClaimsChord(ev KeyEvent) bool {
	return ev.Key == KeyTab || ev.Mods.Ctrl
}

func TestClaimedChordsSkipRuntimeBindings(t *testing.T) {
	t.Parallel()
	var log []string
	w := row(&claimer{keyed{log: &log, id: "term"}}, &keyed{log: &log, id: "b"})
	var in inputState
	paintFrame(&in, w, Sz(100, 50))
	hooked := 0
	removeHook := in.shortcuts.add(func(ev KeyEvent) bool { hooked++; return true })
	clickAt(&in, Pt(25, 25))
	log = nil
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}})
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}, mods: Mods{Shift: true}})
	in.dispatch(frameInput{keys: []KeyboardKey{KeyC}, mods: Mods{Ctrl: true}})
	if want := []string{"term:Tab", "term:Tab", "term:C"}; fmt.Sprint(log) != fmt.Sprint(want) {
		t.Fatalf("log = %v, want the claimed chords delivered and focus kept: %v", log, want)
	}
	if hooked != 0 {
		t.Fatalf("an OnKey hook saw %d claimed chords", hooked)
	}
	// An unclaimed key still goes to the hook first.
	in.dispatch(frameInput{keys: []KeyboardKey{KeyA}})
	if hooked != 1 {
		t.Fatalf("hook ran %d times for an unclaimed key, want 1", hooked)
	}
	// Focus elsewhere: Tab moves focus as usual, including onto the claimer.
	clickAt(&in, Pt(75, 25))
	log = nil
	removeHook()
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}})
	if want := []string{"-b", "term+tab"}; fmt.Sprint(log) != fmt.Sprint(want) {
		t.Fatalf("log = %v, want %v", log, want)
	}
}

func TestTabTellsApartRegionsSharingARect(t *testing.T) {
	t.Parallel()
	var log []string
	w := stack(&keyed{log: &log, id: "a"}, &keyed{log: &log, id: "b"})
	var in inputState
	paintFrame(&in, w, Sz(50, 50))
	for range 3 {
		in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}})
	}
	want := []string{"a+tab", "-a", "b+tab", "-b", "a+tab"}
	if fmt.Sprint(log) != fmt.Sprint(want) {
		t.Fatalf("focus log = %v\nwant %v", log, want)
	}
}

func TestOnKeyRunsBeforeTheFocusedWidgetAndCanConsume(t *testing.T) {
	t.Parallel()
	var log []string
	w := &keyed{log: &log, id: "a"}
	p := NewProbe(w, Sz(50, 50))
	p.Click(Pt(10, 10))
	seen := 0
	p.OnKey(func(ev KeyEvent) bool { seen++; return ev.Key == KeyF1 })
	p.Type(Mods{}, KeyF1, KeyA)
	if seen != 2 {
		t.Fatalf("shortcut saw %d keys, want 2", seen)
	}
	log = log[len(log):]
	p.Type(Mods{}, KeyF1)
	if len(log) != 0 {
		t.Fatalf("widget got %v for a consumed key, want nothing", log)
	}
}

// roving is a keyed region that is a Tab stop only when stop says so.
type roving struct {
	keyed
	stop bool
}

func (r *roving) Paint(dst *Canvas, rc Rect) { dst.HitKey(rc, r) }
func (r *roving) TabStop() bool              { return r.stop }

func TestTabSkipsWhatIsNotATabStop(t *testing.T) {
	t.Parallel()
	var log []string
	w := row(&keyed{log: &log, id: "a"}, &roving{keyed{log: &log, id: "b"}, false}, &roving{keyed{log: &log, id: "c"}, true})
	var in inputState
	paintFrame(&in, w, Sz(200, 50))
	for range 3 {
		in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}})
	}
	want := []string{"a+tab", "-a", "c+tab", "-c", "a+tab"}
	if fmt.Sprint(log) != fmt.Sprint(want) {
		t.Fatalf("focus log = %v\nwant %v", log, want)
	}
	log = nil
	clickAt(&in, Pt(75, 25))
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}})
	if fmt.Sprint(log) != fmt.Sprint([]string{"-a", "b", "-b", "c+tab"}) {
		t.Fatalf("a click must still reach a region off the Tab order, and Tab leave it: %v", log)
	}
}

// hoverBox is a 50x50 control that tracks its hover and carries it across a
// rebuild, as Interactive does.
type hoverBox struct {
	widgetseal.Impl
	id      string
	hovered bool
}

func (h *hoverBox) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(50, 50)) }
func (h *hoverBox) Paint(dst *Canvas, r Rect)        { dst.HitPointer(r, h) }
func (h *hoverBox) HitID() any                       { return h.id }
func (h *hoverBox) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerEnter, PointerMove:
		h.hovered = true
	case PointerExit:
		h.hovered = false
	}
	return true
}
func (h *hoverBox) Adopt(prev any) {
	if p, ok := prev.(*hoverBox); ok {
		h.hovered = p.hovered
	}
}

// A control rebuilt while hovered, as a tap that changes what is shown
// rebuilds it, takes the exit when the pointer leaves: the exit goes to the
// one holding the region, not to the one that was entered.
func TestHoverExitReachesARebuiltControl(t *testing.T) {
	t.Parallel()
	gen := State(0)
	var a *hoverBox
	p := ProbeBuilder(func() Widget {
		return Reactive(func() Widget {
			_ = reactive.Get(gen)
			a = &hoverBox{id: "a"}
			return column(a, &hoverBox{id: "b"})
		})
	}, Sz(50, 100))
	defer p.Close()
	p.Move(Pt(25, 25))
	reactive.Set(gen, 1) // rebuilt under the pointer
	p.Frame()
	if !a.hovered {
		t.Fatal("the rebuilt control did not take over the hover")
	}
	p.Move(Pt(25, 75))
	if a.hovered {
		t.Fatal("the rebuilt control is still hovered after the pointer left it")
	}
}

// modsBox records the keys held as the pointer moves over it.
type modsBox struct {
	widgetseal.Impl
	mods Mods
}

func (b *modsBox) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(50, 50)) }
func (b *modsBox) Paint(dst *Canvas, r Rect)        { dst.HitPointer(r, b) }
func (b *modsBox) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerMove {
		b.mods = ev.Mods
	}
	return true
}

// A move says which keys are held, as ⌘ over a link that follows on click.
func TestPointerMoveCarriesTheHeldKeys(t *testing.T) {
	t.Parallel()
	b := &modsBox{}
	p := NewProbe(b, Sz(50, 50))
	defer p.Close()
	p.MoveWith(Pt(10, 10), Mods{Meta: true})
	if !b.mods.Meta {
		t.Fatal("the move did not say ⌘ was held")
	}
	p.Move(Pt(12, 10))
	if b.mods.Meta {
		t.Fatal("⌘ still held after it was let go")
	}
}

// A region that changes its cursor over the input of a frame shows the new
// one once that frame is painted, not at the next event: a key held over a
// link is not followed by a move to show the hand.
func TestCursorFollowsTheFramePainted(t *testing.T) {
	held := State(false)
	w := Reactive(func() Widget {
		shape := CursorShapeText
		if reactive.Get(held) {
			shape = CursorShapePointer
		}
		return onPointer(sized(100, 100), func(ev PointerEvent) bool {
			if ev.Kind == PointerMove {
				reactive.Set(held, ev.Mods.Shift)
			}
			return true
		}).withCursor(shape)
	})
	p := NewProbe(w, Sz(100, 100))
	defer p.Close()
	p.Move(Pt(50, 50))
	p.Frame()
	if p.Cursor() != CursorShapeText {
		t.Fatalf("cursor %v, want text", p.Cursor())
	}
	p.MoveWith(Pt(50, 50), Mods{Shift: true})
	p.Frame()
	if p.Cursor() != CursorShapePointer {
		t.Fatalf("cursor %v after the frame, want the hand", p.Cursor())
	}
}

func TestARebuiltRegionIsToldItIsHovered(t *testing.T) {
	t.Parallel()
	var was, now []bool
	var in inputState
	hover := func(log *[]bool) Widget {
		return onPointer(sized(50, 50), func(ev PointerEvent) bool {
			switch ev.Kind {
			case PointerEnter:
				*log = append(*log, true)
			case PointerExit:
				*log = append(*log, false)
			}
			return true
		})
	}
	paintFrame(&in, hover(&was), Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10)})
	// Rebuilt under the pointer, as a list redrawn for a change elsewhere
	// is: the new region holds a hover state of its own.
	paintFrame(&in, hover(&now), Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10)})
	in.dispatch(frameInput{pos: Pt(12, 12)})
	if len(now) != 1 || !now[0] {
		t.Fatalf("the rebuilt region heard %v of its hover, want [true]", now)
	}
	if len(was) != 1 || !was[0] {
		t.Fatalf("the region it replaced heard %v, want only its enter", was)
	}
	in.dispatch(frameInput{pos: Pt(80, 80)})
	if len(now) != 2 || now[1] {
		t.Fatalf("the rebuilt region heard %v as the pointer left, want [true false]", now)
	}
}

// releasing is a keyed region that is told of releases too.
type releasing struct{ keyed }

func (k *releasing) Paint(dst *Canvas, r Rect) { dst.HitKey(r, k) }
func (k *releasing) HandleKeyRelease(ev KeyEvent) {
	*k.log = append(*k.log, k.id+":-"+ev.Key.String())
}

func TestReleasesReachTheFocusedHandlerThatAsks(t *testing.T) {
	t.Parallel()
	var log []string
	w := row(&releasing{keyed{log: &log, id: "a"}}, &keyed{log: &log, id: "b"})
	var in inputState
	paintFrame(&in, w, Sz(100, 50))
	clickAt(&in, Pt(25, 25))
	log = nil
	in.dispatch(frameInput{keys: []KeyboardKey{KeyA}, released: []KeyboardKey{KeyA}})
	if want := []string{"a:A", "a:-A"}; fmt.Sprint(log) != fmt.Sprint(want) {
		t.Fatalf("log = %v, want %v: the release after the press", log, want)
	}
	clickAt(&in, Pt(75, 25))
	log = nil
	in.dispatch(frameInput{keys: []KeyboardKey{KeyB}, released: []KeyboardKey{KeyB}})
	if want := []string{"b:B"}; fmt.Sprint(log) != fmt.Sprint(want) {
		t.Fatalf("log = %v, want %v: a handler that does not ask hears no releases", log, want)
	}
}

func TestTouchTapAndCapturedDrag(t *testing.T) {
	t.Parallel()
	var touch touchInput
	var in inputState
	var taps, ups, drags int
	var released Point
	w := onPointer(sized(50, 50), func(ev PointerEvent) bool {
		switch ev.Kind {
		case PointerTap:
			taps++
		case PointerDrag:
			drags++
		case PointerUp:
			ups++
			released = ev.Pos
		}
		return ev.Kind != PointerMove && ev.Kind != PointerScroll
	})
	paintFrame(&in, w, Sz(50, 50))
	step := func(ids []ggwd.TouchID, pos Point) {
		f := frameInput{pos: Pt(999, 999)}
		touch.apply(&f, ids, func(ggwd.TouchID) Point { return pos })
		in.dispatch(f)
	}
	step([]ggwd.TouchID{0}, Pt(10, 10))
	step(nil, Point{})
	if taps != 1 || ups != 1 || released != Pt(10, 10) {
		t.Fatalf("tap/release = %d/%d at %v", taps, ups, released)
	}
	step([]ggwd.TouchID{1}, Pt(10, 10))
	step([]ggwd.TouchID{1}, Pt(80, 80))
	step(nil, Point{})
	if taps != 1 || ups != 2 || drags != 1 || released != Pt(80, 80) || in.pressed != nil {
		t.Fatalf("captured drag: taps=%d ups=%d drags=%d release=%v", taps, ups, drags, released)
	}
}

func TestTouchKeepsPrimaryAndWaitsForRemainingFingers(t *testing.T) {
	t.Parallel()
	var touch touchInput
	position := func(id ggwd.TouchID) Point { return Pt(float64(id), 10) }
	step := func(ids ...ggwd.TouchID) frameInput {
		f := frameInput{down: []MouseButton{MouseButtonRight}}
		touch.apply(&f, ids, position)
		return f
	}
	step(1)
	if f := step(2, 1); f.pos != position(1) || len(f.down) != 0 {
		t.Fatalf("second finger changed primary: %+v", f)
	}
	if f := step(2); len(f.up) != 1 || f.pos != position(1) {
		t.Fatalf("missing primary release: %+v", f)
	}
	if f := step(2); len(f.down) != 0 || len(f.up) != 0 {
		t.Fatalf("remaining finger started a new press: %+v", f)
	}
	step()
	if f := step(3); len(f.down) != 1 || f.down[0] != MouseButtonLeft || f.pos != position(3) {
		t.Fatalf("new gesture failed: %+v", f)
	}
}

func TestTouchPanScrollsAndCancelsTap(t *testing.T) {
	t.Parallel()
	var in inputState
	var touch touchInput
	var taps, ups, cancels int
	child := onPointer(sized(100, 400), func(ev PointerEvent) bool {
		switch ev.Kind {
		case PointerTap:
			taps++
		case PointerUp:
			ups++
		case PointerCancel:
			cancels++
		}
		return ev.Kind == PointerDown || ev.Kind == PointerUp || ev.Kind == PointerTap
	})
	s := &scroller{child: child}
	step := func(held bool, p Point) {
		paintFrame(&in, s, Sz(100, 100))
		var ids []ggwd.TouchID
		if held {
			ids = []ggwd.TouchID{1}
		}
		f := frameInput{}
		touch.apply(&f, ids, func(ggwd.TouchID) Point { return p })
		in.dispatch(f)
	}
	step(true, Pt(50, 80))
	step(true, Pt(50, 77))
	if s.offset != 0 {
		t.Fatal("small tap jitter scrolled")
	}
	step(false, Point{})
	if taps != 1 {
		t.Fatal("tap with jitter was lost")
	}
	step(true, Pt(50, 80))
	step(true, Pt(50, 60))
	if s.offset != 20 {
		t.Fatalf("offset = %v, want 20 logical pixels", s.offset)
	}
	step(true, Pt(50, -10))
	if s.offset != 90 {
		t.Fatalf("captured offset = %v, want 90", s.offset)
	}
	step(false, Point{})
	if taps != 1 || ups != 1 || cancels != 1 || in.canceledBtns != 0 || in.pressed != nil || in.touchPan.Panning {
		t.Fatalf("pan did not cancel press: taps=%d ups=%d cancels=%d", taps, ups, cancels)
	}
}

func TestHorizontalTouchDragDoesNotScrollVerticalList(t *testing.T) {
	t.Parallel()
	var in inputState
	drags := 0
	s := &scroller{child: onPointer(sized(100, 400), func(ev PointerEvent) bool {
		if ev.Kind == PointerDrag {
			drags++
		}
		return ev.Kind == PointerDown || ev.Kind == PointerUp || ev.Kind == PointerDrag
	})}
	paintFrame(&in, s, Sz(100, 100))
	in.dispatch(frameInput{touch: true, pos: Pt(10, 50), down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{touch: true, pos: Pt(40, 51)})
	if s.offset != 0 || drags != 1 || in.touchPan.Panning {
		t.Fatalf("horizontal drag stolen: offset=%v drags=%d", s.offset, drags)
	}
}

type touchDragControl struct{ *pointed }

func (*touchDragControl) CaptureTouchDrag() bool { return true }
func (w *touchDragControl) Paint(dst *Canvas, r Rect) {
	dst.HitPointer(r, w)
	dst.Paint(w.child, r)
}

func TestTouchCapturedControlDoesNotPanParent(t *testing.T) {
	t.Parallel()
	var in inputState
	drags, ups := 0, 0
	control := &touchDragControl{onPointer(sized(100, 400), func(ev PointerEvent) bool {
		switch ev.Kind {
		case PointerDrag:
			drags++
		case PointerUp:
			ups++
		}
		return ev.Kind == PointerDown || ev.Kind == PointerUp || ev.Kind == PointerDrag
	})}
	s := &scroller{child: control}
	paintFrame(&in, s, Sz(100, 100))
	in.dispatch(frameInput{touch: true, pos: Pt(50, 80), down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{touch: true, pos: Pt(50, 40)})
	in.dispatch(frameInput{touch: true, pos: Pt(50, -20)})
	in.dispatch(frameInput{touch: true, pos: Pt(50, -20), up: []MouseButton{MouseButtonLeft}})
	if drags != 2 || ups != 1 || in.pressed != nil {
		t.Fatalf("lost captured drag: drags=%d ups=%d pressed=%v", drags, ups, in.pressed)
	}
	if s.offset != 0 || in.touchPan.Panning || in.touchMotion.target != nil {
		t.Fatalf("captured control started scrolling: offset=%v", s.offset)
	}
}

func TestTouchFlingSpeedHoldAndInterruption(t *testing.T) {
	t.Parallel()
	run := func(speed float64, hold bool, interrupt bool) float64 {
		var in inputState
		now := time.Unix(100, 0)
		restore := SetClock(func() time.Time { return now })
		defer restore()
		s := &scroller{child: sized(100, 10000)}
		paintFrame(&in, s, Sz(100, 100))
		p := Pt(50, 80)
		in.dispatch(frameInput{touch: true, pos: p, down: []MouseButton{MouseButtonLeft}})
		for range 10 {
			now = now.Add(16 * time.Millisecond)
			p.Y -= speed * .016
			in.dispatch(frameInput{touch: true, pos: p})
		}
		if hold {
			for range 30 {
				now = now.Add(16 * time.Millisecond)
				in.dispatch(frameInput{touch: true, pos: p})
			}
		}
		now = now.Add(16 * time.Millisecond)
		in.dispatch(frameInput{touch: true, pos: p, up: []MouseButton{MouseButtonLeft}})
		before := s.offset
		if interrupt {
			now = now.Add(16 * time.Millisecond)
			in.dispatch(frameInput{touch: true, pos: Pt(50, 50), down: []MouseButton{MouseButtonLeft}})
		}
		for range 180 {
			now = now.Add(16 * time.Millisecond)
			in.dispatch(frameInput{})
		}
		if in.touchMotion.target != nil {
			t.Fatal("fling never settled")
		}
		return s.offset - before
	}
	slow, fast := run(200, false, false), run(1000, false, false)
	t.Logf("released travel: slow=%.1fpx fast=%.1fpx", slow, fast)
	if slow <= 0 || fast < slow*4 || fast < 250 {
		t.Fatalf("fling distance does not follow speed: slow=%v fast=%v", slow, fast)
	}
	if d := run(1000, true, false); d != 0 {
		t.Fatalf("holding before release still flings: %v", d)
	}
	if d := run(1000, false, true); d != 0 {
		t.Fatalf("new touch did not stop inertia: %v", d)
	}
}

func TestTouchMomentumFrameRateAndBounds(t *testing.T) {
	t.Parallel()
	run := func(step time.Duration, height float64) (float64, bool) {
		var in inputState
		s := &scroller{child: sized(100, height)}
		paintFrame(&in, s, Sz(100, 100))
		target := in.topmost(func(r *hitRegion) bool { return r.pointer == s })
		now := time.Unix(100, 0)
		in.touchMotion = touchMotion{target: keep(target), Last: now, Velocity: Pt(0, -1000)}
		for elapsed := time.Duration(0); elapsed < time.Second; elapsed += step {
			now = now.Add(step)
			in.stepTouchMomentum(now)
		}
		return s.offset, in.touchMotion.target != nil
	}
	a, _ := run(10*time.Millisecond, 10000)
	b, _ := run(20*time.Millisecond, 10000)
	if math.Abs(a-b) > 1e-8 {
		t.Fatalf("frame-dependent distance: %v vs %v", a, b)
	}
	if d, active := run(10*time.Millisecond, 150); d != 50 || active {
		t.Fatalf("did not stop at edge: %v active=%v", d, active)
	}
}

func TestTouchMomentumStopsOnPauseOrMissingTarget(t *testing.T) {
	t.Parallel()
	for _, missing := range []bool{false, true} {
		var in inputState
		s := &scroller{child: sized(100, 1000)}
		paintFrame(&in, s, Sz(100, 100))
		target := in.topmost(func(r *hitRegion) bool { return r.pointer == s })
		now := time.Unix(100, 0)
		in.touchMotion = touchMotion{target: keep(target), Last: now, Velocity: Pt(0, -1000)}
		dt := time.Second
		if missing {
			in.regions = nil
			dt = 16 * time.Millisecond
		}
		in.stepTouchMomentum(now.Add(dt))
		if s.offset != 0 || in.touchMotion.target != nil {
			t.Fatal("stale fling continued")
		}
	}
}

func TestParseChord(t *testing.T) {
	t.Parallel()
	cases := map[string]Chord{
		"cmd+s":        {Key: KeyS, Cmd: true},
		"Ctrl+Shift+Z": {Key: KeyZ, Mods: Mods{Ctrl: true, Shift: true}},
		"escape":       {Key: KeyEscape},
		"alt+enter":    {Key: KeyEnter, Mods: Mods{Alt: true}},
		"up":           {Key: KeyArrowUp},
		"f1":           {Key: KeyF1},
	}
	for in, want := range cases {
		got, err := ParseChord(in)
		if err != nil || got != want {
			t.Errorf("ParseChord(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "ctrl+", "bogus", "s+ctrl"} {
		if _, err := ParseChord(bad); err == nil {
			t.Errorf("ParseChord(%q) accepted", bad)
		}
	}
	if s := MustChord("ctrl+shift+z").String(); s != "ctrl+shift+z" {
		t.Fatalf("String = %q", s)
	}
}

func TestKeyEventIs(t *testing.T) {
	t.Parallel()
	ev := KeyEvent{Kind: KeyPress, Key: KeyS, Mods: Mods{Ctrl: true}}
	if !ev.Is(MustChord("ctrl+s")) || ev.Is(MustChord("ctrl+shift+s")) || ev.Is(MustChord("s")) {
		t.Fatal("ctrl+s matched wrongly")
	}
	if (KeyEvent{Kind: KeyFocus, Key: KeyS, Mods: Mods{Ctrl: true}}).Is(MustChord("ctrl+s")) {
		t.Fatal("a focus event is not a press")
	}
}

// spaceEater is a focusable region that consumes Space.
type spaceEater struct {
	focusable
	seen []KeyboardKey
}

func (e *spaceEater) HandleKey(ev KeyEvent) {
	if ev.Kind == KeyPress {
		e.seen = append(e.seen, ev.Key)
	}
}
func (e *spaceEater) ConsumesKey(ev KeyEvent) bool { return ev.Key == KeySpace }
func (e *spaceEater) Paint(dst *Canvas, r Rect)    { dst.HitKey(r, e) }

func TestShortcutsRunAroundTheFocusedWidget(t *testing.T) {
	t.Parallel()
	e := &spaceEater{child: sized(20, 20)}
	p := NewProbe(e, Sz(50, 50))
	defer p.Close()
	runs := map[string]int{}
	p.Shortcut("space", func() { runs["space"]++ })
	p.Shortcut("s", func() { runs["s"]++ })
	p.Shortcut("ctrl+s", func() { runs["ctrl+s"]++ })
	p.Type(Mods{}, KeySpace) // nothing focused: the bare key runs
	if runs["space"] != 1 {
		t.Fatalf("space ran %d times with nothing focused, want 1", runs["space"])
	}
	p.Click(Pt(5, 5))
	p.Type(Mods{}, KeySpace, KeyS)
	if runs["space"] != 1 || runs["s"] != 1 || len(e.seen) != 2 {
		t.Fatalf("space %d s %d, widget saw %v; want the widget to keep Space and s to run after it", runs["space"], runs["s"], e.seen)
	}
	p.Type(Mods{Ctrl: true}, KeyS)
	if runs["ctrl+s"] != 1 || len(e.seen) != 2 {
		t.Fatalf("ctrl+s ran %d, widget saw %v; a modified chord goes before the widget", runs["ctrl+s"], e.seen)
	}
	p.Shortcut("space", func() { runs["excl"]++ }).Exclusive()
	p.Type(Mods{}, KeySpace)
	if runs["excl"] != 1 || len(e.seen) != 2 {
		t.Fatalf("exclusive ran %d, widget saw %v; want it to take the key", runs["excl"], e.seen)
	}
}

// PaintFocus tells the widget that painted the focused handler from one
// that only overlaps it: a badge floating over a focused editor, a parent
// around it.
func TestPaintFocusKnowsWhoPaintedTheFocus(t *testing.T) {
	t.Parallel()
	var inEditor, inBadge, inColumn bool
	tracked := func(w Widget, held *bool) Widget {
		return FromFuncs(
			func(c Constraints, env Env) Size { return MeasureWidget(w, c, env) },
			func(dst *Canvas, r Rect) { *held = dst.PaintFocus(w, r) },
		)
	}
	editor := onKey(sized(200, 100), nil)
	badge := sized(40, 20)
	p := NewProbe(tracked(stack(tracked(editor, &inEditor), padded(tracked(badge, &inBadge), 10.5, 3.3)), &inColumn), Sz(200, 100))
	defer p.Close()
	p.Frame()
	if inEditor || inBadge || inColumn {
		t.Fatalf("before any focus: editor %v, badge %v, around both %v", inEditor, inBadge, inColumn)
	}
	p.Click(Pt(150, 80))
	p.Frame()
	if !inEditor || inBadge || !inColumn {
		t.Fatalf("with the editor focused: editor %v, badge over it %v, around both %v; want true, false, true", inEditor, inBadge, inColumn)
	}
}

// FocusRef focuses the first focusable widget in what it is attached to,
// from posted work, and leaves focus alone when a trap it is outside is open
// or the widget has nothing to focus.
func TestFocusRefFocusesTheAttachedWidget(t *testing.T) {
	t.Parallel()
	var first, second, empty FocusRef
	dialog := State(false)
	p := ProbeBuilder(func() Widget {
		return column(
			first.Attach(onKey(sized(20, 20), nil)),
			second.Attach(row(sized(5, 5), onKey(sized(20, 20), nil), onKey(sized(20, 20), nil))),
			empty.Attach(sized(20, 20)),
			If(dialog, func() Widget { return &shortcutKeeper{trap: true} }),
		)
	}, Sz(200, 200))
	defer p.Close()
	focusedOnly := func(what string, want *FocusRef) {
		t.Helper()
		p.Frame() // runs the posted Focus and paints the request
		p.Frame() // paints with the focus in place
		for name, ref := range map[string]*FocusRef{"first": &first, "second": &second, "empty": &empty} {
			if ref.Focused() != (ref == want) {
				t.Fatalf("%s: %s.Focused() = %v", what, name, ref.Focused())
			}
		}
	}
	p.Frame()
	focusedOnly("at start", nil)
	p.Post(second.Focus)
	focusedOnly("second", &second)
	p.Post(first.Focus)
	focusedOnly("first", &first)
	p.Post(empty.Focus)
	focusedOnly("nothing to focus", &first)
	reactive.Set(dialog, true)
	p.Frame()
	p.Post(second.Focus)
	p.Frame()
	p.Frame()
	if second.Focused() {
		t.Fatal("Focus reached a widget behind an open dialog")
	}
}

// A widget rebuilt where the focused one was is still told it has focus.
func TestRebuiltFocusedWidgetIsToldItHasFocus(t *testing.T) {
	t.Parallel()
	var got []string
	gen := State(0)
	var ref FocusRef
	p := NewProbe(ref.Attach(View(gen, func(n int) Widget { return &keyLog{n: n, got: &got} })), Sz(100, 100))
	defer p.Close()
	p.Frame()
	p.Post(ref.Focus)
	p.Frame()
	reactive.Set(gen, 1)
	p.Type(Mods{}, KeyA)
	want := []string{"0 focus", "1 focus", "1 press"}
	if !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

type keyLog struct {
	widgetseal.Impl
	n   int
	got *[]string
}

func (k *keyLog) Layout(Constraints, Env) Size { return Sz(20, 20) }
func (k *keyLog) Paint(dst *Canvas, r Rect)    { dst.HitKey(r, k) }
func (k *keyLog) HandleKey(e KeyEvent) {
	kind := map[KeyKind]string{KeyFocus: "focus", KeyPress: "press", KeyBlur: "blur"}[e.Kind]
	*k.got = append(*k.got, fmt.Sprint(k.n, " ", kind))
}

// Exercise real Interactive registrations: each control registers pointer,
// keyboard and cursor regions, and rebuilt controls adopt their prior state.
func BenchmarkInteractiveRegistration(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			c := Canvas{}
			f := c.fs()
			old, next := make([]twice, n), make([]twice, n)
			for i := range old {
				old[i].SetKey(i)
				next[i].SetKey(i)
				old[i].Hit(&c, Rct(Pt(0, float64(i)*20), Sz(100, 20)), &old[i], CursorShapePointer)
			}
			f.prev, f.hits = f.hits, make([]hitRegion, 0, n)
			b.ReportAllocs()
			b.ResetTimer()
			for k := 0; k < b.N; k++ {
				f.hits = f.hits[:0]
				// A real frame starts here, so whatever adoption builds
				// once per frame is built again and shows up in the number.
				c.nextFrame()
				c.resetSemantics()
				for i := range next {
					next[i].Hit(&c, Rct(Pt(0, float64(i)*20), Sz(100, 20)), &next[i], CursorShapePointer)
				}
			}
		})
	}
}

func BenchmarkInteractiveRegistrationModes(b *testing.B) {
	type modeSpec struct {
		name      string
		replacePc int  // 0 = stable, 10 = 10% rebuilt, 100 = all rebuilt
		keyed     bool // true = SetKey(i), false = unkeyed (Rect match)
		semOff    bool // true = semantics disabled
	}
	modes := []modeSpec{
		{"stable", 0, true, false},
		{"partial10", 10, true, false},
		{"full", 100, true, false},
		{"full_unkeyed", 100, false, false},
		{"stable_semOff", 0, true, true},
		{"partial10_semOff", 10, true, true},
		{"full_semOff", 100, true, true},
	}
	for _, m := range modes {
		for _, n := range []int{100, 1000} {
			b.Run(fmt.Sprintf("%s/%d", m.name, n), func(b *testing.B) {
				c := Canvas{}
				f := c.fs()
				f.semOff = m.semOff
				old := make([]twice, n)
				rebuilt := make([]twice, n)
				cur := make([]*twice, n)
				for i := range n {
					old[i].Role = RoleButton
					rebuilt[i].Role = RoleButton
					if m.keyed {
						old[i].SetKey(i)
						rebuilt[i].SetKey(i)
					}
					old[i].Hit(&c, Rct(Pt(0, float64(i)*20), Sz(100, 20)), &old[i], CursorShapePointer)
					switch m.replacePc {
					case 0:
						cur[i] = &old[i]
					case 100:
						cur[i] = &rebuilt[i]
					default:
						if i%(100/m.replacePc) == 0 {
							cur[i] = &rebuilt[i]
						} else {
							cur[i] = &old[i]
						}
					}
				}
				f.prev, f.hits = f.hits, make([]hitRegion, 0, n)
				b.ReportAllocs()
				b.ResetTimer()
				for k := 0; k < b.N; k++ {
					f.hits = f.hits[:0]
					c.nextFrame()
					c.resetSemantics()
					f.semOff = m.semOff
					for i := range cur {
						cur[i].Hit(&c, Rct(Pt(0, float64(i)*20), Sz(100, 20)), cur[i], CursorShapePointer)
					}
				}
			})
		}
	}
	b.Run("describe_only/1000", func(b *testing.B) {
		const n = 1000
		c := Canvas{}
		items := make([]twice, n)
		for i := range items {
			items[i].Role = RoleButton
			items[i].SetKey(i)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for k := 0; k < b.N; k++ {
			c.resetSemantics()
			for i := range items {
				c.Describe(Rct(Pt(0, float64(i)*20), Sz(100, 20)), &items[i])
			}
		}
	})
}

func BenchmarkFocusedNode(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			c := Canvas{}
			for i := range n - 1 {
				c.Leaf(Rct(Pt(0, float64(i)), Sz(100, 1)), SemanticsNode{Role: RoleText})
			}
			w := &twice{}
			w.Role = RoleTextField
			r := Rct(Pt(0, float64(n)), Sz(100, 20))
			c.Describe(r, w)
			focused := hitRegion{key: w, rect: r}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if focusedNode(&c, &focused) != n-1 {
					b.Fatal("focused node was lost")
				}
			}
		})
	}
}

// benchRow is a list row that takes the pointer and the keys. It has a
// size, so each row is a handler of its own: pointers to a zero-size type
// may all be equal, and every lookup by handler would stop at the first.
type benchRow struct{ _ int }

func (*benchRow) HandlePointer(ev PointerEvent) bool { return true }
func (*benchRow) HandleKey(KeyEvent)                 {}

// benchInput is an inputState over n rows, the first focused and pressed,
// and observers watching the list, as a long list in an app at rest is.
func benchInput(n, observers int) (*inputState, Point) {
	rows := make([]benchRow, n)
	in := &inputState{}
	for i := range rows {
		r := Rct(Pt(0, float64(i)*20), Sz(100, 20))
		in.regions = append(in.regions, hitRegion{rect: r, full: r, pointer: &rows[i], key: &rows[i]})
	}
	for range observers {
		in.observers = append(in.observers, inputObserver{rect: Rct(Point{}, Sz(100, float64(n)*20)), notify: func() {}})
	}
	pos := Pt(50, 10) // over the first row, so the scans run the whole list
	in.dispatch(frameInput{pos: pos, down: []MouseButton{MouseButtonLeft}})
	return in, pos
}

// The input of a frame in which nothing happens: the pointer still over a
// long list, a row focused and pressed. Every frame of a large app pays it.
func BenchmarkDispatchStill(b *testing.B) {
	for _, n := range []int{100, 2000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			in, pos := benchInput(n, 0)
			b.ReportAllocs()
			for b.Loop() {
				in.dispatch(frameInput{pos: pos})
				in.takeTouched() // as the frame does
			}
		})
	}
}

// A key typed into the focused row of a list some regions observe.
func BenchmarkDispatchKey(b *testing.B) {
	in, pos := benchInput(2000, 8)
	keys := []KeyboardKey{KeyA}
	b.ReportAllocs()
	for b.Loop() {
		in.dispatch(frameInput{pos: pos, keys: keys})
		in.takeTouched()
	}
}

// What a paint hands input: the focused region found where it painted.
func BenchmarkRefreshFocused(b *testing.B) {
	in, _ := benchInput(2000, 0)
	b.ReportAllocs()
	for b.Loop() {
		in.refreshFocused()
	}
}

// A slot keeps the copy before the last valid, as a hover's exit reads
// the region it leaves after the next is kept, and lets go of handlers
// once it keeps nothing.
func TestRegionSlotKeepsThePreviousCopy(t *testing.T) {
	t.Parallel()
	var s regionSlot
	a, b := &benchRow{}, &benchRow{}
	regions := []hitRegion{{pointer: a, rect: Rct(Point{}, Sz(1, 1))}, {pointer: b}}
	first := s.keep(&regions[0])
	regions[0] = hitRegion{} // the regions buffer is reused by the next paint
	second := s.keep(&regions[1])
	if first == second || first.pointer != a || second.pointer != b {
		t.Fatal("keeping the second overwrote the first")
	}
	if s.keep(nil) != nil {
		t.Fatal("kept a region from nil")
	}
	if second.pointer != b {
		t.Fatal("keeping nothing cleared the copy just replaced")
	}
	s.keep(nil)
	if s.buf[0].pointer != nil || s.buf[1].pointer != nil {
		t.Fatal("a slot keeping nothing holds a handler")
	}
}

// A region found by its handler is the topmost one holding it, whether
// the paint said where it registered it or a scan found it, and the
// answer remembered for the next frame is the same.
func TestRegionLookupFindsTheTopmost(t *testing.T) {
	t.Parallel()
	for _, painted := range []bool{false, true} {
		h, other := &benchRow{}, &benchRow{}
		in := &inputState{}
		in.focused, in.pressed = &hitRegion{key: h}, &hitRegion{pointer: h}
		c := Canvas{}
		c.fs().take(in)
		under, between, over := Rct(Pt(0, 0), Sz(50, 50)), Rct(Pt(10, 10), Sz(50, 50)), Rct(Pt(20, 20), Sz(50, 50))
		c.HitPointer(under, h)
		c.HitKey(under, h)
		c.HitPointer(between, other)
		c.HitPointer(over, h)
		c.HitKey(over, h)
		if painted {
			in.setRegions(c.fs().hits, c.fs().withins, c.fs().found)
		} else {
			in.regions = c.fs().hits
		}
		for range 2 {
			if r := in.findPointer(in.pressed); r == nil || r.rect != over {
				t.Fatalf("painted=%v: pointer region = %v, want the topmost at %v", painted, r, over)
			}
			if r := in.findKeyRegion(in.focused); r == nil || r.rect != over {
				t.Fatalf("painted=%v: key region = %v, want the topmost at %v", painted, r, over)
			}
		}
	}
}

// twoPlaces registers its key handler at a, and at b too when both is
// set, as a dropdown registers its field and the list it opened.
type twoPlaces struct {
	widgetseal.Impl
	both bool
	keys int
}

var twoPlacesA, twoPlacesB = Rct(Pt(0, 0), Sz(20, 20)), Rct(Pt(0, 40), Sz(20, 20))

func (w *twoPlaces) Layout(Constraints, Env) Size { return Sz(100, 100) }
func (w *twoPlaces) Paint(dst *Canvas, r Rect) {
	dst.HitKey(twoPlacesA, w)
	dst.HitPointer(Rct(Pt(0, 20), Sz(20, 20)), &benchRow{})
	if w.both {
		dst.HitKey(twoPlacesB, w)
	}
}
func (w *twoPlaces) HandleKey(e KeyEvent) {
	if e.Kind == KeyPress {
		w.keys++
	}
}

// A focused handler painted in a second region, over the first, is found
// there, in the buffer the frame before last painted into, and back where
// it was once the second goes.
func TestHandlerInTwoRegionsIsFoundOnTop(t *testing.T) {
	t.Parallel()
	w := &twoPlaces{}
	p := NewProbe(w, Sz(100, 100))
	defer p.Close()
	p.Frame()
	p.Click(Pt(5, 5))
	if p.input.focused == nil || p.input.focused.rect != twoPlacesA {
		t.Fatalf("focused = %v, want the region at %v", p.input.focused, twoPlacesA)
	}
	for _, step := range []struct {
		both bool
		want Rect
	}{{true, twoPlacesB}, {true, twoPlacesB}, {false, twoPlacesA}, {true, twoPlacesB}} {
		w.both = step.both
		p.Frame()
		if p.input.focused == nil || p.input.focused.rect != step.want {
			t.Fatalf("both=%v: focused = %v, want the region at %v", step.both, p.input.focused, step.want)
		}
		if r := p.input.findKeyRegion(p.input.focused); r == nil || r.rect != step.want {
			t.Fatalf("both=%v: found %v, want the region at %v", step.both, r, step.want)
		}
	}
	p.Type(Mods{}, KeyA)
	if w.keys != 1 {
		t.Fatalf("keys = %d, want 1", w.keys)
	}
}

// orderedRows paints its rows top to bottom in the order given, each
// taking the pointer and the keys.
type orderedRows struct {
	widgetseal.Impl
	rows []*orderedRow
}

type orderedRow struct {
	name        string
	keys, drags int
}

func (o *orderedRows) Layout(Constraints, Env) Size { return Sz(100, 100) }
func (o *orderedRows) Paint(dst *Canvas, r Rect) {
	for i, row := range o.rows {
		at := Rct(Pt(0, float64(i)*20), Sz(100, 20))
		dst.HitPointer(at, row)
		dst.HitKey(at, row)
	}
}
func (r *orderedRow) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerDrag {
		r.drags++
	}
	return true
}
func (r *orderedRow) HandleKey(e KeyEvent) {
	if e.Kind == KeyPress {
		r.keys++
	}
}

// The focused and the pressed row are followed by handler when the rows
// are painted in another order, frame after frame.
func TestLookupFollowsRowsReordered(t *testing.T) {
	t.Parallel()
	a, b, c := &orderedRow{name: "a"}, &orderedRow{name: "b"}, &orderedRow{name: "c"}
	w := &orderedRows{rows: []*orderedRow{a, b, c}}
	p := NewProbe(w, Sz(100, 100))
	defer p.Close()
	p.Frame()
	p.Click(Pt(5, 25)) // b
	for i, order := range [][]*orderedRow{{b, a, c}, {c, a, b}, {a, c, b}, {b, c, a}} {
		w.rows = order
		p.Frame()
		at := Rct(Pt(0, float64(slices.Index(order, b))*20), Sz(100, 20))
		if p.input.focused == nil || p.input.focused.rect != at {
			t.Fatalf("order %d: focused = %v, want b at %v", i, p.input.focused, at)
		}
		p.Type(Mods{}, KeyA)
		if b.keys != i+1 || a.keys+c.keys != 0 {
			t.Fatalf("order %d: keys a=%d b=%d c=%d, want only b's, %d", i, a.keys, b.keys, c.keys, i+1)
		}
	}
	// A press held while the rows move keeps dragging the row it took.
	w.rows = []*orderedRow{a, b, c}
	p.Frame()
	p.Press(Pt(5, 45)) // c
	for _, order := range [][]*orderedRow{{c, a, b}, {b, c, a}} {
		w.rows = order
		p.Move(Pt(5, 46))
	}
	if c.drags == 0 || a.drags+b.drags != 0 {
		t.Fatalf("drags a=%d b=%d c=%d, want only c's", a.drags, b.drags, c.drags)
	}
}

func TestSecondaryButtonDownPreservesActivePressAndDragMods(t *testing.T) {
	t.Parallel()
	var dragMods Mods
	var ups, taps int
	w := onPointer(sized(50, 50), func(ev PointerEvent) bool {
		switch ev.Kind {
		case PointerDrag:
			dragMods = ev.Mods
		case PointerUp:
			if ev.Button == MouseButtonLeft {
				ups++
			}
		case PointerTap:
			if ev.Button == MouseButtonLeft {
				taps++
			}
		}
		return ev.Kind == PointerDown || ev.Kind == PointerDrag || ev.Kind == PointerUp || ev.Kind == PointerTap
	})
	var in inputState
	paintFrame(&in, w, Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	// Secondary button press while left is held must not clobber the active press.
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonRight}})
	in.dispatch(frameInput{pos: Pt(15, 10), mods: Mods{Shift: true}})
	in.dispatch(frameInput{pos: Pt(15, 10), up: []MouseButton{MouseButtonRight}})
	in.dispatch(frameInput{pos: Pt(15, 10), up: []MouseButton{MouseButtonLeft}})
	if !dragMods.Shift {
		t.Fatalf("PointerDrag Mods = %+v, want Shift=true", dragMods)
	}
	if ups != 1 || taps != 1 {
		t.Fatalf("left ups=%d taps=%d, want 1, 1", ups, taps)
	}
}

func TestStationaryPointerDragSkipsTouch(t *testing.T) {
	t.Parallel()
	w := onPointer(sized(50, 50), func(ev PointerEvent) bool {
		return ev.Kind == PointerDown || ev.Kind == PointerDrag || ev.Kind == PointerUp
	})
	var in inputState
	paintFrame(&in, w, Sz(50, 50))
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	in.takeTouched()
	// Holding the button stationary without moving must not mark the region dirty.
	in.dispatch(frameInput{pos: Pt(10, 10)})
	if touched, _, _ := in.takeTouched(); len(touched) != 0 {
		t.Fatalf("stationary PointerDrag touched %v, want empty", touched)
	}
	// Moving while dragging marks the region dirty.
	in.dispatch(frameInput{pos: Pt(12, 10)})
	if touched, _, _ := in.takeTouched(); len(touched) != 1 {
		t.Fatalf("moving PointerDrag touched %v, want 1 rect", touched)
	}
}

func TestUncomparableIDAndScopeOwnerDoNotPanic(t *testing.T) {
	t.Parallel()
	id := []int{1}
	owner := []int{2}
	scope := &focusScope{owner: owner}
	kh := onKey(sized(20, 20), nil)
	r1 := hitRegion{rect: Rct(Pt(0, 0), Sz(20, 20)), id: id, key: kh, scope: scope}
	r2 := hitRegion{rect: Rct(Pt(0, 0), Sz(20, 20)), id: []int{1}, pointer: onPointer(sized(20, 20), nil)}
	// Merging uncomparable IDs must not panic.
	_ = r1.merge(r2)
	var in inputState
	in.setRegions([]hitRegion{r1}, nil, regionIndex{scopeAt: 0})
	in.updateTrap()
	in.moveFocus(1)
	_ = in.continuing(&hitRegion{rect: r1.rect, id: []int{1}, key: onKey(sized(20, 20), nil)}, true)
	_ = in.sameRegion(&r1, &hitRegion{rect: r1.rect, id: []int{1}, key: onKey(sized(20, 20), nil)}, true)
}

type testDragSrc struct{ ended bool }

func (s *testDragSrc) DragValue() any           { return "item" }
func (s *testDragSrc) DragMoved(at, grab Point) {}
func (s *testDragSrc) DragEnded(dropped bool)   { s.ended = true }

type testDropZone struct {
	hovers []bool
}

func (z *testDropZone) HandlePointer(PointerEvent) bool { return false }
func (z *testDropZone) AcceptsDrop(v any) bool          { return v == "item" }
func (z *testDropZone) DropHover(over bool)             { z.hovers = append(z.hovers, over) }
func (z *testDropZone) DropOver(any, Point)             {}
func (z *testDropZone) Drop(any, Point)                 {}

func TestRebuiltDropTargetReceivesHoverAndResolvedUnhover(t *testing.T) {
	t.Parallel()
	src := &testDragSrc{}
	z1, z2 := &testDropZone{}, &testDropZone{}
	r := Rct(Pt(0, 0), Sz(100, 100))
	var in inputState
	in.setRegions([]hitRegion{
		{rect: r, full: r, drag: src},
		{rect: r, full: r, id: "zone", pointer: z1},
	}, nil, regionIndex{scopeAt: -1})

	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	in.dispatch(frameInput{pos: Pt(25, 10)})
	if !slices.Equal(z1.hovers, []bool{true}) {
		t.Fatalf("z1 hovers = %v, want [true]", z1.hovers)
	}

	// Rebuild the drop zone with a new handler carrying the same ID.
	in.setRegions([]hitRegion{
		{rect: r, full: r, drag: src},
		{rect: r, full: r, id: "zone", pointer: z2},
	}, nil, regionIndex{scopeAt: -1})
	in.dispatch(frameInput{pos: Pt(26, 10)})
	if !slices.Equal(z2.hovers, []bool{true}) {
		t.Fatalf("rebuilt z2 hovers = %v, want [true]", z2.hovers)
	}

	// Cancel the drag after rebuilding again to z3; z3 receives DropHover(false).
	z3 := &testDropZone{}
	in.setRegions([]hitRegion{
		{rect: r, full: r, drag: src},
		{rect: r, full: r, id: "zone", pointer: z3},
	}, nil, regionIndex{scopeAt: -1})
	if !in.cancelAppDrag() {
		t.Fatal("cancelAppDrag returned false")
	}
	if !slices.Equal(z3.hovers, []bool{false}) {
		t.Fatalf("resolved rebuilt z3 hovers = %v, want [false]", z3.hovers)
	}
}

type bareChordClaimer struct {
	claim  bool
	events []KeyboardKey
	onKey  func(KeyEvent)
}

func (b *bareChordClaimer) HandleKey(ev KeyEvent) {
	if ev.Kind == KeyPress {
		b.events = append(b.events, ev.Key)
		if b.onKey != nil {
			b.onKey(ev)
		}
	}
}

func (b *bareChordClaimer) ClaimsChord(ev KeyEvent) bool {
	return b.claim && (ev.Key == KeyA || ev.Key == KeyEscape)
}

func TestChordClaimerPreventsBareShortcutAndTrapEscapeDoubleExecution(t *testing.T) {
	t.Parallel()
	r := Rct(Pt(0, 0), Sz(100, 40))
	claimer := &bareChordClaimer{claim: true}
	var bareShortcuts, trapEscapes int
	scope := &focusScope{owner: "modal", escape: func() { trapEscapes++ }}

	var in inputState
	in.addShortcut("a", func() { bareShortcuts++ })
	in.setRegions([]hitRegion{{rect: r, full: r, key: claimer, scope: scope}}, nil, regionIndex{scopeAt: 0})
	in.setFocus(&in.regions[0])

	// Even if HandleKey flips claim=false while handling the key, the claim
	// evaluated before delivery must suppress post-focused bindings.
	claimer.onKey = func(ev KeyEvent) {
		if ev.Key == KeyEscape {
			claimer.claim = false
		}
	}

	in.dispatch(frameInput{keys: []KeyboardKey{KeyA}})
	if !slices.Equal(claimer.events, []KeyboardKey{KeyA}) {
		t.Fatalf("claimer events = %v, want [A]", claimer.events)
	}
	if bareShortcuts != 0 {
		t.Fatalf("bare shortcut ran %d times for claimed key A, want 0", bareShortcuts)
	}

	in.dispatch(frameInput{keys: []KeyboardKey{KeyEscape}})
	if !slices.Equal(claimer.events, []KeyboardKey{KeyA, KeyEscape}) {
		t.Fatalf("claimer events = %v, want [A Escape]", claimer.events)
	}
	if trapEscapes != 0 {
		t.Fatalf("focus trap escape ran %d times for claimed Escape, want 0", trapEscapes)
	}
}

func TestRequestFocusFindsLaterRegionInActiveScope(t *testing.T) {
	t.Parallel()
	r1 := Rct(Pt(0, 0), Sz(40, 20))
	r2 := Rct(Pt(50, 0), Sz(40, 20))
	h := &bareChordClaimer{}
	other := &bareChordClaimer{}
	scope := &focusScope{owner: "modal"}

	var in inputState
	in.setRegions([]hitRegion{
		{rect: r1, full: r1, key: h, scope: nil},
		{rect: r2, full: r2, key: h, scope: scope},
		{rect: r1, full: r1, key: other, scope: nil},
	}, nil, regionIndex{scopeAt: 1})

	in.pendingFocus = h
	if pending := in.applyPendingFocusNow(); pending {
		t.Fatal("applyPendingFocusNow stayed pending for handler present in active scope")
	}
	if cur := in.focusedRegion(); cur == nil || cur.scope != scope || cur.rect != r2 {
		t.Fatalf("focused = %+v, want in-scope region %v", cur, r2)
	}

	// applyFocusRequest must also skip the earlier out-of-scope region.
	in.setFocus(nil)
	fs := &frameState{focusRequest: h}
	in.applyFocusRequest(fs)
	if cur := in.focusedRegion(); cur == nil || cur.scope != scope || cur.rect != r2 {
		t.Fatalf("after applyFocusRequest, focused = %+v, want in-scope region %v", cur, r2)
	}

	// Handler with NO region in active scope must still be denied.
	in.setFocus(nil)
	in.pendingFocus = other
	in.applyPendingFocus()
	if cur := in.focusedRegion(); cur != nil {
		t.Fatalf("out-of-scope handler unexpectedly received focus: %+v", cur)
	}
}

func TestCanvasOverlayPreservesFocusTrapScope(t *testing.T) {
	t.Parallel()
	inModal := &bareChordClaimer{}
	inOverlay := &bareChordClaimer{}
	var overlayFocused bool

	w := FromFuncs(
		func(c Constraints, _ Env) Size { return c.Constrain(Sz(200, 120)) },
		func(dst *Canvas, r Rect) {
			dst.FocusTrap("dialog", func() {}, func(dst *Canvas) {
				dst.HitKey(Rct(Pt(10, 10), Sz(80, 24)), inModal)
				dst.Overlay(func(dst *Canvas) {
					dst.HitKey(Rct(Pt(10, 44), Sz(80, 24)), inOverlay)
					overlayFocused = dst.HasFocus(inOverlay)
				})
			})
		},
	)
	p := NewProbe(w, Sz(200, 120))
	defer p.Close()
	p.Frame()
	p.Key("tab")
	if cur := p.input.focusedRegion(); cur != nil && cur.key == inModal {
		p.Key("tab")
	}
	p.Frame()
	if cur := p.input.focusedRegion(); cur == nil || cur.key != inOverlay || !overlayFocused {
		t.Fatalf("Tab inside modal FocusTrap did not reach nonmodal Canvas.Overlay control (cur=%+v, overlayFocused=%v)", cur, overlayFocused)
	}
}

type hoverProbeHandler struct {
	hovered bool
}

func (h *hoverProbeHandler) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerEnter, PointerMove:
		h.hovered = true
		return true
	case PointerExit:
		h.hovered = false
		return true
	}
	return false
}

func TestProbeKeyEventsPreservePointerPosition(t *testing.T) {
	t.Parallel()
	origin := &hoverProbeHandler{}
	target := &hoverProbeHandler{}
	keys := &bareChordClaimer{}

	w := FromFuncs(
		func(c Constraints, _ Env) Size { return c.Constrain(Sz(160, 120)) },
		func(dst *Canvas, r Rect) {
			dst.HitPointer(Rct(Pt(0, 0), Sz(30, 30)), origin)
			dst.HitPointer(Rct(Pt(60, 60), Sz(40, 40)), target)
			dst.HitKey(Rct(Pt(60, 60), Sz(40, 40)), keys)
		},
	)
	p := NewProbe(w, Sz(160, 120))
	defer p.Close()
	p.Frame()

	// Keyboard input before any pointer move must not spuriously hover (0, 0).
	p.Key("tab")
	p.Type(Mods{}, KeyA)
	p.Text("a")
	p.TypeText(Mods{}, KeyB, "b")
	p.KeyRelease(Mods{}, KeyB)
	if origin.hovered {
		t.Fatal("keyboard events before pointer input hovered widget at (0, 0)")
	}

	// Hovering target and then sending key/text input must keep target hovered.
	p.Move(Pt(80, 80))
	if !target.hovered {
		t.Fatal("target was not hovered after Move")
	}
	p.Key("a")
	p.Text("x")
	p.TypeText(Mods{}, KeyC, "c")
	p.KeyRelease(Mods{}, KeyC)
	if !target.hovered || origin.hovered {
		t.Fatalf("pointer teleported on key input: target.hovered=%v origin.hovered=%v", target.hovered, origin.hovered)
	}
}

func TestWindowBlurCancelsActiveAppDrag(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(100, 100) })
	defer a.Close()
	w := a.MainWindow()

	r := Rct(Pt(0, 0), Sz(100, 100))
	src := &testDragSrc{}
	zone := &testDropZone{}
	w.input.setRegions([]hitRegion{
		{rect: r, full: r, drag: src},
		{rect: r, full: r, id: "zone", pointer: zone},
	}, nil, regionIndex{scopeAt: -1})
	w.input.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	w.input.dispatch(frameInput{pos: Pt(25, 10)})
	if w.input.drag == nil || w.input.drag.source == nil {
		t.Fatal("drag did not start")
	}

	if err := w.handle(ggwd.FocusEvent{Focused: false}); err != nil {
		t.Fatal(err)
	}
	w.runPosted()

	if w.input.drag != nil {
		t.Fatal("window blur left app drag active")
	}
	if !src.ended {
		t.Fatal("DragEnded was not called on window blur")
	}
	if len(zone.hovers) == 0 || zone.hovers[len(zone.hovers)-1] {
		t.Fatalf("drop zone hover not cleared on window blur: %v", zone.hovers)
	}
}

type focusCallbackKey struct {
	id     string
	log    *[]string
	onBlur func()
	onGain func()
}

func (k *focusCallbackKey) HandleKey(ev KeyEvent) {
	switch ev.Kind {
	case KeyFocus:
		*k.log = append(*k.log, k.id+":focus")
		if k.onGain != nil {
			k.onGain()
		}
	case KeyBlur:
		*k.log = append(*k.log, k.id+":blur")
		if k.onBlur != nil {
			k.onBlur()
		}
	case KeyPress:
		*k.log = append(*k.log, k.id+":press:"+ev.Key.String())
	}
}

func TestModifiedTabIsNotStolenByFocusTraversal(t *testing.T) {
	t.Parallel()
	var log []string
	a := &focusCallbackKey{id: "a", log: &log}
	b := &focusCallbackKey{id: "b", log: &log}
	rA := Rct(Pt(0, 0), Sz(50, 20))
	rB := Rct(Pt(0, 25), Sz(50, 20))
	var in inputState
	in.setRegions([]hitRegion{
		{rect: rA, full: rA, key: a},
		{rect: rB, full: rB, key: b},
	}, nil, regionIndex{scopeAt: -1})
	in.focus(&in.regions[0], false)
	log = nil

	// Plain Tab and Shift+Tab still traverse focus.
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}})
	if in.focused == nil || in.focused.key != b {
		t.Fatalf("Tab did not move focus to b: %v", in.focused)
	}
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}, mods: Mods{Shift: true}})
	if in.focused == nil || in.focused.key != a {
		t.Fatalf("Shift+Tab did not move focus back to a: %v", in.focused)
	}
	log = nil

	// Ctrl+Tab, Ctrl+Shift+Tab, Alt+Tab, Meta+Tab are NOT stolen by traversal.
	ctrlTabs := 0
	in.addShortcut("ctrl+tab", func() { ctrlTabs++ })
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}, mods: Mods{Ctrl: true}})
	if ctrlTabs != 1 {
		t.Fatalf("ctrl+tab shortcut ran %d times, want 1", ctrlTabs)
	}
	if in.focused == nil || in.focused.key != a {
		t.Fatal("Ctrl+Tab moved focus away from a")
	}

	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}, mods: Mods{Ctrl: true, Shift: true}})
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}, mods: Mods{Alt: true}})
	in.dispatch(frameInput{keys: []KeyboardKey{KeyTab}, mods: Mods{Meta: true}})
	if in.focused == nil || in.focused.key != a {
		t.Fatal("modified Tab moved focus away from a")
	}
	want := []string{"a:press:Tab", "a:press:Tab", "a:press:Tab"}
	if !slices.Equal(log, want) {
		t.Fatalf("modified Tab events = %v, want %v", log, want)
	}
}

func TestFocusReentrantMoveFocusInBlurAndFocus(t *testing.T) {
	t.Parallel()
	r := Rct(Pt(0, 0), Sz(50, 20))

	t.Run("MoveFocus inside KeyFocus forwards cleanly without recursion", func(t *testing.T) {
		var log []string
		var in inputState
		a := &focusCallbackKey{id: "a", log: &log}
		b := &focusCallbackKey{id: "b", log: &log, onGain: func() { in.moveFocus(1) }}
		c := &focusCallbackKey{id: "c", log: &log}
		in.setRegions([]hitRegion{
			{rect: r, full: r, key: a},
			{rect: r, full: r, key: b},
			{rect: r, full: r, key: c},
		}, nil, regionIndex{scopeAt: -1})
		in.focus(&in.regions[0], false)
		log = nil

		in.moveFocus(1)
		if in.focused == nil || in.focused.key != c {
			t.Fatalf("focused = %v, want c", in.focused)
		}
		want := []string{"a:blur", "b:focus", "b:blur", "c:focus"}
		if !slices.Equal(log, want) {
			t.Fatalf("events = %v, want %v", log, want)
		}
	})

	t.Run("reentrant focus inside KeyBlur does not double-blur or clobber", func(t *testing.T) {
		var log []string
		var in inputState
		var a, b, c *focusCallbackKey
		a = &focusCallbackKey{id: "a", log: &log, onBlur: func() { in.focus(&in.regions[2], false) }}
		b = &focusCallbackKey{id: "b", log: &log}
		c = &focusCallbackKey{id: "c", log: &log}
		in.setRegions([]hitRegion{
			{rect: r, full: r, key: a},
			{rect: r, full: r, key: b},
			{rect: r, full: r, key: c},
		}, nil, regionIndex{scopeAt: -1})
		in.focus(&in.regions[0], false)
		log = nil

		in.focus(&in.regions[1], true)
		if in.focused == nil || in.focused.key != c {
			t.Fatalf("focused = %v, want c", in.focused)
		}
		if in.focusVisible {
			t.Fatal("outer keyboard=true clobbered inner keyboard=false")
		}
		want := []string{"a:blur", "c:focus"}
		if !slices.Equal(log, want) {
			t.Fatalf("events = %v, want %v", log, want)
		}
	})

	t.Run("MoveFocus inside KeyBlur does not recurse or blur unfocused next", func(t *testing.T) {
		var log []string
		var in inputState
		a := &focusCallbackKey{id: "a", log: &log, onBlur: func() { in.moveFocus(1) }}
		b := &focusCallbackKey{id: "b", log: &log}
		in.setRegions([]hitRegion{
			{rect: r, full: r, key: a},
			{rect: r, full: r, key: b},
		}, nil, regionIndex{scopeAt: -1})
		in.focus(&in.regions[0], false)
		log = nil

		in.moveFocus(1)
		// KeyBlur sees in.focused==nil, so MoveFocus(1) selects first (a) without
		// blurring a twice or spuriously blurring b.
		want := []string{"a:blur", "a:focus"}
		if !slices.Equal(log, want) {
			t.Fatalf("events = %v, want %v", log, want)
		}
		if in.focused == nil || in.focused.key != a {
			t.Fatalf("focused = %v, want a", in.focused)
		}
	})

	t.Run("setFocus(nil) inside KeyBlur cancels outer transition", func(t *testing.T) {
		var log []string
		var in inputState
		a := &focusCallbackKey{id: "a", log: &log, onBlur: func() { in.setFocus(nil) }}
		b := &focusCallbackKey{id: "b", log: &log}
		in.setRegions([]hitRegion{
			{rect: r, full: r, key: a},
			{rect: r, full: r, key: b},
		}, nil, regionIndex{scopeAt: -1})
		in.focus(&in.regions[0], false)
		log = nil

		in.focus(&in.regions[1], true)
		if in.focused != nil {
			t.Fatalf("focused = %v, want nil", in.focused)
		}
		want := []string{"a:blur"}
		if !slices.Equal(log, want) {
			t.Fatalf("events = %v, want %v", log, want)
		}
	})
}

func TestFocusScopeMatchesByOwnerNotPointer(t *testing.T) {
	t.Parallel()
	scopeA := &focusScope{owner: "modal"}
	scopeB := &focusScope{owner: "modal"} // distinct pointer, identical owner
	scopeOther := &focusScope{owner: "other"}

	r := Rct(Pt(0, 0), Sz(100, 100))
	var log []string
	k1 := &focusCallbackKey{id: "k1", log: &log}
	k2 := &focusCallbackKey{id: "k2", log: &log}

	var in inputState
	// Active scope is scopeA (topmost region has scopeA); k1 painted under scopeB (same owner).
	in.setRegions([]hitRegion{
		{rect: r, full: r, key: k1, scope: scopeB},
		{rect: r, full: r, key: k2, scope: scopeA},
	}, nil, regionIndex{scopeAt: 1})

	// 1. applyPendingFocusNow (focus.go)
	in.pendingFocus = k1
	if awaiting := in.applyPendingFocusNow(); awaiting {
		t.Fatal("applyPendingFocusNow rejected region in same-owner focusScope")
	}
	if in.focused == nil || in.focused.key != k1 {
		t.Fatalf("applyPendingFocusNow focused = %v, want k1", in.focused)
	}

	// 2. applyFocusRequest (focus.go)
	in.focus(nil, false)
	var fs frameState
	fs.focusRequest = k1
	in.applyFocusRequest(&fs)
	if in.focused == nil || in.focused.key != k1 {
		t.Fatalf("applyFocusRequest focused = %v, want k1", in.focused)
	}

	// 3. painted escapes (keys.go) & shortcutTrapAndEscape (native_shortcuts.go)
	escRuns := 0
	otherEscRuns := 0
	in.escapes = []paintedEscape{
		{fn: func() { otherEscRuns++ }, scope: scopeOther, hitAt: -1},
		{fn: func() { escRuns++ }, scope: scopeB, hitAt: 0},
	}
	_, hasTrap, hasEscape := shortcutTrapAndEscape(&in)
	if !hasTrap || !hasEscape {
		t.Fatalf("shortcutTrapAndEscape = (trap=%v, esc=%v), want (true, true)", hasTrap, hasEscape)
	}
	in.dispatch(frameInput{keys: []KeyboardKey{KeyEscape}})
	if escRuns != 1 || otherEscRuns != 0 {
		t.Fatalf("escape runs = (%d, %d), want (1, 0)", escRuns, otherEscRuns)
	}

	// 4. painted shortcuts (keys.go) & buildShortcutSnapshot / samePaintedChords (native_shortcuts.go)
	chordRuns := 0
	otherChordRuns := 0
	ch := MustChord("cmd+k")
	chOther := MustChord("cmd+j")
	in.painted = []paintedShortcut{
		{chord: chOther, fn: func() { otherChordRuns++ }, scope: scopeOther},
		{chord: ch, fn: func() { chordRuns++ }, scope: scopeB},
	}
	if !samePaintedChords([]Chord{ch}, in.painted, scopeA) {
		t.Fatal("samePaintedChords did not match same-owner painted shortcut")
	}
	snap := buildShortcutSnapshot(&in, false, Chord{Key: -1})
	if !snap.ShouldIntercept(ch.Key, ch.held()) {
		t.Fatal("ShortcutSnapshot missed same-owner painted chord")
	}
	if snap.ShouldIntercept(chOther.Key, chOther.held()) {
		t.Fatal("ShortcutSnapshot included different-owner painted chord")
	}
	in.dispatch(frameInput{keys: []KeyboardKey{ch.Key}, mods: ch.held()})
	if chordRuns != 1 || otherChordRuns != 0 {
		t.Fatalf("painted chord runs = (%d, %d), want (1, 0)", chordRuns, otherChordRuns)
	}

	// 5. inputObservers (input.go)
	obsRuns := 0
	otherObsRuns := 0
	in.observers = []inputObserver{
		{rect: r, scope: scopeOther, notify: func() { otherObsRuns++ }},
		{rect: r, scope: scopeB, notify: func() { obsRuns++ }},
	}
	in.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
	if obsRuns != 1 || otherObsRuns != 0 {
		t.Fatalf("observer runs = (%d, %d), want (1, 0)", obsRuns, otherObsRuns)
	}
}

type countingMoveHandler struct {
	moves int
	mods  Mods
}

func (c *countingMoveHandler) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerMove {
		c.moves++
		c.mods = ev.Mods
	}
	return true
}

func TestUpdateHoverCacheInvalidatesOnModsAndRegionsRefresh(t *testing.T) {
	t.Parallel()
	h := &countingMoveHandler{}
	r := Rct(Pt(0, 0), Sz(100, 100))
	var in inputState
	in.setRegions([]hitRegion{{rect: r, full: r, pointer: h}}, nil, regionIndex{scopeAt: -1})

	// First dispatch scans and caches.
	in.dispatch(frameInput{pos: Pt(10, 10)})
	if h.moves != 1 {
		t.Fatalf("initial moves = %d, want 1", h.moves)
	}
	// Still frame with same pos, mods, and regions hits cache (O(1) skip).
	in.dispatch(frameInput{pos: Pt(10, 10)})
	if h.moves != 1 {
		t.Fatalf("still frame moves = %d, want 1 (cached)", h.moves)
	}
	// Modifier change at same pos invalidates cache and delivers new Mods.
	in.dispatch(frameInput{pos: Pt(10, 10), mods: Mods{Shift: true}})
	if h.moves != 2 || !h.mods.Shift {
		t.Fatalf("mod-changed moves = %d (shift=%v), want 2 (shift=true)", h.moves, h.mods.Shift)
	}
	// Refreshing regions (paint pass) invalidates cache even with same backing slice.
	in.refreshFocused()
	in.dispatch(frameInput{pos: Pt(10, 10), mods: Mods{Shift: true}})
	if h.moves != 3 {
		t.Fatalf("post-refresh moves = %d, want 3", h.moves)
	}
}

type adaptiveWithinHandler struct {
	take bool
	hits int
}

func (w *adaptiveWithinHandler) HandlePointerWithin(PointerEvent) bool {
	w.hits++
	return w.take
}

type adaptivePointerHandler struct {
	id      int
	consume bool
}

func (h *adaptivePointerHandler) HandlePointer(PointerEvent) bool { return h.consume }

type adaptiveDropHandler struct {
	id     int
	accept bool
	drops  int
}

func (h *adaptiveDropHandler) HandlePointer(PointerEvent) bool { return false }
func (h *adaptiveDropHandler) HandleDrag(ev DragEvent) bool    { return h.accept }
func (h *adaptiveDropHandler) HandleDrop(ev DropEvent) bool {
	if !h.accept {
		return false
	}
	h.drops++
	return true
}
func (h *adaptiveDropHandler) AcceptsDrop(v any) bool { return h.accept && v == "item" }
func (h *adaptiveDropHandler) DropHover(bool)         {}
func (h *adaptiveDropHandler) DropOver(any, Point)    {}
func (h *adaptiveDropHandler) Drop(any, Point)        {}

func TestAdaptiveRegionBVHLifecycleAndEquivalence(t *testing.T) {
	t.Parallel()
	const n = 96 // >= regionBVHThreshold

	t.Run("defers build until threshold and resets per generation", func(t *testing.T) {
		regions := make([]hitRegion, n)
		for i := range n {
			r := Rct(Pt(float64(i%12)*20, float64(i/12)*20), Sz(18, 18))
			regions[i] = hitRegion{
				rect:    r,
				full:    r,
				pointer: &adaptivePointerHandler{id: i, consume: true},
				key:     &bareChordClaimer{},
				shaped:  i%4 == 0,
				cursor:  CursorShapePointer,
			}
		}
		var in inputState
		in.setRegions(regions, nil, regionIndex{scopeAt: -1, cursors: true})
		if in.ix.bvhReady || in.ix.spatialQueries != 0 {
			t.Fatalf("after setRegions: bvhReady=%v spatialQueries=%d", in.ix.bvhReady, in.ix.spatialQueries)
		}

		// Cached updateCursor must not advance spatialQueries once cached.
		p0 := Pt(5, 5)
		in.updateCursor(p0)
		if in.cursor != CursorShapePointer {
			t.Fatalf("cursor = %v, want Pointer", in.cursor)
		}
		if in.ix.bvhReady || in.ix.spatialQueries != 1 {
			t.Fatalf("after 1st cursor query: bvhReady=%v spatialQueries=%d", in.ix.bvhReady, in.ix.spatialQueries)
		}
		in.updateCursor(p0) // cached hit
		if in.ix.bvhReady || in.ix.spatialQueries != 1 {
			t.Fatalf("cached updateCursor incremented spatialQueries: bvhReady=%v spatialQueries=%d", in.ix.bvhReady, in.ix.spatialQueries)
		}

		// Queries 2..regionBVHMinQueries-1 stay linear; query #regionBVHMinQueries builds BVH.
		for q := 2; q < regionBVHMinQueries; q++ {
			if got := in.sendAt(PointerEvent{Kind: PointerMove, Pos: p0}); got != 0 {
				t.Fatalf("linear sendAt query %d = %d, want 0", q, got)
			}
			if in.ix.bvhReady {
				t.Fatalf("BVH built early on query %d (threshold %d)", q, regionBVHMinQueries)
			}
		}
		if got := in.focusTargetAt(p0, -1); got != &regions[0] {
			t.Fatalf("threshold focusTargetAt = %p, want %p", got, &regions[0])
		}
		if !in.ix.bvhReady {
			t.Fatalf("BVH was not built on query #%d", regionBVHMinQueries)
		}

		// Next setRegions resets both bvhReady and spatialQueries (even if found had stale values).
		stale := regionIndex{scopeAt: -1, cursors: true, bvhReady: true, spatialQueries: 99}
		in.setRegions(regions, nil, stale)
		if in.ix.bvhReady || in.ix.spatialQueries != 0 {
			t.Fatalf("setRegions did not reset adaptive state: bvhReady=%v spatialQueries=%d", in.ix.bvhReady, in.ix.spatialQueries)
		}
	})

	t.Run("linear and BVH match across traps, ancestors, cursors, transforms, overlaps, misses, and drags", func(t *testing.T) {
		// Build a rich scene via Canvas so transformed spaces, parents, scopes,
		// HitWithin ancestors, overlapping regions, cursor priority, and drags are real.
		var c Canvas
		scopeA := &focusScope{owner: "modal"}
		outerWithin := &adaptiveWithinHandler{take: false}
		takingWithin := &adaptiveWithinHandler{take: true}
		dragSrc := &testDragSrc{}
		dropOK := &adaptiveDropHandler{id: 1, accept: true}
		dropNo := &adaptiveDropHandler{id: 2, accept: false}

		// Background grid to exceed regionBVHThreshold.
		for i := range 72 {
			r := Rct(Pt(float64(i%9)*24, float64(i/9)*20), Sz(22, 18))
			h := &adaptivePointerHandler{id: i, consume: i%3 != 0}
			reg := hitRegion{rect: r, full: r, pointer: h}
			if i%5 == 0 {
				reg.key = &bareChordClaimer{}
			}
			if i%6 == 0 {
				reg.shaped = true
				reg.cursor = CursorShapeText
			}
			c.add(reg)
		}

		// Overlapping stack with cursor priority: default arrow above text I-beam.
		overlap := Rct(Pt(40, 40), Sz(60, 60))
		c.HitCursor(overlap, CursorShapeText)
		c.HitCursor(Rct(Pt(50, 50), Sz(30, 30)), CursorShapeDefault) // explicit arrow masks I-beam

		// Ancestor HitWithin wrapping a child control + focusable ancestor over clickable child.
		ancRect := Rct(Pt(120, 20), Sz(80, 60))
		c.addWithin(hitRegion{rect: ancRect, pointer: &adaptivePointerHandler{id: 200, consume: true}, key: &bareChordClaimer{}}, outerWithin)
		childRect := Rct(Pt(130, 30), Sz(40, 30))
		c.add(hitRegion{rect: childRect, pointer: &adaptivePointerHandler{id: 201, consume: true}})

		// Taking HitWithin intercepts PointerDown before child.
		takeRect := Rct(Pt(120, 100), Sz(70, 50))
		c.addWithin(hitRegion{rect: takeRect, pointer: &adaptivePointerHandler{id: 202, consume: true}}, takingWithin)
		c.add(hitRegion{rect: Rct(Pt(130, 110), Sz(30, 20)), pointer: &adaptivePointerHandler{id: 203, consume: true}})

		// FocusTrap scoped regions.
		c.FocusTrap(scopeA.owner, func() {}, func(dst *Canvas) {
			dst.HitKey(Rct(Pt(20, 120), Sz(40, 30)), &bareChordClaimer{})
		})

		// Drag source + drop targets (non-accepting over accepting so traversal must fall through).
		dragRect := Rct(Pt(200, 100), Sz(50, 50))
		c.HitDrag(dragRect, dragSrc)
		c.HitPointer(dragRect, dropOK)
		c.HitPointer(dragRect, dropNo)

		// Transformed (rotated 45°) region: placed clear of the background grid so
		// an AABB corner point outside the rotated diamond is a genuine miss.
		rotRect := Rct(Pt(320, 20), Sz(40, 40))
		c.Transform(Affine{}.Rotate(math.Pi/4).About(Pt(340, 40)), func(dst *Canvas) {
			dst.HitPointer(rotRect, &adaptivePointerHandler{id: 300, consume: true})
			dst.HitCursor(rotRect, CursorShapeMove)
		})

		regions := c.fs().hits
		withins := c.fs().withins
		found := c.fs().found
		if len(regions) < regionBVHThreshold {
			t.Fatalf("len(regions) = %d, want >= %d", len(regions), regionBVHThreshold)
		}

		// Compare fresh linear instance (1 query per fresh setRegions) against a warmed BVH instance.
		var warm inputState
		warm.setRegions(regions, withins, found)
		for range regionBVHMinQueries {
			_ = warm.sendAt(PointerEvent{Kind: PointerMove, Pos: Pt(0, 0)})
		}
		if !warm.ix.bvhReady {
			t.Fatal("warm instance failed to build BVH")
		}

		queryPoints := []Point{
			Pt(5, 5),     // grid index 0
			Pt(60, 60),   // overlap: explicit CursorShapeDefault over CursorShapeText
			Pt(45, 45),   // overlap: CursorShapeText only
			Pt(140, 40),  // HitWithin pass-through + focusable ancestor over clickable child
			Pt(140, 120), // HitWithin taking PointerDown
			Pt(30, 130),  // FocusTrap scoped region
			Pt(220, 120), // Drag + drop fall-through
			Pt(340, 40),  // Center of 45° rotated region (hit)
			Pt(315, 15),  // Inside rotated AABB corner, outside diamond (miss!)
			Pt(-50, -50), // Complete miss
			Pt(999, 999), // Complete miss
		}

		freshLinear := func() *inputState {
			var lin inputState
			lin.setRegions(regions, withins, found)
			return &lin
		}

		for _, pt := range queryPoints {
			// 1. sendAt (PointerMove)
			lin := freshLinear()
			gotLin := lin.sendAt(PointerEvent{Kind: PointerMove, Pos: pt})
			if lin.ix.bvhReady {
				t.Fatalf("linear sendAt(Move, %v) unexpectedly built BVH", pt)
			}
			gotBVH := warm.sendAt(PointerEvent{Kind: PointerMove, Pos: pt})
			if gotLin != gotBVH {
				t.Fatalf("sendAt(Move, %v): linear=%d bvh=%d", pt, gotLin, gotBVH)
			}

			// 2. sendAt (PointerDown with HitWithin)
			lin = freshLinear()
			gotLin = lin.sendAt(PointerEvent{Kind: PointerDown, Pos: pt, Button: MouseButtonLeft})
			gotBVH = warm.sendAt(PointerEvent{Kind: PointerDown, Pos: pt, Button: MouseButtonLeft})
			if gotLin != gotBVH {
				t.Fatalf("sendAt(Down, %v): linear=%d bvh=%d", pt, gotLin, gotBVH)
			}

			// 3. focusTargetAt (with and without blocker)
			for _, blocker := range []int32{-1, gotBVH} {
				lin = freshLinear()
				fLin := lin.focusTargetAt(pt, blocker)
				fBVH := warm.focusTargetAt(pt, blocker)
				if fLin != fBVH {
					t.Fatalf("focusTargetAt(%v, %d): linear=%p bvh=%p", pt, blocker, fLin, fBVH)
				}
			}

			// 4. updateCursor
			lin = freshLinear()
			lin.updateCursor(pt)
			warm.cursorCacheValid = false
			warm.updateCursor(pt)
			if lin.cursor != warm.cursor {
				t.Fatalf("updateCursor(%v): linear=%v bvh=%v", pt, lin.cursor, warm.cursor)
			}

			// 5. pressDrag
			lin = freshLinear()
			lin.pressDrag(pt, nil)
			warm.drag = nil
			warm.pressDrag(pt, nil)
			var dLin, dBVH Draggable
			if lin.drag != nil {
				dLin = lin.drag.candidate.drag
			}
			if warm.drag != nil {
				dBVH = warm.drag.candidate.drag
			}
			if dLin != dBVH {
				t.Fatalf("pressDrag(%v): linear=%v bvh=%v", pt, dLin, dBVH)
			}

			// 6. updateDrag (OS file drag over)
			lin = freshLinear()
			lin.updateDrag(frameInput{drag: true, dragAt: pt})
			warm.dragTarget = nil
			warm.updateDrag(frameInput{drag: true, dragAt: pt})
			var dtLin, dtBVH PointerHandler
			if lin.dragTarget != nil {
				dtLin = lin.dragTarget.pointer
			}
			if warm.dragTarget != nil {
				dtBVH = warm.dragTarget.pointer
			}
			if dtLin != dtBVH {
				t.Fatalf("updateDrag(%v): linear=%v bvh=%v", pt, dtLin, dtBVH)
			}

			// 7. hoverDropZone (in-app drag drop zone)
			lin = freshLinear()
			linDrag := &appDrag{value: "item"}
			lin.drag = linDrag
			zLin := lin.hoverDropZone(linDrag, pt)
			warmDrag := &appDrag{value: "item"}
			warm.drag = warmDrag
			zBVH := warm.hoverDropZone(warmDrag, pt)
			if zLin != zBVH {
				t.Fatalf("hoverDropZone(%v): linear=%p bvh=%p", pt, zLin, zBVH)
			}
			warm.drag = nil
		}

		// Sanity-check key ground-truth expectations so equivalence cannot pass vacuously.
		warm.cursorCacheValid = false
		warm.updateCursor(Pt(60, 60))
		if warm.cursor != CursorShapeDefault {
			t.Fatalf("cursor at overlap (60,60) = %v, want Default masking Text", warm.cursor)
		}
		warm.cursorCacheValid = false
		warm.updateCursor(Pt(340, 40))
		if warm.cursor != CursorShapeMove {
			t.Fatalf("cursor at rotated center (340,40) = %v, want Move", warm.cursor)
		}
		if got := warm.sendAt(PointerEvent{Kind: PointerMove, Pos: Pt(315, 15)}); got >= 0 {
			t.Fatalf("rotated AABB corner (315,15) hit region %d, want miss", got)
		}
		if got := warm.sendAt(PointerEvent{Kind: PointerDown, Pos: Pt(140, 120), Button: MouseButtonLeft}); got < 0 || regions[got].pointer == nil || regions[got].pointer.(*adaptivePointerHandler).id != 202 {
			t.Fatalf("taking HitWithin at (140,120) returned idx %d, want ancestor id 202", got)
		}
		childIdx := warm.sendAt(PointerEvent{Kind: PointerDown, Pos: Pt(140, 40), Button: MouseButtonLeft})
		if childIdx < 0 {
			t.Fatal("expected hit on child inside ancestor at (140,40)")
		}
		// Active focus trap hides unscoped ancestor; scoped region is still reachable.
		if f := warm.focusTargetAt(Pt(140, 40), childIdx); f != nil {
			t.Fatalf("focus trap failed to block unscoped ancestor: got %+v", f)
		}
		if f := warm.focusTargetAt(Pt(30, 130), -1); f == nil || f.scope == nil {
			t.Fatalf("focus trap missed scoped region at (30,130): got %+v", f)
		}

		// Without the focus trap, verify ancestor focus delivery through a child blocker matches in linear vs BVH.
		unscoped := slices.Clone(regions)
		for i := range unscoped {
			unscoped[i].scope = nil
		}
		var linNoTrap, bvhNoTrap inputState
		linNoTrap.setRegions(unscoped, withins, regionIndex{scopeAt: -1, cursors: found.cursors, within: found.within})
		bvhNoTrap.setRegions(unscoped, withins, regionIndex{scopeAt: -1, cursors: found.cursors, within: found.within})
		for range regionBVHMinQueries {
			_ = bvhNoTrap.sendAt(PointerEvent{Kind: PointerMove, Pos: Pt(0, 0)})
		}
		ancLin := linNoTrap.focusTargetAt(Pt(140, 40), childIdx)
		ancBVH := bvhNoTrap.focusTargetAt(Pt(140, 40), childIdx)
		if ancLin == nil || ancBVH == nil || ancLin.pointer != ancBVH.pointer || ancLin.pointer.(*adaptivePointerHandler).id != 200 {
			t.Fatalf("unscoped ancestor focus with blocker %d: linear=%v bvh=%v, want id 200", childIdx, ancLin, ancBVH)
		}
	})
}

type testTextControl struct {
	widgetseal.Impl
	Interactive
	tag      string
	text     string
	selStart int
	selEnd   int
	adopted  []string
}

func (w *testTextControl) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(100, 24)) }
func (w *testTextControl) Paint(dst *Canvas, r Rect)        { w.Hit(dst, r, w, CursorShapeText) }
func (w *testTextControl) HandlePointer(ev PointerEvent) bool {
	return w.Pointer(ev, nil)
}
func (w *testTextControl) HandleKey(ev KeyEvent) {
	w.Keyboard(ev, nil)
}
func (w *testTextControl) Adopt(prev any) {
	w.Interactive.Adopt(prev)
	if p, ok := prev.(*testTextControl); ok {
		w.selStart, w.selEnd = p.selStart, p.selEnd
		w.adopted = append(w.adopted, p.tag)
	}
}
func (w *testTextControl) Describe() SemanticsNode {
	return SemanticsNode{
		Role:     w.Role,
		Name:     w.SemanticName(),
		Value:    w.text,
		SelStart: w.selStart,
		SelEnd:   w.selEnd,
		Disabled: w.IsInert(),
		Actions:  ActionPress | ActionFocus | ActionSetSelection,
	}
}

type unhashableSliceAdopter []int

func (unhashableSliceAdopter) HandlePointer(PointerEvent) bool { return true }
func (unhashableSliceAdopter) HandleKey(KeyEvent)              {}
func (s unhashableSliceAdopter) Adopt(prev any) {
	if len(s) > 0 {
		s[0]++
	}
}

type unhashableFuncAdopter func(prev any)

func (unhashableFuncAdopter) HandlePointer(PointerEvent) bool { return true }
func (unhashableFuncAdopter) HandleKey(KeyEvent)              {}
func (fn unhashableFuncAdopter) Adopt(prev any) {
	if fn != nil {
		fn(prev)
	}
}

func TestInteractiveAdoptionAndSemanticsEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("overlapping same-Rect widgets use last-wins and never merge clashing controls", func(t *testing.T) {
		r := Rct(Pt(10, 10), Sz(100, 24))
		var c Canvas
		a1 := &testTextControl{tag: "bottom"}
		a1.Role = RoleButton
		a1.SetName("Bottom")
		a1.Hovered = true
		a2 := &testTextControl{tag: "top"}
		a2.Role = RoleButton
		a2.SetName("Top")
		a2.Pressed = true

		a1.Hit(&c, r, a1, CursorShapePointer)
		a2.Hit(&c, r, a2, CursorShapePointer)
		if len(c.fs().hits) != 2 {
			t.Fatalf("overlapping Interactive controls merged: hits=%d, want 2", len(c.fs().hits))
		}

		// Rebuild unkeyed overlapping controls: both match last-wins (a2), and
		// prevHasDupRect must force map lookup rather than fast-slot idx=0 match.
		c.fs().paintedInput.swapBuffers()
		c.nextFrame()
		c.resetSemantics()
		b1 := &testTextControl{tag: "new-bottom"}
		b1.Role = RoleButton
		b1.SetName("Bottom")
		b2 := &testTextControl{tag: "new-top"}
		b2.Role = RoleButton
		b2.SetName("Top")
		b1.Hit(&c, r, b1, CursorShapePointer)
		b2.Hit(&c, r, b2, CursorShapePointer)

		if !slices.Equal(b1.adopted, []string{"top"}) || !slices.Equal(b2.adopted, []string{"top"}) {
			t.Fatalf("unkeyed overlapping adoption = (%v, %v), want both to adopt last-painted 'top'", b1.adopted, b2.adopted)
		}
		if !b1.Pressed || b1.Hovered || !b2.Pressed || b2.Hovered {
			t.Fatalf("adopted Interactive state = (b1:%+v, b2:%+v), want Pressed=true Hovered=false", b1.Interactive, b2.Interactive)
		}
	})

	t.Run("duplicate and reordered keys preserve last-wins and heldLastFrame", func(t *testing.T) {
		r0 := Rct(Pt(0, 0), Sz(100, 20))
		r1 := Rct(Pt(0, 20), Sz(100, 20))
		r2 := Rct(Pt(0, 40), Sz(100, 20))
		var c Canvas

		oldDup1 := &testTextControl{tag: "dup-first"}
		oldDup1.SetKey("dup")
		oldDup2 := &testTextControl{tag: "dup-last"}
		oldDup2.SetKey("dup")
		oldKeep := &testTextControl{tag: "keep"}
		oldKeep.SetKey("keep")

		oldDup1.Hit(&c, r0, oldDup1, CursorShapePointer)
		oldDup2.Hit(&c, r1, oldDup2, CursorShapePointer)
		oldKeep.Hit(&c, r2, oldKeep, CursorShapePointer)

		// Next frame: reorder ("keep" moved to r0 reusing oldKeep, new "dup" at r1,
		// and oldDup1 moved to r2 with key "dup" — oldDup1 held a region last frame
		// so it must NOT adopt oldDup2!).
		c.fs().paintedInput.swapBuffers()
		c.nextFrame()
		c.resetSemantics()

		newDup := &testTextControl{tag: "new-dup"}
		newDup.SetKey("dup")
		oldKeep.Hit(&c, r0, oldKeep, CursorShapePointer)
		newDup.Hit(&c, r1, newDup, CursorShapePointer)
		oldDup1.Hit(&c, r2, oldDup1, CursorShapePointer)

		if len(oldKeep.adopted) != 0 {
			t.Fatalf("moved existing handler oldKeep unexpectedly adopted %v", oldKeep.adopted)
		}
		if !slices.Equal(newDup.adopted, []string{"dup-last"}) {
			t.Fatalf("rebuilt duplicate-key handler adopted %v, want [dup-last]", newDup.adopted)
		}
		if len(oldDup1.adopted) != 0 {
			t.Fatalf("existing handler oldDup1 (heldLastFrame) unexpectedly adopted %v", oldDup1.adopted)
		}

		// Unique reordered keys (no duplicates): verify fast-path + map fallback.
		c = Canvas{}
		u0 := &testTextControl{tag: "u0"}
		u0.SetKey("k0")
		u1 := &testTextControl{tag: "u1"}
		u1.SetKey("k1")
		u2 := &testTextControl{tag: "u2"}
		u2.SetKey("k2")
		u0.Hit(&c, r0, u0, CursorShapePointer)
		u1.Hit(&c, r1, u1, CursorShapePointer)
		u2.Hit(&c, r2, u2, CursorShapePointer)

		c.fs().paintedInput.swapBuffers()
		c.nextFrame()
		c.resetSemantics()
		// Partial rebuild + reorder: u2 unchanged at r0, rebuilt k0 at r1, rebuilt k1 at r2.
		n0 := &testTextControl{tag: "n0"}
		n0.SetKey("k0")
		n1 := &testTextControl{tag: "n1"}
		n1.SetKey("k1")
		u2.Hit(&c, r0, u2, CursorShapePointer)
		n0.Hit(&c, r1, n0, CursorShapePointer)
		n1.Hit(&c, r2, n1, CursorShapePointer)

		if len(u2.adopted) != 0 {
			t.Fatalf("moved u2 adopted %v, want none", u2.adopted)
		}
		if !slices.Equal(n0.adopted, []string{"u0"}) || !slices.Equal(n1.adopted, []string{"u1"}) {
			t.Fatalf("reordered unique key adoption = (%v, %v), want ([u0], [u1])", n0.adopted, n1.adopted)
		}
	})

	t.Run("unhashable keys and unhashable Adopter handlers never panic", func(t *testing.T) {
		type keyWrap struct{ V any }
		r0 := Rct(Pt(0, 0), Sz(100, 20))
		r1 := Rct(Pt(0, 20), Sz(100, 20))
		r2 := Rct(Pt(0, 40), Sz(100, 20))
		r3 := Rct(Pt(0, 60), Sz(100, 20))

		var c Canvas
		kSliceOld := &testTextControl{tag: "slice-old"}
		kSliceOld.Role = RoleButton
		kSliceOld.SetKey([]int{1, 2})
		kFuncOld := &testTextControl{tag: "func-old"}
		kFuncOld.Role = RoleButton
		kFuncOld.SetKey(func() {})
		kWrapOld := &testTextControl{tag: "wrap-old"}
		kWrapOld.Role = RoleButton
		kWrapOld.SetKey(keyWrap{V: []int{3}})

		kSliceOld.Hit(&c, r0, kSliceOld, CursorShapePointer)
		kFuncOld.Hit(&c, r1, kFuncOld, CursorShapePointer)
		kWrapOld.Hit(&c, r2, kWrapOld, CursorShapePointer)

		// Unhashable slice & func Adopter values at r3 (unkeyed).
		sOld := unhashableSliceAdopter{0}
		c.HitPointer(r3, sOld)

		c.fs().paintedInput.swapBuffers()
		c.nextFrame()
		c.resetSemantics()

		kSliceNew := &testTextControl{tag: "slice-new"}
		kSliceNew.Role = RoleButton
		kSliceNew.SetKey([]int{1, 2})
		kFuncNew := &testTextControl{tag: "func-new"}
		kFuncNew.Role = RoleButton
		kFuncNew.SetKey(func() {})
		kWrapNew := &testTextControl{tag: "wrap-new"}
		kWrapNew.Role = RoleButton
		kWrapNew.SetKey(keyWrap{V: "hashable-same-wrapper-type"})

		kSliceNew.Hit(&c, r0, kSliceNew, CursorShapePointer)
		kFuncNew.Hit(&c, r1, kFuncNew, CursorShapePointer)
		kWrapNew.Hit(&c, r2, kWrapNew, CursorShapePointer)

		// Unhashable keys must match nothing (never panic).
		if len(kSliceNew.adopted) != 0 || len(kFuncNew.adopted) != 0 || len(kWrapNew.adopted) != 0 {
			t.Fatalf("unhashable keys unexpectedly adopted: slice=%v func=%v wrap=%v",
				kSliceNew.adopted, kFuncNew.adopted, kWrapNew.adopted)
		}

		// Unhashable Adopter handlers (slice & func) at same unkeyed Rect must adopt without panicking.
		sNew := unhashableSliceAdopter{0}
		c.HitPointer(r3, sNew)
		if sNew[0] != 1 {
			t.Fatalf("unhashableSliceAdopter adopt count = %d, want 1", sNew[0])
		}
		fnAdopted := 0
		fNew := unhashableFuncAdopter(func(prev any) { fnAdopted++ })
		c.HitKey(r3, fNew)
		c.Describe(r3, fNew)
		if ref := c.SemanticRef(fNew); ref.Valid() {
			t.Fatalf("unhashable func handler unexpectedly indexed in semIndex: %+v", ref)
		}
		if fnAdopted != 0 {
			t.Fatalf("key-only unhashableFuncAdopter adopted from pointer-only prev: %d", fnAdopted)
		}
		// Now with prev having key = unhashableSliceAdopter.
		c.fs().prev = []hitRegion{{rect: r3, full: r3, pointer: sOld, key: sOld}}
		c.fs().hits = c.fs().hits[:0]
		c.nextFrame()
		c.add(hitRegion{rect: r3, pointer: fNew, key: fNew})
		if fnAdopted != 2 {
			t.Fatalf("unhashableFuncAdopter with both pointer+key adopt calls = %d, want 2", fnAdopted)
		}
	})

	t.Run("focus and text selection adoption reflected in published a11y tree", func(t *testing.T) {
		gen := State(0)
		var latest *testTextControl
		p := ProbeBuilder(func() Widget {
			return View(gen, func(v int) Widget {
				ctrl := &testTextControl{
					tag:  fmt.Sprintf("gen-%d", v),
					text: "hello world",
				}
				ctrl.Role = RoleTextField
				ctrl.SetName("Message")
				ctrl.SetKey("msg-field")
				if v == 0 {
					ctrl.selStart, ctrl.selEnd = 2, 7
				}
				latest = ctrl
				return ctrl
			})
		}, Sz(120, 40))
		defer p.Close()

		p.Frame()
		p.Click(Pt(20, 12)) // focuses gen-0
		if !latest.Focused {
			t.Fatal("gen-0 did not gain focus on click")
		}

		// Rebuild control while focused: gen-1 must adopt Focused + SelStart/SelEnd
		// BEFORE Describe runs, so the published SemTree carries the adopted selection
		// and focused node.
		reactive.Set(gen, 1)
		tree := p.Semantics()
		if !latest.Focused || latest.selStart != 2 || latest.selEnd != 7 {
			t.Fatalf("rebuilt control lost focus/selection: focused=%v sel=[%d,%d]",
				latest.Focused, latest.selStart, latest.selEnd)
		}
		focused, ok := tree.Focused()
		if !ok {
			t.Fatal("published SemTree lost focused node after rebuild")
		}
		if focused.Role != RoleTextField || focused.Name != "Message" || focused.SelStart != 2 || focused.SelEnd != 7 {
			t.Fatalf("published focused node = %+v, want RoleTextField 'Message' sel=[2,7]", focused)
		}
	})

	t.Run("a11y node Name, Role, Disabled, dedup, and paint order preserved", func(t *testing.T) {
		// Mix enabled Interactive, disabled (Inert) Interactive, duplicate Describe
		// (twice), and custom Describer in a fixed order across stable + partial rebuild.
		b1 := &twice{}
		b1.Role = RoleButton
		b1.SetName("First")
		b1.SetKey("b1")

		bDisabled := &twice{}
		bDisabled.Role = RoleButton
		bDisabled.SetName("Disabled")
		bDisabled.SetInert(true)
		bDisabled.SetKey("b2")

		field := &testTextControl{tag: "f1", text: "abc", selStart: 1, selEnd: 3}
		field.Role = RoleTextField
		field.SetName("Input")
		field.SetKey("f1")

		gen := State(0)
		p := ProbeBuilder(func() Widget {
			return View(gen, func(v int) Widget {
				curField := field
				if v > 0 {
					curField = &testTextControl{tag: "f2", text: "abc"}
					curField.Role = RoleTextField
					curField.SetName("Input")
					curField.SetKey("f1")
				}
				return column(b1, bDisabled, curField)
			})
		}, Sz(120, 120))
		defer p.Close()

		checkTree := func(label string, tree *SemTree) {
			t.Helper()
			if tree.Len() != 3 {
				t.Fatalf("%s: tree.Len() = %d, want 3:\n%s", label, tree.Len(), tree)
			}
			n0, n1, n2 := tree.At(0), tree.At(1), tree.At(2)
			if n0.Role != RoleButton || n0.Name != "First" || n0.Disabled {
				t.Fatalf("%s: node[0] = %+v, want enabled button 'First'", label, n0)
			}
			if n1.Role != RoleButton || n1.Name != "Disabled" || !n1.Disabled {
				t.Fatalf("%s: node[1] = %+v, want disabled button 'Disabled'", label, n1)
			}
			if n2.Role != RoleTextField || n2.Name != "Input" || n2.Disabled || n2.SelStart != 1 || n2.SelEnd != 3 {
				t.Fatalf("%s: node[2] = %+v, want textfield 'Input' sel=[1,3]", label, n2)
			}
		}

		checkTree("initial", p.Semantics())
		// Stable second frame.
		p.Frame()
		checkTree("stable", p.Semantics())
		// Partial rebuild (field replaced, b1 & bDisabled reused).
		reactive.Set(gen, 1)
		checkTree("partial-rebuild", p.Semantics())
	})
}
