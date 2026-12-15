package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type reactivePerson struct {
	ID   int
	Name string
}

// searchLatency is how long the demo's request takes to answer, as one over
// a network would. The answer is posted when it comes, by the wall clock
// and not a window's frames, so a test of what frames cost sets it past
// its own end.
var searchLatency = 180 * time.Millisecond

func reactivityPreview() ggui.Widget {
	return preview("Reactive blocks", ggui.Component(func(ggui.Build) ggui.Widget {
		query := ggui.State("")
		shown := ggui.State(true)
		cleaned := ggui.State(0)
		people := ggui.State([]reactivePerson{{1, "Ada"}, {2, "Grace"}, {3, "Linus"}})
		results := ggui.Resource(func(r ggui.Read) string { return r.Get(query) }, func(ctx context.Context, q string) ([]reactivePerson, error) {
			timer := time.NewTimer(searchLatency)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-timer.C:
			}
			if strings.EqualFold(q, "error") {
				//lint:ignore ST1005 the demo shows the message to the user as it is
				return nil, errors.New("Demo request failed; change the query or retry")
			}
			var matches []reactivePerson
			for _, person := range []reactivePerson{{1, "Ada"}, {2, "Grace"}, {3, "Linus"}} {
				if strings.Contains(strings.ToLower(person.Name), strings.ToLower(q)) {
					matches = append(matches, person)
				}
			}
			return matches, nil
		})
		row := func(_ ggui.Build, id int, item ggui.Source[reactivePerson]) ggui.Widget {
			selected := ggui.State(false)
			label := ggui.Derived(func(r ggui.Read) string {
				list := r.Get(people)
				idx := slices.IndexFunc(list, func(p reactivePerson) bool { return p.ID == id })
				return fmt.Sprintf("%d. %s", idx+1, r.Get(item).Name)
			})
			return widget.Row(
				ui.Checkbox(selected, "Keep this row selected"),
				widget.TextOf(label),
			).Gap(8)
		}
		return widget.Column(
			ui.TextField(query).Name("Reactive search").Placeholder("Search names; type error to fail"),
			ui.Button("Retry request", func(ggui.UI) { results.Reload() }).Outline(),
			ggui.Await(results).
				Pending(func() ggui.Widget { return widget.Text("Searching…") }).
				Then(func(value ggui.Readable[[]reactivePerson]) ggui.Widget {
					src := ggui.Derived(func(r ggui.Read) []reactivePerson { return r.Get(value) })
					return widget.EachKeyed(src, func(p reactivePerson) int { return p.ID }, func(_ ggui.Build, _ int, item ggui.Source[reactivePerson]) ggui.Widget {
						return widget.TextOf(ggui.Map(item, func(p reactivePerson) string { return p.Name }))
					}).Else(func() ggui.Widget { return widget.Text("No matches") })
				}).Catch(func(err ggui.Readable[error]) ggui.Widget { return widget.Textf("%v", err) }),
			ui.Button("Reverse keyed rows", func(u ggui.UI) {
				u.Update(people, func(p []reactivePerson) []reactivePerson {
					out := slices.Clone(p)
					slices.Reverse(out)
					return out
				})
			}).Outline(),
			widget.EachKeyed(people, func(p reactivePerson) int { return p.ID }, row).Gap(4),
			ui.Checkbox(shown, "Mount local counter"),
			ggui.If(shown, func() ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					count := ggui.State(0)
					b.OnCleanup(func() { ggui.RunAction(ggui.AddBy(cleaned, 1)) })
					return widget.Row(widget.Textf("Local count: %d", count), ui.Button("Increment local", ggui.AddBy(count, 1))).Gap(8)
				})
			}),
			widget.Textf("Disposed branches: %d", cleaned),
		).Gap(8)
	}))
}
