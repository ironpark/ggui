package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestDialogAndSheetKeepSeparateFocusTraps(t *testing.T) {
	t.Parallel()
	dlgOpen := ggui.State(true)
	sheetOpen := ggui.State(true)
	dlgClicks, sheetClicks := 0, 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(sheetOpen, ui.Sheet(ui.SheetRight, ui.Button("SheetBtn", func(ggui.UI) { sheetClicks++ })).CloseButton(false))
			b.Present(dlgOpen, ui.Dialog("", ui.Button("DlgBtn", func(ggui.UI) { dlgClicks++ })).CloseButton(false))
			return ggui.Empty()
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()

	// Dialog is on LayerModal (30) above Sheet on LayerSheet (20): Tab/Enter hits DlgBtn only.
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if dlgClicks != 1 || sheetClicks != 0 {
		t.Fatalf("Dialog (LayerModal) and Sheet (LayerSheet) FocusTrap order wrong: dlg=%d sheet=%d, want 1, 0", dlgClicks, sheetClicks)
	}
}

func TestNestedModalEscapeRestoresOuterOpenerFocus(t *testing.T) {
	t.Parallel()
	outerOpen := ggui.State(false)
	innerOpen := ggui.State(false)
	var clicks []string

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(outerOpen, ui.Dialog("", widget.Column(
				ui.Button("First", func(ggui.UI) { clicks = append(clicks, "first") }),
				ui.Button("Open Inner", func(ggui.UI) {
					clicks = append(clicks, "opener")
					reactive.Set(innerOpen, true)
				}),
			)).Name("Outer").CloseButton(false))
			b.Present(innerOpen, ui.Dialog("", ui.Button("Inner Action", func(ggui.UI) {
				clicks = append(clicks, "inner")
			})).Name("Inner").CloseButton(false))
			return ui.Button("Open Outer", func(ggui.UI) {
				clicks = append(clicks, "page")
				reactive.Set(outerOpen, true)
			})
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()

	// Open outer modal from page button.
	openOuter, ok := p.Find("Open Outer")
	if !ok {
		t.Fatal("Open Outer button not found")
	}
	p.Click(openOuter.Center())
	p.Frame()

	// Move focus inside outer modal to "Open Inner" (second button) and activate it.
	openInner, ok := p.Find("Open Inner")
	if !ok {
		t.Fatal("Open Inner button not found")
	}
	p.Click(openInner.Center())
	p.Frame()

	// Escape closes inner modal: focus must return to "Open Inner", NOT "First".
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Frame()
	clicks = nil
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if len(clicks) != 1 || clicks[0] != "opener" {
		t.Fatalf("after closing inner modal, Enter triggered %v, want [opener]", clicks)
	}

	// Closing inner again (reopened by Enter above), then closing outer must return focus to page button.
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Frame()
	clicks = nil
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if len(clicks) != 1 || clicks[0] != "page" {
		t.Fatalf("after closing outer modal, Enter triggered %v, want [page]", clicks)
	}
}
