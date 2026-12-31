//go:build (unix && !ios && !android) || windows

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ggstaxx/ggwd/remote"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sim"
	"github.com/ironpark/homun/stateful"
)

// --- Shared wire & socket helpers ---

func homunUnixPair(tb testing.TB) (*net.UnixConn, *net.UnixConn) {
	tb.Helper()
	// Keep directory path short for macOS/BSD sun_path (104 bytes).
	dir, err := os.MkdirTemp("", "gv")
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = os.RemoveAll(dir) })
	addr := &net.UnixAddr{Name: filepath.Join(dir, "s"), Net: "unix"}
	ln, err := net.ListenUnix("unix", addr)
	if err != nil {
		tb.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	accepted := make(chan *net.UnixConn, 1)
	go func() {
		c, err := ln.AcceptUnix()
		if err == nil {
			accepted <- c
		}
	}()
	client, err := net.DialUnix("unix", nil, addr)
	if err != nil {
		tb.Fatal(err)
	}
	server := <-accepted
	tb.Cleanup(func() {
		_ = server.Close()
		_ = client.Close()
	})
	return server, client
}

func homunUnixPairOrNil() (*net.UnixConn, *net.UnixConn) {
	dir, err := os.MkdirTemp("", "gv")
	if err != nil {
		return nil, nil
	}
	defer func() { _ = os.RemoveAll(dir) }()
	addr := &net.UnixAddr{Name: filepath.Join(dir, "s"), Net: "unix"}
	ln, err := net.ListenUnix("unix", addr)
	if err != nil {
		return nil, nil
	}
	defer func() { _ = ln.Close() }()
	ch := make(chan *net.UnixConn, 1)
	go func() {
		if c, err := ln.AcceptUnix(); err == nil {
			ch <- c
		}
	}()
	cli, err := net.DialUnix("unix", nil, addr)
	if err != nil {
		return nil, nil
	}
	return <-ch, cli
}

func writeChunked(w io.Writer, data []byte, chunkSize int) error {
	if len(data) == 0 {
		return nil
	}
	if chunkSize <= 0 || chunkSize >= len(data) {
		_, err := w.Write(data)
		return err
	}
	for len(data) > 0 {
		n := min(chunkSize, len(data))
		if _, err := w.Write(data[:n]); err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

// wireFrameReader mirrors ggwd/remote.Conn's length-prefixed framing over any
// net.Conn (including sim.Conn inside homun.SyncTest).
type wireFrameReader struct {
	r   io.Reader
	buf []byte
}

func (fr *wireFrameReader) recv(version uint16, maxFrame uint32) (remote.Message, error) {
	var tmp [4096]byte
	for {
		if len(fr.buf) >= 4 {
			n := binary.LittleEndian.Uint32(fr.buf)
			if n == 0 {
				return nil, errors.New("wire: empty frame")
			}
			if n > maxFrame {
				return nil, fmt.Errorf("wire: oversized frame %d > %d", n, maxFrame)
			}
			if uint64(len(fr.buf)) >= 4+uint64(n) {
				payload := fr.buf[4 : 4+int(n)]
				fr.buf = fr.buf[4+int(n):]
				if len(fr.buf) == 0 {
					fr.buf = nil
				}
				return remote.DecodeVersion(payload, version)
			}
		}
		nr, err := fr.r.Read(tmp[:])
		if nr > 0 {
			fr.buf = append(fr.buf, tmp[:nr]...)
		}
		if err != nil {
			return nil, err
		}
		if nr == 0 {
			return nil, io.EOF
		}
	}
}

func buildRawFrame(length uint32, payload []byte) []byte {
	b := make([]byte, 4+len(payload))
	binary.LittleEndian.PutUint32(b[:4], length)
	copy(b[4:], payload)
	return b
}

// --- 1. Control Channel (control.go) ---

func checkControlProtocol(t *homun.T, line []byte, debug bool) {
	t.CoverBool("control:debug_flag", 10, 10, debug)
	got, err := parseCommand(line, debug)
	if err != nil {
		t.CoverOneOf("control:outcome", 10, "error", "error", "ok")
		t.CoverOneOf("control:kind", 5, "none", "none", "launcher", "debug")
		return
	}
	t.CoverOneOf("control:outcome", 10, "ok", "error", "ok")
	switch got.Type {
	case cmdBuilding, cmdBuildFailed, cmdAppExited, cmdClear, cmdQuit:
		t.CoverOneOf("control:kind", 5, "launcher", "none", "launcher", "debug")
	case cmdDebugDump:
		t.CoverOneOf("control:kind", 5, "debug", "none", "launcher", "debug")
		if !debug {
			t.Fatal(homun.WithFailureID("viewer_dst:control_debug_bypass", errors.New("debug-dump accepted with debug=false")))
		}
		if got.Path == "" {
			t.Fatal(homun.WithFailureID("viewer_dst:control_empty_dump_path", errors.New("debug-dump accepted empty path")))
		}
	case cmdDebugWindow:
		t.CoverOneOf("control:kind", 5, "debug", "none", "launcher", "debug")
		if !debug {
			t.Fatal(homun.WithFailureID("viewer_dst:control_debug_bypass", errors.New("debug-window accepted with debug=false")))
		}
		if !slices.Contains(windowActions, got.Action) {
			t.Fatal(homun.WithFailureID("viewer_dst:control_bad_action", fmt.Errorf("unknown window action %q accepted", got.Action)))
		}
		if got.Action == "resize" && (!(got.Width >= 1 && got.Height >= 1) || math.IsInf(got.Width, 0) || math.IsInf(got.Height, 0)) {
			t.Fatal(homun.WithFailureID("viewer_dst:control_bad_resize", fmt.Errorf("invalid resize %vx%v accepted", got.Width, got.Height)))
		}
	case cmdDebugInput:
		t.CoverOneOf("control:kind", 5, "debug", "none", "launcher", "debug")
		if !debug {
			t.Fatal(homun.WithFailureID("viewer_dst:control_debug_bypass", errors.New("debug-input accepted with debug=false")))
		}
		if got.Input == nil {
			t.Fatal(homun.WithFailureID("viewer_dst:control_nil_input", errors.New("debug-input accepted nil input")))
		}
	default:
		t.Fatal(homun.WithFailureID("viewer_dst:control_unknown_type", fmt.Errorf("unknown command type %q accepted", got.Type)))
	}

	// Verify command executes against a headless session without panicking.
	v := newSession(options{debug: debug}, &events{w: io.Discard})
	defer v.quit()
	v.command(got)
}

func drawControlLine(t *homun.T) ([]byte, bool) {
	debug := t.Draw("debug", gen.Bool())
	mode := t.Draw("mode", gen.IntRange(0, 11))
	switch mode {
	case 0:
		return []byte(`{"type":"building"}`), debug
	case 1:
		out := t.Draw("output", gen.StringUTF8(0, 64))
		b, _ := json.Marshal(command{Type: cmdBuildFailed, Output: out})
		return b, debug
	case 2:
		status := t.Draw("status", gen.StringUTF8(0, 24))
		out := t.Draw("output", gen.StringUTF8(0, 64))
		b, _ := json.Marshal(command{Type: cmdAppExited, Status: status, Output: out})
		return b, debug
	case 3:
		return []byte(`{"type":"clear"}`), debug
	case 4:
		return []byte(`{"type":"quit"}`), debug
	case 5:
		p := t.Draw("path", gen.OneOfGen(gen.Const(""), gen.StringUTF8(1, 32)))
		wid := t.Draw("wid", gen.Uint32())
		b, _ := json.Marshal(command{Type: cmdDebugDump, Path: p, WindowID: wid})
		return b, debug
	case 6:
		act := t.Draw("action", gen.OneOf("hide", "show", "minimize", "restore", "focus", "close", "resize", "bogus"))
		w := t.Draw("width", gen.OneOfGen(gen.Const(0.0), gen.Const(-1.0), gen.Const(0.5), gen.Const(1.0), gen.Const(800.0), gen.FloatRange[float64](-100, 1e6)))
		h := t.Draw("height", gen.OneOfGen(gen.Const(0.0), gen.Const(-1.0), gen.Const(0.5), gen.Const(1.0), gen.Const(600.0), gen.FloatRange[float64](-100, 1e6)))
		wid := t.Draw("wid", gen.Uint32())
		b, _ := json.Marshal(command{Type: cmdDebugWindow, Action: act, Width: w, Height: h, WindowID: wid})
		return b, debug
	case 7:
		hasInput := t.Draw("has_input", gen.Bool())
		var in *remote.Input
		if hasInput {
			in = &remote.Input{
				WindowID: t.Draw("in_wid", gen.Uint32()),
				Kind:     remote.InputKind(t.Draw("in_kind", gen.IntRange(0, 12))),
				X:        t.Draw("x", gen.FloatRange[float64](-500, 5000)),
				Y:        t.Draw("y", gen.FloatRange[float64](-500, 5000)),
				Pressed:  t.Draw("pressed", gen.Bool()),
				Text:     t.Draw("text", gen.StringUTF8(0, 16)),
			}
		}
		b, _ := json.Marshal(command{Type: cmdDebugInput, Input: in})
		return b, debug
	case 8:
		return []byte(t.Draw("raw_bad", gen.OneOf(
			"",
			"null",
			"{}",
			"[]",
			`{"type":"unknown"}`,
			`{"type":"building"}{"type":"quit"}`,
			`{"type":"debug-window","action":"resize","width":1e309,"height":10}`,
		))), debug
	default:
		return t.Draw("fuzz_bytes", gen.Bytes(0, 128)), debug
	}
}

func TestViewerControlProtocolHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		line, debug := drawControlLine(t)
		checkControlProtocol(t, line, debug)

		// Verify events.send always emits single-line valid JSON.
		var buf bytes.Buffer
		ev := &events{w: &buf}
		ev.send(event{
			Type:     evDumped,
			Socket:   t.Draw("sock", gen.StringUTF8(0, 20)),
			PID:      t.Draw("pid", gen.IntRange(-1, 1<<20)),
			Path:     t.Draw("epath", gen.StringUTF8(0, 20)),
			WindowID: t.Draw("ewid", gen.Uint32()),
		})
		raw := buf.Bytes()
		if len(raw) == 0 || raw[len(raw)-1] != '\n' || bytes.Count(raw, []byte{'\n'}) != 1 {
			t.Fatal(homun.WithFailureID("viewer_dst:event_framing", fmt.Errorf("invalid event framing: %q", raw)))
		}
		var m map[string]any
		if err := json.Unmarshal(raw[:len(raw)-1], &m); err != nil {
			t.Fatal(homun.WithFailureID("viewer_dst:event_json", fmt.Errorf("invalid event JSON %q: %w", raw, err)))
		}
	}, homun.WithPropID("viewer_control_protocol"), homun.WithChecks(200))
}

func TestViewerControlWindowActionNaNHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		w := t.Draw("w", gen.OneOf(math.NaN(), math.Inf(1), math.Inf(-1), 0.0, 0.5, -10.0, 100.0))
		h := t.Draw("h", gen.OneOf(math.NaN(), math.Inf(1), math.Inf(-1), 0.0, 0.5, -10.0, 100.0))
		c := command{Type: cmdDebugWindow, Action: "resize", Width: w, Height: h}
		err := c.checkWindowAction()
		valid := !math.IsNaN(w) && !math.IsNaN(h) && !math.IsInf(w, 0) && !math.IsInf(h, 0) && w >= 1 && h >= 1
		if valid && err != nil {
			t.Fatal(homun.WithFailureID("viewer_dst:control_valid_resize_rejected", err))
		}
		if !valid && err == nil {
			t.Fatal(homun.WithFailureID("viewer_dst:control_nonfinite_resize_accepted", fmt.Errorf("checkWindowAction accepted %vx%v", w, h)))
		}
		t.CoverBool("control:resize_valid", 1, 10, valid)
	}, homun.WithPropID("viewer_control_resize_bounds"), homun.WithChecks(100))
}

func FuzzViewerControlProtocolHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		line, debug := drawControlLine(t)
		checkControlProtocol(t, line, debug)
	}, homun.WithPropID("viewer_control_protocol"))
}

// --- 2. Frame Replay Bounds (replay.go) ---

func checkReplaySliceBounds(t *homun.T, shm []byte, offset, length int64) {
	v := newSession(options{}, &events{w: io.Discard})
	cViewer, cApp := homunUnixPair(t.TB())
	_ = cApp.Close()
	a := &app{pid: 77, conn: remote.NewConn(cViewer), opts: placeholder}
	b := &remote.Batch{Seq: 1, Offset: offset, Length: length}

	validSlice := offset >= 0 && length >= 0 && offset <= int64(len(shm)) && length <= int64(len(shm))-offset
	t.CoverBool("replay:slice_valid", 10, 10, validSlice)
	if !validSlice {
		ok := v.replay(a, nil, shm, b, nil)
		if ok {
			t.Fatal(homun.WithFailureID("viewer_dst:replay_oob_accepted", fmt.Errorf("replay accepted offset=%d length=%d len(shm)=%d", offset, length, len(shm))))
		}
	}
}

func checkReplayReadBounds(t *homun.T, regions []image.Rectangle) {
	v := newSession(options{}, &events{w: io.Discard})
	const maxReadBytes = remote.MaxFrameSize - 64
	var total int64
	oversized := false
	for _, r := range regions {
		if 4 > maxReadBytes-total {
			oversized = true
			break
		}
		total += 4
		w := max(int64(r.Max.X)-int64(r.Min.X), 0)
		h := max(int64(r.Max.Y)-int64(r.Min.Y), 0)
		if w == 0 || h == 0 {
			continue
		}
		rem := maxReadBytes - total
		if h > (rem/4)/w {
			oversized = true
			break
		}
		total += 4 * w * h
	}
	t.CoverBool("replay:read_oversized", 10, 5, oversized)
	if !oversized {
		return
	}
	cViewer, cApp := homunUnixPair(t.TB())
	_ = cApp.Close()
	a := &app{pid: 78, conn: remote.NewConn(cViewer), opts: placeholder}
	br := &remote.Batch{
		Seq:  2,
		Read: &remote.ReadRequest{Image: 1, Regions: regions},
	}
	ok := v.replayRead(a, nil, nil, nil, br)
	if ok {
		t.Fatal(homun.WithFailureID("viewer_dst:replay_read_oversized_accepted", fmt.Errorf("replayRead accepted regions=%v", regions)))
	}
}

func drawReplaySliceInputs(t *homun.T) ([]byte, int64, int64) {
	shmLen := t.Draw("shm_len", gen.IntRange(0, 64))
	shm := make([]byte, shmLen)
	offset := t.Draw("offset", gen.OneOfGen(
		gen.Const(int64(0)),
		gen.Const(int64(-1)),
		gen.Const(int64(math.MinInt64)),
		gen.Const(int64(math.MaxInt64)),
		gen.Const(int64(1)<<62),
		gen.IntRange[int64](-4, 128),
	))
	length := t.Draw("length", gen.OneOfGen(
		gen.Const(int64(0)),
		gen.Const(int64(1)),
		gen.Const(int64(-1)),
		gen.Const(int64(math.MinInt64)),
		gen.Const(int64(math.MaxInt64)),
		gen.Const(int64(1)<<62),
		gen.IntRange[int64](-4, 128),
	))
	return shm, offset, length
}

// drawReplayBounds draws a slice inside the shared memory for a third of the
// cases and leaves the rest to drawReplaySliceInputs, whose independent draws
// land inside only about 7% of the time, below the 10% that the check asks for.
// drawReplaySliceInputs itself stays as it is: the regression test's replay
// token is bound to its draws.
func drawReplayBounds(t *homun.T) ([]byte, int64, int64) {
	if !t.Draw("inside", gen.BoolP(1.0/3)) {
		return drawReplaySliceInputs(t)
	}
	shm := make([]byte, t.Draw("shm_len", gen.IntRange(0, 64)))
	offset := t.Draw("offset", gen.IntRange(0, int64(len(shm))))
	length := t.Draw("length", gen.IntRange(0, int64(len(shm))-offset))
	return shm, offset, length
}

func drawReplayRegions(t *homun.T) []image.Rectangle {
	nReg := t.Draw("n_reg", gen.IntRange(0, 3))
	var regions []image.Rectangle
	for i := range nReg {
		mode := t.Draw(fmt.Sprintf("reg_mode_%d", i), gen.IntRange(0, 5))
		switch mode {
		case 0:
			regions = append(regions, image.Rect(0, 0, 16, 16))
		case 1:
			regions = append(regions, image.Rect(0, 0, 1<<30, 1<<30))
		case 2:
			regions = append(regions, image.Rect(-1<<31, 0, 1<<31-1, 1<<30))
		case 3:
			regions = append(regions, image.Rect(0, 0, 16384, 16384))
		case 4:
			regions = append(regions, image.Rectangle{Min: image.Pt(10, 10), Max: image.Pt(2, 2)})
		default:
			x0 := int(t.Draw(fmt.Sprintf("x0_%d", i), gen.Int32()))
			y0 := int(t.Draw(fmt.Sprintf("y0_%d", i), gen.Int32()))
			x1 := int(t.Draw(fmt.Sprintf("x1_%d", i), gen.Int32()))
			y1 := int(t.Draw(fmt.Sprintf("y1_%d", i), gen.Int32()))
			regions = append(regions, image.Rectangle{Min: image.Pt(x0, y0), Max: image.Pt(x1, y1)})
		}
	}
	return regions
}

func TestViewerReplayBoundsHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		shm, offset, length := drawReplayBounds(t)
		checkReplaySliceBounds(t, shm, offset, length)
	}, homun.WithPropID("viewer_replay_bounds"), homun.WithChecks(120))
}

func TestViewerReplayReadBoundsHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		regions := drawReplayRegions(t)
		checkReplayReadBounds(t, regions)
	}, homun.WithPropID("viewer_replay_read_bounds"), homun.WithChecks(120))
}

func FuzzViewerReplayBoundsHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		shm, offset, length := drawReplayBounds(t)
		checkReplaySliceBounds(t, shm, offset, length)
	}, homun.WithPropID("viewer_replay_bounds"))
}

func FuzzViewerReplayReadBoundsHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		regions := drawReplayRegions(t)
		checkReplayReadBounds(t, regions)
	}, homun.WithPropID("viewer_replay_read_bounds"))
}

// --- 3. Window Ops Elision & Lifecycle State Machine (viewer.go) ---

func TestViewerWinOpsLifecycleHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		cur := &app{pid: 42}
		other := &app{pid: 99}
		n := t.Draw("n_ops", gen.IntRange(1, 12))
		var ops []winReq
		for i := range n {
			wid := t.Draw(fmt.Sprintf("wid_%d", i), gen.OneOf(uint32(0), uint32(1), uint32(7)))
			owner := cur
			if t.Draw(fmt.Sprintf("stale_%d", i), gen.BoolP(0.2)) {
				owner = other
			}
			kind := t.Draw(fmt.Sprintf("kind_%d", i), gen.IntRange(0, 2))
			switch kind {
			case 0:
				ops = append(ops, winReq{app: owner, msg: &remote.OpenWindow{WindowID: wid, Title: "w", Width: 200, Height: 100}})
			case 1:
				ops = append(ops, winReq{app: owner, msg: &remote.CloseWindow{WindowID: wid}})
			default:
				ops = append(ops, winReq{app: owner, msg: &remote.UpdateWindow{WindowID: wid, Options: remote.OpenWindow{WindowID: wid, Title: "u"}}})
			}
		}

		lastState := map[uint32]string{}
		sawClose := map[uint32]bool{}
		for _, op := range ops {
			if op.app != cur {
				continue
			}
			switch m := op.msg.(type) {
			case *remote.OpenWindow:
				id := m.WindowID
				if id == 0 {
					id = 1
				}
				lastState[id] = "open"
			case *remote.CloseWindow:
				sawClose[m.WindowID] = true
				lastState[m.WindowID] = "closed"
			}
		}

		anySurvivesOpen := false
		for _, st := range lastState {
			if st == "open" {
				anySurvivesOpen = true
			}
		}
		if anySurvivesOpen {
			sawReopen := false
			allReopenPairs := true
			for id, st := range lastState {
				if st != "open" {
					continue
				}
				if sawClose[id] {
					sawReopen = true
				}
				seenO, seenC := false, false
				for _, op := range ops {
					if op.app != cur {
						continue
					}
					switch m := op.msg.(type) {
					case *remote.OpenWindow:
						oid := m.WindowID
						if oid == 0 {
							oid = 1
						}
						if oid == id {
							seenO = true
						}
					case *remote.CloseWindow:
						if m.WindowID == id && seenO {
							seenC = true
						}
					}
				}
				if !(seenO && seenC) {
					allReopenPairs = false
				}
			}
			t.Assume(sawReopen && allReopenPairs)
			t.CoverBool("winops:reopen_after_close", 5, 5, true)

			v := newSession(options{}, &events{w: io.Discard})
			v.pumpWinOps(cur, ops)
			for id, st := range lastState {
				if st == "open" {
					if _, closed := v.closedIDs[id]; closed {
						t.Fatal(homun.WithFailureID("viewer_dst:winops_reopen_elided", fmt.Errorf("window %d ended open in ops but was marked closed in closedIDs", id)))
					}
				}
			}
			return
		}

		t.CoverBool("winops:reopen_after_close", 5, 5, false)
		v := newSession(options{}, &events{w: io.Discard})
		v.pumpWinOps(cur, ops)
		for id, st := range lastState {
			if st == "closed" {
				if _, closed := v.closedIDs[id]; !closed {
					t.Fatal(homun.WithFailureID("viewer_dst:winops_close_not_recorded", fmt.Errorf("window %d closed in ops but missing from closedIDs", id)))
				}
			}
		}
		if len(v.wins) != 0 {
			t.Fatal(homun.WithFailureID("viewer_dst:winops_unexpected_open", fmt.Errorf("expected 0 open windows, got %d", len(v.wins))))
		}
	}, homun.WithPropID("viewer_winops_model"), homun.WithChecks(200))
}

// --- 4. Deterministic TCP Transport DST (sim.Transport + homun.SyncTest) ---

type viewerDSTSUT struct {
	tr         *sim.Transport
	net        *sim.Network[sim.Segment]
	sess       *session
	evBuf      bytes.Buffer
	launcherLn *sim.Listener
	appLn      *sim.Listener

	mu           sync.Mutex
	appConn      *sim.Conn
	appServerEnd *sim.Conn
	appFR        *wireFrameReader
	launcherC    *sim.Conn
	viewerLC     *sim.Conn
	ctrlBuf      []byte
	curApp       *app
	nextPID      int
	attachedPIDs []int
	seenBadFrame bool
	seenHalfClos bool
	seenReset    bool
	seenReconn   bool
	seenFrag     bool
	seenCoal     bool
	seenWinOps   int
	seenCtrl     int
	wg           sync.WaitGroup
	stopped      bool
}

type viewerDSTModel struct {
	hasApp     bool
	activePID  int
	closed     bool
	winOpCount int
	ctrlCount  int
}

type appMsgArgs struct {
	msg   remote.Message
	chunk int
}

type ctrlBurstArgs struct {
	payload string
	chunk   int
}

func newViewerDSTSUT(segSize int, debug bool) (*viewerDSTSUT, error) {
	nodes := []sim.NodeID{"launcher", "app", "viewer"}
	var s *viewerDSTSUT
	tr := sim.NewTransport(sim.TransportConfig{
		Nodes:              nodes,
		MaxSegmentSize:     segSize,
		RetransmitInterval: 20 * time.Millisecond,
		MaxRetransmits:     6,
		MaxPending:         2048,
		MaxTraceEvents:     512,
		OnCrash: func(id sim.NodeID) {
			if s != nil && id == "app" {
				s.disconnectApp()
			}
		},
	})
	s = &viewerDSTSUT{
		tr:   tr,
		net:  tr.Network(),
		sess: newSession(options{debug: debug}, nil),
	}
	s.sess.events = &events{w: &s.evBuf}

	var err error
	if s.appLn, err = tr.Listen("viewer", 9001); err != nil {
		return nil, err
	}
	if s.launcherLn, err = tr.Listen("viewer", 9002); err != nil {
		return nil, err
	}
	lcDone := make(chan struct{})
	var acceptErr error
	s.wg.Go(func() {
		defer close(lcDone)
		c, e := s.launcherLn.Accept()
		if e != nil {
			acceptErr = e
			return
		}
		s.mu.Lock()
		s.viewerLC = c.(*sim.Conn)
		s.mu.Unlock()
	})
	var lc *sim.Conn
	var dialErr error
	dialDone := make(chan struct{})
	s.wg.Go(func() {
		defer close(dialDone)
		lc, dialErr = tr.Dial("launcher", "viewer", 9002)
	})
	s.net.DeliverAll(200)
	<-lcDone
	<-dialDone
	if dialErr != nil {
		_ = tr.Close()
		return nil, dialErr
	}
	s.launcherC = lc
	if acceptErr != nil {
		_ = tr.Close()
		return nil, acceptErr
	}
	return s, nil
}

func (s *viewerDSTSUT) disconnectApp() {
	s.mu.Lock()
	ac := s.appConn
	as := s.appServerEnd
	cur := s.curApp
	s.appConn = nil
	s.appServerEnd = nil
	s.appFR = nil
	s.curApp = nil
	s.mu.Unlock()
	if ac != nil {
		_ = ac.Close()
	}
	if as != nil {
		_ = as.Close()
	}
	if cur != nil {
		s.sess.forget(cur)
	}
}

func (s *viewerDSTSUT) close() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	ac, as, lc, vlc := s.appConn, s.appServerEnd, s.launcherC, s.viewerLC
	s.appConn, s.appServerEnd, s.launcherC, s.viewerLC = nil, nil, nil, nil
	s.mu.Unlock()

	if ac != nil {
		_ = ac.Close()
	}
	if as != nil {
		_ = as.Close()
	}
	if lc != nil {
		_ = lc.Close()
	}
	if vlc != nil {
		_ = vlc.Close()
	}
	if s.appLn != nil {
		_ = s.appLn.Close()
	}
	if s.launcherLn != nil {
		_ = s.launcherLn.Close()
	}
	s.sess.quit()
	_ = s.tr.Close()
	s.net.DeliverAll(200)
	s.wg.Wait()
}

func (s *viewerDSTSUT) connectApp() (int, error) {
	s.mu.Lock()
	hasExisting := s.appConn != nil
	s.mu.Unlock()
	if hasExisting {
		s.disconnectApp()
		s.net.DeliverAll(2000)
	}

	var srvConn *sim.Conn
	var acceptErr error
	done := make(chan struct{})
	s.wg.Go(func() {
		defer close(done)
		c, e := s.appLn.Accept()
		if e != nil {
			acceptErr = e
			return
		}
		srvConn = c.(*sim.Conn)
	})
	var cliConn *sim.Conn
	var dialErr error
	dialDone := make(chan struct{})
	s.wg.Go(func() {
		defer close(dialDone)
		cliConn, dialErr = s.tr.Dial("app", "viewer", 9001)
	})
	s.net.Pump(2000, 10*time.Millisecond, func() bool {
		select {
		case <-done:
			select {
			case <-dialDone:
				return true
			default:
			}
		default:
		}
		return false
	})
	<-done
	<-dialDone
	if dialErr != nil {
		_ = s.appLn.Close()
		s.net.DeliverAll(100)
		return 0, dialErr
	}
	if acceptErr != nil {
		_ = cliConn.Close()
		return 0, acceptErr
	}

	s.mu.Lock()
	s.nextPID++
	pid := 1000 + s.nextPID
	a := &app{pid: pid, opts: placeholder}
	s.sess.mu.Lock()
	s.sess.nextID++
	a.id = s.sess.nextID
	old := s.sess.cur
	s.sess.cur = a
	clear(s.sess.closeAskedIDs)
	s.sess.apps[a] = struct{}{}
	s.sess.resetRequests(old != nil)
	s.sess.req.closeSecondary = false
	s.sess.mu.Unlock()
	s.sess.events.send(event{Type: evAppAttached, PID: pid})
	s.appConn = cliConn
	s.appServerEnd = srvConn
	s.appFR = &wireFrameReader{r: srvConn}
	s.curApp = a
	s.attachedPIDs = append(s.attachedPIDs, pid)
	if len(s.attachedPIDs) > 1 {
		s.seenReconn = true
	}
	s.mu.Unlock()
	return pid, nil
}

func (s *viewerDSTSUT) pumpAppBytes(data []byte, chunkSize int, expectedFrames int, expectErr bool) error {
	s.mu.Lock()
	cli := s.appConn
	srv := s.appServerEnd
	fr := s.appFR
	a := s.curApp
	if chunkSize == 1 {
		s.seenFrag = true
	}
	s.mu.Unlock()
	if cli == nil || srv == nil || fr == nil || a == nil {
		return nil
	}

	var recvErr, writeErr error
	var msgs []remote.Message
	writeDone := make(chan struct{})
	recvDone := make(chan struct{})
	s.wg.Go(func() {
		defer close(writeDone)
		_ = cli.SetWriteDeadline(time.Now().Add(400 * time.Millisecond))
		writeErr = writeChunked(cli, data, chunkSize)
	})
	s.wg.Go(func() {
		defer close(recvDone)
		_ = srv.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
		for range expectedFrames {
			msg, err := fr.recv(remote.Version, remote.MaxFrameSize)
			if err != nil {
				recvErr = err
				return
			}
			msgs = append(msgs, msg)
		}
	})
	s.net.Pump(max(800, len(data)*24), 10*time.Millisecond, func() bool {
		select {
		case <-recvDone:
			select {
			case <-writeDone:
				return true
			default:
			}
		default:
		}
		return false
	})
	<-writeDone
	<-recvDone
	if writeErr != nil && !expectErr {
		return writeErr
	}

	if expectErr {
		if recvErr == nil {
			return homun.WithFailureID("viewer_dst:bad_frame_accepted", errors.New("corrupt/oversized wire frame was accepted"))
		}
		s.mu.Lock()
		s.seenBadFrame = true
		s.mu.Unlock()
		s.disconnectApp()
		s.net.DeliverAll(100)
		return nil
	}
	if recvErr != nil {
		return homun.WithFailureID("viewer_dst:valid_frame_rejected", recvErr)
	}
	for _, msg := range msgs {
		if b, ok := msg.(*remote.Batch); ok {
			shm := make([]byte, 16)
			cV, cA := homunUnixPairOrNil()
			if cV != nil {
				_ = cA.Close()
				ba := &app{pid: a.pid, conn: remote.NewConn(cV)}
				var okReplay bool
				if b.Read != nil {
					okReplay = s.sess.replayRead(ba, nil, nil, nil, b)
				} else {
					okReplay = s.sess.replay(ba, nil, shm, b, nil)
				}
				_ = cV.Close()
				if okReplay {
					return homun.WithFailureID("viewer_dst:replay_oob_accepted", fmt.Errorf("replay accepted bad batch offset=%d len=%d read=%v", b.Offset, b.Length, b.Read))
				}
			}
			continue
		}
		s.sess.dispatchMessage(a, msg)
	}
	return nil
}

func (s *viewerDSTSUT) pumpControlBytes(data []byte, chunkSize int) error {
	s.mu.Lock()
	lc := s.launcherC
	vlc := s.viewerLC
	s.mu.Unlock()
	if lc == nil || vlc == nil {
		return nil
	}
	writeDone := make(chan struct{})
	recvDone := make(chan struct{})
	s.wg.Go(func() {
		defer close(writeDone)
		_ = lc.SetWriteDeadline(time.Now().Add(300 * time.Millisecond))
		_ = writeChunked(lc, data, chunkSize)
	})
	s.wg.Go(func() {
		defer close(recvDone)
		_ = vlc.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
		var tmp [512]byte
		for {
			n, err := vlc.Read(tmp[:])
			if n > 0 {
				s.mu.Lock()
				s.ctrlBuf = append(s.ctrlBuf, tmp[:n]...)
				for {
					idx := bytes.IndexByte(s.ctrlBuf, '\n')
					if idx < 0 {
						break
					}
					line := slices.Clone(s.ctrlBuf[:idx])
					s.ctrlBuf = s.ctrlBuf[idx+1:]
					s.mu.Unlock()
					if len(line) > 0 {
						if c, perr := parseCommand(line, s.sess.opts.debug); perr == nil {
							s.sess.command(c)
							s.mu.Lock()
							s.seenCtrl++
							s.mu.Unlock()
						}
					}
					s.mu.Lock()
				}
				s.mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	})
	s.net.Pump(max(800, len(data)*24), 10*time.Millisecond, func() bool {
		select {
		case <-recvDone:
			select {
			case <-writeDone:
				return true
			default:
			}
		default:
		}
		return false
	})
	<-writeDone
	<-recvDone
	return nil
}

func TestViewerTransportProtocolDSTHomun(t *testing.T) {
	cfg := stateful.Config[*viewerDSTSUT, viewerDSTModel]{
		MaxSteps: 20,
		Init: func(t *homun.T) (*viewerDSTSUT, viewerDSTModel) {
			segSize := t.Draw("seg_size", gen.OneOf(1, 3, 7, 13, 64, 0))
			debug := t.Draw("debug", gen.Bool())
			s, err := newViewerDSTSUT(segSize, debug)
			if err != nil {
				panic(err)
			}
			return s, viewerDSTModel{}
		},
		CloseSUT: func(s *viewerDSTSUT) { s.close() },
		CheckInvariant: func(s *viewerDSTSUT, m viewerDSTModel) error {
			s.sess.mu.Lock()
			cur := s.sess.cur
			appsLen := len(s.sess.apps)
			winOps := slices.Clone(s.sess.req.winOps)
			s.sess.mu.Unlock()

			if m.hasApp {
				if cur == nil || cur.pid != m.activePID {
					return homun.WithFailureID("viewer_dst:active_pid_mismatch", fmt.Errorf("cur=%v want pid=%d", cur, m.activePID))
				}
				if appsLen != 1 {
					return homun.WithFailureID("viewer_dst:apps_leak", fmt.Errorf("appsLen=%d want 1", appsLen))
				}
				for _, op := range winOps {
					if op.app != cur {
						return homun.WithFailureID("viewer_dst:stale_winop", fmt.Errorf("stale winOp from pid %d while cur is %d", op.app.pid, cur.pid))
					}
				}
			} else if cur != nil || appsLen != 0 {
				return homun.WithFailureID("viewer_dst:ghost_app", fmt.Errorf("cur=%v appsLen=%d when disconnected", cur, appsLen))
			}

			s.sess.events.mu.Lock()
			rawEvents := slices.Clone(s.evBuf.Bytes())
			s.sess.events.mu.Unlock()
			if len(rawEvents) > 0 {
				if rawEvents[len(rawEvents)-1] != '\n' {
					return homun.WithFailureID("viewer_dst:event_partial_line", errors.New("event log missing trailing newline"))
				}
				for line := range strings.SplitSeq(strings.TrimSuffix(string(rawEvents), "\n"), "\n") {
					var obj map[string]any
					if err := json.Unmarshal([]byte(line), &obj); err != nil {
						return homun.WithFailureID("viewer_dst:event_corrupt", fmt.Errorf("bad event %q: %w", line, err))
					}
				}
			}
			return nil
		},
		AfterStep: func(t *homun.T, s *viewerDSTSUT, _ viewerDSTModel) {
			s.net.AttachTrace(t, "ggviewer Transport DST")
			s.mu.Lock()
			frag, coal, bad, half, rst, reconn, ctrl := s.seenFrag, s.seenCoal, s.seenBadFrame, s.seenHalfClos, s.seenReset, s.seenReconn, s.seenCtrl
			s.mu.Unlock()
			t.Cover("dst:seen_frag", 5, frag)
			t.Cover("dst:seen_coal", 5, coal)
			t.Cover("dst:seen_bad_frame", 5, bad)
			t.Cover("dst:seen_half_close", 5, half)
			t.Cover("dst:seen_reset", 5, rst)
			t.Cover("dst:seen_reconnect", 5, reconn)
			t.Cover("dst:seen_ctrl", 5, ctrl > 0)
		},
		Actions: []stateful.ActionSpec[*viewerDSTSUT, viewerDSTModel]{
			stateful.NoArgRuleErr("connect_or_reconnect", 3,
				func(s *viewerDSTSUT) (int, error) {
					return s.connectApp()
				},
				func(m *viewerDSTModel, pid int, err error) error {
					if err != nil {
						return err
					}
					m.hasApp = true
					m.activePID = pid
					m.closed = false
					m.winOpCount = 0
					return nil
				},
			),
			stateful.StaticRuleErr("send_fragmented_app_msg", 4,
				homun.Custom(func(src *homun.Source) appMsgArgs {
					chunk := src.Draw(gen.OneOf(1, 2, 3, 5, 0))
					kind := src.Draw(gen.IntRange(0, 6))
					var msg remote.Message
					switch kind {
					case 0:
						msg = &remote.SetSize{WindowID: 1, Width: src.Draw(gen.FloatRange[float64](1, 3840)), Height: src.Draw(gen.FloatRange[float64](1, 2160))}
					case 1:
						msg = &remote.SetTitle{WindowID: 1, Title: src.Draw(gen.StringUTF8(0, 24))}
					case 2:
						msg = &remote.SetPosition{WindowID: 1, X: src.Draw(gen.FloatRange[float64](-1000, 1000)), Y: src.Draw(gen.FloatRange[float64](-1000, 1000))}
					case 3:
						msg = &remote.SetColorMode{Mode: uint8(src.Draw(gen.IntRange(0, 2)))}
					case 4:
						msg = &remote.SetMenu{Items: []remote.MenuItem{{Title: "File", ID: 1, Enabled: true}}}
					case 5:
						msg = &remote.UpdateMenuItem{ID: 1, SetEnabled: true, Enabled: src.Draw(gen.Bool())}
					default:
						msg = &remote.Closed{WindowID: 1}
					}
					return appMsgArgs{msg: msg, chunk: chunk}
				}),
				func(s *viewerDSTSUT, args appMsgArgs) (struct{}, error) {
					frame := remote.EncodeVersion(args.msg, remote.Version)
					if err := s.pumpAppBytes(frame, args.chunk, 1, false); err != nil {
						return struct{}{}, err
					}
					s.mu.Lock()
					s.seenWinOps++
					s.mu.Unlock()
					return struct{}{}, nil
				},
				func(m *viewerDSTModel, _ appMsgArgs, _ struct{}, err error) error {
					if err != nil {
						return err
					}
					m.winOpCount++
					return nil
				},
				stateful.WithPre(func(m viewerDSTModel, _ appMsgArgs) bool { return m.hasApp }),
			),
			stateful.NoArgRuleErr("send_coalesced_resize_and_ops", 2,
				func(s *viewerDSTSUT) (struct{}, error) {
					var burst []byte
					for i := range 5 {
						burst = append(burst, remote.EncodeVersion(&remote.SetSize{WindowID: 1, Width: float64(200 + i*100), Height: float64(150 + i*50)}, remote.Version)...)
					}
					burst = append(burst, remote.EncodeVersion(&remote.SetTitle{WindowID: 1, Title: "after-burst"}, remote.Version)...)
					s.mu.Lock()
					s.seenCoal = true
					s.mu.Unlock()
					if err := s.pumpAppBytes(burst, 0, 6, false); err != nil {
						return struct{}{}, err
					}
					s.mu.Lock()
					s.seenWinOps += 6
					s.mu.Unlock()
					return struct{}{}, nil
				},
				func(m *viewerDSTModel, _ struct{}, err error) error {
					if err != nil {
						return err
					}
					m.winOpCount += 6
					return nil
				},
				stateful.WithNoArgPre(func(m viewerDSTModel) bool { return m.hasApp }),
			),
			stateful.StaticRuleErr("inject_bad_frame", 2,
				homun.Custom(func(src *homun.Source) []byte {
					switch src.Draw(gen.IntRange(0, 4)) {
					case 0:
						return buildRawFrame(0, nil)
					case 1:
						return buildRawFrame(remote.MaxFrameSize+1, []byte{0x01})
					case 2:
						return buildRawFrame(0xffffffff, []byte{0x01})
					case 3:
						return buildRawFrame(1, []byte{0xff})
					default:
						return buildRawFrame(2, []byte{1, 0})
					}
				}),
				func(s *viewerDSTSUT, raw []byte) (struct{}, error) {
					return struct{}{}, s.pumpAppBytes(raw, 1, 1, true)
				},
				func(m *viewerDSTModel, _ []byte, _ struct{}, err error) error {
					if err != nil {
						return err
					}
					m.hasApp = false
					m.activePID = 0
					m.closed = true
					return nil
				},
				stateful.WithPre(func(m viewerDSTModel, _ []byte) bool { return m.hasApp }),
			),
			stateful.StaticRuleErr("send_launcher_control_burst", 2,
				homun.Custom(func(src *homun.Source) ctrlBurstArgs {
					chunk := src.Draw(gen.OneOf(1, 5, 0))
					lines := []string{
						`{"type":"building"}`,
						`not-json`,
						`{"type":"debug-window","action":"resize","width":640,"height":480}`,
						`{"type":"debug-input","input":{"kind":2,"x":10,"y":20,"pressed":true}}`,
						`{"type":"clear"}`,
					}
					return ctrlBurstArgs{payload: strings.Join(lines, "\n") + "\n", chunk: chunk}
				}),
				func(s *viewerDSTSUT, args ctrlBurstArgs) (struct{}, error) {
					return struct{}{}, s.pumpControlBytes([]byte(args.payload), args.chunk)
				},
				func(m *viewerDSTModel, _ ctrlBurstArgs, _ struct{}, err error) error {
					if err != nil {
						return err
					}
					m.ctrlCount++
					return nil
				},
			),
			stateful.NoArgRuleErr("half_close_app", 2,
				func(s *viewerDSTSUT) (struct{}, error) {
					s.mu.Lock()
					cli := s.appConn
					srv := s.appServerEnd
					fr := s.appFR
					s.seenHalfClos = true
					s.mu.Unlock()
					if cli == nil || srv == nil || fr == nil {
						return struct{}{}, nil
					}
					done := make(chan error, 1)
					s.wg.Go(func() {
						_ = srv.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
						_, err := fr.recv(remote.Version, remote.MaxFrameSize)
						done <- err
					})
					_ = cli.CloseWrite()
					s.net.Pump(200, 10*time.Millisecond, func() bool { return len(done) > 0 })
					err := <-done
					if err == nil {
						return struct{}{}, homun.WithFailureID("viewer_dst:half_close_no_eof", errors.New("expected EOF after CloseWrite"))
					}
					s.disconnectApp()
					s.net.DeliverAll(100)
					return struct{}{}, nil
				},
				func(m *viewerDSTModel, _ struct{}, err error) error {
					if err != nil {
						return err
					}
					m.hasApp = false
					m.activePID = 0
					m.closed = true
					return nil
				},
				stateful.WithNoArgPre(func(m viewerDSTModel) bool { return m.hasApp }),
			),
			stateful.NoArgRuleErr("reset_app_conn", 2,
				func(s *viewerDSTSUT) (struct{}, error) {
					s.mu.Lock()
					cli := s.appConn
					s.seenReset = true
					s.mu.Unlock()
					if cli != nil {
						s.tr.ResetConn(cli.ID())
						s.net.DeliverAll(100)
					}
					s.disconnectApp()
					s.net.DeliverAll(100)
					return struct{}{}, nil
				},
				func(m *viewerDSTModel, _ struct{}, err error) error {
					if err != nil {
						return err
					}
					m.hasApp = false
					m.activePID = 0
					m.closed = true
					return nil
				},
				stateful.WithNoArgPre(func(m viewerDSTModel) bool { return m.hasApp }),
			),
			stateful.NoArgRule("stale_app_request_dropped", 1,
				func(s *viewerDSTSUT) struct{} {
					stale := &app{pid: 99999}
					s.sess.request(stale, &remote.SetTitle{WindowID: 1, Title: "stale-evil"})
					s.sess.noteClosed(stale)
					s.sess.notePresented(stale)
					return struct{}{}
				},
				func(_ *viewerDSTModel, _ struct{}) error { return nil },
				stateful.WithNoArgPre(func(m viewerDSTModel) bool { return m.hasApp }),
			),
			stateful.StaticRuleErr("send_bad_replay_batch", 2,
				homun.Custom(func(src *homun.Source) *remote.Batch {
					switch src.Draw(gen.IntRange(0, 3)) {
					case 0:
						return &remote.Batch{Seq: 10, Offset: math.MaxInt64, Length: 1}
					case 1:
						return &remote.Batch{Seq: 11, Offset: -1, Length: 4}
					case 2:
						return &remote.Batch{Seq: 13, Offset: 1024, Length: 16}
					default:
						return &remote.Batch{Seq: 12, Read: &remote.ReadRequest{
							Image:   1,
							Regions: []image.Rectangle{image.Rect(0, 0, 1<<30, 1<<30)},
						}}
					}
				}),
				func(s *viewerDSTSUT, b *remote.Batch) (struct{}, error) {
					frame := remote.EncodeVersion(b, remote.Version)
					// ggwd/remote rejects negative or overflowing offset/length at wire decode time.
					expectDecodeErr := b.Offset < 0 || b.Length < 0 || b.Offset > math.MaxInt64-b.Length
					if err := s.pumpAppBytes(frame, 3, 1, expectDecodeErr); err != nil {
						return struct{}{}, err
					}
					return struct{}{}, nil
				},
				func(m *viewerDSTModel, b *remote.Batch, _ struct{}, err error) error {
					if err != nil {
						return err
					}
					if b.Offset < 0 || b.Length < 0 || b.Offset > math.MaxInt64-b.Length {
						m.hasApp = false
						m.activePID = 0
						m.closed = true
					}
					return nil
				},
				stateful.WithPre(func(m viewerDSTModel, _ *remote.Batch) bool { return m.hasApp }),
			),
		},
	}

	homun.Check(t, func(t *homun.T) {
		homun.SyncTest(t, stateful.Property(cfg))
	}, homun.WithPropID("viewer_transport_dst"), homun.WithChecks(30))
}

// --- 5. Real Unix Socket Handshake & Read Protocol (conn.go) ---

func TestViewerRealUnixWireHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		v := newSession(options{}, &events{w: io.Discard})
		v.info = []byte("fake-driver-info")
		defer v.quit()

		caseKind := t.Draw("case", gen.IntRange(0, 5))
		chunk := t.Draw("chunk", gen.OneOf(1, 3, 0))
		t.CoverOneOf("unix:case", 5, fmt.Sprintf("c%d", caseKind), "c0", "c1", "c2", "c3", "c4", "c5")

		cViewer, cApp := homunUnixPair(t.TB())
		done := make(chan struct {
			a   *app
			err error
		}, 1)
		go func() {
			a, err := v.handshake(cViewer)
			done <- struct {
				a   *app
				err error
			}{a, err}
		}()

		appConn := remote.NewConn(cApp)
		if _, err := appConn.Receive(); err != nil {
			t.Fatal(homun.WithFailureID("viewer_dst:unix_welcome_err", err))
		}

		switch caseKind {
		case 0:
			_ = writeChunked(cApp, remote.EncodeVersion(&remote.Hello{Version: remote.Version, PID: 1234}, remote.Version), chunk)
			if _, err := appConn.Receive(); err != nil {
				t.Fatal(err)
			}
			if _, err := appConn.Receive(); err != nil {
				t.Fatal(err)
			}
			o := placeholder
			o.WindowID = 0
			_ = writeChunked(cApp, remote.EncodeVersion(&o, remote.Version), chunk)
			res := <-done
			if res.err != nil {
				t.Fatal(homun.WithFailureID("viewer_dst:unix_valid_handshake_err", res.err))
			}
			if res.a.opts.WindowID != 1 {
				t.Fatal(homun.WithFailureID("viewer_dst:unix_wid_not_normalized", fmt.Errorf("got WindowID=%d want 1", res.a.opts.WindowID)))
			}
			v.attach(res.a, false)
			var payload []byte
			payload = append(payload, remote.EncodeVersion(&remote.SetSize{WindowID: 1, Width: 500, Height: 400}, remote.Version)...)
			payload = append(payload, remote.EncodeVersion(&remote.SetTitle{WindowID: 1, Title: "ok"}, remote.Version)...)
			payload = append(payload, buildRawFrame(remote.MaxFrameSize+1, []byte{1})...)
			_ = writeChunked(cApp, payload, chunk)
			deadline := time.Now().Add(time.Second)
			for {
				v.mu.Lock()
				n := len(v.apps)
				v.mu.Unlock()
				if n == 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal(homun.WithFailureID("viewer_dst:unix_corrupt_not_detached", errors.New("app stayed attached after oversized frame")))
				}
				time.Sleep(2 * time.Millisecond)
			}
		case 1:
			badVer := t.Draw("bad_ver", gen.Excluding[uint16](0, math.MaxUint16, remote.Version))
			_ = writeChunked(cApp, remote.EncodeVersion(&remote.Hello{Version: badVer, PID: 12}, remote.Version), chunk)
			if res := <-done; res.err == nil {
				t.Fatal(homun.WithFailureID("viewer_dst:unix_bad_version_accepted", fmt.Errorf("accepted version %d", badVer)))
			}
		case 2:
			_ = writeChunked(cApp, remote.EncodeVersion(&remote.Idle{}, remote.Version), chunk)
			if res := <-done; res.err == nil {
				t.Fatal(homun.WithFailureID("viewer_dst:unix_wrong_hello_accepted", errors.New("accepted Idle before Hello")))
			}
		case 3:
			bad := t.Draw("bad_frame", gen.OneOfGen(
				gen.Const(buildRawFrame(remote.MaxFrameSize+1, []byte{1})),
				gen.Const(buildRawFrame(0xffffffff, []byte{1})),
				gen.Const(buildRawFrame(0, nil)),
				gen.Const(buildRawFrame(1, []byte{0xfe})),
			))
			_ = writeChunked(cApp, bad, chunk)
			if res := <-done; res.err == nil {
				t.Fatal(homun.WithFailureID("viewer_dst:unix_corrupt_hello_accepted", errors.New("accepted corrupt frame during handshake")))
			}
		case 4:
			_ = writeChunked(cApp, remote.EncodeVersion(&remote.Hello{Version: remote.Version, PID: 7}, remote.Version), chunk)
			_, _ = appConn.Receive()
			_, _ = appConn.Receive()
			_ = writeChunked(cApp, remote.EncodeVersion(&remote.SetTitle{WindowID: 1, Title: "too-early"}, remote.Version), chunk)
			if res := <-done; res.err == nil {
				t.Fatal(homun.WithFailureID("viewer_dst:unix_wrong_open_accepted", errors.New("accepted SetTitle before OpenWindow")))
			}
		case 5:
			frame := remote.EncodeVersion(&remote.Hello{Version: remote.Version, PID: 9}, remote.Version)
			cut := t.Draw("cut", gen.IntRange(0, len(frame)-1))
			_, _ = cApp.Write(frame[:cut])
			_ = cApp.Close()
			if res := <-done; res.err == nil {
				t.Fatal(homun.WithFailureID("viewer_dst:unix_trunc_hello_accepted", errors.New("accepted truncated Hello")))
			}
		}
	}, homun.WithPropID("viewer_real_unix_wire"), homun.WithChecks(48))
}

// --- 6. State Persistence (state.go) & Window Options (options.go) ---

func checkStateRoundTrip(t *homun.T, dir, project string, g geometry, corrupt []byte) {
	p := statePath(dir, project)
	wantDir := filepath.Join(dir, "ggui", "ggviewer")
	if filepath.Dir(p) != wantDir {
		t.Fatal(homun.WithFailureID("viewer_dst:state_path_escape", fmt.Errorf("statePath(%q) = %q outside %q", project, p, wantDir)))
	}
	base := filepath.Base(p)
	if !strings.HasSuffix(base, ".json") || len(base) > 40+1+16+len(".json") {
		t.Fatal(homun.WithFailureID("viewer_dst:state_path_len", fmt.Errorf("unexpected state basename %q", base)))
	}

	if err := saveState(p, project, g); err != nil {
		t.Fatal(homun.WithFailureID("viewer_dst:state_save_err", err))
	}
	loaded, ok := loadState(p, project)
	if g.valid() {
		t.CoverBool("state:valid_geom", 10, 10, true)
		if !ok || loaded != g {
			t.Fatal(homun.WithFailureID("viewer_dst:state_roundtrip_mismatch", fmt.Errorf("loaded (%+v, %t) want (%+v, true)", loaded, ok, g)))
		}
	} else {
		t.CoverBool("state:valid_geom", 10, 10, false)
		if ok {
			t.Fatal(homun.WithFailureID("viewer_dst:state_invalid_loaded", fmt.Errorf("invalid geometry loaded: %+v", loaded)))
		}
	}
	if _, ok := loadState(p, project+"\x00other"); ok {
		t.Fatal(homun.WithFailureID("viewer_dst:state_wrong_project_loaded", errors.New("loaded state for wrong project")))
	}
	if err := os.WriteFile(p, corrupt, 0o644); err == nil {
		if got, ok := loadState(p, project); ok && !got.valid() {
			t.Fatal(homun.WithFailureID("viewer_dst:state_corrupt_loaded", fmt.Errorf("corrupt file loaded invalid geom: %+v", got)))
		}
	}
	entries, err := os.ReadDir(wantDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != base {
			t.Fatal(homun.WithFailureID("viewer_dst:state_tmp_leak", fmt.Errorf("leftover temp file %q", e.Name())))
		}
	}
}

func drawOpenWindow(t *homun.T, prefix string) remote.OpenWindow {
	return remote.OpenWindow{
		WindowID:         1,
		Title:            t.Draw(prefix+"_title", gen.StringUTF8(0, 16)),
		Width:            t.Draw(prefix+"_w", gen.OneOfGen(gen.Const(0.0), gen.Const(-1.0), gen.FloatRange[float64](1, 2000))),
		Height:           t.Draw(prefix+"_h", gen.OneOfGen(gen.Const(0.0), gen.Const(-1.0), gen.FloatRange[float64](1, 2000))),
		PositionSet:      t.Draw(prefix+"_posset", gen.Bool()),
		X:                t.Draw(prefix+"_x", gen.FloatRange[float64](-1000, 1000)),
		Y:                t.Draw(prefix+"_y", gen.FloatRange[float64](-1000, 1000)),
		Resizable:        t.Draw(prefix+"_res", gen.Bool()),
		MinWidth:         t.Draw(prefix+"_minw", gen.OneOfGen(gen.Const(-1.0), gen.Const(0.0), gen.FloatRange[float64](1, 500))),
		MinHeight:        t.Draw(prefix+"_minh", gen.OneOfGen(gen.Const(-1.0), gen.Const(0.0), gen.FloatRange[float64](1, 500))),
		MaxWidth:         t.Draw(prefix+"_maxw", gen.OneOfGen(gen.Const(-1.0), gen.Const(0.0), gen.FloatRange[float64](1, 2000))),
		MaxHeight:        t.Draw(prefix+"_maxh", gen.OneOfGen(gen.Const(-1.0), gen.Const(0.0), gen.FloatRange[float64](1, 2000))),
		Decorated:        t.Draw(prefix+"_dec", gen.Bool()),
		Floating:         t.Draw(prefix+"_flt", gen.Bool()),
		Hidden:           t.Draw(prefix+"_hid", gen.Bool()),
		Maximized:        t.Draw(prefix+"_max", gen.Bool()),
		MousePassthrough: t.Draw(prefix+"_mp", gen.Bool()),
		TitlebarHidden:   t.Draw(prefix+"_tbh", gen.Bool()),
		TrafficLightsSet: t.Draw(prefix+"_tls", gen.Bool()),
		TrafficLightsX:   t.Draw(prefix+"_tlx", gen.FloatRange[float64](0, 100)),
		TrafficLightsY:   t.Draw(prefix+"_tly", gen.FloatRange[float64](0, 100)),
	}
}

func TestViewerStateAndOptionsHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		dir := t.TempDir()
		proj := t.Draw("project", gen.OneOfGen(
			gen.Const(""),
			gen.Const("/"),
			gen.Const(".."),
			gen.Const("../etc/passwd"),
			gen.Const(`C:\proj:name*?`),
			gen.StringUTF8(0, 80),
		))
		g := geometry{
			X:       t.Draw("gx", gen.OneOfGen(gen.Const(0.0), gen.Const(-50.5), gen.FloatRange[float64](-1000, 1000))),
			Y:       t.Draw("gy", gen.OneOfGen(gen.Const(0.0), gen.Const(20.5), gen.FloatRange[float64](-1000, 1000))),
			Width:   t.Draw("gw", gen.OneOfGen(gen.Const(0.0), gen.Const(-10.0), gen.Const(1.0), gen.FloatRange[float64](1, 4000))),
			Height:  t.Draw("gh", gen.OneOfGen(gen.Const(0.0), gen.Const(-10.0), gen.Const(1.0), gen.FloatRange[float64](1, 4000))),
			Monitor: t.Draw("gmon", gen.StringUTF8(0, 16)),
		}
		corrupt := t.Draw("corrupt", gen.Bytes(0, 64))
		checkStateRoundTrip(t, dir, proj, g, corrupt)

		prev := drawOpenWindow(t, "prev")
		next := drawOpenWindow(t, "next")
		restored := t.Draw("restored", gen.Bool())
		var fw fakeWindow
		planOptions(&prev, &next, prev.Title, restored).apply(&fw)
		calls := fw.reset()
		limitIdx, sizeIdx, decIdx, tbIdx := -1, -1, -1, -1
		for i, c := range calls {
			switch {
			case strings.HasPrefix(c, "limits "):
				limitIdx = i
			case strings.HasPrefix(c, "size "):
				sizeIdx = i
			case strings.HasPrefix(c, "decorated "):
				decIdx = i
			case strings.HasPrefix(c, "titlebar-hidden "):
				tbIdx = i
			}
		}
		if limitIdx >= 0 && sizeIdx >= 0 && limitIdx > sizeIdx {
			t.Fatal(homun.WithFailureID("viewer_dst:options_size_before_limits", fmt.Errorf("calls=%q", calls)))
		}
		if decIdx >= 0 && tbIdx >= 0 && decIdx > tbIdx {
			t.Fatal(homun.WithFailureID("viewer_dst:options_titlebar_before_decorated", fmt.Errorf("calls=%q", calls)))
		}
		planOptions(&next, &next, next.Title, false).apply(&fw)
		if again := fw.reset(); !reflect.DeepEqual(again, []string(nil)) {
			t.Fatal(homun.WithFailureID("viewer_dst:options_not_idempotent", fmt.Errorf("second apply emitted %q", again)))
		}
	}, homun.WithPropID("viewer_state_files"), homun.WithChecks(35))
}

func FuzzViewerStateHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		dir := t.TempDir()
		proj := t.Draw("project", gen.StringUTF8(0, 80))
		g := geometry{
			X:       t.Draw("gx", gen.FloatRange[float64](-1000, 1000)),
			Y:       t.Draw("gy", gen.FloatRange[float64](-1000, 1000)),
			Width:   t.Draw("gw", gen.FloatRange[float64](-10, 4000)),
			Height:  t.Draw("gh", gen.FloatRange[float64](-10, 4000)),
			Monitor: t.Draw("gmon", gen.StringUTF8(0, 16)),
		}
		corrupt := t.Draw("corrupt", gen.Bytes(0, 64))
		checkStateRoundTrip(t, dir, proj, g, corrupt)
	}, homun.WithPropID("viewer_state_files"))
}

// --- 7. Overlay Rendering Bounds (overlay.go) ---

func checkOverlay(t *homun.T, kind overlayKind, status, output string, w, h int, scale float64, scroll int) {
	cleaned := cleanText(output)
	if !utf8.ValidString(cleaned) {
		t.Fatal(homun.WithFailureID("viewer_dst:overlay_invalid_utf8", fmt.Errorf("cleanText produced invalid UTF-8: %q", cleaned)))
	}
	lines := wrapText(cleaned, 12)
	for _, l := range lines {
		if utf8.RuneCountInString(l) > 12 {
			t.Fatal(homun.WithFailureID("viewer_dst:overlay_wrap_overflow", fmt.Errorf("wrapped line too long: %q", l)))
		}
	}
	o := &overlay{kind: kind, status: status, output: output, scroll: scroll}
	img, layout := o.render(w, h, scale)
	t.CoverBool("overlay:rendered", 10, 10, img != nil)
	if img != nil && (kind == overlayBuildFailed || kind == overlayAppExited) {
		if layout.rows < 0 || layout.lines < 0 || layout.rows > layout.lines {
			t.Fatal(homun.WithFailureID("viewer_dst:overlay_bad_rows", fmt.Errorf("layout=%+v", layout)))
		}
		if o.scroll < 0 || (layout.lines > 0 && o.scroll > layout.lines-layout.rows) {
			t.Fatal(homun.WithFailureID("viewer_dst:overlay_scroll_unclamped", fmt.Errorf("scroll=%d layout=%+v", o.scroll, layout)))
		}
	}
}

func TestViewerOverlayHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		kind := overlayKind(t.Draw("kind", gen.IntRange(0, 3)))
		status := t.Draw("status", gen.StringUTF8(0, 24))
		output := t.Draw("output", gen.OneOfGen(
			gen.StringUTF8(0, 120),
			gen.Const("\x1b[31merr\x1b[0m\r\n\tline\x00\xff"),
		))
		w := t.Draw("w", gen.OneOfGen(gen.Const(0), gen.Const(-10), gen.Const(1), gen.Const(40), gen.IntRange(120, 1200)))
		h := t.Draw("h", gen.OneOfGen(gen.Const(0), gen.Const(-10), gen.Const(1), gen.Const(40), gen.IntRange(120, 900)))
		scale := t.Draw("scale", gen.OneOf(0.0, -1.0, 1.0, 2.0, math.NaN(), math.Inf(1), 1e9))
		scroll := t.Draw("scroll", gen.OneOf(-5, 0, 10000))
		checkOverlay(t, kind, status, output, w, h, scale, scroll)
	}, homun.WithPropID("viewer_overlay_text"), homun.WithChecks(80))
}

func FuzzViewerOverlayHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		kind := overlayKind(t.Draw("kind", gen.IntRange(0, 3)))
		status := t.Draw("status", gen.StringUTF8(0, 24))
		output := t.Draw("output", gen.StringUTF8(0, 120))
		w := t.Draw("w", gen.IntRange(0, 1200))
		h := t.Draw("h", gen.IntRange(0, 900))
		scale := t.Draw("scale", gen.OneOf(0.0, 1.0, 2.0))
		scroll := t.Draw("scroll", gen.IntRange(-5, 1000))
		checkOverlay(t, kind, status, output, w, h, scale, scroll)
	}, homun.WithPropID("viewer_overlay_text"))
}

// --- 8. Permanent Shrunk Replay & Regression Tests ---

func TestViewerReplaySliceOverflowRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:6a4ce3b1:4:742e1fbd4b2bf97d:00030100", func(t *homun.T) {
		shm, offset, length := drawReplaySliceInputs(t)
		_ = t.Draw("n_reg", gen.IntRange(0, 3))
		checkReplaySliceBounds(t, shm, offset, length)
	}, homun.WithPropID("viewer_replay_bounds"))
}

func TestViewerReplayReadOverflowRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:03c1d444:2:1ee9b7b0f41fd156:0101", func(t *homun.T) {
		regions := drawReplayRegions(t)
		checkReplayReadBounds(t, regions)
	}, homun.WithPropID("viewer_replay_read_bounds"))
}

func TestViewerControlResizeNaNRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:0b3f3f12:2:86e1224ae73b3d16:0000", func(t *homun.T) {
		w := t.Draw("w", gen.OneOf(math.NaN(), math.Inf(1), math.Inf(-1), 0.0, 0.5, -10.0, 100.0))
		h := t.Draw("h", gen.OneOf(math.NaN(), math.Inf(1), math.Inf(-1), 0.0, 0.5, -10.0, 100.0))
		c := command{Type: cmdDebugWindow, Action: "resize", Width: w, Height: h}
		if err := c.checkWindowAction(); err == nil {
			t.Fatal(homun.WithFailureID("viewer_dst:control_nonfinite_resize_accepted", fmt.Errorf("accepted %vx%v", w, h)))
		}
	}, homun.WithPropID("viewer_control_resize_bounds"))
}

func TestViewerWinOpsReopenRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:b0a66940:10:d70209f740819f46:02000000010001000000", func(t *homun.T) {
		cur := &app{pid: 42}
		other := &app{pid: 99}
		n := t.Draw("n_ops", gen.IntRange(1, 12))
		var ops []winReq
		for i := range n {
			wid := t.Draw(fmt.Sprintf("wid_%d", i), gen.OneOf(uint32(0), uint32(1), uint32(7)))
			owner := cur
			if t.Draw(fmt.Sprintf("stale_%d", i), gen.BoolP(0.2)) {
				owner = other
			}
			kind := t.Draw(fmt.Sprintf("kind_%d", i), gen.IntRange(0, 2))
			switch kind {
			case 0:
				ops = append(ops, winReq{app: owner, msg: &remote.OpenWindow{WindowID: wid, Title: "w", Width: 200, Height: 100}})
			case 1:
				ops = append(ops, winReq{app: owner, msg: &remote.CloseWindow{WindowID: wid}})
			default:
				ops = append(ops, winReq{app: owner, msg: &remote.UpdateWindow{WindowID: wid, Options: remote.OpenWindow{WindowID: wid, Title: "u"}}})
			}
		}
		v := newSession(options{}, &events{w: io.Discard})
		v.pumpWinOps(cur, ops)
		if _, closed := v.closedIDs[1]; closed {
			t.Fatal(homun.WithFailureID("viewer_dst:winops_reopen_elided", errors.New("window 1 remained in closedIDs after reopen")))
		}
	}, homun.WithPropID("viewer_winops_model"))
}

func TestViewerRegressionsDeterministic(t *testing.T) {
	t.Run("allocReadBuffers rejects 16384x16384 and negative maxBytes", func(t *testing.T) {
		if _, err := allocReadBuffers([]image.Rectangle{image.Rect(0, 0, 16384, 16384)}, remote.MaxFrameSize-64); err == nil {
			t.Fatal("allocReadBuffers accepted 1 GiB region")
		}
		if _, err := allocReadBuffers([]image.Rectangle{image.Rect(0, 0, 1, 1)}, -1); err == nil {
			t.Fatal("allocReadBuffers accepted negative maxBytes")
		}
		if _, err := allocReadBuffers([]image.Rectangle{{}, {}, {}}, 8); err == nil {
			t.Fatal("allocReadBuffers accepted empty-region count amplification past maxBytes")
		}
	})

	t.Run("elideWinOps preserves surviving OpenWindow on Open-Close-Open", func(t *testing.T) {
		cur := &app{pid: 1}
		ops := []winReq{
			{app: cur, msg: &remote.OpenWindow{WindowID: 7, Title: "first"}},
			{app: cur, msg: &remote.CloseWindow{WindowID: 7}},
			{app: cur, msg: &remote.OpenWindow{WindowID: 7, Title: "second"}},
		}
		skip, elidedClosed := elideWinOps(map[uint32]*viewerWindow{}, cur, ops)
		if !reflect.DeepEqual(skip, []bool{true, true, false}) {
			t.Fatalf("skip = %v, want [true true false]", skip)
		}
		if len(elidedClosed) != 0 {
			t.Fatalf("elidedClosed = %v, want empty", elidedClosed)
		}
	})

	t.Run("overlay.render clamps NaN, Inf, and huge scale", func(t *testing.T) {
		for _, sc := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e9, 1e-12} {
			o := &overlay{kind: overlayBuilding}
			img, _ := o.render(400, 300, sc)
			if img == nil {
				t.Fatalf("overlay.render(building, scale=%v) returned nil", sc)
			}
			o2 := &overlay{kind: overlayBuildFailed, output: "boom"}
			img2, _ := o2.render(400, 300, sc)
			if img2 == nil {
				t.Fatalf("overlay.render(build-failed, scale=%v) returned nil", sc)
			}
		}
	})

	t.Run("attach after quit closes conn without leaking into v.apps", func(t *testing.T) {
		v := newSession(options{}, &events{w: io.Discard})
		v.quit()
		cViewer, cApp := homunUnixPair(t)
		a := &app{pid: 333, conn: remote.NewConn(cViewer), opts: placeholder}
		v.attach(a, true)
		v.mu.Lock()
		nApps := len(v.apps)
		cur := v.cur
		v.mu.Unlock()
		if nApps != 0 || cur != nil {
			t.Fatalf("attach after quit left apps=%d cur=%v", nApps, cur)
		}
		_ = cApp.SetReadDeadline(time.Now().Add(time.Second))
		buf := make([]byte, 8)
		if _, err := cApp.Read(buf); err == nil {
			t.Fatal("expected peer socket to be closed after attach-after-quit")
		}
	})
}
