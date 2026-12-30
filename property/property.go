// Package property is what a widget's setters are written with: the X and
// BindX pairs docs/api-conventions.md describes. ggui's own widget and ui
// packages are written with it, and a widget in another module that wants
// setters behaving as theirs do uses it the same way.
//
// A widget keeps one [Owner], the revision of its configuration, reads it at
// the start of Layout, and changes it from its setters:
//
//	type Gauge struct {
//		props property.Owner
//		width float64                 // literal only
//		level property.Value[float64] // literal or reader
//	}
//
//	func (g *Gauge) Width(w float64) *Gauge {
//		defer property.Watch(&g.props, &g.width)()
//		g.width = w
//		return g
//	}
//
//	func (g *Gauge) Level(v float64) *Gauge { property.Set(&g.props, &g.level, v); return g }
//
//	func (g *Gauge) BindLevel(r ggui.Readable[float64]) *Gauge {
//		property.Bind(&g.props, &g.level, r, "Gauge.BindLevel")
//		return g
//	}
//
//	func (g *Gauge) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
//		defer g.props.Layout().EndLayout()
//		level := g.level.Get() // read in Layout: a change measures again
//		...
//	}
//
// A setter that changes a value asks for a layout and makes every cached
// measurement that read the Owner stale; one that assigns an equal value
// does nothing. No effect or subscription is created, so a widget needs no
// owner and nothing to dispose. A reader is borrowed: Value.Get reads it
// where it is called, and it is the caller's tracking, Layout's as a rule,
// that follows it.
//
// The package does not import ggui, so the kernel uses it as well.
package property

import (
	"image/color"
	"math"
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/reactive"
)

// changeGen advances on every Owner.Changed call so layout-cache memoization
// can detect property writes made during Layout (which do not bump LayoutGen).
var changeGen atomic.Uint64

// ChangeGen returns the monotonic counter of property Owner changes.
func ChangeGen() uint64 { return changeGen.Load() }

// Owner is the revision of a widget's explicit configuration. It is a
// layout source, just like a signal's version: a read records a layout
// dependency and a change schedules measurement, and neither creates a
// subscription, which keeps configuration free of owning effects.
type Owner struct {
	version uint64
	mounted bool
}

// Version is the number of changes made so far.
func (o *Owner) Version() uint64 { return o.version }

// LayoutVersion implements reactive.LayoutSource.
func (o *Owner) LayoutVersion() uint64 { return o.version }

// Read records, in the layout running now, that it depends on the widget's
// configuration. Layout and EndLayout call it; a widget calls it itself only
// when it enters layout some other way.
func (o *Owner) Read() {
	o.mounted = true
	reactive.RecordLayout(o, o.version)
}

// Changed marks the configuration changed: measurements that read it are
// stale, and a layout is asked for unless one is running or the widget has
// never been laid out. Watch, Set and Bind call it; a setter calls it itself
// for a change they cannot see, such as a replaced callback.
func (o *Owner) Changed() {
	o.version++
	changeGen.Add(1)
	if o.mounted && !reactive.InLayout() {
		reactive.RequestLayout()
	}
}

// Layout enters layout and records the initial revision; defer EndLayout on
// its result to record the final one too: a custom parent may configure a
// child several times before measuring it. Such writes dirty cached
// measurements through their revision without scheduling another frame.
//
//	defer w.props.Layout().EndLayout()
//
// The guard retains the scope until EndLayout without allocating.
func (o *Owner) Layout() LayoutGuard {
	o.mounted = true
	return LayoutGuard{o, reactive.EnterLayoutRecord(o, o.version)}
}

// LayoutGuard closes one Layout call on the goroutine that entered it.
type LayoutGuard struct {
	o  *Owner
	sc *reactive.Scope
}

// EndLayout records the final revision and leaves layout.
func (g LayoutGuard) EndLayout() {
	reactive.LeaveLayoutRecordIn(g.sc, g.o, g.o.version)
}

// EndLayout records the final revision and leaves the layout Layout entered.
func (o *Owner) EndLayout() {
	o.mounted = true
	reactive.LeaveLayoutRecord(o, o.version)
}

// Equal compares configuration values, not reader identity. Colors compare by
// their rendered channels; equal NaNs must not turn a still frame into a loop.
func Equal[T any](a, b T) bool {
	// Fast path for built-in primitive types when no RegisterEqual override
	// has been installed for a built-in primitive. Switching on (*T)(nil)
	// checks the static type T without boxing a/b, so named types (including
	// named empty interfaces holding primitives) fall through to the
	// registered/color/reflection path below.
	if !primitiveEqualRegistered.Load() {
		switch any((*T)(nil)).(type) {
		case *float64:
			av, bv := any(a).(float64), any(b).(float64)
			return av == bv || (av != av && bv != bv)
		case *int:
			return any(a).(int) == any(b).(int)
		case *bool:
			return any(a).(bool) == any(b).(bool)
		case *string:
			return any(a).(string) == any(b).(string)
		case *float32:
			av, bv := any(a).(float32), any(b).(float32)
			return av == bv || (av != av && bv != bv)
		case *int64:
			return any(a).(int64) == any(b).(int64)
		case *int32:
			return any(a).(int32) == any(b).(int32)
		case *uint64:
			return any(a).(uint64) == any(b).(uint64)
		case *uint32:
			return any(a).(uint32) == any(b).(uint32)
		case *uint:
			return any(a).(uint) == any(b).(uint)
		case *uint8:
			return any(a).(uint8) == any(b).(uint8)
		case *uint16:
			return any(a).(uint16) == any(b).(uint16)
		case *int8:
			return any(a).(int8) == any(b).(int8)
		case *int16:
			return any(a).(int16) == any(b).(int16)
		case *uintptr:
			return any(a).(uintptr) == any(b).(uintptr)
		}
	}
	t := reflect.TypeFor[T]()
	entry := lookupEqualEntry(t)
	// A type that registered what equal is, as a style holding a color or a
	// plain struct with custom semantics does, takes precedence over plain ==.
	if entry.eq != nil {
		return entry.eq.(func(a, b T) bool)(a, b)
	}
	switch entry.kind {
	case eqKindPlain:
		// == is DeepEqual for these, and the values, boxed only to be
		// compared, stay on the stack. A float alone is below, where a NaN
		// is the same as another.
		return any(a) == any(b)
	case eqKindBuiltinFloat:
		// Built-in floats cannot implement color.Color. Avoid boxing them for
		// sameColors, while preserving color precedence for named numeric types.
		eq, _ := sameFloats(t, a, b)
		return eq
	}
	if eq, ok := sameColors(a, b); ok {
		return eq
	}
	if eq, ok := sameFloats(t, a, b); ok {
		return eq
	}
	if Same(a, b) {
		return true
	}
	return reflect.DeepEqual(a, b)
}

// sameFloats compares a and b when they are floats, or interfaces holding
// floats, so that equal NaNs compare equal; it reports whether they are.
func sameFloats[T any](t reflect.Type, a, b T) (eq, ok bool) {
	switch av := any(a).(type) {
	case float64:
		bv, ok := any(b).(float64)
		return ok && sameNumber(av, bv), true
	case float32:
		bv, ok := any(b).(float32)
		return ok && sameNumber(float64(av), float64(bv)), true
	}
	switch t.Kind() {
	case reflect.Float64, reflect.Float32:
		return sameNumber(reflect.ValueOf(a).Float(), reflect.ValueOf(b).Float()), true
	case reflect.Interface:
		return sameBoxedFloats(any(a), any(b))
	}
	return false, false
}

// sameBoxedFloats compares a and b when both hold a float of one type; it
// reports whether they do.
func sameBoxedFloats(a, b any) (eq, ok bool) {
	if a == nil || b == nil {
		return false, false
	}
	ra, rb := reflect.ValueOf(a), reflect.ValueOf(b)
	if ra.Type() != rb.Type() || (ra.Kind() != reflect.Float64 && ra.Kind() != reflect.Float32) {
		return false, false
	}
	return sameNumber(ra.Float(), rb.Float()), true
}

// sameColors compares a and b by the channels they draw, when both are
// colors (including a typed-nil color.Color compared against an untyped nil);
// it reports whether they are.
func sameColors[T any](a, b T) (eq, ok bool) {
	ca, aOK := any(a).(color.Color)
	cb, bOK := any(b).(color.Color)
	if !aOK && !bOK {
		return false, false
	}
	if !aOK && any(a) != nil {
		return false, false
	}
	if !bOK && any(b) != nil {
		return false, false
	}
	aNil, bNil := isNilColor(ca), isNilColor(cb)
	if aNil || bNil {
		return aNil && bNil, true
	}
	ar, ag, ab, aa := ca.RGBA()
	br, bg, bb, ba := cb.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba, true
}

// sameNumber compares two floats, NaN equal to NaN.
func sameNumber(av, bv float64) bool {
	return av == bv || math.IsNaN(av) && math.IsNaN(bv)
}

func isNilColor(c color.Color) bool {
	if c == nil {
		return true
	}
	switch c.(type) {
	case color.RGBA, color.NRGBA, color.RGBA64, color.NRGBA64, color.Gray, color.Gray16, color.Alpha, color.Alpha16:
		return false
	}
	v := reflect.ValueOf(c)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}

const (
	eqKindGeneral uint8 = iota
	eqKindPlain
	eqKindBuiltinFloat
)

type equalEntry struct {
	eq   any
	kind uint8
}

// equalCache caches both RegisterEqual comparators and plain-value
// classification in a single sync.Map lookup per type.
var equalCache sync.Map // reflect.Type → *equalEntry

// primitiveEqualRegistered is set if RegisterEqual is ever called for a
// built-in primitive type.
var primitiveEqualRegistered atomic.Bool

var (
	colorType   = reflect.TypeFor[color.Color]()
	float64Type = reflect.TypeFor[float64]()
	float32Type = reflect.TypeFor[float32]()
)

// RegisterEqual makes Equal compare values of T with eq, for a type a
// property holds that is not plain but can say cheaply what equal is: a
// struct holding a color.Color, which Equal would otherwise box and
// compare by reflection on every layout.
func RegisterEqual[T any](eq func(a, b T) bool) {
	t := reflect.TypeFor[T]()
	if t.PkgPath() == "" {
		switch t.Kind() {
		case reflect.Bool, reflect.String,
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
			reflect.Float32, reflect.Float64:
			primitiveEqualRegistered.Store(true)
		}
	}
	if eq == nil {
		equalCache.Delete(t)
		return
	}
	equalCache.Store(t, &equalEntry{eq: eq})
}

func lookupEqualEntry(t reflect.Type) *equalEntry {
	if v, ok := equalCache.Load(t); ok {
		return v.(*equalEntry)
	}
	kind := eqKindGeneral
	if t == float64Type || t == float32Type {
		kind = eqKindBuiltinFloat
	} else if t.Kind() != reflect.Float64 && t.Kind() != reflect.Float32 && isPlainType(t) {
		kind = eqKindPlain
	}
	actual, _ := equalCache.LoadOrStore(t, &equalEntry{kind: kind})
	return actual.(*equalEntry)
}

// isPlainType reports whether t's values are made of booleans, numbers and
// strings alone, in arrays and structs: values == compares as DeepEqual
// does, never panicking and never following a reference. A color is not,
// being compared by what it draws.
func isPlainType(t reflect.Type) bool {
	if t.Implements(colorType) {
		return false
	}
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128, reflect.String:
		return true
	case reflect.Array:
		return isPlainType(t.Elem())
	case reflect.Struct:
		for field := range t.Fields() {
			if !isPlainType(field.Type) {
				return false
			}
		}
		return true
	}
	return false
}

// Watch checks a value setter's final result, including compound assignments.
// Call it with defer before changing the field. Bound properties use Value.
func Watch[T any](o *Owner, p *T) func() {
	before := *p
	return func() {
		if !Equal(before, *p) {
			o.Changed()
		}
	}
}

// Reader is a sealed reactive source.
type Reader[T any] = reactive.Source[T]

// Require panics when v, a reader or a callback a setter named name was
// given, is nil, a typed nil included.
func Require(v any, name string) {
	if v == nil {
		panic("ggui: " + name + " requires a non-nil reader")
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if r.IsNil() {
			panic("ggui: " + name + " requires a non-nil reader")
		}
	}
}

// Same reports whether a and b are the same reader or callback: both nil,
// or comparable and equal. Two that cannot be compared, as functions cannot,
// are never the same.
func Same(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ta := reflect.TypeOf(a)
	if ta != reflect.TypeOf(b) {
		return false
	}
	switch ta.Kind() {
	case reflect.Pointer, reflect.Chan, reflect.UnsafePointer,
		reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return a == b
	case reflect.Func, reflect.Slice, reflect.Map:
		return false
	}
	if !ta.Comparable() {
		return false
	}
	return reflect.ValueOf(a).Comparable() && reflect.ValueOf(b).Comparable() && a == b
}

// Value keeps a literal or a borrowed reader. Resolution participates in the
// caller's tracking scope and never publishes a widget-configuration change.
type Value[T any] struct {
	value  T
	reader Reader[T]
}

// Get returns the reader's value now, or the literal. Call it in Layout or
// Paint, where the read is followed.
func (p *Value[T]) Get() T {
	if p.reader != nil {
		p.value = reactive.Get(p.reader)
	}
	return p.value
}

// Current returns the literal, or what Get last read from the reader,
// without reading it again.
func (p *Value[T]) Current() T { return p.value }

// Bound reports whether p follows a reader.
func (p *Value[T]) Bound() bool { return p.reader != nil }

// Set gives p the literal v, dropping any reader, and reports whether that
// changed it. A widget's setter calls the package's Set, which tells the
// Owner as well.
func (p *Value[T]) Set(v T) bool {
	changed := p.reader != nil || !Equal(p.value, v)
	p.reader = nil
	p.value = v
	return changed
}

// Bind has p follow r and reports whether r is a new reader. It panics,
// naming the setter name, when r is nil.
func (p *Value[T]) Bind(r Reader[T], name string) bool {
	Require(r, name)
	if Same(p.reader, r) {
		return false
	}
	p.reader = r
	return true
}

// Set gives p the literal v and, if that changed it, o: a widget's setter.
func Set[T any](o *Owner, p *Value[T], v T) bool {
	changed := p.Set(v)
	if changed {
		o.Changed()
	}
	return changed
}

// Bind has p follow r and, if that is a new reader, changes o: a widget's
// Bind setter. name is the setter's, for the panic on a nil reader.
func Bind[T any](o *Owner, p *Value[T], r Reader[T], name string) bool {
	changed := p.Bind(r, name)
	if changed {
		o.Changed()
	}
	return changed
}
