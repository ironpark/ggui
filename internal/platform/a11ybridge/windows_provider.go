//go:build windows

package a11ybridge

import (
	"math"
	"unsafe"

	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

// The provider methods: what UI Automation asks an element, answered from
// the frame the bridge last published. Every one of them may run on any
// thread, so every one of them reads the frame through the bridge and
// touches nothing else.
//
// A method that cannot answer says so rather than guessing. An element
// whose node has left the tree answers UIA_E_ELEMENTNOTAVAILABLE, which is
// the honest reply to a question about something that is gone.

const ptrSize = unsafe.Sizeof(uintptr(0))

// winHandOut adopts a caller-owned COM reference to base and writes its
// interface slot k into ppv. When ppv is nil, base is released so the caller
// never leaks the reference. A zero base means there is nothing there, which
// is a success with a null result: "no parent" is an answer, not a failure.
func winHandOut(base uintptr, k int, ppv uintptr) uintptr {
	if ppv == 0 {
		if base != 0 {
			comRelease(base)
		}
		return ePointer
	}
	*win32.Deref[uintptr](ppv) = 0
	if base == 0 {
		return sOK
	}
	slot := base + uintptr(k)*ptrSize
	*win32.Deref[uintptr](ppv) = slot
	return sOK
}

// winElementAt returns the cached provider object for tree index i.
func winElementAt(b *Bridge, f *axFrame, i int) uintptr {
	if i < 0 || i >= f.tree.Len() {
		return 0
	}
	return b.element(axKeyOf(f.tree.Ref(i).ID))
}

// winIndexOf finds where a node sits in the frame it came from.
func winIndexOf(f *axFrame, n *a11y.SemNode) int {
	if i, ok := f.lookup(axKeyOf(n.ID)); ok {
		return int(i)
	}
	return -1
}

// winChildren is the child list of a node, or the tree's roots for the
// window's own element, which has no node.
func winChildren(f *axFrame, n *a11y.SemNode) []int {
	if n == nil {
		return f.tree.Roots()
	}
	return n.Children
}

// winSiblings is the list a node appears in among its peers: its parent's
// children, or the tree's roots when it has no parent.
func winSiblings(f *axFrame, n *a11y.SemNode) []int {
	if n.Parent < 0 || n.Parent >= f.tree.Len() {
		return f.tree.Roots()
	}
	return f.tree.Ref(n.Parent).Children
}

// winFrame is the frame a query is answered from, or nil when the bridge
// has published none.
func winFrame(b *Bridge) *axFrame {
	if b == nil {
		return nil
	}
	return b.frame()
}

// --- IRawElementProviderSimple ---

// winGetProviderOptions says this is a server-side provider that does its
// own thread safety; see the note on uiaProviderOptionsServerSide.
func winGetProviderOptions(_, pRetVal uintptr) uintptr {
	if pRetVal == 0 {
		return ePointer
	}
	*win32.Deref[int32](pRetVal) = uiaProviderOptionsServerSide
	return sOK
}

// winGetPatternProvider hands back the object itself for a pattern the node
// supports, and nothing for one it does not. Saying nothing is how an
// element tells a screen reader that a control it might have offered is not
// on the table, which is better than offering one that fails.
func winGetPatternProvider(this, patternID, ppRetVal uintptr) uintptr {
	o, _, ok := objOf(this)
	if !ok {
		return winHandOut(0, 0, ppRetVal)
	}
	k := winPatternIface(int32(patternID))
	if k < 0 || !o.offers(k) {
		return winHandOut(0, 0, ppRetVal)
	}
	base := uintptr(unsafe.Pointer(o))
	comAddRef(base)
	return winHandOut(base, k, ppRetVal)
}

// winPatternIface maps a UIA pattern identifier onto the interface that
// implements it here.
func winPatternIface(id int32) int {
	switch id {
	case uiaInvokePatternID:
		return ifInvoke
	case uiaValuePatternID:
		return ifValue
	case uiaRangeValuePatternID:
		return ifRangeValue
	case uiaTogglePatternID:
		return ifToggle
	case uiaExpandCollapsePatternID:
		return ifExpandCollapse
	case uiaSelectionItemPatternID:
		return ifSelectionItem
	}
	return -1
}

// winPattern reports whether a node supports the pattern interface k. It is
// what both QueryInterface and GetPatternProvider answer on, so that the
// two can never disagree about what an element can do.
func winPattern(n a11y.Node, k int) bool {
	switch k {
	case ifInvoke:
		return axAllows(n, axPress)
	case ifValue:
		switch n.Role {
		case a11y.RoleTextField, a11y.RoleSelect, a11y.RoleCombobox:
			return true
		}
		return false
	case ifRangeValue:
		return n.Role == a11y.RoleSlider || n.Role == a11y.RoleProgress
	case ifToggle:
		return n.Checked != a11y.TriNone
	case ifExpandCollapse:
		return n.Expanded.Expandable()
	case ifSelectionItem:
		return n.Selected || axAllows(n, axPick)
	}
	return false
}

// winGetPropertyValue answers the properties a screen reader reads out.
// Everything else is left empty, which tells UIA to fall back to whatever
// default it has rather than to report an error.
func winGetPropertyValue(this, propertyID, pRetVal uintptr) uintptr {
	if pRetVal == 0 {
		return ePointer
	}
	v := win32.Deref[winVariant](pRetVal)
	varEmpty(v)
	o, b, n, ok := selfOf(this)
	if o == nil {
		return eFail
	}
	if o.handle == winRootHandle {
		return winRootProperty(int32(propertyID), v)
	}
	if !ok {
		return uiaElementNotAvailable
	}
	switch int32(propertyID) {
	case uiaControlTypeProperty:
		ctl, _ := axControlType(n.Role)
		return varI4(v, ctl)
	case uiaLocalizedControlTypeProperty:
		if _, name := axControlType(n.Role); name != "" {
			return varStr(v, name)
		}
		return sOK
	case uiaNameProperty:
		if n.Name == "" {
			return sOK
		}
		return varStr(v, n.Name)
	case uiaAutomationIDProperty:
		if s, is := n.ID.ID.(string); is && s != "" {
			return varStr(v, s)
		}
		return sOK
	case uiaLevelProperty:
		if n.Level > 0 {
			return varI4(v, int32(n.Level))
		}
		return sOK
	case uiaHelpTextProperty:
		if n.Description == "" {
			return sOK
		}
		return varStr(v, n.Description)
	case uiaIsEnabledProperty:
		return varBool(v, !n.Disabled)
	case uiaIsOffscreenProperty:
		return varBool(v, n.Offscreen)
	case uiaIsKeyboardFocusableProperty:
		return varBool(v, axAllows(n.Node, axSetFocus))
	case uiaHasKeyboardFocusProperty:
		f := winFrame(b)
		return varBool(v, f != nil && axFocusKey(f) == axKeyOf(n.ID))
	case uiaIsControlElementProperty, uiaIsContentElementProperty:
		return varBool(v, true)
	case uiaValueValueProperty:
		if !winPattern(n.Node, ifValue) {
			return sOK
		}
		return varStr(v, n.Value)
	case uiaRangeValueValueProperty:
		if !winPattern(n.Node, ifRangeValue) {
			return sOK
		}
		return varR8(v, n.Now)
	case uiaToggleToggleStateProperty:
		if n.Checked == a11y.TriNone {
			return sOK
		}
		return varI4(v, winToggleOf(n.Node))
	case uiaExpandCollapseStateProperty:
		if !n.Expanded.Expandable() {
			return sOK
		}
		return varI4(v, winExpandStateOf(n.Node))
	case uiaSelectionItemIsSelectedProperty:
		if !winPattern(n.Node, ifSelectionItem) {
			return sOK
		}
		return varBool(v, n.Selected)
	case uiaOrientationProperty:
		if n.Role != a11y.RoleSlider && n.Role != a11y.RoleSeparator {
			return sOK
		}
		if n.Full.Size.W >= n.Full.Size.H {
			return varI4(v, uiaOrientationHorizontal)
		}
		return varI4(v, uiaOrientationVertical)
	}
	return sOK
}

// winRootProperty is what the window's own element reports: a pane with no
// name, since the window already has a title and repeating it makes a
// screen reader say everything twice.
func winRootProperty(propertyID int32, v *winVariant) uintptr {
	switch propertyID {
	case uiaControlTypeProperty:
		return varI4(v, uiaPaneControlType)
	case uiaIsControlElementProperty, uiaIsContentElementProperty:
		return varBool(v, true)
	case uiaIsEnabledProperty:
		return varBool(v, true)
	case uiaIsKeyboardFocusableProperty, uiaHasKeyboardFocusProperty, uiaIsOffscreenProperty:
		return varBool(v, false)
	}
	return sOK
}

// winGetHostProvider gives UIA the window's own provider, so that it can
// fill in everything a window has that a drawn tree does not: the title,
// the process, the position among the desktop's windows. Only the root has
// one; a node inside it is not a window.
func winGetHostProvider(this, ppRetVal uintptr) uintptr {
	if ppRetVal == 0 {
		return ePointer
	}
	*win32.Deref[uintptr](ppRetVal) = 0
	o, _, ok := objOf(this)
	if !ok || o.handle != winRootHandle {
		return sOK
	}
	h := winHandle(o.bridge())
	if h == 0 {
		return sOK
	}
	r, _, _ := procUiaHostProviderFromHwnd.Call(h, ppRetVal)
	if r != sOK {
		*win32.Deref[uintptr](ppRetVal) = 0
	}
	return sOK
}

// --- IRawElementProviderFragment ---

// winNavigate walks the published tree. The root's children are the tree's
// roots, and a top-level node's parent is the root, which is what joins the
// drawn tree to the window it is drawn in.
func winNavigate(this, direction, ppRetVal uintptr) uintptr {
	o, b, n, ok := selfOf(this)
	if o == nil {
		return winHandOut(0, 0, ppRetVal)
	}
	isRoot := o.handle == winRootHandle
	f := winFrame(b)
	h := winHandle(b)
	if isRoot {
		var kids []int
		if f != nil {
			kids = winChildren(f, nil)
		}
		switch direction {
		case uiaNavigateFirstChild:
			if len(kids) > 0 {
				return winHandOut(winElementAt(b, f, kids[0]), ifFragment, ppRetVal)
			}
			if wvFrag := winWebViewRootFragment(h, 0); wvFrag != 0 {
				if ppRetVal == 0 {
					win32.ComRelease(wvFrag)
					return ePointer
				}
				*win32.Deref[uintptr](ppRetVal) = wvFrag
				return sOK
			}
			return winHandOut(0, 0, ppRetVal)
		case uiaNavigateLastChild:
			if wvFrag := winWebViewRootFragment(h, -1); wvFrag != 0 {
				if ppRetVal == 0 {
					win32.ComRelease(wvFrag)
					return ePointer
				}
				*win32.Deref[uintptr](ppRetVal) = wvFrag
				return sOK
			}
			if len(kids) > 0 {
				return winHandOut(winElementAt(b, f, kids[len(kids)-1]), ifFragment, ppRetVal)
			}
			return winHandOut(0, 0, ppRetVal)
		default:
			return winHandOut(0, 0, ppRetVal)
		}
	}
	if f == nil || !ok {
		return winHandOut(0, 0, ppRetVal)
	}
	kids := winChildren(f, &n)
	switch direction {
	case uiaNavigateFirstChild:
		if len(kids) == 0 {
			return winHandOut(0, 0, ppRetVal)
		}
		return winHandOut(winElementAt(b, f, kids[0]), ifFragment, ppRetVal)
	case uiaNavigateLastChild:
		if len(kids) == 0 {
			return winHandOut(0, 0, ppRetVal)
		}
		return winHandOut(winElementAt(b, f, kids[len(kids)-1]), ifFragment, ppRetVal)
	case uiaNavigateParent:
		if n.Parent < 0 {
			return winHandOut(winRootFor(b), ifFragment, ppRetVal)
		}
		return winHandOut(winElementAt(b, f, n.Parent), ifFragment, ppRetVal)
	case uiaNavigateNextSibling, uiaNavigatePreviousSibling:
		self := winIndexOf(f, &n)
		peers := winSiblings(f, &n)
		for at, p := range peers {
			if p != self {
				continue
			}
			want := at + 1
			if direction == uiaNavigatePreviousSibling {
				want = at - 1
			}
			if want < 0 {
				return winHandOut(0, 0, ppRetVal)
			}
			if want >= len(peers) {
				// After the last top-level ggui root node, expose the first hosted WebView2 root.
				if direction == uiaNavigateNextSibling && n.Parent < 0 {
					if wvFrag := winWebViewRootFragment(h, 0); wvFrag != 0 {
						if ppRetVal == 0 {
							win32.ComRelease(wvFrag)
							return ePointer
						}
						*win32.Deref[uintptr](ppRetVal) = wvFrag
						return sOK
					}
				}
				return winHandOut(0, 0, ppRetVal)
			}
			return winHandOut(winElementAt(b, f, peers[want]), ifFragment, ppRetVal)
		}
	}
	return winHandOut(0, 0, ppRetVal)
}

// winGetRuntimeID gives an element an identity that survives a frame. The
// root has none of its own: its host provider supplies it, which is what
// UIA expects of a fragment root sitting on a window.
func winGetRuntimeID(this, ppRetVal uintptr) uintptr {
	if ppRetVal == 0 {
		return ePointer
	}
	*win32.Deref[uintptr](ppRetVal) = 0
	o, _, ok := objOf(this)
	if !ok || o.handle == winRootHandle {
		return sOK
	}
	*win32.Deref[uintptr](ppRetVal) = winRuntimeID(o.handle)
	return sOK
}

// winBoundingRectangle is where the element is on the desktop, in physical
// pixels, which is the one coordinate space UIA works in. The tree measures
// in logical pixels from the top left of the client area, so the answer is
// scaled by the window's DPI and then offset by where that client area
// starts on screen.
//
// The rectangle is the one the node painted at rather than the one it was
// clipped to, so that a row scrolled out of a list still says where it
// would be; an element that is offscreen says so separately.
func winBoundingRectangle(this, pRetVal uintptr) uintptr {
	if pRetVal == 0 {
		return ePointer
	}
	r := win32.Deref[winRect](pRetVal)
	*r = winRect{}
	o, b, n, ok := selfOf(this)
	if o == nil {
		return eFail
	}
	h := winHandle(b)
	if h == 0 {
		return sOK
	}
	ox, oy := winClientOrigin(h)
	s := winScale(h)
	if o.handle == winRootHandle {
		w, ht := winClientSize(h)
		*r = winRect{left: ox, top: oy, width: w, height: ht}
		return sOK
	}
	if !ok {
		return uiaElementNotAvailable
	}
	f := n.Full
	*r = winRect{
		left:   ox + f.Origin.X*s,
		top:    oy + f.Origin.Y*s,
		width:  f.Size.W * s,
		height: f.Size.H * s,
	}
	return sOK
}

// winRect is UiaRect: where an element is, in physical screen pixels.
type winRect struct{ left, top, width, height float64 }

// winGetEmbeddedFragmentRoots exposes any hosted native WebView2 UIA fragment
// roots attached to the window's root element, and returns empty for drawn nodes.
func winGetEmbeddedFragmentRoots(this, ppRetVal uintptr) uintptr {
	if ppRetVal == 0 {
		return ePointer
	}
	*win32.Deref[uintptr](ppRetVal) = 0
	o, b, _, _ := selfOf(this)
	if o == nil || o.handle != winRootHandle {
		return sOK
	}
	if arr := winEmbeddedWebViewRoots(winHandle(b)); arr != 0 {
		*win32.Deref[uintptr](ppRetVal) = arr
	}
	return sOK
}

// winSetFocus asks the app to move keyboard focus here. Like every action,
// it queues and returns; the next frame is where the answer shows up.
func winSetFocus(this uintptr) uintptr {
	return winAct(this, axSetFocus, a11y.Action{Kind: a11y.ActionFocus})
}

// winGetFragmentRoot is the window's element, for every element including
// itself.
func winGetFragmentRoot(this, ppRetVal uintptr) uintptr {
	_, b, _, _ := selfOf(this)
	return winHandOut(winRootFor(b), ifFragmentRoot, ppRetVal)
}

// --- IRawElementProviderFragmentRoot ---

// winElementFromPoint finds the deepest element under a point given in
// physical screen pixels, which is how a screen reader follows the mouse.
// The point is converted back into the tree's own logical pixels before the
// tree is walked.
//
// The two coordinates arrive as raw bits because a Go callback cannot
// receive a floating-point argument; see the thunk that puts them where
// this can read them.
func winElementFromPoint(this, xBits, yBits, ppRetVal uintptr) uintptr {
	return winElementFromPointXY(this, math.Float64frombits(uint64(xBits)), math.Float64frombits(uint64(yBits)), ppRetVal)
}

func winElementFromPointXY(this uintptr, x, y float64, ppRetVal uintptr) uintptr {
	_, b, _, _ := selfOf(this)
	h := winHandle(b)
	if h == 0 {
		return winHandOut(0, 0, ppRetVal)
	}
	// Check unoccluded WebView2 regions first (even when f == nil). Regions
	// covered by ggui overlays are excluded from visibleRects so those points
	// fall through to ggui's own accessibility tree hit-test below.
	if winWebViewElementFromPoint(h, x, y, ppRetVal) {
		return sOK
	}
	f := winFrame(b)
	if f == nil {
		return winHandOut(0, 0, ppRetVal)
	}
	ox, oy := winClientOrigin(h)
	s := winScale(h)
	if s == 0 {
		return winHandOut(0, 0, ppRetVal)
	}
	p := a11y.Pt((x-ox)/s, (y-oy)/s)
	i := axHitTest(f.tree, p)
	if i < 0 {
		return winHandOut(0, 0, ppRetVal)
	}
	return winHandOut(winElementAt(b, f, i), ifFragment, ppRetVal)
}

// winGetFocus is the element keyboard focus was on when the frame was
// published.
func winGetFocus(this, ppRetVal uintptr) uintptr {
	_, b, _, _ := selfOf(this)
	if winWebViewGetFocus(winHandle(b), ppRetVal) {
		return sOK
	}
	f := winFrame(b)
	if f == nil {
		return winHandOut(0, 0, ppRetVal)
	}
	n, ok := f.tree.Focused()
	if !ok {
		return winHandOut(0, 0, ppRetVal)
	}
	return winHandOut(b.element(axKeyOf(n.ID)), ifFragment, ppRetVal)
}

// --- the patterns ---

// winAct is what every pattern method that does something comes down to:
// check the node still offers the action, then queue it. Nothing waits for
// the result, because waiting is the one thing that deadlocks; see the note
// on actions in semantics.go.
func winAct(this uintptr, want axAct, a a11y.Action) uintptr {
	_, b, n, ok := selfOf(this)
	if !ok {
		return uiaElementNotAvailable
	}
	if !axAllows(n.Node, want) {
		return uiaInvalidOperation
	}
	b.perform(n.ID, a)
	return sOK
}

func winInvoke(this uintptr) uintptr {
	return winAct(this, axPress, a11y.Action{Kind: a11y.ActionPress})
}

// winValueSetValue replaces a text field's contents outright. The string
// arrives as a BSTR, which is UTF-16 and counted, but is always terminated
// too, so it reads like any other wide string.
func winValueSetValue(this, val uintptr) uintptr {
	text := ""
	if val != 0 {
		text = winFromBSTR(val)
	}
	return winAct(this, axSetValue, a11y.Action{Kind: a11y.ActionSetValue, Text: text})
}

func winValueGetValue(this, ppRetVal uintptr) uintptr {
	if ppRetVal == 0 {
		return ePointer
	}
	*win32.Deref[uintptr](ppRetVal) = 0
	_, _, n, ok := selfOf(this)
	if !ok {
		return uiaElementNotAvailable
	}
	*win32.Deref[uintptr](ppRetVal) = winStr(n.Value)
	return sOK
}

// winIsReadOnly answers IsReadOnly for both the value and the range value
// patterns, which agree on what it means: the node takes no SetValue.
func winIsReadOnly(this, pRetVal uintptr) uintptr {
	return winBoolOut(this, pRetVal, func(n a11y.Node) bool { return !axAllows(n, axSetValue) })
}

// winRangeSetValue moves a slider to a number. Like the hit test, the
// number arrives as raw bits from a thunk.
func winRangeSetValue(this, valBits uintptr) uintptr {
	return winRangeSetValueF64(this, math.Float64frombits(uint64(valBits)))
}

func winRangeSetValueF64(this uintptr, val float64) uintptr {
	return winAct(this, axSetValue, a11y.Action{
		Kind: a11y.ActionSetValue,
		Num:  val,
	})
}

func winRangeGetValue(this, pRetVal uintptr) uintptr {
	return winFloatOut(this, pRetVal, func(n a11y.Node) float64 { return n.Now })
}

func winRangeMinimum(this, pRetVal uintptr) uintptr {
	return winFloatOut(this, pRetVal, func(n a11y.Node) float64 { return n.Min })
}

func winRangeMaximum(this, pRetVal uintptr) uintptr {
	return winFloatOut(this, pRetVal, func(n a11y.Node) float64 { return n.Max })
}

// winRangeSmallChange and winRangeLargeChange are what one press of an
// arrow key and one of a page key move a slider by. The tree does not carry
// a step, so these are the hundredth and the tenth of the range that a
// slider without one conventionally moves in.
func winRangeSmallChange(this, pRetVal uintptr) uintptr {
	return winFloatOut(this, pRetVal, func(n a11y.Node) float64 { return (n.Max - n.Min) / 100 })
}

func winRangeLargeChange(this, pRetVal uintptr) uintptr {
	return winFloatOut(this, pRetVal, func(n a11y.Node) float64 { return (n.Max - n.Min) / 10 })
}

// winToggleState is the toggle pattern's one method of its own: Toggle
// itself is a press, which is what Space does to a checkbox, so winInvoke
// serves that slot too.
func winToggleState(this, pRetVal uintptr) uintptr {
	return winI32Out(this, pRetVal, uiaToggleOff, winToggleOf)
}

func winExpand(this uintptr) uintptr {
	return winAct(this, axShowMenu, a11y.Action{Kind: a11y.ActionExpand})
}

func winCollapse(this uintptr) uintptr {
	return winAct(this, axCollapse, a11y.Action{Kind: a11y.ActionCollapse})
}

func winExpandCollapseState(this, pRetVal uintptr) uintptr {
	return winI32Out(this, pRetVal, uiaLeafNode, winExpandStateOf)
}

func winSelect(this uintptr) uintptr {
	return winAct(this, axPick, a11y.Action{Kind: a11y.ActionSelect})
}

// winAddToSelection and winRemoveFromSelection are refused: nothing ggui
// describes holds more than one selected child at a time, so adding is
// either the same as selecting or a lie, and removing is neither.
func winAddToSelection(this uintptr) uintptr { return winSelect(this) }

func winRemoveFromSelection(uintptr) uintptr { return uiaInvalidOperation }

func winIsSelected(this, pRetVal uintptr) uintptr {
	return winBoolOut(this, pRetVal, func(n a11y.Node) bool { return n.Selected })
}

// winSelectionContainer is the nearest ancestor that holds the selection,
// which is the element's parent whenever there is one.
func winSelectionContainer(this, ppRetVal uintptr) uintptr {
	_, b, n, ok := selfOf(this)
	f := winFrame(b)
	if !ok || f == nil || n.Parent < 0 {
		return winHandOut(0, 0, ppRetVal)
	}
	return winHandOut(winElementAt(b, f, n.Parent), ifSimple, ppRetVal)
}

// --- small shared shapes ---

// winBoolOut answers a BOOL out parameter from the node. A pattern
// interface returns WINBOOL, which is a four byte int and is one for true,
// not the two byte all-bits-set VARIANT_BOOL that goes inside a variant:
// writing the smaller one leaves the caller's upper half as it found it,
// and whatever was on its stack then reads as true.
func winBoolOut(this, pRetVal uintptr, of func(a11y.Node) bool) uintptr {
	if pRetVal == 0 {
		return ePointer
	}
	*win32.Deref[int32](pRetVal) = 0
	_, _, n, ok := selfOf(this)
	if !ok {
		return uiaElementNotAvailable
	}
	if of(n.Node) {
		*win32.Deref[int32](pRetVal) = 1
	}
	return sOK
}

// winFloatOut answers a double out parameter from the node.
func winFloatOut(this, pRetVal uintptr, of func(a11y.Node) float64) uintptr {
	if pRetVal == 0 {
		return ePointer
	}
	*win32.Deref[float64](pRetVal) = 0
	_, _, n, ok := selfOf(this)
	if !ok {
		return uiaElementNotAvailable
	}
	*win32.Deref[float64](pRetVal) = of(n.Node)
	return sOK
}

// winI32Out answers an enum out parameter from the node, with what to say
// when there is no node to ask.
func winI32Out(this, pRetVal uintptr, none int32, of func(a11y.Node) int32) uintptr {
	if pRetVal == 0 {
		return ePointer
	}
	*win32.Deref[int32](pRetVal) = none
	_, _, n, ok := selfOf(this)
	if !ok {
		return uiaElementNotAvailable
	}
	*win32.Deref[int32](pRetVal) = of(n.Node)
	return sOK
}

// winFromBSTR reads a wide string the caller owns into a Go string. The
// length prefix is ignored in favour of the terminator, which a BSTR from
// SysAllocString always has.
func winFromBSTR(p uintptr) string {
	return windows.UTF16PtrToString(win32.Deref[uint16](p))
}

// --- window geometry ---

// winScale is the window's DPI over the ninety-six a logical pixel is
// defined against. GetDpiForWindow is not on every Windows this may run on,
// and its absence means the process is not per-monitor aware, in which case
// one is the right answer.
func winScale(hwnd uintptr) float64 {
	if win32.GetDpiForWindow.Find() != nil {
		return 1
	}
	dpi, _, _ := win32.GetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		return 1
	}
	return float64(dpi) / 96
}

// winClientOrigin is where the window's client area starts on the desktop,
// in physical pixels.
func winClientOrigin(hwnd uintptr) (x, y float64) {
	var p struct{ x, y int32 }
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&p)))
	return float64(p.x), float64(p.y)
}

// winClientSize is how big that client area is, in physical pixels.
func winClientSize(hwnd uintptr) (w, h float64) {
	var r struct{ left, top, right, bottom int32 }
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return float64(r.right - r.left), float64(r.bottom - r.top)
}
