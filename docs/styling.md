# Styling and themes

[Documentation](README.md) · [Project README](../README.md)

Customize local styles, inherited values, semantic colors, geometry, and motion.

Examples use `ggui`, `widget`, `ui`, and `theme` (`github.com/ironpark/ggui/ui/theme`) imports and application-defined placeholders.
See the [theme package](../ui/theme/README.md) for its API.
See [example conventions](README.md#start-here) before copying snippets.

Choose the scope of a change before setting a style:

| Layer | What it is | Set with | Read by |
| --- | --- | --- | --- |
| Local style | one widget's own font, size, color | `Text(s).Size(18).Color(c)` | that widget |
| Inherited style | what a subtree starts from | `Styled(child)`, `theme.ProvideStatic(t, child)`, `Provide(key, v, child)` | every widget below, at layout |
| Theme | the app's tokens: colors, spacing, named text styles | `theme.Provide(src, child)`, `theme.Override(fn, child)` | the tree at layout: controls, and colors given as tokens such as `theme.Primary` |

A widget's own setters win over what it inherited, and what it inherited wins
over the built-in defaults. Nothing is resolved at construction: the chain is
walked during layout, so a theme swap or a `Styled` wrapper reaches widgets
that were built long before it.

## On this page

- [Local styles](#local-styles)
- [Inherited styles](#inherited-styles)
- [Theme tokens](#theme-tokens)
- [Deriving a theme](#deriving-a-theme)
- [Porting a shadcn/ui theme](#porting-a-shadcnui-theme)
- [Tokens of your own](#tokens-of-your-own)
- [Switching themes](#switching-themes)
- [Styling a custom widget](#styling-a-custom-widget)
- [Accessibility preferences](#accessibility-preferences)
- [Theme presets](#theme-presets)
- [GPU shadows](#gpu-shadows)
- [Gradients](#gradients)
- [Component appearance](#component-appearance)
- [Component variants](#component-variants)
- [Menu and tooltip styles](#menu-and-tooltip-styles)
- [Applying styles and a theme switch](#applying-styles-and-a-theme-switch)
- [Where it lives](#where-it-lives)

## Local styles

`TextStyle` is a plain value with seven fields:

```go
type TextStyle struct {
	Font       *Font
	Size       float64     // pixels
	Color      color.Color
	LineHeight float64     // the height of a line, as a multiple of Size
	Weight     FontWeight  // drawn with the Font's face nearest it
	Tracking   float64     // multiple of Size added after each letter
	Italic     bool        // drawn with the Font's italic face
}
```

`LineHeight` is CSS's `line-height`: text it was set for, by its own style or
an inherited one such as `Theme.Text`, is laid out in line boxes, each
`LineHeight × Size` high with its glyphs centered in it. A line of 14px text at
20/14 is 20 pixels high in every font, and a 16px title at line height 1 is 16
high, its glyphs reaching a little past the box, as `leading-none` has it in a
browser. Text no line height was set for is as tall as its font's ascent and
descent, with 1.2 times the size between baselines. A `widget.TextInput` is always as
tall as its glyphs.

`Tracking` is CSS's `letter-spacing` in em: `-0.025` sets a heading tight, `0.1`
spaces a shortcut hint out. Text is measured, wrapped, cut, hit and drawn with
it, in a `Text`, a `RichText` and a `widget.TextInput` alike, and optional ligatures
are left out, as a browser leaves them out of spaced text.

**A zero field means "inherit", not "zero".** `a.Merge(b)` lays the set fields
of `b` over `a` and leaves the rest of `a` alone, which is what makes a style
composable:

```go
widget.Text("Heading").Style(t.Title)              // the theme's heading
widget.Text("Heading").Style(t.Title).Color(brand) // the same, in one other color
```

`ui.Title(s)`, `ui.Heading(s)`, `ui.Caption(s)` and `ui.Mono(s)` are
shorthands for the same merge against the theme's named styles, resolved from
the `Env` at layout. Each has the forms
`widget.Text` has: `ui.CaptionOf(reader)` follows a value and
`ui.Captionf("%d left", count)` formats one, as `TextOf` and `Textf` do. Note that the named
styles are *deltas*: `theme.Default().Title` is `{Size: 24, Weight:
WeightSemibold}` and nothing else, so a title inherits its font, color and
line height from `Theme.Text`. Change `Theme.Text.Font` and the headings
follow. See [Fonts](fonts.md#font-weights) for how a weight picks a face.

The full order a `Text` resolves in, every layout:

1. the inherited style from the `Env` (`env.Text()`)
2. merged with the theme's named style, for `Title`, `Heading`, `Caption` and `Mono`
3. merged with the widget's own setters
4. anything still unset filled from the built-in defaults — the default font,
   `DefaultTextSize` (14), black, line height 1.2. This step rarely does
   anything, because step 1 has already supplied `Theme.Text`; it is the
   floor under an `Env` built by hand, as a test does.
5. the size multiplied by `env.TextScale()`

## Inherited styles

Every widget lays out under an `Env` that flows down from the root, the way
CSS inherits font and color. `Styled(child)` sets what everything below starts
from, and a `Text`'s own setters still win:

```go
widget.Styled(widget.Column(
	widget.Text("inherits 12px muted"),
	widget.Text("but this one is 18").Size(18),
)).Color(t.MutedFg).Size(12)
```

Importing `ui/theme` (also imported by `ui`) installs the default UI environment.
`theme.Provide` supplies `Theme.Text` to the subtree’s `Env`, so a bare
`widget.Text(s)` inherits it. The core has no dependency on the theme package.

`theme.ProvideStatic(t, child)` gives a subtree a theme of its own — a preview pane showing
the dark theme inside a light window, say. `.Space(n)` on `Column`, `Row`,
`Wrap`, `Grid` and `EachKeyed` is n times `ggui.SpacingKey`, resolved at layout.
The theme maps its `Space` token to this key, so gaps track the theme automatically. Core-only applications can provide the spacing key directly.

Your own inherited values travel the same road. `NewEnvKey[T](name)` makes a key,
`Provide(key, v, child)` stores a value under it, and a widget reads it back
with `lc.Env().Get(key)` in `Layout`:

```go
var Density = ggui.NewEnvKey[float64]("density")

ggui.Provide(Density, 0.75, page)      // above
d, ok := lc.Env().Get(Density)              // inside a widget's Layout
```

Two properties are worth knowing. An `Env` is a **value**: adding to it never
changes the parent's, so there is no stack to unwind and no cleanup to forget.
And inheritance happens at **layout time**, not construction time, which is
what lets Go's eager evaluation work here at all — no closures wrapped around
subtrees, no builder callbacks, widgets resolve inherited values whenever layout is needed.

## Theme tokens

Defaults below describe `theme.Default()` and `theme.Dark()`. A `theme.Preset`
may supply different colors and geometry.

### Colors

The palette follows shadcn/ui's semantic tokens, so each one answers to a CSS
variable and a theme written for shadcn ports across as it is; see
[Porting a shadcn/ui theme](#porting-a-shadcnui-theme). Every surface comes
with the foreground drawn on it; use the pair together and text stays legible
under any theme.

Tokens marked *follows* take their value from another token unless set; see
[Deriving a theme](#deriving-a-theme).

### Coloring what you build

Give a widget a theme color by name, not by value. `theme.Primary`,
`theme.MutedFg` and the rest, one for every color field of `Theme`, are
`theme.Color` tokens: a widget resolves one against the `Env` it is laid out
in, so it follows a theme switch, or a subtree's own `theme.Provide`, without
anything being rebuilt.

```go
widget.Box(widget.Text("Z").Color(theme.PrimaryFg)).Fill(theme.Primary)
widget.Text("Off").Color(theme.MutedFg.Alpha(.55))
widget.Box().Fill(theme.Var("warning"))   // a variable of your own; see below
widget.Box().Fill(theme.Var("accent-bright").Or(theme.Primary))
```

`Alpha` fades a token, `Color.Or` falls back to another token or color when a
custom variable is unset, and `theme.Fade` and `theme.Mix` keep a token a token
until it is drawn. A custom widget that takes a
color resolves it with `ggui.ResolveColor(c, env)` in `Layout`; drawn without
an `Env`, a token is the color the application's theme has.

| Token | CSS variable | For | Light | Dark |
| --- | --- | --- | --- | --- |
| `Bg` / `Fg` | `--background` / `--foreground` | the window and the text on it | white / neutral-950 | neutral-950 / neutral-50 |
| `Card` / `CardFg` | `--card` / `--card-foreground` | raised inline surfaces and their text | follow `Bg` / `Fg` | neutral-900 / follows `Fg` |
| `Popover` / `PopoverFg` | `--popover` / `--popover-foreground` | floating surfaces: menus, dialogs, toasts | follow `Card` / `CardFg` | same |
| `Primary` / `PrimaryFg` | `--primary` / `--primary-foreground` | the main action | neutral-900 / neutral-50 | neutral-200 / neutral-900 |
| `PrimaryHover` | — | `Primary` under the pointer | follows `Primary`, at 80% over `Bg` | same |
| `Secondary` / `SecondaryFg` | `--secondary` / `--secondary-foreground` | a supporting action | neutral-100 / follows `Fg` | neutral-800 / follows `Fg` |
| `Muted` / `MutedFg` | `--muted` / `--muted-foreground` | the quiet surface of tracks and strips; the grey of secondary text | neutral-100 / neutral-500 | neutral-800 / neutral-400 |
| `Destructive` / `DestructiveFg` | `--destructive` / `--destructive-foreground` | an irreversible action | `oklch(0.577 0.245 27.325)` / neutral-50 | `oklch(0.704 0.191 22.216)` / neutral-50 |
| `Border` | `--border` | outlines of inputs, dividers, hairlines | neutral-200 | white at 10% |
| `Input` | — | the surface a field paints over whatever it sits on, Nova's `bg-transparent dark:bg-input/30` | follows `InputBorder`, at the style's light opacity: clear under Nova | follows `InputBorder`, at 30% |
| `InputBorder` | `--input` | input outlines | follows `Border` | white at 15% |
| `Accent` / `AccentFg` | `--accent` / `--accent-foreground` | the highlighted row or button under the pointer, and its text | follow `Muted` / `Fg` | same |
| `Ring` | `--ring` | the focus halo, deliberately not `Primary` | neutral-400 | neutral-500 |
| `Selection` | — | selected text | follows `Primary`, at 25% over `Bg` | same |
| `Scrim` | — | dims the window behind a modal | 10% black | same |

The sidebar uses separate `Sidebar`/`SidebarFg`, `SidebarPrimary`/
`SidebarPrimaryFg`, `SidebarAccent`/`SidebarAccentFg`, `SidebarBorder`, and
`SidebarRing` tokens. `Sidebar` is near-white in light and neutral-900 in dark;
the rest follow the matching page tokens. Inside a `Sidebar`, its children
see these in place of the page's.

`Input` is translucent: it tints whatever is behind a field rather than
replacing it, so paint it over the surface, not instead of it, and expect a
light Nova field to show the card or page it sits on.

`Chart` contains five series colors. The stock themes and every preset carry
their palette's; a theme that leaves them unset falls back to `Primary`. `Chat` controls bubble, attachment, and questionnaire
geometry; see [Theme presets](#theme-presets) and [Chat components](chat.md).

### Elevation

Three shadows, in the order a surface rises off the page. They are
`ShadowStyle{Offset, Blur, Spread, Color}` and cost no layout space.

| Token | For | Default |
| --- | --- | --- |
| `CardShadow` | raised tab and custom shadowed variants | `0 1px`, blur 2, 6% black |
| `PanelShadow` | menus, select and combobox lists, popovers, hover cards and date pickers: shadcn's `shadow-md` | `0 4px`, blur 6, spread −1, 10% black |
| `PanelContact` | the tight second layer drawn with `PanelShadow` | `0 2px`, blur 4, spread −2, 10% black |
| `OverlayShadow` | sheets, toasts and submenus: shadcn's `shadow-lg` | `0 10px`, blur 15, spread −3, 10% black |
| `OverlayContact` | the tight second layer drawn with `OverlayShadow` | `0 4px`, blur 6, spread −4, 10% black |

### Size and space

| Token | For | Default |
| --- | --- | --- |
| `Radius` | buttons, inputs and boxes that ask for one | 10 |
| `RadiusXs` | chips, keys and the smallest insets | follows `Radius` × 0.6 |
| `RadiusSm` | rows and pills inside a rounded container | follows `Radius` × 0.8 |
| `RadiusLg` | cards and dialogs | follows `Radius` × 1.4 |
| `RadiusXl` | toasts | follows `Radius` × 1.8 |
| `CornerShape` | the curve every radius is drawn along: `ggui.CornerRound`, or `ggui.CornerSquircle` for a superellipse's softer corner | `ggui.CornerRound` |
| `Space` | the unit every gap and padding is a multiple of | 8 |
| `BorderWidth` | the line `Box.Border` and the controls draw | 1 |
| `ControlSize` | a checkbox or radio glyph; switch and slider geometry scales with it | 16 |
| `ControlGap` | between a glyph and its label | 8 |
| `IconSize` | chevrons, checks and other icons inside a control | 16 |
| `MenuWidth` | a dropdown panel, which does not stretch | 224 |

### Padding

Each is an `EdgeInsets`, built with the CSS shorthand `Insets` takes.

| Token | Inside | Default |
| --- | --- | --- |
| `ButtonPad` | a button | `6 10` |
| `FieldPad` | a text field, select or other input | `6 10` |
| `ItemPad` | one row of a list or menu | `4 6` |
| `CardPad` | a card, dialog or sheet | `16` |
| `PanelPad` | a popup panel, around its items | `4` |
| `TabPad` | one tab label | `3 8` |

### Motion and state

| Token | For | Default |
| --- | --- | --- |
| `MotionFast` | hover and control transitions | 150ms |
| `MotionSlow` | disclosures and sheets | 200ms |
| `MotionOverlay` | dialogs and popups | 100ms |
| `MotionDrawer` | a drawer sliding in or out | 450ms |
| `TooltipDelay` | opening delay before a tooltip appears (`time.Duration`) | 0 |
| `Ease` | the curve control transitions run on, a `theme.Curve` | `cubic-bezier(0.4, 0, 0.2, 1)` |
| `HoverMix` | how far a color moves toward `Fg` under the pointer | 0.06 |
| `PressMix` | how far it moves toward `Fg` while pressed | 0.08 |
| `DisabledMix` | how much opacity a disabled control loses | 0.5 |
| `RingAlpha` | the opacity of a field's focus halo and of a warning ring | 0.5 |

Every control draws its states with these, through `t.Hovered(c)`,
`t.Pressed(c)`, `t.Disabled(c)` and `t.Halo(ring)`, so a control of your own
can match the built-in ones rather than inventing its own greys.

### Text

`Text` is the base every piece of text inherits; the others are merged onto
it. See [Local styles](#local-styles) for how the merge resolves.

| Token | For | Default |
| --- | --- | --- |
| `Text` | everything; its `Color` follows `Fg` | 14px, line height 1.4 |
| `Title` | page headings, `ui.Title` | 24px semibold |
| `Heading` | dialog, sheet and card titles, `ui.Heading` | 16px medium, line height 22px (a dialog's title is set at 16px, a sheet's and an alert dialog's at 24px) |
| `Label` | the labels of buttons, tabs, badges and accordion headers | medium weight |
| `Caption` | small secondary text, `ui.Caption`; its `Color` follows `MutedFg` | 12px |
| `Mono` | code, `ui.Mono` | the platform's monospaced font, `ggui.DefaultMonoFont()` |

## Deriving a theme

Start from a base theme and edit a copy of its `theme.Tokens`. The result
is a new immutable `*theme.Theme`. Import `github.com/ironpark/ggui/layout`
for explicit lengths.

```go
func brandTheme() *theme.Theme {
    base := theme.Default()
    return base.Derive(func(t *theme.Tokens) {
        t.Primary = color.RGBA{0x2f, 0x6f, 0xed, 0xff}
        t.PrimaryFg = color.White
        t.Ring = t.Primary
        t.Radius = layout.Px(4)
    })
}
```

Some tokens **follow** others, as the tables mark: `PrimaryHover` and
`Selection` follow `Primary`, the foregrounds follow `Fg`, `RadiusXs`,
`RadiusSm`, `RadiusLg` and `RadiusXl` follow `Radius`, and so on. A token follows its source until you
set it, so above the hover color, the text selection and the smaller and
larger radii all move with the brand without being named. Setting a follower
pins it: `t.PrimaryHover = darker` keeps `darker` whatever `Primary` becomes.
A preset sets its whole palette and its radii, so on a preset only the tokens
shadcn has no variable for, such as `PrimaryHover`, `Selection` and `Input`,
follow.

Use `theme.New(tokens)` to build a theme from scratch or `base.Tokens()`
to get an editable copy. For size and radius tokens, `layout.Auto` follows
defaults and `layout.Px(0)` pins an explicit zero. Compare themes structurally
with `a.Equal(b)`.

Changing `Text.Font` alone reaches every piece of text in the app, headings
and captions included, because those are deltas merged onto it.

## Porting a shadcn/ui theme

`theme.FromCSS` reads the CSS that shadcn/ui's theme editor, tweakcn and
similar generators export, as it is:

```go
//go:embed theme.css
var themeCSS string

light, dark, err := theme.FromCSS(themeCSS)
if err != nil {
	log.Fatal(err)
}
return theme.Provide(ggui.Map(isDark, func(on bool) *theme.Theme {
    if on { return dark }
    return light
}), page)
```

It lays the `:root` block over `Default` and the `.dark` block over `Dark`.
As in a browser, `.dark` inherits whatever it leaves out from `:root`. Blocks
may sit inside `@layer`, other rules such as `@theme inline` are skipped, and
a value may be `var()` of another variable. Each color variable sets the
token the color table names, with `--input` setting `InputBorder`. `--radius`
sets the Base UI Nova radii: `Radius` equals the variable for `rounded-lg`
controls, and `RadiusXs`, `RadiusSm`, `RadiusLg` and `RadiusXl` are 0.6, 0.8,
1.4 and 1.8 times it.
A color variable with no token of its own, such as the `--warning` or
`--success` shadcn leaves to the app, is kept as a token of your own (below)
under `theme.CSSColor(name)`:

```go
widget.Text("Low disk space").Color(theme.Var("warning"))
warning, ok := theme.Of(lc.Env()).Get(theme.CSSColor("warning")) // in a widget's Layout
```

A color of the app's own set in Go is declared once, as the token widgets
paint with, and `SetColor` gives each theme its value for it:

```go
var Warning = theme.Var("warning").Or(theme.Destructive) // the fallback under a theme without one

light = light.SetColor(Warning, color.RGBA{0xb4, 0x53, 0x09, 0xff})
dark = dark.SetColor(Warning, color.RGBA{0xfb, 0xbf, 0x24, 0xff})
widget.Text("Low disk space").Color(Warning)
```

`theme.ChartColor(i)` is the theme's chart color for series `i`, the five
of `Theme.Chart` taken round: what a legend, a meter or a row's swatch
outside a chart uses to match one.

`--font-sans` sets `Text.Font`, `--font-heading` sets `Title.Font` and
`Heading.Font`, and `--font-mono` sets `Mono.Font`, each resolved through
`theme.RegisterFont` to the first registered family in its list. Unregistered
font families and other variables are ignored.

`t.ApplyCSS(decls)` lays one block's declarations over a theme you already
have, and `theme.ParseColor(s)` reads a single value. Both accept hex,
`rgb()`, `hsl()` and `oklch()` in either syntax, and shadcn v3's bare HSL
channels such as `222.2 84% 4.9%`.

```go
t, err := theme.Default().ApplyCSS(`--primary: oklch(0.546 0.245 262.881); --radius: 0.5rem;`)
```

shadcn derives hover states in CSS, and ggui has tokens for them that follow
`Primary` the same way, so a ported theme needs nothing more.

## Tokens of your own

A theme carries tokens the framework never looks at, so a control set or a
brand can travel with it rather than beside it. `Set` returns a copy, so a
theme can be derived from another without disturbing it:

```go
var BrandGradient = ggui.NewEnvKey[color.Color]("brand gradient")

t = t.Set(BrandGradient, gradient)
if c, ok := t.Get(BrandGradient); ok {
	// ...
}
```

Prefer a theme token over `Provide` when the value belongs to the *look* and
should change when the theme does; prefer `Provide` when it belongs to one
subtree, like a form's disabled state.

## Switching themes

| Call | Does |
| --- | --- |
| `theme.Provide(src, child)` | Follow a `ggui.Readable[*theme.Theme]` at layout time. |
| `theme.ProvideStatic(t, child)` | Apply a fixed `*theme.Theme`. |
| `theme.Override(fn, child)` | Derive from the inherited theme with a `func(*theme.Tokens)`. |
| `theme.Of(env)` | Read the inherited immutable `theme.Theme` value. |
| `theme.From(env)` | Obtain a separate `*theme.Theme` copy. |

Inside a derivation, `theme.Of(r.Env())` reads the theme of the subtree
using the result. In a custom node use `lc.Env()` or `pc.Env()`.

Wrap the root widget to switch the whole tree. The zero preset supplies
the default light and dark palettes.

```go
dark := ggui.State(false)
return theme.Provide(ggui.Map(dark, theme.Preset{}.For),
    ui.Switch(dark, "Dark mode"))
```

## Styling a custom widget

Read the inherited theme at layout time. A custom node can also read it
during paint with `theme.Of(pc.Env())`.

```go
func (w *MyNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
    t := theme.Of(lc.Env())
    w.pad = t.ItemPad
    return c.Constrain(w.preferredSize())
}
```

Two things worth matching when you draw:

- Use the token pairs. A surface and its foreground go together, so the
  control stays legible when someone swaps the palette.
- Draw states with `t.Hovered(c)`, `t.Pressed(c)`, `t.Disabled(c)` and
  `t.Halo(ring)` rather than picking greys, so your control ages with the
  theme. `theme.Mix(a, b, amount)` and `theme.Fade(c, alpha)` are the color
  arithmetic underneath.

`theme.Override` is the quick way to restyle part of a page:

```go
theme.Override(func(t *theme.Tokens) {
	t.Primary = danger // PrimaryHover and Selection follow
	t.Radius = layout.Px(0)
}, dangerZone)
```

## Accessibility preferences

Two `Env` keys carry what the user asked for. Provide them above the tree — or
above a subtree, to preview them.

```go
ggui.Provide(ggui.TextScaleKey, 1.5, tree)     // every Text and TextInput grows
ggui.Provide(ggui.ReducedMotionKey, true, tree) // transitions land at once
```

`TextScaleKey` multiplies the resolved size of every `Text` and `widget.TextInput`;
read it with `env.TextScale()`, which is 1 by default.

`ReducedMotionKey` is read through `env.Motion(d)`, which returns `d`
normally and zero when motion is reduced. A widget that animates should ask
for its duration that way rather than reading the theme directly:

```go
w.motion = env.Motion(t.MotionFast)   // zero under reduced motion
```

Transitions then land at once and eased motions jump, without every widget
having to know the preference exists.

The controls move along the theme's `Ease`, Tailwind's default
`transition-timing-function` (and its `ease-in-out`), rather than along the
`EaseOut` that `Canvas.Ease` and `Motion` default to. A widget of your own
joins them with `Canvas.EaseWith`:

```go
k := dst.EaseWith(w.Anchor(r), hoverSlot, target, w.motion, t.Ease.Easing())
```

`theme.Curve` is a `cubic-bezier` as its four numbers, so that themes holding
one still compare with `Equal`; `Easing()` makes its `ggui.Easing` once.

## Theme presets

`theme.Preset` combines the [shadcn/ui semantic color tokens](https://ui.shadcn.com/docs/theming)
with ggui's geometry tokens. Palette data is vendored locally; constructing a
preset never needs a network connection.

```go
preset := theme.Preset{
    Base: theme.BaseNeutral,
    Accent: theme.AccentBlue,
    Style: theme.StyleRhea,
}
return theme.Provide(ggui.Map(dark, func(on bool) *theme.Theme {
    return preset.For(on).Derive(func(t *theme.Tokens) {
        t.Chat.BubbleRadius = 20
        t.Chat.BubblePadding = ggui.Insets(10, 14)
    })
}), page)
```

The zero preset uses Neutral/Nova with no accent override, and `theme.Default()`
and `theme.Dark()` are exactly its light and dark themes: shadcn/ui's base-nova.

| Axis | Presets |
| --- | --- |
| `BaseColor` | Neutral, Stone, Zinc, Mauve, Olive, Mist, Taupe |
| `AccentColor` | Base (no override), Amber, Blue, Cyan, Emerald, Fuchsia, Green, Indigo, Lime, Orange, Pink, Purple, Red, Rose, Sky, Teal, Violet, Yellow |
| `theme.Style` | Nova, Vega, Maia, Lyra, Mira, Luma, Rhea |

`theme.BaseColors()`, `theme.AccentColors()` and `theme.Styles()` return independent slices
for pickers. Unknown enum names panic. An accent changes primary, secondary,
chart and sidebar-primary tokens while preserving the selected base surfaces.
Each style sets the proportions of the radii to `Radius`, the paddings and the
opacity of `Input`: Nova uses tighter corners and spacing; Rhea uses rounder
controls, 24px bubble corners and 16px attachment corners. These are native token mappings for ggui's
components, not CSS execution. `Theme.Chat` controls bubble padding/radius,
attachment radii and questionnaire geometry. Fonts remain caller-configurable
through `Theme.Text.Font` and `Theme.Title.Font`.

The semantic additions are `CardFg`, `PopoverFg`, `Accent`/`AccentFg`,
`InputBorder`, `Chart[5]` and `Sidebar`/`SidebarFg`, `SidebarPrimary`/
`SidebarPrimaryFg`, `SidebarAccent`/`SidebarAccentFg`, `SidebarBorder` and
`SidebarRing`. They preserve the corresponding shadcn roles, including alpha
on dark borders. CSS `--input` maps to `InputBorder`; ggui's existing `Input`
continues to mean the painted input surface. Color values are converted from
OKLCH to sRGB, clipping out-of-gamut channels at the rendering boundary.

`theme.Config` goes further, with the rest of the choices of shadcn/ui's own
builder: `Radius` (none, or a `--radius` of 7.2, 10 or 14 logical pixels),
`MenuAccent` (subtle, or bold rows in the primary color), `MenuColor` (default,
or menus inverted to the dark theme in a light one), `Chart` (follow the
accent, keep the base's, or any accent), body and heading `Font`, and an
`Icons` library. `Config{}` is exactly `Preset{}`. `ui/theme` does not embed
font packs or icon sets automatically: `Config.Font` and `Config.Heading`
require registering those families with `theme.RegisterFont`, `Config.Icons`
requires importing or registering an icon set, and `Config.For` (along with
`Light` and `Dark`) panics if an unregistered font or icon library is requested;
see [Fonts, emoji, and icons](fonts.md). Use `theme.Mode.Dark(system)` to resolve light, dark or system
appearance. See [ui/theme](../ui/theme/README.md) for both.

```go
recipe := theme.Config{
	Preset:     theme.Preset{Base: theme.BaseZinc, Accent: theme.AccentBlue},
	Radius:     theme.RadiusLarge,
	MenuAccent: theme.MenuAccentBold,
}
mode := ggui.State(theme.ModeSystem)
selected := ggui.Combine(mode, ggui.SystemDark(), func(m theme.Mode, system bool) *theme.Theme {
    return recipe.For(m.Dark(system))
})
return theme.Provide(selected, page)
```

The gallery's **Theme presets** preview switches base, accent, style, radius,
menu accent and color, chart color, icon library and mode for the whole
gallery, and the header's dark-mode switch preserves every choice. **Emoji**
demonstrates color glyphs in labels and editable text. Gallery fonts and emoji
assets are embedded, so the same previews run offline in native and WASM builds.

## GPU shadows

`Box.Shadow(styles...)` and `ui.Card(...).Shadow(styles...)` paint outer shadows
before the surface. Multiple styles form layers; calling `.Shadow()` clears them.
For custom drawing, use `canvas.Shadow(rect, cornerRadius, style)`.
A shadow takes its box's corners, each its own with `Box.Corners`, and the
theme's `CornerShape`; a spread grows the radius of a rounded corner and
leaves a square one square, as CSS's `box-shadow` does.

```go
ui.Card(content).Shadow(ggui.ShadowStyle{
    Offset: ggui.Pt(0, 6),
    Blur:   12,
    Spread: 0,
    Color:  color.NRGBA{A: 50},
})
```

All distances are logical pixels and scale with the display. Positive spread
expands the silhouette; negative spread contracts it. Nil or transparent colors
skip rendering. Blur is a smooth feather distance on both sides of the edge;
zero gives a sharp, antialiased shadow. This is a rounded-rectangle distance-field
approximation, not a Gaussian blur of the content or image alpha.

The renderer lazily shares one WGSL shader. Each visible shadow layer
is one quad, with no intermediate textures, blur passes or CPU
rasterization, and shadows drawn one after another share a draw call. Draw bounds are intersected with the target before rendering.
Cost still grows with visible pixel area and overlapping layers.

Shadows do not reserve layout space or create hit regions. Add padding/gaps when
needed; parent clipping and window bounds still clip them. The gallery's Shadows
preview compares subtle, floating and colored treatments. Toast uses this same
renderer, including its existing fade animation.

## Gradients

`Box.Radius(r)` rounds a box's corners and `Box.Corners(ggui.Corners{...})`
rounds each by its own radius, a chat bubble with one tight corner or a sheet
rounded at the top alone; the fill, gradient, border, shadows and `Clip` all
keep to them. See [Rounded corners](rendering.md#rounded-corners).

`Box.Gradient(g)` fills a box with a `Gradient`, over its `Fill` and under its
border, with the box's rounded corners; `Text.Gradient(g)` and `TextSpan.Gradient(g)`
fill monochrome glyphs with the same `Gradient` while keeping color emoji intact.
A gradient is placed relative to the Rect it fills, so one value fits a box or
line of text of any size:

```go
widget.Box(content).Radius(12).Gradient(ggui.LinearGradient(math.Pi/4, ggui.Stops(from, to)...))
widget.Text("Heading").Gradient(ggui.LinearGradientTo(1, 1, ggui.Stops(from, mid, to)...))
widget.Text("Shimmer").Gradient(ggui.LinearGradient(0, ggui.Stops(dim, shine, dim)...).Repeat(100).Offset(phase))
widget.Box().Size(64, 64).Gradient(ggui.RadialGradient(ggui.Stops(glow, transparent)...).Center(0.5, 0.3))
widget.Box().Size(48, 48).Radius(24).Gradient(ggui.SweepGradient(ggui.Stops(red, green, blue, red)...))
```

`LinearGradient(angle, stops...)` runs at `angle` radians clockwise from
pointing right, far enough that its ends reach the corners, as CSS's does.
`LinearGradientTo(dx, dy, stops...)` picks the angle from the Rect's own
aspect ratio (`atan2(dy*W, dx*H)`), as CSS's `to bottom right` (`1, 1`) does,
so the first and last stops land on opposite corners and the midpoint line
runs through the other two corners whatever the box's shape. `Repeat(length)`
tiles a linear or radial gradient every `length` logical pixels instead of
stretching once and clamping its end colors; `Offset(px)` shifts it forward
along its direction (or outward from its centre) by `px` logical pixels,
wrapping cleanly with `Repeat` for shimmers and moving bands.
`RadialGradient` reaches half the shorter side until `Radius` says otherwise;
`SweepGradient` turns a full circle from `StartAngle`. `Stops(colors...)`
spaces colors evenly; give `GradientStop{Offset, Color}` values to place them.
Up to 16 stops are drawn, colors blend premultiplied, and stops may be theme
tokens, resolved at layout. For custom drawing use `dst.FillGradientRect`,
`dst.FillGradientRoundRect` and `dst.FillGradientPath`; a custom widget that
takes a `Gradient` resolves its tokens with `g.Resolve(env)` in `Layout`, as
it does a color's with `ResolveColor`, and `g.Themed()` reports whether it
holds any, for a setter that must ask for a layout when one comes or goes.

## Component appearance

The control set follows the visual hierarchy of [shadcn/ui's semantic theme
colors](https://ui.shadcn.com/docs/theming), [segmented tabs](https://ui.shadcn.com/docs/components/tabs)
and [cards](https://ui.shadcn.com/docs/components/card), adapted to native drawing
and ggui's existing APIs.

| Element | Appearance and configuration |
| --- | --- |
| Buttons | Primary by default, with 80% hover opacity. Outline and ghost use muted hover surfaces; destructive uses a subtle red surface and red text. Text/icon sizes are 24/28/32/36px; `Pad(...)` and `Radius(...)` override the defaults. |
| Focus | Controls use a separate, softer focus color. Text fields add an outer halo while editing. |
| Tabs | A muted rounded strip with an animated raised selection; `.Line()` opts into the underline treatment. Reduced-motion settings still apply. |
| Cards and floating panels | Cards have a foreground/10 outline without a default shadow. Menus retain panel shadows; dialogs and sheets cast `OverlayShadow`, and dialogs take the larger radius. Modal backdrops blur and dim content. |
| Labels and notices | Field labels use the body size; help text remains smaller. Alerts use body-size descriptions and tighter title spacing. |
| Badges and calendar | Badges default to Primary; `.Secondary()`, `.Outline()`, `.Ghost()`, `.Link()` and `.Destructive()` select other looks. Calendar month navigation uses ghost buttons with contrasting selected-date text. |
| Menus, selects and dialogs | A highlighted item turns `Accent` with an `AccentFg` label. Floating surfaces draw their text in `PopoverFg`; dialog and sheet titles use the `Heading` style. |

These choices follow a brand by changing the theme rather than the widgets.
The controls read ordinary `Theme` fields, and a test checks that every one
of them is read by some control. Start with a default or preset and override
just the fields you need. `Card(...)` also takes `Fill`, `Border`, `Radius`,
`Pad` and `Shadow` for one card.

```go
t := theme.Default().Derive(func(t *theme.Tokens) {
    t.Ring = color.NRGBA{R: 140, G: 165, B: 230, A: 255}
    t.PanelShadow = ggui.ShadowStyle{Offset: ggui.Pt(0, 4), Blur: 12, Color: color.NRGBA{A: 45}}
    t.CardShadow = ggui.ShadowStyle{}
})
return theme.ProvideStatic(t, page)
```

Controls keep the arrow cursor, and links the hand, as a desktop's do. A
theme for a design that shows the hand over everything that can be pressed,
as many sites do, says so:

```go
t = t.Set(ui.ControlCursorKey, ggui.CursorShapePointer)
```

## Component variants

A button or badge variant is a `ui.Variant`: a named look worked out from the
theme at layout. The built-in ones are package variables, such as
`ui.ButtonOutline`, `ui.ButtonSmall` and `ui.BadgeDestructive`. A variant can
be changed for everything drawn with it under a theme, the way editing the
`cva` call in a copied shadcn component does:

```go
t := theme.Default()
t = ui.ButtonPrimary.Restyle(t, func(t *theme.Theme) ui.ButtonStyle {
	s := ui.ButtonPrimary.Base(t) // the built-in look, to change
	s.Shadow = false
	return s
})
return theme.ProvideStatic(t, page)
```

`Base` is the variant's own look under a theme, whatever `Restyle` did; a
restyle that starts from it changes the original rather than replacing it.
The restyle travels with the theme, so `theme.Provide` and `theme.ProvideStatic` carry it
too.

`ui.NewVariant` makes a variant of your own, used with `.Variant(v)`:

```go
var ButtonBrand = ui.NewVariant("brand", func(t *theme.Theme) ui.ButtonStyle {
	return ui.ButtonStyle{Fill: brand, Hover: t.Hovered(brand), Label: color.White, Shadow: true}
})

ui.Button("Upgrade", upgrade).Variant(ButtonBrand)
```

| Type | Built-in variants | Fields |
| --- | --- | --- |
| `ui.ButtonVariant` | `ButtonPrimary`, `ButtonOutline`, `ButtonSecondary`, `ButtonGhost`, `ButtonDestructive`, `ButtonLink` | `Fill`, `Hover`, `Label`, `HoverLabel`, `Border`, `FocusBorder`, `Ring`, `Shadow`, `Underline` |
| `ui.ButtonSizeVariant` | `ButtonDefault`, `ButtonExtraSmall`, `ButtonSmall`, `ButtonLarge`, `ButtonIcon`, `ButtonIconExtraSmall`, `ButtonIconSmall`, `ButtonIconLarge` | `Pad`, `Square`, `Height`, `TextSize`, `LineHeight`, `Radius`, `Gap`, `IconSize`, `IconPad` |
| `ui.BadgeVariant` | `BadgeSecondary`, `BadgePrimary`, `BadgeOutline`, `BadgeGhost`, `BadgeLink`, `BadgeDestructive` | `Fill`, `Label`, `Border`, `HoverFill`, `HoverLabel`, `Underline`, `LinkFill`, `LinkLabel` |

## Menu and tooltip styles

Menus and tooltips have more to decide than the shared tokens say: the room
in a row, whether separators run from edge to edge, how a check is drawn,
whether a tip is the inverse of the page. A theme carries those as a
`ui.MenuStyle` and a `ui.TooltipStyle`; a field left at zero keeps the
look of the control set.

```go
t := theme.Dark()
t = t.Set(ui.MenuStyleKey, ui.MenuStyle{
	RowPad:         ggui.Insets(8),
	RowRadius:      layout.Px(2),
	IconSize:       layout.Px(20),
	InsetSeparator: true,
	Marks:          ui.MenuMarksControl, // a box or a circle on every checkable row
})
t = t.Set(ui.TooltipStyleKey, ui.TooltipStyle{
	Fill:   t.Popover,
	Text:   ggui.TextStyle{Size: 14, Color: t.PopoverFg},
	Border: t.Border,
	Pad:    ggui.Insets(8, 12),
	Gap:    layout.Px(11),
	Arrow:  layout.Px(8),
})
return theme.ProvideStatic(t, page)
```

A `TooltipStyle`'s `Motion` says how its tips come and go: a
`*ui.TooltipMotion` with a `Duration`, an `Easing`, and `InPlace` for tips
that grow where they stand instead of travelling a few pixels. Keep one
pointer for all your themes, since styles are compared by it.

`MenuStyle` is read by `Menu`, `ContextMenu`, `Menubar` and their submenus,
not by the lists of a `Select`, a `Combobox` or a `Command`.
A menu taller than its room scrolls, with its bar beside the rows: `Bar` is
that bar, and what it leaves unset is as in the bar around the menu. `Edge`
and `SpareHeight` are how far menus keep from the window's edges and how much
of its height they leave free.

Menus normally use the surrounding theme. `theme.MenuColorInverted` gives
a light theme the recipe's dark menu palette. It has no effect on a dark
theme. `Theme.Set` and `SetColor` for a custom `theme.Var` update both the
page and its menus. Setting a built-in color such as `theme.Primary` with
`SetColor` leaves a separate menu palette intact.

Use `WithMenu` to give menus their own colors, even without inversion. It
passes a copy of the current menu theme to the callback and keeps a resolved
copy of the result. Call it last when overriding a shared token, since a
later `Set` or custom `SetColor` replaces the menu value too.

```go
warning := theme.Var("warning")
t := theme.Config{MenuColor: theme.MenuColorInverted}.Light()
t = t.SetColor(warning, color.RGBA{0xb4, 0x53, 0x09, 0xff})
t = t.WithMenu(func(m *theme.Theme) *theme.Theme {
	return m.SetColor(warning, color.RGBA{0xfd, 0xba, 0x74, 0xff})
})
```

## Applying styles and a theme switch

Styling has three layers: a widget's own setters, values inherited through the
`Env`, and the theme's tokens. A widget's setters win over what it inherited,
and inheritance is resolved at layout time, so a theme swap reaches widgets
built long before it.

```go
widget.Text("Heading").Style(t.Title).Color(brand)        // local
widget.Styled(page).Color(theme.MutedFg).Size(12)         // inherited
return theme.Provide(ggui.Map(dark, theme.Preset{}.For), page)
```

Use `ui.ThemeSwitch(dark)` for a compact day/night control: the large sun thumb turns into
a softly shaded full moon, with clouds fading into stars. `true` means dark
mode. Map the same signal to a theme as above to apply the theme. The
control supports `.Name("Appearance")`, `.OnChange(fn)`, `.Disabled(v)`, and
`.BindDisabled(reader)`, plus Space/Enter and reduced-motion preferences.

## Where it lives

| Concern | File |
| --- | --- |
| `TextStyle`, `Env`, typed environment values | [environment.go](../environment.go) |
| Root environment, editor/scrollbar styles, spacing and background | [environment.go](../environment.go) |
| Theme tokens, followers, defaults, presets and application | [ui/theme/](../ui/theme/) |
| Reading shadcn/ui CSS | [ui/theme/css.go](../ui/theme/css.go) |
| Color tokens, `EnvColor` | [ui/theme/tokens.go](../ui/theme/tokens.go), [environment.go](../environment.go) |
| `Variant`, `Restyle` | [ui/variant.go](../ui/variant.go) |
| `widget.Text`, `widget.Styled` | [widget/text.go](../widget/text.go) |
| `Provide`, `WithEnv` | [environment.go](../environment.go) |
| `ui.Title`, `ui.Heading`, `ui.Caption`, `ui.Mono` | [ui/text.go](../ui/text.go) |
| Shadows | [paint_effects.go](../paint_effects.go) |
| Motion and transitions | [anim.go](../anim.go), [timeline.go](../timeline.go), [widget/transition.go](../widget/transition.go) |
| The controls that consume the tokens | [ui/](../ui/) |

See [Documentation](README.md) for the rest of the framework, and
[Animation](animation.md#animation) for the values that move over time.
