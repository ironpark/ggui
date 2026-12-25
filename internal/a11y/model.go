// Package a11y is ggui's accessibility vocabulary: the terms a widget
// describes itself in and the frozen tree one frame publishes. The bridges
// that hand that tree to the platform's own accessibility API live in
// internal/platform/a11ybridge, so this package is plain Go on every platform.
//
// Most programs never import it. The ggui package re-exports every name
// here -- Node, Role, Action and the rest are the same types under the same
// names there -- and sets the whole thing going from Config.Accessibility.
// Import it to read a field list, or to build a tree by hand.
//
// Point, Rect and Size are re-exported from layout for the same reason, so
// that a bridge writes them under one name throughout.
//
// It is a package of its own because the bridges must read everything a
// widget published, and a bridge cannot import the package that runs it.
// Defining the vocabulary here, below both, is what keeps one definition of
// Node rather than a copy that silently falls behind.
package a11y

import (
	"reflect"
	"sort"
	"strings"

	"github.com/ironpark/ggui/layout"
)

// The geometry a node is measured in.
type (
	Point = layout.Point
	Rect  = layout.Rect
	Size  = layout.Size
)

// Pt returns the Point at (x, y). A generic function cannot be aliased, so
// the three geometry constructors are one-line forwards rather than names.
func Pt[T layout.Number](x, y T) Point { return layout.Pt(x, y) }

// Sz returns the Size w by h.
func Sz[T layout.Number](w, h T) Size { return layout.Sz(w, h) }

// Rct returns the Rect at origin with size.
func Rct(origin Point, size Size) Rect { return layout.Rct(origin, size) }

// Role says what kind of element a node or region is. The ui package fills
// it in; Probe.Find, the inspector and the semantics tree read it. The
// control roles name things the user acts on, the rest name content and
// structure a screen reader still has to read out.
type Role string

const (
	RoleButton     Role = "button"
	RoleCheckbox   Role = "checkbox"
	RoleRadio      Role = "radio"
	RoleSwitch     Role = "switch"
	RoleSlider     Role = "slider"
	RoleTextField  Role = "textfield"
	RoleSelect     Role = "select"
	RoleOption     Role = "option"
	RoleMenu       Role = "menu"
	RoleMenuItem   Role = "menuitem"
	RoleTab        Role = "tab"
	RoleTabs       Role = "tabs"
	RoleDisclosure Role = "disclosure"
	RoleDialog     Role = "dialog"
	RoleRow        Role = "row"
	RoleAccordion  Role = "accordion"
	RoleCombobox   Role = "combobox"
	RoleSeparator  Role = "separator"
	RoleSpinButton Role = "spinbutton" // a number field with steppers
	RoleTreeItem   Role = "treeitem"   // a row of a tree; Level is its depth

	// Content and structure: these describe what is on screen rather than
	// what takes input, so they live in the semantics tree alone and never
	// register a hit region.
	RoleText     Role = "text"
	RoleHeading  Role = "heading"
	RoleImage    Role = "image"
	RoleList     Role = "list"
	RoleListItem Role = "listitem"
	RoleGroup    Role = "group"
	RoleProgress Role = "progress"
	RoleLink     Role = "link"
	RoleToolbar  Role = "toolbar"
	RoleStatus   Role = "status"
	RoleWindow   Role = "window"
	RoleTable    Role = "table"        // rows of cells under column headings
	RoleTree     Role = "tree"         // tree items nested by Level
	RoleCell     Role = "cell"         // one cell of a table row
	RoleHeader   Role = "columnheader" // one column heading of a table
)

// Tristate is a checkbox's state: on, off, or the mixed state a parent
// checkbox shows when only some of its children are ticked. The zero value
// says the node has no checked state at all, which is what every node that
// is not a checkbox, radio or switch reports.
type Tristate uint8

const (
	TriNone  Tristate = iota // not checkable
	TriOff                   // checkable and not checked
	TriOn                    // checked
	TriMixed                 // partially checked
)

// Tri returns TriOn for true and TriOff for false, for a control whose
// checked state is a plain bool.
func Tri(v bool) Tristate {
	if v {
		return TriOn
	}
	return TriOff
}

// Expansion is whether a node expands, and if it does whether it is open:
// a disclosure, an accordion section, a combobox. The zero value says the
// node does not expand at all, which is not the same as being expandable
// and closed. It is a value rather than a pointer to a bool so that
// describing a node allocates nothing and no two nodes can share one.
type Expansion uint8

const (
	ExpandNone   Expansion = iota // does not expand
	ExpandClosed                  // expandable and closed
	ExpandOpen                    // expandable and open
)

// Expandable returns ExpandOpen for true and ExpandClosed for false, for
// Node.Expanded of a control whose open state is a plain bool.
func Expandable(open bool) Expansion {
	if open {
		return ExpandOpen
	}
	return ExpandClosed
}

// Expandable reports whether the node expands at all.
func (e Expansion) Expandable() bool { return e != ExpandNone }

// Open reports whether the node is expandable and open.
func (e Expansion) Open() bool { return e == ExpandOpen }

// ActionSet is the set of actions a node accepts, as a bitset. A node
// advertises what it supports so an assistive technology can offer it; see
// Actor for the side that performs them.
type ActionSet uint32

const (
	ActionPress          ActionSet = 1 << iota // activate: a button, a menu item, a checkbox
	ActionIncrement                            // raise a slider or stepper by one step
	ActionDecrement                            // lower it by one step
	ActionSetValue                             // replace the value outright: a text field, a slider
	ActionExpand                               // open a disclosure, accordion or combobox
	ActionCollapse                             // close one
	ActionSelect                               // make this the chosen tab, option or row
	ActionFocus                                // move keyboard focus here
	ActionScrollIntoView                       // bring the node into view
	ActionSetSelection                         // move the caret or the selection in a text field
)

// Has reports whether every action in b is in a.
func (a ActionSet) Has(b ActionSet) bool { return a&b == b }

// String returns a human-readable list of the actions in a.
func (a ActionSet) String() string {
	if a == 0 {
		return "none"
	}
	names := []struct {
		bit  ActionSet
		name string
	}{
		{ActionPress, "press"},
		{ActionIncrement, "increment"},
		{ActionDecrement, "decrement"},
		{ActionSetValue, "set-value"},
		{ActionExpand, "expand"},
		{ActionCollapse, "collapse"},
		{ActionSelect, "select"},
		{ActionFocus, "focus"},
		{ActionScrollIntoView, "scroll-into-view"},
		{ActionSetSelection, "set-selection"},
	}
	var out []string
	for _, n := range names {
		if a&n.bit != 0 {
			out = append(out, n.name)
		}
	}
	if len(out) == 0 {
		return "unknown"
	}
	return strings.Join(out, "|")
}

// Node describes one element of the accessibility tree: what it is, what it
// is called, and what may be done to it. A widget fills in only the fields
// its role gives meaning to; the zero value of every other field says "not
// applicable", which is why Expanded has an ExpandNone and Checked a
// TriNone. Slices are borrowed until the frame finishes; the published
// SemTree copies them, so a widget may reuse their storage next frame.
type Node struct {
	Role        Role
	Name        string    // what the element is called, read first
	Description string    // the longer explanation, read after the name
	Value       string    // a text field's contents, a select's current option
	Checked     Tristate  // checkbox, radio, switch
	Expanded    Expansion // accordion, collapsible, combobox; ExpandNone is not expandable
	Selected    bool      // tab, option, row
	Disabled    bool      // from Interactive.Inert: present, but takes no input
	Min         float64   // slider, progress: the bottom of the range
	Max         float64   // the top of the range, or a list's item count
	Now         float64   // where the value sits in it, or an item's place in a list
	Actions     ActionSet
	Offscreen   bool // clipped out of view, but present with its true bounds
	Level       int  // a tree item's depth, from 1; 0 where there is none

	// A text field carries where its caret and selection are, in bytes
	// into Value, and -- while something is reading the tree closely
	// enough to want it -- how Value was laid out on screen. A platform
	// text API asks for characters, lines and the rectangle a range covers
	// from a thread that must not touch the live widget, so the answers
	// are frozen into the snapshot with everything else.
	SelStart, SelEnd int
	Runs             []TextRun

	// runUnits is where each of Runs starts in UTF-16 units, and after
	// them the length of Value in them, so that an offset is converted by
	// walking from the start of its line rather than of Value. Build fills
	// it; a Node without it walks from the start, to the same answers.
	runUnits []int
}

// TextRun is one painted line of a text node: which bytes of Node.Value it
// covers, where it went, and where every character boundary inside it
// landed. Rect is in the same coordinates as SemNode.Full, and a stop's X
// is measured from Rect.Origin.X.
type TextRun struct {
	Start, End int
	Rect       Rect
	Stops      []TextStop
}

// TextStop is one character boundary within a run: a byte offset into
// Node.Value and the horizontal position it sits at. There is one for every
// rune boundary in the run, including both ends, so a caret between any two
// characters has a position.
type TextStop struct {
	Byte int
	X    float64
}

// At returns the horizontal position of byte offset b within the run,
// clamped to its ends. A byte in the middle of a rune takes that rune's
// starting position, which is where a caret would be drawn.
func (r TextRun) At(b int) float64 {
	if len(r.Stops) == 0 {
		return 0
	}
	i := sort.Search(len(r.Stops), func(i int) bool { return r.Stops[i].Byte > b })
	if i == 0 {
		return r.Stops[0].X
	}
	return r.Stops[i-1].X
}

// Key returns h as a map key, or nil when h cannot be one: a handler
// holding a slice or a map would panic a lookup.
func Key(h any) any {
	switch h.(type) {
	case nil:
		return nil
	case string, int, int64, int32, uint, uint64, uint32, uintptr, bool:
		return h
	}
	if t := reflect.TypeOf(h); t == nil || !t.Comparable() {
		return nil
	}
	return h
}

// Control reports whether the role is one the user acts on, as opposed to
// content or grouping. Text inside one belongs to it.
func Control(r Role) bool {
	switch r {
	case RoleButton, RoleCheckbox, RoleRadio, RoleSwitch, RoleSlider, RoleTextField,
		RoleSelect, RoleOption, RoleMenu, RoleMenuItem, RoleTab, RoleDisclosure,
		RoleCombobox, RoleLink, RoleSpinButton:
		return true
	}
	return false
}

// Action is one request aimed at a node.
type Action struct {
	Kind ActionSet // exactly one of the action bits
	Text string    // the new contents, for ActionSetValue on a text field
	Num  float64   // the new number, for ActionSetValue on a slider

	// The byte range to select, for ActionSetSelection. An empty range is
	// a caret. Bytes, not characters: the platform counts in whatever its
	// own text API uses and the bridge converts, so that a widget never
	// has to know what UTF-16 is.
	SelStart, SelEnd int
}

// Politeness says how urgent an announcement is.
type Politeness int

const (
	Polite    Politeness = iota // said when the user is not in the middle of something
	Assertive                   // said at once, interrupting
)

// Announcement is one thing to say out loud, queued by Announce.
type Announcement struct {
	Text       string
	Politeness Politeness
}
