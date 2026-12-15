package ggui

import "reflect"

// RoleTag uniquely identifies a typed parent-child role contract (such as flex
// weight/shrink data for Row/Column). Construct one at package scope with
// NewRole[D]().
type RoleTag[D any] struct {
	id *byte
}

// NewRole creates a unique RoleTag carrying metadata of type D.
func NewRole[D any]() RoleTag[D] {
	return RoleTag[D]{id: new(byte)}
}

// ProxyWidget is implemented by transparent wrapper widgets (such as
// ComponentWidget, IfWidget, CachedWidget, EnvWidget, StableWidget,
// RoleWidget, Opacity, Tap, Hug) so RoleOf can see through wrappers to find
// typed role metadata attached to the wrapped child.
type ProxyWidget interface {
	ProxyChild() Widget
}

// RoleWidget is an immutable wrapper attaching typed role metadata to a child
// widget without mutating the child. Construct one with WithRole.
type RoleWidget[D any] struct {
	tag   RoleTag[D]
	data  D
	child Widget
}

// WithRole wraps child with typed role metadata (tag, data) without mutating
// child. Panics if tag is the zero RoleTag or child is nil (including typed
// nils).
func WithRole[D any](tag RoleTag[D], data D, child Widget) Widget {
	if tag.id == nil {
		panic("ggui: WithRole requires a RoleTag created by NewRole")
	}
	if isNilWidget(child) {
		panic("ggui: WithRole requires a non-nil child widget")
	}
	return RoleWidget[D]{tag: tag, data: data, child: child}
}

// Layout implements Widget.
func (w RoleWidget[D]) Layout(c Constraints, env Env) Size {
	return w.child.Layout(c, env)
}

// Paint implements Widget.
func (w RoleWidget[D]) Paint(dst *Canvas, r Rect) {
	dst.Paint(w.child, r)
}

// Baseline implements Baseliner: the child's.
func (w RoleWidget[D]) Baseline() (float64, bool) {
	return BaselineOf(w.child)
}

// Vacant implements Vacant: the child's.
func (w RoleWidget[D]) Vacant() bool {
	return IsVacant(w.child)
}

// ProxyChild implements ProxyWidget.
func (w RoleWidget[D]) ProxyChild() Widget {
	return w.child
}

const maxRoleProxyDepth = 64

// RoleOf inspects w and transparently unwraps through RoleWidget, IfWidget,
// ComponentWidget, StableWidget, CachedWidget, EnvWidget, and any ProxyWidget
// until it finds a matching RoleTag[D] or reaches a non-proxy leaf.
func RoleOf[D any](tag RoleTag[D], w Widget) (D, bool) {
	var zero D
	if tag.id == nil {
		return zero, false
	}
	for depth := 0; depth < maxRoleProxyDepth; depth++ {
		if isNilWidget(w) {
			return zero, false
		}
		if rw, ok := w.(RoleWidget[D]); ok && rw.tag == tag {
			return rw.data, true
		}
		if rw, ok := w.(*RoleWidget[D]); ok && rw != nil && rw.tag == tag {
			return rw.data, true
		}
		p, ok := w.(ProxyWidget)
		if !ok {
			return zero, false
		}
		next := p.ProxyChild()
		if isNilWidget(next) {
			return zero, false
		}
		w = next
	}
	ReportDiagnostic(Diagnostic{
		Kind:    "role-proxy-depth",
		Message: "RoleOf exceeded maximum proxy unwrap depth (possible proxy cycle)",
	})
	return zero, false
}

// isNilWidget reports whether w is nil or holds a typed-nil reference.
func isNilWidget(w Widget) bool {
	if w == nil {
		return true
	}
	v := reflect.ValueOf(w)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
