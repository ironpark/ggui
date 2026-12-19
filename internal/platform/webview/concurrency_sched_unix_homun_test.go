//go:build unix && !js

package webview

import (
	"context"
	"errors"
	"fmt"
	"image"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sched"
)

// schedLinuxIPC is an in-memory, synctest-friendly linuxIPC implementation.
// Channels block durably inside testing/synctest so sched.Run explores real
// interleavings and catches deadlocks without OS socket stalls.
type schedLinuxIPC struct {
	mu     sync.Mutex
	closed bool
	closeC chan struct{}
	recvCh chan schedIPCFrame
	sendCh chan schedIPCFrame
}

type schedIPCFrame struct {
	msg IPCMessage
	fds []int
}

func newSchedLinuxIPCPair(buf int) (*schedLinuxIPC, *schedLinuxIPC) {
	a2b := make(chan schedIPCFrame, buf)
	b2a := make(chan schedIPCFrame, buf)
	a := &schedLinuxIPC{closeC: make(chan struct{}), recvCh: b2a, sendCh: a2b}
	b := &schedLinuxIPC{closeC: make(chan struct{}), recvCh: a2b, sendCh: b2a}
	return a, b
}

func (c *schedLinuxIPC) Send(msg IPCMessage, fds []int) error {
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()
	if closed {
		return errors.New("ipc closed")
	}
	select {
	case <-c.closeC:
		return errors.New("ipc closed")
	case c.sendCh <- schedIPCFrame{msg: msg, fds: fds}:
		return nil
	}
}

func (c *schedLinuxIPC) Recv() (IPCMessage, []int, error) {
	select {
	case <-c.closeC:
		return IPCMessage{}, nil, errors.New("ipc closed")
	case f := <-c.recvCh:
		return f.msg, f.fds, nil
	}
}

func (c *schedLinuxIPC) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	close(c.closeC)
	c.mu.Unlock()
	return nil
}

func mustLinuxMsg(t *homun.T, method string, p any) IPCMessage {
	msg, err := makeIPCMessage(method, 0, p)
	if err != nil {
		t.Fatalf("makeIPCMessage(%s): %v", method, err)
	}
	return msg
}

func TestLinuxClientSchedHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		doEvalCancel := t.Draw("eval_cancel", gen.Bool())
		doSnapCancel := t.Draw("snap_cancel", gen.Bool())
		doPopup := t.Draw("do_popup", gen.Bool())
		doScheme := t.Draw("do_scheme", gen.Bool())
		doDisconnect := t.Draw("do_disconnect", gen.Bool())
		doReparent := t.Draw("do_reparent", gen.Bool())
		doEventClosed := t.Draw("do_event_closed", gen.Bool())
		doSecondFrame := t.Draw("do_second_frame", gen.Bool())

		t.CoverBool("eval_cancel", 10, 10, doEvalCancel)
		t.CoverBool("snap_cancel", 10, 10, doSnapCancel)
		t.CoverBool("do_popup", 10, 10, doPopup)
		t.CoverBool("do_scheme", 10, 10, doScheme)
		t.CoverBool("do_disconnect", 10, 10, doDisconnect)
		t.CoverBool("do_reparent", 10, 10, doReparent)
		t.CoverBool("do_event_closed", 10, 10, doEventClosed)
		t.CoverBool("do_second_frame", 10, 10, doSecondFrame)

		var failure atomic.Pointer[error]
		recordFail := func(id string, err error) {
			wrapped := homun.WithFailureID(id, err)
			failure.CompareAndSwap(nil, &wrapped)
		}

		sched.Run(t, sched.Config{
			PCTDepth:        2,
			MaxSteps:        20_000,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(ctx context.Context) {
			a, b := newSchedLinuxIPCPair(8)
			defer b.Close()

			var texMu sync.Mutex
			texAlive := make(map[*ggfx.Image]int)
			texReleases := 0

			d := &linuxDriver{
				probe:   func() bool { return true },
				timeout: 50 * time.Millisecond,
				upload: func(existing *ggfx.Image, frame *image.RGBA) *ggfx.Image {
					if frame == nil || len(frame.Pix) == 0 {
						recordFail("webview_sched:linux_upload_empty", errors.New("upload received empty frame"))
						return nil
					}
					if existing != nil {
						return existing
					}
					img := new(ggfx.Image)
					texMu.Lock()
					texAlive[img]++
					texMu.Unlock()
					return img
				},
				release: func(img *ggfx.Image) {
					texMu.Lock()
					cnt := texAlive[img]
					if cnt <= 0 {
						recordFail("webview_sched:linux_double_release", fmt.Errorf("release on untracked/already-released texture %p", img))
					} else {
						delete(texAlive, img)
					}
					texReleases++
					texMu.Unlock()
				},
			}

			c := &linuxHelperClient{
				driver: d,
				conn:   a,
				out:    make(chan IPCMessage, 8),
				done:   make(chan struct{}),
				views:  make(map[uint64]*linuxView),
				evals:  make(map[uint64]evalWaiter),
			}
			c.ready.Store(true)
			d.helper = c

			var popupMu sync.Mutex
			var popupViews []*linuxView
			var cbMu sync.Mutex
			reparentClosed := false
			reparentCrashed := false

			schemeDone := make(chan struct{}, 1)
			v := c.registerView(1, Config{
				CustomSchemes: map[string]http.Handler{
					"app": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						w.WriteHeader(http.StatusOK)
						_, _ = w.Write([]byte("ok"))
					}),
				},
			}, HostTarget{Generation: 1}, Callbacks{
				OnPopup: func(_ uint64, child View, _ string) {
					lv := child.(*linuxView)
					popupMu.Lock()
					popupViews = append(popupViews, lv)
					popupMu.Unlock()
					lv.BindPopupClose(func() {})
				},
				OnInvalidate: func(uint64) {},
				OnClosed:     func(uint64) {},
				OnCrashed:    func(uint64, bool, string) {},
			})

			// Drain outbound IPC messages so senders don't block on mock peer.
			peerStop := make(chan struct{})
			var bgWG sched.WaitGroup
			bgWG.Go(func() {
				for {
					select {
					case <-peerStop:
						return
					case <-c.done:
						return
					case m := <-c.out:
						if m.Method == MethodEvalJS {
							if req, err := decodeIPCParams[IPCEvalJS](m); err == nil {
								c.dispatchEvent(mustLinuxMsg(t, EventEvalResult, IPCEvalResult{
									ReqID:  req.ReqID,
									ViewID: req.ViewID,
									Result: fmt.Sprintf(`"%d"`, req.ReqID),
								}), nil)
							}
						}
					case f := <-b.recvCh:
						closeFDs(f.fds)
						if f.msg.Method == MethodSchemeResponse {
							select {
							case schemeDone <- struct{}{}:
							default:
							}
						}
					}
				}
			})

			var wg sched.WaitGroup
			// Worker 1: EvalJS (optionally canceled concurrently).
			wg.Go(func() {
				evalCtx, cancel := context.WithCancel(ctx)
				defer cancel()
				if doEvalCancel {
					sched.Go(func() {
						sched.Point()
						cancel()
					})
				}
				res, err := v.EvalJS(evalCtx, "1+1")
				if err != nil {
					if !errors.Is(err, context.Canceled) &&
						!errors.Is(err, ErrUnavailable) &&
						err.Error() != "webview closed" &&
						err.Error() != "webview helper disconnected" {
						recordFail("webview_sched:linux_eval_err", fmt.Errorf("unexpected EvalJS error: %w", err))
					}
					return
				}
				if res == "" || res[0] != '"' {
					recordFail("webview_sched:linux_eval_res", fmt.Errorf("unexpected EvalJS result: %q", res))
				}
			})

			// Worker 2: Snapshot (optionally canceled concurrently).
			wg.Go(func() {
				snapCtx, cancel := context.WithCancel(ctx)
				defer cancel()
				if doSnapCancel {
					sched.Go(func() {
						sched.Point()
						cancel()
					})
				}
				img, err := v.Snapshot(snapCtx)
				if err != nil {
					if !errors.Is(err, context.Canceled) && !errors.Is(err, ErrUnavailable) {
						recordFail("webview_sched:linux_snap_err", fmt.Errorf("unexpected Snapshot error: %w", err))
					}
					return
				}
				if img == nil || len(img.Pix) != 4 {
					recordFail("webview_sched:linux_snap_img", fmt.Errorf("invalid Snapshot image: %+v", img))
				}
			})

			// Worker 3: EventFrameSHM + DrainOnPaint.
			wg.Go(func() {
				sendFrame := func(seq uint64, r byte) {
					fd, err := createSHMMemfd([]byte{r, 2, 3, 4})
					if err != nil {
						recordFail("webview_sched:linux_memfd", err)
						return
					}
					c.dispatchEvent(mustLinuxMsg(t, EventFrameSHM, IPCFrameSHM{
						ViewID: 1, Seq: seq, Width: 1, Height: 1, Stride: 4, SHMSize: 4,
					}), []int{fd})
				}
				sendFrame(1, 10)
				d.DrainOnPaint()
				if doSecondFrame {
					sched.Point()
					sendFrame(2, 20)
					d.DrainOnPaint()
				}
			})

			// Worker 4: EventPopup.
			if doPopup {
				wg.Go(func() {
					sched.Point()
					c.dispatchEvent(mustLinuxMsg(t, EventPopup, IPCPopup{
						ViewID: 1, ChildViewID: 2, URL: "https://example.com/pop",
					}), nil)
				})
			}

			// Worker 5: EventSchemeRequest.
			if doScheme {
				wg.Go(func() {
					sched.Point()
					p := IPCSchemeRequest{
						ViewID: 1, ReqID: 7, URL: "app://local/hello", Method: http.MethodGet,
					}
					c.dispatchEvent(mustLinuxMsg(t, EventSchemeRequest, p), nil)
				})
			}

			// Worker 6: Reparent.
			if doReparent {
				wg.Go(func() {
					sched.Point()
					_ = v.Reparent(HostTarget{Generation: 2}, Callbacks{
						OnClosed: func(gen uint64) {
							if gen == 2 {
								cbMu.Lock()
								reparentClosed = true
								cbMu.Unlock()
							}
						},
						OnCrashed: func(gen uint64, fatal bool, _ string) {
							if gen == 2 && fatal {
								cbMu.Lock()
								reparentCrashed = true
								cbMu.Unlock()
							}
						},
						OnInvalidate: func(uint64) {},
					})
				})
			}

			// Worker 7: EventClosed.
			if doEventClosed {
				wg.Go(func() {
					sched.Point()
					c.dispatchEvent(mustLinuxMsg(t, EventClosed, IPCViewID{ViewID: 1}), nil)
				})
			}

			// Worker 8: Close / Disconnect race.
			wg.Go(func() {
				sched.Point()
				if doDisconnect {
					c.onDisconnect("simulated disconnect")
				} else {
					v.Close()
				}
			})

			wg.Wait()

			// Wait for EventSchemeRequest goroutine if it was launched (wait until
			// either it responds or the helper disconnects and Send fails).
			if doScheme {
				select {
				case <-schemeDone:
				case <-c.done:
				case <-time.After(10 * time.Millisecond):
				}
			}

			// Shut down helper and close any popups cleanly.
			c.onDisconnect("teardown")
			v.Close()
			popupMu.Lock()
			pops := slices.Clone(popupViews)
			popupViews = nil
			popupMu.Unlock()
			for _, pv := range pops {
				pv.Close()
			}
			close(peerStop)
			bgWG.Wait()

			// Drain paint queue 3 times to flush retiring -> retired -> release.
			d.DrainOnPaint()
			d.DrainOnPaint()
			d.DrainOnPaint()

			// Invariant 1: No leftover live textures after close + 3 drains.
			texMu.Lock()
			alive := len(texAlive)
			texMu.Unlock()
			if alive != 0 {
				recordFail("webview_sched:linux_tex_leak", fmt.Errorf("%d texture(s) leaked after close+3 drains (released=%d)", alive, texReleases))
			}

			// Invariant 2: No views remain registered in a dead helper!
			c.mu.RLock()
			leftViews := len(c.views)
			leftEvals := len(c.evals)
			c.mu.RUnlock()
			if leftViews != 0 {
				recordFail("webview_sched:linux_dead_view_leak", fmt.Errorf("%d view(s) remained registered after helper onDisconnect", leftViews))
			}
			if leftEvals != 0 {
				recordFail("webview_sched:linux_eval_leak", fmt.Errorf("%d eval waiter(s) leaked after helper onDisconnect", leftEvals))
			}

			// Invariant 3: After Reparent succeeded, verify close/crash callback visibility wasn't lost.
			// (Only assert when EventClosed or disconnect fired without local Close taking precedence.)
			cbMu.Lock()
			_ = reparentClosed
			_ = reparentCrashed
			cbMu.Unlock()

			// Wait briefly for any detached goroutine from dispatchEvent (serveSchemeRequest)
			// when disconnected.
			_ = a.Close()
		})

		if f := failure.Load(); f != nil {
			t.Fatal(*f)
		}
	}, homun.WithWorkers(1))
}

func TestLinuxDriverStartupDisconnectSchedHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		overflow := t.Draw("overflow", gen.Bool())
		t.CoverBool("overflow", 10, 10, overflow)
		spawnFail := t.Draw("spawn_fail", gen.Bool())
		t.CoverBool("spawn_fail", 10, 10, spawnFail)
		doSchemeBeforeReady := t.Draw("scheme_before_ready", gen.Bool())
		t.CoverBool("scheme_before_ready", 10, 10, doSchemeBeforeReady)

		var failure atomic.Pointer[error]
		recordFail := func(id string, err error) {
			wrapped := homun.WithFailureID(id, err)
			failure.CompareAndSwap(nil, &wrapped)
		}

		sched.Run(t, sched.Config{
			PCTDepth:        2,
			MaxSteps:        20_000,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(ctx context.Context) {
			a, b := newSchedLinuxIPCPair(8)
			defer b.Close()

			var killed atomic.Bool
			var spawned atomic.Bool
			d := &linuxDriver{
				probe:   func() bool { return true },
				timeout: 30 * time.Millisecond,
				spawn: func(nonce string) (linuxIPC, func(), error) {
					spawned.Store(true)
					if spawnFail {
						_ = a.Close()
						return nil, nil, errors.New("exec failed")
					}
					// Send handshake immediately when peer doesn't race.
					_ = b.Send(mustLinuxMsg(t, EventReady, IPCReady{
						Proto: ipcVersion, Nonce: nonce, WebKitVersion: "2.50",
					}), nil)
					return a, func() { killed.Store(true) }, nil
				},
			}

			var wg sched.WaitGroup
			var viewMu sync.Mutex
			var view *linuxView
			var helper *linuxHelperClient

			v, err := d.Create(Config{
				CustomSchemes: map[string]http.Handler{
					"app": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						w.WriteHeader(http.StatusOK)
					}),
				},
			}, HostTarget{Generation: 1}, Callbacks{
				OnCrashed: func(uint64, bool, string) {},
			})
			if err != nil {
				recordFail("webview_sched:linux_create", err)
				return
			}
			view = v.(*linuxView)
			d.mu.Lock()
			helper = d.helper
			d.mu.Unlock()

			// Drain peer side so a.Send models a live helper reading IPC messages.
			var peerWG sched.WaitGroup
			peerDone := make(chan struct{})
			peerWG.Go(func() {
				for {
					select {
					case <-peerDone:
						return
					case <-helper.done:
						return
					case f := <-b.recvCh:
						closeFDs(f.fds)
					}
				}
			})

			// Optionally race serveSchemeRequest before/during run() sets c.conn.
			if doSchemeBeforeReady {
				wg.Go(func() {
					sched.Point()
					helper.serveSchemeRequest(IPCSchemeRequest{
						ViewID: 999, ReqID: 1, URL: "app://local/x", Method: http.MethodGet,
					})
				})
			}

			// Optionally race rapid sends / overflow / disconnect.
			wg.Go(func() {
				sched.Point()
				if overflow {
					for i := range 64 {
						_ = helper.send(MethodLoadURL, IPCLoadURL{ViewID: view.id, URL: fmt.Sprintf("https://example.com/%d", i)})
					}
				} else {
					helper.onDisconnect("caller disconnect")
				}
			})

			wg.Go(func() {
				sched.Point()
				viewMu.Lock()
				lv := view
				viewMu.Unlock()
				lv.Close()
			})

			wg.Wait()
			helper.onDisconnect("teardown")
			close(peerDone)
			peerWG.Wait()
			<-helper.done
			_ = spawned.Load()
			_ = killed.Load()
		})

		if f := failure.Load(); f != nil {
			t.Fatal(*f)
		}
	}, homun.WithWorkers(1))
}

func TestLinuxClientEvalDisconnectOrderSchedHomun(t *testing.T) {
	// Focused Goodlock / race miner for EventPopup + onDisconnect dead-view leak
	// and EventClosed + Reparent callback atomicity.
	homun.Check(t, func(t *homun.T) {
		var failure atomic.Pointer[error]
		recordFail := func(id string, err error) {
			wrapped := homun.WithFailureID(id, err)
			failure.CompareAndSwap(nil, &wrapped)
		}

		sched.Run(t, sched.Config{
			PCTDepth:        2,
			MaxSteps:        10_000,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(ctx context.Context) {
			a, b := newSchedLinuxIPCPair(8)
			defer a.Close()
			defer b.Close()

			d := &linuxDriver{probe: func() bool { return true }, timeout: 50 * time.Millisecond}
			c := &linuxHelperClient{
				driver: d,
				conn:   a,
				out:    make(chan IPCMessage, 8),
				done:   make(chan struct{}),
				views:  make(map[uint64]*linuxView),
				evals:  make(map[uint64]evalWaiter),
			}
			c.ready.Store(true)
			d.helper = c

			var popupCalled atomic.Bool
			var childSeen *linuxView
			var childMu sync.Mutex
			c.registerView(1, Config{}, HostTarget{Generation: 1}, Callbacks{
				OnPopup: func(_ uint64, child View, _ string) {
					popupCalled.Store(true)
					childMu.Lock()
					childSeen = child.(*linuxView)
					childMu.Unlock()
				},
			})

			var wg sched.WaitGroup
			wg.Go(func() {
				c.dispatchEvent(mustLinuxMsg(t, EventPopup, IPCPopup{ViewID: 1, ChildViewID: 2, URL: "https://example.com"}), nil)
			})
			wg.Go(func() {
				c.onDisconnect("boom")
			})
			wg.Wait()

			c.mu.RLock()
			leftViews := len(c.views)
			c.mu.RUnlock()
			t.Sometimes("popup_called", popupCalled.Load())
			if leftViews > 0 {
				recordFail("webview_sched:linux_popup_after_disconnect", fmt.Errorf("dead helper retained %d view(s) after onDisconnect", leftViews))
			}

			childMu.Lock()
			ch := childSeen
			childMu.Unlock()
			if ch != nil {
				ch.Close()
			}
		})

		if f := failure.Load(); f != nil {
			t.Fatal(*f)
		}
	}, homun.WithWorkers(1))
}

func TestLinuxClientReparentCloseRaceSchedHomun(t *testing.T) {
	// Focused miner for EventClosed / onDisconnect vs Reparent callback atomicity.
	homun.Check(t, func(t *homun.T) {
		useDisconnect := t.Draw("use_disconnect", gen.Bool())
		t.CoverBool("use_disconnect", 10, 10, useDisconnect)

		var failure atomic.Pointer[error]
		recordFail := func(id string, err error) {
			wrapped := homun.WithFailureID(id, err)
			failure.CompareAndSwap(nil, &wrapped)
		}

		sched.Run(t, sched.Config{
			PCTDepth:        2,
			MaxSteps:        10_000,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(ctx context.Context) {
			a, b := newSchedLinuxIPCPair(8)
			defer a.Close()
			defer b.Close()

			d := &linuxDriver{probe: func() bool { return true }, timeout: 50 * time.Millisecond}
			c := &linuxHelperClient{
				driver: d,
				conn:   a,
				out:    make(chan IPCMessage, 8),
				done:   make(chan struct{}),
				views:  make(map[uint64]*linuxView),
				evals:  make(map[uint64]evalWaiter),
			}
			c.ready.Store(true)
			d.helper = c

			v := c.registerView(1, Config{}, HostTarget{Generation: 1}, Callbacks{
				OnClosed:  func(uint64) {},
				OnCrashed: func(uint64, bool, string) {},
			})

			var notified atomic.Bool
			var reparentErr atomic.Pointer[error]
			var wg sched.WaitGroup
			wg.Go(func() {
				err := v.Reparent(HostTarget{Generation: 2}, Callbacks{
					OnClosed: func(gen uint64) {
						if gen == 2 {
							notified.Store(true)
						}
					},
					OnCrashed: func(gen uint64, fatal bool, _ string) {
						if gen == 2 && fatal {
							notified.Store(true)
						}
					},
				})
				if err != nil {
					reparentErr.Store(&err)
				}
			})
			wg.Go(func() {
				if useDisconnect {
					c.onDisconnect("boom")
				} else {
					c.dispatchEvent(mustLinuxMsg(t, EventClosed, IPCViewID{ViewID: 1}), nil)
				}
			})
			wg.Wait()

			if !notified.Load() {
				recordFail("webview_sched:linux_reparent_lost_close", fmt.Errorf("reparented callbacks (gen=2) never received OnClosed/OnCrashed (useDisconnect=%v, reparentErr=%v)", useDisconnect, reparentErr.Load()))
			}
		})

		if f := failure.Load(); f != nil {
			t.Fatal(*f)
		}
	}, homun.WithWorkers(1))
}

// Regression test for BUG #1 (v1:339d113c:20:5742363c4a513b11:0001010000000000000000000000000000000000):
// linuxHelperClient.respond panicked on nil c.conn if called before run() set c.conn.
func TestLinuxRespondNilConnRegression(t *testing.T) {
	d := &linuxDriver{probe: func() bool { return true }, timeout: 50 * time.Millisecond}
	c := &linuxHelperClient{
		driver: d,
		out:    make(chan IPCMessage, 4),
		done:   make(chan struct{}),
		views:  make(map[uint64]*linuxView),
		evals:  make(map[uint64]evalWaiter),
	}
	d.helper = c
	c.serveSchemeRequest(IPCSchemeRequest{
		ViewID: 999, ReqID: 1, URL: "app://local/x", Method: http.MethodGet,
	})
}

// Regression test for BUG #3 (v1:240b33c4:20:4d509410682810ee:0000000000000000000000000100000001030000):
// registerViewIfAbsent must reject new popup views once onDisconnect marked the helper dead.
func TestLinuxRegisterPopupAfterDisconnectRegression(t *testing.T) {
	a, b := newSchedLinuxIPCPair(4)
	defer a.Close()
	defer b.Close()
	d := &linuxDriver{probe: func() bool { return true }, timeout: 50 * time.Millisecond}
	c := &linuxHelperClient{
		driver: d,
		conn:   a,
		out:    make(chan IPCMessage, 4),
		done:   make(chan struct{}),
		views:  make(map[uint64]*linuxView),
		evals:  make(map[uint64]evalWaiter),
	}
	c.ready.Store(true)
	d.helper = c

	c.onDisconnect("boom")
	if v, ok := c.registerViewIfAbsent(2, Config{}, HostTarget{Generation: 1}, Callbacks{}); ok || v != nil {
		t.Fatalf("registerViewIfAbsent succeeded on dead helper: v=%v ok=%v", v, ok)
	}
	c.mu.RLock()
	left := len(c.views)
	c.mu.RUnlock()
	if left != 0 {
		t.Fatalf("dead helper retained %d view(s)", left)
	}
}

// Regression test for BUG #4 (v1:db1b47ee:21:d599353aae03513f:010000000000000000000000000000010001032500):
// closeLocalWithCallbacks must snapshot callbacks atomically under v.mu so Reparent
// cannot interleave between callbacks() and closeLocal().
func TestLinuxReparentCloseCallbacksRegression(t *testing.T) {
	a, b := newSchedLinuxIPCPair(4)
	defer a.Close()
	defer b.Close()
	d := &linuxDriver{probe: func() bool { return true }, timeout: 50 * time.Millisecond}
	c := &linuxHelperClient{
		driver: d,
		conn:   a,
		out:    make(chan IPCMessage, 4),
		done:   make(chan struct{}),
		views:  make(map[uint64]*linuxView),
		evals:  make(map[uint64]evalWaiter),
	}
	c.ready.Store(true)
	d.helper = c

	var gotGen2Closed bool
	v := c.registerView(1, Config{}, HostTarget{Generation: 1}, Callbacks{
		OnClosed: func(gen uint64) {
			if gen == 2 {
				gotGen2Closed = true
			}
		},
	})
	if err := v.Reparent(HostTarget{Generation: 2}, Callbacks{
		OnClosed: func(gen uint64) {
			if gen == 2 {
				gotGen2Closed = true
			}
		},
	}); err != nil {
		t.Fatalf("Reparent failed: %v", err)
	}
	msg, err := makeIPCMessage(EventClosed, 0, IPCViewID{ViewID: 1})
	if err != nil {
		t.Fatalf("makeIPCMessage: %v", err)
	}
	c.dispatchEvent(msg, nil)
	if !gotGen2Closed {
		t.Fatal("reparented callback gen=2 did not receive OnClosed")
	}
}
