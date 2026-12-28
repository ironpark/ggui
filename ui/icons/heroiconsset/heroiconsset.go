// Package heroiconsset embeds a curated Heroicons SVG set for GGUI controls.
package heroiconsset

import (
	"embed"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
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
		return nil, fmt.Errorf("heroiconsset %q: %w", name, err)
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

// Set returns the immutable mapping from common roles to Heroicons icons.
func Set() icons.Set { return library{} }

// Linking the package makes it a choice of theme.Config's Icons, under
// theme.IconsHeroicons.
func init() { theme.RegisterIcons(theme.IconsHeroicons, icons.SetKey, Set()) }

const numRoles = 23

var roleCache [numRoles]atomic.Pointer[icons.SVG]

var roleNames = [numRoles]string{
	0:  "check",
	1:  "x-mark",
	2:  "chevron-down",
	3:  "chevron-up",
	4:  "chevron-left",
	5:  "chevron-right",
	6:  "magnifying-glass",
	7:  "exclamation-circle",
	8:  "information-circle",
	9:  "plus",
	10: "minus",
	11: "arrow-down-tray",
	12: "document",
	13: "sun",
	14: "moon",
	15: "bars-2",
	16: "arrow-path",
	17: "arrow-uturn-left",
	18: "arrow-uturn-right",
	19: "ellipsis-horizontal",
	20: "document-duplicate",
	21: "arrow-down",
	22: "bars-3",
}

func roleIndex(role icons.Role) int {
	switch role {
	case icons.Check:
		return 0
	case icons.Close:
		return 1
	case icons.ChevronDown:
		return 2
	case icons.ChevronUp:
		return 3
	case icons.ChevronLeft:
		return 4
	case icons.ChevronRight:
		return 5
	case icons.Search:
		return 6
	case icons.Alert:
		return 7
	case icons.Info:
		return 8
	case icons.Plus:
		return 9
	case icons.Minus:
		return 10
	case icons.Download:
		return 11
	case icons.File:
		return 12
	case icons.Sun:
		return 13
	case icons.Moon:
		return 14
	case icons.Grip:
		return 15
	case icons.Loader:
		return 16
	case icons.Undo:
		return 17
	case icons.Redo:
		return 18
	case icons.MoreHorizontal:
		return 19
	case icons.Copy:
		return 20
	case icons.ArrowDown:
		return 21
	case icons.PanelLeft:
		return 22
	default:
		return -1
	}
}

func (library) Resolve(role icons.Role) *icons.SVG {
	idx := roleIndex(role)
	if idx < 0 {
		return nil
	}
	if a := roleCache[idx].Load(); a != nil {
		return a
	}
	a, err := Asset(roleNames[idx])
	if err != nil {
		panic(err)
	}
	roleCache[idx].Store(a)
	return a
}
