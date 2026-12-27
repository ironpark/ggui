// Package icons supplies themeable, monochrome SVG icons. Semantic roles let
// controls share placeholders without depending on a particular icon library.
package icons

import (
	"image/color"
	"sync"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
)

// Role identifies what an icon means, independently of its library's filename.
type Role string

// Spec is an immutable value specification of an icon: either a semantic Role
// resolved against Env/Theme icon sets, or an explicit SVG asset.
type Spec struct {
	role  Role
	asset *SVG
	size  float64
	alt   string
}

// RoleSpec creates a Spec referencing a semantic icon role.
func RoleSpec(role Role) Spec { return Spec{role: role} }

// SVGSpec creates a Spec referencing an explicit SVG asset.
func SVGSpec(asset *SVG) Spec { return Spec{asset: asset} }

// IsZero reports whether s specifies neither a role nor an SVG asset.
func (s Spec) IsZero() bool { return s.role == "" && s.asset == nil }

// Role returns the semantic role of s, if any.
func (s Spec) Role() Role { return s.role }

// Asset returns the explicit SVG asset of s, if any.
func (s Spec) Asset() *SVG { return s.asset }

// Size returns a copy of s with an explicit pixel size.
func (s Spec) Size(px float64) Spec { s.size = max(0, px); return s }

// Alt returns a copy of s with an accessible image description.
func (s Spec) Alt(text string) Spec { s.alt = text; return s }

// Widget builds an *icons.Widget from s using fallback for semantic roles.
// A zero Spec returns nil.
func (s Spec) Widget(fallback Set) *Widget {
	if s.IsZero() {
		return nil
	}
	var w *Widget
	if s.asset != nil {
		w = New(s.asset)
	} else {
		w = Placeholder(s.role).Fallback(fallback)
	}
	if s.size > 0 {
		w.Size(s.size)
	}
	if s.alt != "" {
		w.Alt(s.alt)
	}
	return w
}

const (
	Check        Role = "check"
	Close        Role = "close"
	ChevronDown  Role = "chevron-down"
	ChevronUp    Role = "chevron-up"
	ChevronLeft  Role = "chevron-left"
	ChevronRight Role = "chevron-right"
	Search       Role = "search"
	Alert        Role = "alert"
	Info         Role = "info"
	Plus         Role = "plus"
	Minus        Role = "minus"
	Download     Role = "download"
	File         Role = "file"
	Sun          Role = "sun"
	Moon         Role = "moon"
	Grip         Role = "grip"
	Loader       Role = "loader"
	Undo         Role = "undo"
	Redo         Role = "redo"
	// MoreHorizontal is three dots in a row: steps or pages left out.
	MoreHorizontal Role = "more-horizontal"
	Copy           Role = "copy"
	ArrowDown      Role = "arrow-down"
	PanelLeft      Role = "panel-left"
)

// Roles returns a fresh slice of all built-in semantic icon roles.
func Roles() []Role {
	return []Role{
		Check, Close,
		ChevronDown, ChevronUp, ChevronLeft, ChevronRight,
		Search, Alert, Info,
		Plus, Minus, Download, File,
		Sun, Moon, Grip, Loader,
		Undo, Redo, MoreHorizontal,
		Copy, ArrowDown, PanelLeft,
	}
}

// Set resolves semantic roles to reusable SVG assets. Return nil for an unknown
// role so that the theme or fallback set can supply it.
type Set interface{ Resolve(Role) *SVG }

// Map is a small custom set. Treat it as immutable after providing it to a tree.
type Map map[Role]*SVG

func (m Map) Resolve(r Role) *SVG { return m[r] }

// SetKey selects icons in an Env or Theme. Env overrides Theme per role.
var SetKey = ggui.NewEnvKey[Set]("icons")

// ToneKey is the second color of the duotone icons in an Env or Theme, which
// Widget.Tone overrides. Without either they are drawn in one color.
var ToneKey = ggui.NewEnvKey[color.Color]("icon tone")

// Duotone gives flat, an icon in one color, the two layers a Widget draws in
// its place when it has a Tone: tone in that color, and ink over it. layers
// runs once, when they are first needed. It returns flat, and is for one not
// drawn yet.
func Duotone(flat *SVG, layers func() (ink, tone *SVG)) *SVG {
	flat.layers = sync.OnceValues(layers)
	return flat
}

// Resolve looks in the local Env, the theme, and finally fallback.
func Resolve(env ggui.Env, fallback Set, role Role) *SVG {
	if local, ok := env.Get(SetKey); ok && local != nil {
		if asset := local.Resolve(role); asset != nil {
			return asset
		}
	}
	if themed, ok := theme.InternalOf(env, widgetseal.Borrow()).Get(SetKey); ok && themed != nil {
		if asset := themed.Resolve(role); asset != nil {
			return asset
		}
	}
	if fallback != nil {
		return fallback.Resolve(role)
	}
	return nil
}

func colorOr(c, fallback color.Color) color.Color {
	if c != nil {
		return c
	}
	return fallback
}

// Widget is a decorative icon by default. Alt adds an accessible image name.
type Widget struct {
	widgetseal.Impl
	props    property.Owner
	role     Role
	asset    *SVG
	fallback Set
	size     float64
	color    color.Color
	tone     color.Color
	rotation float64
	alt      string
	env      ggui.Env

	// What Layout resolved under env, for Paint: the asset of role, or
	// nil to resolve it there, the color an unset Color draws in, and the
	// color it draws in, which Color keeps up to date.
	resolved *SVG
	inherit  color.Color
	ink      color.Color
}

// Placeholder resolves a role during paint using the Env captured in Layout.
// Set a fallback explicitly, or use ui.Icon for the built-in Lucide fallback.
func Placeholder(role Role) *Widget { return &Widget{role: role, size: 16} }

// New uses an explicit asset independent of the inherited icon set.
func New(asset *SVG) *Widget { return &Widget{asset: asset, size: 16} }
func (w *Widget) Fallback(set Set) *Widget {
	if !property.Same(w.fallback, set) {
		w.fallback, w.resolved = set, nil
		w.props.Changed()
	}
	return w
}
func (w *Widget) Size(px float64) *Widget {
	defer property.Watch(&w.props, &w.size)()
	w.size = max(0, px)
	return w
}

// Color sets the icon tint; nil inherits. Changing the color is paint-only
// (matching widget.TextWidget.Color), so controls like Button can recolor
// icons during Paint without invalidating an enclosing ggui.Cached layout.
func (w *Widget) Color(c color.Color) *Widget {
	w.color = c
	w.resolveInk()
	return w
}

// Tone sets the color of a duotone icon's second layer; nil inherits ToneKey.
// Icons of one layer ignore it. Like Color, it is paint-only.
func (w *Widget) Tone(c color.Color) *Widget {
	w.tone = c
	return w
}

// second is the color of the second layer, or nil to draw in one color.
func (w *Widget) second() color.Color {
	c := w.tone
	if c == nil {
		c, _ = w.env.Get(ToneKey)
	}
	if c == nil {
		c, _ = theme.InternalOf(w.env, widgetseal.Borrow()).Get(ToneKey)
	}
	if c == nil {
		return nil
	}
	return ggui.ResolveColor(c, w.env)
}

// resolveInk sets ink from Color or, without one, from the inherited
// color.
func (w *Widget) resolveInk() {
	w.ink = w.inherit
	if w.color != nil {
		w.ink = ggui.ResolveColor(w.color, w.env)
	}
}

// Rotate sets clockwise rotation in radians around the icon's center.
func (w *Widget) Rotate(radians float64) *Widget {
	defer property.Watch(&w.props, &w.rotation)()
	w.rotation = radians
	return w
}
func (w *Widget) Alt(name string) *Widget {
	defer property.Watch(&w.props, &w.alt)()
	w.alt = name
	return w
}
func (w *Widget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer w.props.Layout().EndLayout()
	w.env = env
	w.resolved = nil
	if w.asset == nil {
		w.resolved = Resolve(env, w.fallback, w.role)
	}
	w.inherit = env.Text().Color
	if w.inherit == nil {
		w.inherit = theme.InternalOf(env, widgetseal.Borrow()).Fg
	}
	w.inherit = ggui.ResolveColor(w.inherit, env)
	w.resolveInk()
	return c.Constrain(ggui.Sz(w.size, w.size))
}
func (w *Widget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if w.alt != "" && dst != nil {
		dst.Leaf(r, ggui.SemanticsNode{Role: ggui.RoleImage, Name: w.alt})
	}
	asset := w.asset
	if asset == nil {
		asset = w.resolved
	}
	if asset == nil {
		asset = Resolve(w.env, w.fallback, w.role)
	}
	col := w.ink
	if col == nil { // painted before any Layout
		col = ggui.ResolveColor(colorOr(w.color, theme.InternalOf(w.env, widgetseal.Borrow()).Fg), w.env)
	}
	side := min(w.size, r.Size.W, r.Size.H)
	at := ggui.Rct(r.Origin.Add(ggui.Pt((r.Size.W-side)/2, (r.Size.H-side)/2)), ggui.Sz(side, side))
	if asset != nil && asset.layers != nil {
		if second := w.second(); second != nil {
			ink, tone := asset.layers()
			tone.Draw(dst, at, second, w.rotation)
			asset = ink
		}
	}
	asset.Draw(dst, at, col, w.rotation)
}
