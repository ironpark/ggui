package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestTabEntryBindDisabled(t *testing.T) {
	t.Parallel()
	selected := ggui.State(0)
	locked := ggui.State(true)

	root := ui.Tabs(selected,
		ui.Tab("Overview", widget.Text("overview")),
		ui.Tab("Danger", widget.Text("danger")).BindDisabled(locked),
	)
	p := ggui.NewProbe(root, ggui.Sz(320, 140))
	defer p.Close()

	// Locked tab ignores clicks and reports disabled semantics.
	node, ok := p.Semantics().Find(ggui.RoleTab, "Danger")
	if !ok {
		t.Fatal("missing Danger tab")
	}
	if !node.Disabled {
		t.Fatalf("Danger tab Disabled = false, want true")
	}
	p.Click(node.Rect.Center())
	if got := reactive.Peek(selected); got != 0 {
		t.Fatalf("selected = %d after clicking disabled tab, want 0", got)
	}

	// Unlock reactively without rebuilding Tabs.
	reactive.Set(locked, false)
	p.Frame()
	node, _ = p.Semantics().Find(ggui.RoleTab, "Danger")
	if node.Disabled {
		t.Fatalf("Danger tab Disabled = true after unlock, want false")
	}
	p.Click(node.Rect.Center())
	if got := reactive.Peek(selected); got != 1 {
		t.Fatalf("selected = %d after clicking unlocked tab, want 1", got)
	}
}

func TestAccordionEntryBindDisabled(t *testing.T) {
	t.Parallel()
	open := ggui.State([]string(nil))
	locked := ggui.State(true)

	root := ui.Accordion(open,
		ui.AccordionItem("a", "Section A", widget.Text("body a")).BindDisabled(locked),
	)
	p := ggui.NewProbe(root, ggui.Sz(320, 160))
	defer p.Close()

	node, ok := p.Semantics().Find(ggui.RoleDisclosure, "Section A")
	if !ok {
		t.Fatal("missing Section A")
	}
	if !node.Disabled {
		t.Fatalf("Section A Disabled = false, want true")
	}
	p.Click(node.Rect.Center())
	if len(reactive.Peek(open)) != 0 {
		t.Fatalf("open = %v while disabled, want empty", reactive.Peek(open))
	}

	reactive.Set(locked, false)
	p.Frame()
	node, _ = p.Semantics().Find(ggui.RoleDisclosure, "Section A")
	if node.Disabled {
		t.Fatalf("Section A Disabled = true after unlock, want false")
	}
	p.Click(node.Rect.Center())
	if got := reactive.Peek(open); len(got) != 1 || got[0] != "a" {
		t.Fatalf("open = %v after unlock click, want [a]", got)
	}
}

func TestSidebarEntryBindDisabledAndBindBadge(t *testing.T) {
	t.Parallel()
	selected := ggui.State("home")
	locked := ggui.State(true)
	badge := ggui.State("3")

	root := ui.Sidebar(selected,
		ui.SidebarItem("home", "Home"),
		ui.SidebarItem("inbox", "Inbox").BindDisabled(locked).BindBadge(badge),
	)
	p := ggui.NewProbe(widget.Row(root, widget.Expanded(widget.EmptyBox())), ggui.Sz(400, 200))
	defer p.Close()

	node, ok := p.Semantics().Find(ggui.RoleTab, "Inbox")
	if !ok {
		t.Fatal("missing Inbox item")
	}
	if !node.Disabled {
		t.Fatalf("Inbox Disabled = false, want true")
	}
	if node.Description != "3" {
		t.Fatalf("Inbox Description = %q, want %q", node.Description, "3")
	}
	p.Click(node.Rect.Center())
	if got := reactive.Peek(selected); got != "home" {
		t.Fatalf("selected = %q after clicking disabled item, want home", got)
	}

	// Update badge to empty and unlock item reactively.
	reactive.Set(badge, "")
	reactive.Set(locked, false)
	p.Frame()
	node, _ = p.Semantics().Find(ggui.RoleTab, "Inbox")
	if node.Disabled || node.Description != "" {
		t.Fatalf("after unlock+empty badge: disabled=%v desc=%q", node.Disabled, node.Description)
	}

	// Update badge back to non-empty and select item.
	reactive.Set(badge, "9")
	p.Frame()
	node, _ = p.Semantics().Find(ggui.RoleTab, "Inbox")
	if node.Description != "9" {
		t.Fatalf("Inbox Description = %q, want %q", node.Description, "9")
	}
	p.Click(node.Rect.Center())
	if got := reactive.Peek(selected); got != "inbox" {
		t.Fatalf("selected = %q after clicking unlocked item, want inbox", got)
	}
}

func TestCommandEntryBindDisabled(t *testing.T) {
	t.Parallel()
	query := ggui.State("")
	locked := ggui.State(true)
	ran := 0

	root := ui.Command(query,
		ui.CommandItem("Deploy", ggui.Do(func() { ran++ })).BindDisabled(locked),
	)
	p := ggui.NewProbe(root, ggui.Sz(360, 240))
	defer p.Close()

	node, ok := p.Semantics().Find("", "Deploy")
	if !ok {
		t.Fatal("missing Deploy command")
	}
	p.Click(node.Rect.Center())
	if ran != 0 {
		t.Fatalf("ran = %d while disabled, want 0", ran)
	}

	reactive.Set(locked, false)
	p.Frame()
	node, _ = p.Semantics().Find("", "Deploy")
	p.Click(node.Rect.Center())
	if ran != 1 {
		t.Fatalf("ran = %d after unlock click, want 1", ran)
	}
}

func TestEntryBindLastAssignmentWinsAndNilPanics(t *testing.T) {
	t.Parallel()
	locked := ggui.State(true)
	badge := ggui.State("7")

	// Literal Disabled(false) clears BindDisabled(locked).
	selected := ggui.State(0)
	tabs := ui.Tabs(selected,
		ui.Tab("One", nil),
		ui.Tab("Two", nil).BindDisabled(locked).Disabled(false),
	)
	p := ggui.NewProbe(tabs, ggui.Sz(280, 100))
	defer p.Close()
	node, _ := p.Semantics().Find(ggui.RoleTab, "Two")
	if node.Disabled {
		t.Fatalf("literal Disabled(false) after BindDisabled did not clear reader")
	}

	// Literal Badge("ok") clears BindBadge(badge).
	sbSel := ggui.State("a")
	sb := ui.Sidebar(sbSel, ui.SidebarItem("a", "Alpha").BindBadge(badge).Badge("ok"))
	p2 := ggui.NewProbe(widget.Row(sb, widget.Expanded(widget.EmptyBox())), ggui.Sz(400, 120))
	defer p2.Close()
	reactive.Set(badge, "99")
	p2.Frame()
	node2, _ := p2.Semantics().Find(ggui.RoleTab, "Alpha")
	if node2.Description != "ok" {
		t.Fatalf("literal Badge after BindBadge: desc = %q, want ok", node2.Description)
	}

	// Nil readers panic eagerly.
	cases := []struct {
		name string
		fn   func()
	}{
		{"TabEntry.BindDisabled", func() { _ = ui.Tab("x", nil).BindDisabled(nil) }},
		{"AccordionEntry.BindDisabled", func() { _ = ui.AccordionItem("k", "t", nil).BindDisabled(nil) }},
		{"SidebarEntry.BindDisabled", func() { _ = ui.SidebarItem("k", "t").BindDisabled(nil) }},
		{"SidebarEntry.BindBadge", func() { _ = ui.SidebarItem("k", "t").BindBadge(nil) }},
		{"CommandEntry.BindDisabled", func() { _ = ui.CommandItem("t", nil).BindDisabled(nil) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s(nil) did not panic", tc.name)
				}
			}()
			tc.fn()
		})
	}
}
