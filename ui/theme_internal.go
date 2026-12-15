package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/theme"
)

// These pointers are shared across controls. Never mutate them or pass them
// directly to an application callback.
func themeOf(env ggui.Env) *theme.Theme { return theme.InternalOf(env, widgetseal.Borrow()) }
func themeOrDefault(t *theme.Theme) *theme.Theme {
	if t == nil {
		return theme.InternalDefault(widgetseal.Borrow())
	}
	return t
}
