package ggui

import (
	"slices"
	"testing"

	"github.com/ironpark/ggui/internal/reactive"
)

func TestHideToTrayBringsBackTheWindowsItHid(t *testing.T) {
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	shown, err := a.OpenWindow(Config{Title: "Shown"}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	hidden, err := a.OpenWindow(Config{Title: "Hidden", Hidden: true}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	a.HideToTray()
	a.HideToTray() // a second call forgets nothing the first hid
	for _, w := range []*Window{a.MainWindow(), shown, hidden} {
		if w.Visible() {
			t.Fatalf("%q is shown after HideToTray", w.cfg.Title)
		}
	}
	a.ShowFromTray()
	if !a.MainWindow().Visible() || !shown.Visible() {
		t.Fatal("ShowFromTray left a window it hid hidden")
	}
	if hidden.Visible() {
		t.Fatal("ShowFromTray showed a window that was hidden before")
	}

	// With nothing it hid, ShowFromTray shows the window that would have
	// the focus.
	a.MainWindow().Hide()
	shown.Hide()
	a.ShowFromTray()
	if !a.MainWindow().Visible() {
		t.Fatal("ShowFromTray with nothing hid left the main window hidden")
	}
}

func TestShowFromTrayRestoresMinimizedWindowsOnly(t *testing.T) {
	origRestore := restoreWindowFromTray
	t.Cleanup(func() { restoreWindowFromTray = origRestore })
	var restored []*Window
	restoreWindowFromTray = func(w *Window) {
		restored = append(restored, w)
		origRestore(w)
	}

	a := New(Config{Title: "Main"}, func() Widget { return sized(0, 0) })
	defer a.Close()
	minimized, err := a.OpenWindow(Config{Title: "Minimized"}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	maximized, err := a.OpenWindow(Config{Title: "Maximized", Maximized: true}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	reactive.Set(minimized.state, WindowMinimized)
	reactive.Set(maximized.state, WindowMaximized)

	a.HideToTray()
	a.ShowFromTray()

	if !slices.Equal(restored, []*Window{minimized}) {
		t.Fatalf("restored windows = %v, want only [Minimized]", restored)
	}

	// Minimized active window with no prior HideToTray is also restored.
	restored = nil
	reactive.Set(a.MainWindow().state, WindowMinimized)
	a.ShowFromTray()
	if !slices.Equal(restored, []*Window{a.MainWindow()}) {
		t.Fatalf("active minimized window restored = %v, want [Main]", restored)
	}
}

func TestSetHideDockInTrayConfiguresDockVisibility(t *testing.T) {
	origSetDock := setDockIconForTray
	t.Cleanup(func() { setDockIconForTray = origSetDock })
	var dockCalls []bool
	setDockIconForTray = func(visible bool) {
		dockCalls = append(dockCalls, visible)
	}

	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()

	// Default: HideToTray hides the Dock icon and ShowFromTray restores it.
	a.HideToTray()
	a.ShowFromTray()
	if !slices.Equal(dockCalls, []bool{false, true}) {
		t.Fatalf("default dock calls = %v, want [false true]", dockCalls)
	}

	// Keep Dock visible: HideToTray and ShowFromTray leave the Dock untouched.
	dockCalls = nil
	a.SetHideDockInTray(false)
	a.HideToTray()
	if a.MainWindow().Visible() {
		t.Fatal("window stayed visible after HideToTray with SetHideDockInTray(false)")
	}
	a.ShowFromTray()
	if !a.MainWindow().Visible() {
		t.Fatal("window stayed hidden after ShowFromTray with SetHideDockInTray(false)")
	}
	if len(dockCalls) != 0 {
		t.Fatalf("dock calls with SetHideDockInTray(false) = %v, want none", dockCalls)
	}

	// Disabling Dock hiding while already hidden to tray restores the Dock immediately.
	a.SetHideDockInTray(true)
	a.HideToTray()
	a.SetHideDockInTray(false)
	if !slices.Equal(dockCalls, []bool{false, true}) {
		t.Fatalf("dock calls after live toggle while hidden = %v, want [false true]", dockCalls)
	}
	a.ShowFromTray()
	if !slices.Equal(dockCalls, []bool{false, true}) {
		t.Fatalf("ShowFromTray should not redundantly toggle dock after live restore: %v", dockCalls)
	}
}
