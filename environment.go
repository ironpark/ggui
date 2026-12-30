package ggui

import (
	"image/color"
	"math/bits"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/property"
)

// BackgroundKey supplies the window background when Config.Background is nil.
var BackgroundKey = NewEnvKey[color.Color]("background")

// SpacingKey supplies the logical-pixel unit used by layout Space setters.
var SpacingKey = NewEnvKey[float64]("spacing")

// EditorStyle describes the colors used by the unadorned text editor.
type EditorStyle struct {
	Muted     color.Color // placeholder and disabled text
	Selection color.Color
}

var EditorStyleKey = NewEnvKey[EditorStyle]("editor style")

// ScrollStyle describes a scrollbar independently of any design system.
type ScrollStyle struct {
	Color, HoverColor color.Color
	Duration          time.Duration
	// Thickness is how wide the thumb is across the direction it moves in,
	// in logical pixels; zero is 3.
	Thickness float64
	// HoverThickness is how wide the thumb grows under the pointer and
	// while it is dragged; zero is one and a half times Thickness, and a
	// value equal to Thickness keeps the thumb from growing.
	HoverThickness float64
	// Margin is the space between the thumb and the edge of the scroll it
	// rides along; zero is 2.
	Margin float64
}

var ScrollStyleKey = NewEnvKey[ScrollStyle]("scroll style")

// PopupDurationKey controls the built-in popup reveal animation.
var PopupDurationKey = NewEnvKey[time.Duration]("popup duration")

// Background returns the inherited background, or white.
func (e Env) Background() color.Color {
	if c, ok := e.Get(BackgroundKey); ok && c != nil {
		return c
	}
	return defaultBackground
}

// defaultBackground is color.White boxed once: boxing it on each call, a
// frame's background fill would allocate.
var defaultBackground color.Color = color.White

// Spacing returns the inherited layout unit, or eight logical pixels.
func (e Env) Spacing() float64 {
	if v, ok := e.Get(SpacingKey); ok {
		return v
	}
	return 8
}

// EditorStyle resolves missing colors to standalone editor defaults.
func (e Env) EditorStyle() EditorStyle {
	s, _ := e.Get(EditorStyleKey)
	if s.Muted == nil {
		s.Muted = color.Gray{Y: 0x71}
	}
	if s.Selection == nil {
		s.Selection = color.Gray{Y: 0xd4}
	}
	return s
}

// ScrollStyle resolves missing colors and sizes to standalone scrollbar
// defaults.
func (e Env) ScrollStyle() ScrollStyle {
	s, ok := e.Get(ScrollStyleKey)
	if !ok {
		s.Duration = 150 * time.Millisecond
	}
	if s.Color == nil {
		s.Color = color.Gray{Y: 0x71}
	}
	if s.HoverColor == nil {
		s.HoverColor = color.Black
	}
	if s.Thickness <= 0 {
		s.Thickness = 3
	}
	if s.HoverThickness <= 0 {
		s.HoverThickness = 1.5 * s.Thickness
	}
	if s.Margin <= 0 {
		s.Margin = 2
	}
	return s
}

// PopupDuration returns the inherited reveal duration, or 150 milliseconds.
func (e Env) PopupDuration() time.Duration {
	if d, ok := e.Get(PopupDurationKey); ok {
		return d
	}
	return 150 * time.Millisecond
}

// The application environment is kept per world: the App's windows share
// one, each Probe has its own, and a goroutine's Base world holds what is
// set there before any app or probe runs. A world's starts as a copy of the
// Base world beside it when it is first read, which for an app or a probe
// is its first frame, so SetEnv before Run, or before a probe's first
// frame, reaches it. From then on the two are separate.

// environment returns w's environment signal, copying its parent's the
// first time.
func (w *world) environment() *StateValue[Env] {
	if w.env == nil {
		var start Env
		if w.parent != nil {
			start = reactive.Peek(w.parent.environment())
		}
		w.env = State(start).WithEqual(nil)
	}
	return w.env
}

// useEnv reads the application environment and subscribes the current builder
// or effect to replacements. Layout receives this environment automatically.
func useEnv() Env { return reactive.Get(activeWorld().environment()) }

// setEnv replaces the application environment and invalidates layout: the
// environment of the App or Probe whose frames run on this goroutine, or
// before any has, the one the next to start copies. Call on the UI thread
// or before starting an application.
func setEnv(env Env) {
	reactive.Set(activeWorld().environment(), env)
}

func rootEnv() Env { return reactive.Untrack(useEnv) }

// currentEnv returns the Env a value read now should resolve against: for
// a read made while a tree lays out or paints, the Env of the innermost
// EnvWidget (Provide, WithEnv, Directionality) around the widget reading
// it, or the root Env above them all; for a read made anywhere else, such
// as in an Effect, a builder or a menu's callback, the application
// environment useEnv returns.
//
// Read in layout or paint it subscribes nothing: what the subtree's Env
// holds was read where it was provided, and a change there lays the
// subtree out again. Read anywhere else it subscribes as useEnv does. A
// popup's or a tooltip's content, laid out and painted after the tree, sees
// the Env of the subtree that opened it. Accessible names are read as the
// control paints, so they see its subtree's too.
func currentEnv() Env {
	w := activeWorld()
	if w.envSet {
		return w.envAt
	}
	if reactive.InLayout() {
		return rootEnv()
	}
	return reactive.Get(w.environment())
}

// envScope is what CurrentEnv returns on a world, kept to be restored:
// see enterEnv.
type envScope struct {
	w   *world
	env Env
	set bool
}

// enter makes s its world's and returns the scope it replaced, whose leave
// puts that back: defer s.enter().leave(), which allocates nothing.
func (s envScope) enter() envScope {
	prev := envScope{s.w, s.w.envAt, s.w.envSet}
	s.w.envAt, s.w.envSet = s.env, s.set
	return prev
}

// leave makes s its world's again.
func (s envScope) leave() { s.w.envAt, s.w.envSet = s.env, s.set }

// enterEnv makes env what CurrentEnv returns on the running world until
// the returned scope's leave.
func enterEnv(env Env) envScope { return envScope{env.world(), env, true}.enter() }

// TextDirection is the direction a subtree reads in: left to right, as
// English does, or right to left, as Arabic and Hebrew do. The zero value
// is DirLTR.
type TextDirection = layout.TextDirection

const (
	DirLTR = layout.LTR
	DirRTL = layout.RTL
)

// DirectionKey holds the direction of the subtree below it; Directionality
// provides it and Env.Direction reads it, DirLTR by default.
var DirectionKey = NewEnvKey[TextDirection]("text direction")

// LanguageKey holds the BCP 47 language of the subtree below it, such as
// "ar" or "he-IL", which text hands the shaper with each right-to-left
// run so that it picks the language's forms. Env.Language reads it.
var LanguageKey = NewEnvKey[string]("language")

// Direction returns the direction the tree under e reads in.
func (e Env) Direction() TextDirection {
	d, _ := e.Get(DirectionKey)
	return d
}

// Language returns the BCP 47 language set for the tree under e, or "".
func (e Env) Language() string {
	l, _ := e.Get(LanguageKey)
	return l
}

// Directionality lays child out reading in dir. Under DirRTL a paragraph
// orders its runs right to left, text starts at the right edge, a Row
// places its first child rightmost and a Column puts AlignStart children
// on the right; Align's Left and Right, and an explicit Text.Align, stay
// where they say.
//
//	ggui.Directionality(ggui.DirRTL, widget.Text("שלום עולם"))
func Directionality(dir TextDirection, child Widget) *EnvWidget {
	return Provide(DirectionKey, dir, child)
}

// EnvWidget hands its child a modified Env. Build one with Provide.
type EnvWidget struct {
	widgetseal.Impl
	with       func(Env) Env
	child      Widget
	env        Env  // the Env the child was last laid out in, for CurrentEnv in Paint
	laid       bool // whether env is set
	cacheable  bool // true for Provide (constant key/value), false for arbitrary WithEnv
	lastInRev  uint64
	lastOut    Env
	hasLastOut bool
}

// Provide stores v under k for the subtree below child, where any widget can
// read it back from its Env with Get. It is how your own inherited values
// (a form's disabled state, a list's density) travel down the tree.
func Provide[T any](k EnvKey[T], v T, child Widget) *EnvWidget {
	return &EnvWidget{
		with:      func(e Env) Env { return e.With(k, v) },
		child:     child,
		cacheable: true,
	}
}

// WithEnv transforms the inherited environment for a subtree during layout.
// The transform should be pure so equivalent layouts reuse environment revisions.
func WithEnv(transform func(Env) Env, child Widget) *EnvWidget {
	return &EnvWidget{with: transform, child: child}
}

func (e *EnvWidget) apply(env Env) Env {
	if e.cacheable && e.hasLastOut && env.rev != 0 && env.rev == e.lastInRev {
		out := e.lastOut
		out.w, out.src = env.w, env.src
		return out
	}
	out := e.with(env)
	if e.cacheable && env.rev != 0 {
		e.lastInRev = env.rev
		e.lastOut = out
		e.hasLastOut = true
	}
	return out
}

// Layout implements Widget.
// The child's Env is what CurrentEnv returns while the child lays out, and
// again while it paints.
func (e *EnvWidget) Layout(c Constraints, env Env) Size {
	env = e.apply(env)
	env.src = e
	e.env, e.laid = env, true
	defer enterEnv(env).leave()
	return MeasureWidget(e.child, c, env)
}

// Baseline implements Baseliner: the child's.
func (e *EnvWidget) Baseline() (float64, bool) { return BaselineOf(e.child) }

// ProxyChild implements ProxyWidget so RoleOf transparently sees through
// Provide, WithEnv, and Directionality.
func (e *EnvWidget) ProxyChild() Widget {
	if e == nil {
		return nil
	}
	return e.child
}

// ProxyChildIn implements EnvProxyWidget so RoleOfIn applies this widget's
// environment transform before descending into its child.
func (e *EnvWidget) ProxyChildIn(env Env) (Widget, Env) {
	if e == nil {
		return nil, env
	}
	if e.with != nil {
		env = e.apply(env)
	}
	return e.child, env
}

// Paint implements Widget.
func (e *EnvWidget) Paint(dst *Canvas, r Rect) {
	if e.laid {
		defer envScope{canvasWorld(dst), e.env, true}.enter().leave()
	}
	dst.Paint(e.child, r)
}

// EnvColor is a color the Env holds, such as a theme's primary color. A
// widget given one resolves it against the Env it is laid out in, so the
// widget follows a theme switch, or a subtree's own theme, without being
// rebuilt. Its RGBA is the value in the application's environment, for code
// that draws it without an Env.
//
// An EnvColor is compared with ==, as every color property is, so it must
// be comparable; the theme package's tokens are.
type EnvColor interface {
	color.Color
	Resolve(env Env) color.Color
}

// ResolveColor returns c as env has it: an EnvColor's value there, and any
// other color as it is. A custom widget that takes a color resolves it this
// way in Layout and paints the result.
func ResolveColor(c color.Color, env Env) color.Color {
	if e, ok := c.(EnvColor); ok {
		return e.Resolve(env)
	}
	return c
}

// IsEnvColor reports whether c is an EnvColor, which a widget can only
// paint once layout has resolved it.
func IsEnvColor(c color.Color) bool {
	_, ok := c.(EnvColor)
	return ok
}

// Styling has three layers. A TextStyle is a value: build one, merge others
// onto it, hand it to Text or Styled. An Env flows down the tree at layout
// time, so a Styled container sets the text style every descendant starts
// from, the way CSS inherits font and color. Design systems can provide
// additional typed values through EnvKey without coupling the core to them.

// ItalicState controls font slant on a TextStyle. The zero value
// (ItalicInherit) inherits from the parent style; ItalicNormal explicitly
// clears an inherited italic; ItalicOn enables italic.
type ItalicState uint8

const (
	ItalicInherit ItalicState = iota
	ItalicNormal
	ItalicOn
)

// TextStyle describes how text is drawn. The zero value of a field means
// "inherit": Merge lets a set field win over an unset one, and Text resolves
// what is still unset from the Env and then from built-in defaults.
type TextStyle struct {
	Font  *Font
	Color color.Color
	Size  float64 // pixels
	// LineHeight is the height of a line as a multiple of Size, as CSS's
	// line-height: a Text or RichText it was set for, by its own style or
	// an inherited one, makes every line a box that high with the glyphs
	// centered in it. Unset, text is as tall as its glyphs, with 1.2 times
	// the size between baselines.
	LineHeight float64
	// Tracking is the space added after each letter as a multiple of
	// Size, as CSS letter-spacing in em is: -0.025 sets a heading tight,
	// 0.1 a shortcut hint wide. Text is measured, wrapped, hit and drawn
	// with it. Zero inherits.
	Tracking float64
	Weight   FontWeight // drawn with the Font's face nearest this weight
	// Italic controls whether the text is drawn in its font's italic (see
	// Font.WithItalic), as CSS font-style does. Zero (ItalicInherit) inherits
	// from the parent style; ItalicNormal forces upright; ItalicOn selects
	// italic.
	Italic ItalicState
}

// equalColor compares two colors: EnvColors compare by token identity rather
// than root-theme RGBA, and concrete colors compare by RGBA channels with nil
// and typed-nil guards.
func equalColor(a, b color.Color) bool {
	aNil, bNil := isNilColor(a), isNilColor(b)
	if aNil || bNil {
		return aNil && bNil
	}
	if IsEnvColor(a) || IsEnvColor(b) {
		return xutil.Same(a, b)
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

func isNilColor(c color.Color) bool {
	if c == nil {
		return true
	}
	switch c.(type) {
	case color.RGBA, color.NRGBA, color.RGBA64, color.NRGBA64, color.Gray, color.Gray16, color.Alpha, color.Alpha16:
		return false
	}
	v := reflect.ValueOf(c)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}

// Equal reports whether s and o draw the same: the same Font, size, line
// height, weight, tracking and slant, and colors that draw alike.
func (s TextStyle) Equal(o TextStyle) bool {
	if s.Font != o.Font || s.Size != o.Size || s.LineHeight != o.LineHeight || s.Weight != o.Weight || s.Tracking != o.Tracking || s.Italic != o.Italic {
		return false
	}
	return equalColor(s.Color, o.Color)
}

func init() {
	property.RegisterEqual(TextStyle.Equal)
	property.RegisterEqual(equalColor)
}

// Merge returns s with every set field of o laid over it.
func (s TextStyle) Merge(o TextStyle) TextStyle {
	if o.Font != nil {
		s.Font = o.Font
	}
	if o.Size != 0 {
		s.Size = o.Size
	}
	if o.Color != nil {
		s.Color = o.Color
	}
	if o.LineHeight != 0 {
		s.LineHeight = o.LineHeight
	}
	if o.Weight != 0 {
		s.Weight = o.Weight
	}
	if o.Tracking != 0 {
		s.Tracking = o.Tracking
	}
	if o.Italic != ItalicInherit {
		s.Italic = o.Italic
	}
	return s
}

// resolved fills what is still unset with the built-in defaults.
func (s TextStyle) resolved() TextStyle {
	if s.Font == nil {
		s.Font = fallbackFont()
	}
	if s.Italic == ItalicOn {
		s.Font = s.Font.italicFace()
	}
	if s.Size == 0 {
		s.Size = DefaultTextSize
	}
	if s.Color == nil {
		s.Color = color.Black
	}
	if s.LineHeight == 0 {
		s.LineHeight = 1.2
	}
	return s
}

func (e Env) world() *world {
	if e.w != nil {
		return e.w
	}
	return activeWorld()
}

// Env is the set of inherited values a widget lays out under. The runtime
// hands the root one to the tree; containers pass it down unchanged, and
// Styled or Provide hand their child a modified copy. It is a value: adding
// to it never changes the parent's.
type Env struct {
	w       *world
	src     *EnvWidget // innermost EnvWidget (or loop root sentinel) this Env came from
	vals    *envTable
	text    TextStyle
	present uint64 // exact presence bitset for EnvKey IDs 0..63 stored in vals
	rev     uint64 // advanced by every change; Cached compares it
}

// envRev numbers every distinct Env, so a layout cache can tell whether
// anything inherited changed without comparing the values themselves.
var envRev atomic.Uint64

func nextRev() uint64 { return envRev.Add(1) }

// envTable is a 1-level POPCNT-indexed immutable bitmap-array holding up to 64
// dense EnvKey values contiguously in ascending key-ID order (plus an optional
// overflow table for process key IDs >= 64). Ordering ext before vals keeps GC
// ptrdata to 16 bytes (ext pointer + vals.ptr).
type envTable struct {
	ext    *envExtTable // nil unless any key with seq >= 64 is present
	vals   []any        // densely packed in popcount order of mask
	mask   uint64       // exact presence bitset for key IDs 0..63
	vpMask uint64       // exact bitset of present keys in 0..63 storing *trackedViewport
}

type envExt struct {
	key *byte
	val any
}

type envExtTable struct {
	entries []envExt
	hasVP   bool
}

func (t *envTable) len() int {
	if t == nil {
		return 0
	}
	n := len(t.vals)
	if t.ext != nil {
		n += len(t.ext.entries)
	}
	return n
}

var envKeyIDBySeq [64]atomic.Pointer[byte]

// trackedViewport wraps a viewportValue stored in envNode.val alongside its
// read flag so non-viewport envNodes stay 32 B and persistent copies share the
// same read bit by pointer.
type trackedViewport struct {
	val  any
	read atomic.Bool

	// Set in a fork: the binding as of the last layout, which a read
	// answers with, and the one this was forked from; see
	// InternalViewportFork.
	now  *atomic.Pointer[trackedViewport]
	from *trackedViewport
}

// get returns the value, noting that it was read when observe is set.
func (tv *trackedViewport) get(observe bool) any {
	if observe {
		for t := tv; t != nil; t = t.from {
			t.read.Store(true)
		}
	}
	if tv.now != nil {
		return tv.now.Load().val
	}
	return tv.val
}

// Text returns the inherited text style, the base a Text merges its own
// style onto.
func (e Env) Text() TextStyle { return e.text }

// ResolveText returns the style a Text with style s draws in under e: s
// merged onto the inherited style, unset fields filled with the defaults
// and the size multiplied by TextScale. A custom widget keeps it from
// Layout to draw a label with Canvas.DrawText in Paint.
func (e Env) ResolveText(s TextStyle) TextStyle {
	r := e.text.Merge(s).resolved()
	r.Size *= e.TextScale()
	r.Color = ResolveColor(r.Color, e)
	return r
}

// WithText returns e with s merged onto the inherited text style.
func (e Env) WithText(s TextStyle) Env {
	return e.WithTextReplaced(e.text.Merge(s))
}

// sameTextStyle reports whether a and b are identical TextStyle values,
// matching xutil.Same(a, b) without boxing either struct onto the heap.
func sameTextStyle(a, b TextStyle) bool {
	if a.Font != b.Font || a.Size != b.Size || a.LineHeight != b.LineHeight ||
		a.Weight != b.Weight || a.Tracking != b.Tracking || a.Italic != b.Italic {
		return false
	}
	if a.Color == nil || b.Color == nil {
		return a.Color == nil && b.Color == nil
	}
	switch ca := a.Color.(type) {
	case color.RGBA:
		cb, ok := b.Color.(color.RGBA)
		return ok && ca == cb
	case color.NRGBA:
		cb, ok := b.Color.(color.NRGBA)
		return ok && ca == cb
	case color.Gray:
		cb, ok := b.Color.(color.Gray)
		return ok && ca == cb
	case color.RGBA64:
		cb, ok := b.Color.(color.RGBA64)
		return ok && ca == cb
	case color.NRGBA64:
		cb, ok := b.Color.(color.NRGBA64)
		return ok && ca == cb
	case color.Gray16:
		cb, ok := b.Color.(color.Gray16)
		return ok && ca == cb
	case color.Alpha:
		cb, ok := b.Color.(color.Alpha)
		return ok && ca == cb
	case color.Alpha16:
		cb, ok := b.Color.(color.Alpha16)
		return ok && ca == cb
	}
	return xutil.Same(a.Color, b.Color)
}

// WithTextReplaced replaces the inherited text style, including zero fields.
// Use WithText to merge a partial style instead.
func (e Env) WithTextReplaced(s TextStyle) Env {
	if sameTextStyle(s, e.text) {
		return e
	}
	if !isHashable(s.Color) {
		out := e
		out.text, out.rev = s, nextRev()
		return out
	}
	m := &e.world().envMemo
	lastKey := derivedKey{from: e.rev, key: textKey, val: envLastDerived{}}
	m.mu.Lock()
	if last, ok := m.getLocked(lastKey); ok && sameTextStyle(last.text, s) {
		m.mu.Unlock()
		last.w, last.src = e.w, e.src
		return last
	}
	k := derivedKey{e.rev, textKey, s}
	if out, ok := m.getLocked(k); ok {
		m.putLocked(lastKey, out)
		m.mu.Unlock()
		out.w, out.src = e.w, e.src
		return out
	}
	out := e
	out.text, out.rev = s, nextRev()
	m.putLocked(k, out)
	m.putLocked(lastKey, out)
	m.mu.Unlock()
	return out
}

var textKey = new(byte)

// TextScaleKey holds the factor every Text and widget.TextInput multiplies its
// size by, for a user who asked for larger text: Provide it above the tree
// or a subtree. Env.TextScale reads it, 1 by default.
var TextScaleKey = NewEnvKey[float64]("text scale")

// InputDisabledKey disables widget.TextInput editing in a subtree without replacing the
// editor's own Disabled or BindDisabled setting. Containers combine inherited
// and local values with OR; false must not enable an already-disabled ancestor.
var InputDisabledKey = NewEnvKey[bool]("input disabled")

// InertKey forcibly suppresses input and focus in a subtree. Like
// InputDisabledKey, it is cumulative OR: once true in an ancestor, a
// descendant cannot clear it. Wrap a subtree with Inert(w) and read it via
// Env.Inert().
var InertKey = NewEnvKey[bool]("inert")

// DisabledKey carries overridable visual/control disabled state down a
// subtree. Unlike InertKey and InputDisabledKey, a descendant may explicitly
// override DisabledKey back to false. Read it via Env.Disabled().
var DisabledKey = NewEnvKey[bool]("disabled")

// WindowKey holds the active *Window when a tree lays out inside a Window or
// WindowProbe. Read it safely with LookupWindow(env).
var WindowKey = NewEnvKey[*Window]("window")

// Inert wraps w so that input and focus are forcibly suppressed for its entire
// subtree. Once Inert is applied to an ancestor, descendants cannot clear it.
func Inert(w Widget) Widget {
	return Provide(InertKey, true, w)
}

// Inert reports whether input and focus are forcibly suppressed for the subtree
// under e via either InertKey or InputDisabledKey.
func (e Env) Inert() bool {
	if v, _ := e.Get(InertKey); v {
		return true
	}
	v, _ := e.Get(InputDisabledKey)
	return v
}

// Disabled reports whether controls under e inherit a disabled state via
// DisabledKey. Unlike Inert, DisabledKey is overridable by descendants.
func (e Env) Disabled() bool {
	v, _ := e.Get(DisabledKey)
	return v
}

// LookupWindow returns the *Window stored in env, if any. Inside a Window or
// WindowProbe layout pass, frameLoop provides WindowKey automatically; outside
// a window context (such as a headless Probe or a bare Env) it returns
// (nil, false).
func LookupWindow(env Env) (*Window, bool) {
	w, ok := env.Get(WindowKey)
	if !ok || w == nil {
		return nil, false
	}
	return w, true
}

// ReducedMotionKey asks widgets not to animate: transitions land at once,
// eased motions jump. Provide it above the tree; Env.Motion reads it.
var ReducedMotionKey = NewEnvKey[bool]("reduced motion")

// DecorativePausedKey asks endless decorative animations (infinite SVGs,
// repeating Timelines, carousel autoplay) to pause in place and stop waking
// frames, while leaving progress indicators (Spinner, Skeleton) and finite
// transitions running. Managed automatically by Config.IdleMotion, or provided
// explicitly for a subtree.
var DecorativePausedKey = NewEnvKey[bool]("decorative motion paused")

// TextScale returns the factor text sizes are multiplied by under e.
func (e Env) TextScale() float64 {
	if s, ok := e.Get(TextScaleKey); ok && s > 0 {
		return s
	}
	return 1
}

// ReducedMotion reports whether the tree under e asked for no animation.
func (e Env) ReducedMotion() bool {
	r, _ := e.Get(ReducedMotionKey)
	return r
}

// DecorativePaused reports whether endless decorative animations under e are
// paused (e.g. by Config.IdleMotion). Progress indicators and finite
// transitions should ignore this and follow ReducedMotion instead.
func (e Env) DecorativePaused() bool {
	p, _ := e.Get(DecorativePausedKey)
	return p
}

// DecorativePausedOr reports whether endless decorative animations under e are
// paused, honoring an explicit DecorativePausedKey (true or false) on e and
// falling back to fallback (typically DecorativePaused()) when unset.
func (e Env) DecorativePausedOr(fallback bool) bool {
	if p, ok := e.Get(DecorativePausedKey); ok {
		return p
	}
	return fallback
}

// Motion returns d, or zero when the tree under e asked for reduced
// motion: what a widget hands to Ease or a Transition.
func (e Env) Motion(d time.Duration) time.Duration {
	if e.ReducedMotion() {
		return 0
	}
	return d
}

var envKeyMaskSeq atomic.Uint64

func allocEnvKeyID() (*byte, uint64) {
	id := new(byte)
	seq := envKeyMaskSeq.Add(1) - 1
	if seq < 64 {
		envKeyIDBySeq[seq].Store(id)
		return id, uint64(1) << seq
	}
	return id, 0
}

// EnvKey names a value that can travel down the tree in an Env. Make one per
// concept with NewEnvKey; the type parameter keeps reads and writes in step.
type EnvKey[T any] struct {
	id       *byte
	mask     uint64 // exact single-bit mask for key IDs 0..63, or 0 for ext keys (>= 64)
	name     string
	same     *envSame[T] // custom equality for NewEnvKeyFunc; nil for NewEnvKey
	eq       *envSame[T] // zero-boxing == for safeHash NewEnvKey keys
	safeHash bool        // T is always safely comparable as a map key without runtime inspection
}

// NewEnvKey creates a distinct EnvKey for a comparable value type; name is for
// messages only. For non-comparable types (slices, maps, funcs), use
// NewEnvKeyFunc.
func NewEnvKey[T comparable](name string) EnvKey[T] {
	id, mask := allocEnvKeyID()
	safe := safeComparableType(reflect.TypeFor[T]())
	var eq *envSame[T]
	if safe {
		eq = &envSame[T]{fn: func(a, b T) bool { return a == b }}
	}
	return EnvKey[T]{
		id:       id,
		mask:     mask,
		name:     name,
		eq:       eq,
		safeHash: safe,
	}
}

// NewEnvKeyFunc is NewEnvKey for values whose == is not what equal means,
// as for a pointer to a value that is the same as another when what they
// point to is. With takes same in place of ==: storing a value same to
// the one there leaves the Env unchanged, and storing one same to a value
// stored before under the same parent gives back that Env, revision and
// value included, so the caches below hold and the first value stays the
// one read. same must not panic.
func NewEnvKeyFunc[T any](name string, same func(a, b T) bool) EnvKey[T] {
	id, mask := allocEnvKeyID()
	return EnvKey[T]{id: id, mask: mask, name: name, same: &envSame[T]{same}}
}

// envSame holds an EnvKey's equality behind a pointer, so EnvKeys stay
// comparable.
type envSame[T any] struct{ fn func(a, b T) bool }

// equal reports whether With treats a and b as the same value.
func (k EnvKey[T]) equal(a, b T) bool {
	if k.same != nil {
		return k.same.fn(a, b)
	}
	if k.eq != nil {
		return k.eq.fn(a, b)
	}
	return xutil.Same(a, b)
}

// With returns e with v stored under k for the subtree below. Storing the
// value already there, by ==, leaves e unchanged, and storing the value
// stored last frame under the same parent yields the same revision, so
// caches below a Provide rebuilt every frame hold. InputDisabledKey and
// InertKey are cumulative: once true in an ancestor, a descendant cannot clear
// them.
func (e Env) With[T any](k EnvKey[T], v T) Env {
	if k.id == InputDisabledKey.id {
		if disabled, _ := e.Get(InputDisabledKey); disabled {
			return e
		}
	}
	if k.id == InertKey.id {
		if inert, _ := e.Get(InertKey); inert {
			return e
		}
	}
	cur, exists := e.lookup(k, false)
	if exists && k.equal(cur, v) {
		return e
	}
	if k.same != nil {
		return e.withSame(k, v, exists)
	}
	// The memo below is found by v as an any, which boxing a value that
	// is not a pointer allocates. The Env last derived from e under k is
	// found without: when it holds v already, as it does on a frame where
	// nothing changed, it is the answer.
	m := &e.world().envMemo
	lastKey := derivedKey{from: e.rev, key: k.id, val: envLastDerived{}}
	m.mu.Lock()
	if last, ok := m.getLocked(lastKey); ok {
		if lv, _ := last.lookup(k, false); k.equal(lv, v) {
			m.mu.Unlock()
			last.w, last.src = e.w, e.src
			return last
		}
	}
	out := e.deriveLocked(m, k.id, k.mask, v, exists, k.safeHash)
	m.putLocked(lastKey, out)
	m.mu.Unlock()
	return out
}

// envLastDerived marks the memo entry of the Env last derived from a
// parent under a key, apart from the entries of the values derived.
type envLastDerived struct{}

// deriveLocked returns e with val stored under key while m.mu is held: the Env
// derived the same way before, if the memo has it. exists says whether e stores
// a value under key already.
func (e Env) deriveLocked(m *envMemo, key *byte, mask uint64, val any, exists, safeHash bool) Env {
	hashable := safeHash || isHashable(val)
	if hashable {
		if out, ok := m.getLocked(derivedKey{e.rev, key, val}); ok {
			out.w, out.src = e.w, e.src
			return out
		}
	}
	out := e
	stored := val
	isVP := false
	if _, ok := val.(viewportValue); ok && e.w != nil {
		stored = &trackedViewport{val: val}
		isVP = true
	}
	out.vals = withEnvTable(e.vals, key, mask, stored, isVP)
	out.present = e.present | mask
	out.rev = nextRev()
	if hashable {
		m.putLocked(derivedKey{e.rev, key, val}, out)
	}
	return out
}

// withSame is With for a key with its own equality, which a map cannot
// hash by: the Envs derived from e under k are kept in a list and found by
// k.same.
func (e Env) withSame[T any](k EnvKey[T], v T, exists bool) Env {
	m := &e.world().envMemo.same
	key := derivedKey{from: e.rev, key: k.id}
	match := func(prev any) bool { return k.same.fn(prev.(T), v) }
	if out, ok := m.find(key, match); ok {
		out.w, out.src = e.w, e.src
		return out
	}
	out := e
	out.vals = withEnvTable(e.vals, k.id, k.mask, v, false)
	out.present = e.present | k.mask
	out.rev = nextRev()
	out = m.insert(key, v, out, match)
	out.w, out.src = e.w, e.src
	return out
}

// withEnvTable returns a new immutable envTable with (key, value) inserted or
// replaced persistently without mutating t.
func withEnvTable(t *envTable, key *byte, mask uint64, value any, isVP bool) *envTable {
	if mask != 0 {
		if t == nil {
			var vp uint64
			if isVP {
				vp = mask
			}
			return &envTable{vals: []any{value}, mask: mask, vpMask: vp}
		}
		idx := bits.OnesCount64(t.mask & (mask - 1))
		var vals []any
		if t.mask&mask != 0 {
			vals = make([]any, len(t.vals))
			copy(vals, t.vals)
			vals[idx] = value
		} else {
			vals = make([]any, len(t.vals)+1)
			copy(vals[:idx], t.vals[:idx])
			vals[idx] = value
			copy(vals[idx+1:], t.vals[idx:])
		}
		vp := t.vpMask
		if isVP {
			vp |= mask
		} else {
			vp &^= mask
		}
		return &envTable{ext: t.ext, vals: vals, mask: t.mask | mask, vpMask: vp}
	}
	// Overflow path for EnvKey IDs >= 64.
	var oldEntries []envExt
	var oldHasVP bool
	if t != nil && t.ext != nil {
		oldEntries = t.ext.entries
		oldHasVP = t.ext.hasVP
	}
	found := -1
	for i := range oldEntries {
		if oldEntries[i].key == key {
			found = i
			break
		}
	}
	var entries []envExt
	if found >= 0 {
		entries = make([]envExt, len(oldEntries))
		copy(entries, oldEntries)
		entries[found].val = value
	} else {
		entries = make([]envExt, len(oldEntries)+1)
		copy(entries, oldEntries)
		entries[len(oldEntries)] = envExt{key: key, val: value}
	}
	hasVP := oldHasVP || isVP
	if !isVP && found >= 0 && oldHasVP {
		hasVP = false
		for i := range entries {
			if _, ok := entries[i].val.(*trackedViewport); ok {
				hasVP = true
				break
			}
		}
	}
	ext := &envExtTable{entries: entries, hasVP: hasVP}
	if t == nil {
		return &envTable{ext: ext}
	}
	return &envTable{ext: ext, vals: t.vals, mask: t.mask, vpMask: t.vpMask}
}

// derivedKey names an Env derived from another: the parent's revision and
// what was added.
type derivedKey struct {
	from uint64
	key  any
	val  any
}

// envMemo remembers derived Envs, so the same derivation yields the same
// revision every time it is made and a Cached below it holds. Each world
// keeps its own, written from derive on the goroutine running that world's
// frames. A revision names one Env across every world, so an Env derived in
// one is never mistaken for another's.
//
// Entries age by how many new ones arrive, not by frames: a subtree a
// Cached skipped derives nothing for as long as it is skipped, and when it
// is next laid out it must find its Envs again, or it mints new revisions
// and every cache inside it misses. So an entry lives in two generations.
// One that is used moves into the current one; the current one becomes the
// old one once it is as large as the old one, and whatever the old one
// still held then is dropped. A tree that stops deriving new Envs keeps all
// of its own, and the memo stays within about twice what is in use.
type envMemo struct {
	mu        sync.Mutex
	cur, prev map[derivedKey]Env
	same      envMemoSame // for keys with their own equality
}

// derivedSame is an Env derived with a value of a key with its own
// equality.
type derivedSame struct {
	val any
	out Env
}

// envSameMax bounds the values remembered for one key under one parent:
// enough for every theme an app derives in one place, with room to spare,
// while a value that changes every frame churns through it.
const envSameMax = 64

// envMemoSame is envMemo for keys with their own equality: the Envs
// derived from one parent under one key, most recent first, found by the
// key's equality. It ages as envMemo does.
type envMemoSame struct {
	mu        sync.Mutex
	cur, prev map[derivedKey][]derivedSame
}

func (m *envMemoSame) find(k derivedKey, match func(any) bool) (Env, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	derived, ok := m.cur[k]
	if !ok {
		derived, ok = m.prev[k]
		if !ok {
			return Env{}, false
		}
		m.putLocked(k, derived)
	}
	for i, d := range derived {
		if match(d.val) {
			if i > 0 { // most recent first, so the one in use is found at once
				copy(derived[1:i+1], derived[:i])
				derived[0] = d
			}
			return d.out, true
		}
	}
	return Env{}, false
}

func (m *envMemoSame) insert(k derivedKey, val any, out Env, match func(any) bool) Env {
	m.mu.Lock()
	defer m.mu.Unlock()
	derived, ok := m.cur[k]
	if !ok {
		derived = m.prev[k]
	}
	for i, d := range derived {
		if match(d.val) {
			if i > 0 {
				copy(derived[1:i+1], derived[:i])
				derived[0] = d
			}
			if !ok {
				m.putLocked(k, derived)
			}
			return d.out
		}
	}
	if len(derived) == envSameMax {
		derived = derived[:envSameMax-1]
	}
	next := make([]derivedSame, 1+len(derived))
	next[0] = derivedSame{val: val, out: out}
	copy(next[1:], derived)
	m.putLocked(k, next)
	return out
}

func (m *envMemoSame) putLocked(k derivedKey, d []derivedSame) {
	if m.cur == nil {
		m.cur = map[derivedKey][]derivedSame{}
	}
	if _, ok := m.cur[k]; !ok && len(m.cur) >= max(envMemoMin, len(m.prev)) {
		m.prev, m.cur = m.cur, m.prev
		if m.cur == nil {
			m.cur = map[derivedKey][]derivedSame{}
		}
		clear(m.cur)
	}
	m.cur[k] = d
}

// envMemoMin is the size below which the memo never ages anything out.
const envMemoMin = 256

func (m *envMemo) get(k derivedKey) (Env, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getLocked(k)
}

func (m *envMemo) getLocked(k derivedKey) (Env, bool) {
	if out, ok := m.cur[k]; ok {
		return out, true
	}
	out, ok := m.prev[k]
	if ok {
		m.putLocked(k, out)
	}
	return out, ok
}

func (m *envMemo) put(k derivedKey, e Env) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.putLocked(k, e)
}

func (m *envMemo) putLocked(k derivedKey, e Env) {
	if m.cur == nil {
		m.cur = map[derivedKey]Env{}
	}
	if _, ok := m.cur[k]; !ok && len(m.cur) >= max(envMemoMin, len(m.prev)) {
		m.prev, m.cur = m.cur, m.prev
		if m.cur == nil {
			m.cur = map[derivedKey]Env{}
		}
		clear(m.cur)
	}
	m.cur[k] = e
}

var autoKeyType atomic.Pointer[reflect.Type]

func isFastHashableKind(k reflect.Kind) bool {
	switch k {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan,
		reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.String:
		return true
	}
	return false
}

// isHashable reports whether val can be used inside a map key without panicking.
func isHashable(val any) bool {
	if val == nil {
		return true
	}
	switch v := val.(type) {
	case bool, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64, uintptr,
		float32, float64, complex64, complex128,
		string, time.Duration, TextDirection,
		color.RGBA, color.NRGBA, color.Gray, envLastDerived,
		*CachedWidget:
		return true
	case TextStyle:
		return isHashable(v.Color)
	case EditorStyle:
		return isHashable(v.Muted) && isHashable(v.Selection)
	case ScrollStyle:
		return isHashable(v.Color) && isHashable(v.HoverColor)
	case ShadowStyle:
		return isHashable(v.Color)
	}
	t := reflect.TypeOf(val)
	k := t.Kind()
	if isFastHashableKind(k) {
		return true
	}
	switch k {
	case reflect.Slice, reflect.Map, reflect.Func:
		return false
	case reflect.Struct:
		if ak := autoKeyType.Load(); ak != nil && t == *ak {
			f := reflect.ValueOf(val).Field(0)
			if f.IsNil() {
				return true
			}
			elem := f.Elem()
			if isFastHashableKind(elem.Kind()) {
				return true
			}
			return isHashableValue(elem)
		}
		if t.PkgPath() == reactivePkgPath && t.Name() == "autoKey" &&
			t.NumField() == 3 && t.Field(0).Type.Kind() == reflect.Interface &&
			t.Field(1).Type.Kind() == reflect.String && t.Field(2).Type.Kind() == reflect.Int32 {
			tt := t
			autoKeyType.Store(&tt)
			f := reflect.ValueOf(val).Field(0)
			if f.IsNil() {
				return true
			}
			elem := f.Elem()
			if isFastHashableKind(elem.Kind()) {
				return true
			}
			return isHashableValue(elem)
		}
		if !t.Comparable() {
			return false
		}
		fields := checkFieldsForStruct(t)
		if len(fields) == 0 {
			return true
		}
		v := reflect.ValueOf(val)
		for _, i := range fields {
			if !isHashableValue(v.Field(i)) {
				return false
			}
		}
		return true
	}
	if !t.Comparable() {
		return false
	}
	if safeComparableType(t) {
		return true
	}
	return isHashableValue(reflect.ValueOf(val))
}

var safeComparableTypes sync.Map // reflect.Type -> bool

// structCheckFields maps a comparable struct reflect.Type that is NOT unconditionally
// safeComparableType to the indices of fields that need per-value inspection (e.g.
// interface fields or nested structs containing interfaces).
var structCheckFields sync.Map // reflect.Type -> []int

func safeComparableType(t reflect.Type) bool {
	if t == nil {
		return false
	}
	if v, ok := safeComparableTypes.Load(t); ok {
		return v.(bool)
	}
	var safe bool
	switch t.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.String, reflect.Pointer, reflect.UnsafePointer, reflect.Chan:
		safe = true
	case reflect.Array:
		safe = safeComparableType(t.Elem())
	case reflect.Struct:
		safe = true
		for i := range t.NumField() {
			if !safeComparableType(t.Field(i).Type) {
				safe = false
				break
			}
		}
	}
	safeComparableTypes.Store(t, safe)
	return safe
}

func checkFieldsForStruct(t reflect.Type) []int {
	if v, ok := structCheckFields.Load(t); ok {
		return v.([]int)
	}
	var idxs []int
	for i := range t.NumField() {
		if !safeComparableType(t.Field(i).Type) {
			idxs = append(idxs, i)
		}
	}
	structCheckFields.Store(t, idxs)
	return idxs
}

func isHashableValue(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	switch v.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.String, reflect.Pointer, reflect.UnsafePointer, reflect.Chan:
		return true
	case reflect.Interface:
		return v.IsNil() || isHashableValue(v.Elem())
	case reflect.Array:
		return hashableArray(v)
	case reflect.Struct:
		return hashableStruct(v)
	default:
		return false
	}
}

// hashableArray reports whether the array v can be a map key: of a
// comparable type, and either of an element type no value of which panics
// when compared or holding no element that does.
func hashableArray(v reflect.Value) bool {
	t := v.Type()
	if !t.Comparable() {
		return false
	}
	if safeComparableType(t.Elem()) {
		return true
	}
	for i := range v.Len() {
		if !isHashableValue(v.Index(i)) {
			return false
		}
	}
	return true
}

// hashableStruct reports whether the struct v can be a map key: of a
// comparable type, and either of a type no value of which panics when
// compared or holding no field that does.
func hashableStruct(v reflect.Value) bool {
	t := v.Type()
	if !t.Comparable() {
		return false
	}
	if safeComparableType(t) {
		return true
	}
	for _, i := range checkFieldsForStruct(t) {
		if !isHashableValue(v.Field(i)) {
			return false
		}
	}
	return true
}

// Get returns the nearest value stored under k, if any ancestor set one.
func (e Env) Get[T any](k EnvKey[T]) (T, bool) {
	return e.lookup(k, true)
}

// With compares bindings without consuming them. Only a caller reading
// the viewport makes a cache depend on its position.
func (e Env) lookup[T any](k EnvKey[T], observe bool) (T, bool) {
	if k.mask != 0 {
		if e.present&k.mask == 0 {
			var zero T
			return zero, false
		}
		t := e.vals
		idx := bits.OnesCount64(e.present & (k.mask - 1))
		v := t.vals[idx]
		if t.vpMask&k.mask != 0 {
			return v.(*trackedViewport).get(observe).(T), true
		}
		return v.(T), true
	}
	if e.vals != nil && e.vals.ext != nil {
		for _, ent := range e.vals.ext.entries {
			if ent.key == k.id {
				if tv, ok := ent.val.(*trackedViewport); ok {
					return tv.get(observe).(T), true
				}
				return ent.val.(T), true
			}
		}
	}
	var zero T
	return zero, false
}

type viewportValue interface{ GGUIViewport(widgetseal.Token) }

// InternalViewportFork gives what is laid out below a widget that reads
// viewport bindings to choose what that is, as a virtualized list does its
// rows, bindings of its own to read. A cache there that never looks at them
// holds as the window moves, though the widget above looked. The widget
// keeps the fork from layout to layout. It is for this module's widgets.
type InternalViewportFork struct {
	from uint64 // the revision of the Env that env was forked from
	env  Env
	live []liveBinding
}

// liveBinding is where the binding of key now is, for every Env a fork made.
type liveBinding struct {
	key *byte
	now *atomic.Pointer[trackedViewport]
}

// Env returns env with its viewport bindings forked. Reading one marks the
// binding it was forked from too, for the caches between here and the
// Scroll. What holds is not given the Env of the next step, so one it kept,
// to ask as it paints or is clicked, answers with where the window is as of
// this layout and not of its own.
func (f *InternalViewportFork) Env(env Env, _ widgetseal.Token) Env {
	t := env.vals
	if t == nil {
		return env
	}
	hasExtVP := t.ext != nil && t.ext.hasVP
	if t.vpMask == 0 && !hasExtVP {
		return env
	}
	// Laid out again under one Env, what is below has one too: a cache
	// whose content did look holds until the window moves.
	if f.from == env.rev && f.env.w == env.w {
		out := f.env
		out.src = env.src
		return out
	}
	forked := bits.OnesCount64(t.vpMask)
	if hasExtVP {
		for _, ent := range t.ext.entries {
			if _, ok := ent.val.(*trackedViewport); ok {
				forked++
			}
		}
	}
	bindings := make([]trackedViewport, 0, forked)
	vals := t.vals
	if t.vpMask != 0 {
		vals = make([]any, len(t.vals))
		copy(vals, t.vals)
		for m := t.vpMask; m != 0; m &= m - 1 {
			bit := m & -m
			idx := bits.OnesCount64(t.mask & (bit - 1))
			tv := vals[idx].(*trackedViewport)
			key := envKeyIDBySeq[bits.TrailingZeros64(bit)].Load()
			bindings = append(bindings, trackedViewport{val: tv.val, now: f.follow(key, tv), from: tv})
			vals[idx] = &bindings[len(bindings)-1]
		}
	}
	ext := t.ext
	if hasExtVP {
		entries := make([]envExt, len(t.ext.entries))
		copy(entries, t.ext.entries)
		for i := range entries {
			if tv, ok := entries[i].val.(*trackedViewport); ok {
				bindings = append(bindings, trackedViewport{val: tv.val, now: f.follow(entries[i].key, tv), from: tv})
				entries[i].val = &bindings[len(bindings)-1]
			}
		}
		ext = &envExtTable{entries: entries, hasVP: true}
	}
	out := env
	out.vals = &envTable{ext: ext, vals: vals, mask: t.mask, vpMask: t.vpMask}
	out.rev = nextRev()
	f.from, f.env = env.rev, out
	return out
}

// follow returns where the Envs of f find the binding of key, now tv. One
// forked already is followed where the fork above it is: that one is laid
// out whenever the window moves, and f's own widget may hold.
func (f *InternalViewportFork) follow(key *byte, tv *trackedViewport) *atomic.Pointer[trackedViewport] {
	if tv.now != nil {
		return tv.now
	}
	i := slices.IndexFunc(f.live, func(l liveBinding) bool { return l.key == key })
	if i < 0 {
		i = len(f.live)
		f.live = append(f.live, liveBinding{key, new(atomic.Pointer[trackedViewport])})
	}
	f.live[i].now.Store(tv)
	return f.live[i].now
}

// A scroll changes the viewport bindings on every step. During a frame,
// the loop owns the lifetime of the measured tree. Reuse a measurement
// only when the changed bindings are unobserved viewports. Persistent copies
// of a binding share its read bit, including those under nested caches.
func (e Env) onlyUnreadViewportChanged(other Env) bool {
	if e.w == nil || e.w != other.w || e.present != other.present || !sameTextStyle(e.text, other.text) {
		return false
	}
	ta, tb := e.vals, other.vals
	if ta == tb {
		return false
	}
	if ta == nil || tb == nil || ta.mask != tb.mask {
		return false
	}
	changed := false
	for i := range ta.vals {
		av, bv := ta.vals[i], tb.vals[i]
		if taVP, ok := av.(*trackedViewport); ok {
			if tbVP, okB := bv.(*trackedViewport); okB {
				if taVP == tbVP {
					continue
				}
				if !taVP.read.Load() {
					changed = true
					continue
				}
				bv = tbVP.val
			}
			av = taVP.val
		} else if tbVP, okB := bv.(*trackedViewport); okB {
			bv = tbVP.val
		}
		if !xutil.Same(av, bv) {
			return false
		}
	}
	if ta.ext != tb.ext {
		var ea, eb []envExt
		if ta.ext != nil {
			ea = ta.ext.entries
		}
		if tb.ext != nil {
			eb = tb.ext.entries
		}
		if len(ea) != len(eb) {
			return false
		}
		for i := range ea {
			a, b := ea[i], eb[i]
			if a.key != b.key {
				found := -1
				for j := range eb {
					if eb[j].key == a.key {
						found = j
						break
					}
				}
				if found < 0 {
					return false
				}
				b = eb[found]
			}
			av, bv := a.val, b.val
			if taVP, ok := av.(*trackedViewport); ok {
				if tbVP, okB := bv.(*trackedViewport); okB {
					if taVP == tbVP {
						continue
					}
					if !taVP.read.Load() {
						changed = true
						continue
					}
					bv = tbVP.val
				}
				av = taVP.val
			} else if tbVP, okB := bv.(*trackedViewport); okB {
				bv = tbVP.val
			}
			if !xutil.Same(av, bv) {
				return false
			}
		}
	}
	return changed
}
