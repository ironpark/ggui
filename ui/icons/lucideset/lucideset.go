// Package lucideset embeds a curated Lucide SVG set for GGUI controls.
package lucideset

import (
	"embed"

	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
)

//go:embed svg/*.svg
var files embed.FS

var roleNames = map[icons.Role]string{
	icons.Check:          "check",
	icons.Close:          "x",
	icons.ChevronDown:    "chevron-down",
	icons.ChevronUp:      "chevron-up",
	icons.ChevronLeft:    "chevron-left",
	icons.ChevronRight:   "chevron-right",
	icons.Search:         "search",
	icons.Alert:          "circle-alert",
	icons.Info:           "info",
	icons.Plus:           "plus",
	icons.Minus:          "minus",
	icons.Download:       "download",
	icons.File:           "file",
	icons.Sun:            "sun",
	icons.Moon:           "moon",
	icons.Grip:           "grip-vertical",
	icons.Loader:         "loader-circle",
	icons.Undo:           "undo-2",
	icons.Redo:           "redo-2",
	icons.MoreHorizontal: "ellipsis",
	icons.Copy:           "copy",
	icons.ArrowDown:      "arrow-down",
	icons.PanelLeft:      "panel-left",
}

var set = icons.NewEmbeddedSet("lucideset", files, roleNames)

// Asset loads a named SVG once. Names omit the .svg suffix (for example "x").
func Asset(name string) (*icons.SVG, error) { return set.Asset(name) }

// Icon creates a widget for a named bundled icon. Unknown names panic; use
// Asset when the name comes from external input and an error is preferable.
func Icon(name string) *icons.Widget { return set.Icon(name) }

// Set returns the immutable mapping from common roles to Lucide icons.
func Set() icons.Set { return set }

// Linking the package makes it a choice of theme.Config's Icons, under
// theme.IconsLucide.
func init() { theme.RegisterIcons(theme.IconsLucide, icons.SetKey, Set()) }
