package ui

import (
	"image/color"
	"math"
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// AccordionEntry describes a keyed disclosure and its persistent content.
//
//gguigen:fluent receiver=value
//gguigen:assert Header(ggui.Widget)
//gguigen:assert Disabled(bool)
//gguigen:assert BindDisabled(ggui.Readable[bool])
type AccordionEntry struct {
	key, title  string
	content     ggui.Widget
	header      ggui.Widget
	disabled    bool
	disabledSrc ggui.Readable[bool]
}

// AccordionItem creates one section. Keys must be unique within an accordion.
func AccordionItem(key, title string, content ggui.Widget) AccordionEntry {
	return AccordionEntry{key: key, title: title, content: content}
}

// Header draws w in the header in place of the title's text, for a section
// headed by an icon and a label, say, or a title with a count beside it:
//
//	ui.AccordionItem("billing", "Billing", body).
//		Header(widget.Row(ui.Icon(icons.File), widget.Text("Billing")).Gap(8))
//
// The title still names the section to screen readers and Probe. Text in w
// takes the header's style and color unless it sets its own; the chevron
// stays at the end of the header, level with w's first line.
func (s AccordionEntry) Header(w ggui.Widget) AccordionEntry { s.header = w; return s }

// Disabled prevents user interaction with the section header.
func (s AccordionEntry) Disabled(v bool) AccordionEntry {
	s.disabled = v
	s.disabledSrc = nil
	return s
}

// BindDisabled follows r for Disabled without rebuilding the accordion.
func (s AccordionEntry) BindDisabled(r ggui.Readable[bool]) AccordionEntry {
	property.Require(r, "AccordionEntry.BindDisabled")
	s.disabledSrc = r
	return s
}

// AccordionWidget gives each enabled header a keyboard tab stop.
// Space/Enter toggle it; arrow navigation is also supported. Open content remains tabbable.
type AccordionWidget struct {
	widgetseal.Impl
	props       property.Owner
	inter       ggui.Interactive
	laidOpen    []string
	open        ggui.Binding[[]string]
	items       []AccordionEntry
	headers     []*accordionHeader
	multiple    bool
	active      int
	focusHeader *accordionHeader
	onChange    func([]string)
	theme       *theme.Theme
	sizes       []ggui.Size
	heights     []float64
	env         ggui.Env
	line        float64 // one line of a header's text
	lastHitID   any
	keysBound   bool
}

// Accordion binds open section keys. By default opening a section closes the
// others; Multiple permits independent sections. Clicking an open section closes it.
func Accordion(open ggui.Binding[[]string], items ...AccordionEntry) *AccordionWidget {
	property.Require(open, "Accordion")
	a := &AccordionWidget{open: open, items: append([]AccordionEntry(nil), items...), active: -1}
	a.inter.Role = ggui.RoleAccordion
	a.inter.AutoKey()
	auto := a.inter.HitID()
	if auto == nil {
		a.inter.SetKey(a)
	}
	seen := map[string]bool{}
	for i, item := range items {
		if seen[item.key] {
			panic("ui: duplicate Accordion key")
		}
		seen[item.key] = true
		if item.disabledSrc != nil {
			a.items[i].disabled = reactive.Peek(item.disabledSrc)
		}
		h := &accordionHeader{owner: a, index: i}
		if item.header == nil {
			h.text = widget.Text(item.title)
		}
		h.Role = ggui.RoleDisclosure
		h.SetName(item.title)
		h.SetInert(a.items[i].disabled)
		h.AutoKey()
		h.reveal = new(ggui.Motion)
		a.headers = append(a.headers, h)
		if a.active < 0 && !a.items[i].disabled {
			a.active = i
		}
	}
	a.remember(auto)
	return a
}

// accordionMemo keys a section's motion in ggui.Remember: the accordion's
// identity and the section's key.
type accordionMemo struct {
	id  any
	key string
}

// remember takes each section's motion kept across builds for the
// accordion's identity k, so that a section rebuilt while it folds folds
// on from where it had got.
func (a *AccordionWidget) remember(k any) {
	if k == nil || !comparableKey(k) {
		return
	}
	for i, h := range a.headers {
		key := a.items[i].key
		h.reveal = ggui.Remember(accordionMemo{k, key}, func() *ggui.Motion { return new(ggui.Motion) })
	}
}

// Multiple allows more than one open section.
func (a *AccordionWidget) Multiple() *AccordionWidget {
	defer property.Watch(&a.props, &a.multiple)()
	a.multiple = true
	return a
}

// Name names the group keyboard target.
func (a *AccordionWidget) Name(s string) *AccordionWidget { a.inter.SetName(s); return a }

// SetName implements Named.
func (a *AccordionWidget) SetName(s string) { a.inter.SetName(s) }

// HasName implements Named.
func (a *AccordionWidget) HasName() bool { return a.inter.HasName() }

// HitID implements ggui.Identified.
func (a *AccordionWidget) HitID() any { return a.inter.HitID() }

// OnChange reports a copy of the open keys after a user toggles a header.
func (a *AccordionWidget) OnChange(fn func([]string)) *AccordionWidget { a.onChange = fn; return a }
func (a *AccordionWidget) isOpen(i int) bool                           { return slices.Contains(a.laidOpen, a.items[i].key) }
func (a *AccordionWidget) toggle(i int) {
	if i < 0 || i >= len(a.items) || a.items[i].disabled {
		return
	}
	key := a.items[i].key
	next := slices.Clone(reactive.Peek(a.open))
	if slices.Contains(next, key) {
		next = slices.DeleteFunc(next, func(k string) bool { return k == key })
	} else if a.multiple {
		next = append(next, key)
	} else {
		next = []string{key}
	}
	reactive.Set(a.open, next)
	ggui.Invalidate(a.env)
	if a.onChange != nil {
		a.onChange(slices.Clone(next))
	}
}

// ConsumesKey implements ggui.KeyConsumer.
func (a *AccordionWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	return navConsumes(ev, navVertical) || ggui.Activates(ev)
}

// HandleKey implements ggui.KeyHandler.
func (a *AccordionWidget) HandleKey(ev ggui.KeyEvent) {
	a.inter.Keyboard(ev, func() { a.toggle(a.active) })
	enabled := func(i int) bool { return !a.items[i].disabled }
	if i, ok := navIndex(ev, navVertical, a.active, len(a.items), enabled); ok {
		a.active = i
		a.focusHeader = a.headers[i]
	}
}

// Adopt keeps the active header when the group is rebuilt.
func (a *AccordionWidget) Adopt(prev any) {
	p, ok := prev.(*AccordionWidget)
	if !ok {
		a.inter.Adopt(prev)
		return
	}
	a.inter.Adopt(&p.inter)
	if p.active >= 0 && p.active < len(p.items) {
		key := p.items[p.active].key
		for i, item := range a.items {
			if item.key == key && !item.disabled {
				a.active = i
				break
			}
		}
	}
}

// Layout implements ggui.Widget.
func (a *AccordionWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer a.props.Layout().EndLayout()
	a.env, a.theme = env, themeOf(env)
	a.laidOpen = append(a.laidOpen[:0], reactive.Get(a.open)...)
	a.sizes = slices.Grow(a.sizes[:0], len(a.items))[:len(a.items)]
	clear(a.sizes)
	a.heights = slices.Grow(a.heights[:0], len(a.items))[:len(a.items)]
	var width, height float64
	t := a.theme
	chevron := t.IconSize + t.Space // the room the chevron takes beside a header
	// One line of a header, which the chevron is centered on however many
	// lines the header runs to.
	label := env.ResolveText(t.Label)
	a.line = label.Size * label.LineHeight
	hitID := a.HitID()
	syncKeys := !a.keysBound || !property.Same(a.lastHitID, hitID)
	if syncKeys {
		a.lastHitID = hitID
		a.keysBound = true
	}
	for i := range a.items {
		if a.items[i].disabledSrc != nil {
			a.items[i].disabled = reactive.Get(a.items[i].disabledSrc)
			a.headers[i].SetInert(a.items[i].disabled)
		}
		item := a.items[i]
		h := a.headers[i]
		if syncKeys {
			h.SetKey(struct {
				Group any
				Item  string
			}{hitID, item.key})
		}
		fg := pick(item.disabled, t.Disabled(t.Fg), t.Fg)
		room := ggui.Loose(ggui.Sz(max(c.MaxW-chevron, 0), ggui.Unbounded))
		if h.text != nil {
			h.text.Style(t.Label).Color(fg)
			h.size = h.text.Layout(room, env)
			h.room = room
			h.fg = fg
			h.linedReady = false
		} else {
			h.size = ggui.MeasureWidget(item.header, room, env.WithText(t.Label.Merge(ggui.TextStyle{Color: fg})))
		}
		// shadcn's py-2.5 inside the trigger's border, which is drawn
		// only as the focus ring but always has its room.
		a.heights[i] = max(a.line, h.size.H) + 2.5*t.Space + 2*t.BorderWidth
		width = max(width, h.size.W+chevron)
		height += a.heights[i]
		h.open = a.isOpen(i)
		// animate-accordion-down and -up run on CSS's ease-out.
		h.progress = h.reveal.Easing(theme.EaseOutCSS.Easing()).LayoutToggle(env, h.open, t.MotionSlow)
		if h.open || h.progress > 0 {
			a.sizes[i] = ggui.MeasureWidget(item.content, ggui.Loose(ggui.Sz(c.MaxW, ggui.Unbounded)), env)
			width = max(width, a.sizes[i].W)
			height += (a.sizes[i].H + 1.25*t.Space) * h.progress
		}
		if i < len(a.items)-1 {
			height += t.BorderWidth // the line under the section, not-last:border-b
		}
	}
	if a.active >= 0 && a.active < len(a.items) && a.items[a.active].disabled {
		a.active = controlkit.StepIndex(-1, 1, len(a.items), func(i int) bool { return !a.items[i].disabled })
	} else if a.active < 0 {
		a.active = controlkit.StepIndex(-1, 1, len(a.items), func(i int) bool { return !a.items[i].disabled })
	}
	return c.Constrain(ggui.Sz(width, height))
}

// Paint implements ggui.Widget.
func (a *AccordionWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.DescribeNode(r, a, func(dst *ggui.Canvas) { a.paint(dst, r) })
}

func (a *AccordionWidget) paint(dst *ggui.Canvas, r ggui.Rect) {
	// The sections ease by themselves; this is for a binding that is no
	// signal, whose change asks for no layout of its own.
	if !slices.Equal(a.laidOpen, reactive.Peek(a.open)) {
		ggui.Invalidate(a.env)
	}
	dst = dst.Clip(r)
	if a.focusHeader != nil {
		dst.RequestFocus(a.focusHeader)
		a.focusHeader = nil
	}
	y := r.Origin.Y
	t := themeOrDefault(a.theme)
	cursor := controlCursor(t)
	for i, item := range a.items {
		h := a.headers[i]
		rect := ggui.Rct(ggui.Pt(r.Origin.X, y), ggui.Sz(r.Size.W, a.heights[i]))
		h.at = rect
		h.Hit(dst, rect, h, cursor)
		top := y + t.BorderWidth + 1.25*t.Space // of the header's text
		// The chevron sits level with the header's first line, as shadcn's
		// items-start puts it, which shows once a title wraps.
		first := pick(a.line > 0, a.line, h.size.H)
		controlkit.PaintIconAt(dst, a.env, controlkit.IconMark{Role: pick(h.open, icons.ChevronUp, icons.ChevronDown), Center: ggui.Pt(rect.Origin.X+rect.Size.W-t.IconSize/2, top+first/2), Size: t.IconSize, Color: pick(item.disabled, t.Disabled(t.MutedFg), t.MutedFg)})
		var face ggui.Widget = h.text
		if h.text == nil {
			face = item.header
		}
		at := ggui.Rct(ggui.Pt(rect.Origin.X, top), h.size)
		dst.Paint(face, at)
		hover := controlkit.Ease(dst, t, h.Anchor(rect), disclosureHoverSlot, pick(h.Hovered && !item.disabled, 1.0, 0.0), a.env.Motion(t.MotionFast))
		if (hover > 0 || (h.Hovered && !item.disabled)) && h.text != nil {
			a.ensureLined(h)
		}
		if hover > 0 && h.text != nil {
			a.underline(dst, h, at, hover)
		}
		FocusRing(dst, &h.Interactive, Ring{Theme: t, Rect: rect, Radius: t.Radius, Color: t.Ring, Motion: a.env.Motion(t.MotionFast)})
		y += a.heights[i]
		controlkit.PaintDisclosure(dst, item.content, controlkit.Disclosure{At: ggui.Pt(r.Origin.X, y), Width: r.Size.W, Size: a.sizes[i], Progress: h.progress, Open: h.open})
		y += (a.sizes[i].H + 1.25*t.Space) * h.progress
		if i < len(a.items)-1 {
			dst.FillRect(ggui.Rct(ggui.Pt(r.Origin.X, y), ggui.Sz(r.Size.W, t.BorderWidth)), t.Border)
			y += t.BorderWidth
		}
	}
}

func (a *AccordionWidget) ensureLined(h *accordionHeader) {
	if h.linedReady || h.text == nil {
		return
	}
	if h.lined == nil {
		h.lined = widget.RichText(widget.Span(a.items[h.index].title).Underline())
	}
	t := themeOrDefault(a.theme)
	fg := h.fg
	if fg == nil {
		fg = pick(a.items[h.index].disabled, t.Disabled(t.Fg), t.Fg)
	}
	h.lined.Style(t.Label).Color(fg)
	h.linedSize = h.lined.Layout(h.room, a.env)
	h.linedReady = true
}

// underline draws shadcn's hover:underline under a header's title at r,
// hover of the way in: a line under every line of a title that wraps, as
// long as that line, where CSS draws one. The lines are the underlined
// copy's, shown through a band under each baseline, over the title
// already painted.
func (a *AccordionWidget) underline(dst *ggui.Canvas, h *accordionHeader, r ggui.Rect, hover float64) {
	a.ensureLined(h)
	base, ok := h.text.Baseline()
	// The two are the same lines when they are the same size, to within
	// what summing fractional advances twice can differ by.
	same := math.Abs(h.linedSize.W-h.size.W) < .01 && math.Abs(h.linedSize.H-h.size.H) < .01
	if !ok || a.line <= 0 || !same {
		dst.FillRect(ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+r.Size.H-1), ggui.Sz(r.Size.W, 1)), fade(themeOrDefault(a.theme).Fg, hover))
		return
	}
	lines := int(max(1, math.Round(h.size.H/a.line)))
	bands := func(dst *ggui.Canvas) {
		// A picture of the title: it is described and takes input once,
		// where it was painted.
		dst = dst.Inert()
		for i := range lines {
			band := ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+base+float64(i)*a.line+accordionUnderlineTop), ggui.Sz(r.Size.W, accordionUnderlineBand))
			dst.Clip(band).Paint(h.lined, r)
		}
	}
	if hover < 1 {
		dst.Layer(ggui.LayerOptions{Fade: 1 - hover}, bands)
		return
	}
	bands(dst)
}

// Where under a baseline the band an underline shows through starts, and
// how tall it is: a text's underline is a pixel under its baseline and
// about one thick.
const (
	accordionUnderlineTop  = .75
	accordionUnderlineBand = 2
)

type accordionHeader struct {
	ggui.Interactive
	owner *AccordionWidget
	index int
	text  *widget.TextWidget
	size  ggui.Size
	at    ggui.Rect // where the header was last painted
	// lined is the title again with every line underlined, lazily created
	// and laid out only when hovered or fading out.
	lined      *widget.RichTextWidget
	linedSize  ggui.Size
	room       ggui.Constraints
	fg         color.Color
	linedReady bool
	reveal     *ggui.Motion // remembered by the accordion's identity and the section's key
	progress   float64
	open       bool // as laid out
}

// Describe implements ggui.Describer: a header reports whether its section
// is open, so expand and collapse mean something.
func (h *accordionHeader) Describe() ggui.SemanticsNode {
	open := h.owner.isOpen(h.index)
	return ggui.SemanticsNode{
		Role:     ggui.RoleDisclosure,
		Name:     h.SemanticName(),
		Expanded: ggui.Expandable(open),
		Disabled: h.IsInert(),
		Actions:  ggui.ActionPress | ggui.ActionFocus | pick(open, ggui.ActionCollapse, ggui.ActionExpand),
	}
}

// Act implements ggui.Actor.
func (h *accordionHeader) Act(a ggui.SemanticsAction) bool {
	if h.IsInert() {
		return false
	}
	open := h.owner.isOpen(h.index)
	switch {
	case a.Kind == ggui.ActionExpand && !open, a.Kind == ggui.ActionCollapse && open, a.Kind == ggui.ActionPress:
		h.owner.active = h.index
		h.owner.toggle(h.index)
	case a.Kind == ggui.ActionExpand, a.Kind == ggui.ActionCollapse:
		// Already the way round it was asked to be.
	default:
		return false
	}
	return true
}

func (h *accordionHeader) HandlePointer(ev ggui.PointerEvent) bool {
	if controlkit.Beyond(ev, h.at) {
		return false // the section's content, which is not the header
	}
	if ev.Kind == ggui.PointerDown && ev.Button == ggui.MouseButtonLeft {
		h.owner.active = h.index
	}
	return h.Pointer(ev, func() { h.owner.toggle(h.index) })
}

func (a *AccordionWidget) name() string {
	return pick(a.inter.SemanticName() != "", a.inter.SemanticName(), stringsOf(a.env).AccordionName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (a *AccordionWidget) Semantics() (ggui.Role, string) { return a.inter.Role, a.name() }

func (h *accordionHeader) HandleKey(ev ggui.KeyEvent) {
	h.owner.active = h.index
	if navConsumes(ev, navVertical) {
		h.owner.HandleKey(ev)
		return
	}
	h.Keyboard(ev, func() { h.owner.toggle(h.index) })
}
func (h *accordionHeader) ConsumesKey(ev ggui.KeyEvent) bool {
	return navConsumes(ev, navVertical) || ggui.Activates(ev)
}

// Describe exposes the group as a container; its headers own focus actions.
func (a *AccordionWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleAccordion, Name: a.name()}
}
