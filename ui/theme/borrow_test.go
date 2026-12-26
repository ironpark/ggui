package theme_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

// The compiler can infer the internal parameter type even outside ggui.
func zeroBorrow[T any](fn func(T) *theme.Theme) *theme.Theme {
	var zero T
	return fn(zero)
}

func zeroBorrowEnv[T any](fn func(ggui.Env, T) *theme.Theme) *theme.Theme {
	var zero T
	return fn(ggui.Env{}, zero)
}

func TestInferredZeroTokenCannotBorrowTheme(t *testing.T) {
	t.Parallel()
	assertPanics := func(t *testing.T, name string, fn func()) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if recover() == nil {
					t.Fatalf("borrowed shared theme via %s with a zero token", name)
				}
			}()
			fn()
		})
	}

	inv := (theme.Config{MenuColor: theme.MenuColorInverted}).Light()
	assertPanics(t, "InternalDefault", func() { zeroBorrow(theme.InternalDefault) })
	assertPanics(t, "InternalOf", func() { zeroBorrowEnv(theme.InternalOf) })
	assertPanics(t, "InternalMenu/default", func() { zeroBorrow(theme.Default().InternalMenu) })
	assertPanics(t, "InternalMenu/inverted", func() { zeroBorrow(inv.InternalMenu) })
	assertPanics(t, "InternalMenu/nil", func() { zeroBorrow((*theme.Theme)(nil).InternalMenu) })
}
