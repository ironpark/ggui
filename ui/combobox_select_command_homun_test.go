package ui

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui/internal/hangul"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

const (
	propComboboxSingle = "combobox_single_stateful"
	propComboboxChips  = "combobox_chips_stateful"
	propSelectStateful = "select_stateful"
	propListboxState   = "listbox_stateful"
	propCommandScore   = "command_score_pbt"
	propCommandState   = "command_stateful"
)

var (
	// Option pools covering ASCII, repeated prefixes, spaces, Hangul, and CJK.
	cscOptionPool = []string{
		"Apple", "Apricot", "Banana", "Blueberry", "Cherry",
		"New York", "New Jersey", "세션 닫기", "설정 열기", "검색", "日本語", "中文",
	}

	cscTypeQueries = []string{
		"a", "an", "ap", "b", "bl", "c", "new", "z", "zz", "셋", "ㅅㅅ", "설", "ㄴㄷ", "日", "中",
	}

	cscOptionPresets = [][]string{
		{"Apple", "Banana", "Cherry"},
		{"Apple", "Apricot", "Banana", "Blueberry", "Cherry"},
		{"New York", "New Jersey", "Nevada", "세션 닫기", "설정 열기", "검색", "日本語", "中文"},
		{"Apple", "세션 닫기"},
		{},
	}

	cscViewportSizes = []ggui.Size{
		ggui.Sz(420, 420),
		ggui.Sz(260, 260),
		ggui.Sz(220, 140),
		ggui.Sz(320, 90),
		ggui.Sz(640, 480),
	}

	cscPreedits = []string{"ㅅ", "세", "셋", "가", "日", "a"}
	cscCommits  = []string{"세", "설", "an", "App", "日", "x", "z"}
)

// ---- scripted IME ----

type cscIMEPreedit struct {
	text  string
	caret int
}

type cscIME struct {
	h         ggui.IMEHandler
	shown     string
	preedit   *cscIMEPreedit
	commit    string
	cancelled bool
	sessionOK bool
}

func (f *cscIME) show(s string, caret int) {
	f.shown = s
	f.h.Composition(s, caret)
}

func (f *cscIME) Update(image.Rectangle) (bool, error) {
	switch {
	case f.commit != "":
		c := f.commit
		f.commit = ""
		f.shown = ""
		f.h.Session()
		f.sessionOK = true
		f.h.Commit(c)
		f.show("", 0)
	case f.cancelled:
		f.cancelled = false
		f.shown = ""
		if f.h.CancelComposition != nil {
			f.h.CancelComposition()
		} else {
			f.show("", 0)
		}
	case f.preedit != nil:
		p := *f.preedit
		f.preedit = nil
		if !f.sessionOK {
			f.h.Session()
			f.sessionOK = true
		}
		f.show(p.text, p.caret)
	default:
		return false, nil
	}
	return true, nil
}

func (f *cscIME) Confirm() {
	if f.shown != "" {
		s := f.shown
		f.shown = ""
		f.h.Session()
		f.h.Commit(s)
	}
	f.show("", 0)
	f.sessionOK = false
}

func (f *cscIME) Cancel() {
	f.shown = ""
	f.show("", 0)
	f.sessionOK = false
}

func (f *cscIME) Rebase(string, string) {}

func (f *cscIME) Typed(s string) {
	f.Confirm()
	f.h.Session()
	f.h.Commit(s)
}

func (f *cscIME) drop() {
	f.preedit, f.commit, f.cancelled = nil, "", false
}

func failID(id string, err error) error {
	if err == nil {
		return nil
	}
	return homun.WithFailureID(id, err)
}

func focusedLabel(p *ggui.Probe) string {
	n, ok := p.Semantics().Focused()
	if !ok {
		return ""
	}
	return n.Name
}

// outsidePoint is a point off the field and its popup. In a small window the
// popup covers the "Outside" box, and a click there would pick an option.
func outsidePoint(p *ggui.Probe, size ggui.Size) ggui.Point {
	sem := p.Semantics()
	var pts []ggui.Point
	if n, ok := p.Find("Outside"); ok {
		pts = append(pts, n.Rect.Center())
	}
	pts = append(pts,
		ggui.Pt(size.W-8, size.H-8), ggui.Pt(8, size.H-8),
		ggui.Pt(size.W-8, 8), ggui.Pt(8, 8))
	for _, pt := range pts {
		covered := false
		for _, role := range []ggui.Role{ggui.RoleOption, ggui.RoleButton, ggui.RoleCombobox} {
			for _, n := range sem.Nodes(role) {
				covered = covered || n.Rect.Contains(pt)
			}
		}
		if !covered {
			return pt
		}
	}
	return ggui.Pt(-1, -1)
}

// ---- 1. Combobox (single-select) stateful property & fuzz ----

type cbxSUT struct {
	p        *ggui.Probe
	c        *ComboboxWidget[string]
	value    *ggui.StateValue[string]
	options  *ggui.StateValue[[]string]
	disabled *ggui.StateValue[bool]
	imes     []*cscIME
	restore  func()
	size     ggui.Size
	changes  []string
}

func newCbxSUT(initial string, opts []string, clearable bool, clearSentinel bool) *cbxSUT {
	s := &cbxSUT{
		value:    ggui.State(initial),
		options:  ggui.State(slices.Clone(opts)),
		disabled: ggui.State(false),
		size:     cscViewportSizes[0],
	}
	s.restore = ggui.SetIME(func(h ggui.IMEHandler) ggui.IME {
		im := &cscIME{h: h}
		s.imes = append(s.imes, im)
		return im
	})
	c := Combobox(s.value).
		BindOptions(s.options).
		BindDisabled(s.disabled).
		Name("Fruit").
		Placeholder("Pick").
		ClearButton(clearable).
		OnChange(func(v string) { s.changes = append(s.changes, v) })
	if clearSentinel {
		c = c.ClearTo("__NONE__")
	}
	s.c = c
	root := ggui.Provide(ggui.ReducedMotionKey, true,
		widget.Column(
			c,
			Button("After", nil),
			widget.Box(widget.Text("Outside")).Size(120, 40),
		).Gap(12),
	)
	s.p = ggui.NewProbe(root, s.size).Strict()
	s.p.Frame()
	if len(s.imes) == 0 {
		panic("Combobox did not register an IME")
	}
	return s
}

func (s *cbxSUT) close() {
	s.p.Close()
	s.restore()
}

func (s *cbxSUT) ime() *cscIME { return s.imes[0] }

func (s *cbxSUT) check(m cbxModel) error {
	// Never leave IME queue dangling when disabled/unfocused.
	if s.c.Popup().IsOpen() && reactive.Peek(s.disabled) {
		return failID("ui_csc:cbx_open_while_disabled", fmt.Errorf("popup open while disabled"))
	}
	sem := s.p.Semantics()
	if !reactive.Peek(s.disabled) {
		n, ok := sem.Find(ggui.RoleCombobox, "Fruit")
		if !ok {
			return failID("ui_csc:cbx_missing_node", fmt.Errorf("combobox semantics node missing"))
		}
		open := s.c.Popup().IsOpen()
		if n.Expanded != ggui.Expandable(open) {
			return failID("ui_csc:cbx_expanded_sync", fmt.Errorf("combobox Expanded=%v, popup.IsOpen=%v", n.Expanded, open))
		}
		if chev, ok := sem.Find(ggui.RoleButton, "Show options"); ok {
			if chev.Expanded != ggui.Expandable(open) {
				return failID("ui_csc:cbx_chevron_expanded_sync", fmt.Errorf("chevron Expanded=%v, popup.IsOpen=%v", chev.Expanded, open))
			}
		}
		if !s.c.typed && s.ime().shown == "" {
			wantLabel := ""
			if slices.Contains(reactive.Peek(s.options), reactive.Peek(s.value)) {
				wantLabel = reactive.Peek(s.value)
			}
			if n.Value != wantLabel {
				return failID("ui_csc:cbx_value_label_sync", fmt.Errorf("untyped input shows %q, want %q (value=%q, opts=%v)", n.Value, wantLabel, reactive.Peek(s.value), reactive.Peek(s.options)))
			}
		}
	}
	if len(s.changes) != m.expectedChanges {
		return failID("ui_csc:cbx_onchange_count", fmt.Errorf("changes=%v (len %d), want len %d", s.changes, len(s.changes), m.expectedChanges))
	}
	if s.c.Popup().IsOpen() {
		q := strings.ToLower(strings.TrimSpace(reactive.Peek(s.c.query)))
		for _, opt := range sem.Nodes(ggui.RoleOption) {
			if !strings.Contains(strings.ToLower(opt.Name), q) {
				return failID("ui_csc:cbx_nonmatch_visible", fmt.Errorf("option %q shown for query %q", opt.Name, q))
			}
		}
		if r := s.c.Popup().Rect(); r.Size.W < 0 || r.Size.H < 0 || math.IsNaN(r.Origin.X) || math.IsNaN(r.Origin.Y) {
			return failID("ui_csc:cbx_popup_rect", fmt.Errorf("invalid popup rect: %v", r))
		}
	}
	_ = m
	return nil
}

type cbxModel struct {
	opts            []string
	value           string
	disabled        bool
	clearable       bool
	clearSentinel   bool
	expectedChanges int

	sawIMEPreedit bool
	sawIMECommit  bool
	sawIMECancel  bool
	sawAsyncOpts  bool
	sawEnterPick  bool
	sawEscape     bool
	sawTabDismiss bool
	sawOutside    bool
	sawClear      bool
}

func (m cbxModel) clearTarget() string {
	if m.clearSentinel {
		return "__NONE__"
	}
	return ""
}

func comboboxActions() []stateful.ActionSpec[*cbxSUT, cbxModel] {
	none := gen.Const(struct{}{})
	return []stateful.ActionSpec[*cbxSUT, cbxModel]{
		stateful.NoArgRule("FocusInput", 3,
			func(s *cbxSUT) struct{} {
				if !reactive.Peek(s.disabled) {
					s.p.Tap("Fruit")
				}
				s.p.Frame()
				return struct{}{}
			},
			func(*cbxModel, struct{}) error { return nil }),

		stateful.NoArgRule("ToggleChevron", 2,
			func(s *cbxSUT) struct{} {
				if _, ok := s.p.Find("Show options"); ok {
					s.p.Tap("Show options")
				}
				s.p.Frame()
				return struct{}{}
			},
			func(*cbxModel, struct{}) error { return nil }),

		stateful.StaticRule("TypeQuery", 4, gen.ElementOf(cscTypeQueries),
			func(s *cbxSUT, q string) struct{} {
				if !reactive.Peek(s.disabled) {
					if focusedLabel(s.p) != "Fruit" {
						s.p.Tap("Fruit")
					}
					s.p.Text(q)
				}
				s.p.Frame()
				return struct{}{}
			},
			func(*cbxModel, string, struct{}) error { return nil }),

		stateful.StaticRule("IMEPreedit", 5, gen.ElementOf(cscPreedits),
			func(s *cbxSUT, text string) bool {
				if reactive.Peek(s.disabled) {
					s.ime().drop()
					return false
				}
				if focusedLabel(s.p) != "Fruit" {
					s.p.Tap("Fruit")
				}
				s.ime().preedit = &cscIMEPreedit{text: text, caret: len(text)}
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return s.ime().shown != ""
			},
			func(m *cbxModel, _ string, ran bool) error {
				if ran {
					m.sawIMEPreedit = true
				}
				return nil
			}),

		stateful.StaticRule("IMECommit", 4, gen.ElementOf(cscCommits),
			func(s *cbxSUT, text string) bool {
				if reactive.Peek(s.disabled) {
					s.ime().drop()
					return false
				}
				if focusedLabel(s.p) != "Fruit" {
					s.p.Tap("Fruit")
				}
				s.ime().commit = text
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return true
			},
			func(m *cbxModel, _ string, ran bool) error {
				if ran {
					m.sawIMECommit = true
				}
				return nil
			}),

		stateful.NoArgRule("IMECancel", 4,
			func(s *cbxSUT) bool {
				if reactive.Peek(s.disabled) {
					s.ime().drop()
					return false
				}
				was := s.ime().shown != ""
				s.ime().cancelled = true
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return was && s.ime().shown == ""
			},
			func(m *cbxModel, was bool) error {
				if was {
					m.sawIMECancel = true
				}
				return nil
			}),

		stateful.StaticRule("NavKey", 5, gen.OneOf(
			ggui.KeyArrowDown, ggui.KeyArrowUp, ggui.KeyHome, ggui.KeyEnd, ggui.KeyBackspace,
		),
			func(s *cbxSUT, k ggui.KeyboardKey) struct{} {
				if !reactive.Peek(s.disabled) {
					if focusedLabel(s.p) != "Fruit" {
						s.p.Tap("Fruit")
					}
					s.p.Type(ggui.Mods{}, k)
				}
				s.p.Frame()
				return struct{}{}
			},
			func(*cbxModel, ggui.KeyboardKey, struct{}) error { return nil }),

		stateful.NoArgRule("PressEnter", 4,
			func(s *cbxSUT) string {
				before := reactive.Peek(s.value)
				wasOpen := s.c.Popup().IsOpen()
				if !reactive.Peek(s.disabled) && wasOpen {
					s.p.Type(ggui.Mods{}, ggui.KeyEnter)
				}
				s.p.Frame()
				after := reactive.Peek(s.value)
				if after != before {
					return after
				}
				return "\x00"
			},
			func(m *cbxModel, chosen string) error {
				if chosen != "\x00" {
					m.value = chosen
					m.expectedChanges++
					m.sawEnterPick = true
				}
				return nil
			}),

		stateful.NoArgRule("PressEscape", 4,
			func(s *cbxSUT) bool {
				wasOpen := s.c.Popup().IsOpen()
				if !reactive.Peek(s.disabled) {
					s.p.Type(ggui.Mods{}, ggui.KeyEscape)
				}
				s.p.Frame()
				return wasOpen && !s.c.Popup().IsOpen()
			},
			func(m *cbxModel, closed bool) error {
				if closed {
					m.sawEscape = true
				}
				return nil
			}),

		stateful.NoArgRule("PressTab", 3,
			func(s *cbxSUT) bool {
				wasOpen := s.c.Popup().IsOpen()
				s.p.Type(ggui.Mods{}, ggui.KeyTab)
				s.p.Frame()
				return wasOpen && !s.c.Popup().IsOpen()
			},
			func(m *cbxModel, closed bool) error {
				if closed {
					m.sawTabDismiss = true
				}
				return nil
			}),

		stateful.NoArgRule("ClickOutside", 3,
			func(s *cbxSUT) bool {
				wasOpen := s.c.Popup().IsOpen()
				s.p.Click(outsidePoint(s.p, s.size))
				s.p.Frame()
				return wasOpen && !s.c.Popup().IsOpen()
			},
			func(m *cbxModel, closed bool) error {
				if closed {
					m.sawOutside = true
				}
				return nil
			}),

		stateful.NoArgRule("TapClear", 6,
			func(s *cbxSUT) bool {
				if _, ok := s.p.Find("Clear"); !ok {
					return false
				}
				before := reactive.Peek(s.value)
				s.p.Tap("Clear")
				s.p.Frame()
				return reactive.Peek(s.value) != before
			},
			func(m *cbxModel, changed bool) error {
				if changed {
					m.value = m.clearTarget()
					m.expectedChanges++
					m.sawClear = true
				}
				return nil
			}),

		stateful.StaticRule("UpdateOptions", 3, gen.IntRange(0, len(cscOptionPresets)-1),
			func(s *cbxSUT, idx int) bool {
				wasOpen := s.c.Popup().IsOpen()
				s.p.Set(s.options, slices.Clone(cscOptionPresets[idx]))
				s.p.Frame()
				return wasOpen
			},
			func(m *cbxModel, idx int, wasOpen bool) error {
				m.opts = slices.Clone(cscOptionPresets[idx])
				if wasOpen {
					m.sawAsyncOpts = true
				}
				return nil
			}),

		stateful.StaticRule("SetExternalValue", 2, gen.ElementOf(append([]string{"", "Absent"}, cscOptionPool[:6]...)),
			func(s *cbxSUT, v string) struct{} {
				s.p.Set(s.value, v)
				s.p.Frame()
				return struct{}{}
			},
			func(m *cbxModel, v string, _ struct{}) error {
				m.value = v
				return nil
			}),

		stateful.StaticRule("ToggleDisabled", 3, gen.Bool(),
			func(s *cbxSUT, d bool) struct{} {
				s.p.Set(s.disabled, d)
				if d {
					s.ime().drop()
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *cbxModel, d bool, _ struct{}) error {
				m.disabled = d
				return nil
			}),

		stateful.StaticRule("ResizeWindow", 2, gen.IntRange(0, len(cscViewportSizes)-1),
			func(s *cbxSUT, idx int) struct{} {
				s.size = cscViewportSizes[idx]
				s.p.Resize(s.size)
				s.p.Frame()
				return struct{}{}
			},
			func(*cbxModel, int, struct{}) error { return nil }),

		stateful.StaticRule("SemanticsToggle", 1, none,
			func(s *cbxSUT, _ struct{}) struct{} {
				kind := ggui.ActionExpand
				if s.c.Popup().IsOpen() {
					kind = ggui.ActionCollapse
				}
				s.c.act(ggui.SemanticsAction{Kind: kind})
				s.p.Frame()
				return struct{}{}
			},
			func(*cbxModel, struct{}, struct{}) error { return nil }),
	}
}

func comboboxSingleProperty(t *homun.T) {
	var last cbxModel
	cfg := stateful.Config[*cbxSUT, cbxModel]{
		MaxSteps: 28,
		Init: func(t *homun.T) (*cbxSUT, cbxModel) {
			preset := t.Draw("preset", gen.IntRange(0, 2))
			opts := slices.Clone(cscOptionPresets[preset])
			initVal := opts[t.Draw("init_idx", gen.IntRange(0, len(opts)-1))]
			clearable := t.Draw("clearable", gen.Bool())
			clearSentinel := clearable && t.Draw("clear_sentinel", gen.Bool())
			m := cbxModel{opts: opts, value: initVal, clearable: clearable, clearSentinel: clearSentinel}
			return newCbxSUT(initVal, opts, clearable, clearSentinel), m
		},
		CloseSUT:       func(s *cbxSUT) { s.close() },
		Actions:        comboboxActions(),
		CheckInvariant: func(s *cbxSUT, m cbxModel) error { return s.check(m) },
		AfterStep: func(t *homun.T, s *cbxSUT, m cbxModel) {
			last = m
			score := float64(m.expectedChanges * 3)
			if s.c.Popup().IsOpen() {
				score += 2
			}
			if s.ime().shown != "" {
				score += 4
			}
			if m.sawClear {
				score += 3
			}
			if m.sawEscape {
				score += 2
			}
			if m.sawEnterPick {
				score += 3
			}
			if m.sawIMECancel {
				score += 2
			}
			t.Target(score)
		},
	}
	stateful.Property(cfg)(t)
	t.Classify("ime_preedit", last.sawIMEPreedit)
	t.Classify("ime_commit", last.sawIMECommit)
	t.Classify("ime_cancel", last.sawIMECancel)
	t.Classify("async_opts_while_open", last.sawAsyncOpts)
	t.Classify("enter_selection", last.sawEnterPick)
	t.Classify("escape_dismiss", last.sawEscape)
	t.Classify("tab_dismiss", last.sawTabDismiss)
	t.Classify("outside_click_dismiss", last.sawOutside)
	t.Classify("clear_button", last.sawClear)
}

func TestComboboxStatefulHomun(t *testing.T) {
	homun.Check(t, comboboxSingleProperty,
		homun.WithPropID(propComboboxSingle),
		homun.WithWorkers(1),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(55),
	)
}

func FuzzComboboxStatefulHomun(f *testing.F) {
	homun.Fuzz(f, comboboxSingleProperty, homun.WithPropID(propComboboxSingle))
}

// ---- 2. ComboboxMultiple (chips) stateful property & fuzz ----

type chipsSUT struct {
	p        *ggui.Probe
	c        *ComboboxMultipleWidget[string]
	values   *ggui.StateValue[[]string]
	options  *ggui.StateValue[[]string]
	disabled *ggui.StateValue[bool]
	imes     []*cscIME
	restore  func()
	size     ggui.Size
	changes  int
}

func newChipsSUT(initial, opts []string) *chipsSUT {
	s := &chipsSUT{
		values:   ggui.State(slices.Clone(initial)),
		options:  ggui.State(slices.Clone(opts)),
		disabled: ggui.State(false),
		size:     cscViewportSizes[0],
	}
	s.restore = ggui.SetIME(func(h ggui.IMEHandler) ggui.IME {
		im := &cscIME{h: h}
		s.imes = append(s.imes, im)
		return im
	})
	c := ComboboxMultiple(s.values).
		Key("chips-key").
		BindOptions(s.options).
		BindDisabled(s.disabled).
		Name("Tags").
		Placeholder("Add tag").
		OnChange(func(next []string) {
			s.changes++
			// Mutate delivered slice to prove isolation.
			if len(next) > 0 {
				next[0] = "__MUTATED__"
			}
		})
	s.c = c
	root := ggui.Provide(ggui.ReducedMotionKey, true,
		widget.Column(
			c,
			Button("After", nil),
			widget.Box(widget.Text("Outside")).Size(120, 40),
		).Gap(12),
	)
	s.p = ggui.NewProbe(root, s.size).Strict()
	s.p.Frame()
	if len(s.imes) == 0 {
		panic("ComboboxMultiple did not register an IME")
	}
	return s
}

func (s *chipsSUT) close() {
	s.p.Close()
	s.restore()
}

func (s *chipsSUT) ime() *cscIME { return s.imes[0] }

func (s *chipsSUT) check(m chipsModel) error {
	sem := s.p.Semantics()
	open := s.c.Popup().IsOpen()
	if reactive.Peek(s.disabled) && open {
		return failID("ui_csc:chips_open_while_disabled", fmt.Errorf("chips popup open while disabled"))
	}
	if !reactive.Peek(s.disabled) {
		n, ok := sem.Find(ggui.RoleCombobox, "Tags")
		if !ok {
			return failID("ui_csc:chips_missing_node", fmt.Errorf("chips combobox semantics node missing"))
		}
		if n.Expanded != ggui.Expandable(open) {
			return failID("ui_csc:chips_expanded_sync", fmt.Errorf("chips Expanded=%v, popup.IsOpen=%v", n.Expanded, open))
		}
	}
	curVals := reactive.Peek(s.values)
	if !slices.Equal(curVals, m.values) {
		return failID("ui_csc:chips_values_mismatch", fmt.Errorf("values=%v, model=%v", curVals, m.values))
	}
	if s.changes != m.expectedChanges {
		return failID("ui_csc:chips_onchange_count", fmt.Errorf("changes=%d, want %d", s.changes, m.expectedChanges))
	}
	// Every selected value must expose a Remove chip button (even if absent from options).
	for _, v := range curVals {
		btn, ok := sem.Find(ggui.RoleButton, "Remove "+v)
		if !ok {
			return failID("ui_csc:chips_missing_remove_btn", fmt.Errorf("missing Remove %s button for values=%v", v, curVals))
		}
		if btn.Disabled != reactive.Peek(s.disabled) {
			return failID("ui_csc:chips_remove_disabled_sync", fmt.Errorf("Remove %s disabled=%v, want %v", v, btn.Disabled, reactive.Peek(s.disabled)))
		}
	}
	if open {
		q := strings.ToLower(strings.TrimSpace(reactive.Peek(s.c.query)))
		for _, opt := range sem.Nodes(ggui.RoleOption) {
			if !strings.Contains(strings.ToLower(opt.Name), q) {
				return failID("ui_csc:chips_nonmatch_visible", fmt.Errorf("option %q shown for query %q", opt.Name, q))
			}
			wantChecked := slices.Contains(curVals, opt.Name)
			if opt.Checked != ggui.Tri(wantChecked) {
				return failID("ui_csc:chips_checked_sync", fmt.Errorf("option %q checked=%v, want %v (vals=%v)", opt.Name, opt.Checked, wantChecked, curVals))
			}
		}
	}
	return nil
}

type chipsModel struct {
	values          []string
	opts            []string
	disabled        bool
	expectedChanges int

	sawAddChip     bool
	sawBackspaceRm bool
	sawCloseBtnRm  bool
	sawIMEPreedit  bool
	sawIMECommit   bool
	sawIMECancel   bool
	sawAsyncOpts   bool
	sawEscape      bool
	sawTabDismiss  bool
	sawOutside     bool
}

func chipsActions() []stateful.ActionSpec[*chipsSUT, chipsModel] {
	return []stateful.ActionSpec[*chipsSUT, chipsModel]{
		stateful.NoArgRule("FocusTags", 3,
			func(s *chipsSUT) struct{} {
				if !reactive.Peek(s.disabled) {
					// Tab or tap the trailing input area so we do not accidentally
					// click a chip's Remove button when chips span the field center.
					if f, ok := s.p.Find("Tags"); ok && !f.Rect.Empty() {
						s.p.Click(ggui.Pt(f.Rect.Origin.X+f.Rect.Size.W-6, f.Rect.Origin.Y+f.Rect.Size.H-6))
					}
				}
				s.p.Frame()
				return struct{}{}
			},
			func(*chipsModel, struct{}) error { return nil }),

		stateful.StaticRule("TypeQuery", 4, gen.ElementOf(cscTypeQueries),
			func(s *chipsSUT, q string) struct{} {
				if !reactive.Peek(s.disabled) {
					if focusedLabel(s.p) != "Tags" {
						if f, ok := s.p.Find("Tags"); ok && !f.Rect.Empty() {
							s.p.Click(ggui.Pt(f.Rect.Origin.X+f.Rect.Size.W-6, f.Rect.Origin.Y+f.Rect.Size.H-6))
						}
					}
					s.p.Text(q)
				}
				s.p.Frame()
				return struct{}{}
			},
			func(*chipsModel, string, struct{}) error { return nil }),

		stateful.StaticRule("IMEPreedit", 5, gen.ElementOf(cscPreedits),
			func(s *chipsSUT, text string) bool {
				if reactive.Peek(s.disabled) {
					s.ime().drop()
					return false
				}
				if focusedLabel(s.p) != "Tags" {
					if f, ok := s.p.Find("Tags"); ok && !f.Rect.Empty() {
						s.p.Click(ggui.Pt(f.Rect.Origin.X+f.Rect.Size.W-6, f.Rect.Origin.Y+f.Rect.Size.H-6))
					}
				}
				s.ime().preedit = &cscIMEPreedit{text: text, caret: len(text)}
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return s.ime().shown != ""
			},
			func(m *chipsModel, _ string, ran bool) error {
				if ran {
					m.sawIMEPreedit = true
				}
				return nil
			}),

		stateful.StaticRule("IMECommit", 4, gen.ElementOf(cscCommits),
			func(s *chipsSUT, text string) bool {
				if reactive.Peek(s.disabled) {
					s.ime().drop()
					return false
				}
				if focusedLabel(s.p) != "Tags" {
					if f, ok := s.p.Find("Tags"); ok && !f.Rect.Empty() {
						s.p.Click(ggui.Pt(f.Rect.Origin.X+f.Rect.Size.W-6, f.Rect.Origin.Y+f.Rect.Size.H-6))
					}
				}
				s.ime().commit = text
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return true
			},
			func(m *chipsModel, _ string, ran bool) error {
				if ran {
					m.sawIMECommit = true
				}
				return nil
			}),

		stateful.NoArgRule("IMECancel", 4,
			func(s *chipsSUT) bool {
				if reactive.Peek(s.disabled) {
					s.ime().drop()
					return false
				}
				was := s.ime().shown != ""
				s.ime().cancelled = true
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return was && s.ime().shown == ""
			},
			func(m *chipsModel, was bool) error {
				if was {
					m.sawIMECancel = true
				}
				return nil
			}),

		stateful.NoArgRule("Backspace", 4,
			func(s *chipsSUT) struct {
				hadPreedit bool
				removed    []string
				before     []string
			} {
				before := slices.Clone(reactive.Peek(s.values))
				hadPreedit := s.ime().shown != ""
				if !reactive.Peek(s.disabled) {
					if focusedLabel(s.p) != "Tags" {
						if f, ok := s.p.Find("Tags"); ok && !f.Rect.Empty() {
							s.p.Click(ggui.Pt(f.Rect.Origin.X+f.Rect.Size.W-6, f.Rect.Origin.Y+f.Rect.Size.H-6))
						}
					}
					s.p.Type(ggui.Mods{}, ggui.KeyBackspace)
				}
				s.p.Frame()
				return struct {
					hadPreedit bool
					removed    []string
					before     []string
				}{hadPreedit: hadPreedit, removed: slices.Clone(reactive.Peek(s.values)), before: before}
			},
			func(m *chipsModel, res struct {
				hadPreedit bool
				removed    []string
				before     []string
			}) error {
				if res.hadPreedit && !slices.Equal(res.removed, res.before) {
					return failID("ui_csc:chips_backspace_during_ime_removed_chip",
						fmt.Errorf("Backspace while IME preedit active removed chip: before=%v after=%v", res.before, res.removed))
				}
				if !slices.Equal(res.removed, m.values) {
					m.values = slices.Clone(res.removed)
					m.expectedChanges++
					m.sawBackspaceRm = true
				}
				return nil
			}),

		stateful.StaticRule("NavKey", 4, gen.OneOf(ggui.KeyArrowDown, ggui.KeyArrowUp, ggui.KeyHome, ggui.KeyEnd),
			func(s *chipsSUT, k ggui.KeyboardKey) struct{} {
				if !reactive.Peek(s.disabled) {
					if focusedLabel(s.p) != "Tags" {
						if f, ok := s.p.Find("Tags"); ok && !f.Rect.Empty() {
							s.p.Click(ggui.Pt(f.Rect.Origin.X+f.Rect.Size.W-6, f.Rect.Origin.Y+f.Rect.Size.H-6))
						}
					}
					s.p.Type(ggui.Mods{}, k)
				}
				s.p.Frame()
				return struct{}{}
			},
			func(*chipsModel, ggui.KeyboardKey, struct{}) error { return nil }),

		stateful.NoArgRule("PressEnterToggle", 5,
			func(s *chipsSUT) []string {
				if !reactive.Peek(s.disabled) && s.c.Popup().IsOpen() {
					s.p.Type(ggui.Mods{}, ggui.KeyEnter)
				}
				s.p.Frame()
				return slices.Clone(reactive.Peek(s.values))
			},
			func(m *chipsModel, after []string) error {
				if !slices.Equal(after, m.values) {
					if len(after) > len(m.values) {
						m.sawAddChip = true
					}
					m.values = slices.Clone(after)
					m.expectedChanges++
				}
				return nil
			}),

		stateful.StaticRule("RemoveChipButton", 4, gen.IntRange(0, 7),
			func(s *chipsSUT, idx int) struct {
				attempted bool
				after     []string
			} {
				vals := reactive.Peek(s.values)
				attempted := false
				if !reactive.Peek(s.disabled) && len(vals) > 0 {
					target := vals[idx%len(vals)]
					if f, ok := s.p.Find("Remove " + target); ok && !f.Rect.Empty() {
						s.p.Tap("Remove " + target)
						attempted = true
					}
				}
				s.p.Frame()
				return struct {
					attempted bool
					after     []string
				}{attempted: attempted, after: slices.Clone(reactive.Peek(s.values))}
			},
			func(m *chipsModel, idx int, res struct {
				attempted bool
				after     []string
			}) error {
				if res.attempted && !m.disabled && len(m.values) > 0 {
					target := m.values[idx%len(m.values)]
					want := withValue(m.values, target, false)
					if !slices.Equal(res.after, want) {
						return failID("ui_csc:chips_remove_btn_mismatch", fmt.Errorf("Remove %s left %v, want %v", target, res.after, want))
					}
					if !slices.Equal(res.after, m.values) {
						m.values = want
						m.expectedChanges++
						m.sawCloseBtnRm = true
					}
				}
				return nil
			}),

		stateful.NoArgRule("PressEscape", 4,
			func(s *chipsSUT) bool {
				wasOpen := s.c.Popup().IsOpen()
				if !reactive.Peek(s.disabled) {
					s.p.Type(ggui.Mods{}, ggui.KeyEscape)
				}
				s.p.Frame()
				return wasOpen && !s.c.Popup().IsOpen()
			},
			func(m *chipsModel, closed bool) error {
				if closed {
					m.sawEscape = true
				}
				return nil
			}),

		stateful.NoArgRule("PressTab", 3,
			func(s *chipsSUT) bool {
				wasOpen := s.c.Popup().IsOpen()
				s.p.Type(ggui.Mods{}, ggui.KeyTab)
				s.p.Frame()
				return wasOpen && !s.c.Popup().IsOpen()
			},
			func(m *chipsModel, closed bool) error {
				if closed {
					m.sawTabDismiss = true
				}
				return nil
			}),

		stateful.NoArgRule("ClickOutside", 3,
			func(s *chipsSUT) bool {
				wasOpen := s.c.Popup().IsOpen()
				s.p.Click(outsidePoint(s.p, s.size))
				s.p.Frame()
				return wasOpen && !s.c.Popup().IsOpen()
			},
			func(m *chipsModel, closed bool) error {
				if closed {
					m.sawOutside = true
				}
				return nil
			}),

		stateful.StaticRule("UpdateOptions", 3, gen.IntRange(0, len(cscOptionPresets)-1),
			func(s *chipsSUT, idx int) bool {
				wasOpen := s.c.Popup().IsOpen()
				s.p.Set(s.options, slices.Clone(cscOptionPresets[idx]))
				s.p.Frame()
				return wasOpen
			},
			func(m *chipsModel, idx int, wasOpen bool) error {
				m.opts = slices.Clone(cscOptionPresets[idx])
				if wasOpen {
					m.sawAsyncOpts = true
				}
				return nil
			}),

		stateful.StaticRule("ExternalValues", 2, gen.Subset([]string{"Apple", "Banana", "ExternalOnly"}),
			func(s *chipsSUT, vals []string) struct{} {
				s.p.Set(s.values, slices.Clone(vals))
				s.p.Frame()
				return struct{}{}
			},
			func(m *chipsModel, vals []string, _ struct{}) error {
				m.values = slices.Clone(vals)
				return nil
			}),

		stateful.StaticRule("ToggleDisabled", 3, gen.Bool(),
			func(s *chipsSUT, d bool) struct{} {
				s.p.Set(s.disabled, d)
				if d {
					s.ime().drop()
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *chipsModel, d bool, _ struct{}) error {
				m.disabled = d
				return nil
			}),

		stateful.StaticRule("ResizeWindow", 2, gen.IntRange(0, len(cscViewportSizes)-1),
			func(s *chipsSUT, idx int) struct{} {
				s.size = cscViewportSizes[idx]
				s.p.Resize(s.size)
				s.p.Frame()
				return struct{}{}
			},
			func(*chipsModel, int, struct{}) error { return nil }),
	}
}

func comboboxChipsProperty(t *homun.T) {
	var last chipsModel
	cfg := stateful.Config[*chipsSUT, chipsModel]{
		MaxSteps: 28,
		Init: func(t *homun.T) (*chipsSUT, chipsModel) {
			preset := t.Draw("preset", gen.IntRange(0, 2))
			opts := slices.Clone(cscOptionPresets[preset])
			initVals := t.Draw("init_vals", gen.Subset(opts[:min(len(opts), 2)]))
			m := chipsModel{values: slices.Clone(initVals), opts: opts}
			return newChipsSUT(initVals, opts), m
		},
		CloseSUT:       func(s *chipsSUT) { s.close() },
		Actions:        chipsActions(),
		CheckInvariant: func(s *chipsSUT, m chipsModel) error { return s.check(m) },
		AfterStep: func(t *homun.T, s *chipsSUT, m chipsModel) {
			last = m
			score := float64(len(m.values)*3 + m.expectedChanges*2)
			if s.c.Popup().IsOpen() {
				score += 2
			}
			if s.ime().shown != "" {
				score += 5
			}
			if m.sawIMECancel {
				score += 4
			}
			if m.sawBackspaceRm {
				score += 3
			}
			t.Target(score)
		},
	}
	stateful.Property(cfg)(t)
	t.Classify("chips_add", last.sawAddChip)
	t.Classify("chips_backspace_rm", last.sawBackspaceRm)
	t.Classify("chips_close_btn_rm", last.sawCloseBtnRm)
	t.Classify("chips_ime_preedit", last.sawIMEPreedit)
	t.Classify("chips_ime_commit", last.sawIMECommit)
	t.Classify("chips_ime_cancel", last.sawIMECancel)
	t.Classify("chips_async_opts", last.sawAsyncOpts)
	t.Classify("chips_escape", last.sawEscape)
	t.Classify("chips_tab", last.sawTabDismiss)
	t.Classify("chips_outside", last.sawOutside)
}

func TestComboboxChipsStatefulHomun(t *testing.T) {
	homun.Check(t, comboboxChipsProperty,
		homun.WithPropID(propComboboxChips),
		homun.WithWorkers(1),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(30),
	)
}

func TestComboboxChipsKeyIdentityRegressionHomun(t *testing.T) {
	// Positional childKey reuse on chip removal inherited stale hover fill
	// state under Probe.Strict (ui/combobox_chips.go).
	homun.Replay(t, "v1:63cf02af:6:2667003f34637db3:000101010800", comboboxChipsProperty,
		homun.WithPropID(propComboboxChips))
}

func TestComboboxChipsFocusPreserveRegressionHomun(t *testing.T) {
	// Rebuilding combobox chips on external slice updates dropped focus ring
	// for one frame when a chip's remove button held keyboard focus.
	homun.Replay(t, "v1:63cf02af:17:d2da58ceb352b34c:0000000100010d000100010a010d000101", comboboxChipsProperty,
		homun.WithPropID(propComboboxChips))
}

func FuzzComboboxChipsStatefulHomun(f *testing.F) {
	homun.Fuzz(f, comboboxChipsProperty, homun.WithPropID(propComboboxChips))
}

// ---- 3. Select stateful property & fuzz ----

type selSUT struct {
	p        *ggui.Probe
	s        *SelectWidget[string]
	value    *ggui.StateValue[string]
	options  *ggui.StateValue[[]string]
	disabled *ggui.StateValue[bool]
	invalid  *ggui.StateValue[bool]
	rebuild  *ggui.StateValue[int]
	size     ggui.Size
	topPad   *ggui.StateValue[float64]
	changes  []string
	align    bool
	grouped  bool
	disSet   map[string]bool
}

func newSelSUT(initial string, opts []string, align, grouped, small bool, disSet map[string]bool) *selSUT {
	st := &selSUT{
		value:    ggui.State(initial),
		options:  ggui.State(slices.Clone(opts)),
		disabled: ggui.State(false),
		invalid:  ggui.State(false),
		rebuild:  ggui.State(0),
		size:     ggui.Sz(320, 260),
		topPad:   ggui.State(0.0),
		align:    align,
		grouped:  grouped,
		disSet:   disSet,
	}
	buildSelect := func() *SelectWidget[string] {
		sel := Select(st.value).
			BindOptions(st.options).
			BindDisabled(st.disabled).
			BindInvalid(st.invalid).
			Placeholder("Pick").
			Name("Choice").
			AlignItemWithTrigger(align).
			DisabledOption(func(v string) bool { return disSet[v] }).
			OnChange(func(v string) { st.changes = append(st.changes, v) })
		if small {
			sel = sel.Small()
		}
		if grouped {
			sel = sel.GroupBy(func(v string) string {
				if len(v) == 0 {
					return ""
				}
				if v[0] < 'M' {
					return "A-L"
				}
				return "M-Z"
			})
		}
		st.s = sel
		return sel
	}
	root := ggui.Provide(ggui.ReducedMotionKey, true,
		ggui.Component(func(ggui.Build) ggui.Widget {
			_ = reactive.Get(st.rebuild)
			return widget.Column(
				widget.EmptyBox().Height(reactive.Get(st.topPad)),
				buildSelect(),
				Button("After", nil),
				widget.Box(widget.Text("Outside")).Size(100, 30),
			).Gap(8)
		}),
	)
	st.p = ggui.NewProbe(root, st.size).Strict()
	st.p.Advance(0)
	return st
}

func (s *selSUT) close() { s.p.Close() }

func (s *selSUT) check(m selModel) error {
	open := s.s.Popup().IsOpen()
	if reactive.Peek(s.disabled) && open {
		return failID("ui_csc:sel_open_while_disabled", fmt.Errorf("select popup open while disabled"))
	}
	sem := s.p.Semantics()
	if n, ok := sem.Find(ggui.RoleSelect, "Choice"); ok {
		if n.Expanded != ggui.Expandable(open) {
			return failID("ui_csc:sel_expanded_sync", fmt.Errorf("select Expanded=%v, popup.IsOpen=%v", n.Expanded, open))
		}
		if n.Disabled != reactive.Peek(s.disabled) {
			return failID("ui_csc:sel_disabled_sync", fmt.Errorf("select Disabled=%v, want %v", n.Disabled, reactive.Peek(s.disabled)))
		}
	}
	if len(s.changes) != m.expectedChanges {
		return failID("ui_csc:sel_onchange_count", fmt.Errorf("changes=%v, want len %d", s.changes, m.expectedChanges))
	}
	for _, c := range s.changes {
		if s.disSet[c] {
			return failID("ui_csc:sel_chose_disabled", fmt.Errorf("disabled option %q was chosen", c))
		}
	}
	if open {
		if r := s.s.Popup().Rect(); r.Size.W < 0 || r.Size.H < 0 || math.IsNaN(r.Origin.X) || math.IsNaN(r.Origin.Y) || math.IsNaN(r.Size.H) {
			return failID("ui_csc:sel_popup_rect", fmt.Errorf("invalid select popup rect: %v", r))
		}
		// Highlight, if non-negative, must be in range.
		if s.s.highlight >= len(s.s.options) {
			return failID("ui_csc:sel_highlight_oob", fmt.Errorf("highlight=%d >= len(options)=%d", s.s.highlight, len(s.s.options)))
		}
		if s.s.highlight >= 0 && !s.s.enabled(s.s.highlight) && s.s.index() != s.s.highlight {
			return failID("ui_csc:sel_highlight_disabled", fmt.Errorf("highlight=%d (%q) is disabled", s.s.highlight, s.s.options[s.s.highlight]))
		}
		// After layout, non-aligned popups must never remain clamped to MaxHeight(0) from Adopt.
		if !s.align && len(s.s.options) > 0 && s.size.H >= 120 {
			if s.s.Popup().Rect().Size.H < 20 {
				return failID("ui_csc:sel_collapsed_after_rebuild", fmt.Errorf("non-aligned popup collapsed to %v on screen %v", s.s.Popup().Rect(), s.size))
			}
		}
	}
	return nil
}

type selModel struct {
	opts            []string
	value           string
	expectedChanges int
	disSet          map[string]bool

	sawTypeahead   bool
	sawDisabled    bool
	sawExternalVal bool
	sawResizeOpen  bool
	sawRebuildOpen bool
}

var selOptionSets = [][]string{
	{"Apple", "Banana", "Blueberry", "Cherry", "Cranberry", "Date", "Elderberry", "Fig", "Grape", "Lemon", "Lime", "Mango"},
	{"Ada", "Alan", "Aaron", "New Jersey", "New York", "Ohio"},
	{"Apple", "Banana", "Cherry"},
	{},
}

func selectActions() []stateful.ActionSpec[*selSUT, selModel] {
	return []stateful.ActionSpec[*selSUT, selModel]{
		stateful.NoArgRule("FocusOrTap", 3,
			func(s *selSUT) string {
				before := reactive.Peek(s.value)
				if !reactive.Peek(s.disabled) {
					s.p.Tap("Choice")
				}
				s.p.Frame()
				if after := reactive.Peek(s.value); after != before {
					return after
				}
				return "\x00"
			},
			func(m *selModel, chosen string) error {
				if chosen != "\x00" {
					m.value = chosen
					m.expectedChanges++
				}
				return nil
			}),

		stateful.StaticRule("KeyPress", 5, gen.OneOf(
			ggui.KeyArrowDown, ggui.KeyArrowUp, ggui.KeyHome, ggui.KeyEnd,
			ggui.KeyEnter, ggui.KeySpace, ggui.KeyEscape, ggui.KeyTab,
		),
			func(s *selSUT, k ggui.KeyboardKey) string {
				before := reactive.Peek(s.value)
				if !reactive.Peek(s.disabled) {
					if k == ggui.KeyTab {
						s.p.Type(ggui.Mods{}, k)
					} else {
						if focusedLabel(s.p) != "Choice" {
							s.p.Type(ggui.Mods{}, ggui.KeyTab)
						}
						s.p.Type(ggui.Mods{}, k)
					}
				}
				s.p.Frame()
				after := reactive.Peek(s.value)
				if after != before {
					return after
				}
				return "\x00"
			},
			func(m *selModel, _ ggui.KeyboardKey, chosen string) error {
				if chosen != "\x00" {
					m.value = chosen
					m.expectedChanges++
				}
				return nil
			}),

		stateful.StaticRule("Typeahead", 5, gen.ElementOf([]string{"a", "b", "c", "l", "n", " ", "z", "o"}),
			func(s *selSUT, txt string) struct {
				changed string
				wasOpen bool
			} {
				before := reactive.Peek(s.value)
				wasOpen := s.s.Popup().IsOpen()
				if !reactive.Peek(s.disabled) {
					if focusedLabel(s.p) != "Choice" {
						s.p.Type(ggui.Mods{}, ggui.KeyTab)
					}
					if txt == " " {
						s.p.TypeText(ggui.Mods{}, ggui.KeySpace, " ")
					} else {
						s.p.Text(txt)
					}
				}
				s.p.Frame()
				after := reactive.Peek(s.value)
				if after != before {
					return struct {
						changed string
						wasOpen bool
					}{changed: after, wasOpen: wasOpen}
				}
				return struct {
					changed string
					wasOpen bool
				}{changed: "\x00", wasOpen: wasOpen}
			},
			func(m *selModel, txt string, res struct {
				changed string
				wasOpen bool
			}) error {
				if txt != " " && txt != "z" {
					m.sawTypeahead = true
				}
				if res.changed != "\x00" {
					m.value = res.changed
					m.expectedChanges++
				}
				return nil
			}),

		stateful.StaticRule("AdvanceClock", 3, gen.OneOf(200*time.Millisecond, 800*time.Millisecond),
			func(s *selSUT, d time.Duration) struct{} {
				s.p.Advance(d)
				return struct{}{}
			},
			func(*selModel, time.Duration, struct{}) error { return nil }),

		stateful.StaticRule("ExternalValue", 3, gen.ElementOf([]string{"", "Absent", "Apple", "Banana", "Cherry", "Mango", "New York"}),
			func(s *selSUT, v string) struct{} {
				s.p.Set(s.value, v)
				s.p.Frame()
				return struct{}{}
			},
			func(m *selModel, v string, _ struct{}) error {
				m.value = v
				m.sawExternalVal = true
				return nil
			}),

		stateful.StaticRule("UpdateOptions", 3, gen.IntRange(0, len(selOptionSets)-1),
			func(s *selSUT, idx int) struct{} {
				s.p.Set(s.options, slices.Clone(selOptionSets[idx]))
				s.p.Frame()
				return struct{}{}
			},
			func(m *selModel, idx int, _ struct{}) error {
				m.opts = slices.Clone(selOptionSets[idx])
				return nil
			}),

		stateful.StaticRule("ResizeWindow", 3, gen.IntRange(0, len(cscViewportSizes)-1),
			func(s *selSUT, idx int) bool {
				wasOpen := s.s.Popup().IsOpen()
				s.size = cscViewportSizes[idx]
				s.p.Resize(s.size)
				s.p.Frame()
				return wasOpen
			},
			func(m *selModel, _ int, wasOpen bool) error {
				if wasOpen {
					m.sawResizeOpen = true
				}
				return nil
			}),

		stateful.StaticRule("MoveTriggerVertical", 2, gen.OneOf(0.0, 90.0, 180.0),
			func(s *selSUT, pad float64) bool {
				wasOpen := s.s.Popup().IsOpen()
				s.p.Set(s.topPad, pad)
				s.p.Frame()
				return wasOpen
			},
			func(m *selModel, _ float64, wasOpen bool) error {
				if wasOpen {
					m.sawResizeOpen = true
				}
				return nil
			}),

		stateful.NoArgRule("RebuildWhileRunning", 2,
			func(s *selSUT) bool {
				wasOpen := s.s.Popup().IsOpen()
				s.p.Set(s.rebuild, reactive.Peek(s.rebuild)+1)
				s.p.Frame()
				return wasOpen
			},
			func(m *selModel, wasOpen bool) error {
				if wasOpen {
					m.sawRebuildOpen = true
				}
				return nil
			}),

		stateful.StaticRule("ToggleDisabled", 3, gen.Bool(),
			func(s *selSUT, d bool) struct{} {
				s.p.Set(s.disabled, d)
				s.p.Frame()
				return struct{}{}
			},
			func(m *selModel, d bool, _ struct{}) error {
				if d {
					m.sawDisabled = true
				}
				return nil
			}),

		stateful.StaticRule("SemanticsSelect", 2, gen.ElementOf([]string{"Apple", "Banana", "Cherry", "Absent"}),
			func(s *selSUT, label string) bool {
				before := reactive.Peek(s.value)
				s.s.Act(ggui.SemanticsAction{Kind: ggui.ActionSelect, Text: label})
				s.p.Frame()
				return reactive.Peek(s.value) != before
			},
			func(m *selModel, label string, changed bool) error {
				if changed {
					m.value = label
					m.expectedChanges++
				}
				return nil
			}),

		stateful.NoArgRule("ClickOutside", 2,
			func(s *selSUT) struct{} {
				s.p.Click(outsidePoint(s.p, s.size))
				s.p.Frame()
				return struct{}{}
			},
			func(*selModel, struct{}) error { return nil }),
	}
}

func selectProperty(t *homun.T) {
	var last selModel
	cfg := stateful.Config[*selSUT, selModel]{
		MaxSteps: 28,
		Init: func(t *homun.T) (*selSUT, selModel) {
			align := t.Draw("align", gen.Bool())
			grouped := t.Draw("grouped", gen.Bool())
			small := t.Draw("small", gen.Bool())
			setIdx := t.Draw("opt_set", gen.IntRange(0, 2))
			opts := slices.Clone(selOptionSets[setIdx])
			disSet := map[string]bool{"Cherry": true, "New Jersey": true}
			initVal := opts[t.Draw("init_idx", gen.IntRange(0, len(opts)-1))]
			if t.Draw("init_absent", gen.BoolP(0.2)) {
				initVal = ""
			}
			m := selModel{opts: opts, value: initVal, disSet: disSet}
			return newSelSUT(initVal, opts, align, grouped, small, disSet), m
		},
		CloseSUT:       func(s *selSUT) { s.close() },
		Actions:        selectActions(),
		CheckInvariant: func(s *selSUT, m selModel) error { return s.check(m) },
		AfterStep: func(t *homun.T, s *selSUT, m selModel) {
			last = m
			score := float64(m.expectedChanges * 2)
			if s.s.Popup().IsOpen() {
				score += 3
			}
			if m.sawResizeOpen {
				score += 4
			}
			if m.sawRebuildOpen {
				score += 4
			}
			if m.sawDisabled {
				score += 3
			}
			t.Target(score)
		},
	}
	stateful.Property(cfg)(t)
	t.Classify("sel_typeahead", last.sawTypeahead)
	t.Classify("sel_disabled", last.sawDisabled)
	t.Classify("sel_external_val", last.sawExternalVal)
	t.Classify("sel_resize_open", last.sawResizeOpen)
	t.Classify("sel_rebuild_open", last.sawRebuildOpen)
}

func TestSelectStatefulHomun(t *testing.T) {
	homun.Check(t, selectProperty,
		homun.WithPropID(propSelectStateful),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(55),
	)
}

func TestSelectStaleDisabledHighlightRegressionHomun(t *testing.T) {
	// External value writes left SelectWidget.highlight pointing at a disabled
	// option that was no longer selected (ui/select.go).
	homun.Replay(t, "v1:35ef529e:11:b1721c978e995ab0:0100000202000100010400", selectProperty,
		homun.WithPropID(propSelectStateful))
}

func FuzzSelectStatefulHomun(f *testing.F) {
	homun.Fuzz(f, selectProperty, homun.WithPropID(propSelectStateful))
}

// ---- 4. ListBox stateful property & fuzz ----

type lbItem struct {
	id    string
	label string
}

type lbSUT struct {
	p        *ggui.Probe
	lb       *ListBoxWidget[lbItem, string]
	items    *ggui.StateValue[[]lbItem]
	selected *ggui.StateValue[string]
	offset   *ggui.StateValue[float64]
	picked   []string
	size     ggui.Size
}

func makeLBItems(keys ...string) []lbItem {
	out := make([]lbItem, len(keys))
	for i, k := range keys {
		out[i] = lbItem{id: k, label: "Item " + k}
	}
	return out
}

func newLBSUT(initialItems []lbItem, initialSel string) *lbSUT {
	s := &lbSUT{
		items:    ggui.State(slices.Clone(initialItems)),
		selected: ggui.State(initialSel),
		offset:   ggui.State(0.0),
		size:     ggui.Sz(240, 180),
	}
	lb := ListBox(s.items,
		func(it lbItem) string { return it.id },
		func(it ggui.Readable[lbItem]) ggui.Widget {
			return widget.TextOf(ggui.Map(it, func(x lbItem) string { return x.label })).NoWrap()
		},
	).BindSelected(s.selected).
		RowName(func(it lbItem) string { return it.label }).
		Name("Files").
		Else(func() ggui.Widget { return widget.Text("No items") }).
		OnSelect(func(it lbItem) { s.picked = append(s.picked, it.id) })
	s.lb = lb
	root := ggui.Provide(ggui.ReducedMotionKey, true,
		widget.Column(
			Button("Before", nil),
			widget.Expanded(widget.Scroll(lb).BindOffset(s.offset)),
			Button("After", nil),
		).Gap(4),
	)
	s.p = ggui.NewProbe(root, s.size).Strict()
	s.p.Frame()
	return s
}

func (s *lbSUT) close() { s.p.Close() }

func (s *lbSUT) check(m lbModel) error {
	sem := s.p.Semantics()
	listNode, ok := sem.Find(ggui.RoleList, "Files")
	if !ok {
		return failID("ui_csc:lb_missing_list", fmt.Errorf("listbox RoleList node missing"))
	}
	_ = listNode
	// At most one option may report Selected.
	selCount := 0
	var selNames []string
	for _, n := range sem.Nodes(ggui.RoleOption) {
		if n.Selected {
			selCount++
			selNames = append(selNames, n.Name)
		}
	}
	if selCount > 1 {
		return failID("ui_csc:lb_multi_selected", fmt.Errorf("multiple selected rows: %v", selNames))
	}
	if got := reactive.Peek(s.selected); got != m.selected {
		return failID("ui_csc:lb_selected_mismatch", fmt.Errorf("selected=%q, model=%q", got, m.selected))
	}
	if !slices.Equal(s.picked, m.picked) {
		return failID("ui_csc:lb_onselect_mismatch", fmt.Errorf("picked=%v, want %v", s.picked, m.picked))
	}
	return nil
}

type lbModel struct {
	items    []lbItem
	selected string
	picked   []string

	sawEmpty      bool
	sawReorder    bool
	sawExternal   bool
	sawArrowMove  bool
	sawActivate   bool
	sawRemoveSel  bool
	sawResizeList bool
}

func listboxActions() []stateful.ActionSpec[*lbSUT, lbModel] {
	return []stateful.ActionSpec[*lbSUT, lbModel]{
		stateful.NoArgRule("FocusList", 3,
			func(s *lbSUT) struct{} {
				s.p.Tap("Before")
				s.p.Type(ggui.Mods{}, ggui.KeyTab)
				s.p.Frame()
				return struct{}{}
			},
			func(*lbModel, struct{}) error { return nil }),

		stateful.StaticRule("MoveKey", 5, gen.OneOf(ggui.KeyArrowDown, ggui.KeyArrowUp, ggui.KeyHome, ggui.KeyEnd),
			func(s *lbSUT, k ggui.KeyboardKey) string {
				s.p.Type(ggui.Mods{}, k)
				s.p.Frame()
				return reactive.Peek(s.selected)
			},
			func(m *lbModel, _ ggui.KeyboardKey, after string) error {
				if after != m.selected {
					m.selected = after
					m.sawArrowMove = true
				}
				return nil
			}),

		stateful.StaticRule("ActivateKey", 3, gen.OneOf(ggui.KeyEnter, ggui.KeySpace),
			func(s *lbSUT, k ggui.KeyboardKey) []string {
				before := len(s.picked)
				s.p.Type(ggui.Mods{}, k)
				s.p.Frame()
				return slices.Clone(s.picked[before:])
			},
			func(m *lbModel, _ ggui.KeyboardKey, newly []string) error {
				if len(newly) > 0 {
					m.picked = append(m.picked, newly...)
					m.selected = newly[len(newly)-1]
					m.sawActivate = true
				}
				return nil
			}),

		stateful.StaticRule("TapRow", 3, gen.IntRange(0, 11),
			func(s *lbSUT, idx int) string {
				items := reactive.Peek(s.items)
				if len(items) == 0 {
					return ""
				}
				target := items[idx%len(items)]
				if f, ok := s.p.Find(target.label); ok && !f.Rect.Empty() {
					s.p.Tap(target.label)
					s.p.Frame()
					return target.id
				}
				s.p.Frame()
				return ""
			},
			func(m *lbModel, _ int, tapped string) error {
				if tapped != "" {
					m.selected = tapped
					m.picked = append(m.picked, tapped)
					m.sawActivate = true
				}
				return nil
			}),

		stateful.StaticRule("ExternalSelect", 3, gen.ElementOf([]string{"k00", "k03", "k08", "k11", "missing"}),
			func(s *lbSUT, k string) struct{} {
				s.p.Set(s.selected, k)
				s.p.Frame()
				s.p.Frame()
				return struct{}{}
			},
			func(m *lbModel, k string, _ struct{}) error {
				m.selected = k
				m.sawExternal = true
				return nil
			}),

		stateful.NoArgRule("RemoveSelected", 2,
			func(s *lbSUT) []lbItem {
				cur := slices.Clone(reactive.Peek(s.items))
				sel := reactive.Peek(s.selected)
				cur = slices.DeleteFunc(cur, func(x lbItem) bool { return x.id == sel })
				s.p.Set(s.items, cur)
				s.p.Frame()
				return cur
			},
			func(m *lbModel, after []lbItem) error {
				if len(after) < len(m.items) {
					m.sawRemoveSel = true
				}
				m.items = slices.Clone(after)
				if len(after) == 0 {
					m.sawEmpty = true
				}
				return nil
			}),

		stateful.NoArgRule("ReverseOrder", 2,
			func(s *lbSUT) []lbItem {
				cur := slices.Clone(reactive.Peek(s.items))
				slices.Reverse(cur)
				s.p.Set(s.items, cur)
				s.p.Frame()
				return cur
			},
			func(m *lbModel, after []lbItem) error {
				m.items = slices.Clone(after)
				if len(after) > 1 {
					m.sawReorder = true
				}
				return nil
			}),

		stateful.NoArgRule("ReplaceEmptyOrFull", 2,
			func(s *lbSUT) []lbItem {
				var next []lbItem
				if len(reactive.Peek(s.items)) > 0 {
					next = nil
				} else {
					next = makeLBItems("k00", "k01", "k02", "k03", "k04", "k05", "k06", "k07", "k08", "k09", "k10", "k11")
				}
				s.p.Set(s.items, next)
				s.p.Frame()
				return next
			},
			func(m *lbModel, next []lbItem) error {
				m.items = slices.Clone(next)
				if len(next) == 0 {
					m.sawEmpty = true
				}
				return nil
			}),

		stateful.StaticRule("ResizeWindow", 2, gen.IntRange(0, len(cscViewportSizes)-1),
			func(s *lbSUT, idx int) struct{} {
				s.size = cscViewportSizes[idx]
				s.p.Resize(s.size)
				s.p.Frame()
				return struct{}{}
			},
			func(m *lbModel, _ int, _ struct{}) error {
				m.sawResizeList = true
				return nil
			}),
	}
}

func listboxProperty(t *homun.T) {
	var last lbModel
	cfg := stateful.Config[*lbSUT, lbModel]{
		MaxSteps: 26,
		Init: func(t *homun.T) (*lbSUT, lbModel) {
			n := t.Draw("n", gen.IntRange(0, 12))
			keys := make([]string, n)
			for i := range n {
				keys[i] = fmt.Sprintf("k%02d", i)
			}
			items := makeLBItems(keys...)
			sel := ""
			if n > 0 {
				sel = keys[t.Draw("init_sel", gen.IntRange(0, n-1))]
			}
			m := lbModel{items: slices.Clone(items), selected: sel}
			return newLBSUT(items, sel), m
		},
		CloseSUT:       func(s *lbSUT) { s.close() },
		Actions:        listboxActions(),
		CheckInvariant: func(s *lbSUT, m lbModel) error { return s.check(m) },
		AfterStep: func(t *homun.T, _ *lbSUT, m lbModel) {
			last = m
			t.Target(float64(len(m.picked)*3 + len(m.items)))
		},
	}
	stateful.Property(cfg)(t)
	t.Classify("lb_empty", last.sawEmpty)
	t.Classify("lb_reorder", last.sawReorder)
	t.Classify("lb_external", last.sawExternal)
	t.Classify("lb_arrow_move", last.sawArrowMove)
	t.Classify("lb_activate", last.sawActivate)
	t.Classify("lb_remove_sel", last.sawRemoveSel)
	t.Classify("lb_resize", last.sawResizeList)
}

func TestListboxStatefulHomun(t *testing.T) {
	homun.Check(t, listboxProperty,
		homun.WithPropID(propListboxState),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(30),
	)
}

func FuzzListboxStatefulHomun(f *testing.F) {
	homun.Fuzz(f, listboxProperty, homun.WithPropID(propListboxState))
}

// ---- 5. commandScore property & fuzz ----

func rawScoreWithoutCanMatch(text, query string) float64 {
	s, q := []rune(text), []rune(query)
	if len(q) == 0 {
		if len(s) == 0 {
			return scoreContinue
		}
		return penaltyIncomplete
	}
	if len(s) == 0 {
		return 0
	}
	lq := lowerRunes(q)
	m := scorer{s: s, q: q, ls: lowerRunes(s), lq: lq, last: hangul.Keys([]rune{}, lq[len(lq)-1])}
	m.memo = make([]float64, len(s)*len(q))
	for i := range m.memo {
		m.memo[i] = -1
	}
	return m.from(0, 0)
}

var scoreAlphabet = []rune("aAbBcCdDeEfFgG -/_#ㄱㄲㄴㄷㅅ세션설정닫기열기日本語中İK")

func commandScoreProperty(t *homun.T) {
	text := t.Draw("text", gen.StringOf(gen.ElementOf(scoreAlphabet), 0, 14))
	query := t.Draw("query", gen.StringOf(gen.ElementOf(scoreAlphabet), 0, 8))
	rawBytes := t.Draw("raw", gen.Bytes(0, 8))
	rawQuery := t.Draw("raw_q", gen.Bytes(0, 8))

	t.CoverBool("text_empty", 1, 50, text == "")
	t.CoverBool("query_empty", 1, 50, query == "")
	t.CoverBool("has_hangul", 10, 10, slices.ContainsFunc([]rune(text), hangul.IsHangul) || slices.ContainsFunc([]rune(query), hangul.IsHangul))

	// 1. Bounds and finiteness on arbitrary UTF-8 (including invalid bytes).
	for _, pair := range [][2]string{{text, query}, {string(rawBytes), string(rawQuery)}, {text, string(rawQuery)}} {
		sc := commandScore(pair[0], pair[1])
		if math.IsNaN(sc) || math.IsInf(sc, 0) || sc < 0 || sc > 1 {
			t.FailureID("ui_csc:score_bounds")
			t.Fatalf("commandScore(%q, %q) = %v out of [0, 1]", pair[0], pair[1], sc)
		}
	}

	// 2. Empty text and empty query contracts.
	if sc := commandScore("", query); sc != 0 {
		t.FailureID("ui_csc:score_empty_text")
		t.Fatalf("commandScore(\"\", %q) = %v, want 0", query, sc)
	}
	if text != "" {
		if sc := commandScore(text, ""); sc != penaltyIncomplete {
			t.FailureID("ui_csc:score_empty_query")
			t.Fatalf("commandScore(%q, \"\") = %v, want %v", text, sc, penaltyIncomplete)
		}
	}
	if ct := commandText("   ", []string{"alpha", "beta"}); ct != "" {
		t.FailureID("ui_csc:command_text_empty_label")
		t.Fatalf("commandText(\"   \", ...) = %q, want \"\"", ct)
	}

	// 3. Exact >= prefix >= subsequence >= 0 on valid non-empty ASCII/UTF-8 text.
	base := t.Draw("base", gen.StringAlphaNum(1, 8))
	extra := t.Draw("extra", gen.StringAlphaNum(1, 4))
	exact := commandScore(base, base)
	prefix := commandScore(base+extra, base)
	runes := []rune(base)
	withGap := string(runes[:1]) + "_" + string(runes[1:])
	if len(runes) == 1 {
		withGap = "_" + base
	}
	subseq := commandScore(withGap, base)
	if exact < prefix || prefix < subseq || subseq < 0 {
		t.FailureID("ui_csc:score_ordering")
		t.Fatalf("ordering violated for base=%q extra=%q withGap=%q: exact=%v prefix=%v subseq=%v",
			base, extra, withGap, exact, prefix, subseq)
	}
	// Exact lowercase match achieves 1.0 when valid non-empty.
	if got := commandScore(strings.ToLower(base), strings.ToLower(base)); got != 1.0 {
		t.FailureID("ui_csc:score_exact_one")
		t.Fatalf("commandScore(%q, %q) = %v, want 1.0", strings.ToLower(base), strings.ToLower(base), got)
	}

	// 4. Differential invariant: canMatch() must never false-negative!
	withPrecheck := commandScoreOf(text, query)
	withoutPrecheck := rawScoreWithoutCanMatch(text, query)
	if withPrecheck != withoutPrecheck {
		t.FailureID("ui_csc:canmatch_false_negative")
		t.Fatalf("canMatch mismatch for text=%q query=%q: with=%v without=%v", text, query, withPrecheck, withoutPrecheck)
	}
	if utf8.ValidString(text) && utf8.ValidString(query) {
		if exact, typed := commandScore("세션", "세션"), commandScore("세션", "셋"); typed >= exact || typed <= 0 {
			t.FailureID("ui_csc:score_hangul_order")
			t.Fatalf("Hangul partial %v vs exact %v", typed, exact)
		}
		if keys, ok := hangul.Qwerty(query); ok {
			w := commandScoreOf(text, keys)
			wo := rawScoreWithoutCanMatch(text, keys)
			if w != wo {
				t.FailureID("ui_csc:canmatch_qwerty_mismatch")
				t.Fatalf("canMatch qwerty mismatch for text=%q query=%q keys=%q: with=%v without=%v", text, query, keys, w, wo)
			}
		}
	}
}

func TestCommandScoreHomun(t *testing.T) {
	homun.Check(t, commandScoreProperty,
		homun.WithPropID(propCommandScore),
		homun.WithChecks(300),
	)
}

func FuzzCommandScoreHomun(f *testing.F) {
	homun.Fuzz(f, commandScoreProperty, homun.WithPropID(propCommandScore))
}

// ---- 6. Command widget stateful property & fuzz ----

type cmdSUT struct {
	p       *ggui.Probe
	cmd     *CommandWidget
	query   *ggui.StateValue[string]
	open    *ggui.StateValue[bool]
	imes    []*cscIME
	restore func()
	size    ggui.Size
	picked  []string
	dialog  bool
	loop    bool
}

func cmdEntries(picked *[]string, preset int) []CommandEntry {
	rec := func(name string) ggui.Action {
		return func(ggui.UI) { *picked = append(*picked, name) }
	}
	switch preset % 4 {
	case 0:
		return []CommandEntry{
			CommandItem("Alpha", rec("Alpha")).Group("First").Keywords("file", "문서"),
			CommandItem("DisabledFirst", rec("DisabledFirst")).Group("First").Disabled(true),
			CommandSeparator(),
			CommandItem("Beta", rec("Beta")).Group("Second").Keywords("edit"),
			CommandItem("Gamma", rec("Gamma")).Group("Second").Keywords("view"),
			CommandItem("세션 닫기", rec("세션 닫기")).Group("Korean"),
			CommandItem("Settings", rec("Settings")).Group("System"),
		}
	case 1:
		return []CommandEntry{
			CommandItem("OnlyEnabled", rec("OnlyEnabled")).Group("Solo"),
			CommandItem("DisabledOne", rec("DisabledOne")).Group("Solo").Disabled(true),
		}
	case 2:
		return []CommandEntry{
			CommandItem("AllDisabled1", rec("AllDisabled1")).Group("Empty").Disabled(true),
			CommandItem("AllDisabled2", rec("AllDisabled2")).Group("Empty").Disabled(true),
		}
	default:
		return nil
	}
}

func newCmdSUT(dialog, loop, stable, hints bool, preset int) *cmdSUT {
	s := &cmdSUT{
		query:  ggui.State(""),
		open:   ggui.State(true),
		size:   ggui.Sz(480, 380),
		dialog: dialog,
		loop:   loop,
	}
	s.restore = ggui.SetIME(func(h ggui.IMEHandler) ggui.IME {
		im := &cscIME{h: h}
		s.imes = append(s.imes, im)
		return im
	})
	cmd := Command(s.query, cmdEntries(&s.picked, preset)...).Height(180).Loop(loop)
	if stable {
		cmd = cmd.StableHeight()
	}
	if hints {
		cmd = cmd.Hints()
	}
	s.cmd = cmd
	var root ggui.Widget = cmd
	if dialog {
		root = ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Present(s.open, CommandDialog(cmd))
			return widget.EmptyBox().Size(20, 20)
		})
	}
	s.p = ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, root), s.size).Strict()
	s.p.Frame()
	if len(s.imes) == 0 {
		panic("Command did not register an IME")
	}
	return s
}

func (s *cmdSUT) close() {
	s.p.Close()
	s.restore()
}

func (s *cmdSUT) ime() *cscIME { return s.imes[0] }

func (s *cmdSUT) check(m cmdModel) error {
	for _, p := range s.picked {
		if strings.HasPrefix(p, "Disabled") || strings.HasPrefix(p, "AllDisabled") {
			return failID("ui_csc:cmd_disabled_ran", fmt.Errorf("disabled command %q ran", p))
		}
	}
	if !s.dialog || reactive.Peek(s.open) {
		q := strings.TrimSpace(reactive.Peek(s.query))
		sem := s.p.Semantics()
		// Separators must be hidden when query is non-empty.
		seps := 0
		for range sem.Nodes(ggui.RoleSeparator) {
			seps++
		}
		if q != "" && seps > 0 {
			return failID("ui_csc:cmd_separator_with_query", fmt.Errorf("found %d separators with query %q", seps, q))
		}
		// Groups with no matching entries must not show a heading.
		if q != "" {
			matchedGroups := map[string]bool{}
			for _, idx := range s.cmd.matched {
				if !s.cmd.entries[idx].line && s.cmd.entries[idx].group != "" {
					matchedGroups[s.cmd.entries[idx].group] = true
				}
			}
			for _, g := range []string{"First", "Second", "Korean", "System", "Solo", "Empty"} {
				if !matchedGroups[g] {
					if _, ok := s.p.FindText(g); ok {
						return failID("ui_csc:cmd_empty_group_heading", fmt.Errorf("group heading %q visible with query %q and no matches", g, q))
					}
				}
			}
		}
	}
	_ = m
	return nil
}

type cmdModel struct {
	loop       bool
	dialog     bool
	sawWrap    bool
	sawEmpty   bool
	sawIME     bool
	sawPick    bool
	sawEntries bool
}

func commandActions() []stateful.ActionSpec[*cmdSUT, cmdModel] {
	return []stateful.ActionSpec[*cmdSUT, cmdModel]{
		stateful.NoArgRule("EnsureOpenAndFocus", 3,
			func(s *cmdSUT) struct{} {
				if s.dialog && !reactive.Peek(s.open) {
					s.p.Set(s.open, true)
					s.p.Frame()
				}
				if _, ok := s.p.Find("Search commands"); ok {
					s.p.Tap("Search commands")
				}
				s.p.Frame()
				return struct{}{}
			},
			func(*cmdModel, struct{}) error { return nil }),

		stateful.StaticRule("SetQuery", 4, gen.ElementOf([]string{"", "a", "ALPHA", "alpha", "Beta", "세", "셋", "ㄴㄷㅅ", "zz", "  file  "}),
			func(s *cmdSUT, q string) bool {
				s.p.Set(s.query, q)
				s.p.Frame()
				return len(s.cmd.matched) == 0
			},
			func(m *cmdModel, _ string, empty bool) error {
				if empty {
					m.sawEmpty = true
				}
				return nil
			}),

		stateful.StaticRule("IMEPreedit", 4, gen.ElementOf(cscPreedits),
			func(s *cmdSUT, text string) bool {
				if s.dialog && !reactive.Peek(s.open) {
					s.ime().drop()
					return false
				}
				if focusedLabel(s.p) != "Search commands" {
					if _, ok := s.p.Find("Search commands"); ok {
						s.p.Tap("Search commands")
					}
				}
				s.ime().preedit = &cscIMEPreedit{text: text, caret: len(text)}
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return s.ime().shown != ""
			},
			func(m *cmdModel, _ string, ran bool) error {
				if ran {
					m.sawIME = true
				}
				return nil
			}),

		stateful.StaticRule("IMECommit", 3, gen.ElementOf(cscCommits),
			func(s *cmdSUT, text string) struct{} {
				if s.dialog && !reactive.Peek(s.open) {
					s.ime().drop()
					return struct{}{}
				}
				s.ime().commit = text
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return struct{}{}
			},
			func(m *cmdModel, _ string, _ struct{}) error {
				m.sawIME = true
				return nil
			}),

		stateful.NoArgRule("IMECancel", 2,
			func(s *cmdSUT) struct{} {
				if s.dialog && !reactive.Peek(s.open) {
					s.ime().drop()
					return struct{}{}
				}
				s.ime().cancelled = true
				s.p.Move(outsidePoint(s.p, s.size))
				s.ime().drop()
				return struct{}{}
			},
			func(*cmdModel, struct{}) error { return nil }),

		stateful.StaticRule("NavKey", 7, gen.OneOf(ggui.KeyArrowDown, ggui.KeyArrowUp, ggui.KeyHome, ggui.KeyEnd),
			func(s *cmdSUT, k ggui.KeyboardKey) struct {
				before, after int
				open          bool
			} {
				if s.dialog && !reactive.Peek(s.open) {
					return struct {
						before, after int
						open          bool
					}{}
				}
				if focusedLabel(s.p) != "Search commands" {
					if _, ok := s.p.Find("Search commands"); ok {
						s.p.Tap("Search commands")
					}
				}
				before := slices.Index(s.cmd.matched, s.cmd.highlight)
				s.p.Type(ggui.Mods{}, k)
				s.p.Frame()
				after := slices.Index(s.cmd.matched, s.cmd.highlight)
				return struct {
					before, after int
					open          bool
				}{before: before, after: after, open: true}
			},
			func(m *cmdModel, k ggui.KeyboardKey, res struct {
				before, after int
				open          bool
			}) error {
				if !res.open {
					return nil
				}
				if !m.loop && res.before >= 0 && res.after >= 0 {
					if k == ggui.KeyArrowDown && res.after < res.before {
						return failID("ui_csc:cmd_wrapped_without_loop", fmt.Errorf("Down wrapped %d -> %d with loop=false", res.before, res.after))
					}
					if k == ggui.KeyArrowUp && res.after > res.before {
						return failID("ui_csc:cmd_wrapped_without_loop", fmt.Errorf("Up wrapped %d -> %d with loop=false", res.before, res.after))
					}
				}
				if m.loop && res.before >= 0 && res.after >= 0 {
					if (k == ggui.KeyArrowDown && res.after < res.before) || (k == ggui.KeyArrowUp && res.after > res.before) {
						m.sawWrap = true
					}
				}
				return nil
			}),

		stateful.NoArgRule("PressEnter", 4,
			func(s *cmdSUT) int {
				before := len(s.picked)
				if (!s.dialog || reactive.Peek(s.open)) && focusedLabel(s.p) == "Search commands" {
					s.p.Type(ggui.Mods{}, ggui.KeyEnter)
				}
				s.p.Frame()
				return len(s.picked) - before
			},
			func(m *cmdModel, delta int) error {
				if delta > 0 {
					m.sawPick = true
				}
				return nil
			}),

		stateful.StaticRule("ReplaceEntries", 3, gen.IntRange(0, 3),
			func(s *cmdSUT, preset int) struct{} {
				s.cmd.Entries(cmdEntries(&s.picked, preset)...)
				s.p.Frame()
				return struct{}{}
			},
			func(m *cmdModel, _ int, _ struct{}) error {
				m.sawEntries = true
				return nil
			}),

		stateful.StaticRule("ResizeWindow", 2, gen.IntRange(0, len(cscViewportSizes)-1),
			func(s *cmdSUT, idx int) struct{} {
				s.size = cscViewportSizes[idx]
				s.p.Resize(s.size)
				s.p.Frame()
				return struct{}{}
			},
			func(*cmdModel, int, struct{}) error { return nil }),
	}
}

func commandProperty(t *homun.T) {
	var last cmdModel
	cfg := stateful.Config[*cmdSUT, cmdModel]{
		MaxSteps: 26,
		Init: func(t *homun.T) (*cmdSUT, cmdModel) {
			dialog := t.Draw("dialog", gen.Bool())
			loop := t.Draw("loop", gen.Bool())
			stable := t.Draw("stable", gen.Bool())
			hints := t.Draw("hints", gen.Bool())
			preset := t.Draw("preset", gen.IntRange(0, 3))
			return newCmdSUT(dialog, loop, stable, hints, preset), cmdModel{loop: loop, dialog: dialog}
		},
		CloseSUT:       func(s *cmdSUT) { s.close() },
		Actions:        commandActions(),
		CheckInvariant: func(s *cmdSUT, m cmdModel) error { return s.check(m) },
		AfterStep: func(t *homun.T, _ *cmdSUT, m cmdModel) {
			last = m
			score := 0.0
			if m.sawWrap {
				score += 5
			}
			if m.sawEmpty {
				score += 3
			}
			if m.sawPick {
				score += 2
			}
			t.Target(score)
		},
	}
	stateful.Property(cfg)(t)
	t.Classify("cmd_wrap", last.sawWrap)
	t.Classify("cmd_empty", last.sawEmpty)
	t.Classify("cmd_ime", last.sawIME)
	t.Classify("cmd_pick", last.sawPick)
	t.Classify("cmd_entries", last.sawEntries)
}

func TestCommandStatefulHomun(t *testing.T) {
	homun.Check(t, commandProperty,
		homun.WithPropID(propCommandState),
		homun.WithWorkers(1),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(45),
	)
}

func TestCommandRevealDeferredRegressionHomun(t *testing.T) {
	// Calling c.scroll.Reveal(at) during commandResults.Paint mutated scroll
	// offset mid-paint and broke Probe.Strict layout checks (ui/command.go).
	homun.Replay(t, "v1:7551cb43:8:ade228764cf28058:0000000000010503", commandProperty,
		homun.WithPropID(propCommandState))
}

func TestComboboxSelectCommandContractsHomun(t *testing.T) {
	// Deterministic coverage for every contract under Probe.Strict + scripted IME.
	t.Run("combobox_ime_async_clear_dismiss", func(t *testing.T) {
		s := newCbxSUT("Apple", cscOptionPresets[1], true, true)
		defer s.close()
		s.p.Tap("Fruit")
		// IME preedit -> cancel keeps value untouched.
		s.ime().preedit = &cscIMEPreedit{text: "셋", caret: len("셋")}
		s.p.Move(outsidePoint(s.p, s.size))
		s.ime().drop()
		if s.ime().shown != "셋" {
			t.Fatalf("expected active IME preedit, got %q", s.ime().shown)
		}
		s.ime().cancelled = true
		s.p.Move(outsidePoint(s.p, s.size))
		s.ime().drop()
		if reactive.Peek(s.value) != "Apple" {
			t.Fatalf("IME cancel altered value: %q", reactive.Peek(s.value))
		}
		// Async option update while open preserves open state & Expanded semantics.
		s.p.Set(s.options, []string{"Apple", "세션 닫기", "Banana"})
		s.p.Frame()
		if !s.c.Popup().IsOpen() {
			t.Fatal("async option update closed open popup")
		}
		if n, ok := s.p.Semantics().Find(ggui.RoleCombobox, "Fruit"); !ok || n.Expanded != ggui.Expandable(true) {
			t.Fatalf("Expanded out of sync: ok=%v expanded=%v", ok, n.Expanded)
		}
		// IME commit filters options after clearing the existing label.
		s.p.Type(ggui.Mods{Meta: true}, ggui.KeyA)
		s.p.Type(ggui.Mods{Ctrl: true}, ggui.KeyA)
		s.p.Type(ggui.Mods{}, ggui.KeyBackspace)
		s.ime().commit = "세"
		s.p.Move(outsidePoint(s.p, s.size))
		s.ime().drop()
		s.p.Frame()
		if _, ok := s.p.Find("세션 닫기"); !ok {
			t.Fatal("IME commit did not keep matching Hangul option")
		}
		// Escape closes list, Tab dismisses/restores, ClearTo writes sentinel.
		s.p.Type(ggui.Mods{}, ggui.KeyEscape)
		s.p.Frame()
		if s.c.Popup().IsOpen() {
			t.Fatal("Escape did not close popup")
		}
		s.p.Tap("Clear")
		s.p.Frame()
		if reactive.Peek(s.value) != "__NONE__" {
			t.Fatalf("ClearTo sentinel failed: got %q", reactive.Peek(s.value))
		}
		s.p.Set(s.value, "Apple")
		s.p.Tap("Fruit")
		s.p.Click(outsidePoint(s.p, s.size))
		s.p.Frame()
		if s.c.Popup().IsOpen() {
			t.Fatal("outside click did not close popup")
		}
	})

	t.Run("chips_add_remove_ime_focus", func(t *testing.T) {
		s := newChipsSUT([]string{"Apple"}, cscOptionPresets[0])
		defer s.close()
		if f, ok := s.p.Find("Tags"); ok {
			s.p.Click(ggui.Pt(f.Rect.Origin.X+f.Rect.Size.W-6, f.Rect.Origin.Y+f.Rect.Size.H-6))
		}
		s.p.Frame()
		s.p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyEnter)
		s.p.Frame()
		if !slices.Equal(reactive.Peek(s.values), []string{"Apple", "Banana"}) {
			t.Fatalf("Enter did not add chip: %v", reactive.Peek(s.values))
		}
		s.p.Type(ggui.Mods{}, ggui.KeyEscape)
		s.p.Frame()
		s.p.Tap("Remove Apple")
		s.p.Frame()
		if !slices.Equal(reactive.Peek(s.values), []string{"Banana"}) {
			t.Fatalf("Remove Apple left %v", reactive.Peek(s.values))
		}
		if f, ok := s.p.Find("Tags"); ok {
			s.p.Click(ggui.Pt(f.Rect.Origin.X+f.Rect.Size.W-6, f.Rect.Origin.Y+f.Rect.Size.H-6))
		}
		s.p.Frame()
		s.p.Type(ggui.Mods{}, ggui.KeyBackspace)
		s.p.Frame()
		if len(reactive.Peek(s.values)) != 0 {
			t.Fatalf("Backspace did not remove last chip: %v", reactive.Peek(s.values))
		}
	})

	t.Run("select_typeahead_disabled_resize_and_listbox_reveal", func(t *testing.T) {
		s := newSelSUT("Apple", selOptionSets[0], true, true, false, map[string]bool{"Cherry": true})
		defer s.close()
		s.p.Type(ggui.Mods{}, ggui.KeyTab)
		s.p.Text("c")
		if reactive.Peek(s.value) != "Cranberry" {
			t.Fatalf("typeahead did not skip disabled Cherry: got %q", reactive.Peek(s.value))
		}
		s.p.Advance(time.Second)
		s.p.Type(ggui.Mods{}, ggui.KeySpace)
		s.p.Resize(ggui.Sz(220, 110))
		s.p.Frame()
		if !s.s.Popup().IsOpen() {
			t.Fatal("resize closed open Select popup")
		}
		s.p.Set(s.value, "Absent")
		s.p.Frame()
		if s.s.highlight >= 0 && s.s.highlight < len(s.s.items) && !s.s.enabled(s.s.highlight) && s.s.highlight != s.s.selectedIndex {
			t.Fatalf("stale disabled highlight after external write: %d", s.s.highlight)
		}

		lb := newLBSUT(makeLBItems("k00", "k01", "k02", "k03", "k04", "k05", "k06", "k07", "k08", "k09"), "k00")
		defer lb.close()
		lb.p.Tap("Before")
		lb.p.Set(lb.selected, "k09")
		lb.p.Frame()
		lb.p.Frame()
		if reactive.Peek(lb.offset) <= 0 {
			t.Fatal("external selection did not scroll listbox")
		}
		if len(lb.picked) != 0 {
			t.Fatalf("external selection fired OnSelect: %v", lb.picked)
		}
	})

	t.Run("command_groups_wrap_and_reveal", func(t *testing.T) {
		s := newCmdSUT(false, true, false, true, 0)
		defer s.close()
		s.p.Tap("Search commands")
		s.p.Type(ggui.Mods{}, ggui.KeyArrowUp, ggui.KeyEnter)
		if len(s.picked) != 1 || s.picked[0] != "Settings" {
			t.Fatalf("Loop(true) Up wraparound picked %v, want [Settings]", s.picked)
		}
		s.p.Set(s.query, "Beta")
		s.p.Frame()
		if _, ok := s.p.FindText("First"); ok {
			t.Fatal("empty group heading First remained visible")
		}
		for range s.p.Semantics().Nodes(ggui.RoleSeparator) {
			t.Fatal("separator remained visible with non-empty query")
		}
	})
}

func FuzzCommandStatefulHomun(f *testing.F) {
	homun.Fuzz(f, commandProperty, homun.WithPropID(propCommandState))
}
