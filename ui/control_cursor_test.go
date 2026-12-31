package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestControlCursorFollowsTheTheme(t *testing.T) {
	t.Parallel()
	for _, want := range []ggui.CursorShape{ggui.CursorShapeDefault, ggui.CursorShapePointer} {
		th := theme.Default().Set(ui.ControlCursorKey, want)
		page := widget.Column(
			ui.Button("Press", func(ggui.UI) {}),
			ui.Button("Off", func(ggui.UI) {}).Disabled(true),
			ui.Menu("File", ui.MenuItem("Open", nil)),
		).Gap(8)
		p := ggui.NewProbe(theme.ProvideStatic(th, widget.Padding(page, 20)), ggui.Sz(300, 300))
		over := func(role ggui.Role, name string) ggui.CursorShape {
			p.Move(find(t, p, role, name).Center())
			return p.Cursor()
		}
		if got := over(ggui.RoleButton, "Press"); got != want {
			t.Errorf("cursor = %v over a button, want %v", got, want)
		}
		off, ok := p.FindText("Off")
		if !ok {
			t.Fatal("no text of the disabled button")
		}
		p.Move(off.Rect.Center())
		if got := p.Cursor(); got != ggui.CursorShapeDefault {
			t.Errorf("cursor = %v over a disabled button, want default", got)
		}
		p.Tap("File")
		p.Advance(time.Second)
		if got := over(ggui.RoleMenuItem, "Open"); got != want {
			t.Errorf("cursor = %v over a menu row, want %v", got, want)
		}
		p.Close()
	}
}
