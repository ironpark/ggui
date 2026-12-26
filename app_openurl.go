package ggui

import (
	"os"
	"slices"
	"sync"

	"github.com/ironpark/ggui/internal/platform/openurl"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
)

const openURLPendingCap = 32

type openSubscriber[T any] struct {
	id uint64
	fn func(T)
}

// Each stream drains independently under the shared appOpenURLState mutex.
type openStream[T any] struct {
	subs     []openSubscriber[T]
	pending  []T
	draining bool
}

// appOpenURLState holds per-App deep-link and file-open subscriptions, bounded
// pre-ready/pre-subscriber buffers, and platform lifecycle state.
type appOpenURLState struct {
	mu sync.Mutex

	ready  bool
	closed bool

	nextSubID  uint64
	urls       openStream[string]
	files      openStream[[]string]
	activeSubs map[uint64]bool

	platformCleanup func()

	coldArgsCaptured   bool
	coldArgsClassified bool
	coldArgs           []string
	coldBaseDir        string
}

var (
	openURLAppsMu sync.Mutex
	openURLApps   = map[*App]*appOpenURLState{}
)

func init() {
	registerAppPreRunHook(onAppOpenURLPreRun)
	registerAppStartedHook(onAppOpenURLStarted)
	registerAppLaunchHook(onAppOpenURLLaunch)
	registerAppBeforeCloseHook(onAppOpenURLBeforeClose)
	registerAppClosedHook(onAppOpenURLClosed)
}

func (a *App) openURLState() *appOpenURLState {
	if a == nil || a.quit.Load() {
		return nil
	}
	openURLAppsMu.Lock()
	defer openURLAppsMu.Unlock()
	if a.quit.Load() {
		return nil
	}
	s := openURLApps[a]
	if s == nil {
		s = &appOpenURLState{
			activeSubs: map[uint64]bool{},
		}
		openURLApps[a] = s
	}
	return s
}

func lookupOpenURLState(a *App) *appOpenURLState {
	if a == nil {
		return nil
	}
	openURLAppsMu.Lock()
	s := openURLApps[a]
	openURLAppsMu.Unlock()
	return s
}

func onAppOpenURLPreRun(a *App) {
	s := a.openURLState()
	if s == nil {
		return
	}
	if openurl.UsesOSArgs() {
		var args []string
		if len(os.Args) > 1 {
			args = slices.Clone(os.Args[1:])
		}
		dir, _ := os.Getwd()
		s.mu.Lock()
		if !s.closed && !s.coldArgsCaptured {
			s.coldArgsCaptured = true
			s.coldArgs = args
			s.coldBaseDir = dir
		}
		s.mu.Unlock()
	}
	cleanup := openurl.Install(
		func(rawURL string) { a.emitOpenURL(s, rawURL) },
		func(paths []string) { a.emitOpenFiles(s, paths) },
	)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		cleanup()
		return
	}
	prev := s.platformCleanup
	s.platformCleanup = cleanup
	s.mu.Unlock()
	if prev != nil {
		prev()
	}
}

func onAppOpenURLStarted(a *App) {
	s := a.openURLState()
	if s == nil {
		return
	}
	var coldArgs []string
	var coldDir string

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if s.coldArgsCaptured && !s.coldArgsClassified && (len(s.urls.subs) > 0 || len(s.files.subs) > 0) {
		s.coldArgsClassified = true
		coldArgs, coldDir = s.coldArgs, s.coldBaseDir
		s.coldArgs, s.coldBaseDir = nil, ""
	}
	s.mu.Unlock()

	if len(coldArgs) > 0 {
		a.classifyAndEmitOpen(s, coldArgs, coldDir, openurl.DefaultStat)
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.ready = true
	drainURLs := s.urls.scheduleLocked(s)
	drainFiles := s.files.scheduleLocked(s)
	s.mu.Unlock()

	if drainURLs {
		a.postHandler(func() { s.urls.drain(a, s) })
	}
	if drainFiles {
		a.postHandler(func() { s.files.drain(a, s) })
	}
}

func onAppOpenURLLaunch(a *App, l platform.Launch) {
	if a == nil || a.quit.Load() {
		return
	}
	s := a.openURLState()
	if s == nil {
		return
	}
	a.classifyAndEmitOpen(s, l.Args, l.Dir, openurl.DefaultStat)
}

func onAppOpenURLBeforeClose(a *App) {
	s := lookupOpenURLState(a)
	if s == nil {
		return
	}
	s.mu.Lock()
	cleanup := s.platformCleanup
	s.platformCleanup = nil
	s.mu.Unlock()
	if cleanup != nil {
		cleanup()
	}
}

func onAppOpenURLClosed(a *App) {
	if a == nil {
		return
	}
	openURLAppsMu.Lock()
	s := openURLApps[a]
	delete(openURLApps, a)
	openURLAppsMu.Unlock()
	if s == nil {
		return
	}
	s.mu.Lock()
	s.closed = true
	s.urls = openStream[string]{}
	s.files = openStream[[]string]{}
	clear(s.activeSubs)
	s.coldArgs = nil
	s.coldBaseDir = ""
	cleanup := s.platformCleanup
	s.platformCleanup = nil
	s.mu.Unlock()
	if cleanup != nil {
		cleanup()
	}
}

// OnOpenURL registers fn to run on the UI thread when the OS asks the app
// to open a custom URL (e.g., "myapp://oauth/callback"). Returns an idempotent
// unsubscribe function. If registered inside a reactive owner, cleanup is also
// registered with OnCleanup; otherwise it lives until App.Close.
func (a *App) OnOpenURL(fn func(rawURL string)) func() {
	if a == nil || fn == nil {
		return func() {}
	}
	s := a.openURLState()
	if s == nil {
		return func() {}
	}
	return s.urls.subscribe(a, s, fn)
}

// OnOpenFiles registers fn to run on the UI thread when the OS asks the app
// to open one or more files. Returns an idempotent unsubscribe function.
// If registered inside a reactive owner, cleanup is also registered with
// OnCleanup; otherwise it lives until App.Close.
func (a *App) OnOpenFiles(fn func(paths []string)) func() {
	if a == nil || fn == nil {
		return func() {}
	}
	s := a.openURLState()
	if s == nil {
		return func() {}
	}
	// Give each subscriber a private copy, even during reentrant delivery.
	return s.files.subscribe(a, s, func(paths []string) { fn(slices.Clone(paths)) })
}

func (q *openStream[T]) subscribe(a *App, s *appOpenURLState, fn func(T)) func() {
	var coldArgs []string
	var coldDir string

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	s.nextSubID++
	id := s.nextSubID
	q.subs = append(q.subs, openSubscriber[T]{id: id, fn: fn})
	s.activeSubs[id] = true
	if s.ready && s.coldArgsCaptured && !s.coldArgsClassified {
		s.coldArgsClassified = true
		coldArgs, coldDir = s.coldArgs, s.coldBaseDir
		s.coldArgs, s.coldBaseDir = nil, ""
	}
	drain := q.scheduleLocked(s)
	s.mu.Unlock()

	if len(coldArgs) > 0 {
		a.classifyAndEmitOpen(s, coldArgs, coldDir, openurl.DefaultStat)
	}
	if drain {
		a.postHandler(func() { q.drain(a, s) })
	}

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			s.mu.Lock()
			if s.activeSubs[id] {
				delete(s.activeSubs, id)
				q.subs = slices.DeleteFunc(q.subs, func(sub openSubscriber[T]) bool { return sub.id == id })
			}
			s.mu.Unlock()
		})
	}
	if reactive.CurrentOwner() != nil {
		reactive.OnCleanup(unsub)
	}
	return unsub
}

func (a *App) classifyAndEmitOpen(s *appOpenURLState, args []string, baseDir string, stat func(string) bool) {
	urls, files := openurl.ClassifyArgs(args, baseDir, stat)
	for _, u := range urls {
		a.emitOpenURL(s, u)
	}
	if len(files) > 0 {
		a.emitOpenFiles(s, files)
	}
}

func (a *App) emitOpenURL(s *appOpenURLState, rawURL string) {
	if rawURL == "" || s == nil {
		return
	}
	s.urls.emit(a, s, rawURL)
}

func (a *App) emitOpenFiles(s *appOpenURLState, paths []string) {
	if len(paths) == 0 || s == nil {
		return
	}
	s.files.emit(a, s, slices.Clone(paths))
}

func (q *openStream[T]) emit(a *App, s *appOpenURLState, value T) {
	s.mu.Lock()
	if s.closed || a.quit.Load() {
		s.mu.Unlock()
		return
	}
	if len(q.pending) >= openURLPendingCap {
		copy(q.pending, q.pending[1:])
		q.pending[len(q.pending)-1] = value
	} else {
		q.pending = append(q.pending, value)
	}
	drain := q.scheduleLocked(s)
	s.mu.Unlock()

	if drain {
		a.postHandler(func() { q.drain(a, s) })
	}
}

func (q *openStream[T]) scheduleLocked(s *appOpenURLState) bool {
	if s.closed || !s.ready || len(q.subs) == 0 || len(q.pending) == 0 || q.draining {
		return false
	}
	q.draining = true
	return true
}

func (q *openStream[T]) drain(a *App, s *appOpenURLState) {
	cleared := false
	defer func() {
		if !cleared {
			s.mu.Lock()
			q.draining = false
			s.mu.Unlock()
		}
	}()

	for {
		s.mu.Lock()
		if s.closed || a.quit.Load() || len(q.pending) == 0 || len(q.subs) == 0 {
			q.draining = false
			cleared = true
			s.mu.Unlock()
			return
		}
		value := q.pending[0]
		q.pending = slices.Delete(q.pending, 0, 1)
		subs := slices.Clone(q.subs)
		s.mu.Unlock()

		for _, sub := range subs {
			s.mu.Lock()
			alive := !s.closed && !a.quit.Load() && s.activeSubs[sub.id]
			s.mu.Unlock()
			if !alive {
				continue
			}
			sub.fn(value)
		}
	}
}
