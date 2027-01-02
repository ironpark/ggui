package ui

import (
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
)

// MenuEntry is a sealed sum type describing one or more immutable entries in a
// Menu, ContextMenu, or Submenu. MenuEntry values do not implement ggui.Widget.
// Build entries with MenuItem, MenuSeparator, MenuLabel, Submenu, MenuCheck,
// MenuRadio, MenuRadioGroup, or MenuSlider.
type MenuEntry interface {
	menuEntry()
	toMenuWidgets() []ggui.Widget
}

// MenuItemEntry is an immutable value description of an action row in a menu.
type MenuItemEntry struct {
	description  string
	label        string
	action       ggui.Action
	shortcut     string
	iconSpec     icons.Spec
	leading      ggui.Widget
	inset        bool
	destructive  bool
	disabled     bool
	disabledBind ggui.Readable[bool]
	checkable    bool
	checked      bool
	checkedBind  ggui.Readable[bool]
	name         string
	nameSet      bool
	nameBind     ggui.Readable[string]
	key          any
}

func (MenuItemEntry) menuEntry() {}

// MenuItem creates an immutable action entry that runs action and closes the
// menu when activated.
func MenuItem(label string, action ggui.Action) MenuItemEntry {
	return MenuItemEntry{label: label, action: action}
}

// Shortcut returns a copy with a right-aligned key hint displayed beside the label.
func (e MenuItemEntry) Shortcut(s string) MenuItemEntry {
	e.shortcut = s
	return e
}

// Icon returns a copy with a leading icon specified by spec.
func (e MenuItemEntry) Icon(spec icons.Spec) MenuItemEntry {
	e.iconSpec = spec
	e.leading = nil
	return e
}

// Leading returns a copy with an arbitrary widget placed before the label.
func (e MenuItemEntry) Leading(w ggui.Widget) MenuItemEntry {
	e.leading = w
	e.iconSpec = icons.Spec{}
	return e
}

// Description returns a copy with a smaller, muted line under the label, such
// as what a setting is now.
func (e MenuItemEntry) Description(s string) MenuItemEntry {
	e.description = s
	return e
}

// Inset returns a copy indented to align with entries that have leading icons.
func (e MenuItemEntry) Inset() MenuItemEntry {
	e.inset = true
	return e
}

// Destructive returns a copy styled in the theme's destructive color.
func (e MenuItemEntry) Destructive() MenuItemEntry {
	e.destructive = true
	return e
}

// Disabled returns a copy with static disabled state v, detaching any BindDisabled.
func (e MenuItemEntry) Disabled(v bool) MenuItemEntry {
	e.disabled = v
	e.disabledBind = nil
	return e
}

// BindDisabled returns a copy whose disabled state follows r. Panics if r is nil.
func (e MenuItemEntry) BindDisabled(r ggui.Readable[bool]) MenuItemEntry {
	property.Require(r, "MenuItemEntry.BindDisabled")
	e.disabledBind = r
	return e
}

// Checked returns a copy marked checkable with static checked state v, detaching
// any BindChecked.
func (e MenuItemEntry) Checked(v bool) MenuItemEntry {
	e.checkable = true
	e.checked = v
	e.checkedBind = nil
	return e
}

// BindChecked returns a copy marked checkable whose checked state follows r.
// Panics if r is nil.
func (e MenuItemEntry) BindChecked(r ggui.Readable[bool]) MenuItemEntry {
	property.Require(r, "MenuItemEntry.BindChecked")
	e.checkable = true
	e.checkedBind = r
	return e
}

// Name returns a copy with an explicit accessible name.
func (e MenuItemEntry) Name(s string) MenuItemEntry {
	e.name = s
	e.nameSet = true
	e.nameBind = nil
	return e
}

// BindName returns a copy whose accessible name follows r. Panics if r is nil.
func (e MenuItemEntry) BindName(r ggui.Readable[string]) MenuItemEntry {
	property.Require(r, "MenuItemEntry.BindName")
	e.nameBind = r
	e.nameSet = false
	return e
}

// Key returns a copy with an explicit input identity.
func (e MenuItemEntry) Key(k any) MenuItemEntry {
	e.key = k
	return e
}

func (e MenuItemEntry) toMenuWidgets() []ggui.Widget {
	it := newMenuItem(e.label, e.action).Description(e.description)
	applyMenuRowOpts(it, e.shortcut, e.iconSpec, e.leading, e.inset, e.destructive, e.disabled, e.disabledBind, e.name, e.nameSet, e.nameBind, e.key)
	if e.checkable {
		if e.checkedBind != nil {
			it.BindChecked(e.checkedBind)
		} else {
			it.Checked(e.checked)
		}
	}
	return []ggui.Widget{it}
}

type menuSeparatorEntry struct{}

func (menuSeparatorEntry) menuEntry() {}

func (menuSeparatorEntry) toMenuWidgets() []ggui.Widget {
	return []ggui.Widget{newMenuDivider(chromeMenu)}
}

// MenuSeparator creates an immutable horizontal divider between menu entries.
func MenuSeparator() MenuEntry {
	return menuSeparatorEntry{}
}

// MenuLabelEntry is an immutable value description of a non-interactive section
// heading in a menu.
type MenuLabelEntry struct {
	label string
	inset bool
}

func (MenuLabelEntry) menuEntry() {}

// MenuLabel creates an immutable small, muted heading for the entries after it.
func MenuLabel(text string) MenuLabelEntry {
	return MenuLabelEntry{label: text}
}

// Inset returns a copy indented where an inset row's label starts.
func (e MenuLabelEntry) Inset() MenuLabelEntry {
	e.inset = true
	return e
}

func (e MenuLabelEntry) toMenuWidgets() []ggui.Widget {
	l := newMenuLabel(e.label, chromeMenu)
	if e.inset {
		l.Inset()
	}
	return []ggui.Widget{l}
}

// SubmenuEntry is an immutable value description of a submenu trigger holding
// child menu entries.
type SubmenuEntry struct {
	description  string
	label        string
	items        []MenuEntry
	iconSpec     icons.Spec
	leading      ggui.Widget
	inset        bool
	disabled     bool
	disabledBind ggui.Readable[bool]
	name         string
	nameSet      bool
	nameBind     ggui.Readable[string]
	key          any
}

func (SubmenuEntry) menuEntry() {}

// Submenu creates an immutable submenu entry holding child entries.
func Submenu(label string, entries ...MenuEntry) SubmenuEntry {
	return SubmenuEntry{
		label: label,
		items: slices.Clone(entries),
	}
}

// Icon returns a copy with a leading icon specified by spec.
func (e SubmenuEntry) Icon(spec icons.Spec) SubmenuEntry {
	e.iconSpec = spec
	e.leading = nil
	return e
}

// Leading returns a copy with an arbitrary widget placed before the label.
func (e SubmenuEntry) Leading(w ggui.Widget) SubmenuEntry {
	e.leading = w
	e.iconSpec = icons.Spec{}
	return e
}

// Description returns a copy with a smaller, muted line under the label, such
// as what a setting is now.
func (e SubmenuEntry) Description(s string) SubmenuEntry {
	e.description = s
	return e
}

// Inset returns a copy indented to align with entries that have leading icons.
func (e SubmenuEntry) Inset() SubmenuEntry {
	e.inset = true
	return e
}

// Disabled returns a copy with static disabled state v, detaching any BindDisabled.
func (e SubmenuEntry) Disabled(v bool) SubmenuEntry {
	e.disabled = v
	e.disabledBind = nil
	return e
}

// BindDisabled returns a copy whose disabled state follows r. Panics if r is nil.
func (e SubmenuEntry) BindDisabled(r ggui.Readable[bool]) SubmenuEntry {
	property.Require(r, "SubmenuEntry.BindDisabled")
	e.disabledBind = r
	return e
}

// Name returns a copy with an explicit accessible name.
func (e SubmenuEntry) Name(s string) SubmenuEntry {
	e.name = s
	e.nameSet = true
	e.nameBind = nil
	return e
}

// BindName returns a copy whose accessible name follows r. Panics if r is nil.
func (e SubmenuEntry) BindName(r ggui.Readable[string]) SubmenuEntry {
	property.Require(r, "SubmenuEntry.BindName")
	e.nameBind = r
	e.nameSet = false
	return e
}

// Key returns a copy with an explicit input identity.
func (e SubmenuEntry) Key(k any) SubmenuEntry {
	e.key = k
	return e
}

func (e SubmenuEntry) toMenuWidgets() []ggui.Widget {
	sub := newMenuSub(e.label, menuEntriesToWidgets(e.items)...).Description(e.description)
	applyMenuRowOpts(sub, "", e.iconSpec, e.leading, e.inset, false, e.disabled, e.disabledBind, e.name, e.nameSet, e.nameBind, e.key)
	return []ggui.Widget{sub}
}

// MenuCheckEntry is an immutable value description of a checkable menu row
// bound to a boolean binding. Choosing it toggles the binding and leaves the
// menu open.
type MenuCheckEntry struct {
	description  string
	label        string
	checked      ggui.Binding[bool]
	onChange     func(bool)
	shortcut     string
	iconSpec     icons.Spec
	leading      ggui.Widget
	inset        bool
	disabled     bool
	disabledBind ggui.Readable[bool]
	name         string
	nameSet      bool
	nameBind     ggui.Readable[string]
	key          any
}

func (MenuCheckEntry) menuEntry() {}

// MenuCheck creates an immutable entry that toggles checked and shows a check
// mark while it is true. Choosing it leaves the menu open. Panics if checked is nil.
func MenuCheck(label string, checked ggui.Binding[bool]) MenuCheckEntry {
	property.Require(checked, "MenuCheck")
	return MenuCheckEntry{label: label, checked: checked}
}

// OnChange returns a copy that calls fn with the new value after toggling.
func (e MenuCheckEntry) OnChange(fn func(bool)) MenuCheckEntry {
	e.onChange = fn
	return e
}

// Shortcut returns a copy with a right-aligned key hint displayed beside the label.
func (e MenuCheckEntry) Shortcut(s string) MenuCheckEntry {
	e.shortcut = s
	return e
}

// Icon returns a copy with a leading icon specified by spec.
func (e MenuCheckEntry) Icon(spec icons.Spec) MenuCheckEntry {
	e.iconSpec = spec
	e.leading = nil
	return e
}

// Leading returns a copy with an arbitrary widget placed before the label.
func (e MenuCheckEntry) Leading(w ggui.Widget) MenuCheckEntry {
	e.leading = w
	e.iconSpec = icons.Spec{}
	return e
}

// Description returns a copy with a smaller, muted line under the label, such
// as what a setting is now.
func (e MenuCheckEntry) Description(s string) MenuCheckEntry {
	e.description = s
	return e
}

// Inset returns a copy indented to align with entries that have leading icons.
func (e MenuCheckEntry) Inset() MenuCheckEntry {
	e.inset = true
	return e
}

// Disabled returns a copy with static disabled state v, detaching any BindDisabled.
func (e MenuCheckEntry) Disabled(v bool) MenuCheckEntry {
	e.disabled = v
	e.disabledBind = nil
	return e
}

// BindDisabled returns a copy whose disabled state follows r. Panics if r is nil.
func (e MenuCheckEntry) BindDisabled(r ggui.Readable[bool]) MenuCheckEntry {
	property.Require(r, "MenuCheckEntry.BindDisabled")
	e.disabledBind = r
	return e
}

// Name returns a copy with an explicit accessible name.
func (e MenuCheckEntry) Name(s string) MenuCheckEntry {
	e.name = s
	e.nameSet = true
	e.nameBind = nil
	return e
}

// BindName returns a copy whose accessible name follows r. Panics if r is nil.
func (e MenuCheckEntry) BindName(r ggui.Readable[string]) MenuCheckEntry {
	property.Require(r, "MenuCheckEntry.BindName")
	e.nameBind = r
	e.nameSet = false
	return e
}

// Key returns a copy with an explicit input identity.
func (e MenuCheckEntry) Key(k any) MenuCheckEntry {
	e.key = k
	return e
}

func (e MenuCheckEntry) toMenuWidgets() []ggui.Widget {
	checked := e.checked
	onChange := e.onChange
	it := newMenuItem(e.label, func(ggui.UI) {
		setChanged(checked, !reactive.Peek(checked), onChange)
	}).BindChecked(checked)
	it.stay = true
	it.Description(e.description)
	applyMenuRowOpts(it, e.shortcut, e.iconSpec, e.leading, e.inset, false, e.disabled, e.disabledBind, e.name, e.nameSet, e.nameBind, e.key)
	return []ggui.Widget{it}
}

// MenuRadioEntry is an immutable value description of a single radio menu row
// bound to sel. Choosing it sets sel to val and leaves the menu open.
type MenuRadioEntry[T comparable] struct {
	description  string
	label        string
	sel          ggui.Binding[T]
	val          T
	onChange     func(T)
	shortcut     string
	iconSpec     icons.Spec
	leading      ggui.Widget
	inset        bool
	disabled     bool
	disabledBind ggui.Readable[bool]
	name         string
	nameSet      bool
	nameBind     ggui.Readable[string]
	key          any
}

func (MenuRadioEntry[T]) menuEntry() {}

// MenuRadio creates an immutable radio entry that selects val in sel and shows
// a check mark while sel holds val. Choosing it leaves the menu open. Panics if
// sel is nil.
func MenuRadio[T comparable](label string, sel ggui.Binding[T], val T) MenuRadioEntry[T] {
	property.Require(sel, "MenuRadio")
	return MenuRadioEntry[T]{label: label, sel: sel, val: val}
}

// OnChange returns a copy that calls fn with the new value when changed.
func (e MenuRadioEntry[T]) OnChange(fn func(T)) MenuRadioEntry[T] {
	e.onChange = fn
	return e
}

// Shortcut returns a copy with a right-aligned key hint displayed beside the label.
func (e MenuRadioEntry[T]) Shortcut(s string) MenuRadioEntry[T] {
	e.shortcut = s
	return e
}

// Icon returns a copy with a leading icon specified by spec.
func (e MenuRadioEntry[T]) Icon(spec icons.Spec) MenuRadioEntry[T] {
	e.iconSpec = spec
	e.leading = nil
	return e
}

// Leading returns a copy with an arbitrary widget placed before the label.
func (e MenuRadioEntry[T]) Leading(w ggui.Widget) MenuRadioEntry[T] {
	e.leading = w
	e.iconSpec = icons.Spec{}
	return e
}

// Description returns a copy with a smaller, muted line under the label, such
// as what a setting is now.
func (e MenuRadioEntry[T]) Description(s string) MenuRadioEntry[T] {
	e.description = s
	return e
}

// Inset returns a copy indented to align with entries that have leading icons.
func (e MenuRadioEntry[T]) Inset() MenuRadioEntry[T] {
	e.inset = true
	return e
}

// Disabled returns a copy with static disabled state v, detaching any BindDisabled.
func (e MenuRadioEntry[T]) Disabled(v bool) MenuRadioEntry[T] {
	e.disabled = v
	e.disabledBind = nil
	return e
}

// BindDisabled returns a copy whose disabled state follows r. Panics if r is nil.
func (e MenuRadioEntry[T]) BindDisabled(r ggui.Readable[bool]) MenuRadioEntry[T] {
	property.Require(r, "MenuRadioEntry.BindDisabled")
	e.disabledBind = r
	return e
}

// Name returns a copy with an explicit accessible name.
func (e MenuRadioEntry[T]) Name(s string) MenuRadioEntry[T] {
	e.name = s
	e.nameSet = true
	e.nameBind = nil
	return e
}

// BindName returns a copy whose accessible name follows r. Panics if r is nil.
func (e MenuRadioEntry[T]) BindName(r ggui.Readable[string]) MenuRadioEntry[T] {
	property.Require(r, "MenuRadioEntry.BindName")
	e.nameBind = r
	e.nameSet = false
	return e
}

// Key returns a copy with an explicit input identity.
func (e MenuRadioEntry[T]) Key(k any) MenuRadioEntry[T] {
	e.key = k
	return e
}

func (e MenuRadioEntry[T]) toMenuWidgets() []ggui.Widget {
	sel, val, onChange := e.sel, e.val, e.onChange
	it := newMenuItem(e.label, func(ggui.UI) {
		setChanged(sel, val, onChange)
	}).BindChecked(reactive.Reader(equalsReader[T]{r: sel, v: val}.get))
	it.radio = true
	it.stay = true
	it.Description(e.description)
	applyMenuRowOpts(it, e.shortcut, e.iconSpec, e.leading, e.inset, false, e.disabled, e.disabledBind, e.name, e.nameSet, e.nameBind, e.key)
	return []ggui.Widget{it}
}

// MenuRadioGroupEntry is an immutable value description of a run of radio menu
// rows bound to value.
type MenuRadioGroupEntry[T comparable] struct {
	value        ggui.Binding[T]
	options      []T
	format       func(T) string
	onChange     func(T)
	inset        bool
	disabled     bool
	disabledBind ggui.Readable[bool]
}

func (MenuRadioGroupEntry[T]) menuEntry() {}

// MenuRadioGroup creates one radio row per option, with a check mark on the one
// value holds. Choosing a row writes its option to value and leaves the menu
// open. Panics if value is nil.
func MenuRadioGroup[T comparable](value ggui.Binding[T], options ...T) MenuRadioGroupEntry[T] {
	property.Require(value, "MenuRadioGroup")
	return MenuRadioGroupEntry[T]{
		value:   value,
		options: slices.Clone(options),
	}
}

// Format returns a copy formatting each option with fn.
func (e MenuRadioGroupEntry[T]) Format(fn func(T) string) MenuRadioGroupEntry[T] {
	e.format = fn
	return e
}

// Inset returns a copy starting every row's label where it would start after an icon.
func (e MenuRadioGroupEntry[T]) Inset() MenuRadioGroupEntry[T] {
	e.inset = true
	return e
}

// OnChange returns a copy calling fn after the user picks a different option.
func (e MenuRadioGroupEntry[T]) OnChange(fn func(T)) MenuRadioGroupEntry[T] {
	e.onChange = fn
	return e
}

// Disabled returns a copy with static disabled state v, detaching any BindDisabled.
func (e MenuRadioGroupEntry[T]) Disabled(v bool) MenuRadioGroupEntry[T] {
	e.disabled = v
	e.disabledBind = nil
	return e
}

// BindDisabled returns a copy whose disabled state follows r. Panics if r is nil.
func (e MenuRadioGroupEntry[T]) BindDisabled(r ggui.Readable[bool]) MenuRadioGroupEntry[T] {
	property.Require(r, "MenuRadioGroupEntry.BindDisabled")
	e.disabledBind = r
	return e
}

func (e MenuRadioGroupEntry[T]) toMenuWidgets() []ggui.Widget {
	fn := e.format
	if fn == nil {
		fn = sprint[T]
	}
	out := make([]ggui.Widget, 0, len(e.options))
	for _, option := range e.options {
		opt := option
		row := newMenuItem(fn(opt), func(ggui.UI) { setChanged(e.value, opt, e.onChange) }).
			BindChecked(reactive.Reader(equalsReader[T]{r: e.value, v: opt}.get))
		row.stay, row.radio = true, true
		if e.inset {
			row.Inset()
		}
		if e.disabledBind != nil {
			row.BindDisabled(e.disabledBind)
		} else if e.disabled {
			row.Disabled(true)
		}
		out = append(out, row)
	}
	return out
}

func applyMenuRowOpts(
	it *menuItemWidget,
	shortcut string,
	iconSpec icons.Spec,
	leading ggui.Widget,
	inset, destructive, disabled bool,
	disabledBind ggui.Readable[bool],
	name string,
	nameSet bool,
	nameBind ggui.Readable[string],
	key any,
) {
	if shortcut != "" {
		it.Shortcut(shortcut)
	}
	if leading != nil {
		it.Icon(leading)
	} else if ic := IconFromSpec(iconSpec); ic != nil {
		it.Icon(ic)
		it.ownSize = iconSpec == iconSpec.Size(0)
	}
	if inset {
		it.Inset()
	}
	if destructive {
		it.Destructive()
	}
	if disabledBind != nil {
		it.BindDisabled(disabledBind)
	} else if disabled {
		it.Disabled(true)
	}
	if nameBind != nil {
		it.BindName(nameBind)
	} else if nameSet {
		it.Name(name)
	}
	if key != nil {
		it.Key(key)
	}
}

func menuEntriesToWidgets(entries []MenuEntry) []ggui.Widget {
	out := make([]ggui.Widget, 0, len(entries))
	for _, e := range entries {
		if e == nil {
			continue
		}
		out = append(out, e.toMenuWidgets()...)
	}
	return out
}
