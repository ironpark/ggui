package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/examples/internal/offscreen"
	"github.com/ironpark/ggui/fonts/gofont"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// This catalog deliberately excludes the recently added charts, Carousel and OTP,
// and framework-only demonstrations. It exercises the actual gallery widgets.
var auditNames = []string{
	"Popover", "Navigation menu", "Code block", "Trace", "Range slider", "Toggle and label", "Native select", "Drawer snapping", "RTL controls", "Tabs modes", "Calendar modes", "Multiple combobox",
	"Buttons", "Text", "Field", "Choices", "Menubar", "Calendar", "Date picker",
	"Context menu", "Search and commands", "Notices and empty states", "Loading and shortcuts",
	"Toast", "Dialog", "Progress", "Collapsible", "Pagination", "Accordion", "Tabs", "Resizable",
	"Data Table", "Table", "Sheets and drawers", "Sidebar", "Groups and addons", "Profile and media",
	"Attachment", "Bubble", "Message", "Marker", "Message Scroller", "Questionnaire", "Control states",
	"Facet icons", "Theme presets", "Card", "Form layout", "Validation states", "Choice cards", "Dropdown menu", "Input group", "Tooltip", "Alert dialog",
}

// actionNames is the control each example activates for its alternate
// state, and hoverNames the one the pointer rests on.
var actionNames = map[string]string{"Multiple combobox": "Languages", "Popover": "Edit profile", "Navigation menu": "Explore", "Code block": "Copy code", "Trace": "Build application", "Native select": "Delivery speed", "Drawer snapping": "Try drawer snapping", "Toggle and label": "Bold", "Data Table": "Select row p2", "Table": "Grace", "Accordion": "Keyboard controls", "Collapsible": "Delivery preferences", "Dialog": "Reset form…", "Sheets and drawers": "Open filters", "Date picker": "Stay dates", "Menubar": "File", "Choices": "Choose fruit", "Toast": "Warning", "Progress": "Advance download", "Tabs": "Details", "Search and commands": "Commands…", "Groups and addons": "Lock alignment", "Sidebar": "Toggle Sidebar", "Control states": "Enabled switch", "Dropdown menu": "Open menu", "Alert dialog": "Allow notifications…", "Form layout": "Time zone", "Context menu": "Project notes actions", "Choice cards": "Virtual machine"}

var hoverNames = map[string]string{"Buttons": "Hover for help", "Profile and media": "Details", "Tooltip": "Left"}

type galleryAudit struct {
	dir   string
	names []string
	index int
}

// step audits one example in one theme, style and width.
func (g *galleryAudit) step() (bool, error) {
	name := g.names[g.index%len(g.names)]
	dark := g.index/len(g.names)%2 == 1
	width := 640
	if g.index/(len(g.names)*2)%2 == 1 {
		width = 320
	}
	now := time.Unix(100, 0)
	restore := ggui.SetClock(func() time.Time { return now })
	defer restore()
	style := theme.StyleNova
	if g.index/(len(g.names)*4) == 1 {
		style = theme.StyleRhea
	}
	preset := theme.Preset{Base: theme.BaseNeutral, Accent: theme.AccentBase, Style: style}
	th := preset.For(dark)
	mode := "light"
	if dark {
		mode = "dark"
	}
	app := ggui.ProbeBuilder(func() ggui.Widget {
		build, _ := newGalleryPreview(func(entries []ggui.Widget) ggui.Widget {
			var widgets []ggui.Widget
			if name == "Control states" {
				widgets = append(widgets, auditControlStates())
			}
			for _, entry := range entries {
				if p, ok := entry.(*componentPreview); ok {
					if p.title == name {
						widgets = append(widgets, p)
					}
				} else {
					widgets = append(widgets, entry)
				}
			}
			return widget.Stack(widgets...)
		}, th)
		return build()
	}, ggui.Sz(width, 1200)).Setup(func() { ggui.SetDefaultMonoFont(gofont.Mono()) })
	defer app.Close()
	img := ggfx.NewImage(width, 1200)
	defer img.Deallocate()
	draw := func() {
		img.Fill(th.Bg)
		app.Draw(img)
	}
	for range 3 {
		draw()
		now = now.Add(time.Second)
	}
	stem := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	// The first failure is kept; the audit goes on to the end of the step.
	var err error
	save := func(state string) {
		if e := offscreen.SavePNG(filepath.Join(g.dir, fmt.Sprintf("%s-%s-%s-%d-%s.png", stem, style, mode, width, state)), img); err == nil {
			err = e
		}
	}
	save("initial")
	// Activate a real accessible control where the example has a meaningful
	// alternate state. Capture both the transition and its settled appearance.
	if target, ok := actionNames[name]; ok {
		var node ggui.SemNode
		found := false
		for _, candidate := range app.Semantics().Nodes("") {
			if candidate.Name == target && candidate.Actions&(ggui.ActionPress|ggui.ActionExpand) != 0 {
				node, found = candidate, true
				break
			}
		}
		if !found {
			return false, fmt.Errorf("%s: missing action %q", name, target)
		}
		action := ggui.ActionPress
		if node.Actions&ggui.ActionExpand != 0 {
			action = ggui.ActionExpand
		}
		app.PerformAction(node.ID, ggui.SemanticsAction{Kind: action})
	}

	if target, ok := hoverNames[name]; ok {
		node, ok := app.Find(target)
		if !ok {
			return false, fmt.Errorf("missing hover target %s", target)
		}
		app.Move(node.Center())
		now = now.Add(600 * time.Millisecond)
		draw()
	}

	for _, state := range []struct {
		name  string
		delay time.Duration
	}{{"active", 60 * time.Millisecond}, {"settled", time.Second}} {
		draw()
		now = now.Add(state.delay)
		draw()
		save(state.name)
	}
	app.Move(ggui.Pt(-1, -1))
	app.Type(ggui.Mods{}, ggui.KeyEscape)
	if name == "Accordion" {
		app.Tap("Keyboard controls")
	}
	if name == "Collapsible" {
		app.Tap("Delivery preferences")
	}
	draw()
	now = now.Add(60 * time.Millisecond)
	draw()
	save("exit")

	if name == "Data Table" {
		perform := func(label string, action ggui.SemanticsAction) {
			node, ok := app.Semantics().Find("", label)
			if !ok {
				if err == nil {
					err = fmt.Errorf("data table: missing %q", label)
				}
				return
			}
			app.PerformAction(node.ID, action)
			draw()
			now = now.Add(time.Second)
			draw()
		}
		perform("Sort Email", ggui.SemanticsAction{Kind: ggui.ActionPress})
		save("sorted")
		perform("Filter rows", ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "missing"})
		save("empty")
		perform("Filter rows", ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "example"})
		save("filtered")
		perform("Next", ggui.SemanticsAction{Kind: ggui.ActionPress})
		save("next-page")
		perform("Columns", ggui.SemanticsAction{Kind: ggui.ActionExpand})
		save("columns")
	}

	g.index++
	if err != nil {
		return false, err
	}
	return g.index == len(g.names)*8, nil
}
func renderGalleryAudit(dir, only string) error {
	names := auditNames
	if only != "" {
		names = nil
		for name := range strings.SplitSeq(only, ",") {
			name = strings.TrimSpace(name)
			if !slices.Contains(auditNames, name) {
				return fmt.Errorf("unknown audit example %q", name)
			}
			names = append(names, name)
		}
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	g := &galleryAudit{dir: dir, names: names}
	return offscreen.Run(g.step)
}

func auditControlStates() ggui.Widget {
	on, off := ggui.State(true), ggui.State(false)
	text := ggui.State("invalid@example")
	return ui.Card(widget.Column(
		ui.Title("Control states"),
		widget.Wrap(
			ui.Checkbox(on, "Checked"),
			ui.Checkbox(on, "Disabled checked").Disabled(true),
			ui.Checkbox(ggui.State(false), "Disabled empty").Disabled(true),
		).Gap(12),
		widget.Wrap(ui.Radio(on, true, "Selected"), ui.Radio(on, true, "Disabled selected").Disabled(true)).Gap(12),
		widget.Wrap(
			ui.Switch(off, "Enabled switch"),
			ui.Switch(on, "Disabled on").Disabled(true),
			ui.Switch(ggui.State(false), "Disabled off").Disabled(true),
		).Gap(12),
		widget.Wrap(ui.Button("Primary", nil), ui.Button("Delete", nil).Destructive(), ui.Button("Disabled", nil).Disabled(true)).Gap(8),
		widget.Wrap(ui.ThemeSwitch(ggui.State(false)), ui.ThemeSwitch(ggui.State(true)).Disabled(true)).Gap(12),
		ui.Field("Email", ui.TextField(text)).BindError(ggui.State("Enter a valid email address.")),
		ui.Slider(ggui.State(.5), 0, 1).Disabled(true),
		ui.Progress(ggui.State(.6)),
	).Gap(20).Stretch())
}
