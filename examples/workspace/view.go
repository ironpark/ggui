package main

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chart"
	"github.com/ironpark/ggui/widget"
)

func build(m *model) ggui.Widget {
	return ggui.Component(func(b ggui.Build) ggui.Widget {
		port := b.Port()
		var lastToast ggui.Cleanup
		showToast := func(t ui.ToastEntry) {
			port.Post(func(u ggui.UI) {
				if lastToast != nil {
					lastToast()
				}
				lastToast = t.Show(u)
			})
		}

		b.Present(m.Editing, taskEditor(m, func() {
			if m.save() {
				showToast(ui.Toast("Task saved", "The list and insights are up to date."))
			}
		}))
		b.Present(m.Confirm, ui.AlertDialog("Delete selected task?", "This removes the task from this workspace.").
			Confirm("Delete task", func(ggui.UI) {
				m.delete()
				showToast(ui.Toast("Task deleted", "The remaining tasks are unchanged."))
			}).Destructive())

		page := widget.Column(
			header(m),
			metrics(m),
			progress(m),
			ui.Tabs(m.Tab,
				ui.Tab("Tasks", taskList(m)),
				ui.Tab("Insights", insights(m)),
				ui.Tab("Settings", settings(m)),
			).Line(),
			ui.Caption("⌘/Ctrl+N  New task · F1  Inspector · Changes last until the window closes."),
		).Gap(16).Stretch()
		// The page keeps a readable width at the top of a wide window, and
		// scrolls in a short one.
		centered := widget.Align(widget.Box(page).Width(1120)).Top()
		scrolled := widget.Scroll(widget.Padding(centered, 24))

		return widget.Column(
			widget.Expanded(scrolled),
		).Stretch()
	})
}

func header(m *model) ggui.Widget {
	title := widget.Column(
		widget.Row(ui.Caption("PROJECT / LAUNCH"), ui.Badge("Local demo")).Gap(12),
		ui.Title("Launch workspace").Size(30),
		ui.Caption("A clear view of the work ahead."),
	).Gap(8)
	actions := widget.Row(
		ui.ThemeSwitch(m.Dark),
		ui.Tooltip(ui.Button("New task", func(ggui.UI) { m.create() }), "Create a task (⌘/Ctrl+N)"),
	).Gap(12).Align(widget.AlignCenter)
	return widget.Responsive(680,
		widget.Row(widget.Expanded(title), actions).Gap(24).Align(widget.AlignCenter),
		widget.Column(title, actions).Gap(16).Stretch(),
	)
}

// progress is how much of the release is done.
func progress(m *model) ggui.Widget {
	done := m.Summary.Map(func(s summary) int { return s.Done })
	total := m.Summary.Map(func(s summary) int { return s.Total })
	return widget.Column(
		widget.Row(ui.Caption("RELEASE PROGRESS"), widget.Spacer(), ui.Captionf("%d of %d complete", done, total)),
		ui.Progress(m.Progress).Height(5),
	).Gap(8).Stretch()
}

func metrics(m *model) ggui.Widget {
	card := func(label string, value ggui.Readable[int]) ggui.Widget {
		return widget.Box(ui.Card(widget.Column(
			ui.Caption(label),
			ui.Titlef("%d", value).Size(30),
		).Gap(6)).Pad(16)).BindWidth(m.CardWidth)
	}
	cards := []ggui.Widget{
		card("All tasks", m.Summary.Map(func(s summary) int { return s.Total })),
		card("In progress", m.Summary.Map(func(s summary) int { return s.Active })),
		card("Completed", m.Summary.Map(func(s summary) int { return s.Done })),
	}
	return widget.Responsive(980,
		widget.Wrap(cards...).Gap(12),
		widget.Grid(3, cards...).Gap(8),
	)
}

func taskList(m *model) ggui.Widget {
	noSelection := m.Selected.Map(func(id int) bool { return id == 0 })
	selectedTitle := ggui.Combine(m.Tasks, m.Selected, func(tasks []task, id int) string {
		if item, ok := findTask(tasks, id); ok {
			return "Selected: " + item.Title
		}
		return "Select a row to edit or delete it."
	})
	table := ui.Table(m.Visible, func(item task) int { return item.ID },
		ui.TextCol("Task", func(item task) string { return item.Title }).Grow(3),
		ui.TextCol("Assignee", func(item task) string { return item.Assignee }),
		ui.TextCol("Status", func(item task) string { return item.Status }),
	).BindSelected(m.Selected).RowName(func(item task) string { return item.Title }).Height(210)

	compactList := widget.EachKeyed(m.Visible, func(item task) int { return item.ID },
		func(_ ggui.Build, id int, row ggui.Source[task]) ggui.Widget {
			label := ggui.Map(row, func(item task) string { return item.Title })
			detail := ggui.Map(row, func(item task) string { return item.Assignee + " · " + item.Status })
			return ui.ButtonWith(widget.Column(
				widget.TextOf(label),
				ui.CaptionOf(detail),
			).Gap(4).Stretch(), ggui.SetTo(m.Selected, id)).
				BindName(label).Outline().Pad(12)
		},
	).Gap(8)
	rows := widget.Responsive(620, table, compactList)
	search := ui.TextField(m.Query).Name("Search tasks").Placeholder("Search titles or people…")
	filters := ui.ToggleGroup(m.Filter).
		Options([]string{"All", "Planned", "In progress", "Done"}).Name("Task filter")
	toolbar := widget.Responsive(760,
		widget.Row(widget.Expanded(search), filters).Gap(16).Align(widget.AlignCenter),
		widget.Column(search, widget.Align(filters).Left()).Gap(12).Stretch(),
	)
	selection := ui.CaptionOf(selectedTitle)
	actions := widget.Wrap(
		ui.Button("Edit selected", func(ggui.UI) { m.edit() }).Outline().BindDisabled(noSelection),
		ui.Button("Delete selected", func(ggui.UI) { m.askDelete() }).Outline().BindDisabled(noSelection),
	).Gap(8)
	selectionBar := widget.Responsive(760,
		widget.Row(widget.Expanded(selection), actions).Gap(16).Align(widget.AlignCenter),
		widget.Column(selection, actions).Gap(12).Stretch(),
	)
	return ui.Card(widget.Column(
		widget.Row(
			ui.Title("Tasks").Size(20),
			widget.Spacer(),
			ui.Captionf("%d results", m.Visible.Map(func(tasks []task) int { return len(tasks) })),
		).Align(widget.AlignCenter),
		toolbar,
		selectionBar,
		ui.Divider(),
		ggui.If(m.Visible.Map(func(tasks []task) bool { return len(tasks) != 0 }),
			func() ggui.Widget { return rows },
		).Else(func() ggui.Widget {
			return ui.EmptyState("No matching tasks", "Try another search or create a task.").
				Action(ui.Button("Clear filters", func(ggui.UI) {
					m.Query.Set("")
					m.Filter.Set("All")
				}).Outline())
		}),
	).Gap(16).Stretch()).Pad(20)
}

func taskEditor(m *model, save func()) ui.DialogOverlay {
	title := m.Draft.Field(func(item *task) *string { return &item.Title })
	assignee := m.Draft.Field(func(item *task) *string { return &item.Assignee })
	status := m.Draft.Field(func(item *task) *string { return &item.Status })
	invalid := m.Validation.Map(func(message string) bool { return message != "" })

	return ui.Dialog("Task details", widget.Column(
		ui.Field("Task title", ui.TextField(title).Name("Task title").OnSubmit(func(string) { save() })).
			BindError(m.Validation),
		// Both controls borrow the same options source. Changing the team in
		// Settings updates this list without rebuilding the editor.
		ui.Field("Assignee", ui.Combobox(assignee).BindOptions(m.Team).Name("Task assignee")),
		ui.Field("Status", ui.Select(status).Options(statuses).Name("Task status")),
		widget.Row(
			ui.Button("Cancel edit", func(ggui.UI) { m.Editing.Set(false) }).Outline(),
			ui.Button("Save task", func(ggui.UI) { save() }).BindDisabled(invalid),
		).Gap(8).Justify(widget.JustifyEnd),
	).Gap(16).Stretch()).Width(440)
}

func insights(m *model) ggui.Widget {
	bars := ggui.View(m.Summary, func(s summary) ggui.Widget {
		return chart.Bar([]chart.Datum{
			{Label: "Planned", Values: map[string]float64{"tasks": float64(s.Total - s.Active - s.Done)}},
			{Label: "In progress", Values: map[string]float64{"tasks": float64(s.Active)}},
			{Label: "Done", Values: map[string]float64{"tasks": float64(s.Done)}},
		}, chart.Config{{Key: "tasks", Label: "Tasks"}}).Height(220)
	})
	activity := ggui.View(m.Activity, func(entries []string) ggui.Widget {
		return widget.List(entries, func(entry string) ggui.Widget {
			return widget.Text(entry)
		}).Gap(8)
	})
	return widget.Column(
		ui.Card(widget.Column(
			ui.Title("Work by status").Size(20),
			ui.Caption("All tasks in this workspace, independent of the current filter."),
			bars,
		).Gap(12).Stretch()),
		ui.Card(ui.Collapsible(ggui.State(true), "Recent activity", activity)),
	).Gap(16).Stretch()
}

func settings(m *model) ggui.Widget {
	previewAssignee := ggui.State("Ada")
	return ui.Card(widget.Column(
		ui.Title("Workspace preferences").Size(20),
		ui.Switch(m.Extended, "Include extended team"),
		ui.Field("Available people", ui.Select(previewAssignee).BindOptions(m.Team).Name("Available people")).
			Help("This list and the task editor share a live options source. Existing assignments are preserved."),
		ui.Field("Metric card width", ui.Slider(m.CardWidth, 200, 360).Step(10).Name("Metric card width")).
			Help("Adjust the desktop cards. Narrow windows use three compact, equal columns."),
		ui.Captionf("Card width: %.0f px", m.CardWidth),
		ui.Alert("Try the inspector", "Press F1 to explore layout, hit regions, and the widget tree."),
	).Gap(16).Stretch())
}
