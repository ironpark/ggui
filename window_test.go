package ggui

import (
	"context"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
)

func TestConfigOptionsMapWindowFields(t *testing.T) {
	t.Parallel()
	at := Pt(10, 20)
	o := Config{Title: "t", Width: 300, Height: 200, MinWidth: 100, MaxHeight: 400, Position: &at,
		Frameless: true, AlwaysOnTop: true, Transparent: true, Hidden: true, Maximized: true, Unfocused: true}.options()
	if !o.Undecorated || !o.Floating || !o.Transparent || !o.Hidden || !o.Maximized || !o.Unfocused {
		t.Fatalf("flags not carried over: %+v", o)
	}
	if o.Position == nil || o.Position.X != 10 || o.Position.Y != 20 || o.MinWidth != 100 || o.MaxHeight != 400 {
		t.Fatalf("geometry not carried over: %+v", o)
	}
}

func TestWindowControlBeforeOpenChangesConfig(t *testing.T) {
	t.Parallel()
	a := New(Config{Title: "a"}, func() Widget { return sized(0, 0) })
	defer a.Close()
	w := a.MainWindow()
	w.SetTitle("b")
	w.SetSize(Sz(320, 240))
	w.SetPosition(Pt(5, 6))
	w.Hide()
	if w.Title() != "b" || w.Size() != Sz(320, 240) || w.Position() != Pt(5, 6) || w.Visible() {
		t.Fatalf("got %q %v %v visible=%t", w.Title(), w.Size(), w.Position(), w.Visible())
	}
}

func TestOpenWindowBeforeRunWaits(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	w, err := a.OpenWindow(Config{Title: "second"}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	if got := a.Windows(); len(got) != 2 || got[0] != a.MainWindow() || got[1] != w || w.App() != a {
		t.Fatalf("windows = %v", got)
	}
	w.Close()
	if got := a.Windows(); len(got) != 1 {
		t.Fatalf("closed window still listed: %v", got)
	}
	a.Close()
	if !a.Closed() || !a.MainWindow().Closed() || len(a.Windows()) != 0 {
		t.Fatal("Close left a window open")
	}
}

func TestCurrentHostFindsTheProbe(t *testing.T) {
	t.Parallel()
	var built, clicked Host
	p := ProbeBuilder(func() Widget {
		built = CurrentHost()
		return tapped(sized(20, 20), func() { clicked = CurrentHost() })
	}, Sz(100, 100))
	defer p.Close()
	p.Click(Pt(5, 5))
	if built != Host(p) || clicked != Host(p) {
		t.Fatalf("CurrentHost = %v, %v; want the probe", built, clicked)
	}
	if currentWindowIn(p) != nil {
		t.Fatal("CurrentWindow under a probe is not nil")
	}
}

// currentWindowIn runs CurrentWindow inside p's tree.
func currentWindowIn(p *Probe) (w *Window) {
	p.Post(func() { w = CurrentWindow() })
	p.Frame()
	return w
}

func TestAsyncDeliversOnTheUIThread(t *testing.T) {
	t.Parallel()
	result := State("")
	p := NewProbe(readsAtLayout(result), Sz(100, 20))
	defer p.Close()
	p.Frame()
	started := make(chan struct{})
	p.Do(func(u UI) {
		u.Async(started, func(_ context.Context, ready chan struct{}) (string, error) { <-ready; return "done", nil }, func(u UI, s string, _ error) { u.Set(result, s) })
	})
	p.Frame()
	close(started)
	deadline := time.Now().Add(2 * time.Second)
	for reactive.Peek(result) == "" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		p.Frame()
	}
	if got := reactive.Peek(result); got != "done" {
		t.Fatalf("result = %q", got)
	}
}

func TestWindowSettersBeforeOpenShapeTheConfig(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	w := a.MainWindow()
	icon := []image.Image{image.NewRGBA(image.Rect(0, 0, 16, 16))}
	w.SetSizeLimits(Sz(200, 100), Sz(0, 900))
	w.SetResizable(true)
	w.SetFrameless(true)
	w.SetAlwaysOnTop(true)
	w.SetIcon(icon)
	w.Maximize()
	o := w.cfg.options()
	if o.MinWidth != 200 || o.MinHeight != 100 || o.MaxHeight != 900 {
		t.Fatalf("size limits not carried to the window options: %+v", o)
	}
	if !w.cfg.Resizable || !o.Undecorated || !o.Floating || !o.Maximized || len(w.cfg.Icon) != 1 {
		t.Fatalf("config %+v, options %+v; want resizable, frameless, on top, maximized, with the icon", w.cfg, o)
	}
	w.Restore()
	w.Hide()
	if w.cfg.Maximized || w.Visible() {
		t.Fatalf("after Restore and Hide: maximized %v, visible %v", w.cfg.Maximized, w.Visible())
	}
	w.Show()
	if !w.Visible() {
		t.Fatal("Show before the window opened left it hidden")
	}
	// The rest wait for a native window and do nothing before one.
	w.Minimize()
	w.SetFullscreen(true)
	w.Focus()
	w.RequestAttention()
	if w.Screen() != (Screen{}) || Screens() != nil {
		t.Fatal("a window that is not open reports a screen")
	}
}

func TestWindowReadablesStartFromTheConfig(t *testing.T) {
	t.Parallel()
	a := New(Config{Width: 320, Height: 240, Maximized: true, Unfocused: true}, func() Widget { return sized(0, 0) })
	defer a.Close()
	w := a.MainWindow()
	if reactive.Peek(w.Focused()) || reactive.Peek(w.Viewport()) != Sz(320, 240) || reactive.Peek(w.State()) != WindowMaximized {
		t.Fatalf("focused %v, viewport %v, state %v; want unfocused, 320x240, maximized",
			reactive.Peek(w.Focused()), reactive.Peek(w.Viewport()), reactive.Peek(w.State()))
	}
	b := New(Config{}, func() Widget { return sized(0, 0) })
	defer b.Close()
	bw := b.MainWindow()
	if !reactive.Peek(bw.Focused()) || reactive.Peek(bw.State()) != WindowNormal {
		t.Fatal("a window configured with nothing does not start focused and normal")
	}
}

func TestAppSetClipboardAndDialogsFallBackToThePlatform(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	clip := &platform.MemoryClipboard{}
	dialogs := &platform.StubFilePicker{}
	if a.SetClipboard(clip).SetDialogs(dialogs) != a {
		t.Fatal("the setters do not chain")
	}
	if a.Clipboard() != clip || a.Dialogs() != dialogs {
		t.Fatal("the app did not take the clipboard and dialogs")
	}
	if a.MainWindow().Clipboard() != clip || a.MainWindow().Dialogs() != dialogs {
		t.Fatal("the main window did not inherit the app clipboard and dialogs")
	}
	a.SetClipboard(nil).SetDialogs(nil)
	if a.Clipboard() == nil || a.Clipboard() == platform.Clipboard(clip) || a.Dialogs() == nil || a.Dialogs() == platform.Dialogs(dialogs) {
		t.Fatal("nil did not restore the platform clipboard and dialogs")
	}
	if a.MainWindow().Clipboard() == nil || a.MainWindow().Clipboard() == platform.Clipboard(clip) ||
		a.MainWindow().Dialogs() == nil || a.MainWindow().Dialogs() == platform.Dialogs(dialogs) {
		t.Fatal("nil did not restore the main window's platform clipboard and dialogs")
	}
}

func TestAppQuitEndsRunAtTheNextEvent(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	extra, err := a.OpenWindow(Config{}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	// Events for no window, and a wake before the app runs, do nothing.
	if err := a.handleEvent(ggwd.FrameEvent{}); err != nil {
		t.Fatalf("an event for no window gave %v", err)
	}
	if err := a.handleEvent(ggwd.WakeEvent{}); err != nil {
		t.Fatalf("a wake before Run gave %v", err)
	}
	if a.Closed() {
		t.Fatal("an ignored event closed the app")
	}
	a.Quit()
	if err := a.handleEvent(ggwd.WakeEvent{}); err != ggwd.Termination {
		t.Fatalf("the event after Quit gave %v, want Termination", err)
	}
	if !a.Closed() || !extra.Closed() || len(a.Windows()) != 0 {
		t.Fatal("Quit left a window open")
	}
}

func TestEventWindowIsTheWindowEachEventNames(t *testing.T) {
	t.Parallel()
	nw := new(ggwd.Window)
	for _, ev := range []ggwd.Event{
		ggwd.FrameEvent{Window: nw}, ggwd.ResizeEvent{Window: nw}, ggwd.MoveEvent{Window: nw}, ggwd.FocusEvent{Window: nw},
		ggwd.WindowStateEvent{Window: nw}, ggwd.CloseEvent{Window: nw}, ggwd.ClosedEvent{Window: nw}, ggwd.KeyEvent{Window: nw},
		ggwd.TextEvent{Window: nw}, ggwd.CompositionEvent{Window: nw}, ggwd.MouseMoveEvent{Window: nw},
		ggwd.MouseEnterEvent{Window: nw}, ggwd.MouseButtonEvent{Window: nw},
		ggwd.ScrollEvent{Window: nw}, ggwd.TouchEvent{Window: nw}, ggwd.DragEvent{Window: nw}, ggwd.DropEvent{Window: nw},
	} {
		if got := eventWindow(ev); got != nw {
			t.Errorf("eventWindow(%T) = %p, want the event's window", ev, got)
		}
	}
	for _, ev := range []ggwd.Event{ggwd.StartEvent{}, ggwd.WakeEvent{}, ggwd.SystemColorModeEvent{}, ggwd.MonitorEvent{}} {
		if got := eventWindow(ev); got != nil {
			t.Errorf("eventWindow(%T) = %p, want none", ev, got)
		}
	}
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	if a.windowFor(nw) != nil {
		t.Fatal("a native window the app never made was matched to one of its windows")
	}
}

func TestWindowStateFollowsTheStateEvents(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	w := a.MainWindow()
	for _, c := range []struct {
		from ggwd.WindowState
		want WindowState
	}{
		{ggwd.WindowStateMaximized, WindowMaximized},
		{ggwd.WindowStateMinimized, WindowMinimized},
		{ggwd.WindowStateFullscreen, WindowFullscreen},
		{ggwd.WindowStateNormal, WindowNormal},
	} {
		if err := w.handle(ggwd.WindowStateEvent{State: c.from}); err != nil {
			t.Fatal(err)
		}
		w.runPosted()
		if got := reactive.Peek(w.State()); got != c.want {
			t.Errorf("after a WindowStateEvent of %d, state %v; want %v", c.from, got, c.want)
		}
	}
}

func TestAWindowBuildsTheTreeOnlyOnceSomethingReadsIt(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	w := a.MainWindow()
	if w.semWanted.Load() {
		t.Fatal("a window nobody asked builds its accessibility tree")
	}
	c := &Canvas{}
	c.fs().semOff = true
	c.Leaf(Rct(Pt(0, 0), Sz(10, 10)), SemanticsNode{Role: RoleText, Name: "x"})
	if len(c.fs().sem) != 0 {
		t.Fatal("a frame with the tree off recorded a node")
	}
	w.canvas.fs().semOff = true
	w.PerformAction(NodeID{Role: RoleButton}, SemanticsAction{Kind: ActionPress})
	if w.performs.Load() != 1 {
		t.Fatal("a pending PerformAction does not keep the tree on")
	}
	w.runPosted()
	if !w.hasPosted() {
		t.Fatal("PerformAction ran against a frame that built no tree instead of waiting for one")
	}
	w.canvas.fs().semOff = false // the frame the pending PerformAction asked for
	w.runPosted()
	if w.hasPosted() || w.performs.Load() != 0 {
		t.Fatal("PerformAction kept waiting once a frame built the tree")
	}
	if w.semWanted.Load() {
		t.Fatal("a PerformAction left the tree on after it ran")
	}
	b := New(Config{}, func() Widget { return sized(0, 0) })
	defer b.Close()
	bw := b.MainWindow()
	bw.Semantics()
	if !bw.semWanted.Load() {
		t.Fatal("Semantics did not turn the tree on")
	}
}

func TestAppUsesNativeModifierSnapshot(t *testing.T) {
	t.Parallel()
	a := &Window{}
	a.handle(ggwd.KeyEvent{Key: ggwd.KeyA, Pressed: true, Modifiers: ggwd.Mods{Meta: true}})
	if !a.takeInput().mods.Meta {
		t.Fatal("native modifier snapshot was lost without a separate modifier key event")
	}
}

func TestAppKeepsModifierOnQueuedKeyPress(t *testing.T) {
	t.Parallel()
	a := &Window{}
	for _, e := range []ggwd.KeyEvent{
		{Key: ggwd.KeyMetaLeft, Pressed: true},
		{Key: ggwd.KeyO, Pressed: true},
		{Key: ggwd.KeyO},
		{Key: ggwd.KeyMetaLeft},
	} {
		if err := a.handle(e); err != nil {
			t.Fatal(err)
		}
	}
	f := a.takeInput()
	if !f.mods.Meta {
		t.Fatal("Cmd+O lost its modifier when Cmd was released before the frame")
	}
	if a.keyboard.Mods().Meta {
		t.Fatal("released modifier remains held")
	}
}

func TestPointerEventsCarryTheirModifiers(t *testing.T) {
	t.Parallel()
	for _, e := range []ggwd.Event{
		ggwd.MouseButtonEvent{Button: ggwd.MouseButtonLeft, Pressed: true, Modifiers: ggwd.Mods{Shift: true}},
		ggwd.ScrollEvent{Y: -1, Modifiers: ggwd.Mods{Shift: true}},
	} {
		a := &Window{}
		if err := a.handle(e); err != nil {
			t.Fatal(err)
		}
		if !a.takeInput().mods.Shift {
			t.Errorf("%T: a modifier held as it arrived, with no KeyEvent for it, was lost", e)
		}
	}
}

// A modifier whose release the window system never reported, taken by a
// system shortcut or an input source switch, is let go by the next event
// that says it is not held.
func TestLostModifierReleaseIsForgotten(t *testing.T) {
	t.Parallel()
	for _, later := range []ggwd.Event{
		ggwd.KeyEvent{Key: ggwd.KeyA, Pressed: true},
		ggwd.MouseButtonEvent{Button: ggwd.MouseButtonLeft, Pressed: true},
		ggwd.ScrollEvent{Y: -1},
	} {
		a := &Window{}
		if err := a.handle(ggwd.KeyEvent{Key: ggwd.KeyShiftLeft, Pressed: true, Modifiers: ggwd.Mods{Shift: true}}); err != nil {
			t.Fatal(err)
		}
		a.takeInput()
		if err := a.handle(later); err != nil {
			t.Fatal(err)
		}
		if a.takeInput().mods.Shift || a.keyboard.Mods().Shift {
			t.Errorf("after %T Shift is still held", later)
		}
	}
	// One the event says is held stays held.
	a := &Window{}
	a.handle(ggwd.KeyEvent{Key: ggwd.KeyShiftLeft, Pressed: true, Modifiers: ggwd.Mods{Shift: true}})
	a.handle(ggwd.KeyEvent{Key: ggwd.KeyA, Pressed: true, Modifiers: ggwd.Mods{Shift: true}})
	a.takeInput()
	if !a.keyboard.Mods().Shift {
		t.Error("a held Shift was let go")
	}
}

// The fingers lifting reaches the widgets though it moves nothing, and is
// not lost to the momentum that follows within the frame.
func TestScrollPhaseReachesTheFrame(t *testing.T) {
	t.Parallel()
	a := &Window{}
	for _, e := range []ggwd.ScrollEvent{
		{X: -1, Phase: ggwd.ScrollPhaseChanged},
		{Phase: ggwd.ScrollPhaseEnded},
		{X: -0.5, Phase: ggwd.ScrollPhaseMomentum},
	} {
		if err := a.handle(e); err != nil {
			t.Fatal(err)
		}
	}
	if f := a.takeInput(); f.phase != ScrollPhaseEnded || f.wheel.X != -1.5 {
		t.Fatalf("phase %v wheel %v", f.phase, f.wheel)
	}
	a.handle(ggwd.ScrollEvent{Phase: ggwd.ScrollPhaseEnded})
	if f := a.takeInput(); f.phase != ScrollPhaseEnded || f.wheel != (Point{}) {
		t.Fatalf("a lift alone: phase %v wheel %v", f.phase, f.wheel)
	}
}

func TestTheInspectorChordReachesNoWidget(t *testing.T) {
	t.Parallel()
	w := &Window{cfg: Config{Inspector: "f1"}, inspectChord: MustChord("f1")}
	for _, e := range []ggwd.KeyEvent{
		{Key: ggwd.KeyF1, Pressed: true},
		{Key: ggwd.KeyF1, Pressed: true, Repeat: true},
		{Key: ggwd.KeyA, Pressed: true},
	} {
		if err := w.handle(e); err != nil {
			t.Fatal(err)
		}
	}
	if keys := w.takeInput().keys; len(keys) != 1 || keys[0] != ggwd.KeyA {
		t.Fatalf("keys = %v; want only A, the inspector's F1 kept from the widgets", keys)
	}
}

// A precise scroll, a trackpad's, is taken in the logical pixels it moves,
// apart from a wheel's notches in the same frame.
func TestAPreciseScrollIsTakenInPixels(t *testing.T) {
	t.Parallel()
	a := &Window{}
	for _, e := range []ggwd.Event{
		ggwd.ScrollEvent{Y: -1.5, Precise: true, Phase: ggwd.ScrollPhaseChanged},
		ggwd.ScrollEvent{Y: -1},
	} {
		if err := a.handle(e); err != nil {
			t.Fatal(err)
		}
	}
	f := a.takeInput()
	if f.wheelPx != Pt(0, -1.5*ggwd.PreciseLine) || f.wheel != Pt(0, -1) {
		t.Fatalf("took %v pixels and %v notches", f.wheelPx, f.wheel)
	}
}

func TestSetSizeAndSetSizeLimitsRoundFractionalSizes(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	w := a.MainWindow()

	// Fractional logical sizes produced by 150% and 125% displays round to the
	// nearest integer DIP instead of truncating down by 1px.
	w.SetSize(Sz(1000.0/1.5, 1001.0/1.25)) // 666.666..., 800.8
	if got := w.Size(); got != Sz(667, 801) {
		t.Fatalf("SetSize fractional = %v, want 667×801", got)
	}
	w.SetSize(Sz(1199.0/1.5, 599.5)) // 799.333..., 599.5
	if got := w.Size(); got != Sz(799, 600) {
		t.Fatalf("SetSize fractional = %v, want 799×600", got)
	}

	w.SetSizeLimits(Sz(300.6, 200.4), Sz(1000.0/1.5, 0))
	o := w.cfg.options()
	if o.MinWidth != 301 || o.MinHeight != 200 || o.MaxWidth != 667 || o.MaxHeight != 0 {
		t.Fatalf("SetSizeLimits fractional = min(%v,%v) max(%v,%v), want min(301,200) max(667,0)",
			o.MinWidth, o.MinHeight, o.MaxWidth, o.MaxHeight)
	}

	// Zero and negative sentinels stay intact; NaN/Inf safely map to 0.
	w.SetSizeLimits(Sz(-1, 0), Sz(math.NaN(), math.Inf(1)))
	if w.cfg.MinWidth != -1 || w.cfg.MinHeight != 0 || w.cfg.MaxWidth != 0 || w.cfg.MaxHeight != 0 {
		t.Fatalf("SetSizeLimits sentinels = min(%d,%d) max(%d,%d), want min(-1,0) max(0,0)",
			w.cfg.MinWidth, w.cfg.MinHeight, w.cfg.MaxWidth, w.cfg.MaxHeight)
	}
}

func TestAppSetupOutlivesMainWindowUntilAppClose(t *testing.T) {
	t.Parallel()
	src := State(1)
	seen := 0
	cleaned := false
	var post func(func())

	a := New(Config{Title: "main", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	a.Setup(func() {
		post = UIThread()
		reactive.Watch(src, func(v int) { seen = v })
		reactive.OnCleanup(func() { cleaned = true })
	})
	w2, err := a.OpenWindow(Config{Title: "second", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}
	a.startSetup()
	a.MainWindow().start()
	w2.start()

	// Closing the main window must NOT dispose App.Setup effects or cleanups.
	a.MainWindow().Close()
	if cleaned {
		t.Fatal("App.Setup cleanup ran when main window closed while a second window stayed open")
	}

	// Signals written after the main window closed must still flush on w2,
	// and UIThread captured in App.Setup must route onto the surviving window.
	postRan := false
	post(func() { postRan = true })
	reactive.Set(src, 7)
	w2.runPosted()
	w2.settle(Sz(80, 60))
	if !postRan {
		t.Fatal("UIThread from App.Setup did not deliver work to surviving second window")
	}
	if seen != 7 {
		t.Fatalf("App.Setup Watch saw %d after main window closed, want 7", seen)
	}

	// Disposing the App runs the App.Setup cleanup after all windows close.
	a.Close()
	if !cleaned {
		t.Fatal("App.Setup cleanup did not run on App.Close")
	}
}

func TestAppSetupQueuedWorkBeforeMainWindowCloseRunsOnSurvivingWindow(t *testing.T) {
	t.Parallel()
	var post func(func())
	a := New(Config{Title: "main", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	a.Setup(func() { post = UIThread() })
	w2, err := a.OpenWindow(Config{Title: "second", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.startSetup()
	a.MainWindow().start()
	w2.start()

	ran := false
	post(func() { ran = true }) // enqueued BEFORE main window closes
	a.MainWindow().Close()
	w2.runPosted()
	if !ran {
		t.Fatal("app-level work posted before main window closed was dropped")
	}
}

func TestAppSetupDoesNotReenterAndShortCircuitsOnCloseOrQuit(t *testing.T) {
	// Not parallel: c.onStart() runs process-wide appBeforeSetupHooks
	// (syspref, power, hotkey, badge) and updates global systemDark, which
	// would otherwise mutate global systemReducedMotion/systemAccentColor
	// while parallel tests run.
	resetSysprefTestState(t)
	prevDark := reactive.Peek(systemDark)
	defer reactive.Set(systemDark, prevDark)

	// Re-entering startSetup (as OpenWindow -> w.open does) must not recurse.
	runs := 0
	a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
	a.Setup(func() {
		runs++
		if runs > 1 {
			t.Fatal("App.Setup re-entered recursively")
		}
		if _, err := a.OpenWindow(Config{Title: "extra"}, func() Widget { return sized(10, 10) }); err != nil {
			t.Fatal(err)
		}
		a.startSetup()
	})
	a.startSetup()
	a.Close()
	if runs != 1 {
		t.Fatalf("setup ran %d times, want 1", runs)
	}

	// Close inside first setup callback must dispose registered cleanup immediately
	// and skip subsequent setup callbacks.
	cleaned, secondRan := false, false
	b := New(Config{Title: "close-in-setup"}, func() Widget { return sized(10, 10) })
	b.Setup(func() {
		reactive.OnCleanup(func() { cleaned = true })
		b.Close()
		if !cleaned {
			t.Error("App.Close inside Setup did not run already-registered OnCleanup before returning")
		}
	})
	b.Setup(func() { secondRan = true })
	b.startSetup()
	if secondRan {
		t.Fatal("second App.Setup callback ran after App.Close")
	}

	// Quit inside Setup must stop onStart before building any window.
	built := false
	c := New(Config{Title: "quit-in-setup"}, func() Widget { built = true; return sized(10, 10) })
	c.Setup(func() { c.Quit() })
	if err := c.onStart(); err != ggwd.Termination {
		t.Fatalf("onStart after Quit in Setup = %v, want ggwd.Termination", err)
	}
	if built {
		t.Fatal("window builder ran after Quit in App.Setup")
	}
}

func TestAppSetupSupportsResourceAndDebounced(t *testing.T) {
	t.Parallel()
	query := State("a")
	var (
		deb *DebouncedValue[string]
		res *ResourceValue[string]
	)
	loaded := make(chan struct{}, 4)

	a := New(Config{Title: "main", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	a.Setup(func() {
		deb = Debounced(query, 20*time.Millisecond)
		res = Resource(func(r Read) string { return r.Get(deb) }, func(_ context.Context, q string) (string, error) {
			loaded <- struct{}{}
			return "res:" + q, nil
		})
	})
	w2, err := a.OpenWindow(Config{Title: "second", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.startSetup()
	a.MainWindow().start()
	w2.start()

	// Settle initial Resource load on main window, then close main window.
	a.MainWindow().settle(Sz(80, 60))
	select {
	case <-loaded:
	case <-time.After(2 * time.Second):
		t.Fatal("initial App.Setup Resource load did not start")
	}
	deadline := time.Now().Add(2 * time.Second)
	for reactive.Peek(res).Status != Ready && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		a.MainWindow().runPosted()
		a.MainWindow().settle(Sz(80, 60))
	}
	if got := reactive.Peek(res); got.Status != Ready || got.Value != "res:a" {
		t.Fatalf("initial Resource = %+v, want Ready res:a", got)
	}

	// Close main window and trigger Debounced -> Resource on surviving window.
	a.MainWindow().Close()
	reactive.Set(query, "b")
	w2.settle(Sz(80, 60))
	if !reactive.Untrack(deb.Pending) {
		t.Fatal("Debounced should be pending after query change")
	}
	deadline = time.Now().Add(2 * time.Second)
	for reactive.Peek(res).Value != "res:b" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		w2.runPosted()
		w2.settle(Sz(80, 60))
	}
	if got := reactive.Peek(res); got.Status != Ready || got.Value != "res:b" {
		t.Fatalf("after main window closed, Resource = %+v, want Ready res:b", got)
	}
}

func TestAppCloseCleanupRunsInAppWorldAndRestoresRunningLoop(t *testing.T) {
	t.Parallel()
	key := NewEnvKey[int]("app-cleanup-env-test")
	var seenInCleanup int

	a := New(Config{Title: "main", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	a.Setup(func() {
		setEnv(reactive.Untrack(useEnv).With(key, 7))
		reactive.OnCleanup(func() {
			seenInCleanup, _ = reactive.Untrack(useEnv).Get(key)
			setEnv(reactive.Untrack(useEnv).With(key, 8))
		})
	})
	a.startSetup()
	a.MainWindow().start()
	a.Close()

	if seenInCleanup != 7 {
		t.Fatalf("cleanup read env key = %d, want 7 (app world)", seenInCleanup)
	}
	if got, _ := reactive.Untrack(useEnv).Get(key); got != 0 {
		t.Fatalf("app cleanup leaked env key = %d into Base world, want 0", got)
	}
}

func TestAppSetupAfterStartPanics(t *testing.T) {
	t.Parallel()
	a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
	defer a.Close()
	a.startSetup()
	defer func() {
		if recover() == nil {
			t.Fatal("App.Setup after startSetup did not panic")
		}
	}()
	a.Setup(func() {})
}

func TestAppPostedClosingCurrentWindowRebindsSurvivingHostAndWorld(t *testing.T) {
	t.Parallel()
	envKey := NewEnvKey[int]("app-posted-rebind-env")
	var (
		post    func(func())
		gotHost Host
		gotEnv  int
	)
	a := New(Config{Title: "main", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	a.Setup(func() {
		setEnv(reactive.Untrack(useEnv).With(envKey, 9))
		post = UIThread()
	})
	w2, err := a.OpenWindow(Config{Title: "second", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.startSetup()
	a.MainWindow().start()
	w2.start()

	post(func() { a.MainWindow().Close() })
	post(func() {
		gotHost = CurrentHost()
		gotEnv, _ = reactive.Untrack(useEnv).Get(envKey)
		setEnv(reactive.Untrack(useEnv).With(envKey, 11))
	})
	setRunning(&a.MainWindow().frameLoop)
	a.MainWindow().runPosted()

	if gotHost != Host(w2) {
		t.Fatalf("CurrentHost after closing current window = %v, want surviving window %v", gotHost, w2)
	}
	if gotEnv != 9 {
		t.Fatalf("useEnv after closing current window = %d, want 9 (app world)", gotEnv)
	}
	if baseEnv, _ := reactive.Untrack(useEnv).Get(envKey); baseEnv != 0 && runningLoop() == nil {
		t.Fatalf("Base world polluted with %d", baseEnv)
	}

	// Closing the last surviving window must NOT drop subsequent app-posted callbacks
	// (app-lifetime queue runs even with 0 open windows, until App.Close/Quit).
	afterLast := false
	afterQuit := false
	post(func() { w2.Close() })
	post(func() { afterLast = true })
	post(func() { a.Quit() })
	post(func() { afterQuit = true })
	w2.runPosted()
	if !afterLast {
		t.Fatal("app-posted callback was dropped after last window closed")
	}
	if afterQuit {
		t.Fatal("subsequent app-posted callback ran after App.Quit")
	}
}

func TestAppDrainUpdatesAllSurvivingWindowsAndWantsFrame(t *testing.T) {
	t.Parallel()
	sig := State(0)
	var post func(func())
	appSeen, w1Seen, w2Seen := 0, 0, 0

	a := New(Config{Title: "main", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	a.Setup(func() {
		post = UIThread()
		reactive.Watch(sig, func(v int) { appSeen = v })
	})
	a.MainWindow().Setup(func() {
		reactive.Watch(sig, func(v int) { w1Seen = v })
	})
	w2, err := a.OpenWindow(Config{Title: "second", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}
	w2.Setup(func() {
		reactive.Watch(sig, func(v int) { w2Seen = v })
	})
	defer a.Close()

	a.startSetup()
	a.running = true
	a.MainWindow().start()
	w2.start()
	a.MainWindow().settle(Sz(80, 60))
	w2.settle(Sz(80, 60))

	// App-posted signal change must mark wantsFrame true and catchUp BOTH windows on drain.
	post(func() { reactive.Set(sig, 42) })
	if !a.MainWindow().wantsFrame(false) {
		t.Fatal("wantsFrame ignored pending app-posted work")
	}
	if err := a.drain(); err != nil {
		t.Fatal(err)
	}
	if appSeen != 42 || w1Seen != 42 || w2Seen != 42 {
		t.Fatalf("after drain(42): app=%d w1=%d w2=%d, want all 42", appSeen, w1Seen, w2Seen)
	}

	// App-posted callback that closes w1 AND mutates sig must still flush App.Setup & w2.
	post(func() {
		a.MainWindow().Close()
		reactive.Set(sig, 77)
	})
	if err := a.drain(); err != nil {
		t.Fatal(err)
	}
	if appSeen != 77 || w2Seen != 77 {
		t.Fatalf("after drain(close w1 + 77): app=%d w2=%d, want 77, 77", appSeen, w2Seen)
	}
}

func TestAppCloseDisposesDebouncedAfterForeignUIGoroutineStops(t *testing.T) {
	t.Parallel()
	src := State(0)
	a := New(Config{Title: "main", Width: 80, Height: 60}, func() Widget { return sized(10, 10) })
	a.Setup(func() {
		_ = Debounced(src, time.Hour)
	})
	a.startSetup()
	a.MainWindow().start()

	// Simulate another goroutine having run frames (as ggwd_remote's UI goroutine does).
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.MainWindow().beginFrame()
		reactive.Set(src, 1)
		_ = a.MainWindow().settle(Sz(80, 60))
	}()
	<-done

	// Once the event loop goroutine exits, claiming UI thread ownership before
	// Close (as App.Run's defer does) must dispose Debounced without panicking under ggui_debug.
	reactive.MarkUIThread(a.runtime())
	a.Close()
}

func TestTrapStackPrunesDeadMiddleEntriesWithoutLeaking(t *testing.T) {
	t.Parallel()
	outerOpen := State(false)
	innerOpen := State(false)
	var pagePressed int
	pageBtn := onKey(sized(40, 20), func(ev KeyEvent) {
		if ev.Kind == KeyPress && ev.Key == KeyEnter {
			pagePressed++
		}
	})
	outerBtn := onKey(sized(40, 20), func(KeyEvent) {})
	innerBtn := onKey(sized(40, 20), func(KeyEvent) {})

	tree := FromFuncs(
		func(c Constraints, _ Env) Size { return c.Constrain(Sz(200, 120)) },
		func(dst *Canvas, r Rect) {
			dst.Paint(pageBtn, Rct(Pt(0, 0), Sz(40, 20)))
			if reactive.Peek(outerOpen) {
				dst.Overlay(func(dst *Canvas) {
					dst.FocusTrap("outer", func() { reactive.Set(outerOpen, false) }, func(dst *Canvas) {
						dst.Paint(outerBtn, Rct(Pt(20, 20), Sz(40, 20)))
					})
				})
			}
			if reactive.Peek(innerOpen) {
				dst.Overlay(func(dst *Canvas) {
					dst.FocusTrap("inner", func() { reactive.Set(innerOpen, false) }, func(dst *Canvas) {
						dst.Paint(innerBtn, Rct(Pt(40, 40), Sz(40, 20)))
					})
				})
			}
		},
	)
	p := NewProbe(tree, Sz(200, 120))
	defer p.Close()
	p.Click(Pt(10, 10)) // focus pageBtn
	p.Frame()

	for range 20 {
		reactive.Set(outerOpen, true)
		p.Move(Pt(0, 0)) // dispatch runs updateTrap
		reactive.Set(innerOpen, true)
		p.Move(Pt(0, 0))
		// Close outer while inner stays open.
		reactive.Set(outerOpen, false)
		p.Move(Pt(0, 0))
		if got := len(p.input.trapStack); got != 1 {
			t.Fatalf("trapStack leaked dead outer entry: len=%d, want 1", got)
		}
		// Close inner: focus must return to pageBtn.
		reactive.Set(innerOpen, false)
		p.Move(Pt(0, 0))
	}
	pagePressed = 0
	p.Type(Mods{}, KeyEnter)
	if pagePressed != 1 {
		t.Fatalf("pagePressed = %d after closing inner modal, want 1", pagePressed)
	}
}

func TestBackgroundChangeExpandsContainedRepaint(t *testing.T) {
	p := NewWindowProbe(func() Widget {
		return Provide(BackgroundKey, color.Color(color.Black), sized(10, 10))
	}, Sz(64, 64))
	defer p.Close()
	p.Step(0)
	w := p.Window()
	if w.drawnBg != color.Black {
		t.Fatalf("provided background = %v", w.drawnBg)
	}
	w.cfg.Background = color.White
	var damage image.Rectangle
	w.drawWhole(p.screen, p.screen, image.Rect(1, 1, 10, 10), func(rects []image.Rectangle) { damage = rects[0] }, offloadSink{})
	if w.drew != FrameWhole || damage != p.screen.Bounds() || w.drawnBg != color.White {
		t.Fatalf("background change painted %v, damage %v, background %v", w.drew, damage, w.drawnBg)
	}
}

func TestAppDrainPropagatesPerWindowWriteAndSkipsUnaffectedSibling(t *testing.T) {
	// BUG-5:
	// 1. Per-window Post on Window B writing a shared signal propagates to
	//    visible Window A in App.drain even when Window B is hidden/minimized.
	// 2. App.Post writing a signal read only by Window A does NOT mark
	//    unaffected sibling Window B dirty.
	shared := State(1)
	onlyA := State(10)
	var seenA, seenAOnly, seenB int
	a, ps := probesOf(t, Sz(80, 60),
		func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size {
				seenA = reactive.Get(shared)
				seenAOnly = reactive.Get(onlyA)
				return c.Constrain(Sz(20, 20))
			}, func(*Canvas, Rect) {})
		},
		func() Widget {
			return Cached(FromFuncs(func(c Constraints, _ Env) Size {
				seenB = reactive.Get(shared)
				return c.Constrain(Sz(20, 20))
			}, func(*Canvas, Rect) {}))
		},
	)
	winA, winB := ps[0], ps[1]

	// 1. Hide Window B and post a shared-signal write to Window B.
	winB.w.Hide()
	winB.w.Post(func() { reactive.Set(shared, 2) })
	if err := a.drain(); err != nil {
		t.Fatal(err)
	}
	if winA.w.dirty.Load() == 0 {
		t.Fatal("App.drain failed to mark visible sibling Window A dirty after Window B posted write")
	}
	stepIn(t, a, winA, 16*time.Millisecond)
	if seenA != 2 || seenB != 2 {
		t.Fatalf("after winB.Post shared write: seenA=%d seenB=%d, want 2 and 2", seenA, seenB)
	}

	// 2. Restore Window B, settle both, then App.Post a write to onlyA.
	winB.w.Show()
	stepIn(t, a, winB, 16*time.Millisecond)
	winB.w.dirty.Store(0)
	a.Post(func() { reactive.Set(onlyA, 99) })
	if err := a.drain(); err != nil {
		t.Fatal(err)
	}
	if winA.w.dirty.Load() == 0 {
		t.Fatal("App.Post write to onlyA did not mark Window A dirty")
	}
	if winB.w.dirty.Load() != 0 {
		t.Fatalf("App.Post write to onlyA marked unaffected sibling Window B dirty (%b)", winB.w.dirty.Load())
	}
	stepIn(t, a, winA, 16*time.Millisecond)
	if seenAOnly != 99 {
		t.Fatalf("seenAOnly=%d, want 99", seenAOnly)
	}
	if frB := stepIn(t, a, winB, 16*time.Millisecond); frB.Painted != FrameSkipped {
		t.Fatalf("unaffected sibling Window B painted %v, want FrameSkipped", frB.Painted)
	}
}

func TestWindowFocusLossReleasesPressAndClearsTouches(t *testing.T) {
	// BUG-40: FocusEvent{Focused: false} must release any active pointer capture
	// (canceling without PointerUp or tap) and clear active touch state.
	var kinds []PointerKind
	btn := FromFuncs(sized(40, 40).Layout, func(dst *Canvas, r Rect) {
		dst.HitPointer(r, handedTo(func(ev PointerEvent) {
			kinds = append(kinds, ev.Kind)
		}))
	})
	p := NewWindowProbe(func() Widget { return btn }, Sz(100, 100))
	defer p.Close()
	p.Step(0)

	// Press and hold inside btn.
	p.Press(Pt(10, 10))
	p.Step(16 * time.Millisecond)
	if p.w.input.pressed == nil {
		t.Fatal("expected pointer capture after press")
	}
	// Also simulate an active touch.
	p.w.onTouchEvent(ggwd.TouchEvent{ID: 1, Phase: ggwd.TouchPhaseBegan, X: 10, Y: 10})
	p.w.touch.active = true
	if len(p.w.touches) != 1 {
		t.Fatalf("expected 1 active touch, got %d", len(p.w.touches))
	}

	// Lose window focus (e.g. Cmd+Tab / Alt+Tab mid-drag).
	p.w.onWindowEvent(ggwd.FocusEvent{Focused: false})
	if len(p.w.touches) != 0 || p.w.touch.active || p.w.touch.waiting {
		t.Fatalf("focus loss left active touch state: touches=%d active=%v waiting=%v", len(p.w.touches), p.w.touch.active, p.w.touch.waiting)
	}
	p.Step(16 * time.Millisecond)
	if p.w.input.pressed != nil {
		t.Fatal("focus loss leaked w.input.pressed capture")
	}
	cancels := 0
	for _, k := range kinds {
		switch k {
		case PointerCancel:
			cancels++
		case PointerUp, PointerTap:
			t.Fatalf("focus loss must not release or tap: %v", kinds)
		}
	}
	if cancels != 1 {
		t.Fatalf("want one PointerCancel on focus loss, saw %v", kinds)
	}
}

func TestAppDrainPostedNoGenChangeStillCatchesUpDirtyCacheOrOverlay(t *testing.T) {
	// BUG-5 follow-up: when a window's posted callback mutates overlays or
	// dirties rootCache without advancing StateGen()/layoutGen(), App.drain must
	// consult w.unaffected() and run catchUp() rather than skipping it.
	var layouts int
	a, ps := probesOf(t, Sz(80, 60), func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size {
			layouts++
			return c.Constrain(Sz(20, 20))
		}, func(*Canvas, Rect) {})
	})
	w := ps[0].w
	beforeLayouts := layouts
	w.Post(func() {
		// Simulate an overlay rev change without touching StateGen/layoutGen.
		w.overlays.rev++
	})
	if err := a.drain(); err != nil {
		t.Fatal(err)
	}
	if layouts <= beforeLayouts {
		t.Fatalf("App.drain skipped catchUp when posted callback bumped overlays.rev (layouts %d -> %d)", beforeLayouts, layouts)
	}
	if w.dirty.Load()&uint32(dirtyLayout) == 0 {
		t.Fatalf("expected dirtyLayout after catchUp re-laid out, got %b", w.dirty.Load())
	}
}
