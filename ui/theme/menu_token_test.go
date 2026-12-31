package theme_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

// A token Set on a theme whose menus are drawn in another is there in the
// menus too, and in neither of the theme it was derived from.
func TestSetReachesTheMenuTheme(t *testing.T) {
	t.Parallel()
	key := ggui.NewEnvKey[int]("test token")
	base := theme.Config{MenuColor: theme.MenuColorInverted}.Light()
	th := base.Set(key, 7)
	if v, ok := th.Menu().Get(key); !ok || v != 7 {
		t.Fatalf("the menu theme has %v, %v, want 7", v, ok)
	}
	if _, ok := base.Menu().Get(key); ok {
		t.Fatal("Set changed the menu theme of the theme it was called on")
	}
	if th.Menu().Popover == th.Popover {
		t.Fatal("the menus are no longer inverted")
	}
}
