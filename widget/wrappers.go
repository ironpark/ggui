package widget

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

var autoFocusSlot = ggui.NewSlot[bool]("autofocus")

// AutoFocusWidget requests keyboard focus for the first focusable KeyHandler
// inside its child on the first frame it paints while enabled. Build one with
// AutoFocus.
type AutoFocusWidget struct {
	widgetseal.Impl
	props        property.Owner
	child        ggui.Widget
	id           any
	disabledProp property.Value[bool]
	disabled     bool
	laidOut      bool
	done         bool
	keys         []ggui.KeyHandler
}

// AutoFocus wraps child so the first focusable control painted inside it
// receives focus once on mount, without re-stealing focus across rebuilds:
//
//	widget.AutoFocus(ui.TextField(query)).Key("search")
func AutoFocus(child ggui.Widget) *AutoFocusWidget {
	mustChild("AutoFocus", child)
	return &AutoFocusWidget{child: child, id: reactive.AutoID()}
}

// Child returns the wrapped child widget.
func (a *AutoFocusWidget) Child() ggui.Widget {
	if a == nil {
		return nil
	}
	return a.child
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through AutoFocus.
func (a *AutoFocusWidget) ProxyChild() ggui.Widget { return a.Child() }

// Key assigns a stable identity so a rebuilt AutoFocus that also moves does
// not request focus a second time.
func (a *AutoFocusWidget) Key(k any) *AutoFocusWidget {
	a.id = k
	return a
}

// HitID implements ggui.Identified.
func (a *AutoFocusWidget) HitID() any { return a.id }

// Adopt implements ggui.Adopter.
func (a *AutoFocusWidget) Adopt(prev any) {
	if p, ok := prev.(*AutoFocusWidget); ok && p.done {
		a.done = true
	}
}

// Disabled suppresses autofocus while v is true and detaches any BindDisabled
// reader.
func (a *AutoFocusWidget) Disabled(v bool) *AutoFocusWidget {
	property.Set(&a.props, &a.disabledProp, v)
	return a
}

// BindDisabled follows a non-nil disabled reader.
func (a *AutoFocusWidget) BindDisabled(r ggui.Readable[bool]) *AutoFocusWidget {
	property.Bind(&a.props, &a.disabledProp, r, "BindDisabled")
	return a
}

// Layout implements ggui.Widget.
func (a *AutoFocusWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer a.props.Layout().EndLayout()
	inherited := env.Inert()
	a.disabled = a.disabledProp.Get() || inherited
	a.laidOut = true
	return ggui.MeasureWidget(a.child, c, env)
}

// Baseline implements ggui.Baseliner: the child's.
func (a *AutoFocusWidget) Baseline() (float64, bool) { return ggui.BaselineOf(a.child) }

// Vacant implements ggui.Vacant.
func (a *AutoFocusWidget) Vacant() bool { return ggui.IsVacant(a.child) }

// Paint implements ggui.Widget.
func (a *AutoFocusWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if dst == nil {
		dst.Paint(a.child, r)
		return
	}
	anchor := ggui.Anchor{Rect: r, ID: a.id}
	done := a.done
	if prev, ok := dst.Retained(anchor, autoFocusSlot); ok && prev {
		done = true
	}
	disabled := a.disabled
	if !a.laidOut {
		disabled = reactive.Untrack(a.disabledProp.Get)
	}
	if done || disabled || !dst.TakesInput() {
		dst.Paint(a.child, r)
		if done {
			a.done = true
			dst.Retain(anchor, autoFocusSlot, true)
		}
		return
	}
	m := dst.HitMark()
	dst.Paint(a.child, r)
	a.keys = dst.KeysSince(m, a.keys[:0])
	if len(a.keys) > 0 {
		dst.RequestFocus(a.keys[0])
		a.done = true
		dst.Retain(anchor, autoFocusSlot, true)
	}
}

type shortcutEntry struct {
	chord ggui.Chord
	fn    func()
}

// ShortcutWidget registers one or more keyboard shortcuts for as long as its
// child is painted. Build one with Shortcut.
type ShortcutWidget struct {
	widgetseal.Impl
	child ggui.Widget
	first shortcutEntry
	extra []shortcutEntry
}

// Shortcut wraps child and registers fn on chord whenever child is painted
// (and not inert or behind another focus trap). Chain Add for extra chords:
//
//	widget.Shortcut(editor, ggui.MustChord("primary+s"), save).
//		Add(ggui.MustChord("escape"), cancel)
func Shortcut(child ggui.Widget, chord ggui.Chord, fn func()) *ShortcutWidget {
	mustChild("Shortcut", child)
	return &ShortcutWidget{child: child, first: shortcutEntry{chord: chord, fn: fn}}
}

// Child returns the wrapped child widget.
func (s *ShortcutWidget) Child() ggui.Widget {
	if s == nil {
		return nil
	}
	return s.child
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Shortcut.
func (s *ShortcutWidget) ProxyChild() ggui.Widget { return s.Child() }

// Add appends another chord binding to this wrapper.
func (s *ShortcutWidget) Add(chord ggui.Chord, fn func()) *ShortcutWidget {
	s.extra = append(s.extra, shortcutEntry{chord: chord, fn: fn})
	return s
}

// Layout implements ggui.Widget.
func (s *ShortcutWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(s.child, c, env)
}

// Baseline implements ggui.Baseliner: the child's.
func (s *ShortcutWidget) Baseline() (float64, bool) { return ggui.BaselineOf(s.child) }

// Vacant implements ggui.Vacant.
func (s *ShortcutWidget) Vacant() bool { return ggui.IsVacant(s.child) }

// Paint implements ggui.Widget.
func (s *ShortcutWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(s.child, r)
	dst.Shortcut(s.first.chord, s.first.fn)
	for _, b := range s.extra {
		dst.Shortcut(b.chord, b.fn)
	}
}

// FadeEdgesWidget fades its child's edges out to transparency using CSS-style
// side insets without altering layout. Build one with FadeEdges.
type FadeEdgesWidget struct {
	widgetseal.Impl
	props  property.Owner
	child  ggui.Widget
	insets ggui.EdgeInsets
}

// FadeEdges fades child's edges over the widths given by sides, using the CSS
// shorthand ggui.Insets accepts (1 value: all sides; 2: vertical, horizontal;
// 4: top, right, bottom, left):
//
//	widget.FadeEdges(ticker, 0, 24)
func FadeEdges(child ggui.Widget, sides ...float64) *FadeEdgesWidget {
	mustChild("FadeEdges", child)
	return &FadeEdgesWidget{child: child, insets: ggui.Insets(sides...)}
}

// Child returns the wrapped child widget.
func (f *FadeEdgesWidget) Child() ggui.Widget {
	if f == nil {
		return nil
	}
	return f.child
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through FadeEdges.
func (f *FadeEdgesWidget) ProxyChild() ggui.Widget { return f.Child() }

// Sides updates the fade widths using the CSS shorthand ggui.Insets accepts.
func (f *FadeEdgesWidget) Sides(sides ...float64) *FadeEdgesWidget {
	defer property.Watch(&f.props, &f.insets)()
	f.insets = ggui.Insets(sides...)
	return f
}

// Insets sets the per-side fade widths explicitly.
func (f *FadeEdgesWidget) Insets(e ggui.EdgeInsets) *FadeEdgesWidget {
	defer property.Watch(&f.props, &f.insets)()
	f.insets = e
	return f
}

// Layout implements ggui.Widget.
func (f *FadeEdgesWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer f.props.Layout().EndLayout()
	return ggui.MeasureWidget(f.child, c, env)
}

// Baseline implements ggui.Baseliner: the child's.
func (f *FadeEdgesWidget) Baseline() (float64, bool) { return ggui.BaselineOf(f.child) }

// Vacant implements ggui.Vacant.
func (f *FadeEdgesWidget) Vacant() bool { return ggui.IsVacant(f.child) }

// Paint implements ggui.Widget.
func (f *FadeEdgesWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	in := f.insets
	dst.FadeEdges(r, false, in.Top, in.Bottom, func(dst *ggui.Canvas) {
		dst.FadeEdges(r, true, in.Left, in.Right, func(dst *ggui.Canvas) {
			dst.Paint(f.child, r)
		})
	})
}

// SemanticsWidget wraps its child in an accessibility SemanticsNode without
// changing layout or pointer hit regions. Build one with Semantics.
type SemanticsWidget struct {
	widgetseal.Impl
	props   property.Owner
	child   ggui.Widget
	role    ggui.Role
	name    property.Value[string]
	laidOut bool
}

// Semantics wraps child in a SemanticsNode with role and accessible name:
//
//	widget.Semantics(toolbarRow, ggui.RoleToolbar, "Formatting")
func Semantics(child ggui.Widget, role ggui.Role, name string) *SemanticsWidget {
	mustChild("Semantics", child)
	s := &SemanticsWidget{child: child, role: role}
	s.name.Set(name)
	return s
}

// Child returns the wrapped child widget.
func (s *SemanticsWidget) Child() ggui.Widget {
	if s == nil {
		return nil
	}
	return s.child
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Semantics.
func (s *SemanticsWidget) ProxyChild() ggui.Widget { return s.Child() }

// Role sets the node's accessibility role.
func (s *SemanticsWidget) Role(role ggui.Role) *SemanticsWidget {
	defer property.Watch(&s.props, &s.role)()
	s.role = role
	return s
}

// Name sets the accessible name and detaches any BindName reader.
func (s *SemanticsWidget) Name(name string) *SemanticsWidget {
	property.Set(&s.props, &s.name, name)
	return s
}

// BindName follows a non-nil accessible name reader.
func (s *SemanticsWidget) BindName(r ggui.Readable[string]) *SemanticsWidget {
	property.Bind(&s.props, &s.name, r, "BindName")
	return s
}

// Layout implements ggui.Widget.
func (s *SemanticsWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	s.laidOut = true
	s.name.Get()
	return ggui.MeasureWidget(s.child, c, env)
}

// Baseline implements ggui.Baseliner: the child's.
func (s *SemanticsWidget) Baseline() (float64, bool) { return ggui.BaselineOf(s.child) }

// Vacant implements ggui.Vacant.
func (s *SemanticsWidget) Vacant() bool { return ggui.IsVacant(s.child) }

// Paint implements ggui.Widget.
func (s *SemanticsWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	name := s.name.Current()
	if !s.laidOut {
		name = reactive.Untrack(s.name.Get)
	}
	dst.Node(r, ggui.SemanticsNode{Role: s.role, Name: name}, func(dst *ggui.Canvas) {
		dst.Paint(s.child, r)
	})
}
