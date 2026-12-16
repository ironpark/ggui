package reactive

import (
	"reflect"
	"testing"
)

// Every Binding is a pointer, so that one handed to two places is one
// binding: comparable, and a key a write is held under until a layout
// ends (see AfterLayout), as a widget measuring its size into a binding
// holds it.
func TestEveryBindingIsAPointer(t *testing.T) {
	type model struct{ N int }
	s := NewStore(model{})
	state := State(0)
	for name, b := range map[string]any{
		"State":      state,
		"Lens":       state.Lens(func(n int) int { return n }, func(_, n int) int { return n }),
		"Bind":       Bind(func() int { return 0 }, func(int) {}),
		"SelectBind": SelectBind(s, func(m *model) int { return m.N }, func(m *model, n int) { m.N = n }),
	} {
		if k := reflect.ValueOf(b).Kind(); k != reflect.Pointer {
			t.Errorf("%s is a %v, want a pointer", name, k)
		}
	}
}
