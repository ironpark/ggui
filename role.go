package ggui

import (
	"reflect"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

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

// EnvProxyWidget is implemented by transparent wrapper widgets that modify
// the inherited Env (such as EnvWidget) or lazily mount a subtree under the
// inherited Env (such as ComponentWidget). RoleOfIn calls ProxyChildIn so
// early role inspection threads the resolved Env down to mounted components.
type EnvProxyWidget interface {
	ProxyChildIn(env Env) (Widget, Env)
}

// RoleWidget is an immutable wrapper attaching typed role metadata to a child
// widget without mutating the child. Construct one with WithRole.
type RoleWidget[D any] struct {
	widgetseal.Impl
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
	return MeasureWidget(w.child, c, env)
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
	return RoleOfIn(tag, w, currentEnv())
}

// RoleOfIn inspects w under env and transparently unwraps through RoleWidget,
// EnvProxyWidget, and ProxyWidget until it finds a matching RoleTag[D] or
// reaches a non-proxy leaf. Env-transforming proxies update env before
// descending, and lazily mounted components mount under that resolved env.
func RoleOfIn[D any](tag RoleTag[D], w Widget, env Env) (D, bool) {
	if tag.id == nil {
		var zero D
		return zero, false
	}
	return findIn(w, env, func(w Widget, _ Env) (D, bool) {
		if rw, ok := w.(RoleWidget[D]); ok && rw.tag == tag {
			return rw.data, true
		}
		if rw, ok := w.(*RoleWidget[D]); ok && rw != nil && rw.tag == tag {
			return rw.data, true
		}
		var zero D
		return zero, false
	})
}

// findIn unwraps w under env as RoleOfIn does, until match finds what it
// looks for in a widget, under the env that widget is laid out in, or there
// is no proxy left to unwrap.
func findIn[D any](w Widget, env Env, match func(Widget, Env) (D, bool)) (D, bool) {
	var zero D
	for depth := 0; depth < maxRoleProxyDepth; depth++ {
		if isNilWidget(w) {
			return zero, false
		}
		if d, ok := match(w, env); ok {
			return d, true
		}
		var next Widget
		if ep, ok := w.(EnvProxyWidget); ok {
			if cw, isComp := w.(*ComponentWidget); isComp && cw != nil && cw.mount != nil {
				if owner, blocked := cw.resolveOwnerIn(env); owner == nil && !blocked {
					var out D
					var found bool
					rt := reactive.NewRuntime()
					dispose := rt.Root(func() {
						out, found = findIn(w, env, match)
					})
					dispose()
					return out, found
				}
			}
			next, env = ep.ProxyChildIn(env)
		} else if p, ok := w.(ProxyWidget); ok {
			next = p.ProxyChild()
		} else {
			return zero, false
		}
		if isNilWidget(next) {
			return zero, false
		}
		w = next
	}
	ReportDiagnostic(Diagnostic{
		Kind:    "role-proxy-depth",
		Message: "RoleOf or InternalFillsIn exceeded maximum proxy unwrap depth (possible proxy cycle)",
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
