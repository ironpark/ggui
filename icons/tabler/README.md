# Tabler icons

The whole of [tabler/tabler-icons](https://github.com/tabler/tabler-icons), 6287 icons, as a
Go module of its own: `github.com/ironpark/ggui/icons/tabler`. See [LICENSE](LICENSE)
for the upstream MIT license. `tabler.Version` is the release the icons are from.

```go
import "github.com/ironpark/ggui/icons/tabler"

tabler.Download.Icon().Size(20)                           // a widget
ui.ButtonWith(tabler.Download.Icon(), save).Name("Save")  // in a control
icons.Map{icons.Download: tabler.Download.SVG()}          // in a custom set
ggui.Provide(icons.SetKey, tabler.Set(), content)         // the controls' roles
```

The outline icons are named as Tabler names them, `tabler.Download`, and the filled ones have Filled after the name, `tabler.DownloadFilled` (`"download-filled"` by name). A name that starts with a digit has
Icon before it.

## Full catalog vs. bundled control set

This module (`github.com/ironpark/ggui/icons/tabler`, package `tabler`) is the
standalone full catalog for picking any Tabler icon your app needs.

For the built-in controls' semantic roles, `ui` ships a separate curated bundle,
`github.com/ironpark/ggui/ui/icons/tablerset` (package `tablerset`), which embeds
only the 23 control-role SVGs and registers `theme.IconsTabler` in `init()`.
Because the bundled package uses the `*set` suffix, both can be imported together
without aliasing—for example, blank-importing the bundled set for theme
registration alongside the full catalog for app icons:

```go
import (
    "github.com/ironpark/ggui/icons/tabler"            // full catalog (package tabler)
    _ "github.com/ironpark/ggui/ui/icons/tablerset"    // registers theme.IconsTabler
)
```

## Only what is named is linked

Each icon is a variable holding the icon already parsed: the paths and strokes
reading its SVG arrives at, in the compact form `icons.SVG.MarshalBinary` writes.
The linker drops the variables a program does not name, so the catalog adds
nothing to a binary until an icon is used, and then that icon's few hundred
bytes. Drawing one for the first time reads those bytes, about seven times
faster than parsing its SVG, with no XML read at run time. A test builds a
program naming one icon and checks the others are not in it.

Looking an icon up by a name known only at run time takes every icon. That is
the `all` package, for an icon picker or names read from a file:

```go
import tablerall "github.com/ironpark/ggui/icons/tabler/all"

if g := tablerall.Lookup("download"); g != nil {
    row = g.Icon()
}
tablerall.Glyphs() // every icon, in name order
```

## Updating

The `glyphs*.go` files are generated from the release, each icon parsed as it
is written. From the ggui repository,
after changing the version in `internal/tools/icongen`:

```sh
go run ./internal/tools/icongen -lib tabler
```
