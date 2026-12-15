package ui

import (
	"fmt"
	"math"
	"strconv"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// PaginationWidget navigates a one-based page binding. It does not slice data.
// At most five numbered buttons are shown, plus Previous, Next and ellipses for hidden pages.
type PaginationWidget struct {
	widgetseal.Impl
	props                    property.Owner
	inter                    ggui.Interactive
	page                     ggui.Binding[int]
	pages                    ggui.Readable[int]
	previous, next           *ButtonWidget
	previousIcon, nextIcon   *icons.Widget
	previousLabel, nextLabel *widget.TextWidget
	numbers                  [5]*ButtonWidget
	targets                  [5]int
	gaps                     [2]ggui.Widget // the leading and trailing ellipses
	children                 []ggui.Widget
	row                      *widget.WrapWidget
	shape                    paginationShape // what row was built for
	onChange                 func(int)
	labels                   [2]string // as Labels set them; empty follows the Strings
	words                    *Strings  // the Strings of the last layout
}

// paginationShape is which of its parts a pager shows: enough to tell
// whether the row built for one layout serves the next.
type paginationShape struct {
	lead, trail bool
	numbers     int
}

// Pagination creates navigation for pages pages. Zero or negative counts disable it.
// Out-of-range page values are clamped for display, without writing the binding.
func Pagination(page ggui.Binding[int], pages ggui.Readable[int]) *PaginationWidget {
	property.Require(page, "Pagination")
	property.Require(pages, "Pagination")
	p := &PaginationWidget{page: page, pages: pages}
	p.previousIcon, p.nextIcon = Icon(icons.ChevronLeft), Icon(icons.ChevronRight)
	// The words on Previous and Next, which name them, and the pages'
	// names come from the Strings at layout, unless Labels gave them.
	p.previousLabel, p.nextLabel = widget.Text("").NoWrap(), widget.Text("").NoWrap()
	p.previous = ButtonWith(widget.Row(p.previousIcon, p.previousLabel).Gap(paginationGap), func(ggui.UI) { p.move(-1) }).Ghost()
	p.next = ButtonWith(widget.Row(p.nextLabel, p.nextIcon).Gap(paginationGap), func(ggui.UI) { p.move(1) }).Ghost()
	for i := range p.numbers {
		p.numbers[i] = Button("", func(ggui.UI) { p.selectPage(p.targets[i]) }).Size(ButtonIcon)
	}
	for i := range p.gaps {
		p.gaps[i] = &moreIcon{icon: Icon(icons.MoreHorizontal), alt: func(s *Strings) string { return s.MorePages }, side: func(t *theme.Theme) float64 { return ButtonIcon.controlStyle(t).Height }}
	}
	return p
}

// paginationGap is between the chevron and the word of Previous and Next,
// the gap shadcn's button puts between an icon and its label.
const paginationGap = 6.0

// Labels replaces the words on the Previous and Next buttons, which also
// name them, in place of the Strings' Previous and Next. An empty one keeps
// the Strings' word.
func (p *PaginationWidget) Labels(previous, next string) *PaginationWidget {
	defer property.Watch(&p.props, &p.labels)()
	p.labels = [2]string{previous, next}
	p.word()
	return p
}

// word puts the words of Labels, or of the Strings, on Previous and Next.
func (p *PaginationWidget) word() {
	words := p.words.orDefault()
	previous, next := pick(p.labels[0] != "", p.labels[0], words.Previous), pick(p.labels[1] != "", p.labels[1], words.Next)
	p.previousLabel.Content(previous)
	p.nextLabel.Content(next)
	p.previous.Name(previous)
	p.next.Name(next)
}

// Disabled disables all navigation.
func (p *PaginationWidget) Disabled(v bool) *PaginationWidget {
	p.inter.SetInert(v)
	return p
}

// SetName implements Named.
func (p *PaginationWidget) SetName(s string) { p.inter.SetName(s) }

// HasName implements Named.
func (p *PaginationWidget) HasName() bool { return p.inter.HasName() }

// HitID implements ggui.Identified.
func (p *PaginationWidget) HitID() any { return p.inter.HitID() }

// Adopt implements ggui.Adopter.
func (p *PaginationWidget) Adopt(prev any) {
	if q, ok := prev.(*PaginationWidget); ok {
		p.inter.Adopt(&q.inter)
		return
	}
	p.inter.Adopt(prev)
}

// Semantics implements ggui.Semantic.
func (p *PaginationWidget) Semantics() (ggui.Role, string) {
	name := p.inter.SemanticName()
	if name == "" {
		name = p.words.orDefault().PaginationName
	}
	return ggui.RoleGroup, name
}

// OnChange runs after a user selects a different page.
func (p *PaginationWidget) OnChange(fn func(int)) *PaginationWidget { p.onChange = fn; return p }

func (p *PaginationWidget) current(n int) int {
	return min(max(reactive.Peek(p.page), 1), max(n, 1))
}
func (p *PaginationWidget) move(delta int) {
	p.selectPage(p.current(max(reactive.Get(p.pages), 0)) + delta)
}
func (p *PaginationWidget) selectPage(page int) {
	n := max(reactive.Get(p.pages), 0)
	if !p.inter.IsInert() && page >= 1 && page <= n {
		setChanged(p.page, page, p.onChange)
	}
}

// Layout implements ggui.Widget.
func (p *PaginationWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer p.props.Layout().EndLayout()
	p.inter.Sync()
	p.words = stringsOf(env)
	p.word()
	t := themeOf(env)
	// Previous and Next are default-size buttons with less padding on the
	// side their chevron is on.
	pad, near := t.ButtonPad, t.ButtonPad.Left*.6
	if env.Direction() == ggui.DirRTL {
		p.previous.Pad(pad.Top, near, pad.Bottom, pad.Left)
		p.next.Pad(pad.Top, pad.Right, pad.Bottom, near)
	} else {
		p.previous.Pad(pad.Top, pad.Right, pad.Bottom, near)
		p.next.Pad(pad.Top, near, pad.Bottom, pad.Left)
	}
	angle := pick(env.Direction() == ggui.DirRTL, math.Pi, 0.0)
	p.previousIcon.Rotate(angle)
	p.nextIcon.Rotate(angle)
	n := max(reactive.Get(p.pages), 0)
	current := min(max(reactive.Get(p.page), 1), max(n, 1))
	p.previous.Disabled(p.inter.IsInert() || n == 0 || current == 1)
	p.next.Disabled(p.inter.IsInert() || n == 0 || current == n)
	start := max(1, min(current-2, n-4))
	shape := paginationShape{lead: start > 1, trail: start+len(p.numbers) <= n, numbers: min(n, len(p.numbers))}
	for i := range shape.numbers {
		target := start + i
		b := p.numbers[i]
		if p.targets[i] != target {
			p.targets[i] = target
			b.label.Content(strconv.Itoa(target))
		}
		b.SetName(fmt.Sprintf(p.words.PageFormat, target))
		b.selected = target == current
		if target == current {
			b.Outline()
		} else {
			b.Ghost()
		}
		b.Disabled(p.inter.IsInert())
	}
	if p.row == nil || shape != p.shape {
		children := append(p.children[:0], p.previous)
		if shape.lead {
			children = append(children, p.gaps[0])
		}
		for i := range shape.numbers {
			children = append(children, p.numbers[i])
		}
		if shape.trail {
			children = append(children, p.gaps[1])
		}
		p.children = append(children, p.next)
		p.row, p.shape = widget.Wrap(p.children...).Align(widget.AlignCenter), shape
	}
	return p.row.Gap(t.Space/4).Layout(c, env)
}

// Paint implements ggui.Widget. The buttons are one group, named by Name
// or else the Strings' PaginationName, so a screen reader reads them as one
// navigation.
func (p *PaginationWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	name := p.inter.SemanticName()
	if name == "" {
		name = p.words.orDefault().PaginationName
	}
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleGroup, Name: name}, func(dst *ggui.Canvas) {
		dst.Paint(p.row, r)
	})
}

// BindDisabled follows r for all navigation buttons without rebuilding.
func (p *PaginationWidget) BindDisabled(r ggui.Readable[bool]) *PaginationWidget {
	p.inter.BindInert(r)
	return p
}
