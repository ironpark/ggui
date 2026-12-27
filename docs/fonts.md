# Fonts, emoji, and icons

[Documentation](README.md) · [Project README](../README.md)

Configure text fallbacks, add color emoji, and choose semantic or library-specific icons.

Examples use `ggui`, `widget`, `ui`, `theme`, `fonts/*`, `ui/icons` and `ui/icons/lucideset` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [Fonts and international text](#fonts-and-international-text)
  - [Choose text fonts](#choose-text-fonts)
  - [Right-to-left text](#right-to-left-text)
  - [Font weights](#font-weights)
  - [Add color emoji](#add-color-emoji)
  - [Load fonts separately on the web](#load-fonts-separately-on-the-web)
- [Icons](#icons)

## Fonts and international text

### Choose text fonts

An App draws in the platform's interface font, with every weight it has:
SF Pro on macOS, Segoe UI on Windows, and on Linux what fontconfig's
`fc-match` gives for `sans-serif`. A browser has no system fonts, and a
`Probe` keeps to one font so tests measure the same everywhere; both draw in
the built-in Go Regular, as does an App on a machine without an interface
font. `SetDefaultFont` replaces the default. An App starts loading these and the
fallbacks below as it is made, so they load while its window opens.

Glyphs a font lacks are drawn from its fallbacks: `SystemFonts()`, the CJK
and wide-coverage fonts of macOS, Windows and Linux, then fonts for the symbols
interface fonts lack, such as the arrows, dingbats and technical symbols
command-line programs print (`❯ ⏵ ⏺ ⎿`), plus any files in the `GGUI_FONTS`
environment variable, tried first. A glyph none of those has is drawn from
whichever installed font has it, preferring an upright font made for its
script over one covering all of Unicode, so Thai, Ethiopic or Egyptian
hieroglyphs render too wherever a font for them is installed. Fonts are found
by family in the index of installed fonts that go-text's `fontscan` keeps,
built on first use and cached on disk, rather than at fixed paths. So Korean,
Japanese and Chinese, and those symbols, render out of the box on a machine
that has such a font.
A fallback that is a `.ttc` brings every weight in it. `Fallback(fonts...)`
on a `Font` chooses a chain of your own and `NoFallback()` turns it off.
`LoadFontFile` also reads the first face of a `.ttc`; `LoadFontCollection`
returns them all.

### Right-to-left text

Text is reordered by the Unicode Bidirectional Algorithm, so Arabic or Hebrew
mixed into a line reads correctly, and each right-to-left run is shaped right
to left by ggfx with its script (and the language in `LanguageKey`, when one is
provided) so Arabic letters join. `Directionality(DirRTL, child)` makes a
subtree read right to left: paragraphs order their runs from the right, `Text`
and `RichText` start at the right edge unless `Align` says otherwise, a `Row`
puts its first child rightmost and a `Column` puts `AlignStart` children on the
right. `Env.Direction()` reads it in a custom widget. `Align`'s `Left` and
`Right` stay absolute.

```go
ggui.Provide(ggui.LanguageKey, "ar",
	ggui.Directionality(ggui.DirRTL, widget.Text("مرحبا بالعالم")))
```

Levels are resolved line by line after wrapping, not across a whole
paragraph, and a right-to-left run is shaped apart from the runs of other
fonts in its fallback chain.

### Font weights

`TextStyle.Weight` asks for a CSS weight, from `ggui.WeightThin` (100) to
`ggui.WeightBlack` (900), and like the other fields it inherits when zero:
`Text(s).Weight(ggui.WeightBold)`, `Styled(child).Weight(...)`. The theme's
`Title` is semibold, while `Heading` and `Label` (used by buttons, tabs and
badges) are medium.

A `Font` draws a weight with the face nearest it. Register the faces of a
family with `WithWeight`; a variable font with a weight axis needs none,
since it draws every weight on the axis:

```go
inter := ggui.MustFont(interRegular).
	WithWeight(ggui.WeightMedium, ggui.MustFont(interMedium)).
	WithWeight(ggui.WeightSemibold, ggui.MustFont(interSemibold))
t := theme.Default().Derive(func(t *theme.Tokens) { t.Text.Font = inter })
```

Between two faces equally near, the heavier wins above regular and the
lighter below it, as CSS matches weights, so semibold falls to bold when a
family has no semibold. The fallback fonts take the weight too. Text that
asks for no weight draws a variable font at regular (400), whatever weight
the font defaults to: Noto Sans CJK, the usual CJK font on Linux, defaults
to Thin.

`ggui.DefaultMonoFont()`, which the theme's `Mono` style uses, draws in the
platform's monospaced font: SF Mono on macOS, Cascadia Mono or Consolas on
Windows, fontconfig's `monospace` on Linux. `SetDefaultMonoFont` replaces
it; where there is none it draws in the text font.

`Text(...).Italic()`, `TextSpan.Italic()` and `TextStyle.Italic` draw text
in its font's italic, which an ancestor's style passes down. The interface
and monospaced fonts an App draws in by default have theirs:
`SystemItalicFonts()`, with their weights, SF Pro Italic and SF Mono Italic
on macOS, Segoe UI Italic and Cascadia Mono Italic or Consolas Italic on
Windows, fontconfig's italic `sans-serif` and `monospace` on Linux. A font
of your own takes its italic with `WithItalic`; one with none, as the
built-in Go Regular, is drawn upright. `gofont.EnableItalic()` gives the Go
fonts theirs, for about 850 KB more.

```go
inter := ggui.MustFont(interRegular).WithItalic(ggui.MustFont(interItalic))
widget.Text("draft").Italic()
```

The built-in Go Regular has no other weights, so in a browser or a `Probe`
text asking for one is drawn regular. For bold text there, or for the same
look on every platform, import `fonts/gofont`, which adds about 650 KB to
the binary:

```go
import "github.com/ironpark/ggui/fonts/gofont"

gofont.Enable() // Go Regular, Medium and Bold, and Go Mono; before building the app
```

The optional bundled font packages (`fonts/gofont`, `fonts/inter`, and
`fonts/geist`) are not imported or embedded by `ui/theme` automatically. To use
them with `theme.Config` (`theme.FontSans`, `theme.FontMono`, `theme.FontInter`,
`theme.FontGeist`, `theme.FontGeistMono`) or `(*theme.Theme).ApplyCSS`/`theme.FromCSS`,
register the families your application needs with `theme.RegisterFont`:

```go
theme.RegisterFont("Inter", inter.Font)
theme.RegisterFont("Geist", geist.Font)
theme.RegisterFont("Geist Mono", geist.Mono)
theme.RegisterFont("Go", gofont.Font)
theme.RegisterFont("Go Mono", gofont.Mono)
```

`theme.Fonts()` lists `theme.FontDefault` plus the registered bundled choices.
Requesting an unregistered font in `theme.Config.For` (or `.Light()` /
`.Dark()`) panics.

### Add color emoji

`Text` and `widget.TextInput` render color emoji as part of ordinary strings. Emoji
presentation selectors, skin tones, regional-indicator flags, keycaps and ZWJ
sequences stay together when shaping, wrapping, moving the caret or deleting.
Native apps draw them in the platform's color emoji font,
`SystemEmojiFont()`: Apple Color Emoji, Segoe UI Emoji, or a Noto or Twemoji
font installed on Linux. Nothing is embedded for that.

A browser has no system fonts, so on the web, on a Linux machine without an
emoji font, or for the same emoji everywhere, choose a font. The
`fonts/notoemoji` module embeds Noto Color Emoji; it is a module of its own,
so its 10.7 MB are downloaded only by applications that require it:

```go
// go get github.com/ironpark/ggui/fonts/notoemoji
import "github.com/ironpark/ggui/fonts/notoemoji"

notoemoji.Enable() // before building the app
label := widget.Text("Hello 👋🏽 · 🇰🇷 · 👩🏽‍💻 · 1️⃣")
```

To keep the font out of a WebAssembly binary, serve it and load it as
[below](#load-fonts-separately-on-the-web). `SetEmojiFont(font)` selects a caller-owned
CBDT/CBLC, sbix, COLRv0 or OpenType SVG font without replacing the text font.
`SetEmojiFont(nil)` disables substitution; `SetEmojiFont(SystemEmojiFont())`
restores the platform font. `Font.NoFallback()` opts that font out as well.
Actual glyph coverage depends on the selected emoji font. Explicit text
presentation (VS15) stays in the ordinary font; emoji presentation (VS16) uses
the emoji font. Color glyphs retain their colors when text color changes.

### Load fonts separately on the web

`fonts/webfont.Load(ctx, url)` downloads and parses a TTF or OTF without
embedding it. Use it with `ggui.Resource` during app setup, then apply the
result on the UI thread:

```go
font := ggui.Resource(func(ggui.Read) string {
    return "assets/emoji.ttf?v=1"
}, webfont.Load) // import github.com/ironpark/ggui/fonts/webfont
b.Effect(func(r ggui.Read) ggui.Cleanup {
    state := r.Get(font)
    if state.Status == ggui.Ready {
        ggui.SetEmojiFont(state.Value)
    }
    // Handle state.Err when state.Status == ggui.Failed.
    return nil
})
```

Resource cancels the download when its owner is disposed. The app can render
while the font loads; applying it invalidates text layout. Cross-origin font
URLs require CORS. Serve fonts with cache headers and change their URL version
when the contents change. Initial total transfer still includes the font, but
the browser can cache it independently of the WASM binary.

The gallery uses this path on the web and the system emoji font on native
platforms. Its `examples/gallery/assets/NotoColorEmoji.ttf` is a symlink
to the font in `fonts/notoemoji`. The development server serves it directly.
For static deployment, copy the symlink's contents as a regular file to the
same asset URL (for example with `cp -L`), and include the OFL and Unicode
license files from `fonts/notoemoji`.

## Icons

`ui.Icon(icons.Search)` uses a shared semantic placeholder backed by embedded
Lucide SVGs. Use `lucideset.Icon("download")` from `ui/icons/lucideset` to request an
explicit bundled icon. Both support `.Size(20)`, `.Color(col)`, and
`.Alt("Download")`.

Provide `icons.SetKey` through `ggui.Provide` for a subtree, or store it in a
`Theme` with `.Set(icons.SetKey, set)` to replace built-in control icons. The
bundled `ui/icons/{lucideset,tablerset,heroiconsset}` sets register themselves
with the theme as they are linked, so a blank import
(`import _ "github.com/ironpark/ggui/ui/icons/tablerset"`) is enough for
`theme.Config{Icons: theme.IconsTabler}` and can live alongside the full
`github.com/ironpark/ggui/icons/tabler` module without a package-name clash;
another set registers with `theme.RegisterIcons`. Each set maps the 23
canonical semantic roles returned by `icons.Roles()`—including `Check`,
`Close`, `ChevronDown`, `Copy`, `ArrowDown`, and `PanelLeft`—and those same
roles are shared across both `ui/icons/{lucideset,tablerset,heroiconsset}` and
`icons/{lucide,tabler,heroicons}`.
Missing roles retain the Lucide defaults. Decorative icons stay out of
accessibility; name the button that contains them, or use `Alt` for a
standalone image.

`ui/icons/facet` is ggui's own library: 102 icons in outline, fill and duotone,
with adjustable stroke, corners and cut, an optional second color, and a way to
draw your own in the same style:

```go
import "github.com/ironpark/ggui/ui/icons/facet"

facet.Search.With(facet.Duotone).Tone(blue).Size(20)
ggui.Provide(icons.SetKey, facet.Set(facet.Outline.Stroke(1.25).Corner(0)), page)
```

For other icons beyond the 23 control roles, import one of the standalone
whole-library modules (`github.com/ironpark/ggui/icons/{lucide,tabler,heroicons}`).
Each icon is an exported, pre-parsed `*icons.Glyph` variable, so Go's linker
tree-shakes unused icons and embeds only what your code names:

```go
import "github.com/ironpark/ggui/icons/lucide"

lucide.Rocket.Icon().Size(20)
```

See [ui/icons/README.md](../ui/icons/README.md) for custom SVG sets, precedence,
whole-library modules, and caching.
