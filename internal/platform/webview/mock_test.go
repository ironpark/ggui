package webview

import (
	"image"
	"testing"

	"github.com/ironpark/ggwd"
)

// The mock is what the host's tests and every backend's portable tests are
// written against, so what it promises of the optional interfaces is pinned.

func TestMockViewOptionalInterfaces(t *testing.T) {
	d := NewMockDriver(RenderUnderlay)
	v, err := d.Create(Config{}, HostTarget{Generation: 1}, Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := v.(Presenter); !ok {
		t.Error("MockView is not a Presenter")
	}
	if _, ok := v.(KeyInputView); !ok {
		t.Error("MockView is not a KeyInputView")
	}
	if _, ok := v.(CursorView); !ok {
		t.Error("MockView is not a CursorView")
	}
	if _, ok := v.(WindowMoveView); !ok {
		t.Error("MockView is not a WindowMoveView")
	}
	if _, ok := v.(VisibleRegionView); !ok {
		t.Error("MockView is not a VisibleRegionView")
	}
	if _, ok := v.(PopupCloseBinder); !ok {
		t.Error("MockView is not a PopupCloseBinder")
	}
	// Implementing PointerInputView changes how the host routes the pointer,
	// so a view has it only when asked for.
	if _, ok := v.(PointerInputView); ok {
		t.Error("MockView is a PointerInputView without MockDriver.PointerInput")
	}
	if _, ok := Driver(d).(PaintDrainer); !ok {
		t.Error("MockDriver is not a PaintDrainer")
	}

	d.PointerInput = true
	pv, err := d.Create(Config{}, HostTarget{Generation: 1}, Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	in, ok := pv.(PointerInputView)
	if !ok {
		t.Fatal("with MockDriver.PointerInput the view is not a PointerInputView")
	}
	if _, ok := pv.(Presenter); !ok {
		t.Error("the pointer view lost the MockView's other interfaces")
	}
	in.SendPointer(PointerInput{Kind: PointerDown, X: 3, Y: 4, Button: PointerButtonLeft, Buttons: PointerButtonLeft.Mask()})
	in.SendWheel(WheelInput{X: 1, Y: 2, DeltaY: -40})
	mv := d.Views[1]
	if got := mv.PointerInputs(); len(got) != 1 || got[0].Kind != PointerDown || got[0].X != 3 || got[0].Buttons != 1 {
		t.Errorf("recorded pointer input %+v", got)
	}
	if got := mv.WheelInputs(); len(got) != 1 || got[0].DeltaY != -40 {
		t.Errorf("recorded wheel input %+v", got)
	}
}

func TestPointerButtonMask(t *testing.T) {
	want := map[PointerButton]uint8{PointerButtonNone: 0, PointerButtonLeft: 1, PointerButtonMiddle: 2, PointerButtonRight: 4, PointerButton(9): 0}
	for b, m := range want {
		if got := b.Mask(); got != m {
			t.Errorf("PointerButton(%d).Mask() = %d, want %d", b, got, m)
		}
	}
}

func TestMockViewRecordsHostCalls(t *testing.T) {
	d := NewMockDriver(RenderTexture)
	invalidations := 0
	view, _ := d.Create(Config{}, HostTarget{Generation: 7}, Callbacks{
		OnInvalidate: func(gen uint64) {
			if gen != 7 {
				t.Errorf("OnInvalidate carried generation %d, want 7", gen)
			}
			invalidations++
		},
	})
	v := d.Views[0]

	if !v.Presentable() {
		t.Fatal("a view is presentable unless its driver creates it pending")
	}
	v.SetPresentable(true)
	if invalidations != 0 {
		t.Fatal("SetPresentable with no change invalidated")
	}
	v.SetPresentable(false)
	v.SetPresentable(false)
	v.SetPresentable(true)
	if invalidations != 2 {
		t.Fatalf("two changes of Presentable invalidated %d times", invalidations)
	}
	v.SetCursor(ggwd.CursorShapePointer)
	v.SetCursor(ggwd.CursorShapePointer)
	if invalidations != 3 || view.(CursorView).Cursor() != ggwd.CursorShapePointer {
		t.Fatalf("SetCursor: %d invalidations, cursor %v", invalidations, view.(CursorView).Cursor())
	}

	kv := view.(KeyInputView)
	if !kv.SendKey(KeyInput{Key: ggwd.KeyA, Pressed: true}) {
		t.Error("SendKey reported the key refused")
	}
	v.RejectKeys(true)
	if kv.SendKey(KeyInput{Key: ggwd.KeyA}) {
		t.Error("SendKey reported the key taken after RejectKeys")
	}
	kv.SendText("a")
	if keys, texts := v.KeyInputs(), v.TextInputs(); len(keys) != 2 || !keys[0].Pressed || keys[1].Pressed || len(texts) != 1 || texts[0] != "a" {
		t.Errorf("recorded keys %+v and text %q", keys, texts)
	}
	v.ResetInputs()
	if len(v.KeyInputs()) != 0 || len(v.TextInputs()) != 0 {
		t.Error("ResetInputs left input recorded")
	}

	view.(WindowMoveView).WindowMoved()
	view.(WindowMoveView).WindowMoved()
	if v.WindowMoves() != 2 {
		t.Errorf("WindowMoves = %d, want 2", v.WindowMoves())
	}
	in := []image.Rectangle{image.Rect(0, 0, 10, 10), image.Rect(10, 0, 20, 5)}
	view.(VisibleRegionView).SetVisibleRegion(in)
	in[0] = image.Rect(99, 99, 100, 100) // the view keeps its own copy
	if region, sets := v.VisibleRegion(); sets != 1 || len(region) != 2 || region[0] != image.Rect(0, 0, 10, 10) {
		t.Errorf("VisibleRegion = %v (set %d times)", region, sets)
	}
	d.DrainOnPaint()
	d.DrainOnPaint()
	if d.Drains() != 2 {
		t.Errorf("Drains = %d, want 2", d.Drains())
	}

	d.CreatePending = true
	pending, _ := d.Create(Config{}, HostTarget{}, Callbacks{})
	if pending.(Presenter).Presentable() {
		t.Error("a view created with CreatePending is presentable")
	}
	view.Close()
	if v.Presentable() {
		t.Error("a closed view is presentable")
	}
}

func TestMockViewCrashAndKeyCallbacks(t *testing.T) {
	d := NewMockDriver(RenderUnderlay)
	type crash struct {
		gen   uint64
		fatal bool
		msg   string
	}
	var crashes []crash
	var keys []KeyEvent
	d.Create(Config{}, HostTarget{Generation: 3}, Callbacks{
		OnCrashed:          func(gen uint64, fatal bool, msg string) { crashes = append(crashes, crash{gen, fatal, msg}) },
		ShouldInterceptKey: func(ev KeyEvent) bool { return ev.Mods.Meta },
		OnKey:              func(_ uint64, ev KeyEvent) { keys = append(keys, ev) },
	})
	v := d.Views[0]
	v.SimulateCrash(3, false, "soft")
	if !v.Presentable() {
		t.Error("a recoverable crash left the view unpresentable")
	}
	v.SimulateCrash(3, true, "hard")
	if v.Presentable() {
		t.Error("a fatal crash left the view presentable")
	}
	if len(crashes) != 2 || crashes[0] != (crash{3, false, "soft"}) || crashes[1] != (crash{3, true, "hard"}) {
		t.Errorf("OnCrashed heard %+v", crashes)
	}
	// KeyA is the zero key: an event with only modifiers set still names it.
	if v.SimulateKey(KeyEvent{Key: ggwd.KeyA}) {
		t.Error("a key ShouldInterceptKey refused was reported intercepted")
	}
	if !v.SimulateKey(KeyEvent{Key: ggwd.KeyA, Mods: ggwd.Mods{Meta: true}}) || len(keys) != 1 || keys[0].Key != ggwd.KeyA {
		t.Errorf("an intercepted key reached OnKey as %+v", keys)
	}
}

func TestMockViewReparentReplays(t *testing.T) {
	d := NewMockDriver(RenderUnderlay)
	d.Create(Config{InitialURL: "https://a.example/"}, HostTarget{Generation: 1}, Callbacks{})
	v := d.Views[0]
	v.SimulateTitle(1, "A")
	v.Loading, v.Progress, v.CanBack = true, 0.5, true

	type state struct {
		url, title string
		loading    bool
		progress   float64
		back, fwd  bool
		closed     int
	}
	var got state
	record := Callbacks{
		OnURL:      func(_ uint64, u string) { got.url = u },
		OnTitle:    func(_ uint64, s string) { got.title = s },
		OnLoading:  func(_ uint64, b bool) { got.loading = b },
		OnProgress: func(_ uint64, f float64) { got.progress = f },
		OnNavState: func(_ uint64, b, f bool) { got.back, got.fwd = b, f },
		OnClosed:   func(uint64) { got.closed++ },
	}
	// Off by default, as the host's tests were written before the replay.
	if err := v.Reparent(HostTarget{Generation: 2}, record); err != nil {
		t.Fatal(err)
	}
	if got != (state{}) {
		t.Fatalf("Reparent replayed %+v without ReplayOnReparent", got)
	}
	d.ReplayOnReparent = true
	if err := v.Reparent(HostTarget{Generation: 3}, record); err != nil {
		t.Fatal(err)
	}
	if want := (state{url: "https://a.example/", title: "A", loading: true, progress: 0.5, back: true}); got != want {
		t.Fatalf("Reparent replayed %+v, want %+v", got, want)
	}
}

func TestMockPopupCloseBeforeCallbacks(t *testing.T) {
	d := NewMockDriver(RenderUnderlay)
	var child View
	d.Create(Config{}, HostTarget{Generation: 1}, Callbacks{
		OnPopup: func(_ uint64, c View, _ string) { child = c },
	})
	opener := d.Views[0]

	// Closed by the page while no callbacks are bound: the bound function
	// hears at once, and OnClosed is kept for the first Reparent.
	mv := opener.SimulatePopup(1, "https://popup.example/")
	bound := 0
	child.(PopupCloseBinder).BindPopupClose(func() { bound++ })
	mv.SimulateClosed(0)
	mv.SimulateClosed(0)
	if bound != 1 {
		t.Fatalf("the bound close ran %d times, want once", bound)
	}
	closed := 0
	cb := Callbacks{OnClosed: func(gen uint64) {
		if gen != 5 {
			t.Errorf("the replayed OnClosed carried generation %d, want the new target's 5", gen)
		}
		closed++
	}}
	if err := child.Reparent(HostTarget{Generation: 5}, cb); err != nil {
		t.Fatal(err)
	}
	if closed != 1 {
		t.Fatalf("Reparent replayed the buffered OnClosed %d times, want once", closed)
	}
	if err := child.Reparent(HostTarget{Generation: 5}, cb); err != nil || closed != 1 {
		t.Fatalf("a second Reparent replayed it again (%d) or failed (%v)", closed, err)
	}

	// Bound after the page already closed it: called at once.
	late := opener.SimulatePopup(1, "https://popup.example/2")
	late.SimulateClosed(0)
	ran := false
	child.(PopupCloseBinder).BindPopupClose(func() { ran = true })
	if !ran {
		t.Fatal("BindPopupClose on a popup already closed did not call the function at once")
	}
}
