// Package nativemenu puts an app's menus where the platform shows them:
// macOS's menu bar, and icons in its status area. It knows nothing of
// widgets or signals; ggui hands it trees of items and gets back the id of
// the action chosen.
package nativemenu

import "github.com/ggstaxx/ggwd"

// Item is one entry of a menu: an action, a separator, or a submenu when
// Items is not empty.
type Item struct {
	Title     string
	Separator bool
	Items     []Item

	// ID names the action to the OnSelect callback. It is ignored for
	// separators and submenus.
	ID int
	// Key is the key equivalent: a character, or one of the function-key
	// characters AppKit defines for keys that type none. Empty for none.
	Key string
	// Mods are the key equivalent's modifiers.
	Cmd, Shift, Alt, Ctrl bool

	Enabled bool
	Checked bool
}

// Tray is an icon in the status area.
type Tray struct {
	// Icon is a PNG image; nil for none.
	Icon []byte
	// Template draws Icon from its alpha in the menu bar's own color.
	Template bool
	Title    string
	Tooltip  string
	// Menu opens when the icon is clicked (on Windows, on right-click, and on
	// left-click when ClickID is 0). ClickID runs on primary click (on Windows,
	// alongside Menu; on macOS, when Menu is empty).
	Menu    []Item
	ClickID int
}

//lint:ignore U1000 used by darwin and windows backends
func toRemoteItems(items []Item) []ggwd.RemoteMenuItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]ggwd.RemoteMenuItem, len(items))
	for i, it := range items {
		out[i] = ggwd.RemoteMenuItem{
			Title:     it.Title,
			Separator: it.Separator,
			Items:     toRemoteItems(it.Items),
			ID:        it.ID,
			Key:       it.Key,
			Cmd:       it.Cmd,
			Shift:     it.Shift,
			Alt:       it.Alt,
			Ctrl:      it.Ctrl,
			Enabled:   it.Enabled,
			Checked:   it.Checked,
		}
	}
	return out
}

//lint:ignore U1000 used by darwin and windows backends
func toRemoteTray(t Tray) ggwd.RemoteTray {
	return ggwd.RemoteTray{
		Icon:     t.Icon,
		Template: t.Template,
		Title:    t.Title,
		Tooltip:  t.Tooltip,
		Menu:     toRemoteItems(t.Menu),
		ClickID:  t.ClickID,
	}
}

// PopupRemote presents a native popup context menu on the connected remote
// viewer, anchored to w at logical coordinates (x, y). It returns the chosen
// action ID (or 0 on dismissal) and whether the viewer presented the menu.
func PopupRemote(w *ggwd.Window, x, y float64, entries []Item) (int, bool) {
	if w == nil || len(entries) == 0 {
		return 0, false
	}
	return ggwd.ShowRemoteContextMenu(w, x, y, toRemoteItems(entries))
}
