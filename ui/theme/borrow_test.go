package theme_test

import (
	"github.com/ironpark/ggui/ui/theme"
	"testing"
)

// The compiler can infer the internal parameter type even outside ggui.
func zeroBorrow[T any](fn func(T) *theme.Theme) *theme.Theme {
	var zero T
	return fn(zero)
}

func TestInferredZeroTokenCannotBorrowTheme(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("borrowed shared default with a zero token")
		}
	}()
	zeroBorrow(theme.InternalDefault)
}
