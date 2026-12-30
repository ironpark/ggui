// Package webview defines the platform driver contract for native WebView hosting
// (macOS WKWebView underlay, Windows WebView2 DirectComposition underlay, Linux
// WPEPlatform 2.0 DMA-BUF/SHM texture) and a deterministic MockDriver for tests.
package webview

import (
	"context"
	"errors"
	"image"
	"net/http"
	"sync"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

// ErrUnavailable is returned when no native web engine is available on the active
// platform or display backend (for example PlatformRemote or missing OS runtime).
var ErrUnavailable = errors.New("webview: native web engine unavailable")

// RenderMode describes how a platform WebView composites with ggui.
type RenderMode uint8

const (
	// RenderNone means no native WebView backend is available.
	RenderNone RenderMode = iota
	// RenderUnderlay composites the native WebView behind a transparent hole
	// punched in ggfx's top surface (macOS WKWebView, Windows WebView2 DComp).
	RenderUnderlay
	// RenderTexture draws the WebView's frame as a *ggfx.Image directly inside
	// ggui's canvas (Linux WPEPlatform 2.0 DMA-BUF->Vulkan or SHM).
	RenderTexture
)

func (m RenderMode) String() string {
	switch m {
	case RenderUnderlay:
		return "underlay"
	case RenderTexture:
		return "texture"
	default:
		return "none"
	}
}

// NavigationRequest describes a pending navigation passed to Config.CheckNavigate.
type NavigationRequest struct {
	URL              string
	IsMainFrame      bool
	IsExternalScheme bool
	IsPopup          bool
}

// CookieSameSite specifies the SameSite attribute of an HTTP cookie.
type CookieSameSite uint8

const (
	CookieSameSiteDefault CookieSameSite = iota
	CookieSameSiteNone
	CookieSameSiteLax
	CookieSameSiteStrict
)

func (s CookieSameSite) String() string {
	switch s {
	case CookieSameSiteNone:
		return "None"
	case CookieSameSiteLax:
		return "Lax"
	case CookieSameSiteStrict:
		return "Strict"
	default:
		return ""
	}
}

// Cookie describes an HTTP cookie that can be installed into a WebView's
// cookie store, including HttpOnly, Secure, and SameSite cookies.
type Cookie struct {
	Name     string
	Value    string
	Domain   string
	Path     string
	Expires  time.Time // zero means session cookie
	Secure   bool
	HTTPOnly bool
	SameSite CookieSameSite
}

// ExtensionSpec describes one WebExtension source (unpacked directory or
// .zip/.xpi archive containing manifest.json) to load into a WebView extension
// profile.
type ExtensionSpec struct {
	ID   string
	Path string
}

// ExtensionInfo describes a loaded WebExtension's parsed metadata and current
// toolbar action state.
type ExtensionInfo struct {
	ID             string
	Path           string
	Name           string
	Version        string
	Description    string
	HasPopup       bool
	HasOptionsPage bool
	OptionsURL     string
	ActionLabel    string
	BadgeText      string
	Icon           *image.RGBA
	Permissions    []string
	HostPatterns   []string
	Errors         []string
}

// ExtensionHooks receives asynchronous notifications from a loaded WebExtension
// profile (for example opening a new tab or updating a toolbar action badge).
type ExtensionHooks struct {
	OnOpenTab      func(url string)
	OnActionUpdate func(extensionID string)
}

// Config configures a native WebView instance's storage, proxy, and security boundaries.
type Config struct {
	StoreID             string
	Ephemeral           bool
	DataDir             string
	InitialURL          string
	InitialCookies      []Cookie
	ExtensionProfile    string
	UserAgent           string
	DevTools            bool
	AllowFileURLs       bool
	ProxyURL            string
	ProxyUser           string
	ProxyPass           string
	Restricted          bool
	BlockDirectLoopback bool
	DisableWebRTC       bool
	CustomSchemes       map[string]http.Handler
	CheckNavigate       func(NavigationRequest) bool
	// CheckCertError is invoked, off the platform main thread, when a TLS
	// server certificate for host fails system validation with err. Returning
	// true grants an exception for that one challenge. A nil CheckCertError
	// rejects every invalid certificate (fail closed), as returning false does.
	CheckCertError func(host string, err error) bool
}

// HostTarget identifies the host window surfaces a WebView attaches to.
type HostTarget struct {
	Platform     native.Platform
	WindowHandle uintptr
	ContentView  uintptr
	RenderView   uintptr
	Scale        float64
	Generation   uint64
}

// KeyEvent carries a keyboard chord intercepted from a focused native WebView,
// as ggui names keys: Key is a ggwd.Key (whose zero value is KeyA, a real key)
// and Mods the modifiers held with it.
type KeyEvent struct {
	Key    ggwd.Key
	Mods   ggwd.Mods
	Repeat bool
}

// Callbacks receives asynchronous state updates from a native View.
// Every callback carries the HostTarget.Generation under which it was installed
// so the logical controller can discard stale callbacks after reparenting.
// Unless a callback says otherwise it may be invoked from any goroutine.
type Callbacks struct {
	OnURL      func(gen uint64, rawURL string)
	OnTitle    func(gen uint64, title string)
	OnLoading  func(gen uint64, loading bool)
	OnProgress func(gen uint64, progress float64)
	OnNavState func(gen uint64, canBack, canFwd bool)
	OnError    func(gen uint64, msg string)
	OnFocus    func(gen uint64)
	OnBlur     func(gen uint64)
	OnPopup    func(gen uint64, child View, url string)
	// OnClosed reports that the page closed its own view (window.close()). A
	// view that closed before any Callbacks were bound to it, as a popup does
	// between OnPopup and its first Reparent, buffers the close and replays it
	// from Reparent; see PopupCloseBinder for the path that does not wait.
	OnClosed func(gen uint64)

	// ShouldInterceptKey is called synchronously on the platform main thread from
	// native key handlers (e.g. performKeyEquivalent: / keyDown:) to decide whether
	// ggui should consume the chord ahead of the web page. Implementations MUST be
	// lock-free/non-blocking (reading an atomic ShortcutSnapshot).
	ShouldInterceptKey func(ev KeyEvent) bool
	// OnKey is invoked when ShouldInterceptKey returns true so ggui can execute
	// the intercepted shortcut once asynchronously on the UI thread.
	OnKey func(gen uint64, ev KeyEvent)

	// OnInvalidate asks ggui to paint the view's slot again: a new frame is
	// ready for Texture (RenderTexture), or Presentable changed (a view that
	// finished creating asynchronously, or one that stopped being presentable).
	// It may be called from any goroutine, including the engine's render
	// thread, and must stay cheap for the caller: the host only marks the
	// owning window dirty and wakes its loop, and coalesces calls that arrive
	// before the next paint. A driver may call it once per produced frame.
	OnInvalidate func(gen uint64)
	// OnCrashed reports that the view's web content process failed. With fatal
	// false the engine recovered, or will without the host (a renderer the
	// engine reloads, a GPU process restart): the host only records msg as the
	// last error. With fatal true the view is dead: the host closes it, paints
	// the opaque placeholder in its slot, and creates a fresh view from the
	// last committed URL with a bounded backoff. A driver reports a crash once
	// and need not also report OnClosed for it.
	OnCrashed func(gen uint64, fatal bool, msg string)
}

// View is a live OS-level WebView instance owned by a logical WebViewController.
// SetBounds and SetVisible are invoked on the platform main thread inside the
// host surface's synchronized presentation transaction when supported.
//
// A View may implement any of the optional interfaces below (Presenter,
// PointerInputView, KeyInputView, CursorView, WindowMoveView,
// VisibleRegionView, PopupCloseBinder); the host asks for each with a type
// assertion and behaves as documented there when one is absent.
type View interface {
	// SetBounds positions the WebView's full layout viewport at bounds (logical
	// window coordinates, top-left origin) clipped to clip without reflowing the
	// web document when clip is smaller than bounds (e.g. inside a scroll view).
	SetBounds(bounds, clip image.Rectangle, scale float64)
	SetVisible(visible bool)
	// Reparent moves the view to target and replaces its callbacks with cb,
	// which carry target.Generation from then on. Because cb's owner has seen
	// none of the view's history, Reparent replays the view's current state
	// into cb before it returns or right after: OnURL, OnTitle, OnLoading,
	// OnProgress and OnNavState with their current values, and OnClosed when
	// the page closed the view while no callbacks could hear it (a popup
	// between OnPopup and its first Reparent). It returns an error when the
	// view cannot move, upon which the host closes it and creates another.
	Reparent(target HostTarget, cb Callbacks) error

	LoadURL(rawURL string)
	LoadHTML(html, baseURL string)
	Reload()
	Stop()
	Back()
	Forward()
	SetZoom(factor float64)
	// EvalJS evaluates script in the main frame and returns its completion
	// value as JSON text, the same on every backend: a string comes back
	// quoted ("\"ok\""), a number or boolean as its literal, an object or
	// array serialized, and undefined, like null, as "null". The host never
	// calls it on the UI goroutine or the platform main thread, which the
	// engine needs free to deliver the result; a backend called there anyway
	// returns an error rather than deadlock. It honours ctx's cancellation.
	EvalJS(ctx context.Context, script string) (string, error)
	// Snapshot captures the view's visible content. It shares EvalJS's
	// threading rule.
	Snapshot(ctx context.Context) (*image.RGBA, error)
	OpenDevTools()
	Focus()
	Blur()

	// Texture returns the current GPU image in RenderTexture mode, or nil in RenderUnderlay mode.
	Texture() *ggfx.Image
	Close()
}

// Presenter is an optional View interface for a view that is not always
// ready to show. Presentable reports whether the view has content the host may
// reveal: while it is false the host keeps the view hidden, paints the opaque
// placeholder in its slot and punches no transparent hole over it, publishes
// no pass-through or visible region for it, and draws no Texture. A view that
// does not implement Presenter is always presentable.
//
// Driver.Create may return such a view before the engine has finished creating
// it (WebView2 creates its controller asynchronously), which is how a driver
// avoids blocking or pumping messages inside Create. The view calls
// Callbacks.OnInvalidate when Presentable changes, either way, so that the
// host paints the slot again. Presentable is called on the UI goroutine during
// paint and must not block.
type Presenter interface {
	Presentable() bool
}

// PointerKind says what a PointerInput reports.
type PointerKind uint8

const (
	PointerMove  PointerKind = iota // the pointer moved inside the view, or drags with a button held
	PointerDown                     // Button went down
	PointerUp                       // Button came up
	PointerEnter                    // the pointer came over the view's unoccluded area
	PointerLeave                    // the pointer left it; X and Y are the last position known
)

func (k PointerKind) String() string {
	switch k {
	case PointerMove:
		return "move"
	case PointerDown:
		return "down"
	case PointerUp:
		return "up"
	case PointerEnter:
		return "enter"
	case PointerLeave:
		return "leave"
	default:
		return "unknown"
	}
}

// PointerButton names one mouse button, and with Mask one bit of the
// Buttons held in a PointerInput or WheelInput.
type PointerButton uint8

const (
	PointerButtonNone PointerButton = iota
	PointerButtonLeft
	PointerButtonMiddle
	PointerButtonRight
)

// Mask returns b's bit in a Buttons bitmask: 1 for left, 2 for middle, 4 for
// right, 0 for none.
func (b PointerButton) Mask() uint8 {
	if b == PointerButtonNone || b > PointerButtonRight {
		return 0
	}
	return 1 << (b - 1)
}

// PointerInput is one pointer event the host forwards to a PointerInputView.
// X and Y are in the view's own logical pixels, from the top-left corner of
// its bounds (the rectangle SetBounds placed, not the clip), so a view scales
// them by the SetBounds scale for device pixels.
type PointerInput struct {
	Kind PointerKind
	X, Y float64
	// Button is the button that went down or came up; PointerButtonNone for
	// the other kinds.
	Button PointerButton
	// Buttons are the buttons held once this event has happened, as
	// PointerButton.Mask bits: a PointerDown's includes its Button, a
	// PointerUp's does not.
	Buttons uint8
	// ClickCount is 1 for a PointerDown or PointerUp of a single click, 2 for
	// the second of a double click, and so on; 0 for the other kinds.
	ClickCount int
	Mods       ggwd.Mods
	// TimeMS is a monotonic timestamp in milliseconds, comparable only with
	// those of other inputs to the same process.
	TimeMS uint32
}

// WheelInput is one wheel or trackpad scroll the host forwards to a
// PointerInputView, at X and Y as PointerInput gives them.
type WheelInput struct {
	X, Y float64
	// DeltaX and DeltaY are how far to scroll, in logical pixels, with ggwd's
	// signs (ggwd.ScrollEvent): what a scrolling view moves by.
	DeltaX, DeltaY float64
	// Precise is set for a device that scrolls by pixels, as a trackpad does,
	// rather than by a wheel's notches.
	Precise bool
	Mods    ggwd.Mods
	Buttons uint8
	TimeMS  uint32
}

// PointerInputView is an optional View interface for a view that takes its
// pointer input from the host instead of from the OS: a RenderTexture view,
// which has no native surface for the OS to aim at, and a RenderUnderlay view
// hosted as a bare visual (WebView2 under DirectComposition).
//
// The host forwards only what ggui's own hit-testing routes to the view's
// slot, so anything painted over the slot occludes it with no help from the
// driver. What a view hears is ordered as a browser expects it: PointerEnter
// before anything else, a PointerMove only for a position that changed, and
// while a button pressed in the slot stays down, the PointerMove of a drag
// wherever the pointer goes (its X and Y then lie outside the bounds), with
// the PointerLeave held back until the PointerUp. A scroll along both axes
// arrives as one WheelInput for each. For a RenderUnderlay view that
// implements it the host publishes no OS pass-through rectangles, since the
// events must reach ggui to be forwarded. Both methods are called on the UI
// goroutine and must not block; a view not ready for input drops it.
type PointerInputView interface {
	SendPointer(ev PointerInput)
	SendWheel(ev WheelInput)
}

// KeyInput is one key going down or up that the host forwards to a
// KeyInputView.
type KeyInput struct {
	Key     ggwd.Key
	Mods    ggwd.Mods
	Pressed bool
	Repeat  bool // a press the keyboard repeated while the key stayed down
	TimeMS  uint32
}

// KeyInputView is an optional View interface for a view that takes its
// keyboard input from the host. The host forwards keys and text only in
// RenderTexture mode, while the view's slot holds ggui's keyboard focus (in
// RenderUnderlay mode the native view holds the OS focus and reads the
// keyboard itself). Chords ggui runs ahead of web content, by the rule of
// Callbacks.ShouldInterceptKey, are not forwarded. Both methods are called on
// the UI goroutine and must not block.
type KeyInputView interface {
	// SendKey forwards a key press or release and reports whether the view
	// took it; false when the view is closed or not ready for input.
	SendKey(ev KeyInput) bool
	// SendText forwards committed text, after the SendKey of the press that
	// typed it, if a press did.
	SendText(text string)
}

// CursorView is an optional View interface for a view the host forwards
// pointer input to, which the OS therefore never asks for a cursor. Cursor
// returns the shape the page wants under the pointer; the host reads it while
// painting and shows it over the view's unoccluded area. A view whose cursor
// changes calls Callbacks.OnInvalidate. Cursor is called on the UI goroutine
// and must not block.
type CursorView interface {
	Cursor() ggwd.CursorShape
}

// WindowMoveView is an optional View interface for a view that must hear of
// its host window moving on screen with no change of its own bounds (WebView2
// places its popups, tooltips and IME by the screen position it last knew).
// WindowMoved is called on the UI goroutine for each ggwd.MoveEvent of the
// window the view is mounted in.
type WindowMoveView interface {
	WindowMoved()
}

// VisibleRegionView is an optional View interface for a view that needs the
// part of itself that shows: its clip less everything ggui painted or
// registered over it (popovers, menus, modals). SetVisibleRegion is called
// with SetBounds, in the same presentation transaction on the platform main
// thread, with rectangles in logical window coordinates (those of SetBounds)
// that are disjoint and lie inside the clip; an empty slice means the view is
// wholly covered. The view may keep the slice but must not change it. A driver answers
// accessibility and other OS hit-tests from it, so that a point ggui covers
// never resolves to web content.
type VisibleRegionView interface {
	SetVisibleRegion(rects []image.Rectangle)
}

// PopupCloseBinder is an optional interface of the child View handed to
// Callbacks.OnPopup. The host binds fn from inside OnPopup, before it returns
// and so before the child has any Callbacks of its own: those arrive with its
// first Reparent, when the application mounts the popup, which may be never.
// The view calls fn at most once, from any goroutine, when the page closes
// the popup (window.close()) or the engine tears it down, so that a popup
// that closes right away does not hold its opener forever. If that already
// happened by the time BindPopupClose is called, it calls fn at once. fn does
// not replace OnClosed, which is still reported, or replayed by Reparent.
type PopupCloseBinder interface {
	BindPopupClose(fn func())
}

// CookieView is an optional View interface for backends that support
// injecting and clearing HTTP cookies directly in the engine's cookie store
// (including HttpOnly cookies inaccessible to document.cookie).
// Both methods wait for the web engine and share EvalJS's threading rule:
// callers must not invoke them on the UI goroutine or platform main thread.
type CookieView interface {
	SetCookies(ctx context.Context, cookies []Cookie) error
	DeleteAllCookies(ctx context.Context) error
}

// ExtensionActionView is an optional View interface for invoking a loaded
// WebExtension's toolbar action (or presenting its native popup popover) and
// opening its options page. Both methods share EvalJS's threading rule.
type ExtensionActionView interface {
	TriggerExtensionAction(ctx context.Context, extensionID string, anchorRect image.Rectangle) error
	OpenExtensionOptions(ctx context.Context, extensionID string) error
}

// ExtensionDriver is an optional Driver interface for backends that support
// loading standard WebExtensions (MV2/MV3 manifest.json) into named profiles
// shared across WebViews.
type ExtensionDriver interface {
	ExtensionsAvailable() bool
	SyncExtensions(ctx context.Context, profileID string, specs []ExtensionSpec) ([]ExtensionInfo, error)
	LoadedExtensions(ctx context.Context, profileID string) ([]ExtensionInfo, error)
	SetExtensionHooks(profileID string, hooks ExtensionHooks)
}

// Driver creates platform WebView instances.
type Driver interface {
	Available() bool
	RenderMode() RenderMode
	// Create makes a view on target that reports through cb. It must not block
	// on the engine or pump the platform's message loop: a backend whose engine
	// creates its view asynchronously returns at once a view that is a
	// Presenter with Presentable false, queues what it is asked meanwhile
	// (LoadURL, SetBounds, SetZoom), and calls cb.OnInvalidate when the view
	// becomes presentable, or cb.OnCrashed with fatal set if creation fails.
	Create(cfg Config, target HostTarget, cb Callbacks) (View, error)
}

// UnavailableReasoner is an optional Driver interface that says why Available
// last reported false, such as a missing WebView2Loader.dll, or returns nil.
type UnavailableReasoner interface {
	UnavailableReason() error
}

// PaintDrainer is an optional Driver interface for a backend that stages
// work for the UI goroutine from other threads: frames to import, buffers to
// release, acknowledgements to send. The host calls DrainOnPaint on the UI
// goroutine, the one that paints, twice in each whole frame of a window with
// WebView slots: before the slots paint, so that what was staged since the
// last frame is what Texture returns for this one, and again once the slots
// have painted and been reconciled, before the frame is presented. In a
// window's first frame with a slot only the second call comes, the view
// having been created by that frame. An image Texture returned for the frame
// is still drawn when the frame is submitted, so a drain must not destroy
// it. DrainOnPaint must not block, and must cost next to nothing when
// nothing is staged: it is called for every such frame of every window.
type PaintDrainer interface {
	DrainOnPaint()
}

type unavailableDriver struct{}

func (unavailableDriver) Available() bool        { return false }
func (unavailableDriver) RenderMode() RenderMode { return RenderNone }
func (unavailableDriver) Create(Config, HostTarget, Callbacks) (View, error) {
	return nil, ErrUnavailable
}

var (
	defaultMu     sync.RWMutex
	defaultDriver Driver = unavailableDriver{}
)

// RegisterDefault sets the process-wide default platform WebView driver.
func RegisterDefault(d Driver) {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	if d == nil {
		defaultDriver = unavailableDriver{}
		return
	}
	defaultDriver = d
}

// DefaultDriver returns the active platform WebView driver.
// PlatformRemote always returns an unavailable driver regardless of OS.
func DefaultDriver() Driver {
	if native.CurrentPlatform() == native.PlatformRemote {
		return unavailableDriver{}
	}
	defaultMu.RLock()
	d := defaultDriver
	defaultMu.RUnlock()
	return d
}

// callCheckNavigate invokes a user-provided CheckNavigate callback fail-closed:
// any panic is recovered and treated as a denial so policy callbacks never
// unwind across FFI boundaries or leak pending OS policy decisions.
func callCheckNavigate(fn func(NavigationRequest) bool, req NavigationRequest) (allowed bool) {
	defer func() {
		if recover() != nil {
			allowed = false
		}
	}()
	return fn(req)
}
