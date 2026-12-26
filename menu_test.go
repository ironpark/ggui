package ggui

import (
	"runtime"
	"testing"

	"github.com/ironpark/ggui/internal/platform/nativemenu"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

func TestMenuActionSkipsDisabled(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	enabled := State(false)
	runs := 0
	a.SetMenu(Menu("File",
		MenuAction("Save", "cmd+s", func() { runs++ }).BindEnabled(enabled),
		MenuSeparator(),
		Menu("Recent", MenuAction("a.txt", "", func() { runs += 10 })),
	))
	if len(a.actions) != 2 {
		t.Fatalf("actions = %d, want 2", len(a.actions))
	}
	save, recent := a.menu.ids[0], a.menu.ids[1]
	a.runAction(save)
	if runs != 0 {
		t.Fatal("a disabled action ran")
	}
	reactive.Set(enabled, true)
	a.runAction(save)
	a.runAction(recent)
	a.runAction(recent + 100)
	if runs != 11 {
		t.Fatalf("runs = %d, want 11", runs)
	}
}

func TestSetMenuReplacesShortcuts(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	a.SetMenu(Menu("File", MenuAction("Save", "cmd+s", func() {}), MenuAction("Open", "", func() {})))
	a.addMenuShortcuts(a.MainWindow())
	first := a.MainWindow().menuShortcuts
	if len(first) != 1 || first[0].Chord() != MustChord("cmd+s") {
		t.Fatalf("shortcuts = %v", first)
	}
	a.SetMenu(Menu("Edit", MenuAction("Undo", "cmd+z", func() {})))
	a.addMenuShortcuts(a.MainWindow())
	if len(a.actions) != 1 {
		t.Fatalf("replaced menus left %d actions, want 1", len(a.actions))
	}
	if !first[0].removed || len(a.MainWindow().menuShortcuts) != 1 || a.MainWindow().menuShortcuts[0].Chord() != MustChord("cmd+z") {
		t.Fatalf("old shortcut kept or new one missing: %v", a.MainWindow().menuShortcuts)
	}
}

func TestKeyEquivalent(t *testing.T) {
	t.Parallel()
	for k, want := range map[KeyboardKey]string{
		KeyS: "s", KeyDigit1: "1", KeyF5: "", KeyEnter: "\r", KeyArrowUp: "", KeyComma: ",",
	} {
		if got := keyEquivalent(k); got != want {
			t.Errorf("keyEquivalent(%v) = %q, want %q", k, got, want)
		}
	}
}

func TestChordLabel(t *testing.T) {
	t.Parallel()
	c := MustChord("cmd+shift+s")
	want := "Ctrl+Shift+S"
	if runtime.GOOS == "darwin" {
		want = "⇧⌘S"
	}
	if got := c.Label(); got != want {
		t.Fatalf("Label = %q, want %q", got, want)
	}
}

func TestTrayNumbersItsActionsApart(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	a.SetMenu(Menu("File", MenuAction("Save", "cmd+s", func() {})))
	clicks := 0
	menuA := 0
	tray := a.AddTray(TrayConfig{Title: "t", OnClick: func() { clicks++ }})
	if len(tray.set.ids) != 1 || len(a.actions) != 2 || tray.clickID == 0 {
		t.Fatalf("tray ids %v, actions %d, clickID %d", tray.set.ids, len(a.actions), tray.clickID)
	}
	a.runAction(tray.clickID)
	if clicks != 1 {
		t.Fatal("the tray's click did not run")
	}
	// Adding a Menu preserves OnClick alongside the menu items (for Windows
	// left-click + right-click coexistence) without putting OnClick in native Menu.
	tray.SetMenu(MenuAction("A", "", func() { menuA++ }), MenuAction("B", "", func() {}))
	if len(tray.set.ids) != 3 || len(tray.set.native) != 2 || len(a.actions) != 4 || tray.clickID == 0 {
		t.Fatalf("after SetMenu: tray ids %v, native %d, actions %d, clickID %d",
			tray.set.ids, len(tray.set.native), len(a.actions), tray.clickID)
	}
	a.runAction(tray.set.native[0].ID)
	a.runAction(tray.clickID)
	if menuA != 1 || clicks != 2 {
		t.Fatalf("after menu + click: menuA=%d clicks=%d, want 1 and 2", menuA, clicks)
	}
	tray.SetOnClick(nil)
	if len(tray.set.ids) != 2 || len(a.actions) != 3 || tray.clickID != 0 {
		t.Fatalf("after SetOnClick(nil): tray ids %v, actions %d, clickID %d",
			tray.set.ids, len(a.actions), tray.clickID)
	}
	a.SetMenu()
	if len(a.actions) != 2 {
		t.Fatalf("replacing the menu bar touched the tray: %d actions", len(a.actions))
	}
	tray.Remove()
	tray.Remove()
	if len(a.actions) != 0 || len(a.trays) != 0 {
		t.Fatalf("removed tray left %d actions, %d trays", len(a.actions), len(a.trays))
	}
}

// editField is as much of a text field as the Edit menu reaches: a value
// Backspace shortens and ⌘Z puts back, and that chord, which it claims
// ahead of the menus and shortcuts while it has the focus.
type editField struct {
	widgetseal.Impl
	Interactive
	value *StateValue[string]
	undo  []string
}

func (f *editField) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(200, 20)) }
func (f *editField) Paint(dst *Canvas, r Rect)        { f.Hit(dst, r, f, 0) }
func (f *editField) HandlePointer(PointerEvent) bool  { return true }

func (f *editField) HandleKey(ev KeyEvent) {
	f.Keyboard(ev, nil)
	if ev.Kind != KeyPress {
		return
	}
	switch v := reactive.Peek(f.value); {
	case ev.Key == KeyBackspace && v != "":
		f.undo = append(f.undo, v)
		reactive.Set(f.value, v[:len(v)-1])
	case f.ClaimsChord(ev) && len(f.undo) > 0:
		reactive.Set(f.value, f.undo[len(f.undo)-1])
		f.undo = f.undo[:len(f.undo)-1]
	}
}

func (f *editField) ClaimsChord(ev KeyEvent) bool {
	return ev.Kind == KeyPress && ev.Key == KeyZ && ev.Mods.Cmd()
}

func TestEditCommandsGoToTheFocusedFieldFirst(t *testing.T) {
	t.Parallel()
	value := State("hello")
	field := &editField{value: value}
	a := New(Config{}, func() Widget { return field })
	defer a.Close()
	undos := 0
	a.SetMenu(EditMenu(EditActions{Undo: func() { undos++ }}))
	undo := a.menu.ids[0]
	a.runAction(undo)
	if undos != 1 {
		t.Fatalf("with no field focused, Undo ran the app's action %d times, want once", undos)
	}
	w := a.MainWindow()
	paintFrame(&w.input, field, Sz(200, 20))
	w.input.dispatch(frameInput{pos: Pt(190, 10), down: []MouseButton{MouseButtonLeft}})
	w.input.dispatch(frameInput{pos: Pt(190, 10), up: []MouseButton{MouseButtonLeft}})
	w.input.dispatch(frameInput{keys: []KeyboardKey{KeyBackspace}})
	if reactive.Peek(value) != "hell" {
		t.Fatalf("value = %q after Backspace", reactive.Peek(value))
	}
	a.runAction(undo)
	if undos != 1 || reactive.Peek(value) != "hello" {
		t.Fatalf("Undo with the field focused: app ran %d times, value %q; want the field undone", undos, reactive.Peek(value))
	}
	// A shortcut on the same chord waits for the field too.
	shortcut := 0
	a.Shortcut("cmd+z", func() { shortcut++ })
	w.input.dispatch(frameInput{keys: []KeyboardKey{KeyZ}, mods: MustChord("cmd+z").held()})
	if shortcut != 0 {
		t.Fatal("a shortcut took ⌘Z from the focused field")
	}
	saves := 0
	a.Shortcut("cmd+s", func() { saves++ })
	w.input.dispatch(frameInput{keys: []KeyboardKey{KeyS}, mods: MustChord("cmd+s").held()})
	if saves != 1 {
		t.Fatal("the field kept a chord it does not edit with")
	}
}

func TestContextMenuWithoutNativeWindow(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	if a.MainWindow().ShowContextMenu(Pt(10, 20), MenuAction("Run", "", func() { t.Fatal("action ran") })) {
		t.Fatal("opened a native menu before the window exists")
	}
	if len(a.actions) != 0 {
		t.Fatal("unopened context menu leaked actions")
	}
	var w *Window
	if w.ShowContextMenu(Point{}) {
		t.Fatal("nil window opened a menu")
	}
	// Standalone window with nil app must not panic.
	standalone := newWindow(nil, nil, Config{}, func() Widget { return sized(0, 0) })
	defer standalone.Close()
	if standalone.ShowContextMenu(Pt(1, 1), MenuAction("Run", "", func() {})) {
		t.Fatal("window with nil app opened a context menu")
	}
}

func TestEmptySubmenuIsNotActionAndMenuSetUsesAppRuntime(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	enabled := State(true)
	a.SetMenu(
		Menu("File",
			Menu("Recent"), // empty submenu must not allocate an action
			MenuAction("Save", "cmd+s", func() {}).BindEnabled(enabled),
		),
	)
	if len(a.actions) != 1 {
		t.Fatalf("actions = %d, want 1 (empty submenu must not be an action)", len(a.actions))
	}
	if len(a.menu.native) != 1 || len(a.menu.native[0].Items) != 2 || a.menu.native[0].Items[0].ID != 0 {
		t.Fatalf("unexpected native menu structure: %+v", a.menu.native)
	}
	if a.rt.Count() == 0 {
		t.Fatal("menu watchers were not registered in app runtime")
	}
}

type contextMenuTrigger struct {
	open    func(Point)
	downs   int
	drags   int
	ups     int
	clicked int
}

func (c *contextMenuTrigger) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerDown:
		c.downs++
		if ev.Button == MouseButtonRight && c.open != nil {
			c.open(ev.Pos)
		}
		return true
	case PointerDrag:
		c.drags++
		return true
	case PointerUp:
		c.ups++
		return true
	case PointerTap:
		c.clicked++
		return true
	}
	return false
}

func TestShowContextMenuReleasesPressAndCancelsDrag(t *testing.T) {
	t.Parallel()
	t.Run("right-click PointerDown opening modal context menu does not leak capture", func(t *testing.T) {
		a := New(Config{}, func() Widget { return sized(100, 100) })
		defer a.Close()
		w := a.MainWindow()
		r := Rct(Pt(0, 0), Sz(100, 100))

		ranAction := 0
		var trig *contextMenuTrigger
		trig = &contextMenuTrigger{
			open: func(at Point) {
				ok := w.showContextMenuWith(1, at, []MenuItem{
					MenuAction("Copy", "", func() { ranAction++ }),
				}, func(_ uintptr, _, _ float64, items []nativemenu.Item) int {
					return items[0].ID
				})
				if !ok {
					t.Fatal("showContextMenuWith returned false")
				}
			},
		}
		w.input.setRegions([]hitRegion{{rect: r, full: r, pointer: trig}}, nil, regionIndex{scopeAt: -1})

		// Right-click opens modal menu; OS swallows the mouse-up.
		w.input.dispatch(frameInput{pos: Pt(20, 20), down: []MouseButton{MouseButtonRight}})
		if ranAction != 1 {
			t.Fatalf("context menu action ran %d times, want 1", ranAction)
		}
		if w.input.pressed != nil {
			t.Fatal("ShowContextMenu leaked pointer capture (in.pressed != nil)")
		}

		// Subsequent still frame must not fire phantom PointerDrag.
		w.input.dispatch(frameInput{pos: Pt(25, 25)})
		if trig.drags != 0 {
			t.Fatalf("phantom PointerDrag fired %d times after context menu", trig.drags)
		}

		// Subsequent left click and tap must still work normally.
		w.input.dispatch(frameInput{pos: Pt(20, 20), down: []MouseButton{MouseButtonLeft}})
		w.input.dispatch(frameInput{pos: Pt(20, 20), up: []MouseButton{MouseButtonLeft}})
		if trig.clicked != 1 {
			t.Fatalf("subsequent left tap count = %d, want 1", trig.clicked)
		}
	})

	t.Run("opening context menu during active drag cancels drag and releases press", func(t *testing.T) {
		a := New(Config{}, func() Widget { return sized(100, 100) })
		defer a.Close()
		w := a.MainWindow()
		r := Rct(Pt(0, 0), Sz(100, 100))
		src := &testDragSrc{}
		trig := &contextMenuTrigger{}
		w.input.setRegions([]hitRegion{
			{rect: r, full: r, drag: src},
			{rect: r, full: r, pointer: trig, parent: 1},
		}, nil, regionIndex{scopeAt: -1})

		// Start press + active app drag.
		w.input.dispatch(frameInput{pos: Pt(10, 10), down: []MouseButton{MouseButtonLeft}})
		w.input.dispatch(frameInput{pos: Pt(30, 10)})
		if w.input.drag == nil || w.input.drag.source == nil {
			t.Fatal("app drag did not start")
		}
		// Re-press so both in.pressed and in.drag are active before context menu.
		w.input.pressed = keep(&w.input.regions[1])
		w.input.pressedBtn = MouseButtonLeft

		w.showContextMenuWith(1, Pt(30, 10), []MenuItem{
			MenuAction("Inspect", "", func() {}),
		}, func(_ uintptr, _, _ float64, _ []nativemenu.Item) int {
			return 0
		})
		if w.input.drag != nil {
			t.Fatal("ShowContextMenu left app drag active")
		}
		if !src.ended {
			t.Fatal("ShowContextMenu did not call DragEnded on active drag")
		}
		if w.input.pressed != nil {
			t.Fatal("ShowContextMenu left in.pressed set")
		}
		if trig.ups == 0 {
			t.Fatal("ShowContextMenu did not send PointerUp to previously pressed handler")
		}
	})
}
