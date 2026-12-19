//go:build !(js && wasm)

package devstate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

type fakeStream struct {
	mu       sync.Mutex
	rBuf     []byte
	rEOF     bool
	rErr     error
	rChunk   int
	wBuf     bytes.Buffer
	wErr     error
	wChunk   int
	closeErr error
	closed   bool
	deadline time.Time
	wake     chan struct{}
}

func newFakeStream() *fakeStream {
	return &fakeStream{wake: make(chan struct{})}
}

func (f *fakeStream) signalLocked() {
	close(f.wake)
	f.wake = make(chan struct{})
}

func (f *fakeStream) pushRead(p []byte) {
	f.mu.Lock()
	f.rBuf = append(f.rBuf, p...)
	f.signalLocked()
	f.mu.Unlock()
}

func (f *fakeStream) halfCloseRead() {
	f.mu.Lock()
	f.rEOF = true
	f.signalLocked()
	f.mu.Unlock()
}

func (f *fakeStream) setReadErr(err error) {
	f.mu.Lock()
	f.rErr = err
	f.signalLocked()
	f.mu.Unlock()
}

func (f *fakeStream) setWriteErr(err error) {
	f.mu.Lock()
	f.wErr = err
	f.mu.Unlock()
}

func (f *fakeStream) Read(p []byte) (int, error) {
	for {
		f.mu.Lock()
		if f.closed {
			f.mu.Unlock()
			return 0, io.ErrClosedPipe
		}
		if len(f.rBuf) > 0 {
			n := len(f.rBuf)
			if n > len(p) {
				n = len(p)
			}
			if f.rChunk > 0 && n > f.rChunk {
				n = f.rChunk
			}
			copy(p, f.rBuf[:n])
			f.rBuf = f.rBuf[n:]
			f.mu.Unlock()
			return n, nil
		}
		if f.rErr != nil {
			err := f.rErr
			f.mu.Unlock()
			return 0, err
		}
		if f.rEOF {
			f.mu.Unlock()
			return 0, io.EOF
		}
		dl := f.deadline
		wake := f.wake
		f.mu.Unlock()

		if dl.IsZero() {
			<-wake
			continue
		}
		wait := time.Until(dl)
		if wait <= 0 {
			return 0, os.ErrDeadlineExceeded
		}
		timer := time.NewTimer(wait)
		select {
		case <-wake:
			timer.Stop()
		case <-timer.C:
			return 0, os.ErrDeadlineExceeded
		}
	}
}

func (f *fakeStream) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return 0, io.ErrClosedPipe
	}
	if f.wErr != nil {
		return 0, f.wErr
	}
	if f.wChunk > 0 && len(p) > f.wChunk {
		n, err := f.wBuf.Write(p[:f.wChunk])
		return n, err
	}
	return f.wBuf.Write(p)
}

func (f *fakeStream) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed {
		f.closed = true
		f.signalLocked()
	}
	return f.closeErr
}

func (f *fakeStream) SetDeadline(t time.Time) error {
	f.mu.Lock()
	f.deadline = t
	f.signalLocked()
	f.mu.Unlock()
	return nil
}

func (f *fakeStream) isClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

func (f *fakeStream) written() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return bytes.Clone(f.wBuf.Bytes())
}

type testHandle struct {
	key     string
	id      int
	release func()
}

func checkSessionStateMachine(t *homun.T) {
	handed := State{
		"h0": json.RawMessage(`"init"`),
		"h1": json.RawMessage(`42`),
	}
	s := newSession(map[string]json.RawMessage{
		"h0": handed["h0"],
		"h1": handed["h1"],
	})
	modelHanded := map[string]string{"h0": `"init"`, "h1": "42"}
	modelActive := map[string]int{}
	modelVal := map[string]string{}
	modelErr := map[string]bool{}
	var handles []testHandle
	nextID := 1

	steps := t.Draw("steps", gen.IntRange(1, 14))
	for i := range steps {
		op := t.Draw(fmt.Sprintf("op_%d", i), gen.OneOf("keep", "release", "snapshot"))
		t.CoverOneOf("session_op", 10, op, "keep", "release", "snapshot")
		switch op {
		case "keep":
			key := t.Draw(fmt.Sprintf("key_%d", i), gen.OneOf("h0", "h1", "a", "b"))
			restoreFail := t.Draw(fmt.Sprintf("rfail_%d", i), gen.Bool())
			saveMode := t.Draw(fmt.Sprintf("smode_%d", i), gen.OneOf("valid", "err", "bad_json"))
			t.CoverOneOf("save_mode", 10, saveMode, "valid", "err", "bad_json")
			val := fmt.Sprintf(`"%s-%d"`, key, nextID)
			id := nextID
			nextID++

			var gotRestore bool
			var gotBytes []byte
			var release func()
			var replaced bool
			reenterRelease := t.Draw(fmt.Sprintf("reenter_%d", i), gen.Chance(1, 5))
			release, replaced = KeepWithSession(s, key, func(b []byte) error {
				gotRestore = true
				gotBytes = bytes.Clone(b)
				if restoreFail {
					return errors.New("bad decode")
				}
				return nil
			}, func() ([]byte, error) {
				switch saveMode {
				case "err":
					return nil, errors.New("encode failed")
				case "bad_json":
					return []byte("{invalid"), nil
				default:
					return []byte(val), nil
				}
			})

			wantHanded, hasHanded := modelHanded[key]
			if gotRestore != hasHanded {
				t.Fatalf("%s", homun.WithFailureID("devstate:restore_mismatch", fmt.Errorf("key=%s gotRestore=%v want=%v", key, gotRestore, hasHanded)))
			}
			if hasHanded && string(gotBytes) != wantHanded {
				t.Fatalf("%s", homun.WithFailureID("devstate:handed_mismatch", fmt.Errorf("key=%s got=%q want=%q", key, gotBytes, wantHanded)))
			}
			delete(modelHanded, key)
			_, wantReplaced := modelActive[key]
			if replaced != wantReplaced {
				t.Fatalf("%s", homun.WithFailureID("devstate:replaced_mismatch", fmt.Errorf("key=%s replaced=%v want=%v", key, replaced, wantReplaced)))
			}
			if reenterRelease {
				release()
				delete(modelActive, key)
				delete(modelVal, key)
				delete(modelErr, key)
			} else {
				modelActive[key] = id
				modelVal[key] = val
				modelErr[key] = (saveMode != "valid")
				handles = append(handles, testHandle{key: key, id: id, release: release})
			}
		case "release":
			if len(handles) == 0 {
				continue
			}
			idx := t.Draw(fmt.Sprintf("rel_%d", i), gen.IntRange(0, len(handles)-1))
			h := handles[idx]
			h.release()
			if modelActive[h.key] == h.id {
				delete(modelActive, h.key)
				delete(modelVal, h.key)
				delete(modelErr, h.key)
			}
		case "snapshot":
			snap := s.snapshot()
			for k, raw := range snap {
				if !json.Valid(raw) {
					t.Fatalf("%s", homun.WithFailureID("devstate:invalid_json_in_snapshot", fmt.Errorf("key=%q returned invalid JSON %q", k, raw)))
				}
			}
			if _, err := json.Marshal(snap); err != nil {
				t.Fatalf("%s", homun.WithFailureID("devstate:snapshot_unmarshalable", fmt.Errorf("json.Marshal(snapshot): %w", err)))
			}
			for k, v := range modelHanded {
				if string(snap[k]) != v {
					t.Fatalf("%s", homun.WithFailureID("devstate:lost_unclaimed", fmt.Errorf("unclaimed %q = %q, want %q", k, snap[k], v)))
				}
			}
			for k := range modelActive {
				if modelErr[k] {
					if _, ok := snap[k]; ok {
						t.Fatalf("%s", homun.WithFailureID("devstate:bad_entry_included", fmt.Errorf("failing key %q included in snapshot: %q", k, snap[k])))
					}
					continue
				}
				if string(snap[k]) != modelVal[k] {
					t.Fatalf("%s", homun.WithFailureID("devstate:entry_mismatch", fmt.Errorf("entry %q = %q, want %q", k, snap[k], modelVal[k])))
				}
			}
		}
	}
}

func TestSessionStateMachineHomun(t *testing.T) {
	prevErr := Stderr
	Stderr = io.Discard
	t.Cleanup(func() { Stderr = prevErr })
	homun.Check(t, checkSessionStateMachine, homun.WithWorkers(1), homun.WithChecks(120))
}

func TestSessionStateMachineRegressionHomun(t *testing.T) {
	prevErr := Stderr
	Stderr = io.Discard
	t.Cleanup(func() { Stderr = prevErr })
	// Replay token captured before fix: snapshot() included invalid JSON from save().
	homun.Replay(t, "v1:2717a2e8:17:891d9e740084c09c:0300000000000000000000000000020002", checkSessionStateMachine, homun.WithPropID("TestSessionStateMachineHomun"))
}

// KeepWithSession exercises the exact Keep logic on an isolated *session
// without mutating process-global cur.
func KeepWithSession(s *session, key string, restore func([]byte) error, save func() ([]byte, error)) (release func(), replaced bool) {
	s.mu.Lock()
	b, handed := s.handed[key]
	delete(s.handed, key)
	_, replaced = s.entries[key]
	e := &entry{save: save}
	s.entries[key] = e
	s.mu.Unlock()
	if handed {
		if err := restore(b); err != nil {
			reportf("decode "+key, "ggui: the state kept as %q no longer decodes (%v); it starts from its initial value", key, err)
		}
	}
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.entries[key] == e {
			delete(s.entries, key)
		}
	}, replaced
}

func checkServeAndOnUISyncTest(t *homun.T) {
	nFrames := t.Draw("n_frames", gen.IntRange(1, 5))
	frames := make([]string, nFrames)
	for i := range nFrames {
		frames[i] = t.Draw(fmt.Sprintf("frame_%d", i), gen.OneOf("save", "other", "malformed", "garbage_tail"))
	}
	dispatchMode := t.Draw("dispatch", gen.OneOf("nil", "false", "sync", "async_fast", "async_hang", "close_while_wait"))
	saveMode := t.Draw("save_mode", gen.OneOf("valid", "err", "bad_json"))
	rChunk := t.Draw("rchunk", gen.OneOf(0, 1, 7))
	t.CoverOneOf("dispatch_mode", 5, dispatchMode, "nil", "false", "sync", "async_fast", "async_hang", "close_while_wait")
	t.CoverOneOf("save_mode", 10, saveMode, "valid", "err", "bad_json")

	homun.SyncTest(t, func(t *homun.T) {
		dispatchTimeout = 100 * time.Millisecond
		s := newSession(State{"unclaimed": json.RawMessage(`99`)})
		s.entries["good"] = &entry{save: func() ([]byte, error) { return []byte(`"ok"`), nil }}
		if saveMode == "err" {
			s.entries["bad"] = &entry{save: func() ([]byte, error) { return nil, errors.New("boom") }}
		} else if saveMode == "bad_json" {
			s.entries["bad"] = &entry{save: func() ([]byte, error) { return []byte("{broken"), nil }}
		}

		var wg sync.WaitGroup
		defer wg.Wait()
		switch dispatchMode {
		case "nil":
			Dispatch = nil
		case "false":
			Dispatch = func(func()) bool { return false }
		case "sync":
			Dispatch = func(fn func()) bool { fn(); return true }
		case "async_fast":
			Dispatch = func(fn func()) bool {
				wg.Add(1)
				time.AfterFunc(10*time.Millisecond, func() {
					defer wg.Done()
					fn()
				})
				return true
			}
		case "async_hang":
			Dispatch = func(func()) bool { return true }
		case "close_while_wait":
			Dispatch = func(func()) bool {
				s.close()
				return true
			}
		}

		c := newFakeStream()
		c.rChunk = rChunk
		var wire bytes.Buffer
		wantSaved := 0
		stopped := false
		for _, fr := range frames {
			switch fr {
			case "save":
				wire.WriteString(`{"type":"save"}` + "\n")
				if !stopped && dispatchMode != "async_hang" && dispatchMode != "close_while_wait" {
					wantSaved++
				}
			case "other":
				wire.WriteString(`{"type":"ping"}` + "\n")
			case "malformed":
				wire.WriteString("{not json\n")
				stopped = true
			case "garbage_tail":
				wire.WriteString(`{"type":"save"}trailing`)
				if !stopped && dispatchMode != "async_hang" && dispatchMode != "close_while_wait" {
					wantSaved++
				}
				stopped = true
			}
		}
		c.pushRead(wire.Bytes())
		c.halfCloseRead()

		done := make(chan struct{})
		go func() {
			defer close(done)
			s.serve(c, json.NewEncoder(c), json.NewDecoder(c))
		}()

		homun.Settle()
		for range nFrames + 1 {
			select {
			case <-done:
			default:
				homun.Advance(dispatchTimeout)
			}
		}
		<-done

		if !c.isClosed() {
			t.Fatalf("%s", homun.WithFailureID("devstate:stream_not_closed", errors.New("serve exited without closing stream")))
		}
		select {
		case <-s.closed:
		default:
			t.Fatalf("%s", homun.WithFailureID("devstate:session_not_closed", errors.New("serve exited without closing session")))
		}

		out := c.written()
		dec := json.NewDecoder(bytes.NewReader(out))
		gotSaved := 0
		for {
			var m message
			if err := dec.Decode(&m); err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				t.Fatalf("%s", homun.WithFailureID("devstate:corrupt_output", fmt.Errorf("invalid output JSON %q: %w", out, err)))
			}
			if m.Type != "saved" {
				t.Fatalf("unexpected reply type %q", m.Type)
			}
			if string(m.State["unclaimed"]) != "99" || string(m.State["good"]) != `"ok"` {
				t.Fatalf("%s", homun.WithFailureID("devstate:dropped_valid_keys", fmt.Errorf("saved state=%v missing valid keys", m.State)))
			}
			gotSaved++
		}
		if gotSaved != wantSaved {
			t.Fatalf("%s", homun.WithFailureID("devstate:saved_count_mismatch", fmt.Errorf("frames=%v dispatch=%s saveMode=%s: got %d saved replies, want %d", frames, dispatchMode, saveMode, gotSaved, wantSaved)))
		}
	})
}

func TestServeAndOnUISyncTestHomun(t *testing.T) {
	prevDispatch := Dispatch
	prevTimeout := dispatchTimeout
	prevErr := Stderr
	Stderr = io.Discard
	t.Cleanup(func() {
		Dispatch = prevDispatch
		dispatchTimeout = prevTimeout
		Stderr = prevErr
	})
	homun.Check(t, checkServeAndOnUISyncTest, homun.WithWorkers(1), homun.WithChecks(120))
}

func TestServeInvalidJSONRegressionHomun(t *testing.T) {
	prevDispatch := Dispatch
	prevTimeout := dispatchTimeout
	prevErr := Stderr
	Stderr = io.Discard
	t.Cleanup(func() {
		Dispatch = prevDispatch
		dispatchTimeout = prevTimeout
		Stderr = prevErr
	})
	// Replay token captured before fix: one entry returning invalid JSON killed serve() and dropped all valid keys.
	homun.Replay(t, "v1:9689e1d4:5:09102851497ea5d3:0000000200", checkServeAndOnUISyncTest, homun.WithPropID("TestServeAndOnUISyncTestHomun"))
}

func TestChannelConnectFaultsHomun(t *testing.T) {
	prevTimeout := connectTimeout
	prevDispatch := Dispatch
	prevErr := Stderr
	Stderr = io.Discard
	Dispatch = nil
	connectTimeout = 40 * time.Millisecond
	t.Cleanup(func() {
		connectTimeout = prevTimeout
		Dispatch = prevDispatch
		Stderr = prevErr
	})

	cases := []struct {
		name    string
		env     string
		reply   string
		hang    bool
		wantNil bool
	}{
		{name: "empty_env", env: "", wantNil: true},
		{name: "missing_colon", env: "3-no-colon", wantNil: true},
		{name: "nonexistent_socket", env: "3:/tmp/definitely-missing-ggui-devstate.sock", wantNil: true},
		{name: "valid_state", reply: `{"type":"state","state":{"k":1}}` + "\n", wantNil: false},
		{name: "wrong_type", reply: `{"type":"hello"}` + "\n", wantNil: true},
		{name: "malformed_json", reply: "{bad\n", wantNil: true},
		{name: "eof_before_reply", reply: "", wantNil: true},
		{name: "hang_timeout", hang: true, wantNil: true},
		{name: "pipelined_save", reply: `{"type":"state","state":{"k":2}}` + "\n" + `{"type":"save"}` + "\n", wantNil: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reported.Delete("channel")
			if tc.env != "" || tc.name == "empty_env" {
				t.Setenv(EnvVar, tc.env)
				if s := connect(); (s == nil) != tc.wantNil {
					t.Fatalf("connect() = %v, wantNil=%v", s, tc.wantNil)
				}
				return
			}
			addr, accept := listenTest(t)
			t.Setenv(EnvVar, "7:"+addr)
			release := make(chan struct{})
			defer close(release)
			saved := make(chan message, 1)
			go func() {
				c, err := accept()
				if err != nil {
					return
				}
				defer c.Close()
				dec := json.NewDecoder(c)
				var hello message
				if err := dec.Decode(&hello); err != nil {
					return
				}
				if tc.hang {
					<-release
					return
				}
				if tc.reply != "" {
					_, _ = io.WriteString(c, tc.reply)
				}
				if strings.Contains(tc.reply, `"save"`) {
					var m message
					if err := dec.Decode(&m); err == nil {
						saved <- m
					}
					return
				}
				<-release
			}()

			s := connect()
			if (s == nil) != tc.wantNil {
				t.Fatalf("connect() = %v, wantNil=%v", s, tc.wantNil)
			}
			if s != nil {
				if strings.Contains(tc.reply, `"save"`) {
					select {
					case m := <-saved:
						if m.Type != "saved" || string(m.State["k"]) != "2" {
							t.Fatalf("pipelined saved = %+v, want k=2", m)
						}
					case <-time.After(2 * time.Second):
						t.Fatal("pipelined save was not answered")
					}
				}
				s.close()
			}
		})
	}
}

func checkServeFuzz(t *homun.T) {
	raw := t.Draw("raw", gen.Bytes(0, 256))
	mode := t.Draw("mode", gen.OneOf("nil", "false", "sync"))
	rChunk := t.Draw("rchunk", gen.OneOf(0, 1, 3, 16))
	t.CoverOneOf("mode", 10, mode, "nil", "false", "sync")

	prevDispatch := Dispatch
	prevErr := Stderr
	Stderr = io.Discard
	defer func() {
		Dispatch = prevDispatch
		Stderr = prevErr
	}()
	switch mode {
	case "nil":
		Dispatch = nil
	case "false":
		Dispatch = func(func()) bool { return false }
	case "sync":
		Dispatch = func(fn func()) bool { fn(); return true }
	}

	s := newSession(State{"k": json.RawMessage(`1`)})
	c := newFakeStream()
	c.rChunk = rChunk
	c.pushRead(raw)
	c.halfCloseRead()
	s.serve(c, json.NewEncoder(c), json.NewDecoder(c))

	if !c.isClosed() {
		t.Fatalf("stream left open after serve returned")
	}
	select {
	case <-s.closed:
	default:
		t.Fatalf("session left open after serve returned")
	}
	out := c.written()
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var m message
		if err := dec.Decode(&m); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			t.Fatalf("corrupt JSON emitted by serve: %q (%v)", out, err)
		}
	}
}

func TestServeFuzzHomun(t *testing.T) {
	homun.Check(t, checkServeFuzz, homun.WithPropID("devstate_serve_frames"), homun.WithWorkers(1), homun.WithChecks(100))
}

func TestServeIOErrorsHomun(t *testing.T) {
	prevDispatch := Dispatch
	prevErr := Stderr
	Dispatch = nil
	Stderr = io.Discard
	t.Cleanup(func() {
		Dispatch = prevDispatch
		Stderr = prevErr
	})

	t.Run("read_error", func(t *testing.T) {
		s := newSession(State{"k": json.RawMessage(`1`)})
		c := newFakeStream()
		c.setReadErr(errors.New("read failed"))
		s.serve(c, json.NewEncoder(c), json.NewDecoder(c))
		if !c.isClosed() {
			t.Fatal("stream not closed on read error")
		}
	})

	t.Run("write_error", func(t *testing.T) {
		s := newSession(State{"k": json.RawMessage(`1`)})
		c := newFakeStream()
		c.setWriteErr(errors.New("write failed"))
		c.pushRead([]byte(`{"type":"save"}` + "\n" + `{"type":"save"}` + "\n"))
		c.halfCloseRead()
		s.serve(c, json.NewEncoder(c), json.NewDecoder(c))
		if !c.isClosed() {
			t.Fatal("stream not closed on write error")
		}
	})
}

func FuzzDevstateServeHomun(f *testing.F) {
	homun.Fuzz(f, checkServeFuzz, homun.WithPropID("devstate_serve_frames"))
}
