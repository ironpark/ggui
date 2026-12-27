// Package facet is ggui's own icon library. A shape with a corner or an edge
// at its top right is cut flat there, as a gem is, and the light comes from
// that side: in duotone the side away from it is in shade.
//
// An icon is drawn once, by a function, and its outline, fill and duotone
// versions are made from that one drawing. The line weight, the corners, the
// cut and the shade are therefore settings rather than separate artwork:
//
//	facet.Search.Icon()                                      // in the Style around it, or Outline
//	facet.Search.With(facet.Duotone).Tone(blue)              // two colors
//	facet.Search.With(facet.Fill.Corner(0))                  // square corners
//	ggui.Provide(icons.SetKey, facet.Set(facet.Duotone), page) // a page and its controls
//	theme.Config{Icons: facet.LibraryFill}                   // a whole theme
//
// New draws an icon of your own in the same style.
package facet

import (
	"fmt"
	"hash/crc32"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
)

type variant uint8

const (
	outline variant = iota
	fill
	duotone
)

// Style is how an icon is drawn. Start from Outline, Fill or Duotone and
// change what you need; each method returns a changed copy. Lengths are in
// units of the 24 by 24 grid the icons are drawn on. The zero Style is
// Outline.
type Style struct {
	variant                          variant
	stroke, corner, cut, tone, shade float64
}

// The three versions of every icon.
var (
	Outline = Style{variant: outline, stroke: 1.75, corner: 3, cut: 5, tone: .35, shade: .5}
	Fill    = Style{variant: fill, stroke: 1.75, corner: 3, cut: 5, tone: .35, shade: .5}
	Duotone = Style{variant: duotone, stroke: 1.75, corner: 3, cut: 5, tone: .35, shade: .5}
)

// Stroke sets the line weight, from 0.5 to 3; the default is 1.75.
func (s Style) Stroke(w float64) Style { s = s.orOutline(); s.stroke = within(w, .5, 3); return s }

// Corner sets how round corners are, from 0 to 6; the default is 3. At 0
// corners, joins and line ends are square.
func (s Style) Corner(r float64) Style { s = s.orOutline(); s.corner = within(r, 0, 6); return s }

// Cut sets the size of the flat cut at the top right, from 0 to 6; the
// default is 5. At 0 there is none.
func (s Style) Cut(c float64) Style { s = s.orOutline(); s.cut = within(c, 0, 6); return s }

// Tone sets the opacity of the shade in Duotone's second layer, from 0 to 1;
// the default is 0.35. The layer's lines are stronger, to stay legible. A
// widget's Tone gives the layer a color of its own instead.
func (s Style) Tone(opacity float64) Style {
	s = s.orOutline()
	s.tone = within(opacity, 0, 1)
	return s
}

// Shade sets how much of a shape Duotone's second layer covers, from 0 to 1;
// the default is 0.5, the half away from the cut.
func (s Style) Shade(part float64) Style {
	s = s.orOutline()
	s.shade = within(part, 0, 1)
	return s
}

func (s Style) orOutline() Style {
	if s == (Style{}) {
		return Outline
	}
	return s
}

func within(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	return min(max(v, lo), hi)
}

// Icon is one icon of the library, or one made with New.
type Icon struct {
	name string
	draw func(*Pen)

	mu    sync.Mutex
	drawn map[Style]*icons.SVG
}

var library = struct {
	sync.RWMutex
	icons map[string]*Icon
}{icons: map[string]*Icon{}}

// New makes an icon of your own that follows every Style as the library's
// do. draw runs once for each Style the icon is used in. Call it once, for a
// package variable: New panics if there is an icon of that name.
//
//	var Ticket = facet.New("ticket", func(p *facet.Pen) {
//		p.Body(p.Rect(3, 6, 18, 12))
//		p.Mark("M14 9v6")
//	})
func New(name string, draw func(*Pen)) *Icon {
	library.Lock()
	defer library.Unlock()
	if library.icons[name] != nil {
		panic(fmt.Sprintf("facet: there is an icon named %q already", name))
	}
	i := &Icon{name: name, draw: draw}
	library.icons[name] = i
	return i
}

// All returns every icon by name, those made with New among them.
func All() []*Icon {
	library.RLock()
	defer library.RUnlock()
	return slices.SortedFunc(maps.Values(library.icons), func(a, b *Icon) int { return strings.Compare(a.name, b.name) })
}

// Lookup finds an icon by its name, such as "arrow-down".
func Lookup(name string) (*Icon, bool) {
	library.RLock()
	defer library.RUnlock()
	i, ok := library.icons[name]
	return i, ok
}

// Name is the icon's name, such as "arrow-down".
func (i *Icon) Name() string { return i.name }

// own is before an icon's name in the role that only a Set of this package
// resolves, so that another library's Set does not replace the icon.
const own = "facet/"

// Icon is a widget of the icon in the Style of the facet Set around it, or
// in Outline.
func (i *Icon) Icon() *icons.Widget {
	return icons.Placeholder(icons.Role(own + i.name)).Fallback(Set(Outline))
}

// With is a widget of the icon in s, whatever is around it.
func (i *Icon) With(s Style) *icons.Widget { return icons.New(i.SVG(s)) }

// mostStyles is how many Styles of one icon are kept drawn. Past it they are
// all dropped, so animating a Style redraws the icon every frame.
const mostStyles = 16

// SVG is the icon in s, for an icons.Map, an icons.Spec or a control that
// takes an *icons.SVG. Duotone's second layer is in the same color as the
// first, at the Style's Tone, unless an icons.Widget has a Tone.
func (i *Icon) SVG(s Style) *icons.SVG {
	s = s.orOutline()
	i.mu.Lock()
	defer i.mu.Unlock()
	if svg := i.drawn[s]; svg != nil {
		return svg
	}
	if i.drawn == nil || len(i.drawn) >= mostStyles {
		i.drawn = map[Style]*icons.SVG{}
	}
	ink, tone := i.layers(s)
	svg := i.parse(tone + ink)
	if tone != "" {
		icons.Duotone(svg, func() (*icons.SVG, *icons.SVG) {
			_, solid := i.layers(s.Tone(1))
			return i.parse(ink), i.parse(solid)
		})
	}
	i.drawn[s] = svg
	return svg
}

func (i *Icon) parse(markup string) *icons.SVG {
	svg, err := icons.Parse([]byte(document(markup)))
	if err != nil {
		panic(fmt.Errorf("facet: icon %q: %w", i.name, err))
	}
	return svg
}

// Source is the icon in s as an SVG document in currentColor, to use
// outside ggui.
func (i *Icon) Source(s Style) string {
	ink, tone := i.layers(s.orOutline())
	return document(tone + ink)
}

func document(markup string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none">` + markup + `</svg>`
}

// Library is the name facet's outline icons are registered under for
// theme.Config's Icons. The other two are LibraryFill and LibraryDuotone.
const (
	Library        theme.IconLibrary = "facet"
	LibraryFill    theme.IconLibrary = "facet-fill"
	LibraryDuotone theme.IconLibrary = "facet-duotone"
)

func init() {
	theme.RegisterIcons(Library, icons.SetKey, Set(Outline))
	theme.RegisterIcons(LibraryFill, icons.SetKey, Set(Fill))
	theme.RegisterIcons(LibraryDuotone, icons.SetKey, Set(Duotone))
}

type set struct{ style Style }

// Set is this library in s, for icons.SetKey: the icons ggui's controls
// draw, and those Icon returns.
func Set(s Style) icons.Set { return set{s.orOutline()} }

// Resolve finds the icon named as role is, as every icons.Role has one.
func (s set) Resolve(role icons.Role) *icons.SVG {
	if i, ok := Lookup(strings.TrimPrefix(string(role), own)); ok {
		return i.SVG(s.style)
	}
	return nil
}

// Facet as the third number of a point cuts that corner flat, by the
// Style's Cut; Facet/2 cuts it by half that.
const Facet = -1.0

// P is a corner of a Poly or a Bend: x, y, and how round it is as a share of
// the Style's Corner, from 0 for sharp, or Facet.
type P [3]float64

// Shape is a closed outline made by a Pen, for Body, Front or Mark.
type Shape struct {
	d            string
	cx, cy, span float64 // its middle, and half its width and height together
}

// Pen records the parts of an icon. What a part is decides how each version
// draws it, so a drawing says what things are and never which version it is.
type Pen struct {
	style Style
	ops   []op
}

type kind uint8

const (
	body kind = iota
	line
	soft
	mark
)

type op struct {
	Shape
	kind kind
	dot  bool // a filled spot rather than a stroke
	halo bool // keeps what was drawn before it at a distance
}

// Body is a closed surface: a line around it in Outline, solid in Fill, and
// half in shade in Duotone.
func (p *Pen) Body(s Shape) { p.ops = append(p.ops, op{Shape: s, kind: body}) }

// Front is a Body in front of what was drawn so far, which it hides, leaving
// a gap around itself.
func (p *Pen) Front(s Shape) { p.ops = append(p.ops, op{Shape: s, kind: body, halo: true}) }

// Line is a stroke along an SVG path, beside the bodies.
func (p *Pen) Line(path string) { p.ops = append(p.ops, op{Shape: Shape{d: path}, kind: line}) }

// Over is a Line across what was drawn so far, with a gap around itself.
func (p *Pen) Over(path string) {
	p.ops = append(p.ops, op{Shape: Shape{d: path}, kind: line, halo: true})
}

// Soft is a Line of lesser weight in the drawing: Duotone draws it in the
// second layer.
func (p *Pen) Soft(path string) { p.ops = append(p.ops, op{Shape: Shape{d: path}, kind: soft}) }

// Mark is a stroke on a Body: Fill cuts it out.
func (p *Pen) Mark(path string) { p.ops = append(p.ops, op{Shape: Shape{d: path}, kind: mark}) }

// MarkShape is a Mark along the edge of s.
func (p *Pen) MarkShape(s Shape) { p.Mark(s.d) }

// Dot is a spot beside the bodies.
func (p *Pen) Dot(x, y float64) { p.spot(line, x, y, .9) }

// SoftDot is a Dot of lesser weight, as Soft is a Line.
func (p *Pen) SoftDot(x, y float64) { p.spot(soft, x, y, .9) }

// MarkDot is a spot on a Body: Fill cuts it out.
func (p *Pen) MarkDot(x, y float64) { p.spot(mark, x, y, .7) }

func (p *Pen) spot(k kind, x, y, size float64) {
	if p.style.variant == fill && k != mark {
		size *= besideSolid
	}
	p.ops = append(p.ops, op{Shape: round(x, y, p.style.stroke*size), kind: k, dot: true})
}

// Rect is a rectangle with the cut at its top right. Its corners and cut
// shrink with it.
func (p *Pen) Rect(x, y, w, h float64) Shape {
	return p.Poly(P{x, y, 1}, P{x + w, y, Facet}, P{x + w, y + h, 1}, P{x, y + h, 1})
}

// smallDisc is the radius under which a Disc is left whole: a cut in a
// small one looks like a dent.
const smallDisc = 6

// Disc is a circle with the cut at its top right, or a whole one when it is
// small.
func (p *Pen) Disc(cx, cy, r float64) Shape {
	if p.style.cut <= 0 || r < smallDisc {
		return round(cx, cy, r)
	}
	// The cut is a chord this far from the middle, eased into the circle at
	// each end by an arc of radius ease that touches both.
	chord, ease := r*(1-.034*p.style.cut), r*.4
	turn := math.Acos((chord - ease) / (r - ease))
	half := (r - ease) * math.Sin(turn)
	at := func(d, a float64) (x, y float64) { return cx + d*math.Cos(a), cy + d*math.Sin(a) }
	const out = -math.Pi / 4 // the way the cut faces
	x, y := at(chord, out)
	along := half / math.Sqrt2
	arc := func(r float64, large string, x, y float64) string {
		return "A" + pair(r, r) + " 0 " + large + " 1 " + pair(x, y)
	}
	x0, y0 := at(r, out+turn)
	x1, y1 := at(r, out-turn)
	return Shape{
		d: "M" + pair(x0, y0) + arc(r, "1", x1, y1) + arc(ease, "0", x-along, y-along) +
			"L" + pair(x+along, y+along) + arc(ease, "0", x0, y0) + "Z",
		cx: cx, cy: cy, span: 2 * r,
	}
}

func round(cx, cy, r float64) Shape {
	arc := "A" + pair(r, r) + " 0 1 1 "
	return Shape{d: "M" + pair(cx+r, cy) + arc + pair(cx-r, cy) + arc + pair(cx+r, cy) + "Z", cx: cx, cy: cy, span: 2 * r}
}

// Free is a closed SVG path within the box x, y, w, h, for a curved shape the
// others cannot make. The Style's Corner and Cut do not reach it.
func (p *Pen) Free(path string, x, y, w, h float64) Shape {
	return Shape{d: path, cx: x + w/2, cy: y + h/2, span: (w + h) / 2}
}

// Poly is a closed polygon, its points given clockwise.
func (p *Pen) Poly(pts ...P) Shape {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, q := range pts {
		x0, y0, x1, y1 = min(x0, q[0]), min(y0, q[1]), max(x1, q[0]), max(y1, q[1])
	}
	w, h := x1-x0, y1-y0
	return Shape{d: p.corners(pts, true, min(w, h)), cx: (x0 + x1) / 2, cy: (y0 + y1) / 2, span: (w + h) / 2}
}

// Bend is an open line through pts, for Line, Over, Soft or Mark.
func (p *Pen) Bend(pts ...P) string { return p.corners(pts, false, 24) }

// corners traces pts, rounding each corner by an arc and cutting the Facet
// ones. side is the shorter side of the shape: a small one has smaller
// corners.
func (p *Pen) corners(pts []P, closed bool, side float64) string {
	radius, cut := p.style.corner*min(1, side/12), p.style.cut*min(1, side/14)
	n := len(pts)
	flat := make([]P, 0, n+1)
	for i, q := range pts {
		if q[2] >= 0 {
			flat = append(flat, q)
			continue
		}
		if cut <= 0 {
			flat = append(flat, P{q[0], q[1], 1})
			continue
		}
		for _, to := range []P{pts[(i+n-1)%n], pts[(i+1)%n]} {
			dx, dy := to[0]-q[0], to[1]-q[1]
			l := math.Hypot(dx, dy)
			t := min(-q[2]*cut, l*.6) / l
			flat = append(flat, P{q[0] + dx*t, q[1] + dy*t, .3})
		}
	}
	var b strings.Builder
	n = len(flat)
	for i, q := range flat {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		if !closed && (i == 0 || i == n-1) || q[2] <= 0 || radius <= 0 {
			b.WriteString(cmd + pair(q[0], q[1]))
			continue
		}
		a, c := flat[(i+n-1)%n], flat[(i+1)%n]
		ax, ay, cx, cy := a[0]-q[0], a[1]-q[1], c[0]-q[0], c[1]-q[1]
		al, cl := math.Hypot(ax, ay), math.Hypot(cx, cy)
		// The arc meets each side t from the corner, no further than its
		// middle, where the next corner's may start.
		tan := math.Tan(math.Acos(within((ax*cx+ay*cy)/(al*cl), -1, 1)) / 2)
		t := min(radius*q[2]/tan, al/2, cl/2)
		sweep := " 0 0 0 "
		if ax*cy-ay*cx < 0 {
			sweep = " 0 0 1 "
		}
		b.WriteString(cmd + pair(q[0]+ax/al*t, q[1]+ay/al*t) + "A" + pair(t*tan, t*tan) + sweep + pair(q[0]+cx/cl*t, q[1]+cy/cl*t))
	}
	if closed {
		b.WriteString("Z")
	}
	return b.String()
}

func num(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/1000+0, 'f', -1, 64)
}

func pair(x, y float64) string { return num(x) + " " + num(y) }

// besideSolid is how much heavier Fill's lines are than Outline's: beside
// solid shapes a line looks thinner than it is.
const besideSolid = 1.25

// gap is the space a Front or an Over keeps around itself.
const gap = 1.5

// layers draws the icon in s as SVG markup: the ink, and the second layer
// under it, which only Duotone has.
func (i *Icon) layers(s Style) (ink, tone string) {
	p := &Pen{style: s}
	i.draw(p)
	var over, under strings.Builder
	// put writes a part of the drawing, without what cuts take out of it
	// and, given a shade, within that alone.
	put := func(b *strings.Builder, part, shade, cuts string) {
		if shade == "" && cuts == "" {
			b.WriteString(part)
			return
		}
		if shade == "" {
			shade = `<path d="M0 0H24V24H0Z" fill="#fff"/>`
		}
		// Named by what it holds, as a web page may hold many of them.
		id := fmt.Sprintf("facet-%08x", crc32.ChecksumIEEE([]byte(shade+cuts)))
		fmt.Fprintf(b, `<mask id="%s" maskUnits="userSpaceOnUse" x="0" y="0" width="24" height="24">%s%s</mask><g mask="url(#%s)">%s</g>`, id, shade, cuts, id, part)
	}
	for n, o := range p.ops {
		var halos, marks string
		for _, later := range p.ops[n+1:] {
			if later.halo {
				halos += s.paint(later, "#000", 2*gap, later.kind == body)
			} else if later.kind == mark && s.variant == fill {
				marks += s.paint(later, "#000", 0, false)
			}
		}
		switch {
		case o.kind == mark && s.variant == fill:
			// Only what it takes out of the bodies shows.
		case o.kind == soft && s.variant == duotone:
			// A thin line needs more weight than a surface to be seen.
			put(&under, `<g opacity="`+num(math.Sqrt(s.tone))+`">`+s.paint(o, "currentColor", 0, false)+`</g>`, "", halos)
		default:
			put(&over, s.paint(o, "currentColor", 0, o.kind == body && s.variant == fill), "", halos+marks)
		}
		if o.kind == body && s.variant == duotone && s.shade > 0 {
			// The half plane under a line as steep as the cut.
			k := o.cx - o.cy + (2*s.shade-1)*o.span
			shade := `<path d="M` + pair(k-40, -40) + "L" + pair(k+64, 64) + `L-100 64L-100 -40Z" fill="#fff"/>`
			put(&under, `<path d="`+o.d+`" fill="currentColor" opacity="`+num(s.tone)+`"/>`, shade, halos)
		}
	}
	return over.String(), under.String()
}

// paint is o as a path in color, extra wider, and filled where solid.
func (s Style) paint(o op, color string, extra float64, solid bool) string {
	width := s.stroke
	if s.variant == fill && o.kind != body && o.kind != mark {
		width *= besideSolid
	}
	interior := "none"
	if solid || o.dot {
		interior = color
	}
	if o.dot {
		width = 0
	}
	width += extra
	out := `<path d="` + o.d + `" fill="` + interior + `"`
	if width > 0 {
		join, limit := "round", "round"
		if s.corner == 0 {
			join, limit = "miter", "square"
		}
		out += ` stroke="` + color + `" stroke-width="` + num(width) + `" stroke-linejoin="` + join + `" stroke-linecap="` + limit + `"`
	}
	return out + "/>"
}
