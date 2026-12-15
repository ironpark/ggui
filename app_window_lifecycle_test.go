package ggui

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd"
)

func TestAppDoesNotImplementHost(t *testing.T) {
	t.Parallel()
	a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
	defer a.Close()
	if _, ok := any(a).(Host); ok {
		t.Fatal("*App must not implement Host after un-embedding *Window")
	}
	if _, ok := any(a.MainWindow()).(Host); !ok {
		t.Fatal("*Window must implement Host")
	}
}

func TestPortsRespectAppWindowAndProbeLifetimes(t *testing.T) {
	t.Parallel()

	t.Run("App.Port and App.Post survive main window close and zero open windows", func(t *testing.T) {
		a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
		w2, err := a.OpenWindow(Config{Title: "second"}, func() Widget { return sized(10, 10) })
		if err != nil {
			t.Fatal(err)
		}
		a.MainWindow().start()
		w2.start()

		port := a.Port()
		// Close main window; App.Port and App.Post keep running on w2.
		a.MainWindow().Close()
		var order []string
		if !port.Post(func(u UI) { order = append(order, "port-on-w2") }) {
			t.Fatal("App.Port.Post returned false while app alive after main window closed")
		}
		a.Post(func() { order = append(order, "post-on-w2") })
		w2.runPosted()
		if !slices.Equal(order, []string{"port-on-w2", "post-on-w2"}) {
			t.Fatalf("order = %v, want [port-on-w2 post-on-w2]", order)
		}

		// Close last window (0 windows open); App.Port and App.Post STILL execute in runAppPosted / drain.
		w2.Close()
		order = nil
		if !port.Post(func(u UI) { order = append(order, "port-zero-win") }) {
			t.Fatal("App.Port.Post returned false with 0 windows open before App.Close")
		}
		a.Post(func() { order = append(order, "post-zero-win") })
		a.runAppPosted()
		if !slices.Equal(order, []string{"port-zero-win", "post-zero-win"}) {
			t.Fatalf("0-window runAppPosted order = %v, want [port-zero-win post-zero-win]", order)
		}

		// drain() with 0 windows open also executes app-posted work (e.g., tray mode callback reopening a window).
		reopened := false
		a.running = true
		a.Post(func() {
			reopened = true
		})
		// Note: drain() terminates after running app-posted work if still 0 windows,
		// so verify callback executed BEFORE termination.
		_ = a.drain()
		if !reopened {
			t.Fatal("drain() with 0 open windows skipped app-posted work")
		}

		// After App.Close (triggered by drain termination or explicit Close), App.Port returns false.
		a.Close()
		if port.Post(func(UI) { t.Fatal("ran after App.Close") }) {
			t.Fatal("App.Port.Post returned true after App.Close")
		}
	})

	t.Run("App.Port returns false after App.Quit", func(t *testing.T) {
		a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
		defer a.Close()
		port := a.Port()
		a.Quit()
		if port.Post(func(UI) { t.Fatal("ran after App.Quit") }) {
			t.Fatal("App.Port.Post returned true after App.Quit")
		}
	})

	t.Run("Window.Port stops when its window closes even if App survives", func(t *testing.T) {
		a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
		defer a.Close()
		w2, err := a.OpenWindow(Config{Title: "second"}, func() Widget { return sized(10, 10) })
		if err != nil {
			t.Fatal(err)
		}
		// Port acquired before start() works and rejects after Close().
		prePort := a.MainWindow().Port()
		a.MainWindow().start()
		postPort := a.MainWindow().Port()
		w2.start()

		ran := 0
		if !prePort.Post(func(UI) { ran++ }) || !postPort.Post(func(UI) { ran++ }) {
			t.Fatal("Window.Port.Post returned false while open")
		}
		a.MainWindow().runPosted()
		if ran != 2 {
			t.Fatalf("ran = %d, want 2", ran)
		}

		a.MainWindow().Close()
		if prePort.Post(func(UI) { t.Fatal("prePort ran after Close") }) {
			t.Fatal("pre-start Window.Port.Post returned true after Close")
		}
		if postPort.Post(func(UI) { t.Fatal("postPort ran after Close") }) {
			t.Fatal("post-start Window.Port.Post returned true after Close")
		}
		// Secondary window's Port still works.
		w2Ran := false
		if !w2.Port().Post(func(UI) { w2Ran = true }) {
			t.Fatal("surviving window Port.Post returned false")
		}
		w2.runPosted()
		if !w2Ran {
			t.Fatal("surviving window Port callback did not run")
		}
	})

	t.Run("Probe.Port runs on Frame and rejects after Close", func(t *testing.T) {
		p := NewProbe(sized(10, 10), Sz(10, 10))
		prePort := p.Port()
		p.Frame()
		postPort := p.Port()

		count := 0
		if !prePort.Post(func(UI) { count++ }) || !postPort.Post(func(UI) { count++ }) {
			t.Fatal("Probe.Port.Post returned false while open")
		}
		p.Frame()
		if count != 2 {
			t.Fatalf("count = %d, want 2", count)
		}

		p.Close()
		if prePort.Post(func(UI) { t.Fatal("ran after Probe.Close") }) {
			t.Fatal("pre-frame Probe.Port.Post returned true after Close")
		}
		if postPort.Post(func(UI) { t.Fatal("ran after Probe.Close") }) {
			t.Fatal("post-frame Probe.Port.Post returned true after Close")
		}
	})
}

func TestAppAndWindowDialogsAndClipboardPrecedence(t *testing.T) {
	t.Parallel()
	a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
	defer a.Close()

	wBefore, err := a.OpenWindow(Config{Title: "before"}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}

	appDialogs := &platform.StubFilePicker{Paths: []string{"/app"}}
	winDialogs := &platform.StubFilePicker{Paths: []string{"/win"}}
	appClip := &platform.MemoryClipboard{}
	winClip := &platform.MemoryClipboard{}

	// Main-window override is cleared when App.SetDialogs/SetClipboard is called.
	a.MainWindow().SetDialogs(winDialogs).SetClipboard(winClip)
	if a.MainWindow().Dialogs() != winDialogs || a.MainWindow().Clipboard() != winClip {
		t.Fatal("main window override did not take effect")
	}
	a.SetDialogs(appDialogs).SetClipboard(appClip)
	if a.Dialogs() != appDialogs || a.MainWindow().Dialogs() != appDialogs || wBefore.Dialogs() != appDialogs {
		t.Fatal("App.SetDialogs did not apply to App, main window, and earlier windows")
	}
	if a.Clipboard() != appClip || a.MainWindow().Clipboard() != appClip || wBefore.Clipboard() != appClip {
		t.Fatal("App.SetClipboard did not apply to App, main window, and earlier windows")
	}

	// CurrentClipboard reflects inherited App clipboard.
	prev := runningLoop()
	setRunning(&wBefore.frameLoop)
	gotClip := CurrentClipboard()
	restoreRunning(prev, &wBefore.frameLoop)
	if gotClip != appClip {
		t.Fatal("CurrentClipboard did not reflect inherited App.SetClipboard")
	}

	// Window opened after inherits App overrides, can override independently, and nil restores inheritance.
	wAfter, err := a.OpenWindow(Config{Title: "after"}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}
	if wAfter.Dialogs() != appDialogs || wAfter.Clipboard() != appClip {
		t.Fatal("later window did not inherit App dialogs/clipboard")
	}
	wAfter.SetDialogs(winDialogs).SetClipboard(winClip)
	if wAfter.Dialogs() != winDialogs || wAfter.Clipboard() != winClip {
		t.Fatal("per-window override failed")
	}
	if a.Dialogs() != appDialogs || a.Clipboard() != appClip {
		t.Fatal("per-window override mutated App services")
	}
	wAfter.SetDialogs(nil).SetClipboard(nil)
	if wAfter.Dialogs() != appDialogs || wAfter.Clipboard() != appClip {
		t.Fatal("Window.SetDialogs(nil)/SetClipboard(nil) did not restore App inheritance")
	}

	// Closing main window preserves App services for App and surviving windows.
	a.MainWindow().Close()
	if a.Dialogs() != appDialogs || a.Clipboard() != appClip || wAfter.Dialogs() != appDialogs || wAfter.Clipboard() != appClip {
		t.Fatal("closing main window broke App/surviving-window dialogs or clipboard")
	}
}

func TestAppShortcutSpansWindowsAndCleansUp(t *testing.T) {
	t.Parallel()
	a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
	defer a.Close()

	wBefore, err := a.OpenWindow(Config{Title: "before"}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}

	hits := 0
	stop1 := a.Shortcut("cmd+k", func() { hits++ })
	stop2 := a.Shortcut("cmd+k", func() { hits += 10 })

	wAfter, err := a.OpenWindow(Config{Title: "after"}, func() Widget { return sized(10, 10) })
	if err != nil {
		t.Fatal(err)
	}

	press := frameInput{keys: []KeyboardKey{KeyK}, mods: MustChord("cmd+k").held()}
	a.MainWindow().input.dispatch(press)
	wBefore.input.dispatch(press)
	wAfter.input.dispatch(press)
	if hits != 33 {
		t.Fatalf("hits across 3 windows = %d, want 33", hits)
	}

	// Idempotent removal removes only its own registration.
	stop1()
	stop1()
	a.MainWindow().Close()
	wAfter.input.dispatch(press)
	if hits != 43 {
		t.Fatalf("after stop1 + main close, hits = %d, want 43", hits)
	}
	stop2()
	wAfter.input.dispatch(press)
	if hits != 43 {
		t.Fatalf("after stop2, hits = %d, want 43", hits)
	}

	// Auto-disposes when registered inside a reactive owner.
	ownedHits := 0
	dispose := a.runtime().Root(func() {
		a.Shortcut("cmd+j", func() { ownedHits++ })
	})
	pressJ := frameInput{keys: []KeyboardKey{KeyJ}, mods: MustChord("cmd+j").held()}
	wAfter.input.dispatch(pressJ)
	if ownedHits != 1 {
		t.Fatalf("ownedHits before dispose = %d, want 1", ownedHits)
	}
	dispose()
	wAfter.input.dispatch(pressJ)
	if ownedHits != 1 {
		t.Fatalf("ownedHits after dispose = %d, want 1", ownedHits)
	}
}

func TestWindowSetupPanicsAfterOpened(t *testing.T) {
	t.Parallel()
	a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
	defer a.Close()

	ran := false
	a.MainWindow().Setup(func() { ran = true })
	a.MainWindow().start()
	if !ran {
		t.Fatal("Setup before start did not run")
	}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Window.Setup after start did not panic")
		}
		if !strings.Contains(r.(string), "ggui: Window.Setup called after window opened") {
			t.Fatalf("panic = %v, want %q", r, "ggui: Window.Setup called after window opened")
		}
	}()
	a.MainWindow().Setup(func() {})
}

func TestEventListenersReturnCleanupAndAutoDispose(t *testing.T) {
	t.Parallel()

	t.Run("OnFrame cleanup, self-removal, sibling-removal, and owner auto-dispose", func(t *testing.T) {
		p := NewProbe(sized(10, 10), Sz(10, 10))
		defer p.Close()

		var log []string
		var stopA, stopB Cleanup
		stopA = p.OnFrame(func() {
			log = append(log, "A")
			stopA()
			stopB()
		})
		stopB = p.OnFrame(func() { log = append(log, "B") })
		stopC := p.OnFrame(func() { log = append(log, "C") })

		p.Frame()
		if !slices.Equal(log, []string{"A", "C"}) {
			t.Fatalf("frame 1 log = %v, want [A C]", log)
		}
		stopA() // idempotent
		log = nil
		p.Frame()
		if !slices.Equal(log, []string{"C"}) {
			t.Fatalf("frame 2 log = %v, want [C]", log)
		}
		stopC()
		log = nil
		p.Frame()
		if len(log) != 0 {
			t.Fatalf("frame 3 log = %v, want empty", log)
		}

		// Owner auto-dispose.
		owned := 0
		dispose := p.runtime().Root(func() {
			p.OnFrame(func() { owned++ })
		})
		p.Frame()
		dispose()
		p.Frame()
		if owned != 1 {
			t.Fatalf("owned OnFrame calls = %d, want 1", owned)
		}
	})

	t.Run("OnKey cleanup and owner auto-dispose", func(t *testing.T) {
		p := NewProbe(sized(10, 10), Sz(10, 10))
		defer p.Close()

		calls := 0
		fn := func(KeyEvent) bool { calls++; return false }
		stop1 := p.OnKey(fn)
		stop2 := p.OnKey(fn)
		p.Type(Mods{}, KeyA)
		if calls != 2 {
			t.Fatalf("calls = %d, want 2", calls)
		}
		stop1()
		stop1()
		p.Type(Mods{}, KeyA)
		if calls != 3 {
			t.Fatalf("after stop1, calls = %d, want 3 (second registration preserved)", calls)
		}
		stop2()
		p.Type(Mods{}, KeyA)
		if calls != 3 {
			t.Fatalf("after stop2, calls = %d, want 3", calls)
		}

		owned := 0
		dispose := p.runtime().Root(func() {
			p.OnKey(func(KeyEvent) bool { owned++; return false })
		})
		p.Type(Mods{}, KeyA)
		dispose()
		p.Type(Mods{}, KeyA)
		if owned != 1 {
			t.Fatalf("owned OnKey calls = %d, want 1", owned)
		}
	})

	t.Run("OnDrop cleanup and owner auto-dispose", func(t *testing.T) {
		p := NewProbe(sized(10, 10), Sz(10, 10))
		defer p.Close()
		fsys := fstest.MapFS{"a.txt": &fstest.MapFile{Data: []byte("hi")}}

		calls := 0
		stop := p.OnDrop(func(DropEvent) { calls++ })
		p.Drop(Pt(5, 5), fsys)
		stop()
		stop()
		p.Drop(Pt(5, 5), fsys)
		if calls != 1 {
			t.Fatalf("OnDrop calls = %d, want 1", calls)
		}

		owned := 0
		dispose := p.runtime().Root(func() {
			p.OnDrop(func(DropEvent) { owned++ })
		})
		p.Drop(Pt(5, 5), fsys)
		dispose()
		p.Drop(Pt(5, 5), fsys)
		if owned != 1 {
			t.Fatalf("owned OnDrop calls = %d, want 1", owned)
		}
	})

	t.Run("OnCloseRequest cleanup and owner auto-dispose", func(t *testing.T) {
		p := NewProbe(sized(10, 10), Sz(10, 10))
		defer p.Close()

		stop := p.OnCloseRequest(func() bool { return false })
		if p.RequestClose() {
			t.Fatal("RequestClose succeeded while vetoed")
		}
		stop()
		stop()

		dispose := p.runtime().Root(func() {
			p.OnCloseRequest(func() bool { return false })
		})
		if p.RequestClose() {
			t.Fatal("RequestClose succeeded while owner-bound veto active")
		}
		dispose()
		if !p.RequestClose() {
			t.Fatal("RequestClose failed after owner disposed veto")
		}
	})

	t.Run("App OnQuitRequest and OnReopen cleanup and owner auto-dispose", func(t *testing.T) {
		a := New(Config{Title: "main"}, func() Widget { return sized(10, 10) })
		defer a.Close()

		quits := 0
		reopens := 0
		stopQ := a.OnQuitRequest(func() { quits++ })
		stopR := a.OnReopen(func() { reopens++ })

		_ = a.handleEvent(ggwd.QuitEvent{})
		_ = a.handleEvent(ggwd.ReopenEvent{})
		a.runAppPosted()
		if quits != 1 || reopens != 1 {
			t.Fatalf("got quits=%d reopens=%d, want 1, 1", quits, reopens)
		}

		stopQ()
		stopQ()
		stopR()
		stopR()
		_ = a.handleEvent(ggwd.QuitEvent{})
		_ = a.handleEvent(ggwd.ReopenEvent{})
		a.runAppPosted()
		if quits != 1 || reopens != 1 {
			t.Fatalf("after cleanup: quits=%d reopens=%d, want 1, 1", quits, reopens)
		}

		// Owner auto-dispose.
		ownedQ, ownedR := 0, 0
		dispose := a.runtime().Root(func() {
			a.OnQuitRequest(func() { ownedQ++ })
			a.OnReopen(func() { ownedR++ })
		})
		_ = a.handleEvent(ggwd.QuitEvent{})
		_ = a.handleEvent(ggwd.ReopenEvent{})
		a.runAppPosted()
		dispose()
		_ = a.handleEvent(ggwd.QuitEvent{})
		_ = a.handleEvent(ggwd.ReopenEvent{})
		a.runAppPosted()
		if ownedQ != 1 || ownedR != 1 {
			t.Fatalf("owned callbacks: quits=%d reopens=%d, want 1, 1", ownedQ, ownedR)
		}
	})
}

func TestNewAppAndConfigAppIDPrecedence(t *testing.T) {
	t.Parallel()
	a := NewApp(AppConfig{ID: "com.example.from-app"}, Config{AppID: "com.example.from-cfg", Title: "My Title"}, func() Widget { return sized(10, 10) })
	defer a.Close()
	if got := a.identity(); got != "com.example.from-app" {
		t.Fatalf("NewApp AppConfig.ID identity = %q, want %q", got, "com.example.from-app")
	}

	b := NewApp(AppConfig{}, Config{AppID: "com.example.from-cfg", Title: "My Title"}, func() Widget { return sized(10, 10) })
	defer b.Close()
	if got := b.identity(); got != "com.example.from-cfg" {
		t.Fatalf("NewApp fallback Config.AppID identity = %q, want %q", got, "com.example.from-cfg")
	}
}
