//go:build unix && !js

package webview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"net/http"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
	"golang.org/x/sys/unix"
)

type linuxTexSize struct{ w, h int }

type linuxPeerSession struct {
	id         int
	nonce      string
	peer       *ipcConn
	killed     atomic.Bool
	readySent  atomic.Bool
	closed     atomic.Bool
	readerDone chan struct{}

	mu           sync.Mutex
	received     []IPCMessage
	schemeResps  map[uint64]IPCSchemeResponse
	navResps     map[uint64]bool
	frameAcks    int
	keyAObserved bool
	violations   []string
}

func (p *linuxPeerSession) startReader() {
	go func() {
		defer close(p.readerDone)
		for {
			msg, fds, err := p.peer.Recv()
			if err != nil {
				closeFDs(fds)
				return
			}
			switch msg.Method {
			case MethodFrameAck:
				closeFDs(fds)
				p.mu.Lock()
				p.frameAcks++
				p.received = append(p.received, msg)
				p.mu.Unlock()
			case MethodInputKey:
				closeFDs(fds)
				if kp, derr := decodeIPCParams[IPCInputKey](msg); derr == nil {
					if kp.KeyCode == uint32(ggwd.KeyA) && kp.KeyVal == 'a' {
						p.mu.Lock()
						p.keyAObserved = true
						p.mu.Unlock()
					}
				}
				p.mu.Lock()
				p.received = append(p.received, msg)
				p.mu.Unlock()
			case MethodSchemeResponse:
				sp, derr := decodeIPCParams[IPCSchemeResponse](msg)
				if derr == nil && sp.BodySize > 0 {
					if len(fds) != 1 {
						p.mu.Lock()
						p.violations = append(p.violations, fmt.Sprintf("scheme response req=%d body_size=%d but fds=%d", sp.ReqID, sp.BodySize, len(fds)))
						p.mu.Unlock()
					} else {
						body, rerr := readPayload(fds[0], sp.BodySize)
						if rerr != nil {
							p.mu.Lock()
							p.violations = append(p.violations, fmt.Sprintf("scheme response req=%d readPayload err=%v", sp.ReqID, rerr))
							p.mu.Unlock()
						} else {
							sp.Body = body
						}
					}
				}
				closeFDs(fds)
				if derr == nil {
					p.mu.Lock()
					p.schemeResps[sp.ReqID] = sp
					p.received = append(p.received, msg)
					p.mu.Unlock()
				}
			case MethodNavCheckResponse:
				closeFDs(fds)
				if np, derr := decodeIPCParams[IPCNavCheckResponse](msg); derr == nil {
					p.mu.Lock()
					p.navResps[np.ReqID] = np.Allow
					p.received = append(p.received, msg)
					p.mu.Unlock()
				}
			default:
				closeFDs(fds)
				p.mu.Lock()
				p.received = append(p.received, msg)
				p.mu.Unlock()
			}
		}
	}()
}

func (p *linuxPeerSession) closePeer() {
	if p.closed.Swap(true) {
		return
	}
	_ = p.peer.Close()
	<-p.readerDone
}

type linuxHomunViewRec struct {
	v            *linuxView
	isPopup      bool
	mu           sync.Mutex
	closedEvents int
	crashEvents  int
	popupCloses  int
	frameDim     linuxTexSize
	sameDimRun   int
	seenPixSame  map[*byte]struct{}
}

type linuxPendingWaiter struct {
	kind   string // "eval" or "snapshot"
	viewID uint64
	done   chan error
	cancel context.CancelFunc
}

type linuxHomunSUT struct {
	driver *linuxDriver

	mu             sync.Mutex
	nextPeerID     int
	currentPeer    *linuxPeerSession
	allPeers       []*linuxPeerSession
	spawnCh        chan *linuxPeerSession
	views          []*linuxHomunViewRec
	nextPopupID    uint64
	nextSeq        uint64
	nextSchemeReq  uint64
	nextNavReq     uint64
	pendingWaiters []*linuxPendingWaiter

	// Texture tracking
	texMu      sync.Mutex
	texAlive   map[*ggfx.Image]bool
	texSizes   map[*ggfx.Image]linuxTexSize
	texAllocs  int
	texReuses  int
	texRelease int
	violations []string

	closedAll bool
}

func newLinuxHomunSUT() *linuxHomunSUT {
	s := &linuxHomunSUT{
		spawnCh:     make(chan *linuxPeerSession, 16),
		nextPopupID: 1000,
		texAlive:    make(map[*ggfx.Image]bool),
		texSizes:    make(map[*ggfx.Image]linuxTexSize),
	}
	d := &linuxDriver{
		probe:   func() bool { return true },
		timeout: 80 * time.Millisecond,
	}
	d.spawn = func(nonce string) (linuxIPC, func(), error) {
		parent, peer, err := newUnixIPCConnPair()
		if err != nil {
			return nil, nil, err
		}
		s.mu.Lock()
		s.nextPeerID++
		ps := &linuxPeerSession{
			id:          s.nextPeerID,
			nonce:       nonce,
			peer:        peer,
			readerDone:  make(chan struct{}),
			schemeResps: make(map[uint64]IPCSchemeResponse),
			navResps:    make(map[uint64]bool),
		}
		s.currentPeer = ps
		s.allPeers = append(s.allPeers, ps)
		s.mu.Unlock()
		ps.startReader()
		select {
		case s.spawnCh <- ps:
		default:
		}
		kill := func() {
			ps.killed.Store(true)
			_ = peer.Close()
		}
		return parent, kill, nil
	}
	d.upload = func(existing *ggfx.Image, frame *image.RGBA) *ggfx.Image {
		w, h := frame.Rect.Dx(), frame.Rect.Dy()
		sz := linuxTexSize{w, h}
		// Read pixels to catch any data race with spare recycling under -race.
		var checksum byte
		for i := 0; i < len(frame.Pix); i += 4 {
			checksum ^= frame.Pix[i]
		}
		_ = checksum

		s.texMu.Lock()
		defer s.texMu.Unlock()
		if existing != nil {
			if !s.texAlive[existing] {
				s.violations = append(s.violations, "upload passed a released/unknown existing *ggfx.Image (use-after-free)")
			}
			if s.texSizes[existing] == sz {
				s.texReuses++
				return existing
			}
		}
		img := new(ggfx.Image)
		s.texAlive[img] = true
		s.texSizes[img] = sz
		s.texAllocs++
		return img
	}
	d.release = func(img *ggfx.Image) {
		s.texMu.Lock()
		defer s.texMu.Unlock()
		if img == nil {
			s.violations = append(s.violations, "release(nil)")
			return
		}
		if !s.texAlive[img] {
			s.violations = append(s.violations, "double release of *ggfx.Image")
			return
		}
		delete(s.texAlive, img)
		s.texRelease++
	}
	s.driver = d
	return s
}

func (s *linuxHomunSUT) makeCallbacks(rec *linuxHomunViewRec) Callbacks {
	return Callbacks{
		OnClosed: func(uint64) {
			rec.mu.Lock()
			rec.closedEvents++
			rec.mu.Unlock()
		},
		OnCrashed: func(_ uint64, fatal bool, _ string) {
			if fatal {
				rec.mu.Lock()
				rec.crashEvents++
				rec.mu.Unlock()
			}
		},
		OnPopup: func(_ uint64, child View, _ string) {
			lv, ok := child.(*linuxView)
			if !ok {
				return
			}
			childRec := &linuxHomunViewRec{
				v:           lv,
				isPopup:     true,
				seenPixSame: make(map[*byte]struct{}),
			}
			lv.BindPopupClose(func() {
				childRec.mu.Lock()
				childRec.popupCloses++
				childRec.mu.Unlock()
			})
			s.mu.Lock()
			s.views = append(s.views, childRec)
			s.mu.Unlock()
		},
		OnInvalidate: func(uint64) {},
		OnURL:        func(uint64, string) {},
		OnTitle:      func(uint64, string) {},
		OnLoading:    func(uint64, bool) {},
		OnProgress:   func(uint64, float64) {},
		OnNavState:   func(uint64, bool, bool) {},
		OnError:      func(uint64, string) {},
		OnFocus:      func(uint64) {},
		OnBlur:       func(uint64) {},
	}
}

func (s *linuxHomunSUT) activePeer() *linuxPeerSession {
	s.mu.Lock()
	p := s.currentPeer
	s.mu.Unlock()
	if p != nil && !p.closed.Load() {
		return p
	}
	return nil
}

func (s *linuxHomunSUT) waitForSpawn() *linuxPeerSession {
	if p := s.activePeer(); p != nil {
		return p
	}
	select {
	case p := <-s.spawnCh:
		return p
	case <-time.After(100 * time.Millisecond):
		return s.activePeer()
	}
}

func (s *linuxHomunSUT) closeAll() {
	if s.closedAll {
		return
	}
	s.closedAll = true

	// Close all views first.
	s.mu.Lock()
	views := append([]*linuxHomunViewRec(nil), s.views...)
	peers := append([]*linuxPeerSession(nil), s.allPeers...)
	waiters := append([]*linuxPendingWaiter(nil), s.pendingWaiters...)
	s.pendingWaiters = nil
	s.mu.Unlock()

	for _, rec := range views {
		rec.v.Close()
	}
	// Disconnect current helper if still running.
	s.driver.mu.Lock()
	h := s.driver.helper
	s.driver.mu.Unlock()
	if h != nil {
		h.onDisconnect("test teardown")
	}
	for _, p := range peers {
		p.closePeer()
	}
	// Verify all waiters unblock without needing cancel (disconnect must wake them!).
	for _, w := range waiters {
		select {
		case <-w.done:
			w.cancel()
		case <-time.After(300 * time.Millisecond):
			s.texMu.Lock()
			s.violations = append(s.violations, fmt.Sprintf("hung %s waiter on view %d after close/disconnect", w.kind, w.viewID))
			s.texMu.Unlock()
			w.cancel()
			<-w.done
		}
	}
	// Flush retired textures across 3 paints.
	s.driver.DrainOnPaint()
	s.driver.DrainOnPaint()
	s.driver.DrainOnPaint()
}

func (s *linuxHomunSUT) checkInvariants(final bool) error {
	s.texMu.Lock()
	if len(s.violations) > 0 {
		msg := s.violations[0]
		s.texMu.Unlock()
		return errors.New(msg)
	}
	if final && len(s.texAlive) > 0 {
		n := len(s.texAlive)
		s.texMu.Unlock()
		return fmt.Errorf("leaked %d *ggfx.Image textures at final teardown (allocs=%d releases=%d)", n, s.texAllocs, s.texRelease)
	}
	s.texMu.Unlock()

	s.mu.Lock()
	peers := append([]*linuxPeerSession(nil), s.allPeers...)
	views := append([]*linuxHomunViewRec(nil), s.views...)
	s.mu.Unlock()

	for _, p := range peers {
		p.mu.Lock()
		if len(p.violations) > 0 {
			msg := p.violations[0]
			p.mu.Unlock()
			return errors.New(msg)
		}
		p.mu.Unlock()
	}

	for i, rec := range views {
		v := rec.v
		v.mu.Lock()
		closed := v.closed
		v.mu.Unlock()
		if closed && v.Presentable() {
			return fmt.Errorf("view#%d Presentable()=true while closed", i)
		}
		if closed && v.Texture() != nil {
			return fmt.Errorf("view#%d Texture()!=nil while closed", i)
		}
		rec.mu.Lock()
		if len(rec.seenPixSame) > 2 {
			n := len(rec.seenPixSame)
			rec.mu.Unlock()
			return fmt.Errorf("view#%d steady-state same-size RGBA buffers = %d, want <= 2 ping-pong buffers", i, n)
		}
		rec.mu.Unlock()
	}
	return nil
}

// --- Stateful Model ---

type linuxModel struct {
	Views           stateful.Bundle[int]
	HasHelper       bool
	HelperReady     bool
	ReachedReady    bool
	ReachedFrame    bool
	ReachedPopup    bool
	ReachedScheme   bool
	ReachedNavCheck bool
	ReachedDisconn  bool
}

type linuxSyncSnap struct {
	hasHelper   bool
	helperReady bool
	viewCount   int
}

func (s *linuxHomunSUT) snap() linuxSyncSnap {
	s.driver.mu.Lock()
	h := s.driver.helper
	s.driver.mu.Unlock()
	hasH := h != nil && !h.dead.Load()
	ready := hasH && h.ready.Load()
	s.mu.Lock()
	vc := len(s.views)
	s.mu.Unlock()
	return linuxSyncSnap{hasHelper: hasH, helperReady: ready, viewCount: vc}
}

func applyLinuxSnap(m *linuxModel, sn linuxSyncSnap) {
	m.HasHelper = sn.hasHelper
	m.HelperReady = sn.helperReady
	if sn.helperReady {
		m.ReachedReady = true
	}
	for m.Views.Len() < sn.viewCount {
		m.Views.Add(m.Views.Len())
	}
}

type linuxCreateArgs struct {
	ephemeral    bool
	withSchemes  bool
	panicScheme  bool
	withNavCheck bool
	allowNav     bool
	invalidCfg   bool
}

type linuxFrameArgs struct {
	kind   int // 0=same 2x2, 1=resize 3x2, 2=truncated FD, 3=oversized/bad geom, 4=unknown view
	format uint32
}

type linuxPopupArgs struct {
	useClosedParent bool
	collideID       bool
	earlyClose      bool
	reparentAfter   bool
}

type linuxSchemeArgs struct {
	largeBody   bool
	panicRoute  bool
	unknownPath bool
	closedView  bool
}

type linuxEvalArgs struct {
	outcome int // 0=reply ok, 1=reply err, 2=cancel ctx, 3=close view while pending, 4=remote EventClosed while pending, 5=disconnect while pending
}

func linuxStatefulConfig() stateful.Config[*linuxHomunSUT, linuxModel] {
	createRule := stateful.Rule("Create", 14,
		func(_ linuxModel) homun.Gen[linuxCreateArgs] {
			return homun.Custom(func(s *homun.Source) linuxCreateArgs {
				return linuxCreateArgs{
					ephemeral:    s.Draw(gen.Bool()),
					withSchemes:  s.Draw(gen.Bool()),
					panicScheme:  s.Draw(gen.Bool()),
					withNavCheck: s.Draw(gen.Bool()),
					allowNav:     s.Draw(gen.Bool()),
					invalidCfg:   s.Draw(gen.IntRange(0, 15)) == 0,
				}
			})
		},
		func(sut *linuxHomunSUT, a linuxCreateArgs) linuxSyncSnap {
			cfg := Config{
				StoreID:   "linux-store",
				Ephemeral: a.ephemeral,
			}
			if a.withSchemes {
				cfg.CustomSchemes = map[string]http.Handler{
					"app": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.URL.Path == "/panic" {
							panic("scheme handler panic")
						}
						w.Header().Set("X-Echo", "ok")
						w.WriteHeader(http.StatusOK)
						if r.URL.Path == "/large" {
							_, _ = w.Write(bytes.Repeat([]byte("A"), 70<<10))
							return
						}
						_, _ = w.Write([]byte("small-ok"))
					}),
				}
			}
			if a.withNavCheck {
				allow := a.allowNav
				cfg.CheckNavigate = func(NavigationRequest) bool { return allow }
			}
			if a.invalidCfg {
				cfg.ProxyURL = "ftp://invalid:21"
			}
			rec := &linuxHomunViewRec{seenPixSame: make(map[*byte]struct{})}
			v, err := sut.driver.Create(cfg, HostTarget{Generation: 1, Scale: 1.0}, sut.makeCallbacks(rec))
			if err == nil {
				rec.v = v.(*linuxView)
				sut.mu.Lock()
				sut.views = append(sut.views, rec)
				sut.mu.Unlock()
			}
			return sut.snap()
		},
		func(m *linuxModel, _ linuxCreateArgs, sn linuxSyncSnap) error {
			applyLinuxSnap(m, sn)
			return nil
		},
		stateful.RuleOpts[linuxModel, linuxCreateArgs]{
			Pre: func(m linuxModel, _ linuxCreateArgs) bool { return m.Views.Len() < 5 },
		},
	)

	readyRule := stateful.Rule("EventReady", 22,
		func(_ linuxModel) homun.Gen[int] { return gen.IntRange(0, 7) }, // 0..5=valid, 6=wrong nonce, 7=bad proto
		func(sut *linuxHomunSUT, mode int) linuxSyncSnap {
			ps := sut.waitForSpawn()
			if ps == nil || ps.readySent.Swap(true) {
				return sut.snap()
			}
			p := IPCReady{Proto: ipcVersion, WebKitVersion: "2.50", Nonce: ps.nonce}
			if mode == 6 {
				p.Nonce = "wrong-nonce"
			} else if mode == 7 {
				p.Proto = 99
			}
			msg, err := makeIPCMessage(EventReady, 0, p)
			if err == nil {
				_ = ps.peer.Send(msg, nil)
			}
			// Wait briefly for client to process EventReady (either ready=true or dead=true).
			sut.driver.mu.Lock()
			h := sut.driver.helper
			sut.driver.mu.Unlock()
			if h != nil {
				deadline := time.Now().Add(100 * time.Millisecond)
				for time.Now().Before(deadline) {
					if h.ready.Load() || h.dead.Load() {
						break
					}
					time.Sleep(200 * time.Microsecond)
				}
			}
			return sut.snap()
		},
		func(m *linuxModel, _ int, sn linuxSyncSnap) error { applyLinuxSnap(m, sn); return nil },
		stateful.RuleOpts[linuxModel, int]{
			Pre: func(m linuxModel, _ int) bool { return m.HasHelper && !m.HelperReady },
		},
	)

	frameSHMRule := stateful.BundleRule("EventFrameSHM", 14,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		func(_ int, _ linuxModel) homun.Gen[linuxFrameArgs] {
			return homun.Custom(func(s *homun.Source) linuxFrameArgs {
				return linuxFrameArgs{
					kind:   s.Draw(gen.Weighted(gen.Weight(5, gen.Const(0)), gen.Weight(3, gen.Const(1)), gen.Weight(1, gen.Const(2)), gen.Weight(1, gen.Const(3)), gen.Weight(1, gen.Const(4)))),
					format: s.Draw(gen.OneOf(WPEPixelFormatARGB8888, DRMFormatARGB8888, DRMFormatXRGB8888, DRMFormatABGR8888, DRMFormatXBGR8888)),
				}
			})
		},
		func(sut *linuxHomunSUT, idx int, a linuxFrameArgs) struct {
			sent bool
			sn   linuxSyncSnap
		} {
			ps := sut.activePeer()
			if ps == nil {
				return struct {
					sent bool
					sn   linuxSyncSnap
				}{false, sut.snap()}
			}
			sut.mu.Lock()
			rec := sut.views[idx]
			sut.nextSeq++
			seq := sut.nextSeq
			sut.mu.Unlock()

			viewID := rec.v.id
			if a.kind == 4 {
				viewID = 999999 // unknown view
			}
			w, h := 2, 2
			if a.kind == 1 {
				w, h = 3, 2
			}
			raw := bytes.Repeat([]byte{byte(seq), 20, 30, 255}, w*h)
			if a.kind == 2 {
				// Truncated FD: file smaller than declared SHMSize!
				raw = raw[:2]
			}
			fd, err := createSHMMemfd(raw)
			if err != nil {
				return struct {
					sent bool
					sn   linuxSyncSnap
				}{false, sut.snap()}
			}
			defer func() { _ = unix.Close(fd) }()

			shmSize := int64(w * h * 4)
			stride := w * 4
			if a.kind == 3 {
				// Oversized/invalid geometry triggers validation failure on client Recv.
				w = maxIPCFrameDim + 1
				stride = w * 4
				shmSize = int64(stride) * int64(h)
			}
			msg, merr := makeIPCMessage(EventFrameSHM, 0, IPCFrameSHM{
				ViewID:  viewID,
				Seq:     seq,
				Width:   w,
				Height:  h,
				Stride:  stride,
				Format:  a.format,
				SHMSize: shmSize,
			})
			if merr == nil {
				_ = ps.peer.Send(msg, []int{fd})
			}
			// Give readLoop a moment to process valid frames so DrainOnPaint sees them.
			if a.kind == 0 || a.kind == 1 {
				deadline := time.Now().Add(15 * time.Millisecond)
				for time.Now().Before(deadline) {
					rec.v.mu.Lock()
					gotSeq := rec.v.seq
					closed := rec.v.closed
					rec.v.mu.Unlock()
					if gotSeq >= seq || closed || ps.closed.Load() {
						break
					}
					time.Sleep(100 * time.Microsecond)
				}
				// Track ping-pong buffer count for steady-state same-size frames.
				rec.v.mu.Lock()
				fr := rec.v.frame
				rec.v.mu.Unlock()
				if fr != nil && len(fr.Pix) > 0 {
					rec.mu.Lock()
					dim := linuxTexSize{fr.Rect.Dx(), fr.Rect.Dy()}
					if rec.frameDim != dim {
						rec.frameDim = dim
						rec.sameDimRun = 1
						rec.seenPixSame = map[*byte]struct{}{&fr.Pix[0]: {}}
					} else {
						rec.sameDimRun++
						rec.seenPixSame[&fr.Pix[0]] = struct{}{}
					}
					rec.mu.Unlock()
				}
			}
			return struct {
				sent bool
				sn   linuxSyncSnap
			}{a.kind == 0 || a.kind == 1, sut.snap()}
		},
		func(m *linuxModel, _ int, _ linuxFrameArgs, res struct {
			sent bool
			sn   linuxSyncSnap
		}) error {
			if res.sent {
				m.ReachedFrame = true
			}
			applyLinuxSnap(m, res.sn)
			return nil
		},
		stateful.BundleRuleOpts[linuxModel, int, linuxFrameArgs]{
			Pre: func(m linuxModel, _ int, _ linuxFrameArgs) bool { return m.HelperReady },
		},
	)

	drainPaintRule := stateful.StaticRule("DrainOnPaint", 10, gen.IntRange(1, 2),
		func(sut *linuxHomunSUT, count int) linuxSyncSnap {
			for range count {
				sut.driver.DrainOnPaint()
			}
			return sut.snap()
		},
		func(m *linuxModel, _ int, sn linuxSyncSnap) error { applyLinuxSnap(m, sn); return nil },
	)

	inputRule := stateful.BundleRule("Input", 5,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		func(_ int, _ linuxModel) homun.Gen[int] { return gen.IntRange(0, 6) },
		func(sut *linuxHomunSUT, idx int, op int) linuxSyncSnap {
			sut.mu.Lock()
			v := sut.views[idx].v
			sut.mu.Unlock()
			switch op {
			case 0:
				v.SetBounds(image.Rect(0, 0, 320, 240), image.Rect(0, 0, 320, 240), 1.5)
			case 1:
				v.SetVisible(true)
			case 2:
				v.SetVisible(false)
			case 3:
				v.SendPointer(PointerInput{Kind: PointerEnter, X: 5, Y: 5})
				v.SendPointer(PointerInput{Kind: PointerDown, X: 5, Y: 5, Button: PointerButtonLeft, Buttons: PointerButtonLeft.Mask(), ClickCount: 1})
				v.SendPointer(PointerInput{Kind: PointerUp, X: 5, Y: 5, Button: PointerButtonLeft, ClickCount: 1})
			case 4:
				v.SendWheel(WheelInput{X: 5, Y: 5, DeltaX: 1, DeltaY: -2, Precise: true})
			case 5:
				// KeyA == 0 + printable suppression + non-ASCII text.
				_ = v.SendKey(KeyInput{Key: ggwd.KeyA, Pressed: true})
				v.SendText("a한")
				_ = v.SendKey(KeyInput{Key: ggwd.KeyA, Pressed: false})
			case 6:
				v.LoadURL("https://example.com/")
				v.SetZoom(1.25)
				v.Focus()
				v.Blur()
			}
			return sut.snap()
		},
		func(m *linuxModel, _ int, _ int, sn linuxSyncSnap) error { applyLinuxSnap(m, sn); return nil },
	)

	snapshotRule := stateful.BundleRule("Snapshot", 4,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		func(_ int, _ linuxModel) homun.Gen[bool] { return gen.Bool() },
		func(sut *linuxHomunSUT, idx int, cancelNow bool) linuxSyncSnap {
			sut.mu.Lock()
			v := sut.views[idx].v
			sut.mu.Unlock()
			v.mu.Lock()
			hasFrame := v.frame != nil || v.closed
			v.mu.Unlock()
			ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
			if cancelNow || !hasFrame {
				cancel()
			}
			defer cancel()
			_, _ = v.Snapshot(ctx)
			return sut.snap()
		},
		func(m *linuxModel, _ int, _ bool, sn linuxSyncSnap) error { applyLinuxSnap(m, sn); return nil },
	)

	evalJSRule := stateful.BundleRule("EvalJS", 7,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		func(_ int, _ linuxModel) homun.Gen[linuxEvalArgs] {
			return homun.Custom(func(s *homun.Source) linuxEvalArgs {
				return linuxEvalArgs{outcome: s.Draw(gen.IntRange(0, 5))}
			})
		},
		func(sut *linuxHomunSUT, idx int, a linuxEvalArgs) struct {
			errMsg string
			sn     linuxSyncSnap
		} {
			sut.mu.Lock()
			v := sut.views[idx].v
			sut.mu.Unlock()
			ps := sut.activePeer()
			if ps == nil {
				return struct {
					errMsg string
					sn     linuxSyncSnap
				}{"", sut.snap()}
			}
			// Only run active-waiter tests on live views.
			v.mu.Lock()
			alreadyClosed := v.closed
			v.mu.Unlock()
			if alreadyClosed {
				// Calling EvalJS on an already-closed view must NOT hang!
				ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
				defer cancel()
				_, err := v.EvalJS(ctx, "1+1")
				if errors.Is(err, context.DeadlineExceeded) {
					return struct {
						errMsg string
						sn     linuxSyncSnap
					}{fmt.Sprintf("EvalJS on already-closed view %d hung until deadline", v.id), sut.snap()}
				}
				return struct {
					errMsg string
					sn     linuxSyncSnap
				}{"", sut.snap()}
			}

			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			if a.outcome == 2 {
				cancel()
				_, _ = v.EvalJS(ctx, "1+1")
				return struct {
					errMsg string
					sn     linuxSyncSnap
				}{"", sut.snap()}
			}

			// Launch EvalJS asynchronously and wait until it registers in h.evals.
			h := v.helper
			beforeReq := h.nextReqID.Load()
			evalDone := make(chan error, 1)
			go func() {
				_, err := v.EvalJS(ctx, "1+1")
				evalDone <- err
			}()

			// Wait briefly for reqID to appear in h.evals (or EvalJS to fail immediately).
			var reqID uint64
			deadline := time.Now().Add(40 * time.Millisecond)
			for time.Now().Before(deadline) {
				select {
				case <-evalDone:
					return struct {
						errMsg string
						sn     linuxSyncSnap
					}{"", sut.snap()}
				default:
				}
				cur := h.nextReqID.Load()
				if cur > beforeReq {
					h.mu.RLock()
					_, ok := h.evals[cur]
					h.mu.RUnlock()
					if ok {
						reqID = cur
						break
					}
				}
				time.Sleep(200 * time.Microsecond)
			}
			if reqID == 0 {
				cancel()
				<-evalDone
				return struct {
					errMsg string
					sn     linuxSyncSnap
				}{"", sut.snap()}
			}

			switch a.outcome {
			case 0: // reply ok
				msg, _ := makeIPCMessage(EventEvalResult, 0, IPCEvalResult{ReqID: reqID, ViewID: v.id, Result: `"42"`})
				_ = ps.peer.Send(msg, nil)
			case 1: // reply err
				msg, _ := makeIPCMessage(EventEvalResult, 0, IPCEvalResult{ReqID: reqID, ViewID: v.id, Error: "ReferenceError"})
				_ = ps.peer.Send(msg, nil)
			case 3: // local Close while EvalJS pending!
				v.Close()
			case 4: // remote EventClosed while EvalJS pending!
				msg, _ := makeIPCMessage(EventClosed, 0, IPCViewID{ViewID: v.id})
				_ = ps.peer.Send(msg, nil)
			case 5: // Disconnect helper while EvalJS pending!
				ps.closePeer()
			}

			err := <-evalDone
			if errors.Is(err, context.DeadlineExceeded) {
				return struct {
					errMsg string
					sn     linuxSyncSnap
				}{fmt.Sprintf("EvalJS waiter hung on outcome=%d (view %d req %d)", a.outcome, v.id, reqID), sut.snap()}
			}
			return struct {
				errMsg string
				sn     linuxSyncSnap
			}{"", sut.snap()}
		},
		func(m *linuxModel, _ int, _ linuxEvalArgs, res struct {
			errMsg string
			sn     linuxSyncSnap
		}) error {
			applyLinuxSnap(m, res.sn)
			if res.errMsg != "" {
				return errors.New(res.errMsg)
			}
			return nil
		},
		stateful.BundleRuleOpts[linuxModel, int, linuxEvalArgs]{
			Pre: func(m linuxModel, _ int, _ linuxEvalArgs) bool { return m.HelperReady },
		},
	)

	popupRule := stateful.BundleRule("EventPopup", 8,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		func(_ int, _ linuxModel) homun.Gen[linuxPopupArgs] {
			return homun.Custom(func(s *homun.Source) linuxPopupArgs {
				return linuxPopupArgs{
					useClosedParent: s.Draw(gen.Bool()),
					collideID:       s.Draw(gen.IntRange(0, 5)) == 0,
					earlyClose:      s.Draw(gen.Bool()),
					reparentAfter:   s.Draw(gen.Bool()),
				}
			})
		},
		func(sut *linuxHomunSUT, idx int, a linuxPopupArgs) struct {
			errMsg string
			sn     linuxSyncSnap
		} {
			ps := sut.activePeer()
			if ps == nil {
				return struct {
					errMsg string
					sn     linuxSyncSnap
				}{"", sut.snap()}
			}
			sut.mu.Lock()
			parent := sut.views[idx].v
			beforeLen := len(sut.views)
			sut.nextPopupID++
			childID := sut.nextPopupID
			sut.mu.Unlock()

			if a.collideID {
				childID = parent.id
			}
			if a.useClosedParent {
				parent.Close()
			}
			parent.mu.Lock()
			pWasClosed := parent.closed
			parent.mu.Unlock()

			msg, _ := makeIPCMessage(EventPopup, 0, IPCPopup{ViewID: parent.id, ChildViewID: childID, URL: "https://example.com/popup"})
			_ = ps.peer.Send(msg, nil)

			// Wait briefly for readLoop to process EventPopup (skip long spin when popup is expected to be dropped).
			waitDur := 15 * time.Millisecond
			if pWasClosed || a.collideID {
				waitDur = 2 * time.Millisecond
			}
			deadline := time.Now().Add(waitDur)
			for time.Now().Before(deadline) {
				sut.mu.Lock()
				curLen := len(sut.views)
				sut.mu.Unlock()
				if curLen > beforeLen || ps.closed.Load() {
					break
				}
				time.Sleep(100 * time.Microsecond)
			}

			// Verify colliding ChildViewID did NOT overwrite the live parent view in helper.views!
			if a.collideID && !a.useClosedParent {
				parent.mu.Lock()
				pClosed := parent.closed
				parent.mu.Unlock()
				if !pClosed && parent.helper.getView(parent.id) != parent {
					return struct {
						errMsg string
						sn     linuxSyncSnap
					}{fmt.Sprintf("EventPopup with colliding ChildViewID=%d overwrote live view in helper.views", childID), sut.snap()}
				}
			}

			sut.mu.Lock()
			var childRec *linuxHomunViewRec
			if len(sut.views) > beforeLen {
				childRec = sut.views[len(sut.views)-1]
			}
			sut.mu.Unlock()

			if childRec != nil {
				if a.earlyClose {
					cmsg, _ := makeIPCMessage(EventClosed, 0, IPCViewID{ViewID: childRec.v.id})
					_ = ps.peer.Send(cmsg, nil)
					dl := time.Now().Add(30 * time.Millisecond)
					for time.Now().Before(dl) {
						childRec.v.mu.Lock()
						cl := childRec.v.closed
						childRec.v.mu.Unlock()
						if cl {
							break
						}
						time.Sleep(200 * time.Microsecond)
					}
				}
				if a.reparentAfter {
					_ = childRec.v.Reparent(HostTarget{Generation: 2, Scale: 1.0}, sut.makeCallbacks(childRec))
				}
			}
			return struct {
				errMsg string
				sn     linuxSyncSnap
			}{"", sut.snap()}
		},
		func(m *linuxModel, _ int, _ linuxPopupArgs, res struct {
			errMsg string
			sn     linuxSyncSnap
		}) error {
			m.ReachedPopup = true
			applyLinuxSnap(m, res.sn)
			if res.errMsg != "" {
				return errors.New(res.errMsg)
			}
			return nil
		},
		stateful.BundleRuleOpts[linuxModel, int, linuxPopupArgs]{
			Pre: func(m linuxModel, _ int, _ linuxPopupArgs) bool { return m.HelperReady && m.Views.Len() < 6 },
		},
	)

	schemeRule := stateful.BundleRule("EventSchemeRequest", 8,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		func(_ int, _ linuxModel) homun.Gen[linuxSchemeArgs] {
			return homun.Custom(func(s *homun.Source) linuxSchemeArgs {
				return linuxSchemeArgs{
					largeBody:   s.Draw(gen.Bool()),
					panicRoute:  s.Draw(gen.Bool()),
					unknownPath: s.Draw(gen.Bool()),
					closedView:  s.Draw(gen.Bool()),
				}
			})
		},
		func(sut *linuxHomunSUT, idx int, a linuxSchemeArgs) linuxSyncSnap {
			ps := sut.activePeer()
			if ps == nil {
				return sut.snap()
			}
			sut.mu.Lock()
			v := sut.views[idx].v
			sut.nextSchemeReq++
			reqID := sut.nextSchemeReq
			sut.mu.Unlock()

			viewID := v.id
			if a.closedView {
				viewID = 888888
			}
			u := "app://host/ok"
			switch {
			case a.panicRoute:
				u = "app://host/panic"
			case a.largeBody:
				u = "app://host/large"
			case a.unknownPath:
				u = "unknown://host/x"
			}
			p := IPCSchemeRequest{
				ViewID: viewID,
				ReqID:  reqID,
				Method: "POST",
				URL:    u,
				Body:   []byte("req-body"),
			}
			if a.largeBody {
				p.Body = bytes.Repeat([]byte("B"), 70<<10)
			}
			fds, err := encodeBody(&p.Body, &p.BodySize)
			if err != nil {
				return sut.snap()
			}
			defer closeFDs(fds)
			msg, merr := makeIPCMessage(EventSchemeRequest, 0, p)
			if merr == nil {
				_ = ps.peer.Send(msg, fds)
			}
			// Wait briefly for peerReader to receive the MethodSchemeResponse.
			deadline := time.Now().Add(20 * time.Millisecond)
			for time.Now().Before(deadline) {
				ps.mu.Lock()
				_, got := ps.schemeResps[reqID]
				ps.mu.Unlock()
				if got || ps.closed.Load() {
					break
				}
				time.Sleep(100 * time.Microsecond)
			}
			return sut.snap()
		},
		func(m *linuxModel, _ int, _ linuxSchemeArgs, sn linuxSyncSnap) error {
			m.ReachedScheme = true
			applyLinuxSnap(m, sn)
			return nil
		},
		stateful.BundleRuleOpts[linuxModel, int, linuxSchemeArgs]{
			Pre: func(m linuxModel, _ int, _ linuxSchemeArgs) bool { return m.HelperReady },
		},
	)

	navCheckRule := stateful.BundleRule("EventNavCheck", 4,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		nil,
		func(sut *linuxHomunSUT, idx int, _ struct{}) linuxSyncSnap {
			ps := sut.activePeer()
			if ps == nil {
				return sut.snap()
			}
			sut.mu.Lock()
			v := sut.views[idx].v
			sut.nextNavReq++
			reqID := sut.nextNavReq
			sut.mu.Unlock()
			msg, _ := makeIPCMessage(EventNavCheck, 0, IPCNavCheck{
				ReqID:       reqID,
				ViewID:      v.id,
				URL:         "https://example.com/check",
				IsMainFrame: true,
			})
			_ = ps.peer.Send(msg, nil)
			return sut.snap()
		},
		func(m *linuxModel, _ int, _ struct{}, sn linuxSyncSnap) error {
			m.ReachedNavCheck = true
			applyLinuxSnap(m, sn)
			return nil
		},
		stateful.BundleRuleOpts[linuxModel, int, struct{}]{
			Pre: func(m linuxModel, _ int, _ struct{}) bool { return m.HelperReady },
		},
	)

	reparentRule := stateful.BundleRule("Reparent", 4,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		nil,
		func(sut *linuxHomunSUT, idx int, _ struct{}) linuxSyncSnap {
			sut.mu.Lock()
			rec := sut.views[idx]
			sut.mu.Unlock()
			_ = rec.v.Reparent(HostTarget{Generation: 2, Scale: 2.0}, sut.makeCallbacks(rec))
			return sut.snap()
		},
		func(m *linuxModel, _ int, _ struct{}, sn linuxSyncSnap) error { applyLinuxSnap(m, sn); return nil },
	)

	closeRule := stateful.BundleRule("Close", 4,
		func(m linuxModel) stateful.Bundle[int] { return m.Views },
		func(_ int, _ linuxModel) homun.Gen[bool] { return gen.Bool() },
		func(sut *linuxHomunSUT, idx int, remote bool) linuxSyncSnap {
			sut.mu.Lock()
			v := sut.views[idx].v
			sut.mu.Unlock()
			if remote {
				if ps := sut.activePeer(); ps != nil {
					msg, _ := makeIPCMessage(EventClosed, 0, IPCViewID{ViewID: v.id})
					_ = ps.peer.Send(msg, nil)
				}
			} else {
				v.Close()
			}
			return sut.snap()
		},
		func(m *linuxModel, _ int, _ bool, sn linuxSyncSnap) error { applyLinuxSnap(m, sn); return nil },
	)

	disconnectRule := stateful.Rule("Disconnect", 3,
		func(_ linuxModel) homun.Gen[struct{}] { return gen.Const(struct{}{}) },
		func(sut *linuxHomunSUT, _ struct{}) linuxSyncSnap {
			if ps := sut.activePeer(); ps != nil {
				ps.closePeer()
				sut.driver.mu.Lock()
				h := sut.driver.helper
				sut.driver.mu.Unlock()
				if h != nil {
					deadline := time.Now().Add(100 * time.Millisecond)
					for time.Now().Before(deadline) {
						if h.dead.Load() {
							break
						}
						time.Sleep(200 * time.Microsecond)
					}
				}
			}
			return sut.snap()
		},
		func(m *linuxModel, _ struct{}, sn linuxSyncSnap) error {
			m.ReachedDisconn = true
			applyLinuxSnap(m, sn)
			return nil
		},
		stateful.RuleOpts[linuxModel, struct{}]{
			Pre: func(m linuxModel, _ struct{}) bool { return m.HasHelper },
		},
	)

	return stateful.Config[*linuxHomunSUT, linuxModel]{
		NewSUT:   newLinuxHomunSUT,
		CloseSUT: func(sut *linuxHomunSUT) { sut.closeAll() },
		NewModel: func() linuxModel { return linuxModel{} },
		MaxSteps: 20,
		Actions: []stateful.ActionSpec[*linuxHomunSUT, linuxModel]{
			createRule,
			readyRule,
			frameSHMRule,
			drainPaintRule,
			inputRule,
			snapshotRule,
			evalJSRule,
			popupRule,
			schemeRule,
			navCheckRule,
			reparentRule,
			closeRule,
			disconnectRule,
		},
		CheckInvariant: func(sut *linuxHomunSUT, _ linuxModel) error {
			return sut.checkInvariants(false)
		},
		AfterStep: func(t *homun.T, _ *linuxHomunSUT, m linuxModel) {
			score := float64(m.Views.Len() * 3)
			if m.ReachedReady {
				score += 10
			}
			if m.ReachedFrame {
				score += 10
			}
			if m.ReachedPopup {
				score += 8
			}
			if m.ReachedScheme {
				score += 8
			}
			if m.ReachedDisconn {
				score += 5
			}
			t.Target(score)
		},
		Final: func(t *homun.T, sut *linuxHomunSUT, m linuxModel) {
			t.Cover("linux_ready", 12, m.ReachedReady)
			t.Cover("linux_frame", 5, m.ReachedFrame)
			t.Cover("linux_popup", 3, m.ReachedPopup)
			t.Cover("linux_scheme", 3, m.ReachedScheme)
			t.Cover("linux_disconnect", 4, m.ReachedDisconn)
			sut.closeAll()
			if err := sut.checkInvariants(true); err != nil {
				t.Fatalf("final invariant failed: %v", err)
			}
		},
	}
}

func countOpenFDs() int {
	dir := "/dev/fd"
	if runtime.GOOS == "linux" {
		dir = "/proc/self/fd"
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return -1
	}
	return len(entries)
}

func TestLinuxWPEClientStatefulHomun(t *testing.T) {
	baseFDs := countOpenFDs()
	stateful.Run(t, linuxStatefulConfig(),
		homun.WithPropID("linux_wpe_client_stateful"),
		homun.WithSwarm(),
		homun.WithWorkers(1),
	)
	// Verify no FD leak accumulated across all iterations.
	if baseFDs > 0 {
		runtime.GC()
		afterFDs := countOpenFDs()
		if afterFDs > baseFDs+8 {
			t.Fatalf("potential FD leak: open FDs grew from %d to %d", baseFDs, afterFDs)
		}
	}
}

func FuzzLinuxWPEClientStatefulHomun(f *testing.F) {
	homun.Fuzz(f, stateful.Property(linuxStatefulConfig()),
		homun.WithPropID("linux_wpe_client_stateful"),
	)
}

func TestLinuxMinedRegressions(t *testing.T) {
	// Replay shrunk tokens mined by TestLinuxWPEClientStatefulHomun:
	// L1: EvalJS on closed view hung forever until deadline.
	homun.Replay(t,
		"v1:f007006b:19:fb539945462be870:0100000000000001010100010b000001060000",
		stateful.Property(linuxStatefulConfig()),
		homun.WithPropID("linux_wpe_client_stateful"),
	)
	// L2: EventPopup with colliding ChildViewID overwrote live view in helper.views.
	homun.Replay(t,
		"v1:f007006b:18:945ba9a979c01e61:010000000000000101010001070000000000",
		stateful.Property(linuxStatefulConfig()),
		homun.WithPropID("linux_wpe_client_stateful"),
	)

	// Focused L1 regression: in-flight EvalJS MUST wake promptly when the view closes
	// locally (v.Close) or remotely (EventClosed) while the helper remains alive.
	t.Run("L1_EvalJSWakesOnLocalAndRemoteViewClose", func(t *testing.T) {
		c, _ := testLinuxClient(t)
		c.evals = make(map[uint64]evalWaiter)
		v1 := c.registerView(1, Config{}, HostTarget{}, Callbacks{})
		v2 := c.registerView(2, Config{}, HostTarget{}, Callbacks{})

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		done1 := make(chan error, 1)
		go func() {
			_, err := v1.EvalJS(ctx, "1+1")
			done1 <- err
		}()
		for c.nextReqID.Load() == 0 {
			time.Sleep(100 * time.Microsecond)
		}
		v1.Close()
		select {
		case err := <-done1:
			if err == nil || errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("v1 EvalJS err = %v, want non-nil non-deadline error", err)
			}
		case <-time.After(300 * time.Millisecond):
			t.Fatal("v1 EvalJS hung after local v1.Close()")
		}

		// Calling EvalJS on already-closed view must fail immediately.
		if _, err := v1.EvalJS(ctx, "2+2"); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("EvalJS on closed view = %v, want ErrUnavailable", err)
		}

		done2 := make(chan error, 1)
		go func() {
			_, err := v2.EvalJS(ctx, "3+3")
			done2 <- err
		}()
		for c.nextReqID.Load() < 2 {
			time.Sleep(100 * time.Microsecond)
		}
		c.dispatchEvent(testLinuxMsg(t, EventClosed, IPCViewID{ViewID: 2}), nil)
		select {
		case err := <-done2:
			if err == nil || errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("v2 EvalJS err = %v, want non-nil non-deadline error", err)
			}
		case <-time.After(300 * time.Millisecond):
			t.Fatal("v2 EvalJS hung after remote EventClosed")
		}
	})

	// Focused L2 regression: EventPopup with colliding or zero ChildViewID must not
	// overwrite a live view in helper.views.
	t.Run("L2_EventPopupCollidingChildViewIDRejected", func(t *testing.T) {
		c, _ := testLinuxClient(t)
		parent := c.registerView(1, Config{}, HostTarget{}, Callbacks{
			OnPopup: func(uint64, View, string) {
				t.Error("OnPopup must not fire for colliding or zero ChildViewID")
			},
		})
		c.dispatchEvent(testLinuxMsg(t, EventPopup, IPCPopup{ViewID: 1, ChildViewID: 1, URL: "https://example.com"}), nil)
		c.dispatchEvent(testLinuxMsg(t, EventPopup, IPCPopup{ViewID: 1, ChildViewID: 0, URL: "https://example.com"}), nil)
		if got := c.getView(1); got != parent {
			t.Fatalf("helper.views[1] was overwritten: got %p, want %p", got, parent)
		}
	})
}
