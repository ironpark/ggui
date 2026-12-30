// Package heroiconsset embeds a curated Heroicons SVG set for GGUI controls.
package heroiconsset

import (
	"embed"

	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
)

//go:embed svg/*.svg
var files embed.FS

var roleNames = map[icons.Role]string{
	icons.Check:          "check",
	icons.Close:          "x-mark",
	icons.ChevronDown:    "chevron-down",
	icons.ChevronUp:      "chevron-up",
	icons.ChevronLeft:    "chevron-left",
	icons.ChevronRight:   "chevron-right",
	icons.Search:         "magnifying-glass",
	icons.Alert:          "exclamation-circle",
	icons.Info:           "information-circle",
	icons.Plus:           "plus",
	icons.Minus:          "minus",
	icons.Download:       "arrow-down-tray",
	icons.File:           "document",
	icons.Sun:            "sun",
	icons.Moon:           "moon",
	icons.Grip:           "bars-2",
	icons.Loader:         "arrow-path",
	icons.Undo:           "arrow-uturn-left",
	icons.Redo:           "arrow-uturn-right",
	icons.MoreHorizontal: "ellipsis-horizontal",
	icons.Copy:           "document-duplicate",
	icons.ArrowDown:      "arrow-down",
	icons.PanelLeft:      "bars-3",
}

var set = icons.NewEmbeddedSet("heroiconsset", files, roleNames)

// Asset loads a named SVG once. Names omit the .svg suffix (for example "x").
func Asset(name string) (*icons.SVG, error) { return set.Asset(name) }

// Icon creates a widget for a named bundled icon. Unknown names panic; use
// Asset when the name comes from external input and an error is preferable.
func Icon(name string) *icons.Widget { return set.Icon(name) }

// Set returns the immutable mapping from common roles to Heroicons icons.
func Set() icons.Set { return set }

// Linking the package makes it a choice of theme.Config's Icons, under
// theme.IconsHeroicons.
func init() { theme.RegisterIcons(theme.IconsHeroicons, icons.SetKey, Set()) }
