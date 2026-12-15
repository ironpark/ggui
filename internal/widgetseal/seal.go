package widgetseal

// Token seals ggui.Widget so external packages construct custom widgets via
// ggui.Custom or ggui.Leaf rather than implementing Layout/Paint directly.
type Token struct{ borrow bool }

// Borrow authorizes direct access to immutable control data. Merely naming
// an internal type in a public signature is not sufficient here: external
// generic functions can infer that type and supply its zero value.
func Borrow() Token { return Token{borrow: true} }

func (t Token) CheckBorrow() {
	if !t.borrow {
		panic("ggui: invalid internal borrow token")
	}
}

// Impl is embedded (0 bytes) by internal built-in widgets inside this module
// to satisfy ggui.Widget without exposing Layout or Paint on the interface.
type Impl struct{}

func (Impl) GGUIWidget(Token) {}
