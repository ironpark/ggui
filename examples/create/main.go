// Command create is a native theme playground inspired by ui.shadcn.com/create.
// It keeps the neutral editor separate from the live theme in its preview.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"log"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/fonts/geist"
	"github.com/ironpark/ggui/fonts/gofont"
	"github.com/ironpark/ggui/fonts/inter"
	_ "github.com/ironpark/ggui/inspect/panel"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/icons/lucideset"
	_ "github.com/ironpark/ggui/ui/icons/tablerset" // offered as a library; linking registers it
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func init() {
	theme.RegisterFont("Inter", inter.Font)
	theme.RegisterFont("Geist", geist.Font)
	theme.RegisterFont("Geist Mono", geist.Mono)
	theme.RegisterFont("Go", gofont.Font)
	theme.RegisterFont("Go Mono", gofont.Mono)
}

// customization is everything the playground edits: the recipe, which
// carries the icon library and the menu accent, and the appearance the
// preview is drawn in.
type customization struct {
	Theme theme.Config
	Mode  theme.Mode
}

func defaults() customization {
	return customization{Theme: theme.Config{Preset: theme.Preset{Base: theme.BaseNeutral, Style: theme.StyleNova}, Font: theme.FontInter, Heading: theme.FontInter, Icons: theme.IconsLucide}, Mode: theme.ModeDark}
}

// iconChoices are the libraries of the Icon library tile.
func iconChoices() []theme.IconLibrary {
	return []theme.IconLibrary{theme.IconsLucide, theme.IconsTabler}
}

// dark reports whether the preview is drawn dark, following the desktop in
// System mode.
func (s customization) dark(system bool) bool { return s.Mode.Dark(system) }

type model struct {
	locked                             *ggui.StateValue[[lockCount]bool]
	example                            *ggui.StateValue[string]
	specimens                          ggui.Widget
	settings                           *ggui.StateValue[customization]
	status                             *ggui.StateValue[string]
	codeOpen, settingsOpen, presetOpen *ggui.StateValue[bool]
	presetText, presetError            *ggui.StateValue[string]
	preview                            *previewModel
	panel                              ggui.Widget
	codeDialog, presetDialog           ui.DialogOverlay
	settingsSheet                      ui.SheetOverlay
	source                             ggui.Readable[string]
}

func newModel() *model {
	m := &model{
		locked:  ggui.State([lockCount]bool{}),
		example: ggui.State("01"), specimens: newSpecimens(),
		settings: ggui.State(defaults()), status: ggui.State("Changes appear instantly."),
		codeOpen: ggui.State(false), settingsOpen: ggui.State(false), presetOpen: ggui.State(false),
		presetText: ggui.State(""), presetError: ggui.State(""), preview: newPreview(),
	}
	m.source = m.settings.Map(sourceCode)
	m.panel = m.customizer()
	m.settingsSheet = ui.Sheet(ui.SheetRight, m.panel).Title("Customize").Extent(292)
	m.codeDialog = ui.Dialog("Your theme is ready", widget.Column(
		ui.Caption("Use this theme in any GGUI application."),
		ui.CodeBlockOf(m.source).Language("go").LineNumbers(true).Height(340),
		ui.CaptionOf(m.status).Role(ggui.RoleStatus),
		widget.Row(ui.Button("Copy Go code", func(ggui.UI) { m.copyCode() }), ui.Button("Done", ggui.SetTo(m.codeOpen, false)).Outline()).Gap(8),
	).Gap(16).Stretch()).Width(680)
	m.presetDialog = ui.Dialog("Open preset", widget.Column(
		ui.Caption("Paste a preset copied from this playground."),
		ui.TextField(m.presetText).Name("Preset JSON").Multiline().Lines(8),
		ui.CaptionOf(m.presetError),
		widget.Row(ui.Button("Apply preset", func(ggui.UI) { m.importPreset() }), ui.Button("Cancel", ggui.SetTo(m.presetOpen, false)).Outline()).Gap(8),
	).Gap(12).Stretch()).Width(560)
	return m
}

func title[T ~string](v T) string {
	s := string(v)
	if s == "" {
		return "Default"
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func fontTitle(v theme.FontFamily) string {
	switch v {
	case theme.FontInter:
		return "Inter"
	case theme.FontGeist:
		return "Geist"
	case theme.FontGeistMono:
		return "Geist Mono"
	case theme.FontSans:
		return "Go Sans"
	case theme.FontMono:
		return "Go Mono"
	default:
		return "System default"
	}
}

func accentTitle(v theme.AccentColor) string {
	if v == theme.AccentBase {
		return "Neutral"
	}
	return title(v)
}

// chartTitle names a chart color: the zero choice follows the theme's
// accent, and the base's own is named as shadcn names it.
func chartTitle(v theme.AccentColor) string {
	switch v {
	case theme.AccentBase:
		return "Same as theme"
	case theme.ChartBase:
		return "Neutral"
	}
	return title(v)
}

func (m *model) customizer() ggui.Widget {
	base := m.settings.Field(func(s *customization) *theme.BaseColor { return &s.Theme.Preset.Base })
	accent := m.settings.Field(func(s *customization) *theme.AccentColor { return &s.Theme.Preset.Accent })
	style := m.settings.Field(func(s *customization) *theme.Style { return &s.Theme.Preset.Style })
	chart := m.settings.Field(func(s *customization) *theme.AccentColor { return &s.Theme.Chart })
	radius := m.settings.Field(func(s *customization) *theme.Radius { return &s.Theme.Radius })
	font := m.settings.Field(func(s *customization) *theme.FontFamily { return &s.Theme.Font })
	heading := m.settings.Field(func(s *customization) *theme.FontFamily { return &s.Theme.Heading })
	iconSet := m.settings.Field(func(s *customization) *theme.IconLibrary { return &s.Theme.Icons })
	menuAccent := m.settings.Field(func(s *customization) *theme.MenuAccent { return &s.Theme.MenuAccent })
	group := func(children ...ggui.Widget) ggui.Widget {
		return widget.Padding(widget.Column(children...).Gap(12).Stretch(), 12)
	}
	fields := widget.Column(
		group(
			choice(m, lockStyle, "Style", style, theme.Styles(), func(v theme.Style) string {
				if v == "" {
					return "Nova"
				}
				return title(v)
			}),
		), ui.Divider(), group(
			choice(m, lockBase, "Base color", base, theme.BaseColors(), func(v theme.BaseColor) string {
				if v == "" {
					return "Neutral"
				}
				return title(v)
			}),
			choice(m, lockAccent, "Theme", accent, theme.AccentColors(), accentTitle),
			choice(m, lockChart, "Chart color", chart, theme.ChartColors(), chartTitle),
		), ui.Divider(), group(
			choice(m, lockHeading, "Heading", heading, theme.Fonts(), fontTitle),
			choice(m, lockFont, "Font", font, theme.Fonts(), fontTitle),
		), ui.Divider(), group(
			choice(m, lockIcons, "Icon library", iconSet, iconChoices(), title[theme.IconLibrary]),
			choice(m, lockRadius, "Radius", radius, theme.RadiusOptions(), title[theme.Radius]),
			choice(m, lockMenu, "Menu accent", menuAccent, theme.MenuAccents(), func(v theme.MenuAccent) string {
				if v == theme.MenuAccentSubtle {
					return "Subtle"
				}
				return title(v)
			}),
		),
	).Gap(0).Stretch()
	menu := ui.MenuWith(widget.Row(widget.Text("Menu"), widget.Spacer(), menuMark()).Gap(12),
		ui.MenuItem("Reset", func(ggui.UI) { m.reset() }),
		ui.MenuItem("Shuffle", func(ggui.UI) { m.shuffle() }),
		ui.MenuItem("Light", func(ggui.UI) { m.setMode(theme.ModeLight) }),
		ui.MenuItem("Dark", func(ggui.UI) { m.setMode(theme.ModeDark) }),
		ui.MenuItem("System", func(ggui.UI) { m.setMode(theme.ModeSystem) }),
		ui.MenuSeparator(),
		ui.MenuItem("Open preset", func(ggui.UI) { m.openPreset() }),
		ui.MenuItem("Copy preset", func(ggui.UI) { m.copyPreset() }),
		ui.MenuItem("Get Code", ggui.SetTo(m.codeOpen, true)),
	).Name("Menu").Width(224)
	return widget.Column(
		widget.Padding(menu, 12), ui.Divider(),
		widget.Expanded(widget.Scroll(fields).Key("settings-scroll")),
		ui.Divider(),
		widget.Padding(widget.Column(
			ui.Button("Copy preset", func(ggui.UI) { m.copyPreset() }).Outline(),
			ui.Button("Open Preset", func(ggui.UI) { m.openPreset() }).Name("Open preset").Outline(),
			ui.Button("Shuffle", func(ggui.UI) { m.shuffle() }).Outline(),
		).Gap(8).Stretch(), 12), ui.Divider(),
		widget.Padding(widget.Column(ui.Button("Get Code", ggui.SetTo(m.codeOpen, true))).Stretch(), 12),
	).Gap(0).Stretch()
}

func icon(role icons.Role) *icons.Widget {
	return icons.Placeholder(role).Fallback(lucideset.Set()).Size(16)
}

func (m *model) reset() {
	ggui.RunAction(func(u ggui.UI) {
		u.Set(m.settings, defaults())
		u.Set(m.locked, [lockCount]bool{})
		u.Set(m.status, "Default theme restored.")
	})
}

// toggleAppearance flips the preview between light and dark, leaving
// System mode for the opposite of what the desktop shows.
func (m *model) toggleAppearance() {
	ggui.RunAction(func(u ggui.UI) {
		if u.Peek(m.settings).dark(u.Peek(ggui.SystemDark())) {
			m.setMode(theme.ModeLight)
		} else {
			m.setMode(theme.ModeDark)
		}
	})
}

func (m *model) setMode(mode theme.Mode) {
	ggui.RunAction(func(u ggui.UI) {
		s := u.Peek(m.settings)
		s.Mode = mode
		u.Set(m.settings, s)
	})
}

func randomItem[T any](items []T) T { return items[rand.IntN(len(items))] }

func (m *model) shuffle() {
	ggui.RunAction(func(u ggui.UI) {
		s := u.Peek(m.settings)
		locks := u.Peek(m.locked)
		if !locks[lockBase] {
			s.Theme.Preset.Base = randomItem(theme.BaseColors())
		}
		if !locks[lockAccent] {
			s.Theme.Preset.Accent = randomItem(theme.AccentColors())
		}
		if !locks[lockStyle] {
			s.Theme.Preset.Style = randomItem(theme.Styles())
		}
		if !locks[lockChart] {
			s.Theme.Chart = randomItem(theme.ChartColors())
		}
		if !locks[lockRadius] {
			s.Theme.Radius = randomItem(theme.RadiusOptions())
		}
		if !locks[lockHeading] {
			s.Theme.Heading = randomItem(theme.Fonts())
		}
		if !locks[lockFont] {
			s.Theme.Font = randomItem(theme.Fonts())
		}
		if !locks[lockIcons] {
			s.Theme.Icons = randomItem(iconChoices())
		}
		if !locks[lockMenu] {
			s.Theme.MenuAccent = randomItem(theme.MenuAccents())
		}
		u.Set(m.settings, s)
		u.Set(m.status, "A new palette. Make it yours.")
	})
}

func (m *model) copyCode() {
	ggui.RunAction(func(u ggui.UI) {
		ggui.CurrentClipboard().Write(u.Peek(m.source))
		u.Set(m.status, "Go code copied.")
	})
}
func (m *model) copyPreset() {
	ggui.RunAction(func(u ggui.UI) {
		// A preset is theme.Config as its Go fields name it.
		data, _ := json.MarshalIndent(u.Peek(m.settings), "", "  ") //nolint:musttag // see above
		ggui.CurrentClipboard().Write(string(data))
		u.Set(m.status, "Preset copied.")
	})
}
func (m *model) openPreset() {
	ggui.RunAction(func(u ggui.UI) { u.Set(m.presetText, ""); u.Set(m.presetError, ""); u.Set(m.presetOpen, true) })
}

func (m *model) importPreset() {
	ggui.RunAction(func(u ggui.UI) {
		var s customization
		decoder := json.NewDecoder(strings.NewReader(u.Peek(m.presetText)))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&s); err != nil { //nolint:musttag // a preset is theme.Config as its Go fields name it
			u.Set(m.presetError, "Invalid preset: "+err.Error())
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			u.Set(m.presetError, "Paste a single JSON preset.")
			return
		}
		if err := validateCustomization(s); err != nil {
			u.Set(m.presetError, "Invalid preset: "+err.Error()+".")
			return
		}
		u.Set(m.settings, s)
		u.Set(m.presetOpen, false)
		u.Set(m.status, "Preset applied.")
	})
}

func validateCustomization(s customization) (err error) {
	if !slices.Contains(iconChoices(), s.Theme.Icons) {
		return errors.New("icon library must be lucide or tabler")
	}
	if !slices.Contains(theme.Modes(), s.Mode) {
		return errors.New("mode must be light, dark or system")
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("invalid theme: %v", r)
		}
	}()
	_ = s.Theme.For(false)
	return nil
}

func fontSetup(fonts ...theme.FontFamily) (imports, registers []string) {
	type spec struct {
		pkg  string
		call string
	}
	specs := map[theme.FontFamily]spec{
		theme.FontSans:      {pkg: "github.com/ironpark/ggui/fonts/gofont", call: `theme.RegisterFont("Go", gofont.Font)`},
		theme.FontMono:      {pkg: "github.com/ironpark/ggui/fonts/gofont", call: `theme.RegisterFont("Go Mono", gofont.Mono)`},
		theme.FontInter:     {pkg: "github.com/ironpark/ggui/fonts/inter", call: `theme.RegisterFont("Inter", inter.Font)`},
		theme.FontGeist:     {pkg: "github.com/ironpark/ggui/fonts/geist", call: `theme.RegisterFont("Geist", geist.Font)`},
		theme.FontGeistMono: {pkg: "github.com/ironpark/ggui/fonts/geist", call: `theme.RegisterFont("Geist Mono", geist.Mono)`},
	}
	for _, f := range fonts {
		sp, ok := specs[f]
		if !ok {
			continue
		}
		if !slices.Contains(imports, sp.pkg) {
			imports = append(imports, sp.pkg)
		}
		if !slices.Contains(registers, sp.call) {
			registers = append(registers, sp.call)
		}
	}
	slices.Sort(imports)
	slices.Sort(registers)
	return imports, registers
}

// sourceCode is a Go file that applies the recipe: it links the icon
// library the recipe names, registers any bundled fonts it uses, and
// applies the theme in the chosen mode.
func sourceCode(s customization) string {
	library := string(s.Theme.Icons)
	recipe := strings.TrimSuffix(s.Theme.GoCode(false), ".For(false)")
	apply := fmt.Sprintf("return theme.ProvideStatic(recipe.%s(), child)", title(s.Mode))
	fontImports, fontRegisters := fontSetup(s.Theme.Font, s.Theme.Heading)
	var imports strings.Builder
	imports.WriteString(` "github.com/ironpark/ggui"` + "\n")
	if s.Mode == theme.ModeSystem {
		apply = "return theme.Provide(ggui.Map(ggui.SystemDark(), recipe.For), child)"
	}
	for _, pkg := range fontImports {
		fmt.Fprintf(&imports, " %q\n", pkg)
	}
	if library != "" {
		fmt.Fprintf(&imports, " _ \"github.com/ironpark/ggui/ui/icons/%sset\"\n", library)
	}
	imports.WriteString(` "github.com/ironpark/ggui/ui/theme"` + "\n")
	var registers strings.Builder
	for _, call := range fontRegisters {
		registers.WriteString(" " + call + "\n")
	}
	code := fmt.Sprintf(`package main

import (
%s)

// Wrap your root widget with applyTheme.
func applyTheme(child ggui.Widget) ggui.Widget {
%s recipe := %s
 %s
}
`, imports.String(), registers.String(), recipe, apply)
	formatted, err := format.Source([]byte(code))
	if err != nil {
		panic(err)
	}
	return string(formatted)
}

type previewSettings struct {
	settings customization
	dark     bool
	example  string
}

func (m *model) build() ggui.Widget {
	return ggui.View(ggui.Derived(func(r ggui.Read) previewSettings {
		s := r.Get(m.settings)
		return previewSettings{s, s.dark(r.Get(ggui.SystemDark())), r.Get(m.example)}
	}), m.page)
}
func (m *model) page(v previewSettings) ggui.Widget {
	s, dark := v.settings, v.dark
	shell := (theme.Config{Font: theme.FontInter}).For(dark)
	selected := s.Theme.For(dark)
	content := m.preview.build()
	if v.example == "02" {
		content = m.specimens
	}
	preview := theme.ProvideStatic(selected, content)
	// The two previews are one joined strip of outline toggles, shadcn's
	// segmented look, on the preview's own surface.
	switches := widget.Padding(ui.ToggleGroup(m.example).Options([]string{"01", "02"}).Outline().Spacing(0).Size(ui.ButtonSmall).Key("preview-mode"), 12)
	previewFrame := widget.Box(widget.Stack(preview, widget.Align(switches).Right().Bottom())).Fill(selected.Bg).Radius(18).Border(1, shell.Border)
	panel := widget.Box(m.panel).Fill(shell.Card).Radius(16).Border(1, shell.Border).Width(208)
	modeRole := icons.Sun
	if !dark {
		modeRole = icons.Moon
	}
	mode := ui.ButtonWith(icon(modeRole), func(ggui.UI) { m.toggleAppearance() }).Ghost().Name("Toggle appearance").Key("toggle-appearance")
	brand := widget.Row(widget.Text("//").Size(24).Weight(ggui.WeightSemibold), widget.Text("ggui").Weight(ggui.WeightSemibold), ui.Caption("/"), widget.Text("Create")).Gap(12)
	getCode := ui.Button("Get Code", ggui.SetTo(m.codeOpen, true))
	wideHeader := widget.Row(brand, widget.Spacer(), ui.CaptionOf(m.status), mode, getCode).Gap(16)
	narrowHeader := widget.Row(widget.Text("ggui / Create").Weight(ggui.WeightSemibold), widget.Spacer(), mode, getCode).Gap(8)
	header := widget.Padding(widget.Responsive(760, wideHeader, narrowHeader), 16, 24)
	body := widget.Responsive(760,
		widget.Row(panel, widget.Expanded(previewFrame)).Gap(24).Stretch(),
		widget.Column(widget.Row(ui.Button("Customize", ggui.SetTo(m.settingsOpen, true)).Outline(), widget.Spacer(), ui.Caption("Live preview")).Gap(8), widget.Expanded(previewFrame)).Gap(12).Stretch(),
	)
	page := widget.Column(header, widget.Expanded(widget.Padding(body, 0, 24, 24, 24))).Gap(0).Stretch()
	settingsOverlay := ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(m.settingsOpen, m.settingsSheet)
		return ggui.Empty()
	})
	return theme.ProvideStatic(shell, ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(m.codeOpen, m.codeDialog)
		b.Present(m.presetOpen, m.presetDialog)
		return widget.Stack(widget.Box(page).Fill(shell.Bg), widget.Responsive(760, widget.EmptyBox(), settingsOverlay))
	}))
}

func main() {
	renderDir := flag.String("render-dir", "", "Render example screenshots and exit")
	flag.Parse()
	if *renderDir != "" {
		if err := render(*renderDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	var m *model
	app := ggui.New(ggui.Config{Title: "ggui · create", Width: 1440, Height: 960, Resizable: true, Inspector: "f1"}, func() ggui.Widget { m = newModel(); return m.build() })
	app.Shortcut("cmd+shift+c", func() { m.copyCode() })
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
