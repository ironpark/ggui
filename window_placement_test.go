package ggui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ironpark/ggui/internal/placement"
)

// testScreens are a laptop's display, the primary, and two external
// displays of one model beside it, which share a name: the left one above
// the laptop's top edge, so its corner is negative.
var testScreens = []Screen{
	{Name: "Built-in", ID: "laptop", Size: Sz(1440, 900), WorkArea: Rct(Pt(0, 25), Sz(1440, 875)), Scale: 2},
	{Name: "S22", ID: "s22-right", Position: Pt(1440, 0), Size: Sz(1080, 1920), WorkArea: Rct(Pt(0, 0), Sz(1080, 1920)), Scale: 1},
	{Name: "S22", ID: "s22-left", Position: Pt(-1080, -300), Size: Sz(1080, 1920), WorkArea: Rct(Pt(0, 0), Sz(1080, 1920)), Scale: 1},
}

// on is a placement of 800x500 at pos on the display id.
func on(id string, pos Point) placement.Record {
	return placement.Record{Position: &pos, Width: 800, Height: 500, Screen: &placement.Monitor{ID: id}}
}

func TestPlacedKeepsAReachableFrame(t *testing.T) {
	t.Parallel()
	got := placed(Config{Width: 800, Height: 600}, placement.Record{
		Position: &Point{X: 100, Y: 80}, Width: 1000, Height: 700,
		Screen: &placement.Monitor{ID: "laptop", Name: "Built-in"},
	}, testScreens)
	if got.Screen != "laptop" || got.Position == nil || *got.Position != Pt(100, 80) || got.Width != 1000 || got.Height != 700 || got.Maximized {
		t.Fatalf("placed = screen %q, position %v, %dx%d, maximized %t; want laptop, (100,80), 1000x700, not maximized", got.Screen, got.Position, got.Width, got.Height, got.Maximized)
	}
}

func TestPlacedReopensOnASecondaryDisplay(t *testing.T) {
	t.Parallel()
	got := placed(Config{Width: 640, Height: 480}, on("s22-right", Pt(200, 1000)), testScreens)
	if got.Screen != "s22-right" || got.Position == nil || *got.Position != Pt(200, 1000) || got.Width != 800 || got.Height != 500 {
		t.Fatalf("placed = screen %q at %v %dx%d; want s22-right at (200,1000) 800x500", got.Screen, got.Position, got.Width, got.Height)
	}
}

func TestPlacedTellsDisplaysOfOneNameApart(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"s22-left", "s22-right"} {
		if got := placed(Config{}, on(id, Pt(100, 100)), testScreens); got.Screen != id {
			t.Errorf("a placement on %s reopened on %q", id, got.Screen)
		}
	}
}

func TestPlacedFollowsADisplayThatWasRearranged(t *testing.T) {
	t.Parallel()
	// The right display was moved above the laptop, and listed first.
	moved := []Screen{testScreens[1], testScreens[0], testScreens[2]}
	moved[0].Position = Pt(0, -1920)
	got := placed(Config{}, on("s22-right", Pt(200, 1000)), moved)
	if got.Screen != "s22-right" || got.Position == nil || *got.Position != Pt(200, 1000) {
		t.Fatalf("placed = screen %q at %v; want s22-right at (200,1000), on the display wherever it is", got.Screen, got.Position)
	}
}

func TestPlacedLeavesThePlaceToTheConfigWhenTheDisplayIsGone(t *testing.T) {
	t.Parallel()
	at := Pt(30, 40)
	unplugged := testScreens[:1]
	for _, p := range []placement.Record{
		on("s22-right", Pt(200, 1000)),
		{Position: &Point{X: 100, Y: 100}, Width: 800, Height: 500}, // no display named
	} {
		for _, cfg := range []Config{{Width: 640, Height: 480}, {Width: 640, Height: 480, Position: &at, Screen: "laptop"}} {
			got := placed(cfg, p, unplugged)
			if got.Position != cfg.Position || got.Screen != cfg.Screen {
				t.Errorf("display %v gone, Config at %v on %q: reopened at %v on %q; want the Config's", p.Screen, cfg.Position, cfg.Screen, got.Position, got.Screen)
			}
			if got.Width != 800 || got.Height != 500 {
				t.Errorf("display %v gone: size %dx%d; want the saved 800x500 kept", p.Screen, got.Width, got.Height)
			}
		}
	}
	// The size is fit to the display the Config opens on.
	got := placed(Config{Screen: "laptop"}, placement.Record{Width: 1080, Height: 1900, Screen: &placement.Monitor{ID: "gone"}}, unplugged)
	if got.Width != 1080 || got.Height != 875 {
		t.Fatalf("a tall window from a display gone is %dx%d; want 1080x875, the laptop's work area", got.Width, got.Height)
	}
}

func TestPlacedReopensMaximizedOverTheNormalFrame(t *testing.T) {
	t.Parallel()
	p := on("s22-left", Pt(50, 60))
	p.Maximized = true
	got := placed(Config{Width: 800, Height: 600}, p, testScreens)
	if !got.Maximized {
		t.Fatal("a placement saved maximized reopened normal")
	}
	if got.Screen != "s22-left" || got.Position == nil || *got.Position != Pt(50, 60) || got.Width != 800 || got.Height != 500 {
		t.Fatalf("the frame Restore returns to is %v %dx%d on %q; want (50,60) 800x500 on s22-left", got.Position, got.Width, got.Height, got.Screen)
	}
	// What the user left wins over what the app asks for.
	if placed(Config{Maximized: true}, on("laptop", Pt(10, 30)), testScreens).Maximized {
		t.Fatal("a window closed normal reopened maximized because its Config says so")
	}
}

func TestPlacedWithNothingToGoOnLeavesTheConfig(t *testing.T) {
	t.Parallel()
	at := Pt(10, 10)
	cfg := Config{Width: 640, Height: 480, Position: &at, Maximized: true}
	for name, c := range map[string]struct {
		p       placement.Record
		screens []Screen
	}{
		"no screens":     {on("laptop", Pt(100, 100)), nil},
		"no size":        {placement.Record{Position: &Point{X: 100, Y: 100}, Screen: &placement.Monitor{ID: "laptop"}}, testScreens},
		"negative width": {placement.Record{Width: -5, Height: 700, Screen: &placement.Monitor{ID: "laptop"}}, testScreens},
	} {
		got := placed(cfg, c.p, c.screens)
		if got.Position != cfg.Position || got.Screen != "" || got.Width != 640 || got.Height != 480 || !got.Maximized {
			t.Errorf("%s: the Config changed to %v on %q %dx%d maximized %t", name, got.Position, got.Screen, got.Width, got.Height, got.Maximized)
		}
	}
}

// rememberingApp makes an app whose main window remembers its placement as
// "main", in a file under dir.
func rememberingApp(t *testing.T, dir string) *App {
	t.Helper()
	a := New(Config{Title: "Notes", Width: 640, Height: 480, PlacementKey: "main"}, func() Widget { return sized(0, 0) })
	a.placements = &placementStore{path: filepath.Join(dir, "windows.json")}
	t.Cleanup(a.Close)
	return a
}

// openRemembering does what Window.open does with the window's placement,
// without the native window: restores it and starts keeping it.
func openRemembering(w *Window) {
	store := w.restorePlacement(testScreens)
	screen := testScreens[0]
	for _, s := range testScreens {
		if s.ID == w.cfg.Screen {
			screen = s
			break
		}
	}
	w.trackPlacement(store, screen)
}

func TestARememberedPlacementComesBackAfterClose(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	a := rememberingApp(t, dir)
	openRemembering(a.MainWindow())
	// What notePlacement takes from a window moved onto the left external
	// display and resized, then maximized there.
	a.MainWindow().remembered = placement.Record{Position: &Point{X: 120, Y: 90}, Width: 1000, Height: 700, Screen: &placement.Monitor{ID: "s22-left", Name: "S22"}}
	a.MainWindow().remembered.Maximized = true
	a.Close()

	b := rememberingApp(t, dir)
	bw := b.MainWindow()
	openRemembering(bw)
	if bw.cfg.Screen != "s22-left" || bw.cfg.Position == nil || *bw.cfg.Position != Pt(120, 90) || bw.cfg.Width != 1000 || bw.cfg.Height != 700 || !bw.cfg.Maximized {
		t.Fatalf("reopened on %q at %v %dx%d maximized %t; want s22-left (120,90) 1000x700 maximized", bw.cfg.Screen, bw.cfg.Position, bw.cfg.Width, bw.cfg.Height, bw.cfg.Maximized)
	}
	// Closed again untouched, it keeps what it opened with.
	b.Close()
	c := rememberingApp(t, dir)
	cw := c.MainWindow()
	openRemembering(cw)
	if cw.cfg.Screen != "s22-left" || cw.cfg.Position == nil || *cw.cfg.Position != Pt(120, 90) || cw.cfg.Width != 1000 || !cw.cfg.Maximized {
		t.Fatalf("a window closed as it opened lost its placement: %q %v %dx%d maximized %t", cw.cfg.Screen, cw.cfg.Position, cw.cfg.Width, cw.cfg.Height, cw.cfg.Maximized)
	}
}

func TestARememberedPlacementOnADisplaySinceUnpluggedOpensWhereTheConfigSays(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	a := rememberingApp(t, dir)
	openRemembering(a.MainWindow())
	a.MainWindow().remembered = placement.Record{Position: &Point{X: 400, Y: 300}, Width: 900, Height: 600, Screen: &placement.Monitor{ID: "projector"}}
	a.Close()

	b := rememberingApp(t, dir)
	bw := b.MainWindow()
	openRemembering(bw)
	if bw.cfg.Screen != "" || bw.cfg.Position != nil || bw.cfg.Width != 900 || bw.cfg.Height != 600 {
		t.Fatalf("reopened on %q at %v %dx%d; want centered on the default display at the saved 900x600", bw.cfg.Screen, bw.cfg.Position, bw.cfg.Width, bw.cfg.Height)
	}
}

func TestACorruptPlacementFileIsIgnoredAndReplaced(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "windows.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := rememberingApp(t, dir)
	aw := a.MainWindow()
	openRemembering(aw)
	if aw.cfg.Position != nil || aw.cfg.Width != 640 || aw.cfg.Height != 480 || aw.cfg.Maximized {
		t.Fatalf("a corrupt file changed the Config: %v %dx%d", aw.cfg.Position, aw.cfg.Width, aw.cfg.Height)
	}
	aw.remembered = placement.Record{Position: &Point{X: 10, Y: 20}, Width: 700, Height: 500}
	a.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]placement.Record
	if err := json.Unmarshal(data, &all); err != nil {
		t.Fatalf("the file was not replaced with one that reads: %v\n%s", err, data)
	}
	if p := all["main"]; p.Position == nil || *p.Position != Pt(10, 20) || p.Width != 700 {
		t.Fatalf("saved %+v; want (10,20) 700x500", p)
	}
}

func TestWindowsOfAnAppKeepTheirPlacementsSideBySide(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	a := rememberingApp(t, dir)
	openRemembering(a.MainWindow())
	prefs, err := a.OpenWindow(Config{Title: "Preferences", PlacementKey: "prefs"}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	openRemembering(prefs)
	a.MainWindow().remembered = placement.Record{Width: 1000, Height: 700}
	prefs.remembered = placement.Record{Width: 400, Height: 300}
	a.Close()

	b := rememberingApp(t, dir)
	openRemembering(b.MainWindow())
	other, err := b.OpenWindow(Config{Title: "Preferences", PlacementKey: "prefs"}, func() Widget { return sized(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	openRemembering(other)
	if b.MainWindow().cfg.Width != 1000 || other.cfg.Width != 400 {
		t.Fatalf("widths %d and %d; want 1000 and 400", b.MainWindow().cfg.Width, other.cfg.Width)
	}
}

func TestAWindowThatNeverOpenedKeepsNoPlacement(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	a := rememberingApp(t, dir)
	a.Close()
	if _, err := os.Stat(filepath.Join(dir, "windows.json")); !os.IsNotExist(err) {
		t.Fatalf("a window that never opened wrote its placement: %v", err)
	}
}

func TestOnlyAnAppsWindowRemembersItsPlacement(t *testing.T) {
	t.Parallel()
	p := NewWindowProbe(func() Widget { return sized(0, 0) }, Sz(100, 100))
	defer p.Close()
	p.Window().cfg.PlacementKey = "main"
	if p.Window().restorePlacement(testScreens) != nil {
		t.Fatal("a WindowProbe's window keeps a placement")
	}
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	a.placements = &placementStore{path: filepath.Join(t.TempDir(), "windows.json")}
	if a.MainWindow().restorePlacement(testScreens) != nil {
		t.Fatal("a window without Config.Remember keeps a placement")
	}
}

func TestThePlacementsDirectoryIsNamedForTheApp(t *testing.T) {
	t.Parallel()
	a := NewApp(AppConfig{ID: "com.example.explicit"}, Config{Title: "Notes"}, func() Widget { return sized(0, 0) })
	defer a.Close()
	a.MainWindow().SetTitle("draft.txt — Notes")
	if got := a.identity(); got != "com.example.explicit" {
		t.Errorf("identity %q; want AppConfig.ID %q", got, "com.example.explicit")
	}

	b := New(Config{Title: "Notes"}, func() Widget { return sized(0, 0) })
	defer b.Close()
	b.MainWindow().SetTitle("draft.txt — Notes")
	if got := b.identity(); got == "Notes" || got == "draft.txt — Notes" {
		t.Errorf("identity %q; must not fall back to window title", got)
	}
	b.instanceID = "com.example.notes"
	if got := b.identity(); got != "com.example.notes" {
		t.Errorf("identity %q; want SingleInstance's id", got)
	}
	b.appID = "com.example.override"
	if got := b.identity(); got != "com.example.override" {
		t.Errorf("identity %q; want explicit appID ahead of SingleInstance", got)
	}
	for id, want := range map[string]string{
		"com.example.notes": "com.example.notes",
		"Notes: a/b?":       "Notes_ a_b_",
		"..":                "ggui",
		"":                  "ggui",
	} {
		if got := placementDirName(id); got != want {
			t.Errorf("placementDirName(%q) = %q; want %q", id, got, want)
		}
	}
}

// Under ggui dev a Config edited since the window was last closed is what
// the developer just asked for, so it wins over the placement kept; the
// same Config, and any Config in an app run by itself, leaves the
// placement its say.
func TestAnEditedConfigWinsOverThePlacementUnderDev(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name          string
		dev, edited   bool
		width, height int
	}{
		{"dev, edited", true, true, 800, 480},
		{"dev, as it was", true, false, 1000, 700},
		{"by itself, edited", false, true, 1000, 700},
	} {
		dir := t.TempDir()
		a := rememberingApp(t, dir)
		openRemembering(a.MainWindow())
		a.MainWindow().remembered = placement.Record{Position: &Point{X: 120, Y: 90}, Width: 1000, Height: 700, Screen: &placement.Monitor{ID: "s22-left"}}
		a.Close()

		b := rememberingApp(t, dir)
		b.placements.dev = c.dev
		bw := b.MainWindow()
		if c.edited {
			bw.cfg.Width = 800
		}
		openRemembering(bw)
		if bw.cfg.Width != c.width || bw.cfg.Height != c.height {
			t.Errorf("%s: opened %dx%d, want %dx%d", c.name, bw.cfg.Width, bw.cfg.Height, c.width, c.height)
		}
		// Closed untouched, the edited Config is what was asked for from
		// now on: the next run keeps this window's placement again.
		bw.remembered = placement.Record{Position: &Point{X: 10, Y: 20}, Width: 900, Height: 500, Screen: &placement.Monitor{ID: "s22-left"}}
		b.Close()
		d := rememberingApp(t, dir)
		d.placements.dev = c.dev
		dw := d.MainWindow()
		if c.edited {
			dw.cfg.Width = 800
		}
		openRemembering(dw)
		if dw.cfg.Width != 900 || dw.cfg.Height != 500 {
			t.Errorf("%s: the run after opened %dx%d, want the 900x500 it was closed at", c.name, dw.cfg.Width, dw.cfg.Height)
		}
	}
}

// setWindowPositionSupported overrides windowPositionSupported until t ends.
// Tests calling it must not be parallel.
func setWindowPositionSupported(t *testing.T, supported bool) {
	t.Helper()
	prev := windowPositionSupported
	t.Cleanup(func() { windowPositionSupported = prev })
	windowPositionSupported = func() bool { return supported }
}

// TestPlacementWithoutWindowPositionSupport checks Wayland-like platforms
// where window positioning is unavailable: restore applies size and maximized
// state without applying Position/Screen, and save preserves any existing X11
// Position and Screen while updating size, maximized state and Asked.
func TestPlacementWithoutWindowPositionSupport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "windows.json")

	// 1. Run on a position-capable platform (e.g. X11): saves full frame.
	setWindowPositionSupported(t, true)
	x11App := rememberingApp(t, dir)
	openRemembering(x11App.MainWindow())
	x11App.MainWindow().remembered = placement.Record{
		Position: &Point{X: 120, Y: 90},
		Width:    1000,
		Height:   700,
		Screen:   &placement.Monitor{ID: "s22-left", Name: "S22"},
	}
	x11App.Close()

	// 2. Switch to a platform without window positioning (Wayland).
	setWindowPositionSupported(t, false)
	got := placed(Config{Width: 640, Height: 480}, placement.Record{
		Position:  &Point{X: 120, Y: 90},
		Width:     1000,
		Height:    700,
		Maximized: true,
		Screen:    &placement.Monitor{ID: "s22-left", Name: "S22"},
	}, testScreens)
	if got.Width != 1000 || got.Height != 700 || !got.Maximized {
		t.Fatalf("placed on Wayland = %dx%d maximized=%t; want 1000x700 maximized", got.Width, got.Height, got.Maximized)
	}
	if got.Position != nil || got.Screen != "" {
		t.Fatalf("placed on Wayland applied position/screen: pos=%v screen=%q; want nil and empty", got.Position, got.Screen)
	}

	wlApp := rememberingApp(t, dir)
	wlWin := wlApp.MainWindow()
	openRemembering(wlWin)
	if wlWin.cfg.Width != 1000 || wlWin.cfg.Height != 700 || wlWin.cfg.Maximized {
		t.Fatalf("Wayland reopened %dx%d maximized=%t; want 1000x700 normal", wlWin.cfg.Width, wlWin.cfg.Height, wlWin.cfg.Maximized)
	}
	if wlWin.cfg.Position != nil || wlWin.cfg.Screen != "" {
		t.Fatalf("Wayland reopened with position=%v screen=%q; want nil and empty", wlWin.cfg.Position, wlWin.cfg.Screen)
	}

	// Simulate resize and maximize on Wayland, then close.
	wlWin.notePlacementSize(960, 780)
	wlWin.remembered.Maximized = true
	wlApp.Close()

	// Verify windows.json preserved the X11 Position and Screen while updating
	// Width, Height, Maximized and Asked.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]placement.Record
	if err := json.Unmarshal(data, &all); err != nil {
		t.Fatalf("unmarshal windows.json: %v", err)
	}
	saved := all["main"]
	if saved.Position == nil || *saved.Position != Pt(120, 90) {
		t.Fatalf("saved Position = %v; want preserved X11 (120,90)", saved.Position)
	}
	if saved.Screen == nil || saved.Screen.ID != "s22-left" || saved.Screen.Name != "S22" {
		t.Fatalf("saved Screen = %+v; want preserved X11 s22-left", saved.Screen)
	}
	if saved.Width != 960 || saved.Height != 780 || !saved.Maximized || saved.Asked == nil {
		t.Fatalf("saved size/maximized/asked = %+v; want 960x780 maximized with Asked", saved)
	}

	// 3. Switch back to X11: preserved position/screen + updated size/maximized come back.
	setWindowPositionSupported(t, true)
	backX11 := rememberingApp(t, dir)
	bxw := backX11.MainWindow()
	openRemembering(bxw)
	if bxw.cfg.Screen != "s22-left" || bxw.cfg.Position == nil || *bxw.cfg.Position != Pt(120, 90) ||
		bxw.cfg.Width != 960 || bxw.cfg.Height != 780 || !bxw.cfg.Maximized {
		t.Fatalf("back on X11: screen=%q pos=%v %dx%d maximized=%t; want s22-left (120,90) 960x780 maximized",
			bxw.cfg.Screen, bxw.cfg.Position, bxw.cfg.Width, bxw.cfg.Height, bxw.cfg.Maximized)
	}

	// 4. Fresh Wayland run with no prior windows.json writes no bogus (0,0) Position or Screen.
	setWindowPositionSupported(t, false)
	freshDir := t.TempDir()
	fresh := rememberingApp(t, freshDir)
	openRemembering(fresh.MainWindow())
	fresh.MainWindow().notePlacementSize(900, 600)
	fresh.Close()

	freshData, err := os.ReadFile(filepath.Join(freshDir, "windows.json"))
	if err != nil {
		t.Fatal(err)
	}
	var freshAll map[string]placement.Record
	if err := json.Unmarshal(freshData, &freshAll); err != nil {
		t.Fatalf("unmarshal fresh windows.json: %v", err)
	}
	fp := freshAll["main"]
	if fp.Position != nil || fp.Screen != nil || fp.Width != 900 || fp.Height != 600 {
		t.Fatalf("fresh Wayland placement = %+v; want nil Position/Screen and 900x600", fp)
	}
}

func TestPlacementReadsExistingWindowsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "windows.json")
	const fixture = `{"main":{"width":800,"height":500,"position":{"X":75,"Y":90},"screen":{"id":"laptop"},"asked":{"width":640,"height":480}},"prefs":{"width":300,"height":200}}`
	if err := os.WriteFile(path, []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	setWindowPositionSupported(t, true)
	a := rememberingApp(t, dir)
	a.placements.dev = true
	aw := a.MainWindow()
	openRemembering(aw)
	if aw.cfg.Position == nil || *aw.cfg.Position != Pt(75, 90) || aw.cfg.Width != 800 || aw.cfg.Title != "Notes" {
		t.Fatalf("restored config %+v", aw.cfg)
	}
	a.Close()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var records map[string]struct {
		Position map[string]float64
		Width    int
		Asked    struct{ Width int }
	}
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatal(err)
	}
	main := records["main"]
	if main.Position["X"] != 75 || main.Position["Y"] != 90 || main.Asked.Width != 640 || records["prefs"].Width != 300 {
		t.Fatalf("unexpected saved file %s", data)
	}
}
