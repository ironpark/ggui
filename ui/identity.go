package ui

import "github.com/ironpark/ggui"

// Key setters return the concrete control so identities can be assigned inside
// widget expressions. Custom controls use Interactive.SetKey to set identity.

// keyed is a control whose identity can be read and given.
type keyed interface {
	HitID() any
	setKey(any)
}

// childKey identifies a control a composite builds for itself, such as an
// option of Radios, by the composite's identity and the part it plays, so
// a rebuilt composite's parts keep their focus when the composite keeps its
// own.
type childKey struct {
	owner, part any
}

// ownerOf is the identity a composite's parts are keyed under: its own, or
// while it has none, the composite itself, which still tells its parts
// apart from another composite's.
func ownerOf(i *ggui.Interactive, self any) any {
	if id := i.HitID(); id != nil {
		return id
	}
	return self
}

// Key assigns this control an input identity. Configure it before mount.
func (w *AccordionWidget) Key(k any) *AccordionWidget {
	w.inter.SetKey(k)
	w.remember(k)
	return w
}

// Key assigns this control an input identity. Configure it before mount.
func (w *BadgeWidget) Key(k any) *BadgeWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *ButtonWidget) Key(k any) *ButtonWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *CalendarWidget) Key(k any) *CalendarWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *CardWidget) Key(k any) *CardWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *CarouselWidget) Key(k any) *CarouselWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *CarouselNavigationWidget) Key(k any) *CarouselNavigationWidget {
	w.inter.SetKey(k)
	return w
}

// Key assigns this control an input identity. Configure it before mount.
func (w *CheckboxWidget) Key(k any) *CheckboxWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *CollapsibleWidget) Key(k any) *CollapsibleWidget {
	w.inter.SetKey(k)
	w.remember(k)
	return w
}

// Key assigns this control an input identity. Configure it before mount.
func (w *ContextMenuWidget) Key(k any) *ContextMenuWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *ToggleGroupWidget[T]) Key(k any) *ToggleGroupWidget[T] { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *InputGroupWidget) Key(k any) *InputGroupWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *InputOTPWidget) Key(k any) *InputOTPWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *ItemWidget) Key(k any) *ItemWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *MenubarWidget) Key(k any) *MenubarWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *PaginationWidget) Key(k any) *PaginationWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *RadioWidget[T]) Key(k any) *RadioWidget[T] { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *RadiosWidget[T]) Key(k any) *RadiosWidget[T] { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *ResizableWidget) Key(k any) *ResizableWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *SelectWidget[T]) Key(k any) *SelectWidget[T] { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *SidebarWidget) Key(k any) *SidebarWidget { w.setKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *SliderWidget) Key(k any) *SliderWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *SwitchWidget) Key(k any) *SwitchWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *TabsWidget) Key(k any) *TabsWidget { w.inter.SetKey(k); return w }

// Key assigns this control an input identity. Configure it before mount.
func (w *ThemeSwitchWidget) Key(k any) *ThemeSwitchWidget { w.sw.Key(k); return w }

// BindName follows a non-nil accessible-name reader.
func (w *AccordionWidget) BindName(r ggui.Readable[string]) *AccordionWidget {
	w.inter.BindName(r)
	return w
}

// Name sets the accessible name: of the button a card with OnTap is, or of
// the group a card is without it.
func (w *CardWidget) Name(name string) *CardWidget { w.inter.SetName(name); return w }

// BindName follows a non-nil accessible-name reader.
func (w *CardWidget) BindName(r ggui.Readable[string]) *CardWidget {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *CalendarWidget) BindName(r ggui.Readable[string]) *CalendarWidget {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *CarouselWidget) BindName(r ggui.Readable[string]) *CarouselWidget {
	w.inter.BindName(r)
	return w
}

// Name sets the accessible name.
func (w *CarouselNavigationWidget) Name(name string) *CarouselNavigationWidget {
	w.inter.SetName(name)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *CarouselNavigationWidget) BindName(r ggui.Readable[string]) *CarouselNavigationWidget {
	w.inter.BindName(r)
	return w
}

// Name sets the accessible name.
func (w *CheckboxWidget) Name(name string) *CheckboxWidget { w.inter.SetName(name); return w }

// BindName follows a non-nil accessible-name reader.
func (w *CheckboxWidget) BindName(r ggui.Readable[string]) *CheckboxWidget {
	w.inter.BindName(r)
	return w
}

// Name sets the accessible name.
func (w *CollapsibleWidget) Name(name string) *CollapsibleWidget { w.inter.SetName(name); return w }

// BindName follows a non-nil accessible-name reader.
func (w *CollapsibleWidget) BindName(r ggui.Readable[string]) *CollapsibleWidget {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *ContextMenuWidget) BindName(r ggui.Readable[string]) *ContextMenuWidget {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *ToggleGroupWidget[T]) BindName(r ggui.Readable[string]) *ToggleGroupWidget[T] {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *InputGroupWidget) BindName(r ggui.Readable[string]) *InputGroupWidget {
	w.inter.BindName(r)
	if n, ok := w.input.(Named); ok && !n.HasName() {
		w.nameChild = true
	}
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *MenubarWidget) BindName(r ggui.Readable[string]) *MenubarWidget {
	w.inter.BindName(r)
	return w
}

// Name sets the accessible name.
func (w *PaginationWidget) Name(name string) *PaginationWidget { w.inter.SetName(name); return w }

// BindName follows a non-nil accessible-name reader.
func (w *PaginationWidget) BindName(r ggui.Readable[string]) *PaginationWidget {
	w.inter.BindName(r)
	return w
}

// Name sets the accessible name.
func (w *RadioWidget[T]) Name(name string) *RadioWidget[T] { w.inter.SetName(name); return w }

// BindName follows a non-nil accessible-name reader.
func (w *RadioWidget[T]) BindName(r ggui.Readable[string]) *RadioWidget[T] {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *RadiosWidget[T]) BindName(r ggui.Readable[string]) *RadiosWidget[T] {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *ResizableWidget) BindName(r ggui.Readable[string]) *ResizableWidget {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *SelectWidget[T]) BindName(r ggui.Readable[string]) *SelectWidget[T] {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *SidebarWidget) BindName(r ggui.Readable[string]) *SidebarWidget {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *SliderWidget) BindName(r ggui.Readable[string]) *SliderWidget {
	w.inter.BindName(r)
	return w
}

// Name sets the accessible name.
func (w *SwitchWidget) Name(name string) *SwitchWidget { w.inter.SetName(name); return w }

// BindName follows a non-nil accessible-name reader.
func (w *SwitchWidget) BindName(r ggui.Readable[string]) *SwitchWidget {
	w.inter.BindName(r)
	return w
}

// Name sets the accessible name.
func (w *TabsWidget) Name(name string) *TabsWidget { w.inter.SetName(name); return w }

// BindName follows a non-nil accessible-name reader.
func (w *TabsWidget) BindName(r ggui.Readable[string]) *TabsWidget {
	w.inter.BindName(r)
	return w
}

// BindName follows a non-nil accessible-name reader.
func (w *ThemeSwitchWidget) BindName(r ggui.Readable[string]) *ThemeSwitchWidget {
	w.sw.BindName(r)
	return w
}
