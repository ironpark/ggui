package updater

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sim"
	"github.com/ironpark/homun/stateful"
)

const (
	dstNodeClient sim.NodeID = "client"
	dstNodeServer sim.NodeID = "server"
	dstNodeCDN    sim.NodeID = "cdn"

	dstServerPort = 8080
	dstCDNPort    = 8081

	dstClientTimeout   = 900 * time.Millisecond
	dstMaxDLBytes      = 2048
	dstDefaultInterval = time.Hour
)

var dstBaseTime = time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC)

func dstDeterministicKeys(seedByte byte) (pubB64, privB64 string) {
	seed := bytes.Repeat([]byte{seedByte}, ed25519.SeedSize)
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	return base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(seed)
}

func dstPayloadAndHashes() (payload []byte, sigB64, shaHex string) {
	_, privB64 := dstDeterministicKeys(0x42)
	// Exceeds MaxSegmentSize (128B) so TCP framing splits across multiple segments.
	payload = bytes.Repeat([]byte("GGUI-UPDATER-DST-ARCHIVE-PAYLOAD"), 24) // 768 bytes
	var err error
	sigB64, err = SignBytes(privB64, payload)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(payload)
	return payload, sigB64, hex.EncodeToString(sum[:])
}

func isValidTerminalPhase(p Phase) bool {
	switch p {
	case PhaseIdle, PhaseAvailable, PhaseReadyToInstall, PhaseUpToDate, PhaseError:
		return true
	default:
		return false
	}
}

func hasPartFiles(cacheDir string) (bool, []string) {
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, nil
	}
	var found []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".update-") && strings.HasSuffix(e.Name(), ".part") {
			found = append(found, e.Name())
		}
	}
	return len(found) > 0, found
}

// trackingRoundTripper tracks active HTTP requests from RoundTrip entry until
// the response body is closed so CloseSUT can deterministically wait for
// every background request goroutine to exit inside the synctest bubble.
type trackingRoundTripper struct {
	base http.RoundTripper
	wg   sync.WaitGroup
}

func (rt *trackingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.wg.Add(1)
	resp, err := rt.base.RoundTrip(req)
	if err != nil {
		rt.wg.Done()
		return nil, err
	}
	if resp.Body == nil {
		rt.wg.Done()
		return resp, nil
	}
	resp.Body = &trackingBody{ReadCloser: resp.Body, onClose: rt.wg.Done}
	return resp, nil
}

type trackingBody struct {
	io.ReadCloser
	once    sync.Once
	onClose func()
}

func (b *trackingBody) Close() error {
	err := b.ReadCloser.Close()
	b.once.Do(b.onClose)
	return err
}

// ---------------------------------------------------------------------------
// Harness 1: Full TCP/HTTP Transport + Clock DST (sim.Transport + sim.Clock)
// ---------------------------------------------------------------------------

type netFeedFault int

const (
	netFeedOK netFeedFault = iota
	netFeedHTTP500
	netFeedHTTP404
	netFeedTruncated
	netFeedChunkedStall
	netFeedRedirectToCDN
	netFeedRedirectLoop
	netFeedRedirectBadScheme
	netFeedBadXML
	netFeedBadSig
	netFeedBadSHA
	netFeedUpToDate
	netFeedBetaOnly
)

type netDLFault int

const (
	netDLOK netDLFault = iota
	netDLHTTP503
	netDLHTTP404
	netDLTruncated
	netDLChunkedStall
	netDLAbortMidStream
	netDLCorruptBody
	netDLTooLarge
	netDLEmptyBody
	netDLRedirectToServer
)

type dstNetApplier struct {
	fail atomic.Bool
}

func (a *dstNetApplier) Apply(_ context.Context, _ *DownloadedUpdate, opts ApplyOptions) error {
	if a.fail.Load() {
		return errors.New("dst apply failure")
	}
	if opts.QuitFunc != nil {
		opts.QuitFunc()
	}
	return nil
}

type updaterTransportSUT struct {
	dir        string
	stateDir   string
	cacheDir   string
	pubKey     string
	payload    []byte
	validSig   string
	validSHA   string
	serverAddr string
	cdnAddr    string

	clk        *sim.Clock
	tr         *sim.Transport
	rt         *trackingRoundTripper
	httpClient *http.Client
	applier    *dstNetApplier
	updater    *Updater
	ctrl       *Controller
	stopBg     func()

	fixMu     sync.Mutex
	fixServer *sim.HTTPServerFixture
	fixCDN    *sim.HTTPServerFixture

	faultMu        sync.Mutex
	feedFault      netFeedFault
	dlFault        netDLFault
	rolloutSec     int64
	pubDateOffsetH int
	critical       bool
	stallGate      chan struct{}
	closed         bool

	uiMu    sync.Mutex
	uiQueue []func()

	// Observability flags for Cover/stats
	sawFeedFault    bool
	sawDLFault      bool
	sawNetFault     bool
	sawReset        bool
	sawClockJump    bool
	sawCrashRestart bool
	sawRecoveredDL  bool
	sawRecoveredChk bool
	sawCacheKept    bool
	sawFinalSettled bool
	healedAtFinal   bool
	lastDLPhase     Phase
	dlHadFault      bool
	chkHadFault     bool
	verifiedPath    string
	verifiedBytes   []byte
}

type updaterTransportModel struct {
	steps           int
	feedFaultActive bool
	dlFaultActive   bool
	badRelSigOrSHA  bool
}

func newUpdaterTransportSUT(baseTmp string) *updaterTransportSUT {
	dir, err := os.MkdirTemp(baseTmp, "dst-net-*")
	if err != nil {
		panic(err)
	}
	pubKey, _ := dstDeterministicKeys(0x42)
	payload, validSig, validSHA := dstPayloadAndHashes()
	nodes := []sim.NodeID{dstNodeClient, dstNodeServer, dstNodeCDN}

	clk := sim.NewClock(sim.ClockConfig{
		Nodes:    nodes,
		BaseTime: dstBaseTime,
	})

	s := &updaterTransportSUT{
		dir:       dir,
		stateDir:  filepath.Join(dir, "state"),
		cacheDir:  filepath.Join(dir, "cache"),
		pubKey:    pubKey,
		payload:   payload,
		validSig:  validSig,
		validSHA:  validSHA,
		clk:       clk,
		applier:   &dstNetApplier{},
		stallGate: make(chan struct{}),
	}

	s.tr = sim.NewTransport(sim.TransportConfig{
		Nodes:              nodes,
		MaxSegmentSize:     128,
		RetransmitInterval: 0, // Let dropped segments surface as HTTP timeouts/errors.
		MaxPending:         4096,
		MaxTraceEvents:     512,
		OnCrash: func(id sim.NodeID) {
			s.releaseStall()
			s.fixMu.Lock()
			var fix *sim.HTTPServerFixture
			switch id {
			case dstNodeServer:
				fix = s.fixServer
				s.fixServer = nil
			case dstNodeCDN:
				fix = s.fixCDN
				s.fixCDN = nil
			}
			s.fixMu.Unlock()
			if fix != nil {
				_ = fix.Close()
			}
		},
		OnRestart: func(id sim.NodeID) {
			s.startNodeServer(id)
		},
	})

	s.startNodeServer(dstNodeServer)
	s.startNodeServer(dstNodeCDN)

	baseClient := s.tr.HTTPClient(dstNodeClient, dstClientTimeout)
	s.rt = &trackingRoundTripper{base: baseClient.Transport}
	s.httpClient = &http.Client{
		Transport: s.rt,
		Timeout:   baseClient.Timeout,
	}

	u, err := New(Config{
		FeedURL:           fmt.Sprintf("http://%s/appcast.xml", s.serverAddr),
		PublicKey:         pubKey,
		CurrentVersion:    "1.0.0",
		AppID:             "com.example.dst",
		OS:                "macos",
		Arch:              "arm64",
		CheckInterval:     dstDefaultInterval,
		MaxDownloadBytes:  dstMaxDLBytes,
		StateDir:          s.stateDir,
		CacheDir:          s.cacheDir,
		HTTPClient:        s.httpClient,
		Applier:           s.applier,
		AllowInsecureHTTP: true,
		Now:               func() time.Time { return s.clk.Now(dstNodeClient) },
	})
	if err != nil {
		panic(err)
	}
	s.updater = u
	s.ctrl = NewController(u, ControllerConfig{
		Post: s.enqueueUI,
		Quit: func() {},
	})
	s.tr.Network().Settle()
	return s
}

func (s *updaterTransportSUT) addrs() (serverAddr, cdnAddr string) {
	s.fixMu.Lock()
	serverAddr, cdnAddr = s.serverAddr, s.cdnAddr
	s.fixMu.Unlock()
	return serverAddr, cdnAddr
}

func (s *updaterTransportSUT) startNodeServer(id sim.NodeID) {
	s.fixMu.Lock()
	defer s.fixMu.Unlock()
	switch id {
	case dstNodeServer:
		if s.fixServer != nil {
			return
		}
		fix, err := s.tr.ServeHTTP(dstNodeServer, dstServerPort, http.HandlerFunc(s.serveFeed))
		if err != nil {
			panic(err)
		}
		s.fixServer = fix
		s.serverAddr = fix.Addr
	case dstNodeCDN:
		if s.fixCDN != nil {
			return
		}
		fix, err := s.tr.ServeHTTP(dstNodeCDN, dstCDNPort, http.HandlerFunc(s.serveCDN))
		if err != nil {
			panic(err)
		}
		s.fixCDN = fix
		s.cdnAddr = fix.Addr
	}
}

func (s *updaterTransportSUT) setFaults(ff netFeedFault, df netDLFault) {
	s.faultMu.Lock()
	oldGate := s.stallGate
	s.feedFault = ff
	s.dlFault = df
	if ff != netFeedChunkedStall && df != netDLChunkedStall {
		if oldGate != nil {
			close(oldGate)
			s.stallGate = make(chan struct{})
		}
	}
	if ff != netFeedOK {
		s.sawFeedFault = true
	}
	if df != netDLOK {
		s.sawDLFault = true
	}
	s.faultMu.Unlock()
}

func (s *updaterTransportSUT) releaseStall() {
	s.faultMu.Lock()
	if s.stallGate != nil {
		close(s.stallGate)
		if !s.closed {
			s.stallGate = make(chan struct{})
		} else {
			s.stallGate = nil
		}
	}
	s.faultMu.Unlock()
}

func (s *updaterTransportSUT) currentFaults() (netFeedFault, netDLFault, int64, int, bool, chan struct{}) {
	s.faultMu.Lock()
	defer s.faultMu.Unlock()
	return s.feedFault, s.dlFault, s.rolloutSec, s.pubDateOffsetH, s.critical, s.stallGate
}

func (s *updaterTransportSUT) serveFeed(w http.ResponseWriter, r *http.Request) {
	ff, _, rolloutSec, pubOffsetH, critical, gate := s.currentFaults()

	switch r.URL.Path {
	case "/redirect-loop":
		http.Redirect(w, r, "/redirect-loop", http.StatusFound)
		return
	case "/redirect-appcast":
		s.writeValidAppcast(w, false, false, rolloutSec, pubOffsetH, critical)
		return
	case "/update-2.0.0.zip":
		s.writeValidArchive(w)
		return
	case "/appcast.xml":
	default:
		http.NotFound(w, r)
		return
	}

	switch ff {
	case netFeedHTTP500:
		http.Error(w, "internal error", http.StatusInternalServerError)
	case netFeedHTTP404:
		http.NotFound(w, r)
	case netFeedBadXML:
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte("<rss><channel><item><title>unclosed"))
	case netFeedTruncated:
		w.Header().Set("Content-Type", "application/xml")
		w.Header().Set("Content-Length", "1024")
		_, _ = w.Write([]byte("<rss><channel><item><title>partial"))
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		// Returning early with fewer bytes than Content-Length truncates mid-stream.
	case netFeedChunkedStall:
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<rss><channel>"))
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		if gate != nil {
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
		}
		_, _ = w.Write([]byte("</channel></rss>"))
	case netFeedRedirectToCDN:
		_, cdnAddr := s.addrs()
		http.Redirect(w, r, fmt.Sprintf("http://%s/appcast.xml", cdnAddr), http.StatusFound)
	case netFeedRedirectLoop:
		http.Redirect(w, r, "/redirect-loop", http.StatusFound)
	case netFeedRedirectBadScheme:
		http.Redirect(w, r, "ftp://evil.example/appcast.xml", http.StatusFound)
	case netFeedBadSig:
		s.writeValidAppcast(w, true, false, rolloutSec, pubOffsetH, critical)
	case netFeedBadSHA:
		s.writeValidAppcast(w, false, true, rolloutSec, pubOffsetH, critical)
	case netFeedBetaOnly:
		_, cdnAddr := s.addrs()
		data, err := MarshalAppcast(&Appcast{
			Title: "DST Feed",
			Items: []Item{{
				Title:        "Beta 2.1.0-beta.1",
				Version:      "2.1.0-beta.1",
				ShortVersion: "2.1.0-beta.1",
				Channel:      "beta",
				Enclosures: []Enclosure{{
					URL:         fmt.Sprintf("http://%s/update-2.0.0.zip", cdnAddr),
					Length:      int64(len(s.payload)),
					Type:        "application/octet-stream",
					EdSignature: s.validSig,
					SHA256:      s.validSHA,
					OS:          "macos",
					Arch:        "arm64",
				}},
			}},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write(data)
	case netFeedUpToDate:
		_, cdnAddr := s.addrs()
		data, err := MarshalAppcast(&Appcast{
			Title: "DST Feed",
			Items: []Item{{
				Title:        "Current 1.0.0",
				Version:      "1.0.0",
				ShortVersion: "1.0.0",
				Enclosures: []Enclosure{{
					URL:         fmt.Sprintf("http://%s/update-1.0.0.zip", cdnAddr),
					Length:      int64(len(s.payload)),
					Type:        "application/octet-stream",
					EdSignature: s.validSig,
					SHA256:      s.validSHA,
					OS:          "macos",
					Arch:        "arm64",
				}},
			}},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write(data)
	default:
		s.writeValidAppcast(w, false, false, rolloutSec, pubOffsetH, critical)
	}
}

func (s *updaterTransportSUT) writeValidAppcast(w http.ResponseWriter, badSig, badSHA bool, rolloutSec int64, pubOffsetH int, critical bool) {
	sig := s.validSig
	sha := s.validSHA
	if badSig {
		sig = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xAA}, ed25519.SignatureSize))
	}
	if badSHA {
		sha = strings.Repeat("0", 64)
	}
	_, cdnAddr := s.addrs()
	item := Item{
		Title:                 "Release 2.0.0",
		Version:               "2.0.0",
		ShortVersion:          "2.0.0",
		PubDate:               dstBaseTime.Add(time.Duration(pubOffsetH) * time.Hour),
		PhasedRolloutInterval: time.Duration(rolloutSec) * time.Second,
		CriticalUpdate:        critical,
		Enclosures: []Enclosure{{
			URL:         fmt.Sprintf("http://%s/update-2.0.0.zip", cdnAddr),
			Length:      int64(len(s.payload)),
			Type:        "application/octet-stream",
			EdSignature: sig,
			SHA256:      sha,
			OS:          "macos",
			Arch:        "arm64",
		}},
	}
	data, err := MarshalAppcast(&Appcast{
		Title: "DST Feed",
		Items: []Item{item},
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml")
	_, _ = w.Write(data)
}

func (s *updaterTransportSUT) serveCDN(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/appcast.xml" {
		_, _, rolloutSec, pubOffsetH, critical, _ := s.currentFaults()
		s.writeValidAppcast(w, false, false, rolloutSec, pubOffsetH, critical)
		return
	}
	if r.URL.Path != "/update-2.0.0.zip" {
		http.NotFound(w, r)
		return
	}

	_, dlFault, _, _, _, gate := s.currentFaults()
	switch dlFault {
	case netDLHTTP503:
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	case netDLHTTP404:
		http.NotFound(w, r)
	case netDLTruncated:
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(s.payload)))
		_, _ = w.Write(s.payload[:len(s.payload)/2])
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
	case netDLChunkedStall:
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(s.payload[:160])
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		if gate != nil {
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
		}
		_, _ = w.Write(s.payload[160:])
	case netDLAbortMidStream:
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(s.payload[:160])
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		panic(http.ErrAbortHandler)
	case netDLCorruptBody:
		corrupt := append([]byte(nil), s.payload...)
		corrupt[len(corrupt)/2] ^= 0xFF
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(corrupt)))
		_, _ = w.Write(corrupt)
	case netDLTooLarge:
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		chunk := bytes.Repeat([]byte("Z"), 512)
		for i := 0; i < 6; i++ { // 3072 > dstMaxDLBytes (2048)
			if _, err := w.Write(chunk); err != nil {
				return
			}
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
		}
	case netDLEmptyBody:
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", "0")
		w.WriteHeader(http.StatusOK)
	case netDLRedirectToServer:
		serverAddr, _ := s.addrs()
		http.Redirect(w, r, fmt.Sprintf("http://%s/update-2.0.0.zip", serverAddr), http.StatusFound)
	default:
		s.writeValidArchive(w)
	}
}

func (s *updaterTransportSUT) writeValidArchive(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(s.payload)))
	fl, _ := w.(http.Flusher)
	for off := 0; off < len(s.payload); off += 192 {
		end := off + 192
		if end > len(s.payload) {
			end = len(s.payload)
		}
		if _, err := w.Write(s.payload[off:end]); err != nil {
			return
		}
		if fl != nil {
			fl.Flush()
		}
	}
}

func (s *updaterTransportSUT) enqueueUI(fn func()) {
	s.uiMu.Lock()
	s.uiQueue = append(s.uiQueue, fn)
	s.uiMu.Unlock()
}

func (s *updaterTransportSUT) drainUI() {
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

// pumpAndDrain drives simulated TCP segments and UI callbacks until either
// maxSteps ticks elapse or the network + UI queue reach quiescence.
func (s *updaterTransportSUT) pumpAndDrain(maxSteps int, idleStep time.Duration) {
	net := s.tr.Network()
	for i := 0; i < 6; i++ {
		net.Pump(maxSteps, idleStep, nil)
		s.drainUI()
		homun.Advance(0)
		s.drainUI()
		net.Settle()
		s.uiMu.Lock()
		uiEmpty := len(s.uiQueue) == 0
		s.uiMu.Unlock()
		if uiEmpty && len(net.Pending()) == 0 {
			return
		}
	}
}

// healAndSettle heals all network/server faults, advances past any stalled
// client timeout, and drains TCP + UI callbacks until quiescent.
func (s *updaterTransportSUT) healAndSettle() {
	s.setFaults(netFeedOK, netDLOK)
	s.releaseStall()
	net := s.tr.Network()
	net.HealAll()
	net.ClearDelays()
	if net.IsCrashed(dstNodeServer) {
		net.Restart(dstNodeServer)
	}
	if net.IsCrashed(dstNodeCDN) {
		net.Restart(dstNodeCDN)
	}
	s.startNodeServer(dstNodeServer)
	s.startNodeServer(dstNodeCDN)
	// Pump thoroughly so in-flight HTTP requests complete or expire via client timeout.
	s.pumpAndDrain(120, 25*time.Millisecond)
	if p := reactive.Peek(s.ctrl.Phase); p == PhaseChecking || p == PhaseDownloading {
		// Advance past client timeout in case a dropped packet left a connection stalled.
		for i := 0; i < 12; i++ {
			homun.Advance(100 * time.Millisecond)
			s.pumpAndDrain(40, 25*time.Millisecond)
			p = reactive.Peek(s.ctrl.Phase)
			if p != PhaseChecking && p != PhaseDownloading {
				break
			}
		}
	}
	s.sawFinalSettled = isValidTerminalPhase(reactive.Peek(s.ctrl.Phase))
}

func (s *updaterTransportSUT) close() {
	if s.stopBg != nil {
		s.stopBg()
		s.stopBg = nil
	}
	s.ctrl.cancelActiveOp()
	s.ctrl.cancelSilentOp()
	s.faultMu.Lock()
	s.closed = true
	if s.stallGate != nil {
		close(s.stallGate)
		s.stallGate = nil
	}
	s.faultMu.Unlock()
	s.tr.Network().HealAll()
	s.tr.Network().ClearDelays()

	s.fixMu.Lock()
	fs := s.fixServer
	s.fixServer = nil
	fc := s.fixCDN
	s.fixCDN = nil
	s.fixMu.Unlock()
	if fs != nil {
		_ = fs.Close()
	}
	if fc != nil {
		_ = fc.Close()
	}
	s.httpClient.CloseIdleConnections()
	_ = s.tr.Close()
	s.rt.wg.Wait()
	homun.Settle()
	s.drainUI()
	s.clk.Close()
	_ = removeAllForce(s.dir)
}

func runUpdaterTransportDST(t *homun.T) {
	baseTmp := t.TempDir()
	nodes := []sim.NodeID{dstNodeClient, dstNodeServer, dstNodeCDN}

	faultCfg := sim.FaultConfig{
		Nodes:             nodes,
		DeliverDueWeight:  3,
		DeliverBatch:      16,
		AdvanceWeight:     1,
		TickStep:          50 * time.Millisecond,
		MaxTicks:          6,
		DeliverLinkWeight: 1,
		DropLinkWeight:    2,
		CutLinkWeight:     1,
		HealLinkWeight:    1,
		HealAllWeight:     1,
		SetDelayWeight:    1,
		DelayStep:         25 * time.Millisecond,
		MaxDelayTicks:     4,
		CrashNodeWeight:   0, // Server/CDN crashes handled by dedicated rule so client stays alive.
		RestartNodeWeight: 0,
	}

	netActions := sim.Actions[*updaterTransportSUT, updaterTransportModel, sim.Segment](
		func(s *updaterTransportSUT) *sim.Network[sim.Segment] { return s.tr.Network() },
		faultCfg,
	)

	resetConnRule := stateful.StaticRule("ResetConn", 2, gen.IntRange(0, 3),
		func(s *updaterTransportSUT, idx int) int {
			conns := s.tr.ActiveConns()
			if len(conns) > 0 {
				target := conns[idx%len(conns)]
				if s.tr.ResetConn(target.ID) {
					s.sawReset = true
					s.pumpAndDrain(40, 10*time.Millisecond)
					return 1
				}
			}
			node := []sim.NodeID{dstNodeClient, dstNodeServer, dstNodeCDN}[idx%3]
			n := s.tr.ResetNodeConns(node)
			if n > 0 {
				s.sawReset = true
			}
			s.pumpAndDrain(40, 10*time.Millisecond)
			return n
		},
		func(m *updaterTransportModel, _ int, _ int) error {
			m.steps++
			return nil
		},
	)

	type checkArgs struct {
		FeedFault  netFeedFault
		DLFault    netDLFault
		Silent     bool
		RolloutSec int64
		PubOffsetH int
		Critical   bool
		Pump       bool
	}
	checkRule := stateful.StaticRule("CheckWithFaults", 8,
		homun.Custom(func(src *homun.Source) checkArgs {
			return checkArgs{
				FeedFault: src.Draw(gen.OneOf(
					netFeedOK, netFeedOK, netFeedOK, netFeedOK,
					netFeedBetaOnly, netFeedBetaOnly,
					netFeedHTTP500, netFeedHTTP404,
					netFeedTruncated, netFeedChunkedStall,
					netFeedRedirectToCDN, netFeedRedirectLoop, netFeedRedirectBadScheme,
					netFeedBadXML, netFeedBadSig, netFeedBadSHA, netFeedUpToDate,
				)),
				DLFault: src.Draw(gen.OneOf(
					netDLOK, netDLOK,
					netDLHTTP503, netDLHTTP404,
					netDLTruncated, netDLChunkedStall, netDLAbortMidStream,
					netDLCorruptBody, netDLTooLarge, netDLEmptyBody, netDLRedirectToServer,
				)),
				Silent:     src.Draw(gen.BoolP(0.2)),
				RolloutSec: src.Draw(gen.OneOf(int64(0), int64(0), int64(3600), int64(86400))),
				PubOffsetH: src.Draw(gen.OneOf(-24, -1, 0, 2, 24)),
				Critical:   src.Draw(gen.BoolP(0.2)),
				Pump:       src.Draw(gen.BoolP(0.85)),
			}
		}),
		func(s *updaterTransportSUT, a checkArgs) Phase {
			s.faultMu.Lock()
			s.rolloutSec = a.RolloutSec
			s.pubDateOffsetH = a.PubOffsetH
			s.critical = a.Critical
			s.faultMu.Unlock()
			s.setFaults(a.FeedFault, a.DLFault)
			s.chkHadFault = a.FeedFault != netFeedOK || s.tr.Network().Stats().Cuts > 0
			if a.Silent {
				s.ctrl.CheckSilent()
			} else {
				s.ctrl.CheckNow()
			}
			if a.Pump {
				s.pumpAndDrain(80, 25*time.Millisecond)
			}
			return reactive.Peek(s.ctrl.Phase)
		},
		func(m *updaterTransportModel, a checkArgs, got Phase) error {
			m.steps++
			m.feedFaultActive = a.FeedFault != netFeedOK
			m.dlFaultActive = a.DLFault != netDLOK
			if got == PhaseAvailable && (a.FeedFault == netFeedBadSig || a.FeedFault == netFeedBadSHA) {
				m.badRelSigOrSHA = true
			} else if got == PhaseAvailable && a.FeedFault == netFeedOK {
				m.badRelSigOrSHA = false
			}
			return nil
		},
	)

	type dlArgs struct {
		DLFault netDLFault
		Pump    bool
	}
	downloadRule := stateful.StaticRule("DownloadWithFaults", 8,
		homun.Custom(func(src *homun.Source) dlArgs {
			return dlArgs{
				DLFault: src.Draw(gen.OneOf(
					netDLOK, netDLOK, netDLOK,
					netDLHTTP503, netDLHTTP404,
					netDLTruncated, netDLChunkedStall, netDLAbortMidStream,
					netDLCorruptBody, netDLTooLarge, netDLEmptyBody, netDLRedirectToServer,
				)),
				Pump: src.Draw(gen.BoolP(0.85)),
			}
		}),
		func(s *updaterTransportSUT, a dlArgs) Phase {
			s.setFaults(netFeedOK, a.DLFault)
			s.dlHadFault = a.DLFault != netDLOK || s.tr.Network().Stats().Cuts > 0
			s.ctrl.Download()
			if a.Pump {
				s.pumpAndDrain(100, 25*time.Millisecond)
			}
			p := reactive.Peek(s.ctrl.Phase)
			if p == PhaseReadyToInstall {
				if dl := reactive.Peek(s.ctrl.Downloaded); dl != nil {
					if data, err := os.ReadFile(dl.FilePath); err == nil {
						s.verifiedPath = dl.FilePath
						s.verifiedBytes = data
					}
				}
			}
			s.lastDLPhase = p
			return p
		},
		func(m *updaterTransportModel, a dlArgs, _ Phase) error {
			m.steps++
			m.dlFaultActive = a.DLFault != netDLOK
			return nil
		},
	)

	cancelRule := stateful.NoArgRule("CancelDownload", 2,
		func(s *updaterTransportSUT) Phase {
			s.ctrl.CancelDownload()
			s.releaseStall()
			s.pumpAndDrain(60, 10*time.Millisecond)
			return reactive.Peek(s.ctrl.Phase)
		},
		func(m *updaterTransportModel, got Phase) error {
			m.steps++
			if got == PhaseDownloading {
				return homun.WithFailureID("updater_dst:cancel_stuck_downloading",
					errors.New("still in PhaseDownloading after CancelDownload + pump"))
			}
			return nil
		},
	)

	type retryRes struct {
		op         failedOp
		before     Phase
		after      Phase
		badRel     bool
		wrongChan  bool
		relChannel string
		activeChan string
	}
	retryAfterHealRule := stateful.NoArgRule("HealAndRetry", 8,
		func(s *updaterTransportSUT) retryRes {
			s.healAndSettle()
			before := reactive.Peek(s.ctrl.Phase)
			if before != PhaseError {
				return retryRes{before: before, after: before}
			}
			op, _ := s.ctrl.getFailedOp()
			badRel := false
			relChan := ""
			if rel := reactive.Peek(s.ctrl.Release); rel != nil {
				badRel = rel.Enclosure.EdSignature != s.validSig || rel.Enclosure.SHA256 != s.validSHA
				relChan = rel.Item.Channel
			}
			activeChan := s.ctrl.Channel()
			s.ctrl.Retry()
			s.pumpAndDrain(240, 25*time.Millisecond)
			if p := reactive.Peek(s.ctrl.Phase); p == PhaseChecking || p == PhaseDownloading {
				for i := 0; i < 16; i++ {
					homun.Advance(100 * time.Millisecond)
					s.pumpAndDrain(80, 10*time.Millisecond)
					if reactive.Peek(s.ctrl.Phase) != PhaseChecking && reactive.Peek(s.ctrl.Phase) != PhaseDownloading {
						break
					}
				}
			}
			got := reactive.Peek(s.ctrl.Phase)
			if op == failedCheck && (got == PhaseAvailable || got == PhaseUpToDate) {
				s.sawRecoveredChk = true
			}
			if op == failedDownload && got == PhaseReadyToInstall {
				s.sawRecoveredDL = true
				if dl := reactive.Peek(s.ctrl.Downloaded); dl != nil {
					if data, err := os.ReadFile(dl.FilePath); err == nil {
						s.verifiedPath = dl.FilePath
						s.verifiedBytes = data
					}
				}
			}
			wrongChan := op == failedDownload && got == PhaseReadyToInstall && relChan != "" && !channelMatches(relChan, activeChan)
			return retryRes{
				op:         op,
				before:     before,
				after:      got,
				badRel:     badRel,
				wrongChan:  wrongChan,
				relChannel: relChan,
				activeChan: activeChan,
			}
		},
		func(m *updaterTransportModel, r retryRes) error {
			m.steps++
			m.feedFaultActive = false
			m.dlFaultActive = false
			if r.after == PhaseChecking || r.after == PhaseDownloading {
				return homun.WithFailureID("updater_dst:retry_wedged",
					fmt.Errorf("Retry after heal remained wedged in %v", r.after))
			}
			if r.wrongChan {
				return homun.WithFailureID("updater_dst:retry_wrong_channel",
					fmt.Errorf("Retry(failedDownload) downloaded channel %q release while subscribed to channel %q", r.relChannel, r.activeChan))
			}
			if r.before == PhaseError && r.op == failedCheck && r.after != PhaseAvailable && r.after != PhaseUpToDate {
				return homun.WithFailureID("updater_dst:retry_check_failed_after_heal",
					fmt.Errorf("Retry(failedCheck) after heal yielded %v; want Available or UpToDate", r.after))
			}
			if r.before == PhaseError && r.op == failedDownload && !r.badRel && r.after != PhaseReadyToInstall {
				return homun.WithFailureID("updater_dst:retry_dl_failed_after_heal",
					fmt.Errorf("Retry(failedDownload) after heal yielded %v; want ReadyToInstall", r.after))
			}
			return nil
		},
	)

	clockRule := stateful.StaticRule("JumpWall", 3,
		gen.OneOf(-2*time.Hour, -30*time.Minute, 0, 30*time.Minute, 2*time.Hour, 48*time.Hour),
		func(s *updaterTransportSUT, delta time.Duration) time.Duration {
			if delta != 0 {
				s.clk.JumpWall(dstNodeClient, delta)
				s.sawClockJump = true
			}
			return delta
		},
		func(m *updaterTransportModel, _ time.Duration, _ time.Duration) error {
			m.steps++
			return nil
		},
	)

	skipRule := stateful.StaticRule("SkipOrClear", 2, gen.Bool(),
		func(s *updaterTransportSUT, doSkip bool) Phase {
			if doSkip {
				s.ctrl.Skip()
			} else {
				_ = s.updater.ClearSkippedVersion()
			}
			s.pumpAndDrain(40, 10*time.Millisecond)
			return reactive.Peek(s.ctrl.Phase)
		},
		func(m *updaterTransportModel, _ bool, _ Phase) error {
			m.steps++
			return nil
		},
	)

	healAndSettleRule := stateful.NoArgRule("HealAndSettle", 3,
		func(s *updaterTransportSUT) Phase {
			s.healAndSettle()
			return reactive.Peek(s.ctrl.Phase)
		},
		func(m *updaterTransportModel, got Phase) error {
			m.steps++
			m.feedFaultActive = false
			m.dlFaultActive = false
			if !isValidTerminalPhase(got) {
				return homun.WithFailureID("updater_dst:heal_not_terminal",
					fmt.Errorf("after healAndSettle phase=%v is not terminal", got))
			}
			return nil
		},
	)

	crashRestartRule := stateful.StaticRule("CrashRestartServer", 2,
		homun.Custom(func(src *homun.Source) struct {
			Node    sim.NodeID
			Restart bool
		} {
			return struct {
				Node    sim.NodeID
				Restart bool
			}{
				Node:    src.Draw(gen.OneOf(dstNodeServer, dstNodeCDN)),
				Restart: src.Draw(gen.BoolP(0.7)),
			}
		}),
		func(s *updaterTransportSUT, a struct {
			Node    sim.NodeID
			Restart bool
		}) bool {
			net := s.tr.Network()
			if !net.IsCrashed(a.Node) {
				net.Crash(a.Node)
				s.sawCrashRestart = true
			}
			if a.Restart && net.IsCrashed(a.Node) {
				net.Restart(a.Node)
			}
			s.pumpAndDrain(40, 10*time.Millisecond)
			return net.IsCrashed(a.Node)
		},
		func(m *updaterTransportModel, _ struct {
			Node    sim.NodeID
			Restart bool
		}, _ bool) error {
			m.steps++
			return nil
		},
	)

	setChannelRule := stateful.StaticRule("SetChannel", 5, gen.OneOf("", "beta"),
		func(s *updaterTransportSUT, ch string) Phase {
			s.ctrl.SetChannel(ch)
			s.pumpAndDrain(40, 10*time.Millisecond)
			return reactive.Peek(s.ctrl.Phase)
		},
		func(m *updaterTransportModel, _ string, _ Phase) error {
			m.steps++
			return nil
		},
	)

	actions := make([]stateful.ActionSpec[*updaterTransportSUT, updaterTransportModel], 0, len(netActions)+10)
	actions = append(actions, netActions...)
	actions = append(actions, resetConnRule, crashRestartRule, checkRule, downloadRule, cancelRule, retryAfterHealRule, clockRule, skipRule, setChannelRule, healAndSettleRule)

	cfg := stateful.Config[*updaterTransportSUT, updaterTransportModel]{
		MaxSteps: 20,
		NewSUT:   func() *updaterTransportSUT { return newUpdaterTransportSUT(baseTmp) },
		CloseSUT: func(s *updaterTransportSUT) { s.close() },
		NewModel: func() updaterTransportModel { return updaterTransportModel{} },
		Actions:  actions,
		CheckInvariant: func(s *updaterTransportSUT, _ updaterTransportModel) error {
			p := reactive.Peek(s.ctrl.Phase)
			rel := reactive.Peek(s.ctrl.Release)
			dl := reactive.Peek(s.ctrl.Downloaded)
			prog := reactive.Peek(s.ctrl.Progress)
			errText := reactive.Peek(s.ctrl.ErrText)

			if s.verifiedPath != "" {
				got, err := os.ReadFile(s.verifiedPath)
				if err != nil {
					return homun.WithFailureID("updater_dst:verified_cache_deleted",
						fmt.Errorf("previously verified cache file %s vanished: %w", s.verifiedPath, err))
				}
				if !bytes.Equal(got, s.verifiedBytes) {
					return homun.WithFailureID("updater_dst:verified_cache_corrupted",
						fmt.Errorf("previously verified cache file %s modified (len %d != %d)", s.verifiedPath, len(got), len(s.verifiedBytes)))
				}
				s.sawCacheKept = true
			}

			if math.IsNaN(prog) || prog < 0 || prog > 1 {
				return homun.WithFailureID("updater_dst:invalid_progress",
					fmt.Errorf("invalid progress %v in phase %v\n%s", prog, p, s.tr.Network().FormatTrace()))
			}
			switch p {
			case PhaseAvailable:
				if rel == nil {
					return homun.WithFailureID("updater_dst:available_nil_release", errors.New("PhaseAvailable with nil Release"))
				}
			case PhaseDownloading:
				if rel == nil {
					return homun.WithFailureID("updater_dst:downloading_nil_release", errors.New("PhaseDownloading with nil Release"))
				}
				if dl != nil {
					return homun.WithFailureID("updater_dst:downloading_with_downloaded", errors.New("PhaseDownloading with non-nil Downloaded"))
				}
			case PhaseReadyToInstall:
				if dl == nil || !dl.Verified {
					return homun.WithFailureID("updater_dst:ready_unverified", errors.New("PhaseReadyToInstall with nil or unverified Downloaded"))
				}
			case PhaseError:
				if errText == "" {
					return homun.WithFailureID("updater_dst:error_empty_text", errors.New("PhaseError with empty ErrText"))
				}
			}
			return nil
		},
		Final: func(t *homun.T, s *updaterTransportSUT, _ updaterTransportModel) {
			s.healAndSettle()
			s.healedAtFinal = true
			t.Cover("dst:final_terminal", 99, s.sawFinalSettled)
			// Ensure no partial download temp files leak once all downloads finish/fail.
			if hasPart, files := hasPartFiles(s.cacheDir); hasPart {
				t.FailureID("updater_dst:leaked_part_file")
				t.Fatalf("leaked partial download file(s) after settle: %v", files)
			}
		},
		Liveness: []stateful.LivenessSpec[*updaterTransportSUT, updaterTransportModel]{
			{
				Name:        "converge_terminal_phase",
				WithinSteps: 0, // Evaluated strictly after Config.Final.
				When:        func(s *updaterTransportSUT, _ updaterTransportModel) bool { return s.healedAtFinal },
				Hold: func(s *updaterTransportSUT, _ updaterTransportModel) bool {
					return isValidTerminalPhase(reactive.Peek(s.ctrl.Phase))
				},
			},
		},
		AfterStep: func(t *homun.T, s *updaterTransportSUT, _ updaterTransportModel) {
			s.tr.Network().AttachTrace(t, "Updater Transport DST")
			st := s.tr.Network().Stats()
			if st.Cuts+st.Dropped+st.Crashes > 0 {
				s.sawNetFault = true
			}
			t.Cover("dst:feed_fault", 15, s.sawFeedFault)
			t.Cover("dst:dl_fault", 15, s.sawDLFault)
			t.Cover("dst:net_fault", 10, s.sawNetFault)
			t.Cover("dst:conn_reset", 5, s.sawReset)
			t.Cover("dst:crash_restart", 5, s.sawCrashRestart)
			t.Cover("dst:clock_jump", 10, s.sawClockJump)
			t.Cover("dst:recovered_check", 2, s.sawRecoveredChk)
			t.Cover("dst:recovered_dl", 1, s.sawRecoveredDL)
			t.Cover("dst:cache_preserved", 2, s.sawCacheKept)
			score := float64(len(s.tr.Network().Pending()))
			if reactive.Peek(s.ctrl.Release) != nil {
				score += 5
			}
			if reactive.Peek(s.ctrl.Phase) == PhaseError {
				score += 10
			}
			if s.verifiedPath != "" {
				score += 20
			}
			if rel := reactive.Peek(s.ctrl.Release); rel != nil && rel.Item.Channel == "beta" {
				score += 15
				if reactive.Peek(s.ctrl.Phase) == PhaseError {
					score += 25
				}
			}
			t.TargetNamed("pending_segments", score)
		},
	}

	homun.SyncTest(t, stateful.Property(cfg))
}

func TestUpdaterTransportDSTHomun(t *testing.T) {
	homun.Check(t, runUpdaterTransportDST,
		homun.WithPropID("ship_updater_transport_dst"),
		homun.WithSwarm(),
		homun.WithChecks(40),
	)
}

func FuzzUpdaterTransportDSTHomun(f *testing.F) {
	homun.Fuzz(f, runUpdaterTransportDST,
		homun.WithPropID("ship_updater_transport_dst"),
	)
}

// ---------------------------------------------------------------------------
// Harness 2: Clock DST (sim.Clock + JumpWall + SetRate + rollout + LastCheck)
// ---------------------------------------------------------------------------

type updaterClockSUT struct {
	dir     string
	pubKey  string
	clk     *sim.Clock
	pipe    *sim.PipeHTTP
	updater *Updater
	rollout time.Duration
	pubDate time.Time
	bucket  float64
	crit    bool
	mu      sync.Mutex

	sawBackJump   bool
	sawFwdJump    bool
	sawRateChange bool
	sawReload     bool
	sawRollout    bool
	sawSkip       bool
}

type updaterClockModel struct {
	skipped      string
	autoCheck    bool
	lastCheckSet bool
	lastCheck    time.Time
	steps        int
}

func newUpdaterClockSUT(baseTmp string) *updaterClockSUT {
	dir, err := os.MkdirTemp(baseTmp, "dst-clk-*")
	if err != nil {
		panic(err)
	}
	pubKey, _ := dstDeterministicKeys(0x77)
	payload, validSig, validSHA := dstPayloadAndHashes()
	clk := sim.NewClock(sim.ClockConfig{
		Nodes:    []sim.NodeID{dstNodeClient},
		BaseTime: dstBaseTime,
	})

	s := &updaterClockSUT{
		dir:     dir,
		pubKey:  pubKey,
		clk:     clk,
		rollout: 24 * time.Hour,
		pubDate: dstBaseTime,
		bucket:  0.5,
	}
	s.pipe = sim.NewPipeHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		rollout := s.rollout
		pubDate := s.pubDate
		crit := s.crit
		s.mu.Unlock()
		data, err := MarshalAppcast(&Appcast{
			Title: "Clock Feed",
			Items: []Item{{
				Title:                 "Release 2.0.0",
				Version:               "2.0.0",
				ShortVersion:          "2.0.0",
				PubDate:               pubDate,
				PhasedRolloutInterval: rollout,
				CriticalUpdate:        crit,
				Enclosures: []Enclosure{{
					URL:         "https://updates.example.com/update-2.0.0.zip",
					Length:      int64(len(payload)),
					Type:        "application/octet-stream",
					EdSignature: validSig,
					SHA256:      validSHA,
					OS:          "macos",
					Arch:        "arm64",
				}},
			}},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write(data)
	}))

	s.reopenUpdater()
	if err := s.updater.state.setRolloutSeed(s.bucket); err != nil {
		panic(err)
	}
	return s
}

func (s *updaterClockSUT) reopenUpdater() {
	u, err := New(Config{
		FeedURL:        "https://updates.example.com/appcast.xml",
		PublicKey:      s.pubKey,
		CurrentVersion: "1.0.0",
		AppID:          "com.example.clockdst",
		OS:             "macos",
		Arch:           "arm64",
		CheckInterval:  dstDefaultInterval,
		StateDir:       filepath.Join(s.dir, "state"),
		CacheDir:       filepath.Join(s.dir, "cache"),
		HTTPClient:     s.pipe.Client(),
		Now:            func() time.Time { return s.clk.Now(dstNodeClient) },
	})
	if err != nil {
		panic(err)
	}
	s.updater = u
}

func (s *updaterClockSUT) close() {
	s.pipe.Close()
	s.clk.Close()
	_ = removeAllForce(s.dir)
}

func runUpdaterClockDST(t *homun.T) {
	baseTmp := t.TempDir()

	jumpRule := stateful.StaticRule("JumpWall", 5,
		gen.OneOf(-48*time.Hour, -2*time.Hour, -15*time.Minute, 0, 15*time.Minute, 2*time.Hour, 48*time.Hour),
		func(s *updaterClockSUT, delta time.Duration) time.Time {
			if delta != 0 {
				s.clk.JumpWall(dstNodeClient, delta)
				if delta < 0 {
					s.sawBackJump = true
				} else {
					s.sawFwdJump = true
				}
			}
			return s.clk.Now(dstNodeClient)
		},
		func(m *updaterClockModel, _ time.Duration, _ time.Time) error {
			m.steps++
			return nil
		},
	)

	rateRule := stateful.StaticRule("SetRate", 3, gen.OneOf(0.5, 1.0, 2.0, 10.0),
		func(s *updaterClockSUT, rate float64) float64 {
			s.clk.SetRate(dstNodeClient, rate)
			if rate != 1.0 {
				s.sawRateChange = true
			}
			return rate
		},
		func(m *updaterClockModel, _ float64, _ float64) error {
			m.steps++
			return nil
		},
	)

	advanceRule := stateful.StaticRule("AdvanceBubble", 3, gen.OneOf(0*time.Second, 30*time.Minute, time.Hour, 2*time.Hour),
		func(s *updaterClockSUT, d time.Duration) time.Time {
			if d > 0 {
				homun.Advance(d)
			}
			return s.clk.Now(dstNodeClient)
		},
		func(m *updaterClockModel, _ time.Duration, _ time.Time) error {
			m.steps++
			return nil
		},
	)

	type checkClockArgs struct {
		Manual     bool
		RolloutH   int
		Critical   bool
		BucketSeed float64
	}
	checkRule := stateful.StaticRule("CheckAndRollout", 6,
		homun.Custom(func(src *homun.Source) checkClockArgs {
			return checkClockArgs{
				Manual:     src.Draw(gen.BoolP(0.3)),
				RolloutH:   src.Draw(gen.OneOf(0, 12, 24, 72)),
				Critical:   src.Draw(gen.BoolP(0.2)),
				BucketSeed: src.Draw(gen.OneOf(0.0, 0.25, 0.5, 0.99)),
			}
		}),
		func(s *updaterClockSUT, a checkClockArgs) struct {
			ok    bool
			err   error
			now   time.Time
			delay time.Duration
		} {
			s.mu.Lock()
			s.rollout = time.Duration(a.RolloutH) * time.Hour
			s.crit = a.Critical
			s.bucket = a.BucketSeed
			s.mu.Unlock()
			_ = s.updater.state.setRolloutSeed(a.BucketSeed)
			if a.RolloutH > 0 {
				s.sawRollout = true
			}
			now := s.clk.Now(dstNodeClient)
			_, ok, err := s.updater.CheckWithOptions(context.Background(), CheckOptions{Manual: a.Manual})
			delay := s.updater.initialBackgroundDelay()
			return struct {
				ok    bool
				err   error
				now   time.Time
				delay time.Duration
			}{ok: ok, err: err, now: now, delay: delay}
		},
		func(m *updaterClockModel, a checkClockArgs, res struct {
			ok    bool
			err   error
			now   time.Time
			delay time.Duration
		}) error {
			m.steps++
			if res.err != nil {
				return homun.WithFailureID("updater_clock:check_err", res.err)
			}
			if res.delay < 0 || res.delay > dstDefaultInterval {
				return homun.WithFailureID("updater_clock:delay_out_of_bounds",
					fmt.Errorf("initialBackgroundDelay=%v outside [0, %v]", res.delay, dstDefaultInterval))
			}
			m.lastCheckSet = true
			m.lastCheck = res.now
			return nil
		},
	)

	skipRule := stateful.StaticRule("SetSkip", 3, gen.OneOf("", "1.5.0", "2.0.0", "3.0.0"),
		func(s *updaterClockSUT, ver string) error {
			s.sawSkip = true
			if ver == "" {
				return s.updater.ClearSkippedVersion()
			}
			return s.updater.SkipVersion(ver)
		},
		func(m *updaterClockModel, ver string, err error) error {
			m.steps++
			if err != nil {
				return homun.WithFailureID("updater_clock:skip_err", err)
			}
			m.skipped = ver
			return nil
		},
	)

	toggleAutoRule := stateful.StaticRule("ToggleAutoCheck", 2, gen.Bool(),
		func(s *updaterClockSUT, enabled bool) error {
			return s.updater.SetAutoCheckEnabled(enabled)
		},
		func(m *updaterClockModel, enabled bool, err error) error {
			m.steps++
			if err != nil {
				return homun.WithFailureID("updater_clock:autocheck_err", err)
			}
			m.autoCheck = enabled
			return nil
		},
	)

	reloadRule := stateful.NoArgRule("ReloadUpdater", 3,
		func(s *updaterClockSUT) struct {
			skipped   string
			autoCheck bool
			bucket    float64
			last      time.Time
		} {
			s.sawReload = true
			s.reopenUpdater()
			return struct {
				skipped   string
				autoCheck bool
				bucket    float64
				last      time.Time
			}{
				skipped:   s.updater.SkippedVersion(),
				autoCheck: s.updater.AutoCheckEnabled(),
				bucket:    s.updater.state.rolloutSeed(),
				last:      s.updater.LastCheckTime(),
			}
		},
		func(m *updaterClockModel, got struct {
			skipped   string
			autoCheck bool
			bucket    float64
			last      time.Time
		}) error {
			m.steps++
			if got.skipped != m.skipped {
				return homun.WithFailureID("updater_clock:skip_lost_on_reload",
					fmt.Errorf("after reload skipped=%q want %q", got.skipped, m.skipped))
			}
			if got.autoCheck != m.autoCheck {
				return homun.WithFailureID("updater_clock:autocheck_lost_on_reload",
					fmt.Errorf("after reload autoCheck=%v want %v", got.autoCheck, m.autoCheck))
			}
			if m.lastCheckSet && !got.last.Equal(m.lastCheck) {
				return homun.WithFailureID("updater_clock:lastcheck_lost_on_reload",
					fmt.Errorf("after reload lastCheck=%v want %v", got.last, m.lastCheck))
			}
			return nil
		},
	)

	extremeFutureRule := stateful.NoArgRule("ExtremeFutureLastCheck", 1,
		func(s *updaterClockSUT) struct {
			future time.Time
			delay  time.Duration
		} {
			now := s.clk.Now(dstNodeClient)
			// Simulate a corrupt RTC ~300 years in the future (> time.Duration max ~292y).
			future := now.AddDate(300, 0, 0)
			_ = s.updater.state.setLastCheck(future)
			delay := s.updater.initialBackgroundDelay()
			return struct {
				future time.Time
				delay  time.Duration
			}{future: future, delay: delay}
		},
		func(m *updaterClockModel, res struct {
			future time.Time
			delay  time.Duration
		}) error {
			m.steps++
			m.lastCheckSet = true
			m.lastCheck = res.future
			if res.delay != dstDefaultInterval {
				return homun.WithFailureID("updater_clock:initial_delay_overflow",
					fmt.Errorf("initialBackgroundDelay(future+300y) = %v; want clamped %v", res.delay, dstDefaultInterval))
			}
			return nil
		},
	)

	cfg := stateful.Config[*updaterClockSUT, updaterClockModel]{
		MaxSteps: 14,
		NewSUT:   func() *updaterClockSUT { return newUpdaterClockSUT(baseTmp) },
		CloseSUT: func(s *updaterClockSUT) { s.close() },
		NewModel: func() updaterClockModel { return updaterClockModel{autoCheck: true} },
		CheckInvariant: func(s *updaterClockSUT, m updaterClockModel) error {
			delay := s.updater.initialBackgroundDelay()
			if delay < 0 || delay > dstDefaultInterval {
				return homun.WithFailureID("updater_clock:delay_unbounded",
					fmt.Errorf("initialBackgroundDelay=%v outside [0, %v]", delay, dstDefaultInterval))
			}
			// Backward wall-clock jump check: if auto-check is enabled and LastCheck is
			// in the future relative to current wall time, wait one full CheckInterval
			// of elapsed clock time and verify ShouldAutoCheck does not stay wedged.
			if m.autoCheck && m.lastCheckSet {
				now := s.clk.Now(dstNodeClient)
				if now.Before(m.lastCheck) && !s.updater.ShouldAutoCheck() {
					return homun.WithFailureID("updater_clock:should_autocheck_wedged_after_backjump",
						fmt.Errorf("LastCheck=%v is in the future vs now=%v; ShouldAutoCheck()=%v (wedged until wall clock catches up %v)",
							m.lastCheck, now, s.updater.ShouldAutoCheck(), m.lastCheck.Sub(now)+dstDefaultInterval))
				}
			}
			return nil
		},
		AfterStep: func(t *homun.T, s *updaterClockSUT, _ updaterClockModel) {
			t.Cover("clock:back_jump", 5, s.sawBackJump)
			t.Cover("clock:fwd_jump", 5, s.sawFwdJump)
			t.Cover("clock:rate_change", 10, s.sawRateChange)
			t.Cover("clock:reload", 10, s.sawReload)
			t.Cover("clock:rollout", 10, s.sawRollout)
			t.Cover("clock:skip", 10, s.sawSkip)
		},
		Actions: []stateful.ActionSpec[*updaterClockSUT, updaterClockModel]{
			jumpRule, rateRule, advanceRule, checkRule, skipRule, toggleAutoRule, reloadRule, extremeFutureRule,
		},
	}

	homun.SyncTest(t, stateful.Property(cfg))
}

func TestUpdaterClockDSTHomun(t *testing.T) {
	homun.Check(t, runUpdaterClockDST,
		homun.WithPropID("ship_updater_clock_dst"),
		homun.WithSwarm(),
		homun.WithChecks(40),
	)
}

func FuzzUpdaterClockDSTHomun(f *testing.F) {
	homun.Fuzz(f, runUpdaterClockDST,
		homun.WithPropID("ship_updater_clock_dst"),
	)
}

func runUpdaterClockOverflowDST(t *homun.T) {
	pubKey, _ := dstDeterministicKeys(0x42)
	baseDir := t.TempDir()
	yearsAhead := t.Draw("years_ahead", gen.IntRange(293, 500))
	t.Cover("clock_overflow:gt_292y", 50, yearsAhead > 292)

	homun.SyncTest(t, func(t *homun.T) {
		clk := sim.NewClock(sim.ClockConfig{
			Nodes:    []sim.NodeID{dstNodeClient},
			BaseTime: dstBaseTime,
		})
		defer clk.Close()

		u, err := New(Config{
			FeedURL:        "https://updates.example.com/appcast.xml",
			PublicKey:      pubKey,
			CurrentVersion: "1.0.0",
			CheckInterval:  dstDefaultInterval,
			StateDir:       filepath.Join(baseDir, "state"),
			CacheDir:       filepath.Join(baseDir, "cache"),
			Now:            func() time.Time { return clk.Now(dstNodeClient) },
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if err := u.state.setLastCheck(dstBaseTime.AddDate(yearsAhead, 0, 0)); err != nil {
			t.Fatalf("setLastCheck: %v", err)
		}
		got := u.initialBackgroundDelay()
		if got != dstDefaultInterval {
			t.FailureID("updater_clock:initial_delay_overflow")
			t.Fatalf("initialBackgroundDelay(lastCheck +%dy) = %v; want clamped %v", yearsAhead, got, dstDefaultInterval)
		}
	})
}

func TestUpdaterClockOverflowDSTHomun(t *testing.T) {
	homun.Check(t, runUpdaterClockOverflowDST,
		homun.WithPropID("ship_updater_clock_overflow_dst"),
		homun.WithChecks(20),
	)
}

// ---------------------------------------------------------------------------
// Harness 3: PipeHTTP streaming stall + truncation + recovery DST
// ---------------------------------------------------------------------------

func TestUpdaterPipeHTTPStreamingDSTHomun(t *testing.T) {
	pubKey, _ := dstDeterministicKeys(0x42)
	payload, validSig, validSHA := dstPayloadAndHashes()

	homun.Check(t, func(t *homun.T) {
		fault := t.Draw("fault", gen.OneOf("stall", "truncate", "corrupt", "http503"))
		t.CoverOneOf("pipe_fault", 10, fault, "stall", "truncate", "corrupt", "http503")
		baseDir := t.TempDir()

		homun.SyncTest(t, func(t *homun.T) {
			var mode atomic.Int32 // 0=fault, 1=healthy
			var stalled atomic.Bool
			started := make(chan struct{}, 1)
			pipe := sim.NewPipeHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if mode.Load() == 1 {
					w.Header().Set("Content-Type", "application/octet-stream")
					w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
					_, _ = w.Write(payload)
					return
				}
				switch fault {
				case "stall":
					w.Header().Set("Content-Type", "application/octet-stream")
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write(payload[:64])
					if fl, ok := w.(http.Flusher); ok {
						fl.Flush()
					}
					stalled.Store(true)
					select {
					case started <- struct{}{}:
					default:
					}
					<-r.Context().Done()
				case "truncate":
					w.Header().Set("Content-Type", "application/octet-stream")
					w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
					_, _ = w.Write(payload[:64])
					if fl, ok := w.(http.Flusher); ok {
						fl.Flush()
					}
				case "corrupt":
					bad := append([]byte(nil), payload...)
					bad[0] ^= 0xFF
					w.Header().Set("Content-Type", "application/octet-stream")
					w.Header().Set("Content-Length", fmt.Sprintf("%d", len(bad)))
					_, _ = w.Write(bad)
				case "http503":
					http.Error(w, "busy", http.StatusServiceUnavailable)
				}
			}))
			defer pipe.Close()

			cacheDir := filepath.Join(baseDir, "cache")
			u, err := New(Config{
				FeedURL:          "https://updates.example.com/appcast.xml",
				PublicKey:        pubKey,
				CurrentVersion:   "1.0.0",
				MaxDownloadBytes: dstMaxDLBytes,
				StateDir:         filepath.Join(baseDir, "state"),
				CacheDir:         cacheDir,
				HTTPClient:       pipe.Client(),
			})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			rel := &Release{
				Item: Item{Version: "2.0.0", ShortVersion: "2.0.0"},
				Enclosure: Enclosure{
					URL:         "https://updates.example.com/update-2.0.0.zip",
					Length:      int64(len(payload)),
					EdSignature: validSig,
					SHA256:      validSHA,
				},
			}

			// First download fails (or cancels after streaming starts).
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if fault == "stall" {
				errCh := make(chan error, 1)
				go func() {
					_, dlErr := u.Download(ctx, rel, nil)
					errCh <- dlErr
				}()
				<-started
				cancel()
				dlErr := <-errCh
				if dlErr == nil {
					t.Fatal("expected stalled download to fail after cancel")
				}
				if !stalled.Load() {
					t.Fatal("expected handler to enter stall state")
				}
			} else {
				_, dlErr := u.Download(ctx, rel, nil)
				if dlErr == nil {
					t.Fatalf("expected fault %q to fail download", fault)
				}
			}

			if hasPart, files := hasPartFiles(cacheDir); hasPart {
				t.Fatalf("leaked temp part file(s) after %s: %v", fault, files)
			}

			// Heal and retry: must cleanly succeed and verify signature & SHA-256.
			mode.Store(1)
			upd, err := u.Download(context.Background(), rel, nil)
			if err != nil {
				t.Fatalf("retry after %s failed: %v", fault, err)
			}
			if !upd.Verified || upd.SHA256 != validSHA || upd.Size != int64(len(payload)) {
				t.Fatalf("unexpected retry result: %+v", upd)
			}
			if hasPart, files := hasPartFiles(cacheDir); hasPart {
				t.Fatalf("leaked temp part file(s) after recovery: %v", files)
			}
			pipe.Wait()
		})
	}, homun.WithPropID("ship_updater_pipe_streaming_dst"), homun.WithChecks(20))
}

func runUpdaterChannelRetryDST(t *homun.T) {
	pubKey, _ := dstDeterministicKeys(0x42)
	payload, validSig, validSHA := dstPayloadAndHashes()
	baseDir := t.TempDir()

	startCh := t.Draw("start_ch", gen.OneOf("beta", "nightly"))
	nextCh := t.Draw("next_ch", gen.OneOf("", "stable"))
	dlFault := t.Draw("dl_fault", gen.OneOf("http503", "corrupt", "truncate"))
	t.CoverOneOf("ch_retry_fault", 10, dlFault, "http503", "corrupt", "truncate")

	homun.SyncTest(t, func(t *homun.T) {
		var mode atomic.Int32 // 0=fault download, 1=healthy download
		pipe := sim.NewPipeHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/appcast.xml") {
				data, err := MarshalAppcast(&Appcast{
					Title: "Channel Feed",
					Items: []Item{{
						Title:        "Prerelease 2.1.0",
						Version:      "2.1.0-pre.1",
						ShortVersion: "2.1.0-pre.1",
						Channel:      startCh,
						Enclosures: []Enclosure{{
							URL:         "https://updates.example.com/update-2.1.0.zip",
							Length:      int64(len(payload)),
							Type:        "application/octet-stream",
							EdSignature: validSig,
							SHA256:      validSHA,
							OS:          "macos",
							Arch:        "arm64",
						}},
					}},
				})
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write(data)
				return
			}
			if mode.Load() == 1 {
				w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
				_, _ = w.Write(payload)
				return
			}
			switch dlFault {
			case "http503":
				http.Error(w, "unavailable", http.StatusServiceUnavailable)
			case "corrupt":
				bad := append([]byte(nil), payload...)
				bad[0] ^= 0xFF
				w.Header().Set("Content-Length", fmt.Sprintf("%d", len(bad)))
				_, _ = w.Write(bad)
			case "truncate":
				w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
				_, _ = w.Write(payload[:32])
				if fl, ok := w.(http.Flusher); ok {
					fl.Flush()
				}
			}
		}))
		defer pipe.Close()

		var uiMu sync.Mutex
		var uiQ []func()
		drainUI := func() {
			for {
				homun.Settle()
				uiMu.Lock()
				if len(uiQ) == 0 {
					uiMu.Unlock()
					return
				}
				batch := uiQ
				uiQ = nil
				uiMu.Unlock()
				for _, fn := range batch {
					fn()
				}
			}
		}

		u, err := New(Config{
			FeedURL:          "https://updates.example.com/appcast.xml",
			PublicKey:        pubKey,
			CurrentVersion:   "1.0.0",
			Channel:          startCh,
			OS:               "macos",
			Arch:             "arm64",
			MaxDownloadBytes: dstMaxDLBytes,
			StateDir:         filepath.Join(baseDir, "state"),
			CacheDir:         filepath.Join(baseDir, "cache"),
			HTTPClient:       pipe.Client(),
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		ctrl := NewController(u, ControllerConfig{
			Post: func(fn func()) {
				uiMu.Lock()
				uiQ = append(uiQ, fn)
				uiMu.Unlock()
			},
		})
		defer func() {
			ctrl.cancelActiveOp()
			ctrl.cancelSilentOp()
			pipe.Close()
			pipe.Wait()
			drainUI()
		}()

		ctrl.CheckNow()
		drainUI()
		if reactive.Peek(ctrl.Phase) != PhaseAvailable {
			t.Fatalf("expected PhaseAvailable, got %v", reactive.Peek(ctrl.Phase))
		}
		ctrl.Download()
		drainUI()
		if reactive.Peek(ctrl.Phase) != PhaseError {
			t.Fatalf("expected PhaseError after %s, got %v", dlFault, reactive.Peek(ctrl.Phase))
		}

		// Switch back to stable/default channel and heal the CDN.
		ctrl.SetChannel(nextCh)
		mode.Store(1)
		ctrl.Retry()
		drainUI()

		if reactive.Peek(ctrl.Phase) == PhaseReadyToInstall {
			if rel := reactive.Peek(ctrl.Release); rel != nil && !channelMatches(rel.Item.Channel, ctrl.Channel()) {
				t.FailureID("updater_dst:retry_wrong_channel_after_setchannel")
				t.Fatalf("Retry() after SetChannel(%q) downloaded incompatible %q release (%s)",
					nextCh, rel.Item.Channel, rel.Item.Version)
			}
		}
	})
}

func TestUpdaterChannelRetryDSTHomun(t *testing.T) {
	homun.Check(t, runUpdaterChannelRetryDST,
		homun.WithPropID("ship_updater_channel_retry_dst"),
		homun.WithChecks(20),
	)
}

func TestUpdaterDSTRegressions(t *testing.T) {
	t.Run("should_autocheck_wedged_after_backjump", func(t *testing.T) {
		homun.Replay(t, "v1:cf3d7018:9:0fa23024c2fd71fb:010300000000010000",
			runUpdaterClockDST,
			homun.WithPropID("ship_updater_clock_dst"),
		)
	})
	t.Run("initial_delay_overflow", func(t *testing.T) {
		homun.Replay(t, "v1:48065cf3:1:71af5c14557747c4:00",
			runUpdaterClockOverflowDST,
			homun.WithPropID("ship_updater_clock_overflow_dst"),
		)
	})
	t.Run("retry_wrong_channel_after_setchannel", func(t *testing.T) {
		homun.Replay(t, "v1:97e6b2a0:3:5212bd0480074a9b:000000",
			runUpdaterChannelRetryDST,
			homun.WithPropID("ship_updater_channel_retry_dst"),
		)
	})
	t.Run("retry_wrong_channel_after_setchannel_while_downloading", func(t *testing.T) {
		homun.Replay(t, "v1:3c85d713:25:9a67abab7126fbbb:011001010a04000000000001010b0000011000010b0301010d",
			runUpdaterTransportDST,
			homun.WithPropID("ship_updater_transport_dst"),
			homun.WithSwarm(),
		)
	})
	t.Run("start_background_self_heals_after_backjump", func(t *testing.T) {
		homun.Exhaust(t, func(t *homun.T) {
			pubKey, _ := dstDeterministicKeys(0x42)
			payload, validSig, validSHA := dstPayloadAndHashes()
			dir := t.TempDir()

			homun.SyncTest(t, func(t *homun.T) {
				clk := sim.NewClock(sim.ClockConfig{
					Nodes:    []sim.NodeID{dstNodeClient},
					BaseTime: dstBaseTime,
				})
				defer clk.Close()

				pipe := sim.NewPipeHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					data, err := MarshalAppcast(&Appcast{
						Title: "BG Feed",
						Items: []Item{{
							Title:        "Release 2.0.0",
							Version:      "2.0.0",
							ShortVersion: "2.0.0",
							Enclosures: []Enclosure{{
								URL:         "https://updates.example.com/update-2.0.0.zip",
								Length:      int64(len(payload)),
								Type:        "application/octet-stream",
								EdSignature: validSig,
								SHA256:      validSHA,
								OS:          "macos",
								Arch:        "arm64",
							}},
						}},
					})
					if err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
					w.Header().Set("Content-Type", "application/xml")
					_, _ = w.Write(data)
				}))
				defer pipe.Close()

				u, err := New(Config{
					FeedURL:        "https://updates.example.com/appcast.xml",
					PublicKey:      pubKey,
					CurrentVersion: "1.0.0",
					OS:             "macos",
					Arch:           "arm64",
					CheckInterval:  dstDefaultInterval,
					StateDir:       filepath.Join(dir, "state"),
					CacheDir:       filepath.Join(dir, "cache"),
					HTTPClient:     pipe.Client(),
					Now:            func() time.Time { return clk.Now(dstNodeClient) },
				})
				if err != nil {
					t.Fatalf("New: %v", err)
				}
				if _, ok, err := u.Check(context.Background()); err != nil || !ok {
					t.Fatalf("initial Check = (%v, %v); want (true, nil)", ok, err)
				}

				// Simulate a 48h backward NTP jump behind persisted LastCheck.
				clk.JumpWall(dstNodeClient, -48*time.Hour)
				var hits atomic.Int32
				stop := u.StartBackground(context.Background(), func(_ *Release) {
					hits.Add(1)
				})
				defer stop()

				// Wait one clamped CheckInterval: background loop must self-heal and check once.
				homun.Advance(dstDefaultInterval)
				homun.Settle()
				if got := hits.Load(); got != 1 {
					t.Fatalf("StartBackground hits after clamped CheckInterval following backjump = %d; want 1", got)
				}
				wantLast := dstBaseTime.Add(-48*time.Hour + dstDefaultInterval)
				if got := u.LastCheckTime(); !got.Equal(wantLast) {
					t.Fatalf("LastCheckTime after self-heal = %v; want %v", got, wantLast)
				}
				if u.ShouldAutoCheck() {
					t.Fatalf("expected ShouldAutoCheck=false immediately after self-healed check")
				}
			})
		})
	})
}
