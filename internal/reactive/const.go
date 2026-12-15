package reactive

type constant[T any] struct {
	value T
}

func (c constant[T]) getIn(sc *Scope) T      { return c.value }
func (c constant[T]) getAnyIn(sc *Scope) any { return c.value }

// Const supplies a fixed value to an API that takes a Readable or Source.
// Ordinary widget setters take literals directly. Referenced data in v is not deep-copied.
func Const[T any](v T) Source[T] { return constant[T]{value: v} }
