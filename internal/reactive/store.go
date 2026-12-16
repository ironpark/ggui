package reactive

// Store makes a plain model observable through Select. UI.Edit publishes
// each change once, including nested edits. Call Changed after modifying
// the model outside an edit.
//
//	store := ggui.NewStore(Editor{})
//	title := ggui.Select(store, func(e *Editor) string { return e.Title })
//	save := ui.Button("Save", ggui.StoreAction(store, (*Editor).Save))
type Store[M any] struct {
	// It is first because it is empty outside a ggui_debug build, and an
	// empty field that ends a struct is padded to a word.
	//lint:ignore U1000 only a ggui_debug build checks a store
	storeChecks
	model   M
	version *StateValue[uint64]
	depth   int // how many edits are running, so nested ones publish once
}

// NewStore wraps model.
func NewStore[M any](model M) *Store[M] {
	s := &Store[M]{model: model, version: State[uint64](0)}
	watchStore(s)
	return s
}

// Model returns a pointer to the model, to read in an event handler or a test.
// Reading it is not followed; select what the UI shows.
func (s *Store[M]) Model() *M { return &s.model }

// Edit runs fn on a pointer to the model and then publishes the change, once
// however many edits fn itself runs.
func Edit[M any](s *Store[M], fn func(*M)) {
	s.depth++
	defer func() {
		if s.depth--; s.depth == 0 {
			s.Changed()
		}
	}()
	fn(&s.model)
}

// Changed publishes a change made to the model outside Edit. Inside one
// it is left to the outermost Edit.
func (s *Store[M]) Changed() {
	if s.depth == 0 {
		Update(s.version, func(n uint64) uint64 { return n + 1 })
	}
}

// Select is the part of the store's model fn picks, computed again when the
// store publishes a change and passed on to its readers only when it
// differs, by its Equal method or ==, or as WithEqual says.
func Select[M, T any](s *Store[M], fn func(*M) T) *DerivedValue[T] {
	d := Derived(func() T {
		Get(s.version)
		return fn(&s.model)
	})
	watchSelect(s, d, fn)
	return d
}

// SelectBind is a Binding over the part of the model get picks: a control
// shows it and hands an edit to set, which runs as an Edit.
func SelectBind[M, T any](s *Store[M], get func(*M) T, set func(*M, T)) Binding[T] {
	// A pointer, as every other Binding is, so that a binding handed to
	// two places is one: comparable, and a key a write can be held under.
	return &storeBinding[M, T]{Select(s, get), s, set}
}

type storeBinding[M, T any] struct {
	value *DerivedValue[T]
	store *Store[M]
	set   func(*M, T)
}

func (b *storeBinding[M, T]) bindingKey() any { return b }

func (b storeBinding[M, T]) getIn(sc *Scope) T    { return GetIn(sc, b.value) }
func (b storeBinding[M, T]) setIn(sc *Scope, v T) { Edit(b.store, func(m *M) { b.set(m, v) }) }

func (b storeBinding[M, T]) getAnyIn(sc *Scope) any { return b.getIn(sc) }
