package ui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chart"
	"github.com/ironpark/ggui/ui/chat"
	"github.com/ironpark/ggui/widget"
)

func TestFluentButtonKeyKeepsFocusAfterMovingRebuild(t *testing.T) {
	t.Parallel()
	offset := ggui.State(0.0)
	clicks := 0
	var button *ui.ButtonWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			button = ui.Button("Action", func(ggui.UI) { clicks++ }).Key("action").Outline()
			return widget.Column(widget.EmptyBox().Height(reactive.Get(offset)), button)
		})
	}, ggui.Sz(350, 300))
	defer p.Close()
	p.Tap("Action")
	reactive.Set(offset, 50)
	p.Frame()
	if button.HitID() != "action" {
		t.Fatal("fluent Key did not reach the input identity")
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if clicks != 2 {
		t.Fatal("button lost keyboard focus after moving")
	}
}

func TestFluentSelectKeyKeepsOpenPopupAfterMovingRebuild(t *testing.T) {
	t.Parallel()
	offset := ggui.State(0.0)
	value := ggui.State("Alpha")
	var control *ui.SelectWidget[string]
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			control = ui.Select(value).Options([]string{"Alpha", "Beta"}).Key("select").Name("Choice")
			return widget.Column(widget.EmptyBox().Height(reactive.Get(offset)), control)
		})
	}, ggui.Sz(350, 350))
	defer p.Close()
	p.Tap("Choice")
	reactive.Set(offset, 50)
	p.Frame()
	if control.HitID() != "select" || !control.Popup().IsOpen() {
		t.Fatal("select lost identity or popup state")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyEnter)
	if reactive.Get(value) != "Beta" {
		t.Fatal("select lost keyboard navigation after moving")
	}
}

func TestComboboxKeyKeepsPopupAndSearchFocusAfterMovingRebuild(t *testing.T) {
	t.Parallel()
	offset := ggui.State(0.0)
	value := ggui.State("Alpha")
	var control *ui.ComboboxWidget[string]
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			control = ui.Combobox(value).Options([]string{"Alpha", "Beta"}).Key("combobox").Name("Choice")
			return widget.Column(widget.EmptyBox().Height(reactive.Get(offset)), control)
		})
	}, ggui.Sz(350, 400))
	defer p.Close()
	p.Tap("Choice")
	firstID := control.Popup().HitID()
	reactive.Set(offset, 50)
	p.Frame()
	if firstID != control.Popup().HitID() || !control.Popup().IsOpen() {
		t.Fatal("combobox lost popup identity or open state")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyEnter)
	if reactive.Get(value) != "Beta" || control.Popup().IsOpen() {
		t.Fatal("search lost focus or selected the wrong option after moving")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown)
	if !control.Popup().IsOpen() {
		t.Fatal("closing did not leave focus in the keyed input")
	}
}

type layoutCounter struct {
	widgetseal.Impl
	layouts int
}

func (w *layoutCounter) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	w.layouts++
	return c.Constrain(ggui.Sz(10, 10))
}
func (*layoutCounter) Paint(*ggui.Canvas, ggui.Rect) {}

func TestControlConfigurationDoesNotCauseIdleLayouts(t *testing.T) {
	t.Parallel()
	leaf := &layoutCounter{}
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(ui.Button("Action", nil), ui.Select(ggui.State("a")).Options([]string{"a", "b"}), leaf)
	}, ggui.Sz(350, 300))
	defer p.Close()
	p.Frame()
	p.Frame()
	if leaf.layouts != 1 {
		t.Fatalf("idle controls caused %d layouts, want 1", leaf.layouts)
	}
}

// keyable is a control with the fluent Key and BindName setters of identity.go.
type keyable[W any] interface {
	comparable
	ggui.Widget
	Key(any) W
	BindName(ggui.Readable[string]) W
}

// keyed applies k and name to w and reports whether both setters returned w.
// w is both the tree's root and the control under test.
func keyed[W keyable[W]](w W, k any, name ggui.Readable[string]) (root, control ggui.Widget, fluent bool) {
	return w, w, w.Key(k) == w && w.BindName(name) == w
}

// keyedControls builds every control with a fluent Key setter, keyed and
// named through the setters under test.
// unfocused says why a control's focus is not checked across a rebuild; the
// cases marked BUG have skipped tests of their own below.
var keyedControls = []struct {
	name      string
	build     func(k any, name ggui.Readable[string]) (root, control ggui.Widget, fluent bool)
	unfocused string
	unnamed   bool
}{
	{name: "Accordion", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Accordion(ggui.State([]string(nil)), ui.AccordionItem("a", "Section", widget.Text("body"))), k, n)
	}},
	{name: "AttachmentGroup", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(chat.AttachmentGroup(chat.Attachment("a.txt", "1 KB"), chat.Attachment("b.txt", "2 KB")), k, n)
	}},
	{name: "Bubble", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(chat.Bubble(widget.Text("hello")).Action("Reply", func() {}), k, n)
	}},
	{name: "Button", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Button("Go", nil), k, n)
	}},
	{name: "Calendar", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Calendar(ggui.State(time.Date(2024, 3, 14, 0, 0, 0, 0, time.UTC))), k, n)
	}, unfocused: "its month buttons are not keyed; TestCalendarKeyKeepsKeyboardAfterMovingRebuild covers the grid"},
	{name: "Card", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Card(widget.Text("body")).OnTap(func() {}), k, n)
	}},
	{name: "Carousel", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Carousel(ggui.State(0), widget.Text("one"), widget.Text("two")).Height(80), k, n)
	}},
	{name: "CarouselNavigation", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		c := ui.Carousel(ggui.State(0), widget.Text("one"), widget.Text("two")).Height(40)
		_, w, ok := keyed(ui.CarouselNext(c), k, n)
		return widget.Column(c, w), w, ok
	}},
	{name: "Chart", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		data := []chart.Datum{{Label: "a", Values: map[string]float64{"v": 1}}, {Label: "b", Values: map[string]float64{"v": 2}}}
		return keyed(chart.Bar(data, chart.Config{{Key: "v"}}).Height(120), k, n)
	}},
	{name: "Checkbox", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Checkbox(ggui.State(false), "Check"), k, n)
	}},
	{name: "Collapsible", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Collapsible(ggui.State(false), "More", widget.Text("body")), k, n)
	}},
	{name: "ContextMenu", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.ContextMenu(widget.EmptyBox().Size(100, 40), ui.MenuItem("Copy", nil)), k, n)
	}},
	{name: "ToggleGroup", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.ToggleGroup(ggui.State("a")).Options([]string{"a", "b"}), k, n)
	}},
	{name: "InputGroup", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.InputGroup(ui.BareTextInput(ggui.State(""))), k, n)
	}, unfocused: "BUG: the key never reaches the editor's regions"},
	{name: "InputOTP", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.InputOTP(ggui.State(""), 4), k, n)
	}},
	{name: "Menubar", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Menubar(ui.Menu("File", ui.MenuItem("Open", nil))), k, n)
	}},
	{name: "MessageScroller", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		items := ggui.State([]chat.MessageEntry{{ID: "1", Content: widget.Text("hi")}})
		return keyed(chat.MessageScroller(items).Height(100), k, n)
	}},
	{name: "Pagination", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Pagination(ggui.State(1), ggui.State(5)), k, n)
	}, unfocused: "its group node takes no focus"},
	{name: "Questionnaire", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		q := chat.Question{Name: "q", Title: "Pick", Choices: []chat.QuestionOption{{Value: "a", Label: "A"}}}
		return keyed(chat.Questionnaire(ggui.State(chat.QuestionAnswers{}), q), k, n)
	}, unfocused: "BUG: choice keys hold the widget pointer"},
	{name: "Radio", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Radio(ggui.State("a"), "b", "B"), k, n)
	}},
	{name: "Radios", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Radios(ggui.State("a")).Options([]string{"a", "b"}), k, n)
	}, unfocused: "BUG: options are keyed by their own pointers"},
	{name: "Resizable", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Resizable(ggui.State(.5), widget.Text("left"), widget.Text("right")), k, n)
	}},
	{name: "Select", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Select(ggui.State("a")).Options([]string{"a", "b"}), k, n)
	}},
	{name: "Sidebar", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Sidebar(ggui.State("a"), ui.SidebarItem("a", "Home"), ui.SidebarItem("b", "Inbox")), k, n)
	}},
	{name: "Slider", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Slider(ggui.State(.5), 0, 1), k, n)
	}},
	{name: "Switch", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Switch(ggui.State(false), "Wifi"), k, n)
	}},
	{name: "Tabs", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.Tabs(ggui.State(0), ui.Tab("One", widget.Text("1")), ui.Tab("Two", widget.Text("2"))), k, n)
	}},
	{name: "ThemeSwitch", build: func(k any, n ggui.Readable[string]) (ggui.Widget, ggui.Widget, bool) {
		return keyed(ui.ThemeSwitch(ggui.State(false)), k, n)
	}},
}

// focusable returns the first node at or under i that takes ActionFocus.
func focusable(tree *ggui.SemTree, i int) (ggui.SemNode, bool) {
	for j := range tree.Walk(i) {
		if n := tree.At(j); n.Actions&ggui.ActionFocus != 0 && !n.Disabled {
			return n, true
		}
	}
	return ggui.SemNode{}, false
}

// TestKeySettersKeepFocusAcrossMovingRebuilds checks, for every control with
// a fluent Key setter, that the setter returns the control, that the key
// becomes the input identity of each rebuilt instance, that keyboard focus
// inside the control survives a rebuild that moves it, and that BindName
// follows its reader.
func TestKeySettersKeepFocusAcrossMovingRebuilds(t *testing.T) {
	t.Parallel()
	for _, tc := range keyedControls {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			key := fmt.Sprintf("keyed-%s", tc.name)
			offset := ggui.State(0.0)
			name := ggui.State("Keyed control")
			var built []ggui.Widget
			fluent := true
			p := ggui.ProbeBuilder(func() ggui.Widget {
				return ggui.Reactive(func() ggui.Widget {
					root, control, ok := tc.build(key, name)
					fluent = fluent && ok
					built = append(built, control)
					return widget.Column(widget.EmptyBox().Height(reactive.Get(offset)), root)
				})
			}, ggui.Sz(480, 520))
			defer p.Close()
			tree := p.Semantics()
			if !fluent {
				t.Fatal("Key or BindName returned a different widget than its receiver")
			}
			index := -1
			for i, n := range tree.All() {
				if n.Name == "Keyed control" {
					index = i
					break
				}
			}
			if tc.unnamed {
				if index >= 0 {
					t.Fatal("an unnamed control is now named; drop its unnamed mark")
				}
				return
			}
			if index < 0 {
				t.Fatalf("no semantic node named through BindName:\n%s", tree)
			}
			if tc.unfocused != "" {
				reactive.Set(offset, 40)
				p.Frame()
				if last := built[len(built)-1]; last.(interface{ HitID() any }).HitID() != key {
					t.Fatalf("rebuilt control's identity = %v, want the Key %q", last.(interface{ HitID() any }).HitID(), key)
				}
				return
			}
			target, ok := focusable(tree, index)
			if !ok {
				t.Fatalf("nothing in the control takes focus:\n%s", tree)
			}
			p.PerformAction(target.ID, ggui.SemanticsAction{Kind: ggui.ActionFocus})
			before, ok := p.Semantics().Focused()
			if !ok {
				t.Fatalf("focusing %v left nothing focused:\n%s", target.ID, p.Semantics())
			}
			reactive.Set(offset, 40)
			p.Frame()
			last := built[len(built)-1]
			if len(built) < 2 || built[0] == last {
				t.Fatal("moving the control did not rebuild it")
			}
			if id := last.(interface{ HitID() any }).HitID(); id != key {
				t.Fatalf("rebuilt control's identity = %v, want the Key %q", id, key)
			}
			after, ok := p.Semantics().Focused()
			if !ok || after.Name != before.Name || after.Role != before.Role {
				t.Fatalf("focus after a moving rebuild = %s %q (focused %v), want %s %q", after.Role, after.Name, ok, before.Role, before.Name)
			}
			if after.Rect.Origin.Y <= before.Rect.Origin.Y {
				t.Fatalf("focused node did not move with the rebuild: %v -> %v", before.Rect, after.Rect)
			}
			reactive.Set(name, "Renamed control")
			found := false
			for _, n := range p.Semantics().All() {
				found = found || n.Name == "Renamed control"
			}
			if !found {
				t.Fatalf("BindName did not follow its reader:\n%s", p.Semantics())
			}
		})
	}
}

// moveAndRebuild builds control inside a reactive block under a spacer and
// returns the probe and the spacer's height, which moves the control down
// and rebuilds it when set.
func moveAndRebuild(t *testing.T, control func() ggui.Widget) (*ggui.Probe, *ggui.StateValue[float64]) {
	t.Helper()
	offset := ggui.State(0.0)
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			return widget.Column(widget.EmptyBox().Height(reactive.Get(offset)), control())
		})
	}, ggui.Sz(480, 520))
	t.Cleanup(p.Close)
	return p, offset
}

func TestCalendarKeyKeepsKeyboardAfterMovingRebuild(t *testing.T) {
	t.Parallel()
	value := ggui.State(time.Date(2024, 3, 14, 0, 0, 0, 0, time.UTC))
	p, offset := moveAndRebuild(t, func() ggui.Widget {
		return ui.Calendar(value).Location(time.UTC).Key("calendar")
	})
	p.Tap("2024-03-14")
	reactive.Set(offset, 40)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	if got := reactive.Peek(value); got.Day() != 15 {
		t.Fatalf("after a moving rebuild ArrowRight+Enter chose %v, want March 15", got)
	}
}

func TestRadiosKeepFocusedOptionAcrossRebuild(t *testing.T) {
	t.Parallel()
	selected := ggui.State("a")
	tick := ggui.State(0)
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			reactive.Get(tick)
			return ui.Radios(selected).Options([]string{"a", "b"}).Key("radios")
		})
	}, ggui.Sz(300, 100))
	defer p.Close()
	node, _ := p.Semantics().Find(ggui.RoleRadio, "b")
	p.PerformAction(node.ID, ggui.SemanticsAction{Kind: ggui.ActionFocus})
	reactive.Set(tick, 1)
	if n, ok := p.Semantics().Focused(); !ok || n.Name != "b" {
		t.Fatalf("focus after an in-place rebuild = %q (%v), want option b", n.Name, ok)
	}
}

func TestQuestionnaireKeyKeepsChoiceFocusAcrossRebuild(t *testing.T) {
	t.Parallel()
	answers := ggui.State(chat.QuestionAnswers{})
	tick := ggui.State(0)
	q := chat.Question{Name: "q", Title: "Pick", Choices: []chat.QuestionOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}}
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			reactive.Get(tick)
			return chat.Questionnaire(answers, q).Key("questionnaire")
		})
	}, ggui.Sz(400, 400))
	defer p.Close()
	node, _ := p.Semantics().Find(ggui.RoleRadio, "B")
	p.PerformAction(node.ID, ggui.SemanticsAction{Kind: ggui.ActionFocus})
	reactive.Set(tick, 1)
	if n, ok := p.Semantics().Focused(); !ok || n.Name != "B" {
		t.Fatalf("focus after an in-place rebuild = %q (%v), want choice B", n.Name, ok)
	}
}

func TestInputGroupKeyKeepsEditorFocusAfterMovingRebuild(t *testing.T) {
	t.Parallel()
	text := ggui.State("")
	p, offset := moveAndRebuild(t, func() ggui.Widget {
		return ui.InputGroup(ui.BareTextInput(text).Name("Site")).Key("site")
	})
	p.Tap("Site")
	reactive.Set(offset, 40)
	p.Frame()
	paste(p, "x")
	if got := reactive.Peek(text); got != "x" {
		t.Fatalf("typing after a moving rebuild wrote %q, want %q", got, "x")
	}
}

func TestPaginationNameReachesSemantics(t *testing.T) {
	t.Parallel()
	p := ggui.NewProbe(ui.Pagination(ggui.State(1), ggui.State(3)).Name("Results pages"), ggui.Sz(480, 80))
	defer p.Close()
	if _, ok := p.Semantics().Find("", "Results pages"); !ok {
		t.Fatalf("no node named %q:\n%s", "Results pages", p.Semantics())
	}
}

// TestNameSettersReachSemantics checks, for the controls whose Name setter
// is their own, that it returns the control and names its semantic node.
func TestNameSettersReachSemantics(t *testing.T) {
	t.Parallel()
	const name = "Named control"
	for _, tc := range []struct {
		control string
		build   func(name string) (root ggui.Widget, fluent bool)
	}{
		{"Accordion", func(name string) (ggui.Widget, bool) {
			w := ui.Accordion(ggui.State([]string(nil)), ui.AccordionItem("a", "Section", widget.Text("body")))
			return w, w.Name(name) == w
		}},
		{"AttachmentGroup", func(name string) (ggui.Widget, bool) {
			w := chat.AttachmentGroup(chat.Attachment("a.txt", "1 KB"))
			return w, w.Name(name) == w
		}},
		{"Bubble", func(name string) (ggui.Widget, bool) {
			w := chat.Bubble(widget.Text("hi")).Action("Reply", func() {})
			return w, w.Name(name) == w
		}},
		{"CarouselNavigation", func(name string) (ggui.Widget, bool) {
			c := ui.Carousel(ggui.State(0), widget.Text("one"), widget.Text("two")).Controls(false)
			w := ui.CarouselNext(c)
			return widget.Column(c, w), w.Name(name) == w
		}},
		{"Checkbox", func(name string) (ggui.Widget, bool) {
			w := ui.Checkbox(ggui.State(false), "Check")
			return w, w.Name(name) == w
		}},
		{"Collapsible", func(name string) (ggui.Widget, bool) {
			w := ui.Collapsible(ggui.State(false), "More", widget.Text("body"))
			return w, w.Name(name) == w
		}},
		{"Menubar", func(name string) (ggui.Widget, bool) {
			w := ui.Menubar(ui.Menu("File", ui.MenuItem("Open", nil)))
			return w, w.Name(name) == w
		}},
		{"Radio", func(name string) (ggui.Widget, bool) {
			w := ui.Radio(ggui.State("a"), "b", "B")
			return w, w.Name(name) == w
		}},
		{"Radios", func(name string) (ggui.Widget, bool) {
			w := ui.Radios(ggui.State("a")).Options([]string{"a", "b"})
			return w, w.Name(name) == w
		}},
		{"Resizable", func(name string) (ggui.Widget, bool) {
			w := ui.Resizable(ggui.State(.5), widget.Text("left"), widget.Text("right"))
			return w, w.Name(name) == w
		}},
		{"Switch", func(name string) (ggui.Widget, bool) {
			w := ui.Switch(ggui.State(false), "Wifi")
			return w, w.Name(name) == w
		}},
		{"Tabs", func(name string) (ggui.Widget, bool) {
			w := ui.Tabs(ggui.State(0), ui.Tab("One", widget.Text("1")))
			return w, w.Name(name) == w
		}},
	} {
		t.Run(tc.control, func(t *testing.T) {
			t.Parallel()
			root, fluent := tc.build(name)
			if !fluent {
				t.Fatal("Name returned a different widget than its receiver")
			}
			p := ggui.NewProbe(root, ggui.Sz(480, 400))
			defer p.Close()
			if _, ok := p.Semantics().Find("", name); !ok {
				t.Fatalf("no node named %q:\n%s", name, p.Semantics())
			}
		})
	}
}

func TestUnhashableKeyOnModalsAndControlsDoesNotPanic(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	page := ggui.State("a")
	day := ggui.State(time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC))
	badKey := []int{1}
	bgClicks, modalClicks := 0, 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(open, ui.Dialog("", ui.Button("Modal Confirm", func(ggui.UI) { modalClicks++ })).CloseButton(false))
			b.Present(ggui.State(false), ui.Sheet(ui.SheetRight, widget.Text("s")))
			return widget.Column(
				ui.Button("Open BadKey", func(ggui.UI) { bgClicks++; reactive.Set(open, true) }),
				ui.Sidebar(page, ui.SidebarItem("a", "A")).Key(badKey),
				ui.DatePicker(day).Key(badKey),
			)
		})
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	btn, ok := p.Find("Open BadKey")
	if !ok {
		t.Fatal("Open BadKey button not found")
	}
	p.Click(btn.Center())
	p.Advance(time.Second)
	// Even with an unhashable user key, FocusTrap must still contain focus inside the dialog.
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if modalClicks != 1 || bgClicks != 1 {
		t.Fatalf("unhashable-key modal FocusTrap leaked: modalClicks=%d bgClicks=%d, want 1, 1", modalClicks, bgClicks)
	}
}

func TestSidebarAndDatePickerExplicitKeyAlternatingInstancesAdoptEveryTime(t *testing.T) {
	t.Parallel()
	// 1. Alternating pre-built Sidebar instances A -> B -> A with shared explicit Key.
	page := ggui.State("inbox")
	which := ggui.State(0)
	barA := ui.Sidebar(page, ui.SidebarItem("inbox", "Inbox")).Key("shared-nav")
	barB := ui.Sidebar(page, ui.SidebarItem("inbox", "Inbox")).Key("shared-nav")

	p := ggui.NewProbe(ggui.View(which, func(n int) ggui.Widget {
		if n%2 == 0 {
			return barA
		}
		return barB
	}), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	barA.Toggle()
	p.Frame()
	p.Advance(time.Second)
	// Switch A -> B: B adopts collapsed state from A.
	reactive.Set(which, 1)
	p.Frame()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); ok {
		t.Fatal("barB did not adopt collapsed state from barA")
	}
	// Expand barB, then switch B -> A: A must adopt expanded state back from B.
	barB.Toggle()
	p.Frame()
	p.Advance(time.Second)
	reactive.Set(which, 2)
	p.Frame()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleTab, "Inbox"); !ok {
		t.Fatal("barA did not re-adopt expanded state from barB on second switch")
	}

	// 2. Alternating pre-built DatePicker instances A -> B -> A with shared explicit Key.
	sel := ggui.State(time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC))
	whichDP := ggui.State(0)
	dpA := ui.DatePicker(sel).Name("Pick").Key("shared-dp")
	dpB := ui.DatePicker(sel).Name("Pick").Key("shared-dp")
	p2 := ggui.NewProbe(widget.Padding(ggui.View(whichDP, func(n int) ggui.Widget {
		if n%2 == 0 {
			return widget.Align(dpA).At(0, 0)
		}
		return widget.Align(dpB).At(0, 0)
	}), 16), ggui.Sz(480, 420))
	defer p2.Close()
	p2.Frame()
	// Browse A to April, close, switch to B, browse B to May, close, switch back to A.
	trig, _ := p2.Semantics().Find(ggui.RoleButton, "Pick")
	p2.Click(trig.Rect.Center())
	p2.Advance(time.Second)
	nextBtn, _ := p2.Semantics().Find(ggui.RoleButton, "Next month")
	p2.Click(nextBtn.Rect.Center())
	p2.Type(ggui.Mods{}, ggui.KeyEscape)
	p2.Advance(time.Second)

	reactive.Set(whichDP, 1)
	p2.Frame()
	trig, _ = p2.Semantics().Find(ggui.RoleButton, "Pick")
	p2.Click(trig.Rect.Center())
	p2.Advance(time.Second)
	nextBtn, _ = p2.Semantics().Find(ggui.RoleButton, "Next month")
	p2.Click(nextBtn.Rect.Center())
	p2.Type(ggui.Mods{}, ggui.KeyEscape)
	p2.Advance(time.Second)

	reactive.Set(whichDP, 2)
	p2.Frame()
	trig, _ = p2.Semantics().Find(ggui.RoleButton, "Pick")
	p2.Click(trig.Rect.Center())
	p2.Advance(time.Second)
	if _, ok := p2.Semantics().Find(ggui.RoleText, "May 2026"); !ok {
		t.Fatalf("dpA did not re-adopt May 2026 from dpB; tree:\n%s", p2.Semantics())
	}
}
