package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/property"
	uitheme "github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// DatePickerWidget opens a Calendar in a focus-trapped popup. Build one with
// DatePicker for a single date or DateRangePicker for a range.
type DatePickerWidget struct {
	props          property.Owner
	value          ggui.Binding[time.Time]
	rangeValue     ggui.Binding[DateRange]
	formatRange    func(DateRange) string
	calendar       *CalendarWidget
	button         *ButtonWidget
	popup          *widget.PopupWidget
	panel          *widget.BoxWidget
	format         func(time.Time) string // as Format set it; nil follows the Strings' DateLayout
	placeholder    string                 // as Placeholder set it
	placeholderSet bool                   // Placeholder was called; otherwise the Strings give it
	words          *Strings               // the Strings of the last layout
	key            any
	token          *byte
}

type calendarViewState struct {
	owner               *byte
	location            *time.Location
	active, last, first time.Time
}

func sameLocation(a, b *time.Location) bool {
	return a == b || (a != nil && b != nil && a.String() == b.String())
}

var datePickerCalendarSlot = ggui.NewSlot[calendarViewState]("datepicker calendar")

// DatePicker selects a single date and closes once one is picked. Zero
// displays the Strings' ChooseDate, "Choose date".
func DatePicker(value ggui.Binding[time.Time]) *DatePickerWidget {
	d := newDatePicker(Calendar(value))
	d.value = value
	d.calendar.onPick = d.popup.Hide
	return d
}

// DateRangePicker selects an inclusive range of dates from a CalendarRange
// showing two months. Its popup stays open while the range is picked;
// Escape or a click outside closes it. An empty range displays the
// Strings' ChooseDates, "Choose dates". Configure the range's limits on
// Calendar.
func DateRangePicker(value ggui.Binding[DateRange]) *DatePickerWidget {
	d := newDatePicker(CalendarRange(value).Months(2))
	d.rangeValue = value
	d.formatRange = func(r DateRange) string {
		if r.End.IsZero() || r.End.Equal(r.Start) {
			return d.formatDate(r.Start)
		}
		return d.formatDate(r.Start) + " – " + d.formatDate(r.End)
	}
	return d
}

// newDatePicker makes the picker around calendar. Its placeholder, the
// trigger's name while it has none, and how a date shows come from the
// Strings at layout, unless Placeholder, Name and Format gave them.
func newDatePicker(calendar *CalendarWidget) *DatePickerWidget {
	d := &DatePickerWidget{calendar: calendar, token: new(byte)}
	d.button = Button("", func() { d.popup.Toggle() }).Outline()
	d.button.value = func() string { return ggui.Untrack(d.text) }
	// The panel is as wide as its calendar, as shadcn's w-auto popover is,
	// and lines up with the trigger's start.
	d.panel = widget.Box(calendar)
	d.popup = widget.Popup(d.button, d.panel).Owner(d.button).MatchAnchorWidth(false)
	d.button.Expands(d.popup.IsOpen).Opens(d)
	if id := autoKey(); id != nil {
		d.Key(id)
	}
	return d
}

// text is the selection as the trigger shows it, or "" for none. It reads
// the binding in the caller's tracking scope.
func (d *DatePickerWidget) text() string {
	if d.rangeValue != nil {
		if r := d.calendar.normalizedRange(d.rangeValue.Get()); !r.Start.IsZero() {
			return d.formatRange(r)
		}
		return ""
	}
	if v := d.value.Get(); !v.IsZero() {
		return d.formatDate(d.calendar.date(v))
	}
	return ""
}

// formatDate is t as the trigger shows it: through Format, or in the
// Strings' DateLayout.
func (d *DatePickerWidget) formatDate(t time.Time) string {
	if d.format != nil {
		return d.format(t)
	}
	return t.Format(d.words.orDefault().DateLayout)
}

// emptyText is what the trigger says with nothing chosen, and what it is
// called while it has no name of its own.
func (d *DatePickerWidget) emptyText() string {
	return pick(d.rangeValue != nil, d.words.orDefault().ChooseDates, d.words.orDefault().ChooseDate)
}

// datePickerKey keeps the trigger, calendar and popup keys distinct while all
// three derive from the one key the caller gave.
type datePickerKey struct {
	part string
	id   any
}

// Calendar exposes date bounds, localization, week start and change callbacks.
// DatePicker owns its disabled state; configure Disabled/BindDisabled on the picker.
func (d *DatePickerWidget) Calendar() *CalendarWidget { return d.calendar }

// Popup exposes the popup's open state.
func (d *DatePickerWidget) Popup() *widget.PopupWidget { return d.popup }

// Key preserves trigger focus, popup state and the browsed month across rebuilds.
func (d *DatePickerWidget) Key(key any) *DatePickerWidget {
	d.key = key
	d.button.Key(datePickerKey{"trigger", key})
	d.calendar.Key(datePickerKey{"calendar", key})
	d.popup.Key(datePickerKey{"popup", key})
	return d
}

// Name names the trigger for accessibility and Probe.
func (d *DatePickerWidget) Name(s string) *DatePickerWidget {
	d.button.Name(s)
	d.calendar.Name(s)
	return d
}

// Placeholder sets the text shown for a zero date.
func (d *DatePickerWidget) Placeholder(s string) *DatePickerWidget {
	defer property.Watch(&d.props, &d.placeholder)()
	d.placeholder, d.placeholderSet = s, true
	return d
}

// Format customizes the selected date's display.
func (d *DatePickerWidget) Format(fn func(time.Time) string) *DatePickerWidget {
	if fn != nil {
		d.format = fn
	}
	return d
}

// FormatRange customizes how a DateRangePicker displays its range; nil keeps
// the current formatter. The range it is given is normalized: Start is set,
// and End is zero while the range is unfinished. Without it each end is
// shown through Format.
func (d *DatePickerWidget) FormatRange(fn func(DateRange) string) *DatePickerWidget {
	if fn != nil {
		d.formatRange = fn
		d.props.Changed()
	}
	return d
}

// OnChange reports user selections of a different date.
func (d *DatePickerWidget) OnChange(fn func(time.Time)) *DatePickerWidget {
	d.calendar.OnChange(fn)
	return d
}

// OnRangeChange reports the range edits a DateRangePicker's user asks for.
func (d *DatePickerWidget) OnRangeChange(fn func(DateRange)) *DatePickerWidget {
	d.calendar.OnRangeChange(fn)
	return d
}

// Disabled closes and disables the picker.
func (d *DatePickerWidget) Disabled(v bool) *DatePickerWidget {
	d.button.Disabled(v)
	d.calendar.Disabled(v)
	if v {
		d.popup.Hide()
	}
	return d
}

// Act implements ggui.Actor for the trigger's expand/collapse actions.
func (d *DatePickerWidget) Act(a ggui.Action) bool {
	if d.button.IsInert() {
		return false
	}
	switch a.Kind {
	case ggui.ActionExpand:
		d.popup.Show()
	case ggui.ActionCollapse:
		d.popup.Hide()
	default:
		return false
	}
	return true
}

// Layout implements ggui.Widget.
func (d *DatePickerWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer d.props.Layout().EndLayout()
	d.words = stringsOf(env)
	d.button.defaultName = d.emptyText()
	d.button.Sync()
	if d.button.IsInert() {
		d.popup.Hide()
	}
	d.calendar.Disabled(d.button.IsInert())
	t := uitheme.Of(env)
	// panelBox's surface without its padding: the calendar brings its own,
	// as shadcn's date picker sets p-0 on the popover around it.
	panelShadow(d.panel, t).Fill(t.Popover).Border(t.BorderWidth, fade(t.Fg, .1)).Radius(t.Radius).Padding(ggui.EdgeInsets{})
	text := d.text()
	placeholder := pick(d.placeholderSet, d.placeholder, d.emptyText())
	d.button.label.Content(pick(text == "", placeholder, text))
	return d.popup.Layout(c, env)
}

// Paint implements ggui.Widget.
func (d *DatePickerWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	at := ggui.Anchor{Rect: r, ID: d.key}
	if dst != nil {
		if prev, ok := dst.Retained(at, datePickerCalendarSlot); ok && prev.owner != d.token && sameLocation(prev.location, d.calendar.location) && !prev.first.IsZero() {
			d.calendar.active, d.calendar.last, d.calendar.first = prev.active, prev.last, prev.first
			d.calendar.syncDate()
		}
	}
	dst.Paint(d.popup, r)
	if dst != nil {
		dst.Retain(at, datePickerCalendarSlot, calendarViewState{
			owner:    d.token,
			location: d.calendar.location,
			active:   d.calendar.active,
			last:     d.calendar.last,
			first:    d.calendar.first,
		})
	}
}

// SetName names the trigger for Field.
func (d *DatePickerWidget) SetName(s string) { d.Name(s) }

// HasName reports whether the trigger has an explicit name.
func (d *DatePickerWidget) HasName() bool { return d.button.HasName() }

// Semantics reports the trigger's role and resolved name.
func (d *DatePickerWidget) Semantics() (ggui.Role, string) { return d.button.Semantics() }

// BindDisabled follows r and closes the popup while disabled.
func (d *DatePickerWidget) BindDisabled(r ggui.Readable[bool]) *DatePickerWidget {
	d.button.BindDisabled(r)
	return d
}

// BindName follows the accessible name on the same targets as Name.
func (d *DatePickerWidget) BindName(r ggui.Readable[string]) *DatePickerWidget {
	d.button.BindName(r)
	d.calendar.BindName(r)
	return d
}
