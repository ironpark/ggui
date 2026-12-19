// Package placement restores saved window geometry in logical pixels.
package placement

import (
	"math"

	"github.com/ironpark/ggui/layout"
)

// Record is what Config.Remember keeps of one window.
type Record struct {
	// Position is where the window's content stood, in logical pixels from
	// the top-left corner of Screen, as Window.Position reports it; nil
	// leaves Config's, centered unless it says otherwise.
	Position *layout.Point `json:"position,omitempty"`
	// Width and Height are the size of the content, in logical pixels.
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	// Maximized reopens the window maximized, over the frame above.
	Maximized bool `json:"maximized,omitempty"`
	// Screen is the display the window was on, which Position is on; nil
	// when the window could not tell.
	Screen *Monitor `json:"screen,omitempty"`
	// Asked is what the Config asked for when the window that left this
	// placement opened, for ggui dev to tell a Config edited since; see
	// Request.
	Asked *Request `json:"asked,omitempty"`
}

// Request is the part of a Config a placement overrides, as the code
// had it. An app run by ggui dev compares it with its Config now: where
// they differ the code was edited to place the window otherwise, and the
// window opens as the code says, which is what was just asked for, rather
// than where the last run left it. An app run by itself never looks: its
// user's placement outlives a release that changes the defaults.
type Request struct {
	Width     int           `json:"width"`
	Height    int           `json:"height"`
	Position  *layout.Point `json:"position,omitempty"`
	Screen    string        `json:"screen,omitempty"`
	Maximized bool          `json:"maximized,omitempty"`
}

// Same reports whether a and b ask for the same placement.
func (a Request) Same(b Request) bool {
	if (a.Position == nil) != (b.Position == nil) || a.Position != nil && *a.Position != *b.Position {
		return false
	}
	return a.Width == b.Width && a.Height == b.Height && a.Screen == b.Screen && a.Maximized == b.Maximized
}

// Monitor names the display a placement was taken on by its ID,
// which tells it from another of the same model and which it keeps across
// restarts. The position is kept on the display rather than in the
// desktop, so that a display moved in the arrangement takes its windows
// with it. The name is for whoever reads the file.
type Monitor struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

// placementReach is how much of a window, in logical pixels, must lie in
// the work area for its saved position to be kept as it is: enough of its
// top edge to take hold of it and drag it.
const placementReach = 40

// Display describes a connected monitor in its own coordinate system.
// The primary display comes first.
type Display struct {
	ID   string
	Area layout.Rect
}

type Limits struct {
	MinWidth, MinHeight int
	MaxWidth, MaxHeight int
}

// Restore returns cfg with p applied, among the displays screens: the
// display, its size, kept within cfg's limits and the display's work area,
// its maximized state, and its position. Where the display is still
// connected and the platform supports window positioning, the window opens
// on it, at its saved position, or moved just far enough into the work area
// when the display shrank and the position would leave it out of reach.
// Where the display is gone, the placement does not say which it was, or
// the platform cannot place windows at coordinates (such as Wayland), the
// size and maximized state are kept and the position is left to cfg. With
// no screens to measure against, or a placement without a size, cfg is
// returned as it is.
func Restore(cfg Request, limits Limits, p Record, screens []Display, posSupported bool) Request {
	if len(screens) == 0 || !validLength(p.Width) || !validLength(p.Height) {
		return cfg
	}

	saved, connected := p.Screen.among(screens)
	target := saved
	if !connected {
		target = screenWithID(cfg.Screen, screens)
	}
	area := target.Area
	size := layout.Sz(fitLength(p.Width, area.Size.W, limits.MinWidth, limits.MaxWidth), fitLength(p.Height, area.Size.H, limits.MinHeight, limits.MaxHeight))
	cfg.Width, cfg.Height = roundLength(size.W), roundLength(size.H)
	cfg.Maximized = p.Maximized
	if !posSupported || !connected {
		return cfg
	}
	cfg.Screen = saved.ID
	if pos := p.Position; pos != nil && isFinite(pos.X) && isFinite(pos.Y) && finiteRect(area) {
		at := *pos
		if !reachable(at, size, area) {
			at = into(at, size, area)
		}
		cfg.Position = &at
	}
	return cfg
}

// isFinite reports whether v is neither NaN nor infinite.
func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// finiteRect reports whether all origin and size coordinates of r are finite.
func finiteRect(r layout.Rect) bool {
	return isFinite(r.Origin.X) && isFinite(r.Origin.Y) && isFinite(r.Size.W) && isFinite(r.Size.H)
}

// roundLength converts v to a positive integer bounded to fit in int across
// 32-bit and 64-bit platforms without overflow.
func roundLength(v float64) int {
	r := math.Round(v)
	if math.IsNaN(r) || r < 1 {
		return 1
	}
	if r >= math.MaxInt32 {
		return math.MaxInt32
	}
	return int(r)
}

// validLength reports whether v is a size a window can have.
func validLength(v float64) bool { return v >= 1 && !math.IsInf(v, 0) }

// fitLength bounds v, a saved width or height, by the work area's and then
// by the window's limits, of which a zero one is none: the minimum wins, as
// the window could not be made smaller anyway.
func fitLength(v, area float64, least, most int) float64 {
	if area >= 1 {
		v = min(v, area)
	}
	if most > 0 {
		v = min(v, float64(most))
	}
	return max(v, float64(least), 1)
}

// among returns the display of screens that s names, and whether it is
// connected: by ID alone, as two displays of one model share a name and a
// rearranged one has moved.
func (s *Monitor) among(screens []Display) (Display, bool) {
	if s == nil || s.ID == "" {
		return Display{}, false
	}
	for _, c := range screens {
		if c.ID == s.ID {
			return c, true
		}
	}
	return Display{}, false
}

// screenWithID returns the display of screens whose ID is id, or the first,
// the primary, which stands for the one a window opens on by default.
func screenWithID(id string, screens []Display) Display {
	if id != "" {
		for _, s := range screens {
			if s.ID == id {
				return s
			}
		}
	}
	return screens[0]
}

// reachable reports whether a window of size at pos keeps enough of its top
// edge in area to be dragged.
func reachable(pos layout.Point, size layout.Size, area layout.Rect) bool {
	top, left := area.Origin.Y, area.Origin.X
	return pos.Y >= top && pos.Y <= top+area.Size.H-placementReach &&
		pos.X+size.W >= left+placementReach && pos.X <= left+area.Size.W-placementReach
}

// into moves a window of size at pos the least distance that puts all of it
// in area, which it fits.
func into(pos layout.Point, size layout.Size, area layout.Rect) layout.Point {
	pos.X = max(min(pos.X, area.Origin.X+area.Size.W-size.W), area.Origin.X)
	pos.Y = max(min(pos.Y, area.Origin.Y+area.Size.H-size.H), area.Origin.Y)
	return pos
}
