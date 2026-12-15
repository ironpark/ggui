package widgetseal

// Token seals ggui.Widget so external packages construct custom widgets via
// ggui.Custom or ggui.Leaf rather than implementing Layout/Paint directly.
type Token struct{}

// Impl is embedded (0 bytes) by internal built-in widgets inside this module
// to satisfy ggui.Widget without exposing Layout or Paint on the interface.
type Impl struct{}

func (Impl) GGUIWidget(Token) {}
