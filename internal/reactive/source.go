package reactive

// Source is sealed so reads always pass through a framework capability.
type Source[T any] interface {
	AnyReader
	getIn(*Scope) T
}

type Readable[T any] = Source[T]

type Binding[T any] interface {
	Source[T]
	setIn(*Scope, T)
	bindingKey() any
}

// BindingKey returns the underlying binding pointer, including through an
// embedded Binding, so writes to the same binding can share a layout commit.
func BindingKey[T any](b Binding[T]) any { return b.bindingKey() }

// Writable supports immediate read-modify-write (unlike animated bindings).
type Writable[T any] interface {
	Binding[T]
	update(func(T) T)
}

type AnyReader interface{ getAnyIn(*Scope) any }

func Get[T any](src Source[T]) T {
	if !Debug && listenerCount.Load() == 0 && measuringCount.Load() == 0 {
		return src.getIn(nil)
	}
	return src.getIn(peekCurrent())
}

func GetIn[T any](sc *Scope, src Source[T]) T { return src.getIn(sc) }

func GetAny(src AnyReader) any {
	if !Debug && listenerCount.Load() == 0 && measuringCount.Load() == 0 {
		return src.getAnyIn(nil)
	}
	return src.getAnyIn(peekCurrent())
}

// Peek reads src without subscribing the running computation. A layout or
// paint being recorded still learns of the read, as it does of one made in
// Untrack: what was measured or drawn from the value is stale once src
// changes, whether or not anything subscribed to it.
func Peek[T any](src Source[T]) T {
	if !Debug && measuringCount.Load() == 0 {
		return src.getIn(nil)
	}
	sc := peekCurrent()
	if sc == nil || (sc.listener == nil && sc.depsTarget == nil && !sc.building) {
		return src.getIn(sc)
	}
	g := BeginUntrack()
	defer g.End()
	return src.getIn(g.sc)
}

func Set[T any](dst Binding[T], v T)                 { dst.setIn(peekCurrent(), v) }
func SetIn[T any](sc *Scope, dst Binding[T], v T)    { dst.setIn(sc, v) }
func Update[T any](dst *StateValue[T], fn func(T) T) { dst.update(fn) }

// Contextual readers use the caller's environment when supplied.
type Contextual[T any] interface{ readContext(any) T }

func ReadContext[T any](src Contextual[T], ctx any) T { return src.readContext(ctx) }

type ContextualAny interface{ readAnyContext(any) any }

func ReadAnyContext(src ContextualAny, ctx any) any { return src.readAnyContext(ctx) }

// Projection pairs a shared evaluator with its argument without allocating a closure per value.
type Projection[T, V any] struct {
	eval  *func(any, V) T
	value V
}

func Project[T, V any](fn *func(any, V) T, v V) Projection[T, V] { return Projection[T, V]{fn, v} }
func (p Projection[T, V]) Valid() bool                           { return p.eval != nil }
func (p Projection[T, V]) readContext(ctx any) T {
	if p.eval == nil {
		panic("ggui: read of zero Lifted source")
	}
	return (*p.eval)(ctx, p.value)
}
func (p Projection[T, V]) readAnyContext(ctx any) any { return p.readContext(ctx) }
func (p Projection[T, V]) getIn(*Scope) T             { return p.readContext(nil) }
func (p Projection[T, V]) getAnyIn(*Scope) any        { return p.readContext(nil) }

type reader[T any] func() T

func (r reader[T]) getIn(*Scope) T        { return r() }
func (r reader[T]) getAnyIn(*Scope) any   { return r() }
func Reader[T any](fn func() T) Source[T] { return reader[T](fn) }

type binding[T any] struct {
	Source[T]
	set func(T)
}

func (b *binding[T]) bindingKey() any                  { return b }
func (b *binding[T]) setIn(_ *Scope, v T)              { b.set(v) }
func Bind[T any](get func() T, set func(T)) Binding[T] { return &binding[T]{Reader(get), set} }
