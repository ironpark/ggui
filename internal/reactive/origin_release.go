//go:build !ggui_debug

package reactive

// Recording where every effect was created costs a stack walk per effect,
// so only the ggui_debug build does it; see origin_debug.go and ErrCycle.

// Debug reports whether this build records effect origins.
const Debug = false

// debugOrigin occupies zero bytes in release builds; see origin_debug.go.
// It must not be the last field of Computation (Go pads trailing zero-sized fields).
//
//lint:ignore U1000 only a ggui_debug build records computation origins
type debugOrigin struct{}

func (*Computation) setOrigin(string)  {}
func (*Computation) getOrigin() string { return "" }

func effectOrigin() string { return "" }

// Origin returns where the code outside ggui that called in sits, in a
// ggui_debug build; "" otherwise.
func Origin() string { return "" }

func reportSnapshot() {}
