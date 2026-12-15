// Command router shows page and layout routing: a sidebar layout that
// survives navigation, a parameterized project section with its own layout,
// a redirect, scoped not-found screens, and Back/Forward buttons that follow
// history. On the web the location lives in the URL fragment, so the
// browser's own Back button and reloads work too.
//
// The UI lives in routes so main_test.go can drive it with a Probe.
package main

import (
	"fmt"
	"log"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/router"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func routes() *router.Router {
	var r *router.Router
	r = router.New(
		router.Layout("", func(c *router.Context, page ggui.Widget) ggui.Widget {
			return appLayout(r, page)
		},
			router.Page("/", homePage),
			router.Redirect("/home", "/"),
			router.Layout("/projects/:id", projectLayout,
				router.Page("/", overviewPage),
				router.Page("/tasks", tasksPage),
			),
			router.Page("/settings", settingsPage),
			router.NotFound(notFoundPage),
		),
	)
	return r
}

// appLayout is the persistent chrome: history buttons, the sidebar and the
// outlet. It is built once; only the outlet's content switches.
func appLayout(r *router.Router, page ggui.Widget) ggui.Widget {
	back := ui.Button("‹ Back", func(ggui.UI) { r.Back() }).Ghost().BindDisabled(ggui.Not(r.CanBack()))
	forward := ui.Button("Forward ›", func(ggui.UI) { r.Forward() }).Ghost().BindDisabled(ggui.Not(r.CanForward()))
	path := ggui.Derived(func(rd ggui.Read) string { return rd.Get(r.Location()).String() })
	toolbar := widget.Row(back, forward, widget.TextOf(path)).Space(1).Align(widget.AlignCenter)

	sidebar := widget.Column(
		ui.Title("Router"),
		// ActiveExact("/") matches only the root path, unlike ActivePrefix("/").
		navLink(r, "Home", "/", r.ActiveExact("/")),
		navLink(r, "Project 1", "/projects/1", r.ActivePrefix("/projects/1")),
		navLink(r, "Project 2", "/projects/2", r.ActivePrefix("/projects/2")),
		navLink(r, "Settings", "/settings", r.ActivePrefix("/settings")),
		navLink(r, "Old home link", "/home", ggui.Const(false)),
		navLink(r, "Broken link", "/nowhere", ggui.Const(false)),
	).Space(0.5)

	return widget.Box(widget.Row(
		widget.Box(sidebar).Width(200),
		widget.Expanded(widget.Column(toolbar, ui.Card(page).Pad(24)).Space(1)),
	).Space(2)).Pad(16)
}

// navLink is a sidebar entry that stays highlighted while active.
func navLink(r *router.Router, label, url string, active ggui.Readable[bool]) ggui.Widget {
	go_ := func(ggui.UI) {
		if err := r.Navigate(url); err != nil {
			log.Print(err)
		}
	}
	return ggui.If(active, func() ggui.Widget { return ui.Button(label, go_).Secondary() }).
		Else(func() ggui.Widget { return ui.Button(label, go_).Ghost() })
}

func homePage(c *router.Context) ggui.Widget {
	return widget.Column(
		ui.Title("Home"),
		widget.Text("The sidebar and toolbar belong to the app layout and stay mounted while pages change."),
	).Space(1)
}

// projectLayout is keyed by :id, so switching projects resets its state while
// moving between its tabs keeps it.
func projectLayout(c *router.Context, page ggui.Widget) ggui.Widget {
	id := c.Param("id")
	visits := ggui.State(0)
	ggui.Effect(func() ggui.Cleanup {
		c.Location().Get() // count every location change inside this project
		ggui.Untrack(func() int { visits.Update(func(n int) int { return n + 1 }); return 0 })
		return nil
	})
	tab := func(label, url string) ggui.Widget {
		return ui.Button(label, func(ggui.UI) { _ = c.Navigate(url) }).Outline()
	}
	return widget.Column(
		ui.Title("Project "+id),
		widget.Textf("locations seen by this project layout: %d", visits),
		widget.Row(tab("Overview", "/projects/"+id), tab("Tasks", "/projects/"+id+"/tasks"), tab("Open tasks", "/projects/"+id+"/tasks?filter=open")).Space(0.5),
		page,
	).Space(1)
}

func overviewPage(c *router.Context) ggui.Widget {
	return widget.Text(fmt.Sprintf("Overview of project %s.", c.Param("id")))
}

func tasksPage(c *router.Context) ggui.Widget {
	filter := ggui.Derived(func(rd ggui.Read) string {
		if f := rd.Get(c.Query("filter")); f != "" {
			return "Tasks filtered by " + f + "."
		}
		return "All tasks."
	})
	return widget.TextOf(filter)
}

func settingsPage(c *router.Context) ggui.Widget {
	return widget.Column(ui.Title("Settings"), widget.Text("Nothing to configure.")).Space(1)
}

func notFoundPage(c *router.Context) ggui.Widget {
	return widget.Column(
		ui.Title("Not found"),
		widget.TextOf(ggui.Map(c.Location(), func(l router.Location) string { return "No page at " + l.Path + "." })),
		ui.Button("Go home", func(ggui.UI) { _ = c.Navigate("/") }),
	).Space(1)
}

func main() {
	r := routes()
	app := ggui.New(ggui.Config{Title: "ggui · router", Width: 820, Height: 520, Resizable: true}, r.View)
	app.Shortcut("alt+left", r.Back)
	app.Shortcut("alt+right", r.Forward)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
