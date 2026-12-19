package ggui

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sched"
)

func TestWebViewControllerSchedHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		doTitle := t.Draw("do_title", gen.Bool())
		doURL := t.Draw("do_url", gen.Bool())
		doPopup := t.Draw("do_popup", gen.Bool())
		doCrash := t.Draw("do_crash", gen.Bool())
		crashFatal := t.Draw("crash_fatal", gen.Bool())
		doInvalidate := t.Draw("do_invalidate", gen.Bool())
		doClosed := t.Draw("do_closed", gen.Bool())
		doSuspend := t.Draw("do_suspend", gen.Bool())
		doCloseCtrl := t.Draw("do_close_ctrl", gen.Bool())
		doLoadURL := t.Draw("do_load_url", gen.Bool())
		doCloseWin := t.Draw("do_close_win", gen.Bool())
		doReparent := t.Draw("do_reparent", gen.Bool())

		t.CoverBool("do_title", 10, 10, doTitle)
		t.CoverBool("do_url", 10, 10, doURL)
		t.CoverBool("do_popup", 10, 10, doPopup)
		t.CoverBool("do_crash", 10, 10, doCrash)
		t.CoverBool("crash_fatal", 10, 10, crashFatal)
		t.CoverBool("do_invalidate", 10, 10, doInvalidate)
		t.CoverBool("do_closed", 10, 10, doClosed)
		t.CoverBool("do_suspend", 10, 10, doSuspend)
		t.CoverBool("do_close_ctrl", 10, 10, doCloseCtrl)
		t.CoverBool("do_load_url", 10, 10, doLoadURL)
		t.CoverBool("do_close_win", 10, 10, doCloseWin)
		t.CoverBool("do_reparent", 10, 10, doReparent)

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
			drv := webview.NewMockDriver(webview.RenderUnderlay)

			var popMu sync.Mutex
			var adoptedPopups []*WebViewController

			ctrl := NewWebViewController(WebViewConfig{
				StoreID:    "sched-store",
				InitialURL: "https://example.com/start",
				OnPopup: func(child *WebViewController, _ string) {
					popMu.Lock()
					adoptedPopups = append(adoptedPopups, child)
					popMu.Unlock()
				},
			})
			slotRect := Rct(Pt(0, 0), Sz(64, 64))

			build := func() Widget {
				return &fixedBoxWidget{rect: slotRect, child: WebView(ctrl)}
			}
			p1 := NewWindowProbe(build, Sz(64, 64))
			p1.SetWebViewDriver(drv)
			p1.Step(16 * time.Millisecond)

			var p2 *WindowProbe
			if doReparent {
				p2 = NewWindowProbe(build, Sz(64, 64))
				p2.SetWebViewDriver(drv)
			}

			ctrl.mu.Lock()
			v, _ := ctrl.view.(*webview.MockView)
			gen1 := ctrl.gen
			ctrl.mu.Unlock()
			if v == nil {
				recordFail("webview_sched:root_no_initial_view", errors.New("expected initial MockView after Step"))
				p1.Close()
				if p2 != nil {
					p2.Close()
				}
				ctrl.Close()
				return
			}

			// uiMu serializes UI-thread operations on p1/p2 (like real UI loop),
			// while off-thread webview callbacks run concurrently without uiMu.
			var uiMu sync.Mutex
			var wg sched.WaitGroup

			if doTitle {
				wg.Go(func() {
					sched.Point()
					v.SimulateTitle(gen1, "new title")
				})
			}
			if doURL {
				wg.Go(func() {
					sched.Point()
					v.SimulateURL(gen1, "https://example.com/nav")
				})
			}
			if doPopup {
				wg.Go(func() {
					sched.Point()
					v.SimulatePopup(gen1, "https://example.com/popup")
				})
			}
			if doCrash {
				wg.Go(func() {
					sched.Point()
					v.SimulateCrash(gen1, crashFatal, "boom")
				})
			}
			if doInvalidate {
				wg.Go(func() {
					sched.Point()
					v.SimulateInvalidate(gen1)
				})
			}
			if doClosed {
				wg.Go(func() {
					sched.Point()
					v.SimulateClosed(gen1)
				})
			}

			// UI-thread operations competing with off-thread callbacks.
			wg.Go(func() {
				if doLoadURL {
					sched.Point()
					uiMu.Lock()
					ctrl.LoadURL("https://example.com/loaded")
					uiMu.Unlock()
				}
				if doReparent && p2 != nil {
					sched.Point()
					uiMu.Lock()
					p2.Step(16 * time.Millisecond)
					uiMu.Unlock()
				}
				if doSuspend {
					sched.Point()
					uiMu.Lock()
					ctrl.Suspend()
					uiMu.Unlock()
				}
				if doCloseCtrl {
					sched.Point()
					uiMu.Lock()
					ctrl.Close()
					uiMu.Unlock()
				}
				if doCloseWin {
					sched.Point()
					uiMu.Lock()
					p1.Close()
					uiMu.Unlock()
				}
				// Pump one frame on open windows so posted callbacks execute.
				uiMu.Lock()
				if !p1.Window().Closed() {
					p1.Step(16 * time.Millisecond)
				}
				if p2 != nil && !p2.Window().Closed() {
					p2.Step(16 * time.Millisecond)
				}
				uiMu.Unlock()
			})

			wg.Wait()

			// Drain remaining posted work on open windows before closing.
			if !p1.Window().Closed() {
				p1.Step(16 * time.Millisecond)
				p1.Close()
			}
			if p2 != nil && !p2.Window().Closed() {
				p2.Step(16 * time.Millisecond)
				p2.Close()
			}

			// Clean up any adopted popups and verify no pending popup leaked.
			popMu.Lock()
			pops := append([]*WebViewController(nil), adoptedPopups...)
			adoptedPopups = nil
			popMu.Unlock()
			for _, child := range pops {
				child.Close()
			}
			ctrl.Close()

			ctrl.mu.Lock()
			pendingLeft := len(ctrl.pendingPopups)
			openChildren := ctrl.openChildren
			ctrl.mu.Unlock()
			if pendingLeft != 0 {
				recordFail("webview_sched:root_pending_popup_leak", fmt.Errorf("%d pending popup(s) leaked after Close", pendingLeft))
			}
			if openChildren != 0 {
				recordFail("webview_sched:root_open_children_leak", fmt.Errorf("openChildren=%d after closing parent and all adopted popups", openChildren))
			}
			if !ctrl.Closed() {
				recordFail("webview_sched:root_not_closed", errors.New("controller not marked Closed after Close"))
			}

			// Verify every created MockView (parent or popup) was closed once teardown completes.
			for _, mv := range drv.Views {
				_, _, _, closed, _ := mv.State()
				if !closed {
					recordFail("webview_sched:root_mockview_leak", fmt.Errorf("MockView#%d (%s) leaked open after teardown", mv.ID, mv.URL))
				}
			}
		})

		if f := failure.Load(); f != nil {
			t.Fatal(*f)
		}
	}, homun.WithWorkers(1))
}

func TestWebViewControllerKeyProxyAndPopupRaceSchedHomun(t *testing.T) {
	// Stress keyProxy input state (HandleKey/HandlePointer/detachLease) racing
	// with Suspend/Close and popup page-close before adoption.
	homun.Check(t, func(t *homun.T) {
		doSuspend := t.Draw("do_suspend", gen.Bool())
		doPopupPageClose := t.Draw("popup_page_close", gen.Bool())
		doFatalCrash := t.Draw("fatal_crash", gen.Bool())

		t.CoverBool("do_suspend", 10, 10, doSuspend)
		t.CoverBool("popup_page_close", 10, 10, doPopupPageClose)
		t.CoverBool("fatal_crash", 10, 10, doFatalCrash)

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
			drv := webview.NewMockDriver(webview.RenderTexture)
			drv.PointerInput = true

			var popMu sync.Mutex
			var adopted []*WebViewController

			ctrl := NewWebViewController(WebViewConfig{
				StoreID:    "kp-sched",
				InitialURL: "https://example.com/",
				OnPopup: func(child *WebViewController, _ string) {
					popMu.Lock()
					adopted = append(adopted, child)
					popMu.Unlock()
				},
			})
			build := func() Widget {
				return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(64, 64)), child: WebView(ctrl)}
			}
			p := NewWindowProbe(build, Sz(64, 64))
			p.SetWebViewDriver(drv)
			p.Step(16 * time.Millisecond)

			ctrl.mu.Lock()
			gen1 := ctrl.gen
			ctrl.mu.Unlock()
			if len(drv.Views) == 0 {
				p.Close()
				ctrl.Close()
				recordFail("webview_sched:kp_no_view", errors.New("expected initial MockView"))
				return
			}
			v := drv.Views[0]

			var wg sched.WaitGroup
			// UI thread: pointer/key interaction + detach/frame + crash timer tick.
			wg.Go(func() {
				ctrl.keyProxy.HandlePointer(PointerEvent{Kind: PointerDown, Pos: Pt(10, 10), Button: MouseButtonLeft})
				ctrl.keyProxy.HandleKey(KeyEvent{Kind: KeyPress, Key: KeyA})
				sched.Point()
				if doFatalCrash {
					v.SimulateCrash(gen1, true, "fatal")
				}
				p.Step(300 * time.Millisecond)
				if !p.Window().Closed() {
					p.Close()
				}
			})

			// Off-thread: Suspend or Close racing with detach/keyProxy.
			wg.Go(func() {
				sched.Point()
				if doSuspend {
					ctrl.Suspend()
				} else {
					ctrl.Close()
				}
			})

			// Off-thread: Popup opened and optionally immediately closed by page.
			wg.Go(func() {
				sched.Point()
				childView := v.SimulatePopup(gen1, "https://example.com/pop")
				if doPopupPageClose && childView != nil {
					sched.Point()
					childView.SimulateClosed(0)
				}
			})

			wg.Wait()

			if !p.Window().Closed() {
				p.Step(16 * time.Millisecond)
				p.Close()
			}
			popMu.Lock()
			pops := append([]*WebViewController(nil), adopted...)
			adopted = nil
			popMu.Unlock()
			for _, child := range pops {
				child.Close()
			}
			ctrl.Close()

			// Wait past crashTimer backoff inside virtual time if armed.
			ctrl.mu.Lock()
			pendingLeft := len(ctrl.pendingPopups)
			openChildren := ctrl.openChildren
			ctrl.mu.Unlock()
			if pendingLeft != 0 {
				recordFail("webview_sched:kp_pending_popup_leak", fmt.Errorf("%d pending popup(s) leaked", pendingLeft))
			}
			if openChildren != 0 {
				recordFail("webview_sched:kp_open_children_leak", fmt.Errorf("openChildren=%d leaked", openChildren))
			}
			for _, mv := range drv.Views {
				_, _, _, closed, _ := mv.State()
				if !closed {
					recordFail("webview_sched:kp_mockview_leak", fmt.Errorf("MockView#%d leaked open", mv.ID))
				}
			}
		})

		if f := failure.Load(); f != nil {
			t.Fatal(*f)
		}
	}, homun.WithWorkers(1))
}

func TestWebViewControllerDetachCloseRaceSchedHomun(t *testing.T) {
	// Stress detachLease (UI thread via p.Close) racing with off-thread
	// Suspend/Close on keyProxy while pointer & key are held, and verifying
	// Goodlock lock ordering between WebViewController.mu and Window.postMu.
	homun.Check(t, func(t *homun.T) {
		doSuspend := t.Draw("do_suspend", gen.Bool())
		t.CoverBool("do_suspend", 10, 10, doSuspend)

		sched.Run(t, sched.Config{
			PCTDepth:        2,
			MaxSteps:        10_000,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(ctx context.Context) {
			drv := webview.NewMockDriver(webview.RenderTexture)
			drv.PointerInput = true

			ctrl := NewWebViewController(WebViewConfig{
				StoreID:    "dc-sched",
				InitialURL: "https://example.com/",
			})
			build := func() Widget {
				return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(64, 64)), child: WebView(ctrl)}
			}
			p := NewWindowProbe(build, Sz(64, 64))
			p.SetWebViewDriver(drv)
			p.Step(16 * time.Millisecond)

			ctrl.keyProxy.HandlePointer(PointerEvent{Kind: PointerDown, Pos: Pt(10, 10), Button: MouseButtonLeft})
			ctrl.keyProxy.HandleKey(KeyEvent{Kind: KeyPress, Key: KeyA})

			var wg sched.WaitGroup
			wg.Go(func() {
				sched.Point()
				p.Close()
			})
			wg.Go(func() {
				sched.Point()
				if doSuspend {
					ctrl.Suspend()
				}
				ctrl.Close()
			})
			wg.Wait()
		})
	}, homun.WithWorkers(1))
}
