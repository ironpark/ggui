package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestDialogAndSheetWithSameExplicitKeyKeepSeparateFocusTraps(t *testing.T) {
	t.Parallel()
	dlgOpen := ggui.State(true)
	sheetOpen := ggui.State(true)
	dlgClicks, sheetClicks := 0, 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			ui.Dialog(dlgOpen, ui.Button("DlgBtn", func() { dlgClicks++ })).CloseButton(false).Key("same"),
			ui.Sheet(sheetOpen, ui.Button("SheetBtn", func() { sheetClicks++ })).CloseButton(false).Key("same"),
		)
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Advance(0)
	p.Advance(time.Second)

	// Sheet painted second is on top: Tab must stay inside Sheet, Enter activates SheetBtn only.
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if sheetClicks != 1 || dlgClicks != 0 {
		t.Fatalf("same-key Dialog and Sheet shared FocusTrap: sheet=%d dlg=%d, want 1, 0", sheetClicks, dlgClicks)
	}
}

func TestNestedModalEscapeRestoresOuterOpenerFocus(t *testing.T) {
	t.Parallel()
	outerOpen := ggui.State(false)
	innerOpen := ggui.State(false)
	var clicks []string

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			ui.Button("Open Outer", func() {
				clicks = append(clicks, "page")
				outerOpen.Set(true)
			}),
			ui.Dialog(outerOpen, widget.Column(
				ui.Button("First", func() { clicks = append(clicks, "first") }),
				ui.Button("Open Inner", func() {
					clicks = append(clicks, "opener")
					innerOpen.Set(true)
				}),
			)).Name("Outer").CloseButton(false).Key("outer"),
			ui.Dialog(innerOpen, ui.Button("Inner Action", func() {
				clicks = append(clicks, "inner")
			})).Name("Inner").CloseButton(false).Key("inner"),
		)
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Advance(0)

	// Open outer modal from page button.
	openOuter, ok := p.Find("Open Outer")
	if !ok {
		t.Fatal("Open Outer button not found")
	}
	p.Click(openOuter.Center())
	p.Advance(time.Second)

	// Move focus inside outer modal to "Open Inner" (second button) and activate it.
	openInner, ok := p.Find("Open Inner")
	if !ok {
		t.Fatal("Open Inner button not found")
	}
	p.Click(openInner.Center())
	p.Advance(time.Second)

	// Escape closes inner modal: focus must return to "Open Inner", NOT "First".
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Advance(time.Second)
	clicks = nil
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if len(clicks) != 1 || clicks[0] != "opener" {
		t.Fatalf("after closing inner modal, Enter triggered %v, want [opener]", clicks)
	}

	// Closing inner again (reopened by Enter above), then closing outer must return focus to page button.
	p.Advance(time.Second)
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Advance(time.Second)
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Advance(time.Second)
	clicks = nil
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if len(clicks) != 1 || clicks[0] != "page" {
		t.Fatalf("after closing outer modal, Enter triggered %v, want [page]", clicks)
	}
}
