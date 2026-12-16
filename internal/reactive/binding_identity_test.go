package reactive

import "testing"

// Built-in bindings use their own pointer as the key for a layout commit.
func TestBindingKey(t *testing.T) {
	type model struct{ N int }
	s := NewStore(model{})
	state := State(0)
	for name, b := range map[string]Binding[int]{
		"State":      state,
		"Lens":       state.Lens(func(n int) int { return n }, func(_, n int) int { return n }),
		"Bind":       Bind(func() int { return 0 }, func(int) {}),
		"SelectBind": SelectBind(s, func(m *model) int { return m.N }, func(m *model, n int) { m.N = n }),
	} {
		if key := BindingKey(b); key != b {
			t.Errorf("%s key = %v, want binding %v", name, key, b)
		}
	}
}
