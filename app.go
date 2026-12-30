package ggui

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/platform/nativemenu"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
	"github.com/ironpark/keychain"
)

type dialogsHolder struct {
	dialogs platform.Dialogs
}

type dialogsSlot struct {
	ptr atomic.Pointer[dialogsHolder]
}

func (s *dialogsSlot) load() platform.Dialogs {
	if h := s.ptr.Load(); h != nil {
		return h.dialogs
	}
	return nil
}

func (s *dialogsSlot) store(d platform.Dialogs) {
	if d == nil {
		s.ptr.Store(nil)
		return
	}
	s.ptr.Store(&dialogsHolder{dialogs: d})
}

type clipboardHolder struct {
	clipboard platform.Clipboard
}

type clipboardSlot struct {
	ptr atomic.Pointer[clipboardHolder]
}

func (s *clipboardSlot) load() platform.Clipboard {
	if h := s.ptr.Load(); h != nil {
		return h.clipboard
	}
	return nil
}

func (s *clipboardSlot) store(c platform.Clipboard) {
	if c == nil {
		s.ptr.Store(nil)
		return
	}
	s.ptr.Store(&clipboardHolder{clipboard: c})
}

// AppConfig configures application-wide properties and the main window opened
// by NewApp. ID is required and must be non-empty.
type AppConfig struct {
	// ID is the required stable application identifier (e.g. "com.example.editor")
	// used for persisted window placements and platform identification.
	ID string
	// Env optionally transforms the app's initial root environment (for example
	// theme.Default().Apply) during app setup before the first frame.
	Env func(Env) Env

	// Main window configuration (mirrors Config).
	Title          string
	Width          int
	Height         int
	MinWidth       int
	MinHeight      int
	MaxWidth       int
	MaxHeight      int
	Position       *Point
	Screen         string
	PlacementKey   string
	Resizable      bool
	Frameless      bool
	TitlebarHidden bool
	TrafficLights  *Point
	AlwaysOnTop    bool
	Transparent    bool
	Hidden         bool
	Maximized      bool
	Unfocused      bool
	Icon           []image.Image
	Background     color.Color
	Inspector      string
	Accessibility  AccessibilityMode
	IdleMotion     IdleMotion
}

func (c AppConfig) windowConfig() Config {
	return Config{
		AppID:          c.ID,
		Title:          c.Title,
		Width:          c.Width,
		Height:         c.Height,
		MinWidth:       c.MinWidth,
		MinHeight:      c.MinHeight,
		MaxWidth:       c.MaxWidth,
		MaxHeight:      c.MaxHeight,
		Position:       c.Position,
		Screen:         c.Screen,
		PlacementKey:   c.PlacementKey,
		Resizable:      c.Resizable,
		Frameless:      c.Frameless,
		TitlebarHidden: c.TitlebarHidden,
		TrafficLights:  c.TrafficLights,
		AlwaysOnTop:    c.AlwaysOnTop,
		Transparent:    c.Transparent,
		Hidden:         c.Hidden,
		Maximized:      c.Maximized,
		Unfocused:      c.Unfocused,
		Icon:           c.Icon,
		Background:     c.Background,
		Inspector:      c.Inspector,
		Accessibility:  c.Accessibility,
		IdleMotion:     c.IdleMotion,
	}
}

// App is the process's GUI: the event loop and the windows it drives. New and
// NewApp make one with its main window (accessible via MainWindow); OpenWindow
// adds more. Every window runs on the one UI thread and in the process's
// reactive runtime, which a Probe does not share.
//
// Run ends when the last window closes, or when Close or Quit is called.
type App struct {
	main *Window // the main window, the one New/NewApp opened
	rt   *reactive.Runtime

	mu               sync.Mutex // guards windows, which Quit reads from any goroutine
	windows          []*Window  // open or waiting for Run, in the order they were made
	running          bool       // the engine is running, so native windows may be made
	quit             atomic.Bool
	closed           atomic.Bool
	focus            atomic.Pointer[Window] // the window that last had the focus; read by native menus
	menu             *menuSet               // the menu bar's
	trays            []*Tray
	toTray           []*Window // the windows HideToTray hid, for ShowFromTray
	keepDockInTray   bool      // SetHideDockInTray(false) keeps the macOS Dock icon visible
	dockHiddenByTray bool      // HideToTray hid the macOS Dock icon and ShowFromTray should restore it
	nextTray         int
	quitAsked        listenerList[func()]          // OnQuitRequest's
	reopened         listenerList[func()]          // OnReopen's
	appShortcuts     listenerList[*ShortcutHandle] // App.Shortcut's, shared across all windows
	actions          map[int]MenuItem              // every menu action installed, by id
	nextAction       int

	releaseInstance func() // gives up SingleInstance's claim

	// App-lifetime setup functions and their root owner, outliving individual
	// windows and disposed by App.Close after all windows close.
	setup        []func()
	setupStarted bool
	dispose      func()
	setupOwner   atomic.Pointer[reactive.Computation]

	// App-level posted work (from App.Post, App.Port, UIThread/Resource/Debounced
	// captured in App.Setup), kept outside any single window so closing the main
	// window never drops work.
	appPostMu     sync.Mutex
	appPosted     []func()
	postedWatcher postedWriteWatcher

	// appID is the explicit ID from AppConfig.ID or Config.AppID, and instanceID
	// is the id SingleInstance claimed: what the app is known by where its
	// windows keep their placements (see identity). placements is that store,
	// made when a window first asks for it; a test points it at a file of its own.
	appID      string
	instanceID string
	placements *placementStore

	wakeQueued atomic.Bool // a WakeEvent is on its way
	draining   atomic.Bool // posted work is running outside a frame

	notes     appNotifications // Notify's and OnNotification's
	dialogs   dialogsSlot      // app-wide dialogs override; nil uses each window's native dialogs
	clipboard clipboardSlot    // app-wide clipboard override; nil inherits systemClipboard
	keychain  keychainSlot     // app-wide keychain override; nil inherits systemKeychain

	// Lazy per-App feature states stored directly on App so they are collected
	// with App even if Close is never called (e.g. SingleInstance early exit).
	featureMu   sync.Mutex
	openURL     *appOpenURLState
	badges      *appBadgeState
	hotkeys     *appHotkeyState
	powerEvents *appPowerEvents

	authMu sync.Mutex
	auth   platform.Authenticator

	// idleMotion is the app-wide decorative motion idle policy installed by
	// App.SetIdleMotion, inherited by windows opened afterwards whose own
	// Config.IdleMotion is zero.
	idleMotion IdleMotion

	beforeCloseOnce sync.Once
	closedHookOnce  sync.Once
}

func (a *App) onPreRun() {
	onAppOpenURLPreRun(a)
}

func (a *App) onBeforeSetup() {
	onAppBadgeBeforeSetup(a)
	onAppHotkeyBeforeSetup(a)
	onPowerAppBeforeSetup(a)
	onSysprefAppBeforeSetup(a)
}

func (a *App) onStarted() {
	onAppOpenURLStarted(a)
	onAppBadgeStarted(a)
}

func (a *App) onLaunch(l platform.Launch) {
	onAppOpenURLLaunch(a, l)
}

func (a *App) onBeforeClose() {
	onAppOpenURLBeforeClose(a)
	clearAppBadgeState(a, false)
	cleanupAppHotkeys(a, false)
	onPowerAppClose(a)
	onSysprefAppClose(a)
}

func (a *App) onClosed() {
	onAppOpenURLClosed(a)
	clearAppBadgeState(a, true)
	cleanupAppHotkeys(a, true)
	onPowerAppClose(a)
	onSysprefAppClose(a)
	releaseAppAuth(a)
}

// NewApp creates an App configured by cfg whose main window renders the tree
// returned by build, passing a live Build capability bound to the main window's
// root owner. Panics immediately if cfg.ID is empty/whitespace or build is nil.
func NewApp(cfg AppConfig, build func(b Build) Widget) *App {
	if strings.TrimSpace(cfg.ID) == "" {
		panic("ggui: NewApp requires a non-empty AppConfig.ID")
	}
	if build == nil {
		panic("ggui: NewApp requires a non-nil build function")
	}
	return newApp(cfg, cfg.windowConfig(), func() Widget {
		owner := reactive.CurrentOwner()
		envFn := func() (Env, bool) {
			if l := loopOf(owner); l != nil {
				if w := l.world(); w.envSet {
					return w.envAt, true
				}
			}
			return currentEnv(), true
		}
		return withBuild(owner, envFn, build)
	})
}

func newApp(appCfg AppConfig, winCfg Config, build Builder) *App {
	// Every window of the app builds in one reactive runtime, made beside
	// the Base of the goroutine that called New, so that state and widgets
	// main built before Run are flushed by the app's frames.
	rt := reactive.NewRuntime()
	worldOf(rt).nativeFonts = true // made here, before the engine's goroutine can ask for it
	// The interface and fallback fonts take a fifth of a second to read and
	// parse. Begun now, they load while the window opens rather than in its
	// first frame, which waits only for what is left.
	go func() {
		systemUIFonts()
		SystemFonts()
	}()
	id := appCfg.ID
	if id == "" {
		id = winCfg.AppID
	}
	a := &App{rt: rt, appID: id}
	if appCfg.Env != nil {
		envFn := appCfg.Env
		a.Setup(func() {
			setEnv(envFn(reactive.Untrack(useEnv)))
		})
	}
	a.main = newWindow(a, rt, winCfg, build)
	a.windows = []*Window{a.main}
	w := worldOf(rt)
	w.appPost = a.postApp
	w.appTryPost = a.tryPostApp
	return a
}

// New creates an App whose main window renders the tree returned by build.
func New(cfg Config, build Builder) *App {
	return newApp(AppConfig{ID: cfg.AppID}, cfg, build)
}

// MainWindow returns the main window created by New or NewApp.
func (a *App) MainWindow() *Window { return a.main }

// Closed reports whether the App has been closed via Close (or after Quit).
func (a *App) Closed() bool { return a.closed.Load() }

func (a *App) runtime() *reactive.Runtime {
	if a.rt != nil {
		return a.rt
	}
	if a.main != nil {
		return a.main.runtime()
	}
	return nil
}

// Setup registers fn to run under the app's own root owner before any
// Window.Setup and before the first window opens, so app-wide derived values,
// theme bindings, watchers, Resource, Debounced, and UIThread outlive
// individual windows and are disposed by App.Close after the last window
// closes. Inside fn, CurrentHost returns the main window (so methods tied to that
// window, like Host.Post or Shortcut, end when the main window closes); for
// per-window setup tied to one window's lifetime, use Window.Setup. Call it
// before Run.
func (a *App) Setup(fn func()) *App {
	if a.quit.Load() {
		panic("ggui: App.Setup called on a closed App")
	}
	if a.setupStarted {
		panic("ggui: App.Setup must be called before Run")
	}
	if fn == nil {
		return a
	}
	a.setup = append(a.setup, fn)
	return a
}

// startSetup runs App.Setup functions once under an app-lifetime root owner
// that is not tied to any single window's frame loop, so its effects continue
// flushing on any open window even after the main window closes.
func (a *App) startSetup() {
	if a.setupStarted || a.quit.Load() {
		return
	}
	a.setupStarted = true
	fns := a.setup
	a.setup = nil
	if len(fns) == 0 {
		return
	}
	if a.main != nil {
		prev := runningLoop()
		setRunning(&a.main.frameLoop)
		defer restoreRunning(prev, &a.main.frameLoop)
	}
	// Pre-create and store the root owner + disposer before invoking callbacks
	// so OpenWindow inside Setup cannot re-enter startSetup and Close inside
	// Setup disposes cleanups registered so far immediately.
	var owner *reactive.Computation
	a.dispose = a.runtime().RootWith(a, func() {
		owner = reactive.CurrentOwner()
		a.setupOwner.Store(owner)
	})
	ok := false
	defer func() {
		if !ok && a.dispose != nil {
			dispose := a.dispose
			a.dispose = nil
			a.setupOwner.Store(nil)
			dispose()
		}
	}()
	reactive.WithOwner(owner, func() {
		for _, fn := range fns {
			cur := a.setupOwner.Load()
			if a.quit.Load() || cur == nil || cur.Disposed() {
				break
			}
			fn()
		}
	})
	ok = true
}

// Port returns a goroutine-safe Port bound to the app's lifetime.
// Posts are accepted until App.Close or App.Quit, even after the main window
// closes or when no windows are open.
func (a *App) Port() Port {
	return Port{owner: nil, post: a.tryPostApp}
}

// Post queues fn to run on the UI thread at the app's lifetime, independent of
// any single window. It remains active even after the main window closes or
// while no windows are open. Safe to call from any goroutine.
func (a *App) Post(fn func()) {
	a.postApp(fn)
}

// tryPostApp queues fn on the app's own post queue and wakes open windows,
// returning false if the app is quitting or closed.
func (a *App) tryPostApp(fn func()) bool {
	if fn == nil {
		return false
	}
	a.appPostMu.Lock()
	queued := !a.quit.Load()
	if queued {
		a.appPosted = append(a.appPosted, fn)
	}
	a.appPostMu.Unlock()
	if !queued {
		return false
	}
	for _, w := range a.Windows() {
		w.wakeFrame()
	}
	a.wakeUp()
	return true
}

// postApp queues fn on the app's own post queue and wakes open windows, used
// by app-level computations created in App.Setup so closing the main window
// never drops already-enqueued work.
func (a *App) postApp(fn func()) {
	a.tryPostApp(fn)
}

// postHandler queues fn, a handler of the app's for something that happened
// outside its windows, such as a global shortcut, on the app's own post queue.
func (a *App) postHandler(fn func()) { a.postApp(a.handling(fn)) }

// handling is fn, a handler run as posted work, with every window painted
// whole after it. Such a handler runs once for what a person or the system
// did, so what it changed is shown whether it is in a signal or not; work an
// app posts itself, which may come many times a second, is painted by the
// signals it writes.
func (a *App) handling(fn func()) func() {
	return func() {
		fn()
		for _, w := range a.Windows() {
			w.markDirty(dirtyInput)
		}
	}
}

func (a *App) hasAppPosted() bool {
	a.appPostMu.Lock()
	defer a.appPostMu.Unlock()
	return len(a.appPosted) > 0
}

func (a *App) runAppPosted() {
	a.appPostMu.Lock()
	list := a.appPosted
	a.appPosted = nil
	a.appPostMu.Unlock()
	for _, fn := range list {
		if a.quit.Load() {
			return
		}
		if cur := runningLoop(); cur == nil || cur.closed {
			if ws := a.Windows(); len(ws) > 0 {
				setRunning(&ws[0].frameLoop)
			} else if cur != nil && cur.closed {
				reactive.ClearRunningLoop(cur)
			}
		}
		runPostedWorkWith(nil, &a.postedWatcher, fn)
	}
}

// Dialogs returns the app-wide file and message dialogs: any override installed
// via SetDialogs, else the main window's native dialogs (while open), else the
// platform's native dialogs.
func (a *App) Dialogs() platform.Dialogs {
	if d := a.dialogs.load(); d != nil {
		return d
	}
	if a.main != nil && !a.main.Closed() && a.main.defaultDialogs != nil {
		return a.main.defaultDialogs
	}
	return platform.NativeDialogs()
}

// SetDialogs replaces the file and message dialogs for the app and every window
// that has not set a per-window override via Window.SetDialogs, whether opened
// before or after this call. Passing nil restores the platform's native dialogs.
func (a *App) SetDialogs(p platform.Dialogs) *App {
	a.dialogs.store(p)
	if a.main != nil {
		a.main.dialogs = nil
	}
	return a
}

// Clipboard returns the app-wide clipboard: any override installed via
// SetClipboard, else the platform's native clipboard.
func (a *App) Clipboard() platform.Clipboard {
	if c := a.clipboard.load(); c != nil {
		return c
	}
	return systemClipboard
}

// SetClipboard replaces the clipboard for the app and every window that has not
// set a per-window override via Window.SetClipboard, whether opened before or
// after this call. Passing nil restores the platform's native clipboard.
func (a *App) SetClipboard(c platform.Clipboard) *App {
	a.clipboard.store(c)
	if a.main != nil {
		a.main.clipboard = nil
	}
	return a
}

// Keychain returns the app-wide credential store: any override installed via
// SetKeychain, else the operating system's keychain.
func (a *App) Keychain() keychain.Store {
	return a.appKeychain()
}

// SetKeychain replaces the credential store for the app and every window
// that has not set a per-window override via Window.SetKeychain, whether
// opened before or after this call. Passing nil restores the operating
// system's keychain.
func (a *App) SetKeychain(k keychain.Store) *App {
	a.keychain.store(k)
	// Clear any main-window override so MainWindow().Keychain() reflects the app-wide store.
	if a.main != nil {
		a.main.keychain.store(nil)
	}
	return a
}

// Shortcut registers an app-wide keyboard shortcut active in every open and
// future window of a, including after the main window closes. It panics on a
// chord ParseChord rejects.
//
// The returned Cleanup unregisters this shortcut and is automatically invoked
// when called inside a reactive owner that later disposes.
func (a *App) Shortcut(chord string, fn func()) Cleanup {
	c := MustChord(chord)
	if fn == nil {
		return func() {}
	}
	h := &ShortcutHandle{chord: c, fn: fn}
	return a.appShortcuts.add(h)
}

// appKeychain returns the app-wide keychain store, falling back to
// systemKeychain when none was installed via SetKeychain.
func (a *App) appKeychain() keychain.Store {
	if k := a.keychain.load(); k != nil {
		return k
	}
	return systemKeychain
}

// OpenWindow adds a window that renders the tree returned by build. Before
// Run the window waits and opens with the main one; while the app runs it
// opens now, and build runs before OpenWindow returns. Call it from the UI
// thread: from Setup, a handler, a shortcut or posted work.
//
// The window has a root owner of its own, disposed when it closes, and its
// own shortcuts, close handlers, dialogs and inspector. State it shares
// with other windows is ordinary signals: a write in one repaints every
// window that reads it.
//
//	ggui.CurrentWindow().App().OpenWindow(ggui.Config{Title: "Preferences"}, prefs)
func (a *App) OpenWindow(cfg Config, build Builder) (*Window, error) {
	if cfg.IdleMotion == (IdleMotion{}) && a.idleMotion != (IdleMotion{}) {
		cfg.IdleMotion = a.idleMotion
	}
	w := newWindow(a, a.rt, cfg, build)
	if !NativeMenuSupported() {
		a.addMenuShortcuts(w)
	}
	if a.running {
		if err := w.open(); err != nil {
			return nil, err
		}
	}
	a.mu.Lock()
	a.windows = append(a.windows, w)
	a.mu.Unlock()
	return w, nil
}

// SetIdleMotion sets the decorative motion idle policy for every open window
// of the app and as the default for windows opened afterwards.
func (a *App) SetIdleMotion(p IdleMotion) {
	a.idleMotion = p
	for _, w := range a.Windows() {
		w.SetIdleMotion(p)
	}
}

// Windows returns the windows that are open, or waiting for Run to open
// them, in the order they were made.
func (a *App) Windows() []*Window {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(a.windows), (*Window).Closed)
}

// Close closes every window, disposing everything they built, and ends Run.
// Call it from the UI thread; from a goroutine, call Quit.
func (a *App) Close() {
	if a.running {
		a.beforeCloseOnce.Do(a.onBeforeClose)
	}
	a.quit.Store(true)
	a.closed.Store(true)
	a.appPostMu.Lock()
	a.appPosted = nil
	a.appPostMu.Unlock()
	for _, w := range a.Windows() {
		w.Close()
	}
	if a.dispose != nil {
		dispose := a.dispose
		a.dispose = nil
		a.setupOwner.Store(nil)
		func() {
			if a.main != nil {
				prev := runningLoop()
				setRunning(&a.main.frameLoop)
				defer restoreRunning(prev, &a.main.frameLoop)
			}
			dispose()
		}()
	}
	a.setup = nil
	a.release(a.menu)
	a.menu = nil
	for _, t := range slices.Clone(a.trays) {
		t.Remove()
	}
	if a.releaseInstance != nil {
		a.releaseInstance()
		a.releaseInstance = nil
	}
	a.closedHookOnce.Do(a.onClosed)
	reactive.UnmarkUIThread(a.runtime())
}

// Quit ends Run as Close does, from any goroutine: the windows close at the
// start of the next event, on the UI thread. It does not ask the windows'
// OnCloseRequest handlers.
func (a *App) Quit() {
	a.quit.Store(true)
	for _, w := range a.Windows() {
		w.requestFrame()
	}
	a.wakeUp()
}

// Run opens the windows and blocks until the last one closes, disposing
// owned resources on return, including when the engine returns an error.
func Run(cfg Config, build Builder) error {
	return New(cfg, build).Run()
}

// Run opens the windows and blocks until the last one closes, disposing
// owned resources on return, including when the engine returns an error.
//
// A process ggui record started, with GGUI_RECORD set, opens no window:
// Run draws the tour asked for, which the app registered with package
// record, and exits. See docs/recording.md.
func (a *App) Run() error {
	recordIfAsked()
	defer logFramesIfAsked()()
	defer func() {
		wasRunning := a.running
		a.running = false
		// ggwd.Run has stopped its event loop, so this goroutine safely claims
		// UI-thread ownership for any remaining teardown (e.g. engine error).
		reactive.MarkUIThread(a.runtime())
		if wasRunning {
			a.beforeCloseOnce.Do(a.onBeforeClose)
		}
		a.Close()
		appRunning.Store(false)
		runningApp.CompareAndSwap(a, nil)
	}()
	appRunning.Store(true)
	runningApp.Store(a)
	a.onPreRun()
	return ggwd.Run(ggwd.HandlerFunc(a.handleEvent), runOptions(a.runID()))
}

// handleEvent is the App's ggwd.Handler. It opens the windows made before
// Run when the engine starts and hands every other event to the window it
// is for.
func (a *App) handleEvent(ev ggwd.Event) error {
	if a.quit.Load() {
		a.Close()
		return ggwd.Termination
	}
	if _, ok := ev.(ggwd.WakeEvent); ok {
		return a.drain()
	}
	if _, ok := ev.(ggwd.StartEvent); ok {
		return a.onStart()
	}
	switch ev := ev.(type) {
	case ggwd.SystemColorModeEvent:
		dark := ev.Mode == ggwd.ColorModeDark
		a.postApp(func() { reactive.Set(systemDark, dark) })
		return nil
	case ggwd.QuitEvent:
		a.postAll(&a.quitAsked)
		return nil
	case ggwd.ReopenEvent:
		a.postAll(&a.reopened)
		return nil
	}
	w := a.windowFor(eventWindow(ev))
	if w == nil {
		return nil
	}
	if f, ok := ev.(ggwd.FocusEvent); ok && f.Focused {
		a.focus.Store(w)
	}
	if err := w.handle(ev); err != nil {
		return err
	}
	if _, ok := ev.(ggwd.FrameEvent); ok {
		if err := a.follow(w); err != nil {
			return err
		}
	}
	a.forgetClosed()
	if a.quit.Load() || (a.running && len(a.Windows()) == 0) {
		a.Close()
		return ggwd.Termination
	}
	return nil
}

// onStart opens the windows made before Run, then what needs a window to
// exist first: the menu bar, the status bar and somewhere for a click on a
// notification to go.
func (a *App) onStart() error {
	reactive.MarkUIThread(a.runtime())
	reactive.Set(systemDark, ggwd.SystemColorMode() == ggwd.ColorModeDark)
	a.onBeforeSetup()
	a.startSetup()
	if a.quit.Load() {
		a.Close()
		return ggwd.Termination
	}
	if Appearance(appearance.Load()) != AppearanceSystem {
		applyAppearance()
	}
	a.running = true
	for _, w := range a.Windows() {
		if a.quit.Load() {
			a.Close()
			return ggwd.Termination
		}
		if w.window.Load() != nil || w.Closed() {
			continue
		}
		if err := w.open(); err != nil {
			return err
		}
	}
	if a.quit.Load() {
		a.Close()
		return ggwd.Termination
	}
	// The menu bar and the status bar exist once the engine has a
	// window. Rebuild a pre-Run menu set so signal changes made before
	// StartEvent (or during Setup) are reflected in the installed menu.
	nativemenu.OnSelect(a.menuSelected)
	if a.menu != nil {
		a.SetMenu(a.menu.items...)
	}
	for _, t := range a.trays {
		t.install()
	}
	// A click on a notification that came before the windows, such
	// as the one that launched the app, has somewhere to go now.
	a.notificationsReady()
	a.onStarted()
	return nil
}

// wakeDelay is how long a post made by posted work waits to be run: a
// frame, so that work that keeps posting itself cannot hold the loop.
const wakeDelay = 16 * time.Millisecond

// wakeUp makes the app run posted work soon, whichever window it was
// posted to and whether or not that window draws. It is safe from any
// goroutine.
func (a *App) wakeUp() {
	if a.wakeQueued.Swap(true) {
		return
	}
	if a.draining.Load() {
		time.AfterFunc(wakeDelay, ggwd.Wake)
		return
	}
	ggwd.Wake()
}

// drain runs every window's posted work, settles what it changed and asks
// the windows for frames to paint it. It is what a WakeEvent does, so that
// work posted to a window the platform sends no frames, such as a hidden
// or covered one, still runs.
func (a *App) drain() error {
	a.wakeQueued.Store(false)
	if !a.running {
		// The windows run their work from their first frames.
		return nil
	}
	a.draining.Store(true)
	defer a.draining.Store(false)

	// Phase 1: run app-level and all per-window posted work, tracking global
	// state and layout changes so writes from any window reach sibling windows.
	stateBefore, layoutBefore := reactive.StateGen(), layoutGen()
	if a.hasAppPosted() {
		if ws := a.Windows(); len(ws) > 0 {
			setRunning(&ws[0].frameLoop)
		}
		a.runAppPosted()
	}
	var posted []*Window
	if !a.quit.Load() {
		for _, w := range a.Windows() {
			if !w.hasPosted() {
				continue
			}
			posted = append(posted, w)
			setRunning(&w.frameLoop)
			w.runOwnPosted()
			if a.quit.Load() {
				break
			}
		}
	}

	// Phase 2: flush shared reactive derivations, then settle and wake only
	// affected windows (or windows with per-window posted work), leaving
	// unaffected sibling windows undisturbed.
	if !a.quit.Load() {
		if rt := a.runtime(); rt != nil && !rt.Flush() {
			return cycle(rt)
		}
		stateChangedGlobal := reactive.StateGen() != stateBefore
		layoutChangedGlobal := layoutGen() != layoutBefore
		for range reactive.MaxFlushPasses {
			genBeforePass := layoutGen()
			windows := a.Windows()
			bareLayout := layoutChangedGlobal && !stateChangedGlobal
			if bareLayout {
				for _, w := range windows {
					if w.rootCache.dirty {
						bareLayout = false
						break
					}
				}
			}
			for _, w := range windows {
				if a.quit.Load() {
					break
				}
				had := false
				if idx := slices.Index(posted, w); idx >= 0 {
					had = true
					posted[idx] = posted[len(posted)-1]
					posted[len(posted)-1] = nil
					posted = posted[:len(posted)-1]
				}
				if !had {
					if !stateChangedGlobal && !layoutChangedGlobal {
						continue
					}
					if !bareLayout && (w.seenGen == layoutGen() || w.unaffected()) {
						continue
					}
				}
				setRunning(&w.frameLoop)
				stateBeforeW, layoutBeforeW, laid := reactive.StateGen(), layoutGen(), w.layoutCount
				unaffectedBefore := false
				if had && !bareLayout {
					unaffectedBefore = w.unaffected()
				}
				if !unaffectedBefore {
					if err := w.catchUp(); err != nil {
						return err
					}
				}
				if reactive.StateGen() != stateBeforeW {
					stateChangedGlobal = true
				}
				if layoutGen() != layoutBeforeW {
					layoutChangedGlobal = true
				}
				// catchUp settles the layout, so the frame cannot tell it changed:
				// work that changed it is painted whole. Work that changed nothing
				// leaves the frame free to be painted in part, and so does a write
				// that catchUp laid nothing out for: layoutGen moves with every
				// write, one that paints alone read among them.
				stateChanged := !unaffectedBefore && (stateChangedGlobal || reactive.StateGen() != stateBeforeW)
				layoutChanged := !unaffectedBefore && (w.layoutCount != laid || (layoutChangedGlobal || layoutGen() != layoutBeforeW) && w.root == nil)
				if stateChanged || layoutChanged {
					var reason dirtyReason
					if stateChanged {
						reason |= dirtySignal
					}
					if layoutChanged {
						reason |= dirtyLayout
					}
					w.markDirty(reason)
				} else {
					w.wakeFrame()
				}
			}
			if a.quit.Load() || (layoutGen() == genBeforePass && len(posted) == 0) {
				break
			}
			if rt := a.runtime(); rt != nil && !rt.Flush() {
				return cycle(rt)
			}
		}
	}
	a.forgetClosed()
	if a.quit.Load() || (a.running && len(a.Windows()) == 0) {
		a.Close()
		return ggwd.Termination
	}
	return nil
}

// windowFor is the open window whose native window is nw.
func (a *App) windowFor(nw *ggwd.Window) *Window {
	if nw == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, w := range a.windows {
		if w.window.Load() == nw && !w.closed {
			return w
		}
	}
	return nil
}

// follow brings every other window up to date with what w's frame wrote,
// since state is shared and one of them may read it. Each that does settles
// now, so its effects run even while the platform sends it no frames, as it
// does for a window that is covered or minimized, and paints at its next
// frame. One that read none of it is left as it is, unless w's frame handled
// a click or a key, or a move that wrote something: a handler may change a
// plain variable, which no read tells of, and every window shows that.
func (a *App) follow(w *Window) error {
	gen := layoutGen()
	for _, o := range a.Windows() {
		if o == w || !w.handled && (o.seenGen == gen || o.unaffected()) {
			continue
		}
		if err := o.catchUp(); err != nil {
			return err
		}
		o.requestFrame()
	}
	setRunning(&w.frameLoop)
	return nil
}

// forgetClosed drops the windows that have closed.
func (a *App) forgetClosed() {
	a.mu.Lock()
	a.windows = slices.DeleteFunc(a.windows, (*Window).Closed)
	a.mu.Unlock()
}

// eventWindow is the window ev is for, or nil for an event that has none.
func eventWindow(ev ggwd.Event) *ggwd.Window {
	if nw := windowEventWindow(ev); nw != nil {
		return nw
	}
	return inputEventWindow(ev)
}

// windowEventWindow is the window ev is for when ev is about the window
// itself: a frame, its placement, focus or state, or its closing.
func windowEventWindow(ev ggwd.Event) *ggwd.Window {
	switch ev := ev.(type) {
	case ggwd.FrameEvent:
		return ev.Window
	case ggwd.ResizeEvent:
		return ev.Window
	case ggwd.MoveEvent:
		return ev.Window
	case ggwd.FocusEvent:
		return ev.Window
	case ggwd.WindowStateEvent:
		return ev.Window
	case ggwd.CloseEvent:
		return ev.Window
	case ggwd.ClosedEvent:
		return ev.Window
	}
	return nil
}

// inputEventWindow is the window ev is for when ev is input: keys, text,
// the pointer, touches, or files dragged from the desktop.
func inputEventWindow(ev ggwd.Event) *ggwd.Window {
	switch ev := ev.(type) {
	case ggwd.KeyEvent:
		return ev.Window
	case ggwd.TextEvent:
		return ev.Window
	case ggwd.CompositionEvent:
		return ev.Window
	case ggwd.MouseMoveEvent:
		return ev.Window
	case ggwd.MouseEnterEvent:
		return ev.Window
	case ggwd.MouseButtonEvent:
		return ev.Window
	case ggwd.ScrollEvent:
		return ev.Window
	case ggwd.TouchEvent:
		return ev.Window
	case ggwd.DragEvent:
		return ev.Window
	case ggwd.DropEvent:
		return ev.Window
	}
	return nil
}

// AccessibilityMode says when an App talks to the platform's accessibility
// API. It is defined by the bridge in the a11y package; these are the same
// values under the names ggui has always used for them.
type AccessibilityMode = a11y.Mode

// When the bridge is active.
const (
	// AccessibilityAuto turns the bridge on while an assistive technology
	// is attached, and off again when the last one leaves.
	AccessibilityAuto = a11y.Auto

	// AccessibilityAlways keeps the bridge active, which is what a tool
	// such as Accessibility Inspector or a screenshot run needs.
	AccessibilityAlways = a11y.Always

	// AccessibilityOff disables the native bridge entirely.
	AccessibilityOff = a11y.Off
)

// appRunning reports whether Run has started, which is when platform
// services such as the IME may be used.
var appRunning atomic.Bool

// runningApp is the App whose Run is under way, for work from a goroutine
// of the process's own, such as the SystemDark poller, which no frame loop
// runs on.
var runningApp atomic.Pointer[App]

// OnQuitRequest registers fn to run when the user or OS asks the app to quit
// (⌘Q or the Dock's Quit on macOS; WM_QUIT or WM_ENDSESSION on Windows),
// before every window's OnCloseRequest handlers are asked: how an app whose
// window hides on its close button, to live on in the tray, tells a quit from
// that button. fn runs on the UI thread.
//
// The returned Cleanup unregisters this listener and is automatically invoked
// when called inside a reactive owner that later disposes.
func (a *App) OnQuitRequest(fn func()) Cleanup {
	if fn == nil {
		return func() {}
	}
	return a.quitAsked.add(fn)
}

// OnReopen registers fn to run when the user opens the running app again,
// as by clicking its Dock icon: the way back to a window it hid, which the
// system does not show on its own. fn runs on the UI thread. Only macOS
// reports it.
//
// The returned Cleanup unregisters this listener and is automatically invoked
// when called inside a reactive owner that later disposes.
func (a *App) OnReopen(fn func()) Cleanup {
	if fn == nil {
		return func() {}
	}
	return a.reopened.add(fn)
}

// postAll runs the snapshot of list's handlers on the UI thread, in registration
// order and ahead of per-window posted work (such as CloseEvent's close requests).
func (a *App) postAll(list *listenerList[func()]) {
	for _, e := range list.snapshot() {
		e := e
		a.postHandler(func() {
			if !e.removed.Load() {
				e.fn()
			}
		})
	}
}

// SetDockIcon puts the app's icon in the Dock and its menu in the menu bar,
// or takes both out, as an app that lives in the tray does while it shows
// no window. Out of the Dock, the app is not in the ⌘-Tab switcher, and
// its windows have no menu bar: put it back before showing one. Call it
// while the app runs, from any goroutine. Only macOS has a Dock.
func SetDockIcon(visible bool) {
	if appRunning.Load() {
		ggwd.SetDockIcon(visible)
	}
}

// Injectable hooks for tray hide/show tests.
var (
	setDockIconForTray    = SetDockIcon
	restoreWindowFromTray = (*Window).Restore
)

// SetHideDockInTray controls whether HideToTray hides the application's macOS
// Dock icon (and ShowFromTray restores it). By default hide is true, matching
// a menu-bar-only tray app. Set hide to false when the app should remain in
// the Dock while its windows are hidden to the tray. If the Dock icon is
// currently hidden by HideToTray, calling SetHideDockInTray(false) restores it
// immediately. Call it before Run or on the UI thread. Only macOS has a Dock.
func (a *App) SetHideDockInTray(hide bool) *App {
	a.keepDockInTray = !hide
	if !hide && a.dockHiddenByTray {
		a.dockHiddenByTray = false
		setDockIconForTray(true)
	}
	return a
}

// HideToTray hides every window the app shows and, unless
// SetHideDockInTray(false) was set, takes the app out of the Dock so that it
// lives on in its tray icon alone; ShowFromTray brings those windows back. It
// is what a tray app's close button does in place of closing, and the windows
// keep everything they built:
//
//	app.OnCloseRequest(func() bool { app.HideToTray(); return false })
//	app.OnReopen(app.ShowFromTray)
//	app.AddTray(ggui.TrayConfig{Icon: icon, Menu: []ggui.MenuItem{
//		ggui.MenuAction("Show", "", app.ShowFromTray),
//		ggui.MenuAction("Quit", "", app.Quit),
//	}})
//
// Call it on the UI thread, as a handler, a menu action or posted work
// runs. Only macOS has a Dock; elsewhere the windows hide, and with them
// their taskbar buttons.
func (a *App) HideToTray() {
	for _, w := range a.Windows() {
		if w.Visible() {
			if !slices.Contains(a.toTray, w) {
				a.toTray = append(a.toTray, w)
			}
			w.Hide()
		}
	}
	if !a.keepDockInTray {
		a.dockHiddenByTray = true
		setDockIconForTray(false)
	}
}

// ShowFromTray undoes HideToTray: it puts the app back in the Dock (when
// HideToTray hid it or Dock hiding is enabled), shows the windows HideToTray
// hid that are still open — restoring any that were minimized — or else the
// window that last had the focus, and brings the app forward with the focus in
// the window that had it last. Call it on the UI thread.
func (a *App) ShowFromTray() {
	if !a.keepDockInTray || a.dockHiddenByTray {
		a.dockHiddenByTray = false
		setDockIconForTray(true)
	}
	shown := slices.DeleteFunc(a.toTray, (*Window).Closed)
	a.toTray = nil
	if len(shown) == 0 {
		if w := a.activeWindow(); w != nil {
			shown = []*Window{w}
		}
	}
	if len(shown) == 0 {
		return
	}
	focus := shown[0]
	for _, w := range shown {
		w.Show()
		if reactive.Peek(w.state) == WindowMinimized {
			restoreWindowFromTray(w)
		}
		if w == a.focus.Load() {
			focus = w
		}
	}
	focus.Focus()
}

// SingleInstance makes the app the only one named id running for the
// user, where id is reverse-DNS by convention: "com.example.editor". Call
// it before Run. When another process already runs the app, that process
// is handed this launch's arguments and working directory, and
// SingleInstance returns platform.ErrRunning: return from main without
// calling Run. Where the app has no id of its own, from a bundle or
// linked in by ggui build, this id becomes AppID: it names the directory
// where windows keep the placements Config.Remember asks for, which is
// otherwise named for the main window's title, the login item passed to
// platform.SetOpenAtLogin, and on X11 the windows' class. Give it the
// app's project id, so that a dev run and a built app agree.
//
// In the process that runs, fn receives every later launch on the UI
// thread, where CurrentWindow is the window that last had the focus. It is
// where the app brings a window forward and opens the files it was given:
//
//	err := app.SingleInstance("com.example.editor", func(l platform.Launch) {
//		app.Focus()
//		m.open(l.Args...)
//	})
//	if errors.Is(err, platform.ErrRunning) {
//		return
//	}
//
// Injectable hooks for SingleInstance Wayland activation tests.
var (
	activateWindowWithToken    = native.ActivateWithToken
	windowVisibleForActivation = (*Window).Visible
)

func (a *App) SingleInstance(id string, fn func(platform.Launch)) error {
	release, err := platform.ClaimInstance(id, func(l platform.Launch) {
		a.deliverSingleInstanceLaunch(l, fn)
	})
	if err != nil {
		return err
	}
	a.releaseInstance = release
	a.instanceID = id
	instanceName.Store(&id)
	return nil
}

func (a *App) deliverSingleInstanceLaunch(l platform.Launch, fn func(platform.Launch)) {
	a.onLaunch(l)
	hasToken := l.ActivationToken != "" && strings.IndexByte(l.ActivationToken, 0) < 0
	if !hasToken && fn == nil {
		return
	}
	a.postHandler(func() {
		a.handleSingleInstanceLaunch(l, hasToken, fn)
	})
}

func (a *App) handleSingleInstanceLaunch(l platform.Launch, hasToken bool, fn func(platform.Launch)) {
	var before map[*Window]struct{}
	if hasToken && fn != nil {
		existing := a.Windows()
		before = make(map[*Window]struct{}, len(existing))
		for _, w := range existing {
			before[w] = struct{}{}
		}
	}
	if fn != nil {
		fn(l)
	}
	if hasToken {
		if nw := a.activationTargetAfter(before); nw != nil {
			activateWindowWithToken(nw, l.ActivationToken)
		}
	}
}

func (a *App) activationTargetAfter(before map[*Window]struct{}) *ggwd.Window {
	open := a.Windows()
	// 1. Prefer the newest visible, focusable window opened during fn(l).
	if before != nil {
		for i := len(open) - 1; i >= 0; i-- {
			w := open[i]
			if w == nil || w.Closed() || w.cfg.Unfocused {
				continue
			}
			if _, existed := before[w]; existed {
				continue
			}
			if !windowVisibleForActivation(w) {
				continue
			}
			if nw := w.window.Load(); nw != nil {
				return nw
			}
		}
	}
	// 2. Otherwise prefer a currently visible window: focused -> main -> any open.
	if w := a.focus.Load(); w != nil && !w.Closed() && windowVisibleForActivation(w) {
		if nw := w.window.Load(); nw != nil {
			return nw
		}
	}
	if a.main != nil && !a.main.Closed() && windowVisibleForActivation(a.main) {
		if nw := a.main.window.Load(); nw != nil {
			return nw
		}
	}
	for _, w := range open {
		if w != nil && !w.Closed() && windowVisibleForActivation(w) {
			if nw := w.window.Load(); nw != nil {
				return nw
			}
		}
	}
	// 3. Fallback if no window reports visible yet.
	if w := a.focus.Load(); w != nil && !w.Closed() {
		if nw := w.window.Load(); nw != nil {
			return nw
		}
	}
	if a.main != nil && !a.main.Closed() {
		if nw := a.main.window.Load(); nw != nil {
			return nw
		}
	}
	for _, w := range open {
		if w != nil && !w.Closed() {
			if nw := w.window.Load(); nw != nil {
				return nw
			}
		}
	}
	return nil
}

// Appearance is the light or dark look of what the platform draws for the
// app: title bars, and on some desktops scroll bars and menus.
type Appearance uint8

// The appearances.
const (
	// AppearanceSystem matches opaque window backgrounds and otherwise follows the desktop.
	AppearanceSystem Appearance = iota
	AppearanceLight
	AppearanceDark
)

// appearance is what SetAppearance asked for, applied when Run starts if
// it was asked for before.
var appearance atomic.Uint32

// SetAppearance sets the look of the chrome the platform draws around the
// app's windows. An explicit light or dark appearance takes precedence over
// the window background. It may be called from any goroutine, and
// before Run.
func SetAppearance(a Appearance) {
	if Appearance(appearance.Swap(uint32(a))) == a {
		return
	}
	if appRunning.Load() {
		applyAppearance()
	}
}

// applyAppearance hands the appearance to the engine, which needs a
// running app to change a window.
func applyAppearance() {
	autoMode.Store(int32(ggwd.ColorModeUnknown))
	mode := ggwd.ColorModeUnknown
	switch Appearance(appearance.Load()) {
	case AppearanceLight:
		mode = ggwd.ColorModeLight
	case AppearanceDark:
		mode = ggwd.ColorModeDark
	}
	ggwd.SetPreferredColorMode(mode)
}

// ggwd applies one preference across all windows. SetAppearance can reset
// this cache from any goroutine.
var autoMode atomic.Int32

func syncSurfaceAppearance(bg color.Color) {
	r, g, b, _ := bg.RGBA()
	mode := ggwd.ColorModeLight
	if 0.2126*float64(r)+0.7152*float64(g)+0.0722*float64(b) < 0.5*65535 {
		mode = ggwd.ColorModeDark
	}
	if autoMode.Load() == int32(mode) {
		return
	}
	autoMode.Store(int32(mode))
	ggwd.SetPreferredColorMode(mode)
	// Honor an explicit request that raced the native call.
	if Appearance(appearance.Load()) != AppearanceSystem {
		applyAppearance()
	}
}

var systemDark = State(false)

// SystemDark follows whether the desktop is set to a dark appearance, for
// an app that follows it:
//
//	theme.Bind(ggui.SystemDark(), theme.Dark(), theme.Default())
//
// It is seeded when the App starts and updated immediately when the operating
// system reports an appearance change. Before Run and where the platform
// cannot tell, it is false; under a Probe it follows Probe.SetSystemDark
// (false by default).
func SystemDark() Readable[bool] {
	if p, ok := lookupProbe(); ok {
		return p.systemDarkSignal()
	}
	return systemDark
}

// CurrentClipboard is the clipboard of the Window or Probe whose frame is
// running, for a widget that cuts, copies or pastes: text fields use it.
// Replace an app's with App.SetClipboard or a window's with Window.SetClipboard;
// a Probe has one of its own.
func CurrentClipboard() platform.Clipboard {
	if l := runningLoop(); l != nil {
		if l.host != nil {
			if c := l.host.Clipboard(); c != nil {
				return c
			}
		}
		if l.clipboard != nil {
			return l.clipboard
		}
	}
	return systemClipboard
}

// systemClipboard serves a clipboard use with no frame loop running.
var systemClipboard = platform.NativeClipboard()

// SemanticsHost is the part of Host that reads and drives the accessibility
// tree.
type SemanticsHost interface {
	// PerformAction carries out an accessibility action on a node.
	PerformAction(id NodeID, act SemanticsAction)
	// Announce queues text for assistive technology to speak.
	Announce(text string, politeness Politeness)
	// Semantics returns the accessibility tree the last frame published.
	Semantics() *SemTree
}

// NotificationHost is the part of Host that shows desktop notifications.
type NotificationHost interface {
	// Notify shows a desktop notification: the platform's under an App,
	// recorded for Probe.Notifications under a Probe.
	Notify(n Notification) error
	// RemoveNotification withdraws the notification with id.
	RemoveNotification(id string)
	// OnNotification registers fn for clicks on the app's notifications;
	// see App.OnNotification.
	OnNotification(fn func(NotificationResponse))
}

// Host is what Window and Probe have in common: the frame loop's surface for
// code that should run the same under a window and under a test. Write
// setup against it and hand either one in:
//
//	func shortcuts(h ggui.Host) {
//		h.Shortcut("cmd+s", save)
//	}
//	...
//	shortcuts(app.MainWindow()) // in main
//	shortcuts(p)                // in a test, with p := ggui.ProbeBuilder(...)
//
// Setup is left out on purpose: it returns the concrete type for chaining.
// SemanticsHost and NotificationHost name the accessibility and the
// notification halves of the surface.
type Host interface {
	SemanticsHost
	NotificationHost
	// Post queues fn to run on the UI thread before the next frame's input;
	// before the window opens, it waits for Setup and the first build.
	Post(fn func())
	// OnFrame registers fn to run once per frame, before input is dispatched.
	OnFrame(fn func()) Cleanup
	// OnKey registers a global key handler that sees every press first.
	OnKey(fn func(KeyEvent) bool) Cleanup
	// Shortcut runs fn on the chord; see ParseChord for the names.
	Shortcut(chord string, fn func()) *ShortcutHandle
	// OnDrop registers a handler for files dropped onto the window that no
	// drop zone under the cursor took.
	OnDrop(fn func(DropEvent)) Cleanup
	// Dialogs opens the file and message dialogs: the platform's under a
	// Window, a platform.StubFilePicker under a Probe.
	Dialogs() platform.Dialogs
	// OnCloseRequest registers fn to decide whether the window closes when
	// the user asks to close it.
	OnCloseRequest(fn func() bool) Cleanup
	// Clipboard holds the text cut, copy and paste move: the system's under
	// a Window, a platform.MemoryClipboard of the probe's own under a Probe.
	Clipboard() platform.Clipboard
	// Keychain holds small secrets for the app: the operating system's
	// credential store under a Window, a *keychain.Memory of the probe's own
	// under a Probe.
	Keychain() keychain.Store
	// Close disposes everything the host built.
	Close()
}

var (
	_ Host = (*Window)(nil)
	_ Host = (*Probe)(nil)
)

// WithHost adapts a builder that takes the active Host directly into a Builder
// for New, Run, OpenWindow or ProbeBuilder. It passes CurrentHost() when the
// window or probe builds its root tree, avoiding forward declarations for
// Post, Dialogs or Shortcut registration.
//
//	ggui.Run(cfg, ggui.WithHost(func(h ggui.Host) ggui.Widget {
//		m := newModel(h.Post, h.Dialogs())
//		h.Shortcut("cmd+k", m.openSearch)
//		return view(m)
//	}))
func WithHost(build func(Host) Widget) Builder {
	return func() Widget { return build(CurrentHost()) }
}

// CurrentHost returns the Host whose tree is running: the Window a component
// was built in or a handler was called from, or the Probe under a test.
// It is how a widget reaches the dialogs, the clipboard or Post without
// the model carrying them:
//
//	ui.Button("Open…", func() {
//		path, err := ggui.CurrentHost().Dialogs().OpenFile(platform.FileDialog{})
//		...
//	})
//
// A component captures it while it is built to use it later from a
// goroutine. It panics outside any window or probe.
func CurrentHost() Host {
	if h, ok := LookupHost(); ok {
		return h
	}
	panic("ggui: CurrentHost outside a window or probe")
}

// LookupHost returns the Host CurrentHost would, and false where CurrentHost
// panics: outside any window or probe. It is for a widget that may also be
// laid out on its own, as a test or a measurement does, and can do without
// the host there, such as one that asks the host to Post the end of a load
// when there is a host to tell.
func LookupHost() (Host, bool) {
	if l := loopOf(reactive.CurrentOwner()); l != nil {
		return l.host, true
	}
	if l := runningLoop(); l != nil {
		return l.host, true
	}
	return nil, false
}

// CurrentScale returns the device pixels per logical pixel of the window or
// probe LookupHost finds, as its Canvas.Scale says, and 1 outside any. It is
// for Layout, which has no Canvas to ask: a widget that sizes what it
// rasterizes or decodes for the screen it is shown on can know it in its
// first layout, before Paint is given a Canvas.
func CurrentScale() float64 {
	h, _ := LookupHost()
	switch h := h.(type) {
	case *Window:
		return h.canvas.Scale()
	case *Probe:
		return h.canvas.Scale()
	}
	return 1
}

// WindowScale follows the device pixels per logical pixel of the window or
// probe LookupHost finds, and is always 1 outside any. Where CurrentScale
// is the factor now, for a Layout to read, this is a source: what derives
// from it, the name of an image rasterized for the screen, say, is derived
// again when the window moves to a screen of another density or
// Probe.SetScale changes the factor. Ask for it where the widget is built
// or mounted, in a Component's setup, a Builder or a Custom's mount, and
// read it from a Layout or later: a window learns its factor with its
// first frame, and reports 1 before. Asked for outside any window or
// probe, before the app or the probe exists, it is a constant 1 that never
// follows one, which a ggui_debug build reports.
func WindowScale() Readable[float64] {
	h, _ := LookupHost()
	switch h := h.(type) {
	case *Window:
		return h.scale
	case *Probe:
		return h.scaleSignal()
	}
	if reactive.Debug {
		origin := reactive.Origin()
		reactive.ReportOnce("window-scale-outside "+origin,
			"ggui: %s asked for WindowScale outside any window or probe, and follows no scale; ask for it where the widget is built or mounted",
			origin)
	}
	return Const(1.0)
}

// CurrentWindow returns the Window CurrentHost would, or nil under a Probe, which
// has no native window to move or retitle.
func CurrentWindow() *Window {
	w, _ := CurrentHost().(*Window)
	return w
}
