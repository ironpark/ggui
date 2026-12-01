# Lucide icons

SVG subset vendored from https://github.com/lucide-icons/lucide/tree/d9f72b25256fc57fabf9bfac0972fb97aa84aedd/icons.
See LICENSE for the ISC and inherited MIT notices.

The svg directory is embedded in the binary. Add an upstream SVG here to expose
it through `lucideset.Icon(name)`; update the role mapping in `lucideset.go` for
built-in UI use.

Use blank import (`import _ "github.com/ironpark/ggui/ui/icons/lucideset"`) to
register `theme.IconsLucide` with `theme.Config`. The package name `lucideset`
avoids colliding with the full glyph module `github.com/ironpark/ggui/icons/lucide`.
