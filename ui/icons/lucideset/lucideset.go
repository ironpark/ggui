// Package lucideset embeds a curated Lucide SVG set for GGUI controls.
package lucideset

import (
	"embed"
	"fmt"
	"sync"

	"github.com/ironpark/ggui/ui/icons"
	uitheme "github.com/ironpark/ggui/ui/theme"
)

//go:embed svg/*.svg
var files embed.FS
var assets sync.Map
var loadMu sync.Mutex

// Asset loads a named SVG once. Names omit the .svg suffix (for example "x").
func Asset(name string) (*icons.SVG, error) {
	if a, ok := assets.Load(name); ok {
		return a.(*icons.SVG), nil
	}
	loadMu.Lock()
	defer loadMu.Unlock()
	if a, ok := assets.Load(name); ok {
		return a.(*icons.SVG), nil
	}
	a, err := icons.Load(files, "svg/"+name+".svg")
	if err != nil {
		return nil, fmt.Errorf("lucideset %q: %w", name, err)
	}
	assets.Store(name, a)
	return a, nil
}

// Icon creates a widget for a named bundled icon. Unknown names panic; use
// Asset when the name comes from external input and an error is preferable.
func Icon(name string) *icons.Widget {
	a, err := Asset(name)
	if err != nil {
		panic(err)
	}
	return icons.New(a)
}

type library struct{}

// Set returns the immutable mapping from common roles to Lucide icons.
func Set() icons.Set { return library{} }

// Linking the package makes it a choice of theme.Config's Icons, under
// theme.IconsLucide.
func init() { uitheme.RegisterIcons(uitheme.IconsLucide, icons.SetKey, Set()) }
func (library) Resolve(role icons.Role) *icons.SVG {
	name, ok := roles[role]
	if !ok {
		return nil
	}
	a, err := Asset(name)
	if err != nil {
		panic(err)
	}
	return a
}

var roles = map[icons.Role]string{
	icons.Check: "check", icons.Close: "x", icons.ChevronDown: "chevron-down",
	icons.ChevronUp: "chevron-up", icons.ChevronLeft: "chevron-left", icons.ChevronRight: "chevron-right",
	icons.Search: "search", icons.Alert: "circle-alert", icons.Info: "info", icons.Plus: "plus",
	icons.Minus: "minus", icons.Download: "download", icons.File: "file", icons.Sun: "sun",
	icons.Moon: "moon", icons.Grip: "grip-vertical", icons.Loader: "loader-circle",
	icons.Undo: "undo-2", icons.Redo: "redo-2", icons.MoreHorizontal: "ellipsis",
	icons.Copy: "copy", icons.ArrowDown: "arrow-down", icons.PanelLeft: "panel-left",
}
