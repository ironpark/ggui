package updater

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/i18n"
	"github.com/ironpark/ggui/internal/reactive"
)

// Phase describes the current UI stage of an update Controller.
type Phase int

const (
	PhaseIdle Phase = iota
	PhaseChecking
	PhaseUpToDate
	PhaseAvailable
	PhaseDownloading
	PhaseReadyToInstall
	PhaseInstalling
	PhaseError
)

// String returns a human-readable name for p.
func (p Phase) String() string {
	switch p {
	case PhaseIdle:
		return "Idle"
	case PhaseChecking:
		return "Checking"
	case PhaseUpToDate:
		return "UpToDate"
	case PhaseAvailable:
		return "Available"
	case PhaseDownloading:
		return "Downloading"
	case PhaseReadyToInstall:
		return "ReadyToInstall"
	case PhaseInstalling:
		return "Installing"
	case PhaseError:
		return "Error"
	default:
		return fmt.Sprintf("Phase(%d)", int(p))
	}
}

// ExternalUpdate describes how a user updates an installation managed by an
// external package manager (such as Homebrew, Chocolatey, APT, or DNF) or a
// read-only installation that cannot replace itself in place.
type ExternalUpdate struct {
	// Message explains how to update this installation (shown in the panel).
	Message string
	// Command is an optional terminal command rendered in a copyable code block.
	Command string
	// ActionLabel overrides the primary action button text.
	ActionLabel string
	// OnAction runs when the user clicks the primary action button.
	OnAction func()
}

// ControllerConfig configures a reactive Controller for an Updater.
type ControllerConfig struct {
	// Post marshals callbacks onto the UI goroutine (for example app.Post or
	// probe.Post). May also be wired later via Attach or SetPost.
	Post func(func())

	// Quit shuts down the running application when ApplyOptions.QuitFunc is
	// invoked (for example app.Quit or app.Close). May also be wired later via
	// Attach or SetQuit.
	Quit func()

	// Relaunch controls ApplyOptions.Relaunch. Defaults to true when nil.
	Relaunch *bool

	// RelaunchArgs optionally returns command-line arguments passed to the
	// relaunched application via ApplyOptions.RelaunchArgs.
	RelaunchArgs func() []string

	// SilentInstall controls ApplyOptions.Silent. Defaults to true when nil so
	// installer-based upgrades (such as Windows Name-Setup.exe) run seamlessly.
	SilentInstall *bool

	// AutoOpenOnBackground controls whether CheckSilent and StartBackground
	// automatically open the update dialog (Controller.Open) when an update is
	// discovered. Defaults to true when nil. Set to false when the application
	// surfaces background updates through its own banner or tray menu.
	AutoOpenOnBackground *bool

	// BeforeInstall, when non-nil, is invoked on the UI goroutine before
	// Controller.Install applies a downloaded update. Call proceed to continue
	// installing (for example after confirming with the user or stopping child
	// processes); omitting proceed cancels the install and leaves the controller
	// in PhaseReadyToInstall.
	BeforeInstall func(rel *Release, proceed func())

	// ResolveExternal, when non-nil, inspects a discovered release and returns
	// external update instructions when this installation is managed by a
	// package manager (Homebrew, Chocolatey, APT, DNF) or cannot self-update.
	// Returning nil uses the normal in-app download and apply flow.
	ResolveExternal func(rel *Release) *ExternalUpdate

	// Translate optionally localizes built-in update UI strings. When nil, the
	// UI falls back to ggui/i18n from the active environment (ggui.CurrentEnv).
	// Call TranslationKeys to retrieve the complete list of keys passed to Translate.
	Translate func(key string, args ...any) string

	// OnLink handles link taps inside Markdown release notes and the full
	// release notes action. Only validated https (and http when
	// Config.AllowInsecureHTTP is true) and safe mailto URLs are forwarded;
	// unsafe schemes such as javascript: or file:// are rejected. When nil,
	// validated https (and allowed http) URLs are opened in the system browser.
	OnLink func(url string)
}

type failedOp int

const (
	failedNone failedOp = iota
	failedCheck
	failedDownload
	failedInstall
)

// Controller bridges an *Updater to reactive ggui state and UI controls.
//
// All exported *ggui.StateValue fields are mutated strictly on the UI goroutine
// (via Post) so builds with -race and -tags ggui_debug never race or panic.
type Controller struct {
	// Open controls update modal/window visibility and binds directly to ui.Dialog.
	Open *ggui.StateValue[bool]
	// Phase tracks the current stage of the update flow.
	Phase *ggui.StateValue[Phase]
	// Release holds the currently available update release, if any.
	Release *ggui.StateValue[*Release]
	// Downloaded holds the verified downloaded update ready to install, if any.
	Downloaded *ggui.StateValue[*DownloadedUpdate]
	// Progress reports download completion in the range [0, 1].
	Progress *ggui.StateValue[float64]
	// ProgressText holds a formatted status line during download and verification.
	ProgressText *ggui.StateValue[string]
	// ErrText holds the most recent user-visible error message when Phase is PhaseError.
	ErrText *ggui.StateValue[string]
	// AutoCheck mirrors Updater.AutoCheckEnabled() for binding to a checkbox.
	AutoCheck *ggui.StateValue[bool]
	// ManualCheck reports whether the current or most recent check was user-initiated.
	ManualCheck *ggui.StateValue[bool]

	updater *Updater

	mu                   sync.Mutex
	post                 func(func())
	pending              []func()
	draining             bool
	quit                 func()
	relaunch             bool
	relaunchArgs         func() []string
	silentInstall        bool
	autoOpenOnBackground bool
	beforeInstall        func(rel *Release, proceed func())
	resolveExternal      func(rel *Release) *ExternalUpdate
	translateFn          func(key string, args ...any) string
	onLink               func(url string)
	opSeq                uint64
	cancelOp             context.CancelFunc
	silentSeq            uint64
	cancelSilent         context.CancelFunc
	lastFailed           failedOp
	retryAutoInstall     bool
}

// NewController creates a reactive UI Controller wrapping u.
func NewController(u *Updater, cfg ...ControllerConfig) *Controller {
	if u == nil {
		panic("updater: NewController requires a non-nil *Updater")
	}
	var c ControllerConfig
	if len(cfg) > 0 {
		c = cfg[0]
	}
	relaunch := true
	if c.Relaunch != nil {
		relaunch = *c.Relaunch
	}
	silentInstall := true
	if c.SilentInstall != nil {
		silentInstall = *c.SilentInstall
	}
	autoOpenOnBackground := true
	if c.AutoOpenOnBackground != nil {
		autoOpenOnBackground = *c.AutoOpenOnBackground
	}

	return &Controller{
		Open:                 ggui.State(false),
		Phase:                ggui.State(PhaseIdle),
		Release:              ggui.State[*Release](nil),
		Downloaded:           ggui.State[*DownloadedUpdate](nil),
		Progress:             ggui.State(0.0),
		ProgressText:         ggui.State(""),
		ErrText:              ggui.State(""),
		AutoCheck:            ggui.State(u.AutoCheckEnabled()),
		ManualCheck:          ggui.State(false),
		updater:              u,
		post:                 c.Post,
		quit:                 c.Quit,
		relaunch:             relaunch,
		relaunchArgs:         c.RelaunchArgs,
		silentInstall:        silentInstall,
		autoOpenOnBackground: autoOpenOnBackground,
		beforeInstall:        c.BeforeInstall,
		resolveExternal:      c.ResolveExternal,
		translateFn:          c.Translate,
		onLink:               c.OnLink,
	}
}

// Attach wires app.Post and app.Quit into c and returns c for chaining.
func (c *Controller) Attach(app *ggui.App) *Controller {
	if app == nil {
		return c
	}
	c.mu.Lock()
	c.post = app.Post
	c.quit = app.Quit
	c.mu.Unlock()
	c.flushPending()
	return c
}

// SetPost sets the UI goroutine marshaler (for example probe.Post or window.Post).
func (c *Controller) SetPost(fn func(func())) {
	c.mu.Lock()
	c.post = fn
	c.mu.Unlock()
	c.flushPending()
}

// SetQuit sets the application quit callback passed to ApplyOptions.QuitFunc.
func (c *Controller) SetQuit(fn func()) {
	c.mu.Lock()
	c.quit = fn
	c.mu.Unlock()
}

// ensurePost sets Post only if none has been configured yet.
func (c *Controller) ensurePost(fn func(func())) {
	if fn == nil {
		return
	}
	c.mu.Lock()
	if c.post == nil {
		c.post = fn
	}
	c.mu.Unlock()
	c.flushPending()
}

// ensureQuit sets Quit only if none has been configured yet.
func (c *Controller) ensureQuit(fn func()) {
	if fn == nil {
		return
	}
	c.mu.Lock()
	if c.quit == nil {
		c.quit = fn
	}
	c.mu.Unlock()
}

// Updater returns the underlying *Updater.
func (c *Controller) Updater() *Updater {
	return c.updater
}

// Channel returns the active normalized update channel of the underlying Updater.
func (c *Controller) Channel() string {
	return c.updater.Channel()
}

// SetChannel changes the active update channel at runtime without
// reconstructing the Updater or Controller or restarting background checks.
// Empty, "stable", and "default" select the default channel. Any in-flight
// check for the previous channel is canceled, and a previously discovered
// release that is no longer eligible on the new channel is cleared back to
// PhaseIdle. Active downloads or installs are not disrupted; one of a release
// that is no longer eligible is forgotten if it fails or is canceled, and Retry
// then checks the new channel. Call SetChannel on the UI thread (or before the
// UI starts).
func (c *Controller) SetChannel(channel string) {
	next := normalizeChannel(channel)
	prev := c.updater.Channel()
	c.updater.SetChannel(next)
	if prev == next {
		return
	}
	c.cancelSilentOp()
	switch reactive.Peek(c.Phase) {
	case PhaseChecking:
		c.cancelActiveOp()
		reactive.Set(c.Phase, PhaseIdle)
	case PhaseAvailable, PhaseError:
		if rel := reactive.Peek(c.Release); rel != nil && !channelMatches(rel.Item.Channel, next) {
			c.setFailedOp(failedNone, false)
			reactive.Set(c.Release, nil)
			reactive.Set(c.Downloaded, nil)
			reactive.Set(c.ErrText, "")
			reactive.Set(c.Phase, PhaseIdle)
		}
	case PhaseUpToDate:
		reactive.Set(c.Phase, PhaseIdle)
	}
}

// forgetIneligible forgets the selected release, and what was downloaded of
// it, when the channel changed since to one it is not on, and reports whether
// it did. SetChannel leaves it for as long as it downloads or installs.
func (c *Controller) forgetIneligible() bool {
	rel := reactive.Peek(c.Release)
	if rel == nil || channelMatches(rel.Item.Channel, c.updater.Channel()) {
		return false
	}
	reactive.Set(c.Release, nil)
	reactive.Set(c.Downloaded, nil)
	return true
}

func (c *Controller) linkHandler() func(string) {
	c.mu.Lock()
	fn := c.onLink
	c.mu.Unlock()
	return fn
}

func (c *Controller) tr(key string, args ...any) string {
	c.mu.Lock()
	fn := c.translateFn
	c.mu.Unlock()
	if fn != nil {
		return fn(key, args...)
	}
	return reactive.Get(i18n.T(key, args...))
}

func (c *Controller) externalUpdate(rel *Release) *ExternalUpdate {
	if rel == nil {
		return nil
	}
	c.mu.Lock()
	fn := c.resolveExternal
	c.mu.Unlock()
	if fn == nil {
		return nil
	}
	return fn(rel)
}

func (c *Controller) postUI(fn func()) {
	if fn == nil {
		return
	}
	c.mu.Lock()
	if c.post == nil || c.draining || len(c.pending) > 0 {
		c.pending = append(c.pending, fn)
		shouldFlush := c.post != nil && !c.draining
		c.mu.Unlock()
		if shouldFlush {
			c.flushPending()
		}
		return
	}
	post := c.post
	c.mu.Unlock()
	post(fn)
}

func (c *Controller) flushPending() {
	c.mu.Lock()
	if c.post == nil || len(c.pending) == 0 || c.draining {
		c.mu.Unlock()
		return
	}
	c.draining = true
	c.mu.Unlock()

	done := false
	defer func() {
		if !done {
			c.mu.Lock()
			c.draining = false
			c.mu.Unlock()
		}
	}()

	for {
		c.mu.Lock()
		if c.post == nil || len(c.pending) == 0 {
			c.draining = false
			done = true
			c.mu.Unlock()
			return
		}
		post := c.post
		fn := c.pending[0]
		c.pending[0] = nil
		c.pending = c.pending[1:]
		if len(c.pending) == 0 {
			c.pending = nil
		}
		c.mu.Unlock()
		post(fn)
	}
}

func (c *Controller) beginOp() (uint64, context.Context) {
	c.mu.Lock()
	if c.cancelOp != nil {
		c.cancelOp()
	}
	if c.cancelSilent != nil {
		c.cancelSilent()
		c.cancelSilent = nil
	}
	c.silentSeq++
	c.opSeq++
	seq := c.opSeq
	ctx, cancel := context.WithCancel(context.Background())
	c.cancelOp = cancel
	c.mu.Unlock()
	return seq, ctx
}

func (c *Controller) currentOpSeq() uint64 {
	c.mu.Lock()
	seq := c.opSeq
	c.mu.Unlock()
	return seq
}

func (c *Controller) isCurrentOp(seq uint64) bool {
	c.mu.Lock()
	ok := c.opSeq == seq
	c.mu.Unlock()
	return ok
}

func (c *Controller) clearOp(seq uint64) {
	c.mu.Lock()
	if c.opSeq == seq {
		if c.cancelOp != nil {
			c.cancelOp()
			c.cancelOp = nil
		}
	}
	c.mu.Unlock()
}

func (c *Controller) cancelActiveOp() {
	c.mu.Lock()
	c.opSeq++
	if c.cancelOp != nil {
		c.cancelOp()
		c.cancelOp = nil
	}
	c.mu.Unlock()
}

func (c *Controller) beginSilentOp() (uint64, context.Context) {
	c.mu.Lock()
	if c.cancelSilent != nil {
		c.cancelSilent()
	}
	c.silentSeq++
	seq := c.silentSeq
	ctx, cancel := context.WithCancel(context.Background())
	c.cancelSilent = cancel
	c.mu.Unlock()
	return seq, ctx
}

func (c *Controller) isCurrentSilentOp(seq uint64) bool {
	c.mu.Lock()
	ok := c.silentSeq == seq
	c.mu.Unlock()
	return ok
}

func (c *Controller) clearSilentOp(seq uint64) {
	c.mu.Lock()
	if c.silentSeq == seq {
		if c.cancelSilent != nil {
			c.cancelSilent()
			c.cancelSilent = nil
		}
	}
	c.mu.Unlock()
}

func (c *Controller) cancelSilentOp() {
	c.mu.Lock()
	c.silentSeq++
	if c.cancelSilent != nil {
		c.cancelSilent()
		c.cancelSilent = nil
	}
	c.mu.Unlock()
}

func (c *Controller) setFailedOp(op failedOp, autoInstall bool) {
	c.mu.Lock()
	c.lastFailed = op
	c.retryAutoInstall = autoInstall
	c.mu.Unlock()
}

func (c *Controller) getFailedOp() (failedOp, bool) {
	c.mu.Lock()
	op, auto := c.lastFailed, c.retryAutoInstall
	c.mu.Unlock()
	return op, auto
}

// CheckNow initiates a user-driven update check (bypassing skipped versions and
// phased rollout delays), opens the update UI immediately in PhaseChecking, and
// transitions to PhaseAvailable, PhaseUpToDate, or PhaseError when complete.
func (c *Controller) CheckNow() {
	if reactive.Peek(c.Phase) == PhaseInstalling {
		return
	}
	seq, ctx := c.beginOp()
	c.setFailedOp(failedNone, false)

	reactive.Set(c.ManualCheck, true)
	reactive.Set(c.ErrText, "")
	reactive.Set(c.Progress, 0)
	reactive.Set(c.ProgressText, "")
	reactive.Set(c.Phase, PhaseChecking)
	reactive.Set(c.Open, true)

	u := c.updater
	go func() {
		rel, ok, err := u.CheckWithOptions(ctx, CheckOptions{Manual: true})
		c.postUI(func() {
			if !c.isCurrentOp(seq) {
				return
			}
			c.clearOp(seq)
			if err != nil {
				if errors.Is(err, context.Canceled) && ctx.Err() != nil {
					return
				}
				c.setFailedOp(failedCheck, false)
				reactive.Set(c.ErrText, err.Error())
				reactive.Set(c.Phase, PhaseError)
				return
			}
			c.setFailedOp(failedNone, false)
			if !ok || rel == nil {
				reactive.Set(c.Release, nil)
				reactive.Set(c.Downloaded, nil)
				reactive.Set(c.Phase, PhaseUpToDate)
				return
			}
			reactive.Set(c.Release, rel)
			reactive.Set(c.Downloaded, nil)
			reactive.Set(c.Phase, PhaseAvailable)
		})
	}()
}

// CheckSilent performs an automatic background check without opening the update
// UI while checking. Following Sparkle UX, it remains silent if the app is up
// to date or if a transient network error occurs, and opens the dialog only
// when an eligible update is discovered.
func (c *Controller) CheckSilent() {
	seq, ctx := c.beginSilentOp()
	u := c.updater

	go func() {
		rel, ok, err := u.CheckWithOptions(ctx, CheckOptions{Manual: false})
		if err != nil || !ok || rel == nil || ctx.Err() != nil {
			c.clearSilentOp(seq)
			return
		}
		c.postUI(func() {
			if !c.isCurrentSilentOp(seq) {
				return
			}
			c.clearSilentOp(seq)
			c.presentBackgroundReleaseOnUI(rel)
		})
	}()
}

// StartBackground launches periodic automatic checks via Updater.StartBackground
// and opens the update dialog on the UI goroutine whenever an eligible update
// is found. Call stop (or cancel ctx) to shut down the background goroutine.
func (c *Controller) StartBackground(ctx context.Context) (stop func()) {
	if ctx == nil {
		ctx = context.Background()
	}
	return c.updater.StartBackground(ctx, func(rel *Release) {
		if rel == nil {
			return
		}
		c.presentBackgroundRelease(rel)
	})
}

func (c *Controller) presentBackgroundRelease(rel *Release) {
	c.postUI(func() {
		c.presentBackgroundReleaseOnUI(rel)
	})
}

func (c *Controller) presentBackgroundReleaseOnUI(rel *Release) {
	if rel == nil {
		return
	}
	if !channelMatches(rel.Item.Channel, c.updater.Channel()) {
		return
	}
	switch reactive.Peek(c.Phase) {
	case PhaseChecking, PhaseDownloading, PhaseReadyToInstall, PhaseInstalling:
		return
	}
	skipped := strings.TrimSpace(c.updater.SkippedVersion())
	if skipped != "" && !rel.IsCriticalFor(c.updater.Config().CurrentVersion) && CompareVersion(rel.CompareVersion(), skipped) <= 0 {
		return
	}
	c.setFailedOp(failedNone, false)
	reactive.Set(c.ManualCheck, false)
	reactive.Set(c.Release, rel)
	reactive.Set(c.Downloaded, nil)
	reactive.Set(c.Progress, 0)
	reactive.Set(c.ProgressText, "")
	reactive.Set(c.ErrText, "")
	reactive.Set(c.Phase, PhaseAvailable)
	c.mu.Lock()
	autoOpen := c.autoOpenOnBackground
	c.mu.Unlock()
	if autoOpen {
		reactive.Set(c.Open, true)
	}
}

// Download downloads and verifies the currently selected Release in the
// background, updating Progress and ProgressText on the UI goroutine and
// transitioning to PhaseReadyToInstall on success.
func (c *Controller) Download() {
	c.startDownload(false)
}

// DownloadAndInstall downloads and verifies the currently selected Release and
// immediately begins installation upon verification.
func (c *Controller) DownloadAndInstall() {
	c.startDownload(true)
}

func (c *Controller) startDownload(autoInstall bool) {
	if reactive.Peek(c.Phase) == PhaseInstalling {
		return
	}
	rel := reactive.Peek(c.Release)
	if rel == nil {
		return
	}
	if ext := c.externalUpdate(rel); ext != nil {
		if ext.OnAction != nil {
			ext.OnAction()
		}
		return
	}

	seq, ctx := c.beginOp()
	c.setFailedOp(failedNone, false)

	reactive.Set(c.Downloaded, nil)
	reactive.Set(c.ErrText, "")
	reactive.Set(c.Progress, 0)
	reactive.Set(c.ProgressText, c.tr("Starting download…"))
	reactive.Set(c.Phase, PhaseDownloading)
	reactive.Set(c.Open, true)

	u := c.updater
	go func() {
		const minUpdateInterval = 33 * time.Millisecond
		var lastReport time.Time
		var lastDone bool

		onProgress := func(p DownloadProgress) {
			if ctx.Err() != nil {
				return
			}
			now := time.Now()
			done := p.Total > 0 && p.Downloaded >= p.Total
			if !done && !lastReport.IsZero() && now.Sub(lastReport) < minUpdateInterval {
				return
			}
			if done && lastDone {
				return
			}
			lastReport = now
			if done {
				lastDone = true
			}

			frac := p.Fraction
			if frac < 0 {
				frac = 0
			} else if frac > 1 {
				frac = 1
			}

			c.postUI(func() {
				if !c.isCurrentOp(seq) {
					return
				}
				reactive.Set(c.Progress, frac)
				reactive.Set(c.ProgressText, c.formatProgressText(p))
			})
		}

		upd, err := u.Download(ctx, rel, onProgress)
		c.postUI(func() {
			if !c.isCurrentOp(seq) {
				return
			}
			c.clearOp(seq)
			if err != nil {
				if errors.Is(err, context.Canceled) && ctx.Err() != nil {
					return
				}
				if c.forgetIneligible() {
					c.setFailedOp(failedCheck, false)
				} else {
					c.setFailedOp(failedDownload, autoInstall)
				}
				reactive.Set(c.ErrText, err.Error())
				reactive.Set(c.Phase, PhaseError)
				return
			}
			c.setFailedOp(failedNone, false)
			reactive.Set(c.Progress, 1.0)
			if upd.Verified {
				reactive.Set(c.ProgressText, c.tr("Signature verified."))
			} else {
				reactive.Set(c.ProgressText, c.tr("Download complete."))
			}
			reactive.Set(c.Downloaded, upd)
			reactive.Set(c.Phase, PhaseReadyToInstall)
			if autoInstall {
				c.Install()
			}
		})
	}()
}

// CancelDownload aborts an active download and returns to PhaseAvailable when a
// release is still selected (or PhaseIdle otherwise).
func (c *Controller) CancelDownload() {
	if reactive.Peek(c.Phase) != PhaseDownloading {
		return
	}
	c.cancelActiveOp()
	reactive.Set(c.Progress, 0)
	reactive.Set(c.ProgressText, "")
	reactive.Set(c.ErrText, "")
	c.forgetIneligible()
	if reactive.Peek(c.Release) != nil {
		reactive.Set(c.Phase, PhaseAvailable)
		return
	}
	reactive.Set(c.Phase, PhaseIdle)
}

// Install hands the verified DownloadedUpdate to Updater.Apply in the
// background, transitioning to PhaseInstalling and reporting any error in
// PhaseError. If ControllerConfig.BeforeInstall is set, it is invoked on the
// UI goroutine first and must call proceed to continue installing.
func (c *Controller) Install() {
	switch reactive.Peek(c.Phase) {
	case PhaseInstalling, PhaseChecking, PhaseDownloading:
		return
	}
	upd := reactive.Peek(c.Downloaded)
	if upd == nil {
		return
	}
	c.mu.Lock()
	before := c.beforeInstall
	c.mu.Unlock()
	if before != nil {
		rel := reactive.Peek(c.Release)
		if rel == nil {
			cp := upd.Release
			rel = &cp
		}
		expectedSeq := c.currentOpSeq()
		expectedUpd := upd
		var once sync.Once
		before(rel, func() {
			once.Do(func() {
				if !c.isCurrentOp(expectedSeq) {
					return
				}
				p := reactive.Peek(c.Phase)
				if p != PhaseReadyToInstall && p != PhaseError {
					return
				}
				if reactive.Peek(c.Downloaded) != expectedUpd {
					return
				}
				c.applyDownloaded()
			})
		})
		return
	}
	c.applyDownloaded()
}

func (c *Controller) applyDownloaded() {
	if reactive.Peek(c.Phase) == PhaseInstalling {
		return
	}
	upd := reactive.Peek(c.Downloaded)
	if upd == nil {
		return
	}

	c.mu.Lock()
	quit := c.quit
	relaunchArgsFn := c.relaunchArgs
	opts := ApplyOptions{
		Relaunch: c.relaunch,
		Silent:   c.silentInstall,
	}
	c.mu.Unlock()
	if relaunchArgsFn != nil {
		opts.RelaunchArgs = relaunchArgsFn()
	}
	if quit != nil {
		opts.QuitFunc = func() {
			c.postUI(quit)
		}
	}

	seq, ctx := c.beginOp()
	c.setFailedOp(failedNone, false)

	reactive.Set(c.ErrText, "")
	reactive.Set(c.Phase, PhaseInstalling)
	reactive.Set(c.Open, true)

	u := c.updater
	go func() {
		err := u.Apply(ctx, upd, opts)
		c.postUI(func() {
			if !c.isCurrentOp(seq) {
				return
			}
			c.clearOp(seq)
			if err != nil {
				if errors.Is(err, context.Canceled) && ctx.Err() != nil {
					return
				}
				if c.forgetIneligible() {
					c.setFailedOp(failedCheck, false)
				} else {
					c.setFailedOp(failedInstall, false)
				}
				reactive.Set(c.ErrText, err.Error())
				reactive.Set(c.Phase, PhaseError)
				reactive.Set(c.Open, true)
			}
		})
	}()
}

// Skip persists the current release's version as skipped, resets the controller
// to PhaseIdle, and closes the update UI.
func (c *Controller) Skip() {
	if reactive.Peek(c.Phase) == PhaseInstalling {
		return
	}
	c.cancelActiveOp()
	if rel := reactive.Peek(c.Release); rel != nil {
		_ = c.updater.SkipVersion(rel.CompareVersion())
	}
	c.setFailedOp(failedNone, false)
	reactive.Set(c.Release, nil)
	reactive.Set(c.Downloaded, nil)
	reactive.Set(c.Progress, 0)
	reactive.Set(c.ProgressText, "")
	reactive.Set(c.ErrText, "")
	reactive.Set(c.Phase, PhaseIdle)
	reactive.Set(c.Open, false)
}

// RemindLater dismisses the update prompt without skipping the release.
func (c *Controller) RemindLater() {
	c.Dismiss()
}

// Dismiss cancels any in-flight check or download and closes the update UI.
func (c *Controller) Dismiss() {
	p := reactive.Peek(c.Phase)
	if p == PhaseInstalling {
		return
	}
	if p == PhaseChecking || p == PhaseDownloading {
		c.cancelActiveOp()
		reactive.Set(c.Progress, 0)
		reactive.Set(c.ProgressText, "")
		c.forgetIneligible()
		if p == PhaseDownloading && reactive.Peek(c.Release) != nil {
			reactive.Set(c.Phase, PhaseAvailable)
		} else {
			reactive.Set(c.Phase, PhaseIdle)
		}
	} else if p == PhaseUpToDate || p == PhaseError {
		reactive.Set(c.Phase, PhaseIdle)
	}
	reactive.Set(c.Open, false)
}

// ToggleAutoCheck persists the automatic update check preference and updates
// the reactive AutoCheck state.
func (c *Controller) ToggleAutoCheck(enabled bool) {
	_ = c.updater.SetAutoCheckEnabled(enabled)
	reactive.Set(c.AutoCheck, enabled)
}

// Retry retries the most recently failed check, download, or install operation.
func (c *Controller) Retry() {
	op, autoInstall := c.getFailedOp()
	switch op {
	case failedCheck:
		c.CheckNow()
	case failedDownload:
		if autoInstall {
			c.DownloadAndInstall()
			return
		}
		c.Download()
	case failedInstall:
		c.Install()
	default:
		switch {
		case reactive.Peek(c.Downloaded) != nil:
			c.Install()
		case reactive.Peek(c.Release) != nil:
			c.Download()
		default:
			c.CheckNow()
		}
	}
}

func (c *Controller) formatProgressText(p DownloadProgress) string {
	if p.Total > 0 && p.Downloaded >= p.Total {
		return c.tr("Verifying signature…")
	}
	if p.Total > 0 {
		return fmt.Sprintf("%s / %s", formatBytes(p.Downloaded), formatBytes(p.Total))
	}
	if p.Downloaded > 0 {
		return c.tr("Downloaded %s", formatBytes(p.Downloaded))
	}
	return c.tr("Downloading…")
}

func formatBytes(n int64) string {
	if n < 0 {
		n = 0
	}
	const (
		kb = 1024.0
		mb = 1024.0 * 1024.0
		gb = 1024.0 * 1024.0 * 1024.0
	)
	f := float64(n)
	switch {
	case f >= gb:
		return fmt.Sprintf("%.2f GB", f/gb)
	case f >= mb:
		return fmt.Sprintf("%.1f MB", f/mb)
	case f >= kb:
		return fmt.Sprintf("%.1f KB", f/kb)
	default:
		return fmt.Sprintf("%d B", n)
	}
}
