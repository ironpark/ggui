# Themeable icons

GGUI follows shadcn's separation between semantic icon placeholders and an icon
library's concrete names. Resolution happens at runtime through `Env` / `Theme`.
The `ui` package defaults to a curated, embedded Lucide set. `ggui` itself has no
icon-library dependency.

```go
import (
    "github.com/ironpark/ggui"
    "github.com/ironpark/ggui/ui/icons"
    "github.com/ironpark/ggui/ui/icons/lucideset"
    "github.com/ironpark/ggui/ui"
    "github.com/ironpark/ggui/ui/theme"
)

ui.Icon(icons.Search).Size(20)                     // semantic, themeable
lucideset.Icon("download").Size(20)                // explicit bundled icon
ui.Icon(icons.Download).Alt("Download")            // accessible image
ui.ButtonWith(ui.Icon(icons.Close), close).Name("Close") // decorative icon

// Local subtree selection:
ggui.Provide(icons.SetKey, lucideset.Set(), content)

// Theme-level selection (configure both palettes before selecting one):
light := theme.Default().Set(icons.SetKey, customSet)
dark := theme.Dark().Set(icons.SetKey, customSet)
theme.Provide(ggui.Map(isDark, func(on bool) *theme.Theme {
    if on { return dark }
    return light
}), content)
```

A set implements `Resolve(icons.Role) *icons.SVG`. Return nil for missing roles.
Resolution checks local Env, theme, then the placeholder's fallback per role.
`ui.Icon(role)` supplies Lucide as fallback; `icons.Placeholder(role)` is library
independent and can use `.Fallback(set)`. `icons.Map` provides a partial override:

```go
//go:embed svg/*.svg
var files embed.FS

check, err := icons.Load(files, "svg/brand-check.svg")
if err != nil { return err }
var customSet icons.Set = icons.Map{icons.Check: check}
content := ggui.Provide(icons.SetKey, customSet,
    ui.Checkbox(enabled, "Enabled"),
)
```

SVG files are trusted local, monochrome assets, using the static SVG subset
that `svgx` draws (paths, shapes, strokes, fills, transforms, clip paths,
masks). `currentColor` is
supported. Other source colors become alpha coverage too; use `widget.Image` for
multicolor artwork. Color inherits from text styling, then theme foreground,
unless `.Color(...)` overrides it. A `ButtonWith` supplies its foreground color to
its content, including disabled-state color.

Bundled assets are loaded and parsed on first use. Each shared SVG caches up to
eight device-pixel sizes, capped at 1024 pixels; colors and rotations reuse these
rasters. CPU parsing can happen before a window exists; drawing uses ggfx
on the UI thread. Embedding includes every SVG in the directory in the binary,
so this package bundles only a control-oriented subset, not the entire catalog.
Unknown explicit names return an error from `lucideset.Asset` and panic from
`lucideset.Icon`. Missing semantic roles with no fallback draw nothing.

References:
- https://github.com/shadcn-ui/ui/blob/main/packages/shadcn/src/utils/transformers/transform-icons.ts
- https://ui.shadcn.com/docs/cli#migrate-icons
- [Lucide source and license](lucideset/README.md)

## Facet, ggui's own icons

`ui/icons/facet` holds 102 icons drawn for ggui, the control roles among them.
A shape with a corner at its top right is cut flat there, as a gem is, and in
duotone the side away from the cut is in shade. Each icon is drawn once and its
versions are made from that drawing, so they can be adjusted:

```go
import "github.com/ironpark/ggui/ui/icons/facet"

facet.Search.Icon().Size(20)                        // the Style around it, or Outline
facet.Search.With(facet.Fill)                       // one version, wherever it is
facet.Search.With(facet.Duotone).Tone(blue)         // a second color
facet.Outline.Stroke(1.25).Corner(0).Cut(0)         // thin, square, uncut
facet.Duotone.Tone(.5).Shade(1)                     // a stronger shade, over all of a shape

// A subtree, its controls and its second color:
ggui.Provide(icons.SetKey, facet.Set(facet.Duotone), ggui.Provide(icons.ToneKey, color.Color(blue), page))

// A theme: facet.Library, facet.LibraryFill or facet.LibraryDuotone.
recipe := theme.Config{Icons: facet.LibraryDuotone}

facet.Search.Source(facet.Fill)                     // SVG text, to use elsewhere
```

| Setting | Range | Default |
| --- | --- | --- |
| `Stroke` | 0.5 to 3 | 1.75 |
| `Corner` | 0 to 6 | 3 |
| `Cut` | 0 to 6 | 5 |
| `Tone`, the shade's opacity in one color | 0 to 1 | 0.35 |
| `Shade`, the part of a shape in shade | 0 to 1 | 0.5 |

Curved shapes (`Cloud`, `Database`, `Eye`, `EyeOff`, `Heart`, `Moon`, `Pin`,
`Sparkle` and `ChartPie`) keep their corners and cut whatever `Corner` and
`Cut` are. A stroke above 2.5 closes the small details of some icons.

Draw your own with a `Pen`. Saying what each part is gives all three versions:

```go
var Ticket = facet.New("ticket", func(p *facet.Pen) {
    p.Body(p.Rect(3, 6, 18, 12)) // a surface: a line, solid, or half in shade
    p.Mark("M14 9v6")            // on a surface: Fill cuts it out
})

Ticket.Icon()
```

`Line` is a stroke beside the surfaces and `Soft` one in duotone's second
color; `Front` and `Over` leave a gap around what is in front. `facet.All()`
and `facet.Lookup(name)` find icons by name. The gallery's Facet icons page has
a slider for each setting.

A second color works for any library: `icons.Duotone` gives an `*icons.SVG` the
two layers that `Tone` and `ToneKey` color.

## Whole libraries

The sets bundled here hold only the roles the controls draw. The whole of each
library is a module of its own, a variable for each icon, and a program is
linked with only the icons it names:

| Module | Icons |
| --- | --- |
| [`github.com/ironpark/ggui/icons/lucide`](../../icons/lucide/README.md) | Lucide, 2055 |
| [`github.com/ironpark/ggui/icons/tabler`](../../icons/tabler/README.md) | Tabler outline and filled, 6287 |
| [`github.com/ironpark/ggui/icons/heroicons`](../../icons/heroicons/README.md) | Heroicons 24px outline and solid, 648 |

```go
import "github.com/ironpark/ggui/icons/lucide"

lucide.Rocket.Icon().Size(20)                       // only this icon is linked
icons.Map{icons.Download: lucide.HardDriveDownload.SVG()}
```

An icon is an `*icons.Glyph`, read the first time it is drawn. The libraries
keep each icon already parsed (`Data`, the form `SVG.MarshalBinary` writes), so
drawing one reads no SVG; your own can be declared from the source,
`var Logo = &icons.Glyph{Name: "logo", Source: "<svg …>"}`. Each module's `all`
package lists every icon for a lookup by name at run time, which links them
all; see the module's README.

## Bundled libraries

Each library exposes the same `Set()`, `Asset(name)`, and `Icon(name)` API and
maps all 23 semantic roles. Each embeds only a curated outline subset.

| Package | Style | Source and license |
| --- | --- | --- |
| `ui/icons/lucideset` | Lucide outline | [Details](lucideset/README.md) |
| `ui/icons/tablerset` | Tabler outline | [Details](tablerset/README.md) |
| `ui/icons/heroiconsset` | Heroicons 24px outline | [Details](heroiconsset/README.md) |

Each bundled package uses a `*set` name so it can be imported alongside the full
glyph modules (`github.com/ironpark/ggui/icons/{lucide,tabler,heroicons}`)
without aliasing. Blank-importing a bundled package registers its theme choice:

```go
import (
    "github.com/ironpark/ggui/icons/tabler"          // full glyph module (package tabler)
    _ "github.com/ironpark/ggui/ui/icons/tablerset"  // registers theme.IconsTabler
    "github.com/ironpark/ggui/ui/theme"
)

recipe := theme.Config{Icons: theme.IconsTabler}
glyph := tabler.Rocket.Icon().Size(20)
```

You can also pass a bundled set directly to a theme or subtree:

```go
import "github.com/ironpark/ggui/ui/icons/tablerset"

// Swap built-in control icons throughout the theme.
light := theme.Default().Set(icons.SetKey, tablerset.Set())
// Or limit the selection to a subtree.
ggui.Provide(icons.SetKey, tablerset.Set(), content)
```

Use `heroiconsset.Set()` the same way. Explicit named icons stay in their selected
library; semantic `ui.Icon` placeholders and built-in controls follow the set.
The gallery's Icons section provides a library selector for comparison.
