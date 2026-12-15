// Command settings is a form over one struct: a single State holds the
// whole Profile, Field lenses bind each control to one member, Combine
// derives a dirty flag from the draft and the saved copy, Styled gives a
// section a muted base style, and Save runs on a worker that hands its
// result back through Post. The inspector opens on F1.
//
// The UI lives in build so main_test.go can drive it headlessly with a
// Probe.
package main

import (
	"errors"
	"log"
	"strings"
	"time"

	"github.com/ironpark/ggui"
	_ "github.com/ironpark/ggui/inspect/panel"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// Profile is a plain value. The form edits a copy in one signal and writes
// the whole struct back on every change, so equality is a plain ==.
type Profile struct {
	Name   string
	Email  string
	Notify bool
	Volume float64
}

// model holds the draft, the last saved copy and the status line. persist
// is what Save does on a worker; main stores to a slow fake backend and
// the test substitutes an instant one.
type model struct {
	Draft   *ggui.StateValue[Profile]
	Saved   *ggui.StateValue[Profile]
	Status  *ggui.StateValue[string]
	Saving  *ggui.StateValue[bool]
	persist func(Profile) error
}

func newModel(persist func(Profile) error) *model {
	initial := Profile{Name: "Ada", Email: "ada@example.com", Notify: true, Volume: 0.6}
	return &model{
		Draft:   ggui.State(initial),
		Saved:   ggui.State(initial),
		Status:  ggui.State("Saved"),
		Saving:  ggui.State(false),
		persist: persist,
	}
}

func emailError(p Profile) string {
	if p.Email != "" && !strings.Contains(p.Email, "@") {
		return "An address needs an @"
	}
	return ""
}

// save copies the draft, persists it off the UI goroutine, and posts the
// outcome back. Signals are only touched on the UI goroutine: before the
// worker starts and inside the posted function.
func (m *model) save(post func(func())) {
	ggui.RunAction(func(u ggui.UI) {
		draft := u.Peek(m.Draft)
		if emailError(draft) != "" || u.Peek(m.Saving) {
			return
		}
		u.Set(m.Saving, true)
		u.Set(m.Status, "Saving…")
		go func() {
			err := m.persist(draft)
			post(func() {
				ggui.RunAction(func(u ggui.UI) {
					u.Set(m.Saving, false)
					if err != nil {
						u.Set(m.Status, "Could not save: "+err.Error())
						return
					}
					u.Set(m.Saved, draft)
					u.Set(m.Status, "Saved "+time.Now().Format("15:04:05"))
				})
			})
		}()
	})
}

func (m *model) reset() { ggui.RunAction(func(u ggui.UI) { u.Set(m.Draft, u.Peek(m.Saved)) }) }

// build is the root Builder; post is how Save reaches the UI goroutine
// again (App.Post or Probe.Post, both part of ggui.Host).
func (m *model) build(post func(func())) ggui.Widget {
	// Each lens reads one member of the draft and writes the whole struct
	// back, so the controls stay ordinary Binding consumers.
	name := m.Draft.Field(func(p *Profile) *string { return &p.Name })
	email := m.Draft.Field(func(p *Profile) *string { return &p.Email })
	notify := m.Draft.Field(func(p *Profile) *bool { return &p.Notify })
	volume := m.Draft.Field(func(p *Profile) *float64 { return &p.Volume })
	dirty := ggui.Combine(m.Draft, m.Saved, func(draft, saved Profile) bool { return draft != saved })
	validation := m.Draft.Map(emailError)
	cannotSave := ggui.Derived(func(r ggui.Read) bool {
		return !r.Get(dirty) || r.Get(validation) != "" || r.Get(m.Saving)
	})
	cannotReset := ggui.Not(dirty)
	savedName := m.Saved.Field(func(p *Profile) *string { return &p.Name })
	savedEmail := m.Saved.Field(func(p *Profile) *string { return &p.Email })

	form := widget.Column(
		ui.Title("Profile"),
		ui.Field("Name", ui.TextField(name).Placeholder("How should we address you?")),
		ui.Field("Email", ui.TextField(email).Placeholder("you@example.com")).
			Help("Where receipts go").BindError(validation),
		ui.Field("Volume", ui.Slider(volume, 0, 1).Step(0.05).Name("Volume")).
			Help("Notification sound level"),
		ui.Switch(notify, "Email me about activity"),
		ui.Divider(),
		widget.Row(
			ui.Button("Save", func(ggui.UI) { m.save(post) }).BindDisabled(cannotSave),
			ui.Button("Reset", func(ggui.UI) { m.reset() }).Outline().BindDisabled(cannotReset),
			widget.Spacer(),
			ui.CaptionOf(m.Status).NoWrap(),
		).Space(1),
		// Styled sets the base style for everything below it: these lines
		// are small and muted without a setter on each Text. MutedFg is a
		// token, resolved at layout, so it follows a theme switch.
		widget.Styled(widget.Column(
			widget.Textf("Draft: %s <%s>, notify=%t, volume=%.2f", name, email, notify, volume),
			widget.Textf("Saved: %s <%s>", savedName, savedEmail),
		).Space(0.5)).Size(12).Color(theme.MutedFg),
	).Space(1.5).Stretch()
	return widget.Center(widget.Box(ui.Card(form).Pad(24)).Width(440))
}

// persistSlowly stands in for a backend: it takes a moment and refuses
// empty names, so both outcomes of Save can be seen.
func persistSlowly(p Profile) error {
	time.Sleep(600 * time.Millisecond)
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("name is required")
	}
	return nil
}

func main() {
	m := newModel(persistSlowly)
	if err := ggui.Run(ggui.Config{
		Title:     "ggui · settings",
		Width:     520,
		Height:    480,
		Resizable: true,
		Inspector: "f1",
	}, ggui.WithHost(func(h ggui.Host) ggui.Widget {
		h.Shortcut("cmd+s", func() { m.save(h.Post) })
		return m.build(h.Post)
	})); err != nil {
		log.Fatal(err)
	}
}
