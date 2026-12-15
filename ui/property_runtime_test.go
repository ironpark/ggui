package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/widget"
)

type selectionProperties struct {
	widget ggui.Widget
	set    func([]string)
	bind   func(ggui.Readable[[]string])
	values func() []string
	labels func() []string
}

func selectionPropertyFixture(kind string, value ggui.Binding[string], changed func(string)) selectionProperties {
	switch kind {
	case "select":
		w := Select(value).Format(strings.ToUpper).OnChange(changed)
		return selectionProperties{w, func(v []string) { w.Options(v) }, func(r ggui.Readable[[]string]) { w.BindOptions(r) }, func() []string { return w.options }, func() []string {
			out := []string{}
			for _, it := range w.items {
				out = append(out, it.SemanticName())
			}
			return out
		}}
	case "combobox":
		w := Combobox(value).Format(strings.ToUpper).OnChange(changed)
		return selectionProperties{w, func(v []string) { w.Options(v) }, func(r ggui.Readable[[]string]) { w.BindOptions(r) }, func() []string { return w.options }, func() []string {
			out := []string{}
			for _, it := range w.search.entries {
				out = append(out, it.label)
			}
			return out
		}}
	case "radios":
		w := Radios(value).Format(strings.ToUpper).OnChange(changed)
		return selectionProperties{w, func(v []string) { w.Options(v) }, func(r ggui.Readable[[]string]) { w.BindOptions(r) }, func() []string { return w.options }, func() []string {
			out := []string{}
			for _, it := range w.radios {
				out = append(out, it.inter.SemanticName())
			}
			return out
		}}
	default:
		w := ToggleGroup(value).Format(strings.ToUpper).OnChange(changed)
		return selectionProperties{w, func(v []string) { w.Options(v) }, func(r ggui.Readable[[]string]) { w.BindOptions(r) }, func() []string { return w.options }, func() []string { return w.names }}
	}
}
func TestSelectionPropertySnapshotsAndBindingReplacement(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"select", "combobox", "radios", "toggle"} {
		t.Run(kind, func(t *testing.T) {
			value := ggui.State("missing")
			changes := 0
			w := selectionPropertyFixture(kind, value, func(string) { changes++ })
			p := ggui.NewProbe(ggui.Component(func(ggui.Build) ggui.Widget { return widget.Column(ggui.Cached(w.widget)) }), ggui.Sz(400, 300))
			defer p.Close()
			p.Frame()
			if len(w.values()) != 0 {
				t.Fatal("constructor options not empty")
			}
			input := []string{"a", "b"}
			w.set(input)
			input[0] = "mutated"
			p.Frame()
			if strings.Join(w.values(), ",") != "a,b" || strings.Join(w.labels(), ",") != "A,B" {
				t.Fatal("snapshot or formatter", w.values(), w.labels())
			}
			a, b := ggui.State([]string{"a", "b"}), ggui.State([]string{"a", "b"})
			w.bind(a)
			p.Frame()
			w.bind(b)
			p.Frame()
			reactive.Set(a, []string{"old"})
			p.Frame()
			if w.values()[0] != "a" {
				t.Fatal("old source still connected")
			}
			reactive.Set(b, []string{"b", "c", "c"})
			p.Frame()
			if strings.Join(w.labels(), ",") != "B,C,C" {
				t.Fatal("replacement source not tracked")
			}
			w.set([]string{"b", "c", "c"})
			reactive.Set(b, []string{"ignored"})
			p.Frame()
			if strings.Join(w.values(), ",") != "b,c,c" {
				t.Fatal("equal literal did not detach")
			}
			w.set(nil)
			p.Frame()
			if len(w.values()) != 0 || reactive.Get(value) != "missing" || changes != 0 {
				t.Fatal("list replacement wrote selection")
			}
		})
	}
}

func TestRadiosKeepDuplicateOccurrenceIdentityAndFocus(t *testing.T) {
	t.Parallel()
	value := ggui.State("a")
	w := Radios(value).Options([]string{"a", "a", "b"})
	p := ggui.NewProbe(ggui.Cached(widget.Column(w)), ggui.Sz(400, 200))
	defer p.Close()
	p.Tap("a")
	first, second := w.radios[0], w.radios[1]
	w.Options([]string{"b", "a", "a", "c"})
	p.Frame()
	if w.radios[1] != first || w.radios[2] != second || !first.inter.Focused {
		t.Fatal("surviving duplicate identities or focus lost")
	}
	b, ok := p.Find("b")
	if !ok {
		t.Fatal("missing b")
	}
	p.Press(b.Center())
	w.Options([]string{"c"})
	p.Release(b.Center())
	if reactive.Get(value) != "a" {
		t.Fatal("removed radio completed an old press")
	}
}

func TestToggleOptionsRejectStaleSegmentsAndKeepFocus(t *testing.T) {
	t.Parallel()
	value := ggui.State("a")
	w := ToggleGroup(value).Options([]string{"a", "b"})
	p := ggui.NewProbe(widget.Column(w), ggui.Sz(400, 200))
	defer p.Close()
	p.Tap("a")
	p.Type(ggui.Mods{}, ggui.KeyTab)
	old := toggleSegment[string]{g: w, i: 0, version: w.optionsVersion}
	w.Options([]string{"c", "d"})
	p.Frame()
	if old.Act(ggui.SemanticsAction{Kind: ggui.ActionSelect}) || reactive.Get(value) != "a" {
		t.Fatal("old segment selected replacement")
	}
	if !old.Describe().Disabled {
		t.Fatal("old segment exposes active semantics")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyArrowRight, ggui.KeySpace)
	if reactive.Get(value) != "c" {
		t.Fatal("group keyboard focus lost or absent selection mishandled", reactive.Get(value))
	}
	w.Options(nil)
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	if reactive.Get(value) != "c" {
		t.Fatal("empty group changed selection")
	}
}

func TestCompositeNamesUseSameTargetsAndDetach(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"text", "otp", "combo", "group"} {
		t.Run(kind, func(t *testing.T) {
			source := ggui.State("first")
			var widget ggui.Widget
			var literal func(string)
			var name func() string
			switch kind {
			case "text":
				w := TextField(ggui.State("")).BindName(source)
				widget = w
				literal = func(s string) { w.Name(s) }
				name = w.input.SemanticName
			case "otp":
				w := InputOTP(ggui.State(""), 4).BindName(source)
				widget = w
				literal = func(s string) { w.Name(s) }
				name = w.input.SemanticName
			case "combo":
				w := Combobox(ggui.State("a")).BindName(source)
				widget = w
				literal = func(s string) { w.Name(s) }
				name = w.input.SemanticName
			case "group":
				field := BareTextInput(ggui.State(""))
				w := InputGroup(field).BindName(source)
				widget = w
				literal = func(s string) { w.Name(s) }
				name = field.input.SemanticName
			}
			p := ggui.NewProbe(ggui.Cached(widget), ggui.Sz(400, 200))
			defer p.Close()
			p.Frame()
			reactive.Set(source, "second")
			p.Frame()
			if name() != "second" {
				t.Fatal("name did not reach semantic target", name())
			}
			literal("second")
			reactive.Set(source, "ignored")
			p.Frame()
			if name() != "second" {
				t.Fatal("literal name did not detach", name())
			}
		})
	}
}

func TestUIBindingsRejectNilAndTypedNil(t *testing.T) {
	t.Parallel()
	var options *ggui.StateValue[[]string]
	var text *ggui.StateValue[string]
	var invalid *ggui.StateValue[bool]
	runs := []func(){
		func() { Select(ggui.State("")).BindOptions(nil) }, func() { Combobox(ggui.State("")).BindOptions(options) },
		func() { Radios(ggui.State("")).BindOptions(options) }, func() { ToggleGroup(ggui.State("")).BindOptions(options) },
		func() { Field("label", widget.Text("value")).BindError(text) }, func() { InputOTP(ggui.State(""), 4).BindInvalid(invalid) },
		func() { Button("x", nil).BindName(text) },
	}
	for i, run := range runs {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("binding %d accepted nil", i)
				}
			}()
			run()
		}()
	}
}

func TestRepeatedRuntimeConfigurationPreservesChildren(t *testing.T) {
	t.Parallel()
	table := Table(ggui.State([]int{1, 2}), func(v int) int { return v },
		Col("Value", func(v ggui.Readable[int]) ggui.Widget { return widget.Textf("%d", v) }))
	p := ggui.NewProbe(ggui.Cached(table), ggui.Sz(300, 400))
	defer p.Close()
	p.Advance(0)
	natural := p.Frame().H
	table.Height(100)
	if got := p.Frame().H; got != 100 {
		t.Fatalf("runtime height = %v", got)
	}
	column := table.column
	revision := table.props.Version()
	table.Height(100)
	if table.column != column || table.props.Version() != revision {
		t.Fatal("equal height replaced children or invalidated layout")
	}
	table.Height(0)
	if got := p.Frame().H; got != natural {
		t.Fatalf("cleared height = %v, want natural %v", got, natural)
	}

	item := MenuItem("Save", nil).Shortcut("Ctrl+S")
	shortcut := item.shortcut
	item.Shortcut("Ctrl+S")
	if item.shortcut != shortcut {
		t.Fatal("equal shortcut replaced its text widget")
	}
	item.Shortcut("Cmd+S")
	if item.shortcut != shortcut {
		t.Fatal("changed shortcut replaced its text widget")
	}
}

func TestAccessibleNameValueDetachesAndBumpsOnce(t *testing.T) {
	t.Parallel()
	type fixture struct {
		name  string
		role  ggui.Role
		build func(reader ggui.Readable[string]) (root ggui.Widget, props *property.Owner, setName func(string), bindName func(ggui.Readable[string]), open func(*ggui.Probe))
	}
	cases := []fixture{
		{
			name: "hovercard",
			role: ggui.RoleGroup,
			build: func(r ggui.Readable[string]) (ggui.Widget, *property.Owner, func(string), func(ggui.Readable[string]), func(*ggui.Probe)) {
				w := HoverCard(widget.EmptyBox().Size(80, 24), widget.Text("Preview body")).Delay(0).BindName(r)
				return widget.Box(w), &w.props, func(s string) { w.Name(s) }, func(r ggui.Readable[string]) { w.BindName(r) }, func(p *ggui.Probe) {
					p.Move(ggui.Pt(40, 12))
					p.Advance(time.Second)
				}
			},
		},
		{
			name: "avatar",
			role: ggui.RoleImage,
			build: func(r ggui.Readable[string]) (ggui.Widget, *property.Owner, func(string), func(ggui.Readable[string]), func(*ggui.Probe)) {
				w := Avatar("Ada Lovelace").BindName(r)
				return w, &w.props, func(s string) { w.Name(s) }, func(r ggui.Readable[string]) { w.BindName(r) }, func(p *ggui.Probe) {
					p.Frame()
				}
			},
		},
		{
			name: "breadcrumb",
			role: ggui.RoleGroup,
			build: func(r ggui.Readable[string]) (ggui.Widget, *property.Owner, func(string), func(ggui.Readable[string]), func(*ggui.Probe)) {
				w := Breadcrumb(Crumb("Home", func() {}), Crumb("Docs", nil)).BindName(r)
				return w, &w.props, func(s string) { w.Name(s) }, func(r ggui.Readable[string]) { w.BindName(r) }, func(p *ggui.Probe) {
					p.Frame()
				}
			},
		},
		{
			name: "buttongroup",
			role: ggui.RoleToolbar,
			build: func(r ggui.Readable[string]) (ggui.Widget, *property.Owner, func(string), func(ggui.Readable[string]), func(*ggui.Probe)) {
				w := ButtonGroup(Button("Copy", nil), Button("Paste", nil)).BindName(r)
				return widget.Row(w), &w.props, func(s string) { w.Name(s) }, func(r ggui.Readable[string]) { w.BindName(r) }, func(p *ggui.Probe) {
					p.Frame()
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reader := ggui.State("Initial")
			root, props, setName, bindName, open := tc.build(reader)
			p := ggui.NewProbe(ggui.Cached(root), ggui.Sz(400, 300))
			defer p.Close()
			open(p)

			if _, ok := p.Semantics().Find(tc.role, "Initial"); !ok {
				t.Fatalf("missing initial bound name %q:\n%s", "Initial", p.Semantics())
			}

			// Reactive update through reader.
			reactive.Set(reader, "Updated")
			open(p)
			if _, ok := p.Semantics().Find(tc.role, "Updated"); !ok {
				t.Fatalf("name did not follow reader update to %q:\n%s", "Updated", p.Semantics())
			}

			// Calling Name with the same string as the reader must detach the reader
			// and bump props.Version() exactly once.
			v := props.Version()
			setName("Updated")
			if got := props.Version(); got != v+1 {
				t.Fatalf("Name(sameValue) version = %d, want %d (single bump)", got, v+1)
			}
			reactive.Set(reader, "StaleAfterSame")
			open(p)
			if _, ok := p.Semantics().Find(tc.role, "Updated"); !ok {
				t.Fatalf("Name(sameValue) did not detach reader:\n%s", p.Semantics())
			}
			if _, ok := p.Semantics().Find(tc.role, "StaleAfterSame"); ok {
				t.Fatalf("stale reader updated accessible name after Name(sameValue):\n%s", p.Semantics())
			}

			// Repeating the same literal Name must not bump props.Version().
			v = props.Version()
			setName("Updated")
			if got := props.Version(); got != v {
				t.Fatalf("idempotent Name bumped version from %d to %d", v, got)
			}

			// Re-binding a new reader and then calling Name with a DIFFERENT string
			// must bump props.Version() only ONCE (not twice) and detach the reader.
			reader2 := ggui.State("Rebound")
			v = props.Version()
			bindName(reader2)
			if got := props.Version(); got != v+1 {
				t.Fatalf("BindName(newReader) version = %d, want %d", got, v+1)
			}
			// Re-binding the same reader must not bump props.Version().
			bindName(reader2)
			if got := props.Version(); got != v+1 {
				t.Fatalf("idempotent BindName bumped version to %d, want %d", got, v+1)
			}
			open(p)
			if _, ok := p.Semantics().Find(tc.role, "Rebound"); !ok {
				t.Fatalf("rebound reader did not update name:\n%s", p.Semantics())
			}

			v = props.Version()
			setName("Fixed")
			if got := props.Version(); got != v+1 {
				t.Fatalf("Name(differentValue) after BindName bumped version from %d to %d, want %d (single bump)", v, got, v+1)
			}
			reactive.Set(reader2, "StaleAfterDiff")
			open(p)
			if _, ok := p.Semantics().Find(tc.role, "Fixed"); !ok {
				t.Fatalf("Name(differentValue) did not apply:\n%s", p.Semantics())
			}
			if _, ok := p.Semantics().Find(tc.role, "StaleAfterDiff"); ok {
				t.Fatalf("stale reader updated accessible name after Name(differentValue):\n%s", p.Semantics())
			}

			// Nil and typed-nil readers must panic.
			var typedNil *ggui.StateValue[string]
			for _, bad := range []ggui.Readable[string]{nil, typedNil} {
				func() {
					defer func() {
						if recover() == nil {
							t.Fatalf("BindName(%#v) did not panic", bad)
						}
					}()
					bindName(bad)
				}()
			}
		})
	}
}

func TestBreadcrumbAndButtonGroupEmptyNameVsDefault(t *testing.T) {
	t.Parallel()
	custom := DefaultStrings()
	custom.BreadcrumbName = "Translated Trail"
	custom.ButtonGroupName = "Translated Actions"

	t.Run("breadcrumb default then explicit empty", func(t *testing.T) {
		t.Parallel()
		b := Breadcrumb(Crumb("Home", func() {}), Crumb("Here", nil))
		p := ggui.NewProbe(ProvideStrings(custom, b), ggui.Sz(300, 80))
		defer p.Close()
		if _, ok := p.Semantics().Find(ggui.RoleGroup, "Translated Trail"); !ok {
			t.Fatalf("default translated breadcrumb name missing:\n%s", p.Semantics())
		}
		v := b.props.Version()
		b.Name("")
		if got := b.props.Version(); got != v+1 {
			t.Fatalf("Name(\"\") on default breadcrumb version = %d, want %d", got, v+1)
		}
		if _, ok := p.Semantics().Find(ggui.RoleGroup, "Translated Trail"); ok {
			t.Fatalf("explicit empty Name(\"\") fell back to translated default:\n%s", p.Semantics())
		}
		if _, ok := p.Semantics().Find(ggui.RoleGroup, ""); !ok {
			t.Fatalf("explicit empty Name(\"\") group node missing:\n%s", p.Semantics())
		}
		// Calling Name("") again is a no-op.
		b.Name("")
		if got := b.props.Version(); got != v+1 {
			t.Fatalf("repeated Name(\"\") bumped version to %d, want %d", got, v+1)
		}
	})

	t.Run("breadcrumb explicit empty before mount", func(t *testing.T) {
		t.Parallel()
		b := Breadcrumb(Crumb("Home", func() {}), Crumb("Here", nil)).Name("")
		p := ggui.NewProbe(ProvideStrings(custom, b), ggui.Sz(300, 80))
		defer p.Close()
		if _, ok := p.Semantics().Find(ggui.RoleGroup, "Translated Trail"); ok {
			t.Fatalf("pre-mount Name(\"\") fell back to translated default:\n%s", p.Semantics())
		}
	})

	t.Run("breadcrumb bound empty detaches to empty", func(t *testing.T) {
		t.Parallel()
		sig := ggui.State("")
		b := Breadcrumb(Crumb("Home", func() {}), Crumb("Here", nil)).BindName(sig)
		p := ggui.NewProbe(ProvideStrings(custom, b), ggui.Sz(300, 80))
		defer p.Close()
		if _, ok := p.Semantics().Find(ggui.RoleGroup, "Translated Trail"); ok {
			t.Fatalf("bound empty name fell back to translated default:\n%s", p.Semantics())
		}
		v := b.props.Version()
		b.Name("")
		if got := b.props.Version(); got != v+1 {
			t.Fatalf("Name(\"\") detaching empty reader version = %d, want %d", got, v+1)
		}
		reactive.Set(sig, "Ignored")
		if _, ok := p.Semantics().Find(ggui.RoleGroup, "Ignored"); ok {
			t.Fatalf("detached reader updated breadcrumb name:\n%s", p.Semantics())
		}
		if _, ok := p.Semantics().Find(ggui.RoleGroup, "Translated Trail"); ok {
			t.Fatalf("detached empty breadcrumb name fell back to default:\n%s", p.Semantics())
		}
	})

	t.Run("buttongroup default then explicit empty", func(t *testing.T) {
		t.Parallel()
		g := ButtonGroup(Button("A", nil), Button("B", nil))
		p := ggui.NewProbe(ProvideStrings(custom, widget.Row(g)), ggui.Sz(300, 80))
		defer p.Close()
		if _, ok := p.Semantics().Find(ggui.RoleToolbar, "Translated Actions"); !ok {
			t.Fatalf("default translated button group name missing:\n%s", p.Semantics())
		}
		v := g.props.Version()
		g.Name("")
		if got := g.props.Version(); got != v+1 {
			t.Fatalf("Name(\"\") on default button group version = %d, want %d", got, v+1)
		}
		if _, ok := p.Semantics().Find(ggui.RoleToolbar, "Translated Actions"); ok {
			t.Fatalf("explicit empty Name(\"\") fell back to translated default:\n%s", p.Semantics())
		}
		if _, ok := p.Semantics().Find(ggui.RoleToolbar, ""); !ok {
			t.Fatalf("explicit empty Name(\"\") toolbar node missing:\n%s", p.Semantics())
		}
	})
}

func TestModalTitleFallbackAndExplicitNamePriority(t *testing.T) {
	t.Parallel()

	t.Run("dialog title fallback and explicit name override", func(t *testing.T) {
		t.Parallel()
		p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(ggui.State(true), Dialog("Confirm", widget.Text("body")))
			return ggui.Empty()
		}), ggui.Sz(400, 300))
		defer p.Close()
		p.Frame()
		if _, ok := p.Semantics().Find(ggui.RoleDialog, "Confirm"); !ok {
			t.Fatalf("Dialog title did not serve as fallback accessible name:\n%s", p.Semantics())
		}

		p2 := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(ggui.State(true), Dialog("Heading", widget.Text("body")).Name("Custom"))
			return ggui.Empty()
		}), ggui.Sz(400, 300))
		defer p2.Close()
		p2.Frame()
		if _, ok := p2.Semantics().Find(ggui.RoleDialog, "Custom"); !ok {
			t.Fatalf("Dialog.Name did not override title:\n%s", p2.Semantics())
		}
	})

	t.Run("sheet and drawer title fallback and explicit name override", func(t *testing.T) {
		t.Parallel()
		p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(ggui.State(true), Sheet(SheetRight, widget.Text("body")).Title("Filters"))
			return ggui.Empty()
		}), ggui.Sz(400, 300))
		defer p.Close()
		p.Frame()
		if _, ok := p.Semantics().Find(ggui.RoleDialog, "Filters"); !ok {
			t.Fatalf("Sheet.Title did not serve as fallback accessible name:\n%s", p.Semantics())
		}

		pd := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(ggui.State(true), Drawer(DrawerBottom, widget.Text("body")).Title("Share").Name("Inspect").Extent(200))
			return ggui.Empty()
		}), ggui.Sz(400, 300))
		defer pd.Close()
		pd.Frame()
		if _, ok := pd.Semantics().Find(ggui.RoleDialog, "Inspect"); !ok {
			t.Fatalf("Drawer.Name did not override Title:\n%s", pd.Semantics())
		}
	})
}
