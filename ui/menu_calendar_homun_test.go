package ui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

const (
	mcMenuPropID      = "ui_mc_menu_stateful"
	mcBarCtxPropID    = "ui_mc_menubar_contextmenu_stateful"
	mcCalPickerPropID = "ui_mc_calendar_datepicker_stateful"
	mcTypeaheadReset  = 500 * time.Millisecond
	mcSubDelay        = 100 * time.Millisecond
)

// mcProbeOptions returns a reduced-motion wrapper so popups settle cleanly
// inside stateful step assertions while still exercising hover/settle delays.
func mcWrap(w ggui.Widget) ggui.Widget {
	return ggui.Provide(ggui.ReducedMotionKey, true, w)
}

func mcAssertFocused(p *ggui.Probe, role ggui.Role, name string) error {
	f, ok := p.Semantics().Focused()
	if !ok {
		return homun.WithFailureID("ui_mc:focus_lost", fmt.Errorf("focus lost (probe.Focused=%v); want %v %q", p.Focused(), role, name))
	}
	if f.Role != role || f.Name != name {
		return homun.WithFailureID("ui_mc:focus_wrong", fmt.Errorf("focus on %v %q; want %v %q", f.Role, f.Name, role, name))
	}
	return nil
}

// ============================================================================
// Suite 1: Stateful Menu with nested submenus, checkbox, radio, typeahead,
// dynamic disabling/shrinking while open, empty menu, Escape & outside click
// ============================================================================

type mcMenuRow struct {
	label string
	kind  int // 0=action, 1=check, 2=radio, 3=sub1, 4=sub2
}

const (
	mcRowAction = iota
	mcRowCheck
	mcRowRadio
	mcRowSub1
	mcRowSub2
)

var (
	mcSub1Rows = []mcMenuRow{
		{label: "Email", kind: mcRowAction},
		{label: "Export", kind: mcRowSub2},
		{label: "Link", kind: mcRowAction},
	}
	mcSub2Rows = []mcMenuRow{
		{label: "PDF", kind: mcRowAction},
		{label: "PNG", kind: mcRowAction},
	}
	mcTypeChars = []string{"a", "s", "p", "e", "l", " ", "z", "g"}
	mcTimeSteps = []time.Duration{50 * time.Millisecond, 120 * time.Millisecond, 600 * time.Millisecond}
	mcNavKeys   = []ggui.KeyboardKey{ggui.KeyArrowDown, ggui.KeyArrowUp, ggui.KeyHome, ggui.KeyEnd}
)

type mcMenuModel struct {
	open         bool
	depth        int // 0=root, 1=Share, 2=Export
	cur          [3]int
	pointed      [3]bool
	hoverRow     [3]int
	hoverAt      [3]time.Duration
	now          time.Duration
	searchBuf    [3]string
	searchAt     [3]time.Duration
	searchPrev   [3]int
	searchMatch  [3]int
	grid         bool
	gridChanges  int
	zoom         string
	zoomChanges  int
	lastAction   string
	actionCount  int
	outsideCount int
	menuDisabled bool
	betaDisabled bool
	sub1Disabled bool
	sub2Disabled bool
	extraVisible bool
	emptyMode    bool
	focusOn      string // "menu", "before", "outside", "none"

	// coverage flags
	reachedDepth2     bool
	escapedSubmenu    bool
	escapedRoot       bool
	escapedEmpty      bool
	outsideDismissed  bool
	disabledSubOpen   bool
	disabledMenuOpen  bool
	shrunkWhileOpen   bool
	toggledCheckOpen  bool
	changedRadioOpen  bool
	typeaheadHit      bool
	typeaheadSpace    bool
	typeaheadRepeated bool
	hoverOpenedSub    bool
	hoverClosedSub    bool
	pointerCleared    bool
	checkedBeta       bool
}

func newMCMenuModel() mcMenuModel {
	return mcMenuModel{
		cur:          [3]int{-1, -1, -1},
		hoverRow:     [3]int{-1, -1, -1},
		zoom:         "100%",
		extraVisible: true,
		focusOn:      "none",
	}
}

func (m mcMenuModel) rowsAt(depth int) []mcMenuRow {
	switch depth {
	case 0:
		if m.emptyMode {
			return nil
		}
		rows := []mcMenuRow{
			{label: "Alpha", kind: mcRowAction},
			{label: "Apricot", kind: mcRowAction},
			{label: "Beta", kind: mcRowAction},
			{label: "Grid", kind: mcRowCheck},
			{label: "50%", kind: mcRowRadio},
			{label: "100%", kind: mcRowRadio},
			{label: "200%", kind: mcRowRadio},
			{label: "Auto", kind: mcRowRadio},
			{label: "Share", kind: mcRowSub1},
		}
		if m.extraVisible {
			rows = append(rows,
				mcMenuRow{label: "Save", kind: mcRowAction},
				mcMenuRow{label: "Save As", kind: mcRowAction},
			)
		}
		return rows
	case 1:
		return mcSub1Rows
	default:
		return mcSub2Rows
	}
}

func (m mcMenuModel) rowEnabled(depth, i int) bool {
	rows := m.rowsAt(depth)
	if i < 0 || i >= len(rows) {
		return false
	}
	switch rows[i].label {
	case "Beta":
		return !m.betaDisabled
	case "Share":
		return !m.sub1Disabled
	case "Export":
		return !m.sub2Disabled
	}
	return true
}

func (m mcMenuModel) firstEnabled(depth int) int {
	rows := m.rowsAt(depth)
	for i := range rows {
		if m.rowEnabled(depth, i) {
			return i
		}
	}
	return -1
}

func (m mcMenuModel) rowIndex(depth int, label string) int {
	for i, r := range m.rowsAt(depth) {
		if r.label == label {
			return i
		}
	}
	return -1
}

func (m *mcMenuModel) clearSearch(depth int) {
	m.searchBuf[depth] = ""
}

func (m *mcMenuModel) closeSubFrom(depth int) {
	for d := depth; d < 3; d++ {
		if d > depth {
			m.cur[d] = -1
			m.pointed[d] = false
			m.hoverRow[d] = -1
			m.clearSearch(d)
		}
	}
	if m.depth > depth {
		m.depth = depth
	}
}

func (m *mcMenuModel) closeAll() {
	m.open = false
	m.depth = 0
	m.hoverRow = [3]int{-1, -1, -1}
	m.pointed = [3]bool{}
}

func (m *mcMenuModel) openRoot(first bool) {
	m.open = true
	m.depth = 0
	m.cur = [3]int{-1, -1, -1}
	m.hoverRow = [3]int{-1, -1, -1}
	m.pointed = [3]bool{}
	m.searchBuf = [3]string{}
	if first {
		m.cur[0] = m.firstEnabled(0)
	}
}

func (m *mcMenuModel) openSub(targetDepth int, first bool) {
	m.depth = targetDepth
	m.cur[targetDepth] = -1
	m.hoverRow[targetDepth] = -1
	m.pointed[targetDepth] = false
	m.clearSearch(targetDepth)
	m.hoverRow[targetDepth-1] = -1
	if first {
		m.cur[targetDepth] = m.firstEnabled(targetDepth)
	}
	if targetDepth == 2 {
		m.reachedDepth2 = true
	}
}

func (m *mcMenuModel) searchActive(depth int) bool {
	return m.searchBuf[depth] != "" && m.now-m.searchAt[depth] <= mcTypeaheadReset
}

func (m *mcMenuModel) activateRow(depth, idx int) {
	rows := m.rowsAt(depth)
	if idx < 0 || idx >= len(rows) || !m.rowEnabled(depth, idx) {
		return
	}
	r := rows[idx]
	switch r.kind {
	case mcRowAction:
		m.lastAction = r.label
		m.actionCount++
		m.closeAll()
	case mcRowCheck:
		m.grid = !m.grid
		m.gridChanges++
		m.toggledCheckOpen = true
	case mcRowRadio:
		val := r.label
		if val == "Auto" {
			val = "auto"
		}
		if m.zoom != val {
			m.zoom = val
			m.zoomChanges++
		}
		m.changedRadioOpen = true
	case mcRowSub1:
		if m.depth < 1 {
			m.openSub(1, true)
		}
	case mcRowSub2:
		if m.depth < 2 {
			m.openSub(2, true)
		}
	}
}

type mcMenuSUT struct {
	p            *ggui.Probe
	menu         *ui.MenuWidget
	grid         *ggui.StateValue[bool]
	zoom         *ggui.StateValue[string]
	menuDisabled *ggui.StateValue[bool]
	betaDisabled *ggui.StateValue[bool]
	sub1Disabled *ggui.StateValue[bool]
	sub2Disabled *ggui.StateValue[bool]
	extraVisible *ggui.StateValue[bool]
	emptyMode    *ggui.StateValue[bool]
	tick         *ggui.StateValue[int]

	gridChanges  int
	zoomChanges  int
	lastAction   string
	actionCount  int
	outsideCount int
	beforeCount  int
}

func newMCMenuSUT() *mcMenuSUT {
	s := &mcMenuSUT{
		grid:         ggui.State(false),
		zoom:         ggui.State("100%"),
		menuDisabled: ggui.State(false),
		betaDisabled: ggui.State(false),
		sub1Disabled: ggui.State(false),
		sub2Disabled: ggui.State(false),
		extraVisible: ggui.State(true),
		emptyMode:    ggui.State(false),
		tick:         ggui.State(0),
	}
	act := func(label string) ggui.Action {
		return func(ggui.UI) {
			s.lastAction = label
			s.actionCount++
		}
	}
	buildMenu := func() *ui.MenuWidget {
		if reactive.Get(s.emptyMode) {
			return ui.Menu("File").BindDisabled(s.menuDisabled)
		}
		entries := []ui.MenuEntry{
			ui.MenuLabel("File"),
			ui.MenuItem("Alpha", act("Alpha")),
			ui.MenuItem("Apricot", act("Apricot")),
			ui.MenuItem("Beta", act("Beta")).BindDisabled(s.betaDisabled),
			ui.MenuCheck("Grid", s.grid).OnChange(func(bool) { s.gridChanges++ }),
			ui.MenuSeparator(),
			ui.MenuRadioGroup(s.zoom, "50%", "100%", "200%").OnChange(func(string) { s.zoomChanges++ }),
			ui.MenuRadio("Auto", s.zoom, "auto").OnChange(func(string) { s.zoomChanges++ }),
			ui.Submenu("Share",
				ui.MenuItem("Email", act("Email")),
				ui.Submenu("Export",
					ui.MenuItem("PDF", act("PDF")),
					ui.MenuItem("PNG", act("PNG")),
				).BindDisabled(s.sub2Disabled),
				ui.MenuItem("Link", act("Link")),
			).BindDisabled(s.sub1Disabled),
		}
		if reactive.Get(s.extraVisible) {
			entries = append(entries,
				ui.MenuItem("Save", act("Save")),
				ui.MenuItem("Save As", act("Save As")),
			)
		}
		return ui.Menu("File", entries...).BindDisabled(s.menuDisabled)
	}
	return newMCMenuSUTWithStrict(s, buildMenu, true)
}

func newMCMenuSUTWithStrict(s *mcMenuSUT, buildMenu func() *ui.MenuWidget, strict bool) *mcMenuSUT {
	s.p = ggui.ProbeBuilder(func() ggui.Widget {
		return mcWrap(ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(s.tick)
			s.menu = buildMenu()
			s.menu.Trigger().Key("mc-menu-trigger")
			s.menu.Popup().Key("mc-menu-popup")
			before := ui.Button("Before", func(ggui.UI) { s.beforeCount++ })
			outside := ui.Button("Outside", func(ggui.UI) { s.outsideCount++ })
			return widget.Column(
				widget.Row(before, s.menu).Gap(8),
				widget.EmptyBox().Height(220),
				outside,
			).Gap(8)
		}))
	}, ggui.Sz(640, 480))
	if strict {
		s.p.Strict()
	}
	s.p.Frame()
	return s
}

func checkMCMenuInvariant(s *mcMenuSUT, m mcMenuModel) error {
	if got := s.menu.Popup().IsOpen(); got != m.open {
		return homun.WithFailureID("ui_mc:menu_open_mismatch", fmt.Errorf("menu open=%v want %v (depth=%d empty=%v disabled=%v)", got, m.open, m.depth, m.emptyMode, m.menuDisabled))
	}
	if s.actionCount != m.actionCount || s.lastAction != m.lastAction {
		return homun.WithFailureID("ui_mc:menu_action_mismatch", fmt.Errorf("actions=(%d,%q) want (%d,%q)", s.actionCount, s.lastAction, m.actionCount, m.lastAction))
	}
	if s.gridChanges != m.gridChanges || reactive.Peek(s.grid) != m.grid {
		return homun.WithFailureID("ui_mc:menu_check_mismatch", fmt.Errorf("grid=(%v,%d) want (%v,%d)", reactive.Peek(s.grid), s.gridChanges, m.grid, m.gridChanges))
	}
	if s.zoomChanges != m.zoomChanges || reactive.Peek(s.zoom) != m.zoom {
		return homun.WithFailureID("ui_mc:menu_radio_mismatch", fmt.Errorf("zoom=(%q,%d) want (%q,%d)", reactive.Peek(s.zoom), s.zoomChanges, m.zoom, m.zoomChanges))
	}
	if s.outsideCount != m.outsideCount {
		return homun.WithFailureID("ui_mc:menu_outside_mismatch", fmt.Errorf("outsideCount=%d want %d", s.outsideCount, m.outsideCount))
	}
	sem := s.p.Semantics()
	// Check visibility of root, sub1, sub2 rows.
	checkVis := func(label string, want bool) error {
		_, ok := sem.Find(ggui.RoleMenuItem, label)
		if ok != want {
			return homun.WithFailureID("ui_mc:menu_item_vis", fmt.Errorf("item %q visible=%v want %v (open=%v depth=%d empty=%v)", label, ok, want, m.open, m.depth, m.emptyMode))
		}
		return nil
	}
	if err := checkVis("Alpha", m.open && !m.emptyMode); err != nil {
		return err
	}
	if err := checkVis("Save", m.open && !m.emptyMode && m.extraVisible); err != nil {
		return err
	}
	if err := checkVis("Email", m.open && !m.emptyMode && m.depth >= 1); err != nil {
		return err
	}
	if err := checkVis("PDF", m.open && !m.emptyMode && m.depth >= 2); err != nil {
		return err
	}
	if m.open && !m.emptyMode {
		if n, ok := sem.Find(ggui.RoleMenuItem, "Grid"); !ok || n.Checked != ggui.Tri(m.grid) {
			return homun.WithFailureID("ui_mc:menu_check_sem", fmt.Errorf("Grid sem checked=%v want %v", n.Checked, m.grid))
		}
		if n, ok := sem.Find(ggui.RoleMenuItem, "100%"); !ok || n.Checked != ggui.Tri(m.zoom == "100%") {
			return homun.WithFailureID("ui_mc:menu_radio_sem", fmt.Errorf("100%% sem checked=%v want %v", n.Checked, m.zoom == "100%"))
		}
		if n, ok := sem.Find(ggui.RoleMenuItem, "Beta"); !ok || n.Disabled != m.betaDisabled {
			return homun.WithFailureID("ui_mc:menu_disabled_sem", fmt.Errorf("Beta sem disabled=%v want %v", n.Disabled, m.betaDisabled))
		}
		if n, ok := sem.Find(ggui.RoleMenuItem, "Share"); !ok || n.Disabled != m.sub1Disabled || n.Expanded != ggui.Expandable(m.depth >= 1) {
			return homun.WithFailureID("ui_mc:menu_sub1_sem", fmt.Errorf("Share sem disabled=%v expanded=%v want disabled=%v expanded=%v", n.Disabled, n.Expanded, m.sub1Disabled, m.depth >= 1))
		}
		if m.depth >= 1 {
			if n, ok := sem.Find(ggui.RoleMenuItem, "Export"); !ok || n.Disabled != m.sub2Disabled || n.Expanded != ggui.Expandable(m.depth >= 2) {
				return homun.WithFailureID("ui_mc:menu_sub2_sem", fmt.Errorf("Export sem disabled=%v expanded=%v want disabled=%v expanded=%v", n.Disabled, n.Expanded, m.sub2Disabled, m.depth >= 2))
			}
		}
	}
	return nil
}

func mcMenuActions(allowRebuild bool) []stateful.ActionSpec[*mcMenuSUT, mcMenuModel] {
	actions := []stateful.ActionSpec[*mcMenuSUT, mcMenuModel]{
		stateful.NoArgRule("OpenPointer", 4,
			func(s *mcMenuSUT) struct{} {
				s.p.Tap("File")
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, _ struct{}) error {
				if m.menuDisabled {
					return nil
				}
				if m.open {
					m.closeAll()
				} else {
					m.openRoot(false)
				}
				return nil
			},
			stateful.WithNoArgPre(func(m mcMenuModel) bool { return !m.menuDisabled }),
		),

		stateful.NoArgRule("FocusMenuAndOpenKey", 4,
			func(s *mcMenuSUT) struct{} {
				// Tab from unfocused/Before onto the Menu trigger, then Enter.
				for range 4 {
					if f, ok := s.p.Semantics().Focused(); ok && f.Role == ggui.RoleMenu && f.Name == "File" {
						break
					}
					s.p.Type(ggui.Mods{}, ggui.KeyTab)
					s.p.Frame()
				}
				s.p.Type(ggui.Mods{}, ggui.KeyEnter)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, _ struct{}) error {
				if !m.menuDisabled && !m.open {
					m.openRoot(true)
					m.focusOn = "menu"
				}
				return nil
			},
			stateful.WithNoArgPre(func(m mcMenuModel) bool { return !m.menuDisabled && !m.open }),
		),

		stateful.NoArgRule("OpenAction", 3,
			func(s *mcMenuSUT) struct{} {
				n, ok := s.p.Semantics().Find(ggui.RoleMenu, "File")
				if ok {
					s.p.PerformAction(n.ID, ggui.SemanticsAction{Kind: ggui.ActionExpand})
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, _ struct{}) error {
				if !m.menuDisabled {
					m.openRoot(true)
					m.focusOn = "menu"
				}
				return nil
			},
			stateful.WithNoArgPre(func(m mcMenuModel) bool { return !m.menuDisabled && !m.open }),
		),

		stateful.StaticRule("MoveKey", 6, gen.IntRange(0, len(mcNavKeys)-1),
			func(s *mcMenuSUT, ki int) struct{} {
				s.p.Type(ggui.Mods{}, mcNavKeys[ki])
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, ki int, _ struct{}) error {
				d := m.depth
				rows := m.rowsAt(d)
				if len(rows) == 0 {
					return nil
				}
				key := mcNavKeys[ki]
				next := m.cur[d]
				switch key {
				case ggui.KeyHome:
					next = m.firstEnabled(d)
				case ggui.KeyEnd:
					next = -1
					for i := len(rows) - 1; i >= 0; i-- {
						if m.rowEnabled(d, i) {
							next = i
							break
						}
					}
				case ggui.KeyArrowDown, ggui.KeyArrowUp:
					dir := 1
					if key == ggui.KeyArrowUp {
						dir = -1
					}
					i := m.cur[d]
					for range len(rows) {
						if i < 0 {
							if dir < 0 {
								i = len(rows) - 1
							} else {
								i = 0
							}
						} else {
							i = (i + dir + len(rows)) % len(rows)
						}
						if m.rowEnabled(d, i) {
							next = i
							break
						}
					}
				}
				m.cur[d] = next
				m.pointed[d] = false
				m.hoverRow[d] = -1
				return nil
			},
			stateful.RuleOpts[mcMenuModel, int]{
				Pre: func(m mcMenuModel, _ int) bool { return m.open && !m.emptyMode },
			},
		),

		stateful.StaticRule("ActivateKey", 5, gen.Bool(),
			func(s *mcMenuSUT, useSpace bool) struct{} {
				if useSpace {
					s.p.TypeText(ggui.Mods{}, ggui.KeySpace, " ")
				} else {
					s.p.Type(ggui.Mods{}, ggui.KeyEnter)
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, useSpace bool, _ struct{}) error {
				d := m.depth
				if useSpace && m.searchActive(d) {
					m.typeaheadSpace = true
					m.searchAt[d] = m.now
					m.searchBuf[d] += " "
					// Run typeahead match with space appended.
					rows := m.rowsAt(d)
					n := len(rows)
					if n > 0 {
						from := ((m.searchPrev[d]+1)%n + n) % n
						for k := range n {
							i := (from + k) % n
							if m.rowEnabled(d, i) && hasPrefixFold(rows[i].label, m.searchBuf[d]) {
								m.searchMatch[d] = i
								m.cur[d] = i
								m.pointed[d] = false
								m.hoverRow[d] = -1
								break
							}
						}
					}
					return nil
				}
				if m.cur[d] >= 0 && m.cur[d] < len(m.rowsAt(d)) && m.rowsAt(d)[m.cur[d]].label == "Beta" {
					m.checkedBeta = true
				}
				m.activateRow(d, m.cur[d])
				return nil
			},
			stateful.RuleOpts[mcMenuModel, bool]{
				Pre: func(m mcMenuModel, _ bool) bool { return m.open },
			},
		),

		stateful.NoArgRule("RightKey", 4,
			func(s *mcMenuSUT) struct{} {
				s.p.Type(ggui.Mods{}, ggui.KeyArrowRight)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, _ struct{}) error {
				d := m.depth
				rows := m.rowsAt(d)
				c := m.cur[d]
				if c >= 0 && c < len(rows) && m.rowEnabled(d, c) && (rows[c].kind == mcRowSub1 || rows[c].kind == mcRowSub2) {
					m.openSub(d+1, true)
				}
				return nil
			},
			stateful.WithNoArgPre(func(m mcMenuModel) bool { return m.open && !m.emptyMode }),
		),

		stateful.NoArgRule("LeftKey", 3,
			func(s *mcMenuSUT) struct{} {
				s.p.Type(ggui.Mods{}, ggui.KeyArrowLeft)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, _ struct{}) error {
				if m.depth > 0 {
					m.closeSubFrom(m.depth - 1)
					m.pointed[m.depth] = false
				}
				return nil
			},
			stateful.WithNoArgPre(func(m mcMenuModel) bool { return m.open }),
		),

		stateful.NoArgRuleErr("EscapeKey", 5,
			func(s *mcMenuSUT) (struct{}, error) {
				s.p.Type(ggui.Mods{}, ggui.KeyEscape)
				s.p.Frame()
				return struct{}{}, nil
			},
			func(m *mcMenuModel, _ struct{}, _ error) error {
				if m.depth > 0 {
					m.escapedSubmenu = true
					m.closeSubFrom(m.depth - 1)
					m.pointed[m.depth] = false
					return nil
				}
				if m.emptyMode {
					m.escapedEmpty = true
				}
				m.escapedRoot = true
				m.closeAll()
				return nil
			},
			stateful.WithNoArgPre(func(m mcMenuModel) bool { return m.open }),
		),

		stateful.NoArgRuleErr("EscapeRestoresFocus", 3,
			func(s *mcMenuSUT) (struct{}, error) {
				s.p.Type(ggui.Mods{}, ggui.KeyEscape)
				s.p.Frame()
				return struct{}{}, mcAssertFocused(s.p, ggui.RoleMenu, "File")
			},
			func(m *mcMenuModel, _ struct{}, err error) error {
				if err != nil {
					return err
				}
				m.escapedRoot = true
				m.closeAll()
				m.focusOn = "menu"
				return nil
			},
			stateful.WithNoArgPre(func(m mcMenuModel) bool { return m.open && m.depth == 0 && !m.menuDisabled && m.focusOn == "menu" }),
		),

		stateful.StaticRule("Typeahead", 5, gen.IntRange(0, len(mcTypeChars)-1),
			func(s *mcMenuSUT, ci int) struct{} {
				ch := mcTypeChars[ci]
				if ch == " " {
					s.p.TypeText(ggui.Mods{}, ggui.KeySpace, " ")
				} else {
					s.p.Text(ch)
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, ci int, _ struct{}) error {
				d := m.depth
				ch := mcTypeChars[ci]
				rows := m.rowsAt(d)
				n := len(rows)
				if n == 0 {
					return nil
				}
				if ch == " " && !m.searchActive(d) {
					m.activateRow(d, m.cur[d])
					return nil
				}
				if !m.searchActive(d) {
					m.searchBuf[d] = ""
				}
				if m.searchBuf[d] == "" {
					if ch == " " {
						return nil
					}
					m.searchPrev[d] = max(m.cur[d], -1)
				} else if m.searchBuf[d] == ch {
					// Repeated single letter cycles to next match (no doubled-initial rows in this menu).
					m.searchBuf[d] = ""
					m.searchPrev[d] = m.searchMatch[d]
					m.typeaheadRepeated = true
				}
				m.searchBuf[d] += ch
				m.searchAt[d] = m.now
				from := ((m.searchPrev[d]+1)%n + n) % n
				for k := range n {
					i := (from + k) % n
					if m.rowEnabled(d, i) && hasPrefixFold(rows[i].label, m.searchBuf[d]) {
						m.searchMatch[d] = i
						m.cur[d] = i
						m.pointed[d] = false
						m.hoverRow[d] = -1
						m.typeaheadHit = true
						if ch == " " {
							m.typeaheadSpace = true
						}
						return nil
					}
				}
				if ch != " " {
					m.searchBuf[d] = ""
				}
				return nil
			},
			stateful.RuleOpts[mcMenuModel, int]{
				Pre: func(m mcMenuModel, _ int) bool { return m.open && !m.emptyMode },
			},
		),

		stateful.StaticRule("AdvanceTime", 3, gen.IntRange(0, len(mcTimeSteps)-1),
			func(s *mcMenuSUT, ti int) struct{} {
				s.p.Advance(mcTimeSteps[ti])
				return struct{}{}
			},
			func(m *mcMenuModel, ti int, _ struct{}) error {
				m.now += mcTimeSteps[ti]
				// Settle hovered rows in depth order from root downward.
				for d := 0; d <= m.depth; d++ {
					hr := m.hoverRow[d]
					if hr < 0 {
						continue
					}
					if m.now < m.hoverAt[d]+mcSubDelay {
						continue
					}
					m.hoverRow[d] = -1
					rows := m.rowsAt(d)
					if hr >= len(rows) {
						continue
					}
					r := rows[hr]
					if (r.kind == mcRowSub1 || r.kind == mcRowSub2) && m.rowEnabled(d, hr) {
						if m.depth < d+1 {
							m.openSub(d+1, false)
							m.hoverOpenedSub = true
						}
					} else if m.depth > d {
						m.closeSubFrom(d)
						m.hoverClosedSub = true
					}
				}
				return nil
			},
			stateful.RuleOpts[mcMenuModel, int]{
				Pre: func(m mcMenuModel, _ int) bool { return m.open },
			},
		),

		stateful.StaticRule("HoverRow", 3, gen.IntRange(0, 10),
			func(s *mcMenuSUT, ri int) struct{} {
				// Hover in the root or current open menu, or move away when ri == 10.
				if ri == 10 {
					s.p.Move(ggui.Pt(580, 420))
					s.p.Frame()
					return struct{}{}
				}
				target := s.p.Semantics()
				_ = target
				s.p.Move(ggui.Pt(580, 420))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, ri int, _ struct{}) error {
				// Moving pointer outside clears pointer-owned highlight at every open depth.
				for d := 0; d <= m.depth; d++ {
					m.hoverRow[d] = -1
					if m.pointed[d] {
						// Keep highlight only if that row owns an open submenu.
						rows := m.rowsAt(d)
						c := m.cur[d]
						ownsSub := d < m.depth && c >= 0 && c < len(rows) && (rows[c].kind == mcRowSub1 || rows[c].kind == mcRowSub2)
						if !ownsSub {
							m.cur[d] = -1
							m.pointed[d] = false
							m.pointerCleared = true
						}
					}
				}
				return nil
			},
			stateful.RuleOpts[mcMenuModel, int]{
				Pre: func(m mcMenuModel, ri int) bool { return m.open && ri == 10 },
			},
		),

		stateful.Rule("ClickVisibleRow", 5,
			func(m mcMenuModel) homun.Gen[string] {
				rows := m.rowsAt(m.depth)
				var labels []string
				for i, r := range rows {
					if m.rowEnabled(m.depth, i) {
						labels = append(labels, r.label)
					}
				}
				if len(labels) == 0 {
					return gen.Const("")
				}
				return gen.OneOf(labels...)
			},
			func(s *mcMenuSUT, label string) struct{} {
				if label != "" {
					s.p.Tap(label)
					s.p.Frame()
				}
				return struct{}{}
			},
			func(m *mcMenuModel, label string, _ struct{}) error {
				if label == "" {
					return nil
				}
				idx := m.rowIndex(m.depth, label)
				if idx < 0 {
					return nil
				}
				m.cur[m.depth] = idx
				m.pointed[m.depth] = true
				m.hoverRow[m.depth] = -1
				m.activateRow(m.depth, idx)
				return nil
			},
			stateful.RuleOpts[mcMenuModel, string]{
				Pre: func(m mcMenuModel, label string) bool { return m.open && !m.emptyMode && label != "" },
			},
		),

		stateful.NoArgRule("OutsideClick", 3,
			func(s *mcMenuSUT) struct{} {
				s.p.Click(ggui.Pt(580, 460))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, _ struct{}) error {
				if m.open {
					m.outsideDismissed = true
					m.closeAll()
				}
				m.focusOn = "outside"
				return nil
			},
		),

		stateful.NoArgRule("ToggleBetaDisabled", 2,
			func(s *mcMenuSUT) struct{} {
				s.p.Set(s.betaDisabled, !reactive.Peek(s.betaDisabled))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, _ struct{}) error {
				m.betaDisabled = !m.betaDisabled
				return nil
			},
		),

		stateful.StaticRule("ToggleSubDisabled", 3, gen.IntRange(1, 2),
			func(s *mcMenuSUT, level int) struct{} {
				if level == 1 {
					s.p.Set(s.sub1Disabled, !reactive.Peek(s.sub1Disabled))
				} else {
					s.p.Set(s.sub2Disabled, !reactive.Peek(s.sub2Disabled))
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, level int, _ struct{}) error {
				if level == 1 {
					m.sub1Disabled = !m.sub1Disabled
					if m.sub1Disabled && m.open && m.depth >= 1 {
						m.disabledSubOpen = true
						m.closeSubFrom(0)
					}
				} else {
					m.sub2Disabled = !m.sub2Disabled
					if m.sub2Disabled && m.open && m.depth >= 2 {
						m.disabledSubOpen = true
						m.closeSubFrom(1)
					}
				}
				return nil
			},
		),

		stateful.NoArgRule("ToggleMenuDisabled", 2,
			func(s *mcMenuSUT) struct{} {
				s.p.Set(s.menuDisabled, !reactive.Peek(s.menuDisabled))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcMenuModel, _ struct{}) error {
				m.menuDisabled = !m.menuDisabled
				if m.menuDisabled && m.open {
					m.disabledMenuOpen = true
					m.closeAll()
				}
				return nil
			},
		),
	}
	if allowRebuild {
		actions = append(actions,
			stateful.NoArgRule("ToggleExtraItems", 3,
				func(s *mcMenuSUT) struct{} {
					s.p.Set(s.extraVisible, !reactive.Peek(s.extraVisible))
					s.p.Frame()
					s.p.Frame()
					return struct{}{}
				},
				func(m *mcMenuModel, _ struct{}) error {
					m.extraVisible = !m.extraVisible
					if m.open && !m.extraVisible {
						m.shrunkWhileOpen = true
						// Mirror MenuWidget.Adopt clamping m.current when items shrink.
						if n := len(m.rowsAt(0)); m.cur[0] >= n {
							m.cur[0] = -1
						}
					}
					return nil
				},
			),
			stateful.NoArgRule("ToggleEmptyMode", 2,
				func(s *mcMenuSUT) struct{} {
					s.p.Set(s.emptyMode, !reactive.Peek(s.emptyMode))
					s.p.Frame()
					s.p.Frame()
					return struct{}{}
				},
				func(m *mcMenuModel, _ struct{}) error {
					m.emptyMode = !m.emptyMode
					if m.open {
						m.closeSubFrom(0)
						if m.emptyMode {
							m.cur[0] = -1
							m.shrunkWhileOpen = true
						}
					}
					return nil
				},
			),
		)
	}
	return actions
}

func hasPrefixFold(s, prefix string) bool {
	if len(prefix) > len(s) {
		return false
	}
	return equalFoldASCII(s[:len(prefix)], prefix)
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func menuStatefulProp(t *homun.T) {
	var last mcMenuModel
	cfg := stateful.Config[*mcMenuSUT, mcMenuModel]{
		MaxSteps:       28,
		NewSUT:         newMCMenuSUT,
		CloseSUT:       func(s *mcMenuSUT) { s.p.Close() },
		NewModel:       newMCMenuModel,
		Actions:        mcMenuActions(false),
		CheckInvariant: checkMCMenuInvariant,
		AfterStep: func(t *homun.T, _ *mcMenuSUT, m mcMenuModel) {
			last = m
			score := float64(m.depth*20 + m.actionCount*2 + m.gridChanges + m.zoomChanges)
			if m.open {
				score += 5
			}
			t.Target(score)
		},
	}
	stateful.Property(cfg)(t)
	t.Sometimes("open_reached", last.open || last.actionCount > 0 || last.escapedRoot || last.outsideDismissed)
	t.Classify("depth2_submenu", last.reachedDepth2)
	t.Classify("escape_submenu", last.escapedSubmenu)
	t.Classify("escape_root", last.escapedRoot)
	t.Classify("outside_dismissed", last.outsideDismissed)
	t.Classify("disabled_sub_while_open", last.disabledSubOpen)
	t.Classify("check_open", last.toggledCheckOpen)
	t.Classify("radio_open", last.changedRadioOpen)
	t.Classify("typeahead_hit", last.typeaheadHit)
}

func TestMenuStatefulHomun(t *testing.T) {
	homun.Check(t, menuStatefulProp,
		homun.WithPropID(mcMenuPropID),
		homun.WithChecks(40),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
	)
}

func FuzzMenuStatefulHomun(f *testing.F) {
	homun.Fuzz(f, menuStatefulProp, homun.WithPropID(mcMenuPropID))
}

func TestMenuRebuildStatefulHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		var last mcMenuModel
		newNonStrict := func() *mcMenuSUT {
			s := &mcMenuSUT{
				grid:         ggui.State(false),
				zoom:         ggui.State("100%"),
				menuDisabled: ggui.State(false),
				betaDisabled: ggui.State(false),
				sub1Disabled: ggui.State(false),
				sub2Disabled: ggui.State(false),
				extraVisible: ggui.State(true),
				emptyMode:    ggui.State(false),
				tick:         ggui.State(0),
			}
			act := func(label string) ggui.Action {
				return func(ggui.UI) {
					s.lastAction = label
					s.actionCount++
				}
			}
			return newMCMenuSUTWithStrict(s, func() *ui.MenuWidget {
				if reactive.Get(s.emptyMode) {
					return ui.Menu("File").BindDisabled(s.menuDisabled)
				}
				entries := []ui.MenuEntry{
					ui.MenuLabel("File"),
					ui.MenuItem("Alpha", act("Alpha")),
					ui.MenuItem("Apricot", act("Apricot")),
					ui.MenuItem("Beta", act("Beta")).BindDisabled(s.betaDisabled),
					ui.MenuCheck("Grid", s.grid).OnChange(func(bool) { s.gridChanges++ }),
					ui.MenuSeparator(),
					ui.MenuRadioGroup(s.zoom, "50%", "100%", "200%").OnChange(func(string) { s.zoomChanges++ }),
					ui.MenuRadio("Auto", s.zoom, "auto").OnChange(func(string) { s.zoomChanges++ }),
					ui.Submenu("Share",
						ui.MenuItem("Email", act("Email")),
						ui.Submenu("Export",
							ui.MenuItem("PDF", act("PDF")),
							ui.MenuItem("PNG", act("PNG")),
						).BindDisabled(s.sub2Disabled),
						ui.MenuItem("Link", act("Link")),
					).BindDisabled(s.sub1Disabled),
				}
				if reactive.Get(s.extraVisible) {
					entries = append(entries,
						ui.MenuItem("Save", act("Save")),
						ui.MenuItem("Save As", act("Save As")),
					)
				}
				return ui.Menu("File", entries...).BindDisabled(s.menuDisabled)
			}, false)
		}
		cfg := stateful.Config[*mcMenuSUT, mcMenuModel]{
			MaxSteps:       24,
			NewSUT:         newNonStrict,
			CloseSUT:       func(s *mcMenuSUT) { s.p.Close() },
			NewModel:       newMCMenuModel,
			Actions:        mcMenuActions(true),
			CheckInvariant: checkMCMenuInvariant,
			AfterStep: func(t *homun.T, _ *mcMenuSUT, m mcMenuModel) {
				last = m
				t.Target(float64(m.depth*10 + m.actionCount))
			},
		}
		stateful.Property(cfg)(t)
		t.Classify("shrunk_while_open", last.shrunkWhileOpen)
		t.Classify("escape_empty", last.escapedEmpty)
	}, homun.WithChecks(40), homun.WithSwarm())
}

// ============================================================================
// Suite 2: Stateful Menubar & ContextMenu / ContextMenuFunc / Nested ContextMenu
// ============================================================================

type mcBarCtxModel struct {
	// Menubar state
	barOpen     bool
	barKeyOpen  bool // true if active menu was opened from keyboard (cur=0)
	barOnSubRow bool // true when Escape closed Recent so File cursor rests on Recent submenu row
	barActive   int  // 0=File, 1=Edit, 2=View
	barDepth    int  // 0=top, 1=Recent, 2=Archive
	editOff     bool
	barRev      int
	barAction   string
	barActions  int
	barSubOpen  bool
	barRebuilt  bool
	barDisabled bool

	// ContextMenuFunc state
	ctxOpen      bool
	ctxKeyOpen   bool // true if opened via ActionExpand/keyboard (cur=0)
	ctxDepth     int  // 0=root, 1=More
	ctxCount     int  // 0, 1, 2, 3 dynamic items for next open/rebuild (0 = empty)
	ctxSnapCount int  // item count snapshotted when ctx opened or rebuilt
	ctxDisabled  bool
	ctxAction    string
	ctxActions   int
	ctxShrunk    bool
	ctxEscSub    bool
	ctxEscRoot   bool
	ctxOutside   bool
	ctxOpened    bool
	innerCtxOpen bool
	innerActions int
}

func newMCBarCtxModel() mcBarCtxModel {
	return mcBarCtxModel{ctxCount: 3}
}

type mcBarCtxSUT struct {
	p           *ggui.Probe
	bar         *ui.MenubarWidget
	ctx         *ui.ContextMenuWidget
	innerCtx    *ui.ContextMenuWidget
	editOff     *ggui.StateValue[bool]
	barRev      *ggui.StateValue[int]
	ctxCount    *ggui.StateValue[int]
	ctxDisabled *ggui.StateValue[bool]
	barAction   string
	barActions  int
	ctxAction   string
	ctxActions  int
	innerActs   int
	outsideHits int
}

func newMCBarCtxSUT() *mcBarCtxSUT { return newMCBarCtxSUTWithStrict(true) }

func newMCBarCtxSUTWithStrict(strict bool) *mcBarCtxSUT {
	s := &mcBarCtxSUT{
		editOff:     ggui.State(false),
		barRev:      ggui.State(0),
		ctxCount:    ggui.State(3),
		ctxDisabled: ggui.State(false),
	}
	barAct := func(name string) ggui.Action {
		return func(ggui.UI) {
			s.barAction = name
			s.barActions++
		}
	}
	ctxAct := func(name string) ggui.Action {
		return func(ggui.UI) {
			s.ctxAction = name
			s.ctxActions++
		}
	}
	s.p = ggui.ProbeBuilder(func() ggui.Widget {
		return mcWrap(ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(s.barRev)
			s.bar = ui.Menubar(
				ui.Menu("File",
					ui.MenuItem("New", barAct("New")),
					ui.Submenu("Recent",
						ui.MenuItem("notes.txt", barAct("notes.txt")),
						ui.Submenu("Archive",
							ui.MenuItem("old.txt", barAct("old.txt")),
						),
					),
					ui.MenuItem("Quit", barAct("Quit")),
				),
				ui.Menu("Edit",
					ui.MenuItem("Undo", barAct("Undo")),
					ui.MenuItem("Redo", barAct("Redo")),
				).BindDisabled(s.editOff),
				ui.Menu("View",
					ui.MenuItem("Zoom", barAct("Zoom")),
				),
			).Name("Main bar")
			s.bar.Key("main-bar")

			s.innerCtx = ui.ContextMenu(
				widget.Box(widget.Text("Inner Row")).Size(120, 32),
				ui.MenuItem("Open Row", func(ggui.UI) { s.innerActs++ }),
			).Name("Row menu")
			s.innerCtx.Key("row-ctx")

			s.ctx = ui.ContextMenuFunc(
				widget.Box(widget.Column(s.innerCtx, widget.EmptyBox().Size(200, 120))).Size(260, 180),
				func() []ui.MenuEntry {
					n := reactive.Peek(s.ctxCount)
					if n == 0 {
						return nil
					}
					all := []ui.MenuEntry{
						ui.MenuItem("Copy", ctxAct("Copy")),
						ui.Submenu("More", ui.MenuItem("Rename", ctxAct("Rename"))),
						ui.MenuItem("Delete", ctxAct("Delete")),
					}
					return all[:min(n, len(all))]
				},
			).Name("Canvas menu").BindDisabled(s.ctxDisabled)
			s.ctx.Key("canvas-ctx")

			outside := ui.Button("Outside", func(ggui.UI) { s.outsideHits++ })
			return widget.Column(s.bar, s.ctx, widget.EmptyBox().Height(60), outside).Gap(10)
		}))
	}, ggui.Sz(640, 480))
	if strict {
		s.p.Strict()
	}
	s.p.Frame()
	return s
}

func checkMCBarCtxInvariant(s *mcBarCtxSUT, m mcBarCtxModel) error {
	if s.bar.Popup().IsOpen() != m.barOpen {
		return homun.WithFailureID("ui_mc:bar_open_mismatch", fmt.Errorf("bar open=%v want %v (active=%d depth=%d editOff=%v)", s.bar.Popup().IsOpen(), m.barOpen, m.barActive, m.barDepth, m.editOff))
	}
	if s.ctx.Popup().IsOpen() != m.ctxOpen {
		return homun.WithFailureID("ui_mc:ctx_open_mismatch", fmt.Errorf("ctx open=%v want %v (count=%d depth=%d)", s.ctx.Popup().IsOpen(), m.ctxOpen, m.ctxCount, m.ctxDepth))
	}
	if s.innerCtx.Popup().IsOpen() != m.innerCtxOpen {
		return homun.WithFailureID("ui_mc:inner_ctx_open_mismatch", fmt.Errorf("innerCtx open=%v want %v", s.innerCtx.Popup().IsOpen(), m.innerCtxOpen))
	}
	if s.barActions != m.barActions || s.barAction != m.barAction {
		return homun.WithFailureID("ui_mc:bar_action_mismatch", fmt.Errorf("bar actions=(%d,%q) want (%d,%q)", s.barActions, s.barAction, m.barActions, m.barAction))
	}
	if s.ctxActions != m.ctxActions || s.ctxAction != m.ctxAction {
		return homun.WithFailureID("ui_mc:ctx_action_mismatch", fmt.Errorf("ctx actions=(%d,%q) want (%d,%q)", s.ctxActions, s.ctxAction, m.ctxActions, m.ctxAction))
	}
	if s.innerActs != m.innerActions {
		return homun.WithFailureID("ui_mc:inner_ctx_action_mismatch", fmt.Errorf("innerActs=%d want %d", s.innerActs, m.innerActions))
	}
	// If the menubar popup is open, its rect must stay inside the viewport and non-zero.
	if m.barOpen {
		r := s.bar.Popup().Rect()
		if r.Size.W <= 0 || r.Size.H <= 0 || r.Origin.X < 0 || r.Origin.Y < 0 {
			return homun.WithFailureID("ui_mc:bar_popup_rect", fmt.Errorf("invalid bar popup rect %+v after rebuild", r))
		}
		if r.Origin.X+r.Size.W > 640 || r.Origin.Y+r.Size.H > 480 {
			return homun.WithFailureID("ui_mc:bar_popup_oob", fmt.Errorf("bar popup rect %+v out of bounds", r))
		}
	}
	sem := s.p.Semantics()
	if m.barOpen {
		_, hasOld := sem.Find(ggui.RoleMenuItem, "old.txt")
		wantOld := m.barActive == 0 && m.barDepth >= 2
		if hasOld != wantOld {
			return homun.WithFailureID("ui_mc:bar_sub_vis", fmt.Errorf("old.txt visible=%v want %v", hasOld, wantOld))
		}
		_, hasNotes := sem.Find(ggui.RoleMenuItem, "notes.txt")
		wantNotes := m.barActive == 0 && m.barDepth >= 1
		if hasNotes != wantNotes {
			return homun.WithFailureID("ui_mc:bar_sub_vis", fmt.Errorf("notes.txt visible=%v want %v", hasNotes, wantNotes))
		}
	}
	if m.ctxOpen {
		_, hasRename := sem.Find(ggui.RoleMenuItem, "Rename")
		wantRename := m.ctxSnapCount >= 2 && m.ctxDepth >= 1
		if hasRename != wantRename {
			return homun.WithFailureID("ui_mc:ctx_sub_vis", fmt.Errorf("Rename visible=%v want %v (snap=%d depth=%d)", hasRename, wantRename, m.ctxSnapCount, m.ctxDepth))
		}
	}
	return nil
}

func mcBarCtxActions(allowRebuild bool) []stateful.ActionSpec[*mcBarCtxSUT, mcBarCtxModel] {
	actions := []stateful.ActionSpec[*mcBarCtxSUT, mcBarCtxModel]{
		stateful.StaticRule("BarOpenMenu", 4, gen.IntRange(0, 2),
			func(s *mcBarCtxSUT, idx int) struct{} {
				names := [3]string{"File", "Edit", "View"}
				if n, ok := s.p.Semantics().Find(ggui.RoleMenu, names[idx]); ok {
					s.p.Click(n.Rect.Center())
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, idx int, _ struct{}) error {
				if m.ctxOpen || m.innerCtxOpen {
					m.ctxOpen, m.innerCtxOpen = false, false
					m.ctxDepth = 0
					return nil
				}
				if idx == 1 && m.editOff {
					// Clicking a disabled trigger hits the modal scrim when open.
					m.barOpen, m.barDepth, m.barOnSubRow = false, 0, false
					return nil
				}
				if m.barOpen && m.barActive == idx {
					m.barOpen = false
					m.barDepth = 0
					m.barOnSubRow = false
				} else {
					m.barOpen = true
					m.barKeyOpen = false
					m.barOnSubRow = false
					m.barActive = idx
					m.barDepth = 0
				}
				return nil
			},
		),

		stateful.NoArgRule("BarOpenFileSub2", 4,
			func(s *mcBarCtxSUT) struct{} {
				// Home normalizes cursor to New(0) regardless of prior open/Escape state:
				// Down->Recent(1), Right->notes.txt(0), Down->Archive(1), Right.
				s.p.Type(ggui.Mods{}, ggui.KeyHome, ggui.KeyArrowDown, ggui.KeyArrowRight, ggui.KeyArrowDown, ggui.KeyArrowRight)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				m.barDepth = 2
				m.barSubOpen = true
				return nil
			},
			stateful.WithNoArgPre(func(m mcBarCtxModel) bool {
				return m.barOpen && m.barActive == 0 && m.barDepth == 0 && !m.ctxOpen && !m.innerCtxOpen
			}),
		),

		stateful.NoArgRule("BarSwitchRight", 3,
			func(s *mcBarCtxSUT) struct{} {
				s.p.Type(ggui.Mods{}, ggui.KeyArrowRight)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				if m.barOnSubRow {
					// Right on the highlighted Recent submenu row reopens Recent.
					m.barDepth = 1
					m.barOnSubRow = false
					return nil
				}
				next := (m.barActive + 1) % 3
				if next == 1 && m.editOff {
					next = 2
				}
				m.barActive = next
				m.barKeyOpen = true
				m.barOnSubRow = false
				m.barDepth = 0
				return nil
			},
			stateful.WithNoArgPre(func(m mcBarCtxModel) bool {
				return m.barOpen && m.barDepth == 0 && !m.ctxOpen && !m.innerCtxOpen
			}),
		),

		stateful.NoArgRule("ToggleEditDisabled", 2,
			func(s *mcBarCtxSUT) struct{} {
				s.p.Set(s.editOff, !reactive.Peek(s.editOff))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				m.editOff = !m.editOff
				if m.editOff && m.barActive == 1 {
					if m.barOpen {
						m.barDisabled = true
					}
					m.barOpen = false
					m.barDepth = 0
					m.barActive = 2
				}
				return nil
			},
		),

		stateful.StaticRule("CtxOpen", 5, gen.Bool(),
			func(s *mcBarCtxSUT, viaAction bool) struct{} {
				if viaAction {
					if n, ok := s.p.Semantics().Find(ggui.RoleMenu, "Canvas menu"); ok {
						s.p.PerformAction(n.ID, ggui.SemanticsAction{Kind: ggui.ActionExpand})
					}
				} else {
					s.p.ClickButton(ggui.Pt(180, 180), ggui.MouseButtonRight)
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, viaAction bool, _ struct{}) error {
				if m.ctxDisabled || m.ctxCount == 0 {
					return nil
				}
				m.ctxOpen = true
				m.ctxKeyOpen = viaAction
				m.ctxSnapCount = m.ctxCount
				m.ctxDepth = 0
				m.ctxOpened = true
				return nil
			},
			stateful.RuleOpts[mcBarCtxModel, bool]{
				Pre: func(m mcBarCtxModel, _ bool) bool { return !m.barOpen && !m.ctxOpen && !m.innerCtxOpen },
			},
		),

		stateful.NoArgRule("CtxOpenSub", 3,
			func(s *mcBarCtxSUT) struct{} {
				// Home normalizes cursor to Copy(0): Down->More(1), Right opens More submenu.
				s.p.Type(ggui.Mods{}, ggui.KeyHome, ggui.KeyArrowDown, ggui.KeyArrowRight)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				m.ctxDepth = 1
				return nil
			},
			stateful.WithNoArgPre(func(m mcBarCtxModel) bool {
				return m.ctxOpen && m.ctxDepth == 0 && m.ctxSnapCount >= 2
			}),
		),

		stateful.NoArgRule("CtxActivateOpenSub", 3,
			func(s *mcBarCtxSUT) struct{} {
				s.p.Tap("Rename")
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				m.ctxAction = "Rename"
				m.ctxActions++
				m.ctxOpen = false
				m.ctxDepth = 0
				return nil
			},
			stateful.WithNoArgPre(func(m mcBarCtxModel) bool {
				return m.ctxOpen && m.ctxDepth == 1
			}),
		),

		stateful.StaticRule("CtxSetCount", 3, gen.IntRange(0, 3),
			func(s *mcBarCtxSUT, n int) struct{} {
				s.p.Set(s.ctxCount, n)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, n int, _ struct{}) error {
				// ContextMenuFunc snapshots entries via Peek on open/rebuild, so
				// changing ctxCount without rebuilding does not alter an open menu.
				m.ctxCount = n
				return nil
			},
		),

		stateful.NoArgRule("CtxToggleDisabled", 2,
			func(s *mcBarCtxSUT) struct{} {
				s.p.Set(s.ctxDisabled, !reactive.Peek(s.ctxDisabled))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				m.ctxDisabled = !m.ctxDisabled
				if m.ctxDisabled && m.ctxOpen {
					m.ctxOpen = false
					m.ctxDepth = 0
				}
				return nil
			},
		),

		stateful.NoArgRule("InnerCtxRightClick", 3,
			func(s *mcBarCtxSUT) struct{} {
				if row, ok := s.p.FindRole(ggui.RoleMenu, "Row menu"); ok {
					s.p.ClickButton(row.Center(), ggui.MouseButtonRight)
				}
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				m.innerCtxOpen = true
				return nil
			},
			stateful.WithNoArgPre(func(m mcBarCtxModel) bool { return !m.barOpen && !m.ctxOpen && !m.innerCtxOpen }),
		),

		stateful.NoArgRule("Escape", 5,
			func(s *mcBarCtxSUT) struct{} {
				s.p.Type(ggui.Mods{}, ggui.KeyEscape)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				switch {
				case m.innerCtxOpen:
					m.innerCtxOpen = false
				case m.ctxOpen && m.ctxDepth > 0:
					m.ctxDepth--
					m.ctxEscSub = true
				case m.ctxOpen:
					m.ctxOpen = false
					m.ctxEscRoot = true
				case m.barOpen && m.barDepth > 0:
					m.barDepth--
					if m.barDepth == 0 && m.barActive == 0 {
						m.barOnSubRow = true
					}
				case m.barOpen:
					m.barOpen = false
					m.barOnSubRow = false
				}
				return nil
			},
			stateful.WithNoArgPre(func(m mcBarCtxModel) bool { return m.barOpen || m.ctxOpen || m.innerCtxOpen }),
		),

		stateful.NoArgRule("OutsideClick", 3,
			func(s *mcBarCtxSUT) struct{} {
				s.p.Click(ggui.Pt(600, 460))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				if m.barOpen || m.ctxOpen || m.innerCtxOpen {
					m.ctxOutside = true
				}
				m.barOpen, m.barDepth, m.barOnSubRow = false, 0, false
				m.ctxOpen, m.ctxDepth = false, 0
				m.innerCtxOpen = false
				return nil
			},
		),
	}
	if allowRebuild {
		actions = append(actions, stateful.NoArgRule("BarRebuildOpen", 3,
			func(s *mcBarCtxSUT) struct{} {
				s.p.Set(s.barRev, reactive.Peek(s.barRev)+1)
				s.p.Frame()
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcBarCtxModel, _ struct{}) error {
				m.barRev++
				if m.barOpen {
					m.barRebuilt = true
					// Open submenus stay preserved across rebuild and re-attached in placeSub.
				}
				if m.ctxOpen {
					m.ctxSnapCount = m.ctxCount
					if m.ctxSnapCount == 0 {
						m.ctxOpen, m.ctxDepth = false, 0
					} else if m.ctxSnapCount < 2 {
						m.ctxDepth = 0
					}
					m.ctxShrunk = true
				}
				return nil
			},
		))
	}
	return actions
}

func barCtxStatefulProp(t *homun.T) {
	var last mcBarCtxModel
	cfg := stateful.Config[*mcBarCtxSUT, mcBarCtxModel]{
		MaxSteps:       24,
		NewSUT:         newMCBarCtxSUT,
		CloseSUT:       func(s *mcBarCtxSUT) { s.p.Close() },
		NewModel:       newMCBarCtxModel,
		Actions:        mcBarCtxActions(false),
		CheckInvariant: checkMCBarCtxInvariant,
		AfterStep: func(t *homun.T, _ *mcBarCtxSUT, m mcBarCtxModel) {
			last = m
			t.Target(float64(m.barDepth*10 + m.ctxDepth*10 + m.barActions + m.ctxActions))
		},
	}
	stateful.Property(cfg)(t)
	t.Classify("bar_depth2", last.barSubOpen)
	t.Classify("bar_disabled_open", last.barDisabled)
	t.Classify("ctx_opened", last.ctxOpened)
	t.Classify("ctx_esc_sub", last.ctxEscSub)
	t.Classify("ctx_esc_root", last.ctxEscRoot)
	t.Classify("ctx_outside", last.ctxOutside)
	t.Classify("ctx_inner_opened", last.innerCtxOpen || last.innerActions > 0)
}

func TestMenubarContextMenuStatefulHomun(t *testing.T) {
	homun.Check(t, barCtxStatefulProp,
		homun.WithPropID(mcBarCtxPropID),
		homun.WithChecks(40),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
	)
}

func FuzzMenubarContextMenuStatefulHomun(f *testing.F) {
	homun.Fuzz(f, barCtxStatefulProp, homun.WithPropID(mcBarCtxPropID))
}

func TestMenubarContextMenuRebuildHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		var last mcBarCtxModel
		cfg := stateful.Config[*mcBarCtxSUT, mcBarCtxModel]{
			MaxSteps:       20,
			NewSUT:         func() *mcBarCtxSUT { return newMCBarCtxSUTWithStrict(false) },
			CloseSUT:       func(s *mcBarCtxSUT) { s.p.Close() },
			NewModel:       newMCBarCtxModel,
			Actions:        mcBarCtxActions(true),
			CheckInvariant: checkMCBarCtxInvariant,
			AfterStep: func(t *homun.T, _ *mcBarCtxSUT, m mcBarCtxModel) {
				last = m
				t.Target(float64(m.barRev + m.barDepth*5 + m.ctxDepth*5))
			},
		}
		stateful.Property(cfg)(t)
		t.Classify("bar_rebuilt_open", last.barRebuilt)
	}, homun.WithChecks(30), homun.WithSwarm())
}

// ============================================================================
// Suite 3: Exhaustive Calendar Boundary Matrix (leap years, month-end, keys)
// ============================================================================

func TestCalendarBoundaryExhaustHomun(t *testing.T) {
	years := [...]int{2000, 2024, 2100}
	anchors := [...]struct {
		m time.Month
		d int
	}{
		{time.January, 31},
		{time.February, 28},
		{time.March, 31},
		{time.December, 31},
	}
	weekStarts := [...]time.Weekday{time.Sunday, time.Monday}
	ops := [...]struct {
		name  string
		key   ggui.KeyboardKey
		shift bool
	}{
		{"left", ggui.KeyArrowLeft, false},
		{"right", ggui.KeyArrowRight, false},
		{"up", ggui.KeyArrowUp, false},
		{"down", ggui.KeyArrowDown, false},
		{"home", ggui.KeyHome, false},
		{"end", ggui.KeyEnd, false},
		{"pgup", ggui.KeyPageUp, false},
		{"pgdn", ggui.KeyPageDown, false},
		{"shift_left", ggui.KeyArrowLeft, true},
		{"shift_right", ggui.KeyArrowRight, true},
		{"shift_up", ggui.KeyArrowUp, true},
		{"shift_down", ggui.KeyArrowDown, true},
		{"shift_pgup", ggui.KeyPageUp, true},
		{"shift_pgdn", ggui.KeyPageDown, true},
	}
	// 3 * 4 * 2 * 14 = 336 total cases (<= 1024).
	// Cache one Probe per (year, anchor, weekStart) so default -race stays well under 2.5s.
	type calKey struct {
		y  int
		m  time.Month
		d  int
		ws time.Weekday
	}
	type calEntry struct {
		p       *ggui.Probe
		val     *ggui.StateValue[time.Time]
		changes *int
		start   time.Time
	}
	cache := map[calKey]calEntry{}
	defer func() {
		for _, e := range cache {
			e.p.Close()
		}
	}()
	homun.Exhaust(t, func(t *homun.T) {
		yi := t.Draw("year", gen.IntRange(0, len(years)-1))
		ai := t.Draw("anchor", gen.IntRange(0, len(anchors)-1))
		wi := t.Draw("weekStart", gen.IntRange(0, len(weekStarts)-1))
		oi := t.Draw("op", gen.IntRange(0, len(ops)-1))
		y := years[yi]
		anc := anchors[ai]
		d := anc.d
		if anc.m == time.February && (y%4 == 0 && (y%100 != 0 || y%400 == 0)) {
			d = 29
		}
		start := time.Date(y, anc.m, d, 0, 0, 0, 0, time.UTC)
		ws := weekStarts[wi]
		op := ops[oi]

		k := calKey{y: y, m: anc.m, d: d, ws: ws}
		e, ok := cache[k]
		if !ok {
			val := ggui.State(start)
			changes := new(int)
			c := ui.Calendar(val).Location(time.UTC).WeekStartsOn(ws).OnChange(func(time.Time) { *changes++ })
			p := ggui.NewProbe(mcWrap(c), ggui.Sz(320, 360))
			p.Frame()
			e = calEntry{p: p, val: val, changes: changes, start: start}
			cache[k] = e
		}
		*e.changes = 0
		e.p.Set(e.val, start)
		e.p.Frame()
		e.p.Tap(start.Format("2006-01-02"))
		e.p.Type(ggui.Mods{Shift: op.shift}, op.key)
		e.p.Type(ggui.Mods{}, ggui.KeyEnter)

		want := refCalendarStep(start, ws, op.key, op.shift)
		got := reactive.Peek(e.val)
		if !got.Equal(want) {
			t.Fatal(homun.WithFailureID("ui_mc:cal_exhaust_date", fmt.Errorf("start=%s ws=%v op=%s: got=%s want=%s", start.Format(time.DateOnly), ws, op.name, got.Format(time.DateOnly), want.Format(time.DateOnly))))
		}
		wantChanges := 0
		if !want.Equal(start) {
			wantChanges = 1
		}
		if *e.changes != wantChanges {
			t.Fatal(homun.WithFailureID("ui_mc:cal_exhaust_onchange", fmt.Errorf("start=%s op=%s: changes=%d want %d", start.Format(time.DateOnly), op.name, *e.changes, wantChanges)))
		}
		if op.key == ggui.KeyHome && !op.shift && got.Weekday() != ws {
			t.Fatal(homun.WithFailureID("ui_mc:cal_exhaust_home", fmt.Errorf("Home landed on %v want %v", got.Weekday(), ws)))
		}
		if op.key == ggui.KeyEnd && !op.shift && got.Weekday() != (ws+6)%7 {
			t.Fatal(homun.WithFailureID("ui_mc:cal_exhaust_end", fmt.Errorf("End landed on %v want %v", got.Weekday(), (ws+6)%7)))
		}
		t.CoverBool("leap_feb29", 5, 50, start.Month() == time.February && start.Day() == 29)
		t.CoverBool("century_nonleap", 5, 50, y == 2100 && start.Month() == time.February)
	})
}

func refCalendarStep(d time.Time, ws time.Weekday, key ggui.KeyboardKey, shift bool) time.Time {
	addMonths := func(n int) time.Time {
		first := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, n, 0)
		last := first.AddDate(0, 1, -1).Day()
		return first.AddDate(0, 0, min(d.Day(), last)-1)
	}
	if shift {
		switch key {
		case ggui.KeyArrowLeft, ggui.KeyPageUp:
			if key == ggui.KeyPageUp {
				return addMonths(-12)
			}
			return addMonths(-1)
		case ggui.KeyArrowRight, ggui.KeyPageDown:
			if key == ggui.KeyPageDown {
				return addMonths(12)
			}
			return addMonths(1)
		case ggui.KeyArrowUp:
			return addMonths(-12)
		case ggui.KeyArrowDown:
			return addMonths(12)
		}
	}
	offset := (int(d.Weekday()) - int(ws) + 7) % 7
	switch key {
	case ggui.KeyArrowLeft:
		return d.AddDate(0, 0, -1)
	case ggui.KeyArrowRight:
		return d.AddDate(0, 0, 1)
	case ggui.KeyArrowUp:
		return d.AddDate(0, 0, -7)
	case ggui.KeyArrowDown:
		return d.AddDate(0, 0, 7)
	case ggui.KeyHome:
		return d.AddDate(0, 0, -offset)
	case ggui.KeyEnd:
		return d.AddDate(0, 0, 6-offset)
	case ggui.KeyPageUp:
		return addMonths(-1)
	case ggui.KeyPageDown:
		return addMonths(1)
	}
	return d
}

// ============================================================================
// Suite 4: Exhaustive CalendarRange Matrix (reverse range, limits, disabled)
// ============================================================================

func mcClickDate(p *ggui.Probe, date string) bool {
	n, ok := p.Semantics().Find(ggui.RoleOption, date)
	if !ok {
		return false
	}
	p.Click(n.Rect.Center())
	p.Frame()
	return true
}

func mcRefRangeNights(start, end time.Time) int {
	a := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	return int((b.Unix() - a.Unix()) / 86400)
}

func mcRefRangeStep(cur ui.DateRange, day time.Time, required, resetOnSelect, excludeDisabled bool, minN, maxN int, disabled func(time.Time) bool) ui.DateRange {
	if disabled != nil && disabled(day) {
		return cur
	}
	rangeFrom := func(d time.Time) ui.DateRange {
		r := ui.DateRange{Start: d}
		if minN == 0 {
			r.End = d
		}
		return r
	}
	next := cur
	switch {
	case cur.Start.IsZero():
		next = rangeFrom(day)
	case cur.Start.Equal(day) && cur.End.Equal(day):
		if required {
			return cur
		}
		next = ui.DateRange{}
	case resetOnSelect && !cur.End.IsZero():
		next = rangeFrom(day)
	case cur.End.IsZero():
		if day.Equal(cur.Start) {
			if minN == 0 {
				next.End = day
			} else if !required {
				next = ui.DateRange{}
			}
		} else if day.Before(cur.Start) {
			next = ui.DateRange{Start: day, End: cur.Start}
		} else {
			next.End = day
		}
	case day.Equal(cur.Start) || day.Equal(cur.End):
		next = rangeFrom(day)
	case day.Before(cur.Start):
		next.Start = day
	default:
		next.End = day
	}
	if !next.Start.IsZero() && !next.End.IsZero() {
		nights := mcRefRangeNights(next.Start, next.End)
		if nights < minN || (maxN > 0 && nights > maxN) {
			return ui.DateRange{Start: day}
		}
		if excludeDisabled && disabled != nil {
			for at := next.Start; !at.After(next.End); at = at.AddDate(0, 0, 1) {
				if disabled(at) {
					return ui.DateRange{Start: day}
				}
			}
		}
	}
	return next
}

func TestCalendarRangeExhaustHomun(t *testing.T) {
	// 2 * 2 * 2 * 2 * 2 * 8 = 256 total cases (<= 1024).
	disabledDay := time.Date(2024, time.February, 15, 0, 0, 0, 0, time.UTC)
	isDisabled := func(d time.Time) bool { return d.Equal(disabledDay) }
	minNightsOpts := [...]int{0, 2}
	maxNightsOpts := [...]int{0, 4}
	clickSeqs := [...][2]int{
		{10, 10}, // same day
		{10, 11}, // 1 night (below min=2)
		{10, 13}, // 3 nights (valid)
		{13, 10}, // reverse order
		{10, 16}, // 6 nights (above max=4)
		{14, 16}, // crosses disabled 15
		{16, 14}, // reverse crossing disabled 15
		{15, 18}, // starts on disabled 15
	}
	val := ggui.State(ui.DateRange{})
	c := ui.CalendarRange(val).
		Location(time.UTC).
		CaptionDropdown(true).
		DropdownYears(2024, 2024).
		Bounds(time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC)).
		DisabledDate(isDisabled)
	p := ggui.NewProbe(mcWrap(c), ggui.Sz(320, 360))
	defer p.Close()
	p.Frame()
	if mn, ok := p.Semantics().Find(ggui.RoleSelect, "Month"); ok {
		p.PerformAction(mn.ID, ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "Feb"})
	}
	if yn, ok := p.Semantics().Find(ggui.RoleSelect, "Year"); ok {
		p.PerformAction(yn.ID, ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "2024"})
	}
	p.Frame()
	// Cache day cell centers once since Feb 2024 layout stays fixed across clicks.
	dayCenters := map[int]ggui.Point{}
	for _, day := range []int{10, 11, 13, 14, 15, 16, 18} {
		date := fmt.Sprintf("2024-02-%02d", day)
		n, ok := p.Semantics().Find(ggui.RoleOption, date)
		if !ok {
			t.Fatalf("missing day %s", date)
		}
		dayCenters[day] = n.Rect.Center()
	}
	homun.Exhaust(t, func(t *homun.T) {
		required := t.Draw("required", gen.Bool())
		resetOnSelect := t.Draw("resetOnSelect", gen.Bool())
		excludeDisabled := t.Draw("excludeDisabled", gen.Bool())
		minN := minNightsOpts[t.Draw("minNights", gen.IntRange(0, 1))]
		maxN := maxNightsOpts[t.Draw("maxNights", gen.IntRange(0, 1))]
		seq := clickSeqs[t.Draw("seq", gen.IntRange(0, len(clickSeqs)-1))]

		wasEmpty := reactive.Peek(val).Start.IsZero()
		c = c.Required(required).ResetOnSelect(resetOnSelect).ExcludeDisabled(excludeDisabled).RangeNights(minN, maxN)
		if !wasEmpty {
			p.Set(val, ui.DateRange{})
			p.Frame()
			if mn, ok := p.Semantics().Find(ggui.RoleSelect, "Month"); ok && mn.Value != "Feb" {
				p.PerformAction(mn.ID, ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "Feb"})
				if yn, ok := p.Semantics().Find(ggui.RoleSelect, "Year"); ok && yn.Value != "2024" {
					p.PerformAction(yn.ID, ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "2024"})
				}
				p.Frame()
			} else if yn, ok := p.Semantics().Find(ggui.RoleSelect, "Year"); ok && yn.Value != "2024" {
				p.PerformAction(yn.ID, ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "2024"})
				p.Frame()
			}
		}

		want := ui.DateRange{}
		for _, day := range seq {
			d := time.Date(2024, time.February, day, 0, 0, 0, 0, time.UTC)
			p.Click(dayCenters[day])
			p.Frame()
			want = mcRefRangeStep(want, d, required, resetOnSelect, excludeDisabled, minN, maxN, isDisabled)
			got := reactive.Peek(val)
			if !got.Start.Equal(want.Start) || !got.End.Equal(want.End) {
				t.Fatal(homun.WithFailureID("ui_mc:range_exhaust_mismatch", fmt.Errorf("req=%v reset=%v excl=%v min=%d max=%d seq=%v day=%d: got=%v want=%v", required, resetOnSelect, excludeDisabled, minN, maxN, seq, day, got, want)))
			}
			if !got.Start.IsZero() && !got.End.IsZero() && got.End.Before(got.Start) {
				t.Fatal(homun.WithFailureID("ui_mc:range_inverted", fmt.Errorf("inverted range %v", got)))
			}
		}
		t.CoverBool("reverse_seq", 10, 50, seq[1] < seq[0])
		t.CoverBool("cross_disabled", 10, 50, seq[0] == 14 || seq[1] == 14)
	})
}

// ============================================================================
// Suite 5: Calendar midnight-DST & timezone safety check
// ============================================================================

type mcDSTCase struct {
	zone string
	y    int
	m    time.Month
	d    int
}

var mcDSTZones = []mcDSTCase{
	{zone: "UTC", y: 2024, m: time.March, d: 10},
	{zone: "America/New_York", y: 2024, m: time.March, d: 10},
	{zone: "America/New_York", y: 2024, m: time.November, d: 3},
	{zone: "Europe/Berlin", y: 2024, m: time.March, d: 31},
	{zone: "Asia/Seoul", y: 2024, m: time.March, d: 10},
	// Zones where spring-forward occurs at 00:00 local midnight.
	{zone: "America/Havana", y: 2024, m: time.March, d: 10},
	{zone: "America/Santiago", y: 2024, m: time.September, d: 8},
	{zone: "America/Sao_Paulo", y: 2018, m: time.November, d: 4},
	{zone: "America/Asuncion", y: 2024, m: time.October, d: 6},
}

func mcCheckMidnightDST(t *homun.T) {
	idx := t.Draw("zoneIdx", gen.IntRange(0, len(mcDSTZones)-1))
	dayOff := t.Draw("dayOff", gen.IntRange(-2, 2))
	endOff := t.Draw("endOff", gen.IntRange(1, 5))
	tc := mcDSTZones[idx]
	loc, err := time.LoadLocation(tc.zone)
	t.Assume(err == nil)

	start := time.Date(tc.y, tc.m, tc.d+dayOff, 12, 0, 0, 0, loc)
	startCivil := fmt.Sprintf("%04d-%02d-%02d", start.Year(), start.Month(), start.Day())
	end := time.Date(start.Year(), start.Month(), start.Day()+endOff, 12, 0, 0, 0, loc)
	endCivil := fmt.Sprintf("%04d-%02d-%02d", end.Year(), end.Month(), end.Day())

	// Single mode: idempotent civil date selection across DST boundary.
	single := ggui.State(start)
	c := ui.Calendar(single).Location(loc).WeekStartsOn(time.Sunday)
	p := ggui.NewProbe(mcWrap(c), ggui.Sz(320, 360))
	defer p.Close()
	p.Frame()

	// Ensure no duplicate RoleOption day labels exist in the rendered grid.
	seen := map[string]int{}
	for _, n := range p.Semantics().Nodes(ggui.RoleOption) {
		seen[n.Name]++
		if seen[n.Name] > 1 {
			t.Fatal(homun.WithFailureID("ui_mc:dst_dup_day", fmt.Errorf("zone=%s start=%s: duplicate day cell %q in grid", tc.zone, startCivil, n.Name)))
		}
	}
	if !mcClickDate(p, startCivil) {
		t.Fatal(homun.WithFailureID("ui_mc:dst_start_missing", fmt.Errorf("zone=%s: start civil day %s missing from grid", tc.zone, startCivil)))
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	nextWant := time.Date(start.Year(), start.Month(), start.Day()+1, 12, 0, 0, 0, loc).Format(time.DateOnly)
	if got := reactive.Peek(single).Format(time.DateOnly); got != nextWant {
		t.Fatal(homun.WithFailureID("ui_mc:dst_arrow_right", fmt.Errorf("zone=%s start=%s: ArrowRight+Enter landed on %s want %s (raw=%v)", tc.zone, startCivil, got, nextWant, reactive.Peek(single))))
	}

	// Range mode with ExcludeDisabled + RangeNights(endOff, endOff): must not hang or miscount civil nights.
	rv := ggui.State(ui.DateRange{Start: start})
	rc := ui.CalendarRange(rv).Location(loc).RangeNights(endOff, endOff).ExcludeDisabled(true)
	rp := ggui.NewProbe(mcWrap(rc), ggui.Sz(320, 360))
	defer rp.Close()
	rp.Frame()
	if !mcClickDate(rp, endCivil) {
		// endCivil may be in next month; skip clicking across months in this quick check.
		t.CoverOneOf("dst_zone", 2, tc.zone, "UTC", "America/New_York", "Europe/Berlin", "Asia/Seoul", "America/Havana", "America/Santiago", "America/Sao_Paulo", "America/Asuncion")
		return
	}
	got := reactive.Peek(rv)
	if got.End.IsZero() {
		t.Fatal(homun.WithFailureID("ui_mc:dst_range_nights", fmt.Errorf("zone=%s start=%s end=%s nights=%d: range rejected (got=%v)", tc.zone, startCivil, endCivil, endOff, got)))
	}
	if got.Start.Format(time.DateOnly) != startCivil || got.End.Format(time.DateOnly) != endCivil {
		t.Fatal(homun.WithFailureID("ui_mc:dst_range_shift", fmt.Errorf("zone=%s: got [%s, %s] want [%s, %s]", tc.zone, got.Start.Format(time.DateOnly), got.End.Format(time.DateOnly), startCivil, endCivil)))
	}
	t.CoverOneOf("dst_zone", 2, tc.zone, "UTC", "America/New_York", "Europe/Berlin", "Asia/Seoul", "America/Havana", "America/Santiago", "America/Sao_Paulo", "America/Asuncion")
}

func TestCalendarMidnightDSTHomun(t *testing.T) {
	homun.Check(t, mcCheckMidnightDST,
		homun.WithPropID("ui_mc_calendar_dst"),
		homun.WithChecks(60),
	)
}

// ============================================================================
// Suite 6: Stateful Calendar / DatePicker / DateRangePicker under Probe.Strict
// ============================================================================

type mcCalPickerModel struct {
	mode        int // 0=DatePicker, 1=DateRangePicker, 2=CalendarMultiple
	open        bool
	disabled    bool
	months      int // 1 or 2
	dropdown    bool
	rtl         bool
	rev         int
	singleVal   time.Time
	rangeVal    ui.DateRange
	multiVal    []time.Time
	changes     int
	browsedYear int
	browsedMon  time.Month

	// coverage flags
	pickedClosedSingle bool
	pickedKeptRange    bool
	rebuiltOpen        bool
	rebuiltClosed      bool
	escapedFocus       bool
	disabledWhileOpen  bool
	usedDropdown       bool
	usedMultiMonth     bool
	usedReverseRange   bool
}

func newMCCalPickerModel(mode int) mcCalPickerModel {
	base := time.Date(2024, time.February, 14, 0, 0, 0, 0, time.UTC)
	m := mcCalPickerModel{
		mode:        mode,
		months:      1,
		browsedYear: 2024,
		browsedMon:  time.February,
	}
	switch mode {
	case 0:
		m.singleVal = base
	case 1:
		m.months = 2
		m.rangeVal = ui.DateRange{Start: base, End: base}
	case 2:
		m.multiVal = []time.Time{base}
	}
	return m
}

type mcCalPickerSUT struct {
	p           *ggui.Probe
	mode        int
	singleState *ggui.StateValue[time.Time]
	rangeState  *ggui.StateValue[ui.DateRange]
	multiState  *ggui.StateValue[[]time.Time]
	disabled    *ggui.StateValue[bool]
	dropdown    *ggui.StateValue[bool]
	months      *ggui.StateValue[int]
	rtl         *ggui.StateValue[bool]
	rev         *ggui.StateValue[int]
	picker      *ui.DatePickerWidget
	rangePicker *ui.DateRangePickerWidget
	cal         *ui.CalendarWidget
	changes     int
}

func newMCCalPickerSUT(mode int) *mcCalPickerSUT {
	return newMCCalPickerSUTWithStrict(mode, true)
}

func newMCCalPickerSUTWithStrict(mode int, strict bool) *mcCalPickerSUT {
	base := time.Date(2024, time.February, 14, 0, 0, 0, 0, time.UTC)
	s := &mcCalPickerSUT{
		mode:        mode,
		singleState: ggui.State(base),
		rangeState:  ggui.State(ui.DateRange{Start: base, End: base}),
		multiState:  ggui.State([]time.Time{base}),
		disabled:    ggui.State(false),
		dropdown:    ggui.State(false),
		months:      ggui.State(pickInt(mode == 1, 2, 1)),
		rtl:         ggui.State(false),
		rev:         ggui.State(0),
	}
	s.p = ggui.ProbeBuilder(func() ggui.Widget {
		return mcWrap(ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(s.rev)
			dd := reactive.Peek(s.dropdown)
			ms := reactive.Peek(s.months)
			rtl := reactive.Peek(s.rtl)
			var main ggui.Widget
			switch s.mode {
			case 0:
				d := ui.DatePicker(s.singleState).Name("Due").Key("mc-dp").BindDisabled(s.disabled).OnChange(func(time.Time) { s.changes++ })
				d.Calendar().Location(time.UTC).Months(ms).CaptionDropdown(dd).DropdownYears(2020, 2030)
				s.picker = d
				s.cal = d.Calendar()
				main = d
			case 1:
				d := ui.DateRangePicker(s.rangeState).Name("Stay").Key("mc-drp").BindDisabled(s.disabled).OnRangeChange(func(ui.DateRange) { s.changes++ })
				d.Calendar().Location(time.UTC).Months(ms).CaptionDropdown(dd).DropdownYears(2020, 2030)
				s.rangePicker = d
				s.cal = d.Calendar()
				main = d
			default:
				c := ui.CalendarMultiple(s.multiState).Name("Days").Key("mc-cal").Location(time.UTC).Months(ms).CaptionDropdown(dd).DropdownYears(2020, 2030).BindDisabled(s.disabled).OnMultipleChange(func([]time.Time) { s.changes++ })
				s.cal = c
				main = c
			}
			outside := ui.Button("Outside", nil)
			root := widget.Column(main, widget.EmptyBox().Height(40), outside).Gap(8)
			if rtl {
				return ggui.Directionality(ggui.DirRTL, root)
			}
			return root
		}))
	}, ggui.Sz(640, 520))
	if strict {
		s.p.Strict()
	}
	s.p.Frame()
	return s
}

func pickInt(cond bool, a, b int) int {
	if cond {
		return a
	}
	return b
}

func (s *mcCalPickerSUT) isOpen() bool {
	switch s.mode {
	case 0:
		return s.picker.Popup().IsOpen()
	case 1:
		return s.rangePicker.Popup().IsOpen()
	default:
		return true
	}
}

func (s *mcCalPickerSUT) triggerName() string {
	if s.mode == 1 {
		return "Stay"
	}
	return "Due"
}

func checkMCCalPickerInvariant(s *mcCalPickerSUT, m mcCalPickerModel) error {
	if m.mode < 2 && s.isOpen() != m.open {
		return homun.WithFailureID("ui_mc:picker_open_mismatch", fmt.Errorf("mode=%d open=%v want %v", m.mode, s.isOpen(), m.open))
	}
	if s.changes != m.changes {
		return homun.WithFailureID("ui_mc:picker_changes_mismatch", fmt.Errorf("mode=%d changes=%d want %d", m.mode, s.changes, m.changes))
	}
	sem := s.p.Semantics()
	// When multiple months are rendered, each civil date must be described at most once.
	if m.mode == 2 || m.open {
		seen := map[string]int{}
		for _, n := range sem.Nodes(ggui.RoleOption) {
			seen[n.Name]++
			if seen[n.Name] > 1 {
				return homun.WithFailureID("ui_mc:cal_dup_date", fmt.Errorf("mode=%d months=%d duplicate date %q", m.mode, m.months, n.Name))
			}
		}
		if m.mode == 1 && !m.rangeVal.Start.IsZero() && !m.rangeVal.End.IsZero() && m.rangeVal.End.Before(m.rangeVal.Start) {
			return homun.WithFailureID("ui_mc:picker_range_inverted", fmt.Errorf("inverted range %v", m.rangeVal))
		}
	}
	if m.mode == 2 {
		got := reactive.Peek(s.multiState)
		for i := 1; i < len(got); i++ {
			if !got[i-1].Before(got[i]) {
				return homun.WithFailureID("ui_mc:multi_unsorted", fmt.Errorf("multiple dates not strictly sorted: %v", got))
			}
		}
	}
	return nil
}

func mcCalPickerActions(allowRebuild bool) []stateful.ActionSpec[*mcCalPickerSUT, mcCalPickerModel] {
	actions := []stateful.ActionSpec[*mcCalPickerSUT, mcCalPickerModel]{
		stateful.NoArgRule("OpenPicker", 5,
			func(s *mcCalPickerSUT) struct{} {
				s.p.Tap(s.triggerName())
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcCalPickerModel, _ struct{}) error {
				if m.disabled {
					return nil
				}
				m.open = !m.open
				return nil
			},
			stateful.WithNoArgPre(func(m mcCalPickerModel) bool { return m.mode < 2 && !m.disabled }),
		),

		stateful.NoArgRuleErr("EscapeClose", 4,
			func(s *mcCalPickerSUT) (struct{}, error) {
				s.p.Type(ggui.Mods{}, ggui.KeyEscape)
				s.p.Frame()
				return struct{}{}, mcAssertFocused(s.p, ggui.RoleButton, s.triggerName())
			},
			func(m *mcCalPickerModel, _ struct{}, err error) error {
				if err != nil {
					return err
				}
				m.open = false
				m.escapedFocus = true
				return nil
			},
			stateful.WithNoArgPre(func(m mcCalPickerModel) bool { return m.mode < 2 && m.open && !m.disabled }),
		),

		stateful.NoArgRule("OutsideClick", 3,
			func(s *mcCalPickerSUT) struct{} {
				s.p.Click(ggui.Pt(620, 500))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcCalPickerModel, _ struct{}) error {
				if m.mode < 2 {
					m.open = false
				}
				return nil
			},
			stateful.WithNoArgPre(func(m mcCalPickerModel) bool { return m.mode < 2 && m.open }),
		),

		stateful.StaticRule("PickDay", 6, gen.IntRange(1, 29),
			func(s *mcCalPickerSUT, day int) struct{} {
				// Pick the first visible month's matching day.
				for _, n := range s.p.Semantics().Nodes(ggui.RoleOption) {
					d, err := time.Parse(time.DateOnly, n.Name)
					if err == nil && d.Day() == day && !n.Disabled {
						s.p.Click(n.Rect.Center())
						s.p.Frame()
						return struct{}{}
					}
				}
				return struct{}{}
			},
			func(m *mcCalPickerModel, day int, _ struct{}) error {
				picked := time.Date(m.browsedYear, m.browsedMon, day, 0, 0, 0, 0, time.UTC)
				// Match whichever visible day was clicked (best-effort when month navigated).
				switch m.mode {
				case 0:
					if !picked.Equal(m.singleVal) {
						m.singleVal = picked
						m.changes++
					}
					m.open = false
					m.pickedClosedSingle = true
				case 1:
					if !m.rangeVal.Start.IsZero() && picked.Before(m.rangeVal.Start) {
						m.usedReverseRange = true
					}
					next := mcRefRangeStep(m.rangeVal, picked, false, false, false, 0, 0, nil)
					if !next.Start.Equal(m.rangeVal.Start) || !next.End.Equal(m.rangeVal.End) {
						m.rangeVal = next
						m.changes++
					}
					m.pickedKeptRange = true
				case 2:
					i := slices.IndexFunc(m.multiVal, func(t time.Time) bool { return t.Equal(picked) })
					if i >= 0 {
						m.multiVal = slices.Delete(m.multiVal, i, i+1)
					} else {
						m.multiVal = append(m.multiVal, picked)
						slices.SortFunc(m.multiVal, func(a, b time.Time) int { return a.Compare(b) })
					}
					m.changes++
				}
				return nil
			},
			stateful.RuleOpts[mcCalPickerModel, int]{
				Pre: func(m mcCalPickerModel, _ int) bool { return !m.disabled && (m.mode == 2 || m.open) },
			},
		),

		stateful.StaticRule("MoveMonthBtn", 4, gen.Bool(),
			func(s *mcCalPickerSUT, next bool) struct{} {
				name := "Previous month"
				if next {
					name = "Next month"
				}
				s.p.Tap(name)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcCalPickerModel, next bool, _ struct{}) error {
				delta := -1
				if next {
					delta = 1
				}
				d := time.Date(m.browsedYear, m.browsedMon, 1, 0, 0, 0, 0, time.UTC).AddDate(0, delta, 0)
				m.browsedYear, m.browsedMon = d.Year(), d.Month()
				return nil
			},
			stateful.RuleOpts[mcCalPickerModel, bool]{
				Pre: func(m mcCalPickerModel, _ bool) bool { return !m.disabled && (m.mode == 2 || m.open) },
			},
		),

		stateful.NoArgRule("ToggleDropdown", 3,
			func(s *mcCalPickerSUT) struct{} {
				next := !reactive.Peek(s.dropdown)
				s.p.Set(s.dropdown, next)
				s.cal = s.cal.CaptionDropdown(next)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcCalPickerModel, _ struct{}) error {
				m.dropdown = !m.dropdown
				if m.dropdown {
					m.usedDropdown = true
				}
				return nil
			},
		),

		stateful.NoArgRule("ToggleMonths", 3,
			func(s *mcCalPickerSUT) struct{} {
				next := 1
				if reactive.Peek(s.months) == 1 {
					next = 2
				}
				s.p.Set(s.months, next)
				s.cal = s.cal.Months(next)
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcCalPickerModel, _ struct{}) error {
				if m.months == 1 {
					m.months = 2
					m.usedMultiMonth = true
				} else {
					m.months = 1
				}
				return nil
			},
		),

		stateful.NoArgRule("ToggleDisabled", 2,
			func(s *mcCalPickerSUT) struct{} {
				s.p.Set(s.disabled, !reactive.Peek(s.disabled))
				s.p.Frame()
				return struct{}{}
			},
			func(m *mcCalPickerModel, _ struct{}) error {
				m.disabled = !m.disabled
				if m.disabled && m.mode < 2 && m.open {
					m.disabledWhileOpen = true
					m.open = false
				}
				return nil
			},
		),
	}
	if allowRebuild {
		actions = append(actions,
			stateful.NoArgRule("ToggleRTL", 2,
				func(s *mcCalPickerSUT) struct{} {
					s.p.Set(s.rtl, !reactive.Peek(s.rtl))
					s.p.Set(s.rev, reactive.Peek(s.rev)+1)
					s.p.Frame()
					s.p.Frame()
					return struct{}{}
				},
				func(m *mcCalPickerModel, _ struct{}) error {
					m.rtl = !m.rtl
					return nil
				},
			),
			stateful.NoArgRule("Rebuild", 4,
				func(s *mcCalPickerSUT) struct{} {
					s.p.Set(s.rev, reactive.Peek(s.rev)+1)
					s.p.Frame()
					s.p.Frame()
					return struct{}{}
				},
				func(m *mcCalPickerModel, _ struct{}) error {
					m.rev++
					if m.open {
						m.rebuiltOpen = true
					} else {
						m.rebuiltClosed = true
					}
					return nil
				},
			),
		)
	}
	return actions
}

func calPickerStatefulProp(t *homun.T) {
	mode := t.Draw("mode", gen.IntRange(0, 2))
	var last mcCalPickerModel
	cfg := stateful.Config[*mcCalPickerSUT, mcCalPickerModel]{
		MaxSteps:       18,
		NewSUT:         func() *mcCalPickerSUT { return newMCCalPickerSUT(mode) },
		CloseSUT:       func(s *mcCalPickerSUT) { s.p.Close() },
		NewModel:       func() mcCalPickerModel { return newMCCalPickerModel(mode) },
		Actions:        mcCalPickerActions(false),
		CheckInvariant: checkMCCalPickerInvariant,
		AfterStep: func(t *homun.T, _ *mcCalPickerSUT, m mcCalPickerModel) {
			last = m
			t.Target(float64(m.changes*3 + m.rev))
		},
	}
	stateful.Property(cfg)(t)
	t.CoverOneOf("mode", 10, mode, 0, 1, 2)
	t.Classify("used_dropdown", last.usedDropdown)
	t.Classify("used_multi_month", last.usedMultiMonth)
}

func TestCalendarDatePickerStatefulHomun(t *testing.T) {
	homun.Check(t, calPickerStatefulProp,
		homun.WithPropID(mcCalPickerPropID),
		homun.WithChecks(20),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
	)
}

func FuzzCalendarDatePickerStatefulHomun(f *testing.F) {
	homun.Fuzz(f, calPickerStatefulProp, homun.WithPropID(mcCalPickerPropID))
}

func TestCalendarDatePickerRebuildHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		mode := t.Draw("mode", gen.IntRange(0, 2))
		var last mcCalPickerModel
		cfg := stateful.Config[*mcCalPickerSUT, mcCalPickerModel]{
			MaxSteps:       16,
			NewSUT:         func() *mcCalPickerSUT { return newMCCalPickerSUTWithStrict(mode, false) },
			CloseSUT:       func(s *mcCalPickerSUT) { s.p.Close() },
			NewModel:       func() mcCalPickerModel { return newMCCalPickerModel(mode) },
			Actions:        mcCalPickerActions(true),
			CheckInvariant: checkMCCalPickerInvariant,
			AfterStep: func(t *homun.T, _ *mcCalPickerSUT, m mcCalPickerModel) {
				last = m
				t.Target(float64(m.changes*2 + m.rev))
			},
		}
		stateful.Property(cfg)(t)
		t.Classify("rebuilt_open", last.rebuiltOpen)
		t.Classify("rebuilt_closed", last.rebuiltClosed)
	}, homun.WithChecks(40), homun.WithSwarm())
}

// ============================================================================
// Suite 7: Permanent homun.Replay & deterministic regression tests
// ============================================================================

func TestCalendarMidnightDSTRegression(t *testing.T) {
	// Replay shrunk token from TestCalendarMidnightDSTHomun (America/Havana 2024-03-10).
	homun.Replay(t, "v1:d8392323:3:0e4e61aad1670da5:050000", mcCheckMidnightDST, homun.WithPropID("ui_mc_calendar_dst"))

	// Deterministic sweep across all known midnight spring-forward transitions.
	for _, tc := range mcDSTZones {
		loc, err := time.LoadLocation(tc.zone)
		if err != nil {
			continue
		}
		start := time.Date(tc.y, tc.m, tc.d, 12, 0, 0, 0, loc)
		civil := start.Format(time.DateOnly)
		val := ggui.State(start)
		c := ui.Calendar(val).Location(loc)
		p := ggui.NewProbe(mcWrap(c), ggui.Sz(320, 360))
		p.Frame()
		seen := map[string]int{}
		for _, n := range p.Semantics().Nodes(ggui.RoleOption) {
			seen[n.Name]++
			if seen[n.Name] > 1 {
				p.Close()
				t.Fatalf("zone=%s %s: duplicate day cell %q", tc.zone, civil, n.Name)
			}
		}
		if seen[civil] != 1 {
			p.Close()
			t.Fatalf("zone=%s %s: expected civil day in grid once, got %d", tc.zone, civil, seen[civil])
		}
		p.Close()
	}
}

func TestMenuFocusAndEmptyEscapeRegression(t *testing.T) {
	// Verify MenuWidget is a single Tab stop, Enter opens on first row (jumpFirst),
	// Tab past it moves to sibling, and SemTree.Focused() reports RoleMenu "File"
	// on Tab and after Escape.
	picked := ""
	menu := ui.Menu("File", ui.MenuItem("Open", func(ggui.UI) { picked = "Open" }), ui.MenuItem("Save", func(ggui.UI) { picked = "Save" }))
	after := ui.Button("After", nil)
	p := ggui.NewProbe(mcWrap(widget.Row(menu, after).Gap(8)), ggui.Sz(400, 300)).Strict()
	defer p.Close()
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Frame()
	if err := mcAssertFocused(p, ggui.RoleMenu, "File"); err != nil {
		t.Fatalf("after Tab: %v", err)
	}
	// Single Tab stop: a second Tab moves directly to "After".
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Frame()
	if err := mcAssertFocused(p, ggui.RoleButton, "After"); err != nil {
		t.Fatalf("second Tab (duplicate stop?): %v", err)
	}
	// Shift+Tab back to "File", Enter opens on "Open", Enter activates "Open".
	p.Type(ggui.Mods{Shift: true}, ggui.KeyTab)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	if !menu.Popup().IsOpen() {
		t.Fatal("Enter did not open menu")
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	if picked != "Open" || menu.Popup().IsOpen() {
		t.Fatalf("Tab+Enter+Enter picked=%q open=%v, want \"Open\" closed", picked, menu.Popup().IsOpen())
	}
	// Reopen and press Escape: focus returns to RoleMenu "File".
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Frame()
	if menu.Popup().IsOpen() {
		t.Fatal("Escape did not close menu")
	}
	if err := mcAssertFocused(p, ggui.RoleMenu, "File"); err != nil {
		t.Fatalf("after Escape: %v", err)
	}

	// Empty open menu must close on Escape directly from MenuWidget.HandleKey,
	// while Enter/Space leave it open (no row highlighted).
	empty := ui.Menu("Empty")
	ep := ggui.NewProbe(mcWrap(widget.Row(empty)), ggui.Sz(400, 300)).Strict()
	defer ep.Close()
	ep.Frame()
	ep.Tap("Empty")
	ep.Frame()
	if !empty.Popup().IsOpen() {
		t.Fatal("empty menu did not open")
	}
	ep.Type(ggui.Mods{}, ggui.KeyEnter)
	ep.Frame()
	if !empty.Popup().IsOpen() {
		t.Fatal("Enter closed empty open menu")
	}
	ep.Type(ggui.Mods{}, ggui.KeyEscape)
	ep.Frame()
	if empty.Popup().IsOpen() {
		t.Fatal("Escape did not close empty menu")
	}
}

func TestMenuSubmenuClickAndRefocusRegression(t *testing.T) {
	ran := ""
	menu := ui.Menu("File",
		ui.Submenu("Share",
			ui.MenuItem("Email", func(ggui.UI) { ran = "Email" }),
			ui.Submenu("Export",
				ui.MenuItem("PDF", func(ggui.UI) { ran = "PDF" }),
			),
		),
	)
	p := ggui.NewProbe(mcWrap(widget.Row(menu)), ggui.Sz(640, 480)).Strict()
	defer p.Close()
	p.Frame()

	// Clicking a submenu item must fire its action instead of blurring and hiding the menu.
	p.Tap("File")
	p.Tap("Share")
	p.Tap("Email")
	if ran != "Email" || menu.Popup().IsOpen() {
		t.Fatalf("submenu click ran=%q open=%v, want \"Email\" closed", ran, menu.Popup().IsOpen())
	}

	// Clicking a nested depth-2 submenu must refocus popupKeys so Left closes Export only.
	p.Tap("File")
	p.Tap("Share")
	p.Tap("Export")
	if _, ok := p.Semantics().Find(ggui.RoleMenuItem, "PDF"); !ok {
		t.Fatal("Export submenu did not open")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowLeft)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleMenuItem, "PDF"); ok {
		t.Fatal("Left after clicking Export did not close Export submenu")
	}
	if _, ok := p.Semantics().Find(ggui.RoleMenuItem, "Email"); !ok {
		t.Fatal("Left after clicking Export closed parent Share submenu")
	}
	// Closing Export with Left also gives highlight ownership to keyboard so Enter reopens Export.
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleMenuItem, "PDF"); !ok {
		t.Fatal("Enter after Left did not reopen Export submenu")
	}
}

func TestMenubarClickSwitchKeepsFocusRegression(t *testing.T) {
	bar := ui.Menubar(
		ui.Menu("File", ui.MenuItem("New", nil)),
		ui.Menu("Edit", ui.MenuItem("Undo", nil)),
		ui.Menu("View", ui.MenuItem("Zoom", nil)),
	).Name("Main bar")
	p := ggui.NewProbe(mcWrap(widget.Padding(bar, 20)), ggui.Sz(480, 300)).Strict()
	defer p.Close()
	p.Frame()
	p.Tap("File")
	p.Tap("Edit")
	if !bar.Popup().IsOpen() {
		t.Fatal("clicking Edit while File was open closed the menubar")
	}
	if _, ok := p.Semantics().Find(ggui.RoleMenuItem, "Undo"); !ok {
		t.Fatal("Edit menu items not shown after clicking Edit")
	}
	// Keyboard focus must remain on the menubar so ArrowRight switches to View.
	p.Type(ggui.Mods{}, ggui.KeyArrowRight)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleMenuItem, "Zoom"); !ok {
		t.Fatal("ArrowRight after clicking Edit did not switch to View")
	}
}

func TestMenuRebuildPreservesHighlightRegression(t *testing.T) {
	rev := ggui.State(0)
	ran := ""
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return mcWrap(ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(rev)
			m := ui.Menu("File",
				ui.MenuItem("Alpha", func(ggui.UI) { ran = "Alpha" }),
				ui.MenuItem("Beta", func(ggui.UI) { ran = "Beta" }),
			)
			m.Trigger().Key("keep-cur-trigger")
			m.Popup().Key("keep-cur-popup")
			return m
		}))
	}, ggui.Sz(320, 300))
	defer p.Close()
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyEnter)
	p.Frame()
	p.Set(rev, 1)
	p.Frame()
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	if ran != "Alpha" {
		t.Fatalf("after rebuild while open, Enter ran %q, want \"Alpha\"", ran)
	}
}

func TestMenuContextDescribeAfterAdoptRegression(t *testing.T) {
	// Verify ContextMenuWidget.Paint calls HitKey (Adopt) before Describe so
	// rebuilding an open nested ContextMenu passes Probe.Strict semantics check.
	rev := ggui.State(0)
	var inner *ui.ContextMenuWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return mcWrap(ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(rev)
			inner = ui.ContextMenu(
				widget.Box(widget.Text("Inner Row")).Size(120, 32),
				ui.MenuItem("Open Row", nil),
			).Name("Row menu")
			inner.Key("row-ctx")
			outer := ui.ContextMenu(
				widget.Box(inner).Size(200, 120),
				ui.MenuItem("Copy", nil),
			).Name("Canvas menu")
			outer.Key("canvas-ctx")
			return outer
		}))
	}, ggui.Sz(400, 300)).Strict()
	defer p.Close()
	p.Frame()
	row, ok := p.FindRole(ggui.RoleMenu, "Row menu")
	if !ok {
		t.Fatal("Row menu not found")
	}
	p.ClickButton(row.Center(), ggui.MouseButtonRight)
	p.Frame()
	p.Set(rev, 1)
	p.Frame()
	if !inner.Popup().IsOpen() {
		t.Fatal("rebuilt inner ContextMenu closed")
	}
}

func TestMenubarAdoptAndDisabledConsumesKeyRegression(t *testing.T) {
	rev := ggui.State(0)
	var bar *ui.MenubarWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return mcWrap(ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(rev)
			bar = ui.Menubar(
				ui.Menu("File", ui.MenuItem("New", nil)),
				ui.Menu("Edit", ui.MenuItem("Undo", nil)),
			).Name("Main bar")
			bar.Key("main-bar")
			return widget.Padding(bar, 20)
		}))
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	p.Tap("File")
	p.Frame()
	// Switching directly to Edit via click must keep Edit open instead of closing
	// it on the synthesized PointerMove + PointerDown pair.
	p.Tap("Edit")
	p.Frame()
	if !bar.Popup().IsOpen() {
		t.Fatal("clicking Edit while File was open immediately closed the menubar")
	}
	before := bar.Popup().Rect()
	p.Set(rev, 1)
	p.Frame()
	p.Frame()
	after := bar.Popup().Rect()
	if !bar.Popup().IsOpen() {
		t.Fatal("rebuilt menubar closed")
	}
	if after.Origin.X < before.Origin.X-2 || after.Origin.X > before.Origin.X+2 || after.Origin.Y < 20 {
		t.Fatalf("rebuilt menubar popup jumped from %v to %v", before, after)
	}
}

func TestCalendarAdoptInvalidatesRegression(t *testing.T) {
	val := ggui.State(time.Date(2024, time.February, 14, 0, 0, 0, 0, time.UTC))
	rev := ggui.State(0)
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return mcWrap(ggui.Reactive(func() ggui.Widget {
			_ = reactive.Get(rev)
			c := ui.Calendar(val).Location(time.UTC).CaptionDropdown(true).DropdownYears(2020, 2030)
			c.Key("cal-adopt")
			return c
		}))
	}, ggui.Sz(320, 360))
	defer p.Close()
	p.Frame()
	p.Tap("Previous month")
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleOption, "2024-01-15"); !ok {
		t.Fatal("Previous month did not show Jan 2024")
	}
	p.Set(rev, 1)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleOption, "2024-01-15"); !ok {
		t.Fatal("rebuilt Calendar lost Jan 2024")
	}
}

func TestMenuShrinkClampAndMenubarInertRegression(t *testing.T) {
	// Menu.Adopt clamps m.current when items shrink while open.
	extra := ggui.State(true)
	ran := ""
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return mcWrap(ggui.Reactive(func() ggui.Widget {
			entries := []ui.MenuEntry{
				ui.MenuItem("First", func(ggui.UI) { ran = "First" }),
			}
			if reactive.Get(extra) {
				entries = append(entries, ui.MenuItem("Second", func(ggui.UI) { ran = "Second" }))
			}
			m := ui.Menu("File", entries...)
			m.Trigger().Key("clamp-trigger")
			m.Popup().Key("clamp-popup")
			return m
		}))
	}, ggui.Sz(320, 300))
	defer p.Close()
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyEnter, ggui.KeyArrowDown)
	p.Frame()
	p.Set(extra, false)
	p.Frame()
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	if ran != "" {
		t.Fatalf("after shrinking past highlighted row, Enter ran %q, want nothing", ran)
	}
}

func TestMenuClickUpdatesCurrentAfterReopenAtSamePointerPos(t *testing.T) {
	// Clicking a keep-open row at the exact same pointer coordinate after
	// closing and reopening by keyboard must move the active highlight to the
	// clicked row so a subsequent Enter activates it instead of the first row.
	grid := ggui.State(false)
	alphaCount := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		m := ui.Menu("File",
			ui.MenuItem("Alpha", func(ggui.UI) { alphaCount++ }),
			ui.MenuCheck("Grid", grid),
		)
		m.Trigger().Key("reopen-trigger")
		m.Popup().Key("reopen-popup")
		return mcWrap(widget.Column(m))
	}, ggui.Sz(320, 300))
	defer p.Close()
	p.Frame()

	// 1. Open by pointer, click Grid (records pointer pos), close via trigger.
	p.Tap("File")
	p.Frame()
	p.Tap("Grid")
	p.Frame()
	p.Tap("File")
	p.Frame()

	// 2. Reopen via keyboard (highlights Alpha), then click Grid at the same pos.
	for range 4 {
		if f, ok := p.Semantics().Focused(); ok && f.Role == ggui.RoleMenu && f.Name == "File" {
			break
		}
		p.Type(ggui.Mods{}, ggui.KeyTab)
		p.Frame()
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	p.Tap("Grid")
	p.Frame()

	// 3. Pressing Enter must activate Grid (staying open), not Alpha.
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	p.Frame()
	if alphaCount != 0 {
		t.Fatalf("Enter activated Alpha (%d times) instead of clicked Grid row", alphaCount)
	}
	if _, ok := p.Semantics().Find(ggui.RoleMenuItem, "Grid"); !ok {
		t.Fatal("menu closed after pressing Enter on clicked KeepOpen Grid row")
	}
	if !reactive.Peek(grid) {
		t.Fatal("Grid = false after 3 toggles, want true")
	}
}
