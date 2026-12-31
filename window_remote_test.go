//go:build ggwd_remote && ((unix && !android && !ios) || windows)

package ggui

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/placement"
	"github.com/ironpark/ggui/internal/platform/a11ybridge"
	"github.com/ironpark/ggui/internal/platform/nativemenu"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
)

// An app ggui dev shows in its viewer supports multiple windows, the native
// menu bar on macOS, and system tray icons on macOS and Windows (forwarded to
// the viewer). Before connecting to a v9 viewer, native context menu and
// remote accessibility probes report inactive/unsupported cleanly.
func TestRemoteDisplay(t *testing.T) {
	// ggwd/remote.EnvSocket, which ggui does not import: see package
	// remotedisplay.
	t.Setenv("GGWD_REMOTE_SOCKET", filepath.Join(t.TempDir(), "viewer.sock"))
	wantNativeMenu := runtime.GOOS == "darwin"
	if NativeMenuSupported() != wantNativeMenu {
		t.Errorf("NativeMenuSupported() = %v in a remote app on %s; want %v", NativeMenuSupported(), runtime.GOOS, wantNativeMenu)
	}
	wantTray := runtime.GOOS == "darwin" || runtime.GOOS == "windows"
	if TraySupported() != wantTray {
		t.Errorf("TraySupported() = %v in a remote app on %s; want %v", TraySupported(), runtime.GOOS, wantTray)
	}
	if NativeContextMenuSupported() {
		t.Error("NativeContextMenuSupported() = true in a remote app; want false")
	}
	var b a11ybridge.Bridge
	b.Start(func(a11y.NodeID, a11y.Action) {}, a11y.Always)
	if b.Listening() {
		t.Error("the accessibility bridge listens in a remote app, which has no native window")
	}
}

func TestRemoteMenuAndWindowConfig(t *testing.T) {
	t.Setenv("GGWD_REMOTE_SOCKET", filepath.Join(t.TempDir(), "viewer.sock"))
	pos := Pt(100, 50)
	tl := Pt(16, 14)
	cfg := Config{
		Title:          "Custom",
		Width:          900,
		Height:         600,
		MinWidth:       400,
		MinHeight:      300,
		MaxWidth:       1600,
		MaxHeight:      1200,
		Position:       &pos,
		Resizable:      true,
		Frameless:      false,
		TitlebarHidden: true,
		TrafficLights:  &tl,
		AlwaysOnTop:    true,
		Transparent:    true,
		Hidden:         true,
		Maximized:      true,
		Unfocused:      true,
		PlacementKey:   "editor",
	}
	o := cfg.options()
	if o.Identity != "editor" {
		t.Fatalf("Identity = %q, want editor", o.Identity)
	}
	if !o.TitlebarHidden || o.TrafficLights == nil || o.TrafficLights.X != 16 || o.TrafficLights.Y != 14 {
		t.Fatalf("titlebar options lost: hidden=%v tl=%+v", o.TitlebarHidden, o.TrafficLights)
	}
	if o.Position == nil || o.Position.X != 100 || o.Position.Y != 50 {
		t.Fatalf("position lost: %+v", o.Position)
	}
	if !o.Resizable || o.Undecorated || !o.Floating || !o.Transparent || !o.Hidden || !o.Maximized || !o.Unfocused {
		t.Fatalf("window flags lost: %+v", o)
	}

	a := New(cfg, func() Widget { return sized(0, 0) })
	defer a.Close()
	enabled := State(false)
	checked := State(true)
	ran := 0
	a.SetMenu(Menu("File",
		MenuAction("Save", "cmd+s", func() { ran++ }).BindEnabled(enabled),
		MenuSeparator(),
		MenuAction("Dark", "", func() { ran += 10 }).BindChecked(checked),
	))
	if runtime.GOOS == "darwin" {
		if len(a.MainWindow().menuShortcuts) != 0 {
			t.Fatalf("remote macOS app installed %d duplicate in-window shortcuts, want 0", len(a.MainWindow().menuShortcuts))
		}
	} else if len(a.MainWindow().menuShortcuts) != 1 {
		t.Fatalf("remote %s app installed %d in-window shortcuts, want 1", runtime.GOOS, len(a.MainWindow().menuShortcuts))
	}
	if len(a.menu.ids) != 2 {
		t.Fatalf("menu ids = %v, want 2", a.menu.ids)
	}
	saveID, darkID := a.menu.ids[0], a.menu.ids[1]
	a.runAction(saveID)
	if ran != 0 {
		t.Fatalf("disabled remote menu item ran")
	}
	reactive.Set(enabled, true)
	a.runAction(saveID)
	a.runAction(darkID)
	if ran != 11 {
		t.Fatalf("ran = %d, want 11", ran)
	}

	trayRan := 0
	tr := a.AddTray(TrayConfig{
		Title:   "Status",
		Tooltip: "Tip",
		Menu: []MenuItem{
			MenuAction("Open", "", func() { trayRan++ }),
		},
	})
	if len(tr.set.ids) != 1 {
		t.Fatalf("tray menu ids = %v, want 1", tr.set.ids)
	}
	a.runAction(tr.set.ids[0])
	if trayRan != 1 {
		t.Fatalf("trayRan = %d, want 1", trayRan)
	}
	tr.SetTitle("Updated")
	tr.SetTooltip("New Tip")
	tr.Remove()
}

func TestRemoteRememberPlacement(t *testing.T) {
	t.Setenv("GGWD_REMOTE_SOCKET", filepath.Join(t.TempDir(), "viewer.sock"))
	origPos := windowPositionSupported
	windowPositionSupported = func() bool { return true }
	t.Cleanup(func() { windowPositionSupported = origPos })

	path := filepath.Join(t.TempDir(), "windows.json")
	store := &placementStore{path: path}
	pos := Pt(120, 90)
	if err := placement.Save(path, "editor", placement.Record{
		Position: &pos,
		Width:    920,
		Height:   640,
		Screen:   &placement.Monitor{ID: "laptop", Name: "Built-in"},
	}); err != nil {
		t.Fatal(err)
	}

	a := New(Config{
		Title:        "Editor",
		Width:        800,
		Height:       600,
		PlacementKey: "editor",
	}, func() Widget { return sized(0, 0) })
	defer a.Close()
	a.placements = store

	w := a.MainWindow()
	gotStore := w.restorePlacement(testScreens)
	if gotStore != store {
		t.Fatalf("restorePlacement in remote mode returned %v, want store", gotStore)
	}
	if w.cfg.Width != 920 || w.cfg.Height != 640 || w.cfg.Screen != "laptop" || w.cfg.Position == nil || *w.cfg.Position != pos {
		t.Fatalf("remote restored config = %dx%d screen=%q pos=%v, want 920x640 laptop (120,90)",
			w.cfg.Width, w.cfg.Height, w.cfg.Screen, w.cfg.Position)
	}
}

func TestRemoteContextMenuDispatch(t *testing.T) {
	t.Setenv("GGWD_REMOTE_SOCKET", filepath.Join(t.TempDir(), "viewer.sock"))

	a := New(Config{Title: "Ctx", Width: 400, Height: 300}, func() Widget { return sized(0, 0) })
	defer a.Close()
	w := a.MainWindow()
	var dummyWin ggwd.Window

	ran := false
	items := []MenuItem{
		MenuAction("Copy", "cmd+c", func() { ran = true }),
	}

	// Viewer supports and picks the action.
	ok := w.showContextMenuRemote(&dummyWin, Pt(42, 84), items, func(win *ggwd.Window, x, y float64, entries []nativemenu.Item) (int, bool) {
		if win != &dummyWin || x != 42 || y != 84 || len(entries) != 1 || entries[0].Title != "Copy" {
			t.Fatalf("PopupRemote args = win=%p (%.0f,%.0f) entries=%+v", win, x, y, entries)
		}
		return entries[0].ID, true
	})
	if !ok || !ran {
		t.Fatalf("showContextMenuRemote ok=%v ran=%v, want true, true", ok, ran)
	}

	// Viewer reports unsupported -> returns false without running action.
	ran = false
	ok = w.showContextMenuRemote(&dummyWin, Pt(10, 20), items, func(*ggwd.Window, float64, float64, []nativemenu.Item) (int, bool) {
		return 0, false
	})
	if ok || ran {
		t.Fatalf("showContextMenuRemote(unsupported) ok=%v ran=%v, want false, false", ok, ran)
	}
}

func TestRemoteFileDragForwarding(t *testing.T) {
	t.Setenv("GGWD_REMOTE_SOCKET", filepath.Join(t.TempDir(), "viewer.sock"))

	origSupported := remoteFileDragSupported
	origStart := startRemoteFileDrag
	t.Cleanup(func() {
		remoteFileDragSupported = origSupported
		startRemoteFileDrag = origStart
	})

	filePath := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(filePath, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New(Config{Title: "Drag", Width: 400, Height: 300}, func() Widget { return sized(0, 0) })
	defer a.Close()
	w := a.MainWindow()
	var dummyWin ggwd.Window
	w.window.Store(&dummyWin)

	// Unsupported viewer returns platform.ErrUnsupported.
	remoteFileDragSupported = func() bool { return false }
	if err := w.startFileDrag(FileDrag{Paths: []string{filePath}}, true); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("unsupported remote file drag err = %v, want ErrUnsupported", err)
	}

	// Status mapping on failures must clear fileDragActive so retries work.
	remoteFileDragSupported = func() bool { return true }
	for _, tc := range []struct {
		status ggwd.RemoteFileDragStatus
		want   error
	}{
		{ggwd.RemoteFileDragNoGesture, ErrNoDragGesture},
		{ggwd.RemoteFileDragInProgress, ErrDragActive},
		{ggwd.RemoteFileDragUnsupported, platform.ErrUnsupported},
	} {
		startRemoteFileDrag = func(*ggwd.Window, []string, []byte, func(bool)) (ggwd.RemoteFileDragStatus, error) {
			return tc.status, nil
		}
		if err := w.startFileDrag(FileDrag{Paths: []string{filePath}}, true); !errors.Is(err, tc.want) {
			t.Fatalf("status %d -> err %v, want %v", tc.status, err, tc.want)
		}
		if w.fileDragActive.Load() {
			t.Fatalf("status %d left fileDragActive = true", tc.status)
		}
	}

	// Successful drag encodes icon PNG, forwards paths, and clears fileDragActive when onEnd fires.
	icon := image.NewRGBA(image.Rect(0, 0, 4, 4))
	icon.SetRGBA(0, 0, color.RGBA{0x11, 0x22, 0x33, 0xff})
	var (
		gotPaths []string
		gotPNG   []byte
		captured func(bool)
	)
	startRemoteFileDrag = func(win *ggwd.Window, paths []string, iconPNG []byte, onEnd func(bool)) (ggwd.RemoteFileDragStatus, error) {
		if win != &dummyWin {
			t.Fatalf("unexpected window %p", win)
		}
		gotPaths = paths
		gotPNG = iconPNG
		captured = onEnd
		return ggwd.RemoteFileDragOK, nil
	}
	if err := w.startFileDrag(FileDrag{Paths: []string{filePath}, Icon: icon}, true); err != nil {
		t.Fatalf("startFileDrag(remote OK): %v", err)
	}
	if !w.fileDragActive.Load() {
		t.Fatal("fileDragActive = false while drag is active")
	}
	if len(gotPaths) != 1 || gotPaths[0] != filePath {
		t.Fatalf("forwarded paths = %v, want [%s]", gotPaths, filePath)
	}
	if decoded, err := png.Decode(bytes.NewReader(gotPNG)); err != nil || decoded.Bounds().Dx() != 4 || decoded.Bounds().Dy() != 4 {
		t.Fatalf("forwarded icon PNG decode: err=%v", err)
	}
	// Calling onEnd clears fileDragActive.
	captured(true)
	if w.fileDragActive.Load() {
		t.Fatal("fileDragActive stayed true after onEnd")
	}
}
