package theme

import (
	"image/color"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/layout"
)

// Tokens is the value-editable configuration of a Theme. Build an immutable
// *Theme with New(tk) or derive a modified *Theme from an existing one with
// base.Derive(func(tk *Tokens) { ... }).
//
// Radius and size fields use layout.Length so layout.Px(0) (explicit 0px sharp
// corners or zero spacing) is never confused with unset (layout.Auto).
type Tokens struct {
	// Semantic colors.
	Bg, Fg                           color.Color
	Card, CardFg                     color.Color // Card follows Bg; CardFg follows Fg
	Popover, PopoverFg               color.Color // Popover follows Card; PopoverFg follows CardFg
	Primary, PrimaryFg, PrimaryHover color.Color // PrimaryHover follows Primary
	Secondary, SecondaryFg           color.Color // SecondaryFg follows Fg
	Muted, MutedFg                   color.Color
	Accent, AccentFg                 color.Color // Accent follows Muted; AccentFg follows Fg
	Destructive, DestructiveFg       color.Color
	Border, InputBorder, Input       color.Color // InputBorder follows Border; Input follows InputBorder
	Ring, Selection, Scrim           color.Color // Selection follows Primary
	Sidebar, SidebarFg               color.Color // follow Card and Fg
	SidebarPrimary, SidebarPrimaryFg color.Color // follow Primary and PrimaryFg
	SidebarAccent, SidebarAccentFg   color.Color // follow Accent and AccentFg
	SidebarBorder, SidebarRing       color.Color // follow Border and Ring
	Chart                            [5]color.Color
	Chat                             ChatTokens

	// Typography.
	Text    ggui.TextStyle // its Color follows Fg
	Title   ggui.TextStyle
	Heading ggui.TextStyle
	Label   ggui.TextStyle
	Caption ggui.TextStyle // its Color follows MutedFg
	Mono    ggui.TextStyle

	// Elevation.
	CardShadow     ggui.ShadowStyle
	PanelShadow    ggui.ShadowStyle
	OverlayShadow  ggui.ShadowStyle
	PanelContact   ggui.ShadowStyle
	OverlayContact ggui.ShadowStyle

	// Corner radii. layout.Auto follows Radius (or the style's default base
	// radius for Radius itself); layout.Px(0) pins an explicit 0px corner that
	// survives Resolve and subsequent Derive calls.
	Radius      layout.Length
	RadiusXs    layout.Length
	RadiusSm    layout.Length
	RadiusLg    layout.Length
	RadiusXl    layout.Length
	CornerShape ggui.CornerShape

	// Geometry and sizing. layout.Auto takes Default's value; layout.Px(0) pins 0.
	Space       layout.Length
	BorderWidth layout.Length
	ControlSize layout.Length
	ControlGap  layout.Length
	IconSize    layout.Length
	MenuWidth   layout.Length

	ButtonPad ggui.EdgeInsets
	FieldPad  ggui.EdgeInsets
	ItemPad   ggui.EdgeInsets
	CardPad   ggui.EdgeInsets
	PanelPad  ggui.EdgeInsets
	TabPad    ggui.EdgeInsets

	// Motion.
	MotionFast    time.Duration
	MotionSlow    time.Duration
	MotionOverlay time.Duration
	MotionDrawer  time.Duration
	TooltipDelay  time.Duration
	Ease          Curve

	// State tinting and focus halo.
	HoverMix, PressMix, DisabledMix float64
	RingAlpha                       float64

	// Style controls how auto-following radii scale from Radius. "" is StyleNova.
	Style Style

	// Preserved metadata when extracted from an existing Theme via Tokens().
	fromTheme bool
	ext       *tokenNode
	auto      followed
	menu      *Theme
}

// Tokens returns a value copy of t's editable tokens. Radii that follow Radius
// are returned as layout.Auto, while explicitly pinned radii (including 0px)
// are returned as layout.Px(v). A nil receiver returns Default's tokens.
func (t *Theme) Tokens() Tokens {
	if t == nil {
		t = defaultTheme()
	} else if t.id == 0 {
		t = t.Resolve()
	}
	radiusLen := func(step int, v float64) layout.Length {
		if t.auto.radiiAuto[step] && !t.auto.radiiPinned[step] {
			return layout.Auto
		}
		return layout.Px(v)
	}
	return Tokens{
		Bg: t.Bg, Fg: t.Fg,
		Card: t.Card, CardFg: t.CardFg,
		Popover: t.Popover, PopoverFg: t.PopoverFg,
		Primary: t.Primary, PrimaryFg: t.PrimaryFg, PrimaryHover: t.PrimaryHover,
		Secondary: t.Secondary, SecondaryFg: t.SecondaryFg,
		Muted: t.Muted, MutedFg: t.MutedFg,
		Accent: t.Accent, AccentFg: t.AccentFg,
		Destructive: t.Destructive, DestructiveFg: t.DestructiveFg,
		Border: t.Border, InputBorder: t.InputBorder, Input: t.Input,
		Ring: t.Ring, Selection: t.Selection, Scrim: t.Scrim,
		Sidebar: t.Sidebar, SidebarFg: t.SidebarFg,
		SidebarPrimary: t.SidebarPrimary, SidebarPrimaryFg: t.SidebarPrimaryFg,
		SidebarAccent: t.SidebarAccent, SidebarAccentFg: t.SidebarAccentFg,
		SidebarBorder: t.SidebarBorder, SidebarRing: t.SidebarRing,
		Chart: t.Chart,
		Chat:  t.Chat,

		Text:    t.Text,
		Title:   t.Title,
		Heading: t.Heading,
		Label:   t.Label,
		Caption: t.Caption,
		Mono:    t.Mono,

		CardShadow:     t.CardShadow,
		PanelShadow:    t.PanelShadow,
		OverlayShadow:  t.OverlayShadow,
		PanelContact:   t.PanelContact,
		OverlayContact: t.OverlayContact,

		Radius:      layout.Px(t.Radius),
		RadiusXs:    radiusLen(stepXs, t.RadiusXs),
		RadiusSm:    radiusLen(stepSm, t.RadiusSm),
		RadiusLg:    radiusLen(stepLg, t.RadiusLg),
		RadiusXl:    radiusLen(stepXl, t.RadiusXl),
		CornerShape: t.CornerShape,

		Space:       layout.Px(t.Space),
		BorderWidth: layout.Px(t.BorderWidth),
		ControlSize: layout.Px(t.ControlSize),
		ControlGap:  layout.Px(t.ControlGap),
		IconSize:    layout.Px(t.IconSize),
		MenuWidth:   layout.Px(t.MenuWidth),

		ButtonPad: t.ButtonPad,
		FieldPad:  t.FieldPad,
		ItemPad:   t.ItemPad,
		CardPad:   t.CardPad,
		PanelPad:  t.PanelPad,
		TabPad:    t.TabPad,

		MotionFast:    t.MotionFast,
		MotionSlow:    t.MotionSlow,
		MotionOverlay: t.MotionOverlay,
		MotionDrawer:  t.MotionDrawer,
		TooltipDelay:  t.TooltipDelay,
		Ease:          t.Ease,

		HoverMix:    t.HoverMix,
		PressMix:    t.PressMix,
		DisabledMix: t.DisabledMix,
		RingAlpha:   t.RingAlpha,

		Style:     t.style,
		fromTheme: true,
		ext:       t.ext,
		auto:      t.auto,
		menu:      t.menu,
	}
}

// New resolves tk and returns a fresh immutable *Theme with a unique version ID.
// Unset fields in a literal Tokens{} fall back to Default() (or the chosen Style);
// explicit layout.Px(0) radii and sizes are preserved through Resolve.
func New(tk Tokens) *Theme {
	if tk.fromTheme {
		return newFromThemeTokens(tk)
	}
	return newFromLiteralTokens(tk)
}

// Derive copies t's editable tokens, runs fn on the copy if non-nil, and
// resolves and returns a fresh immutable *Theme without mutating t.
func (t *Theme) Derive(fn func(*Tokens)) *Theme {
	tk := t.Tokens()
	if fn != nil {
		fn(&tk)
	}
	return New(tk)
}

func newFromThemeTokens(tk Tokens) *Theme {
	style := tk.Style
	if style == StyleNova {
		style = ""
	}
	t := &Theme{
		CardFg: tk.CardFg, PopoverFg: tk.PopoverFg,
		Accent: tk.Accent, AccentFg: tk.AccentFg,
		InputBorder: tk.InputBorder,
		Sidebar:     tk.Sidebar, SidebarFg: tk.SidebarFg,
		SidebarPrimary: tk.SidebarPrimary, SidebarPrimaryFg: tk.SidebarPrimaryFg,
		SidebarAccent: tk.SidebarAccent, SidebarAccentFg: tk.SidebarAccentFg,
		SidebarBorder: tk.SidebarBorder, SidebarRing: tk.SidebarRing,
		Chart: tk.Chart,
		Chat:  tk.Chat,

		Text:    tk.Text,
		Title:   tk.Title,
		Heading: tk.Heading,
		Label:   tk.Label,
		Caption: tk.Caption,
		Mono:    tk.Mono,

		Bg: tk.Bg, Fg: tk.Fg,
		Card:    tk.Card,
		Popover: tk.Popover,
		Primary: tk.Primary, PrimaryFg: tk.PrimaryFg, PrimaryHover: tk.PrimaryHover,
		Secondary: tk.Secondary, SecondaryFg: tk.SecondaryFg,
		Muted: tk.Muted, MutedFg: tk.MutedFg,
		Destructive: tk.Destructive, DestructiveFg: tk.DestructiveFg,
		Border:    tk.Border,
		Input:     tk.Input,
		Ring:      tk.Ring,
		Selection: tk.Selection,
		Scrim:     tk.Scrim,

		CardShadow:     tk.CardShadow,
		PanelShadow:    tk.PanelShadow,
		OverlayShadow:  tk.OverlayShadow,
		PanelContact:   tk.PanelContact,
		OverlayContact: tk.OverlayContact,

		CornerShape: tk.CornerShape,

		ButtonPad: tk.ButtonPad,
		FieldPad:  tk.FieldPad,
		ItemPad:   tk.ItemPad,
		CardPad:   tk.CardPad,
		PanelPad:  tk.PanelPad,
		TabPad:    tk.TabPad,

		MotionFast:    tk.MotionFast,
		MotionSlow:    tk.MotionSlow,
		MotionOverlay: tk.MotionOverlay,
		MotionDrawer:  tk.MotionDrawer,
		TooltipDelay:  tk.TooltipDelay,
		Ease:          tk.Ease,

		HoverMix:    tk.HoverMix,
		PressMix:    tk.PressMix,
		DisabledMix: tk.DisabledMix,
		RingAlpha:   tk.RingAlpha,

		ext:   tk.ext,
		auto:  tk.auto,
		style: style,
		menu:  tk.menu,
	}

	if tk.Radius.IsSet() {
		t.Radius = tk.Radius.Value()
	} else {
		t.Radius = snap(defaultRadius * styles[t.styleName()].radii.control)
	}
	applyRadiusLength := func(step int, dst *float64, l layout.Length) {
		if l.IsSet() {
			*dst = l.Value()
			t.auto.radiiPinned[step] = true
			t.auto.radiiAuto[step] = false
		} else {
			*dst = 0
			t.auto.radiiPinned[step] = false
			t.auto.radiiAuto[step] = true
		}
	}
	applyRadiusLength(stepXs, &t.RadiusXs, tk.RadiusXs)
	applyRadiusLength(stepSm, &t.RadiusSm, tk.RadiusSm)
	applyRadiusLength(stepLg, &t.RadiusLg, tk.RadiusLg)
	applyRadiusLength(stepXl, &t.RadiusXl, tk.RadiusXl)

	var defaults *Theme
	baseDefaults := func() *Theme {
		if defaults == nil {
			d := lightBase()
			defaults = &d
		}
		return defaults
	}
	if tk.Space.IsSet() {
		t.Space = tk.Space.Value()
	} else {
		t.Space = baseDefaults().Space
	}
	if tk.BorderWidth.IsSet() {
		t.BorderWidth = tk.BorderWidth.Value()
	} else {
		t.BorderWidth = baseDefaults().BorderWidth
	}
	if tk.ControlGap.IsSet() {
		t.ControlGap = tk.ControlGap.Value()
	} else {
		t.ControlGap = baseDefaults().ControlGap
	}
	applySizeLength := func(idx int, dst *float64, l layout.Length) {
		if l.IsSet() {
			*dst = l.Value()
			t.auto.sizesPinned[idx] = l.Value() == 0
		} else {
			*dst = 0
			t.auto.sizesPinned[idx] = false
		}
	}
	applySizeLength(0, &t.ControlSize, tk.ControlSize)
	applySizeLength(1, &t.IconSize, tk.IconSize)
	applySizeLength(2, &t.MenuWidth, tk.MenuWidth)

	t.resolveInPlace()
	return t
}

func stockForStyle(style Style) *Theme {
	if style == "" || style == StyleNova {
		return stock(false)
	}
	t := Preset{Style: style}.build(false)
	resolved := t.Resolve()
	for _, f := range followers {
		if p := f.field(t); *p != nil && sameColor(*p, f.from(resolved)) {
			*p = nil
		}
	}
	t.resolveInPlace()
	return t
}

func newFromLiteralTokens(tk Tokens) *Theme {
	t := stockForStyle(tk.Style)

	setColor := func(dst *color.Color, v color.Color) {
		if v != nil {
			*dst = v
		}
	}
	pinColor := func(dst *color.Color, v color.Color) {
		if v != nil {
			*dst = v
			t.pin(dst)
		}
	}
	setColor(&t.Bg, tk.Bg)
	setColor(&t.Fg, tk.Fg)
	setColor(&t.Primary, tk.Primary)
	setColor(&t.PrimaryFg, tk.PrimaryFg)
	setColor(&t.Secondary, tk.Secondary)
	setColor(&t.Muted, tk.Muted)
	setColor(&t.MutedFg, tk.MutedFg)
	setColor(&t.Destructive, tk.Destructive)
	setColor(&t.DestructiveFg, tk.DestructiveFg)
	setColor(&t.Border, tk.Border)
	setColor(&t.Ring, tk.Ring)
	setColor(&t.Scrim, tk.Scrim)

	pinColor(&t.Card, tk.Card)
	pinColor(&t.CardFg, tk.CardFg)
	pinColor(&t.Popover, tk.Popover)
	pinColor(&t.PopoverFg, tk.PopoverFg)
	pinColor(&t.PrimaryHover, tk.PrimaryHover)
	pinColor(&t.SecondaryFg, tk.SecondaryFg)
	pinColor(&t.Accent, tk.Accent)
	pinColor(&t.AccentFg, tk.AccentFg)
	pinColor(&t.InputBorder, tk.InputBorder)
	pinColor(&t.Input, tk.Input)
	pinColor(&t.Selection, tk.Selection)
	pinColor(&t.Sidebar, tk.Sidebar)
	pinColor(&t.SidebarFg, tk.SidebarFg)
	pinColor(&t.SidebarPrimary, tk.SidebarPrimary)
	pinColor(&t.SidebarPrimaryFg, tk.SidebarPrimaryFg)
	pinColor(&t.SidebarAccent, tk.SidebarAccent)
	pinColor(&t.SidebarAccentFg, tk.SidebarAccentFg)
	pinColor(&t.SidebarBorder, tk.SidebarBorder)
	pinColor(&t.SidebarRing, tk.SidebarRing)

	for i, c := range tk.Chart {
		if c != nil {
			t.Chart[i] = c
		}
	}
	if tk.Chat != (ChatTokens{}) {
		if tk.Chat.BubbleRadius != 0 {
			t.Chat.BubbleRadius = tk.Chat.BubbleRadius
			t.auto.radiiPinned[stepBubble] = true
			t.auto.radiiAuto[stepBubble] = false
		}
		if tk.Chat.AttachmentRadius != 0 {
			t.Chat.AttachmentRadius = tk.Chat.AttachmentRadius
			t.auto.radiiPinned[stepAttachment] = true
			t.auto.radiiAuto[stepAttachment] = false
		}
		if tk.Chat.AttachmentXSRadius != 0 {
			t.Chat.AttachmentXSRadius = tk.Chat.AttachmentXSRadius
			t.auto.radiiPinned[stepAttachmentXS] = true
			t.auto.radiiAuto[stepAttachmentXS] = false
		}
		if tk.Chat.QuestionRadius != 0 {
			t.Chat.QuestionRadius = tk.Chat.QuestionRadius
			t.auto.radiiPinned[stepQuestion] = true
			t.auto.radiiAuto[stepQuestion] = false
		}
		if tk.Chat.QuestionInputRadius != 0 {
			t.Chat.QuestionInputRadius = tk.Chat.QuestionInputRadius
			t.auto.radiiPinned[stepQuestionInput] = true
			t.auto.radiiAuto[stepQuestionInput] = false
		}
		if tk.Chat.BubblePadding != (ggui.EdgeInsets{}) {
			t.Chat.BubblePadding = tk.Chat.BubblePadding
		}
		if tk.Chat.QuestionChoicePadding != (ggui.EdgeInsets{}) {
			t.Chat.QuestionChoicePadding = tk.Chat.QuestionChoicePadding
		}
		if tk.Chat.QuestionGap != 0 {
			t.Chat.QuestionGap = tk.Chat.QuestionGap
		}
		if tk.Chat.QuestionChoiceGap != 0 {
			t.Chat.QuestionChoiceGap = tk.Chat.QuestionChoiceGap
		}
		if tk.Chat.QuestionTextGap != 0 {
			t.Chat.QuestionTextGap = tk.Chat.QuestionTextGap
		}
	}

	t.Text = t.Text.Merge(tk.Text)
	if tk.Text.Color != nil {
		t.pin(&t.Text.Color)
	}
	t.Title = t.Title.Merge(tk.Title)
	t.Heading = t.Heading.Merge(tk.Heading)
	t.Label = t.Label.Merge(tk.Label)
	t.Caption = t.Caption.Merge(tk.Caption)
	if tk.Caption.Color != nil {
		t.pin(&t.Caption.Color)
	}
	t.Mono = t.Mono.Merge(tk.Mono)

	if tk.CardShadow != (ggui.ShadowStyle{}) {
		t.CardShadow = tk.CardShadow
	}
	if tk.PanelShadow != (ggui.ShadowStyle{}) {
		t.PanelShadow = tk.PanelShadow
	}
	if tk.OverlayShadow != (ggui.ShadowStyle{}) {
		t.OverlayShadow = tk.OverlayShadow
	}
	if tk.PanelContact != (ggui.ShadowStyle{}) {
		t.PanelContact = tk.PanelContact
	}
	if tk.OverlayContact != (ggui.ShadowStyle{}) {
		t.OverlayContact = tk.OverlayContact
	}

	if tk.Radius.IsSet() {
		t.Radius = tk.Radius.Value()
	}
	pinRadius := func(step int, dst *float64, l layout.Length) {
		if l.IsSet() {
			*dst = l.Value()
			t.auto.radiiPinned[step] = true
			t.auto.radiiAuto[step] = false
		}
	}
	pinRadius(stepXs, &t.RadiusXs, tk.RadiusXs)
	pinRadius(stepSm, &t.RadiusSm, tk.RadiusSm)
	pinRadius(stepLg, &t.RadiusLg, tk.RadiusLg)
	pinRadius(stepXl, &t.RadiusXl, tk.RadiusXl)

	if tk.CornerShape != 0 {
		t.CornerShape = tk.CornerShape
	}

	if tk.Space.IsSet() {
		t.Space = tk.Space.Value()
	}
	if tk.BorderWidth.IsSet() {
		t.BorderWidth = tk.BorderWidth.Value()
	}
	if tk.ControlGap.IsSet() {
		t.ControlGap = tk.ControlGap.Value()
	}
	if tk.ControlSize.IsSet() {
		t.ControlSize = tk.ControlSize.Value()
		t.auto.sizesPinned[0] = tk.ControlSize.Value() == 0
	}
	if tk.IconSize.IsSet() {
		t.IconSize = tk.IconSize.Value()
		t.auto.sizesPinned[1] = tk.IconSize.Value() == 0
	}
	if tk.MenuWidth.IsSet() {
		t.MenuWidth = tk.MenuWidth.Value()
		t.auto.sizesPinned[2] = tk.MenuWidth.Value() == 0
	}

	if tk.ButtonPad != (ggui.EdgeInsets{}) {
		t.ButtonPad = tk.ButtonPad
	}
	if tk.FieldPad != (ggui.EdgeInsets{}) {
		t.FieldPad = tk.FieldPad
	}
	if tk.ItemPad != (ggui.EdgeInsets{}) {
		t.ItemPad = tk.ItemPad
	}
	if tk.CardPad != (ggui.EdgeInsets{}) {
		t.CardPad = tk.CardPad
	}
	if tk.PanelPad != (ggui.EdgeInsets{}) {
		t.PanelPad = tk.PanelPad
	}
	if tk.TabPad != (ggui.EdgeInsets{}) {
		t.TabPad = tk.TabPad
	}

	if tk.MotionFast != 0 {
		t.MotionFast = tk.MotionFast
	}
	if tk.MotionSlow != 0 {
		t.MotionSlow = tk.MotionSlow
	}
	if tk.MotionOverlay != 0 {
		t.MotionOverlay = tk.MotionOverlay
	}
	if tk.MotionDrawer != 0 {
		t.MotionDrawer = tk.MotionDrawer
	}
	if tk.TooltipDelay != 0 {
		t.TooltipDelay = tk.TooltipDelay
	}
	if tk.Ease != (Curve{}) {
		t.Ease = tk.Ease
	}

	if tk.HoverMix != 0 {
		t.HoverMix = tk.HoverMix
	}
	if tk.PressMix != 0 {
		t.PressMix = tk.PressMix
	}
	if tk.DisabledMix != 0 {
		t.DisabledMix = tk.DisabledMix
	}
	if tk.RingAlpha != 0 {
		t.RingAlpha = tk.RingAlpha
	}

	t.resolveInPlace()
	return t
}
