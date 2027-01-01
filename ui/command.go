package ui

import (
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// CommandEntry describes an action in a searchable command list.
//
//gguigen:fluent receiver=value
//gguigen:assert Icon(icons.Spec)
//gguigen:assert Leading(ggui.Widget)
//gguigen:assert Group(string)
//gguigen:assert Shortcut(string)
//gguigen:assert Keywords(...string)
//gguigen:assert Disabled(bool)
//gguigen:assert BindDisabled(ggui.Readable[bool])
//gguigen:assert Checked(bool)
type CommandEntry struct {
	label       string
	run         ggui.Action
	keywords    []string
	disabled    bool
	disabledSrc ggui.Readable[bool]
	shortcut    string
	group       string
	icon        ggui.Widget
	line        bool // a separator rather than an action
	checks      bool // Checked was called: the row is one that can be checked
	checked     bool
}

// CommandItem creates an action. Labels need not be unique.
func CommandItem(label string, run ggui.Action) CommandEntry {
	return CommandEntry{label: label, run: run}
}

// CommandSeparator creates a line between entries, from one edge of the
// list to the other. It is shown while the search is empty and hidden
// once a query filters the list.
func CommandSeparator() CommandEntry { return CommandEntry{line: true, disabled: true} }

// Icon puts an icon from spec before the label. A zero Spec removes it.
func (e CommandEntry) Icon(spec icons.Spec) CommandEntry {
	if ic := IconFromSpec(spec); ic != nil {
		e.icon = ic
	} else {
		e.icon = nil
	}
	return e
}

// Leading puts an arbitrary decoration widget before the label.
func (e CommandEntry) Leading(w ggui.Widget) CommandEntry { e.icon = w; return e }

// Group labels a contiguous group of entries. Empty groups disappear when filtering.
func (e CommandEntry) Group(name string) CommandEntry { e.group = name; return e }

// Shortcut displays a key hint without registering a global shortcut; a
// chord shows as MenuItemEntry.Shortcut shows it.
func (e CommandEntry) Shortcut(s string) CommandEntry { e.shortcut = s; return e }

// Keywords adds search terms that are not displayed.
func (e CommandEntry) Keywords(terms ...string) CommandEntry {
	e.keywords = append([]string(nil), terms...)
	return e
}

// Disabled leaves the entry visible but excludes it from selection.
func (e CommandEntry) Disabled(v bool) CommandEntry {
	e.disabled = v
	e.disabledSrc = nil
	return e
}

// BindDisabled follows r for Disabled without rebuilding the command list.
func (e CommandEntry) BindDisabled(r ggui.Readable[bool]) CommandEntry {
	property.Require(r, "CommandEntry.BindDisabled")
	e.disabledSrc = r
	return e
}

// Checked marks the entry as one that is on or off, the current theme
// among the themes say, and shows a check mark at its right edge while v
// is true. An entry with a Shortcut shows that there instead, as shadcn's
// item hides its check beside a shortcut; it is read out as checked either
// way.
func (e CommandEntry) Checked(v bool) CommandEntry { e.checks, e.checked = true, v; return e }

// commandListMode determines how the list filters, handles keys and
// labels its search. Both row styles use list chrome.
type commandListMode uint8

const (
	commandMode commandListMode = iota
	comboboxListMode
)

func (m commandListMode) rowStyle() menuItemStyle {
	return pick(m == comboboxListMode, listStyle, commandStyle)
}

// CommandWidget is an inline search field and scrollable action list. Put it in
// Dialog for a command palette. Query state belongs to the caller.
type CommandWidget struct {
	widgetseal.Impl
	props              property.Owner
	query              ggui.Binding[string]
	entries            []CommandEntry
	searchIdx          commandSearchIndex
	rankScratch        commandRankScratch
	items              []*menuItemWidget
	field              *TextFieldWidget
	results            *commandResults
	scroll             *widget.ScrollWidget
	list               *widget.BoxWidget // the rows and the padding around them, inside the scroll
	offset             *ggui.StateValue[float64]
	panel              *widget.BoxWidget
	body               *widget.ColumnWidget
	styled             *widget.StyledWidget
	resultsBox         *widget.BoxWidget // the scroll at its height
	searchBox          *widget.BoxWidget // the search field's pill
	searchRow          *commandSearchRow
	searchWrap         *widget.BoxWidget  // the space around the pill
	hintBox            *widget.BoxWidget  // the space around the hint
	hint               *widget.TextWidget // the key hints under the results
	matched            []int
	highlight          int
	lastQuery          string
	initialized        bool
	height             float64
	stable, borderless bool
	hints              bool
	hintNav, hintSel   string   // as HintLabels set them; empty follows the Strings
	emptyText          string   // as Empty set it
	emptySet           bool     // Empty was called: emptyText wins over the Strings
	placeholderSet     bool     // Placeholder was called
	nameSet            bool     // Name was called
	words              *Strings // the Strings of the last layout
	dismiss            func()   // closes the dialog it is in, set by CommandDialog
	inDialog           bool     // rows take the dialog's larger radius
	hasDisabledSrc     bool     // any entry carries BindDisabled
	hasCustomLeading   bool     // any entry carries a custom Leading/Icon widget
	matchGen           uint64   // bumped whenever matched changes
	disabledGen        uint64   // bumped whenever an entry's disabled flag changes
	itemStyleGen       uint64   // bumped whenever item styling/labels change
	appliedItemsReady  bool
	appliedItemRadius  float64
	appliedItemStay    bool
	mode               commandListMode
	keepOpen           bool                     // choosing leaves the popup open, as a multiple combobox does
	loop               bool                     // the arrows wrap past the ends of the list
	onKey              func(ggui.KeyEvent) bool // sees a key before the list does, set by its owner
	theme              *theme.Theme
	env                ggui.Env
	rects              []ggui.Rect
	revealPending      bool
	motion             controlkit.PointerMotion
	lastRect           ggui.Rect
	requireDrift       bool
}

// commandListHeight is the most a command list's rows take before the
// list scrolls: 288 with the padding around them.
const commandListHeight = 276

// Command keeps the entries whose label and Keywords the query abbreviates,
// as cmdk does: its letters in their order, in either case, so "tdt" finds
// "Toggle dark theme". The closer matches come first, inside each group and
// group by group, and the first of them is highlighted. Up/Down
// move through enabled matches and stop at the ends unless Loop is set, Home
// and End go to the first and last, and Enter runs the highlighted action.
// IME composition and the other editing keys stay with widget.TextInput.
func Command(query ggui.Binding[string], entries ...CommandEntry) *CommandWidget {
	return newCommandList(query, commandMode, entries)
}

func newCommandList(query ggui.Binding[string], mode commandListMode, entries []CommandEntry) *CommandWidget {
	property.Require(query, "Command")
	c := &CommandWidget{mode: mode, query: query, highlight: -1, height: commandListHeight, offset: ggui.State(0.0)}
	// The search field's name and placeholder come from the Strings at
	// layout, unless Name and Placeholder set them.
	c.field = TextField(query).OnKey(c.key)
	if c.field.input.HitID() == nil {
		c.field.input.Key(c)
	}
	c.field.plain = true
	c.results = &commandResults{owner: c}
	c.list = widget.Box(c.results)
	c.scroll = widget.Scroll(c.list).BindOffset(c.offset)
	c.setEntries(entries)
	return c
}

// setEntries refreshes results while retaining the editor, query and focus.
// Combobox uses it when its options change; callers arrange a fresh layout.
func (c *CommandWidget) setEntries(entries []CommandEntry) {
	c.entries = append([]CommandEntry(nil), entries...)
	c.searchIdx.valid = false
	c.items = make([]*menuItemWidget, 0, len(entries))
	c.matched = c.matched[:0]
	c.highlight = -1
	c.initialized = false
	c.revealPending = false
	c.hasDisabledSrc = false
	c.hasCustomLeading = false
	c.appliedItemsReady = false
	c.matchGen++
	c.itemStyleGen++
	c.rects = make([]ggui.Rect, len(entries))
	if len(c.results.headings) > 0 {
		active := make(map[string]struct{}, len(entries))
		for _, e := range entries {
			if e.group != "" {
				active[e.group] = struct{}{}
			}
		}
		for group := range c.results.headings {
			if _, ok := active[group]; !ok {
				delete(c.results.headings, group)
			}
		}
	}
	for i, e := range entries {
		if e.disabledSrc != nil {
			c.hasDisabledSrc = true
			c.entries[i].disabled = reactive.Peek(e.disabledSrc)
			e.disabled = c.entries[i].disabled
		}
		item := newMenuItem(e.label, func(ggui.UI) { c.choose(i) }).Disabled(e.disabled)
		item.commandIndex = i
		item.style = c.mode.rowStyle()
		item.Key(item)
		if e.shortcut != "" {
			item.Shortcut(e.shortcut)
		}
		if e.icon != nil {
			c.hasCustomLeading = true
			item.Icon(e.icon)
		}
		if e.checks {
			item.Checked(e.checked)
			item.markHidden = e.shortcut != ""
		}
		item.hoverMotion = &c.motion
		item.hoverDrift = &c.requireDrift
		item.onHover = func() { c.highlight = i }
		c.items = append(c.items, item)
	}
}

// Entries replaces the actions, keeping the search field, its query and
// its focus: a palette built once lists the actions of the moment each
// time it opens.
func (c *CommandWidget) Entries(entries ...CommandEntry) *CommandWidget {
	c.setEntries(entries)
	c.props.Changed()
	return c
}

// CommandDialog creates a compact, accessible command palette overlay. The
// command owns its spacing; no visible dialog title is added. Choosing an
// action closes the dialog before the action runs. Present it with
// b.Present(open, ui.CommandDialog(command)) or u.Present(ui.CommandDialog(command)).
func CommandDialog(command *CommandWidget) DialogOverlay {
	d := Dialog("", command).CloseButton(false).Compact().Width(384).TopAt(1.0 / 3)
	d.defaultName = func(s *Strings) string { return s.Commands }
	d.onBuild = func(close func()) {
		command.inDialog = true
		command.Borderless()
		command.dismiss = close
	}
	return d
}

// Placeholder sets the search hint, in place of the Strings'
// SearchCommandsHint.
func (c *CommandWidget) Placeholder(s string) *CommandWidget {
	c.placeholderSet = true
	c.field.Placeholder(s)
	return c
}

// Name names the search field for tests and the inspector, in place of the
// Strings' SearchCommands.
func (c *CommandWidget) Name(s string) *CommandWidget {
	c.nameSet = true
	c.field.Name(s)
	return c
}

// InsetSearch does nothing: the search field is always a rounded pill
// inset in the panel. It remains for code written when that was an option.
func (c *CommandWidget) InsetSearch() *CommandWidget { return c }

// HintLabels words the footer Hints shows, "Navigate" and "Select" in the
// Strings' HintNavigate and HintSelect, for this list alone. An empty one
// keeps the Strings' word.
func (c *CommandWidget) HintLabels(navigate, choose string) *CommandWidget {
	defer property.Watch(&c.props, &c.hintNav)()
	defer property.Watch(&c.props, &c.hintSel)()
	c.hintNav, c.hintSel = navigate, choose
	if c.hint != nil {
		c.hint.Content(c.hintText())
	}
	return c
}

// hintText is the footer Hints shows.
func (c *CommandWidget) hintText() string {
	words := c.words.orDefault()
	navigate, choose := c.hintNav, c.hintSel
	if navigate == "" {
		navigate = words.HintNavigate
	}
	if choose == "" {
		choose = words.HintSelect
	}
	return "↑↓ " + navigate + "   ↵ " + choose
}

// Empty sets what the list says when nothing matches, in place of the
// Strings' NoResults; a Combobox's list says their NoItemsFound.
func (c *CommandWidget) Empty(s string) *CommandWidget {
	defer property.Watch(&c.props, &c.emptyText)()
	c.emptyText, c.emptySet = s, true
	if c.results.empty != nil {
		c.results.empty.Content(s)
	}
	return c
}

// emptyLabel is what the list says when nothing matches.
func (c *CommandWidget) emptyLabel() string {
	if c.emptySet {
		return c.emptyText
	}
	return pick(c.mode == comboboxListMode, c.words.orDefault().NoItemsFound, c.words.orDefault().NoResults)
}

// localize words the search field and the hints in the Strings of env,
// where no setter worded them. A Combobox's list, whose search field is
// the Combobox's own input, is named for searching options.
func (c *CommandWidget) localize(env ggui.Env) {
	c.words = stringsOf(env)
	if !c.nameSet {
		c.field.Name(pick(c.mode == comboboxListMode, c.words.SearchOptions, c.words.SearchCommands))
	}
	if !c.placeholderSet {
		c.field.Placeholder(c.words.SearchCommandsHint)
	}
	if c.hint != nil {
		c.hint.Content(c.hintText())
	}
}

// Hints shows a compact keyboard navigation footer.
func (c *CommandWidget) Hints() *CommandWidget {
	defer property.Watch(&c.props, &c.hints)()
	c.hints = true
	return c
}

// Borderless removes the outer border when a Dialog or another panel supplies it.
func (c *CommandWidget) Borderless() *CommandWidget {
	defer property.Watch(&c.props, &c.borderless)()
	c.borderless = true
	return c
}

// Loop makes Down from the last match go to the first and Up from the first
// to the last. The highlight stops at either end by default, as cmdk's does
// without its loop option.
func (c *CommandWidget) Loop(v bool) *CommandWidget {
	c.loop = v
	return c
}

// StableHeight reserves Height pixels even when filtering leaves fewer results.
func (c *CommandWidget) StableHeight() *CommandWidget {
	defer property.Watch(&c.props, &c.stable)()
	c.stable = true
	return c
}

// Height limits the results area, excluding the search field and padding.
func (c *CommandWidget) Height(h float64) *CommandWidget {
	defer property.Watch(&c.props, &c.height)()
	c.height = max(0, h)
	return c
}

// ensureSearchEntries refreshes the flat search arenas after entries change.
// The search strategy is fixed when the list is built.
func (c *CommandWidget) ensureSearchEntries() {
	if c.searchIdx.valid && len(c.searchIdx.spans) == len(c.entries) {
		return
	}
	c.searchIdx.rebuild(c.entries, c.mode == comboboxListMode)
}

// updateEntrySearch marks the cached search arenas dirty after an in-place
// label update (e.g. ComboboxWidget.Format).
func (c *CommandWidget) updateEntrySearch(i int) {
	if i >= 0 && i < len(c.entries) {
		c.searchIdx.valid = false
		c.itemStyleGen++
	}
}

func (c *CommandWidget) filter() {
	rawQuery := strings.TrimSpace(reactive.Get(c.query))
	query := strings.ToLower(rawQuery)
	if c.initialized && query == c.lastQuery {
		return
	}
	c.initialized = true
	c.lastQuery = query
	c.matchGen++
	c.matched = c.matched[:0]
	c.highlight = -1
	if query == "" {
		for i, e := range c.entries {
			c.matched = append(c.matched, i)
			if !e.line && c.highlight < 0 && !e.disabled {
				c.highlight = i
			}
		}
		reactive.Set(c.offset, 0)
		return
	}
	if c.mode == commandMode {
		// A palette finds what the query abbreviates, best match first; a
		// combobox's list, below, keeps what contains it, in its order.
		c.matched = c.rankInto(c.matched[:0], rawQuery)
		for _, i := range c.matched {
			if !c.entries[i].disabled {
				c.highlight = i
				break
			}
		}
		reactive.Set(c.offset, 0)
		return
	}
	c.ensureSearchEntries()
	qMask := asciiMaskOfString(query)
	arena := c.searchIdx.lowerArena
	for i, sp := range c.searchIdx.spans {
		if sp.length == 0 || (sp.asciiMask&qMask) != qMask {
			continue
		}
		if strings.Contains(arena[sp.off:sp.off+sp.length], query) {
			c.matched = append(c.matched, i)
			if c.highlight < 0 && !c.entries[i].disabled {
				c.highlight = i
			}
		}
	}
	reactive.Set(c.offset, 0)
}

func (c *CommandWidget) choose(index int) {
	if index < 0 || index >= len(c.entries) || c.entries[index].disabled {
		return
	}
	if !c.keepOpen {
		if popup, ok := widget.PopupOf(c.env); ok {
			popup.Hide()
		}
		if c.dismiss != nil {
			c.dismiss()
		}
	}
	if fn := c.entries[index].run; fn != nil {
		ggui.RunAction(fn)
	}
}

func (c *CommandWidget) key(ev ggui.KeyEvent) bool {
	if ev.Mods != (ggui.Mods{}) {
		return false
	}
	if c.onKey != nil && c.onKey(ev) {
		return true
	}
	switch ev.Key {
	case ggui.KeyEnter, ggui.KeyNumpadEnter:
		c.filter()
		c.choose(c.highlight)
		return true
	case ggui.KeyHome, ggui.KeyEnd:
		if c.mode == comboboxListMode {
			// In a combobox these move the caret in its input.
			return false
		}
		c.moveHighlight(ev)
		return true
	case ggui.KeyArrowDown, ggui.KeyArrowUp:
		c.moveHighlight(ev)
		return true
	}
	return false
}

// moveHighlight moves the highlight to the enabled match ev steps to.
func (c *CommandWidget) moveHighlight(ev ggui.KeyEvent) {
	c.filter()
	at := slices.Index(c.matched, c.highlight)
	next, _ := navIndex(ev, navVertical, at, len(c.matched), func(j int) bool { return !c.entries[c.matched[j]].disabled })
	if !c.loop && c.mode == commandMode && at >= 0 && (ev.Key == ggui.KeyArrowDown && next < at || ev.Key == ggui.KeyArrowUp && next > at) {
		// Past either end the highlight stays where it is.
		next = at
	}
	if next >= 0 {
		c.highlight = c.matched[next]
		c.revealPending = true
	}
}

// Layout implements ggui.Widget.
func (c *CommandWidget) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	defer c.props.Layout().EndLayout()
	c.env = env
	c.localize(env)
	if c.hasDisabledSrc {
		for i := range c.entries {
			if c.entries[i].disabledSrc != nil {
				d := reactive.Get(c.entries[i].disabledSrc)
				if d != c.entries[i].disabled {
					c.entries[i].disabled = d
					c.items[i].Disabled(d)
					c.disabledGen++
				}
			}
		}
	}
	c.filter()
	if c.highlight < 0 || (c.highlight < len(c.entries) && c.entries[c.highlight].disabled) {
		c.highlight = -1
		for _, i := range c.matched {
			if !c.entries[i].line && !c.entries[i].disabled {
				c.highlight = i
				break
			}
		}
	}
	t := themeOf(env)
	c.theme = t
	// The rows sit a panel's padding inside their group, which sits another
	// inside the panel; the search pill is inset as far. The padding is
	// inside the scroll, so a separator can reach the panel's edges.
	// A combobox's rows sit only in the panel's padding, as a menu's do.
	edge := t.PanelPad.Left + t.PanelPad.Right
	listPad := ggui.Insets(t.PanelPad.Top, edge, t.PanelPad.Top+t.PanelPad.Bottom, edge)
	if c.mode == comboboxListMode {
		edge, listPad = t.PanelPad.Left, t.PanelPad
	}
	c.list.Padding(listPad)
	radius := 0.0
	if c.inDialog {
		radius = t.Radius
	}
	if !c.appliedItemsReady || c.appliedItemRadius != radius || c.appliedItemStay != c.keepOpen {
		for _, item := range c.items {
			item.radius = radius
			item.stay = c.keepOpen
		}
		c.appliedItemsReady = true
		c.appliedItemRadius = radius
		c.appliedItemStay = c.keepOpen
		c.itemStyleGen++
	}
	height := c.height
	if !c.stable {
		natural := c.list.Layout(ggui.Loose(ggui.Sz(cs.MaxW, ggui.Unbounded)), env)
		height = min(c.height, natural.H-listPad.Vertical())
	}
	// Whole pixels, so a list that fits is never a fraction too short and
	// shows a scrollbar.
	height = math.Ceil(height + listPad.Vertical())
	// The panel is built once, and again only when the hints come or go,
	// so the hint's shaping and the boxes' layout caches survive a relayout.
	if c.panel == nil || (c.hint != nil) != c.hints {
		c.buildPanel()
	}
	c.resultsBox.Height(height)
	if c.mode == commandMode {
		c.searchWrap.Padding(ggui.Insets(edge, edge, 0, edge))
		// The pill is a field's height with a fainter fill and border than one.
		pill := fade(t.InputBorder, .3)
		// The icon leads, 8 from the pill's edge, as shadcn's inline-start
		// addon does.
		pad := ggui.Insets(t.FieldPad.Top, t.FieldPad.Right, t.FieldPad.Bottom, t.Space)
		if env.Direction() == ggui.DirRTL {
			pad.Left, pad.Right = pad.Right, pad.Left
		}
		c.searchBox.Padding(pad).Fill(pill).Outline(t.BorderWidth, pill).Radius(t.Radius)
	}
	if c.hintBox != nil {
		c.hintBox.Padding(ggui.Insets(t.Space, t.Space*1.5))
	}
	c.styled.Color(t.PopoverFg)
	if c.mode == comboboxListMode {
		c.panel.Fill(t.Popover).Outline(t.BorderWidth, fade(t.Fg, .1)).Radius(t.Radius)
	} else {
		c.panel.Fill(t.Popover).Outline(t.BorderWidth, t.Border).Radius(t.RadiusLg)
	}
	if c.borderless {
		c.panel.Outline(0, nil)
	}
	if _, ok := widget.PopupOf(env); ok {
		panelShadow(c.panel, t)
	} else {
		c.panel.Shadow()
	}
	return c.panel.Layout(cs, env)
}

// buildPanel assembles the panel for the current hints; Layout styles it
// from the theme.
func (c *CommandWidget) buildPanel() {
	c.resultsBox = widget.Box(c.scroll)
	parts := []ggui.Widget{c.resultsBox}
	if c.mode == commandMode {
		c.searchRow = &commandSearchRow{c: c}
		c.searchBox = widget.Box(c.searchRow)
		c.searchWrap = widget.Box(&commandSearch{c: c})
		parts = []ggui.Widget{c.searchWrap, c.resultsBox}
	}
	c.hint, c.hintBox = nil, nil
	if c.hints {
		c.hint = Caption(c.hintText())
		c.hintBox = widget.Box(c.hint)
		parts = append(parts, Divider(), c.hintBox)
	}
	c.body = widget.Column(parts...).Gap(0).Align(widget.AlignStretch)
	c.styled = widget.Styled(c.body)
	c.panel = widget.Box(c.styled)
}

// commandSearch is the search pill: the whole of it, padding included,
// focuses and clicks into the editor, as a TextField's box does.
type commandSearch struct {
	widgetseal.Impl
	c *CommandWidget
}

func (w *commandSearch) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	f := w.c.field
	f.inter.Sync()
	return w.c.searchBox.Layout(cs, env.With(ggui.InputDisabledKey, f.inter.IsInert()))
}

func (w *commandSearch) Paint(dst *ggui.Canvas, r ggui.Rect) {
	f := w.c.field
	if f.input.IsDisabled() {
		dst.Describe(r, f.input)
	} else {
		f.inter.Hit(dst, r, f.input, ggui.CursorShapeText)
	}
	dst.Paint(w.c.searchBox, r)
}

// Paint implements ggui.Widget.
func (c *CommandWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if !c.lastRect.Empty() && r != c.lastRect {
		// After resize/reposition a stationary pointer may land on a row;
		// require actual pointer movement before hover steals keyboard highlight.
		c.motion = controlkit.PointerMotion{}
		c.requireDrift = true
	}
	c.lastRect = r
	dst.Paint(c.panel, r)
}

func (it *menuItemWidget) InternalGroupKey(widgetseal.Token) any { return it.commandIndex }

// commandRow is one matched entry, with the group heading above it when the
// group changes. Keeping the three together stops them drifting out of step.
type commandRow struct {
	gap         float64 // the space above it: between two groups, or beside a separator
	heading     ggui.Widget
	headingSize ggui.Size
	size        ggui.Size
}

type commandResultsCacheKey struct {
	matchGen, disabledGen, itemStyleGen uint64
	maxW                                float64
	popup                               *widget.PopupWidget
	inert                               bool
	theme                               *theme.Theme
	envText                             ggui.TextStyle
	scale, textScale                    float64
	fontGen                             uint64
	dir                                 ggui.TextDirection
	lang                                string
}

func (k commandResultsCacheKey) same(o commandResultsCacheKey) bool {
	return k.matchGen == o.matchGen && k.disabledGen == o.disabledGen && k.itemStyleGen == o.itemStyleGen &&
		k.maxW == o.maxW && k.popup == o.popup && k.inert == o.inert && k.theme == o.theme &&
		k.envText.Equal(o.envText) && k.scale == o.scale && k.textScale == o.textScale &&
		k.fontGen == o.fontGen && k.dir == o.dir && k.lang == o.lang
}

type commandResults struct {
	widgetseal.Impl
	owner     *CommandWidget
	rows      []commandRow
	tops      []float64                    // top Y of each row (before its gap) relative to results origin
	headings  map[string]*widget.BoxWidget // each group's heading, kept across layouts
	empty     *widget.TextWidget
	emptySize ggui.Size
	laidValid bool
	laidKey   commandResultsCacheKey
	laidSize  ggui.Size
}

// heading is the kept heading of group: small, medium and muted, in a
// row's own padding.
func (r *commandResults) heading(group string, t *theme.Theme) *widget.BoxWidget {
	h := r.headings[group]
	if h == nil {
		if r.headings == nil {
			r.headings = map[string]*widget.BoxWidget{}
		}
		h = widget.Box(Caption(group).Weight(ggui.WeightMedium))
		r.headings[group] = h
	}
	return h.Padding(ggui.Insets(t.Space*.75, t.Space))
}

func (r *commandResults) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	c := r.owner
	t := themeOf(env)
	actions := 0
	for _, i := range c.matched {
		if !c.entries[i].line {
			actions++
		}
	}
	if actions == 0 {
		r.rows = r.rows[:0]
		r.tops = r.tops[:0]
		r.laidValid = false
		return r.layoutEmpty(cs, env, t)
	}
	var cacheKey commandResultsCacheKey
	canCache := !c.hasCustomLeading
	if canCache {
		envText := env.Text()
		envText.Color = nil
		popup, _ := widget.PopupOf(env)
		cacheKey = commandResultsCacheKey{
			matchGen:     c.matchGen,
			disabledGen:  c.disabledGen,
			itemStyleGen: c.itemStyleGen,
			maxW:         cs.MaxW,
			popup:        popup,
			inert:        env.Inert(),
			theme:        t,
			envText:      envText,
			scale:        ggui.CurrentScale(),
			textScale:    env.TextScale(),
			fontGen:      ggui.InternalFontGeneration(widgetseal.Token{}),
			dir:          env.Direction(),
			lang:         env.Language(),
		}
		if r.laidValid && cacheKey.same(r.laidKey) {
			return cs.Constrain(r.laidSize)
		}
	}
	r.rows = r.rows[:0]
	r.tops = r.tops[:0]
	// Each group has a panel's padding above and below its rows, so two
	// groups are that twice apart, with a separator, if any, between.
	var w, h float64
	previous, afterLine := "", false
	for j, i := range c.matched {
		r.tops = append(r.tops, h)
		if c.entries[i].line {
			row := commandRow{gap: pick(j > 0 && !afterLine, t.PanelPad.Bottom, 0), size: ggui.Sz(0, t.BorderWidth)}
			r.rows = append(r.rows, row)
			h += row.gap + row.size.H
			afterLine = true
			continue
		}
		var heading ggui.Widget
		var hs ggui.Size
		group := c.entries[i].group
		gap := 0.0
		switch {
		case afterLine:
			gap = t.PanelPad.Top
		case j > 0 && group != previous:
			gap = t.PanelPad.Vertical()
		}
		if group != "" && (j == 0 || group != previous || afterLine) {
			heading = r.heading(group, t)
			hs = ggui.MeasureWidget(heading, ggui.Loose(ggui.Sz(cs.MaxW, ggui.Unbounded)), env)
		}
		previous, afterLine = group, false
		c.items[i].commandRow = j
		sz := c.items[i].Layout(ggui.Loose(ggui.Sz(cs.MaxW, ggui.Unbounded)), env)
		r.rows = append(r.rows, commandRow{gap: gap, heading: heading, headingSize: hs, size: sz})
		w = max(w, hs.W, sz.W)
		h += gap + hs.H + sz.H
	}
	natural := ggui.Sz(bounded(cs.MaxW, w), h)
	if canCache {
		r.laidKey = cacheKey
		r.laidSize = natural
		r.laidValid = true
	} else {
		r.laidValid = false
	}
	return cs.Constrain(natural)
}

// layoutEmpty lays out what shows when nothing matched: a line of body
// text 24 below the search, and as far above the panel's own padding, with
// no group around it; a combobox's is muted and 8 from either side.
func (r *commandResults) layoutEmpty(cs ggui.Constraints, env ggui.Env, t *theme.Theme) ggui.Size {
	c := r.owner
	if r.empty == nil {
		r.empty = widget.Text("")
	}
	r.empty.Content(c.emptyLabel())
	room := t.Space * 6
	if c.mode == comboboxListMode {
		r.empty.Color(t.MutedFg)
		room = t.Space * 2
	}
	r.emptySize = r.empty.Layout(cs.Loosen(), env)
	height := r.emptySize.H + room - t.PanelPad.Vertical()
	if c.stable {
		height = max(height, c.height)
	}
	return cs.Constrain(ggui.Sz(bounded(cs.MaxW, r.emptySize.W), height))
}

func (r *commandResults) Paint(dst *ggui.Canvas, rect ggui.Rect) {
	c := r.owner
	if len(r.rows) == 0 {
		c.revealPending = false
		s := r.emptySize
		dst.Paint(r.empty, ggui.Rct(ggui.Pt(rect.Origin.X+(rect.Size.W-s.W)/2, rect.Origin.Y+(rect.Size.H-s.H)/2), s))
		return
	}
	if c.revealPending {
		c.revealPending = false
		if j := slices.Index(c.matched, c.highlight); j >= 0 && j < len(r.rows) {
			row := r.rows[j]
			y := rect.Origin.Y + r.tops[j] + row.gap + row.headingSize.H
			at := ggui.Rct(ggui.Pt(rect.Origin.X, y), ggui.Sz(rect.Size.W, row.size.H))
			c.rects[c.highlight] = at
			dst.RequestReveal(at)
		}
	}
	visible := dst.Visible(rect)
	n := len(r.rows)
	first := 0
	visBot := math.Inf(1)
	if visible.Empty() {
		if dst != nil && dst.Image != nil {
			first = n
		}
	} else {
		visTop := visible.Origin.Y - rect.Origin.Y
		visBot = visTop + visible.Size.H
		if visTop > 0 {
			first = sort.Search(n, func(j int) bool {
				row := r.rows[j]
				return r.tops[j]+row.gap+row.headingSize.H+row.size.H > visTop
			})
		}
	}
	tok := widgetseal.Token{}
	if item, ok := dst.InternalPressedGroup(tok).(*menuItemWidget); ok {
		j := item.commandRow
		if j < n && c.items[c.matched[j]] == item && (j < first || r.tops[j] >= visBot) {
			dst.InternalPreservePressedGroup(tok, item)
		}
	}
	t := themeOrDefault(c.theme)
	for j := first; j < n; j++ {
		if r.tops[j] >= visBot {
			break
		}
		i := c.matched[j]
		row := r.rows[j]
		y := rect.Origin.Y + r.tops[j] + row.gap
		if c.entries[i].line {
			// Across the list's own padding, to the panel's edges.
			bleed := t.PanelPad.Left + t.PanelPad.Right
			dst.Leaf(ggui.Rct(ggui.Pt(rect.Origin.X, y), ggui.Sz(rect.Size.W, row.size.H)), ggui.SemanticsNode{Role: ggui.RoleSeparator})
			dst.FillRect(ggui.Rct(ggui.Pt(rect.Origin.X-bleed, y), ggui.Sz(rect.Size.W+2*bleed, row.size.H)), t.Border)
			continue
		}
		if row.heading != nil {
			dst.Paint(row.heading, ggui.Rct(ggui.Pt(rect.Origin.X, y), ggui.Sz(rect.Size.W, row.headingSize.H)))
			y += row.headingSize.H
		}
		at := ggui.Rct(ggui.Pt(rect.Origin.X, y), ggui.Sz(rect.Size.W, row.size.H))
		c.rects[i] = at
		c.items[i].active = i == c.highlight
		dst.Group(c.items[i], func() { dst.Paint(c.items[i], at) })
	}
}

// commandSearchRow is what the search pill holds: the search icon, drawn
// rather than typed so it needs no font to cover it, and after it the
// editor, which takes the rest of the pill. The icon leads in the reading
// direction, as the addon of shadcn's CommandInput does.
type commandSearchRow struct {
	widgetseal.Impl
	c     *CommandWidget
	icon  ggui.Rect // where the icon was last painted
	input ggui.Size
	rtl   bool
}

func (w *commandSearchRow) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	t := themeOf(env)
	w.rtl = env.Direction() == ggui.DirRTL
	lead := t.IconSize + t.Space*.75
	inner := cs
	inner.MinW, inner.MaxW = max(0, cs.MinW-lead), max(0, cs.MaxW-lead)
	if inner.MaxW < ggui.Unbounded {
		inner.MinW = inner.MaxW
	}
	w.input = w.c.field.input.Layout(inner, env)
	return cs.Constrain(ggui.Sz(w.input.W+lead, max(w.input.H, t.IconSize)))
}

func (w *commandSearchRow) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(w.c.theme)
	lead := t.IconSize + t.Space*.75
	w.icon = ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+(r.Size.H-t.IconSize)/2), ggui.Sz(t.IconSize, t.IconSize))
	at := ggui.Rct(ggui.Pt(r.Origin.X+lead, r.Origin.Y+(r.Size.H-w.input.H)/2), ggui.Sz(max(0, r.Size.W-lead), w.input.H))
	if w.rtl {
		w.icon.Origin.X = r.Origin.X + r.Size.W - t.IconSize
		at.Origin.X = r.Origin.X
	}
	PaintIcon(dst, w.c.env, icons.Search, w.icon, fade(t.PopoverFg, .5), 0)
	dst.Paint(w.c.field.input, at)
}

// BindName follows the accessible name on the same targets as Name.
func (c *CommandWidget) BindName(r ggui.Readable[string]) *CommandWidget {
	c.field.BindName(r)
	return c
}
