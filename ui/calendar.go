package ui

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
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

// CalendarWidget selects civil dates in single, range or multiple mode.
// Navigation does not change the selection. The arrow keys browse by day
// and week, Home and End to the ends of the week, PageUp and PageDown by
// month and, with Shift, by year; Shift with Left or Right also browses by
// month and with Up or Down by year. They pass over dates that cannot be
// chosen.
type CalendarWidget struct {
	widgetseal.Impl
	props                                          property.Owner
	inter                                          ggui.Interactive
	value                                          ggui.Binding[time.Time]
	rangeValue                                     ggui.Binding[DateRange]
	multipleValue                                  ggui.Binding[[]time.Time]
	onRangeChange                                  func(DateRange)
	onMultipleChange                               func([]time.Time)
	required, excludeDisabled, resetOnSelect       bool
	minSelected, maxSelected, minNights, maxNights int
	active, last                                   time.Time
	first                                          time.Time // the first month shown; the browsed date stays within the months from it
	location                                       *time.Location
	weekStart                                      time.Weekday
	weekdays                                       [7]string              // as WeekdayLabels set them; empty follows the Strings
	monthNames                                     [12]string             // as MonthNames set them; empty follows the Strings
	monthLabel                                     func(time.Time) string // as MonthLabel set it; nil follows the Strings
	words                                          *Strings               // the Strings of the last layout
	shortMonths                                    [12]string             // the month names the caption dropdown lists, as of the last layout
	disabledDate                                   func(time.Time) bool
	onChange                                       func(time.Time)
	onPick                                         func()
	min, max                                       time.Time
	lowest, highest                                time.Time         // min and max normalized, refreshed each layout
	today                                          time.Time         // refreshed each layout
	selection                                      calendarSelection // the binding normalized, refreshed each layout
	count                                          int               // months shown at once
	dropdown                                       bool              // month and year selects in place of the caption
	yearFrom, yearTo                               int               // the years the dropdown offers; zero follows the bounds
	years                                          []int
	panes                                          []*calendarPane
	previous, next                                 *ButtonWidget
	previousIcon, nextIcon                         *icons.Widget
	theme                                          *theme.Theme
	env                                            ggui.Env
	dropdownEnvIn                                  ggui.Env
	dropdownEnvOut                                 ggui.Env
	dropdownEnvSet                                 bool
	hover                                          color.Color // the fill under the pointer, resolved each layout
	motion                                         time.Duration
	metrics                                        calendarMetrics
}

// calendarMetrics is the geometry one layout settles for Paint.
type calendarMetrics struct {
	pad, cell, rowGap, monthGap float64 // root padding, the square day fill, and the gaps between weeks and months
	column                      float64 // the width of a weekday column, the cell's unless the calendar is stretched
	caption, weekday            float64 // the heights of the caption and weekday rows
	captionGap                  float64 // between the caption and the weekday row
	monthW, monthH              float64
	perRow                      int
	nav                         ggui.Size
}

// calendarPane is one month: its caption, weekday labels and six weeks.
type calendarPane struct {
	title               *widget.TextWidget
	titleSize           ggui.Size
	weekdayText         [7]*widget.TextWidget
	weekdaySize         [7]ggui.Size
	days                [42]*calendarDay
	month               *SelectWidget[time.Month]
	year                *SelectWidget[int]
	monthSize, yearSize ggui.Size
	yearFrom, yearTo    int // the years the year select was last given
}

var calendarMonths = []time.Month{time.January, time.February, time.March, time.April, time.May, time.June,
	time.July, time.August, time.September, time.October, time.November, time.December}

// Calendar binds a date; zero means no selection. Dates are interpreted in
// Location (time.Local by default), and user selections are local midnight.
func Calendar(value ggui.Binding[time.Time]) *CalendarWidget {
	property.Require(value, "Calendar")
	c := newCalendar()
	c.value = value
	return c
}

func newCalendar() *CalendarWidget {
	// The weekday and month names, the month's caption and the buttons'
	// names come from the Strings at layout, unless a setter gave them.
	c := &CalendarWidget{location: time.Local, weekStart: time.Sunday, count: 1}
	c.inter.Role = ggui.RoleGroup
	c.inter.AutoKey()
	c.previousIcon, c.nextIcon = Icon(icons.ChevronLeft), Icon(icons.ChevronRight)
	c.previous = ButtonWith(c.previousIcon, func(ggui.UI) { c.moveMonth(-1) }).Ghost().Size(ButtonIconSmall)
	c.next = ButtonWith(c.nextIcon, func(ggui.UI) { c.moveMonth(1) }).Ghost().Size(ButtonIconSmall)
	c.setPanes(1)
	return c
}

// setPanes keeps n month panes, reusing the ones already there.
func (c *CalendarWidget) setPanes(n int) {
	for len(c.panes) < n {
		p := &calendarPane{title: widget.Text("").NoWrap()}
		for i := range p.days {
			p.days[i] = &calendarDay{owner: c, column: i % 7, text: widget.Text("").NoWrap()}
			p.days[i].Role = ggui.RoleOption
		}
		for i := range p.weekdayText {
			p.weekdayText[i] = widget.Text("").NoWrap()
		}
		c.panes = append(c.panes, p)
	}
	c.panes = c.panes[:n]
}

// Name sets the calendar's accessible name.
func (c *CalendarWidget) Name(s string) *CalendarWidget { c.inter.SetName(s); return c }

// SetName implements Named.
func (c *CalendarWidget) SetName(s string) { c.inter.SetName(s) }

// HasName implements Named.
func (c *CalendarWidget) HasName() bool { return c.inter.HasName() }

// HitID implements ggui.Identified.
func (c *CalendarWidget) HitID() any { return c.inter.HitID() }

// Location sets the timezone used to interpret dates. Nil means time.Local.
func (c *CalendarWidget) Location(l *time.Location) *CalendarWidget {
	defer property.Watch(&c.props, &c.active)()
	if l == nil {
		l = time.Local
	}
	// A Location is compared by identity: a deep comparison reads the
	// insides of time.Local, which another goroutine may be loading.
	if l != c.location {
		c.location = l
		c.props.Changed()
	}
	c.active, c.first = time.Time{}, time.Time{}
	return c
}

// WeekStartsOn configures the first weekday column.
func (c *CalendarWidget) WeekStartsOn(d time.Weekday) *CalendarWidget {
	defer property.Watch(&c.props, &c.weekStart)()
	if d < time.Sunday || d > time.Saturday {
		panic("ui: invalid weekday")
	}
	c.weekStart = d
	return c
}

// WeekdayLabels sets localized labels in Sunday-to-Saturday order, in
// place of the Strings' Weekdays.
func (c *CalendarWidget) WeekdayLabels(labels [7]string) *CalendarWidget {
	defer property.Watch(&c.props, &c.weekdays)()
	c.weekdays = labels
	return c
}

// MonthLabel formats the month heading, in place of the Strings' Months
// and MonthTitleFormat; nil keeps the current formatter.
func (c *CalendarWidget) MonthLabel(fn func(time.Time) string) *CalendarWidget {
	if fn != nil {
		c.monthLabel = fn
		c.props.Changed()
	}
	return c
}

// Months shows n consecutive months side by side, wrapping onto further
// rows where the width does not hold them all. The previous and next
// buttons still move one month at a time. One month is the default.
func (c *CalendarWidget) Months(n int) *CalendarWidget {
	if n < 1 {
		panic("ui: a calendar shows at least one month")
	}
	defer property.Watch(&c.props, &c.count)()
	c.count = n
	c.setPanes(n)
	return c
}

// CaptionDropdown replaces the month heading with a month Select and a year
// Select, as shadcn's captionLayout="dropdown" does. The years offered
// follow DropdownYears, then Bounds; without either they run from a hundred
// years back to ten ahead. The year shown is always among them.
func (c *CalendarWidget) CaptionDropdown(v bool) *CalendarWidget {
	defer property.Watch(&c.props, &c.dropdown)()
	c.dropdown = v
	return c
}

// DropdownYears sets the inclusive years the caption dropdown offers. Zero
// for either end follows Bounds, then the default span around today.
func (c *CalendarWidget) DropdownYears(from, to int) *CalendarWidget {
	if from != 0 && to != 0 && to < from {
		panic("ui: invalid calendar dropdown years")
	}
	defer property.Watch(&c.props, &c.yearTo)()
	defer property.Watch(&c.props, &c.yearFrom)()
	c.yearFrom, c.yearTo = from, to
	return c
}

// MonthNames sets the localized short month names the caption dropdown
// lists, January first, in place of the Strings' MonthsShort.
func (c *CalendarWidget) MonthNames(names [12]string) *CalendarWidget {
	if names != c.monthNames {
		c.monthNames = names
		for _, p := range c.panes {
			p.month, p.year = nil, nil // built again with the new names at the next layout
		}
		c.props.Changed()
	}
	return c
}

// Bounds sets inclusive selectable dates; a zero endpoint is unbounded.
// The previous and next buttons stop at the months that hold them.
func (c *CalendarWidget) Bounds(minimum, maximum time.Time) *CalendarWidget {
	defer property.Watch(&c.props, &c.max)()
	defer property.Watch(&c.props, &c.min)()
	c.min, c.max = minimum, maximum
	return c
}

// DisabledDate prevents selection of dates for which fn returns true.
func (c *CalendarWidget) DisabledDate(fn func(time.Time) bool) *CalendarWidget {
	c.disabledDate = fn
	c.props.Changed()
	return c
}

// Disabled disables navigation and date selection.
func (c *CalendarWidget) Disabled(v bool) *CalendarWidget { c.inter.SetInert(v); return c }

// OnChange runs only after a user selects a different civil date.
func (c *CalendarWidget) OnChange(fn func(time.Time)) *CalendarWidget { c.onChange = fn; return c }

// civilTimeIn returns local midnight for the civil date (y, m, d) in loc,
// normalizing out-of-range days first. On a midnight DST spring-forward day
// where 00:00 does not exist (e.g. America/Havana), Go shifts 00:00 backward
// onto the previous civil day; advance to the first valid hour on (y, m, d).
func civilTimeIn(loc *time.Location, y int, m time.Month, d int) time.Time {
	norm := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	y, m, d = norm.Year(), norm.Month(), norm.Day()
	t := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if t.Year() == y && t.Month() == m && t.Day() == d {
		return t
	}
	for h := 1; h <= 12; h++ {
		cand := time.Date(y, m, d, h, 0, 0, 0, loc)
		if cand.Year() == y && cand.Month() == m && cand.Day() == d {
			return cand
		}
	}
	return time.Date(y, m, d, 12, 0, 0, 0, loc)
}

func (c *CalendarWidget) addDays(t time.Time, n int) time.Time {
	return civilTimeIn(c.location, t.Year(), t.Month(), t.Day()+n)
}

func (c *CalendarWidget) date(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	t = t.In(c.location)
	return civilTimeIn(c.location, t.Year(), t.Month(), t.Day())
}
func (c *CalendarWidget) enabled(t time.Time) bool {
	return !c.inter.IsInert() && (c.lowest.IsZero() || !t.Before(c.lowest)) && (c.highest.IsZero() || !t.After(c.highest)) && (c.disabledDate == nil || !c.disabledDate(t))
}

// month is the first of the browsed month.
func (c *CalendarWidget) month() time.Time {
	return civilTimeIn(c.location, c.active.Year(), c.active.Month(), 1)
}

func (c *CalendarWidget) show(t time.Time) {
	c.active = t
	ggui.Invalidate(c.env)
}
func (c *CalendarWidget) syncDate() {
	v := c.selectionAnchor()
	if c.active.IsZero() || !v.Equal(c.last) {
		if v.IsZero() {
			c.show(c.date(ggui.FrameTime()))
		} else {
			c.show(v)
		}
		c.last = v
	}
}

// syncView moves the months shown just far enough to hold the browsed date.
func (c *CalendarWidget) syncView() {
	m := c.month()
	switch {
	case c.first.IsZero() || m.Before(c.first):
		c.first = m
	case m.After(c.addMonths(c.first, c.count-1)):
		c.first = c.addMonths(m, 1-c.count)
	}
}

// moveMonth browses n months on, keeping the day of the month where the
// month is long enough, and slides the months shown along with it.
func (c *CalendarWidget) moveMonth(n int) {
	if c.inter.IsInert() || n == 0 {
		return
	}
	c.syncDate()
	c.syncView()
	c.first = c.addMonths(c.first, n)
	m := c.addMonths(c.month(), n)
	last := time.Date(m.Year(), m.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	c.show(civilTimeIn(c.location, m.Year(), m.Month(), min(c.active.Day(), last)))
}

// canBrowse reports whether a month of the bounds lies before the months
// shown, for a negative direction, or after them.
func (c *CalendarWidget) canBrowse(direction int) bool {
	if direction < 0 {
		return c.lowest.IsZero() || c.lowest.Before(c.first)
	}
	return c.highest.IsZero() || !c.highest.Before(c.addMonths(c.first, c.count))
}

// step browses to the date move gives for the browsed one and, while that
// day cannot be chosen, on to the one move gives for it: the keyboard
// passes over disabled days as react-day-picker's focus does, and stays
// where it is when a year of steps reaches none. A step past the months of
// the Bounds stops at the first day of the first month, or the last of the
// last, as react-day-picker holds a move to its startMonth and endMonth.
// The months shown slide by as many months as the date moved when slide is
// set, as PageUp and PageDown have them do.
func (c *CalendarWidget) step(slide bool, move func(time.Time) time.Time) {
	d := c.active
	for range 366 {
		next := move(d)
		if next.Before(d) && !c.lowest.IsZero() {
			if start := civilTimeIn(c.location, c.lowest.Year(), c.lowest.Month(), 1); next.Before(start) {
				next = start
			}
		} else if next.After(d) && !c.highest.IsZero() {
			if end := civilTimeIn(c.location, c.highest.Year(), c.highest.Month()+1, 0); next.After(end) {
				next = end
			}
		}
		if next.Equal(d) {
			return
		}
		if d = next; !c.enabled(d) {
			continue
		}
		if slide {
			c.syncView()
			c.first = c.addMonths(c.first, (d.Year()-c.active.Year())*12+int(d.Month()-c.active.Month()))
		}
		c.show(d)
		return
	}
}

// addMonths is the same day n months from d, or the last day of a month
// too short to have it.
func (c *CalendarWidget) addMonths(d time.Time, n int) time.Time {
	m := civilTimeIn(c.location, d.Year(), d.Month()+time.Month(n), 1)
	last := time.Date(m.Year(), m.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return civilTimeIn(c.location, m.Year(), m.Month(), min(d.Day(), last))
}

// browse shows year and month in the pane at index, as its dropdowns ask.
func (c *CalendarWidget) browse(index, year int, month time.Month) {
	shown := c.addMonths(c.first, index)
	c.moveMonth((year-shown.Year())*12 + int(month-shown.Month()))
}

func (c *CalendarWidget) choose(t time.Time) {
	if !c.enabled(t) {
		return
	}
	c.show(t)
	if c.rangeValue != nil {
		c.chooseRange(t)
	} else if c.multipleValue != nil {
		c.chooseMultiple(t)
	} else if !c.date(reactive.Peek(c.value)).Equal(t) {
		reactive.Set(c.value, t)
		if c.onChange != nil {
			c.onChange(t)
		}
	}
	c.last = reactive.Untrack(c.selectionAnchor)
	if c.onPick != nil {
		c.onPick()
	}
}

// layoutDropdown measures the month and year selects of the pane at index,
// building them the first time.
func (c *CalendarWidget) layoutDropdown(p *calendarPane, index int, cs ggui.Constraints, env ggui.Env) {
	if p.month == nil {
		shown := func() time.Time { return c.addMonths(c.first, index) }
		monthName := func(m time.Month) string { return c.shortMonths[(int(m)+11)%12] }
		p.month = Select[time.Month](reactive.Bind(func() time.Month { return shown().Month() }, func(m time.Month) { c.browse(index, shown().Year(), m) })).Format(monthName).Options(calendarMonths).Small().
			TriggerContent(&calendarCaptionFace{owner: c, label: func() string { return monthName(shown().Month()) }})
		p.year = Select[int](reactive.Bind(func() int { return shown().Year() }, func(y int) { c.browse(index, y, shown().Month()) })).Small().
			TriggerContent(&calendarCaptionFace{owner: c, label: func() string { return strconv.Itoa(shown().Year()) }})
		p.yearFrom, p.yearTo = 0, 0
	}
	// shadcn's caption dropdown is a bordered label six units high, shorter
	// than a field, so that the caption stays a cell high.
	if !c.dropdownEnvSet || env != c.dropdownEnvIn {
		t := *themeOf(env)
		t.FieldPad = ggui.Insets(t.Space*.625, t.Space*.625)
		c.dropdownEnvIn = env
		c.dropdownEnvOut = t.Apply(env)
		c.dropdownEnvSet = true
	}
	env = c.dropdownEnvOut
	if from, to := c.years[0], c.years[len(c.years)-1]; p.yearFrom != from || p.yearTo != to {
		p.yearFrom, p.yearTo = from, to
		p.year.Options(c.years)
	}
	p.month.Name(c.words.MonthSelect).Disabled(c.inter.IsInert())
	p.year.Name(c.words.YearSelect).Disabled(c.inter.IsInert())
	p.monthSize = p.month.Layout(cs, env)
	p.yearSize = p.year.Layout(cs, env)
}

// calendarCaptionFace is what a caption dropdown shows: its value in the
// caption's medium weight, then a small muted chevron, as shadcn's
// caption label (h-6 pr-1 pl-1.5, gap-1, a size-3.5 chevron).
type calendarCaptionFace struct {
	widgetseal.Impl
	owner *CalendarWidget
	label func() string
	text  *widget.TextWidget
	size  ggui.Size
	env   ggui.Env
}

func (f *calendarCaptionFace) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	t := themeOf(env)
	if f.text == nil {
		f.text = widget.Text("").NoWrap()
	}
	f.env = env
	f.size = f.text.Content(f.label()).Weight(pick(t.Label.Weight != 0, t.Label.Weight, ggui.WeightMedium)).Layout(cs.Loosen(), env)
	return cs.Constrain(ggui.Sz(t.Space/4+f.size.W+t.Space/2+calendarCaptionChevron, max(f.size.H, calendarCaptionChevron)))
}

func (f *calendarCaptionFace) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOf(f.env)
	rtl := f.env.Direction() == ggui.DirRTL
	textRect := mirrorHorizontal(ggui.Rct(ggui.Pt(r.Origin.X+t.Space/4, r.Origin.Y+(r.Size.H-f.size.H)/2), f.size), r, rtl)
	dst.Paint(f.text, textRect)
	chevRect := mirrorHorizontal(ggui.Rct(ggui.Pt(r.Origin.X+r.Size.W-calendarCaptionChevron, r.Origin.Y+(r.Size.H-calendarCaptionChevron)/2), ggui.Sz(calendarCaptionChevron, calendarCaptionChevron)), r, rtl)
	controlkit.PaintIconAt(dst, f.env, controlkit.IconMark{Role: icons.ChevronDown, Center: chevRect.Center(), Size: calendarCaptionChevron, Color: pick(f.owner.inter.IsInert(), t.Disabled(t.MutedFg), t.MutedFg)})
}

// calendarCaptionChevron is the side of a caption dropdown's chevron.
const calendarCaptionChevron = 14

// syncYears lists the years the dropdown offers, widened to the years shown.
func (c *CalendarWidget) syncYears() {
	from, to := c.yearFrom, c.yearTo
	if from == 0 {
		from = pick(c.lowest.IsZero(), c.today.Year()-100, c.lowest.Year())
	}
	if to == 0 {
		to = pick(c.highest.IsZero(), c.today.Year()+10, c.highest.Year())
	}
	from = min(from, c.first.Year())
	to = max(to, from, c.addMonths(c.first, c.count-1).Year())
	if n := to - from + 1; len(c.years) != n || c.years[0] != from {
		c.years = make([]int, n)
		for i := range c.years {
			c.years[i] = from + i
		}
	}
}

// Layout implements ggui.Widget.
func (c *CalendarWidget) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	defer c.props.Layout().EndLayout()
	c.inter.Sync()
	c.env = env
	c.localize(env)
	angle := pick(env.Direction() == ggui.DirRTL, math.Pi, 0.0)
	c.previousIcon.Rotate(angle)
	c.nextIcon.Rotate(angle)
	t := themeOf(env)
	c.theme = t
	c.syncDate()
	c.syncView()
	c.lowest, c.highest = c.date(c.min), c.date(c.max)
	// FrameTime, not Now: marking today must not keep the app painting.
	c.today = c.date(ggui.FrameTime())
	c.resolveSelection()
	// As react-day-picker's start and end months do, the bounds end the
	// browsing: a button that would show only months outside them is off.
	c.previous.Disabled(c.inter.IsInert() || !c.canBrowse(-1))
	c.next.Disabled(c.inter.IsInert() || !c.canBrowse(1))

	m := &c.metrics
	m.pad, m.cell, m.rowGap, m.monthGap, m.captionGap = t.Space, 3.5*t.Space, t.Space, 2*t.Space, 2*t.Space
	captionW := c.layoutCaptions(ggui.Loose(ggui.Sz(cs.MaxW, cs.MaxH)), env)
	w := c.fitMonths(cs, captionW)

	cell := ggui.Loose(ggui.Sz(m.column, m.cell))
	disabled := fade(t.MutedFg, .5)
	c.hover = pick[color.Color](controlkit.IsDark(t.Bg), fade(t.Muted, .5), t.Muted)
	c.motion = env.Motion(t.MotionFast)
	m.weekday = 0
	end := c.addMonths(c.first, c.count)
	weekdays := c.weekdays
	if weekdays == ([7]string{}) {
		weekdays = c.words.Weekdays
	}
	for i, p := range c.panes {
		for j, label := range p.weekdayText {
			p.weekdaySize[j] = label.Content(weekdays[(j+int(c.weekStart))%7]).Color(t.MutedFg).Size(12.8).Layout(cell, env)
			m.weekday = max(m.weekday, p.weekdaySize[j].H)
		}
		c.layoutDays(p, c.addMonths(c.first, i), end, cell, disabled)
	}
	m.monthH = m.caption + m.captionGap + m.weekday + 6*(m.rowGap+m.cell)
	rows := float64((c.count + m.perRow - 1) / m.perRow)
	return cs.Constrain(ggui.Sz(w, 2*m.pad+rows*m.monthH+(rows-1)*m.monthGap))
}

// layoutCaptions lays out the two buttons and each pane's caption, its
// title or its month and year selects, and is the widest caption.
func (c *CalendarWidget) layoutCaptions(loose ggui.Constraints, env ggui.Env) float64 {
	t, m := themeOrDefault(c.theme), &c.metrics
	m.nav = c.previous.Layout(loose, env)
	c.next.Layout(loose, env)
	if c.dropdown {
		c.syncYears()
	}
	captionW := 0.0
	m.caption = max(m.cell, m.nav.H)
	captionStyle := t.Text.Merge(t.Label)
	for i, p := range c.panes {
		size := ggui.Size{}
		if c.dropdown {
			c.layoutDropdown(p, i, loose, env)
			size = ggui.Sz(p.monthSize.W+calendarDropdownGap(t)+p.yearSize.W, max(p.monthSize.H, p.yearSize.H))
		} else {
			p.titleSize = p.title.Content(c.caption(c.addMonths(c.first, i))).Layout(loose, env.WithText(captionStyle))
			size = p.titleSize
		}
		captionW, m.caption = max(captionW, size.W), max(m.caption, size.H)
	}
	return captionW
}

// fitMonths sets how many months share a row and how wide each month and
// its columns are, and is the calendar's width. A month is seven cells
// wide, or as wide as its caption between the two buttons; as many months
// share a row as the width holds.
func (c *CalendarWidget) fitMonths(cs ggui.Constraints, captionW float64) float64 {
	t, m := themeOrDefault(c.theme), &c.metrics
	monthW := max(7*m.cell, captionW+2*(m.nav.W+t.Space/2))
	m.perRow = c.count
	if avail := cs.MaxW - 2*m.pad; !math.IsInf(avail, 1) {
		m.perRow = clamp(int((avail+m.monthGap)/(monthW+m.monthGap)), 1, c.count)
	}
	gaps := float64(m.perRow-1) * m.monthGap
	w := cs.Constrain(ggui.Sz(2*m.pad+float64(m.perRow)*monthW+gaps, 0)).W
	m.monthW = max(0, (w-2*m.pad-gaps)/float64(m.perRow))
	m.column = m.monthW / 7
	m.cell = min(m.cell, m.column)
	return w
}

// layoutDays dates the days of the pane p showing month, of the months
// shown before end, marks each by the selection, today and the bounds,
// and lays out its number in cell.
func (c *CalendarWidget) layoutDays(p *calendarPane, month, end time.Time, cell ggui.Constraints, disabled color.Color) {
	start := c.addDays(month, -(int(month.Weekday())-int(c.weekStart)+7)%7)
	for j, d := range p.days {
		if date := c.addDays(start, j); !date.Equal(d.date) {
			d.date = date
			d.SetName(date.Format("2006-01-02"))
		}
		d.outside = d.date.Month() != month.Month()
		// With several months a day outside its month may be another
		// pane's own day; only that one is described.
		d.repeat = d.outside && c.count > 1 && !d.date.Before(c.first) && d.date.Before(end)
		d.mark = c.selection.mark(d.date)
		d.today = d.date.Equal(c.today)
		d.SetInert(!c.enabled(d.date))
		d.size = d.text.Content(strconv.Itoa(d.date.Day())).Color(c.dayColor(d, disabled)).Layout(cell, c.env)
	}
}

// dayColor is the color of a day's number: on the primary fill where the
// day is chosen or ends a range, disabled where it cannot be chosen, and
// muted outside its month unless the range runs through it or it is today.
func (c *CalendarWidget) dayColor(d *calendarDay, disabled color.Color) color.Color {
	t := themeOrDefault(c.theme)
	switch {
	case d.mark == calendarSingle || d.mark == calendarStart || d.mark == calendarEnd:
		return t.PrimaryFg
	case d.IsInert():
		return disabled
	case d.mark == calendarMiddle || d.today:
		return t.Fg
	case d.outside:
		return t.MutedFg
	}
	return t.Fg
}

// localize takes the words of the Strings under env: the buttons' names,
// and the month names the caption dropdown lists, where MonthNames did not
// give them, building its selects again when those change.
func (c *CalendarWidget) localize(env ggui.Env) {
	c.words = stringsOf(env)
	c.previous.Name(c.words.PreviousMonth)
	c.next.Name(c.words.NextMonth)
	short := c.monthNames
	if short == ([12]string{}) {
		short = c.words.MonthsShort
	}
	if short != c.shortMonths {
		c.shortMonths = short
		for _, p := range c.panes {
			p.month, p.year = nil, nil // built again with the new names
		}
	}
}

// caption is the heading of the month holding t: MonthLabel's, or the
// month's name and year as the Strings word them.
func (c *CalendarWidget) caption(t time.Time) string {
	if c.monthLabel != nil {
		return c.monthLabel(t)
	}
	return fmt.Sprintf(c.words.MonthTitleFormat, c.words.Months[t.Month()-1], t.Year())
}

// calendarDropdownGap separates the month select from the year select.
func calendarDropdownGap(t *theme.Theme) float64 { return t.Space * .75 }

// paneRect is where the pane at index sits in r, before mirroring.
func (m *calendarMetrics) paneRect(index int, r ggui.Rect) ggui.Rect {
	x := r.Origin.X + m.pad + float64(index%m.perRow)*(m.monthW+m.monthGap)
	y := r.Origin.Y + m.pad + float64(index/m.perRow)*(m.monthH+m.monthGap)
	return ggui.Rct(ggui.Pt(x, y), ggui.Sz(m.monthW, m.monthH))
}

// gridTop is the top of a pane's first week, including half the row gap
// that belongs to each day's hit target.
func (m *calendarMetrics) gridTop(pane ggui.Rect) float64 {
	return pane.Origin.Y + m.caption + m.captionGap + m.weekday + m.rowGap/2
}

// dayRect is the hit target of the day at index in pane: a whole column
// wide and a row with its gap tall.
func (m *calendarMetrics) dayRect(pane ggui.Rect, index int) ggui.Rect {
	return ggui.Rct(ggui.Pt(pane.Origin.X+float64(index%7)*m.column, m.gridTop(pane)+float64(index/7)*(m.cell+m.rowGap)), ggui.Sz(m.column, m.cell+m.rowGap))
}

// fill is the square a day paints, centred in its hit target.
func (m *calendarMetrics) fill(day ggui.Rect) ggui.Rect {
	return ggui.Rct(ggui.Pt(day.Origin.X+(day.Size.W-m.cell)/2, day.Origin.Y+(day.Size.H-m.cell)/2), ggui.Sz(m.cell, m.cell))
}

// Paint implements ggui.Widget.
func (c *CalendarWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleGroup, Name: c.name(), Disabled: c.inter.IsInert()}, func(dst *ggui.Canvas) {
		m, t := &c.metrics, themeOrDefault(c.theme)
		rtl := c.env.Direction() == ggui.DirRTL
		head, tail := m.paneRect(0, r), m.paneRect(m.perRow-1, r)
		navY := head.Origin.Y + (m.caption-m.nav.H)/2
		dst.Paint(c.previous, mirrorHorizontal(ggui.Rct(ggui.Pt(head.Origin.X, navY), m.nav), r, rtl))
		dst.Paint(c.next, mirrorHorizontal(ggui.Rct(ggui.Pt(tail.Origin.X+tail.Size.W-m.nav.W, navY), m.nav), r, rtl))
		if !c.inter.IsInert() {
			top := m.gridTop(head)
			dst.HitKey(ggui.Rct(ggui.Pt(r.Origin.X+m.pad, top), ggui.Sz(r.Size.W-2*m.pad, r.Origin.Y+r.Size.H-m.pad-top)), c)
		}
		cells := dst.Clip(r)
		var focus ggui.Rect
		for i, p := range c.panes {
			pane := m.paneRect(i, r)
			if c.dropdown && p.month != nil {
				x := pane.Origin.X + (pane.Size.W-p.monthSize.W-calendarDropdownGap(t)-p.yearSize.W)/2
				dst.Paint(p.month, mirrorHorizontal(ggui.Rct(ggui.Pt(x, pane.Origin.Y+(m.caption-p.monthSize.H)/2), p.monthSize), r, rtl))
				x += p.monthSize.W + calendarDropdownGap(t)
				dst.Paint(p.year, mirrorHorizontal(ggui.Rct(ggui.Pt(x, pane.Origin.Y+(m.caption-p.yearSize.H)/2), p.yearSize), r, rtl))
			} else {
				at := ggui.Pt(pane.Origin.X+(pane.Size.W-p.titleSize.W)/2, pane.Origin.Y+(m.caption-p.titleSize.H)/2)
				dst.Paint(p.title, mirrorHorizontal(ggui.Rct(at, p.titleSize), r, rtl))
			}
			y := pane.Origin.Y + m.caption + m.captionGap
			for j, label := range p.weekdayText {
				s := p.weekdaySize[j]
				dst.Paint(label, mirrorHorizontal(ggui.Rct(ggui.Pt(pane.Origin.X+float64(j)*m.column+(m.column-s.W)/2, y+(m.weekday-s.H)/2), s), r, rtl))
			}
			for j, d := range p.days {
				day := mirrorHorizontal(m.dayRect(pane, j), r, rtl)
				cells.Paint(d, day)
				if !d.repeat && d.date.Equal(c.active) {
					focus = m.fill(day)
				}
			}
		}
		// Last, so the halo lies over the neighbouring days' fills.
		if focus.Size.W > 0 {
			FocusRing(dst, &c.inter, Ring{Theme: t, Rect: focus, Radius: t.RadiusSm, Color: t.Ring, Motion: c.env.Motion(t.MotionFast)})
		}
	})
}

// ConsumesKey implements ggui.KeyConsumer.
func (c *CalendarWidget) ConsumesKey(e ggui.KeyEvent) bool {
	if c.inter.IsInert() || e.Kind != ggui.KeyPress {
		return false
	}
	switch e.Key {
	case ggui.KeyArrowLeft, ggui.KeyArrowRight, ggui.KeyArrowUp, ggui.KeyArrowDown, ggui.KeyHome, ggui.KeyEnd, ggui.KeyPageUp, ggui.KeyPageDown:
		return true
	}
	return ggui.Activates(e)
}

// HandleKey navigates as react-day-picker does: by day and week with the
// arrows, to the ends of the week with Home and End, and by month with
// PageUp and PageDown or Shift and Left or Right; Shift makes PageUp,
// PageDown, Up and Down move by year. The days that cannot be chosen are
// passed over.
func (c *CalendarWidget) HandleKey(e ggui.KeyEvent) {
	c.inter.Keyboard(e, nil)
	if c.inter.IsInert() || e.Kind != ggui.KeyPress {
		return
	}
	c.syncDate()
	e = controlkit.DirectionalKey(e, c.env.Direction() == ggui.DirRTL)
	if n, ok := calendarMonthStep(e); ok {
		c.inter.FocusVisible = true
		c.step(true, func(d time.Time) time.Time { return c.addMonths(d, n) })
		return
	}
	if _, ok := c.dayStep(e.Key, c.active); !ok {
		if ggui.Activates(e) {
			c.choose(c.active)
		}
		return
	}
	// A grid focused by a click shows no ring until the keys browse it.
	c.inter.FocusVisible = true
	c.step(false, func(d time.Time) time.Time {
		n, _ := c.dayStep(e.Key, d)
		return c.addDays(d, n)
	})
}

// calendarMonthStep is how many months e browses by: Shift and Left or
// Right one, Shift and Up or Down a year, PageUp or PageDown one, and a
// year with Shift.
func calendarMonthStep(e ggui.KeyEvent) (int, bool) {
	switch {
	case e.Mods.Shift && e.Key == ggui.KeyArrowLeft:
		return -1, true
	case e.Mods.Shift && e.Key == ggui.KeyArrowRight:
		return 1, true
	case e.Mods.Shift && e.Key == ggui.KeyArrowUp:
		return -12, true
	case e.Mods.Shift && e.Key == ggui.KeyArrowDown:
		return 12, true
	case e.Key == ggui.KeyPageUp || e.Key == ggui.KeyPageDown:
		return pick(e.Key == ggui.KeyPageUp, -1, 1) * pick(e.Mods.Shift, 12, 1), true
	}
	return 0, false
}

// dayStep is how many days key moves the day d by: one or a week with the
// arrows, and to the start or the end of its week with Home and End;
// false for any other key.
func (c *CalendarWidget) dayStep(key ggui.KeyboardKey, d time.Time) (int, bool) {
	switch key {
	case ggui.KeyArrowLeft:
		return -1, true
	case ggui.KeyArrowRight:
		return 1, true
	case ggui.KeyArrowUp:
		return -7, true
	case ggui.KeyArrowDown:
		return 7, true
	case ggui.KeyHome, ggui.KeyEnd:
		weekday := (int(d.Weekday()) - int(c.weekStart) + 7) % 7
		return pick(key == ggui.KeyHome, -weekday, 6-weekday), true
	}
	return 0, false
}

// Adopt preserves the browsed month across rebuilds; binding changes still win.
func (c *CalendarWidget) Adopt(prev any) {
	p, ok := prev.(*CalendarWidget)
	if !ok {
		c.inter.Adopt(prev)
		return
	}
	c.inter.Adopt(&p.inter)
	if p.location == c.location {
		prevFirst, prevActive := c.first, c.active
		c.active, c.last, c.first = p.active, p.last, p.first
		c.syncDate()
		if !c.first.Equal(prevFirst) || !c.active.Equal(prevActive) {
			ggui.Invalidate(c.env)
		}
	}
}

type calendarDay struct {
	widgetseal.Impl
	ggui.Interactive
	owner   *CalendarWidget
	date    time.Time
	text    *widget.TextWidget
	size    ggui.Size
	column  int          // 0 on the side the week starts
	mark    calendarMark // its part in the selection
	today   bool
	outside bool // belongs to the month before or after its pane's
	repeat  bool // outside, and shown by another pane as its own
}

func (d *calendarDay) Layout(cs ggui.Constraints, _ ggui.Env) ggui.Size { return cs.Constrain(d.size) }
func (d *calendarDay) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleOption, Name: d.SemanticName(), Selected: d.mark != calendarUnmarked, Disabled: d.IsInert(), Actions: ggui.ActionPress | ggui.ActionSelect}
}
func (d *calendarDay) Act(a ggui.SemanticsAction) bool {
	if !d.owner.enabled(d.date) || (a.Kind != ggui.ActionPress && a.Kind != ggui.ActionSelect) {
		return false
	}
	d.owner.choose(d.date)
	return true
}
func (d *calendarDay) HandlePointer(e ggui.PointerEvent) bool {
	if e.Kind != ggui.PointerCancel && !d.owner.enabled(d.date) {
		return false
	}
	return d.Pointer(e, func() { d.owner.choose(d.date) })
}

// calendarDayHoverSlot keeps a day's hover easing across frames.
var calendarDayHoverSlot = ggui.NewSlot[*ggui.Motion]("calendar day hover")

// Paint fills the day's square inside r, its hit target. A range paints as
// one band: the days between its ends fill the whole column, rounded only
// where a week begins or ends, and each end lays the band's half behind its
// own primary square. A day is a ghost Button to shadcn: the fill under the
// pointer eases in, and a pressed day sits a pixel lower.
func (d *calendarDay) Paint(dst *ggui.Canvas, r ggui.Rect) {
	c := d.owner
	if !d.repeat {
		dst.Describe(r, d)
	}
	if !d.IsInert() {
		dst.HitPointer(r, d)
		dst.HitCursor(r, ggui.CursorShapePointer)
	}
	hover := controlkit.Ease(dst, themeOrDefault(c.theme), d.Anchor(r), calendarDayHoverSlot, pick(d.Hovered && !d.IsInert(), 1.0, 0.0), c.motion)
	if d.Pressed && d.Hovered && !d.IsInert() {
		r.Origin.Y++
	}
	fill := c.metrics.fill(r)
	d.paintMark(dst, r, fill, hover)
	dst.Paint(d.text, ggui.Rct(ggui.Pt(fill.Origin.X+(fill.Size.W-d.size.W)/2, fill.Origin.Y+(fill.Size.H-d.size.H)/2), d.size))
}

// paintMark fills the day's square fill, and the halves of its column r
// that a range runs through, by the day's part in the selection; a day
// outside it is filled while it is today or eased in under the pointer.
func (d *calendarDay) paintMark(dst *ggui.Canvas, r, fill ggui.Rect, hover float64) {
	c := d.owner
	t := themeOrDefault(c.theme)
	center := fill.Origin.X + fill.Size.W/2
	// The halves of the column on the side of earlier and of later dates.
	before := ggui.Rct(ggui.Pt(r.Origin.X, fill.Origin.Y), ggui.Sz(center-r.Origin.X, fill.Size.H))
	after := ggui.Rct(ggui.Pt(center, fill.Origin.Y), ggui.Sz(r.Origin.X+r.Size.W-center, fill.Size.H))
	if c.env.Direction() == ggui.DirRTL {
		before, after = after, before
	}
	weekStart, weekEnd := d.column == 0, d.column == 6
	switch {
	case d.mark == calendarMiddle:
		if weekStart || weekEnd {
			dst.FillRoundRect(fill, t.RadiusSm, t.Muted)
		}
		if !weekStart {
			dst.FillRect(before, t.Muted)
		}
		if !weekEnd {
			dst.FillRect(after, t.Muted)
		}
	case d.mark == calendarStart:
		if !weekEnd {
			dst.FillRect(after, t.Muted)
		}
		dst.FillRoundRect(fill, t.RadiusSm, t.Primary)
	case d.mark == calendarEnd:
		if !weekStart {
			dst.FillRect(before, t.Muted)
		}
		dst.FillRoundRect(fill, t.RadiusSm, t.Primary)
	case d.mark == calendarSingle:
		dst.FillRoundRect(fill, t.RadiusSm, t.Primary)
	case d.today:
		dst.FillRoundRect(fill, t.RadiusSm, t.Muted)
	case hover > 0:
		dst.FillRoundRect(fill, t.RadiusSm, fade(c.hover, hover))
	}
}

// BindDisabled follows r for Disabled without rebuilding the control.
func (c *CalendarWidget) BindDisabled(r ggui.Readable[bool]) *CalendarWidget {
	c.inter.BindInert(r)
	return c
}

func (c *CalendarWidget) name() string {
	return pick(c.inter.SemanticName() != "", c.inter.SemanticName(), c.words.orDefault().CalendarName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (c *CalendarWidget) Semantics() (ggui.Role, string) { return c.inter.Role, c.name() }
