package ggui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/ironpark/ggui/internal/devstate"
	"github.com/ironpark/ggui/internal/placement"
	"github.com/ironpark/ggui/internal/platform/remotedisplay"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd"
)

// windowPositionSupported reports whether the active display backend supports
// querying and setting window screen coordinates (false on Wayland). Tests
// may replace it.
var windowPositionSupported = func() bool {
	return ggwd.Capabilities().WindowPosition
}

// A window whose Config names a Remember key reopens where it was last
// closed. What it keeps is a placement: the frame the window had while it
// was last shown normally, which is what Restore returns a maximized window
// to, and whether it was maximized. A minimized or fullscreen window's frame
// is the system's, not the user's, so it is never taken.
//
// The placements of an app live in one JSON file under os.UserConfigDir, in
// a directory named for the app (see App.identity), keyed by the Remember
// names. Nothing about them may fail the app: a file that cannot be read or
// written is said once on stderr and otherwise ignored.

// askOf returns what cfg asks for of a window's placement.
func askOf(cfg Config) placement.Request {
	return placement.Request{
		Width: cfg.Width, Height: cfg.Height, Screen: cfg.Screen,
		Position: cfg.Position, Maximized: cfg.Maximized,
	}
}

// placed applies the saved geometry without changing unrelated options.
func placed(cfg Config, p placement.Record, screens []Screen) Config {
	displays := make([]placement.Display, len(screens))
	for i, s := range screens {
		displays[i] = placement.Display{ID: s.ID, Area: s.usable()}
	}
	limits := placement.Limits{MinWidth: cfg.MinWidth, MinHeight: cfg.MinHeight, MaxWidth: cfg.MaxWidth, MaxHeight: cfg.MaxHeight}
	restored := placement.Restore(askOf(cfg), limits, p, displays, windowPositionSupported())
	cfg.Width, cfg.Height = restored.Width, restored.Height
	cfg.Screen, cfg.Position, cfg.Maximized = restored.Screen, restored.Position, restored.Maximized
	return cfg
}

// usable returns the part of s windows are placed in, from its top-left
// corner: its work area, or all of it where that is not known.
func (s Screen) usable() Rect {
	if s.WorkArea.Size.W >= 1 && s.WorkArea.Size.H >= 1 {
		return s.WorkArea
	}
	return Rct(Point{}, s.Size)
}

// placementStore is the file an app's remembered placements live in. A
// store with no path keeps nothing. It is used on the UI thread only.
type placementStore struct {
	path string
	// dev is set in an app ggui dev runs, where a Config edited since a
	// placement was kept wins over it; see placementAsk.
	dev bool
}

// placementFile returns the store the app's windows remember their
// placements in, or nil where none is kept: in a browser, and in an app ggui
// dev shows in its viewer, whose one window is the viewer's.
func (a *App) placementFile() *placementStore {
	if a.placements == nil {
		a.placements = &placementStore{path: placementPath(a.identity()), dev: os.Getenv(devstate.EnvVar) != ""}
	}
	if a.placements.path == "" {
		return nil
	}
	return a.placements
}

// placementPath is where the placements of the app named id are kept, or ""
// where there is nowhere to keep them.
func placementPath(id string) string {
	if runtime.GOOS == "js" {
		return ""
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		placementTrouble(err)
		return ""
	}
	return filepath.Join(dir, placementDirName(id), "windows.json")
}

// placementDirName makes id a single directory name: whatever a file name
// cannot hold on some system becomes an underscore.
func placementDirName(id string) string {
	name := strings.Map(func(r rune) rune {
		switch {
		case r < ' ', strings.ContainsRune(`/\:*?"<>|`, r):
			return '_'
		}
		return r
	}, id)
	name = strings.Trim(name, ". ")
	if name == "" {
		return "ggui"
	}
	return name
}

// identity is the name the app's placements are kept under: the app's id
// where it was given one, as AppID orders them (the bundle identifier, the
// id ggui build linked in, the id given to this App's SingleInstance), or
// else the main window's title as New was given it, or else the
// executable's name.
func (a *App) identity() string {
	if id, src := chooseAppID(platform.BundleID(), buildID, a.instanceID, ""); src > idExecutable {
		return id
	}
	if a.title != "" {
		return a.title
	}
	if exe, err := os.Executable(); err == nil {
		return strings.TrimSuffix(filepath.Base(exe), ".exe")
	}
	return "ggui"
}

func (s *placementStore) load(name string) (placement.Record, bool) {
	p, ok, err := placement.Load(s.path, name)
	if err != nil {
		placementTrouble(err)
	}
	return p, ok
}

// placementTroubled says the first trouble with the placements file once.
var placementTroubled sync.Once

// placementTrouble says on stderr, the first time only, that the windows'
// placements could not be kept: the app runs on as if none were asked for.
func placementTrouble(err error) {
	placementTroubled.Do(func() {
		fmt.Fprintf(os.Stderr, "ggui: window placements are not kept: %v\n", err)
	})
}

// placementEdited says once that a Config edited under ggui dev won over a
// kept placement.
var placementEdited sync.Once

// restorePlacement applies the placement kept under the window's Remember
// name to the Config it is about to open with, measured against screens,
// and returns the store to keep its placement in when it closes: nil when
// it keeps none, as under a WindowProbe, which belongs to no app.
func (w *Window) restorePlacement(screens []Screen) *placementStore {
	if w.cfg.PlacementKey == "" || w.app == nil {
		return nil
	}
	if remotedisplay.On() {
		// Config.Remember is forwarded to ggviewer as the window's hot-restart identity;
		// app-side placement persistence stays disabled while ggviewer owns host windows.
		return nil
	}
	store := w.app.placementFile()
	if store == nil {
		return nil
	}
	w.asked = askOf(w.cfg)
	w.asked.Position = clonePosition(w.asked.Position)
	if p, ok := store.load(w.cfg.PlacementKey); ok {
		if store.dev && p.Asked != nil && !p.Asked.Same(w.asked) {
			placementEdited.Do(func() {
				fmt.Fprintf(os.Stderr, "ggui: the window %q opens as its Config now says, not where it was last closed: the Config was edited\n", w.cfg.PlacementKey)
			})
		} else {
			w.cfg = placed(w.cfg, p, screens)
		}
	}
	return store
}

// trackPlacement starts keeping the window's placement in store, from the
// Config it opened with on screen, the display it opened on; the window's
// events follow it from there.
func (w *Window) trackPlacement(store *placementStore, screen Screen) {
	if store == nil {
		return
	}
	w.remember = store
	w.remembered = placement.Record{Width: float64(w.cfg.Width), Height: float64(w.cfg.Height), Maximized: w.cfg.Maximized}
	if !windowPositionSupported() {
		if prev, ok := store.load(w.cfg.PlacementKey); ok {
			w.remembered.Position = clonePosition(prev.Position)
			w.remembered.Screen = clonePlacementScreen(prev.Screen)
		}
		return
	}
	if w.cfg.Position != nil {
		at := *w.cfg.Position
		w.remembered.Position = &at
	}
	w.remembered.Screen = placementScreenOf(screen)
}

func clonePosition(p *Point) *Point {
	if p == nil {
		return nil
	}
	at := *p
	return &at
}

func clonePlacementScreen(s *placement.Monitor) *placement.Monitor {
	if s == nil {
		return nil
	}
	cp := *s
	return &cp
}

// placementScreenOf names screen in a saved placement, or is nil for a display
// with no ID.
func placementScreenOf(screen Screen) *placement.Monitor {
	if screen.ID == "" {
		return nil
	}
	return &placement.Monitor{ID: screen.ID, Name: screen.Name}
}

// notePlacementSize updates the remembered size without touching Position or
// Screen, used on platforms without window positioning (such as Wayland).
func (w *Window) notePlacementSize(width, height float64) {
	w.remembered.Width = width
	w.remembered.Height = height
	w.remembered.Maximized = false
}

// notePlacement takes the native window's placement as it is now: its
// frame while it is shown normally, and only that it is maximized while it
// is, keeping the frame Restore returns it to. A minimized or fullscreen
// window, or one already gone, changes nothing.
func (w *Window) notePlacement() {
	if w.remember == nil {
		return
	}
	nw := w.window.Load()
	if nw == nil || nw.IsMinimized() || nw.IsFullscreen() {
		return
	}
	if nw.IsMaximized() {
		w.remembered.Maximized = true
		return
	}
	width, height := nw.Size()
	if width < 1 || height < 1 {
		return
	}
	if !windowPositionSupported() {
		w.notePlacementSize(width, height)
		return
	}
	x, y := nw.Position()
	p := placement.Record{Position: &Point{X: x, Y: y}, Width: width, Height: height}
	if m := nw.Monitor(); m != nil {
		p.Screen = placementScreenOf(screenOf(m))
	}
	w.remembered = p
}

// savePlacement keeps the window's placement as it closes, once.
// On platforms without window positioning (such as Wayland), any previously
// saved Position and Screen (for instance from an earlier X11 session) are
// preserved while Width, Height, Maximized and Asked are updated.
func (w *Window) savePlacement() {
	if w.remember == nil {
		return
	}
	// The last move may not have reached the window as an event yet.
	w.notePlacement()
	if !windowPositionSupported() {
		if prev, ok := w.remember.load(w.cfg.PlacementKey); ok {
			w.remembered.Position = clonePosition(prev.Position)
			w.remembered.Screen = clonePlacementScreen(prev.Screen)
		} else {
			w.remembered.Position = nil
			w.remembered.Screen = nil
		}
	}
	asked := w.asked
	w.remembered.Asked = &asked
	if err := placement.Save(w.remember.path, w.cfg.PlacementKey, w.remembered); err != nil {
		placementTrouble(err)
	}
	w.remember = nil
}
