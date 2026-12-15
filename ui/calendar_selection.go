package ui

import (
	"slices"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/property"
)

// DateRange is an inclusive interval of civil dates. A zero Start means no
// selection; a nonzero Start with zero End is an unfinished range. CalendarRange
// interprets both dates in its Location and emits local midnights.
type DateRange struct{ Start, End time.Time }

// CalendarRange binds an inclusive range. A first click selects a single day
// (zero nights), or starts an unfinished range when RangeNights requires more.
// Further clicks extend or shorten it from its start. ResetOnSelect instead
// starts a new range after a completed one. Clicking a selected single-day
// range clears it unless Required is true.
func CalendarRange(value ggui.Binding[DateRange]) *CalendarWidget {
	property.Require(value, "CalendarRange")
	c := newCalendar()
	c.rangeValue = value
	return c
}

// CalendarMultiple toggles independent civil dates. User edits produce a
// sorted, duplicate-free slice of local midnights. Input and callback slices
// never alias each other. External selections remain authoritative.
func CalendarMultiple(value ggui.Binding[[]time.Time]) *CalendarWidget {
	property.Require(value, "CalendarMultiple")
	c := newCalendar()
	c.multipleValue = value
	return c
}

// OnRangeChange reports requested range edits from CalendarRange. A controlled
// binding may refuse them; the calendar always renders its getter's selection.
func (c *CalendarWidget) OnRangeChange(fn func(DateRange)) *CalendarWidget {
	c.onRangeChange = fn
	return c
}

// OnMultipleChange reports a copy of requested CalendarMultiple dates.
func (c *CalendarWidget) OnMultipleChange(fn func([]time.Time)) *CalendarWidget {
	c.onMultipleChange = fn
	return c
}

// Required prevents clearing a selected range or removing the last selected
// date in multiple mode. It does not invent a selection for an empty binding.
func (c *CalendarWidget) Required(v bool) *CalendarWidget {
	defer property.Watch(&c.props, &c.required)()
	c.required = v
	return c
}

// SelectionLimits limits the number of dates in multiple mode. Minimum
// prevents removing dates once reached; selections may start below minimum.
// A maximum of zero is unlimited.
func (c *CalendarWidget) SelectionLimits(minimum, maximum int) *CalendarWidget {
	if minimum < 0 || maximum < 0 || (maximum > 0 && maximum < minimum) {
		panic("ui: invalid calendar selection limits")
	}
	defer property.Watch(&c.props, &c.minSelected)()
	defer property.Watch(&c.props, &c.maxSelected)()
	c.minSelected, c.maxSelected = minimum, maximum
	return c
}

// RangeNights constrains the difference between range endpoints in civil days,
// independent of daylight saving time. Zero maximum is unlimited. A candidate
// outside these limits starts a new unfinished range at the clicked day.
func (c *CalendarWidget) RangeNights(minimum, maximum int) *CalendarWidget {
	if minimum < 0 || maximum < 0 || (maximum > 0 && maximum < minimum) {
		panic("ui: invalid calendar range nights")
	}
	defer property.Watch(&c.props, &c.minNights)()
	defer property.Watch(&c.props, &c.maxNights)()
	c.minNights, c.maxNights = minimum, maximum
	return c
}

// ExcludeDisabled restarts an unfinished range at the clicked day when a
// proposed interval contains a disabled date. Disabled endpoints are always
// unselectable; by default disabled interior dates may belong to a range.
func (c *CalendarWidget) ExcludeDisabled(v bool) *CalendarWidget {
	defer property.Watch(&c.props, &c.excludeDisabled)()
	c.excludeDisabled = v
	return c
}

// ResetOnSelect starts a new range on the next click after a completed range.
func (c *CalendarWidget) ResetOnSelect(v bool) *CalendarWidget {
	defer property.Watch(&c.props, &c.resetOnSelect)()
	c.resetOnSelect = v
	return c
}

func (c *CalendarWidget) normalizedRange(v DateRange) DateRange {
	v.Start, v.End = c.date(v.Start), c.date(v.End)
	if v.Start.IsZero() {
		return DateRange{}
	}
	if !v.End.IsZero() && v.End.Before(v.Start) {
		v.Start, v.End = v.End, v.Start
	}
	return v
}
func (c *CalendarWidget) normalizedDates(v []time.Time) []time.Time {
	dates := make([]time.Time, 0, len(v))
	for _, t := range v {
		if !t.IsZero() {
			dates = append(dates, c.date(t))
		}
	}
	slices.SortFunc(dates, func(a, b time.Time) int { return a.Compare(b) })
	return slices.CompactFunc(dates, func(a, b time.Time) bool { return a.Equal(b) })
}

// selectionAnchor reads the binding in the caller's tracking scope. Layout
// uses it to follow external selection changes; interaction callers untrack it.
func (c *CalendarWidget) selectionAnchor() time.Time {
	if c.rangeValue != nil {
		return c.normalizedRange(reactive.Get(c.rangeValue)).Start
	}
	if c.multipleValue != nil {
		// The earliest date, without sorting a copy of them all to find it.
		var first time.Time
		for _, t := range reactive.Get(c.multipleValue) {
			if d := c.date(t); !t.IsZero() && (first.IsZero() || d.Before(first)) {
				first = d
			}
		}
		return first
	}
	return c.date(reactive.Get(c.value))
}

// calendarMark is a day's part in the selection.
type calendarMark uint8

const (
	calendarUnmarked calendarMark = iota
	calendarSingle                // a selected day on its own, or a range of one day
	calendarStart                 // the first day of a longer range
	calendarMiddle                // between the ends of a range
	calendarEnd                   // the last day of a longer range
)

// calendarSelection is the binding's selection as civil dates, normalized
// once a layout so that marking the days does not read and convert the
// binding again for each of them.
type calendarSelection struct {
	start, end time.Time   // single and range modes; equal for one day, zero for none
	dates      []time.Time // multiple mode, reused between layouts
}

// mark reports day's part in the selection.
func (s *calendarSelection) mark(day time.Time) calendarMark {
	for _, t := range s.dates {
		if t.Equal(day) {
			return calendarSingle
		}
	}
	switch {
	case s.start.IsZero() || day.Before(s.start) || day.After(s.end):
		return calendarUnmarked
	case s.start.Equal(s.end):
		return calendarSingle
	case day.Equal(s.start):
		return calendarStart
	case day.Equal(s.end):
		return calendarEnd
	}
	return calendarMiddle
}

// resolveSelection reads the binding into c.selection without tracking it;
// Layout follows the binding through syncDate.
func (c *CalendarWidget) resolveSelection() {
	s := &c.selection
	s.start, s.end, s.dates = time.Time{}, time.Time{}, s.dates[:0]
	switch {
	case c.rangeValue != nil:
		v := c.normalizedRange(reactive.Peek(c.rangeValue))
		s.start, s.end = v.Start, v.End
		if s.end.IsZero() {
			s.end = s.start
		}
	case c.multipleValue != nil:
		for _, t := range reactive.Peek(c.multipleValue) {
			if !t.IsZero() {
				s.dates = append(s.dates, c.date(t))
			}
		}
	default:
		s.start = c.date(reactive.Peek(c.value))
		s.end = s.start
	}
}

func (c *CalendarWidget) chooseMultiple(day time.Time) {
	dates := c.normalizedDates(reactive.Peek(c.multipleValue))
	i := slices.IndexFunc(dates, func(t time.Time) bool { return t.Equal(day) })
	if i >= 0 {
		minimum := c.minSelected
		if c.required {
			minimum = max(1, minimum)
		}
		if len(dates) <= minimum {
			return
		}
		dates = slices.Delete(dates, i, i+1)
	} else {
		if c.maxSelected > 0 && len(dates) >= c.maxSelected {
			return
		}
		dates = append(dates, day)
		slices.SortFunc(dates, func(a, b time.Time) int { return a.Compare(b) })
	}
	reactive.Set(c.multipleValue, slices.Clone(dates))
	if c.onMultipleChange != nil {
		c.onMultipleChange(slices.Clone(dates))
	}
}

func calendarNights(start, end time.Time) int {
	a := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	return int((b.Unix() - a.Unix()) / 86400)
}
func (c *CalendarWidget) chooseRange(day time.Time) {
	current := c.normalizedRange(reactive.Peek(c.rangeValue))
	next, ok := c.pickRange(current, day)
	if !ok {
		return
	}
	next = c.limitRange(next, day)
	if next.Start.Equal(current.Start) && next.End.Equal(current.End) {
		return
	}
	reactive.Set(c.rangeValue, next)
	if c.onRangeChange != nil {
		c.onRangeChange(next)
	}
}

// rangeFrom is a new range that starts at day: a single day where a range
// may be no nights long, else open until its end is chosen.
func (c *CalendarWidget) rangeFrom(day time.Time) DateRange {
	r := DateRange{Start: day}
	if c.minNights == 0 {
		r.End = day
	}
	return r
}

// pickRange is the range choosing day makes of current; false keeps a
// required single-day range that choosing its day again would clear.
func (c *CalendarWidget) pickRange(current DateRange, day time.Time) (DateRange, bool) {
	next := current
	switch {
	case current.Start.IsZero():
		next = c.rangeFrom(day)
	case current.Start.Equal(day) && current.End.Equal(day):
		if c.required {
			return current, false
		}
		next = DateRange{}
	case c.resetOnSelect && !current.End.IsZero():
		next = c.rangeFrom(day)
	case current.End.IsZero():
		next = c.closeRange(current, day)
	case day.Equal(current.Start) || day.Equal(current.End):
		next = c.rangeFrom(day)
	case day.Before(current.Start):
		next.Start = day
	default:
		next.End = day
	}
	return next, true
}

// closeRange ends the open range current at day: at its start a single
// day where a range may be no nights long, else nothing unless one is
// required; before its start the range from day to there.
func (c *CalendarWidget) closeRange(current DateRange, day time.Time) DateRange {
	next := current
	if day.Equal(current.Start) {
		if c.minNights == 0 {
			next.End = day
		} else if !c.required {
			next = DateRange{}
		}
	} else if day.Before(current.Start) {
		next = DateRange{Start: day, End: current.Start}
	} else {
		next.End = day
	}
	return next
}

// limitRange is next, or the range open from day where next spans fewer
// nights than the least or more than the most, or with excludeDisabled a
// day that cannot be chosen.
func (c *CalendarWidget) limitRange(next DateRange, day time.Time) DateRange {
	if next.Start.IsZero() || next.End.IsZero() {
		return next
	}
	nights := calendarNights(next.Start, next.End)
	if nights < c.minNights || (c.maxNights > 0 && nights > c.maxNights) {
		return DateRange{Start: day}
	}
	if !c.excludeDisabled {
		return next
	}
	for at := next.Start; !at.After(next.End); at = at.AddDate(0, 0, 1) {
		if !c.enabled(at) {
			return DateRange{Start: day}
		}
	}
	return next
}
