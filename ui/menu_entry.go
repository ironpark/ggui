package ui

import (
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
)

type menuEntryKind uint8

const (
	menuEntryItem menuEntryKind = iota
	menuEntrySeparator
	menuEntrySubmenu
	menuEntryLabel
)

// MenuEntry is an immutable value description of one entry in a menu. It is a
// sealed sum type (item, separator, submenu, or section label) and does not
// implement ggui.Widget. Build entries with MenuEntryItem, MenuEntrySeparator,
// SubmenuEntry, or MenuEntryLabel and pass them to MenuFromEntries,
// MenuWithEntries, or ContextMenuFromEntries.
type MenuEntry struct {
	kind         menuEntryKind
	label        string
	action       func()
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
	items        []MenuEntry
}

// MenuEntryItem creates an immutable action entry that runs action and closes
// the menu when activated.
func MenuEntryItem(label string, action func()) MenuEntry {
	return MenuEntry{kind: menuEntryItem, label: label, action: action}
}

// MenuEntrySeparator creates an immutable horizontal divider between menu entries.
func MenuEntrySeparator() MenuEntry {
	return MenuEntry{kind: menuEntrySeparator}
}

// SubmenuEntry creates an immutable submenu entry holding child entries.
func SubmenuEntry(label string, items ...MenuEntry) MenuEntry {
	return MenuEntry{
		kind:  menuEntrySubmenu,
		label: label,
		items: slices.Clone(items),
	}
}

// MenuEntryLabel creates an immutable non-interactive section heading entry.
func MenuEntryLabel(text string) MenuEntry {
	return MenuEntry{kind: menuEntryLabel, label: text}
}

// Shortcut returns a copy with a right-aligned key hint displayed beside the label.
func (e MenuEntry) Shortcut(s string) MenuEntry {
	e.shortcut = s
	return e
}

// Disabled returns a copy with static disabled state v, detaching any BindDisabled.
func (e MenuEntry) Disabled(v bool) MenuEntry {
	e.disabled = v
	e.disabledBind = nil
	return e
}

// BindDisabled returns a copy whose disabled state follows r. Panics if r is nil.
func (e MenuEntry) BindDisabled(r ggui.Readable[bool]) MenuEntry {
	property.Require(r, "MenuEntry.BindDisabled")
	e.disabledBind = r
	return e
}

// Checked returns a copy marked checkable with static checked state v, detaching
// any BindChecked.
func (e MenuEntry) Checked(v bool) MenuEntry {
	e.checkable = true
	e.checked = v
	e.checkedBind = nil
	return e
}

// BindChecked returns a copy marked checkable whose checked state follows r.
// Panics if r is nil.
func (e MenuEntry) BindChecked(r ggui.Readable[bool]) MenuEntry {
	property.Require(r, "MenuEntry.BindChecked")
	e.checkable = true
	e.checkedBind = r
	return e
}

// Destructive returns a copy styled in the theme's destructive color.
func (e MenuEntry) Destructive() MenuEntry {
	e.destructive = true
	return e
}

// Inset returns a copy indented to align with entries that have leading icons.
func (e MenuEntry) Inset() MenuEntry {
	e.inset = true
	return e
}

// Icon returns a copy with a leading icon specified by spec.
func (e MenuEntry) Icon(spec icons.Spec) MenuEntry {
	e.iconSpec = spec
	e.leading = nil
	return e
}

// Leading returns a copy with an arbitrary widget placed before the label.
func (e MenuEntry) Leading(w ggui.Widget) MenuEntry {
	e.leading = w
	e.iconSpec = icons.Spec{}
	return e
}

func (e MenuEntry) toWidget() ggui.Widget {
	switch e.kind {
	case menuEntrySeparator:
		return MenuSeparator()
	case menuEntryLabel:
		l := MenuLabel(e.label)
		if e.inset {
			l.Inset()
		}
		return l
	case menuEntrySubmenu:
		children := menuEntriesToWidgets(e.items)
		sub := MenuSub(e.label, children...)
		e.applyItemOptions(sub)
		return sub
	default:
		it := MenuItem(e.label, e.action)
		e.applyItemOptions(it)
		return it
	}
}

func (e MenuEntry) applyItemOptions(it *MenuItemWidget) {
	if e.shortcut != "" {
		it.Shortcut(e.shortcut)
	}
	if e.leading != nil {
		it.Icon(e.leading)
	} else if ic := IconFromSpec(e.iconSpec); ic != nil {
		it.Icon(ic)
	}
	if e.inset {
		it.Inset()
	}
	if e.destructive {
		it.Destructive()
	}
	if e.disabledBind != nil {
		it.BindDisabled(e.disabledBind)
	} else if e.disabled {
		it.Disabled(true)
	}
	if e.checkable {
		if e.checkedBind != nil {
			it.BindChecked(e.checkedBind)
		} else {
			it.Checked(e.checked)
		}
	}
}

func menuEntriesToWidgets(entries []MenuEntry) []ggui.Widget {
	out := make([]ggui.Widget, len(entries))
	for i, e := range entries {
		out[i] = e.toWidget()
	}
	return out
}

// MenuFromEntries creates a MenuWidget populated from immutable MenuEntry values.
func MenuFromEntries(label string, entries ...MenuEntry) *MenuWidget {
	return Menu(label, menuEntriesToWidgets(entries)...)
}

// MenuWithEntries creates a MenuWidget with custom trigger content populated
// from immutable MenuEntry values.
func MenuWithEntries(content ggui.Widget, entries ...MenuEntry) *MenuWidget {
	return MenuWith(content, menuEntriesToWidgets(entries)...)
}

// ContextMenuFromEntries creates a ContextMenuWidget populated from immutable
// MenuEntry values.
func ContextMenuFromEntries(content ggui.Widget, entries ...MenuEntry) *ContextMenuWidget {
	return ContextMenu(content, menuEntriesToWidgets(entries)...)
}
