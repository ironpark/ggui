package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type feedFaultKind int

const (
	feedFaultNone feedFaultKind = iota
	feedFaultUpToDate
	feedFaultHTTP500
	feedFaultBadXML
	feedFaultBetaOnly
)

type dlFaultKind int

const (
	dlFaultNone dlFaultKind = iota
	dlFaultHTTP503
	dlFaultBadSig
	dlFaultBadSHA
	dlFaultTooLarge
	dlFaultSlowBlocked
)

type applyFaultKind int

const (
	applyFaultNone applyFaultKind = iota
	applyFaultError
	applyFaultSlowBlocked
)

type beforeInstallMode int

const (
	beforeInstallNone beforeInstallMode = iota
	beforeInstallSyncProceed
	beforeInstallDecline
	beforeInstallAsyncProceed
)

// inProcessTransport is a zero-socket http.RoundTripper safe inside testing/synctest bubbles.
type inProcessTransport struct {
	mu        sync.Mutex
	feedFault feedFaultKind
	dlFault   dlFaultKind
	pubKey    string
	privKey   string
	payload   []byte
	validSig  string
	validSHA  string
	dlGate    chan struct{}
	closed    bool
}

func newInProcessTransport() *inProcessTransport {
	pub, priv, err := GenerateKeyPair()
	if err != nil {
		panic(err)
	}
	payload := []byte(strings.Repeat("homun-updater-archive-bytes-", 32))
	sig, err := SignBytes(priv, payload)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(payload)
	return &inProcessTransport{
		pubKey:   pub,
		privKey:  priv,
		payload:  payload,
		validSig: sig,
		validSHA: hex.EncodeToString(sum[:]),
	}
}

func (tr *inProcessTransport) setFaults(ff feedFaultKind, df dlFaultKind) {
	tr.mu.Lock()
	if tr.dlGate != nil {
		close(tr.dlGate)
		tr.dlGate = nil
	}
	tr.feedFault = ff
	tr.dlFault = df
	if df == dlFaultSlowBlocked && !tr.closed {
		tr.dlGate = make(chan struct{})
	}
	tr.mu.Unlock()
}

func (tr *inProcessTransport) releaseGates() {
	tr.mu.Lock()
	if tr.dlGate != nil {
		close(tr.dlGate)
		tr.dlGate = nil
	}
	tr.mu.Unlock()
}

func (tr *inProcessTransport) shutdown() {
	tr.mu.Lock()
	tr.closed = true
	if tr.dlGate != nil {
		close(tr.dlGate)
		tr.dlGate = nil
	}
	tr.mu.Unlock()
}

func (tr *inProcessTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := req.Context().Err(); err != nil {
		return nil, err
	}

	tr.mu.Lock()
	ff := tr.feedFault
	df := tr.dlFault
	gate := tr.dlGate
	payload := append([]byte(nil), tr.payload...)
	sig := tr.validSig
	sha := tr.validSHA
	tr.mu.Unlock()

	if strings.HasSuffix(req.URL.Path, "/appcast.xml") {
		switch ff {
		case feedFaultHTTP500:
			return makeHTTPResp(req, http.StatusInternalServerError, []byte("server error")), nil
		case feedFaultBadXML:
			return makeHTTPResp(req, http.StatusOK, []byte("<rss><broken")), nil
		}

		items := []Item{}
		switch ff {
		case feedFaultNone:
			encSig := sig
			encSHA := sha
			if df == dlFaultBadSig {
				encSig = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=="
			}
			if df == dlFaultBadSHA {
				encSHA = strings.Repeat("0", 64)
			}
			items = append(items,
				Item{
					Title:        "Stable 2.0.0",
					Version:      "2.0.0",
					ShortVersion: "2.0.0",
					Enclosures: []Enclosure{{
						URL:         "https://updates.example.com/update-2.0.0.zip",
						Length:      int64(len(payload)),
						Type:        "application/octet-stream",
						EdSignature: encSig,
						SHA256:      encSHA,
						OS:          "macos",
						Arch:        "arm64",
					}},
				},
				Item{
					Title:        "Beta 2.1.0-beta.1",
					Version:      "2.1.0-beta.1",
					ShortVersion: "2.1.0-beta.1",
					Channel:      "beta",
					Enclosures: []Enclosure{{
						URL:         "https://updates.example.com/update-2.1.0-beta.1.zip",
						Length:      int64(len(payload)),
						Type:        "application/octet-stream",
						EdSignature: encSig,
						SHA256:      encSHA,
						OS:          "macos",
						Arch:        "arm64",
					}},
				},
			)
		case feedFaultBetaOnly:
			items = append(items, Item{
				Title:        "Beta 2.1.0-beta.1",
				Version:      "2.1.0-beta.1",
				ShortVersion: "2.1.0-beta.1",
				Channel:      "beta",
				Enclosures: []Enclosure{{
					URL:         "https://updates.example.com/update-2.1.0-beta.1.zip",
					Length:      int64(len(payload)),
					Type:        "application/octet-stream",
					EdSignature: sig,
					SHA256:      sha,
					OS:          "macos",
					Arch:        "arm64",
				}},
			})
		case feedFaultUpToDate:
			items = append(items, Item{
				Title:        "Old 1.0.0",
				Version:      "1.0.0",
				ShortVersion: "1.0.0",
				Enclosures: []Enclosure{{
					URL:         "https://updates.example.com/update-1.0.0.zip",
					Length:      int64(len(payload)),
					Type:        "application/octet-stream",
					EdSignature: sig,
					SHA256:      sha,
					OS:          "macos",
					Arch:        "arm64",
				}},
			})
		}

		xmlData, err := MarshalAppcast(&Appcast{
			Title: "Test Feed",
			Items: items,
		})
		if err != nil {
			return nil, err
		}
		return makeHTTPResp(req, http.StatusOK, xmlData), nil
	}

	// Download path
	if gate != nil {
		select {
		case <-gate:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	switch df {
	case dlFaultHTTP503:
		return makeHTTPResp(req, http.StatusServiceUnavailable, []byte("try again")), nil
	case dlFaultTooLarge:
		big := bytes.Repeat([]byte("X"), 4096)
		return makeHTTPResp(req, http.StatusOK, big), nil
	default:
		return makeHTTPResp(req, http.StatusOK, payload), nil
	}
}

func makeHTTPResp(req *http.Request, status int, body []byte) *http.Response {
	return &http.Response{
		StatusCode:    status,
		Status:        fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:        make(http.Header),
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       req,
	}
}

type ctrlMockApplier struct {
	mu       sync.Mutex
	fault    applyFaultKind
	gate     chan struct{}
	closed   bool
	applyCnt atomic.Int32
}

func (a *ctrlMockApplier) setFault(f applyFaultKind) {
	a.mu.Lock()
	if a.gate != nil {
		close(a.gate)
		a.gate = nil
	}
	a.fault = f
	if f == applyFaultSlowBlocked && !a.closed {
		a.gate = make(chan struct{})
	}
	a.mu.Unlock()
}

func (a *ctrlMockApplier) releaseGate() {
	a.mu.Lock()
	if a.gate != nil {
		close(a.gate)
		a.gate = nil
	}
	a.mu.Unlock()
}

func (a *ctrlMockApplier) shutdown() {
	a.mu.Lock()
	a.closed = true
	if a.gate != nil {
		close(a.gate)
		a.gate = nil
	}
	a.mu.Unlock()
}

func (a *ctrlMockApplier) Apply(ctx context.Context, _ *DownloadedUpdate, opts ApplyOptions) error {
	a.applyCnt.Add(1)

	a.mu.Lock()
	f := a.fault
	gate := a.gate
	a.mu.Unlock()

	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if f == applyFaultError {
		return errors.New("mock apply failed")
	}
	if opts.QuitFunc != nil {
		opts.QuitFunc()
	}
	return nil
}

type ctrlSUT struct {
	dir        string
	tr         *inProcessTransport
	applier    *ctrlMockApplier
	updater    *Updater
	ctrl       *Controller
	stopBg     func()
	quitCalled atomic.Int32

	uiMu         sync.Mutex
	uiQueue      []func()
	deferredProc func()
	beforeMode   beforeInstallMode
	postAttached bool
}

func (s *ctrlSUT) enqueueUI(fn func()) {
	s.uiMu.Lock()
	s.uiQueue = append(s.uiQueue, fn)
	s.uiMu.Unlock()
}

func (s *ctrlSUT) drainUI() {
	for {
		s.uiMu.Lock()
		if len(s.uiQueue) == 0 {
			s.uiMu.Unlock()
			return
		}
		batch := s.uiQueue
		s.uiQueue = nil
		s.uiMu.Unlock()
		for _, fn := range batch {
			fn()
		}
	}
}

func (s *ctrlSUT) settleBubble() {
	// Let all goroutines in the synctest bubble reach durable quiescence, then drain UI posts.
	for i := 0; i < 6; i++ {
		homun.Advance(0)
		s.drainUI()
		homun.Advance(0)
		s.uiMu.Lock()
		empty := len(s.uiQueue) == 0
		s.uiMu.Unlock()
		if empty {
			return
		}
	}
}

type ctrlModel struct {
	channel            string
	autoCheck          bool
	installingInFlight bool
	steps              int
}

func runControllerStateful(t *homun.T) {
	baseTmp := t.TempDir()

	newSUT := func() *ctrlSUT {
		dir := filepath.Join(baseTmp, fmt.Sprintf("ctrl-%s", randomHex(6)))
		tr := newInProcessTransport()
		applier := &ctrlMockApplier{}

		u, err := New(Config{
			FeedURL:          "https://updates.example.com/appcast.xml",
			PublicKey:        tr.pubKey,
			CurrentVersion:   "1.0.0",
			AppID:            "com.example.homun",
			OS:               "macos",
			Arch:             "arm64",
			CheckInterval:    time.Hour,
			MaxDownloadBytes: 2048,
			StateDir:         filepath.Join(dir, "state"),
			CacheDir:         filepath.Join(dir, "cache"),
			HTTPClient:       &http.Client{Transport: tr},
			Applier:          applier,
			Now:              time.Now,
		})
		if err != nil {
			panic(err)
		}

		sut := &ctrlSUT{
			dir:          dir,
			tr:           tr,
			applier:      applier,
			updater:      u,
			postAttached: true,
		}
		ctrl := NewController(u, ControllerConfig{
			Post: sut.enqueueUI,
			Quit: func() {
				sut.quitCalled.Add(1)
			},
			BeforeInstall: func(rel *Release, proceed func()) {
				switch sut.beforeMode {
				case beforeInstallSyncProceed, beforeInstallNone:
					proceed()
				case beforeInstallDecline:
					// Intentionally decline proceed — controller MUST remain in PhaseReadyToInstall!
				case beforeInstallAsyncProceed:
					sut.deferredProc = proceed
				}
			},
		})
		sut.ctrl = ctrl
		return sut
	}

	closeSUT := func(s *ctrlSUT) {
		if s.stopBg != nil {
			s.stopBg()
			s.stopBg = nil
		}
		s.ctrl.cancelActiveOp()
		s.ctrl.cancelSilentOp()
		s.tr.shutdown()
		s.applier.shutdown()
		homun.Advance(0)
		s.drainUI()
		_ = removeAllForce(s.dir)
	}

	newModel := func() ctrlModel {
		return ctrlModel{
			channel:   "",
			autoCheck: true,
		}
	}

	type checkArgs struct {
		Silent    bool
		FeedFault feedFaultKind
		DLFault   dlFaultKind
		Settle    bool
	}
	checkRule := stateful.StaticRule("Check", 5,
		homun.Custom(func(s *homun.Source) checkArgs {
			return checkArgs{
				Silent:    s.Draw(gen.Bool()),
				FeedFault: s.Draw(gen.OneOf(feedFaultNone, feedFaultNone, feedFaultUpToDate, feedFaultHTTP500, feedFaultBadXML, feedFaultBetaOnly)),
				DLFault:   s.Draw(gen.OneOf(dlFaultNone, dlFaultNone, dlFaultHTTP503, dlFaultBadSig, dlFaultBadSHA, dlFaultTooLarge, dlFaultSlowBlocked)),
				Settle:    s.Draw(gen.Bool()),
			}
		}),
		func(sut *ctrlSUT, a checkArgs) Phase {
			sut.tr.setFaults(a.FeedFault, a.DLFault)
			if a.Silent {
				sut.ctrl.CheckSilent()
			} else {
				sut.ctrl.CheckNow()
			}
			if a.Settle {
				sut.settleBubble()
			}
			return reactive.Peek(sut.ctrl.Phase)
		},
		func(m *ctrlModel, a checkArgs, got Phase) error {
			m.steps++
			if !a.Silent && m.installingInFlight && got != PhaseInstalling && got != PhaseError {
				return fmt.Errorf("CheckNow disrupted active PhaseInstalling -> transitioned to %v", got)
			}
			if got == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	type dlArgs struct {
		AutoInstall bool
		BeforeMode  beforeInstallMode
		DLFault     dlFaultKind
		ApplyFault  applyFaultKind
		Settle      bool
	}
	downloadRule := stateful.StaticRule("Download", 5,
		homun.Custom(func(s *homun.Source) dlArgs {
			return dlArgs{
				AutoInstall: s.Draw(gen.Bool()),
				BeforeMode:  s.Draw(gen.OneOf(beforeInstallSyncProceed, beforeInstallDecline, beforeInstallAsyncProceed)),
				DLFault:     s.Draw(gen.OneOf(dlFaultNone, dlFaultNone, dlFaultHTTP503, dlFaultTooLarge, dlFaultSlowBlocked)),
				ApplyFault:  s.Draw(gen.OneOf(applyFaultNone, applyFaultError, applyFaultSlowBlocked)),
				Settle:      s.Draw(gen.Bool()),
			}
		}),
		func(sut *ctrlSUT, a dlArgs) Phase {
			sut.beforeMode = a.BeforeMode
			sut.deferredProc = nil
			sut.tr.setFaults(feedFaultNone, a.DLFault)
			sut.applier.setFault(a.ApplyFault)
			if a.AutoInstall {
				sut.ctrl.DownloadAndInstall()
			} else {
				sut.ctrl.Download()
			}
			if a.Settle {
				if a.DLFault != dlFaultSlowBlocked {
					sut.settleBubble()
				}
			}
			return reactive.Peek(sut.ctrl.Phase)
		},
		func(m *ctrlModel, a dlArgs, got Phase) error {
			m.steps++
			if m.installingInFlight && got != PhaseInstalling && got != PhaseError {
				return fmt.Errorf("Download disrupted active PhaseInstalling -> transitioned to %v", got)
			}
			if got == PhaseInstalling {
				m.installingInFlight = true
			} else if got == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	cancelRule := stateful.StaticRule("CancelDownload", 3, gen.Const(struct{}{}),
		func(sut *ctrlSUT, _ struct{}) Phase {
			sut.ctrl.CancelDownload()
			sut.tr.releaseGates()
			sut.settleBubble()
			return reactive.Peek(sut.ctrl.Phase)
		},
		func(m *ctrlModel, _ struct{}, got Phase) error {
			m.steps++
			if got == PhaseDownloading {
				return errors.New("still in PhaseDownloading after CancelDownload + settle")
			}
			if got == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	type installArgs struct {
		BeforeMode beforeInstallMode
		ApplyFault applyFaultKind
		Settle     bool
	}
	installRule := stateful.StaticRule("Install", 4,
		homun.Custom(func(s *homun.Source) installArgs {
			return installArgs{
				BeforeMode: s.Draw(gen.OneOf(beforeInstallSyncProceed, beforeInstallDecline, beforeInstallAsyncProceed)),
				ApplyFault: s.Draw(gen.OneOf(applyFaultNone, applyFaultError, applyFaultSlowBlocked)),
				Settle:     s.Draw(gen.Bool()),
			}
		}),
		func(sut *ctrlSUT, a installArgs) Phase {
			sut.beforeMode = a.BeforeMode
			sut.applier.setFault(a.ApplyFault)
			sut.ctrl.Install()
			if a.Settle && a.ApplyFault != applyFaultSlowBlocked {
				sut.settleBubble()
			}
			return reactive.Peek(sut.ctrl.Phase)
		},
		func(m *ctrlModel, a installArgs, got Phase) error {
			m.steps++
			if got == PhaseInstalling {
				m.installingInFlight = true
			} else if got == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	type proceedRes struct {
		beforePhase Phase
		afterPhase  Phase
		invoked     bool
	}
	proceedDeferredRule := stateful.StaticRule("ProceedDeferredInstall", 3, gen.Const(struct{}{}),
		func(sut *ctrlSUT, _ struct{}) proceedRes {
			before := reactive.Peek(sut.ctrl.Phase)
			invoked := false
			if sut.deferredProc != nil {
				invoked = true
				fn := sut.deferredProc
				sut.deferredProc = nil
				fn()
				sut.settleBubble()
			}
			return proceedRes{beforePhase: before, afterPhase: reactive.Peek(sut.ctrl.Phase), invoked: invoked}
		},
		func(m *ctrlModel, _ struct{}, r proceedRes) error {
			m.steps++
			if r.invoked && r.beforePhase != PhaseReadyToInstall && r.beforePhase != PhaseError && r.beforePhase != PhaseInstalling && r.afterPhase == PhaseInstalling {
				return fmt.Errorf("stale BeforeInstall proceed() hijacked phase %v -> PhaseInstalling", r.beforePhase)
			}
			if r.afterPhase == PhaseInstalling {
				m.installingInFlight = true
			} else if r.afterPhase == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	dismissRule := stateful.StaticRule("Dismiss", 3, gen.Bool(),
		func(sut *ctrlSUT, remind bool) Phase {
			if remind {
				sut.ctrl.RemindLater()
			} else {
				sut.ctrl.Dismiss()
			}
			sut.tr.releaseGates()
			sut.settleBubble()
			return reactive.Peek(sut.ctrl.Phase)
		},
		func(m *ctrlModel, _ bool, got Phase) error {
			m.steps++
			if m.installingInFlight && got != PhaseInstalling && got != PhaseError {
				return fmt.Errorf("Dismiss disrupted active PhaseInstalling -> %v", got)
			}
			if got == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	skipRule := stateful.StaticRule("Skip", 3, gen.Const(struct{}{}),
		func(sut *ctrlSUT, _ struct{}) Phase {
			sut.ctrl.Skip()
			sut.tr.releaseGates()
			sut.settleBubble()
			return reactive.Peek(sut.ctrl.Phase)
		},
		func(m *ctrlModel, _ struct{}, got Phase) error {
			m.steps++
			if m.installingInFlight && got != PhaseInstalling && got != PhaseError {
				return fmt.Errorf("Skip disrupted active PhaseInstalling -> %v", got)
			}
			if got == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	retryRule := stateful.StaticRule("Retry", 3, gen.Bool(),
		func(sut *ctrlSUT, settle bool) Phase {
			sut.tr.setFaults(feedFaultNone, dlFaultNone)
			sut.applier.setFault(applyFaultNone)
			sut.beforeMode = beforeInstallSyncProceed
			sut.ctrl.Retry()
			if settle {
				sut.settleBubble()
			}
			return reactive.Peek(sut.ctrl.Phase)
		},
		func(m *ctrlModel, _ bool, got Phase) error {
			m.steps++
			if got == PhaseInstalling {
				m.installingInFlight = true
			} else if got == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	type setChanRes struct {
		ch    string
		phase Phase
	}
	setChannelRule := stateful.StaticRule("SetChannel", 3, gen.OneOf("", "stable", "beta", "nightly"),
		func(sut *ctrlSUT, ch string) setChanRes {
			sut.ctrl.SetChannel(ch)
			sut.settleBubble()
			return setChanRes{ch: sut.ctrl.Channel(), phase: reactive.Peek(sut.ctrl.Phase)}
		},
		func(m *ctrlModel, ch string, got setChanRes) error {
			m.steps++
			want := normalizeChannel(ch)
			if got.ch != want {
				return fmt.Errorf("Channel() = %q; want %q", got.ch, want)
			}
			m.channel = want
			if got.phase == PhaseError {
				m.installingInFlight = false
			}
			return nil
		},
	)

	bgAndClockRule := stateful.StaticRule("BackgroundTick", 3,
		homun.Custom(func(s *homun.Source) struct {
			ToggleBG  bool
			AutoCheck bool
			AdvanceH  int
		} {
			return struct {
				ToggleBG  bool
				AutoCheck bool
				AdvanceH  int
			}{
				ToggleBG:  s.Draw(gen.Bool()),
				AutoCheck: s.Draw(gen.Bool()),
				AdvanceH:  s.Draw(gen.IntRange(0, 2)),
			}
		}),
		func(sut *ctrlSUT, a struct {
			ToggleBG  bool
			AutoCheck bool
			AdvanceH  int
		}) Phase {
			sut.ctrl.ToggleAutoCheck(a.AutoCheck)
			if a.ToggleBG {
				if sut.stopBg == nil {
					sut.stopBg = sut.ctrl.StartBackground(context.Background())
				} else {
					sut.stopBg()
					sut.stopBg = nil
				}
			}
			if a.AdvanceH > 0 {
				homun.Advance(time.Duration(a.AdvanceH) * time.Hour)
			}
			sut.tr.releaseGates()
			sut.applier.releaseGate()
			sut.settleBubble()
			return reactive.Peek(sut.ctrl.Phase)
		},
		func(m *ctrlModel, a struct {
			ToggleBG  bool
			AutoCheck bool
			AdvanceH  int
		}, got Phase) error {
			m.steps++
			m.autoCheck = a.AutoCheck
			if got != PhaseInstalling {
				m.installingInFlight = false
			}
			return nil
		},
	)

	checkInvariant := func(sut *ctrlSUT, m ctrlModel) error {
		p := reactive.Peek(sut.ctrl.Phase)
		rel := reactive.Peek(sut.ctrl.Release)
		dl := reactive.Peek(sut.ctrl.Downloaded)
		prog := reactive.Peek(sut.ctrl.Progress)
		errText := reactive.Peek(sut.ctrl.ErrText)

		if math.IsNaN(prog) || prog < 0 || prog > 1 {
			return fmt.Errorf("invalid Progress=%v in phase %v", prog, p)
		}
		if reactive.Peek(sut.ctrl.AutoCheck) != sut.updater.AutoCheckEnabled() {
			return fmt.Errorf("AutoCheck state %v != updater %v", reactive.Peek(sut.ctrl.AutoCheck), sut.updater.AutoCheckEnabled())
		}
		if sut.ctrl.Channel() != m.channel {
			return fmt.Errorf("Channel=%q != model=%q", sut.ctrl.Channel(), m.channel)
		}

		switch p {
		case PhaseAvailable:
			if rel == nil {
				return errors.New("PhaseAvailable with nil Release")
			}
			if !channelMatches(rel.Item.Channel, m.channel) {
				return fmt.Errorf("PhaseAvailable release channel %q incompatible with active channel %q", rel.Item.Channel, m.channel)
			}
		case PhaseDownloading:
			if rel == nil {
				return errors.New("PhaseDownloading with nil Release")
			}
			// CRITICAL INVARIANT: If Downloaded != nil while Phase == PhaseDownloading,
			// the download ALREADY finished (e.g. DownloadAndInstall with BeforeInstall declining/deferring)
			// and the controller is STUCK in PhaseDownloading instead of PhaseReadyToInstall!
			if dl != nil {
				return errors.New("STUCK in PhaseDownloading even though Downloaded != nil (missing PhaseReadyToInstall transition before Install)")
			}
		case PhaseReadyToInstall:
			if dl == nil {
				return errors.New("PhaseReadyToInstall with nil Downloaded")
			}
		case PhaseInstalling:
			if dl == nil {
				return errors.New("PhaseInstalling with nil Downloaded")
			}
		case PhaseError:
			if errText == "" {
				return errors.New("PhaseError with empty ErrText")
			}
		}
		return nil
	}

	stateful.Property(stateful.Config[*ctrlSUT, ctrlModel]{
		NewSUT:         newSUT,
		CloseSUT:       closeSUT,
		NewModel:       newModel,
		Actions:        []stateful.ActionSpec[*ctrlSUT, ctrlModel]{checkRule, downloadRule, cancelRule, installRule, proceedDeferredRule, dismissRule, skipRule, retryRule, setChannelRule, bgAndClockRule},
		CheckInvariant: checkInvariant,
		AfterStep: func(t *homun.T, sut *ctrlSUT, _ ctrlModel) {
			score := 0.0
			if reactive.Peek(sut.ctrl.Release) != nil {
				score += 10
			}
			if reactive.Peek(sut.ctrl.Downloaded) != nil {
				score += 20
			}
			if sut.deferredProc != nil {
				score += 40
				if reactive.Peek(sut.ctrl.Phase) == PhaseChecking {
					score += 50
				}
			}
			t.Target(score)
		},
		MaxSteps:    12,
		UseSyncTest: true,
	})(t)
}

func TestControllerStatefulHomun(t *testing.T) {
	homun.Check(t, runControllerStateful,
		homun.WithPropID("ship_updater_controller_stateful"),
		homun.WithSwarm(),
		homun.WithChecks(80),
	)
}

func FuzzControllerStatefulHomun(f *testing.F) {
	homun.Fuzz(f, runControllerStateful,
		homun.WithPropID("ship_updater_controller_stateful"),
	)
}

func TestControllerStatefulRegressions(t *testing.T) {
	tokens := []struct {
		name  string
		token string
	}{
		{"skip_during_installing", "v1:bc3f1bbb:16:69aa02db6b97b2d6:01070101070001090000000107000106"},
		{"download_and_install_before_install_stuck_downloading", "v1:bc3f1bbb:13:a18ac582fbc2a249:01070101010101000000010800"},
		{"stale_before_install_proceed_hijacks_checking", "v1:bc3f1bbb:27:7f8e0619c4ce527a:010000000001010101020000000100010000010100000000000104"},
	}
	for _, tc := range tokens {
		t.Run(tc.name, func(t *testing.T) {
			homun.Replay(t, tc.token, runControllerStateful, homun.WithPropID("ship_updater_controller_stateful"))
		})
	}
}

func TestControllerPostFIFOHomun(t *testing.T) {
	pub, _, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}

	homun.Check(t, func(t *homun.T) {
		nPre := t.Draw("n_pre", gen.IntRange(1, 5))
		nPost := t.Draw("n_post", gen.IntRange(1, 5))

		dir := t.TempDir()
		u, err := New(Config{
			FeedURL:        "https://updates.example.com/appcast.xml",
			PublicKey:      pub,
			CurrentVersion: "1.0.0",
			StateDir:       filepath.Join(dir, "state"),
			CacheDir:       filepath.Join(dir, "cache"),
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		ctrl := NewController(u) // post == nil initially

		var mu sync.Mutex
		var order []int

		// Enqueue callbacks before SetPost is called.
		for i := 0; i < nPre; i++ {
			id := i
			ctrl.postUI(func() {
				mu.Lock()
				order = append(order, id)
				mu.Unlock()
			})
		}

		// Simulate a post handler that triggers a nested/reentrant postUI while flushing,
		// PLUS concurrent goroutines calling postUI during SetPost -> flushPending.
		nestedDone := false
		var wg sync.WaitGroup
		ctrl.SetPost(func(fn func()) {
			if !nestedDone {
				nestedDone = true
				// Reentrant postUI during flushPending must run AFTER all earlier pending items.
				for j := 0; j < nPost; j++ {
					id := nPre + j
					ctrl.postUI(func() {
						mu.Lock()
						order = append(order, id)
						mu.Unlock()
					})
				}
			}
			fn()
		})
		wg.Wait()

		mu.Lock()
		got := append([]int(nil), order...)
		mu.Unlock()

		wantLen := nPre + nPost
		if len(got) != wantLen {
			t.Fatalf("executed %d callbacks, want %d (order=%v)", len(got), wantLen, got)
		}
		for i, v := range got {
			if v != i {
				t.Fatalf("FIFO violated: order=%v (want 0..%d)", got, wantLen-1)
			}
		}
	}, homun.WithPropID("ship_updater_controller_post_fifo"), homun.WithChecks(50))
}
