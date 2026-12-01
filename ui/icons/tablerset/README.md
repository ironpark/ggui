# Tabler

Curated 23-icon outline subset from [tabler/tabler-icons](https://github.com/tabler/tabler-icons),
pinned to `55f87a73f45cf1d9eaf16d7da705065483a9e4f9`. SVG files are copied unchanged from `icons/outline`.
See [LICENSE](LICENSE) for the upstream MIT license.

Use `tablerset.Set()` for semantic placeholders, `tablerset.Icon("search")`
for a named asset, or blank import (`import _ "github.com/ironpark/ggui/ui/icons/tablerset"`)
to register `theme.IconsTabler` with `theme.Config` alongside the full glyph
module (`import "github.com/ironpark/ggui/icons/tabler"`). All shared roles are
mapped; names follow upstream.

Only this subset is bundled. Add upstream SVGs under `svg/` to extend it;
all files in that directory are embedded in the binary when imported.
