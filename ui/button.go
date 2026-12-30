package ui

import (
	"image/color"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// ButtonStyle is the look of a button variant under a theme.
type ButtonStyle struct {
	Fill, Hover       color.Color // the surface at rest and under the pointer; nil draws none
	Label, HoverLabel color.Color // the label at rest and under the pointer; a nil HoverLabel keeps Label
	Border            color.Color // a line just inside the edge; nil draws none
	Ring              color.Color // the focus ring; nil is the theme's Ring
	FocusBorder       color.Color // the line at the edge while focused; nil is Ring
	Shadow            bool        // rests on the theme's CardShadow
	Underline         bool        // underlines the label under the pointer, as a link does
}

// ButtonVariant is a look for Button.Variant.
type ButtonVariant = Variant[ButtonStyle]

// The button variants of shadcn/ui. Restyle one to change every button
// drawn with it under a theme, or make more with NewVariant.
var (
	// ButtonPrimary is the main action: the Primary surface.
	ButtonPrimary = builtinVariant("primary", func(t *theme.Theme) ButtonStyle {
		return ButtonStyle{Fill: t.Primary, Hover: t.PrimaryHover, Label: t.PrimaryFg}
	})
	// ButtonOutline is a border around the page's background.
	ButtonOutline = builtinVariant("outline", func(t *theme.Theme) ButtonStyle {
		fill, hover, border := t.Bg, t.Muted, t.Border
		if controlkit.IsDark(t.Bg) {
			fill, hover, border = fade(t.InputBorder, .3), fade(t.InputBorder, .5), t.InputBorder
		}
		return ButtonStyle{Fill: fill, Hover: hover, Label: t.Fg, HoverLabel: t.Fg, Border: border}
	})
	// ButtonSecondary is a supporting action on the Secondary surface.
	ButtonSecondary = builtinVariant("secondary", func(t *theme.Theme) ButtonStyle {
		return ButtonStyle{Fill: t.Secondary, Hover: mix(t.Secondary, t.Fg, .05), Label: t.SecondaryFg}
	})
	// ButtonGhost has no surface until the pointer is over it.
	ButtonGhost = builtinVariant("ghost", func(t *theme.Theme) ButtonStyle {
		hover := t.Muted
		if controlkit.IsDark(t.Bg) {
			hover = fade(hover, .5)
		}
		return ButtonStyle{Hover: hover, Label: t.Fg, HoverLabel: t.Fg}
	})
	// ButtonDestructive is an irreversible action: the Destructive surface,
	// toned down on a dark page as shadcn does.
	ButtonDestructive = builtinVariant("destructive", func(t *theme.Theme) ButtonStyle {
		opacity := .1
		if controlkit.IsDark(t.Bg) {
			opacity = .2
		}
		return ButtonStyle{Fill: fade(t.Destructive, opacity), Hover: fade(t.Destructive, opacity+.1), Label: t.Destructive, Ring: destructiveRing(t), FocusBorder: fade(t.Destructive, .4)}
	})
	// ButtonLink is a label in the Primary color, underlined under the
	// pointer.
	ButtonLink = builtinVariant("link", func(t *theme.Theme) ButtonStyle {
		return ButtonStyle{Label: t.Primary, Underline: true}
	})
)

// ButtonSize is the geometry of a button size variant.
type ButtonSize struct {
	Pad        ggui.EdgeInsets
	Height     float64 // minimum height; zero measures the content
	TextSize   float64 // optional label size
	LineHeight float64 // optional label line height
	Square     bool    // as wide as it is tall, for a button holding one icon
	Radius     float64 // corner radius; zero is the theme's Radius, which a ButtonGroup always uses
	Gap        float64 // between an inline icon and the label; zero is three quarters of the theme's Space
	IconSize   float64 // the side of an inline icon; zero is the theme's IconSize
	IconPad    float64 // horizontal padding on a side holding an inline icon; zero keeps Pad's
}

// ButtonSizeVariant is a size for Button.Size.
type ButtonSizeVariant = Variant[ButtonSize]

// The button sizes of shadcn/ui, from the theme's ButtonPad, Text size,
// Space, IconSize and radii.
var (
	ButtonDefault = builtinVariant("default", func(t *theme.Theme) ButtonSize {
		return ButtonSize{Pad: t.ButtonPad, Height: 20 + 2*t.ButtonPad.Top, Gap: t.Space * .75, IconSize: t.IconSize, IconPad: t.ButtonPad.Left - 2}
	})
	ButtonExtraSmall = builtinVariant("xs", func(t *theme.Theme) ButtonSize {
		size := buttonExtraSmall(t)
		size.Pad, size.IconPad = ggui.Insets(t.ButtonPad.Top-2, t.ButtonPad.Left*.8), t.ButtonPad.Left*.8-2
		return size
	})
	ButtonSmall = builtinVariant("sm", func(t *theme.Theme) ButtonSize {
		size := buttonSmall(t)
		size.Pad, size.IconPad = ggui.Insets(t.ButtonPad.Top-2, t.ButtonPad.Left), t.ButtonPad.Left-4
		return size
	})
	ButtonLarge = builtinVariant("lg", func(t *theme.Theme) ButtonSize {
		return ButtonSize{Pad: ggui.Insets(t.ButtonPad.Top+2, t.ButtonPad.Left), Height: 24 + 2*t.ButtonPad.Top, Gap: t.Space * .75, IconSize: t.IconSize, IconPad: t.ButtonPad.Left - 2}
	})
	ButtonIcon = builtinVariant("icon", func(t *theme.Theme) ButtonSize {
		return ButtonSize{Height: 20 + 2*t.ButtonPad.Top, Square: true, Gap: t.Space * .75, IconSize: t.IconSize}
	})
	ButtonIconExtraSmall = builtinVariant("icon-xs", func(t *theme.Theme) ButtonSize {
		size := buttonExtraSmall(t)
		size.Square, size.TextSize, size.LineHeight = true, 0, 0
		return size
	})
	ButtonIconSmall = builtinVariant("icon-sm", func(t *theme.Theme) ButtonSize {
		size := buttonSmall(t)
		size.Square, size.TextSize, size.LineHeight = true, 0, 0
		size.IconSize = t.IconSize // shadcn shrinks the icon of sm, not of icon-sm
		return size
	})
	ButtonIconLarge = builtinVariant("icon-lg", func(t *theme.Theme) ButtonSize {
		return ButtonSize{Height: 24 + 2*t.ButtonPad.Top, Square: true, Gap: t.Space * .75, IconSize: t.IconSize}
	})
)

// buttonExtraSmall is what the xs text and icon sizes share: shadcn's h-6,
// text-xs, gap-1, size-3 icons and rounded-[min(var(--radius-md),10px)].
func buttonExtraSmall(t *theme.Theme) ButtonSize {
	return ButtonSize{
		Height: 12 + 2*t.ButtonPad.Top, TextSize: t.Text.Size * 12 / 14, LineHeight: 16.0 / 12,
		Radius: min(t.RadiusSm, 10), Gap: t.Space / 2, IconSize: t.IconSize * .75,
	}
}

// buttonSmall is what the sm text and icon sizes share: shadcn's h-7,
// text-[0.8rem], gap-1, size-3.5 icons and rounded-[min(var(--radius-md),12px)].
func buttonSmall(t *theme.Theme) ButtonSize {
	return ButtonSize{
		Height: 16 + 2*t.ButtonPad.Top, TextSize: t.Text.Size * 12.8 / 14, LineHeight: 20.0 / 12.8,
		Radius: min(t.RadiusSm, 12), Gap: t.Space / 2, IconSize: t.IconSize * .875,
	}
}

// buttonDefaults lets a container such as InputGroup or Menubar supply default
// styling to descendant ButtonWidgets through Env without mutating them in
// place. Explicit settings on the button itself win unless forceVariant is set.
type buttonDefaults struct {
	variant      *ButtonVariant
	forceVariant bool
	size         *ButtonSizeVariant
	iconSize     *ButtonSizeVariant // override when button has ButtonIcon size
	radius       float64
	hasRadius    bool
	pad          ggui.EdgeInsets
	hasPad       bool
}

var buttonDefaultsKey = ggui.NewEnvKey[buttonDefaults]("button defaults")

// ButtonWidget is a clickable box with a label. Build one with Button.
type ButtonWidget struct {
	widgetseal.Impl
	toggleValue func() bool
	props       property.Owner
	inter       ggui.Interactive
	label       *widget.TextWidget
	box         *widget.BoxWidget
	content     *buttonContent
	onTap       ggui.Action
	env         ggui.Env
	defaultName string
	// defaultWords gives defaultName from the Strings at each layout,
	// for a button whose built-in name is one of their words; nil leaves
	// defaultName as it is.
	defaultWords func(*Strings) string
	variant      *ButtonVariant
	variantSet   bool
	variantSrc   ggui.Source[*ButtonVariant]
	effVariant   *ButtonVariant
	size         *ButtonSizeVariant
	sizeSet      bool
	effSize      *ButtonSizeVariant
	style        ButtonStyle
	padded       bool
	pad          ggui.EdgeInsets
	radius       float64 // set by Radius; negative follows the size and the theme
	corner       float64 // the radius drawn, from the last Layout
	sides        JoinedSides
	selectedProp property.Value[bool] // set by Selected or BindSelected; the current item of a composite control
	expands      func() bool
	opener       ggui.Actor
	value        func() string // optional accessible value for composite triggers
	motion       time.Duration
	theme        *theme.Theme
	chord        ggui.Chord
	chorded      bool
	invalidProp  property.Value[bool] // set by Invalid or BindInvalid
	fieldInvalid bool
}

// buttonInvalidSlot eases the destructive border and halo of an invalid
// button.
var buttonInvalidSlot = ggui.NewSlot[*ggui.Motion]("button invalid")

// Invalid marks the button as holding a choice that failed validation, as
// a date or a file picker's trigger may: a Destructive border and halo
// around any variant, shadcn's aria-invalid. A Toggle takes the border
// where its variant has one, and the Destructive ring while focused.
func (b *ButtonWidget) Invalid(v bool) *ButtonWidget {
	property.Set(&b.props, &b.invalidProp, v)
	return b
}

// BindInvalid follows r for Invalid without a rebuild.
func (b *ButtonWidget) BindInvalid(r ggui.Readable[bool]) *ButtonWidget {
	property.Bind(&b.props, &b.invalidProp, r, "Button.BindInvalid")
	return b
}

// Role sets what the button is to assistive technology and Probe.FindRole,
// for a control drawn as a button that is something else to a screen
// reader: a tab in a strip an app lays out itself, a segment of a
// segmented control, an item of a menu-like list. Its look and its pointer
// and keyboard handling stay a Button's. An empty role is RoleButton.
//
// A tab, option, row or tree item also reports a selected state; see
// Selected, and it takes the Select action as well as Press.
//
//	ui.Button("Logs", pick).Ghost().Role(ggui.RoleTab).BindSelected(onLogs)
func (b *ButtonWidget) Role(r ggui.Role) *ButtonWidget {
	defer property.Watch(&b.props, &b.inter.Role)()
	if r == "" {
		r = ggui.RoleButton
	}
	b.inter.Role = r
	return b
}

// Selected reports the button as the selected item of the control it is
// part of, such as the current tab of a strip built with Role. It is a
// semantic state only and does not change how the button is drawn; pick a
// variant for that. A selected button takes the Select action as well as
// Press. Detaches any BindSelected source.
func (b *ButtonWidget) Selected(v bool) *ButtonWidget {
	property.Set(&b.props, &b.selectedProp, v)
	return b
}

// BindSelected follows r for Selected without a rebuild.
func (b *ButtonWidget) BindSelected(r ggui.Readable[bool]) *ButtonWidget {
	property.Bind(&b.props, &b.selectedProp, r, "Button.BindSelected")
	return b
}

// isSelectableRole reports whether r is the role of an item a composite
// control selects among, which reports Selected rather than Checked.
func isSelectableRole(r ggui.Role) bool {
	switch r {
	case ggui.RoleTab, ggui.RoleOption, ggui.RoleRow, ggui.RoleTreeItem:
		return true
	}
	return false
}

// selectable reports whether the button takes the Select action.
func (b *ButtonWidget) selectable() bool {
	return isSelectableRole(b.inter.Role) || b.selectedProp.Bound() || b.selectedProp.Current()
}

// Button creates a primary button: the Primary surface with a PrimaryFg
// label.
func Button(label string, onTap ggui.Action) *ButtonWidget {
	b := &ButtonWidget{onTap: onTap, label: widget.Text(label).NoWrap(), variant: ButtonPrimary, size: ButtonDefault, radius: -1}
	b.content = &buttonContent{child: b.label}
	b.box = widget.Box(b.content)
	b.inter.Role = ggui.RoleButton
	b.inter.SetName(label)
	b.inter.AutoKey()
	return b
}

// ButtonWith creates a button around any content instead of a text label.
// Give it a name with Name, since nothing on it says what it is. An icon
// left at the theme's IconSize is drawn at the size variant's, smaller in
// an extra small button.
func ButtonWith(child ggui.Widget, onTap ggui.Action) *ButtonWidget {
	b := &ButtonWidget{onTap: onTap, content: &buttonContent{child: child}, variant: ButtonPrimary, size: ButtonDefault, radius: -1}
	b.box = widget.Box(b.content)
	b.inter.Role = ggui.RoleButton
	b.inter.AutoKey()
	return b
}

// Icon puts an icon described by spec before the label, at the size variant's
// icon size and gap and tinted as the label is, and narrows the padding on
// that side as shadcn/ui does for an inline-start icon. A zero Spec removes it.
// For a button holding nothing but an icon use ButtonWith with one of the
// ButtonIcon sizes. For an arbitrary decoration widget, use Leading.
//
//	ui.Button("New branch", create).Outline().Icon(icons.RoleSpec(icons.Plus))
func (b *ButtonWidget) Icon(spec icons.Spec) *ButtonWidget {
	var w ggui.Widget
	if ic := IconFromSpec(spec); ic != nil {
		w = ic
	}
	return b.Leading(w)
}

// TrailingIcon puts an icon described by spec after the label, as Icon puts
// one before it. A zero Spec removes it. For an arbitrary widget, use Trailing.
func (b *ButtonWidget) TrailingIcon(spec icons.Spec) *ButtonWidget {
	var w ggui.Widget
	if ic := IconFromSpec(spec); ic != nil {
		w = ic
	}
	return b.Trailing(w)
}

// Leading places an arbitrary decoration widget before the button's label.
// Nil removes it.
func (b *ButtonWidget) Leading(w ggui.Widget) *ButtonWidget {
	if !property.Same(b.content.lead, w) {
		b.content.lead = w
		b.props.Changed()
	}
	return b
}

// Trailing places an arbitrary decoration widget after the button's label.
// Nil removes it.
func (b *ButtonWidget) Trailing(w ggui.Widget) *ButtonWidget {
	if !property.Same(b.content.trail, w) {
		b.content.trail = w
		b.props.Changed()
	}
	return b
}

// Name names the button for Probe.Find and the inspector; Button takes
// its text, ButtonWith needs one.
func (b *ButtonWidget) Name(s string) *ButtonWidget { b.inter.SetName(s); return b }

// SetName implements Named.
func (b *ButtonWidget) SetName(s string) { b.inter.SetName(s) }

// HasName implements Named.
func (b *ButtonWidget) HasName() bool { return b.inter.HasName() }

// HitID implements ggui.Identified.
func (b *ButtonWidget) HitID() any { return b.inter.HitID() }

// Adopt implements ggui.Adopter.
func (b *ButtonWidget) Adopt(prev any) {
	if p, ok := prev.(*ButtonWidget); ok {
		b.inter.Adopt(&p.inter)
		return
	}
	b.inter.Adopt(prev)
}

// ConsumesKey implements ggui.KeyConsumer.
func (b *ButtonWidget) ConsumesKey(ev ggui.KeyEvent) bool { return b.inter.ConsumesKey(ev) }

// BindName binds the button's name to r; see ggui.Interactive.BindName.
func (b *ButtonWidget) BindName(r ggui.Readable[string]) *ButtonWidget {
	b.inter.BindName(r)
	return b
}

// Shortcut presses the button on chord, such as "cmd+z", while the button
// is on screen and enabled; see ggui.ParseChord for the names, and
// ggui.Canvas.Shortcut for when it runs. A Tooltip around the button shows
// the chord. It panics on a chord ParseChord rejects.
func (b *ButtonWidget) Shortcut(chord string) *ButtonWidget {
	b.chord, b.chorded = ggui.MustChord(chord), true
	return b
}

// ShortcutChord returns the chord Shortcut set, if any.
func (b *ButtonWidget) ShortcutChord() (ggui.Chord, bool) { return b.chord, b.chorded }

// Expands makes the button report whether what it opens is showing, for a
// menu button or a combobox trigger; a plain button does not expand at all,
// which is not the same as being closed.
func (b *ButtonWidget) Expands(open func() bool) *ButtonWidget { b.expands = open; return b }

// Opens hands the expand and collapse actions to the widget that owns the
// popup, since the button describes the node but does not hold it.
func (b *ButtonWidget) Opens(a ggui.Actor) *ButtonWidget {
	defer property.Watch(&b.props, &b.opener)()
	b.opener = a
	return b
}

// Act implements ggui.Actor.
func (b *ButtonWidget) Act(a ggui.SemanticsAction) bool {
	if b.inter.IsInert() {
		return false
	}
	if b.opener != nil && b.opener.Act(a) {
		return true
	}
	if (a.Kind == ggui.ActionPress || (a.Kind == ggui.ActionSelect && b.selectable())) && b.onTap != nil {
		b.invokeTap()
		return true
	}
	return false
}

func (b *ButtonWidget) invokeTap() {
	ggui.InvokeAction(b.env, b.onTap)
}

func (b *ButtonWidget) tapFunc() func() {
	if b.onTap == nil {
		return nil
	}
	return b.invokeTap
}

// Describe implements ggui.Describer.
func (b *ButtonWidget) Describe() ggui.SemanticsNode {
	n := ggui.SemanticsNode{
		Role:     b.inter.Role,
		Name:     b.name(),
		Disabled: b.inter.IsInert(),
		Selected: b.selectedProp.Current(),
		Actions:  ggui.ActionPress | ggui.ActionFocus,
	}
	if b.toggleValue != nil {
		// A toggle given a tab's or an option's role is selected, as
		// role="tab" is in ARIA, not checked.
		on := b.toggleValue()
		n.Selected = on
		if !isSelectableRole(b.inter.Role) {
			n.Checked = ggui.Tri(on)
		}
	}
	if b.selectable() {
		n.Actions |= ggui.ActionSelect
	}
	if b.expands != nil {
		open := b.expands()
		n.Expanded = ggui.Expandable(open)
		n.Actions |= pick(open, ggui.ActionCollapse, ggui.ActionExpand)
	}
	if b.value != nil {
		n.Value = b.value()
	}
	return n
}

// Variant draws the button in v, one of the Button variables such as
// ButtonOutline or a variant of your own; see NewVariant. Detaches any
// BindVariant source. Passing nil falls back to ButtonPrimary.
func (b *ButtonWidget) Variant(v *ButtonVariant) *ButtonWidget {
	if v == nil {
		v = ButtonPrimary
	}
	defer property.Watch(&b.props, &b.variant)()
	if b.variantSrc != nil {
		b.variantSrc = nil
		b.props.Changed()
	}
	b.variant = v
	b.variantSet = true
	return b
}

// BindVariant follows a non-nil variant source without rebuilding the button.
func (b *ButtonWidget) BindVariant(src ggui.Source[*ButtonVariant]) *ButtonWidget {
	property.Require(src, "BindVariant")
	b.variantSet = true
	if !property.Same(b.variantSrc, src) {
		b.variantSrc = src
		b.props.Changed()
	}
	return b
}

// Primary fills the button with the theme's Primary surface, the default look
// for the main action.
func (b *ButtonWidget) Primary() *ButtonWidget { return b.Variant(ButtonPrimary) }

// Outline draws the button as a border around the window's background, with
// the normal text color, for actions that are not the main one.
func (b *ButtonWidget) Outline() *ButtonWidget { return b.Variant(ButtonOutline) }

// Secondary fills the button with the theme's Secondary surface, for a
// supporting action that should still read as a button.
func (b *ButtonWidget) Secondary() *ButtonWidget { return b.Variant(ButtonSecondary) }

// Ghost omits the resting background and border for a lightweight action.
func (b *ButtonWidget) Ghost() *ButtonWidget { return b.Variant(ButtonGhost) }

// Destructive uses the theme's Destructive color for an irreversible action.
func (b *ButtonWidget) Destructive() *ButtonWidget { return b.Variant(ButtonDestructive) }

// Link draws the button as a Primary-colored label, underlined under the
// pointer.
func (b *ButtonWidget) Link() *ButtonWidget { return b.Variant(ButtonLink) }

// Size sets a text or icon size variant, or a size of your own.
// ButtonExtraSmall, ButtonSmall and ButtonLarge size text actions;
// ButtonIcon and its ExtraSmall, Small and Large variants are square.
// Pad overrides the size variant's padding. Passing nil falls back to ButtonDefault.
func (b *ButtonWidget) Size(v *ButtonSizeVariant) *ButtonWidget {
	if v == nil {
		v = ButtonDefault
	}
	defer property.Watch(&b.props, &b.size)()
	b.size = v
	b.sizeSet = true
	return b
}

// Radius overrides the corner radius of the size variant and the theme for
// this button.
func (b *ButtonWidget) Radius(r float64) *ButtonWidget {
	defer property.Watch(&b.props, &b.radius)()
	b.radius = max(r, 0)
	return b
}

// Disabled greys the button out and ignores the pointer while v is true.
func (b *ButtonWidget) Disabled(v bool) *ButtonWidget { b.inter.SetInert(v); return b }

// BindDisabled follows r for Disabled without a rebuild.
func (b *ButtonWidget) BindDisabled(r ggui.Readable[bool]) *ButtonWidget {
	b.inter.BindInert(r)
	return b
}

// Pad overrides the theme's padding, with the shorthand Insets accepts.
func (b *ButtonWidget) Pad(sides ...float64) *ButtonWidget {
	defer property.Watch(&b.props, &b.pad)()
	defer property.Watch(&b.props, &b.padded)()
	b.pad = ggui.Insets(sides...)
	b.box.Padding(b.pad)
	b.padded = true
	return b
}

// Start aligns the button's label, icons and content to the inline start edge
// (left in LTR, right in RTL) instead of centering them when stretched wider
// than its natural width.
func (b *ButtonWidget) Start() *ButtonWidget {
	defer property.Watch(&b.props, &b.content.start)()
	b.content.start = true
	return b
}

// Layout implements Widget.
func (b *ButtonWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer b.props.Layout().EndLayout()
	b.env = env
	b.inter.Sync()
	if b.defaultWords != nil {
		b.defaultName = b.defaultWords(stringsOf(env))
	}
	b.theme = themeOf(env)
	t := b.theme
	b.motion = env.Motion(t.MotionFast)
	b.fieldInvalid, _ = env.Get(fieldInvalid)
	_ = b.invalidProp.Get()
	_ = b.selectedProp.Get()
	defs, hasDefs := env.Get(buttonDefaultsKey)
	if hasDefs {
		// Consume button defaults so nested widgets inside ButtonWith do not inherit them.
		env = env.With(buttonDefaultsKey, buttonDefaults{})
	}
	sizeVar := b.size
	if sizeVar == nil {
		sizeVar = ButtonDefault
	}
	if hasDefs {
		if !b.sizeSet && sizeVar == ButtonDefault && defs.size != nil {
			sizeVar = defs.size
		} else if sizeVar == ButtonIcon && defs.iconSize != nil {
			sizeVar = defs.iconSize
		}
	}
	b.effSize = sizeVar
	size := sizeVar.controlStyle(t)
	toggle := b.toggleValue != nil
	b.sides, env = takeJoinedSides(env)
	// A size's own radius gives way inside a ButtonGroup, whose strip is
	// rounded as a default button is whatever the size of its children.
	b.corner = pick(size.Radius > 0 && !b.sides.Any(), size.Radius, t.Radius)
	if b.radius >= 0 {
		b.corner = b.radius
	} else if hasDefs && defs.hasRadius && !b.sides.Any() && (sizeVar == defs.size || sizeVar == defs.iconSize || defs.forceVariant) {
		b.corner = defs.radius
	}
	b.box.Radius(b.corner)
	variant := b.variant
	if b.variantSrc != nil {
		if v := reactive.Get(b.variantSrc); v != nil {
			variant = v
		} else {
			variant = ButtonPrimary
		}
		b.variant = variant
	} else if hasDefs && defs.variant != nil && (defs.forceVariant || !b.variantSet) {
		variant = defs.variant
	}
	if variant == nil {
		variant = ButtonPrimary
	}
	b.effVariant = variant
	b.style = variant.controlStyle(t)
	contentEnv := b.labelEnv(env, &size)
	ct := b.content
	ct.rtl = env.Direction() == ggui.DirRTL
	// A toggle keeps shadcn's gap-1 at every size.
	ct.gap = pick(size.Gap > 0 && !toggle, size.Gap, pick(toggle, t.Space/2, t.Space*.75))
	ct.iconSize = pick(size.IconSize > 0, size.IconSize, t.IconSize)
	ct.themeIcon = t.IconSize
	var measured ggui.Size
	var hasMeasured bool
	if !b.padded {
		if hasDefs && defs.hasPad {
			b.pad = defs.pad
			b.box.Padding(defs.pad)
		} else {
			c, measured, hasMeasured = b.fitPadding(c, &size, contentEnv)
		}
	}
	var out ggui.Size
	if !hasMeasured && c.MinW == c.MaxW && c.MinH == c.MaxH && c.MaxW < ggui.Unbounded && c.MaxH < ggui.Unbounded {
		out = c.Constrain(ggui.Size{})
	} else {
		if !hasMeasured {
			measured = ct.Layout(b.pad.Shrink(c).Loosen(), contentEnv)
			hasMeasured = true
		}
		out = c.Constrain(b.pad.Inflate(measured))
		if size.Square && !b.padded && !(hasDefs && defs.hasPad) {
			side := max(out.W, out.H)
			out = c.Constrain(ggui.Sz(side, side))
		}
	}
	if hasMeasured && ct.canReuse(b.label, b.pad, out) {
		ct.reuse = true
	}
	b.box.Size(out.W, out.H)
	out = b.box.Layout(ggui.Tight(out), contentEnv)
	ct.reuse = false
	return out
}

// labelEnv is env with the label's text style: the variant's label color,
// greyed while the button is disabled, at the size's text size where it
// sets one.
func (b *ButtonWidget) labelEnv(env ggui.Env, size *ButtonSize) ggui.Env {
	t := themeOrDefault(b.theme)
	label := b.style.Label
	if b.inter.IsInert() {
		label = t.Disabled(label)
	}
	if b.label != nil {
		b.label.Color(label) // Paint swaps in HoverLabel
	}
	textStyle := t.Text.Merge(t.Label).Merge(ggui.TextStyle{Color: label})
	if size.TextSize > 0 {
		textStyle.Size, textStyle.LineHeight = size.TextSize, size.LineHeight
	}
	return env.WithText(textStyle)
}

// fitPadding gives a button left at its size's padding that padding, cut
// to the icon padding on a side an icon sits, with the label centered in
// the size's height; it is c held to at least that height, and a toggle to
// at least that width.
func (b *ButtonWidget) fitPadding(c ggui.Constraints, size *ButtonSize, contentEnv ggui.Env) (ggui.Constraints, ggui.Size, bool) {
	ct := b.content
	pad := size.Pad
	if size.IconPad > 0 {
		left, right := ct.lead != nil, ct.trail != nil
		if ct.rtl {
			left, right = right, left
		}
		if left {
			pad.Left = min(pad.Left, size.IconPad)
		}
		if right {
			pad.Right = min(pad.Right, size.IconPad)
		}
	}
	// CSS heights include the line box. Center the native font metrics in
	// that height instead of adding web line-height padding a second time.
	var measured ggui.Size
	hasMeasured := false
	if b.label != nil && size.Height > 0 && contentEnv.TextScale() <= 1 {
		measured = ct.Layout(pad.Shrink(c).Loosen(), contentEnv)
		hasMeasured = true
		if measured.H <= size.Height {
			pad.Top, pad.Bottom = (size.Height-measured.H)/2, (size.Height-measured.H)/2
		}
	}
	b.pad = pad
	b.box.Padding(pad)
	c.MinH = min(c.MaxH, max(c.MinH, size.Height))
	if b.toggleValue != nil {
		// shadcn's min-w-8: a toggle is never narrower than it is tall.
		c.MinW = min(c.MaxW, max(c.MinW, size.Height))
	}
	return c, measured, hasMeasured
}

// Baseline implements ggui.Baseliner: the label's, inside the padding.
func (b *ButtonWidget) Baseline() (float64, bool) { return b.box.Baseline() }

// buttonPaint is one Paint of a button: its state, the colors it eased to,
// and the box it draws them in.
type buttonPaint struct {
	anchor              ggui.Anchor
	shape               joinedBox
	fill, label, border color.Color
	hover, invalid      float64
	inert, toggle       bool
	isInvalid           bool
}

// Paint implements Widget.
func (b *ButtonWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(b.theme)
	if b.variantSrc != nil && t.ID() != 0 {
		v := reactive.Get(b.variantSrc)
		if v == nil {
			v = ButtonPrimary
		}
		if v != b.effVariant || v != b.variant {
			b.variant = v
			b.effVariant = v
			b.style = v.controlStyle(t)
		}
	}
	effVar := b.effVariant
	if effVar == nil {
		effVar = b.variant
	}
	// Read here too, so a bound Selected that leaves the size alone still
	// schedules a frame and refreshes the button's semantics.
	_ = b.selectedProp.Get()
	k := buttonPaint{inert: b.inter.IsInert(), toggle: b.toggleValue != nil}
	b.easeHover(dst, r, &k)
	if k.inert {
		k.fill, k.label = t.Disabled(k.fill), t.Disabled(k.label)
	}
	if b.label != nil {
		b.label.Color(k.label)
	}
	b.content.tint(k.label)
	b.easeInvalid(dst, &k)

	b.inter.Hit(dst, r, b, pick(effVar == ButtonLink, ggui.CursorShapePointer, ggui.CursorShapeDefault))
	if b.chorded && !k.inert && b.onTap != nil {
		dst.Shortcut(b.chord, b.invokeTap)
	}
	// A menu trigger and a toggle stay put: shadcn nudges neither.
	if b.inter.Pressed && b.inter.Hovered && !k.inert && b.expands == nil && !k.toggle {
		r.Origin.Y++
	}
	k.shape.rect = r
	b.paintSurface(dst, &k)
	b.paintUnderline(dst, &k)
	b.paintFocusRing(dst, &k)
}

// easeHover takes the variant's fill and label, or a toggle's while it is
// on, and eases them toward the variant's hovered look.
func (b *ButtonWidget) easeHover(dst *ggui.Canvas, r ggui.Rect, k *buttonPaint) {
	t, st := themeOrDefault(b.theme), b.style
	k.fill, k.label = st.Fill, st.Label
	if k.toggle && b.toggleValue() {
		k.fill, k.label = t.Muted, t.Fg
	}
	// An open outline or ghost trigger reads as hovered; a secondary one
	// keeps its resting surface, as shadcn's aria-expanded:bg-secondary does.
	effVar := b.effVariant
	if effVar == nil {
		effVar = b.variant
	}
	expanded := b.expands != nil && b.expands() && (effVar == ButtonOutline || effVar == ButtonGhost)
	k.anchor = b.inter.Anchor(r)
	k.hover = controlkit.Ease(dst, t, k.anchor, buttonHoverSlot, pick((b.inter.Hovered || expanded) && !k.inert, 1.0, 0.0), b.motion)
	if k.hover >= 1 {
		k.fill = st.Hover
	} else if k.hover > 0 {
		k.fill = mix(controlkit.ColorOr(k.fill, color.Transparent), controlkit.ColorOr(st.Hover, color.Transparent), k.hover)
	}
	if st.HoverLabel != nil && k.hover > 0 {
		k.label = mix(k.label, st.HoverLabel, k.hover)
	}
}

// easeInvalid takes the variant's border, greyed while disabled, and eases
// it toward the destructive line of an invalid button.
func (b *ButtonWidget) easeInvalid(dst *ggui.Canvas, k *buttonPaint) {
	t := themeOrDefault(b.theme)
	k.border = b.style.Border
	if k.border != nil && k.inert {
		k.border = t.Disabled(k.border)
	}
	k.shape.radius, k.shape.sides = b.corner, b.sides.within(dst)
	// shadcn's aria-invalid:border-destructive aria-invalid:ring-3
	// aria-invalid:ring-destructive/20, eased as transition-all eases it.
	// A button has a transparent border to color; a toggle has one only
	// in its outline variant, and no ring until it is focused.
	k.isInvalid = b.invalidProp.Get() || b.fieldInvalid
	k.invalid = controlkit.Ease(dst, t, k.anchor, buttonInvalidSlot, pick(k.isInvalid, 1.0, 0.0), b.motion)
	if k.invalid > 0 && (!k.toggle || k.border != nil) {
		line := pick(k.toggle, t.Destructive, invalidBorder(t))
		if k.inert {
			line = t.Disabled(line)
		}
		k.border = mix(controlkit.ColorOr(k.border, fade(line, 0)), line, k.invalid)
	}
}

// paintSurface draws the shadow, the halo of an invalid button and the box
// with its fill and border.
func (b *ButtonWidget) paintSurface(dst *ggui.Canvas, k *buttonPaint) {
	t, shape := themeOrDefault(b.theme), k.shape
	r, radius, sides := shape.rect, shape.radius, shape.sides
	if b.style.Shadow && !k.inert {
		dst.Shadow(r, radius, t.CardShadow)
	}
	if k.invalid > 0 && !k.inert && !k.toggle {
		// Joined to its neighbours the ring is the group's to draw over
		// them; alone, the box draws the line and only the halo is left.
		if halo := fade(destructiveRing(t), k.invalid); sides.Any() {
			joinedFocusRing(dst, t, shape, k.border, halo)
		} else {
			controlkit.HaloStroke(dst, r, radius, t.Halo(halo))
		}
	}
	if sides.Any() {
		// A box rounds every corner alike, so the surface of a button joined
		// to a neighbour is drawn here and the box draws the content alone.
		b.box.Fill(nil).Outline(0, nil)
		paintJoinedBox(dst, shape, k.fill, t.BorderWidth, k.border)
	} else {
		b.box.Fill(k.fill).Outline(pick(k.border != nil, t.BorderWidth, 0), k.border)
	}
	dst.Paint(b.box, r)
}

// paintUnderline draws the underline of a variant that has one, faded in
// with the hover.
func (b *ButtonWidget) paintUnderline(dst *ggui.Canvas, k *buttonPaint) {
	if !b.style.Underline || k.hover <= 0 {
		return
	}
	base, ok := b.box.Baseline()
	if !ok {
		return
	}
	t, r, pad := themeOrDefault(b.theme), k.shape.rect, b.pad
	// shadcn's underline-offset-4: the line's top edge is 4px
	// under the alphabetic baseline, and it grows down from there.
	y := r.Origin.Y + base + t.Space/2
	if b.label != nil {
		if ascent, ok := b.label.Baseline(); ok {
			y = paintedBaseline(r.Origin.Y+base-ascent, ascent, dst.Scale()) + t.Space/2
		}
	}
	dst.FillRect(ggui.Rct(ggui.Pt(r.Origin.X+pad.Left, y), ggui.Sz(r.Size.W-pad.Left-pad.Right, 1)), fade(k.label, k.hover))
}

// paintFocusRing eases the focus ring in and out with the rest of the
// button, as shadcn's transition-all has it, and rests once it arrives. In
// a ButtonGroup the group draws it, over the children, and the one easing
// out around the button that lost the focus beside the one coming in.
func (b *ButtonWidget) paintFocusRing(dst *ggui.Canvas, k *buttonPaint) {
	t, st := themeOrDefault(b.theme), b.style
	focused := b.inter.Focused && b.inter.FocusVisible && !k.inert
	if e := controlkit.Ease(dst, t, k.anchor, focusRingSlot, pick(focused, 1.0, 0.0), b.motion); e > 0 {
		ring := controlkit.ColorOr(st.Ring, t.Ring)
		line := controlkit.ColorOr(st.FocusBorder, ring)
		// An invalid control keeps its destructive border and ring while
		// focused: aria-invalid sorts after focus-visible. The button
		// already wears that ring, and the toggle puts it on here.
		if k.isInvalid {
			ring, line = destructiveRing(t), controlkit.ColorOr(k.border, t.Destructive)
		}
		if !k.isInvalid || k.toggle {
			joinedFocusRing(dst, t, k.shape, fade(line, e), fade(ring, e))
		}
	}
}

var buttonHoverSlot = ggui.NewSlot[*ggui.Motion]("button hover")

// HandleKey implements KeyHandler: Space or Enter presses the button.
func (b *ButtonWidget) HandleKey(ev ggui.KeyEvent) { b.inter.Keyboard(ev, b.tapFunc()) }

// HandlePointer implements PointerHandler.
func (b *ButtonWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerMove && b.inter.Hovered {
		// A move over a button it hovers already changes nothing it shows.
		ggui.NoRepaint()
	}
	return b.inter.Pointer(ev, b.tapFunc())
}

// relabel puts s on a text button and names it with it, as Button does:
// for a button of this package's own whose word comes from the Strings.
// Relabel updates a text button's visible label and accessible name.
func (b *ButtonWidget) Relabel(s string) *ButtonWidget {
	if b.label != nil {
		b.label.Content(s)
	}
	b.inter.SetName(s)
	return b
}

func (b *ButtonWidget) relabel(s string) { b.Relabel(s) }

func (b *ButtonWidget) name() string {
	return pick(b.inter.SemanticName() != "", b.inter.SemanticName(), b.defaultName)
}

// Semantics implements ggui.Semantic, including a composite trigger's fallback.
func (b *ButtonWidget) Semantics() (ggui.Role, string) { return b.inter.Role, b.name() }

// buttonContent is what a button holds: its label or child, with optional
// leading and trailing icons or arbitrary widgets. It centers them without
// consuming loose space like a layout Align does.
type buttonContent struct {
	widgetseal.Impl
	child       ggui.Widget
	lead, trail ggui.Widget
	leadSize    ggui.Size
	trailSize   ggui.Size
	gap         float64 // between a decoration and the child
	iconSize    float64
	themeIcon   float64 // the theme's IconSize, which an icon left at its own size has
	rtl         bool
	start       bool
	reuse       bool      // one-shot: reuse the just-measured content inside b.box.Layout
	size        ggui.Size // the child's
	all         ggui.Size // the child and the decorations
	height      float64
}

func isButtonStaticPart(w ggui.Widget) bool {
	if w == nil {
		return true
	}
	_, ok := w.(*icons.Widget)
	return ok
}

func (b *buttonContent) canReuse(label *widget.TextWidget, pad ggui.EdgeInsets, out ggui.Size) bool {
	if !isButtonStaticPart(b.lead) || !isButtonStaticPart(b.trail) {
		return false
	}
	if b.child != label {
		if _, ok := b.child.(*icons.Widget); !ok {
			return false
		}
	}
	inner := pad.Shrink(ggui.Tight(out))
	return b.all.W <= inner.MaxW && b.all.H <= inner.MaxH
}

func (b *buttonContent) layoutSide(w ggui.Widget, inner ggui.Constraints, env ggui.Env) ggui.Size {
	if w == nil {
		return ggui.Size{}
	}
	if ic, ok := w.(*icons.Widget); ok {
		ic.Layout(ggui.Tight(ggui.Sz(b.iconSize, b.iconSize)), env)
		return ggui.Sz(b.iconSize, b.iconSize)
	}
	return ggui.MeasureWidget(w, inner, env)
}

func (b *buttonContent) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if b.reuse {
		b.reuse = false
		out := c.Constrain(b.all)
		b.height = out.H
		return out
	}
	inner, beside, maxSideH := c.Loosen(), 0.0, 0.0
	b.leadSize = b.layoutSide(b.lead, inner, env)
	if b.lead != nil {
		beside += b.leadSize.W + b.gap
		maxSideH = max(maxSideH, b.leadSize.H)
	}
	b.trailSize = b.layoutSide(b.trail, inner, env)
	if b.trail != nil {
		beside += b.trailSize.W + b.gap
		maxSideH = max(maxSideH, b.trailSize.H)
	}
	inner.MaxW = max(inner.MaxW-beside, 0)
	b.size = ggui.MeasureWidget(b.child, inner, env)
	// An icon that is all a button holds follows the size variant too,
	// unless it was given a size of its own: shadcn's size-3 in an xs button.
	if _, bare := b.child.(*icons.Widget); bare && b.size == ggui.Sz(b.themeIcon, b.themeIcon) {
		b.size = ggui.Sz(b.iconSize, b.iconSize)
	}
	b.all = b.size
	if beside > 0 {
		if b.size.W == 0 {
			beside -= b.gap // nothing to keep the last decoration away from
		}
		b.all = ggui.Sz(b.size.W+beside, max(b.size.H, maxSideH))
	}
	out := c.Constrain(b.all)
	b.height = out.H
	return out
}

func (b *buttonContent) Paint(dst *ggui.Canvas, r ggui.Rect) {
	x := r.Origin.X
	if !b.start {
		x += (r.Size.W - b.all.W) / 2
	}
	if b.lead != nil {
		x = b.place(dst, r, b.lead, x, b.leadSize)
	}
	if b.size.W > 0 {
		x = b.place(dst, r, b.child, x, b.size)
	}
	if b.trail != nil {
		b.place(dst, r, b.trail, x, b.trailSize)
	}
}

// place paints w at x, centered on the line, and returns where the next
// part starts.
func (b *buttonContent) place(dst *ggui.Canvas, r ggui.Rect, w ggui.Widget, x float64, size ggui.Size) float64 {
	at := ggui.Rct(ggui.Pt(x, r.Origin.Y+(r.Size.H-size.H)/2), size)
	dst.Paint(w, mirrorHorizontal(at, r, b.rtl))
	return x + size.W + b.gap
}

// tint draws leading/trailing icons in the label's color, which Paint eases
// under the pointer.
func (b *buttonContent) tint(c color.Color) {
	if ic, ok := b.lead.(*icons.Widget); ok {
		ic.Color(c)
	}
	if ic, ok := b.trail.(*icons.Widget); ok {
		ic.Color(c)
	}
}

func (b *buttonContent) Baseline() (float64, bool) {
	if child, ok := b.child.(ggui.Baseliner); ok {
		baseline, ok := child.Baseline()
		return baseline + (b.height-b.size.H)/2, ok
	}
	return 0, false
}
