package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// DatePickerWidget opens a Calendar in a focus-trapped popup for picking a
// single date. Build one with DatePicker. For a date range, use
// DateRangePicker, which returns a distinct *DateRangePickerWidget type.
type DatePickerWidget struct {
	widgetseal.Impl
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

// DateRangePickerWidget opens a two-month CalendarRange in a focus-trapped
// popup for picking an inclusive date range. It is a distinct type from
// DatePickerWidget so single-date setters (OnChange) are absent on
// DateRangePickerWidget and range-only setters (FormatRange, OnRangeChange)
// are absent on DatePickerWidget. Build one with DateRangePicker.
type DateRangePickerWidget struct {
	widgetseal.Impl
	base *DatePickerWidget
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
// displays the Strings' ChooseDate, "Choose date". Panics if value is nil.
func DatePicker(value ggui.Binding[time.Time]) *DatePickerWidget {
	property.Require(value, "DatePicker")
	d := newDatePicker(Calendar(value))
	d.value = value
	d.calendar.onPick = d.popup.Hide
	return d
}

// DateRangePicker selects an inclusive range of dates from a CalendarRange
// showing two months. Its popup stays open while the range is picked;
// Escape or a click outside closes it. An empty range displays the
// Strings' ChooseDates, "Choose dates". Configure the range's limits on
// Calendar. Panics if value is nil.
func DateRangePicker(value ggui.Binding[DateRange]) *DateRangePickerWidget {
	property.Require(value, "DateRangePicker")
	d := newDatePicker(CalendarRange(value).Months(2))
	d.rangeValue = value
	d.formatRange = func(r DateRange) string {
		if r.End.IsZero() || r.End.Equal(r.Start) {
			return d.formatDate(r.Start)
		}
		return d.formatDate(r.Start) + " – " + d.formatDate(r.End)
	}
	return &DateRangePickerWidget{base: d}
}

// newDatePicker makes the picker around calendar. Its placeholder, the
// trigger's name while it has none, and how a date shows come from the
// Strings at layout, unless Placeholder, Name and Format gave them.
func newDatePicker(calendar *CalendarWidget) *DatePickerWidget {
	d := &DatePickerWidget{calendar: calendar, token: new(byte)}
	d.button = Button("", func(ggui.UI) { d.popup.Toggle() }).Outline()
	d.button.value = func() string { return reactive.Untrack(d.text) }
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
		if r := d.calendar.normalizedRange(reactive.Get(d.rangeValue)); !r.Start.IsZero() {
			return d.formatRange(r)
		}
		return ""
	}
	if v := reactive.Get(d.value); !v.IsZero() {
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

// OnChange reports user selections of a different date.
func (d *DatePickerWidget) OnChange(fn func(time.Time)) *DatePickerWidget {
	d.calendar.OnChange(fn)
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

// Invalid marks the date picker trigger as failing validation.
func (d *DatePickerWidget) Invalid(v bool) *DatePickerWidget {
	d.button.Invalid(v)
	d.props.Changed()
	return d
}

// BindInvalid follows r for Invalid without a rebuild.
func (d *DatePickerWidget) BindInvalid(r ggui.Readable[bool]) *DatePickerWidget {
	d.button.BindInvalid(r)
	d.props.Changed()
	return d
}

// Act implements ggui.Actor for the trigger's expand/collapse actions.
func (d *DatePickerWidget) Act(a ggui.SemanticsAction) bool {
	if d.button.inter.IsInert() {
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
	d.button.inter.Sync()
	if d.button.inter.IsInert() {
		d.popup.Hide()
	}
	d.calendar.Disabled(d.button.inter.IsInert())
	t := theme.Of(env)
	// panelBox's surface without its padding: the calendar brings its own,
	// as shadcn's date picker sets p-0 on the popover around it.
	panelShadow(d.panel, &t).Fill(t.Popover).Outline(t.BorderWidth, fade(t.Fg, .1)).Radius(t.Radius).Padding(ggui.EdgeInsets{})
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
			prevFirst, prevActive := d.calendar.first, d.calendar.active
			d.calendar.active, d.calendar.last, d.calendar.first = prev.active, prev.last, prev.first
			d.calendar.syncDate()
			if !d.calendar.first.Equal(prevFirst) || !d.calendar.active.Equal(prevActive) {
				ggui.Invalidate(d.calendar.env)
			}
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

// --- DateRangePickerWidget methods ---

// Calendar exposes date bounds, localization, week start and range callbacks.
func (d *DateRangePickerWidget) Calendar() *CalendarWidget { return d.base.calendar }

// Popup exposes the popup's open state.
func (d *DateRangePickerWidget) Popup() *widget.PopupWidget { return d.base.popup }

// Key preserves trigger focus, popup state and the browsed month across rebuilds.
func (d *DateRangePickerWidget) Key(key any) *DateRangePickerWidget { d.base.Key(key); return d }

// Name names the trigger for accessibility and Probe.
func (d *DateRangePickerWidget) Name(s string) *DateRangePickerWidget { d.base.Name(s); return d }

// BindName follows the accessible name on the same targets as Name.
func (d *DateRangePickerWidget) BindName(r ggui.Readable[string]) *DateRangePickerWidget {
	d.base.BindName(r)
	return d
}

// Placeholder sets the text shown for an empty date range.
func (d *DateRangePickerWidget) Placeholder(s string) *DateRangePickerWidget {
	d.base.Placeholder(s)
	return d
}

// Format customizes how each date end is formatted when FormatRange is not set.
func (d *DateRangePickerWidget) Format(fn func(time.Time) string) *DateRangePickerWidget {
	d.base.Format(fn)
	return d
}

// FormatRange customizes how the range is displayed; nil keeps the current formatter.
func (d *DateRangePickerWidget) FormatRange(fn func(DateRange) string) *DateRangePickerWidget {
	if fn != nil {
		d.base.formatRange = fn
		d.base.props.Changed()
	}
	return d
}

// OnRangeChange reports range edits made by the user.
func (d *DateRangePickerWidget) OnRangeChange(fn func(DateRange)) *DateRangePickerWidget {
	d.base.calendar.OnRangeChange(fn)
	return d
}

// Disabled closes and disables the range picker.
func (d *DateRangePickerWidget) Disabled(v bool) *DateRangePickerWidget {
	d.base.Disabled(v)
	return d
}

// BindDisabled follows r and closes the popup while disabled.
func (d *DateRangePickerWidget) BindDisabled(r ggui.Readable[bool]) *DateRangePickerWidget {
	d.base.BindDisabled(r)
	return d
}

// Invalid marks the date range picker trigger as failing validation.
func (d *DateRangePickerWidget) Invalid(v bool) *DateRangePickerWidget {
	d.base.Invalid(v)
	return d
}

// BindInvalid follows r for Invalid without a rebuild.
func (d *DateRangePickerWidget) BindInvalid(r ggui.Readable[bool]) *DateRangePickerWidget {
	d.base.BindInvalid(r)
	return d
}

// Act implements ggui.Actor for the trigger's expand/collapse actions.
func (d *DateRangePickerWidget) Act(a ggui.SemanticsAction) bool { return d.base.Act(a) }

// Layout implements ggui.Widget.
func (d *DateRangePickerWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return d.base.Layout(c, env)
}

// Paint implements ggui.Widget.
func (d *DateRangePickerWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if d.base != nil {
		dst.Paint(d.base, r)
	}
}

// SetName names the trigger for Field.
func (d *DateRangePickerWidget) SetName(s string) { d.base.SetName(s) }

// HasName reports whether the trigger has an explicit name.
func (d *DateRangePickerWidget) HasName() bool { return d.base.HasName() }

// Semantics reports the trigger's role and resolved name.
func (d *DateRangePickerWidget) Semantics() (ggui.Role, string) { return d.base.Semantics() }
