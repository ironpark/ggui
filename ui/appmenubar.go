package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// AppMenubar draws the app's menus, as App.SetMenu installed them, as a
// Menubar inside a window: what an app shows on Windows and Linux, which
// have no menu bar of the platform's for them. On macOS, where the menus
// are in the menu bar, it draws nothing, so one tree serves every
// platform. The chords work either way; the menubar only shows them.
//
//	widget.Column(ui.AppMenubar(app.Menu()), widget.Expanded(content))
//
// A submenu opens beside its row, as Submenu's does.
func AppMenubar(menus []ggui.MenuItem) ggui.Widget {
	if ggui.NativeMenuSupported() || len(menus) == 0 {
		return widget.EmptyBox()
	}
	var bar []*MenuWidget
	for _, m := range menus {
		bar = append(bar, Menu(m.Label, menuEntries(m.Items)...))
	}
	return Menubar(bar...)
}

// notReader is a stateless Readable[bool] inverting r without creating a
// reactive memo or subscription.
type notReader struct{ r ggui.Readable[bool] }

func (n notReader) Get() bool { return !n.r.Get() }

// menuEntries turns entries of the app's menu model into immutable MenuEntry values.
func menuEntries(items []ggui.MenuItem) []MenuEntry {
	var out []MenuEntry
	for _, m := range items {
		switch {
		case m.Separator:
			out = append(out, MenuSeparator())
		case len(m.Items) > 0:
			sub := Submenu(m.Label, menuEntries(m.Items)...)
			if m.Enabled != nil {
				sub = sub.BindDisabled(notReader{m.Enabled})
			}
			out = append(out, sub)
		default:
			item := m
			it := MenuItem(item.Label, func(ggui.UI) { ggui.InvokeMenuItem(item) })
			if item.Chord != "" {
				it = it.Shortcut(ggui.MustChord(item.Chord).Label())
			}
			if item.Enabled != nil {
				it = it.BindDisabled(notReader{item.Enabled})
			}
			if item.Checked != nil {
				it = it.BindChecked(item.Checked)
			}
			out = append(out, it)
		}
	}
	return out
}
