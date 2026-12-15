package ggui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
)

func TestAppOpenURLPreStartBufferingAndFIFO(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()

	s := a.openURLState()
	a.emitOpenURL(s, "myapp://first")
	a.emitOpenURL(s, "myapp://second")
	a.emitOpenFiles(s, []string{"/tmp/a.txt"})
	a.emitOpenFiles(s, []string{"/tmp/b.txt", "/tmp/c.txt"})

	if a.hasAppPosted() {
		t.Fatal("events scheduled postApp before App.onStart completed")
	}

	var gotURLs []string
	a.OnOpenURL(func(u string) { gotURLs = append(gotURLs, u) })
	if a.hasAppPosted() {
		t.Fatal("registering OnOpenURL before onStart should not schedule postApp yet")
	}

	// App starts: URLs have a handler so they drain, while files have no handler
	// yet so they stay buffered.
	runAppHooks(&appStartedHooks, a)
	if !a.hasAppPosted() {
		t.Fatal("expected postApp drain after onStart for buffered URLs")
	}
	a.runAppPosted()

	wantURLs := []string{"myapp://first", "myapp://second"}
	if !slices.Equal(gotURLs, wantURLs) {
		t.Fatalf("gotURLs = %q, want %q", gotURLs, wantURLs)
	}

	// Files should still be waiting until OnOpenFiles is registered.
	var gotFiles [][]string
	a.OnOpenFiles(func(paths []string) { gotFiles = append(gotFiles, paths) })
	if !a.hasAppPosted() {
		t.Fatal("expected postApp drain when OnOpenFiles registers after onStart")
	}
	a.runAppPosted()

	wantFiles := [][]string{{"/tmp/a.txt"}, {"/tmp/b.txt", "/tmp/c.txt"}}
	if !reflect.DeepEqual(gotFiles, wantFiles) {
		t.Fatalf("gotFiles = %q, want %q", gotFiles, wantFiles)
	}
}

func TestAppOpenURLRingBufferCap(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()

	s := a.openURLState()
	const extraURLs = 10
	const extraFiles = 7
	for i := range openURLPendingCap + extraURLs {
		a.emitOpenURL(s, fmt.Sprintf("myapp://item/%d", i))
	}
	for i := range openURLPendingCap + extraFiles {
		a.emitOpenFiles(s, []string{fmt.Sprintf("/tmp/file-%d.txt", i)})
	}

	var gotURLs []string
	var gotFiles [][]string
	a.OnOpenURL(func(u string) { gotURLs = append(gotURLs, u) })
	a.OnOpenFiles(func(paths []string) { gotFiles = append(gotFiles, paths) })

	runAppHooks(&appStartedHooks, a)
	a.runAppPosted()

	if len(gotURLs) != openURLPendingCap {
		t.Fatalf("len(gotURLs) = %d, want %d", len(gotURLs), openURLPendingCap)
	}
	if gotURLs[0] != fmt.Sprintf("myapp://item/%d", extraURLs) || gotURLs[len(gotURLs)-1] != fmt.Sprintf("myapp://item/%d", openURLPendingCap+extraURLs-1) {
		t.Fatalf("gotURLs range = [%q .. %q], oldest were not dropped cleanly", gotURLs[0], gotURLs[len(gotURLs)-1])
	}

	if len(gotFiles) != openURLPendingCap {
		t.Fatalf("len(gotFiles) = %d, want %d", len(gotFiles), openURLPendingCap)
	}
	if gotFiles[0][0] != fmt.Sprintf("/tmp/file-%d.txt", extraFiles) || gotFiles[len(gotFiles)-1][0] != fmt.Sprintf("/tmp/file-%d.txt", openURLPendingCap+extraFiles-1) {
		t.Fatalf("gotFiles range = [%q .. %q], oldest were not dropped cleanly", gotFiles[0][0], gotFiles[len(gotFiles)-1][0])
	}
}

func TestAppOpenURLUnsubscribeBeforeFlushSkipsQueuedDelivery(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	runAppHooks(&appStartedHooks, a)

	s := a.openURLState()

	// Case 1: unsubscribing sub1 before the queued postApp runs skips sub1
	// while sub2 still receives the queued events.
	var got1, got2 []string
	unsub1 := a.OnOpenURL(func(u string) { got1 = append(got1, u) })
	unsub2 := a.OnOpenURL(func(u string) { got2 = append(got2, u) })

	a.emitOpenURL(s, "myapp://queued-1")
	a.emitOpenURL(s, "myapp://queued-2")

	// Unsubscribe sub1 BEFORE runAppPosted executes the queued drain.
	unsub1()
	unsub1() // idempotent

	a.runAppPosted()
	if len(got1) != 0 {
		t.Fatalf("unsubscribed handler received queued URLs: %q", got1)
	}
	want := []string{"myapp://queued-1", "myapp://queued-2"}
	if !slices.Equal(got2, want) {
		t.Fatalf("remaining handler got %q, want %q", got2, want)
	}

	// Case 2: unsubscribing the only subscriber before flush preserves queued
	// events in the buffer for a future subscriber.
	a.emitOpenURL(s, "myapp://preserved")
	unsub2()
	a.runAppPosted() // runs drain with 0 subscribers; must NOT drop the URL

	var gotLate []string
	unsubLate := a.OnOpenURL(func(u string) { gotLate = append(gotLate, u) })
	defer unsubLate()
	a.runAppPosted()
	if !slices.Equal(gotLate, []string{"myapp://preserved"}) {
		t.Fatalf("late subscriber got %q, want [myapp://preserved]", gotLate)
	}

	// Case 3: one subscriber unsubscribing another mid-delivery skips the second
	// subscriber even for the current event.
	var mid1, mid2 []string
	var unsubMid2 func()
	unsubMid1 := a.OnOpenFiles(func(paths []string) {
		mid1 = append(mid1, paths[0])
		unsubMid2()
	})
	defer unsubMid1()
	unsubMid2 = a.OnOpenFiles(func(paths []string) {
		mid2 = append(mid2, paths[0])
	})

	a.emitOpenFiles(s, []string{"/tmp/mid.txt"})
	a.runAppPosted()
	if !slices.Equal(mid1, []string{"/tmp/mid.txt"}) {
		t.Fatalf("mid1 = %q, want [/tmp/mid.txt]", mid1)
	}
	if len(mid2) != 0 {
		t.Fatalf("mid2 should have been skipped after unsubMid2: got %q", mid2)
	}
}

func TestAppOpenURLReactiveOwnerAutoCleanup(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	runAppHooks(&appStartedHooks, a)

	s := a.openURLState()
	var gotURLs []string
	var gotFiles [][]string

	rt := reactive.NewRuntime()
	dispose := rt.Root(func() {
		a.OnOpenURL(func(u string) { gotURLs = append(gotURLs, u) })
		a.OnOpenFiles(func(paths []string) { gotFiles = append(gotFiles, paths) })
	})

	a.emitOpenURL(s, "myapp://alive")
	a.emitOpenFiles(s, []string{"/tmp/alive.txt"})
	a.runAppPosted()

	if !slices.Equal(gotURLs, []string{"myapp://alive"}) {
		t.Fatalf("gotURLs while alive = %q", gotURLs)
	}
	if !reflect.DeepEqual(gotFiles, [][]string{{"/tmp/alive.txt"}}) {
		t.Fatalf("gotFiles while alive = %q", gotFiles)
	}

	// Disposing the reactive owner automatically unsubscribes both handlers.
	dispose()

	a.emitOpenURL(s, "myapp://after-dispose")
	a.emitOpenFiles(s, []string{"/tmp/after-dispose.txt"})
	a.runAppPosted()

	if !slices.Equal(gotURLs, []string{"myapp://alive"}) {
		t.Fatalf("handler fired after reactive owner disposal: %q", gotURLs)
	}
	if !reflect.DeepEqual(gotFiles, [][]string{{"/tmp/alive.txt"}}) {
		t.Fatalf("files handler fired after reactive owner disposal: %q", gotFiles)
	}
}

func TestAppOpenFilesSliceImmutabilityBetweenSubscribers(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	runAppHooks(&appStartedHooks, a)

	var got1, got2 []string
	a.OnOpenFiles(func(paths []string) {
		got1 = slices.Clone(paths)
		paths[0] = "CORRUPTED"
		_ = append(paths, "EXTRA")
	})
	a.OnOpenFiles(func(paths []string) {
		got2 = slices.Clone(paths)
	})

	orig := []string{"/tmp/one.txt", "/tmp/two.txt"}
	s := a.openURLState()
	a.emitOpenFiles(s, orig)
	// Mutating the caller's original slice after emit must not affect delivery.
	orig[0] = "MUTATED_CALLER"

	a.runAppPosted()

	want := []string{"/tmp/one.txt", "/tmp/two.txt"}
	if !slices.Equal(got1, want) {
		t.Fatalf("subscriber 1 got %q, want %q", got1, want)
	}
	if !slices.Equal(got2, want) {
		t.Fatalf("subscriber 2 saw mutated slice %q, want %q", got2, want)
	}
}

func TestAppOpenURLCloseCleansUpStateAndGuardsNil(t *testing.T) {
	t.Parallel()
	var nilApp *App
	nilApp.OnOpenURL(func(string) {})()
	nilApp.OnOpenFiles(func([]string) {})()

	a := New(Config{}, func() Widget { return sized(0, 0) })
	a.OnOpenURL(nil)()
	a.OnOpenFiles(nil)()

	called := false
	a.OnOpenURL(func(string) { called = true })
	runAppHooks(&appStartedHooks, a)
	a.emitOpenURL(a.openURLState(), "myapp://before-close")

	a.Close()
	a.runAppPosted()
	if called {
		t.Fatal("callback ran after App.Close")
	}
	if lookupOpenURLState(a) != nil {
		t.Fatal("openURLApps map retained closed *App entry")
	}

	// Registering on an already-closed App must be a no-op and not leak state.
	a.OnOpenURL(func(string) { called = true })()
	a.OnOpenFiles(func([]string) { called = true })()
	if lookupOpenURLState(a) != nil {
		t.Fatal("registering on a closed *App leaked an openURLApps entry")
	}
}

func TestAppOpenURLColdArgsOptInAndDeferredClassification(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	doc := filepath.Join(dir, "cold.md")
	if err := os.WriteFile(doc, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()

	// Seed cold args as PreRunHook does on Windows/Linux/BSD.
	s := a.openURLState()
	s.mu.Lock()
	s.coldArgsCaptured = true
	s.coldArgs = []string{"--flag", "myapp://cold", "cold.md"}
	s.coldBaseDir = dir
	s.mu.Unlock()

	// Start app with NO handlers registered yet: cold args must NOT be classified.
	runAppHooks(&appStartedHooks, a)
	s.mu.Lock()
	classified := s.coldArgsClassified
	s.mu.Unlock()
	if classified {
		t.Fatal("cold args were classified at onStart even though no handler was registered")
	}

	// Register OnOpenURL after start: triggers opt-in classification once.
	var gotURLs []string
	var gotFiles [][]string
	a.OnOpenURL(func(u string) { gotURLs = append(gotURLs, u) })
	a.runAppPosted()
	if !slices.Equal(gotURLs, []string{"myapp://cold"}) {
		t.Fatalf("gotURLs = %q, want [myapp://cold]", gotURLs)
	}

	// Register OnOpenFiles later: buffered cold file batch delivers immediately.
	a.OnOpenFiles(func(paths []string) { gotFiles = append(gotFiles, paths) })
	a.runAppPosted()
	if !reflect.DeepEqual(gotFiles, [][]string{{doc}}) {
		t.Fatalf("gotFiles = %q, want [[%q]]", gotFiles, doc)
	}
}

// Not parallel: temporarily overrides os.Args to exercise real SingleInstance IPC handover.
func TestAppOpenURLSingleInstanceNilCallbackForwards(t *testing.T) {
	id := fmt.Sprintf("ggui.test.openurl.%d", time.Now().UnixNano())
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmpFile := filepath.Join(t.TempDir(), "second-instance.txt")
	if err := os.WriteFile(tmpFile, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	relFile, err := filepath.Rel(dir, tmpFile)
	if err != nil {
		relFile = tmpFile
	}

	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()

	if err := a.SingleInstance(id, nil); err != nil {
		t.Fatalf("SingleInstance(id, nil) = %v", err)
	}

	var gotURLs []string
	var gotFiles [][]string
	a.OnOpenURL(func(u string) { gotURLs = append(gotURLs, u) })
	a.OnOpenFiles(func(paths []string) { gotFiles = append(gotFiles, paths) })
	runAppHooks(&appStartedHooks, a)

	origArgs := os.Args
	t.Cleanup(func() { os.Args = origArgs })
	os.Args = []string{"ggui-test", "--ignore-flag", "myapp://second/launch?x=1", relFile}

	if release, err := platform.ClaimInstance(id, nil); !errors.Is(err, platform.ErrRunning) {
		if release != nil {
			release()
		}
		t.Fatalf("second ClaimInstance = %v, want platform.ErrRunning", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if a.hasAppPosted() {
			a.runAppPosted()
			if len(gotURLs) > 0 && len(gotFiles) > 0 {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}

	wantURLs := []string{"myapp://second/launch?x=1"}
	if !slices.Equal(gotURLs, wantURLs) {
		t.Fatalf("SingleInstance forwarded URLs = %q, want %q", gotURLs, wantURLs)
	}
	wantFiles := [][]string{{filepath.Clean(tmpFile)}}
	if !reflect.DeepEqual(gotFiles, wantFiles) {
		t.Fatalf("SingleInstance forwarded files = %q, want %q", gotFiles, wantFiles)
	}
}

func TestAppOpenURLPreRunEmptyOSArgsDoesNotPanic(t *testing.T) {
	origArgs := os.Args
	t.Cleanup(func() { os.Args = origArgs })
	os.Args = nil

	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	onAppOpenURLPreRun(a)
}

func TestAppOpenURLConcurrentEmitAndUnsubscribeRace(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	defer a.Close()
	runAppHooks(&appStartedHooks, a)

	s := a.openURLState()
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 25 {
				u := a.OnOpenURL(func(string) {})
				f := a.OnOpenFiles(func([]string) {})
				a.emitOpenURL(s, fmt.Sprintf("myapp://g%d/%d", id, i))
				a.emitOpenFiles(s, []string{fmt.Sprintf("/tmp/g%d-%d.txt", id, i)})
				u()
				f()
			}
		}(g)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	for {
		a.runAppPosted()
		select {
		case <-done:
			a.runAppPosted()
			return
		default:
			time.Sleep(time.Millisecond)
		}
	}
}

// Run the same delivery scenarios for both streams, including callbacks
// that change the subscriber list while an event is being delivered.
func TestAppOpenDelivery(t *testing.T) {
	for _, stream := range []string{"url", "files"} {
		t.Run(stream, func(t *testing.T) {
			a := New(Config{}, func() Widget { return sized(0, 0) })
			defer a.Close()
			s := a.openURLState()
			subscribe := a.OnOpenURL
			emit := func(v string) { a.emitOpenURL(s, v) }
			if stream == "files" {
				subscribe = func(f func(string)) func() { return a.OnOpenFiles(func(paths []string) { f(paths[0]) }) }
				emit = func(v string) { paths := []string{v}; a.emitOpenFiles(s, paths); paths[0] = "mutated" }
			}
			for i := range openURLPendingCap + 1 {
				emit(fmt.Sprint(i))
			}
			onAppOpenURLStarted(a)
			var got []string
			var stop func()
			unsub := subscribe(func(v string) { stop(); got = append(got, v) })
			stop = subscribe(func(string) { t.Fatal("unsubscribed listener called") })
			a.runAppPosted()
			if len(got) != openURLPendingCap {
				t.Fatalf("got %d buffered events", len(got))
			}
			for i, v := range got {
				if v != fmt.Sprint(i+1) {
					t.Fatalf("event %d = %s", i, v)
				}
			}
			unsub()

			stop = subscribe(func(string) { panic("listener") })
			emit("panic")
			func() {
				defer func() {
					if v := recover(); v != "listener" {
						t.Fatalf("unexpected panic %v", v)
					}
				}()
				a.runAppPosted()
			}()
			stop()
			closed := false
			subscribe(func(string) { closed = true; a.Close() })
			subscribe(func(string) { t.Fatal("listener called after close") })
			emit("close")
			a.runAppPosted()
			if !closed {
				t.Fatal("drain did not resume after panic")
			}
		})
	}
}
