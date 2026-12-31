package ui

import (
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

const (
	tabInset = 3.0 // strip padding all round the label row
	tabGap   = 4.0 // between the labels of a line strip
	tabBadge = 6.0 // between a label and its badge
	tabBar   = 2.0 // the bar marking the shown label of a line strip
	// How far a horizontal strip's bar reaches past the strip's foot:
	// the trigger's padding box ends 4.5 above it and the bar 5 below that.
	tabBarDrop = 0.5
)

// TabsWidget shows one of several pages, picked by a row of labels above.
// Build one with Tabs.
type TabsWidget struct {
	widgetseal.Impl
	props           property.Owner
	line            bool
	rtl             bool
	vertical        bool
	activateOnFocus bool
	active          int
	focusPending    bool
	stripH          float64
	selected        ggui.Binding[int]
	tabs            []TabEntry
	onChange        func(int)

	inter     ggui.Interactive     // hovered is unused; hover holds the label instead
	boxes     []*widget.BoxWidget  // each label, padded
	heads     []ggui.Widget        // each box, in its Tooltip if it has one
	labels    []*widget.TextWidget // each label's own text, nil under a Header
	headShown []float64            // how far a Header's color was toward the text color when laid out
	labelSize []ggui.Size          // padding included
	hover     int                  // the label under the pointer, or -1

	theme     *theme.Theme
	env       ggui.Env // of the last layout, for the one a Header's color asks for
	motion    time.Duration
	padded    bool // pad was given by Pad, in place of the theme's
	headerH   float64
	stripW    float64   // the strip's natural width, inset included
	labelX    []float64 // each label's offset from the strip's left inset
	shown     []float64 // how far each label is into being the shown one, as last painted
	pad       ggui.EdgeInsets
	bodySize  ggui.Size
	labelRect []ggui.Rect
}

// TabEntry is an immutable value description of one page of a Tabs widget;
// build it with Tab. It does not implement ggui.Widget.
//
//gguigen:fluent receiver=value
//gguigen:assert Header(ggui.Widget)
//gguigen:assert Icon(icons.Spec)
//gguigen:assert BindBadge(ggui.Readable[string])
//gguigen:assert Tooltip(string)
//gguigen:assert Disabled(bool)
//gguigen:assert BindDisabled(ggui.Readable[bool])
//gguigen:assert Badge(string)
type TabEntry struct {
	Label   string
	Content ggui.Widget

	header      ggui.Widget
	icon        icons.Spec
	badge       ggui.Readable[string]
	tooltip     string
	disabled    bool
	disabledSrc ggui.Readable[bool]
}

// TabPage is an alias for TabEntry kept for compatibility.
type TabPage = TabEntry

// Tab pairs a label with the page it shows. A nil content makes a tab that
// only picks: a strip whose tabs all have none takes the strip's own height
// and nothing under it, for the caller to show what the index stands for,
// as a filter above a list does.
//
//	ui.Tabs(scope, ui.Tab("All", nil), ui.Tab("Running", nil).Badge("3")).Line()
func Tab(label string, content ggui.Widget) TabEntry { return TabEntry{Label: label, Content: content} }

// Header draws w in the strip in place of the label's text, for a tab with
// an icon or a mark of its own:
//
//	ui.Tab("Build", build).Header(widget.Row(ui.Icon(icons.Hammer), widget.Text("Build")).Gap(6))
//
// The label still names the tab to screen readers and Probe. Text in w
// takes the strip's colors unless it sets its own: the quieter color of a
// tab at rest, and the text color while the tab is shown or the pointer is
// over it. Badge is enough for a count.
func (p TabEntry) Header(w ggui.Widget) TabEntry { p.header = w; return p }

// Icon puts an icon before the tab label. A Header draws its own.
func (p TabEntry) Icon(spec icons.Spec) TabEntry { p.icon = spec; return p }

// Badge shows a short text after the label, in the muted color: a count,
// as on a SidebarEntry. An empty one shows nothing. A Header draws its own.
func (p TabEntry) Badge(text string) TabEntry { return p.BindBadge(ggui.Const(text)) }

// BindBadge follows r for Badge, so that a count changes without the strip
// being rebuilt.
func (p TabEntry) BindBadge(r ggui.Readable[string]) TabEntry {
	property.Require(r, "TabEntry.BindBadge")
	p.badge = r
	return p
}

// Tooltip shows s when the pointer rests on the tab, as Tooltip does.
func (p TabEntry) Tooltip(s string) TabEntry { p.tooltip = s; return p }

// Tabs creates a tab strip bound to selected, the index of the page shown.
// Click selects a page. Arrows move focus, and Space or Enter activates it.
// ActivateOnFocus(true) enables automatic selection. Only the selected page is laid out.
func Tabs(selected ggui.Binding[int], tabs ...TabEntry) *TabsWidget {
	property.Require(selected, "Tabs")
	t := &TabsWidget{selected: selected, tabs: append([]TabEntry(nil), tabs...), hover: -1, active: -1}
	t.inter.Role = ggui.RoleTabs
	t.inter.AutoKey()
	for i, tab := range tabs {
		if tab.disabledSrc != nil {
			t.tabs[i].disabled = reactive.Peek(tab.disabledSrc)
		}
		var head ggui.Widget
		if tab.header != nil {
			head = tab.header
			t.labels = append(t.labels, nil)
		} else {
			label := widget.Text(tab.Label).NoWrap()
			head = label
			if !tab.icon.IsZero() || tab.badge != nil {
				parts := make([]ggui.Widget, 0, 3)
				if ic := IconFromSpec(tab.icon); ic != nil {
					parts = append(parts, ic)
				}
				parts = append(parts, label)
				if tab.badge != nil {
					parts = append(parts, &tabBadgeWidget{tabs: t, index: i, text: widget.Text("").NoWrap(), source: tab.badge})
				}
				align := widget.AlignBaseline
				if !tab.icon.IsZero() {
					align = widget.AlignCenter
				}
				head = widget.Row(parts...).Gap(tabBadge).Align(align)
			}
			t.labels = append(t.labels, label)
		}
		box := widget.Box(head)
		t.boxes = append(t.boxes, box)
		if tab.tooltip != "" {
			// Keyboard focus shows the roving tab's tooltip.
			tip := Tooltip(box, tab.tooltip)
			tip.focusOpens = func(dst *ggui.Canvas, r ggui.Rect) bool {
				return i == t.focusIndex() && dst.HasFocus(tabLabel{t, i}) && dst.FocusVisible()
			}
			t.heads = append(t.heads, tip)
		} else {
			t.heads = append(t.heads, box)
		}
	}
	return t
}

// Line uses the underline-style strip instead of the default segmented
// surface: bare labels a little apart, with a bar in the text color under
// the shown one, or beside it in a Vertical strip.
func (t *TabsWidget) Line() *TabsWidget {
	defer property.Watch(&t.props, &t.line)()
	t.line = true
	return t
}

// Vertical places the tab list beside the active page.
func (t *TabsWidget) Vertical() *TabsWidget {
	defer property.Watch(&t.props, &t.vertical)()
	t.vertical = true
	return t
}

// Pad sets the padding inside each tab, around its label or Header, in
// place of the theme's TabPad, with the shorthand Insets accepts: Pad(0)
// for Headers that bring their own.
func (t *TabsWidget) Pad(sides ...float64) *TabsWidget {
	defer property.Watch(&t.props, &t.padded)()
	defer property.Watch(&t.props, &t.pad)()
	t.pad, t.padded = ggui.Insets(sides...), true
	return t
}

// ActivateOnFocus selects pages while navigating with arrows. By default arrows
// move focus only; Space or Enter activates the focused tab, as in Base UI.
func (t *TabsWidget) ActivateOnFocus(v bool) *TabsWidget {
	t.activateOnFocus = v
	return t
}

// Disabled makes this page unavailable to pointer, keyboard and accessibility actions.
func (p TabEntry) Disabled(v bool) TabEntry {
	p.disabled = v
	p.disabledSrc = nil
	return p
}

// BindDisabled follows r for Disabled without rebuilding the strip.
func (p TabEntry) BindDisabled(r ggui.Readable[bool]) TabEntry {
	property.Require(r, "TabEntry.BindDisabled")
	p.disabledSrc = r
	return p
}

func (t *TabsWidget) enabled(i int) bool { return i >= 0 && i < len(t.tabs) && !t.tabs[i].disabled }
func (t *TabsWidget) focusIndex() int {
	if t.enabled(t.active) {
		return t.active
	}
	if t.enabled(t.index()) {
		return t.index()
	}
	return controlkit.StepIndex(-1, 1, len(t.tabs), t.enabled)
}

// Disabled greys the strip out and ignores input while v is true; the
// selected page stays.
func (t *TabsWidget) Disabled(v bool) *TabsWidget { t.inter.SetInert(v); return t }

// SetName implements Named.
func (t *TabsWidget) SetName(s string) { t.inter.SetName(s) }

// HasName implements Named.
func (t *TabsWidget) HasName() bool { return t.inter.HasName() }

// Semantics implements ggui.Semantic.
func (t *TabsWidget) Semantics() (ggui.Role, string) { return t.inter.Semantics() }

// HitID implements ggui.Identified.
func (t *TabsWidget) HitID() any { return t.inter.HitID() }

// OnChange fires with the new index after the user picks a page.
func (t *TabsWidget) OnChange(fn func(int)) *TabsWidget { t.onChange = fn; return t }

func (t *TabsWidget) clampIndex(v int) int {
	if len(t.tabs) == 0 {
		return -1
	}
	return int(clamp(float64(v), 0, float64(len(t.tabs)-1)))
}

func (t *TabsWidget) index() int {
	if len(t.tabs) == 0 {
		return -1
	}
	return t.clampIndex(reactive.Peek(t.selected))
}

func (t *TabsWidget) pick(i int) {
	if t.enabled(i) && !t.inter.IsInert() {
		t.active = i
		t.focusPending = true
		setChanged(t.selected, i, t.onChange)
	}
}

// Layout implements Widget.
func (t *TabsWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer t.props.Layout().EndLayout()
	t.inter.Sync()
	for i := range t.tabs {
		if t.tabs[i].disabledSrc != nil {
			t.tabs[i].disabled = reactive.Get(t.tabs[i].disabledSrc)
		}
	}
	th := themeOf(env)
	t.theme, t.env, t.rtl = th, env, env.Direction() == ggui.DirRTL
	t.motion = env.Motion(th.MotionFast)
	if !t.padded {
		t.pad = th.TabPad
	}
	t.labelSize, t.labelX = t.labelSize[:0], t.labelX[:0]
	t.headerH, t.stripW, t.stripH = 0, 0, 0
	cur := -1
	if len(t.tabs) > 0 {
		cur = t.clampIndex(reactive.Get(t.selected))
	}
	gap := pick(t.line, tabGap, 0.0)
	for i, head := range t.heads {
		t.boxes[i].Padding(t.pad)
		// A label of the strip's own is recolored in Paint as the pointer
		// crosses it. What a Header draws takes its color from here, so
		// Paint asks for this layout again as that color eases.
		shown := pick(i == cur, 1.0, 0.0)
		if t.labels[i] == nil {
			switch {
			case t.motion == 0:
				// Nothing eases: this is the color Paint would come to,
				// a frame sooner.
				if i == t.hover && !t.inter.IsInert() && t.enabled(i) {
					shown = 1
				}
			case i < len(t.headShown):
				shown = t.headShown[i]
			}
		}
		fg := t.labelColor(i, shown)
		if t.labels[i] != nil {
			t.labels[i].Color(fg)
		}
		s := ggui.MeasureWidget(head, ggui.Loose(ggui.Sz(ggui.Unbounded, c.MaxH)), env.WithText(th.Label.Merge(ggui.TextStyle{Color: fg})))
		t.labelSize = append(t.labelSize, s)
		if t.vertical {
			t.stripH += pick(i > 0, gap, 0.0)
			t.labelX = append(t.labelX, t.stripH)
			t.stripH += s.H
			t.stripW = max(t.stripW, s.W)
		} else {
			t.stripW += pick(i > 0, gap, 0.0)
			t.labelX = append(t.labelX, t.stripW)
			t.stripW += s.W
			t.stripH = max(t.stripH, s.H)
		}
	}
	t.stripW += 2 * tabInset
	t.stripH += 2 * tabInset
	t.headerH = t.stripH
	switch {
	case t.paged():
		t.headerH += th.Space
	case t.line && !t.vertical:
		// A line strip's bar hangs past its foot, into the room a page
		// would leave under it; see barRect.
		t.headerH += math.Ceil(tabBarDrop)
	}
	t.bodySize = ggui.Size{}
	if cur >= 0 && t.tabs[cur].Content != nil {
		body := ggui.Constraints{MinW: c.MinW, MaxW: c.MaxW, MinH: max(c.MinH-t.headerH, 0), MaxH: max(c.MaxH-t.headerH, 0)}
		if t.vertical {
			body = ggui.Constraints{MinW: max(c.MinW-t.stripW-th.Space, 0), MaxW: max(c.MaxW-t.stripW-th.Space, 0), MinH: c.MinH, MaxH: c.MaxH}
		}
		t.bodySize = ggui.MeasureWidget(t.tabs[cur].Content, body, env)
	}
	if t.vertical {
		return c.Constrain(ggui.Sz(t.stripW+pick(t.paged(), th.Space, 0.0)+t.bodySize.W, max(t.stripH, t.bodySize.H)))
	}
	return c.Constrain(ggui.Sz(max(t.stripW, t.bodySize.W), t.headerH+t.bodySize.H))
}

// paged reports whether a tab has a page to show: a strip of tabs without
// any keeps no room for one.
func (t *TabsWidget) paged() bool {
	for _, tab := range t.tabs {
		if tab.Content != nil {
			return true
		}
	}
	return false
}

// barRect is where a line strip marks the label at lr. shadcn hangs the
// bar off the trigger's padding box, the label less its one-pixel border:
// as long as that box, and after:bottom-[-5px] h-0.5 under a trigger that
// is a pixel shorter than the strip's inside and centered in it, which
// lands half a pixel past the strip's foot; after:-right-1 w-0.5 beside a
// vertical one, which lands on the strip's edge.
func (t *TabsWidget) barRect(strip, lr ggui.Rect) ggui.Rect {
	b := themeOrDefault(t.theme).BorderWidth
	if t.vertical {
		x := pick(t.rtl, strip.Origin.X, strip.Origin.X+strip.Size.W-tabBar)
		return ggui.Rct(ggui.Pt(x, lr.Origin.Y+b), ggui.Sz(tabBar, max(0, lr.Size.H-2*b)))
	}
	return ggui.Rct(ggui.Pt(lr.Origin.X+b, strip.Origin.Y+strip.Size.H-tabBar+tabBarDrop), ggui.Sz(max(0, lr.Size.W-2*b), tabBar))
}

// labelColor is the color of label i when it is k of the way to the text
// color, which the shown page's label and one under the pointer have at
// one: from the quieter color shadcn gives a tab at rest, 60% of the text
// color on a light page and the muted one on a dark page. A tab that cannot
// be picked is at half strength.
func (t *TabsWidget) labelColor(i int, k float64) color.Color {
	th := themeOrDefault(t.theme)
	fg := th.Fg
	if k < 1 {
		rest := pick(controlkit.IsDark(th.Bg), th.MutedFg, fade(th.Fg, .6))
		fg = rest
		if k > 0 {
			fg = mix(rest, th.Fg, k)
		}
	}
	if t.inter.IsInert() || !t.enabled(i) {
		fg = th.Disabled(fg)
	}
	return fg
}

// Paint implements Widget. The strip is one semantics node holding a tab
// per label, which no amount of looking at the hit regions could tell:
// the header's key region and the labels' pointer regions are siblings.
func (t *TabsWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.DescribeNode(r, t, func(dst *ggui.Canvas) { t.paint(dst, r) })
}

func (t *TabsWidget) paint(dst *ggui.Canvas, r ggui.Rect) {
	dst = dst.Clip(r)
	th := themeOrDefault(t.theme)
	strip := mirrorHorizontal(ggui.Rct(r.Origin, ggui.Sz(min(t.stripW, r.Size.W), min(t.stripH, r.Size.H))), r, t.rtl)
	header := strip
	if !t.vertical {
		header = ggui.Rct(r.Origin, ggui.Sz(r.Size.W, strip.Size.H))
	}
	t.placeLabels(strip, r)
	cur := t.index()
	// Each label eases into and out of being the shown one where it stands,
	// as shadcn's triggers do under transition-all: the surface of the one
	// left fades out while that of the one picked fades in, and nothing
	// slides between them.
	t.shown = t.shown[:0]
	for i := range t.labelRect {
		t.shown = append(t.shown, controlkit.Ease(dst, th, ggui.Anchor{Rect: header, ID: i}, tabShownSlot, pick(i == cur, 1.0, 0.0), t.motion))
	}
	if !t.line {
		t.paintStrip(dst, strip)
	}
	t.paintLabels(dst, header, cur)
	if t.line {
		t.paintUnderlines(dst, strip)
	}
	if t.focusPending && t.focusIndex() >= 0 {
		dst.RequestFocus(tabLabel{t, t.focusIndex()})
		t.focusPending = false
	}
	if focus := t.focusIndex(); focus >= 0 {
		FocusRing(dst, &t.inter, Ring{Theme: th, Rect: t.labelRect[focus], Radius: th.RadiusSm, Color: th.Ring, Motion: t.motion})
	}
	if cur >= 0 && t.tabs[cur].Content != nil {
		at := ggui.Pt(r.Origin.X, r.Origin.Y+t.headerH)
		if t.vertical {
			at = ggui.Pt(r.Origin.X+t.stripW+th.Space, r.Origin.Y)
			if t.rtl {
				at.X = r.Origin.X
			}
		}
		dst.Paint(t.tabs[cur].Content, ggui.Rct(at, t.bodySize))
	}
}

// placeLabels finds where each label stands in strip, which lies in r:
// one under another down a vertical strip, side by side along a
// horizontal one, mirrored under right-to-left.
func (t *TabsWidget) placeLabels(strip, r ggui.Rect) {
	t.labelRect = t.labelRect[:0]
	for i, s := range t.labelSize {
		var lr ggui.Rect
		if t.vertical {
			lr = ggui.Rct(ggui.Pt(strip.Origin.X+tabInset, strip.Origin.Y+tabInset+t.labelX[i]), ggui.Sz(max(strip.Size.W-2*tabInset, 0), s.H))
		} else {
			lr = mirrorHorizontal(ggui.Rct(ggui.Pt(r.Origin.X+tabInset+t.labelX[i], r.Origin.Y+tabInset), ggui.Sz(s.W, max(strip.Size.H-2*tabInset, 0))), r, t.rtl)
		}
		t.labelRect = append(t.labelRect, lr)
	}
}

// paintStrip paints the muted strip of the default tabs and, under each
// label as far as it is shown, the raised surface of the shown tab: a
// card with its shadow on a light page, an outlined tint on a dark one.
func (t *TabsWidget) paintStrip(dst *ggui.Canvas, strip ggui.Rect) {
	th := themeOrDefault(t.theme)
	dst.FillRoundRect(strip, th.Radius, th.Muted)
	dark := controlkit.IsDark(th.Bg)
	for i, lr := range t.labelRect {
		k := t.shown[i]
		if k <= 0 {
			continue
		}
		if dark {
			dst.FillRoundRect(lr, th.RadiusSm, fade(fade(th.InputBorder, .3), k))
			dst.StrokeRoundRect(lr, th.RadiusSm, th.BorderWidth, fade(th.InputBorder, k))
			continue
		}
		shadow := th.CardShadow
		shadow.Color = fade(shadow.Color, k)
		dst.Shadow(lr, th.RadiusSm, shadow)
		dst.FillRoundRect(lr, th.RadiusSm, fade(th.Bg, k))
	}
}

// paintLabels paints each label as a tab of the strip's node, taking the
// pointer and the keys while it can be picked, in the color of how far it
// is shown or hovered. The shown label, cur, takes no hover, and the hover
// eases under header.
func (t *TabsWidget) paintLabels(dst *ggui.Canvas, header ggui.Rect, cur int) {
	cursor := controlCursor(t.theme)
	for i, lr := range t.labelRect {
		dst.Describe(lr, tabLabel{t, i})
		if !t.inter.IsInert() && t.enabled(i) {
			dst.HitPointer(lr, tabLabel{t, i})
			dst.HitKey(lr, tabLabel{t, i})
			dst.HitCursor(lr, cursor)
		}
		over := i == t.hover && i != cur && !t.inter.IsInert() && t.enabled(i)
		hover := controlkit.Ease(dst, themeOrDefault(t.theme), ggui.Anchor{Rect: header, ID: i}, tabHoverSlot, pick(over, 1.0, 0.0), t.motion)
		if label := t.labels[i]; label != nil {
			label.Color(t.labelColor(i, max(hover, t.shown[i])))
		} else {
			t.recolorHeader(i, max(hover, t.shown[i]))
		}
		dst.Paint(t.heads[i], lr)
	}
}

// recolorHeader notes that tab i's Header should be k of the way to the
// text color, and asks for the layout that gives it that color: a Header is
// the caller's widget, which takes its color from the Env it is laid out
// in, so it cannot be recolored in Paint as a label of the strip's own is.
func (t *TabsWidget) recolorHeader(i int, k float64) {
	for len(t.headShown) < len(t.tabs) {
		t.headShown = append(t.headShown, pick(len(t.headShown) == t.index(), 1.0, 0.0))
	}
	if t.headShown[i] != k {
		t.headShown[i] = k
		ggui.Invalidate(t.env)
	}
}

// paintUnderlines paints the bar of the line variant by each label as far
// as it is shown.
func (t *TabsWidget) paintUnderlines(dst *ggui.Canvas, strip ggui.Rect) {
	th := themeOrDefault(t.theme)
	for i, lr := range t.labelRect {
		k := t.shown[i]
		if k <= 0 {
			continue
		}
		// The bar by the shown label is the text color whatever the accent,
		// and nothing is ruled along the rest of the strip. It fades in
		// and out with its label, shadcn's after:transition-opacity.
		bar := fade(pick(t.inter.IsInert() || !t.enabled(i), th.Disabled(th.Fg), th.Fg), k)
		at := t.barRect(strip, lr)
		if s := dst.Scale(); s > 0 && !t.vertical {
			// On whole device pixels, as a browser snaps a box it paints:
			// a pixel past the strip at 1x rather than a blurred edge.
			at.Origin.Y = math.Round(at.Origin.Y*s) / s
		}
		dst.FillRect(at, bar)
	}
}

// HandleKey implements KeyHandler: Left and Right move between pages.
func (t *TabsWidget) HandleKey(ev ggui.KeyEvent) {
	t.inter.Keyboard(ev, nil)

	if t.inter.IsInert() || ev.Kind != ggui.KeyPress || len(t.tabs) == 0 {
		return
	}
	if ggui.Activates(ev) {
		t.pick(t.focusIndex())
		return
	}
	axis := pick(t.vertical, navVertical, navBoth)
	if i, ok := navIndex(controlkit.DirectionalKey(ev, t.rtl && !t.vertical), axis, t.focusIndex(), len(t.tabs), t.enabled); ok {
		t.active = i
		t.focusPending = true
		if t.activateOnFocus {
			t.pick(i)
		}
	}
}

// ConsumesKey keeps navigation and activation keys within the tab list.
func (t *TabsWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	return navConsumes(ev, pick(t.vertical, navVertical, navBoth)) || ggui.Activates(ev)
}

// Adopt implements ggui.Adopter.
func (t *TabsWidget) Adopt(prev any) {
	p, ok := prev.(*TabsWidget)
	if !ok {
		t.inter.Adopt(prev)
		return
	}
	t.inter.Adopt(&p.inter)
	t.hover = p.hover
	t.active = p.active
	if len(p.headShown) == len(t.tabs) {
		t.headShown = p.headShown
	}
}

// tabBadgeWidget is the text after a tab's label: what its source reads,
// and nothing, the gap before it included, while that is empty.
type tabBadgeWidget struct {
	widgetseal.Impl
	tabs   *TabsWidget
	index  int
	text   *widget.TextWidget
	source ggui.Readable[string]
	empty  bool
	color  color.Color // as last laid out
}

// Layout implements ggui.Widget. The badge is muted, and fades with the
// label of a tab that cannot be picked.
func (b *tabBadgeWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s := reactive.Get(b.source)
	if b.empty = s == ""; b.empty {
		return ggui.Size{}
	}
	th := themeOf(env)
	col := th.MutedFg
	if b.tabs.inter.IsInert() || !b.tabs.enabled(b.index) {
		col = th.Disabled(col)
	}
	b.color = col
	return b.text.Content(s).Color(col).Layout(c, env)
}

// Paint implements ggui.Widget.
func (b *tabBadgeWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !b.empty {
		dst.Paint(b.text, r)
	}
}

// Baseline implements ggui.Baseliner: the text's.
func (b *tabBadgeWidget) Baseline() (float64, bool) {
	if b.empty {
		return 0, false
	}
	return ggui.BaselineOf(b.text)
}

// Vacant implements ggui.Vacant: an empty badge leaves no gap.
func (b *tabBadgeWidget) Vacant() bool { return b.empty }

var (
	tabShownSlot = ggui.NewSlot[*ggui.Motion]("tab shown")
	tabHoverSlot = ggui.NewSlot[*ggui.Motion]("tab hover")
)

// tabLabel is the pointer handler for one label.
type tabLabel struct {
	t *TabsWidget
	i int
}

// Semantics implements ggui.Semantic: each label is a tab.
func (l tabLabel) Semantics() (ggui.Role, string) { return ggui.RoleTab, l.t.tabs[l.i].Label }

// Describe implements ggui.Describer: which tab is the shown one.
func (l tabLabel) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{
		Role:     ggui.RoleTab,
		Name:     l.t.tabs[l.i].Label,
		Selected: l.i == l.t.index(),
		Disabled: l.t.inter.IsInert() || !l.t.enabled(l.i),
		Actions:  ggui.ActionSelect | ggui.ActionPress | ggui.ActionFocus,
	}
}

// Act implements ggui.Actor: showing this tab's page.
func (l tabLabel) Act(a ggui.SemanticsAction) bool {
	if l.t.inter.IsInert() || !l.t.enabled(l.i) || (a.Kind != ggui.ActionSelect && a.Kind != ggui.ActionPress) {
		return false
	}
	l.t.pick(l.i)
	return true
}

func (l tabLabel) HandlePointer(ev ggui.PointerEvent) bool {
	if l.t.inter.IsInert() || !l.t.enabled(l.i) {
		return false
	}
	return hoverPick(ev, l.i, &l.t.hover, func() { l.t.pick(l.i) })
}

func (l tabLabel) Adopt(prev any) {
	if p, ok := prev.(tabLabel); ok {
		l.t.inter.Adopt(&p.t.inter)
		l.t.active = p.t.active
		if p.t.hover == p.i {
			l.t.hover = l.i
		}
		// The strip itself registers no region, so its labels carry over
		// how far each Header was shown.
		if len(p.t.headShown) == len(l.t.tabs) {
			l.t.headShown = p.t.headShown
		}
	}
}

// BindDisabled follows r for Disabled without rebuilding the control.
func (t *TabsWidget) BindDisabled(r ggui.Readable[bool]) *TabsWidget { t.inter.BindInert(r); return t }

// Each tab is an accessibility focus target; only the roving tab is a Tab stop.
func (l tabLabel) TabStop() bool { return l.t.enabled(l.i) && l.i == l.t.focusIndex() }
func (l tabLabel) HitID() any {
	if owner := l.t.HitID(); owner != nil {
		return childKey{owner: owner, part: l.i}
	}
	return nil
}
func (l tabLabel) ConsumesKey(ev ggui.KeyEvent) bool { return l.t.ConsumesKey(ev) }
func (l tabLabel) HandleKey(ev ggui.KeyEvent) {
	if ev.Kind == ggui.KeyFocus {
		l.t.active = l.i
	}
	l.t.HandleKey(ev)
}

// Describe keeps the named list available as a focus shortcut; focus itself
// belongs to its roving child so assistive technology announces the active tab.
func (t *TabsWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleTabs, Name: t.inter.SemanticName(), Disabled: t.inter.IsInert(), Actions: ggui.ActionFocus}
}

// Act forwards a request to focus the list to its roving tab.
func (t *TabsWidget) Act(a ggui.SemanticsAction) bool {
	if a.Kind != ggui.ActionFocus || t.inter.IsInert() || t.focusIndex() < 0 {
		return false
	}
	t.focusPending = true
	return true
}
