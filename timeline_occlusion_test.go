package ggui

import (
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/placement"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

type testKeyBox struct {
	widgetseal.Impl
	size   Size
	keys   int
	clicks int
}

func (k *testKeyBox) Layout(c Constraints, _ Env) Size { return c.Constrain(k.size) }
func (k *testKeyBox) Paint(dst *Canvas, r Rect) {
	dst.HitPointer(r, k)
	dst.HitKey(r, k)
}
func (k *testKeyBox) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerDown {
		k.clicks++
		return true
	}
	return false
}
func (k *testKeyBox) HandleKey(ev KeyEvent) {
	if ev.Kind == KeyPress {
		k.keys++
	}
}

type testScrimOverlay struct {
	widgetseal.Impl
	size      Size
	dismissed int
	onDismiss func()
}

func (s *testScrimOverlay) Layout(c Constraints, _ Env) Size { return c.Constrain(s.size) }
func (s *testScrimOverlay) Paint(dst *Canvas, r Rect) {
	dst.HitPointer(r, s)
}
func (s *testScrimOverlay) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerDown {
		s.dismissed++
		if s.onDismiss != nil {
			s.onDismiss()
		}
		return true
	}
	return false
}

type testLayeredWidget struct {
	widgetseal.Impl
	under Widget
	over  Widget
}

func (l *testLayeredWidget) Layout(c Constraints, env Env) Size {
	s := MeasureWidget(l.under, c, env)
	if l.over != nil {
		MeasureWidget(l.over, c, env)
	}
	return s
}

func (l *testLayeredWidget) Paint(dst *Canvas, r Rect) {
	dst.Paint(l.under, r)
	if l.over != nil {
		dst.Paint(l.over, r)
	}
}

type testFocusParentWithChildButton struct {
	widgetseal.Impl
	size   Size
	keys   int
	clicks int
}

func (f *testFocusParentWithChildButton) Layout(c Constraints, _ Env) Size {
	return c.Constrain(f.size)
}
func (f *testFocusParentWithChildButton) Paint(dst *Canvas, r Rect) {
	dst.HitKey(r, f)
	inner := Rct(Pt(r.Origin.X+10, r.Origin.Y+10), Sz(r.Size.W-20, r.Size.H-20))
	dst.HitPointer(inner, f)
}
func (f *testFocusParentWithChildButton) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerDown {
		f.clicks++
		return true
	}
	return false
}
func (f *testFocusParentWithChildButton) HandleKey(ev KeyEvent) {
	if ev.Kind == KeyPress {
		f.keys++
	}
}

func TestPointerDownFocusOccludedByModalScrimAndOverlay(t *testing.T) {
	t.Parallel()

	// 1. Clicking an opaque pointer overlay above a focusable widget must NOT focus the widget underneath.
	under := &testKeyBox{size: Sz(200, 100)}
	scrim := &testScrimOverlay{size: Sz(200, 100)}
	layer := &testLayeredWidget{under: under, over: scrim}

	p := NewProbe(layer, Sz(200, 100))
	defer p.Close()
	p.Frame()

	p.Click(Pt(50, 50))
	if scrim.dismissed != 1 {
		t.Fatalf("scrim dismissed = %d, want 1", scrim.dismissed)
	}
	if under.clicks != 0 {
		t.Fatalf("underlying widget received click under scrim: %d", under.clicks)
	}
	p.Key("a")
	if under.keys != 0 {
		t.Fatalf("underlying widget was focused through scrim and received %d key events", under.keys)
	}

	// 2. Clicking a child pointer region inside a focusable ancestor MUST still focus the ancestor.
	parent := &testFocusParentWithChildButton{size: Sz(200, 100)}
	p2 := NewProbe(parent, Sz(200, 100))
	defer p2.Close()
	p2.Frame()

	p2.Click(Pt(50, 50))
	if parent.clicks != 1 {
		t.Fatalf("child button clicks = %d, want 1", parent.clicks)
	}
	p2.Key("a")
	if parent.keys != 1 {
		t.Fatalf("focusable ancestor keys = %d, want 1", parent.keys)
	}
}

func TestTimelineInfiniteRepeatWithOnDoneLargeJumpIsBounded(t *testing.T) {
	t.Parallel()

	var doneCount int
	tl := Timeline(10 * time.Millisecond).Repeat(-1).Alternate().OnDone(func() {
		doneCount++
	})

	start := time.Now()
	tl.Play()
	// First step anchors tl.start at t0.
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !tl.step(t0) {
		t.Fatal("timeline stopped on initial step")
	}
	// Jump 1 hour ahead (360,000 cycles at 10ms each).
	if !tl.step(t0.Add(time.Hour)) {
		t.Fatal("infinite timeline stopped after 1h jump")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("1h jump took %v, expected O(1) fast-forward", elapsed)
	}
	if doneCount > maxDoneCallbacksPerStep+1 {
		t.Fatalf("doneCount = %d, want bounded <= %d", doneCount, maxDoneCallbacksPerStep+1)
	}
	v := reactive.Peek(tl)
	if math.IsNaN(v) || v < 0 || v > 1 {
		t.Fatalf("timeline progress = %v, want in [0, 1]", v)
	}
}

func TestRestorePlacementSyncsSignalsBeforeStart(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	// Seed a saved placement of 1000x700 maximized on laptop.
	seed := rememberingApp(t, dir)
	openRemembering(seed.MainWindow())
	seed.MainWindow().remembered = placement.Record{
		Position:  &Point{X: 100, Y: 80},
		Width:     1000,
		Height:    700,
		Maximized: true,
		Screen:    &placement.Monitor{ID: "laptop", Name: "Built-in"},
	}
	seed.Close()

	// Reopen a fresh app with different Config defaults; Setup/build must see the
	// restored 1000x700 maximized values immediately.
	var seenViewport Size
	var seenState WindowState
	var app *App
	app = New(Config{Title: "Notes", Width: 640, Height: 480, PlacementKey: "main"}, func() Widget {
		seenViewport = reactive.Peek(app.MainWindow().Viewport())
		seenState = reactive.Peek(app.MainWindow().State())
		return sized(0, 0)
	})
	app.placements = &placementStore{path: filepath.Join(dir, "windows.json")}
	defer app.Close()

	app.MainWindow().prepareStart(testScreens)

	if seenViewport != Sz(1000, 700) {
		t.Fatalf("builder saw Viewport = %+v, want 1000x700", seenViewport)
	}
	if seenState != WindowMaximized {
		t.Fatalf("builder saw State = %v, want WindowMaximized", seenState)
	}
}

type testSemanticLabel struct {
	widgetseal.Impl
	size     Size
	role     Role
	name     string
	disabled bool
}

func (l *testSemanticLabel) Layout(c Constraints, _ Env) Size { return c.Constrain(l.size) }
func (l *testSemanticLabel) Paint(dst *Canvas, r Rect) {
	dst.Leaf(r, SemanticsNode{
		Role:     l.role,
		Name:     l.name,
		Disabled: l.disabled,
	})
}

func TestProbeFindTextAndFindSemantics(t *testing.T) {
	t.Parallel()

	label := &testSemanticLabel{size: Sz(120, 24), role: RoleText, name: "Hello world"}
	disabledBtn := &testSemanticLabel{size: Sz(120, 24), role: RoleButton, name: "Submit", disabled: true}

	p := NewProbe(&testLayeredWidget{under: label, over: disabledBtn}, Sz(200, 100))
	defer p.Close()
	p.Frame()

	// Plain non-interactive label is not a hit region, so Find returns false,
	// while FindText locates it in the semantics tree.
	if _, ok := p.Find("Hello world"); ok {
		t.Fatal("Find matched non-interactive label without hit region")
	}
	if node, ok := p.FindText("Hello world"); !ok || node.Name != "Hello world" {
		t.Fatalf("FindText(\"Hello world\") = (%+v, %v), want match", node, ok)
	}
	if _, ok := p.FindText("Missing"); ok {
		t.Fatal("FindText matched nonexistent text")
	}

	// Disabled button with semantics only is located by FindSemantics with role + name.
	if node, ok := p.FindSemantics(RoleButton, "Submit"); !ok || !node.Disabled {
		t.Fatalf("FindSemantics(RoleButton, \"Submit\") = (%+v, %v), want disabled button", node, ok)
	}
	if _, ok := p.FindSemantics(RoleCheckbox, "Submit"); ok {
		t.Fatal("FindSemantics matched wrong role")
	}
}

func FuzzTimelineAdvance(f *testing.F) {
	f.Add(int64(10), int64(3600000), -1, true, true)
	f.Add(int64(16), int64(0), 0, false, false)
	f.Add(int64(5), int64(500), 100, true, true)
	f.Add(int64(1), int64(-100), -1, false, true)

	f.Fuzz(func(t *testing.T, durMs int64, jumpMs int64, repeat int, alternate bool, withOnDone bool) {
		if durMs < 0 || durMs > 10_000 {
			return
		}
		if jumpMs < -10_000 || jumpMs > 24*60*60*1000 {
			return
		}
		if repeat < -1 || repeat > 10_000 {
			return
		}
		tl := Timeline(time.Duration(durMs) * time.Millisecond).Repeat(repeat)
		if alternate {
			tl.Alternate()
		}
		calls := 0
		if withOnDone {
			tl.OnDone(func() { calls++ })
		}
		tl.Play()
		t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		tl.step(t0)
		tl.step(t0.Add(time.Duration(jumpMs) * time.Millisecond))

		if calls > maxDoneCallbacksPerStep+2 {
			t.Fatalf("OnDone called %d times in single step, want bounded <= %d", calls, maxDoneCallbacksPerStep+2)
		}
		v := reactive.Peek(tl)
		if math.IsNaN(v) || v < 0 || v > 1 {
			t.Fatalf("timeline progress out of [0,1]: %v", v)
		}
	})
}

type fuzzHandler struct{ id int }

func (*fuzzHandler) HandlePointer(PointerEvent) bool { return true }
func (*fuzzHandler) HandleKey(KeyEvent)              {}

func FuzzInputFocusOcclusion(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8}, uint8(50), uint8(50))
	f.Add([]byte{0xff, 0x0f, 0xf0, 0xaa, 0x55}, uint8(10), uint8(10))

	f.Fuzz(func(t *testing.T, spec []byte, px uint8, py uint8) {
		n := len(spec) / 2
		if n == 0 {
			return
		}
		if n > 12 {
			n = 12
		}

		scopeOwner := new(int)
		scope := &focusScope{owner: scopeOwner}
		regions := make([]hitRegion, n)
		for i := 0; i < n; i++ {
			flags := spec[2*i]
			pSpec := spec[2*i+1]
			h := &fuzzHandler{id: i}

			x := float64(pSpec&0x0f) * 8
			y := float64((pSpec>>4)&0x0f) * 8
			r := hitRegion{
				rect: Rct(Pt(x, y), Sz(80, 80)),
			}
			if flags&1 != 0 {
				r.pointer = h
			}
			if flags&2 != 0 {
				r.key = h
			}
			if flags&4 != 0 {
				r.scope = scope
			}
			if flags&8 != 0 && i > 0 {
				// Pick a strictly earlier region as parent (mirrors paint order invariant).
				r.parent = int32(int(pSpec)%i) + 1
			}
			regions[i] = r
		}

		var in inputState
		in.setRegions(regions, nil, regionIndex{scopeAt: -1})
		pt := Pt(float64(px%160), float64(py%160))

		// Find topmost pointer blocker under pt.
		blocker := int32(-1)
		activeScope := in.activeScope()
		for i := len(regions) - 1; i >= 0; i-- {
			if regions[i].pointer != nil && regions[i].contains(pt) && regions[i].inScope(activeScope) {
				blocker = int32(i)
				break
			}
		}

		target := in.focusTargetAt(pt, blocker)
		if target == nil {
			return
		}
		if target.key == nil || !target.contains(pt) || !target.inScope(activeScope) {
			t.Fatalf("focus target violates containment/scope invariant: %+v", target)
		}
		targetIdx := int32(-1)
		for i := range regions {
			if &regions[i] == target {
				targetIdx = int32(i)
				break
			}
		}
		if blocker >= 0 && targetIdx < blocker && !in.isAncestorOf(targetIdx, blocker) {
			t.Fatalf("focus landed on occluded region %d beneath non-descendant blocker %d", targetIdx, blocker)
		}
	})
}
